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

func TestReadPullsRequiresReadGrantAndBoundInstance(t *testing.T) {
	auth := &resourceAuthorization{purpose: readGrantPurpose, upstream: giteaOAuth{instanceID: "forge"}}
	session := &RepositorySession{grants: resourceGrantService{authorization: auth}}
	for _, tc := range []struct {
		id   int64
		page int
	}{{0, 1}, {-1, 1}, {9, 0}, {9, -1}, {9, MaxPullPage + 1}} {
		if _, err := session.ReadPulls(t.Context(), "forge", tc.id, tc.page); !errors.Is(err, ErrRepositoryInput) {
			t.Errorf("accepted invalid input %+v", tc)
		}
	}
	if _, err := session.ReadPulls(t.Context(), "other", 9, 1); !errors.Is(err, ErrRepositoryUnavailable) {
		t.Fatal("accepted a repository on another instance")
	}
	auth.purpose = issueGrantPurpose
	if _, err := session.ReadPulls(t.Context(), "forge", 9, 1); !errors.Is(err, ErrRepositoryUnavailable) {
		t.Fatal("accepted an Issue write grant")
	}
}

func TestPullList(t *testing.T) {
	const repo = `{"id":9,"full_name":"owner/work","private":true,"has_pull_requests":true}`
	const base = `"base":{"repo_id":9,"repo":{"id":9,"full_name":"owner/work"}}`
	const first = `{"number":1,"title":"PR","state":"open","merged":false,` + base + `}`
	const closed = `{"number":2,"title":"Closed","state":"closed","merged":false,` + base + `}`
	const merged = `{"number":9007199254740993,"title":"Merged","state":"closed","merged":true,` +
		`"head":{"repo_id":10},"html_url":"https://untrusted.invalid",` + base + `}`
	one := "[" + first + "]"
	mutate := func(old, replacement string) string { return strings.Replace(one, old, replacement, 1) }
	rows := make([]string, 20)
	for i := range rows {
		rows[i] = fmt.Sprintf(`{"number":%d,"title":"PR","state":"open","merged":false,%s}`, i+1, base)
	}
	full := "[" + strings.Join(rows, ",") + "]"
	for _, tc := range []struct {
		name    string
		page    int
		body    string
		next    string
		confirm string
		probe   string
		want    error
	}{
		{"states and native links", 2, "[" + first + "," + closed + "," + merged + "]", "", repo, one, nil},
		{"empty", 1, "[]", "", repo, "[]", nil},
		{"more", 3, full, "[" + merged + "]", repo, one, nil},
		{"exactly full", 1, full, "[]", repo, one, nil},
		{"last supported page", MaxPullPage, full, "", repo, one, nil},
		{"disabled", 1, "", "", "", "", ErrRepositoryUnavailable},
		{"token rejected", 1, "401", "", "", "", errIdentityRejected},
		{"read denied", 1, "403", "", "", "", ErrRepositoryUnavailable},
		{"code only", 1, "404", "", "", "", ErrRepositoryUnavailable},
		{"rate limited", 1, "429", "", "", "", errProviderUnavailable},
		{"null", 1, "null", "", "", "", errProviderUnavailable},
		{"invalid item", 1, "[null]", "", "", "", errProviderUnavailable},
		{"oversize", 1, "[" + strings.Join(rows, ",") + "," + merged + "]", "", "", "", errProviderUnavailable},
		{"duplicate", 1, "[" + first + "," + first + "]", "", "", "", errProviderUnavailable},
		{"overlap", 1, full, one, "", "", errResourceChanged},
		{"next page denied", 1, full, "404", "", "", ErrRepositoryUnavailable},
		{"next page wrong base", 1, full, mutate(`"repo_id":9`, `"repo_id":8`), "", "", errProviderUnavailable},
		{"missing base ID", 1, mutate(`"repo_id":9,`, ""), "", "", "", errProviderUnavailable},
		{"bad repo ID", 1, mutate(`"id":9`, `"id":1`), "", "", "", errProviderUnavailable},
		{"bad repo name", 1, mutate("owner/work", "other/work"), "", "", "", errProviderUnavailable},
		{"missing base", 1, mutate(base, `"head":{"repo_id":9}`), "", "", "", errProviderUnavailable},
		{"bad number", 1, mutate(`"number":1`, `"number":0`), "", "", "", errProviderUnavailable},
		{"blank title", 1, mutate("PR", " "), "", "", "", errProviderUnavailable},
		{"bad state", 1, mutate("open", "merged"), "", "", "", errProviderUnavailable},
		{"missing merged", 1, mutate(`"merged":false,`, ""), "", "", "", errProviderUnavailable},
		{"null merged", 1, mutate("false", "null"), "", "", "", errProviderUnavailable},
		{"open merged", 1, mutate("false", "true"), "", "", "", errProviderUnavailable},
		{"disabled after read", 1, one, "", strings.Replace(repo, `requests":true`, `requests":false`, 1), "", ErrRepositoryUnavailable},
		{"renamed while empty", 1, "[]", "", strings.Replace(repo, "owner/work", "owner/new", 1), "", errResourceChanged},
		{"same name different ID", 1, one, "", strings.Replace(repo, `"id":9`, `"id":99`, 1), "", errProviderUnavailable},
		{"repo lost", 1, one, "", "404", "", ErrRepositoryUnavailable},
		{"stop before lookahead", 1, full, "", "", "", errResourceChanged},
		{"stop during confirmation", 1, full, "[" + merged + "]", repo, "", errResourceChanged},
		{"unit lost after list", 1, one, "", repo, "404", ErrRepositoryUnavailable},
		{"unit lost after empty", 1, "[]", "", repo, "403", ErrRepositoryUnavailable},
		{"unit probe malformed", 1, one, "", repo, "null", errProviderUnavailable},
		{"unit probe wrong base", 1, one, "", repo, mutate(`"repo_id":9`, `"repo_id":8`), errProviderUnavailable},
		{"unit probe over limit", 1, one, "", repo, full, errProviderUnavailable},
		{"unit probe no longer has pulls", 1, one, "", repo, "[]", errResourceChanged},
		{"first page no longer empty", 1, "[]", "", repo, one, errResourceChanged},
		{"empty later page", 2, "[]", "", repo, one, nil},
		{"stop during unit probe", 1, one, "", repo, one, errResourceChanged},
	} {
		t.Run(tc.name, func(t *testing.T) {
			grant := new(stateTestGrant)
			grant.allowed.Store(true)
			var calls atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer synthetic-read" {
					t.Error("expected a GET under the current user's read grant")
				}
				call := int(calls.Add(1))
				var response string
				switch r.URL.Path {
				case "/api/v1/repos/owner/work/pulls":
					q := r.URL.Query()
					if q.Get("limit") == "1" {
						expected := 3
						if tc.next != "" {
							expected++
						}
						if call != expected || len(q) != 3 || q.Get("page") != "1" || q.Get("state") != "all" {
							t.Errorf("unexpected PR unit check at call %d: %q", call, r.URL.RawQuery)
						}
						if tc.name == "stop during unit probe" {
							grant.allowed.Store(false)
						}
						response = tc.probe
						break
					}
					if len(q) != 3 || q.Get("limit") != "20" || q.Get("page") != strconv.Itoa(tc.page+call-1) || q.Get("state") != "all" {
						t.Errorf("unexpected pull query %q", r.URL.RawQuery)
					}
					if call == 1 {
						response = tc.body
					} else if call == 2 {
						response = tc.next
					}
					if tc.name == "stop before lookahead" {
						grant.allowed.Store(false)
					}
				case "/api/v1/repositories/9":
					if call < 2 || (tc.next != "" && call != 3) {
						t.Error("expected stable repository ID confirmation after the last page")
					}
					response = tc.confirm
					if tc.name == "stop during confirmation" {
						grant.allowed.Store(false)
					}
				}
				if response == "" {
					t.Errorf("unexpected request %d: %s", call, r.URL.Path)
					w.WriteHeader(http.StatusInternalServerError)
				} else if status, err := strconv.Atoi(response); err == nil {
					w.WriteHeader(status)
				} else {
					io.WriteString(w, response)
				}
			}))
			defer server.Close()
			auth := &resourceAuthorization{purpose: readGrantPurpose, upstream: giteaOAuth{base: server.URL, client: server.Client()}}
			session := &RepositorySession{grants: resourceGrantService{Service: &Service{}, authorization: auth}}
			reader := repositoryReader{session: session, edit: &issueEditLock{tx: grant}, access: "synthetic-read"}
			target := upstreamRepository{ID: 9, FullName: "owner/work", PullsEnabled: tc.name != "disabled"}
			got, err := reader.pullList(t.Context(), target, tc.page)
			var expectedCalls int32
			for _, response := range []string{tc.body, tc.next, tc.confirm, tc.probe} {
				if response != "" {
					expectedCalls++
				}
			}
			if !errors.Is(err, tc.want) || calls.Load() != expectedCalls {
				t.Fatalf("got %v and %d requests, want %v and %d", err, calls.Load(), tc.want, expectedCalls)
			}
			if err != nil {
				if got.Items != nil || got.HasMore || got.Repository != (Repository{}) {
					t.Fatal("unverified data returned")
				}
				return
			}
			if got.Items == nil || got.HasMore != (tc.name == "more") || got.Repository.FullName != "owner/work" {
				t.Fatal("wrong page metadata")
			}
			switch tc.name {
			case "states and native links":
				if len(got.Items) != 3 {
					t.Fatal("expected three pull requests")
				}
				for i, want := range []PullSummary{
					{Number: "1", Title: "PR", State: "open"},
					{Number: "2", Title: "Closed", State: "closed"},
					{Number: "9007199254740993", Title: "Merged", State: "merged"},
				} {
					want.URL = server.URL + "/owner/work/pulls/" + want.Number
					if got.Items[i] != want {
						t.Errorf("got %+v, want %+v", got.Items[i], want)
					}
				}
			case "empty", "empty later page":
				if len(got.Items) != 0 {
					t.Fatal("expected an empty page")
				}
			default:
				if len(got.Items) != 20 {
					t.Fatal("expected exactly one full page")
				}
			}
		})
	}
}
