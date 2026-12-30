package identity

import (
	"context"
	"encoding/json"
	"net/http"
)

// IssueStateChange targets an explicit state, never a toggle of the latest value.
type IssueStateChange struct {
	IssueID       int64
	ExpectedState string
	TargetState   string
}

func (w IssueWriter) ChangeState(ctx context.Context, number int64, change IssueStateChange) (IssueEditResult, error) {
	closeIssue := change.ExpectedState == "open" && change.TargetState == "closed"
	reopen := change.ExpectedState == "closed" && change.TargetState == "open"
	if number <= 0 || change.IssueID <= 0 || (!closeIssue && !reopen) {
		return IssueEditResult{}, ErrRepositoryInput
	}
	return withLockedIssue(ctx, w, number, change.apply)
}

func (change IssueStateChange) prepare(before upstreamIssue) ([]byte, error) {
	if before.ID != change.IssueID {
		return nil, errResourceChanged
	}
	if before.State == change.TargetState {
		return nil, nil
	}
	if before.State != change.ExpectedState {
		return nil, errResourceChanged
	}

	// Gitea's content_version protects the body only. Never include body fields here.
	return json.Marshal(struct {
		State string `json:"state"`
	}{change.TargetState})
}

func (change IssueStateChange) apply(ctx context.Context, w IssueWriter, before upstreamIssue) (IssueEditResult, error) {
	payload, err := change.prepare(before)
	if err == errResourceChanged {
		return IssueEditResult{Status: "conflict", Reason: "stale_snapshot"}, nil
	}
	if err != nil {
		return IssueEditResult{}, err
	}
	if payload == nil {
		current, err := w.reader.issueDetail(ctx, w.repo, before)
		if err != nil {
			return IssueEditResult{}, err
		}
		return IssueEditResult{Status: "unchanged", Current: &current}, nil
	}
	result, err := w.patchAndRead(ctx, before, payload)
	if err != nil {
		return IssueEditResult{}, err
	}
	change.reconcile(&result)
	return result, nil
}

func (change IssueStateChange) reconcile(result *IssueEditResult) {
	result.reconcileTarget(http.StatusCreated, result.Current != nil && result.Current.State == change.TargetState)
}
