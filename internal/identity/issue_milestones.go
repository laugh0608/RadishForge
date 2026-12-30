package identity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

type IssueMilestone struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	State string `json:"state"`
}

type IssueMilestones struct {
	IssueID      string           `json:"issue_id"`
	RepositoryID string           `json:"repository_id"`
	Revision     string           `json:"revision"`
	MilestoneID  *string          `json:"milestone_id"`
	Milestones   []IssueMilestone `json:"milestones"`
}

type upstreamMilestone struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	State string `json:"state"`
}

func (s *RepositorySession) ReadIssueMilestones(ctx context.Context, instance string, repoID, number int64) (IssueMilestones, error) {
	return readIssueView(ctx, s, instance, repoID, number, repositoryReader.issueMilestones)
}

func (r repositoryReader) milestoneCatalog(ctx context.Context, repo upstreamRepository) (map[int64]upstreamMilestone, error) {
	catalog := make(map[int64]upstreamMilestone)
	err := readIssueCatalog(ctx, r, repo, "milestones", url.Values{"state": {"all"}}, func(row upstreamMilestone) error {
		if row.ID <= 0 || strings.TrimSpace(row.Title) == "" || (row.State != "open" && row.State != "closed") || catalog[row.ID].ID != 0 {
			return errProviderUnavailable
		}
		catalog[row.ID] = row
		return nil
	})
	return catalog, err
}

func (r repositoryReader) issueMilestones(ctx context.Context, repo upstreamRepository, issue upstreamIssue) (IssueMilestones, error) {
	catalog, err := r.milestoneCatalog(ctx, repo)
	if err != nil {
		return IssueMilestones{}, err
	}
	view, err := issue.milestoneView(catalog)
	if err != nil {
		return IssueMilestones{}, err
	}
	if _, err := r.confirmIssueRepository(ctx, repo, true); err != nil {
		return IssueMilestones{}, err
	}
	return verifiedRepositoryResult(ctx, r, view)
}

// Only an explicit null proves that there is no current milestone.
func (i upstreamIssue) currentMilestone() (upstreamMilestone, error) {
	if string(i.Milestone) == "null" {
		return upstreamMilestone{}, nil
	}
	var current upstreamMilestone
	if json.Unmarshal(i.Milestone, &current) != nil || current.ID <= 0 {
		return upstreamMilestone{}, errProviderUnavailable
	}
	return current, nil
}

func (i upstreamIssue) milestoneView(catalog map[int64]upstreamMilestone) (IssueMilestones, error) {
	current, err := i.currentMilestone()
	if err != nil {
		return IssueMilestones{}, err
	}
	view := IssueMilestones{
		IssueID: strconv.FormatInt(i.ID, 10), RepositoryID: strconv.FormatInt(i.Repository.ID, 10),
		Milestones: milestoneOptions(catalog),
	}
	if current.ID != 0 {
		if catalog[current.ID] != current {
			return IssueMilestones{}, errResourceChanged
		}
		id := strconv.FormatInt(current.ID, 10)
		view.MilestoneID = &id
	}
	view.Revision = view.revision()
	return view, nil
}

func milestoneOptions(catalog map[int64]upstreamMilestone) []IssueMilestone {
	items := make([]IssueMilestone, 0, len(catalog))
	for _, row := range catalog {
		items = append(items, IssueMilestone{ID: strconv.FormatInt(row.ID, 10), Title: row.Title, State: row.State})
	}
	slices.SortFunc(items, func(a, b IssueMilestone) int {
		if a.State != b.State {
			return strings.Compare(b.State, a.State)
		}
		if a.Title != b.Title {
			return strings.Compare(a.Title, b.Title)
		}
		return strings.Compare(a.ID, b.ID)
	})
	return items
}

func (v IssueMilestones) revision() string {
	data, _ := json.Marshal([]any{v.RepositoryID, v.IssueID, v.MilestoneID, v.Milestones})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

type IssueMilestoneChange struct {
	IssueID     int64
	Revision    string
	MilestoneID int64 // Zero means the caller explicitly requested clearing the milestone.
}

type IssueMilestoneResult = IssueChangeResult[IssueMilestones]

func (w IssueWriter) ChangeMilestone(ctx context.Context, number int64, change IssueMilestoneChange) (IssueMilestoneResult, error) {
	if number <= 0 || change.IssueID <= 0 || change.MilestoneID < 0 || !validIssueRevision(change.Revision) {
		return IssueMilestoneResult{}, ErrRepositoryInput
	}
	return withLockedIssue(ctx, w, number, change.apply)
}

func (c IssueMilestoneChange) apply(ctx context.Context, w IssueWriter, before upstreamIssue) (IssueMilestoneResult, error) {
	if before.ID != c.IssueID {
		return IssueMilestoneResult{Status: "conflict", Reason: "stale_snapshot"}, nil
	}
	view, err := w.reader.issueMilestones(ctx, w.repo, before)
	if err != nil {
		return IssueMilestoneResult{}, err
	}
	var target *string
	if c.MilestoneID != 0 {
		id := strconv.FormatInt(c.MilestoneID, 10)
		if !slices.ContainsFunc(view.Milestones, func(m IssueMilestone) bool { return m.ID == id }) {
			return IssueMilestoneResult{Status: "conflict", Reason: "milestone_unavailable", Current: &view}, nil
		}
		target = &id
	}
	if (target == nil && view.MilestoneID == nil) || (target != nil && view.MilestoneID != nil && *target == *view.MilestoneID) {
		return IssueMilestoneResult{Status: "unchanged", Current: &view}, nil
	}
	if c.Revision != view.Revision {
		return IssueMilestoneResult{Status: "conflict", Reason: "stale_snapshot", Current: &view}, nil
	}
	// A native edit may have happened while the directory was being paged.
	latest, err := w.reader.readIssue(ctx, w.repo, before.Number)
	if err != nil {
		return IssueMilestoneResult{}, err
	}
	original, err := before.currentMilestone()
	if err != nil {
		return IssueMilestoneResult{}, err
	}
	now, err := latest.currentMilestone()
	if err != nil {
		return IssueMilestoneResult{}, err
	}
	if latest.ID != before.ID || original != now {
		return IssueMilestoneResult{Status: "conflict", Reason: "stale_snapshot"}, nil
	}
	if err := w.checkWriteTarget(ctx, true); err != nil {
		return IssueMilestoneResult{}, err
	}
	payload, _ := json.Marshal(struct {
		Milestone int64 `json:"milestone"`
	}{c.MilestoneID})
	status, reason := w.sendIssueChange(ctx, http.MethodPatch, "/"+strconv.FormatInt(before.Number, 10), payload, http.StatusCreated)
	result := IssueMilestoneResult{UpstreamStatus: status, Reason: reason}
	result.Current = readBackIssue(ctx, w, before, w.reader.issueMilestones)
	view.MilestoneID = target
	result.reconcileTarget(http.StatusCreated, result.Current != nil && result.Current.Revision == view.revision())
	return result, nil
}
