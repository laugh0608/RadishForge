package projects

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laugh0608/RadishForge/internal/identity"
)

type handler struct {
	store store
	auth  *identity.Service
}

func Register(mux *http.ServeMux, db *pgxpool.Pool, auth *identity.Service) {
	if db == nil {
		return
	}
	h := handler{store{db}, auth}
	mux.HandleFunc("GET /api/v1/projects", h.list)
	mux.HandleFunc("POST /api/v1/projects", h.create)
	mux.HandleFunc("GET /api/v1/projects/{project_id}", h.detail)
	mux.HandleFunc("POST /api/v1/projects/{project_id}/components", h.add)
	mux.HandleFunc("GET /api/v1/projects/{project_id}/components/{component_id}/repository", h.code)
	mux.HandleFunc("GET /api/v1/projects/{project_id}/components/{component_id}/pulls", h.pulls)
	mux.HandleFunc("GET /api/v1/projects/{project_id}/components/{component_id}/issue-filters", h.issueFilters)
	mux.HandleFunc("GET /api/v1/projects/{project_id}/components/{component_id}/issues", h.issues)
	mux.HandleFunc("GET /api/v1/projects/{project_id}/components/{component_id}/issues/{number}", h.issues)
	mux.HandleFunc("PATCH /api/v1/projects/{project_id}/components/{component_id}/issues/{number}", h.editIssue)
	mux.HandleFunc("PUT /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/state", h.changeIssueState)
	mux.HandleFunc("GET /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/labels", issueSubresource(h, (*identity.RepositorySession).ReadIssueLabels))
	mux.HandleFunc("PUT /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/labels/{label_id}", h.changeIssueLabel)
	mux.HandleFunc("GET /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/assignees", issueSubresource(h, (*identity.RepositorySession).ReadIssueAssignees))
	mux.HandleFunc("PUT /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/assignees/{user_id}", h.changeIssueAssignee)
	mux.HandleFunc("GET /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/milestone", issueSubresource(h, (*identity.RepositorySession).ReadIssueMilestones))
	mux.HandleFunc("PUT /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/milestone", h.changeIssueMilestone)
	mux.HandleFunc("GET /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/comments", issueSubresource(h, (*identity.RepositorySession).ReadIssueComments))
	mux.HandleFunc("POST /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/comments", h.createIssueComment)
	mux.HandleFunc("GET /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/comment-creation", h.issueCommentCreationState)
	mux.HandleFunc("GET /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/comment-creation/{request_id}", h.issueCommentCreationState)
	mux.HandleFunc("POST /api/v1/projects/{project_id}/components/{component_id}/issues/{number}/comment-creation/acknowledge", h.issueCommentCreationState)
	mux.HandleFunc("POST /api/v1/projects/{project_id}/components/{component_id}/issues", h.createIssue)
	mux.HandleFunc("GET /api/v1/projects/{project_id}/components/{component_id}/issue-creation", h.issueCreationState)
	mux.HandleFunc("GET /api/v1/projects/{project_id}/components/{component_id}/issue-creation/{request_id}", h.issueCreationState)
	mux.HandleFunc("POST /api/v1/projects/{project_id}/components/{component_id}/issue-creation/acknowledge", h.issueCreationState)
}

func (h handler) list(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	session := h.auth.OpenRepositorySession(ctx, w, r)
	if session == nil {
		return
	}
	after, ok := readCursor(r)
	if !ok {
		http.Error(w, "invalid project cursor", http.StatusBadRequest)
		return
	}
	result, err := h.store.list(ctx, sessionOwner(session), after)
	writeResult(w, result, err, http.StatusOK)
}

func (h handler) create(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	session := h.auth.OpenRepositorySession(ctx, w, r)
	if session == nil {
		return
	}
	var input struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &input, 4096) || !validName(input.Name) {
		http.Error(w, "a valid project name is required", http.StatusBadRequest)
		return
	}
	result, err := h.store.create(ctx, sessionOwner(session), strings.TrimSpace(input.Name))
	writeCreated(w, result, err)
}

func (h handler) detail(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	session := h.auth.OpenRepositorySession(ctx, w, r)
	if session == nil {
		return
	}
	id, err := positiveID(r.PathValue("project_id"))
	after, ok := readCursor(r)
	if err != nil || !ok {
		http.Error(w, "invalid project ID or cursor", http.StatusBadRequest)
		return
	}
	owner := sessionOwner(session)
	project, err := h.store.project(ctx, owner, id)
	if err != nil {
		writeResult(w, nil, err, http.StatusOK)
		return
	}
	components, err := h.store.components(ctx, owner, id, after)
	writeResult(w, struct {
		Project    item `json:"project"`
		Components page `json:"components"`
	}{project, components}, err, http.StatusOK)
}

func (h handler) add(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	session := h.auth.OpenRepositorySession(ctx, w, r)
	if session == nil || !identity.AllowRepositoryWriteTime(w) {
		return
	}
	id, err := positiveID(r.PathValue("project_id"))
	var input struct {
		Name  string `json:"name"`
		Owner string `json:"owner"`
		Repo  string `json:"repo"`
	}
	if err != nil || !readJSON(w, r, &input, 4096) || !validName(input.Name) {
		http.Error(w, "a project ID, component name and repository are required", http.StatusBadRequest)
		return
	}
	owner := sessionOwner(session)
	if _, err := h.store.project(ctx, owner, id); err != nil {
		writeResult(w, nil, err, http.StatusOK)
		return
	}
	repo, err := session.LookupRepository(ctx, input.Owner, input.Repo)
	if err != nil {
		identity.WriteRepositoryError(w, err)
		return
	}
	repoID, err := positiveID(repo.ID)
	if err != nil {
		http.Error(w, "repository identity could not be verified", http.StatusServiceUnavailable)
		return
	}
	result, err := h.store.add(ctx, owner, id, strings.TrimSpace(input.Name), session.InstanceID(), repoID)
	writeCreated(w, result, err)
}

func (h handler) readComponent(ctx context.Context, w http.ResponseWriter, r *http.Request) (*identity.RepositorySession, string, int64) {
	session := h.auth.OpenRepositorySession(ctx, w, r)
	if session == nil || !identity.AllowRepositoryWriteTime(w) {
		return nil, "", 0
	}
	projectID, projectErr := positiveID(r.PathValue("project_id"))
	componentID, componentErr := positiveID(r.PathValue("component_id"))
	if projectErr != nil || componentErr != nil {
		http.Error(w, "invalid project or component", http.StatusBadRequest)
		return nil, "", 0
	}
	instance, repoID, err := h.store.repository(ctx, sessionOwner(session), projectID, componentID)
	if err != nil {
		writeResult(w, nil, err, http.StatusOK)
		return nil, "", 0
	}
	return session, instance, repoID
}

func (h handler) code(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	session := h.auth.OpenRepositorySession(ctx, w, r)
	if session == nil || !identity.AllowRepositoryWriteTime(w) {
		return
	}
	projectID, projectErr := positiveID(r.PathValue("project_id"))
	componentID, componentErr := positiveID(r.PathValue("component_id"))
	query, ok := readCodeQuery(r)
	if projectErr != nil || componentErr != nil || !ok {
		http.Error(w, "invalid component or repository query", http.StatusBadRequest)
		return
	}
	instance, repoID, err := h.store.repository(ctx, sessionOwner(session), projectID, componentID)
	if err != nil {
		writeResult(w, nil, err, http.StatusOK)
		return
	}
	result, err := session.ReadCode(ctx, instance, repoID, query)
	if err != nil {
		identity.WriteRepositoryError(w, err)
		return
	}
	writeResult(w, result, nil, http.StatusOK)
}

func sessionOwner(session *identity.RepositorySession) principal {
	issuer, subject := session.Owner()
	return principal{issuer, subject}
}

func readJSON(w http.ResponseWriter, r *http.Request, target any, limit int64) bool {
	content, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || content != "application/json" {
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(target) == nil && decoder.Decode(new(any)) == io.EOF
}

func validName(name string) bool {
	name = strings.TrimSpace(name)
	return name != "" && utf8.RuneCountInString(name) <= 100 && strings.IndexFunc(name, unicode.IsControl) == -1
}

func positiveID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != raw {
		return 0, errors.New("expected a canonical positive integer")
	}
	return id, nil
}

func readCursor(r *http.Request) (int64, bool) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(query) > 1 || (len(query) == 1 && len(query["after"]) != 1) {
		return 0, false
	}
	if len(query) == 0 {
		return 0, true
	}
	after, err := positiveID(query.Get("after"))
	return after, err == nil
}

func readCodeQuery(r *http.Request) (identity.CodeQuery, bool) {
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return identity.CodeQuery{}, false
	}
	for key, value := range values {
		if len(value) != 1 || (key != "view" && key != "path" && key != "ref" && key != "page") {
			return identity.CodeQuery{}, false
		}
	}
	query := identity.CodeQuery{View: "files", Path: values.Get("path"), Ref: values.Get("ref"), Page: 1}
	if values.Has("view") {
		query.View = values.Get("view")
	}
	if values.Has("page") {
		page, err := positiveID(values.Get("page"))
		if err != nil || page > 10000 {
			return identity.CodeQuery{}, false
		}
		query.Page = int(page)
	}
	return query, true
}

func writeCreated(w http.ResponseWriter, result item, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "the name already exists in this scope", http.StatusConflict)
		return
	}
	writeResult(w, result, err, http.StatusCreated)
}

func writeResult(w http.ResponseWriter, result any, err error, status int) {
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "project or component not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "project state could not be verified", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(result)
}
