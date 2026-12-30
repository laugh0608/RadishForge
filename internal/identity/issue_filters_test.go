package identity

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func TestIssueFilterInput(t *testing.T) {
	for _, f := range []IssueFilters{
		{Keyword: " \t"}, {Keyword: "   "}, {Keyword: "one\ntwo"}, {Keyword: "\xff"}, {Keyword: strings.Repeat("字", 129)},
		{LabelID: -1}, {AssigneeID: -1}, {MilestoneID: -1},
	} {
		if _, err := (&RepositorySession{}).ReadIssues(t.Context(), "", 1, "open", 1, f); !errors.Is(err, ErrRepositoryInput) {
			t.Fatalf("invalid filter accepted: %+v", f)
		}
	}
	if !(IssueFilters{Keyword: strings.Repeat("字", 128)}).valid() {
		t.Fatal("keyword length must count code points")
	}
}

func TestIssueListFilters(t *testing.T) {
	const repo = "/api/v1/repos/owner/work"
	const label = `{"id":9007199254740993,"name":"API & UI"}`
	const user = `{"id":3,"login":"dev"}`
	const milestone = `{"id":4,"title":"release","state":"closed"}`
	const queryLabel = int64(9007199254740993)
	for _, tc := range []struct {
		name  string
		want  error
		pages int32
	}{
		{"combined with next page", nil, 2},
		{"no results", nil, 1},
		{"no matches in nonempty repository", nil, 1},
		{"label gone", ErrIssueFilter, 0},
		{"unit revoked during missing label lookup", ErrRepositoryUnavailable, 0},
		{"comma in name", ErrIssueFilter, 0},
		{"foreign milestone", ErrIssueFilter, 0},
		{"ineligible user", ErrIssueFilter, 0},
		{"renamed during empty read", ErrIssueFilter, 1},
		{"login reused", ErrIssueFilter, 1},
		{"wrong label ID", ErrIssueFilter, 1},
		{"ignored milestone", ErrIssueFilter, 1},
		{"missing assignees", ErrIssueFilter, 1},
		{"unfiltered lookahead", ErrIssueFilter, 2},
		{"overlap", ErrIssueFilter, 2},
		{"pull request", errProviderUnavailable, 1},
		{"malformed labels", errProviderUnavailable, 0},
		{"access revoked", ErrRepositoryUnavailable, 1},
		{"issue unit revoked", ErrRepositoryUnavailable, 2},
		{"issue unit revoked on empty result", ErrRepositoryUnavailable, 1},
		{"issue unit disabled", ErrRepositoryUnavailable, 2},
		{"empty unit after rows", errResourceChanged, 2},
		{"wrong probe repository", errProviderUnavailable, 2},
		{"PR in probe", errProviderUnavailable, 2},
		{"null probe", errProviderUnavailable, 2},
		{"oversized probe", errProviderUnavailable, 2},
		{"grant lost during unit check", errResourceChanged, 2},
		{"grant lost", errResourceChanged, 1},
		{"grant lost during confirmation", errResourceChanged, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			grant := new(stateTestGrant)
			grant.allowed.Store(true)
			var pages atomic.Int32
			var revoked atomic.Bool
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer synthetic-read" || r.Method != "GET" {
					t.Error("expected a read under the current user's grant")
				}
				switch r.URL.Path {
				case "/api/v1/repositories/9":
					if tc.name == "grant lost during confirmation" {
						grant.allowed.Store(false)
					}
					fmt.Fprintf(w, `{"id":9,"full_name":"owner/work","private":true,"owner":{"type":"Organization"},"has_issues":%t}`, tc.name != "issue unit disabled")
				case repo + "/labels":
					if tc.name == "unit revoked during missing label lookup" {
						revoked.Store(true)
						io.WriteString(w, "[]")
					} else if r.URL.Query().Get("page") == "2" || tc.name == "label gone" {
						io.WriteString(w, "[]")
					} else if tc.name == "malformed labels" {
						io.WriteString(w, "null")
					} else if tc.name == "comma in name" {
						io.WriteString(w, "["+strings.Replace(label, "API & UI", "A,B", 1)+"]")
					} else if tc.name == "renamed during empty read" && pages.Load() > 0 {
						io.WriteString(w, "["+strings.Replace(label, "API & UI", "New", 1)+"]")
					} else {
						io.WriteString(w, "["+label+"]")
					}
				case repo + "/assignees":
					io.WriteString(w, "["+user+"]")
				case repo + "/milestones":
					if r.URL.Query().Get("state") != "all" {
						t.Error("closed milestones excluded")
					}
					if r.URL.Query().Get("page") == "1" {
						io.WriteString(w, "["+milestone+"]")
					} else {
						io.WriteString(w, "[]")
					}
				case repo + "/issues":
					if r.URL.RawQuery == issueProbeQuery {
						if revoked.Load() {
							w.WriteHeader(http.StatusNotFound)
							return
						}
						if pages.Load() == 0 {
							writeIssueUnitProbe(t, w, r)
							return
						}
						switch tc.name {
						case "issue unit revoked":
							w.WriteHeader(http.StatusNotFound)
						case "issue unit revoked on empty result":
							w.WriteHeader(http.StatusForbidden)
						case "empty unit after rows", "no results":
							io.WriteString(w, "[]")
						case "PR in probe":
							io.WriteString(w, `[{"number":2,"title":"PR","state":"open","repository":{"id":9},"pull_request":{}}]`)
						case "null probe":
							io.WriteString(w, "null")
						case "oversized probe":
							io.WriteString(w, "["+probeIssue+","+probeIssue+"]")
						case "wrong probe repository":
							io.WriteString(w, `[{"number":1,"title":"other","state":"open","repository":{"id":10}}]`)
						default:
							if tc.name == "grant lost during unit check" {
								grant.allowed.Store(false)
							}
							writeIssueUnitProbe(t, w, r)
						}
						return
					}
					page := pages.Add(1)
					q := r.URL.Query()
					if len(q) != 8 || q.Get("type") != "issues" || q.Get("limit") != "20" || q.Get("page") != strconv.Itoa(int(page)) ||
						q.Get("state") != "closed" || q.Get("q") != "试 & test" || q.Get("labels") != "API & UI" ||
						q.Get("assigned_by") != "dev" || q.Get("milestones") != "4" {
						t.Errorf("unexpected list query %v", q)
					}
					if tc.name == "access revoked" {
						w.WriteHeader(http.StatusForbidden)
						return
					}
					if tc.name == "grant lost" {
						grant.allowed.Store(false)
					}
					switch tc.name {
					case "no results", "no matches in nonempty repository", "renamed during empty read", "issue unit revoked on empty result":
						io.WriteString(w, "[]")
						return
					}
					var rows []string
					count := 20
					if page == 2 {
						count = 1
					}
					for n := 1; n <= count; n++ {
						number := int(page-1)*20 + n
						if page == 2 && tc.name == "overlap" {
							number = 10
						}
						metadata := `"labels":[` + label + `],"assignees":[` + user + `],"milestone":` + milestone
						switch tc.name {
						case "login reused":
							metadata = strings.Replace(metadata, user, `{"id":7,"login":"dev"}`, 1)
						case "wrong label ID":
							metadata = strings.Replace(metadata, "9007199254740993", "9007199254740992", 1)
						case "ignored milestone":
							metadata = strings.Replace(metadata, milestone, "null", 1)
						case "missing assignees":
							metadata = strings.Replace(metadata, `"assignees":[`+user+"],", "", 1)
						case "unfiltered lookahead":
							if page == 2 {
								metadata = strings.Replace(metadata, user, "", 1)
							}
						case "pull request":
							metadata += `,"pull_request":{}`
						}
						rows = append(rows, fmt.Sprintf(`{"number":%d,"title":"Issue","state":"closed","repository":{"id":9},%s}`, number, metadata))
					}
					io.WriteString(w, "["+strings.Join(rows, ",")+"]")
				default:
					t.Errorf("unexpected path %s", r.URL.Path)
				}
			}))
			defer server.Close()
			auth := &resourceAuthorization{purpose: readGrantPurpose, upstream: giteaOAuth{base: server.URL, client: server.Client()}}
			session := &RepositorySession{grants: resourceGrantService{Service: &Service{}, authorization: auth}}
			reader := repositoryReader{session: session, edit: &issueEditLock{tx: grant}, access: "synthetic-read"}
			f := IssueFilters{Keyword: "试 & test", LabelID: queryLabel, AssigneeID: 3, MilestoneID: 4}
			if tc.name == "foreign milestone" {
				f.MilestoneID = 9
			}
			if tc.name == "ineligible user" {
				f.AssigneeID = 8
			}
			result, err := reader.issueList(t.Context(), upstreamRepository{ID: 9, FullName: "owner/work", IssuesEnabled: true}, "closed", 1, f)
			if !errors.Is(err, tc.want) || pages.Load() != tc.pages {
				t.Fatalf("got %v and %d list requests, want %v and %d", err, pages.Load(), tc.want, tc.pages)
			}
			if err != nil && (result.Items != nil || result.HasMore || result.Repository.ID != "") {
				t.Fatal("unverified page returned")
			}
			if tc.name == "combined with next page" && (len(result.Items) != 20 || !result.HasMore) {
				t.Fatal("filtered pagination lost")
			}
			if tc.name == "no results" && (result.Items == nil || len(result.Items) != 0 || result.HasMore) {
				t.Fatal("empty page lost")
			}
		})
	}
}
