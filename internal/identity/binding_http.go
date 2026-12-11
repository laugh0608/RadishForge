package identity

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/oauth2"
)

func (s *Service) requestBindingSession(ctx context.Context, w http.ResponseWriter, r *http.Request) []byte {
	privateResponse(w)
	readOnly := r.Method == http.MethodGet || r.Method == http.MethodHead
	if !s.matchesHost(r) || (!readOnly && !s.sameOrigin(r)) {
		http.Error(w, "unexpected request origin", http.StatusForbidden)
		return nil
	}
	session := cookieHash(r, sessionCookie)
	if session == nil {
		http.Error(w, "workbench login required", http.StatusUnauthorized)
		return nil
	}
	err := s.bindingSession(ctx, session)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "workbench login required", http.StatusUnauthorized)
		return nil
	}
	if err != nil {
		http.Error(w, "could not verify workbench session", http.StatusServiceUnavailable)
		return nil
	}
	return session
}

func (s *Service) getBinding(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	session := s.requestBindingSession(ctx, w, r)
	if session == nil {
		return
	}
	status, err := s.bindingStatus(ctx, session)
	if err != nil {
		http.Error(w, "could not read Gitea binding", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(status)
}

func (s *Service) startBinding(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 7*time.Second)
	defer cancel()
	session := s.requestBindingSession(ctx, w, r)
	if session == nil {
		return
	}
	state, nonce, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	if err := s.beginBinding(ctx, session, tokenHash(state), nonce, verifier); err != nil {
		writeBindingError(w, err)
		return
	}
	destination := s.binding.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier))
	http.Redirect(w, r, destination, http.StatusSeeOther)
}

func (s *Service) bindingCallback(w http.ResponseWriter, r *http.Request) {
	privateResponse(w)
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	session := s.requestBindingSession(ctx, w, r)
	if session == nil {
		return
	}
	parsed, err := parseCallback(r, s.binding.issuer)
	if err != nil {
		http.Error(w, "invalid Gitea callback", http.StatusBadRequest)
		return
	}
	state := tokenHash(parsed.state)
	nonce, verifier, err := s.consumeBinding(ctx, session, state)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "invalid or expired Gitea binding request", http.StatusBadRequest)
		return
	}
	if err != nil {
		writeBindingError(w, err)
		return
	}
	if parsed.denied {
		http.Error(w, "Gitea authorization denied", http.StatusUnauthorized)
		return
	}
	account, err := s.binding.account(ctx, parsed.code, verifier, nonce)
	if errors.Is(err, errIdentityRejected) {
		http.Error(w, "Gitea account could not be verified", http.StatusUnauthorized)
		return
	}
	if err != nil {
		writeBindingError(w, err)
		return
	}
	if err := s.proposeBinding(ctx, session, state, account); err != nil {
		writeBindingError(w, err)
		return
	}
	http.Redirect(w, r, "/#gitea-binding", http.StatusSeeOther)
}

func (s *Service) confirmGiteaBinding(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	session := s.requestBindingSession(ctx, w, r)
	if session == nil {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	if r.ParseForm() != nil || len(r.PostForm["confirmation"]) != 1 {
		http.Error(w, "invalid binding confirmation", http.StatusBadRequest)
		return
	}
	state := confirmationHash(r.PostForm.Get("confirmation"))
	if state == nil {
		http.Error(w, "invalid binding confirmation", http.StatusBadRequest)
		return
	}
	if err := s.confirmBinding(ctx, session, state); err != nil {
		writeBindingError(w, err)
		return
	}
	http.Redirect(w, r, "/#gitea-binding", http.StatusSeeOther)
}

func (s *Service) unbindGiteaAccount(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	session := s.requestBindingSession(ctx, w, r)
	if session == nil {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	if r.ParseForm() != nil || len(r.PostForm["binding_id"]) != 1 {
		http.Error(w, "invalid Gitea unbind confirmation", http.StatusBadRequest)
		return
	}
	id := r.PostForm.Get("binding_id")
	var parsed pgtype.UUID
	if len(id) != 36 || parsed.Scan(id) != nil || parsed.String() != id {
		http.Error(w, "invalid Gitea unbind confirmation", http.StatusBadRequest)
		return
	}
	if err := s.unbindAccount(ctx, session, id); err != nil {
		writeBindingError(w, err)
		return
	}
	http.Redirect(w, r, "/#gitea-unbound", http.StatusSeeOther)
}

func writeBindingError(w http.ResponseWriter, err error) {
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, errBindingConflict) {
		http.Error(w, "binding changed, expired or is already claimed", http.StatusConflict)
		return
	}
	http.Error(w, "Gitea binding is temporarily unavailable", http.StatusServiceUnavailable)
}
