package projects

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/laugh0608/RadishForge/internal/identity"
)

func TestIssueChangeHTTPResults(t *testing.T) {
	for _, tc := range []struct {
		status   string
		upstream int
		want     int
	}{
		{"saved", 201, 200}, {"observed", 0, 200}, {"unchanged", 0, 200},
		{"unconfirmed", 201, 202}, {"conflict", 0, 409}, {"rejected", 401, 403}, {"rejected", 423, 423},
	} {
		recorder := httptest.NewRecorder()
		writeIssueEditResult(recorder, identity.IssueEditResult{Status: tc.status, UpstreamStatus: tc.upstream}, nil)
		var result identity.IssueEditResult
		if recorder.Code != tc.want || json.Unmarshal(recorder.Body.Bytes(), &result) != nil ||
			result.Status != tc.status || result.UpstreamStatus != tc.upstream {
			t.Fatalf("unexpected response for %+v: %d %s", tc, recorder.Code, recorder.Body)
		}
	}
	recorder := httptest.NewRecorder()
	writeIssueEditResult(recorder, identity.IssueEditResult{}, identity.ErrIssueUnavailable)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("a missing Issue or PR must return 404, got %d", recorder.Code)
	}
}
