package buildtest

import (
	"os/exec"
	"strings"
	"testing"
)

// The release binary must not link a stand-in: internal/mock holds made-up
// accounts and secrets that only a development run uses, and the platform
// reads what it needs to reroute to one from the modules' declarations. A
// stand-in reaching the server's imports would be a way for a made-up
// credential to be accepted in production.
func TestServerBinaryDoesNotLinkTheStandIns(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	for _, main := range []string{"./cmd/homedashboard", "./cmd/homedashboard-migrate"} {
		cmd := exec.Command("go", "list", "-deps", main)
		cmd.Dir = root
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list -deps %s: %v", main, err)
		}
		for _, pkg := range strings.Fields(string(out)) {
			if strings.Contains(pkg, "/internal/mock") {
				t.Errorf("%s imports %s", main, pkg)
			}
		}
	}
}
