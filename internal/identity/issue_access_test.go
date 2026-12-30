package identity

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
)

const (
	issueProbeQuery = "limit=1&page=1&state=all&type=issues"
	probeIssue      = `{"number":1,"title":"Issue","state":"closed","repository":{"id":9}}`
)

func writeIssueUnitProbe(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	if r.URL.RawQuery != issueProbeQuery {
		t.Errorf("unexpected issue probe %s", r.URL.RawQuery)
	}
	io.WriteString(w, "["+probeIssue+"]")
}

// Gitea can return the same repository and classification directories after
// removing only repo.issues. No view may survive the final unit check.
func TestIssueUnitRevokedDuringRead(t *testing.T) {
	const path = "/api/v1/repos/team/work"
	const detail = `{"id":12,"number":3,"title":"private","state":"open","body":"draft","repository":{"id":9},"labels":[],"assignees":[],"milestone":null}`
	var item upstreamIssue
	if err := json.Unmarshal([]byte(detail), &item); err != nil {
		t.Fatal(err)
	}
	repo := upstreamRepository{ID: 9, FullName: "team/work", IssuesEnabled: true}
	repo.Owner.Type = "Organization"
	for _, view := range []string{"detail", "labels", "milestones", "assignees", "filters", "comments", "edit unchanged", "state unchanged"} {
		t.Run(view, func(t *testing.T) {
			grant := new(stateTestGrant)
			grant.allowed.Store(true)
			var revoked atomic.Bool
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer synthetic" || r.Method != "GET" {
					t.Error("expected only current-user reads")
				}
				switch r.URL.Path {
				case "/api/v1/repositories/9":
					revoked.Store(true)
					io.WriteString(w, `{"id":9,"full_name":"team/work","owner":{"type":"Organization"},"private":true,"has_issues":true}`)
				case path + "/issues":
					if revoked.Load() {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					writeIssueUnitProbe(t, w, r)
				case path + "/issues/3":
					if revoked.Load() {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					io.WriteString(w, detail)
				case path + "/labels", path + "/milestones", path + "/assignees":
					io.WriteString(w, "[]")
				default:
					t.Errorf("unexpected request %s", r.URL.Path)
				}
			}))
			defer server.Close()
			auth := &resourceAuthorization{purpose: readGrantPurpose, upstream: giteaOAuth{base: server.URL, client: server.Client()}}
			if view == "edit unchanged" || view == "state unchanged" {
				auth.purpose = issueGrantPurpose
			}
			session := &RepositorySession{grants: resourceGrantService{Service: &Service{}, authorization: auth}}
			r := repositoryReader{session: session, edit: &issueEditLock{tx: grant}, access: "synthetic"}
			ctx := t.Context()
			var got any
			var err error
			want := ErrRepositoryUnavailable
			switch view {
			case "detail":
				got, err = r.issueDetail(ctx, repo, item)
			case "labels":
				got, err = r.issueLabels(ctx, repo, item)
			case "milestones":
				got, err = r.issueMilestones(ctx, repo, item)
			case "assignees":
				got, err = r.issueAssignees(ctx, repo, item)
			case "filters":
				got, err = r.issueFilters(ctx, repo)
			case "comments":
				want = ErrIssueUnavailable
				err = (issueCommentTarget{reader: r, repo: repo, number: 3, issueID: item.ID}).checkCurrent(ctx)
			case "edit unchanged":
				before := item
				before.ContentVersion = new(int64)
				edit := IssueEdit{Title: &before.Title, Revision: before.editRevision()}
				got, err = edit.apply(ctx, IssueWriter{r, repo}, before)
			case "state unchanged":
				change := IssueStateChange{item.ID, "closed", "open"}
				got, err = change.apply(ctx, IssueWriter{r, repo}, item)
			}
			if !revoked.Load() || !errors.Is(err, want) || (got != nil && !reflect.ValueOf(got).IsZero()) {
				t.Fatalf("got %+v with %v, want empty result and %v", got, err, want)
			}
		})
	}
}

func TestIssueUnitRequiredBeforeResolvingCandidates(t *testing.T) {
	grant := new(stateTestGrant)
	grant.allowed.Store(true)
	var probes atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/v1/repos/team/work/issues" || r.URL.RawQuery != issueProbeQuery {
			t.Errorf("queried a candidate before confirming Issue access: %s", r.URL)
		}
		probes.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	auth := &resourceAuthorization{purpose: readGrantPurpose, upstream: giteaOAuth{base: server.URL, client: server.Client()}}
	session := &RepositorySession{grants: resourceGrantService{Service: &Service{}, authorization: auth}}
	r := repositoryReader{session: session, edit: &issueEditLock{tx: grant}, access: "synthetic"}
	repo := upstreamRepository{ID: 9, FullName: "team/work", IssuesEnabled: true}
	if _, err := r.issueFilters(t.Context(), repo); !errors.Is(err, ErrRepositoryUnavailable) {
		t.Fatalf("denied options: %v", err)
	}
	for _, f := range []IssueFilters{{LabelID: 1}, {AssigneeID: 2}, {MilestoneID: 3}} {
		if _, err := r.issueList(t.Context(), repo, "open", 1, f); !errors.Is(err, ErrRepositoryUnavailable) {
			t.Fatalf("denied list: %v", err)
		}
	}
	if probes.Load() != 4 {
		t.Errorf("expected one check per request, got %d", probes.Load())
	}
}
