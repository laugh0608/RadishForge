package identity

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
)

func TestIssuePresetLabelCreation(t *testing.T) {
	const path = "/api/v1/repos/owner/work"
	const high = `{"id":1,"name":"priority/high","exclusive":true}`
	const low = `{"id":2,"name":"priority/low","exclusive":true}`
	const mid = `{"id":2,"name":"priority/mid","exclusive":false}`
	const big = `{"id":2,"name":"size/big","exclusive":true}`
	const red = `{"id":1,"name":"area/ui/red","exclusive":true}`
	const green = `{"id":2,"name":"area/ui/green","exclusive":true}`
	const plain = `{"id":1,"name":"priority/other","exclusive":false}`
	for _, tc := range []struct {
		name, first, second, changed string
		wantErr                      error
	}{
		{"same group", high, low, "", ErrIssuePresetCandidate},
		{"same nested group", red, green, "", ErrIssuePresetCandidate},
		{"different nested groups", red, `{"id":2,"name":"area/data/green","exclusive":true}`, "", nil},
		{"different groups", high, big, "", nil},
		{"only one exclusive", high, mid, "", nil},
		{"neither exclusive", plain, mid, "", nil},
		{"unscoped", `{"id":1,"name":"plain","exclusive":true}`, big, "", nil},
		{"became exclusive", high, mid, low, ErrIssuePresetCandidate},
		{"same name new flag", plain, low, `{"id":2,"name":"priority/low","exclusive":false}`, ErrIssuePresetCandidate},
		{"renamed", high, big, `{"id":2,"name":"size/new","exclusive":true}`, ErrIssuePresetCandidate},
		{"recreated", high, big, `{"id":3,"name":"size/big","exclusive":true}`, ErrIssuePresetCandidate},
		{"incomplete", high, big, `{"id":2,"name":"size/big"}`, errProviderUnavailable},
		{"lost grant", high, big, "", errResourceChanged},
	} {
		t.Run(tc.name, func(t *testing.T) {
			grant := new(stateTestGrant)
			grant.allowed.Store(true)
			var writes, reads atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method + " " + r.URL.Path {
				case "GET " + path + "/labels":
					// The second selected ID may be on a different, server-clamped page.
					switch r.URL.Query().Get("page") {
					case "1":
						reads.Add(1)
						io.WriteString(w, "["+tc.first+"]")
					case "2":
						row := tc.second
						if reads.Load() > 1 && tc.changed != "" {
							row = tc.changed
						}
						io.WriteString(w, "["+row+"]")
					default:
						if reads.Load() > 1 && tc.name == "lost grant" {
							grant.allowed.Store(false)
						}
						io.WriteString(w, "[]")
					}
				case "GET " + path + "/assignees":
					io.WriteString(w, `[{"id":3,"login":"sam"}]`)
				case "GET " + path + "/collaborators/sam/permission":
					io.WriteString(w, `{"permission":"write","user":{"id":3,"login":"sam"}}`)
				case "GET " + path:
					io.WriteString(w, `{"id":9,"full_name":"owner/work","private":true,"owner":{"type":"User"},"has_issues":true}`)
				case "GET " + path + "/issues":
					writeIssueUnitProbe(t, w, r)
				case "POST " + path + "/issues":
					writes.Add(1)
					var payload struct{ Labels []int64 }
					if json.NewDecoder(r.Body).Decode(&payload) != nil || !slices.Equal(payload.Labels, []int64{1, 2}) {
						t.Error("creation must preserve both selected IDs")
					}
					w.WriteHeader(http.StatusCreated)
					io.WriteString(w, `{"number":7,"repository":{"id":9},"user":{"id":3}}`)
				default:
					t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
				}
			}))
			defer server.Close()
			auth := &resourceAuthorization{purpose: issueGrantPurpose, upstream: giteaOAuth{base: server.URL, client: server.Client()}}
			session := &RepositorySession{owner: resourcePrincipal{userID: "3"}, grants: resourceGrantService{Service: &Service{}, authorization: auth}}
			writer := IssueWriter{reader: repositoryReader{session: session, edit: &issueEditLock{tx: grant}}, repo: upstreamRepository{ID: 9, FullName: "owner/work"}}
			writer.repo.Owner.Type = "User"
			number, err := writer.Create(t.Context(), IssueDraft{Title: "draft", LabelIDs: []int64{2, 1}})
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) || writes.Load() != 0 || number != 0 {
					t.Fatalf("want %v before creation, got %v, writes=%d number=%d", tc.wantErr, err, writes.Load(), number)
				}
			} else if err != nil || writes.Load() != 1 || number != 7 || reads.Load() != 2 {
				t.Fatalf("err=%v writes=%d number=%d reads=%d", err, writes.Load(), number, reads.Load())
			}
		})
	}
}

func TestIssuePresetLabelReadback(t *testing.T) {
	const group = `{"id":1,"name":"priority/high","exclusive":true}`
	const ordinary = `{"id":2,"name":"priority/mid","exclusive":false}`
	const sibling = `{"id":3,"name":"priority/low","exclusive":true}`
	for _, tc := range []struct {
		ids    []int64
		labels string
		want   string
	}{
		{nil, "[" + group + "," + sibling + "]", ""},
		{[]int64{1}, `[{"id":1}]`, "applied"},
		{[]int64{1, 2, 3}, "[" + sibling + "," + ordinary + "," + group + "]", "unconfirmed"},
		{[]int64{1, 2, 3}, "[" + ordinary + "," + group + "]", "different"},
		{[]int64{1, 2}, "[" + group + "," + sibling + "]", "different"},
	} {
		checks := IssueDraft{Title: "draft", LabelIDs: tc.ids, AssigneeIDs: []int64{5, 6}}.PresetChecks()
		checks.observe(upstreamIssue{Labels: json.RawMessage(tc.labels), Assignees: json.RawMessage(`[{"id":6},{"id":5}]`)})
		if checks.Result.Labels != tc.want || checks.Result.Assignees != "applied" {
			t.Errorf("input=%v labels=%s result=%+v", tc.ids, tc.labels, checks.Result)
		}
	}
}
