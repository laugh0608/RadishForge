package projects

import (
	"context"
	"net/http"

	"github.com/laugh0608/RadishForge/internal/identity"
)

func (h handler) changeIssueLabel(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	writer, _, ok := h.prepareIssueWrite(ctx, w, r)
	if !ok {
		return
	}
	var input struct {
		IssueID  string `json:"issue_id"`
		Revision string `json:"revision"`
		Selected *bool  `json:"selected"`
	}
	number, nErr := positiveID(r.PathValue("number"))
	labelID, lErr := positiveID(r.PathValue("label_id"))
	if nErr != nil || lErr != nil || !readJSON(w, r, &input, 1024) || input.Selected == nil {
		http.Error(w, "invalid Issue label request", http.StatusBadRequest)
		return
	}
	issueID, err := positiveID(input.IssueID)
	if err != nil {
		http.Error(w, "invalid Issue ID", http.StatusBadRequest)
		return
	}
	result, err := writer.ChangeLabel(ctx, number, identity.IssueLabelChange{
		IssueID: issueID, LabelID: labelID, Revision: input.Revision, Selected: *input.Selected,
	})
	writeIssueEditResult(w, result, err)
}
