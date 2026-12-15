package projects

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/laugh0608/RadishForge/internal/identity"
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
		{"keyword and stable IDs", "?q=Go+%26+UI&label_id=9007199254740993&assignee_id=5&milestone_id=42&state=closed&page=3",
			issueQuery{state: "closed", page: 3, filters: identity.IssueFilters{
				Keyword: "Go & UI", LabelID: 9007199254740993, AssigneeID: 5, MilestoneID: 42,
			}}},
		{"blank keyword", "?q=", issueQuery{}},
		{"duplicate keyword", "?q=a&q=b", issueQuery{}},
		{"duplicate label", "?label_id=1&label_id=1", issueQuery{}},
		{"empty assignee", "?assignee_id=", issueQuery{}},
		{"noncanonical label", "?label_id=01", issueQuery{}},
		{"fractional milestone", "?milestone_id=1.5", issueQuery{}},
		{"zero milestone", "?milestone_id=0", issueQuery{}},
		{"overflow", "?assignee_id=9223372036854775808", issueQuery{}},
		{"upstream login", "?assigned_by=owner", issueQuery{}},
		{"upstream label", "?labels=one,two", issueQuery{}},
		{"detail with keyword", "/1?q=test", issueQuery{}},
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
