package identity

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

func TestCodeQueryRejectsUntrustedPathsAndRefs(t *testing.T) {
	sha := strings.Repeat("a", 40)
	for _, test := range []struct {
		name   string
		query  CodeQuery
		accept bool
	}{
		{"root", CodeQuery{View: "files", Page: 1}, true},
		{"unicode name and immutable ref", CodeQuery{View: "files", Path: "文档/a #.txt", Ref: sha, Page: 1}, true},
		{"relative escape", CodeQuery{View: "files", Path: "dir/../private", Page: 1}, false},
		{"absolute path", CodeQuery{View: "files", Path: "/some", Page: 1}, false},
		{"control", CodeQuery{View: "files", Path: "dir/file\n", Page: 1}, false},
		{"moving ref in explicit revision", CodeQuery{View: "files", Ref: "main", Page: 1}, false},
		{"tag view with a ref", CodeQuery{View: "tags", Ref: sha, Page: 1}, false},
		{"page bound", CodeQuery{View: "commits", Page: 10001}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := test.query.valid(); got != test.accept {
				t.Fatalf("valid = %v, want %v", got, test.accept)
			}
		})
	}
}

func TestRepositoryPreviewDoesNotFollowSpecialEntries(t *testing.T) {
	const path = "dir/readme.md"
	payload := "<script>literal text</script>\n"
	raw := fmt.Sprintf(`{"path":%q,"type":"file","size":%d,"encoding":"base64","content":%q}`,
		path, len(payload), base64.StdEncoding.EncodeToString([]byte(payload)))
	var result CodeResult
	if err := decodeFile([]byte(raw), path, &result); err != nil || result.File.Text == nil || *result.File.Text != payload {
		t.Fatal("text preview should preserve the file contents")
	}
	symlink := fmt.Sprintf(`{"path":%q,"type":"symlink","size":4,"encoding":"base64","content":"dGVzdA==","target":"../test"}`, path)
	if err := decodeFile([]byte(symlink), path, &result); err != nil || result.File.Text != nil || result.File.Preview != "unsupported" {
		t.Fatal("symlink must not resolve to a text preview")
	}
	if err := decodeFile([]byte(raw), "dir/other.md", &result); err == nil {
		t.Fatal("accepted unexpected upstream file path")
	}
	dir := []byte(`[{"path":"dir/../outside","type":"file"}]`)
	if err := decodeDirectory(dir, "dir", &result); err == nil {
		t.Fatal("accepted an entry outside the requested directory")
	}
}
