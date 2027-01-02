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
		case "WORKER", "CI", "SMOKE_PROJECT", "SMOKE_PORT", "SMOKE_MOCK_PORT", "DATABASE_URL", "DEV_DB", "HOUSEHOLD_OK", "SEED_ARGS", "APP", "MAKEFLAGS", "GNUMAKEFLAGS", "MFLAGS", "MAKELEVEL", "LISTEN_ADDR", "VITE_PORT", "DB_PORT", "LAYOUT_DAY", "DEV_NOW", "LAYOUT_PAGES", "LAYOUT_STRICT", "TEST_P":
			continue
		}
		if strings.HasPrefix(name, "MOCK_") || strings.HasPrefix(name, "E2E_") || strings.HasPrefix(name, "TEST_DB_") || strings.HasPrefix(name, "TEST_DATABASE_") {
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
	t.Parallel()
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
	t.Parallel()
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

// recipeLine is a line the dry run must print when the guard lets the target
// through. make -n only echoes the recipe, so a stray ")" or message text
// leaking into it (which bash would then fail on) shows up here and nowhere
// else.
var recipeLine = map[string]string{
	"db-recreate":  "dropdb -U homedashboard --if-exists --force ",
	"migrate-down": "go run ./cmd/homedashboard-migrate down",
	"seed":         " go run ./cmd/homedashboard seed ",
}

// assertCleanRecipe fails unless out holds the target's exact recipe command
// as the start of a line (after any env assignments for seed) with no stray
// guard text or unbalanced parenthesis.
func assertCleanRecipe(t *testing.T, name, out string) {
	t.Helper()
	key := strings.Fields(name)[0]
	want := recipeLine[key]
	found := false
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, want) {
			found = true
			if strings.HasPrefix(strings.TrimSpace(line), ")") || strings.Count(line, "(") != strings.Count(line, ")") {
				t.Fatalf("stray text in recipe line %q:\n%s", line, out)
			}
			if key == "migrate-down" && line != want {
				t.Fatalf("migrate-down line is %q, want exactly %q", line, want)
			}
		}
	}
	if !found {
		t.Fatalf("recipe line containing %q missing:\n%s", want, out)
	}
	if strings.Contains(out, "refuses") || strings.Contains(out, "HOUSEHOLD_OK") {
		t.Fatalf("guard text leaked into the output:\n%s", out)
	}
}

var modes = [][]string{{}, {"-k"}, {"-j4"}, {"-o", "worker-guard"}, {"-o", "dev-db-name-check"}, {"-i"}}

func TestDestructiveTargetsRefuseTheHouseholdDatabase(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
				want := "refuses a DATABASE_URL from outside make, from the " + src + ": migrate-down and seed connect to it, not to DEV_DB. Unset it, or the owner can pass HOUSEHOLD_OK=yes on the command line"
				if err == nil || !strings.Contains(out, want) {
					t.Fatalf("must refuse a DATABASE_URL from outside (err=%v):\n%s", err, out)
				}
			})
		}
	}
}

func TestWorktreeDatabaseStillWorks(t *testing.T) {
	t.Parallel()
	for _, d := range destructive {
		t.Run(d.name, func(t *testing.T) {
			args := append(append([]string{}, d.args...), "DEV_DB=homedashboard_goals_p3_4")
			out, err := runMake(t, nil, args...)
			if err != nil {
				t.Fatalf("a worktree's own database must work: %v\n%s", err, out)
			}
			assertCleanRecipe(t, d.name, out)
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
	t.Parallel()
	out, err := runMake(t, nil, "seed", "DEV_DB=homedashboard")
	if err != nil {
		t.Fatalf("seed without --reset is not guarded: %v\n%s", err, out)
	}
}

// TestSeedResetNamesItsDatabase holds that every make target that runs
// seed --reset passes the name of the database it means to empty, which the
// seed then compares with the one it is connected to.
func TestSeedResetNamesItsDatabase(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		args []string
		want string
		not  string
	}{
		{"seed --reset", []string{"seed", "SEED_ARGS=--reset --theme everyday"}, "seed --reset --theme everyday --database homedashboard_w3", ""},
		{"seed names its own", []string{"seed", "SEED_ARGS=--reset --database other"}, "seed --reset --database other", "--database homedashboard_w3"},
		{"seed without --reset", []string{"seed"}, "seed", "--database"},
		{"layout report", []string{"ui-layout-report"}, "seed --reset --database homedashboard_w3 ", ""},
		{"browser test day server", []string{"ui-e2e"}, "E2E_DAY_DB=homedashboard_w3_e2e_day ", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, []string{"WORKER=3"}, c.args...)
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if !strings.Contains(out, c.want) || (c.not != "" && strings.Contains(out, c.not)) {
				t.Fatalf("want %q and not %q in:\n%s", c.want, c.not, out)
			}
		})
	}
}

func TestHouseholdOptIn(t *testing.T) {
	t.Parallel()
	out, err := runMake(t, nil, "migrate-down", "DEV_DB=homedashboard", "HOUSEHOLD_OK=yes")
	if err != nil {
		t.Fatalf("HOUSEHOLD_OK=yes on the command line must allow it: %v\n%s", err, out)
	}
	assertCleanRecipe(t, "migrate-down", out)
	// MAKEFLAGS or GNUMAKEFLAGS in the environment makes make treat it as a
	// command-line variable, so it is refused, and setting MAKELEVEL does not
	// get round that.
	// Nor does any other way the environment can set make up: a variable
	// assignment of any name, anything after --, an --eval, or MAKEFILES.
	for _, env := range [][]string{
		{"MAKEFLAGS=HOUSEHOLD_OK=yes"},
		{"MAKEFLAGS=-k HOUSEHOLD_OK=yes"},
		{"GNUMAKEFLAGS=HOUSEHOLD_OK=yes"},
		{"MAKELEVEL=1", "MAKEFLAGS=HOUSEHOLD_OK=yes"},
		{"MAKELEVEL=1", "GNUMAKEFLAGS=HOUSEHOLD_OK=yes"},
		{"MAKEFLAGS=SOMETHING=else"},
		{"GNUMAKEFLAGS=-j4 SOMETHING=else"},
		{"MAKEFLAGS=-k -- SOMETHING"},
		{"GNUMAKEFLAGS=--"},
		{"MAKEFLAGS=--eval=x:=1"},
		{"MAKEFLAGS=-k --eval x:=1"},
		{"MAKEFLAGS=-E x:=1"},
		{"MAKEFILES=/dev/null"},
		{"MAKEFLAGS=e"},
		{"MAKEFLAGS=-e"},
		{"MAKEFLAGS=-ke"},
		{"MAKEFLAGS=--environment-overrides"},
		{"GNUMAKEFLAGS=--en"},
		{`MAKEFLAGS=-k --ev\al x:=1`},
		{`MAKEFLAGS=-k a\ b`},
	} {
		for _, d := range destructive {
			args := append(append([]string{}, d.args...), "DEV_DB=homedashboard")
			if out, err := runMake(t, env, args...); err == nil || !strings.Contains(out, "The environment sets make up to skip this check") {
				t.Fatalf("%s with %q must be refused (err=%v):\n%s", d.name, env, err, out)
			}
		}
	}
	// A bare --eval, and -j4e (which newer make rejects as a bad -j argument),
	// are stopped by make itself before the makefile is read, so they never
	// reach the guard; they must still fail.
	for _, env := range [][]string{{"GNUMAKEFLAGS=--eval"}, {"GNUMAKEFLAGS=-j4e"}} {
		for _, d := range destructive {
			args := append(append([]string{}, d.args...), "DEV_DB=homedashboard")
			if out, err := runMake(t, env, args...); err == nil {
				t.Fatalf("%s with %q must fail:\n%s", d.name, env, out)
			}
		}
	}
	// Ordinary flags in the environment keep working, and an empty MAKEFILES
	// is not a makefile.
	for _, env := range [][]string{{"MAKEFLAGS=-k"}, {"GNUMAKEFLAGS=-j4"}, {"MAKEFLAGS=-k -j4"}, {"MAKEFILES="}} {
		out, err := runMake(t, env, "migrate-down", "DEV_DB=homedashboard", "HOUSEHOLD_OK=yes")
		if err != nil {
			t.Fatalf("%q must not stop the opt-in: %v\n%s", env, err, out)
		}
	}
	// With environment overrides on, an environment variable named after the
	// guard's own must have no effect: the guard is refused or still holds.
	for _, name := range []string{"household-check", "household-in-env", "household-env-pattern", "seed-check", "worker-check", "is-ident", "exact", "spread", "drop-chars", "HOUSEHOLD_DB", "DIGITS"} {
		for _, d := range destructive {
			args := append(append([]string{}, d.args...), "DEV_DB=homedashboard")
			if out, err := runMake(t, []string{"MAKEFLAGS=e", name + "="}, args...); err == nil {
				t.Fatalf("%s with -e and %s in the environment must be refused:\n%s", d.name, name, out)
			}
		}
	}
	// An eval or a MAKEFILES file whose text redefines the guard is refused,
	// and even if it were read, override keeps the guard's own definitions.
	mk := filepath.Join(t.TempDir(), "evil.mk")
	if err := os.WriteFile(mk, []byte("household-check=\nhousehold-in-env=\nseed-check=\nworker-check=\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, env := range [][]string{
		{"MAKEFILES=" + mk},
		{"MAKEFLAGS=--eval=household-check="},
		{"GNUMAKEFLAGS=--eval=household-in-env="},
	} {
		for _, d := range destructive {
			args := append(append([]string{}, d.args...), "DEV_DB=homedashboard")
			if out, err := runMake(t, env, args...); err == nil {
				t.Fatalf("%s with %q must be refused:\n%s", d.name, env, out)
			}
		}
	}
	for _, d := range destructive {
		args := append(append([]string{}, d.args...), "DEV_DB=homedashboard", "household-check=", "household-in-env=", "seed-check=")
		if out, err := runMake(t, nil, args...); err == nil {
			t.Fatalf("%s must not let the command line redefine the guard:\n%s", d.name, out)
		}
	}
	// The environment must not be able to make the /proc check report nothing:
	// variables that bash or make read when they start a shell, with an
	// assignment in MAKEFLAGS that would otherwise be refused.
	quiet := t.TempDir()
	if err := os.WriteFile(filepath.Join(quiet, "rc"), []byte("grep() { return 1; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(quiet, "grep"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, quietEnv := range [][]string{
		{"BASH_ENV=" + filepath.Join(quiet, "rc")},
		{"SHELLOPTS=noexec"},
		{"BASH_FUNC_grep%%=() { return 1; }"},
		{".SHELLFLAGS=-n -c"},
		{"PATH=" + quiet + ":" + os.Getenv("PATH")},
		{"LC_ALL=C.UTF-8", "MAKEFLAGS=-k HOUSEHOLD_OK=yes \xff"},
		{"LC_ALL=C.UTF-8", "MAKEFLAGS=-k \xff HOUSEHOLD_OK=yes"},
		{"LC_ALL=C.UTF-8", "MAKEFLAGS=-k HOUSEHOLD_OK=y\xffes"},
		{"LANG=C.UTF-8", "LC_CTYPE=C.UTF-8", "MAKEFLAGS=-k HOUSEHOLD_OK=yes \xc3("},
		{"LANG=en_US.UTF-8", "LC_CTYPE=en_US.UTF-8", "MAKEFLAGS=-k \xc3( HOUSEHOLD_OK=yes"},
	} {
		for _, d := range destructive {
			args := append(append([]string{}, d.args...), "DEV_DB=homedashboard")
			env := append([]string{"MAKEFLAGS=HOUSEHOLD_OK=yes"}, quietEnv...)
			if out, err := runMake(t, env, args...); err == nil || !strings.Contains(out, "The environment sets make up to skip this check") {
				t.Fatalf("%s with %q must be refused (err=%v):\n%s", d.name, env, err, out)
			}
		}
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

func TestAllowedRunsWithWorkerPrintTheRecipeOnly(t *testing.T) {
	t.Parallel()
	for _, d := range destructive {
		t.Run(d.name, func(t *testing.T) {
			out, err := runMake(t, nil, append(append([]string{}, d.args...), "WORKER=3")...)
			if err != nil {
				t.Fatalf("make failed: %v\n%s", err, out)
			}
			assertCleanRecipe(t, d.name, out)
		})
	}
}

// A stand-in's address is checked like the other guarded values, and follows
// WORKER the way the server's does. Each stand-in's own variable asks for the
// check on the server's targets, and the stand-in's own targets always do.
func TestMockAddr(t *testing.T) {
	t.Parallel()
	for _, bad := range []string{"nope", "127.0.0.1:abc", "a b:1", "127.0.0.1:8500;x"} {
		for _, args := range [][]string{
			{"mock-ynab"},
			{"mock-google"},
			{"mock"},
			{"run", "MOCK_YNAB=yes"},
			{"dev-backend", "MOCK_YNAB=yes"},
			{"dev", "MOCK_YNAB=yes"},
			{"run", "MOCK_GOOGLE=yes"},
			{"dev-backend", "MOCK_GOOGLE=yes"},
			{"dev", "MOCK_GOOGLE=yes"},
		} {
			t.Run(strings.Join(args, " ")+" "+bad, func(t *testing.T) {
				out, err := runMake(t, nil, append(append([]string{}, args...), "MOCK_ADDR="+bad)...)
				if err == nil || !strings.Contains(out, "MOCK_ADDR must be a host and a port") {
					t.Fatalf("a malformed MOCK_ADDR %q was not refused (%v):\n%s", bad, err, out)
				}
			})
		}
	}
	t.Run("run without a stand-in does not look at it", func(t *testing.T) {
		if out, err := runMake(t, nil, "run", "MOCK_ADDR=nope"); err != nil {
			t.Fatalf("run refused a MOCK_ADDR it does not use: %v\n%s", err, out)
		}
	})
	for worker, port := range map[string]string{"1": "8501", "3": "8503"} {
		t.Run("follows WORKER="+worker, func(t *testing.T) {
			for target, serves := range map[string]string{"mock-ynab": "ynab", "mock-google": "google", "mock": "all"} {
				out, err := runMake(t, nil, target, "WORKER="+worker)
				if err != nil || !strings.Contains(out, "go run ./cmd/mock "+serves+" -addr 127.0.0.1:"+port) {
					t.Fatalf("%s: want %s on 127.0.0.1:%s (%v):\n%s", target, serves, port, err, out)
				}
			}
			for variable, set := range map[string]string{"MOCK_YNAB": "MOCK_YNAB_URL", "MOCK_GOOGLE": "MOCK_GOOGLE_URL"} {
				out, err := runMake(t, nil, "run", variable+"=yes", "WORKER="+worker)
				if err != nil || !strings.Contains(out, set+"=http://127.0.0.1:"+port) {
					t.Fatalf("run does not point %s at the stand-in on %s (%v):\n%s", set, port, err, out)
				}
			}
			out, err := runMake(t, nil, "run", "WORKER="+worker)
			if err != nil || strings.Contains(out, "MOCK_") {
				t.Fatalf("run names a stand-in it was not asked for (%v):\n%s", err, out)
			}
		})
	}
}

// The manifest check is part of the gate and runs the pinned tools from
// ./.tools, never one from the PATH.
func TestK8sCheckIsInTheGateWithPinnedTools(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{"gate", []string{"check"}, []string{"deploy/k8s/base deploy/k8s/overlays/example; do", "kubeconform"}},
		{"strict", []string{"k8s-check"}, []string{"/.tools/kustomize-", "/.tools/kubeconform-", "-strict", "-kubernetes-version "}},
		{"versions", []string{"print-tool-versions"}, []string{"kustomize v", "kubeconform v", "kubernetes schema "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, nil, tc.args...)
			if err != nil {
				t.Fatalf("make failed: %v\n%s", err, out)
			}
			for _, w := range tc.want {
				if !strings.Contains(out, w) {
					t.Errorf("output lacks %q:\n%s", w, out)
				}
			}
		})
	}
}

// The compose smoke test starts a stack and tears it down with down -v, so
// it only ever runs under a project of its own, on ports that are not
// another stack's. Every refusal is checked by dry run, with or without
// WORKER, and under the flags that would skip a recipe's checks.
func TestComposeSmokeRefusesOtherStacks(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		args []string
		env  []string
		want string
	}{
		{"the deploy project", []string{"SMOKE_PROJECT=homedashboard-deploy"}, nil, "SMOKE_PROJECT must start with homedashboard-smoke-"},
		{"the household's project", []string{"SMOKE_PROJECT=homedashboard"}, nil, "SMOKE_PROJECT must start with homedashboard-smoke-"},
		{"the test database's project", []string{"SMOKE_PROJECT=homedashboard-test"}, nil, "SMOKE_PROJECT must start with homedashboard-smoke-"},
		{"the bare prefix without its dash", []string{"SMOKE_PROJECT=homedashboard-smoke"}, nil, "SMOKE_PROJECT must start with homedashboard-smoke-"},
		{"a name from the environment", nil, []string{"SMOKE_PROJECT=homedashboard-deploy"}, "SMOKE_PROJECT must start with homedashboard-smoke-"},
		{"a shell word in the name", []string{"SMOKE_PROJECT=homedashboard-smoke-a;rm"}, nil, "SMOKE_PROJECT must start with homedashboard-smoke-"},
		{"upper case in the name", []string{"SMOKE_PROJECT=homedashboard-smoke-A"}, nil, "SMOKE_PROJECT must start with homedashboard-smoke-"},
		{"two words", []string{"SMOKE_PROJECT=homedashboard-smoke-a homedashboard-deploy"}, nil, "SMOKE_PROJECT must start with homedashboard-smoke-"},
		{"a name too long", []string{"SMOKE_PROJECT=homedashboard-smoke-" + strings.Repeat("a", 30)}, nil, "SMOKE_PROJECT must start with homedashboard-smoke-"},
		{"the household's port", []string{"SMOKE_PORT=8080"}, nil, "cannot be one of"},
		{"the stand-in's default port", []string{"SMOKE_MOCK_PORT=8501"}, nil, "cannot be one of"},
		{"the dev UI port", []string{"SMOKE_PORT=5173"}, nil, "cannot be one of"},
		{"the test database's port", []string{"SMOKE_PORT=5450"}, nil, "cannot be one of"},
		{"a port with a leading zero", []string{"SMOKE_PORT=08080"}, nil, "SMOKE_PORT is not a port number"},
		{"a port that is not a number", []string{"SMOKE_MOCK_PORT=abc"}, nil, "SMOKE_MOCK_PORT is not a port number"},
		{"one port for both", []string{"SMOKE_PORT=9100", "SMOKE_MOCK_PORT=9100"}, nil, "are the same port"},
	} {
		for _, flags := range [][]string{nil, {"WORKER=2"}} {
			t.Run(tc.name+strings.Join(flags, " "), func(t *testing.T) {
				args := append(append([]string{"compose-smoke"}, tc.args...), flags...)
				out, err := runMake(t, tc.env, args...)
				if err == nil || !strings.Contains(out, tc.want) {
					t.Fatalf("want a refusal with %q (%v):\n%s", tc.want, err, out)
				}
				if strings.Contains(out, "go test") {
					t.Fatalf("the recipe was printed past the refusal:\n%s", out)
				}
			})
		}
	}
	t.Run("the guard target alone refuses too", func(t *testing.T) {
		if out, err := runMake(t, nil, "smoke-guard", "SMOKE_PROJECT=homedashboard-deploy"); err == nil {
			t.Fatalf("smoke-guard accepted the deploy project:\n%s", out)
		}
	})
	t.Run("its own project and ports run", func(t *testing.T) {
		out, err := runMake(t, nil, "compose-smoke", "SMOKE_PROJECT=homedashboard-smoke-ab12", "SMOKE_PORT=9100", "SMOKE_MOCK_PORT=9101")
		if err != nil {
			t.Fatalf("a good project was refused: %v\n%s", err, out)
		}
		for _, want := range []string{"COMPOSE_SMOKE_PROJECT='homedashboard-smoke-ab12'", "-tags composesmoke", "-u COMPOSE_PROJECT_NAME"} {
			if !strings.Contains(out, want) {
				t.Fatalf("the recipe lacks %q:\n%s", want, out)
			}
		}
	})
	t.Run("nothing set means its own random project", func(t *testing.T) {
		if out, err := runMake(t, nil, "compose-smoke"); err != nil || !strings.Contains(out, "COMPOSE_SMOKE_PROJECT=''") {
			t.Fatalf("an empty project was refused or named (%v):\n%s", err, out)
		}
	})
}

// k8s-check reads the schemas in the repository and never the network: its
// recipe names only local locations, and each file it can ask for exists.
func TestK8sCheckIsOffline(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	src, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(src), "\nk8s-check:")
	if !ok {
		t.Fatal("no k8s-check target")
	}
	recipe, _, _ := strings.Cut(rest, "\n\n")
	for _, remote := range []string{"http://", "https://", "-schema-location default", "-schema-location 'default'", "-cache"} {
		if strings.Contains(recipe, remote) {
			t.Errorf("k8s-check reaches for %q: it must read only deploy/k8s/schemas", remote)
		}
	}
	if n := strings.Count(recipe, "-schema-location"); n == 0 || n != strings.Count(recipe, "-schema-location '$(K8S_SCHEMAS)/") {
		t.Errorf("every -schema-location of k8s-check must be under $(K8S_SCHEMAS) (%d found):\n%s", n, recipe)
	}
	if !strings.Contains(string(src), "K8S_SCHEMAS := deploy/k8s/schemas\n") {
		t.Error("K8S_SCHEMAS is not deploy/k8s/schemas")
	}
	for _, kind := range []string{
		"kubernetes/v1.35.0-standalone-strict/deployment-apps-v1.json", "crds/postgresql.cnpg.io/cluster_v1.json",
		"crds/traefik.io/ingressroute_v1alpha1.json", "crds/cilium.io/ciliumnetworkpolicy_v2.json",
	} {
		if _, err := os.Stat(filepath.Join(root, "deploy/k8s/schemas", kind)); err != nil {
			t.Errorf("a vendored schema is missing: %v", err)
		}
	}
}

// Every variable the schema targets use is a constant of the Makefile: a
// hostile value from the command line or the environment changes nothing in
// what k8s-schemas-refresh and k8s-check would run (the dry run is
// identical), and the refresh target removes nothing.
func TestK8sSchemaTargetsTakeNothingFromOutside(t *testing.T) {
	t.Parallel()
	targets := [][]string{{"k8s-schemas-refresh"}, {"k8s-check"}}
	var want [2]string
	for i, target := range targets {
		out, err := runMake(t, nil, target...)
		if err != nil || !strings.Contains(out, "k8s") {
			t.Fatalf("make %v: %v\n%s", target, err, out)
		}
		want[i] = out
	}
	if strings.Contains(want[0], "rm ") || strings.Contains(want[0], "rmdir") {
		t.Fatalf("the refresh target removes something:\n%s", want[0])
	}
	vars := []string{"K8S_VERSION", "K8S_SCHEMA_COMMIT", "CRDS_CATALOG_COMMIT", "K8S_DIRS", "K8S_SCHEMAS", "K8S_EXAMPLES", "K8S_SCHEMA_KINDS", "K8S_SCHEMA_CRDS", "TOOLS_DIR"}
	hostile := []string{"a b", "$(shell id)", "$$HOME", "..", "../..", "/", "/etc", "x;id", "1.2.3&y"}
	for _, name := range vars {
		for _, value := range hostile {
			for _, via := range []string{"command line", "environment"} {
				t.Run(name+" "+via+" "+value, func(t *testing.T) {
					t.Parallel()
					for i, target := range targets {
						var env, args []string
						if via == "environment" {
							env = []string{name + "=" + value}
						} else {
							args = []string{name + "=" + value}
						}
						out, err := runMake(t, env, append(append([]string{}, target...), args...)...)
						if err != nil || out != want[i] {
							t.Fatalf("make %v with %s=%q (%s) is not the plain dry run (err=%v):\n%s", target, name, value, via, err, out)
						}
					}
				})
			}
		}
	}
}

func TestAPIWalk(t *testing.T) {
	t.Parallel()
	const pin = "WALKPIN4821"
	walk := []string{"WALK_STATE=/tmp/state.json", "WALK_PERSON=Parent", "WALK_PIN=" + pin}
	for _, tc := range []struct {
		name   string
		args   []string
		refuse string
		want   string
	}{
		{"needs WALK_STATE", []string{"WORKER=3", "WALK_PERSON=Parent", "WALK_PIN=" + pin}, "needs WALK_STATE set", ""},
		{"needs WALK_PERSON", []string{"WORKER=3", "WALK_STATE=/tmp/s.json", "WALK_PIN=" + pin}, "needs WALK_PERSON set", ""},
		{"needs WALK_PIN", []string{"WORKER=3", "WALK_STATE=/tmp/s.json", "WALK_PERSON=Parent"}, "needs WALK_PIN set", ""},
		{"refuses the household's server", append([]string{"LISTEN_ADDR=127.0.0.1:8080"}, walk...), "refuses the household's server", ""},
		{"refuses a malformed address", append([]string{"LISTEN_ADDR=nope"}, walk...), "LISTEN_ADDR must be a host and a port", ""},
		{"refuses a leading zero", append([]string{"LISTEN_ADDR=127.0.0.1:08080"}, walk...), "LISTEN_ADDR must be a host and a port", ""},
		{"follows WORKER", append([]string{"WORKER=3"}, walk...), "", "go run ./cmd/homedashboard-walk -base http://127.0.0.1:8403"},
		{"the owner may name the household", append([]string{"LISTEN_ADDR=127.0.0.1:8080", "HOUSEHOLD_OK=yes"}, walk...), "", "-base http://127.0.0.1:8080"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, nil, append([]string{"api-walk"}, tc.args...)...)
			if strings.Contains(out, pin) {
				t.Fatalf("the PIN was printed:\n%s", out)
			}
			if tc.refuse != "" {
				if err == nil || !strings.Contains(out, tc.refuse) {
					t.Fatalf("want a refusal with %q (%v):\n%s", tc.refuse, err, out)
				}
				return
			}
			if err != nil || !strings.Contains(out, tc.want) {
				t.Fatalf("want %q (%v):\n%s", tc.want, err, out)
			}
		})
	}
}

// TestTestPIsChecked lets an empty TEST_P or a whole number through to go
// test's -p, and refuses anything else before a shell sees it.
func TestTestPIsChecked(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		value string
		want  string // in the dry run when allowed; empty when refused
	}{
		{"empty", "", "-race -cover"},
		{"two", "2", "-p 2 -race -cover"},
		{"twelve", "12", "-p 12 -race -cover"},
		{"zero", "0", ""},
		{"a leading zero", "02", ""},
		{"a word", "two", ""},
		{"a negative", "-1", ""},
		{"with a space", "2 3", ""},
		{"with a flag", "2 -run=x", ""},
		{"a command", "2;true", ""},
		{"a substitution", "`true`", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, nil, "test", "TEST_P="+tc.value)
			if tc.want == "" {
				if err == nil || !strings.Contains(out, "TEST_P must be empty or a whole number") {
					t.Fatalf("TEST_P=%q was not refused: %v\n%s", tc.value, err, out)
				}
				return
			}
			if err != nil || !strings.Contains(out, tc.want) {
				t.Fatalf("TEST_P=%q: want %q in the dry run, got %v:\n%s", tc.value, tc.want, err, out)
			}
		})
	}
}
