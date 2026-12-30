package identity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strconv"
)

var (
	ErrIssuePresetPermission = errors.New("Issue classification permission not verified")
	ErrIssuePresetCandidate  = errors.New("Issue classification no longer available in this repository")
)

func normalizePresetIDs(ids []int64) bool {
	if ids == nil {
		return true
	}
	return len(ids) > 0 && len(ids) <= 50 && sortUniqueIDs(ids)
}

func sortUniqueIDs(ids []int64) bool {
	slices.Sort(ids)
	for i, id := range ids {
		if id <= 0 || (i > 0 && id == ids[i-1]) {
			return false
		}
	}
	return true
}

func (d IssueDraft) hasPresets() bool {
	return len(d.LabelIDs) > 0 || len(d.AssigneeIDs) > 0 || d.MilestoneID != 0
}

// Only verified personal repository roles have been exercised with Gitea 28.2.
// Neither code push access nor membership in the assignee directory suffices.
func (w IssueWriter) checkPresetPermission(ctx context.Context, actor string) error {
	if w.repo.Owner.Type != "User" || !validRepositoryName(actor) {
		return ErrIssuePresetPermission
	}
	var role struct {
		Permission string           `json:"permission"`
		User       upstreamAssignee `json:"user"`
	}
	if err := w.reader.get(ctx, "/api/v1/repos/"+w.repo.FullName+"/collaborators/"+actor+"/permission", &role); err != nil {
		return err
	}
	if role.User.Login != actor || strconv.FormatInt(role.User.ID, 10) != w.reader.session.ActorID() {
		return ErrIssuePresetPermission
	}
	switch role.Permission {
	case "write", "admin", "owner":
		return nil
	default:
		return ErrIssuePresetPermission
	}
}

// Gitea can store multiple exclusive siblings in a single create request.
// Use the same group metadata as single-label edits, never the selection order.
func conflictingLabels(labels map[int64]labelInfo) bool {
	seen := make(map[string]bool)
	for _, label := range labels {
		if label.group == "" {
			continue
		}
		if seen[label.group] {
			return true
		}
		seen[label.group] = true
	}
	return false
}

func (w IssueWriter) presetLabels(ctx context.Context, ids []int64) (map[int64]labelInfo, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	catalog, err := w.reader.labelCatalog(ctx, w.repo)
	if err != nil {
		return nil, err
	}
	selected := make(map[int64]labelInfo, len(ids))
	for _, id := range ids {
		label, ok := catalog[id]
		if !ok {
			return nil, ErrIssuePresetCandidate
		}
		selected[id] = label
	}
	if conflictingLabels(selected) {
		return nil, ErrIssuePresetCandidate
	}
	return selected, nil
}

func (w IssueWriter) creationPayload(ctx context.Context, draft IssueDraft) ([]byte, error) {
	if !draft.hasPresets() {
		return draft.encode(), nil
	}
	selected, err := w.presetLabels(ctx, draft.LabelIDs)
	if err != nil {
		return nil, err
	}
	if draft.MilestoneID != 0 {
		catalog, err := w.reader.milestoneCatalog(ctx, w.repo)
		if err != nil {
			return nil, err
		}
		if _, ok := catalog[draft.MilestoneID]; !ok {
			return nil, ErrIssuePresetCandidate
		}
	}
	users, err := w.reader.assigneeChoices(ctx, w.repo)
	if err != nil {
		return nil, err
	}
	logins := make(map[string]string, len(users))
	for _, user := range users {
		logins[user.ID] = user.Name
	}
	var assignees []string
	for _, id := range draft.AssigneeIDs {
		login := logins[strconv.FormatInt(id, 10)]
		if login == "" {
			return nil, ErrIssuePresetCandidate
		}
		assignees = append(assignees, login)
	}
	if err := w.checkPresetPermission(ctx, logins[w.reader.session.ActorID()]); err != nil {
		return nil, err
	}
	// Other directory and permission reads may span a rename or a group change.
	// Compare only the chosen IDs, then let Create verify the write target.
	if len(selected) > 1 {
		current, err := w.presetLabels(ctx, draft.LabelIDs)
		if err != nil {
			return nil, err
		}
		if !maps.Equal(selected, current) {
			return nil, ErrIssuePresetCandidate
		}
	}
	return json.Marshal(struct {
		Title     string   `json:"title"`
		Body      string   `json:"body"`
		Labels    []int64  `json:"labels,omitempty"`
		Assignees []string `json:"assignees,omitempty"`
		Milestone int64    `json:"milestone,omitempty"`
	}{draft.Title, draft.Body, draft.LabelIDs, assignees, draft.MilestoneID})
}

// Retain only what a later read by number needs, plus the outcome observed at
// confirmation. The request digest still binds all input fields to the UUID.
type IssuePresetChecks struct {
	Content   string             `json:"content"`
	Labels    string             `json:"labels,omitempty"`
	Assignees string             `json:"assignees,omitempty"`
	Milestone string             `json:"milestone,omitempty"`
	Result    *IssuePresetResult `json:"result,omitempty"`
	Rejection string             `json:"rejection,omitempty"`
}

type IssuePresetResult struct {
	Labels    string `json:"labels,omitempty"`
	Assignees string `json:"assignees,omitempty"`
	Milestone string `json:"milestone,omitempty"`
}

func presetDigest(ids []int64) string {
	if len(ids) == 0 {
		return ""
	}
	data, _ := json.Marshal(ids)
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func (d IssueDraft) PresetChecks() *IssuePresetChecks {
	if !d.hasPresets() {
		return nil
	}
	content := IssueDraft{Title: d.Title, Body: d.Body}.Digest()
	checks := &IssuePresetChecks{Content: hex.EncodeToString(content[:]), Labels: presetDigest(d.LabelIDs), Assignees: presetDigest(d.AssigneeIDs)}
	if d.MilestoneID != 0 {
		checks.Milestone = presetDigest([]int64{d.MilestoneID})
	}
	return checks
}

func comparePreset(raw json.RawMessage, expected string) (status string, count int) {
	if expected == "" {
		return "", 0
	}
	var items []struct {
		ID int64 `json:"id"`
	}
	if json.Unmarshal(raw, &items) != nil {
		return "unconfirmed", 0
	}
	ids := make([]int64, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	if !sortUniqueIDs(ids) {
		return "unconfirmed", 0
	}
	if presetDigest(ids) != expected {
		return "different", len(ids)
	}
	return "applied", len(ids)
}

func (c *IssuePresetChecks) observe(item upstreamIssue) {
	result := new(IssuePresetResult)
	result.Assignees, _ = comparePreset(item.Assignees, c.Assignees)
	var count int
	result.Labels, count = comparePreset(item.Labels, c.Labels)
	if result.Labels == "applied" && count > 1 {
		// Group membership can still change between preflight and confirmation.
		labels, err := item.selectedLabels()
		if err != nil || conflictingLabels(labels) {
			result.Labels = "unconfirmed"
		}
	}
	if c.Milestone != "" {
		current, err := item.currentMilestone()
		switch {
		case err != nil:
			result.Milestone = "unconfirmed"
		case presetDigest([]int64{current.ID}) == c.Milestone:
			result.Milestone = "applied"
		default:
			result.Milestone = "different"
		}
	}
	c.Result = result
}
