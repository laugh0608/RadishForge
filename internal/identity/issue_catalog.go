package identity

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

func readIssueCatalog[T any](ctx context.Context, r repositoryReader, repo upstreamRepository, resource string, query url.Values, add func(T) error) error {
	// Continue to an empty page even if the server clamps the requested limit.
	const limit, maxPages = 50, 20
	for page := 1; ; page++ {
		if err := r.checkCurrent(ctx); err != nil {
			return err
		}
		query.Set("limit", strconv.Itoa(limit))
		query.Set("page", strconv.Itoa(page))
		path := "/api/v1/repos/" + repo.FullName + "/" + resource + "?" + query.Encode()
		var rows []T
		err := r.get(ctx, path, &rows)
		if errors.Is(err, giteaHTTPDenial(http.StatusForbidden)) || errors.Is(err, giteaHTTPDenial(http.StatusNotFound)) {
			return ErrRepositoryUnavailable
		}
		if err != nil {
			return err
		}
		if rows == nil || len(rows) > limit || (page > maxPages && len(rows) > 0) {
			return errProviderUnavailable
		}
		if len(rows) == 0 {
			break
		}
		for _, row := range rows {
			if err := add(row); err != nil {
				return err
			}
		}
	}
	return nil
}
