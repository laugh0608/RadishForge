package identity

import (
	"encoding/hex"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"github.com/laugh0608/RadishForge/internal/database"
)

func TestGiteaBindingPostgres(t *testing.T) {
	path := os.Getenv("RADISHFORGE_GITEA_TEST_DATABASE_URL_FILE")
	if path == "" {
		t.Skip("isolated and migrated rf_bind_test PostgreSQL fixture is required")
	}
	t.Setenv(database.URLFileEnv, path)
	ctx := t.Context()
	pool, err := database.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ownerPath := os.Getenv("RADISHFORGE_GITEA_TEST_MIGRATOR_URL_FILE")
	if ownerPath == "" {
		t.Fatal("expiry injection and fixture cleanup require the owner URL file")
	}
	t.Setenv(database.URLFileEnv, ownerPath)
	owner, err := database.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if pool.Config().ConnConfig.Database != "rf_bind_test" || owner.Config().ConnConfig.Database != "rf_bind_test" {
		t.Fatal("both roles must target the dedicated rf_bind_test database")
	}

	namespace := hex.EncodeToString(tokenHash(oauth2.GenerateVerifier())[:8])
	service := &Service{
		db: pool, issuer: "https://workbench.example.test/" + namespace,
		binding: &giteaOAuth{instanceID: "bind-test-" + namespace, issuer: "https://forge.example.test"},
	}
	defer func() {
		if _, err := owner.Exec(ctx, "DELETE FROM radishforge.identity_bindings WHERE workbench_issuer = $1", service.issuer); err != nil {
			t.Errorf("fixture binding cleanup: %v", err)
		}
		if _, err := owner.Exec(ctx, "DELETE FROM radishforge.auth_sessions WHERE issuer = $1", service.issuer); err != nil {
			t.Errorf("fixture session cleanup: %v", err)
		}
	}()
	account := giteaAccount{ID: "9007199254740993", Login: "fixture-account"}
	sessions := [2][]byte{tokenHash(oauth2.GenerateVerifier()), tokenHash(oauth2.GenerateVerifier())}
	states := [2][]byte{tokenHash(oauth2.GenerateVerifier()), tokenHash(oauth2.GenerateVerifier())}
	for i, session := range sessions {
		if err := service.newSession(ctx, session, nil, string(rune('a'+i))); err != nil {
			t.Fatal(err)
		}
	}
	replaced := tokenHash(oauth2.GenerateVerifier())
	if err := service.beginBinding(ctx, sessions[0], replaced, "nonce", "verifier"); err != nil {
		t.Fatal(err)
	}
	for i, session := range sessions {
		if err := service.beginBinding(ctx, session, states[i], "nonce", "verifier"); err != nil {
			t.Fatal(err)
		}
		if _, _, err := service.consumeBinding(ctx, session, replaced); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("replaced OAuth state was consumed: %v", err)
		}
		if _, _, err := service.consumeBinding(ctx, sessions[1-i], states[i]); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("another session consumed the OAuth state: %v", err)
		}
		if _, _, err := service.consumeBinding(ctx, session, states[i]); err != nil {
			t.Fatal(err)
		}
		if _, _, err := service.consumeBinding(ctx, session, states[i]); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("OAuth state was replayed: %v", err)
		}
		if err := service.proposeBinding(ctx, session, states[i], account); err != nil {
			t.Fatal(err)
		}
	}

	results := make(chan error, len(sessions))
	for i, session := range sessions {
		go func() { results <- service.confirmBinding(ctx, session, states[i]) }()
	}
	first, second := <-results, <-results
	if !((first == nil && errors.Is(second, errBindingConflict)) || (second == nil && errors.Is(first, errBindingConflict))) {
		t.Fatalf("simultaneous account claims should have one winner, got %v and %v", first, second)
	}
	for i, session := range sessions {
		status, err := service.bindingStatus(ctx, session)
		if err != nil {
			t.Fatal(err)
		}
		if status.Binding != nil {
			if *status.Binding != account || status.Candidate != nil {
				t.Fatalf("confirmed account does not match the reviewed identity: %+v", status)
			}
			if err := service.confirmBinding(ctx, session, states[i]); !errors.Is(err, pgx.ErrNoRows) {
				t.Fatalf("confirmed candidate was replayed: %v", err)
			}
			continue
		}
		if status.Candidate == nil || status.Candidate.giteaAccount != account {
			t.Fatal("conflicting claim changed the candidate")
		}
		if _, err := owner.Exec(ctx, "UPDATE radishforge.gitea_binding_flows SET expires_at = statement_timestamp() WHERE state_hash = $1", states[i]); err != nil {
			t.Fatal(err)
		}
		status, err = service.bindingStatus(ctx, session)
		if err != nil || status.Candidate != nil {
			t.Fatalf("expired candidate remains visible: %v", err)
		}
		if err := service.confirmBinding(ctx, session, states[i]); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("expired candidate was consumed: %v", err)
		}
	}
	t.Run("explicit unlink", func(t *testing.T) { testGiteaUnbind(t, pool, owner) })
}
