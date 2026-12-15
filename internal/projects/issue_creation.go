package projects

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/laugh0608/RadishForge/internal/identity"
)

var issueRequestID = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)

const maxIssueJSON = 256 << 10

func (h handler) prepareIssueWrite(ctx context.Context, w http.ResponseWriter, r *http.Request) (identity.IssueWriter, issueWriteScope, bool) {
	var writer identity.IssueWriter
	var scope issueWriteScope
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
	return writer, issueWriteScope{owner: owner, instance: instance, repoID: repoID, actorID: session.ActorID()}, true
}

func (h handler) createIssue(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	writer, scope, ok := h.prepareIssueWrite(ctx, w, r)
	if !ok {
		return
	}
	var input struct {
		RequestID   string          `json:"request_id"`
		Title       string          `json:"title"`
		Body        string          `json:"body"`
		LabelIDs    json.RawMessage `json:"label_ids"`
		AssigneeIDs json.RawMessage `json:"assignee_ids"`
		MilestoneID json.RawMessage `json:"milestone_id"`
	}
	if !readJSON(w, r, &input, maxIssueJSON) || !issueRequestID.MatchString(input.RequestID) {
		http.Error(w, "invalid Issue request ID, title or body", http.StatusBadRequest)
		return
	}
	draft := identity.IssueDraft{Title: input.Title, Body: input.Body}
	var labelsOK, usersOK bool
	draft.LabelIDs, labelsOK = presetIDs(input.LabelIDs)
	draft.AssigneeIDs, usersOK = presetIDs(input.AssigneeIDs)
	if input.MilestoneID != nil {
		id, ok := milestoneTarget(input.MilestoneID)
		if !ok || id == 0 {
			http.Error(w, "invalid Issue milestone", http.StatusBadRequest)
			return
		}
		draft.MilestoneID = id
	}
	if !labelsOK || !usersOK || !draft.Normalize() {
		http.Error(w, "invalid Issue title, body or classification", http.StatusBadRequest)
		return
	}
	h.submitIssueWrite(ctx, w, scope, input.RequestID, draft.Digest(), draft.PresetChecks(), func(ctx context.Context) (int64, error) {
		return writer.Create(ctx, draft)
	}, writer.Confirm)
}

func presetIDs(raw json.RawMessage) ([]int64, bool) {
	if raw == nil {
		return nil, true
	}
	var values []string
	if json.Unmarshal(raw, &values) != nil || len(values) == 0 {
		return nil, false
	}
	ids := make([]int64, len(values))
	for i, value := range values {
		id, err := positiveID(value)
		if err != nil {
			return nil, false
		}
		ids[i] = id
	}
	return ids, true
}

func (h handler) issueCreationState(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	writer, scope, ok := h.prepareIssueWrite(ctx, w, r)
	if ok {
		h.issueWriteState(ctx, w, r, scope, writer.Confirm)
	}
}
