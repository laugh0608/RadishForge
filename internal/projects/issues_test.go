package projects

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIssueQueryKeepsRepositoryFiltersBounded(t *testing.T) {
	for _, test := range []struct {
		name   string
		suffix string
		want   issueQuery
	}{
		{"default", "", issueQuery{state: "open", page: 1}},
		{"closed next page", "?state=closed&page=2", issueQuery{state: "closed", page: 2}},
		{"repository scoped number", "/9007199254740993", issueQuery{number: 9007199254740993}},
		{"empty state", "?state=", issueQuery{}},
		{"ignored type override", "?type=pulls", issueQuery{}},
		{"duplicate state", "?state=open&state=closed", issueQuery{}},
		{"invalid page", "?page=10001", issueQuery{}},
		{"invalid number", "/01", issueQuery{}},
		{"detail filters", "/1?page=2", issueQuery{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			mux := http.NewServeMux()
			check := func(_ http.ResponseWriter, r *http.Request) {
				got, ok := parseIssueQuery(r)
				if test.want == (issueQuery{}) {
					if ok {
						t.Fatalf("accepted invalid Issue request: %+v", got)
					}
				} else if !ok || got != test.want {
					t.Fatalf("parsed %+v, ok = %v, want %+v", got, ok, test.want)
				}
			}
			mux.HandleFunc("GET /issues", check)
			mux.HandleFunc("GET /issues/{number}", check)
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/issues"+test.suffix, nil))
			if recorder.Code != http.StatusOK {
				t.Fatalf("request did not reach handler: %d", recorder.Code)
			}
		})
	}
}
