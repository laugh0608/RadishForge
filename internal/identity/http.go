package identity

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"
)

const (
	loginCookie   = "__Host-rf-oidc"
	sessionCookie = "__Host-rf-session"
)

func Register(mux *http.ServeMux, s *Service) {
	mux.HandleFunc("GET /api/v1/auth/session", s.session)
	if s != nil {
		mux.HandleFunc("POST /api/v1/auth/login", s.login)
		mux.HandleFunc("GET "+callbackPath, s.callback)
		mux.HandleFunc("POST /api/v1/auth/logout", s.logout)
		if s.binding != nil {
			mux.HandleFunc("GET /api/v1/auth/gitea", s.getBinding)
			mux.HandleFunc("POST /api/v1/auth/gitea/start", s.startBinding)
			mux.HandleFunc("GET "+bindingCallbackPath, s.bindingCallback)
			mux.HandleFunc("POST /api/v1/auth/gitea/confirm", s.confirmGiteaBinding)
			mux.HandleFunc("POST /api/v1/auth/gitea/unbind", s.unbindGiteaAccount)
		}
		if s.resources != nil {
			resourceGrantService{s, s.resources}.register(mux)
			mux.HandleFunc("GET "+resourcePath+"/repository", s.readResourceRepository)
		}
		if s.issueWrites != nil {
			resourceGrantService{s, s.issueWrites}.register(mux)
		}
	}
}

func (s *Service) login(w http.ResponseWriter, r *http.Request) {
	privateResponse(w)
	if !s.sameOrigin(r) {
		http.Error(w, "unexpected request origin", http.StatusForbidden)
		return
	}
	state, browser := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	nonce, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := s.startLogin(ctx, state, browser, nonce, verifier); err != nil {
		http.Error(w, "could not start login", http.StatusServiceUnavailable)
		return
	}
	setCookie(w, loginCookie, browser, int(loginLifetime.Seconds()))
	destination := s.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier))
	http.Redirect(w, r, destination, http.StatusSeeOther)
}

func (s *Service) callback(w http.ResponseWriter, r *http.Request) {
	privateResponse(w)
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	query, err := parseCallback(r, s.issuer)
	browser := cookieHash(r, loginCookie)
	if !s.matchesHost(r) || err != nil || browser == nil {
		http.Error(w, "invalid OIDC callback", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	nonce, verifier, err := s.consumeLogin(ctx, tokenHash(query.state), browser)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "invalid or expired OIDC login", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "could not verify login request", http.StatusServiceUnavailable)
		return
	}
	setCookie(w, loginCookie, "", -1)
	if query.denied {
		http.Error(w, "OIDC login denied", http.StatusUnauthorized)
		return
	}
	subject, err := s.exchange(ctx, query.code, verifier, nonce)
	if errors.Is(err, errProviderUnavailable) {
		http.Error(w, "OIDC issuer unavailable", http.StatusServiceUnavailable)
		return
	}
	if err != nil {
		http.Error(w, "OIDC identity rejected", http.StatusUnauthorized)
		return
	}
	id := oauth2.GenerateVerifier()
	if err := s.newSession(ctx, tokenHash(id), cookieHash(r, sessionCookie), subject); err != nil {
		http.Error(w, "could not establish session", http.StatusServiceUnavailable)
		return
	}
	setCookie(w, sessionCookie, id, int(sessionLifetime.Seconds()))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

type callbackQuery struct {
	state, code string
	denied      bool
}

func parseCallback(r *http.Request, issuer string) (callbackQuery, error) {
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return callbackQuery{}, err
	}
	state, code, denied := values.Get("state"), values.Get("code"), values.Get("error")
	if len(values["state"]) != 1 || tokenHash(state) == nil || (values.Has("iss") &&
		(len(values["iss"]) != 1 || values.Get("iss") != issuer)) {
		return callbackQuery{}, errIdentityRejected
	}
	if values.Has("error") {
		if len(values["error"]) != 1 || denied == "" || values.Has("code") {
			return callbackQuery{}, errIdentityRejected
		}
		return callbackQuery{state: state, denied: true}, nil
	}
	if len(values["code"]) != 1 || code == "" || len(code) > 8192 {
		return callbackQuery{}, errIdentityRejected
	}
	return callbackQuery{state: state, code: code}, nil
}

func (s *Service) session(w http.ResponseWriter, r *http.Request) {
	privateResponse(w)
	var response struct {
		LoginEnabled  bool `json:"login_enabled"`
		Authenticated bool `json:"authenticated"`
	}
	if s != nil {
		if !s.matchesHost(r) {
			http.Error(w, "unexpected request host", http.StatusForbidden)
			return
		}
		response.LoginEnabled = true
		if id := cookieHash(r, sessionCookie); id != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()
			authenticated, err := s.activeSession(ctx, id)
			if err != nil {
				http.Error(w, "could not verify session", http.StatusServiceUnavailable)
				return
			}
			response.Authenticated = authenticated
			if !authenticated {
				setCookie(w, sessionCookie, "", -1)
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) {
	privateResponse(w)
	if !s.sameOrigin(r) {
		http.Error(w, "unexpected request origin", http.StatusForbidden)
		return
	}
	if id := cookieHash(r, sessionCookie); id != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := s.revokeSession(ctx, id); err != nil {
			http.Error(w, "could not revoke session", http.StatusServiceUnavailable)
			return
		}
	}
	setCookie(w, sessionCookie, "", -1)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Service) sameOrigin(r *http.Request) bool {
	values := r.Header.Values("Origin")
	return s.matchesHost(r) && len(values) == 1 && values[0] == s.publicOrigin
}

func (s *Service) matchesHost(r *http.Request) bool {
	return origin(&url.URL{Scheme: s.publicScheme, Host: r.Host}) == s.publicOrigin
}

func privateResponse(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
}

func cookieHash(r *http.Request, name string) []byte {
	cookies := r.CookiesNamed(name)
	if len(cookies) != 1 {
		return nil
	}
	return tokenHash(cookies[0].Value)
}

func setCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: maxAge,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}
