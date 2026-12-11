package identity

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrIssueCreateUnknown  = errors.New("Gitea Issue creation could not be confirmed")
	ErrIssueCreateRejected = errors.New("Gitea rejected Issue creation")
)

type IssueDraft struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (d *IssueDraft) Normalize() bool {
	title, titleOK := normalizeIssueTitle(d.Title)
	body, bodyOK := normalizeIssueBody(d.Body)
	d.Title, d.Body = title, body
	return titleOK && bodyOK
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
	reader, repo, err := s.openIssueRepository(ctx, instance, id)
	if err != nil {
		return IssueWriter{}, err
	}
	if !repo.IssuesEnabled {
		return IssueWriter{}, ErrRepositoryUnavailable
	}
	return IssueWriter{reader, repo}, reader.checkCurrent(ctx)
}

func (w IssueWriter) Create(ctx context.Context, draft IssueDraft) (int64, error) {
	if !draft.Normalize() {
		return 0, ErrRepositoryInput
	}
	if err := w.checkWriteTarget(ctx); err != nil {
		return 0, err
	}
	response, err := w.sendIssueWrite(ctx, http.MethodPost, "", draft.encode())
	if err != nil {
		return 0, errors.Join(ErrIssueCreateUnknown, err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusUnauthorized:
		err := w.reader.session.grants.failResourceOperation(ctx, w.reader.session.owner, w.reader.revision,
			"active", giteaHTTPDenial(response.StatusCode))
		return 0, errors.Join(ErrIssueCreateRejected, err)
	case http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity:
		return 0, ErrIssueCreateRejected
	case http.StatusCreated:
		var item upstreamIssue
		if err := decodeGiteaJSON(response.Body, &item); err != nil || !w.matchesIdentity(item) {
			return 0, ErrIssueCreateUnknown
		}
		return item.Number, nil
	default:
		return 0, ErrIssueCreateUnknown
	}
}

func (w IssueWriter) checkWriteTarget(ctx context.Context) error {
	current, err := w.reader.repository(ctx, "/api/v1/repos/"+w.repo.FullName)
	if err != nil {
		return err
	}
	if current.ID != w.repo.ID || current.FullName != w.repo.FullName || !current.IssuesEnabled {
		return ErrRepositoryUnavailable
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
func (w IssueWriter) Confirm(ctx context.Context, number int64, digest [sha256.Size]byte) error {
	var item upstreamIssue
	if err := w.reader.readIssueJSON(ctx, w.repo, "/"+strconv.FormatInt(number, 10), &item); err != nil {
		return err
	}
	if !w.matchesIdentity(item) || item.Number != number || item.Body == nil ||
		(IssueDraft{Title: item.Title, Body: *item.Body}).Digest() != digest {
		return ErrIssueCreateUnknown
	}
	if _, err := w.reader.confirmRepository(ctx, w.repo); err != nil {
		return err
	}
	return w.reader.checkCurrent(ctx)
}

func (w IssueWriter) matchesIdentity(item upstreamIssue) bool {
	return !item.isPullRequest() && item.Number > 0 && item.Repository.ID == w.repo.ID &&
		strconv.FormatInt(item.User.ID, 10) == w.reader.session.owner.userID
}
