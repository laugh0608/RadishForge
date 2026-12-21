package events

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestBranchObservationUsesOnlyConfiguredReadScope(t *testing.T) {
	const credential = "synthetic-observer-token"
	sha := strings.Repeat("a", 40)
	for _, test := range []struct {
		name         string
		branch       string
		branchStatus int
		finalStatus  int // Zero when the branch response should stop the read.
		finalName    string
		failure      string
	}{
		{"live branch", "main", 200, 200, "owner/repo", ""},
		{"repository moved during read", "main", 200, 200, "owner/new", "repository_location_changed"},
		{"repository no longer visible after branch read", "main", 200, 404, "", "upstream_http_404"},
		{"private branch not visible", "main", 404, 0, "", "upstream_http_404"},
		{"different branch", "other", 200, 0, "", "upstream_invalid_branch"},
	} {
		t.Run(test.name, func(t *testing.T) {
			mux := http.NewServeMux()
			var repositoryCalls atomic.Int32
			mux.HandleFunc("GET /api/v1/repositories/49", func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "token "+credential {
					t.Error("repository request must use the scoped credential")
				}
				name := "owner/repo"
				if repositoryCalls.Add(1) > 1 && test.finalStatus != 0 {
					w.WriteHeader(test.finalStatus)
					name = test.finalName
				}
				_, _ = fmt.Fprintf(w, `{"id":49,"full_name":%q}`, name)
			})
			mux.HandleFunc("GET /api/v1/repos/owner/repo/branches/main", func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "token "+credential {
					t.Error("branch request must use the scoped credential")
				}
				w.WriteHeader(test.branchStatus)
				_, _ = fmt.Fprintf(w, `{"name":%q,"commit":{"id":%q}}`, test.branch, sha)
			})
			server := httptest.NewTLSServer(mux)
			defer server.Close()
			result := (upstream{source: source{origin: server.URL, repoID: 49, branch: "main"},
				client: server.Client(), token: credential}).read(t.Context())
			wantCalls := int32(1)
			if test.finalStatus != 0 {
				wantCalls++
			}
			if calls := repositoryCalls.Load(); calls != wantCalls {
				t.Fatalf("repository lookups = %d, want %d", calls, wantCalls)
			}
			if result.failure != test.failure || (test.failure == "" && result.sha != sha) ||
				(test.failure != "" && result.sha != "") {
				t.Fatalf("unexpected result %+v", result)
			}
		})
	}
}
