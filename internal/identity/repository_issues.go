package identity

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

const (
	issuePageSize = 20
	MaxIssuePage  = 10000
)

var ErrIssueUnavailable = errors.New("the requested repository issue is unavailable")

type IssueSummary struct {
	Number string `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
}

type IssuePage struct {
	Repository Repository     `json:"repository"`
	Items      []IssueSummary `json:"items"`
	HasMore    bool           `json:"has_more"`
}

type IssueDetail struct {
	Repository Repository `json:"repository"`
	IssueSummary
	IssueID        string `json:"issue_id"`
	Body           string `json:"body"`
	URL            string `json:"url"`
	ContentVersion string `json:"content_version,omitempty"`
	EditRevision   string `json:"edit_revision,omitempty"`
}

type upstreamIssue struct {
	ID             int64           `json:"id"`
	Number         int64           `json:"number"`
	Title          string          `json:"title"`
	State          string          `json:"state"`
	Body           *string         `json:"body"`
	ContentVersion *int64          `json:"content_version"`
	Assignees      json.RawMessage `json:"assignees"`
	Milestone      json.RawMessage `json:"milestone"`
	Labels         json.RawMessage `json:"labels"`
	PullRequest    json.RawMessage `json:"pull_request"`
	Repository     struct {
		ID int64 `json:"id"`
	} `json:"repository"`
	User struct {
		ID int64 `json:"id"`
	} `json:"user"`
}

func (i upstreamIssue) isPullRequest() bool {
	return len(i.PullRequest) > 0 && string(i.PullRequest) != "null"
}

func (i upstreamIssue) summary(repoID int64) (IssueSummary, error) {
	if i.isPullRequest() || i.Repository.ID != repoID || i.Number <= 0 || i.Title == "" ||
		(i.State != "open" && i.State != "closed") {
		return IssueSummary{}, errProviderUnavailable
	}
	return IssueSummary{Number: strconv.FormatInt(i.Number, 10), Title: i.Title, State: i.State}, nil
}

func (s *RepositorySession) ReadIssues(ctx context.Context, instance string, id int64, state string, page int, filters IssueFilters) (IssuePage, error) {
	if !filters.valid() || page < 1 || page > MaxIssuePage || (state != "open" && state != "closed") {
		return IssuePage{}, ErrRepositoryInput
	}
	reader, repo, err := s.openIssueRepository(ctx, instance, id)
	if err != nil {
		return IssuePage{}, err
	}
	return reader.issueList(ctx, repo, state, page, filters)
}

func (reader repositoryReader) issueList(ctx context.Context, repo upstreamRepository, state string, page int, filters IssueFilters) (IssuePage, error) {
	resolved, err := reader.resolveIssueFilters(ctx, repo, filters)
	if err != nil {
		return IssuePage{}, err
	}
	seen := make(map[int64]int, issuePageSize)
	items, err := reader.readIssuePage(ctx, repo, state, page, resolved, seen)
	if err != nil {
		return IssuePage{}, err
	}
	var hasMore bool
	if len(items) == issuePageSize && page < MaxIssuePage {
		// Query the next page at the same limit so page offsets remain consistent.
		next, err := reader.readIssuePage(ctx, repo, state, page+1, resolved, seen)
		if err != nil {
			return IssuePage{}, err
		}
		hasMore = len(next) > 0
	}
	// Recheck even an empty result. A renamed or deleted candidate is not zero matches.
	latest, err := reader.resolveIssueFilters(ctx, repo, filters)
	if err != nil {
		return IssuePage{}, err
	}
	if latest != resolved {
		return IssuePage{}, ErrIssueFilter
	}
	current, err := reader.confirmRepository(ctx, repo)
	if err != nil {
		return IssuePage{}, err
	}
	return IssuePage{Repository: reader.view(current), Items: items, HasMore: hasMore}, reader.checkCurrent(ctx)
}

func (s *RepositorySession) ReadIssue(ctx context.Context, instance string, id, number int64) (IssueDetail, error) {
	return readIssueView(ctx, s, instance, id, number, repositoryReader.issueDetail)
}

func readIssueView[T any](ctx context.Context, s *RepositorySession, instance string, repoID, number int64,
	view func(repositoryReader, context.Context, upstreamRepository, upstreamIssue) (T, error),
) (T, error) {
	var zero T
	if number <= 0 {
		return zero, ErrRepositoryInput
	}
	reader, repository, err := s.openIssueRepository(ctx, instance, repoID)
	if err != nil {
		return zero, err
	}
	issue, err := reader.readIssue(ctx, repository, number)
	if err != nil {
		return zero, err
	}
	return view(reader, ctx, repository, issue)
}

func (r repositoryReader) readIssue(ctx context.Context, repo upstreamRepository, number int64) (upstreamIssue, error) {
	var issue upstreamIssue
	err := r.readIssueJSON(ctx, repo, "/"+strconv.FormatInt(number, 10), &issue)
	if errors.Is(err, giteaHTTPDenial(http.StatusNotFound)) || (err == nil && issue.isPullRequest()) {
		return upstreamIssue{}, ErrIssueUnavailable
	}
	if err != nil {
		return upstreamIssue{}, err
	}
	_, err = issue.summary(repo.ID)
	if err != nil || issue.ID <= 0 || issue.Number != number || issue.Body == nil {
		return upstreamIssue{}, errProviderUnavailable
	}
	return issue, nil
}

func (r repositoryReader) issueDetail(ctx context.Context, repo upstreamRepository, issue upstreamIssue) (IssueDetail, error) {
	summary, err := issue.summary(repo.ID)
	if err != nil || issue.Body == nil {
		return IssueDetail{}, errProviderUnavailable
	}
	current, err := r.confirmRepository(ctx, repo)
	if err != nil {
		return IssueDetail{}, err
	}
	result := IssueDetail{
		Repository: r.view(current), IssueSummary: summary, IssueID: strconv.FormatInt(issue.ID, 10),
		Body: *issue.Body, URL: r.issueURL(current, issue.Number),
	}
	result.EditRevision = issue.editRevision()
	if result.EditRevision != "" {
		result.ContentVersion = strconv.FormatInt(*issue.ContentVersion, 10)
	}
	return result, r.checkCurrent(ctx)
}

func (r repositoryReader) issueURL(repo upstreamRepository, number int64) string {
	return r.session.grants.authorization.upstream.base + "/" + repo.FullName + "/issues/" + strconv.FormatInt(number, 10)
}

func (s *RepositorySession) openIssueRepository(ctx context.Context, instance string, id int64) (repositoryReader, upstreamRepository, error) {
	if instance != s.InstanceID() {
		return repositoryReader{}, upstreamRepository{}, ErrRepositoryUnavailable
	}
	reader, err := s.openReader(ctx)
	if err != nil {
		return repositoryReader{}, upstreamRepository{}, err
	}
	repo, err := reader.byID(ctx, id)
	return reader, repo, err
}

func (r repositoryReader) readIssueJSON(ctx context.Context, repo upstreamRepository, suffix string, result any) error {
	if err := r.checkCurrent(ctx); err != nil {
		return err
	}
	err := r.get(ctx, "/api/v1/repos/"+repo.FullName+"/issues"+suffix, result)
	if errors.Is(err, giteaHTTPDenial(http.StatusForbidden)) {
		return ErrRepositoryUnavailable
	}
	return err
}

func (r repositoryReader) readIssuePage(ctx context.Context, repo upstreamRepository, state string, page int, filters resolvedIssueFilters, seen map[int64]int) ([]IssueSummary, error) {
	query := url.Values{
		"type": {"issues"}, "state": {state}, "page": {strconv.Itoa(page)}, "limit": {strconv.Itoa(issuePageSize)},
	}
	filters.addQuery(query)
	var rows []upstreamIssue
	err := r.readIssueJSON(ctx, repo, "?"+query.Encode(), &rows)
	if errors.Is(err, giteaHTTPDenial(http.StatusNotFound)) {
		return nil, ErrRepositoryUnavailable
	}
	if err != nil {
		return nil, err
	}
	if rows == nil || len(rows) > issuePageSize {
		return nil, errProviderUnavailable
	}
	items := make([]IssueSummary, 0, len(rows))
	for _, row := range rows {
		item, err := row.summary(repo.ID)
		if err != nil || row.State != state || seen[row.Number] == page {
			return nil, errProviderUnavailable
		}
		// A shifted page boundary can repeat a matching Issue even when every row passes the filters.
		if seen[row.Number] != 0 || !filters.matches(row) {
			return nil, ErrIssueFilter
		}
		seen[row.Number] = page
		items = append(items, item)
	}
	return items, nil
}
