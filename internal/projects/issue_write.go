package projects

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/laugh0608/RadishForge/internal/identity"
)

type confirmIssueWrite func(context.Context, int64, [sha256.Size]byte, *identity.IssuePresetChecks) error

func (h handler) submitIssueWrite(ctx context.Context, w http.ResponseWriter, scope issueWriteScope, id string,
	digest [sha256.Size]byte, presets *identity.IssuePresetChecks, send func(context.Context) (int64, error), confirm confirmIssueWrite) {
	request, claimed, err := h.store.claimIssueWrite(ctx, scope, id, digest, presets)
	if err != nil {
		writeIssueReceiptError(w, err)
		return
	}
	if !claimed {
		writeIssueReceipt(w, scope, request, false, false)
		return
	}

	result, sendErr := send(ctx)
	request.result = result
	switch {
	case errors.Is(sendErr, identity.ErrIssueWriteUnknown):
		request.phase = "unknown"
	case sendErr != nil:
		request.phase = "rejected"
		if presets != nil {
			switch {
			case errors.Is(sendErr, identity.ErrIssuePresetPermission):
				presets.Rejection = "permission"
			case errors.Is(sendErr, identity.ErrIssuePresetCandidate):
				presets.Rejection = "candidate"
			case !errors.Is(sendErr, identity.ErrIssueWriteRejected):
				presets.Rejection = "unavailable"
			}
		}
	}
	if err := h.persistIssueWrite(ctx, scope, request); err != nil {
		writeIssueReceiptError(w, err)
		return
	}
	if result > 0 {
		// Record the identifier before readback, so a later status request can observe the same object.
		request.phase = "unknown"
		if confirm(ctx, result, request.payload, request.presets) == nil {
			request.phase = "created"
		}
		if err := h.persistIssueWrite(ctx, scope, request); err != nil {
			writeIssueReceiptError(w, err)
			return
		}
	}
	writeIssueReceipt(w, scope, request, true, request.phase == "created")
}

func (h handler) persistIssueWrite(ctx context.Context, scope issueWriteScope, request issueWriteRequest) error {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	return h.store.saveIssueWrite(cleanup, scope, request)
}

func (h handler) issueWriteState(ctx context.Context, w http.ResponseWriter, r *http.Request, scope issueWriteScope, confirm confirmIssueWrite) {
	id := r.PathValue("request_id")
	acknowledge := r.Method == http.MethodPost
	if acknowledge {
		var input struct {
			RequestID string `json:"request_id"`
		}
		if !readJSON(w, r, &input, 1024) || input.RequestID == "" {
			http.Error(w, "invalid write request ID", http.StatusBadRequest)
			return
		}
		id = input.RequestID
	}
	if id != "" && !issueRequestID.MatchString(id) {
		http.Error(w, "invalid write request ID", http.StatusBadRequest)
		return
	}
	request, err := h.store.issueWrite(ctx, scope, id)
	if id == "" && errors.Is(err, pgx.ErrNoRows) {
		writeIssueReceipt(w, scope, issueWriteRequest{phase: "idle"}, false, false)
		return
	}
	if err != nil {
		writeIssueReceiptError(w, err)
		return
	}

	var includeResult bool
	if request.phase == "unknown" {
		if request.result > 0 && request.actor == scope.actorID && confirm(ctx, request.result, request.payload, request.presets) == nil {
			request.phase = "created"
			includeResult = true
		} else if acknowledge {
			request.phase = "acknowledged"
		}
		if request.phase != "unknown" {
			if err := h.store.resolveIssueWrite(ctx, scope, request); err != nil {
				writeIssueReceiptError(w, err)
				return
			}
		}
	}
	writeIssueReceipt(w, scope, request, includeResult, false)
}

func writeIssueReceipt(w http.ResponseWriter, scope issueWriteScope, request issueWriteRequest, includeResult, created bool) {
	result := struct {
		RequestID   string                      `json:"request_id,omitempty"`
		Status      string                      `json:"status"`
		IssueNumber string                      `json:"issue_number,omitempty"`
		CommentID   string                      `json:"comment_id,omitempty"`
		Presets     *identity.IssuePresetResult `json:"presets,omitempty"`
		PresetError string                      `json:"preset_error,omitempty"`
	}{RequestID: request.id, Status: request.phase}
	if scope.targetIssue == 0 && request.actor == scope.actorID && request.presets != nil {
		if request.phase == "created" {
			result.Presets = request.presets.Result
		}
		if request.phase == "rejected" {
			result.PresetError = request.presets.Rejection
		}
	}
	if includeResult && request.result > 0 && request.phase == "created" {
		if scope.targetIssue == 0 {
			result.IssueNumber = strconv.FormatInt(request.result, 10)
		} else {
			result.CommentID = strconv.FormatInt(request.result, 10)
		}
	}
	status := http.StatusOK
	switch {
	case created:
		status = http.StatusCreated
	case request.phase == "sending" || request.phase == "unknown":
		status = http.StatusAccepted
	}
	writeResult(w, result, nil, status)
}

func writeIssueReceiptError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errIssueRequestConflict):
		http.Error(w, "another write is pending or the request ID is in use", http.StatusConflict)
	case errors.Is(err, pgx.ErrNoRows):
		http.Error(w, "write request not found", http.StatusNotFound)
	default:
		http.Error(w, "write request state could not be verified", http.StatusServiceUnavailable)
	}
}
