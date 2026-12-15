package projects

import (
	"context"
	"errors"
	"net/http"

	"github.com/laugh0608/RadishForge/internal/identity"
)

func (h handler) editIssue(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	writer, _, ok := h.prepareIssueWrite(ctx, w, r)
	if !ok {
		return
	}
	number, err := positiveID(r.PathValue("number"))
	var request identity.IssueEdit
	if err != nil || !readJSON(w, r, &request, maxIssueJSON) {
		http.Error(w, "invalid Issue number or edit request", http.StatusBadRequest)
		return
	}
	result, err := writer.Edit(ctx, number, request)
	writeIssueEditResult(w, result, err)
}

func (h handler) changeIssueState(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	writer, _, ok := h.prepareIssueWrite(ctx, w, r)
	if !ok {
		return
	}
	var input struct {
		IssueID       string `json:"issue_id"`
		ExpectedState string `json:"expected_state"`
		TargetState   string `json:"target_state"`
	}
	number, err := positiveID(r.PathValue("number"))
	if err != nil || !readJSON(w, r, &input, 1024) {
		http.Error(w, "invalid Issue number or state request", http.StatusBadRequest)
		return
	}
	id, err := positiveID(input.IssueID)
	if err != nil {
		http.Error(w, "invalid Issue ID", http.StatusBadRequest)
		return
	}
	result, err := writer.ChangeState(ctx, number, identity.IssueStateChange{
		IssueID: id, ExpectedState: input.ExpectedState, TargetState: input.TargetState,
	})
	writeIssueEditResult(w, result, err)
}

func writeIssueEditResult(w http.ResponseWriter, result identity.IssueEditResult, err error) {
	if errors.Is(err, identity.ErrIssueUnavailable) {
		http.Error(w, "the requested Issue is unavailable", http.StatusNotFound)
		return
	}
	if err != nil {
		identity.WriteRepositoryError(w, err)
		return
	}
	status := http.StatusOK
	switch result.Status {
	case "partial", "unconfirmed":
		status = http.StatusAccepted
	case "conflict":
		status = http.StatusConflict
	case "rejected":
		status = result.UpstreamStatus
		if status == http.StatusUnauthorized {
			status = http.StatusForbidden
		}
	}
	writeResult(w, result, nil, status)
}
