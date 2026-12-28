package identity

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestGiteaBindingProfileMatchesM0(t *testing.T) {
	data, err := os.ReadFile("../../tests/contracts/gitea-upstream/gitea-auth-profile.json")
	if err != nil {
		t.Fatal(err)
	}
	var recorded struct {
		ProviderVersion string `json:"provider_version"`
		Profiles        map[string]struct {
			Scopes []string `json:"scopes"`
		} `json:"profiles"`
	}
	if err := json.Unmarshal(data, &recorded); err != nil {
		t.Fatal(err)
	}
	if recorded.ProviderVersion != giteaBindingVersion || !slices.Equal(recorded.Profiles["identity"].Scopes, giteaBindingScopes[:]) {
		t.Fatal("Gitea binding profile differs from the measured M0 identity profile")
	}
}

func TestGiteaBindingProof(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name         string
		scope        string
		active       bool
		accountID    int64
		accountCode  int
		accountCalls int32
		version      string
		accepted     bool
	}{
		{"verified", "read:user openid public-only email profile", true, 9007199254740993, 200, 1, giteaBindingVersion, true},
		{"missing public-only", "openid email profile read:user", true, 9007199254740993, 200, 0, giteaBindingVersion, false},
		{"extra resource permission", "openid public-only email profile read:user read:repository", true, 9007199254740993, 200, 0, giteaBindingVersion, false},
		{"duplicate scope", "openid public-only email email read:user", true, 9007199254740993, 200, 0, giteaBindingVersion, false},
		{"inactive grant", "openid public-only email profile read:user", false, 9007199254740993, 200, 0, giteaBindingVersion, false},
		{"wrong version", "openid public-only email profile read:user", true, 9007199254740993, 200, 0, "28.2.1", false},
		{"different user", "openid public-only email profile read:user", true, 7, 200, 1, giteaBindingVersion, false},
		{"account denied", "openid public-only email profile read:user", true, 9007199254740993, 403, 1, giteaBindingVersion, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			const upstreamSubject = "9007199254740993"
			const accessToken = "synthetic-gitea-access"
			var accountCalls atomic.Int32
			var issuer string
			mux := http.NewServeMux()
			mux.HandleFunc("POST /login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
				if r.ParseForm() != nil || r.Form.Get("client_secret") != testSecret || r.Form.Get("code_verifier") != "test-verifier" ||
					r.Form.Get("client_id") != testClient || r.Form.Get("redirect_uri") != testOrigin+bindingCallbackPath {
					t.Error("unverified Gitea token exchange parameters")
					http.Error(w, "invalid fixture", 400)
					return
				}
				token, err := signTestToken(key, map[string]any{
					"iss": issuer, "sub": upstreamSubject, "aud": testClient, "exp": time.Now().Add(time.Minute).Unix(),
					"nonce": "test-nonce",
				})
				if err != nil {
					t.Error(err)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{"id_token": token, "token_type": "bearer", "access_token": accessToken})
			})
			mux.HandleFunc("GET /login/oauth/keys", func(w http.ResponseWriter, _ *http.Request) {
				encode := base64.RawURLEncoding.EncodeToString
				_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
					"kty": "RSA", "alg": "RS256", "kid": "test-key", "n": encode(key.N.Bytes()),
					"e": encode(big.NewInt(int64(key.E)).Bytes()),
				}}})
			})
			mux.HandleFunc("POST /login/oauth/introspect", func(w http.ResponseWriter, r *http.Request) {
				id, secret, ok := r.BasicAuth()
				if !ok || id != testClient || secret != testSecret || r.FormValue("token") != accessToken {
					t.Error("unverified Gitea introspection parameters")
					http.Error(w, "invalid fixture", 400)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"active": test.active, "sub": upstreamSubject, "scope": test.scope})
			})
			mux.HandleFunc("GET /api/v1/version", func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer "+accessToken || r.URL.RawQuery != "" {
					t.Error("version proof did not use the granted bearer token")
				}
				_ = json.NewEncoder(w).Encode(map[string]string{"version": test.version})
			})
			mux.HandleFunc("GET /api/v1/user", func(w http.ResponseWriter, r *http.Request) {
				accountCalls.Add(1)
				if r.Header.Get("Authorization") != "Bearer "+accessToken || strings.Contains(r.URL.RawQuery, accessToken) {
					t.Error("current account proof did not use bearer header only")
				}
				w.WriteHeader(test.accountCode)
				_ = json.NewEncoder(w).Encode(map[string]any{"id": test.accountID, "login": "fixture-account"})
			})
			server := httptest.NewTLSServer(mux)
			t.Cleanup(server.Close)
			issuer = server.URL
			binding, err := configureGitea(t.Context(), giteaConfig{
				InstanceID: "test-forge", Issuer: issuer, ClientID: testClient, ClientSecret: testSecret,
			}, testOrigin, server.Client().Transport)
			if err != nil {
				t.Fatal(err)
			}
			account, err := binding.account(t.Context(), "test-code", "test-verifier", "test-nonce")
			if (err == nil) != test.accepted || accountCalls.Load() != test.accountCalls {
				t.Fatalf("proof result = %v, current account calls = %d", err, accountCalls.Load())
			}
			if test.accepted && (account.ID != upstreamSubject || account.Login != "fixture-account") {
				t.Fatalf("unexpected account proof: %+v", account)
			}
		})
	}
}
