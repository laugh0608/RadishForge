package database

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseConfigUsesExplicitDatabase(t *testing.T) {
	t.Setenv("PGHOST", "other.example.test")
	t.Setenv("PGPORT", "5439")
	t.Setenv("PGDATABASE", "other")
	t.Setenv("PGPASSWORD", "ambient-test-value")
	config, err := parseConfig("postgresql://rf_api@localhost/radishforge?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	conn := config.ConnConfig
	if conn.Host != "localhost" || conn.Port != 5432 || conn.Database != "radishforge" || conn.User != "rf_api" {
		t.Fatal("connection target differs from explicit configuration")
	}
	if conn.Password != "" {
		t.Fatal("connection borrowed a password from the environment")
	}
}

func TestParseConfigRejectsInvalidOrAmbiguousURL(t *testing.T) {
	const target = "postgresql://rf:synthetic-value@localhost/radishforge"
	for _, tc := range []struct {
		name string
		url  string
	}{
		{"missing", ""},
		{"driver parse failure", target + "?sslmode=disable&pool_max_conns=wrong"},
		{"database override", target + "?sslmode=disable&dbname=gitea"},
		{"host override", target + "?sslmode=disable&host=elsewhere"},
		{"implicit TLS", target},
		{"ambiguous TLS", target + "?sslmode=disable&sslmode=verify-full"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseConfig(tc.url)
			if err == nil || strings.Contains(err.Error(), "synthetic-value") {
				t.Fatal("expected a sanitized configuration error")
			}
		})
	}
}

func TestOpenRejectsOversizedSecretFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db-url")
	if err := os.WriteFile(path, make([]byte, 8193), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(URLFileEnv, path)
	pool, err := Open(context.Background())
	if pool != nil || err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("error = %v, want oversized file error", err)
	}
}
