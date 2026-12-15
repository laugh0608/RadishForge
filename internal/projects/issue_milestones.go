package projects

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/laugh0608/RadishForge/internal/identity"
)

func (h handler) changeIssueMilestone(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	writer, _, ok := h.prepareIssueWrite(ctx, w, r)
	if !ok {
		return
	}
	var input struct {
		IssueID     string          `json:"issue_id"`
		Revision    string          `json:"revision"`
		MilestoneID json.RawMessage `json:"milestone_id"`
	}
	number, err := positiveID(r.PathValue("number"))
	if err != nil || !readJSON(w, r, &input, 1024) {
		http.Error(w, "invalid Issue milestone request", http.StatusBadRequest)
		return
	}
	issueID, err := positiveID(input.IssueID)
	if err != nil {
		http.Error(w, "invalid Issue ID", http.StatusBadRequest)
		return
	}
	milestoneID, ok := milestoneTarget(input.MilestoneID)
	if !ok {
		http.Error(w, "expected a milestone ID or explicit null", http.StatusBadRequest)
		return
	}
	result, err := writer.ChangeMilestone(ctx, number, identity.IssueMilestoneChange{
		IssueID: issueID, Revision: input.Revision, MilestoneID: milestoneID,
	})
	writeIssueEditResult(w, result, err)
}

func milestoneTarget(raw json.RawMessage) (int64, bool) {
	if string(raw) == "null" {
		return 0, true
	}
	var id string
	if json.Unmarshal(raw, &id) != nil {
		return 0, false
	}
	value, err := positiveID(id)
	return value, err == nil
}
