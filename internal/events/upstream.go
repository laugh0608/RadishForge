package events

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type upstream struct {
	source source
	client *http.Client
	token  string
}

func (u upstream) read(ctx context.Context) observation {
	name, failure := u.repository(ctx)
	if failure != "" {
		return observation{failure: failure}
	}
	var branch struct {
		Name   string `json:"name"`
		Commit struct {
			ID string `json:"id"`
		} `json:"commit"`
	}
	if failure := u.get(ctx, "/api/v1/repos/"+name+"/branches/"+u.source.branch, &branch); failure != "" {
		return observation{failure: failure}
	}
	if branch.Name != u.source.branch || !commitPattern.MatchString(branch.Commit.ID) || strings.Trim(branch.Commit.ID, "0") == "" {
		return observation{failure: "upstream_invalid_branch"}
	}

	// Branch APIs use repository names. Confirm the stable ID still resolves to the same name.
	current, failure := u.repository(ctx)
	if failure != "" {
		return observation{failure: failure}
	}
	if current != name {
		return observation{failure: "repository_location_changed"}
	}
	return observation{sha: branch.Commit.ID}
}

func (u upstream) repository(ctx context.Context) (string, string) {
	var repo struct {
		ID       int64  `json:"id"`
		FullName string `json:"full_name"`
	}
	if failure := u.get(ctx, "/api/v1/repositories/"+strconv.FormatInt(u.source.repoID, 10), &repo); failure != "" {
		return "", failure
	}
	owner, name, found := strings.Cut(repo.FullName, "/")
	if repo.ID != u.source.repoID || !found || !validRepositorySegment(owner) || !validRepositorySegment(name) {
		return "", "upstream_invalid_repository"
	}
	return repo.FullName, ""
}

func validRepositorySegment(part string) bool {
	return part != "." && part != ".." && repositorySegment.MatchString(part)
}

func (u upstream) get(ctx context.Context, path string, out any) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.source.origin+path, nil)
	if err != nil {
		return "upstream_invalid_url"
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "token "+u.token)
	res, err := u.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "upstream_timeout"
		}
		return "upstream_unreachable"
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "upstream_http_" + strconv.Itoa(res.StatusCode)
	}
	body := &io.LimitedReader{R: res.Body, N: 512<<10 + 1}
	decoder := json.NewDecoder(body)
	if decoder.Decode(out) != nil || decoder.Decode(new(any)) != io.EOF || body.N == 0 {
		return "upstream_invalid_response"
	}
	return ""
}
