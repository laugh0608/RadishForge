package identity

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var ErrIssueFilter = errors.New("the requested Issue filter could not be verified")

type IssueFilters struct {
	Keyword     string
	LabelID     int64
	AssigneeID  int64
	MilestoneID int64
}

func (f IssueFilters) valid() bool {
	return f.LabelID >= 0 && f.AssigneeID >= 0 && f.MilestoneID >= 0 &&
		utf8.ValidString(f.Keyword) && utf8.RuneCountInString(f.Keyword) <= 128 &&
		(f.Keyword == "" || strings.TrimSpace(f.Keyword) != "") && strings.IndexFunc(f.Keyword, unicode.IsControl) < 0
}

type IssueFilterOption struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Unavailable bool   `json:"unavailable,omitempty"`
}

type IssueFilterOptions struct {
	RepositoryID string              `json:"repository_id"`
	Labels       []IssueFilterOption `json:"labels"`
	Assignees    []IssueFilterOption `json:"assignees"`
	Milestones   []IssueMilestone    `json:"milestones"`
}

func (r repositoryReader) filterLabels(ctx context.Context, repo upstreamRepository) ([]IssueFilterOption, error) {
	catalog, err := r.labelCatalog(ctx, repo)
	if err != nil {
		return nil, err
	}
	items := make([]IssueFilterOption, 0, len(catalog))
	counts := make(map[string]int, len(catalog))
	for _, item := range catalog {
		counts[strings.ToLower(item.name)]++
	}
	for id, item := range catalog {
		name := item.name
		// Gitea splits labels on commas. A single ID must never become a list of names.
		ambiguous := counts[strings.ToLower(name)] != 1 || strings.Contains(name, ",") ||
			strings.TrimSpace(name) != name || strings.IndexFunc(name, unicode.IsControl) >= 0
		items = append(items, IssueFilterOption{ID: strconv.FormatInt(id, 10), Name: name, Unavailable: ambiguous})
	}
	slices.SortFunc(items, func(a, b IssueFilterOption) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})
	return items, nil
}

func (r repositoryReader) assigneeChoices(ctx context.Context, repo upstreamRepository) ([]IssueFilterOption, error) {
	users, err := r.assigneeCatalog(ctx, repo)
	if err != nil {
		return nil, err
	}
	candidates, err := assigneeOptions(users, nil)
	if err != nil {
		return nil, err
	}
	items := make([]IssueFilterOption, 0, len(candidates))
	for _, user := range candidates {
		items = append(items, IssueFilterOption{ID: user.ID, Name: user.Login})
	}
	return items, nil
}

func (s *RepositorySession) ReadIssueFilters(ctx context.Context, instance string, id int64) (IssueFilterOptions, error) {
	r, repo, err := s.openRepositoryByID(ctx, instance, id)
	if err != nil {
		return IssueFilterOptions{}, err
	}
	return r.issueFilters(ctx, repo)
}

func (r repositoryReader) issueFilters(ctx context.Context, repo upstreamRepository) (IssueFilterOptions, error) {
	if err := r.checkIssueUnit(ctx, repo, false); err != nil {
		return IssueFilterOptions{}, err
	}
	labels, err := r.filterLabels(ctx, repo)
	if err != nil {
		return IssueFilterOptions{}, err
	}
	users, err := r.assigneeChoices(ctx, repo)
	if err != nil {
		return IssueFilterOptions{}, err
	}
	milestones, err := r.milestoneCatalog(ctx, repo)
	if err != nil {
		return IssueFilterOptions{}, err
	}
	if _, err := r.confirmIssueRepository(ctx, repo, false); err != nil {
		return IssueFilterOptions{}, err
	}
	return verifiedRepositoryResult(ctx, r, IssueFilterOptions{
		RepositoryID: strconv.FormatInt(repo.ID, 10), Labels: labels, Assignees: users, Milestones: milestoneOptions(milestones),
	})
}

type resolvedIssueFilters struct {
	IssueFilters
	label    string
	labelURL string
	login    string
}

func filterName(options []IssueFilterOption, id int64) (string, error) {
	key := strconv.FormatInt(id, 10)
	for _, item := range options {
		if item.ID == key && !item.Unavailable {
			return item.Name, nil
		}
	}
	return "", ErrIssueFilter
}

func (r repositoryReader) resolveIssueFilters(ctx context.Context, repo upstreamRepository, filters IssueFilters) (resolvedIssueFilters, error) {
	result := resolvedIssueFilters{IssueFilters: filters}
	if filters.LabelID != 0 {
		items, err := r.filterLabels(ctx, repo)
		if err != nil {
			return resolvedIssueFilters{}, err
		}
		if repo.Owner.Type == "Organization" {
			result.labelURL = r.repositoryLabelURL(repo, filters.LabelID)
		}
		result.label, err = filterName(items, filters.LabelID)
		if err != nil {
			return resolvedIssueFilters{}, err
		}
	}
	if filters.AssigneeID != 0 {
		items, err := r.assigneeChoices(ctx, repo)
		if err != nil {
			return resolvedIssueFilters{}, err
		}
		result.login, err = filterName(items, filters.AssigneeID)
		if err != nil {
			return resolvedIssueFilters{}, err
		}
	}
	if filters.MilestoneID != 0 {
		items, err := r.milestoneCatalog(ctx, repo)
		if err != nil {
			return resolvedIssueFilters{}, err
		}
		if _, ok := items[filters.MilestoneID]; !ok {
			return resolvedIssueFilters{}, ErrIssueFilter
		}
	}
	return result, nil
}

func (f resolvedIssueFilters) addQuery(query url.Values) {
	if f.Keyword != "" {
		query.Set("q", strings.TrimSpace(f.Keyword))
	}
	if f.LabelID != 0 {
		query.Set("labels", f.label)
	}
	if f.AssigneeID != 0 {
		query.Set("assigned_by", f.login)
	}
	if f.MilestoneID != 0 {
		query.Set("milestones", strconv.FormatInt(f.MilestoneID, 10))
	}
}

// A 200 from Gitea can contain a wider set if a filter disappeared. Check each
// returned association by stable ID before exposing the page or its lookahead.
func (f resolvedIssueFilters) matches(row upstreamIssue) bool {
	if f.LabelID != 0 {
		labels, err := row.selectedLabels()
		label, ok := labels[f.LabelID]
		if err != nil || !ok || label.name != f.label || (f.labelURL != "" && label.url != f.labelURL) {
			return false
		}
	}
	if f.AssigneeID != 0 {
		var users []upstreamAssignee
		if json.Unmarshal(row.Assignees, &users) != nil || !slices.Contains(users, upstreamAssignee{ID: f.AssigneeID, Login: f.login}) {
			return false
		}
	}
	if f.MilestoneID != 0 {
		current, err := row.currentMilestone()
		if err != nil || current.ID != f.MilestoneID {
			return false
		}
	}
	return true
}
