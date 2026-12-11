package projects

import (
	"context"
	"errors"
	"net/http"

	"github.com/laugh0608/RadishForge/internal/identity"
)

func (h handler) issueComments(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	session := h.auth.OpenRepositorySession(ctx, w, r)
	if session == nil || !identity.AllowRepositoryWriteTime(w) {
		return
	}
	projectID, pErr := positiveID(r.PathValue("project_id"))
	componentID, cErr := positiveID(r.PathValue("component_id"))
	number, nErr := positiveID(r.PathValue("number"))
	if pErr != nil || cErr != nil || nErr != nil || r.URL.RawQuery != "" {
		http.Error(w, "invalid Issue comments request", http.StatusBadRequest)
		return
	}
	instance, repoID, err := h.store.repository(ctx, sessionOwner(session), projectID, componentID)
	if err != nil {
		writeResult(w, nil, err, http.StatusOK)
		return
	}
	comments, err := session.ReadIssueComments(ctx, instance, repoID, number)
	if err != nil {
		writeCommentAccessError(w, err)
		return
	}
	writeResult(w, comments, nil, http.StatusOK)
}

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
		writeCommentAccessError(w, err)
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
	h.submitIssueWrite(ctx, w, scope, input.RequestID, input.Digest(), func(ctx context.Context) (int64, error) {
		return comments.Create(ctx, input.IssueCommentDraft)
	}, comments.Confirm)
}

func (h handler) issueCommentCreationState(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	comments, scope, ok := h.prepareIssueComment(ctx, w, r)
	if ok {
		h.issueWriteState(ctx, w, r, scope, comments.Confirm)
	}
}

func writeCommentAccessError(w http.ResponseWriter, err error) {
	if errors.Is(err, identity.ErrIssueUnavailable) {
		http.Error(w, "the requested Issue is unavailable", http.StatusNotFound)
		return
	}
	identity.WriteRepositoryError(w, err)
}
