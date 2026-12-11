package identity

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestIssueEditRevisionAndChangedFields(t *testing.T) {
	version := int64(0)
	body := "original"
	before := upstreamIssue{ID: 9, Number: 2, Title: "existing", Body: &body, ContentVersion: &version}
	before.Repository.ID = 6
	revision := before.editRevision()
	if len(revision) != 64 {
		t.Fatal("a new Issue at body version zero must have an edit revision")
	}
	other := before
	other.Title = "externally changed"
	if other.editRevision() == revision {
		t.Fatal("title-only changes must invalidate the workbench snapshot")
	}
	empty := ""
	edit := IssueEdit{Revision: revision, Body: &empty}
	if !edit.normalize() {
		t.Fatal("an empty requested body must clear existing content")
	}
	data, err := json.Marshal(edit.patch(before))
	if err != nil || string(data) != `{"body":"","content_version":0}` {
		t.Fatalf("expected body-only PATCH with explicit version zero, got %s (%v)", data, err)
	}
	title := "new title"
	data, err = json.Marshal((IssueEdit{Title: &title}).patch(before))
	if err != nil || string(data) != `{"title":"new title"}` {
		t.Fatalf("title-only edit must leave the existing body alone, got %s (%v)", data, err)
	}
}

func TestIssueEditReconcilesReadback(t *testing.T) {
	title, body := "new title", "new text"
	patch := issuePatch{Title: &title, Body: &body}
	for _, test := range []struct {
		name string
		http int
		now  *IssueDetail
		want string
	}{
		{"accepted but unreadable", http.StatusCreated, nil, "unconfirmed"},
		{"denied despite matching values", http.StatusForbidden, &IssueDetail{IssueSummary: IssueSummary{Title: title}, Body: body}, "rejected"},
		{"server error after partial edit", http.StatusInternalServerError, &IssueDetail{IssueSummary: IssueSummary{Title: title}, Body: "old text"}, "partial"},
		{"timeout after write", 0, &IssueDetail{IssueSummary: IssueSummary{Title: title}, Body: body}, "observed"},
		{"409 and different values", http.StatusConflict, &IssueDetail{IssueSummary: IssueSummary{Title: "someone else"}, Body: "old text"}, "conflict"},
		{"accepted and reconciled", http.StatusCreated, &IssueDetail{IssueSummary: IssueSummary{Title: title}, Body: body}, "saved"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := patch.outcome(test.http, test.now); got != test.want {
				t.Fatalf("outcome = %s, want %s", got, test.want)
			}
		})
	}
}
