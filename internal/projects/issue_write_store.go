package projects

import (
	"context"
	"crypto/sha256"
	"errors"

	"github.com/jackc/pgx/v5"
)

var errIssueRequestConflict = errors.New("another write is pending or the request ID already has different input")

type issueWriteScope struct {
	owner       principal
	instance    string
	repoID      int64
	actorID     string
	targetIssue int64
}

func (s issueWriteScope) args() []any {
	return []any{s.owner.issuer, s.owner.subject, s.instance, s.repoID, s.targetIssue}
}

type issueWriteRequest struct {
	id      string
	phase   string
	result  int64
	actor   string
	payload [sha256.Size]byte
}

func (s store) claimIssueWrite(ctx context.Context, scope issueWriteScope, id string, digest [sha256.Size]byte) (issueWriteRequest, bool, error) {
	result, err := s.db.Exec(ctx, `
INSERT INTO radishforge.issue_write_requests
    (workbench_issuer, workbench_subject, instance_id, repository_id, target_issue_id, request_id, actor_id,
     payload_sha256, phase, deadline_at)
VALUES ($1, $2, $3, $4, $5, $6::text::uuid, $7::text::bigint, $8, 'sending', statement_timestamp() + interval '60 seconds')
ON CONFLICT DO NOTHING`, append(scope.args(), id, scope.actorID, digest[:])...)
	if err != nil {
		return issueWriteRequest{}, false, err
	}
	if result.RowsAffected() == 1 {
		return issueWriteRequest{id: id, phase: "sending", actor: scope.actorID, payload: digest}, true, nil
	}
	creation, err := s.issueWrite(ctx, scope, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (creation.actor != scope.actorID || creation.payload != digest)) {
		return issueWriteRequest{}, false, errIssueRequestConflict
	}
	return creation, false, err
}

func (s store) issueWrite(ctx context.Context, scope issueWriteScope, id string) (issueWriteRequest, error) {
	var creation issueWriteRequest
	var digest []byte
	err := s.db.QueryRow(ctx, `
SELECT request_id::text,
    CASE WHEN phase = 'sending' AND deadline_at <= statement_timestamp() THEN 'unknown' ELSE phase END,
    COALESCE(result_id, 0), actor_id::text, payload_sha256
FROM radishforge.issue_write_requests
WHERE (workbench_issuer, workbench_subject, instance_id, repository_id, target_issue_id) = ($1, $2, $3, $4, $5)
  AND (NULLIF($6, '') IS NULL OR request_id = NULLIF($6, '')::uuid)
ORDER BY started_at DESC, request_id DESC
LIMIT 1`, append(scope.args(), id)...).
		Scan(&creation.id, &creation.phase, &creation.result, &creation.actor, &digest)
	copy(creation.payload[:], digest)
	return creation, err
}

func (s store) saveIssueWrite(ctx context.Context, scope issueWriteScope, id, phase string, resultID int64) error {
	result, err := s.db.Exec(ctx, `
UPDATE radishforge.issue_write_requests
SET phase = $7, result_id = NULLIF($8::bigint, 0)
WHERE (workbench_issuer, workbench_subject, instance_id, repository_id, target_issue_id, request_id) = ($1, $2, $3, $4, $5, $6::text::uuid)
  AND phase = 'sending' AND deadline_at > statement_timestamp()`, append(scope.args(), id, phase, resultID)...)
	if err == nil && result.RowsAffected() != 1 {
		return errIssueRequestConflict
	}
	return err
}

func (s store) resolveIssueWrite(ctx context.Context, scope issueWriteScope, id, phase string) error {
	result, err := s.db.Exec(ctx, `
UPDATE radishforge.issue_write_requests SET phase = $7
WHERE (workbench_issuer, workbench_subject, instance_id, repository_id, target_issue_id, request_id) = ($1, $2, $3, $4, $5, $6::text::uuid)
  AND (phase = 'unknown' OR (phase = 'sending' AND deadline_at <= statement_timestamp()))`, append(scope.args(), id, phase)...)
	if err == nil && result.RowsAffected() != 1 {
		return errIssueRequestConflict
	}
	return err
}
