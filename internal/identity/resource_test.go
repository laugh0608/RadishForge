package identity

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/laugh0608/RadishForge/internal/database"
)

func TestGiteaResourceProfileMatchesM0(t *testing.T) {
	data, err := os.ReadFile("../../tests/contracts/gitea-upstream/gitea-auth-profile.json")
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		Profiles map[string]struct{ Scopes []string }
	}
	if err := json.Unmarshal(data, &contract); err != nil {
		t.Fatal(err)
	}
	for _, purpose := range []grantPurpose{readGrantPurpose, issueGrantPurpose} {
		if !slices.Equal(contract.Profiles[purpose.name].Scopes, purpose.scopes) {
			t.Fatalf("product %s scopes differ from the measured M0 profile", purpose.name)
		}
	}
}

func TestGiteaResourceCiphertext(t *testing.T) {
	keyring := testResourceKeys(t)
	oldKeys, err := resourceKeys(resourceKeyFile{ActiveKeyID: "old", Keys: keyring})
	if err != nil {
		t.Fatal(err)
	}
	store := &resourceAuthorization{purpose: readGrantPurpose, activeKey: "old", keys: oldKeys}
	owner := resourcePrincipal{issuer: testOrigin, subject: "first", userID: "10"}
	revision := tokenHash(oauth2.GenerateVerifier())
	token := &oauth2.Token{AccessToken: "synthetic-access", RefreshToken: "synthetic-refresh", Expiry: time.Now().Add(time.Hour)}
	ciphertext, err := store.seal(owner, revision, token)
	if err != nil || bytes.Contains(ciphertext, []byte(token.AccessToken)) || bytes.Contains(ciphertext, []byte(token.RefreshToken)) {
		t.Fatal("credentials were not encrypted")
	}

	store.activeKey = "new"
	grant := storedResourceGrant{keyID: "old", revision: revision, credentials: ciphertext}
	tokens, err := store.unseal(owner, grant)
	if err != nil || tokens.Access != token.AccessToken || tokens.Refresh != token.RefreshToken {
		t.Fatal("rotation must still open credentials stored with the previous key")
	}
	other := owner
	other.subject = "second"
	if _, err := store.unseal(other, grant); err == nil {
		t.Fatal("accepted ciphertext for another workbench identity")
	}
	writeGrant := *store
	writeGrant.purpose = issueGrantPurpose
	if _, err := writeGrant.unseal(owner, grant); err == nil {
		t.Fatal("accepted read credentials as Issue write credentials")
	}
	grant.revision = tokenHash(oauth2.GenerateVerifier())
	if _, err := store.unseal(owner, grant); err == nil {
		t.Fatal("accepted ciphertext for an obsolete revision")
	}
	grant.revision = revision
	delete(store.keys, "old")
	if _, err := store.unseal(owner, grant); err == nil {
		t.Fatal("opened credentials without the required key")
	}
}

func testResourceKeys(t *testing.T) map[string]string {
	t.Helper()
	keys := make(map[string]string)
	for _, id := range []string{"old", "new"} {
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			t.Fatal(err)
		}
		keys[id] = base64.StdEncoding.EncodeToString(key)
	}
	return keys
}

func TestGiteaResourcePostgres(t *testing.T) {
	path := os.Getenv("RADISHFORGE_RESOURCE_TEST_DATABASE_URL_FILE")
	if path == "" {
		t.Skip("isolated and migrated rf_resource_test PostgreSQL fixture is required")
	}
	ownerPath := os.Getenv("RADISHFORGE_RESOURCE_TEST_MIGRATOR_URL_FILE")
	if ownerPath == "" {
		t.Fatal("fixture setup requires a migration role URL file")
	}
	ctx := t.Context()
	t.Setenv(database.URLFileEnv, path)
	pool, err := database.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	t.Setenv(database.URLFileEnv, ownerPath)
	owner, err := database.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if pool.Config().ConnConfig.Database != "rf_resource_test" || owner.Config().ConnConfig.Database != "rf_resource_test" {
		t.Fatal("both roles must target rf_resource_test")
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	const repoPath = resourcePath + "/repository?owner=alice&repo=sample"
	const clientID = "fixture-resource-client"
	var issuer string
	var refreshCalls, repoCode, grantMode atomic.Int32
	var claimsNonce atomic.Value
	refreshStarted, releaseRefresh := make(chan struct{}), make(chan struct{})
	callbackStarted, releaseCallback := make(chan struct{}), make(chan struct{})
	repoCode.Store(http.StatusOK)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("client_id") != clientID || r.Form.Get("client_secret") != testSecret {
			t.Error("resource exchange used the wrong client")
		}
		if r.Form.Get("grant_type") == "refresh_token" {
			switch refreshCalls.Add(1) {
			case 1:
				close(refreshStarted)
				select {
				case <-releaseRefresh:
				case <-r.Context().Done():
					return
				}
			case 2:
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "access-new", "refresh_token": "refresh-new", "token_type": "Bearer", "expires_in": 600,
			})
			return
		}
		if r.Form.Get("code") == "held" {
			close(callbackStarted)
			select {
			case <-releaseCallback:
			case <-r.Context().Done():
				return
			}
		}
		subject := "10"
		if grantMode.Load() == 1 {
			subject = "11"
		}
		signed, signErr := signTestToken(key, map[string]any{
			"iss": issuer, "sub": subject, "aud": clientID, "nonce": claimsNonce.Load(),
			"exp": time.Now().Add(time.Minute).Unix(),
		})
		if signErr != nil {
			t.Error(signErr)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id_token": signed, "access_token": "access-" + subject, "refresh_token": "refresh-first", "token_type": "Bearer", "expires_in": 600,
		})
	})
	mux.HandleFunc("GET /login/oauth/keys", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]any{{
			"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "test-key",
			"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}})
	})
	mux.HandleFunc("POST /login/oauth/introspect", func(w http.ResponseWriter, r *http.Request) {
		id, secret, _ := r.BasicAuth()
		if id != clientID || secret != testSecret {
			t.Error("grant was not looked up using the resource client")
		}
		_ = r.ParseForm()
		subject, scope := "10", strings.Join(resourceScopes[:], " ")
		if r.Form.Get("token") == "access-11" {
			subject = "11"
		}
		if grantMode.Load() == 2 {
			scope += " write:repository"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"active": true, "sub": subject, "client_id": clientID, "scope": scope})
	})
	mux.HandleFunc("GET /api/v1/version", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"version": giteaBindingVersion})
	})
	mux.HandleFunc("GET /api/v1/user", func(w http.ResponseWriter, r *http.Request) {
		id := 10
		if r.Header.Get("Authorization") == "Bearer access-11" {
			id = 11
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "login": "fixture"})
	})
	mux.HandleFunc("GET /api/v1/repos/alice/sample", func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains([]string{"Bearer access-10", "Bearer access-new"}, r.Header.Get("Authorization")) {
			t.Error("repository request did not use the user's verified token")
		}
		w.WriteHeader(int(repoCode.Load()))
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 9007199254740993, "full_name": "alice/sample", "private": true})
	})
	upstream := httptest.NewTLSServer(mux)
	defer upstream.Close()
	issuer = upstream.URL
	forge, err := configureGitea(ctx, giteaConfig{
		InstanceID: "resource-fixture", Issuer: issuer, ClientID: clientID, ClientSecret: testSecret,
	}, testOrigin, upstream.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	forge.oauth.Scopes = resourceScopes[:]
	forge.oauth.RedirectURL = testOrigin + resourceCallback
	keys, err := resourceKeys(resourceKeyFile{ActiveKeyID: "new", Keys: testResourceKeys(t)})
	if err != nil {
		t.Fatal(err)
	}
	service := &Service{
		db: pool, issuer: "https://workbench.fixture/" + oauth2.GenerateVerifier(), publicOrigin: testOrigin, publicScheme: "https",
		binding: forge, resources: &resourceAuthorization{purpose: readGrantPurpose, upstream: *forge, activeKey: "new", keys: keys},
	}
	defer func() {
		for _, statement := range []string{
			"DELETE FROM radishforge.identity_bindings WHERE workbench_issuer = $1",
			"DELETE FROM radishforge.auth_sessions WHERE issuer = $1",
		} {
			if _, err := owner.Exec(ctx, statement, service.issuer); err != nil {
				t.Errorf("fixture cleanup: %v", err)
			}
		}
	}()
	session := oauth2.GenerateVerifier()
	if err := service.newSession(ctx, tokenHash(session), nil, "alice"); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `
INSERT INTO radishforge.identity_bindings (workbench_issuer, workbench_subject, instance_id, verified_issuer, user_id, login)
VALUES ($1, 'alice', $2, $3, 10, 'alice')`, service.issuer, forge.instanceID, issuer); err != nil {
		t.Fatal(err)
	}
	app := http.NewServeMux()
	Register(app, service)
	cookies := []*http.Cookie{{Name: sessionCookie, Value: session}}
	request := func(method, path string) *httptest.ResponseRecorder {
		return makeRequest(app, method, path, testOrigin, cookies)
	}
	expect := func(response *httptest.ResponseRecorder, status int) {
		t.Helper()
		if response.Code != status {
			t.Fatalf("expected HTTP %d, got %d: %s", status, response.Code, response.Body.String())
		}
	}
	begin := func(t *testing.T, code string) string {
		t.Helper()
		res := request("POST", resourcePath+"/start")
		if res.Code != http.StatusSeeOther {
			t.Fatalf("start authorization: HTTP %d", res.Code)
		}
		location, err := url.Parse(res.Header().Get("Location"))
		if err != nil || location.Query().Get("client_id") != clientID ||
			location.Query().Get("scope") != strings.Join(resourceScopes[:], " ") ||
			location.Query().Get("code_challenge_method") != "S256" {
			t.Fatal("start did not send the dedicated PKCE resource request")
		}
		claimsNonce.Store(location.Query().Get("nonce"))
		return resourceCallback + "?" + url.Values{"state": {location.Query().Get("state")}, "code": {code}}.Encode()
	}
	expect(request("GET", repoPath), 409)
	expect(makeRequest(app, "POST", resourcePath+"/start", "http://other.invalid", cookies), 403)
	for _, mode := range []int32{1, 2} {
		grantMode.Store(mode)
		expect(request("GET", begin(t, "invalid")), 403)
		expect(request("GET", repoPath), 409)
	}
	grantMode.Store(0)
	callback := begin(t, "accepted")
	expect(request("GET", callback), 303)
	expect(request("GET", callback), 400)
	repo := request("GET", repoPath)
	expect(repo, 200)
	if !strings.Contains(repo.Body.String(), `"id":"9007199254740993"`) || strings.Contains(repo.Body.String(), "access-10") {
		t.Fatal("repository output did not preserve the ID or exposed credential material")
	}
	repoCode.Store(http.StatusNotFound)
	expect(request("GET", repoPath), 403)
	repoCode.Store(http.StatusServiceUnavailable)
	expect(request("GET", repoPath), 503)
	repoCode.Store(http.StatusOK)

	expire := func() {
		t.Helper()
		if _, err := owner.Exec(ctx, `UPDATE radishforge.gitea_resource_grants
SET access_expires_at = statement_timestamp() WHERE workbench_issuer = $1`, service.issuer); err != nil {
			t.Fatal(err)
		}
	}
	expire()
	response := make(chan *httptest.ResponseRecorder, 1)
	go func() { response <- request("GET", repoPath) }()
	select {
	case <-refreshStarted:
	case res := <-response:
		t.Fatalf("refresh was not started: %d %s", res.Code, res.Body.String())
	case <-time.After(8 * time.Second):
		t.Fatal("refresh did not reach the fixture")
	}
	parallel := request("GET", repoPath)
	stopped := request("POST", resourcePath+"/stop")
	replacement := request("GET", begin(t, "replacement"))
	close(releaseRefresh)
	expect(parallel, 409)
	expect(stopped, 303)
	expect(replacement, 303)
	expect(<-response, 409)
	expect(request("GET", repoPath), 200)
	expire()
	expect(request("GET", repoPath), 503)
	expect(request("GET", repoPath), 409)
	if refreshCalls.Load() != 2 {
		t.Fatal("a concurrent or unknown refresh was replayed")
	}
	expect(request("POST", resourcePath+"/stop"), 303)
	held := begin(t, "held")
	go func() { response <- request("GET", held) }()
	select {
	case <-callbackStarted:
	case res := <-response:
		t.Fatalf("callback was not started: %d %s", res.Code, res.Body.String())
	case <-time.After(8 * time.Second):
		t.Fatal("callback did not reach the fixture")
	}
	stopped = request("POST", resourcePath+"/stop")
	close(releaseCallback)
	expect(stopped, 303)
	expect(<-response, 409)
	// A new service instance must read the durable stopped state.
	restarted := *service
	app = http.NewServeMux()
	Register(app, &restarted)
	expect(request("GET", repoPath), 409)
	status := request("GET", resourcePath)
	expect(status, 200)
	if !strings.Contains(status.Body.String(), `"status":"stopped","upstream_status":"unknown"`) {
		t.Fatal("local stop must persist while upstream revocation remains unknown")
	}
	var deleted bool
	err = owner.QueryRow(ctx, `SELECT credentials IS NULL FROM radishforge.gitea_resource_grants
WHERE workbench_issuer = $1`, service.issuer).Scan(&deleted)
	if err != nil || !deleted {
		t.Fatal("stopped authorization retained stored credentials or could not be inspected")
	}

	testCodeReadStop(t, &restarted, mux, app, cookies, func(t *testing.T) {
		if res := request("GET", begin(t, "resume-code")); res.Code != http.StatusSeeOther {
			t.Fatalf("resume authorization: HTTP %d", res.Code)
		}
	})
}

func testCodeReadStop(t *testing.T, service *Service, upstream *http.ServeMux, app http.Handler, cookies []*http.Cookie, resume func(*testing.T)) {
	// Finish the local stop inside a chosen upstream GET, before its successful
	// response reaches the reader. No timer or artificial network delay needed.
	var calls, stopAt atomic.Int32
	respond := func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer access-10" {
			t.Error("code read did not use the user's grant")
		}
		if calls.Add(1) == stopAt.Load() {
			res := makeRequest(app, "POST", resourcePath+"/stop", testOrigin, cookies)
			if res.Code != http.StatusSeeOther {
				t.Errorf("stop during read: HTTP %d", res.Code)
			}
		}
		if r.URL.Path == "/api/v1/repositories/49" {
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 49, "full_name": "alice/sample", "private": true})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"path": "private.txt", "type": "file", "size": 4, "encoding": "base64", "content": "dGVzdA==",
		})
	}
	upstream.HandleFunc("GET /api/v1/repositories/49", respond)
	upstream.HandleFunc("GET /api/v1/repos/alice/sample/contents/private.txt", respond)
	req := httptest.NewRequest("GET", testOrigin+"/", nil)
	req.AddCookie(cookies[0])
	session := service.OpenRepositorySession(t.Context(), httptest.NewRecorder(), req)
	if session == nil {
		t.Fatal("missing repository session")
	}
	read := func() (CodeResult, error) {
		return session.ReadCode(t.Context(), session.InstanceID(), 49, CodeQuery{View: "files", Path: "private.txt", Page: 1})
	}
	for _, tc := range []struct {
		name string
		stop int32
	}{
		{"stop during file read", 2},
		{"stop during repository confirmation", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resume(t)
			calls.Store(0)
			stopAt.Store(tc.stop)
			for _, phase := range []string{"in-flight", "after stop"} {
				view, err := read()
				if !errors.Is(err, errResourceChanged) || view.File != nil || view.Repository.ID != "" {
					t.Errorf("%s: expected a rejected read with no repository or file, got err=%v", phase, err)
				}
				if got := calls.Load(); got != tc.stop {
					t.Errorf("%s: got %d upstream calls, want %d", phase, got, tc.stop)
				}
			}
		})
	}
	resume(t)
	calls.Store(0)
	stopAt.Store(0)
	view, err := read()
	if err != nil || calls.Load() != 3 || view.File == nil || view.File.Text == nil || *view.File.Text != "test" {
		t.Fatal("fresh authorization did not restore the verified code read")
	}
}
