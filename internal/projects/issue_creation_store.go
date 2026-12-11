package projects

import (
	"context"
	"crypto/sha256"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5"
)

var errIssueRequestConflict = errors.New("another Issue creation is pending or the request ID already has different input")

type issueCreationScope struct {
	owner    principal
	instance string
	repoID   int64
	actorID  string
}

func (s issueCreationScope) args() []any {
	return []any{s.owner.issuer, s.owner.subject, s.instance, s.repoID}
}

type issueCreation struct {
	id      string
	phase   string
	number  int64
	actor   string
	payload [sha256.Size]byte
}

type issueCreationResponse struct {
	RequestID string `json:"request_id,omitempty"`
	Status    string `json:"status"`
	Number    string `json:"issue_number,omitempty"`
}

func (c issueCreation) response(includeNumber bool) issueCreationResponse {
	result := issueCreationResponse{RequestID: c.id, Status: c.phase}
	if includeNumber && c.number > 0 && c.phase == "created" {
		result.Number = strconv.FormatInt(c.number, 10)
	}
	return result
}

func (s store) claimIssueCreation(ctx context.Context, scope issueCreationScope, id string, digest [sha256.Size]byte) (issueCreation, bool, error) {
	result, err := s.db.Exec(ctx, `
INSERT INTO radishforge.issue_creations
    (workbench_issuer, workbench_subject, instance_id, repository_id, request_id, actor_id,
     payload_sha256, phase, deadline_at)
VALUES ($1, $2, $3, $4, $5::text::uuid, $6::text::bigint, $7, 'sending', statement_timestamp() + interval '60 seconds')
ON CONFLICT DO NOTHING`, append(scope.args(), id, scope.actorID, digest[:])...)
	if err != nil {
		return issueCreation{}, false, err
	}
	if result.RowsAffected() == 1 {
		return issueCreation{id: id, phase: "sending", actor: scope.actorID, payload: digest}, true, nil
	}
	creation, err := s.issueCreation(ctx, scope, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (creation.actor != scope.actorID || creation.payload != digest)) {
		return issueCreation{}, false, errIssueRequestConflict
	}
	return creation, false, err
}

func (s store) issueCreation(ctx context.Context, scope issueCreationScope, id string) (issueCreation, error) {
	var creation issueCreation
	var digest []byte
	err := s.db.QueryRow(ctx, `
SELECT request_id::text,
    CASE WHEN phase = 'sending' AND deadline_at <= statement_timestamp() THEN 'unknown' ELSE phase END,
    COALESCE(issue_number, 0), actor_id::text, payload_sha256
FROM radishforge.issue_creations
WHERE (workbench_issuer, workbench_subject, instance_id, repository_id) = ($1, $2, $3, $4)
  AND (NULLIF($5, '') IS NULL OR request_id = NULLIF($5, '')::uuid)
ORDER BY started_at DESC, request_id DESC
LIMIT 1`, append(scope.args(), id)...).
		Scan(&creation.id, &creation.phase, &creation.number, &creation.actor, &digest)
	copy(creation.payload[:], digest)
	return creation, err
}

func (s store) saveIssueCreation(ctx context.Context, scope issueCreationScope, id, phase string, number int64) error {
	result, err := s.db.Exec(ctx, `
UPDATE radishforge.issue_creations
SET phase = $6, issue_number = NULLIF($7::bigint, 0)
WHERE (workbench_issuer, workbench_subject, instance_id, repository_id, request_id) = ($1, $2, $3, $4, $5::text::uuid)
  AND phase = 'sending' AND deadline_at > statement_timestamp()`, append(scope.args(), id, phase, number)...)
	if err == nil && result.RowsAffected() != 1 {
		return errIssueRequestConflict
	}
	return err
}

func (s store) resolveIssueCreation(ctx context.Context, scope issueCreationScope, id, phase string) error {
	result, err := s.db.Exec(ctx, `
UPDATE radishforge.issue_creations SET phase = $6
WHERE (workbench_issuer, workbench_subject, instance_id, repository_id, request_id) = ($1, $2, $3, $4, $5::text::uuid)
  AND (phase = 'unknown' OR (phase = 'sending' AND deadline_at <= statement_timestamp()))`, append(scope.args(), id, phase)...)
	if err == nil && result.RowsAffected() != 1 {
		return errIssueRequestConflict
	}
	return err
}
