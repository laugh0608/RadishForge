package identity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

type IssueLabel struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Selected  bool   `json:"selected"`
	Available bool   `json:"available"`
}

type IssueLabels struct {
	IssueID      string       `json:"issue_id"`
	RepositoryID string       `json:"repository_id"`
	Revision     string       `json:"revision"`
	Labels       []IssueLabel `json:"labels"`
}

type upstreamLabel struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func (s *RepositorySession) ReadIssueLabels(ctx context.Context, instance string, repoID, number int64) (IssueLabels, error) {
	return readIssueView(ctx, s, instance, repoID, number, repositoryReader.issueLabels)
}

func (r repositoryReader) issueLabels(ctx context.Context, repo upstreamRepository, issue upstreamIssue) (IssueLabels, error) {
	// Continue to an empty page even if the server clamps the requested limit.
	const limit, maxPages = 50, 20
	catalog := make(map[int64]string)
	for page := 1; ; page++ {
		if err := r.checkCurrent(ctx); err != nil {
			return IssueLabels{}, err
		}
		path := "/api/v1/repos/" + repo.FullName + "/labels?limit=" + strconv.Itoa(limit) + "&page=" + strconv.Itoa(page)
		var rows []upstreamLabel
		err := r.get(ctx, path, &rows)
		if errors.Is(err, giteaHTTPDenial(http.StatusForbidden)) || errors.Is(err, giteaHTTPDenial(http.StatusNotFound)) {
			return IssueLabels{}, ErrRepositoryUnavailable
		}
		if err != nil {
			return IssueLabels{}, err
		}
		if rows == nil || len(rows) > limit || (page > maxPages && len(rows) > 0) {
			return IssueLabels{}, errProviderUnavailable
		}
		if len(rows) == 0 {
			break
		}
		for _, row := range rows {
			if row.ID <= 0 || strings.TrimSpace(row.Name) == "" || catalog[row.ID] != "" {
				return IssueLabels{}, errProviderUnavailable
			}
			catalog[row.ID] = row.Name
		}
	}
	view, err := issue.labelView(catalog)
	if err != nil {
		return IssueLabels{}, err
	}
	if _, err := r.confirmRepository(ctx, repo); err != nil {
		return IssueLabels{}, err
	}
	return view, r.checkCurrent(ctx)
}

func (i upstreamIssue) labelView(catalog map[int64]string) (IssueLabels, error) {
	// Gitea may explicitly encode an empty selection as null. Missing data is not an empty set.
	var selected []upstreamLabel
	if json.Unmarshal(i.Labels, &selected) != nil {
		return IssueLabels{}, errProviderUnavailable
	}
	items := make(map[int64]IssueLabel, len(catalog))
	for id, name := range catalog {
		items[id] = IssueLabel{ID: strconv.FormatInt(id, 10), Name: name, Available: true}
	}
	for _, label := range selected {
		item := items[label.ID]
		if label.ID <= 0 || strings.TrimSpace(label.Name) == "" || item.Selected {
			return IssueLabels{}, errProviderUnavailable
		}
		if !item.Available {
			// Keep assigned labels outside the repository catalog visible, never writable.
			item.ID = strconv.FormatInt(label.ID, 10)
			item.Name = label.Name
		}
		item.Selected = true
		items[label.ID] = item
	}
	view := IssueLabels{
		IssueID: strconv.FormatInt(i.ID, 10), RepositoryID: strconv.FormatInt(i.Repository.ID, 10),
		Labels: make([]IssueLabel, 0, len(items)),
	}
	for _, item := range items {
		view.Labels = append(view.Labels, item)
	}
	slices.SortFunc(view.Labels, func(a, b IssueLabel) int { return strings.Compare(a.ID, b.ID) })
	view.Revision = view.revision()
	return view, nil
}

func (v IssueLabels) revision() string {
	data, _ := json.Marshal([]any{v.RepositoryID, v.IssueID, v.Labels})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

type IssueLabelChange struct {
	IssueID  int64
	LabelID  int64
	Revision string
	Selected bool
}

type IssueLabelResult = IssueChangeResult[IssueLabels]

func (w IssueWriter) ChangeLabel(ctx context.Context, number int64, change IssueLabelChange) (IssueLabelResult, error) {
	if number <= 0 || change.IssueID <= 0 || change.LabelID <= 0 || !validIssueRevision(change.Revision) {
		return IssueLabelResult{}, ErrRepositoryInput
	}
	return withLockedIssue(ctx, w, number, change.apply)
}

func (c IssueLabelChange) apply(ctx context.Context, w IssueWriter, before upstreamIssue) (IssueLabelResult, error) {
	if before.ID != c.IssueID {
		return IssueLabelResult{Status: "conflict", Reason: "stale_snapshot"}, nil
	}
	view, err := w.reader.issueLabels(ctx, w.repo, before)
	if err != nil {
		return IssueLabelResult{}, err
	}
	id := strconv.FormatInt(c.LabelID, 10)
	index := slices.IndexFunc(view.Labels, func(l IssueLabel) bool { return l.ID == id && l.Available })
	if index < 0 {
		return IssueLabelResult{Status: "conflict", Reason: "label_unavailable", Current: &view}, nil
	}
	if view.Labels[index].Selected == c.Selected {
		return IssueLabelResult{Status: "unchanged", Current: &view}, nil
	}
	if view.Revision != c.Revision {
		return IssueLabelResult{Status: "conflict", Reason: "stale_snapshot", Current: &view}, nil
	}
	if err := w.checkWriteTarget(ctx); err != nil {
		return IssueLabelResult{}, err
	}
	path := "/" + strconv.FormatInt(before.Number, 10) + "/labels"
	var status, expected int
	var reason string
	if c.Selected {
		payload, _ := json.Marshal(struct {
			Labels []int64 `json:"labels"`
		}{[]int64{c.LabelID}})
		expected = http.StatusOK
		status, reason = w.sendIssueChange(ctx, http.MethodPost, path, payload, expected)
	} else {
		expected = http.StatusNoContent
		status, reason = w.sendIssueChange(ctx, http.MethodDelete, path+"/"+id, nil, expected)
	}
	result := IssueLabelResult{UpstreamStatus: status, Reason: reason}
	result.Current = readBackIssue(ctx, w, before, w.reader.issueLabels)
	// Compare the entire expected set. A successful response may silently ignore the ID.
	view.Labels[index].Selected = c.Selected
	result.reconcileTarget(expected, result.Current != nil && result.Current.Revision == view.revision())
	return result, nil
}
