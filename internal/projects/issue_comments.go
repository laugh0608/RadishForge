package projects

import (
	"context"
	"crypto/sha256"
	"net/http"

	"github.com/laugh0608/RadishForge/internal/identity"
)

func (h handler) prepareIssueComment(ctx context.Context, w http.ResponseWriter, r *http.Request) (identity.IssueCommentWriter, issueWriteScope, bool) {
	writer, scope, ok := h.prepareIssueWrite(ctx, w, r)
	if !ok {
		return identity.IssueCommentWriter{}, scope, false
	}
	number, err := positiveID(r.PathValue("number"))
	if err != nil {
		http.Error(w, "invalid Issue number", http.StatusBadRequest)
		return identity.IssueCommentWriter{}, scope, false
	}
	comments, err := writer.OpenCommentWriter(ctx, number)
	if err != nil {
		writeIssueAccessError(w, err)
		return identity.IssueCommentWriter{}, scope, false
	}
	scope.targetIssue = comments.IssueID()
	return comments, scope, true
}

func (h handler) createIssueComment(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	comments, scope, ok := h.prepareIssueComment(ctx, w, r)
	if !ok {
		return
	}
	var input struct {
		RequestID string `json:"request_id"`
		IssueID   string `json:"issue_id"`
		identity.IssueCommentDraft
	}
	if !readJSON(w, r, &input, maxIssueJSON) || !issueRequestID.MatchString(input.RequestID) || !input.Normalize() {
		http.Error(w, "invalid comment text or request ID", http.StatusBadRequest)
		return
	}
	id, err := positiveID(input.IssueID)
	if err != nil {
		http.Error(w, "invalid stable Issue ID", http.StatusBadRequest)
		return
	}
	if id != scope.targetIssue {
		http.Error(w, "the Issue changed since the discussion was read", http.StatusConflict)
		return
	}
	h.submitIssueWrite(ctx, w, scope, input.RequestID, input.Digest(), nil, func(ctx context.Context) (int64, error) {
		return comments.Create(ctx, input.IssueCommentDraft)
	}, confirmComment(comments))
}

func confirmComment(comments identity.IssueCommentWriter) confirmIssueWrite {
	return func(ctx context.Context, id int64, digest [sha256.Size]byte, _ *identity.IssuePresetChecks) error {
		return comments.Confirm(ctx, id, digest)
	}
}

func (h handler) issueCommentCreationState(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	comments, scope, ok := h.prepareIssueComment(ctx, w, r)
	if ok {
		h.issueWriteState(ctx, w, r, scope, confirmComment(comments))
	}
}
