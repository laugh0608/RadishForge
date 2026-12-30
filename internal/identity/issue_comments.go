package identity

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type IssueComment struct {
	ID        string    `json:"id"`
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type IssueDiscussion struct {
	IssueID  string         `json:"issue_id"`
	Comments []IssueComment `json:"comments"`
}

type IssueCommentDraft struct {
	Body string `json:"body"`
}

func (d *IssueCommentDraft) Normalize() bool {
	body, valid := normalizeIssueBody(d.Body)
	d.Body = body
	return valid && strings.TrimSpace(body) != ""
}

func (d IssueCommentDraft) Digest() [sha256.Size]byte {
	return sha256.Sum256([]byte(d.Body))
}

type upstreamComment struct {
	ID        int64     `json:"id"`
	Body      *string   `json:"body"`
	IssueURL  string    `json:"issue_url"`
	PullURL   string    `json:"pull_request_url"`
	CreatedAt time.Time `json:"created_at"`
	User      struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
	} `json:"user"`
}

func (c upstreamComment) matchesIssue(issueURL string) bool {
	return c.ID > 0 && c.IssueURL == issueURL && c.PullURL == "" && c.Body != nil
}

func (s *RepositorySession) ReadIssueComments(ctx context.Context, instance string, repoID, number int64) (IssueDiscussion, error) {
	if number <= 0 {
		return IssueDiscussion{}, ErrRepositoryInput
	}
	reader, repo, err := s.openRepositoryByID(ctx, instance, repoID)
	if err != nil {
		return IssueDiscussion{}, err
	}
	target, err := reader.commentTarget(ctx, repo, number)
	if err != nil {
		return IssueDiscussion{}, err
	}
	var rows []upstreamComment
	err = reader.readIssueJSON(ctx, repo, target.path(), &rows)
	if errors.Is(err, giteaHTTPDenial(http.StatusNotFound)) {
		err = ErrIssueUnavailable
	}
	if err != nil {
		return IssueDiscussion{}, err
	}
	if rows == nil {
		return IssueDiscussion{}, errProviderUnavailable
	}
	comments := make([]IssueComment, 0, len(rows))
	seen := make(map[int64]bool, len(rows))
	for _, row := range rows {
		if !row.matchesIssue(target.issueURL) || row.CreatedAt.IsZero() || seen[row.ID] {
			return IssueDiscussion{}, errProviderUnavailable
		}
		seen[row.ID] = true
		comments = append(comments, IssueComment{
			ID: strconv.FormatInt(row.ID, 10), Author: row.User.Login, Body: *row.Body, CreatedAt: row.CreatedAt,
		})
	}
	if err := target.checkCurrent(ctx); err != nil {
		return IssueDiscussion{}, err
	}
	return IssueDiscussion{IssueID: strconv.FormatInt(target.issueID, 10), Comments: comments}, nil
}

type issueCommentTarget struct {
	reader   repositoryReader
	repo     upstreamRepository
	number   int64
	issueID  int64
	issueURL string
}

func (r repositoryReader) commentTarget(ctx context.Context, repo upstreamRepository, number int64) (issueCommentTarget, error) {
	issue, err := r.readIssue(ctx, repo, number)
	if err != nil {
		return issueCommentTarget{}, err
	}
	return issueCommentTarget{r, repo, number, issue.ID, r.issueURL(repo, number)}, nil
}

func (t issueCommentTarget) path() string {
	return "/" + strconv.FormatInt(t.number, 10) + "/comments"
}

func (t issueCommentTarget) checkIssue(ctx context.Context) error {
	issue, err := t.reader.readIssue(ctx, t.repo, t.number)
	if err != nil {
		return err
	}
	if issue.ID != t.issueID {
		return errResourceChanged
	}
	return nil
}

func (t issueCommentTarget) checkCurrent(ctx context.Context) error {
	current, err := t.reader.confirmRepository(ctx, t.repo)
	if err != nil {
		return err
	}
	if !current.IssuesEnabled {
		return ErrRepositoryUnavailable
	}
	// Re-reading this exact Issue verifies both the unit and comment target.
	if err := t.checkIssue(ctx); err != nil {
		return err
	}
	return t.reader.checkCurrent(ctx)
}

type IssueCommentWriter struct {
	writer IssueWriter
	target issueCommentTarget
}

func (w IssueWriter) OpenCommentWriter(ctx context.Context, number int64) (IssueCommentWriter, error) {
	if number <= 0 {
		return IssueCommentWriter{}, ErrRepositoryInput
	}
	target, err := w.reader.commentTarget(ctx, w.repo, number)
	return IssueCommentWriter{w, target}, err
}

func (w IssueCommentWriter) IssueID() int64 {
	return w.target.issueID
}

func (w IssueCommentWriter) Create(ctx context.Context, draft IssueCommentDraft) (int64, error) {
	if !draft.Normalize() {
		return 0, ErrRepositoryInput
	}
	if _, err := w.writer.verifyWriteRepository(ctx); err != nil {
		return 0, err
	}
	if err := w.target.checkIssue(ctx); err != nil {
		return 0, err
	}
	if err := w.target.reader.checkCurrent(ctx); err != nil {
		return 0, err
	}
	data, _ := json.Marshal(draft)
	response, err := w.writer.sendIssueWrite(ctx, http.MethodPost, w.target.path(), data)
	if err != nil {
		return 0, errors.Join(ErrIssueWriteUnknown, err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusUnauthorized:
		return 0, errors.Join(ErrIssueWriteRejected, w.target.reader.invalidateGrant(ctx, giteaHTTPDenial(response.StatusCode)))
	case http.StatusBadRequest, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusLocked:
		return 0, ErrIssueWriteRejected
	case http.StatusCreated:
		var comment upstreamComment
		if err := decodeGiteaJSON(response.Body, &comment); err != nil || !w.matchesAuthor(comment) {
			return 0, ErrIssueWriteUnknown
		}
		return comment.ID, nil
	default:
		return 0, ErrIssueWriteUnknown
	}
}

func (w IssueCommentWriter) Confirm(ctx context.Context, id int64, digest [sha256.Size]byte) error {
	var comment upstreamComment
	if err := w.target.reader.readIssueJSON(ctx, w.target.repo, "/comments/"+strconv.FormatInt(id, 10), &comment); err != nil {
		return err
	}
	if comment.ID != id || !w.matchesAuthor(comment) || sha256.Sum256([]byte(*comment.Body)) != digest {
		return ErrIssueWriteUnknown
	}
	return w.target.checkCurrent(ctx)
}

func (w IssueCommentWriter) matchesAuthor(comment upstreamComment) bool {
	return comment.matchesIssue(w.target.issueURL) &&
		strconv.FormatInt(comment.User.ID, 10) == w.target.reader.session.owner.userID
}
