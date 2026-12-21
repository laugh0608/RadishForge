package events

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/laugh0608/RadishForge/internal/database"
	"golang.org/x/oauth2"
)

// Check the fixture before t.Run so an offline run reports the whole test as skipped.
func requireEventDatabase(t *testing.T) string {
	t.Helper()
	path := os.Getenv("RADISHFORGE_EVENTS_TEST_DATABASE_URL_FILE")
	if path == "" {
		t.Skip("isolated and migrated rf_events_test PostgreSQL fixture is required")
	}
	return path
}

func postgresQueue(t *testing.T, path string) (store, *pgxpool.Pool) {
	t.Helper()
	ownerPath := os.Getenv("RADISHFORGE_EVENTS_TEST_MIGRATOR_URL_FILE")
	if ownerPath == "" {
		t.Fatal("migration role URL file is required for bounded time injection and cleanup")
	}
	ctx := t.Context()
	t.Setenv(database.URLFileEnv, path)
	pool, err := database.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	t.Setenv(database.URLFileEnv, ownerPath)
	owner, err := database.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.Close)
	if pool.Config().ConnConfig.Database != "rf_events_test" || owner.Config().ConnConfig.Database != "rf_events_test" {
		t.Fatal("both test roles must target rf_events_test")
	}
	id := sha256.Sum256([]byte(oauth2.GenerateVerifier()))
	target := source{"fixture-" + hex.EncodeToString(id[:6]), "https://forge.example.test", 49, "main", time.Hour}
	queue := store{pool, target}
	if err := queue.register(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, statement := range []string{
			"DELETE FROM radishforge.event_inbox WHERE instance_id = $1",
			"DELETE FROM radishforge.event_jobs WHERE instance_id = $1",
			"DELETE FROM radishforge.event_sources WHERE instance_id = $1",
		} {
			if _, err := owner.Exec(cleanup, statement, target.instance); err != nil {
				t.Errorf("fixture cleanup: %v", err)
			}
		}
	})
	return queue, owner
}

func TestEventQueuePostgres(t *testing.T) {
	queue, owner := postgresQueue(t, requireEventDatabase(t))
	ctx, target := t.Context(), queue.source
	replaced := queue
	replaced.source.origin = "https://other.example.test"
	if err := replaced.register(ctx); !errors.Is(err, errSourceChanged) {
		t.Fatalf("unexpected source reassignment result: %v", err)
	}
	key := []byte("synthetic-postgres-test-signing-key")
	service := &Service{store: queue, signingKey: key}
	router := http.NewServeMux()
	service.Register(router)
	path := "/api/v1/webhooks/gitea/" + target.instance
	body := fixturePush(49, "refs/heads/main")
	type reply struct {
		code int
		body string
	}
	const copies = 6
	responses := make(chan reply, copies)
	for range copies {
		go func() {
			res := httptest.NewRecorder()
			router.ServeHTTP(res, signedPush("POST", path, body, key))
			responses <- reply{res.Code, res.Body.String()}
		}()
	}
	accepted := 0
	for range copies {
		res := <-responses
		if res.code != http.StatusAccepted {
			t.Fatalf("durable receipt failed: %d %s", res.code, res.body)
		}
		switch strings.TrimSpace(res.body) {
		case `{"status":"accepted"}`:
			accepted++
		case `{"status":"duplicate"}`:
		default:
			t.Fatalf("unexpected delivery response: %s", res.body)
		}
	}
	if accepted != 1 {
		t.Fatalf("expected one newly accepted delivery, got %d", accepted)
	}
	conflicting := signedPush("POST", path, body+" ", key)
	conflict := httptest.NewRecorder()
	router.ServeHTTP(conflict, conflicting)
	if conflict.Code != http.StatusConflict {
		t.Fatalf("expected conflicting UUID to be refused: %d", conflict.Code)
	}
	first, err := queue.claim(ctx)
	if err != nil || first.id == 0 {
		t.Fatalf("expected a persisted job: %+v %v", first, err)
	}
	parallel, err := queue.claim(ctx)
	if err != nil || parallel.id != 0 {
		t.Fatalf("claimed running work twice: %+v %v", parallel, err)
	}
	expire := func() {
		t.Helper()
		if _, err := owner.Exec(ctx, `
UPDATE radishforge.event_jobs SET lease_until = clock_timestamp() - interval '1 second'
WHERE instance_id = $1 AND phase = 'running'`, target.instance); err != nil {
			t.Fatal(err)
		}
	}
	expire()
	takeover, err := queue.claim(ctx)
	if err != nil || takeover.id != first.id || takeover.version <= first.version {
		t.Fatalf("failed to recover expired lease: %+v %v", takeover, err)
	}
	old := observation{sha: strings.Repeat("a", 40)}
	current := observation{sha: strings.Repeat("b", 40)}
	if err := queue.complete(ctx, first, old); !errors.Is(err, errLeaseChanged) {
		t.Fatalf("expired worker was able to write: %v", err)
	}
	digest := sha256.Sum256([]byte(body))
	if _, err := queue.accept(ctx, "7d09a8a8-3f9b-4d73-b907-acdea2263ee1", digest[:]); err != nil {
		t.Fatal(err)
	}
	if err := queue.complete(ctx, takeover, old); err != nil {
		t.Fatal(err)
	}
	pending, err := queue.status(ctx)
	if err != nil || pending.ObservedSHA != nil || len(pending.Jobs) != 1 || pending.Jobs[0].Phase != "queued" {
		t.Fatalf("a newer arrival should discard the in-flight observation and leave one rescan: %+v %v", pending, err)
	}
	last, err := queue.claim(ctx)
	if err != nil || last.id != first.id || last.version <= takeover.version {
		t.Fatalf("expected the follow-up claim: %+v %v", last, err)
	}
	if err := queue.complete(ctx, last, current); err != nil {
		t.Fatal(err)
	}
	if err := queue.complete(ctx, takeover, old); !errors.Is(err, errLeaseChanged) {
		t.Fatalf("a terminal job accepted an older result: %v", err)
	}

	// With no new webhook, the next periodic scan recreates the read work.
	if _, err := owner.Exec(ctx, `
UPDATE radishforge.event_sources SET next_reconcile_at = clock_timestamp() WHERE instance_id = $1`, target.instance); err != nil {
		t.Fatal(err)
	}
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		j, err := queue.claim(ctx)
		if err != nil || j.id <= last.id {
			t.Fatalf("expected periodic or retry claim at attempt %d: %+v %v", attempt, j, err)
		}
		if err := queue.complete(ctx, j, observation{failure: "upstream_http_404"}); err != nil {
			t.Fatal(err)
		}
		if attempt < maxAttempts {
			early, err := queue.claim(ctx)
			if err != nil || early.id != 0 {
				t.Fatalf("retry did not back off: %+v %v", early, err)
			}
			if _, err := owner.Exec(ctx, `
UPDATE radishforge.event_jobs SET available_at = clock_timestamp() WHERE id = $1`, j.id); err != nil {
				t.Fatal(err)
			}
		}
	}
	failed, err := queue.status(ctx)
	if err != nil || len(failed.Jobs) != 2 || failed.Jobs[0].Phase != "failed" || failed.Jobs[0].Attempts != maxAttempts ||
		failed.ObservedSHA == nil || *failed.ObservedSHA != current.sha || failed.LastFailure == nil || *failed.LastFailure != "upstream_http_404" {
		t.Fatalf("expected bounded failure and preserved observation: %+v %v", failed, err)
	}

	// Repeated crashes consume a finite lease budget even when no worker records failure.
	if err := queue.request(ctx); err != nil {
		t.Fatal(err)
	}
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		j, err := queue.claim(ctx)
		if err != nil || j.id == 0 {
			t.Fatalf("claim expired fixture lease %d: %+v %v", attempt, j, err)
		}
		expire()
	}
	exhausted, err := queue.claim(ctx)
	if err != nil || exhausted.id != 0 {
		t.Fatalf("exhausted lease was reclaimed: %+v %v", exhausted, err)
	}
	failed, err = queue.status(ctx)
	if err != nil || len(failed.Jobs) != 3 || failed.Jobs[0].Phase != "failed" ||
		failed.LastFailure == nil || *failed.LastFailure != "lease_expired" {
		t.Fatalf("exhausted lease should be visible in failed history: %+v %v", failed, err)
	}
}

func TestRescanAtAttemptLimitPostgres(t *testing.T) {
	path := requireEventDatabase(t)
	for _, failure := range []string{"upstream_http_404", "lease_expired"} {
		t.Run(failure, func(t *testing.T) {
			queue, owner := postgresQueue(t, path)
			ctx := t.Context()
			expire := func(j job) {
				t.Helper()
				tag, err := owner.Exec(ctx, `
UPDATE radishforge.event_jobs SET lease_until = clock_timestamp() - interval '1 second'
WHERE instance_id = $1 AND id = $2 AND phase = 'running'`, queue.source.instance, j.id)
				if err != nil || tag.RowsAffected() != 1 {
					t.Fatalf("expire job: %v (%v)", tag, err)
				}
			}
			// Hold the last lease with the periodic scan still an hour away.
			var last job
			for attempt := 1; attempt <= maxAttempts; attempt++ {
				j, err := queue.claim(ctx)
				if err != nil || j.id == 0 || (attempt > 1 && j.id != last.id) {
					t.Fatalf("claim %d: %+v %v", attempt, j, err)
				}
				last = j
				if attempt < maxAttempts {
					expire(j)
				}
			}
			digest := sha256.Sum256([]byte(fixturePush(49, "refs/heads/main")))
			if duplicate, err := queue.accept(ctx, fixtureDelivery, digest[:]); err != nil || duplicate {
				t.Fatalf("new delivery during last attempt: duplicate=%t %v", duplicate, err)
			}
			if failure == "lease_expired" {
				expire(last)
			} else if err := queue.complete(ctx, last, observation{failure: failure}); err != nil {
				t.Fatal(err)
			}
			next, err := queue.claim(ctx)
			if err != nil || next.id <= last.id || next.version != 1 {
				t.Fatalf("missing fresh job for acknowledged delivery: %+v %v", next, err)
			}
			if err := queue.complete(ctx, last, observation{sha: strings.Repeat("a", 40)}); !errors.Is(err, errLeaseChanged) {
				t.Fatalf("expired result was not rejected: %v", err)
			}
			if duplicate, err := queue.accept(ctx, fixtureDelivery, digest[:]); err != nil || !duplicate {
				t.Fatalf("replay during recovery: duplicate=%t %v", duplicate, err)
			}
			recovering, err := queue.status(ctx)
			if err != nil || len(recovering.Jobs) != 2 || recovering.ObservedSHA != nil ||
				recovering.LastFailure == nil || *recovering.LastFailure != failure ||
				recovering.Jobs[0].Phase != "running" || recovering.Jobs[0].LeaseUntil == nil ||
				recovering.Jobs[1].Phase != "failed" || recovering.Jobs[1].FinishedAt == nil {
				t.Fatalf("missing failure or active lease during recovery: %+v %v", recovering, err)
			}
			current := observation{sha: strings.Repeat("b", 40)}
			if err := queue.complete(ctx, next, current); err != nil {
				t.Fatal(err)
			}
			status, err := queue.status(ctx)
			if err != nil || len(status.Jobs) != 2 || status.LastFailure != nil ||
				status.ObservedSHA == nil || *status.ObservedSHA != current.sha {
				t.Fatalf("unexpected recovery: %+v %v", status, err)
			}
			fresh, failed := status.Jobs[0], status.Jobs[1]
			if fresh.Phase != "succeeded" || fresh.Attempts != 1 || fresh.LeaseUntil != nil ||
				fresh.ID != recovering.Jobs[0].ID || failed.ID != recovering.Jobs[1].ID ||
				failed.Phase != "failed" || failed.Attempts != maxAttempts ||
				failed.FinishedAt == nil || !failed.FinishedAt.Equal(*recovering.Jobs[1].FinishedAt) ||
				failed.LeaseUntil != nil || failed.LastFailure == nil || *failed.LastFailure != failure {
				t.Fatalf("unexpected job history: %+v", status.Jobs)
			}
			if extra, err := queue.claim(ctx); err != nil || extra.id != 0 {
				t.Fatalf("duplicate scheduled more work: %+v %v", extra, err)
			}
		})
	}
}
