package identity

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestIssueAssigneeDirectory(t *testing.T) {
	const largeID = 9007199254740993
	issue := upstreamIssue{ID: 11, Assignees: json.RawMessage(`[{"id":4,"login":"former"}]`)}
	issue.Repository.ID = 9
	alex := upstreamAssignee{largeID, "alex"}
	sam := upstreamAssignee{3, "sam"}
	view, err := issue.assigneeView([]upstreamAssignee{sam, alex})
	if err != nil || len(view.Assignees) != 3 || view.Assignees[0].ID != "9007199254740993" ||
		!view.Assignees[0].Available || view.Assignees[1].Available || !view.Assignees[1].Assigned {
		t.Fatalf("unexpected assignment view %+v, %v", view, err)
	}
	reordered, err := issue.assigneeView([]upstreamAssignee{alex, sam})
	if err != nil || reordered.Revision != view.Revision {
		t.Fatal("directory ordering must not invalidate the view")
	}
	renamed, err := issue.assigneeView([]upstreamAssignee{{largeID, "renamed"}, sam})
	if err != nil || renamed.Revision == view.Revision {
		t.Fatal("a renamed user must invalidate the old view")
	}
	for _, rows := range [][]upstreamAssignee{nil, {alex, alex}, {alex, {2, "ALEX"}}, {{0, "test"}}, {{1, " "}}, {{4, "different"}}} {
		if _, err := issue.assigneeView(rows); err == nil {
			t.Errorf("invalid or ambiguous directory accepted: %+v", rows)
		}
	}
	for _, raw := range []string{"", "{}", `[{"id":2,"login":"alex"}]`, `[{"id":4,"login":"x"},{"id":4,"login":"x"}]`} {
		issue.Assignees = json.RawMessage(raw)
		if _, err := issue.assigneeView([]upstreamAssignee{alex}); err == nil {
			t.Errorf("invalid assignment accepted: %q", raw)
		}
	}
	issue.Assignees = json.RawMessage("null")
	empty, err := issue.assigneeView([]upstreamAssignee{})
	if err != nil || empty.Assignees == nil || len(empty.Assignees) > 0 {
		t.Fatal("empty directory not preserved")
	}
}

func TestIssueAssigneeChange(t *testing.T) {
	const sam = `{"id":3,"login":"sam"}`
	const alex = `{"id":5,"login":"alex"}`
	const both = `[` + sam + `,` + alex + `]`
	const onlySam = `[` + sam + `]`
	for _, tc := range []struct {
		name       string
		after      string
		status     string
		wantWrites int32
	}{
		{"add", both, "saved", 1},
		{"remove", onlySam, "saved", 1},
		{"repeated", both, "unchanged", 0},
		{"not eligible", onlySam, "conflict", 0},
		{"renamed", onlySam, "conflict", 0},
		{"wrong issue", onlySam, "conflict", 0},
		{"ignored", onlySam, "conflict", 1},
		{"other user removed", `[` + alex + `]`, "conflict", 1},
		{"login reused", `[` + sam + `,{"id":6,"login":"alex"}]`, "conflict", 1},
		{"forbidden", both, "rejected", 1},
		{"lost grant", both, "unconfirmed", 1},
		{"issue replaced", both, "unconfirmed", 1},
		{"read failed", "", "unconfirmed", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const repo = "/api/v1/repos/owner/work"
			grant := new(stateTestGrant)
			grant.allowed.Store(true)
			var writes atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer synthetic-writer" {
					t.Error("expected current user authorization")
				}
				switch r.Method + " " + r.URL.Path {
				case "GET " + repo + "/issues":
					writeIssueUnitProbe(t, w, r)
				case "GET " + repo, "GET /api/v1/repositories/9":
					io.WriteString(w, `{"id":9,"full_name":"owner/work","private":true,"has_issues":true}`)
				case "GET " + repo + "/assignees":
					switch {
					case tc.name == "renamed":
						io.WriteString(w, `[`+sam+`,{"id":5,"login":"new-alex"}]`)
					case tc.name == "not eligible":
						io.WriteString(w, onlySam)
					case tc.name == "login reused" && writes.Load() > 0:
						io.WriteString(w, tc.after)
					default:
						io.WriteString(w, both)
					}
				case "POST " + repo + "/issues/7/assignees", "DELETE " + repo + "/issues/7/assignees":
					writes.Add(1)
					body, err := io.ReadAll(r.Body)
					if err != nil || string(body) != `{"assignees":["alex"]}` || (r.Method == "DELETE") != (tc.name == "remove") {
						t.Error("expected a single directory login, including on DELETE")
					}
					if tc.name == "lost grant" {
						grant.allowed.Store(false)
					}
					if tc.name == "forbidden" {
						w.WriteHeader(http.StatusForbidden)
						return
					}
					if r.Method == "POST" {
						w.WriteHeader(http.StatusCreated)
					}
				case "GET " + repo + "/issues/7":
					if tc.after == "" {
						w.WriteHeader(http.StatusServiceUnavailable)
						return
					}
					id := 11
					if tc.name == "issue replaced" {
						id++
					}
					fmt.Fprintf(w, `{"id":%d,"number":7,"state":"open","title":"title","body":"","repository":{"id":9},"assignees":%s}`, id, tc.after)
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
			}))
			defer server.Close()
			auth := &resourceAuthorization{purpose: issueGrantPurpose, upstream: giteaOAuth{base: server.URL, client: server.Client()}}
			session := &RepositorySession{grants: resourceGrantService{Service: &Service{}, authorization: auth}}
			writer := IssueWriter{reader: repositoryReader{session: session, edit: &issueEditLock{tx: grant}, access: "synthetic-writer"}, repo: upstreamRepository{ID: 9, FullName: "owner/work"}}
			before := upstreamIssue{ID: 11, Number: 7, Assignees: json.RawMessage(onlySam)}
			before.Repository.ID = 9
			if tc.name == "remove" || tc.name == "repeated" {
				before.Assignees = json.RawMessage(both)
			}
			view, err := before.assigneeView([]upstreamAssignee{{5, "alex"}, {3, "sam"}})
			if err != nil {
				t.Fatal(err)
			}
			change := IssueAssigneeChange{IssueID: 11, UserID: 5, Revision: view.Revision, Assigned: tc.name != "remove"}
			if tc.name == "wrong issue" {
				change.IssueID++
			}
			result, err := change.apply(t.Context(), writer, before)
			if err != nil || result.Status != tc.status || writes.Load() != tc.wantWrites {
				t.Fatalf("writes=%d result=%+v err=%v", writes.Load(), result, err)
			}
			if (tc.status == "unconfirmed" || tc.name == "wrong issue") && result.Current != nil {
				t.Fatal("unverified data returned")
			}
			if tc.status == "saved" && (result.Current == nil || result.Current.Assignees[0].Assigned != change.Assigned || !result.Current.Assignees[1].Assigned) {
				t.Fatal("unexpected final set")
			}
		})
	}
}
