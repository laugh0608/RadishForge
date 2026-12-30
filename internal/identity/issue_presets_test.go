package identity

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestIssuePresetDigest(t *testing.T) {
	plain := IssueDraft{Title: " title ", Body: "one\r\ntwo"}
	if !plain.Normalize() || plain.PresetChecks() != nil || plain.Digest() != sha256.Sum256([]byte(`{"title":"title","body":"one\ntwo"}`)) {
		t.Fatal("legacy creation digest changed")
	}
	a, b := plain, plain
	a.LabelIDs = []int64{9007199254740993, 2}
	b.LabelIDs = []int64{2, 9007199254740993}
	a.AssigneeIDs = []int64{7, 3}
	b.AssigneeIDs = []int64{3, 7}
	if !a.Normalize() || !b.Normalize() || a.Digest() != b.Digest() || a.Digest() == plain.Digest() {
		t.Fatal("UUID must bind normalized sets and preserve large IDs")
	}
	a.MilestoneID = 5
	if a.Digest() == b.Digest() {
		t.Fatal("milestone change ignored")
	}
	for _, ids := range [][]int64{{}, {-1}, {0}, {1, 2, 1}, make([]int64, 51)} {
		if (&IssueDraft{Title: "title", LabelIDs: ids}).Normalize() || (&IssueDraft{Title: "title", AssigneeIDs: ids}).Normalize() {
			t.Errorf("accepted %v", ids)
		}
	}
}

func TestIssuePresetObservations(t *testing.T) {
	checks := IssueDraft{Title: "title", LabelIDs: []int64{2, 5}, MilestoneID: 9}.PresetChecks()
	for _, tc := range []struct{ labels, milestone, wantLabels, wantMilestone string }{
		{`[{"id":5,"name":"p/a","exclusive":true},{"id":2,"name":"p/b","exclusive":false}]`, `{"id":9}`, "applied", "applied"},
		{`[{"id":5,"name":"p/a","exclusive":true},{"id":2,"name":"p/b","exclusive":true}]`, `{"id":9}`, "unconfirmed", "applied"},
		{`[{"id":5,"name":"p/a"},{"id":2,"name":"p/b","exclusive":true}]`, `{"id":9}`, "unconfirmed", "applied"},
		{`[{"id":5},{"id":2}]`, `{"id":9}`, "unconfirmed", "applied"},
		{`[{"id":2}]`, `null`, "different", "different"},
		{`[{"id":2},{"id":5},{"id":9}]`, `{"id":7}`, "different", "different"},
		{`null`, `{}`, "different", "unconfirmed"},
		{`[{"id":2},{"id":2}]`, `{"id":0}`, "unconfirmed", "unconfirmed"},
		{"", "", "unconfirmed", "unconfirmed"},
	} {
		checks.observe(upstreamIssue{Labels: json.RawMessage(tc.labels), Milestone: json.RawMessage(tc.milestone)})
		if *checks.Result != (IssuePresetResult{Labels: tc.wantLabels, Milestone: tc.wantMilestone}) {
			t.Errorf("%+v: got %+v", tc, checks.Result)
		}
	}
}

func TestPresetCreationChecksActorAndReadsOnceByNumber(t *testing.T) {
	const path = "/api/v1/repos/owner/work"
	for _, name := range []string{
		"writer", "reader", "reused login", "organization", "other repository", "invalid candidate",
		"changed body", "wrong author", "PR", "partial", "unit revoked before creation", "unit revoked during confirmation",
	} {
		t.Run(name, func(t *testing.T) {
			grant := new(stateTestGrant)
			grant.allowed.Store(true)
			var writes atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer synthetic-writer" {
					t.Error("expected current actor")
				}
				switch r.Method + " " + r.URL.Path {
				case "GET " + path + "/assignees":
					io.WriteString(w, `[{"id":3,"login":"sam"},{"id":5,"login":"alex"}]`)
				case "GET " + path + "/collaborators/sam/permission":
					actor, role := 3, "write"
					if name == "reader" {
						role = "read"
					}
					if name == "reused login" {
						actor = 6
					}
					fmt.Fprintf(w, `{"permission":%q,"user":{"id":%d,"login":"sam"}}`, role, actor)
				case "GET " + path + "/issues":
					if name == "unit revoked before creation" || (name == "unit revoked during confirmation" && writes.Load() > 0) {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					if name == "writer" && writes.Load() == 0 {
						// A repository with no Issues yet must accept its first one.
						io.WriteString(w, "[]")
						return
					}
					writeIssueUnitProbe(t, w, r)
				case "GET " + path, "GET /api/v1/repositories/9":
					id := 9
					if name == "other repository" {
						id++
					}
					fmt.Fprintf(w, `{"id":%d,"full_name":"owner/work","private":true,"owner":{"type":"User"},"has_issues":true}`, id)
				case "POST " + path + "/issues":
					writes.Add(1)
					data, err := io.ReadAll(r.Body)
					if err != nil || string(data) != `{"title":"draft","body":"text","assignees":["alex"]}` {
						t.Errorf("unexpected creation %s", data)
					}
					w.WriteHeader(http.StatusCreated)
					io.WriteString(w, `{"number":7,"repository":{"id":9},"user":{"id":3}}`)
				case "GET " + path + "/issues/7":
					actor, body, users, pr := 3, "text", `[{"id":5}]`, "null"
					switch name {
					case "changed body":
						body = "edited"
					case "wrong author":
						actor = 4
					case "PR":
						pr = "{}"
					case "partial":
						users = `[{"id":8,"login":"alex"}]`
					}
					fmt.Fprintf(w, `{"number":7,"title":"draft","body":%q,"repository":{"id":9},"user":{"id":%d},"assignees":%s,"pull_request":%s}`, body, actor, users, pr)
				default:
					t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
				}
			}))
			defer server.Close()
			auth := &resourceAuthorization{purpose: issueGrantPurpose, upstream: giteaOAuth{base: server.URL, client: server.Client()}}
			session := &RepositorySession{owner: resourcePrincipal{userID: "3"}, grants: resourceGrantService{Service: &Service{}, authorization: auth}}
			writer := IssueWriter{reader: repositoryReader{session: session, edit: &issueEditLock{tx: grant}, access: "synthetic-writer"}, repo: upstreamRepository{ID: 9, FullName: "owner/work"}}
			writer.repo.Owner.Type = "User"
			draft := IssueDraft{Title: "draft", Body: "text", AssigneeIDs: []int64{5}}
			if name == "organization" {
				writer.repo.Owner.Type = "Organization"
			}
			if name == "invalid candidate" {
				draft.AssigneeIDs = []int64{12}
			}
			number, err := writer.Create(t.Context(), draft)
			switch name {
			case "reader", "reused login", "organization", "other repository", "invalid candidate", "unit revoked before creation":
				if err == nil || number != 0 || writes.Load() != 0 {
					t.Fatal("preflight did not block the write")
				}
				return
			}
			if number != 7 || err != nil || writes.Load() != 1 {
				t.Fatalf("number=%d writes=%d err=%v", number, writes.Load(), err)
			}
			checks := draft.PresetChecks()
			err = writer.Confirm(t.Context(), number, draft.Digest(), checks)
			switch name {
			case "unit revoked during confirmation":
				if !errors.Is(err, ErrRepositoryUnavailable) || checks.Result != nil || writes.Load() != 1 {
					t.Fatal("must not acknowledge presets or repeat a write after losing Issue access")
				}
			case "wrong author", "changed body", "PR":
				if !errors.Is(err, ErrIssueWriteUnknown) || checks.Result != nil {
					t.Fatal("unexpected classification for an unverified Issue")
				}
			default:
				want := "applied"
				if name == "partial" {
					want = "different"
				}
				if err != nil || checks.Result == nil || checks.Result.Assignees != want {
					t.Fatalf("result=%+v err=%v", checks.Result, err)
				}
			}
		})
	}
}
