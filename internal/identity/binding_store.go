package identity

import (
	"context"
	"encoding/hex"
	"errors"

	"github.com/jackc/pgx/v5"
)

var errBindingConflict = errors.New("Gitea binding already exists")

type bindingCandidate struct {
	giteaAccount
	Confirmation string `json:"confirmation"`
}

type bindingStatus struct {
	InstanceID string            `json:"instance_id"`
	Binding    *giteaAccount     `json:"binding,omitempty"`
	BindingID  string            `json:"binding_id,omitempty"`
	Candidate  *bindingCandidate `json:"candidate,omitempty"`
}

func (s *Service) bindingSession(ctx context.Context, session []byte) error {
	var exists bool
	err := s.db.QueryRow(ctx, `
SELECT EXISTS (SELECT 1 FROM radishforge.auth_sessions
               WHERE session_hash = $1 AND issuer = $2 AND idle_expires_at > statement_timestamp())`,
		session, s.issuer).Scan(&exists)
	if err == nil && !exists {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Service) bindingStatus(ctx context.Context, session []byte) (bindingStatus, error) {
	result := bindingStatus{InstanceID: s.binding.instanceID}
	var binding giteaAccount
	err := s.db.QueryRow(ctx, `
SELECT b.user_id::text, b.login, b.binding_id::text
FROM radishforge.auth_sessions a JOIN radishforge.identity_bindings b
    ON b.workbench_issuer = a.issuer AND b.workbench_subject = a.subject AND b.instance_id = $3
WHERE a.session_hash = $1 AND a.issuer = $2 AND a.idle_expires_at > statement_timestamp()`,
		session, s.issuer, s.binding.instanceID).Scan(&binding.ID, &binding.Login, &result.BindingID)
	if err == nil {
		result.Binding = &binding
		return result, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return result, err
	}
	var candidate bindingCandidate
	err = s.db.QueryRow(ctx, `
SELECT f.user_id::text, f.login, encode(f.state_hash, 'hex')
FROM radishforge.gitea_binding_flows f JOIN radishforge.auth_sessions a ON a.session_hash = f.session_hash
WHERE f.session_hash = $1 AND a.issuer = $2 AND f.instance_id = $3 AND f.issuer = $4
      AND a.idle_expires_at > statement_timestamp() AND f.expires_at > statement_timestamp() AND f.phase = 'review'`,
		session, s.issuer, s.binding.instanceID, s.binding.issuer).Scan(&candidate.ID, &candidate.Login, &candidate.Confirmation)
	if err == nil {
		result.Candidate = &candidate
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return result, err
	}
	return result, nil
}

func (s *Service) beginBinding(ctx context.Context, session, state []byte, nonce, verifier string) error {
	return s.changeBinding(ctx, session, func(tx pgx.Tx, subject string) error {
		result, err := tx.Exec(ctx, `
INSERT INTO radishforge.gitea_binding_flows
    (state_hash, session_hash, instance_id, issuer, phase, nonce, code_verifier, expires_at)
SELECT $4, $1, $5, $6, 'authorizing', $7, $8, statement_timestamp() + make_interval(secs => $9)
WHERE NOT EXISTS (SELECT 1 FROM radishforge.identity_bindings b
                  WHERE (b.workbench_issuer, b.workbench_subject, b.instance_id) = ($2, $3, $5))
ON CONFLICT (session_hash, instance_id) DO UPDATE
SET state_hash = EXCLUDED.state_hash, issuer = EXCLUDED.issuer, phase = 'authorizing', nonce = EXCLUDED.nonce,
    code_verifier = EXCLUDED.code_verifier, user_id = NULL, login = NULL, expires_at = EXCLUDED.expires_at`,
			session, s.issuer, subject, state, s.binding.instanceID, s.binding.issuer, nonce, verifier, loginLifetime.Seconds())
		if err == nil && result.RowsAffected() != 1 {
			return errBindingConflict
		}
		return err
	})
}

func (s *Service) consumeBinding(ctx context.Context, session, state []byte) (nonce, verifier string, err error) {
	err = s.db.QueryRow(ctx, `
UPDATE radishforge.gitea_binding_flows f SET phase = 'verifying'
FROM radishforge.auth_sessions a
WHERE f.session_hash = a.session_hash AND a.issuer = $2 AND a.idle_expires_at > statement_timestamp()
AND f.session_hash = $1 AND f.state_hash = $3 AND f.instance_id = $4 AND f.issuer = $5
AND f.phase = 'authorizing' AND f.expires_at > statement_timestamp()
RETURNING f.nonce, f.code_verifier`, session, s.issuer, state, s.binding.instanceID, s.binding.issuer).Scan(&nonce, &verifier)
	return nonce, verifier, err
}

func (s *Service) proposeBinding(ctx context.Context, session, state []byte, account giteaAccount) error {
	result, err := s.db.Exec(ctx, `
UPDATE radishforge.gitea_binding_flows f
SET phase = 'review', nonce = NULL, code_verifier = NULL, user_id = $6::text::bigint, login = $7
FROM radishforge.auth_sessions a
WHERE f.session_hash = a.session_hash AND a.issuer = $2 AND a.idle_expires_at > statement_timestamp()
AND f.session_hash = $1 AND f.state_hash = $3 AND f.instance_id = $4 AND f.issuer = $5
AND f.phase = 'verifying' AND f.expires_at > statement_timestamp()`,
		session, s.issuer, state, s.binding.instanceID, s.binding.issuer, account.ID, account.Login)
	if err == nil && result.RowsAffected() != 1 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Service) confirmBinding(ctx context.Context, session, state []byte) error {
	return s.changeBinding(ctx, session, func(tx pgx.Tx, subject string) error {
		var id int64
		var login string
		if err := tx.QueryRow(ctx, `
DELETE FROM radishforge.gitea_binding_flows
WHERE session_hash = $1 AND state_hash = $2 AND instance_id = $3 AND issuer = $4
AND phase = 'review' AND expires_at > statement_timestamp()
RETURNING user_id, login`, session, state, s.binding.instanceID, s.binding.issuer).Scan(&id, &login); err != nil {
			return err
		}
		result, err := tx.Exec(ctx, `
INSERT INTO radishforge.identity_bindings (workbench_issuer, workbench_subject, instance_id, verified_issuer, user_id, login)
VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT DO NOTHING`, s.issuer, subject, s.binding.instanceID, s.binding.issuer, id, login)
		if err == nil && result.RowsAffected() != 1 {
			return errBindingConflict
		}
		return err
	})
}

func (s *Service) unbindAccount(ctx context.Context, session []byte, bindingID string) error {
	return s.changeBinding(ctx, session, func(tx pgx.Tx, subject string) error {
		// Removing the exact binding cascades to all credentials and resource flows for it.
		deleted, err := tx.Exec(ctx, `
DELETE FROM radishforge.identity_bindings
WHERE (workbench_issuer, workbench_subject, instance_id, binding_id) = ($1, $2, $3, $4::text::uuid)`,
			s.issuer, subject, s.binding.instanceID, bindingID)
		if err != nil {
			return err
		}
		if deleted.RowsAffected() != 1 {
			return pgx.ErrNoRows
		}
		_, err = tx.Exec(ctx, `
DELETE FROM radishforge.gitea_binding_flows f USING radishforge.auth_sessions a
WHERE f.session_hash = a.session_hash AND (a.issuer, a.subject, f.instance_id) = ($1, $2, $3)`,
			s.issuer, subject, s.binding.instanceID)
		return err
	})
}

func (s *Service) changeBinding(ctx context.Context, session []byte, change func(pgx.Tx, string) error) error {
	return pgx.BeginTxFunc(ctx, s.db, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var subject string
		if err := tx.QueryRow(ctx, `
SELECT subject FROM radishforge.auth_sessions
WHERE session_hash = $1 AND issuer = $2 AND idle_expires_at > statement_timestamp()
FOR KEY SHARE`, session, s.issuer).Scan(&subject); err != nil {
			return err
		}
		if err := lockGiteaBinding(ctx, tx, s.issuer, subject, s.binding.instanceID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT subject FROM radishforge.auth_sessions
WHERE session_hash = $1 AND issuer = $2 AND idle_expires_at > statement_timestamp()`, session, s.issuer).Scan(&subject); err != nil {
			return err
		}
		return change(tx, subject)
	})
}

// Serialize binding changes and new resource flows across all sessions of an identity.
func lockGiteaBinding(ctx context.Context, tx pgx.Tx, issuer, subject, instance string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(
jsonb_build_array('radishforge:gitea-binding', $1::text, $2::text, $3::text)::text, 0))`, issuer, subject, instance)
	return err
}

func confirmationHash(value string) []byte {
	if len(value) != 64 {
		return nil
	}
	state, err := hex.DecodeString(value)
	if err != nil {
		return nil
	}
	return state
}
