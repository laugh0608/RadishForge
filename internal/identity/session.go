package identity

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"time"
)

const (
	loginLifetime   = 5 * time.Minute
	sessionLifetime = 12 * time.Hour
	sessionIdle     = 30 * time.Minute
)

func tokenHash(value string) []byte {
	if len(value) != base64.RawURLEncoding.EncodedLen(32) {
		return nil
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil || len(decoded) != 32 {
		return nil
	}
	hash := sha256.Sum256(decoded)
	return hash[:]
}

func (s *Service) startLogin(ctx context.Context, state, browser, nonce, verifier string) error {
	_, err := s.db.Exec(ctx, `
WITH expired_logins AS (
    DELETE FROM radishforge.oidc_logins WHERE state_hash IN (
        SELECT state_hash FROM radishforge.oidc_logins
        WHERE expires_at <= statement_timestamp() ORDER BY expires_at LIMIT 32
    )
), expired_sessions AS (
    DELETE FROM radishforge.auth_sessions WHERE session_hash IN (
        SELECT session_hash FROM radishforge.auth_sessions
        WHERE idle_expires_at <= statement_timestamp() ORDER BY idle_expires_at LIMIT 32
    )
)
INSERT INTO radishforge.oidc_logins (state_hash, browser_hash, issuer, nonce, code_verifier, expires_at)
VALUES ($1, $2, $3, $4, $5, statement_timestamp() + make_interval(secs => $6))`,
		tokenHash(state), tokenHash(browser), s.issuer, nonce, verifier, loginLifetime.Seconds(),
	)
	return err
}

func (s *Service) consumeLogin(ctx context.Context, state, browser []byte) (nonce, verifier string, err error) {
	err = s.db.QueryRow(ctx, `
DELETE FROM radishforge.oidc_logins
WHERE state_hash = $1 AND browser_hash = $2 AND issuer = $3 AND expires_at > statement_timestamp()
RETURNING nonce, code_verifier`, state, browser, s.issuer).Scan(&nonce, &verifier)
	return nonce, verifier, err
}

func (s *Service) newSession(ctx context.Context, id, previous []byte, subject string) error {
	_, err := s.db.Exec(ctx, `
WITH previous_session AS (
    DELETE FROM radishforge.auth_sessions WHERE session_hash = $1 AND issuer = $3
)
INSERT INTO radishforge.auth_sessions (session_hash, issuer, subject, expires_at, idle_expires_at)
VALUES ($2, $3, $4, statement_timestamp() + make_interval(secs => $5),
        statement_timestamp() + make_interval(secs => $6))`,
		previous, id, s.issuer, subject, sessionLifetime.Seconds(), sessionIdle.Seconds(),
	)
	return err
}

func (s *Service) activeSession(ctx context.Context, id []byte) (bool, error) {
	result, err := s.db.Exec(ctx, `
UPDATE radishforge.auth_sessions
SET idle_expires_at = LEAST(expires_at, statement_timestamp() + make_interval(secs => $3))
WHERE session_hash = $1 AND issuer = $2 AND idle_expires_at > statement_timestamp()`,
		id, s.issuer, sessionIdle.Seconds(),
	)
	return result.RowsAffected() == 1, err
}

func (s *Service) revokeSession(ctx context.Context, id []byte) error {
	_, err := s.db.Exec(ctx, `
DELETE FROM radishforge.auth_sessions WHERE session_hash = $1 AND issuer = $2`, id, s.issuer)
	return err
}
