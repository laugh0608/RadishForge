package projects

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/laugh0608/RadishForge/internal/identity"
)

func (h handler) issues(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	session := h.auth.OpenRepositorySession(ctx, w, r)
	if session == nil || !identity.AllowRepositoryWriteTime(w) {
		return
	}
	projectID, projectErr := positiveID(r.PathValue("project_id"))
	componentID, componentErr := positiveID(r.PathValue("component_id"))
	query, ok := parseIssueQuery(r)
	if projectErr != nil || componentErr != nil || !ok {
		http.Error(w, "invalid project, component or Issue query", http.StatusBadRequest)
		return
	}
	instance, repoID, err := h.store.repository(ctx, sessionOwner(session), projectID, componentID)
	if err != nil {
		writeResult(w, nil, err, http.StatusOK)
		return
	}
	var result any
	if query.number != 0 {
		result, err = session.ReadIssue(ctx, instance, repoID, query.number)
	} else {
		result, err = session.ReadIssues(ctx, instance, repoID, query.state, query.page)
	}
	if err != nil {
		writeIssueAccessError(w, err)
		return
	}
	writeResult(w, result, nil, http.StatusOK)
}

type issueQuery struct {
	number int64
	state  string
	page   int
}

func parseIssueQuery(r *http.Request) (issueQuery, bool) {
	if number := r.PathValue("number"); number != "" {
		id, err := positiveID(number)
		return issueQuery{number: id}, err == nil && r.URL.RawQuery == ""
	}
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return issueQuery{}, false
	}
	query := issueQuery{state: "open", page: 1}
	for field, value := range values {
		if len(value) != 1 {
			return issueQuery{}, false
		}
		switch field {
		case "state":
			if value[0] != "open" && value[0] != "closed" {
				return issueQuery{}, false
			}
			query.state = value[0]
		case "page":
			page, err := positiveID(value[0])
			if err != nil || page > identity.MaxIssuePage {
				return issueQuery{}, false
			}
			query.page = int(page)
		default:
			return issueQuery{}, false
		}
	}
	return query, true
}

// Discussion and labels both require a single component Issue and a current read grant.
func issueSubresource[T any](h handler, read func(*identity.RepositorySession, context.Context, string, int64, int64) (T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
		defer cancel()
		session := h.auth.OpenRepositorySession(ctx, w, r)
		if session == nil || !identity.AllowRepositoryWriteTime(w) {
			return
		}
		projectID, pErr := positiveID(r.PathValue("project_id"))
		componentID, cErr := positiveID(r.PathValue("component_id"))
		number, nErr := positiveID(r.PathValue("number"))
		if pErr != nil || cErr != nil || nErr != nil || r.URL.RawQuery != "" {
			http.Error(w, "invalid Issue request", http.StatusBadRequest)
			return
		}
		instance, repoID, err := h.store.repository(ctx, sessionOwner(session), projectID, componentID)
		if err != nil {
			writeResult(w, nil, err, http.StatusOK)
			return
		}
		result, err := read(session, ctx, instance, repoID, number)
		if err != nil {
			writeIssueAccessError(w, err)
			return
		}
		writeResult(w, result, nil, http.StatusOK)
	}
}

func writeIssueAccessError(w http.ResponseWriter, err error) {
	if errors.Is(err, identity.ErrIssueUnavailable) {
		http.Error(w, "the requested Issue is unavailable", http.StatusNotFound)
		return
	}
	identity.WriteRepositoryError(w, err)
}
