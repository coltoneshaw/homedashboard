package config_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/config"
	"github.com/coltoneshaw/homedashboard/internal/modules"
)

// Every stand-in a module declares is reached through its variable: set, the
// app reads it back from MockURL. A new stand-in whose variable config does not
// read fails here, as MOCK_HEAR_URL and MOCK_STRAVA_URL once did.
func TestEveryStandInHasAMockURL(t *testing.T) {
	// Not parallel: it sets environment variables.
	for _, in := range modules.StandIns() {
		t.Run(in.Key, func(t *testing.T) {
			for _, other := range modules.StandIns() {
				t.Setenv(other.Variable, "")
			}
			t.Setenv("DATABASE_URL", "postgres://x")
			t.Setenv(in.Variable, "http://127.0.0.1:8501")
			cfg, err := config.FromEnv()
			if err != nil {
				t.Fatal(err)
			}
			if got := cfg.MockURL(in.Variable); got != "http://127.0.0.1:8501" {
				t.Fatalf("MockURL(%q) = %q: config does not read the stand-in's variable", in.Variable, got)
			}
		})
	}
}
