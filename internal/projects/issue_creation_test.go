package projects

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/laugh0608/RadishForge/internal/identity"
)

func TestPresetIDs(t *testing.T) {
	if ids, ok := presetIDs(nil); !ok || ids != nil {
		t.Fatal("plain draft must omit preset IDs")
	}
	if ids, ok := presetIDs(json.RawMessage(`["9007199254740993"]`)); !ok || len(ids) != 1 || ids[0] != 9007199254740993 {
		t.Fatal("stable ID truncated")
	}
	for _, raw := range []string{`null`, `[]`, `[1]`, `[1.5]`, `[true]`, `[null]`, `["0"]`, `["01"]`, `["-1"]`, `["9223372036854775808"]`, `["sam"]`} {
		if _, ok := presetIDs(json.RawMessage(raw)); ok {
			t.Errorf("accepted %s", raw)
		}
	}
}

func TestPresetReceiptVisibility(t *testing.T) {
	request := issueWriteRequest{id: "request", actor: "3", phase: "created", result: 5, presets: &identity.IssuePresetChecks{
		Content: "private-digest", Labels: "private-digest", Result: &identity.IssuePresetResult{Labels: "different"},
	}}
	for _, scope := range []issueWriteScope{{actorID: "3"}, {actorID: "4"}, {actorID: "3", targetIssue: 5}} {
		recorder := httptest.NewRecorder()
		writeIssueReceipt(recorder, scope, request, false, false)
		data := recorder.Body.String()
		if strings.Contains(data, "private-digest") || strings.Contains(data, "different") != (scope.actorID == "3" && scope.targetIssue == 0) {
			t.Fatalf("unexpected receipt: %s", data)
		}
	}
}
