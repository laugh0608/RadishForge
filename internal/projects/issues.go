package projects

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/laugh0608/RadishForge/internal/identity"
)

func (h handler) issueComponent(ctx context.Context, w http.ResponseWriter, r *http.Request) (*identity.RepositorySession, string, int64) {
	session := h.auth.OpenRepositorySession(ctx, w, r)
	if session == nil || !identity.AllowRepositoryWriteTime(w) {
		return nil, "", 0
	}
	projectID, projectErr := positiveID(r.PathValue("project_id"))
	componentID, componentErr := positiveID(r.PathValue("component_id"))
	if projectErr != nil || componentErr != nil {
		http.Error(w, "invalid project or component", http.StatusBadRequest)
		return nil, "", 0
	}
	instance, repoID, err := h.store.repository(ctx, sessionOwner(session), projectID, componentID)
	if err != nil {
		writeResult(w, nil, err, http.StatusOK)
		return nil, "", 0
	}
	return session, instance, repoID
}

func (h handler) issueFilters(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	session, instance, repoID := h.issueComponent(ctx, w, r)
	if session == nil {
		return
	}
	if r.URL.RawQuery != "" {
		http.Error(w, "unexpected filter catalog query", http.StatusBadRequest)
		return
	}
	options, err := session.ReadIssueFilters(ctx, instance, repoID)
	if err != nil {
		writeIssueAccessError(w, err)
		return
	}
	writeResult(w, options, nil, http.StatusOK)
}

func (h handler) issues(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	session, instance, repoID := h.issueComponent(ctx, w, r)
	if session == nil {
		return
	}
	query, ok := parseIssueQuery(r)
	if !ok {
		http.Error(w, "invalid Issue query", http.StatusBadRequest)
		return
	}
	var result any
	var err error
	if query.number != 0 {
		result, err = session.ReadIssue(ctx, instance, repoID, query.number)
	} else {
		result, err = session.ReadIssues(ctx, instance, repoID, query.state, query.page, query.filters)
	}
	if err != nil {
		writeIssueAccessError(w, err)
		return
	}
	writeResult(w, result, nil, http.StatusOK)
}

type issueQuery struct {
	filters identity.IssueFilters
	number  int64
	state   string
	page    int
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
		case "q":
			query.filters.Keyword = value[0]
			if query.filters.Keyword == "" {
				return issueQuery{}, false
			}
		case "label_id":
			query.filters.LabelID, err = positiveID(value[0])
		case "assignee_id":
			query.filters.AssigneeID, err = positiveID(value[0])
		case "milestone_id":
			query.filters.MilestoneID, err = positiveID(value[0])
		case "page":
			page, err := positiveID(value[0])
			if err != nil || page > identity.MaxIssuePage {
				return issueQuery{}, false
			}
			query.page = int(page)
		default:
			return issueQuery{}, false
		}
		if err != nil {
			return issueQuery{}, false
		}
	}
	return query, true
}

// All Issue subresources require a single component Issue and a current read grant.
func issueSubresource[T any](h handler, read func(*identity.RepositorySession, context.Context, string, int64, int64) (T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
		defer cancel()
		session, instance, repoID := h.issueComponent(ctx, w, r)
		if session == nil {
			return
		}
		number, nErr := positiveID(r.PathValue("number"))
		if nErr != nil || r.URL.RawQuery != "" {
			http.Error(w, "invalid Issue request", http.StatusBadRequest)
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
	if errors.Is(err, identity.ErrIssueFilter) {
		http.Error(w, "Issue filter unavailable or not honored", http.StatusUnprocessableEntity)
		return
	}
	if errors.Is(err, identity.ErrIssueUnavailable) {
		http.Error(w, "the requested Issue is unavailable", http.StatusNotFound)
		return
	}
	identity.WriteRepositoryError(w, err)
}
