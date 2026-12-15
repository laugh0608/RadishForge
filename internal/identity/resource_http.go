package identity

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"
)

var (
	errResourceChanged = errors.New("Gitea resource authorization changed or is not usable")
	repositoryName     = regexp.MustCompile(`^[[:alnum:]_.-]{1,100}$`)
)

type resourceGrantService struct {
	*Service
	authorization *resourceAuthorization
}

func (s resourceGrantService) register(mux *http.ServeMux) {
	path := s.authorization.purpose.path
	mux.HandleFunc("GET "+path, s.getResourceAuthorization)
	mux.HandleFunc("POST "+path+"/start", s.startResourceAuthorization)
	mux.HandleFunc("GET "+path+"/callback", s.resourceAuthorizationCallback)
	mux.HandleFunc("POST "+path+"/stop", s.stopResourceAuthorization)
}

func (s *Service) resourceRequest(ctx context.Context, w http.ResponseWriter, r *http.Request) (resourcePrincipal, []byte) {
	session := s.requestBindingSession(ctx, w, r)
	if session == nil {
		return resourcePrincipal{}, nil
	}
	principal, err := s.resourcePrincipal(ctx, session)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "a confirmed Gitea account is required", http.StatusConflict)
		return resourcePrincipal{}, nil
	}
	if err != nil {
		writeResourceError(w, err)
		return resourcePrincipal{}, nil
	}
	return principal, session
}

func (s resourceGrantService) getResourceAuthorization(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	principal, session := s.resourceRequest(ctx, w, r)
	if session == nil {
		return
	}
	grant, err := s.resourceGrant(ctx, principal, false)
	if err != nil {
		writeResourceError(w, err)
		return
	}
	if grant.phase == "active" && s.authorization.keys[grant.keyID] == nil {
		grant.phase = "unknown"
	}
	writeResourceJSON(w, struct {
		Status         string `json:"status"`
		UpstreamStatus string `json:"upstream_status"`
	}{grant.phase, "unknown"})
}

func (s resourceGrantService) startResourceAuthorization(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	principal, session := s.resourceRequest(ctx, w, r)
	if session == nil {
		return
	}
	state, nonce, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	if err := s.beginResourceAuthorization(ctx, principal, session, tokenHash(state), nonce, verifier); err != nil {
		writeResourceError(w, err)
		return
	}
	destination := s.authorization.upstream.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier))
	http.Redirect(w, r, destination, http.StatusSeeOther)
}

func (s resourceGrantService) resourceAuthorizationCallback(w http.ResponseWriter, r *http.Request) {
	privateResponse(w)
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	if !allowResourceWriteTime(w, 30*time.Second) {
		return
	}
	principal, session := s.resourceRequest(ctx, w, r)
	if session == nil {
		return
	}
	parsed, err := parseCallback(r, s.authorization.upstream.issuer)
	if err != nil {
		http.Error(w, "invalid Gitea resource callback", http.StatusBadRequest)
		return
	}
	revision := tokenHash(parsed.state)
	nonce, verifier, err := s.consumeResourceAuthorization(ctx, principal, session, revision)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "invalid, expired or stopped Gitea authorization", http.StatusBadRequest)
		return
	}
	if err != nil {
		writeResourceError(w, err)
		return
	}
	if parsed.denied {
		err = errIdentityRejected
	} else {
		err = s.exchangeResourceAuthorization(ctx, principal, revision, parsed.code, verifier, nonce)
	}
	if err != nil {
		writeResourceError(w, s.failResourceOperation(ctx, principal, revision, "verifying", err))
		return
	}
	http.Redirect(w, r, s.authorization.purpose.anchor, http.StatusSeeOther)
}

func (s resourceGrantService) exchangeResourceAuthorization(ctx context.Context, p resourcePrincipal, revision []byte, code, verifier, nonce string) error {
	token, account, err := s.authorization.upstream.exchangeGrant(ctx, code, verifier, nonce)
	if err != nil {
		return err
	}
	if account.ID != p.userID {
		return errIdentityRejected
	}
	credentials, err := s.authorization.seal(p, revision, token)
	if err != nil {
		return err
	}
	return s.activateResourceGrant(ctx, p, revision, credentials, token.Expiry)
}

func (s resourceGrantService) stopResourceAuthorization(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	principal, session := s.resourceRequest(ctx, w, r)
	if session == nil {
		return
	}
	if err := s.endResourceGrant(ctx, principal, nil, "", "stopped"); err != nil {
		writeResourceError(w, err)
		return
	}
	http.Redirect(w, r, s.authorization.purpose.anchor, http.StatusSeeOther)
}

func (s resourceGrantService) failResourceOperation(ctx context.Context, p resourcePrincipal, revision []byte, previousPhase string, cause error) error {
	if errors.Is(cause, pgx.ErrNoRows) {
		return errResourceChanged
	}
	phase := "unknown"
	if errors.Is(cause, errIdentityRejected) {
		phase = "reauthorize"
	}
	// A canceled request can leave a rotated refresh token or a consumed code at Gitea.
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if err := s.endResourceGrant(cleanup, p, revision, previousPhase, phase); err != nil {
		return errors.Join(errProviderUnavailable, err)
	}
	return cause
}

func (s *Service) readResourceRepository(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	session := s.OpenRepositorySession(ctx, w, r)
	if session == nil || !allowResourceWriteTime(w, 35*time.Second) {
		return
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(query["owner"]) != 1 || len(query["repo"]) != 1 || len(query) != 2 {
		WriteRepositoryError(w, ErrRepositoryInput)
		return
	}
	repo, err := session.LookupRepository(ctx, query.Get("owner"), query.Get("repo"))
	if err != nil {
		WriteRepositoryError(w, err)
		return
	}

	// The original metadata route keeps its existing response contract.
	writeResourceJSON(w, struct {
		ID       string `json:"id"`
		FullName string `json:"full_name"`
		Private  bool   `json:"private"`
	}{repo.ID, repo.FullName, repo.Private})
}

func validRepositoryName(name string) bool {
	return name != "." && name != ".." && repositoryName.MatchString(name)
}

func (s resourceGrantService) resourceAccess(ctx context.Context, p resourcePrincipal) (access string, revision []byte, err error) {
	grant, err := s.resourceGrant(ctx, p, true)
	if err != nil {
		return "", nil, err
	}
	if grant.phase != "active" {
		return "", nil, errResourceChanged
	}
	tokens, err := s.authorization.unseal(p, grant)
	if err != nil {
		return "", nil, s.failResourceOperation(ctx, p, grant.revision, "active", err)
	}
	if time.Until(grant.accessUntil) > 5*time.Second {
		return tokens.Access, grant.revision, nil
	}
	revision = tokenHash(oauth2.GenerateVerifier())
	if err := s.beginResourceRefresh(ctx, p, grant.revision, revision); err != nil {
		return "", nil, err
	}
	if access, err = s.refreshResourceAccess(ctx, p, revision, tokens.Refresh); err != nil {
		return "", nil, s.failResourceOperation(ctx, p, revision, "refreshing", err)
	}
	return access, revision, nil
}

func (s resourceGrantService) refreshResourceAccess(ctx context.Context, p resourcePrincipal, revision []byte, refresh string) (string, error) {
	token, err := s.authorization.refresh(ctx, refresh, p.userID)
	if err != nil {
		return "", err
	}
	credentials, err := s.authorization.seal(p, revision, token)
	if err != nil {
		return "", err
	}
	if err := s.activateResourceGrant(ctx, p, revision, credentials, token.Expiry); err != nil {
		return "", err
	}
	return token.AccessToken, nil
}

func writeResourceJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(payload)
}

func allowResourceWriteTime(w http.ResponseWriter, limit time.Duration) bool {
	// Several bounded upstream calls may be needed for one authorization or refresh.
	err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(limit))
	if err != nil && !errors.Is(err, http.ErrNotSupported) {
		writeResourceError(w, err)
		return false
	}
	return true
}

func writeResourceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, pgx.ErrNoRows), errors.Is(err, errResourceChanged):
		http.Error(w, "Gitea resource authorization changed or is not usable", http.StatusConflict)
	case errors.Is(err, errIdentityRejected):
		http.Error(w, "Gitea account or grant could not be verified", http.StatusForbidden)
	default:
		http.Error(w, "Gitea resource access could not be verified", http.StatusServiceUnavailable)
	}
}
