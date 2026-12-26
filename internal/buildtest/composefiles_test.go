package buildtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestHearAndReadAreTheirOwnFiles holds a plain start to the one default
// network: hearing and reading live in their own compose files, each with its
// internal network, switched on by COMPOSE_FILE and never by a profile.
func TestHearAndReadAreTheirOwnFiles(t *testing.T) {
	t.Parallel()
	rows := []struct {
		file   string
		want   []string
		banned []string
	}{
		{"deploy/compose.yml", nil, []string{"networks:", "hear:", "read:", `profiles: ["hear"]`, `profiles: ["read"]`}},
		{"deploy/compose.hear.yml", []string{"\n  hear:\n", "internal: true", "networks: [hear]"}, []string{"profiles"}},
		{"deploy/compose.read.yml", []string{"\n  read:\n", "internal: true", "networks: [read]"}, []string{"profiles"}},
	}
	for _, r := range rows {
		t.Run(r.file, func(t *testing.T) {
			t.Parallel()
			body := composeBody(t, r.file)
			for _, w := range r.want {
				if !strings.Contains(body, w) {
					t.Errorf("%s lacks %q", r.file, w)
				}
			}
			for _, b := range r.banned {
				if strings.Contains(body, b) {
					t.Errorf("%s still has %q", r.file, b)
				}
			}
		})
	}
}

// TestHearAndReadDocsNameTheirFiles holds the docs to the switch: a file in
// COMPOSE_FILE, not a profile.
func TestHearAndReadDocsNameTheirFiles(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	banned := []string{"--profile hear", "--profile read", "profile `hear`", "profile `read`"}
	rows := []struct{ file, want string }{
		{"README.md", "compose.hear.yml"},
		{"docs/integrations.md", "compose.read.yml"},
		{"docs/ship.md", ""},
	}
	for _, r := range rows {
		t.Run(r.file, func(t *testing.T) {
			t.Parallel()
			raw, err := os.ReadFile(filepath.Join(root, r.file))
			if err != nil {
				t.Fatal(err)
			}
			if r.want != "" && !strings.Contains(string(raw), r.want) {
				t.Errorf("%s does not name %q", r.file, r.want)
			}
			for _, b := range banned {
				if strings.Contains(string(raw), b) {
					t.Errorf("%s still says %q", r.file, b)
				}
			}
		})
	}
}
