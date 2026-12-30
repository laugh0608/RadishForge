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

func TestIssueLabelSnapshot(t *testing.T) {
	issue := upstreamIssue{ID: 9007199254740993, Labels: json.RawMessage(`[{"id":2,"name":"outside"},{"id":1,"name":"local"}]`)}
	issue.Repository.ID = 5
	catalog := map[int64]labelInfo{1: {name: "local"}, 3: {name: "later"}}
	view, err := issue.labelView(catalog)
	if err != nil || view.IssueID != "9007199254740993" || len(view.Labels) != 3 ||
		!view.Labels[0].Selected || !view.Labels[0].Available || !view.Labels[1].Selected || view.Labels[1].Available || view.Labels[2].Selected {
		t.Fatalf("unexpected catalog and selection: %+v %v", view, err)
	}
	issue.Labels = json.RawMessage(`[{"id":1,"name":"local"},{"id":2,"name":"outside"}]`)
	reordered, err := issue.labelView(catalog)
	if err != nil || view.Revision != reordered.Revision {
		t.Fatal("upstream ordering changed the revision")
	}
	catalog[1] = labelInfo{name: "renamed"}
	if _, err := issue.labelView(catalog); err != errResourceChanged {
		t.Fatal("accepted conflicting names for the same ID")
	}
	issue.Labels = json.RawMessage(`[{"id":1,"name":"renamed"},{"id":2,"name":"outside"}]`)
	renamed, err := issue.labelView(catalog)
	if err != nil || view.Revision == renamed.Revision {
		t.Fatal("catalog change was invisible")
	}
	for _, raw := range []string{"", "{}", `[{"id":0,"name":"bad"}]`, `[{"id":2.5,"name":"bad"}]`, `[{"id":1,"name":"a"},{"id":1,"name":"a"}]`} {
		issue.Labels = json.RawMessage(raw)
		if _, err := issue.labelView(catalog); err == nil {
			t.Errorf("accepted invalid label data %q", raw)
		}
	}
	issue.Labels = json.RawMessage("null")
	empty, err := issue.labelView(nil)
	if err != nil || empty.Labels == nil || len(empty.Labels) != 0 {
		t.Fatal("explicit empty collection lost")
	}
}

func TestIssueLabelChangeProtocol(t *testing.T) {
	const one = `{"id":1,"name":"one"}`
	const two = `{"id":2,"name":"two"}`
	const both = `[` + one + `,` + two + `]`
	const onlyTwo = `[` + two + `]`
	for _, tc := range []struct {
		name  string
		after string
		want  string
	}{
		{"add", both, "saved"},
		{"remove", onlyTwo, "saved"},
		{"ignored", onlyTwo, "conflict"},
		{"other selection changed", `[` + one + `]`, "conflict"},
		{"write denied", both, "rejected"},
		{"replaced issue", both, "unconfirmed"},
		{"permission lost", both, "unconfirmed"},
		{"readback missing", "", "unconfirmed"},
		{"already selected", both, "unchanged"},
		{"stale selection", onlyTwo, "conflict"},
		{"not in catalog", onlyTwo, "conflict"},
		{"inherited removal", onlyTwo, "conflict"},
		{"exclusive inherited", onlyTwo, "conflict"},
		{"duplicate page", onlyTwo, ""},
		{"malformed catalog", onlyTwo, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const repo = "/api/v1/repos/owner/work"
			grant := new(stateTestGrant)
			grant.allowed.Store(true)
			var writes atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer synthetic-writer" {
					t.Error("missing user credentials")
				}
				switch r.Method + " " + r.URL.Path {
				case "GET " + repo + "/issues":
					writeIssueUnitProbe(t, w, r)
				case "GET " + repo, "GET /api/v1/repositories/9":
					io.WriteString(w, `{"id":9,"full_name":"owner/work","private":true,"has_issues":true}`)
				case "GET " + repo + "/labels":
					page := r.URL.Query().Get("page")
					switch {
					case tc.name == "malformed catalog":
						io.WriteString(w, "null")
					case page == "1":
						if tc.name == "exclusive inherited" {
							io.WriteString(w, `[{"id":1,"name":"priority/high","exclusive":true}]`)
						} else {
							io.WriteString(w, "["+one+"]")
						}
					case page == "2" && tc.name == "duplicate page":
						io.WriteString(w, "["+one+"]")
					case page == "2":
						io.WriteString(w, onlyTwo)
					case page == "3":
						io.WriteString(w, "[]")
					default:
						t.Error("unexpected catalog page")
					}
				case "POST " + repo + "/issues/3/labels", "DELETE " + repo + "/issues/3/labels/1":
					writes.Add(1)
					body, err := io.ReadAll(r.Body)
					if err != nil {
						t.Error(err)
					}
					if tc.name == "remove" {
						if r.Method != "DELETE" || len(body) != 0 {
							t.Error("must delete one label only")
						}
						w.WriteHeader(http.StatusNoContent)
						return
					}
					if r.Method != "POST" || string(body) != `{"labels":[1]}` {
						t.Error("must send a single integer ID")
					}
					if tc.name == "write denied" {
						w.WriteHeader(http.StatusForbidden)
					}
					if tc.name == "permission lost" {
						grant.allowed.Store(false)
					}
				case "GET " + repo + "/issues/3":
					if tc.after == "" {
						w.WriteHeader(http.StatusServiceUnavailable)
						return
					}
					id := 11
					if tc.name == "replaced issue" {
						id++
					}
					fmt.Fprintf(w, `{"id":%d,"number":3,"title":"title","state":"open","body":"","labels":%s,"repository":{"id":9}}`, id, tc.after)
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
			}))
			defer server.Close()
			auth := &resourceAuthorization{purpose: issueGrantPurpose, upstream: giteaOAuth{base: server.URL, client: server.Client()}}
			session := &RepositorySession{grants: resourceGrantService{Service: &Service{}, authorization: auth}}
			writer := IssueWriter{
				reader: repositoryReader{session: session, edit: &issueEditLock{tx: grant}, access: "synthetic-writer"},
				repo:   upstreamRepository{ID: 9, FullName: "owner/work"},
			}
			before := upstreamIssue{ID: 11, Number: 3, Labels: json.RawMessage(onlyTwo)}
			before.Repository.ID = 9
			if tc.name == "remove" || tc.name == "already selected" {
				before.Labels = json.RawMessage(both)
			}
			catalog := map[int64]labelInfo{1: {name: "one"}, 2: {name: "two"}}
			switch tc.name {
			case "exclusive inherited":
				before.Labels = json.RawMessage(`[{"id":7,"name":"priority/medium","exclusive":true}]`)
				catalog[1] = labelInfo{name: "priority/high", group: "priority"}
			case "inherited removal":
				before.Labels = json.RawMessage(`[{"id":7,"name":"one"}]`)
			}
			view, err := before.labelView(catalog)
			if err != nil {
				t.Fatal(err)
			}
			change := IssueLabelChange{IssueID: 11, LabelID: 1, Revision: view.Revision, Selected: tc.name != "remove"}
			wantWrites := int32(1)
			switch tc.name {
			case "stale selection":
				change.Revision = strings.Repeat("0", 64)
				wantWrites = 0
			case "not in catalog":
				change.LabelID = 99
				wantWrites = 0
			case "inherited removal":
				change.LabelID, change.Selected = 7, false
				wantWrites = 0
			case "exclusive inherited", "already selected", "duplicate page", "malformed catalog":
				wantWrites = 0
			}
			result, err := change.apply(t.Context(), writer, before)
			if (tc.name == "exclusive inherited" || tc.name == "inherited removal") && result.Reason != "label_unavailable" {
				t.Fatalf("unexpected reason for read-only label: %s", result.Reason)
			}
			if writes.Load() != wantWrites || result.Status != tc.want || (err != nil) != (tc.want == "") {
				t.Fatalf("writes=%d result=%+v err=%v", writes.Load(), result, err)
			}
			if (tc.want == "unconfirmed" || tc.want == "") && result.Current != nil {
				t.Fatal("returned unverified labels")
			}
		})
	}
}
