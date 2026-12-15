package projects

import (
	"context"
	"net/http"

	"github.com/laugh0608/RadishForge/internal/identity"
)

func (h handler) changeIssueAssignee(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	writer, _, ok := h.prepareIssueWrite(ctx, w, r)
	if !ok {
		return
	}
	var input struct {
		IssueID  string `json:"issue_id"`
		Revision string `json:"revision"`
		Assigned *bool  `json:"assigned"`
	}
	number, nErr := positiveID(r.PathValue("number"))
	userID, uErr := positiveID(r.PathValue("user_id"))
	if nErr != nil || uErr != nil || !readJSON(w, r, &input, 1024) || input.Assigned == nil {
		http.Error(w, "invalid Issue assignee request", http.StatusBadRequest)
		return
	}
	issueID, err := positiveID(input.IssueID)
	if err != nil {
		http.Error(w, "invalid Issue ID", http.StatusBadRequest)
		return
	}
	result, err := writer.ChangeAssignee(ctx, number, identity.IssueAssigneeChange{
		IssueID: issueID, UserID: userID, Revision: input.Revision, Assigned: *input.Assigned,
	})
	writeIssueEditResult(w, result, err)
}
