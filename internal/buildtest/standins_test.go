package buildtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/modules"
)

// Every stand-in a module declares can be turned on under make mock with
// MOCK_<NAME>=yes, and the staging overlay points it at the mock service. A
// new stand-in without its name in MOCK_STANDINS or its line in
// compose.staging.yml fails here.
func TestEveryStandInHasAMockAddress(t *testing.T) {
	t.Parallel()
	compose, err := os.ReadFile(filepath.Join(repoRoot(t), "deploy", "compose.staging.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range modules.StandIns() {
		t.Run(in.Key, func(t *testing.T) {
			t.Parallel()
			flag, ok := strings.CutSuffix(in.Variable, "_URL")
			if !ok || !strings.HasPrefix(flag, "MOCK_") {
				t.Fatalf("variable %q is not MOCK_<NAME>_URL", in.Variable)
			}
			out, err := runMake(t, nil, "run", flag+"=yes")
			if err != nil {
				t.Fatalf("make run %s=yes: %v\n%s", flag, err, out)
			}
			if !strings.Contains(out, in.Variable+"=http://") {
				t.Errorf("make run %s=yes does not set %s: add its name to MOCK_STANDINS\n%s", flag, in.Variable, out)
			}
			if !strings.Contains(string(compose), in.Variable+": http://mock:8501") {
				t.Errorf("deploy/compose.staging.yml does not set %s", in.Variable)
			}
		})
	}
}
