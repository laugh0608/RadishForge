package projects

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPullPageAcceptsOnlyBoundedPagination(t *testing.T) {
	for raw, want := range map[string]int{"": 1, "page=1": 1, "page=2": 2, "page=10000": 10000} {
		if page, ok := pullPage(raw); !ok || page != want {
			t.Errorf("query %q: page %d, ok %v", raw, page, ok)
		}
	}
	for _, raw := range []string{
		"page", "page=", "page=0", "page=01", "page=-1", "page=1.5", "page=+2",
		"page=10001", "page=9223372036854775808", "page=1&page=2", "page=%ff",
		"page=1&x=%", "page=1;repo=other", "state=closed", "limit=10",
		"page=2&repo_id=2", "owner=another", "component_id=3", "page=2&url=https://other.invalid",
	} {
		if page, ok := pullPage(raw); ok || page != 0 {
			t.Errorf("accepted query %q as page %d", raw, page)
		}
	}
}

func TestPullListRequiresRepositorySessionAndIsReadOnly(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux, &pgxpool.Pool{}, nil)
	for method, want := range map[string]int{
		"GET": http.StatusNotFound, "POST": http.StatusMethodNotAllowed,
		"PATCH": http.StatusMethodNotAllowed, "DELETE": http.StatusMethodNotAllowed,
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, "/api/v1/projects/1/components/2/pulls", nil))
		if w.Code != want {
			t.Errorf("%s returned %d, want %d", method, w.Code, want)
		}
		if method == "GET" && w.Header().Get("Cache-Control") != "no-store" {
			t.Error("unconfigured reads must not be cached")
		}
	}
}
