package identity

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

var (
	ErrRepositoryUnavailable = errors.New("Gitea repository is unavailable to the current account")
	ErrRepositoryInput       = errors.New("invalid repository input")
	ErrCodeUnavailable       = errors.New("the requested repository code is unavailable")
)

// RepositorySession gives workbench features scoped repository reads without sharing credentials.
type RepositorySession struct {
	service *Service
	owner   resourcePrincipal
	session []byte
}

func (s *Service) OpenRepositorySession(ctx context.Context, w http.ResponseWriter, r *http.Request) *RepositorySession {
	if s == nil || s.resources == nil {
		privateResponse(w)
		http.NotFound(w, r)
		return nil
	}
	owner, session := s.resourceRequest(ctx, w, r)
	if session == nil {
		return nil
	}
	return &RepositorySession{s, owner, session}
}

func (s *RepositorySession) Owner() (issuer, subject string) {
	return s.owner.issuer, s.owner.subject
}

func (s *RepositorySession) InstanceID() string {
	return s.service.resources.upstream.instanceID
}

type repositoryReader struct {
	session  *RepositorySession
	access   string
	revision []byte
}

func (s *RepositorySession) openReader(ctx context.Context) (repositoryReader, error) {
	access, revision, err := s.service.resourceAccess(ctx, s.owner)
	if err != nil {
		return repositoryReader{}, err
	}
	reader := repositoryReader{s, access, revision}
	return reader, reader.checkCurrent(ctx)
}

func (r repositoryReader) checkCurrent(ctx context.Context) error {
	allowed, err := r.session.service.resourceReadAllowed(ctx, r.session.owner, r.session.session, r.revision)
	if err == nil && !allowed {
		return errResourceChanged
	}
	return err
}

func (r repositoryReader) get(ctx context.Context, path string, result any) error {
	err := r.session.service.resources.upstream.readJSON(ctx, http.MethodGet, path, nil, r.access, result)
	if errors.Is(err, giteaHTTPDenial(http.StatusUnauthorized)) {
		return r.session.service.failResourceOperation(ctx, r.session.owner, r.revision, "active", err)
	}
	return err
}

type Repository struct {
	ID            string `json:"id"`
	FullName      string `json:"full_name"`
	Private       bool   `json:"private"`
	DefaultBranch string `json:"default_branch"`
	PullsURL      string `json:"pulls_url,omitempty"`
}

type upstreamRepository struct {
	ID            int64  `json:"id"`
	FullName      string `json:"full_name"`
	Private       *bool  `json:"private"`
	DefaultBranch string `json:"default_branch"`
	Empty         bool   `json:"empty"`
	PullsEnabled  bool   `json:"has_pull_requests"`
}

func (r repositoryReader) repository(ctx context.Context, path string) (upstreamRepository, error) {
	var repo upstreamRepository
	if err := r.get(ctx, path, &repo); err != nil {
		if errors.Is(err, giteaHTTPDenial(http.StatusForbidden)) || errors.Is(err, giteaHTTPDenial(http.StatusNotFound)) {
			return upstreamRepository{}, ErrRepositoryUnavailable
		}
		return upstreamRepository{}, err
	}
	owner, name, split := strings.Cut(repo.FullName, "/")
	if repo.ID < 1 || repo.Private == nil || !split || !validRepositoryName(owner) || !validRepositoryName(name) {
		return upstreamRepository{}, errProviderUnavailable
	}
	return repo, nil
}

func (r repositoryReader) byID(ctx context.Context, id int64) (upstreamRepository, error) {
	repo, err := r.repository(ctx, "/api/v1/repositories/"+strconv.FormatInt(id, 10))
	if err != nil {
		return upstreamRepository{}, err
	}
	if repo.ID != id {
		return upstreamRepository{}, errProviderUnavailable
	}
	return repo, nil
}

// Name-based APIs must still refer to the same repository when their results are returned.
func (r repositoryReader) confirmRepository(ctx context.Context, repo upstreamRepository) (upstreamRepository, error) {
	current, err := r.byID(ctx, repo.ID)
	if err != nil {
		return upstreamRepository{}, err
	}
	if current.FullName != repo.FullName {
		return upstreamRepository{}, errResourceChanged
	}
	return current, nil
}

func (r repositoryReader) view(repo upstreamRepository) Repository {
	view := Repository{
		ID: strconv.FormatInt(repo.ID, 10), FullName: repo.FullName, Private: *repo.Private,
		DefaultBranch: repo.DefaultBranch,
	}
	if repo.PullsEnabled {
		view.PullsURL = r.session.service.resources.upstream.base + "/" + repo.FullName + "/pulls"
	}
	return view
}

func (s *RepositorySession) LookupRepository(ctx context.Context, owner, name string) (Repository, error) {
	if !validRepositoryName(owner) || !validRepositoryName(name) {
		return Repository{}, ErrRepositoryInput
	}
	reader, err := s.openReader(ctx)
	if err != nil {
		return Repository{}, err
	}
	repo, err := reader.repository(ctx, "/api/v1/repos/"+owner+"/"+name)
	if err != nil {
		return Repository{}, err
	}
	if !strings.EqualFold(repo.FullName, owner+"/"+name) {
		return Repository{}, ErrRepositoryUnavailable
	}
	return reader.view(repo), reader.checkCurrent(ctx)
}

func WriteRepositoryError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrRepositoryInput):
		http.Error(w, "invalid repository input", http.StatusBadRequest)
	case errors.Is(err, ErrRepositoryUnavailable):
		http.Error(w, "repository is unavailable to this Gitea account", http.StatusForbidden)
	case errors.Is(err, ErrCodeUnavailable):
		http.Error(w, "repository code is unavailable at this path or revision", http.StatusNotFound)
	default:
		writeResourceError(w, err)
	}
}

// Repository calls can involve a token refresh plus several bounded upstream reads.
func AllowRepositoryWriteTime(w http.ResponseWriter) bool {
	return allowResourceWriteTime(w, repositoryWriteTimeout)
}
