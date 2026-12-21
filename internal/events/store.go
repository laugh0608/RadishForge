package events

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxAttempts  = 4
	leaseSeconds = 30
)

var (
	errDeliveryConflict = errors.New("event delivery identifier already has another digest")
	errLeaseChanged     = errors.New("event job lease has expired or changed")
	errSourceChanged    = errors.New("Gitea event instance ID is already registered with other source coordinates")
)

type store struct {
	db     *pgxpool.Pool
	source source
}

type job struct {
	id      int64
	version int64
}

type observation struct {
	sha     string
	failure string
}

func (s store) register(ctx context.Context) error {
	t := s.source
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
INSERT INTO radishforge.event_sources (instance_id, origin, repository_id, branch)
VALUES ($1, $2, $3, $4) ON CONFLICT (instance_id) DO NOTHING`, t.instance, t.origin, t.repoID, t.branch)
		if err != nil {
			return err
		}
		return s.lockSource(ctx, tx)
	})
}

func (s store) lockSource(ctx context.Context, tx pgx.Tx) error {
	t := s.source
	var instance string
	err := tx.QueryRow(ctx, `
SELECT instance_id FROM radishforge.event_sources
WHERE (instance_id, origin, repository_id, branch) = ($1, $2, $3, $4)
FOR UPDATE`, t.instance, t.origin, t.repoID, t.branch).Scan(&instance)
	if errors.Is(err, pgx.ErrNoRows) {
		return errSourceChanged
	}
	return err
}

// The source row is locked throughout each queue transaction, never during network I/O.
func (s store) transaction(ctx context.Context, work func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := s.lockSource(ctx, tx); err != nil {
			return err
		}
		return work(tx)
	})
}

func (s store) accept(ctx context.Context, delivery string, digest []byte) (bool, error) {
	var duplicate bool
	err := s.transaction(ctx, func(tx pgx.Tx) error {
		added, err := tx.Exec(ctx, `
INSERT INTO radishforge.event_inbox (instance_id, delivery_id, payload_sha256)
VALUES ($1, $2::text::uuid, $3) ON CONFLICT (instance_id, delivery_id) DO NOTHING`, s.source.instance, delivery, digest)
		if err != nil {
			return err
		}
		if added.RowsAffected() == 1 {
			return s.enqueue(ctx, tx, true)
		}
		var existing []byte
		err = tx.QueryRow(ctx, `
SELECT payload_sha256 FROM radishforge.event_inbox WHERE instance_id = $1 AND delivery_id = $2::text::uuid`,
			s.source.instance, delivery).Scan(&existing)
		if err != nil {
			return err
		}
		if !bytes.Equal(existing, digest) {
			return errDeliveryConflict
		}
		duplicate = true
		return nil
	})
	return duplicate, err
}

func (s store) enqueue(ctx context.Context, tx pgx.Tx, rescan bool) error {
	_, err := tx.Exec(ctx, `
INSERT INTO radishforge.event_jobs AS j (instance_id, phase)
VALUES ($1, 'queued')
ON CONFLICT (instance_id) WHERE phase IN ('queued', 'running') DO UPDATE
SET rescan = true WHERE j.phase = 'running' AND $2`, s.source.instance, rescan)
	return err
}

func (s store) request(ctx context.Context) error {
	return s.transaction(ctx, func(tx pgx.Tx) error {
		return s.enqueue(ctx, tx, true)
	})
}

func (s store) schedule(ctx context.Context, tx pgx.Tx) error {
	updated, err := tx.Exec(ctx, `
UPDATE radishforge.event_sources
SET next_reconcile_at = clock_timestamp() + make_interval(secs => $2)
WHERE instance_id = $1 AND next_reconcile_at <= clock_timestamp()`, s.source.instance, s.source.interval.Seconds())
	if err != nil || updated.RowsAffected() == 0 {
		return err
	}
	if err := s.enqueue(ctx, tx, false); err != nil {
		return err
	}
	// Bound the cleanup work per periodic scan; active work is never pruned.
	_, err = tx.Exec(ctx, `
DELETE FROM radishforge.event_inbox
WHERE instance_id = $1 AND delivery_id IN (
    SELECT delivery_id FROM radishforge.event_inbox WHERE instance_id = $1
    AND received_at < clock_timestamp() - interval '7 days' ORDER BY received_at LIMIT 500
)`, s.source.instance)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
DELETE FROM radishforge.event_jobs
WHERE id IN (
    SELECT id FROM radishforge.event_jobs WHERE instance_id = $1
    AND finished_at < clock_timestamp() - interval '7 days' ORDER BY finished_at LIMIT 500
)`, s.source.instance)
	return err
}

func (s store) claim(ctx context.Context) (job, error) {
	var claimed job
	err := s.transaction(ctx, func(tx pgx.Tx) error {
		var rescan bool
		err := tx.QueryRow(ctx, `
WITH exhausted AS (
    SELECT id, rescan FROM radishforge.event_jobs
    WHERE instance_id = $1 AND phase = 'running' AND lease_until <= clock_timestamp() AND attempts >= $2
)
UPDATE radishforge.event_jobs AS j
SET phase = 'failed', finished_at = clock_timestamp(), lease_until = NULL, rescan = false, last_failure = 'lease_expired'
FROM exhausted WHERE j.id = exhausted.id
RETURNING exhausted.rescan`, s.source.instance, maxAttempts).Scan(&rescan)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil {
			if err := s.record(ctx, tx, observation{failure: "lease_expired"}, rescan); err != nil {
				return err
			}
		}
		if err := s.schedule(ctx, tx); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `
UPDATE radishforge.event_jobs
SET phase = 'running', lease_until = clock_timestamp() + make_interval(secs => $2), rescan = false,
    claim_version = claim_version + 1, attempts = attempts + 1
WHERE instance_id = $1 AND attempts < $3
  AND ((phase = 'queued' AND available_at <= clock_timestamp()) OR
       (phase = 'running' AND lease_until <= clock_timestamp()))
RETURNING id, claim_version`, s.source.instance, float64(leaseSeconds), maxAttempts).Scan(&claimed.id, &claimed.version)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	})
	return claimed, err
}

func (s store) complete(ctx context.Context, j job, result observation) error {
	return s.transaction(ctx, func(tx pgx.Tx) error {
		var attempts int
		var rescan bool
		err := tx.QueryRow(ctx, `
SELECT attempts, rescan FROM radishforge.event_jobs
WHERE instance_id = $1 AND id = $2 AND claim_version = $3 AND phase = 'running'
AND lease_until > clock_timestamp()`, s.source.instance, j.id, j.version).Scan(&attempts, &rescan)
		if errors.Is(err, pgx.ErrNoRows) {
			return errLeaseChanged
		}
		if err != nil {
			return err
		}
		phase, retryAfter := "succeeded", 0
		switch {
		case result.failure == "" && rescan:
			phase, attempts = "queued", 0
		case result.failure != "" && attempts < maxAttempts:
			phase, retryAfter = "queued", 1<<attempts
		case result.failure != "":
			phase = "failed"
		}
		updated, err := tx.Exec(ctx, `
UPDATE radishforge.event_jobs
SET phase = $2, lease_until = NULL, rescan = false, attempts = $3, last_failure = NULLIF($4, ''),
    available_at = clock_timestamp() + make_interval(secs => $5),
    finished_at = CASE WHEN $2 = 'queued' THEN NULL ELSE clock_timestamp() END
WHERE id = $1 AND lease_until > clock_timestamp()`, j.id, phase, attempts, result.failure, float64(retryAfter))
		if err != nil {
			return err
		}
		if updated.RowsAffected() == 0 {
			return errLeaseChanged
		}
		if result.failure == "" && rescan {
			return nil
		}
		return s.record(ctx, tx, result, phase == "failed" && rescan)
	})
}

func (s store) record(ctx context.Context, tx pgx.Tx, result observation, pendingRescan bool) error {
	_, err := tx.Exec(ctx, `
UPDATE radishforge.event_sources
SET last_checked_at = clock_timestamp(), last_failure = NULLIF($2, ''),
    observed_sha = CASE WHEN $2 = '' THEN $3 ELSE observed_sha END,
    observed_at = CASE WHEN $2 = '' THEN clock_timestamp() ELSE observed_at END
WHERE instance_id = $1`, s.source.instance, result.failure, result.sha)
	if err != nil || !pendingRescan {
		return err
	}
	// The last attempt ended before it could cover a newer request. Keep
	// its failure history and give the merged requests one fresh job.
	return s.enqueue(ctx, tx, false)
}

type Status struct {
	InstanceID      string      `json:"instance_id"`
	RepositoryID    string      `json:"repository_id"`
	Branch          string      `json:"branch"`
	ObservedSHA     *string     `json:"observed_sha"`
	ObservedAt      *time.Time  `json:"observed_at"`
	LastCheckedAt   *time.Time  `json:"last_checked_at"`
	LastFailure     *string     `json:"last_failure"`
	NextReconcileAt time.Time   `json:"next_reconcile_at"`
	Jobs            []jobStatus `json:"jobs"`
}

type jobStatus struct {
	ID          string     `json:"id"`
	Phase       string     `json:"phase"`
	Attempts    int        `json:"attempts"`
	AvailableAt time.Time  `json:"available_at"`
	LeaseUntil  *time.Time `json:"lease_until"`
	FinishedAt  *time.Time `json:"finished_at"`
	LastFailure *string    `json:"last_failure"`
}

func (s store) status(ctx context.Context) (Status, error) {
	t := s.source
	status := Status{InstanceID: t.instance, RepositoryID: strconv.FormatInt(t.repoID, 10), Branch: t.branch, Jobs: []jobStatus{}}
	err := pgx.BeginTxFunc(ctx, s.db, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
SELECT observed_sha, observed_at, last_checked_at, last_failure, next_reconcile_at FROM radishforge.event_sources
WHERE (instance_id, origin, repository_id, branch) = ($1, $2, $3, $4)`, t.instance, t.origin, t.repoID, t.branch).
			Scan(&status.ObservedSHA, &status.ObservedAt, &status.LastCheckedAt, &status.LastFailure, &status.NextReconcileAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("Gitea event source is not initialized for these coordinates")
		}
		if err != nil {
			return fmt.Errorf("read Gitea observation: %w", err)
		}
		rows, err := tx.Query(ctx, `
SELECT j.id::text, j.phase, j.attempts, j.available_at, j.lease_until, j.finished_at, j.last_failure
FROM radishforge.event_jobs j WHERE j.instance_id = $1 ORDER BY j.id DESC LIMIT 10`, t.instance)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var j jobStatus
			if err := rows.Scan(&j.ID, &j.Phase, &j.Attempts, &j.AvailableAt, &j.LeaseUntil, &j.FinishedAt, &j.LastFailure); err != nil {
				return err
			}
			status.Jobs = append(status.Jobs, j)
		}
		return rows.Err()
	})
	return status, err
}
