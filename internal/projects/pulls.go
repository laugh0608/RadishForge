package projects

import (
	"context"
	"net/http"
	"net/url"

	"github.com/laugh0608/RadishForge/internal/identity"
)

func (h handler) pulls(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), identity.RepositoryReadTimeout)
	defer cancel()
	session, instance, repoID := h.readComponent(ctx, w, r)
	if session == nil {
		return
	}
	page, ok := pullPage(r.URL.RawQuery)
	if !ok {
		http.Error(w, "invalid pull request query", http.StatusBadRequest)
		return
	}
	result, err := session.ReadPulls(ctx, instance, repoID, page)
	if err != nil {
		identity.WriteRepositoryError(w, err)
		return
	}
	writeResult(w, result, nil, http.StatusOK)
}

func pullPage(raw string) (int, bool) {
	if raw == "" {
		return 1, true
	}
	query, err := url.ParseQuery(raw)
	if err != nil || len(query) != 1 || len(query["page"]) != 1 {
		return 0, false
	}
	page, err := positiveID(query.Get("page"))
	if err != nil || page > identity.MaxPullPage {
		return 0, false
	}
	return int(page), true
}
