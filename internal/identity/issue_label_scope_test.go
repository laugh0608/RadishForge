package identity

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIssueLabelSameNameAcrossCatalogs(t *testing.T) {
	const local = `{"id":5,"name":"shared","url":"https://forge.test/api/v1/repos/org/repo/labels/5"}`
	const inherited = `{"id":2,"name":"shared","url":"https://forge.test/api/v1/orgs/org/labels/2"}`
	const url = "https://forge.test/api/v1/repos/org/repo/labels/5"
	filter := resolvedIssueFilters{IssueFilters: IssueFilters{LabelID: 5}, label: "shared", labelURL: url}
	for _, tc := range []struct {
		labels string
		match  bool
	}{
		{inherited, false},
		{local, true},
		{inherited + "," + local, true},
		{local + "," + local, false},
		{`{"id":5,"name":"shared","url":"https://forge.test/api/v1/orgs/org/labels/5"}`, false},
		{`{"id":5,"name":"shared"}`, false},
	} {
		row := upstreamIssue{Labels: json.RawMessage("[" + tc.labels + "]")}
		if filter.matches(row) != tc.match {
			t.Errorf("incorrect label match for %s", tc.labels)
		}
	}
	issue := upstreamIssue{Labels: json.RawMessage("[" + inherited + "]")}
	view, err := issue.labelView(map[int64]labelInfo{5: {name: "shared", url: url}})
	if err != nil || len(view.Labels) != 2 || !view.Labels[0].Selected || view.Labels[0].Available || view.Labels[1].Selected || !view.Labels[1].Available {
		t.Fatalf("same-name labels merged or ownership changed: %+v, %v", view, err)
	}
}

func TestIssueLabelExclusiveGroups(t *testing.T) {
	yes, no := true, false
	for _, tc := range []struct {
		name      string
		exclusive *bool
		group     string
	}{
		{"priority/high", &yes, "priority"},
		{"area/sub/high", &yes, "area/sub"},
		{"Priority/high", &yes, "Priority"},
		{"priority/high", &no, ""},
		{"simple", &yes, ""},
		{"/value", &yes, ""},
		{"scope/", &yes, ""},
	} {
		l, err := (upstreamLabel{ID: 1, Name: tc.name, Exclusive: tc.exclusive}).info()
		if err != nil || l.group != tc.group {
			t.Errorf("wrong group for %q: %q %v", tc.name, l.group, err)
		}
	}
	if _, err := (upstreamLabel{ID: 1, Name: "priority/high"}).info(); err == nil {
		t.Fatal("accepted missing exclusive flag")
	}
	const active = `[{"id":7,"name":"priority/medium","exclusive":true}]`
	issue := upstreamIssue{Labels: json.RawMessage(active)}
	catalog := map[int64]labelInfo{8: {name: "priority/high", group: "priority"}}
	before, err := issue.labelView(catalog)
	if err != nil || !before.wouldReplace(before.Labels[1]) {
		t.Fatal("inherited assignment would be lost")
	}
	catalog[8] = labelInfo{name: "priority/high"}
	after, err := issue.labelView(catalog)
	if err != nil || after.wouldReplace(after.Labels[1]) || before.Revision == after.Revision {
		t.Fatal("catalog exclusivity not reflected in revision")
	}
	issue.Labels = json.RawMessage(`[{"id":7,"name":"priority/medium","exclusive":false}]`)
	changed, err := issue.labelView(catalog)
	if err != nil || changed.Revision == after.Revision {
		t.Fatal("assigned exclusivity not reflected in revision")
	}
}

// A native change can occur while the workbench is reading directory pages.
// Only preflight GETs are permitted, even with a valid actor and write grant.
func TestIssueLabelOrganizationPreflight(t *testing.T) {
	const path = "/api/v1/repos/org/repo"
	for _, tc := range []struct {
		name string
		want error
	}{
		{"same", nil}, {"wrong repository", errResourceChanged}, {"target renamed", errResourceChanged},
		{"target missing", errResourceChanged}, {"assignment changed", errResourceChanged},
		{"revoked", ErrRepositoryUnavailable}, {"catalog includes inherited", errProviderUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			grant := new(stateTestGrant)
			grant.allowed.Store(true)
			s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer synthetic" {
					t.Error("unexpected mutation or credentials")
				}
				switch r.URL.Path {
				case path + "/labels":
					fmt.Fprintf(w, `[{"id":5,"name":"shared","url":"https://%s/api/v1/orgs/org/labels/5"}]`, r.Host)
				case path + "/labels/5":
					if tc.name == "target missing" {
						w.WriteHeader(404)
						return
					}
					if tc.name == "revoked" {
						w.WriteHeader(403)
						return
					}
					p, name := path, "shared"
					if tc.name == "wrong repository" {
						p = "/api/v1/repos/org/other"
					}
					if tc.name == "target renamed" {
						name = "changed"
					}
					fmt.Fprintf(w, `{"id":5,"name":%q,"url":"https://%s%s/labels/5"}`, name, r.Host, p)
				case path + "/issues/3":
					labels := "[]"
					if tc.name == "assignment changed" {
						labels = `[{"id":2,"name":"shared"}]`
					}
					fmt.Fprintf(w, `{"id":12,"number":3,"repository":{"id":9},"title":"T","body":"","state":"open","labels":%s}`, labels)
				default:
					t.Errorf("unexpected read: %s", r.URL.Path)
					http.Error(w, "unexpected", 500)
				}
			}))
			defer s.Close()
			auth := &resourceAuthorization{purpose: issueGrantPurpose, upstream: giteaOAuth{base: s.URL, client: s.Client()}}
			session := &RepositorySession{grants: resourceGrantService{Service: &Service{}, authorization: auth}}
			reader := repositoryReader{session: session, edit: &issueEditLock{tx: grant}, access: "synthetic"}
			repo := upstreamRepository{ID: 9, FullName: "org/repo", IssuesEnabled: true}
			repo.Owner.Type = "Organization"
			var err error
			if tc.name == "catalog includes inherited" {
				_, err = reader.labelCatalog(t.Context(), repo)
			} else {
				before := upstreamIssue{ID: 12, Number: 3, Labels: json.RawMessage("[]")}
				err = (IssueWriter{reader, repo}).checkLabelChange(t.Context(), before, IssueLabel{ID: "5", Name: "shared"})
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}
