package projects

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"github.com/laugh0608/RadishForge/internal/database"
	"github.com/laugh0608/RadishForge/internal/identity"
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
		if _, err := migrator.Exec(ctx, "DELETE FROM radishforge.issue_write_requests WHERE workbench_issuer = $1", owner.issuer); err != nil {
			t.Errorf("clean up scoped Issue creation fixtures: %v", err)
		}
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

	t.Run("Issue create receipts survive incomplete requests", func(t *testing.T) {
		scope := issueWriteScope{owner: owner, instance: instance, repoID: repoID, actorID: "21"}
		const request = "8c78ef7f-eb93-4d73-995d-3c3d2c6a049e"
		const another = "7bda3ab8-2b8b-44d7-8e86-c96cbbbfcaac"
		payload := sha256.Sum256([]byte("fixture"))
		result, claimed, err := s.claimIssueWrite(ctx, scope, request, payload, nil)
		if err != nil || !claimed || result.phase != "sending" {
			t.Fatalf("first request was not claimed: %+v %v", result, err)
		}
		if _, claimed, err := s.claimIssueWrite(ctx, scope, request, payload, nil); err != nil || claimed {
			t.Fatal("identical request was claimed for a second write")
		}
		for _, attempt := range []struct {
			id      string
			payload [sha256.Size]byte
		}{{request, sha256.Sum256([]byte("changed"))}, {another, payload}} {
			if _, _, err := s.claimIssueWrite(ctx, scope, attempt.id, attempt.payload, nil); !errors.Is(err, errIssueRequestConflict) {
				t.Fatalf("conflicting request was not rejected: %v", err)
			}
		}
		if _, err := migrator.Exec(ctx, `UPDATE radishforge.issue_write_requests SET deadline_at = now()
WHERE workbench_issuer = $1`, owner.issuer); err != nil {
			t.Fatal(err)
		}
		result, err = s.issueWrite(ctx, scope, "")
		if err != nil || result.phase != "unknown" {
			t.Fatalf("expired in-flight write must become unknown: %+v %v", result, err)
		}
		if err := s.saveIssueWrite(ctx, scope, issueWriteRequest{id: request, phase: "created", result: 7}); !errors.Is(err, errIssueRequestConflict) {
			t.Fatalf("late result could overwrite expiry: %v", err)
		}
		if err := s.resolveIssueWrite(ctx, scope, issueWriteRequest{id: request, phase: "acknowledged"}); err != nil {
			t.Fatal(err)
		}
		if _, claimed, err := s.claimIssueWrite(ctx, scope, another, payload, nil); err != nil || !claimed {
			t.Fatal("explicitly acknowledged outcome did not release repository request slot")
		}
	})
	t.Run("creation presets survive failed readback and replay", func(t *testing.T) {
		scope := issueWriteScope{owner: owner, instance: instance, repoID: repoID + 1, actorID: "21"}
		const id = "34001524-1dc8-468d-9830-4f54b74ff564"
		draft := identity.IssueDraft{Title: "private title", Body: "private body", LabelIDs: []int64{8}, AssigneeIDs: []int64{6}, MilestoneID: 2}
		checks := draft.PresetChecks()
		req, claimed, err := s.claimIssueWrite(ctx, scope, id, draft.Digest(), checks)
		if err != nil || !claimed {
			t.Fatalf("claim: %v", err)
		}
		req.phase, req.result = "unknown", 37
		if err := s.saveIssueWrite(ctx, scope, req); err != nil {
			t.Fatal(err)
		}
		recovered, err := s.issueWrite(ctx, scope, id)
		if err != nil || recovered.result != 37 || recovered.presets == nil || *recovered.presets != *checks {
			t.Fatalf("missing confirmation inputs: %v", err)
		}
		recovered.phase = "created"
		outcome := identity.IssuePresetResult{Labels: "different", Assignees: "applied", Milestone: "unconfirmed"}
		recovered.presets.Result = &outcome
		if err := s.resolveIssueWrite(ctx, scope, recovered); err != nil {
			t.Fatal(err)
		}
		replay, claimed, err := s.claimIssueWrite(ctx, scope, id, draft.Digest(), draft.PresetChecks())
		if err != nil || claimed || replay.phase != "created" || replay.presets == nil || replay.presets.Result == nil || *replay.presets.Result != outcome {
			t.Fatalf("lost creation outcome: %v", err)
		}
		draft.MilestoneID = 3
		if _, _, err := s.claimIssueWrite(ctx, scope, id, draft.Digest(), draft.PresetChecks()); !errors.Is(err, errIssueRequestConflict) {
			t.Fatalf("changed presets reused the UUID: %v", err)
		}
		scope.targetIssue = 37
		if _, _, err := s.claimIssueWrite(ctx, scope, id, draft.Digest(), checks); err == nil {
			t.Fatal("comment accepted preset metadata")
		}
	})
	t.Run("comment receipts use the stable target Issue independently", func(t *testing.T) {
		scope := issueWriteScope{owner: owner, instance: instance, repoID: repoID, actorID: "21", targetIssue: 40}
		const request = "7bda3ab8-2b8b-44d7-8e86-c96cbbbfcaac"
		payload := sha256.Sum256([]byte("same user may post to another Issue"))
		if _, err := s.issueWrite(ctx, scope, request); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("repository creation or another Issue leaked into comment request: %v", err)
		}
		if _, claimed, err := s.claimIssueWrite(ctx, scope, request, payload, nil); err != nil || !claimed {
			t.Fatalf("repository creation incorrectly blocked first comment: %v", err)
		}
		other := scope
		other.targetIssue++
		if _, claimed, err := s.claimIssueWrite(ctx, other, request, payload, nil); err != nil || !claimed {
			t.Fatalf("another Issue incorrectly blocked comment: %v", err)
		}
		if _, claimed, err := s.claimIssueWrite(ctx, scope, request, payload, nil); err != nil || claimed {
			t.Fatalf("the same comment request was claimed for another write: %v", err)
		}
	})
}
