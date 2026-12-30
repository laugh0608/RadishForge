package identity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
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

func (w IssueWriter) creationPayload(ctx context.Context, draft IssueDraft) ([]byte, error) {
	if !draft.hasPresets() {
		return draft.encode(), nil
	}
	if len(draft.LabelIDs) > 0 {
		catalog, err := w.reader.labelCatalog(ctx, w.repo)
		if err != nil {
			return nil, err
		}
		for _, id := range draft.LabelIDs {
			if _, ok := catalog[id]; !ok {
				return nil, ErrIssuePresetCandidate
			}
		}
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

func comparePreset(raw json.RawMessage, expected string) string {
	if expected == "" {
		return ""
	}
	var items []struct {
		ID int64 `json:"id"`
	}
	if json.Unmarshal(raw, &items) != nil {
		return "unconfirmed"
	}
	ids := make([]int64, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	if !sortUniqueIDs(ids) {
		return "unconfirmed"
	}
	if presetDigest(ids) != expected {
		return "different"
	}
	return "applied"
}

func (c *IssuePresetChecks) observe(item upstreamIssue) {
	result := &IssuePresetResult{Labels: comparePreset(item.Labels, c.Labels), Assignees: comparePreset(item.Assignees, c.Assignees)}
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
