package projects

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"github.com/laugh0608/RadishForge/internal/database"
)

func TestProjectsPostgres(t *testing.T) {
	apiPath := os.Getenv("RADISHFORGE_PROJECTS_TEST_DATABASE_URL_FILE")
	if apiPath == "" {
		t.Skip("isolated and migrated rf_projects_test PostgreSQL fixture is required")
	}
	ownerPath := os.Getenv("RADISHFORGE_PROJECTS_TEST_MIGRATOR_URL_FILE")
	if ownerPath == "" {
		t.Fatal("migration role URL file is required for fixture cleanup")
	}
	ctx := t.Context()
	t.Setenv(database.URLFileEnv, apiPath)
	api, err := database.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer api.Close()
	t.Setenv(database.URLFileEnv, ownerPath)
	migrator, err := database.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer migrator.Close()
	if api.Config().ConnConfig.Database != "rf_projects_test" || migrator.Config().ConnConfig.Database != "rf_projects_test" {
		t.Fatal("fixture roles must both target rf_projects_test")
	}
	owner := principal{"https://idp.example.test/" + hex.EncodeToString([]byte(oauth2.GenerateVerifier())), "alice"}
	outsider := principal{owner.issuer, "other"}
	defer func() {
		if _, err := migrator.Exec(ctx, "DELETE FROM radishforge.projects WHERE workbench_issuer = $1", owner.issuer); err != nil {
			t.Errorf("clean up scoped fixture projects: %v", err)
		}
	}()

	s := store{api}
	project, err := s.create(ctx, owner, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.create(ctx, owner, "fixture"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("duplicate should be rejected, got %v", err)
	}
	if _, err := s.create(ctx, outsider, "fixture"); err != nil {
		t.Fatal("name uniqueness leaked another identity's project")
	}
	for i := 0; i < pageSize; i++ {
		if _, err := s.create(ctx, owner, fmt.Sprintf("fixture-%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	page, err := s.list(ctx, owner, 0)
	if err != nil || len(page.Items) != pageSize || page.Items[0] != project || page.NextAfter == "" {
		t.Fatal("expected the first scoped project page")
	}
	after, _ := positiveID(page.NextAfter)
	last, err := s.list(ctx, owner, after)
	if err != nil || len(last.Items) != 1 || last.NextAfter != "" {
		t.Fatal("expected exactly one item on the last project page")
	}
	projectID, _ := positiveID(project.ID)
	if _, err := s.project(ctx, outsider, projectID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("a second workbench identity could read another identity's project")
	}
	if _, err := s.add(ctx, outsider, projectID, "spoof", "fixture", 1); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("a second workbench identity could add to another identity's project")
	}
	const repoID int64 = 9007199254740993
	component, err := s.add(ctx, owner, projectID, "sample", "fixture", repoID)
	if err != nil {
		t.Fatal(err)
	}
	componentID, _ := positiveID(component.ID)
	instance, id, err := s.repository(ctx, owner, projectID, componentID)
	if err != nil || instance != "fixture" || id != repoID {
		t.Fatal("did not preserve the repository's exact stable identity")
	}
	if _, _, err := s.repository(ctx, outsider, projectID, componentID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("a second workbench identity could resolve another identity's repository")
	}
}
