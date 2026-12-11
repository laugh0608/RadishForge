package projects

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/laugh0608/RadishForge/internal/identity"
)

var issueRequestID = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)

const maxIssueJSON = 256 << 10

func (h handler) prepareIssueWrite(ctx context.Context, w http.ResponseWriter, r *http.Request) (identity.IssueWriter, issueCreationScope, bool) {
	var writer identity.IssueWriter
	var scope issueCreationScope
	session := h.auth.OpenIssueWriteSession(ctx, w, r)
	if session == nil || !identity.AllowRepositoryWriteTime(w) {
		return writer, scope, false
	}
	projectID, pErr := positiveID(r.PathValue("project_id"))
	componentID, cErr := positiveID(r.PathValue("component_id"))
	if pErr != nil || cErr != nil || r.URL.RawQuery != "" {
		http.Error(w, "invalid project, component or Issue write query", http.StatusBadRequest)
		return writer, scope, false
	}
	owner := sessionOwner(session)
	instance, repoID, err := h.store.repository(ctx, owner, projectID, componentID)
	if err != nil {
		writeResult(w, nil, err, http.StatusOK)
		return writer, scope, false
	}
	writer, err = session.OpenIssueWriter(ctx, instance, repoID)
	if err != nil {
		identity.WriteRepositoryError(w, err)
		return writer, scope, false
	}
	return writer, issueCreationScope{owner, instance, repoID, session.ActorID()}, true
}

func (h handler) createIssue(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	writer, scope, ok := h.prepareIssueWrite(ctx, w, r)
	if !ok {
		return
	}
	var input struct {
		RequestID string `json:"request_id"`
		identity.IssueDraft
	}
	if !readJSON(w, r, &input, maxIssueJSON) || !issueRequestID.MatchString(input.RequestID) || !input.Normalize() {
		http.Error(w, "invalid Issue request ID, title or body", http.StatusBadRequest)
		return
	}
	creation, claimed, err := h.store.claimIssueCreation(ctx, scope, input.RequestID, input.Digest())
	if err != nil {
		writeIssueCreationError(w, err)
		return
	}
	if !claimed {
		writeIssueCreation(w, creation.response(false), false)
		return
	}

	number, createErr := writer.Create(ctx, input.IssueDraft)
	creation.number = number
	switch {
	case errors.Is(createErr, identity.ErrIssueCreateUnknown):
		creation.phase = "unknown"
	case createErr != nil:
		creation.phase = "rejected"
	}
	cleanup, done := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	err = h.store.saveIssueCreation(cleanup, scope, creation.id, creation.phase, number)
	done()
	if err != nil {
		writeIssueCreationError(w, err)
		return
	}
	if number > 0 {
		// Persist the number before the readback, so a canceled client can check the same Issue.
		creation.phase = "unknown"
		if writer.Confirm(ctx, number, creation.payload) == nil {
			creation.phase = "created"
		}
		cleanup, done := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		err = h.store.saveIssueCreation(cleanup, scope, creation.id, creation.phase, number)
		done()
		if err != nil {
			writeIssueCreationError(w, err)
			return
		}
	}
	writeIssueCreation(w, creation.response(true), creation.phase == "created")
}

func (h handler) getIssueCreation(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	writer, scope, ok := h.prepareIssueWrite(ctx, w, r)
	if !ok {
		return
	}
	id := r.PathValue("request_id")
	if id != "" && !issueRequestID.MatchString(id) {
		http.Error(w, "invalid Issue request ID", http.StatusBadRequest)
		return
	}
	creation, err := h.store.issueCreation(ctx, scope, id)
	if id == "" && errors.Is(err, pgx.ErrNoRows) {
		writeIssueCreation(w, issueCreationResponse{Status: "idle"}, false)
		return
	}
	if err != nil {
		writeIssueCreationError(w, err)
		return
	}
	result, err := h.observeIssueCreation(ctx, writer, scope, creation)
	if err != nil {
		writeIssueCreationError(w, err)
		return
	}
	writeIssueCreation(w, result, false)
}

func (h handler) acknowledgeIssueCreation(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	writer, scope, ok := h.prepareIssueWrite(ctx, w, r)
	if !ok {
		return
	}
	var input struct {
		RequestID string `json:"request_id"`
	}
	if !readJSON(w, r, &input, 1024) || !issueRequestID.MatchString(input.RequestID) {
		http.Error(w, "invalid Issue request ID", http.StatusBadRequest)
		return
	}
	creation, err := h.store.issueCreation(ctx, scope, input.RequestID)
	if err != nil {
		writeIssueCreationError(w, err)
		return
	}
	result, err := h.observeIssueCreation(ctx, writer, scope, creation)
	if err == nil && result.Status == "unknown" {
		err = h.store.resolveIssueCreation(ctx, scope, creation.id, "acknowledged")
		result.Status = "acknowledged"
	}
	if err != nil {
		writeIssueCreationError(w, err)
		return
	}
	writeIssueCreation(w, result, false)
}

func (h handler) observeIssueCreation(ctx context.Context, writer identity.IssueWriter, scope issueCreationScope, creation issueCreation) (issueCreationResponse, error) {
	if creation.phase != "unknown" || creation.number == 0 || creation.actor != scope.actorID ||
		writer.Confirm(ctx, creation.number, creation.payload) != nil {
		return creation.response(false), nil
	}
	if err := h.store.resolveIssueCreation(ctx, scope, creation.id, "created"); err != nil {
		return issueCreationResponse{}, err
	}
	creation.phase = "created"
	return creation.response(true), nil
}

func writeIssueCreation(w http.ResponseWriter, result issueCreationResponse, newIssue bool) {
	status := http.StatusOK
	switch {
	case newIssue:
		status = http.StatusCreated
	case result.Status == "sending" || result.Status == "unknown":
		status = http.StatusAccepted
	}
	writeResult(w, result, nil, status)
}

func writeIssueCreationError(w http.ResponseWriter, err error) {
	if errors.Is(err, errIssueRequestConflict) {
		http.Error(w, "Issue creation already pending or request ID is in use", http.StatusConflict)
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Issue creation request not found", http.StatusNotFound)
		return
	}
	http.Error(w, "Issue creation state could not be verified", http.StatusServiceUnavailable)
}
