package buildtest

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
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
		{"deploy/compose.yml", []string{"networks: [default]"}, []string{"\nnetworks:", "hear:", "read:", `profiles: ["hear"]`, `profiles: ["read"]`}},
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

// appNetworks is the app's `networks: [...]` list in one compose file, read
// from its `app:` service up to the next service; nil when it has none.
func appNetworks(t *testing.T, rel string) []string {
	t.Helper()
	inApp := false
	for line := range strings.SplitSeq(composeBody(t, rel), "\n") {
		switch {
		case line == "  app:":
			inApp = true
		case inApp && serviceLine.MatchString(line):
			return nil
		case inApp && strings.HasPrefix(line, "    networks: ["):
			var out []string
			for n := range strings.SplitSeq(strings.TrimSuffix(strings.TrimPrefix(line, "    networks: ["), "]"), ",") {
				out = append(out, strings.TrimSpace(n))
			}
			return out
		}
	}
	return nil
}

// serviceLine is a line that starts a service or a top-level key.
var serviceLine = regexp.MustCompile(`^(  )?[a-z][a-z0-9_-]*:\s*$`)

// TestAppKeepsDefaultUnderEveryOverlay holds the merged list: Compose adds an
// overlay's networks to the app's, so with compose.yml naming default the app
// keeps its database under every overlay. CI proves the same on a real
// Compose (compose-https-proof.sh).
func TestAppKeepsDefaultUnderEveryOverlay(t *testing.T) {
	t.Parallel()
	rows := []struct {
		overlays []string
		want     []string
	}{
		{nil, []string{"default"}},
		{[]string{"compose.hear.yml"}, []string{"default", "hear"}},
		{[]string{"compose.read.yml"}, []string{"default", "read"}},
		{[]string{"compose.https.yml"}, []string{"default", "front"}},
		{[]string{"compose.hear.yml", "compose.read.yml", "compose.https.yml"}, []string{"default", "front", "hear", "read"}},
	}
	for _, r := range rows {
		t.Run(strings.Join(append([]string{"compose.yml"}, r.overlays...), ":"), func(t *testing.T) {
			t.Parallel()
			got := appNetworks(t, "deploy/compose.yml")
			for _, o := range r.overlays {
				got = append(got, appNetworks(t, "deploy/"+o)...)
			}
			slices.Sort(got)
			got = slices.Compact(got)
			if !slices.Equal(got, r.want) {
				t.Errorf("app is on %v, want %v", got, r.want)
			}
		})
	}
}
