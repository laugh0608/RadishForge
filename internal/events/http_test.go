package events

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const fixtureDelivery = "243c64d5-63a5-4cf2-ad71-a25322620e48"

func fixturePush(repo int64, ref string) string {
	return fmt.Sprintf(`{"repository":{"id":%d},"ref":%q,"before":%q,"after":%q}`,
		repo, ref, strings.Repeat("a", 40), strings.Repeat("b", 40))
}

func signedPush(method, path, body string, key []byte) *http.Request {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Gitea-Delivery", fixtureDelivery)
	request.Header.Set("X-Gitea-Event", "push")
	request.Header.Set("X-Gitea-Signature", hex.EncodeToString(mac.Sum(nil)))
	return request
}

func TestGiteaWebhookRejectsBeforePersistence(t *testing.T) {
	key := []byte("synthetic-signing-key-for-tests-only")
	service := &Service{store: store{source: source{instance: "test", repoID: 49, branch: "main"}}, signingKey: key}
	mux := http.NewServeMux()
	service.Register(mux)
	for _, test := range []struct {
		name   string
		body   string
		status int
		change func(*http.Request)
	}{
		{"missing signature before JSON", "{", 401, func(r *http.Request) { r.Header.Del("X-Gitea-Signature") }},
		{"body changed after signing", fixturePush(49, "refs/heads/main"), 401, func(r *http.Request) {
			// Keep a valid payload of the same length. Signature verification must precede repository checks.
			r.Body = io.NopCloser(strings.NewReader(fixturePush(50, "refs/heads/main")))
		}},
		{"valid signature invalid JSON", "{", 400, nil},
		{"duplicated signature", fixturePush(49, "refs/heads/main"), 401, func(r *http.Request) {
			r.Header.Add("X-Gitea-Signature", r.Header.Get("X-Gitea-Signature"))
		}},
		{"wrong media type", "payload=", 415, func(r *http.Request) {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}},
		{"oversized body", strings.Repeat("a", maxEventBody+1), 413, nil},
		{"missing delivery", fixturePush(49, "refs/heads/main"), 400, func(r *http.Request) { r.Header.Del("X-Gitea-Delivery") }},
		{"duplicate delivery headers", fixturePush(49, "refs/heads/main"), 400, func(r *http.Request) {
			r.Header.Add("X-Gitea-Delivery", fixtureDelivery)
		}},
		{"wrong repository", fixturePush(99, "refs/heads/main"), 403, nil},
		{"other branch", fixturePush(49, "refs/heads/topic"), 204, nil},
		{"unsupported event", fixturePush(49, "refs/heads/main"), 422, func(r *http.Request) { r.Header.Set("X-Gitea-Event", "issues") }},
	} {
		t.Run(test.name, func(t *testing.T) {
			req := signedPush("POST", "/api/v1/webhooks/gitea/test", test.body, key)
			if test.change != nil {
				test.change(req)
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, req)
			if response.Code != test.status {
				t.Fatalf("got HTTP %d, want %d; %s", response.Code, test.status, response.Body.String())
			}
		})
	}
}
