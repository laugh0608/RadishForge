package identity

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestIssueMilestoneSnapshot(t *testing.T) {
	issue := upstreamIssue{ID: 42, Milestone: json.RawMessage("null")}
	issue.Repository.ID = 13
	empty, err := issue.milestoneView(nil)
	if err != nil || empty.MilestoneID != nil || empty.Milestones == nil {
		t.Fatal("explicitly unassigned and empty catalog must be distinguishable from a read failure")
	}
	const id = 9007199254740993
	catalog := map[int64]upstreamMilestone{
		id: {ID: id, Title: "Alpha", State: "closed"},
		1:  {ID: 1, Title: "Beta", State: "open"},
	}
	unassigned, err := issue.milestoneView(catalog)
	if err != nil || unassigned.Revision == empty.Revision {
		t.Fatal("directory change missed")
	}
	issue.Milestone = json.RawMessage(`{"id":9007199254740993,"state":"closed","title":"Alpha"}`)
	view, err := issue.milestoneView(catalog)
	if err != nil || view.MilestoneID == nil || *view.MilestoneID != "9007199254740993" || len(view.Milestones) != 2 ||
		view.Milestones[0].ID != "1" || view.Milestones[1].State != "closed" || view.Revision == unassigned.Revision {
		t.Fatalf("closed selection or ID lost: %+v %v", view, err)
	}
	for _, raw := range []string{"", "{}", "[]", `{"id":1.1}`, `{"id":0}`, `{"id":2,"state":"open","title":"missing"}`,
		`{"id":1,"state":"closed","title":"Beta"}`, `{"id":1,"state":"open","title":"renamed"}`} {
		issue.Milestone = json.RawMessage(raw)
		if _, err := issue.milestoneView(catalog); err == nil {
			t.Errorf("accepted unverifiable milestone %q", raw)
		}
	}
}

func TestIssueMilestoneChange(t *testing.T) {
	const first = `{"id":1,"title":"one","state":"open"}`
	const second = `{"id":2,"title":"two","state":"closed"}`
	const unset = "null"
	for _, tc := range []struct {
		name, before string
		target       int64
		after        string
		writes       int32
		want         string
	}{
		{"assign", unset, 1, first, 1, "saved"},
		{"replace", first, 2, second, 1, "saved"},
		{"clear", second, 0, unset, 1, "saved"},
		{"no change", second, 2, second, 0, "unchanged"},
		{"already empty", unset, 0, unset, 0, "unchanged"},
		{"missing id", first, 8, first, 0, "conflict"},
		{"stale", first, 0, first, 0, "conflict"},
		{"issue replaced before", first, 2, first, 0, "conflict"},
		{"changed during pagination", first, 0, second, 0, "conflict"},
		{"duplicate page", first, 0, first, 0, ""},
		{"malformed directory", first, 0, first, 0, ""},
		{"unknown state", first, 0, first, 0, ""},
		{"ignored", first, 0, first, 1, "conflict"},
		{"concurrent edit", first, 0, second, 1, "conflict"},
		{"rejected", first, 0, first, 1, "rejected"},
		{"permission lost", first, 0, unset, 1, "unconfirmed"},
		{"replaced after", first, 0, unset, 1, "unconfirmed"},
		{"read failure", first, 0, "", 1, "unconfirmed"},
		{"server failure", first, 0, first, 1, "unconfirmed"},
		{"observed after failure", first, 0, unset, 1, "observed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const repo = "/api/v1/repos/owner/work"
			grant := new(stateTestGrant)
			grant.allowed.Store(true)
			var writes atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer synthetic-writer" {
					t.Error("missing user grant")
				}
				switch r.Method + " " + r.URL.Path {
				case "GET " + repo + "/issues":
					writeIssueUnitProbe(t, w, r)
				case "GET " + repo, "GET /api/v1/repositories/9":
					io.WriteString(w, `{"id":9,"full_name":"owner/work","private":true,"has_issues":true}`)
				case "GET " + repo + "/milestones":
					q := r.URL.Query()
					if q.Get("state") != "all" || q.Get("limit") != "50" {
						t.Error("incomplete directory query")
					}
					switch q.Get("page") {
					case "1":
						io.WriteString(w, "["+first+"]")
					case "2":
						switch tc.name {
						case "duplicate page":
							io.WriteString(w, "["+first+"]")
						case "malformed directory":
							io.WriteString(w, "null")
						case "unknown state":
							io.WriteString(w, `[{"id":2,"title":"two","state":"unknown"}]`)
						default:
							io.WriteString(w, "["+second+"]")
						}
					case "3":
						io.WriteString(w, "[]")
					default:
						t.Error("unexpected catalog page")
					}
				case "GET " + repo + "/issues/3":
					current, id := tc.before, 11
					if writes.Load() > 0 || tc.name == "changed during pagination" {
						current = tc.after
						if tc.name == "replaced after" {
							id++
						}
					}
					if current == "" {
						w.WriteHeader(http.StatusServiceUnavailable)
						return
					}
					fmt.Fprintf(w, `{"id":%d,"number":3,"title":"test","state":"open","body":"","milestone":%s,"repository":{"id":9}}`, id, current)
				case "PATCH " + repo + "/issues/3":
					writes.Add(1)
					body, err := io.ReadAll(r.Body)
					if err != nil || string(body) != fmt.Sprintf(`{"milestone":%d}`, tc.target) {
						t.Error("must patch only the integer milestone field, including zero")
					}
					if tc.name == "permission lost" {
						grant.allowed.Store(false)
					}
					switch tc.name {
					case "server failure", "observed after failure":
						w.WriteHeader(http.StatusInternalServerError)
					case "rejected":
						w.WriteHeader(http.StatusForbidden)
					default:
						w.WriteHeader(http.StatusCreated)
					}
				default:
					t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
				}
			}))
			defer server.Close()
			auth := &resourceAuthorization{purpose: issueGrantPurpose, upstream: giteaOAuth{base: server.URL, client: server.Client()}}
			session := &RepositorySession{grants: resourceGrantService{Service: &Service{}, authorization: auth}}
			writer := IssueWriter{
				reader: repositoryReader{session: session, edit: &issueEditLock{tx: grant}, access: "synthetic-writer"},
				repo:   upstreamRepository{ID: 9, FullName: "owner/work"},
			}
			before := upstreamIssue{ID: 11, Number: 3, Milestone: json.RawMessage(tc.before)}
			before.Repository.ID = 9
			view, err := before.milestoneView(map[int64]upstreamMilestone{
				1: {ID: 1, Title: "one", State: "open"}, 2: {ID: 2, Title: "two", State: "closed"},
			})
			if err != nil {
				t.Fatal(err)
			}
			change := IssueMilestoneChange{IssueID: 11, MilestoneID: tc.target, Revision: view.Revision}
			if tc.name == "stale" {
				change.Revision = strings.Repeat("0", 64)
			}
			if tc.name == "issue replaced before" {
				change.IssueID++
			}
			result, err := change.apply(t.Context(), writer, before)
			if writes.Load() != tc.writes || result.Status != tc.want || (err != nil) != (tc.want == "") {
				t.Fatalf("writes=%d result=%+v err=%v", writes.Load(), result, err)
			}
			if (tc.name == "replaced after" || tc.name == "permission lost" || tc.name == "read failure") && result.Current != nil {
				t.Fatal("unverified read exposed")
			}
		})
	}
}
