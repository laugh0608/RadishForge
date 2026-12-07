package identity

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"
)

const resourceAnchor = "/#gitea-resource"

var (
	errResourceChanged = errors.New("Gitea resource authorization changed or is not usable")
	repositoryName     = regexp.MustCompile(`^[[:alnum:]_.-]{1,100}$`)
)

func (s *Service) registerResources(mux *http.ServeMux) {
	mux.HandleFunc("GET "+resourcePath, s.getResourceAuthorization)
	mux.HandleFunc("POST "+resourcePath+"/start", s.startResourceAuthorization)
	mux.HandleFunc("GET "+resourceCallback, s.resourceAuthorizationCallback)
	mux.HandleFunc("POST "+resourcePath+"/stop", s.stopResourceAuthorization)
	mux.HandleFunc("GET "+resourcePath+"/repository", s.readResourceRepository)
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

func (s *Service) getResourceAuthorization(w http.ResponseWriter, r *http.Request) {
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
	if grant.phase == "active" && s.resources.keys[grant.keyID] == nil {
		grant.phase = "unknown"
	}
	writeResourceJSON(w, struct {
		Status         string `json:"status"`
		UpstreamStatus string `json:"upstream_status"`
	}{grant.phase, "unknown"})
}

func (s *Service) startResourceAuthorization(w http.ResponseWriter, r *http.Request) {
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
	destination := s.resources.upstream.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier))
	http.Redirect(w, r, destination, http.StatusSeeOther)
}

func (s *Service) resourceAuthorizationCallback(w http.ResponseWriter, r *http.Request) {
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
	parsed, err := parseCallback(r, s.resources.upstream.issuer)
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
	http.Redirect(w, r, resourceAnchor, http.StatusSeeOther)
}

func (s *Service) exchangeResourceAuthorization(ctx context.Context, p resourcePrincipal, revision []byte, code, verifier, nonce string) error {
	token, account, err := s.resources.upstream.exchangeGrant(ctx, code, verifier, nonce)
	if err != nil {
		return err
	}
	if account.ID != p.userID {
		return errIdentityRejected
	}
	credentials, err := s.resources.seal(p, revision, token)
	if err != nil {
		return err
	}
	return s.activateResourceGrant(ctx, p, revision, credentials, token.Expiry)
}

func (s *Service) stopResourceAuthorization(w http.ResponseWriter, r *http.Request) {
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
	http.Redirect(w, r, resourceAnchor, http.StatusSeeOther)
}

func (s *Service) failResourceOperation(ctx context.Context, p resourcePrincipal, revision []byte, previousPhase string, cause error) error {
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
	if !allowResourceWriteTime(w, 35*time.Second) {
		return
	}
	p, session := s.resourceRequest(ctx, w, r)
	if session == nil {
		return
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	owner, name := query.Get("owner"), query.Get("repo")
	if err != nil || len(query["owner"]) != 1 || len(query["repo"]) != 1 || len(query) != 2 ||
		!validRepositoryName(owner) || !validRepositoryName(name) {
		http.Error(w, "a valid repository owner and name are required", http.StatusBadRequest)
		return
	}
	access, revision, err := s.resourceAccess(ctx, p)
	if err != nil {
		writeResourceError(w, err)
		return
	}
	if !s.allowRepositoryResponse(ctx, w, p, session, revision) {
		return
	}
	var result struct {
		ID       int64  `json:"id"`
		FullName string `json:"full_name"`
		Private  *bool  `json:"private"`
	}
	err = s.resources.upstream.readJSON(ctx, http.MethodGet, "/api/v1/repos/"+owner+"/"+name, nil, access, &result)
	if err != nil {
		switch {
		case errors.Is(err, giteaHTTPDenial(http.StatusUnauthorized)):
			err = s.failResourceOperation(ctx, p, revision, "active", err)
		case errors.Is(err, errIdentityRejected):
			http.Error(w, "repository is unavailable to this Gitea account", http.StatusForbidden)
			return
		}
		writeResourceError(w, err)
		return
	}
	if result.ID < 1 || !strings.EqualFold(result.FullName, owner+"/"+name) || result.Private == nil {
		writeResourceError(w, errProviderUnavailable)
		return
	}
	if s.allowRepositoryResponse(ctx, w, p, session, revision) {
		writeResourceJSON(w, struct {
			ID       string `json:"id"`
			FullName string `json:"full_name"`
			Private  bool   `json:"private"`
		}{strconv.FormatInt(result.ID, 10), result.FullName, *result.Private})
	}
}

func validRepositoryName(name string) bool {
	return name != "." && name != ".." && repositoryName.MatchString(name)
}

func (s *Service) allowRepositoryResponse(ctx context.Context, w http.ResponseWriter, p resourcePrincipal, session, revision []byte) bool {
	allowed, err := s.resourceReadAllowed(ctx, p, session, revision)
	if err != nil {
		writeResourceError(w, err)
		return false
	}
	if !allowed {
		writeResourceError(w, errResourceChanged)
	}
	return allowed
}

func (s *Service) resourceAccess(ctx context.Context, p resourcePrincipal) (access string, revision []byte, err error) {
	grant, err := s.resourceGrant(ctx, p, true)
	if err != nil {
		return "", nil, err
	}
	if grant.phase != "active" {
		return "", nil, errResourceChanged
	}
	tokens, err := s.resources.unseal(p, grant)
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

func (s *Service) refreshResourceAccess(ctx context.Context, p resourcePrincipal, revision []byte, refresh string) (string, error) {
	token, err := s.resources.refresh(ctx, refresh, p.userID)
	if err != nil {
		return "", err
	}
	credentials, err := s.resources.seal(p, revision, token)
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
