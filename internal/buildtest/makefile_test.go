// Package buildtest checks the Makefile's guards by dry run. Every case runs
// make with -n (nothing is executed) and DB_ADMIN replaced by an inert
// command, so no test here can reach a database.
package buildtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "Makefile")); err != nil {
		t.Fatalf("no Makefile at the repository root: %v", err)
	}
	return dir
}

// runMake runs make in the repository root with a clean environment: none of
// the variables the Makefile reads is inherited, only what extraEnv gives.
func runMake(t *testing.T, extraEnv []string, args ...string) (string, error) {
	t.Helper()
	env := make([]string, 0, len(os.Environ())+len(extraEnv))
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		switch name {
		case "WORKER", "DATABASE_URL", "DEV_DB", "TEST_DB_PROJECT", "HOUSEHOLD_OK", "SEED_ARGS", "APP", "MAKEFLAGS", "MFLAGS", "MAKELEVEL":
			continue
		}
		env = append(env, kv)
	}
	env = append(env, extraEnv...)
	cmd := exec.Command("make", append([]string{"--no-print-directory", "-n", "DB_ADMIN=true"}, args...)...)
	cmd.Dir = repoRoot(t)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestTestDBProjectCannotBeSetFromOutside(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  []string
		args []string
	}{
		{"command line", nil, []string{"TEST_DB_PROJECT=homedashboard"}},
		{"environment", []string{"TEST_DB_PROJECT=homedashboard"}, nil},
		{"environment under -e", []string{"TEST_DB_PROJECT=homedashboard"}, []string{"-e"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runMake(t, tc.env, append([]string{"test-db-down"}, tc.args...)...)
			if err != nil {
				t.Fatalf("make failed: %v\n%s", err, out)
			}
			if !strings.Contains(out, "-p homedashboard-test ") || strings.Contains(out, "-p homedashboard ") {
				t.Fatalf("test-db-down must stop the real project homedashboard-test:\n%s", out)
			}
		})
	}
}

func TestTestDBProjectWithWorkerIsTheWorkers(t *testing.T) {
	out, err := runMake(t, nil, "test-db-down", "WORKER=3")
	if err != nil {
		t.Fatalf("make failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "-p homedashboard-test-w3 ") {
		t.Fatalf("want the worker's project:\n%s", out)
	}
	// The existing refusal stays.
	if out, err := runMake(t, nil, "test-db-down", "WORKER=3", "TEST_DB_PROJECT=homedashboard"); err == nil {
		t.Fatalf("WORKER with TEST_DB_PROJECT from outside must be refused:\n%s", out)
	}
}

var destructive = []struct {
	name string
	args []string
}{
	{"db-recreate", []string{"db-recreate"}},
	{"migrate-down", []string{"migrate-down"}},
	{"seed --reset", []string{"seed", "SEED_ARGS=--reset"}},
	{"seed -reset", []string{"seed", "SEED_ARGS=-theme x -reset"}},
}

var modes = [][]string{{}, {"-k"}, {"-j4"}, {"-o", "worker-guard"}, {"-o", "dev-db-name-check"}, {"-i"}}

func TestDestructiveTargetsRefuseTheHouseholdDatabase(t *testing.T) {
	for _, d := range destructive {
		for _, m := range modes {
			args := append(append(append([]string{}, m...), d.args...), "DEV_DB=homedashboard")
			t.Run(d.name+" "+strings.Join(m, " "), func(t *testing.T) {
				out, err := runMake(t, nil, args...)
				if err == nil {
					t.Fatalf("must refuse the household's database:\n%s", out)
				}
				if !strings.Contains(out, "refuses the household's database") {
					t.Fatalf("wrong refusal:\n%s", out)
				}
			})
		}
	}
}

func TestDestructiveTargetsRefuseADatabaseURLFromOutside(t *testing.T) {
	const url = "postgres://homedashboard:homedashboard@127.0.0.1:5440/homedashboard?sslmode=disable"
	for _, d := range destructive {
		for _, src := range []string{"environment", "command line"} {
			t.Run(d.name+" "+src, func(t *testing.T) {
				args := append(append([]string{}, d.args...), "DEV_DB=homedashboard_somewhere")
				var env []string
				if src == "environment" {
					env = []string{"DATABASE_URL=" + url}
				} else {
					args = append(args, "DATABASE_URL="+url)
				}
				out, err := runMake(t, env, args...)
				if err == nil || !strings.Contains(out, "refuses a DATABASE_URL from outside make") {
					t.Fatalf("must refuse a DATABASE_URL from outside (err=%v):\n%s", err, out)
				}
			})
		}
	}
}

func TestWorktreeDatabaseStillWorks(t *testing.T) {
	for _, d := range destructive {
		t.Run(d.name, func(t *testing.T) {
			args := append(append([]string{}, d.args...), "DEV_DB=homedashboard_goals_p3_4")
			out, err := runMake(t, nil, args...)
			if err != nil {
				t.Fatalf("a worktree's own database must work: %v\n%s", err, out)
			}
		})
	}
	// Without DEV_DB set, a worktree-named checkout is not the household's.
	// This checkout's folder is not "main" either way, so only check the
	// guard text is absent when DEV_DB is not the household's.
	out, err := runMake(t, nil, "seed", "SEED_ARGS=--reset", "DEV_DB=homedashboard_x")
	if err != nil || strings.Contains(out, "refuses") {
		t.Fatalf("unexpected refusal: %v\n%s", err, out)
	}
}

func TestSeedWithoutResetIsNotGuarded(t *testing.T) {
	out, err := runMake(t, nil, "seed", "DEV_DB=homedashboard")
	if err != nil {
		t.Fatalf("seed without --reset is not guarded: %v\n%s", err, out)
	}
}

func TestHouseholdOptIn(t *testing.T) {
	out, err := runMake(t, nil, "migrate-down", "DEV_DB=homedashboard", "HOUSEHOLD_OK=yes")
	if err != nil {
		t.Fatalf("HOUSEHOLD_OK=yes on the command line must allow it: %v\n%s", err, out)
	}
	// From the environment it is not accepted.
	if out, err := runMake(t, []string{"HOUSEHOLD_OK=yes"}, "migrate-down", "DEV_DB=homedashboard"); err == nil {
		t.Fatalf("HOUSEHOLD_OK from the environment must not count:\n%s", out)
	}
	// With WORKER the household stays refused, opt-in or not.
	if out, err := runMake(t, nil, "migrate-down", "WORKER=3", "DEV_DB=homedashboard", "HOUSEHOLD_OK=yes"); err == nil {
		t.Fatalf("WORKER must still refuse the household:\n%s", out)
	}
}
