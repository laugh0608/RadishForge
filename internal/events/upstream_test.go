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
		name      string
		branch    string
		status    int
		finalName string
		failure   string
	}{
		{"live branch", "main", 200, "owner/repo", ""},
		{"repository moved during read", "main", 200, "owner/new", "repository_location_changed"},
		{"private branch not visible", "main", 404, "owner/repo", "upstream_http_404"},
		{"different branch", "other", 200, "owner/repo", "upstream_invalid_branch"},
	} {
		t.Run(test.name, func(t *testing.T) {
			mux := http.NewServeMux()
			var repositoryCalls atomic.Int32
			mux.HandleFunc("GET /api/v1/repositories/49", func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "token "+credential {
					t.Error("repository request must use the scoped credential")
				}
				name := "owner/repo"
				if repositoryCalls.Add(1) > 1 {
					name = test.finalName
				}
				_, _ = fmt.Fprintf(w, `{"id":49,"full_name":%q}`, name)
			})
			mux.HandleFunc("GET /api/v1/repos/owner/repo/branches/main", func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "token "+credential {
					t.Error("branch request must use the scoped credential")
				}
				w.WriteHeader(test.status)
				_, _ = fmt.Fprintf(w, `{"name":%q,"commit":{"id":%q}}`, test.branch, sha)
			})
			server := httptest.NewTLSServer(mux)
			defer server.Close()
			result := (upstream{source: source{origin: server.URL, repoID: 49, branch: "main"},
				client: server.Client(), token: credential}).read(t.Context())
			if result.failure != test.failure || (test.failure == "" && result.sha != sha) ||
				(test.failure != "" && result.sha != "") {
				t.Fatalf("unexpected result %+v", result)
			}
		})
	}
}
