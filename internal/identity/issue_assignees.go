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
	"unicode"
)

type IssueAssignee struct {
	ID        string `json:"id"`
	Login     string `json:"login"`
	Assigned  bool   `json:"assigned"`
	Available bool   `json:"available"`
}

type IssueAssignees struct {
	IssueID      string          `json:"issue_id"`
	RepositoryID string          `json:"repository_id"`
	Revision     string          `json:"revision"`
	Assignees    []IssueAssignee `json:"assignees"`
}

type upstreamAssignee struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
}

func (s *RepositorySession) ReadIssueAssignees(ctx context.Context, instance string, repoID, number int64) (IssueAssignees, error) {
	return readIssueView(ctx, s, instance, repoID, number, repositoryReader.issueAssignees)
}

func (r repositoryReader) assigneeCatalog(ctx context.Context, repo upstreamRepository) ([]upstreamAssignee, error) {
	if err := r.checkCurrent(ctx); err != nil {
		return nil, err
	}
	// Gitea 28.2.0 exposes this repository directory as a single array.
	var users []upstreamAssignee
	err := r.get(ctx, "/api/v1/repos/"+repo.FullName+"/assignees", &users)
	if errors.Is(err, giteaHTTPDenial(http.StatusForbidden)) || errors.Is(err, giteaHTTPDenial(http.StatusNotFound)) {
		return nil, ErrRepositoryUnavailable
	}
	if err != nil {
		return nil, err
	}
	if users == nil {
		return nil, errProviderUnavailable
	}
	return users, nil
}

func (r repositoryReader) issueAssignees(ctx context.Context, repo upstreamRepository, issue upstreamIssue) (IssueAssignees, error) {
	users, err := r.assigneeCatalog(ctx, repo)
	if err != nil {
		return IssueAssignees{}, err
	}
	view, err := issue.assigneeView(users)
	if err != nil {
		return IssueAssignees{}, err
	}
	if _, err := r.confirmRepository(ctx, repo); err != nil {
		return IssueAssignees{}, err
	}
	return view, r.checkCurrent(ctx)
}

func (i upstreamIssue) assigneeView(users []upstreamAssignee) (IssueAssignees, error) {
	// An explicit null is an empty assignment on this version. A missing field is unknown.
	var assigned []upstreamAssignee
	if users == nil || json.Unmarshal(i.Assignees, &assigned) != nil {
		return IssueAssignees{}, errProviderUnavailable
	}
	items, err := assigneeOptions(users, assigned)
	if err != nil {
		return IssueAssignees{}, err
	}
	view := IssueAssignees{
		IssueID: strconv.FormatInt(i.ID, 10), RepositoryID: strconv.FormatInt(i.Repository.ID, 10),
		Assignees: items,
	}
	view.Revision = view.revision()
	return view, nil
}

func assigneeOptions(users, assigned []upstreamAssignee) ([]IssueAssignee, error) {
	members := make(map[int64]IssueAssignee, len(users))
	logins := make(map[string]int64, len(users))
	add := func(user upstreamAssignee, fromDirectory bool) error {
		if user.ID <= 0 || user.Login == "" || strings.TrimSpace(user.Login) != user.Login || len(user.Login) > 255 || strings.IndexFunc(user.Login, unicode.IsControl) >= 0 {
			return errProviderUnavailable
		}
		login := strings.ToLower(user.Login)
		if other := logins[login]; other != 0 && other != user.ID {
			return errResourceChanged
		}
		logins[login] = user.ID
		item, exists := members[user.ID]
		if exists {
			if fromDirectory || item.Assigned {
				return errProviderUnavailable
			}
			if item.Login != user.Login {
				return errResourceChanged
			}
		} else {
			item = IssueAssignee{ID: strconv.FormatInt(user.ID, 10), Login: user.Login, Available: fromDirectory}
		}
		item.Assigned = !fromDirectory
		members[user.ID] = item
		return nil
	}
	for _, user := range users {
		if err := add(user, true); err != nil {
			return nil, err
		}
	}
	for _, user := range assigned {
		if err := add(user, false); err != nil {
			return nil, err
		}
	}
	items := make([]IssueAssignee, 0, len(members))
	for _, user := range members {
		items = append(items, user)
	}
	slices.SortFunc(items, func(a, b IssueAssignee) int { return strings.Compare(a.Login, b.Login) })
	return items, nil
}

func (v IssueAssignees) revision() string {
	data, _ := json.Marshal([]any{v.RepositoryID, v.IssueID, v.Assignees})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

type IssueAssigneeChange struct {
	IssueID  int64
	UserID   int64
	Revision string
	Assigned bool
}

type IssueAssigneeResult = IssueChangeResult[IssueAssignees]

func (w IssueWriter) ChangeAssignee(ctx context.Context, number int64, change IssueAssigneeChange) (IssueAssigneeResult, error) {
	if number <= 0 || change.IssueID <= 0 || change.UserID <= 0 || !validIssueRevision(change.Revision) {
		return IssueAssigneeResult{}, ErrRepositoryInput
	}
	return withLockedIssue(ctx, w, number, change.apply)
}

func (c IssueAssigneeChange) apply(ctx context.Context, w IssueWriter, before upstreamIssue) (IssueAssigneeResult, error) {
	if before.ID != c.IssueID {
		return IssueAssigneeResult{Status: "conflict", Reason: "stale_snapshot"}, nil
	}
	view, err := w.reader.issueAssignees(ctx, w.repo, before)
	if err != nil {
		return IssueAssigneeResult{}, err
	}
	id := strconv.FormatInt(c.UserID, 10)
	index := slices.IndexFunc(view.Assignees, func(a IssueAssignee) bool { return a.ID == id && a.Available })
	if index < 0 {
		return IssueAssigneeResult{Status: "conflict", Reason: "assignee_unavailable", Current: &view}, nil
	}
	target := view.Assignees[index]
	if target.Assigned == c.Assigned {
		return IssueAssigneeResult{Status: "unchanged", Current: &view}, nil
	}
	if view.Revision != c.Revision {
		return IssueAssigneeResult{Status: "conflict", Reason: "stale_snapshot", Current: &view}, nil
	}
	if err := w.checkWriteTarget(ctx); err != nil {
		return IssueAssigneeResult{}, err
	}

	// Only a login from the verified repository directory can enter the mutation.
	// Replacing the whole set via PATCH would lose another writer's assignments.
	method, expected := http.MethodPost, http.StatusCreated
	if !c.Assigned {
		method, expected = http.MethodDelete, http.StatusOK
	}
	payload, _ := json.Marshal(struct {
		Assignees []string `json:"assignees"`
	}{[]string{target.Login}})
	path := "/" + strconv.FormatInt(before.Number, 10) + "/assignees"
	status, reason := w.sendIssueChange(ctx, method, path, payload, expected)
	result := IssueAssigneeResult{UpstreamStatus: status, Reason: reason}
	result.Current = readBackIssue(ctx, w, before, w.reader.issueAssignees)
	view.Assignees[index].Assigned = c.Assigned
	result.reconcileTarget(expected, result.Current != nil && result.Current.Revision == view.revision())
	return result, nil
}
