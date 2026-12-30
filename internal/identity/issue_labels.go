package identity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

type IssueLabel struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Selected  bool   `json:"selected"`
	Available bool   `json:"available"`
	group     string
}

type IssueLabels struct {
	IssueID      string       `json:"issue_id"`
	RepositoryID string       `json:"repository_id"`
	Revision     string       `json:"revision"`
	Labels       []IssueLabel `json:"labels"`
}

type upstreamLabel struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	URL       string `json:"url"`
	Exclusive *bool  `json:"exclusive"`
}

type labelInfo struct {
	name  string
	url   string
	group string
}

func (l upstreamLabel) info() (labelInfo, error) {
	if l.ID <= 0 || strings.TrimSpace(l.Name) == "" {
		return labelInfo{}, errProviderUnavailable
	}
	info := labelInfo{name: l.Name, url: l.URL}
	// Gitea 28.2.0 groups exclusive labels by the exact prefix before the last slash.
	if end := strings.LastIndexByte(l.Name, '/'); end > 0 && end < len(l.Name)-1 {
		if l.Exclusive == nil {
			return labelInfo{}, errProviderUnavailable
		}
		if *l.Exclusive {
			info.group = l.Name[:end]
		}
	}
	return info, nil
}

// Compare provenance locally. Never follow a URL supplied by a label.
func (r repositoryReader) repositoryLabelURL(repo upstreamRepository, id int64) string {
	return r.session.grants.authorization.upstream.base + "/api/v1/repos/" + repo.FullName + "/labels/" + strconv.FormatInt(id, 10)
}

func (s *RepositorySession) ReadIssueLabels(ctx context.Context, instance string, repoID, number int64) (IssueLabels, error) {
	return readIssueView(ctx, s, instance, repoID, number, repositoryReader.issueLabels)
}

func (r repositoryReader) labelCatalog(ctx context.Context, repo upstreamRepository) (map[int64]labelInfo, error) {
	catalog := make(map[int64]labelInfo)
	err := readIssueCatalog(ctx, r, repo, "labels", url.Values{}, func(row upstreamLabel) error {
		info, err := row.info()
		if err != nil {
			return err
		}
		if _, duplicate := catalog[row.ID]; duplicate || (repo.Owner.Type == "Organization" && row.URL != r.repositoryLabelURL(repo, row.ID)) {
			return errProviderUnavailable
		}
		catalog[row.ID] = info
		return nil
	})
	return catalog, err
}

func (r repositoryReader) issueLabels(ctx context.Context, repo upstreamRepository, issue upstreamIssue) (IssueLabels, error) {
	catalog, err := r.labelCatalog(ctx, repo)
	if err != nil {
		return IssueLabels{}, err
	}
	view, err := issue.labelView(catalog)
	if err != nil {
		return IssueLabels{}, err
	}
	if _, err := r.confirmIssueRepository(ctx, repo, true); err != nil {
		return IssueLabels{}, err
	}
	return verifiedRepositoryResult(ctx, r, view)
}

func (i upstreamIssue) selectedLabels() (map[int64]labelInfo, error) {
	// Gitea may explicitly encode an empty selection as null. Missing data is not an empty set.
	var selected []upstreamLabel
	if json.Unmarshal(i.Labels, &selected) != nil {
		return nil, errProviderUnavailable
	}
	items := make(map[int64]labelInfo, len(selected))
	for _, label := range selected {
		info, err := label.info()
		if _, dup := items[label.ID]; err != nil || dup {
			return nil, errProviderUnavailable
		}
		items[label.ID] = info
	}
	return items, nil
}

func (i upstreamIssue) labelView(catalog map[int64]labelInfo) (IssueLabels, error) {
	selected, err := i.selectedLabels()
	if err != nil {
		return IssueLabels{}, err
	}
	items := make(map[int64]IssueLabel, len(catalog))
	for id, v := range catalog {
		items[id] = IssueLabel{ID: strconv.FormatInt(id, 10), Name: v.name, Available: true, group: v.group}
	}
	for id, v := range selected {
		item, ok := items[id]
		if ok && catalog[id] != v {
			// Do not combine a stale selection with a renamed or reclassified candidate.
			return IssueLabels{}, errResourceChanged
		}
		if !ok {
			// Inherited labels participate in conflict checks, never in the writable catalog.
			item = IssueLabel{ID: strconv.FormatInt(id, 10), Name: v.name, group: v.group}
		}
		item.Selected = true
		items[id] = item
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
	// Include exclusivity in the opaque revision without changing the public fields.
	var exclusive []string
	for _, l := range v.Labels {
		if l.group != "" {
			exclusive = append(exclusive, l.ID)
		}
	}
	data, _ := json.Marshal([]any{v.RepositoryID, v.IssueID, v.Labels, exclusive})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (v IssueLabels) wouldReplace(target IssueLabel) bool {
	return target.group != "" && slices.ContainsFunc(v.Labels, func(l IssueLabel) bool {
		return l.Selected && l.ID != target.ID && l.group == target.group
	})
}

// Directory paging can outlive a native rename or the assignment of an
// inherited label. Recheck both sides before changing an organization Issue.
func (w IssueWriter) checkLabelChange(ctx context.Context, before upstreamIssue, target IssueLabel) error {
	var row upstreamLabel
	err := w.reader.get(ctx, "/api/v1/repos/"+w.repo.FullName+"/labels/"+target.ID, &row)
	if errors.Is(err, giteaHTTPDenial(http.StatusNotFound)) {
		return errResourceChanged
	}
	if errors.Is(err, giteaHTTPDenial(http.StatusForbidden)) {
		return ErrRepositoryUnavailable
	}
	if err != nil {
		return err
	}
	info, err := row.info()
	if err != nil {
		return err
	}
	if strconv.FormatInt(row.ID, 10) != target.ID || info.name != target.Name || info.group != target.group ||
		info.url != w.reader.repositoryLabelURL(w.repo, row.ID) {
		return errResourceChanged
	}
	current, err := w.reader.readIssue(ctx, w.repo, before.Number)
	if err != nil {
		return err
	}
	prev, err := before.selectedLabels()
	if err != nil {
		return err
	}
	next, err := current.selectedLabels()
	if err != nil {
		return err
	}
	if before.ID != current.ID || !maps.Equal(prev, next) {
		return errResourceChanged
	}
	return w.reader.checkCurrent(ctx)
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
	if c.Selected && view.wouldReplace(view.Labels[index]) {
		return IssueLabelResult{Status: "conflict", Reason: "label_unavailable", Current: &view}, nil
	}
	if err := w.checkWriteTarget(ctx, true); err != nil {
		return IssueLabelResult{}, err
	}
	if w.repo.Owner.Type == "Organization" {
		if err := w.checkLabelChange(ctx, before, view.Labels[index]); err != nil {
			return IssueLabelResult{}, err
		}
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
