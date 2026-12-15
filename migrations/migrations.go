package migrations

import (
	"context"
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed *.sql
var source embed.FS

// Stable PostgreSQL advisory-lock key for the RadishForge migration ledger.
const lockKey int64 = 0x526164697368466f

type migration struct {
	version string
	sha256  string
	sql     string
}

type querier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type Set struct {
	versions []migration
}

func Load() (Set, error) {
	files, err := source.ReadDir(".")
	if err != nil {
		return Set{}, fmt.Errorf("list embedded migrations: %w", err)
	}
	var set Set
	for _, file := range files {
		body, err := source.ReadFile(file.Name())
		if err != nil {
			return Set{}, fmt.Errorf("read migration %s: %w", file.Name(), err)
		}
		set.versions = append(set.versions, migration{
			version: file.Name(),
			sha256:  fmt.Sprintf("%x", sha256.Sum256(body)),
			sql:     string(body),
		})
	}
	return set, nil
}

// Apply serializes writers on the target database and commits SQL and ledger
// entries together. A caller can run Verify to reconcile an uncertain commit.
func (s Set) Apply(ctx context.Context, pool *pgxpool.Pool) error {
	err := pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_catalog.pg_advisory_xact_lock($1)", lockKey); err != nil {
			return fmt.Errorf("acquire schema migration lock: %w", err)
		}
		applied, err := s.appliedCount(ctx, tx)
		if err != nil {
			return err
		}
		for _, next := range s.versions[applied:] {
			if _, err := tx.Exec(ctx, next.sql); err != nil {
				return fmt.Errorf("apply %s: %w", next.version, err)
			}
			if _, err := tx.Exec(ctx,
				"INSERT INTO radishforge.schema_migrations (version, sha256) VALUES ($1, $2)",
				next.version, next.sha256,
			); err != nil {
				return fmt.Errorf("record %s: %w", next.version, err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("apply schema migrations: %w", err)
	}
	return nil
}

func (s Set) Verify(ctx context.Context, pool *pgxpool.Pool) error {
	applied, err := s.appliedCount(ctx, pool)
	if err != nil {
		return err
	}
	if applied != len(s.versions) {
		return fmt.Errorf("migration %s is pending", s.versions[applied].version)
	}
	return nil
}

func (s Set) appliedCount(ctx context.Context, db querier) (int, error) {
	var exists bool
	if err := db.QueryRow(ctx, "SELECT pg_catalog.to_regclass('radishforge.schema_migrations') IS NOT NULL").Scan(&exists); err != nil {
		return 0, fmt.Errorf("locate migration ledger: %w", err)
	}
	if !exists {
		return 0, nil
	}
	rows, err := db.Query(ctx,
		"SELECT version, sha256 FROM radishforge.schema_migrations ORDER BY version COLLATE \"C\" LIMIT $1",
		len(s.versions)+1,
	)
	if err != nil {
		return 0, fmt.Errorf("read migration ledger: %w", err)
	}
	defer rows.Close()
	var count int
	for rows.Next() {
		var version, digest string
		if err := rows.Scan(&version, &digest); err != nil {
			return 0, fmt.Errorf("decode migration ledger: %w", err)
		}
		if count >= len(s.versions) || s.versions[count].version != version {
			return 0, fmt.Errorf("unexpected migration ledger entry at position %d", count+1)
		}
		if s.versions[count].sha256 != digest {
			return 0, fmt.Errorf("migration %s checksum mismatch", version)
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("read migration ledger: %w", err)
	}
	if count == 0 {
		return 0, errors.New("migration ledger exists without recorded migrations")
	}
	return count, nil
}
