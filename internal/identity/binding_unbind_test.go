package identity

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

func testGiteaUnbind(t *testing.T, pool, owner *pgxpool.Pool) {
	ctx := t.Context()
	forge := giteaOAuth{
		instanceID: "unbind-fixture", issuer: "https://gitea.example.test",
		oauth: oauth2.Config{ClientID: "resource-fixture"},
	}
	service := &Service{
		db: pool, issuer: "https://workbench.fixture/" + oauth2.GenerateVerifier(),
		publicOrigin: testOrigin, publicScheme: "https", binding: &forge,
		resources: &resourceAuthorization{purpose: readGrantPurpose, upstream: forge, activeKey: "fixture"},
	}
	grantService := resourceGrantService{service, service.resources}
	defer func() {
		for _, statement := range []string{
			"DELETE FROM radishforge.projects WHERE workbench_issuer = $1",
			"DELETE FROM radishforge.identity_bindings WHERE workbench_issuer = $1",
			"DELETE FROM radishforge.auth_sessions WHERE issuer = $1",
		} {
			if _, err := owner.Exec(ctx, statement, service.issuer); err != nil {
				t.Errorf("fixture cleanup: %v", err)
			}
		}
	}()
	account := giteaAccount{ID: "100", Login: "ordinary"}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	rejected := func(err error) {
		t.Helper()
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("expected stale request to be rejected, got %v", err)
		}
	}
	newSession := func(subject string) (string, []byte) {
		t.Helper()
		raw := oauth2.GenerateVerifier()
		session := tokenHash(raw)
		must(service.newSession(ctx, session, nil, subject))
		return raw, session
	}
	start := func(session []byte) []byte {
		t.Helper()
		state := tokenHash(oauth2.GenerateVerifier())
		must(service.beginBinding(ctx, session, state, "nonce", "verifier"))
		return state
	}
	consume := func(session, state []byte) {
		t.Helper()
		_, _, err := service.consumeBinding(ctx, session, state)
		must(err)
	}
	bind := func(session []byte, account giteaAccount) resourcePrincipal {
		t.Helper()
		state := start(session)
		consume(session, state)
		must(service.proposeBinding(ctx, session, state, account))
		must(service.confirmBinding(ctx, session, state))
		principal, err := service.resourcePrincipal(ctx, session)
		must(err)
		return principal
	}
	raw, session := newSession("owner")
	_, authorizing := newSession("owner")
	_, verifying := newSession("owner")
	_, reviewing := newSession("owner")
	otherRaw, otherSession := newSession("another-user")
	other := bind(otherSession, giteaAccount{ID: "200", Login: "other"})
	authorizingState := start(authorizing)
	verifyingState := start(verifying)
	consume(verifying, verifyingState)
	reviewingState := start(reviewing)
	consume(reviewing, reviewingState)
	must(service.proposeBinding(ctx, reviewing, reviewingState, account))
	principal := bind(session, account)
	status, err := service.bindingStatus(ctx, session)
	must(err)
	if status.BindingID == "" || status.BindingID != principal.bindingID {
		t.Fatal("confirmed binding must have an unlink identifier")
	}
	_, err = owner.Exec(ctx, `INSERT INTO radishforge.projects (workbench_issuer, workbench_subject, name)
VALUES ($1, 'owner', 'Preserved project')`, service.issuer)
	must(err)
	app := http.NewServeMux()
	Register(app, service)
	postUnbind := func(cookie, origin string, ids []string, want int) {
		t.Helper()
		path := testOrigin + "/api/v1/auth/gitea/unbind"
		r := httptest.NewRequest("POST", path, strings.NewReader(url.Values{"binding_id": ids}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", origin)
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
		}
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		if w.Code != want || (want == 303 && w.Header().Get("Location") != "/#gitea-unbound") {
			t.Fatalf("expected unlink HTTP %d, got %d: %s", want, w.Code, w.Body.String())
		}
	}
	postUnbind("", testOrigin, []string{status.BindingID}, 401)
	postUnbind(raw, "https://other.example.test", []string{status.BindingID}, 403)
	postUnbind(raw, testOrigin, []string{status.BindingID, status.BindingID}, 400)
	postUnbind(otherRaw, testOrigin, []string{status.BindingID}, 409)

	startResource := func(p resourcePrincipal) []byte {
		t.Helper()
		revision := tokenHash(oauth2.GenerateVerifier())
		must(grantService.beginResourceAuthorization(ctx, p, session, revision, "nonce", "verifier"))
		_, _, err := grantService.consumeResourceAuthorization(ctx, p, session, revision)
		must(err)
		return revision
	}
	credential := []byte("synthetic credential ciphertext")
	expires := time.Now().Add(time.Minute)
	revision := startResource(principal)
	must(grantService.activateResourceGrant(ctx, principal, revision, credential, expires))
	refresh := tokenHash(oauth2.GenerateVerifier())
	must(grantService.beginResourceRefresh(ctx, principal, revision, refresh))
	postUnbind(raw, testOrigin, []string{status.BindingID}, 303)
	must(service.bindingSession(ctx, session))
	_, err = service.resourcePrincipal(ctx, session)
	rejected(err)
	_, _, err = service.consumeBinding(ctx, authorizing, authorizingState)
	rejected(err)
	rejected(service.proposeBinding(ctx, verifying, verifyingState, account))
	rejected(service.confirmBinding(ctx, reviewing, reviewingState))
	var grants, projects int
	must(owner.QueryRow(ctx, `SELECT
    (SELECT count(*) FROM radishforge.gitea_resource_grants WHERE workbench_issuer = $1),
    (SELECT count(*) FROM radishforge.projects WHERE workbench_issuer = $1)`, service.issuer).Scan(&grants, &projects))
	if grants != 0 || projects != 1 {
		t.Fatalf("after unlink got %d grants and %d projects", grants, projects)
	}
	if found, err := service.resourcePrincipal(ctx, otherSession); err != nil || found != other {
		t.Fatalf("another identity's binding changed: %v", err)
	}

	fresh := bind(session, account)
	postUnbind(raw, testOrigin, []string{status.BindingID}, 409)
	rejected(grantService.beginResourceAuthorization(ctx, principal, session, revision, "nonce", "verifier"))
	pending := startResource(fresh)
	rejected(grantService.activateResourceGrant(ctx, principal, refresh, credential, expires))
	must(grantService.endResourceGrant(ctx, principal, nil, "", "stopped"))
	if grant, err := grantService.resourceGrant(ctx, fresh, false); err != nil || grant.phase != "verifying" {
		t.Fatalf("old resource stop affected the new grant: %v", err)
	}
	postUnbind(raw, testOrigin, []string{fresh.bindingID}, 303)
	rejected(grantService.activateResourceGrant(ctx, fresh, pending, credential, expires))
}
