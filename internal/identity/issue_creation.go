package identity

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrIssueWriteUnknown  = errors.New("Gitea Issue write could not be confirmed")
	ErrIssueWriteRejected = errors.New("Gitea rejected the Issue write")
)

type IssueDraft struct {
	Title       string  `json:"title"`
	Body        string  `json:"body"`
	LabelIDs    []int64 `json:"label_ids,omitempty"`
	AssigneeIDs []int64 `json:"assignee_ids,omitempty"`
	MilestoneID int64   `json:"milestone_id,omitempty"`
}

func (d *IssueDraft) Normalize() bool {
	title, titleOK := normalizeIssueTitle(d.Title)
	body, bodyOK := normalizeIssueBody(d.Body)
	d.Title, d.Body = title, body
	return titleOK && bodyOK && normalizePresetIDs(d.LabelIDs) && normalizePresetIDs(d.AssigneeIDs) && d.MilestoneID >= 0
}

func normalizeIssueTitle(value string) (string, bool) {
	title := strings.TrimSpace(value)
	return title, title != "" && utf8.RuneCountInString(title) <= 255 && strings.IndexFunc(title, unicode.IsControl) < 0
}

func normalizeIssueBody(value string) (string, bool) {
	body := strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\r", "\n")
	return body, utf8.RuneCountInString(body) <= 32768 && !strings.ContainsRune(body, 0)
}

func (d IssueDraft) encode() []byte {
	data, _ := json.Marshal(d)
	return data
}

func (d IssueDraft) Digest() [sha256.Size]byte {
	return sha256.Sum256(d.encode())
}

// IssueWriter is scoped to the live binding, grant revision and repository of one HTTP request.
type IssueWriter struct {
	reader repositoryReader
	repo   upstreamRepository
}

func (s *RepositorySession) OpenIssueWriter(ctx context.Context, instance string, id int64) (IssueWriter, error) {
	if s.grants.authorization.purpose.name != issueGrantPurpose.name {
		return IssueWriter{}, errIdentityRejected
	}
	reader, repo, err := s.openRepositoryByID(ctx, instance, id)
	if err != nil {
		return IssueWriter{}, err
	}
	if err := reader.checkIssueUnit(ctx, repo, false); err != nil {
		return IssueWriter{}, err
	}
	return verifiedRepositoryResult(ctx, reader, IssueWriter{reader, repo})
}

func (w IssueWriter) Create(ctx context.Context, draft IssueDraft) (int64, error) {
	if !draft.Normalize() {
		return 0, ErrRepositoryInput
	}
	payload, err := w.creationPayload(ctx, draft)
	if err != nil {
		return 0, err
	}
	if err := w.checkWriteTarget(ctx, false); err != nil {
		return 0, err
	}
	response, err := w.sendIssueWrite(ctx, http.MethodPost, "", payload)
	if err != nil {
		return 0, errors.Join(ErrIssueWriteUnknown, err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusUnauthorized:
		err := w.reader.session.grants.failResourceOperation(ctx, w.reader.session.owner, w.reader.revision,
			"active", giteaHTTPDenial(response.StatusCode))
		return 0, errors.Join(ErrIssueWriteRejected, err)
	case http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity:
		return 0, ErrIssueWriteRejected
	case http.StatusCreated:
		var item upstreamIssue
		if err := decodeGiteaJSON(response.Body, &item); err != nil || !w.matchesIdentity(item) {
			return 0, ErrIssueWriteUnknown
		}
		return item.Number, nil
	default:
		return 0, ErrIssueWriteUnknown
	}
}

func (w IssueWriter) verifyWriteRepository(ctx context.Context) (upstreamRepository, error) {
	current, err := w.reader.repository(ctx, "/api/v1/repos/"+w.repo.FullName)
	if err != nil {
		return upstreamRepository{}, err
	}
	if current.ID != w.repo.ID || current.FullName != w.repo.FullName || !current.IssuesEnabled || current.Owner.Type != w.repo.Owner.Type {
		return upstreamRepository{}, ErrRepositoryUnavailable
	}
	return current, nil
}

func (w IssueWriter) checkWriteTarget(ctx context.Context, sawIssue bool) error {
	current, err := w.verifyWriteRepository(ctx)
	if err != nil {
		return err
	}
	if err := w.reader.checkIssueUnit(ctx, current, sawIssue); err != nil {
		return err
	}
	return w.reader.checkCurrent(ctx)
}

func (w IssueWriter) sendIssueWrite(ctx context.Context, method, suffix string, body []byte) (*http.Response, error) {
	upstream := w.reader.session.grants.authorization.upstream
	path := "/api/v1/repos/" + w.repo.FullName + "/issues" + suffix
	request, err := http.NewRequestWithContext(ctx, method, upstream.base+path, bytes.NewReader(body))
	if err != nil {
		return nil, errProviderUnavailable
	}
	request.Header.Set("Authorization", "Bearer "+w.reader.access)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	return upstream.client.Do(request)
}

// Confirm observes only the issue number actually supplied by Gitea's create response.
func (w IssueWriter) Confirm(ctx context.Context, number int64, digest [sha256.Size]byte, checks *IssuePresetChecks) error {
	var item upstreamIssue
	if err := w.reader.readIssueJSON(ctx, w.repo, "/"+strconv.FormatInt(number, 10), &item); err != nil {
		return err
	}
	if !w.matchesIdentity(item) || item.Number != number || item.Body == nil {
		return ErrIssueWriteUnknown
	}
	content := IssueDraft{Title: item.Title, Body: *item.Body}.Digest()
	if (checks == nil && content != digest) || (checks != nil && hex.EncodeToString(content[:]) != checks.Content) {
		return ErrIssueWriteUnknown
	}
	if _, err := w.reader.confirmIssueRepository(ctx, w.repo, true); err != nil {
		return err
	}
	if err := w.reader.checkCurrent(ctx); err != nil {
		return err
	}
	if checks != nil {
		checks.observe(item)
	}
	return nil
}

func (w IssueWriter) matchesIdentity(item upstreamIssue) bool {
	return !item.isPullRequest() && item.Number > 0 && item.Repository.ID == w.repo.ID &&
		strconv.FormatInt(item.User.ID, 10) == w.reader.session.owner.userID
}
