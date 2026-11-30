package identity

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/laugh0608/RadishForge/internal/database"
	"golang.org/x/oauth2"
)

const (
	testOrigin      = "https://forge.example.test"
	testClient      = "radishforge-test"
	testSecret      = "synthetic-client-secret"
	testAccessToken = "synthetic-provider-access-token"
)

type testGrant struct {
	challenge string
	claims    map[string]any
	key       *rsa.PrivateKey
}

type testIssuer struct {
	server    *httptest.Server
	key       *rsa.PrivateKey
	grants    sync.Map
	exchanges atomic.Int32
}

func newTestIssuer(t *testing.T, key *rsa.PrivateKey, tokenEndpointOverride string) *testIssuer {
	t.Helper()
	f := &testIssuer{key: key}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		issuer := f.server.URL
		tokenEndpoint := issuer + "/token"
		if tokenEndpointOverride != "" {
			tokenEndpoint = tokenEndpointOverride
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer": issuer, "authorization_endpoint": issuer + "/authorize", "token_endpoint": tokenEndpoint,
			"jwks_uri": issuer + "/jwks", "id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "kid": "test-key", "alg": "RS256", "use": "sig",
			"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}})
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		f.exchanges.Add(1)
		user, password, ok := r.BasicAuth()
		if !ok || user != testClient || password != testSecret || r.ParseForm() != nil ||
			r.FormValue("redirect_uri") != testOrigin+callbackPath || r.FormValue("grant_type") != "authorization_code" {
			http.Error(w, "invalid test token request", http.StatusBadRequest)
			return
		}
		entry, ok := f.grants.LoadAndDelete(r.FormValue("code"))
		if !ok || oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != entry.(testGrant).challenge {
			http.Error(w, "invalid test authorization code or PKCE verifier", http.StatusBadRequest)
			return
		}
		grant := entry.(testGrant)
		if grant.key == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		jwt, err := signTestToken(grant.key, grant.claims)
		if err != nil {
			t.Errorf("could not sign fixture token: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": testAccessToken, "refresh_token": "synthetic-provider-refresh-token",
			"token_type": "Bearer", "id_token": jwt,
		})
	})
	f.server = httptest.NewTLSServer(mux)
	t.Cleanup(f.server.Close)
	return f
}

func signTestToken(key *rsa.PrivateKey, claims map[string]any) (string, error) {
	body, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","kid":"test-key"}`))
	message := header + "." + base64.RawURLEncoding.EncodeToString(body)
	digest := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	return message + "." + base64.RawURLEncoding.EncodeToString(signature), err
}

func issueConfig(issuer string) config {
	return config{Issuer: issuer, ClientID: testClient, ClientSecret: testSecret, RedirectURI: testOrigin + callbackPath}
}

func TestDiscoveryRejectsDifferentOrigin(t *testing.T) {
	f := newTestIssuer(t, nil, "https://different.example.test/token")
	if _, err := connect(t.Context(), nil, issueConfig(f.server.URL), f.server.Client().Transport); err == nil {
		t.Fatal("discovered token endpoint on a different origin was accepted")
	}
}

func TestMissingOIDCConfigLeavesSessionDisabled(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux, nil)
	check := makeRequest(mux, http.MethodGet, "/api/v1/auth/session", "", nil)
	if check.Code != 200 || !strings.Contains(check.Body.String(), `"login_enabled":false`) {
		t.Fatalf("disabled session endpoint = %d %s", check.Code, check.Body.String())
	}
}

func makeRequest(handler http.Handler, method, path, origin string, cookies []*http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, testOrigin+path, nil)
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func requireCookie(t *testing.T, response *httptest.ResponseRecorder, name string, cleared bool) *http.Cookie {
	t.Helper()
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == name {
			if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Domain != "" || cookie.Path != "/" || (cookie.MaxAge < 0) != cleared {
				t.Fatal("session cookie attributes differ from the configured security boundary")
			}
			return cookie
		}
	}
	t.Fatalf("missing %s cookie", name)
	return nil
}

func (f *testIssuer) login(t *testing.T, mux http.Handler, change func(*testGrant)) (string, *http.Cookie) {
	t.Helper()
	begin := makeRequest(mux, http.MethodPost, "/api/v1/auth/login", testOrigin, nil)
	if begin.Code != 303 {
		t.Fatalf("could not start login: %d %s", begin.Code, begin.Body.String())
	}
	location, err := url.Parse(begin.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	query := location.Query()
	if query.Get("scope") != "openid" || query.Get("response_type") != "code" || query.Get("code_challenge_method") != "S256" ||
		tokenHash(query.Get("state")) == nil || tokenHash(query.Get("nonce")) == nil || query.Get("code_challenge") == "" ||
		location.Host != strings.TrimPrefix(f.server.URL, "https://") || strings.Contains(location.String(), testSecret) {
		t.Fatal("unexpected OIDC authorization parameters")
	}
	code := oauth2.GenerateVerifier()
	grant := testGrant{key: f.key, challenge: query.Get("code_challenge"), claims: map[string]any{
		"iss": f.server.URL, "aud": testClient, "sub": "synthetic-subject", "email": "fixture@example.test",
		"exp": time.Now().Add(time.Minute).Unix(), "iat": time.Now().Unix(), "nonce": query.Get("nonce"),
	}}
	if change != nil {
		change(&grant)
	}
	f.grants.Store(code, grant)
	callback := url.Values{"state": {query.Get("state")}, "code": {code}, "iss": {f.server.URL}}
	return callbackPath + "?" + callback.Encode(), requireCookie(t, begin, loginCookie, false)
}

func TestOIDCPostgresFlow(t *testing.T) {
	path := os.Getenv("RADISHFORGE_OIDC_TEST_DATABASE_URL_FILE")
	if path == "" {
		t.Skip("isolated and migrated rf_oidc_test PostgreSQL fixture is required")
	}
	t.Setenv(database.URLFileEnv, path)
	pool, err := database.Open(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if pool.Config().ConnConfig.Database != "rf_oidc_test" {
		t.Fatal("expected the dedicated rf_oidc_test database")
	}
	adminPath := os.Getenv("RADISHFORGE_OIDC_TEST_MIGRATOR_URL_FILE")
	if adminPath == "" {
		t.Fatal("expiry injection requires the test fixture owner URL file")
	}
	t.Setenv(database.URLFileEnv, adminPath)
	admin, err := database.Open(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	if admin.Config().ConnConfig.Database != "rf_oidc_test" {
		t.Fatal("expected the dedicated rf_oidc_test owner database")
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := newTestIssuer(t, key, "")
	service, err := connect(t.Context(), pool, issueConfig(f.server.URL), f.server.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	Register(mux, service)

	if response := makeRequest(mux, http.MethodPost, "/api/v1/auth/login", "https://elsewhere.example.test", nil); response.Code != 403 {
		t.Fatalf("cross-origin login status = %d", response.Code)
	}
	callback, browser := f.login(t, mux, nil)
	if response := makeRequest(mux, http.MethodGet, callback, "", nil); response.Code != 400 || f.exchanges.Load() != 0 {
		t.Fatal("callback without the original browser reached exchange")
	}
	if response := makeRequest(mux, http.MethodHead, callback, "", []*http.Cookie{browser}); response.Code != 405 || f.exchanges.Load() != 0 {
		t.Fatal("HEAD callback consumed a login")
	}
	if response := makeRequest(mux, http.MethodGet, callback+"&state=extra", "", []*http.Cookie{browser}); response.Code != 400 || f.exchanges.Load() != 0 {
		t.Fatal("ambiguous callback consumed a login")
	}
	response := makeRequest(mux, http.MethodGet, callback, "", []*http.Cookie{browser})
	if response.Code != 303 || response.Header().Get("Location") != "/" {
		t.Fatalf("valid callback = %d %s", response.Code, response.Body.String())
	}
	requireCookie(t, response, loginCookie, true)
	first := requireCookie(t, response, sessionCookie, false)
	if replay := makeRequest(mux, http.MethodGet, callback, "", []*http.Cookie{browser}); replay.Code != 400 || f.exchanges.Load() != 1 {
		t.Fatal("replayed callback reached the token endpoint")
	}
	var issuer, subject string
	err = pool.QueryRow(t.Context(), "SELECT issuer, subject FROM radishforge.auth_sessions WHERE session_hash = $1", tokenHash(first.Value)).Scan(&issuer, &subject)
	if err != nil || issuer != f.server.URL || subject != "synthetic-subject" {
		t.Fatal("persisted identity does not match issuer and subject")
	}
	assertSession(t, mux, first, true)
	callback, browser = f.login(t, mux, nil)
	callbackURL, err := url.Parse(callback)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(t.Context(), "UPDATE radishforge.oidc_logins SET expires_at = statement_timestamp() WHERE state_hash = $1", tokenHash(callbackURL.Query().Get("state"))); err != nil {
		t.Fatal(err)
	}
	if expired := makeRequest(mux, http.MethodGet, callback, "", []*http.Cookie{browser}); expired.Code != 400 || f.exchanges.Load() != 1 {
		t.Fatal("expired login reached the token endpoint")
	}

	for _, test := range []struct {
		name   string
		change func(*testGrant)
		status int
	}{
		{"wrong nonce", func(g *testGrant) { g.claims["nonce"] = "wrong-nonce" }, 401},
		{"wrong issuer", func(g *testGrant) { g.claims["iss"] = "https://wrong.example.test" }, 401},
		{"wrong audience", func(g *testGrant) { g.claims["aud"] = "wrong-client" }, 401},
		{"missing azp", func(g *testGrant) { g.claims["aud"] = []string{testClient, "second-client"} }, 401},
		{"expired ID token", func(g *testGrant) { g.claims["exp"] = time.Now().Add(-time.Minute).Unix() }, 401},
		{"wrong signature", func(g *testGrant) { g.key = otherKey }, 401},
		{"issuer unavailable", func(g *testGrant) { g.key = nil }, 503},
	} {
		t.Run(test.name, func(t *testing.T) {
			callback, flowCookie := f.login(t, mux, test.change)
			response := makeRequest(mux, http.MethodGet, callback, "", []*http.Cookie{flowCookie})
			if response.Code != test.status || strings.Contains(response.Body.String(), testAccessToken) || strings.Contains(response.Header().Get("Set-Cookie"), sessionCookie) {
				t.Fatalf("callback status = %d, expected %d without a session", response.Code, test.status)
			}
		})
	}

	callback, browser = f.login(t, mux, func(g *testGrant) { g.claims["sub"] = "other-subject" })
	rotated := makeRequest(mux, http.MethodGet, callback, "", []*http.Cookie{browser, first})
	if rotated.Code != 303 {
		t.Fatalf("could not rotate session: %d %s", rotated.Code, rotated.Body.String())
	}
	second := requireCookie(t, rotated, sessionCookie, false)
	if second.Value == first.Value {
		t.Fatal("session identifier did not rotate")
	}
	assertSession(t, mux, first, false)
	assertSession(t, mux, second, true)
	if response := makeRequest(mux, http.MethodPost, "/api/v1/auth/logout", "", []*http.Cookie{second}); response.Code != 403 {
		t.Fatalf("originless logout status = %d", response.Code)
	}
	assertSession(t, mux, second, true)
	logout := makeRequest(mux, http.MethodPost, "/api/v1/auth/logout", testOrigin, []*http.Cookie{second})
	if logout.Code != 303 {
		t.Fatalf("valid local logout failed: %d", logout.Code)
	}
	requireCookie(t, logout, sessionCookie, true)
	assertSession(t, mux, second, false)

	callback, browser = f.login(t, mux, nil)
	completed := makeRequest(mux, http.MethodGet, callback, "", []*http.Cookie{browser})
	third := requireCookie(t, completed, sessionCookie, false)
	if _, err := admin.Exec(t.Context(), "UPDATE radishforge.auth_sessions SET idle_expires_at = statement_timestamp() WHERE session_hash = $1", tokenHash(third.Value)); err != nil {
		t.Fatal(err)
	}
	assertSession(t, mux, third, false)
}

func assertSession(t *testing.T, mux http.Handler, cookie *http.Cookie, authenticated bool) {
	t.Helper()
	response := makeRequest(mux, http.MethodGet, "/api/v1/auth/session", "", []*http.Cookie{cookie})
	if response.Code != 200 || response.Header().Get("Cache-Control") != "no-store" ||
		strings.TrimSpace(response.Body.String()) != fmt.Sprintf(`{"login_enabled":true,"authenticated":%t}`, authenticated) {
		t.Fatalf("session state = %d %s", response.Code, response.Body.String())
	}
}
