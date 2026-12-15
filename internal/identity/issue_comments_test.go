package identity

import "testing"

func TestCommentReadbackBelongsToExactIssue(t *testing.T) {
	body := "same body can appear on many Issues"
	const issueURL = "https://forge.example/ordinary/repo/issues/11"
	comment := upstreamComment{ID: 101, IssueURL: issueURL, Body: &body}
	if !comment.matchesIssue(issueURL) {
		t.Fatal("exact Issue comment should match")
	}
	if comment.matchesIssue("https://forge.example/ordinary/repo/issues/1") {
		t.Fatal("same body on another Issue must not confirm the request")
	}
	if comment.matchesIssue("https://other.example/ordinary/repo/issues/11") {
		t.Fatal("same path on another instance must not confirm the request")
	}
	comment.PullURL = "https://forge.example/ordinary/repo/pulls/11"
	if comment.matchesIssue(issueURL) {
		t.Fatal("a pull request comment must not be accepted as an Issue comment")
	}
}

func TestCommentDraftKeepsOriginalText(t *testing.T) {
	draft := IssueCommentDraft{Body: "  **正文**\r\n<b>原样</b> "}
	if !draft.Normalize() || draft.Body != "  **正文**\n<b>原样</b> " {
		t.Fatalf("comment markdown or significant whitespace changed: %q", draft.Body)
	}
	draft.Body = " \n "
	if draft.Normalize() {
		t.Fatal("whitespace-only comment should be rejected")
	}
}
