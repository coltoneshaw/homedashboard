package buildtest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The repository is public and its made-up family is Alex, Jo, Fi and Wren.
// A real name in a test, a fixture, a doc or a comment is a leak, so every
// tracked text file is read and refused when it carries one. The GitHub owner
// slug is the module path and every link, so it is taken out before the look.
// A path in allowed legitimately carries the word: release-please writes the
// release notes from the commit log, which names its author.
func TestTrackedFilesCarryNoRealNames(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	// Written in pieces so this file does not trip its own test.
	owner := "colt" + "on"
	slug := owner + "eshaw"
	rows := []struct {
		what    string
		word    string
		slug    string
		allowed []string
		skip    []string // path prefixes not yet swept
	}{
		{"the owner's first name", owner, slug, []string{"CHANGELOG.md"}, nil},
		// The old sample kid, now Fi. The web/ scope follows once the
		// frontend rename rename has merged.
		{"the old sample kid's name", "fi" + "nn", "", nil, []string{"web/"}},
	}

	cmd := exec.Command("git", "ls-files", "-z")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	for _, rel := range strings.Split(string(out), "\x00") {
		if rel == "" {
			continue
		}
		body, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil || bytes.IndexByte(body, 0) >= 0 {
			continue // deleted in the working tree, or a binary file
		}
		text := strings.ToLower(string(body))
		for _, row := range rows {
			if contains(row.allowed, rel) || hasPrefix(row.skip, rel) {
				continue
			}
			if strings.Contains(strings.ReplaceAll(text, row.slug, ""), row.word) {
				t.Errorf("%s: carries %s; use Alex, Jo, Fi or Wren, or \"the owner\"", rel, row.what)
			}
		}
	}
}

func hasPrefix(prefixes []string, s string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
