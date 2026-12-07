package identity

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	resourceFlowLifetime = 5 * time.Minute
	resourceRefreshLimit = 45 * time.Second
)

type resourcePrincipal struct {
	issuer    string
	subject   string
	userID    string
	bindingID string
}

type storedResourceGrant struct {
	phase       string
	revision    []byte
	keyID       string
	credentials []byte
	accessUntil time.Time
}

func (s *Service) resourcePrincipal(ctx context.Context, session []byte) (resourcePrincipal, error) {
	var p resourcePrincipal
	err := s.db.QueryRow(ctx, `
SELECT a.issuer, a.subject, b.user_id::text, b.binding_id::text
FROM radishforge.auth_sessions a
JOIN radishforge.identity_bindings b
  ON (b.workbench_issuer, b.workbench_subject) = (a.issuer, a.subject)
WHERE a.session_hash = $1 AND a.issuer = $2 AND a.idle_expires_at > statement_timestamp()
  AND b.instance_id = $3 AND b.verified_issuer = $4`,
		session, s.issuer, s.resources.upstream.instanceID, s.resources.upstream.issuer).Scan(&p.issuer, &p.subject, &p.userID, &p.bindingID)
	return p, err
}

func (s *Service) resourceGrant(ctx context.Context, p resourcePrincipal, withCredentials bool) (storedResourceGrant, error) {
	var grant storedResourceGrant
	err := s.db.QueryRow(ctx, `
SELECT CASE
           WHEN phase = 'refreshing' AND operation_expires_at <= statement_timestamp() THEN 'unknown'
           WHEN phase IN ('authorizing', 'verifying') AND operation_expires_at <= statement_timestamp() THEN 'reauthorize'
           ELSE phase
       END, revision, COALESCE(key_id, ''),
       CASE WHEN $5 THEN credentials ELSE NULL END,
       COALESCE(access_expires_at, 'epoch'::timestamptz)
FROM radishforge.gitea_resource_grants g
JOIN radishforge.identity_bindings b USING (workbench_issuer, workbench_subject, instance_id)
WHERE (workbench_issuer, workbench_subject, instance_id, client_id) = ($1, $2, $3, $4)
  AND b.binding_id = $6::text::uuid`,
		p.issuer, p.subject, s.resources.upstream.instanceID, s.resources.upstream.oauth.ClientID, withCredentials, p.bindingID).
		Scan(&grant.phase, &grant.revision, &grant.keyID, &grant.credentials, &grant.accessUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return storedResourceGrant{phase: "not_authorized"}, nil
	}
	return grant, err
}

func (s *Service) beginResourceAuthorization(ctx context.Context, p resourcePrincipal, session, revision []byte, nonce, verifier string) error {
	instance := s.resources.upstream.instanceID
	return pgx.BeginTxFunc(ctx, s.db, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if err := lockGiteaBinding(ctx, tx, p.issuer, p.subject, instance); err != nil {
			return err
		}
		result, err := tx.Exec(ctx, `
INSERT INTO radishforge.gitea_resource_grants AS g
    (workbench_issuer, workbench_subject, instance_id, client_id, revision, phase,
     flow_session_hash, nonce, code_verifier, operation_expires_at)
SELECT $1, $2, $3, $4, $5, 'authorizing', $6, $7, $8,
       statement_timestamp() + make_interval(secs => $9)
FROM radishforge.auth_sessions a
JOIN radishforge.identity_bindings b
    ON (b.workbench_issuer, b.workbench_subject, b.instance_id) = (a.issuer, a.subject, $3)
WHERE (a.issuer, a.subject, a.session_hash) = ($1, $2, $6) AND a.idle_expires_at > statement_timestamp()
  AND b.binding_id = $10::text::uuid
ON CONFLICT (workbench_issuer, workbench_subject, instance_id) DO UPDATE
SET client_id = EXCLUDED.client_id, revision = EXCLUDED.revision, phase = EXCLUDED.phase,
    flow_session_hash = EXCLUDED.flow_session_hash, nonce = EXCLUDED.nonce, code_verifier = EXCLUDED.code_verifier,
    operation_expires_at = EXCLUDED.operation_expires_at, key_id = NULL, credentials = NULL, access_expires_at = NULL
WHERE g.client_id <> EXCLUDED.client_id OR
      (g.phase <> 'active' AND (g.phase <> 'refreshing' OR g.operation_expires_at <= statement_timestamp()))`,
			p.issuer, p.subject, instance, s.resources.upstream.oauth.ClientID,
			revision, session, nonce, verifier, resourceFlowLifetime.Seconds(), p.bindingID)
		if err == nil && result.RowsAffected() != 1 {
			return pgx.ErrNoRows
		}
		return err
	})
}

func (s *Service) consumeResourceAuthorization(ctx context.Context, p resourcePrincipal, session, revision []byte) (nonce, verifier string, err error) {
	err = s.db.QueryRow(ctx, `
UPDATE radishforge.gitea_resource_grants g
SET phase = 'verifying', nonce = NULL, code_verifier = NULL
FROM (SELECT nonce, code_verifier FROM radishforge.gitea_resource_grants
      WHERE (workbench_issuer, workbench_subject, instance_id, client_id) = ($1, $2, $3, $4)
        AND phase = 'authorizing' AND flow_session_hash = $5 AND revision = $6
        AND operation_expires_at > statement_timestamp()
      FOR UPDATE) f
WHERE (g.workbench_issuer, g.workbench_subject, g.instance_id, g.client_id) = ($1, $2, $3, $4)
RETURNING f.nonce, f.code_verifier`,
		p.issuer, p.subject, s.resources.upstream.instanceID, s.resources.upstream.oauth.ClientID, session, revision).
		Scan(&nonce, &verifier)
	return
}

func (s *Service) beginResourceRefresh(ctx context.Context, p resourcePrincipal, previous, revision []byte) error {
	result, err := s.db.Exec(ctx, `
UPDATE radishforge.gitea_resource_grants
SET revision = $6, phase = 'refreshing', key_id = NULL, credentials = NULL, access_expires_at = NULL,
    operation_expires_at = statement_timestamp() + make_interval(secs => $7)
WHERE (workbench_issuer, workbench_subject, instance_id, client_id) = ($1, $2, $3, $4)
  AND revision = $5 AND phase = 'active'`,
		p.issuer, p.subject, s.resources.upstream.instanceID, s.resources.upstream.oauth.ClientID,
		previous, revision, resourceRefreshLimit.Seconds())
	if err == nil && result.RowsAffected() != 1 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Service) activateResourceGrant(ctx context.Context, p resourcePrincipal, revision, credentials []byte, expires time.Time) error {
	result, err := s.db.Exec(ctx, `
UPDATE radishforge.gitea_resource_grants g
SET phase = 'active', key_id = $6, credentials = $7, access_expires_at = $8,
    flow_session_hash = NULL, operation_expires_at = NULL
WHERE (workbench_issuer, workbench_subject, instance_id, client_id) = ($1, $2, $3, $4)
  AND revision = $5 AND phase IN ('verifying', 'refreshing') AND operation_expires_at > statement_timestamp()
  AND (phase = 'refreshing' OR EXISTS (
      SELECT 1 FROM radishforge.auth_sessions a
      WHERE a.session_hash = g.flow_session_hash AND a.issuer = $1 AND a.subject = $2
        AND a.idle_expires_at > statement_timestamp()
      FOR KEY SHARE
  ))`,
		p.issuer, p.subject, s.resources.upstream.instanceID, s.resources.upstream.oauth.ClientID,
		revision, s.resources.activeKey, credentials, expires)
	if err == nil && result.RowsAffected() != 1 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Service) endResourceGrant(ctx context.Context, p resourcePrincipal, revision []byte, previousPhase, phase string) error {
	_, err := s.db.Exec(ctx, `
UPDATE radishforge.gitea_resource_grants g
SET phase = $7, flow_session_hash = NULL, operation_expires_at = NULL, nonce = NULL, code_verifier = NULL,
    key_id = NULL, credentials = NULL, access_expires_at = NULL
WHERE (workbench_issuer, workbench_subject, instance_id, client_id) = ($1, $2, $3, $4)
  AND ($5::bytea IS NULL OR (revision = $5 AND phase = $6))
  AND EXISTS (SELECT 1 FROM radishforge.identity_bindings b
              WHERE (b.workbench_issuer, b.workbench_subject, b.instance_id) = (g.workbench_issuer, g.workbench_subject, g.instance_id)
                AND b.binding_id = $8::text::uuid)`,
		p.issuer, p.subject, s.resources.upstream.instanceID, s.resources.upstream.oauth.ClientID,
		revision, previousPhase, phase, p.bindingID)
	return err
}

func (s *Service) resourceReadAllowed(ctx context.Context, p resourcePrincipal, session, revision []byte) (bool, error) {
	var allowed bool
	err := s.db.QueryRow(ctx, `
SELECT EXISTS (
    SELECT 1 FROM radishforge.auth_sessions a
    JOIN radishforge.identity_bindings b ON (b.workbench_issuer, b.workbench_subject) = (a.issuer, a.subject)
    JOIN radishforge.gitea_resource_grants g USING (workbench_issuer, workbench_subject, instance_id)
    WHERE (a.issuer, a.subject, b.instance_id, g.client_id) = ($1, $2, $3, $4)
      AND a.session_hash = $5 AND a.idle_expires_at > statement_timestamp()
      AND g.revision = $6 AND g.phase = 'active' AND g.access_expires_at > statement_timestamp()
      AND b.verified_issuer = $7 AND b.user_id = $8::text::bigint AND b.binding_id = $9::text::uuid
)`, p.issuer, p.subject, s.resources.upstream.instanceID, s.resources.upstream.oauth.ClientID,
		session, revision, s.resources.upstream.issuer, p.userID, p.bindingID).Scan(&allowed)
	return allowed, err
}
