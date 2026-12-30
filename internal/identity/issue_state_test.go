package identity

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestIssueStateRequiresAnExplicitTransition(t *testing.T) {
	for _, input := range []IssueStateChange{
		{0, "open", "closed"}, {1, "", "closed"}, {1, "open", "open"},
		{1, "open", "close"}, {1, "closed", "reopen"}, {1, "all", "closed"},
	} {
		if _, err := (IssueWriter{}).ChangeState(t.Context(), 1, input); !errors.Is(err, ErrRepositoryInput) {
			t.Fatalf("accepted invalid change %+v", input)
		}
	}
}

func TestIssueStatePreservesIdentityAndContent(t *testing.T) {
	const id = 9007199254740993
	version := int64(5)
	body := "another user's edit"
	before := upstreamIssue{ID: id, Number: 7, Title: "current", Body: &body, ContentVersion: &version, State: "open"}
	closeIssue := IssueStateChange{id, "open", "closed"}
	payload, err := closeIssue.prepare(before)
	if err != nil || string(payload) != `{"state":"closed"}` {
		t.Fatalf("expected state-only close, got %s, %v", payload, err)
	}
	before.State = "closed"
	if data, err := closeIssue.prepare(before); err != nil || data != nil {
		t.Fatal("an already closed Issue must not be patched")
	}
	reopen := IssueStateChange{id, "closed", "open"}
	if data, err := reopen.prepare(before); err != nil || string(data) != `{"state":"open"}` {
		t.Fatalf("expected state-only reopen, got %s, %v", data, err)
	}
	before.ID++
	for _, change := range []IssueStateChange{closeIssue, reopen} {
		result, err := change.apply(t.Context(), IssueWriter{}, before)
		if err != nil || result.Status != "conflict" || result.Current != nil {
			t.Fatal("another Issue at this number must never count as the requested target")
		}
	}
}

func TestIssueStateReconcilesObservedState(t *testing.T) {
	open := &IssueDetail{IssueSummary: IssueSummary{State: "open"}}
	closed := &IssueDetail{IssueSummary: IssueSummary{State: "closed"}}
	for _, tc := range []struct {
		name    string
		code    int
		reason  string
		current *IssueDetail
		want    string
	}{
		{"accepted and confirmed", http.StatusCreated, "", closed, "saved"},
		{"accepted without readback", http.StatusCreated, "", nil, "unconfirmed"},
		{"changed before readback", http.StatusCreated, "", open, "conflict"},
		{"stale after conflict", http.StatusConflict, "upstream_conflict", open, "conflict"},
		{"response lost", 0, "timeout", closed, "observed"},
		{"body truncated", http.StatusCreated, "response_error", closed, "observed"},
		{"still in flight", 0, "timeout", open, "unconfirmed"},
		{"read failed after timeout", 0, "timeout", nil, "unconfirmed"},
		{"upstream error", http.StatusInternalServerError, "upstream_error", closed, "observed"},
		{"denied despite matching state", http.StatusForbidden, "denied", closed, "rejected"},
		{"permission lost", http.StatusUnauthorized, "denied", nil, "rejected"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := IssueEditResult{UpstreamStatus: tc.code, Reason: tc.reason, Current: tc.current}
			(IssueStateChange{1, "open", "closed"}).reconcile(&result)
			if result.Status != tc.want || tc.reason != "" && result.Reason != tc.reason {
				t.Fatalf("got %+v, want %s and original cause", result, tc.want)
			}
		})
	}
}

// The protocol test starts inside the edit lock. Only grant checks use this stub.
type stateTestGrant struct {
	pgx.Tx
	allowed atomic.Bool
}

func (g *stateTestGrant) QueryRow(context.Context, string, ...any) pgx.Row { return g }
func (g *stateTestGrant) Scan(values ...any) error {
	*values[0].(*bool) = g.allowed.Load()
	return nil
}

func TestIssueStatePatchReadback(t *testing.T) {
	for _, tc := range []struct {
		name     string
		readback string
		allowed  bool
		want     string
	}{
		{"confirmed", `"id":11`, true, "saved"},
		{"replaced issue", `"id":12`, true, "unconfirmed"},
		{"PR number", `"id":11,"pull_request":{}`, true, "unconfirmed"},
		{"lost grant after write", `"id":11`, false, "unconfirmed"},
		{"lost issue unit during readback", `"id":11`, true, "unconfirmed"},
		{"lost grant during readback", `"id":11`, true, "unconfirmed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			grant := new(stateTestGrant)
			grant.allowed.Store(true)
			var patches atomic.Int32
			const repo = "/api/v1/repos/owner/project"
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !grant.allowed.Load() {
					t.Error("issued another upstream request after grant loss")
				}
				if r.Header.Get("Authorization") != "Bearer synthetic-writer" {
					t.Error("missing user token")
				}
				switch r.Method + " " + r.URL.Path {
				case "GET " + repo + "/issues":
					if tc.name == "lost issue unit during readback" && patches.Load() > 0 {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					writeIssueUnitProbe(t, w, r)
				case "GET " + repo, "GET /api/v1/repositories/9":
					io.WriteString(w, `{"id":9,"full_name":"owner/project","private":true,"has_issues":true}`)
				case "PATCH " + repo + "/issues/3":
					patches.Add(1)
					body, err := io.ReadAll(r.Body)
					if err != nil || string(body) != `{"state":"closed"}` {
						t.Error("expected exactly one state field")
					}
					grant.allowed.Store(tc.allowed)
					w.WriteHeader(http.StatusCreated)
				case "GET " + repo + "/issues/3":
					if tc.name == "lost grant during readback" {
						grant.allowed.Store(false)
					}
					fmt.Fprintf(w, `{%s,"number":3,"title":"new title","body":"","state":"closed","repository":{"id":9}}`, tc.readback)
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			auth := &resourceAuthorization{purpose: issueGrantPurpose, upstream: giteaOAuth{base: server.URL, client: server.Client()}}
			session := &RepositorySession{grants: resourceGrantService{Service: &Service{}, authorization: auth}}
			writer := IssueWriter{
				reader: repositoryReader{session: session, edit: &issueEditLock{tx: grant}, access: "synthetic-writer"},
				repo:   upstreamRepository{ID: 9, FullName: "owner/project"},
			}
			change := IssueStateChange{11, "open", "closed"}
			result, err := change.apply(t.Context(), writer, upstreamIssue{ID: 11, Number: 3, State: "open"})
			if err != nil || patches.Load() != 1 || result.Status != tc.want {
				t.Fatalf("patches=%d, result=%+v, err=%v", patches.Load(), result, err)
			}
			if tc.want == "saved" {
				if result.Current == nil || result.Current.IssueID != "11" || result.Current.Title != "new title" {
					t.Fatalf("expected fresh detail without requiring a body version: %+v", result)
				}
			} else if result.Current != nil {
				t.Fatal("unverified Issue details leaked into the response")
			}
		})
	}
}
