package modules_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/modules"
)

var moduleID = regexp.MustCompile(`(?m)^  id: '([a-z]+)',$`)

// The server's list and the frontend's folders must name the same modules:
// one the server does not know cannot be switched, and one the frontend does
// not have is a switch that does nothing.
func TestTheListMatchesTheFrontend(t *testing.T) {
	manifests, err := filepath.Glob("../../web/src/modules/*/module.ts")
	if err != nil || len(manifests) == 0 {
		t.Fatalf("no module manifests found: %v", err)
	}
	frontend := make([]string, 0, len(manifests))
	for _, path := range manifests {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m := moduleID.FindSubmatch(src)
		if m == nil {
			t.Fatalf("%s: no id found", path)
		}
		if got, folder := string(m[1]), filepath.Base(filepath.Dir(path)); got != folder {
			t.Errorf("%s: id %q is not its folder's name", path, got)
		}
		frontend = append(frontend, string(m[1]))
	}
	server := make([]string, 0, len(modules.All()))
	seen := map[string]bool{}
	for _, m := range modules.All() {
		if seen[m.ID] {
			t.Errorf("%q is listed twice", m.ID)
		}
		seen[m.ID] = true
		if m.Name == "" || m.About == "" {
			t.Errorf("%q needs a name and a line about it", m.ID)
		}
		server = append(server, m.ID)
	}
	slices.Sort(frontend)
	slices.Sort(server)
	if !slices.Equal(frontend, server) {
		t.Fatalf("frontend has %v, server has %v", frontend, server)
	}
	if _, ok := modules.Find("today"); !ok {
		t.Fatal("Find did not find today")
	}
	if _, ok := modules.Find("nope"); ok {
		t.Fatal("Find found a module that is not there")
	}
}
