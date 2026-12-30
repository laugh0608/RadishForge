package identity

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const (
	pullPageSize = 20
	MaxPullPage  = 10000
)

type PullSummary struct {
	Number string `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	URL    string `json:"url"`
}

type PullPage struct {
	Repository Repository    `json:"repository"`
	Items      []PullSummary `json:"items"`
	HasMore    bool          `json:"has_more"`
}

type upstreamPull struct {
	Number int64  `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Merged *bool  `json:"merged"`
	Base   struct {
		RepoID int64 `json:"repo_id"`
		Repo   struct {
			ID       int64  `json:"id"`
			FullName string `json:"full_name"`
		} `json:"repo"`
	} `json:"base"`
}

func (p upstreamPull) summary(repo upstreamRepository) (PullSummary, error) {
	// The head may be a fork. Only the base owns the repository-local number.
	if p.Base.RepoID != repo.ID || p.Base.Repo.ID != repo.ID || p.Base.Repo.FullName != repo.FullName ||
		p.Number <= 0 || strings.TrimSpace(p.Title) == "" || p.Merged == nil ||
		(p.State != "open" && p.State != "closed") || (*p.Merged && p.State != "closed") {
		return PullSummary{}, errProviderUnavailable
	}
	state := p.State
	if *p.Merged {
		state = "merged"
	}
	return PullSummary{Number: strconv.FormatInt(p.Number, 10), Title: p.Title, State: state}, nil
}

func (s *RepositorySession) ReadPulls(ctx context.Context, instance string, id int64, page int) (PullPage, error) {
	if id <= 0 || page < 1 || page > MaxPullPage {
		return PullPage{}, ErrRepositoryInput
	}
	if s.grants.authorization.purpose.name != readGrantPurpose.name {
		return PullPage{}, ErrRepositoryUnavailable
	}
	reader, repo, err := s.openRepositoryByID(ctx, instance, id)
	if err != nil {
		return PullPage{}, err
	}
	return reader.pullList(ctx, repo, page)
}

func (r repositoryReader) pullList(ctx context.Context, repo upstreamRepository, page int) (PullPage, error) {
	if !repo.PullsEnabled {
		return PullPage{}, ErrRepositoryUnavailable
	}
	seen := make(map[int64]int, pullPageSize)
	items, err := r.readPullPage(ctx, repo, page, seen)
	if err != nil {
		return PullPage{}, err
	}
	var hasMore bool
	if len(items) == pullPageSize && page < MaxPullPage {
		next, err := r.readPullPage(ctx, repo, page+1, seen)
		if err != nil {
			return PullPage{}, err
		}
		hasMore = len(next) > 0
	}
	current, err := r.confirmRepository(ctx, repo)
	if err != nil {
		return PullPage{}, err
	}
	if !current.PullsEnabled {
		return PullPage{}, ErrRepositoryUnavailable
	}
	// A team can lose repo.pulls while retaining identical repository metadata
	// and code permissions. Check the unit itself after resolving the current name.
	probe, err := r.fetchPulls(ctx, current, 1, 1)
	if err != nil {
		return PullPage{}, err
	}
	if len(probe) != 0 {
		if _, err := probe[0].summary(current); err != nil {
			return PullPage{}, err
		}
	}
	if (len(items) != 0 && len(probe) == 0) || (page == 1 && len(items) == 0 && len(probe) != 0) {
		return PullPage{}, errResourceChanged
	}
	view := r.view(current)
	for i := range items {
		items[i].URL = view.PullsURL + "/" + items[i].Number
	}
	return verifiedRepositoryResult(ctx, r, PullPage{Repository: view, Items: items, HasMore: hasMore})
}

func (r repositoryReader) fetchPulls(ctx context.Context, repo upstreamRepository, page, limit int) ([]upstreamPull, error) {
	query := url.Values{"state": {"all"}, "page": {strconv.Itoa(page)}, "limit": {strconv.Itoa(limit)}}
	var rows []upstreamPull
	err := r.get(ctx, "/api/v1/repos/"+repo.FullName+"/pulls?"+query.Encode(), &rows)
	// A code-only team can see has_pull_requests=true but receive 404 here.
	if errors.Is(err, giteaHTTPDenial(http.StatusForbidden)) || errors.Is(err, giteaHTTPDenial(http.StatusNotFound)) {
		return nil, ErrRepositoryUnavailable
	}
	if err != nil {
		return nil, err
	}
	if rows == nil || len(rows) > limit {
		return nil, errProviderUnavailable
	}
	return rows, nil
}

func (r repositoryReader) readPullPage(ctx context.Context, repo upstreamRepository, page int, seen map[int64]int) ([]PullSummary, error) {
	rows, err := r.fetchPulls(ctx, repo, page, pullPageSize)
	if err != nil {
		return nil, err
	}
	items := make([]PullSummary, 0, len(rows))
	for _, row := range rows {
		item, err := row.summary(repo)
		if err != nil || seen[row.Number] == page {
			return nil, errProviderUnavailable
		}
		if seen[row.Number] != 0 {
			return nil, errResourceChanged
		}
		seen[row.Number] = page
		items = append(items, item)
	}
	return items, nil
}
