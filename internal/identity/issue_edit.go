package identity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

// IssueEdit compares a workbench snapshot before sending only the requested fields to Gitea.
type IssueEdit struct {
	Revision string  `json:"revision"`
	Title    *string `json:"title"`
	Body     *string `json:"body"`
}

type IssueEditResult struct {
	Status         string       `json:"status"`
	Reason         string       `json:"reason,omitempty"`
	UpstreamStatus int          `json:"upstream_status,omitempty"`
	Current        *IssueDetail `json:"current,omitempty"`
}

func (i upstreamIssue) editRevision() string {
	if i.ID <= 0 || i.ContentVersion == nil || *i.ContentVersion < 0 || i.Body == nil {
		return ""
	}
	data, _ := json.Marshal([]any{i.Repository.ID, i.ID, i.Number, *i.ContentVersion, i.Title, *i.Body})
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func (edit *IssueEdit) normalize() bool {
	revision, err := hex.DecodeString(edit.Revision)
	if err != nil || len(revision) != sha256.Size || hex.EncodeToString(revision) != edit.Revision ||
		(edit.Title == nil && edit.Body == nil) {
		return false
	}
	if edit.Title != nil {
		title, valid := normalizeIssueTitle(*edit.Title)
		if !valid {
			return false
		}
		edit.Title = &title
	}
	if edit.Body != nil {
		body, valid := normalizeIssueBody(*edit.Body)
		if !valid {
			return false
		}
		edit.Body = &body
	}
	return true
}

type issuePatch struct {
	Title          *string `json:"title,omitempty"`
	Body           *string `json:"body,omitempty"`
	ContentVersion *int64  `json:"content_version,omitempty"`
}

type issueEditLock struct {
	tx       pgx.Tx
	rejected error
}

func (edit IssueEdit) patch(current upstreamIssue) issuePatch {
	var result issuePatch
	if edit.Title != nil && *edit.Title != current.Title {
		result.Title = edit.Title
	}
	if edit.Body != nil && *edit.Body != *current.Body {
		result.Body = edit.Body
		result.ContentVersion = current.ContentVersion
	}
	return result
}

func (w IssueWriter) Edit(ctx context.Context, number int64, edit IssueEdit) (IssueEditResult, error) {
	if number <= 0 || !edit.normalize() {
		return IssueEditResult{}, ErrRepositoryInput
	}
	return w.withLockedIssue(ctx, number, edit.apply)
}

// Serialize workbench edits and state transitions through the final readback.
func (w IssueWriter) withLockedIssue(ctx context.Context, number int64,
	apply func(context.Context, IssueWriter, upstreamIssue) (IssueEditResult, error),
) (IssueEditResult, error) {
	tx, err := w.reader.session.grants.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return IssueEditResult{}, err
	}
	w.reader.edit = &issueEditLock{tx: tx}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
		if cause := w.reader.edit.rejected; cause != nil {
			reader := w.reader
			reader.edit = nil
			_ = reader.invalidateGrant(cleanup, cause)
		}
	}()
	var acquired bool
	err = tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(hashtextextended(
jsonb_build_array('radishforge:issue-edit', $1::text, $2::bigint, $3::bigint)::text, 0))`,
		w.reader.session.InstanceID(), w.repo.ID, number).Scan(&acquired)
	if err != nil {
		return IssueEditResult{}, err
	}
	if !acquired {
		return IssueEditResult{Status: "conflict", Reason: "edit_in_progress"}, nil
	}
	before, err := w.reader.readIssue(ctx, w.repo, number)
	if err != nil {
		return IssueEditResult{}, err
	}
	return apply(ctx, w, before)
}

func (edit IssueEdit) apply(ctx context.Context, w IssueWriter, before upstreamIssue) (IssueEditResult, error) {
	if revision := before.editRevision(); revision == "" {
		return IssueEditResult{}, errProviderUnavailable
	} else if revision != edit.Revision {
		current, err := w.reader.issueDetail(ctx, w.repo, before)
		if err != nil {
			return IssueEditResult{}, err
		}
		return IssueEditResult{Status: "conflict", Reason: "stale_snapshot", Current: &current}, nil
	}

	patch := edit.patch(before)
	if patch.Title == nil && patch.Body == nil {
		current, err := w.reader.issueDetail(ctx, w.repo, before)
		return IssueEditResult{Status: "saved", Current: &current}, err
	}
	payload, _ := json.Marshal(patch)
	result, err := w.patchAndRead(ctx, before, payload)
	if err != nil {
		return IssueEditResult{}, err
	}
	if result.Current != nil && result.Current.EditRevision == "" {
		result.Current = nil
	}
	result.Status = patch.outcome(result.UpstreamStatus, result.Current)
	if result.Reason == "" && result.Status != "saved" {
		result.Reason = "readback_unconfirmed"
	}
	return result, nil
}

func (w IssueWriter) patchAndRead(ctx context.Context, before upstreamIssue, payload []byte) (IssueEditResult, error) {
	if err := w.checkWriteTarget(ctx); err != nil {
		return IssueEditResult{}, err
	}
	status, reason := w.patchIssue(ctx, before.Number, payload)

	// Always reconcile by reading the same Issue. No alternate mutation follows a failed PATCH.
	observed, readErr := w.reader.readIssue(ctx, w.repo, before.Number)
	result := IssueEditResult{UpstreamStatus: status, Reason: reason}
	if readErr == nil && observed.ID == before.ID {
		current, err := w.reader.issueDetail(ctx, w.repo, observed)
		if err == nil {
			result.Current = &current
		}
	}
	return result, nil
}

func (w IssueWriter) patchIssue(ctx context.Context, number int64, data []byte) (int, string) {
	response, err := w.sendIssueWrite(ctx, http.MethodPatch, "/"+strconv.FormatInt(number, 10), data)
	if err != nil {
		var upstream upstreamServerStatus
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			return 0, "timeout"
		case errors.As(err, &upstream):
			return int(upstream), "upstream_error"
		default:
			return 0, "transport_error"
		}
	}
	defer response.Body.Close()
	status := response.StatusCode
	switch status {
	case http.StatusCreated:
		// A short or stalled response body can still leave a completed mutation.
		if _, err := io.Copy(io.Discard, response.Body); err != nil {
			return status, "response_error"
		}
		return status, ""
	case http.StatusUnauthorized:
		_ = w.reader.invalidateGrant(ctx, giteaHTTPDenial(status))
		return status, "denied"
	case http.StatusForbidden, http.StatusNotFound:
		return status, "denied"
	case http.StatusConflict:
		return status, "upstream_conflict"
	case http.StatusBadRequest, http.StatusPreconditionFailed, http.StatusUnprocessableEntity, http.StatusLocked:
		return status, "upstream_rejected"
	default:
		return status, "upstream_error"
	}
}

func issuePatchRejected(status int) bool {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusBadRequest,
		http.StatusPreconditionFailed, http.StatusUnprocessableEntity, http.StatusLocked:
		return true
	}
	return false
}

func (p issuePatch) outcome(status int, current *IssueDetail) string {
	if issuePatchRejected(status) {
		return "rejected"
	}
	if current != nil {
		titleMatches := p.Title == nil || *p.Title == current.Title
		bodyMatches := p.Body == nil || *p.Body == current.Body
		if titleMatches && bodyMatches {
			if status == http.StatusCreated {
				return "saved"
			}
			return "observed"
		}
		if p.Title != nil && p.Body != nil && titleMatches != bodyMatches {
			return "partial"
		}
	}
	if status == http.StatusConflict {
		return "conflict"
	}
	return "unconfirmed"
}
