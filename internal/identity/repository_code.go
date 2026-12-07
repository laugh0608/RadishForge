package identity

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	RepositoryReadTimeout  = 40 * time.Second
	repositoryWriteTimeout = RepositoryReadTimeout + 5*time.Second
	codePageSize           = 25
	maxPreviewBytes        = 128 << 10
)

var commitIDPattern = regexp.MustCompile(`^(?:[[:xdigit:]]{40}|[[:xdigit:]]{64})$`)

type CodeQuery struct {
	View string
	Path string
	Ref  string
	Page int
}

type CodeResult struct {
	Repository Repository  `json:"repository"`
	Entries    []CodeEntry `json:"entries,omitempty"`
	File       *CodeFile   `json:"file,omitempty"`
	Revisions  []Revision  `json:"revisions,omitempty"`
	HasMore    bool        `json:"has_more"`
}

type CodeEntry struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

type CodeFile struct {
	Path    string  `json:"path"`
	Size    int64   `json:"size"`
	Text    *string `json:"text,omitempty"`
	Preview string  `json:"preview"`
}

type Revision struct {
	SHA   string `json:"sha"`
	Label string `json:"label"`
}

func (s *RepositorySession) ReadCode(ctx context.Context, instance string, id int64, options CodeQuery) (CodeResult, error) {
	if !options.valid() {
		return CodeResult{}, ErrRepositoryInput
	}
	if instance != s.InstanceID() {
		return CodeResult{}, ErrRepositoryUnavailable
	}
	reader, err := s.openReader(ctx)
	if err != nil {
		return CodeResult{}, err
	}
	repo, err := reader.byID(ctx, id)
	if err != nil {
		return CodeResult{}, err
	}
	view := CodeResult{Repository: reader.view(repo)}
	// An empty repository has no tree or refs even when it has a default branch name.
	if !repo.Empty || options.Path != "" || options.Ref != "" {
		if err := reader.readCode(ctx, repo, options, &view); err != nil {
			return CodeResult{}, err
		}
	}
	return view, reader.checkCurrent(ctx)
}

func (q CodeQuery) valid() bool {
	if q.Page < 1 || q.Page > 10000 {
		return false
	}
	if q.Ref != "" && !commitIDPattern.MatchString(q.Ref) {
		return false
	}
	switch q.View {
	case "files":
		return q.Page == 1 && (q.Path == "" || validCodePath(q.Path))
	case "branches", "tags":
		return q.Path == "" && q.Ref == ""
	case "commits":
		return q.Path == ""
	default:
		return false
	}
}

func validCodePath(path string) bool {
	if path == "" || len(path) > 1024 || !utf8.ValidString(path) {
		return false
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "" || segment == "." || segment == ".." ||
			strings.IndexFunc(segment, unicode.IsControl) >= 0 {
			return false
		}
	}
	return true
}

func (r repositoryReader) readCode(ctx context.Context, repo upstreamRepository, q CodeQuery, result *CodeResult) error {
	if err := r.checkCurrent(ctx); err != nil {
		return err
	}
	path := "/api/v1/repos/" + repo.FullName
	var err error
	if q.View == "files" {
		err = r.readContents(ctx, path, q, result)
	} else {
		err = r.readRevisions(ctx, path, q, result)
	}
	if errors.Is(err, giteaHTTPDenial(http.StatusForbidden)) || errors.Is(err, giteaHTTPDenial(http.StatusNotFound)) {
		return ErrCodeUnavailable
	}
	if err != nil {
		return err
	}

	// The content APIs are name-based. Recheck the live ID and canonical name before returning.
	verified, err := r.byID(ctx, repo.ID)
	if err != nil {
		return err
	}
	if verified.FullName != repo.FullName {
		return errResourceChanged
	}
	result.Repository = r.view(verified)
	return nil
}

func (r repositoryReader) readContents(ctx context.Context, path string, q CodeQuery, view *CodeResult) error {
	path += "/contents"
	if q.Path != "" {
		for _, segment := range strings.Split(q.Path, "/") {
			path += "/" + url.PathEscape(segment)
		}
	}
	if q.Ref != "" {
		path += "?" + url.Values{"ref": {q.Ref}}.Encode()
	}

	var response json.RawMessage
	if err := r.get(ctx, path, &response); err != nil {
		return err
	}
	if len(response) == 0 {
		return errProviderUnavailable
	}
	if response[0] == '[' {
		return decodeDirectory(response, q.Path, view)
	}
	if response[0] != '{' || q.Path == "" {
		return errProviderUnavailable
	}
	return decodeFile(response, q.Path, view)
}

func decodeDirectory(raw json.RawMessage, directory string, view *CodeResult) error {
	var entries []CodeEntry
	if json.Unmarshal(raw, &entries) != nil {
		return errProviderUnavailable
	}
	prefix := ""
	if directory != "" {
		prefix = directory + "/"
	}
	for _, entry := range entries {
		name, child := strings.CutPrefix(entry.Path, prefix)
		if !child || !validCodePath(entry.Path) || strings.Contains(name, "/") || entry.Type == "" {
			return errProviderUnavailable
		}
	}
	view.Entries = entries
	return nil
}

func decodeFile(raw json.RawMessage, path string, view *CodeResult) error {
	var file struct {
		CodeEntry
		Size     *int64  `json:"size"`
		Encoding string  `json:"encoding"`
		Content  *string `json:"content"`
	}
	if json.Unmarshal(raw, &file) != nil || file.Path != path || file.Type == "" || file.Size == nil || *file.Size < 0 {
		return errProviderUnavailable
	}
	preview := CodeFile{Path: file.Path, Size: *file.Size, Preview: "unsupported"}
	if file.Type == "file" && *file.Size > maxPreviewBytes {
		preview.Preview = "too_large"
	} else if file.Type == "file" && file.Encoding == "base64" && file.Content != nil {
		data, err := base64.StdEncoding.DecodeString(*file.Content)
		if err != nil || int64(len(data)) != *file.Size {
			return errProviderUnavailable
		}
		if utf8.Valid(data) && !bytes.ContainsRune(data, 0) {
			text := string(data)
			preview.Text, preview.Preview = &text, "text"
		}
	}
	view.File = &preview
	return nil
}

func (r repositoryReader) readRevisions(ctx context.Context, path string, q CodeQuery, view *CodeResult) error {
	query := url.Values{"page": {strconv.Itoa(q.Page)}, "limit": {strconv.Itoa(codePageSize)}}
	if q.View == "commits" {
		query.Set("stat", "false")
		query.Set("files", "false")
		query.Set("verification", "false")
		if q.Ref != "" {
			query.Set("sha", q.Ref)
		}
	}
	var items []struct {
		Name   string `json:"name"`
		SHA    string `json:"sha"`
		Commit struct {
			ID      string `json:"id"`
			SHA     string `json:"sha"`
			Message string `json:"message"`
		} `json:"commit"`
	}
	if err := r.get(ctx, path+"/"+q.View+"?"+query.Encode(), &items); err != nil {
		return err
	}
	if items == nil || len(items) > codePageSize {
		return errProviderUnavailable
	}
	for _, item := range items {
		id, label := item.SHA, item.Name
		switch q.View {
		case "branches":
			id = item.Commit.ID
		case "tags":
			id = item.Commit.SHA
		case "commits":
			label, _, _ = strings.Cut(item.Commit.Message, "\n")
		}
		if !commitIDPattern.MatchString(id) || (q.View != "commits" && label == "") {
			return errProviderUnavailable
		}
		view.Revisions = append(view.Revisions, Revision{SHA: id, Label: label})
	}
	view.HasMore = len(items) == codePageSize && q.Page < 10000
	return nil
}
