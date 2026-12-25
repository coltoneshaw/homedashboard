package buildtest

import (
	"strings"
	"testing"
)

// A refusal is a make that fails with the words that say why. Every row runs
// make with -n, so nothing it would do is run.
func TestWorkerRefuses(t *testing.T) {
	t.Parallel()
	const household = "postgres://homedashboard:homedashboard@127.0.0.1:5440/homedashboard?sslmode=disable"
	for _, tc := range []struct {
		name string
		env  []string
		args []string
		want string
	}{
		{"WORKER 0", nil, []string{"worker-guard", "WORKER=0"}, "WORKER must be one number from 1 to 9"},
		{"WORKER 10", nil, []string{"worker-guard", "WORKER=10"}, "WORKER must be one number from 1 to 9"},
		{"WORKER a word", nil, []string{"worker-guard", "WORKER=two"}, "WORKER must be one number from 1 to 9"},
		{"WORKER two numbers", nil, []string{"worker-guard", "WORKER=1 2"}, "WORKER must be one number from 1 to 9"},
		{"WORKER with -i", nil, []string{"-i", "worker-guard", "WORKER=2"}, "does not run with -i"},
		{"WORKER with --ignore-errors", nil, []string{"--ignore-errors", "worker-guard", "WORKER=2"}, "does not run with -i"},
		{"APP from the command line", nil, []string{"worker-guard", "WORKER=2", "APP=other"}, "APP is set from outside the Makefile"},
		{"TEST_DB_PROJECT from the environment", []string{"TEST_DB_PROJECT=x"}, []string{"worker-guard", "WORKER=2"}, "TEST_DB_PROJECT is set"},
		{"DATABASE_URL from the environment", []string{"DATABASE_URL=" + household}, []string{"worker-guard", "WORKER=2"}, "DATABASE_URL is set from outside make"},
		{"DATABASE_URL from the command line", nil, []string{"worker-guard", "WORKER=2", "DATABASE_URL=" + household}, "DATABASE_URL is set from outside make"},
		{"DEV_DB with capitals", nil, []string{"worker-guard", "WORKER=2", "DEV_DB=Mine"}, "DEV_DB is not a lower-case identifier"},
		{"DEV_DB empty", nil, []string{"worker-guard", "WORKER=2", "DEV_DB="}, "DEV_DB is not a lower-case identifier"},
		{"DEV_DB the household's", nil, []string{"worker-guard", "WORKER=2", "DEV_DB=homedashboard"}, "DEV_DB is the household's database"},
		{"DEV_DB postgres", nil, []string{"worker-guard", "WORKER=2", "DEV_DB=postgres"}, "DEV_DB cannot be 'postgres'"},
		{"DEV_DB a template", nil, []string{"worker-guard", "WORKER=2", "DEV_DB=template1"}, "DEV_DB cannot be 'template1'"},
		{"DB_PORT not a port", nil, []string{"worker-guard", "WORKER=2", "DB_PORT=abc"}, "DB_PORT is not a port number"},
		{"DB_PORT with a leading zero", nil, []string{"worker-guard", "WORKER=2", "DB_PORT=05440"}, "DB_PORT is not a port number"},
		{"LISTEN_ADDR without a port", nil, []string{"worker-guard", "WORKER=2", "LISTEN_ADDR=127.0.0.1"}, "LISTEN_ADDR is not a host and a port"},
		{"LISTEN_ADDR on 8080", nil, []string{"worker-guard", "WORKER=2", "LISTEN_ADDR=127.0.0.1:8080"}, "LISTEN_ADDR is on 8080"},
		{"VITE_PORT not a port", nil, []string{"worker-guard", "WORKER=2", "VITE_PORT=x"}, "VITE_PORT is not a port number"},
		{"VITE_PORT on 5173", nil, []string{"worker-guard", "WORKER=2", "VITE_PORT=5173"}, "VITE_PORT is 5173"},
		{"VITE_PORT with a leading zero", nil, []string{"worker-guard", "WORKER=2", "VITE_PORT=05173"}, "VITE_PORT is not a port number"},
		{"E2E_ADDR without a port", nil, []string{"worker-guard", "WORKER=2", "E2E_ADDR=localhost"}, "E2E_ADDR is not a host and a port"},
		{"E2E_ADDR on 8080", nil, []string{"worker-guard", "WORKER=2", "E2E_ADDR=127.0.0.1:8080"}, "E2E_ADDR is on a household port"},
		{"E2E_ADDR on 5173", nil, []string{"worker-guard", "WORKER=2", "E2E_ADDR=127.0.0.1:5173"}, "E2E_ADDR is on a household port"},
		{"dev with a bad DEV_DB", nil, []string{"dev", "WORKER=2", "DEV_DB=postgres"}, "DEV_DB cannot be 'postgres'"},
		{"seed with a bad DB_PORT", nil, []string{"seed", "WORKER=2", "DB_PORT=x"}, "DB_PORT is not a port number"},
		{"psql with the household's DEV_DB", nil, []string{"psql", "WORKER=2", "DEV_DB=homedashboard"}, "DEV_DB is the household's database"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, tc.env, tc.args...)
			if err == nil || !strings.Contains(out, tc.want) {
				t.Fatalf("want a refusal with %q (err=%v):\n%s", tc.want, err, out)
			}
		})
	}
}

// db-down and db-reset run their refusal even under -n (the recipe line starts
// with +), so make fails with the words.
func TestSharedDevDatabaseTargetsRefuseAWorker(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ target, want string }{
		{"db-down", "make db-down would stop the dev Postgres"},
		{"db-reset", "make db-reset would stop and delete every database on the dev Postgres"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, nil, tc.target, "WORKER=2")
			if err == nil || !strings.Contains(out, tc.want) {
				t.Fatalf("WORKER must not run %s (err=%v):\n%s", tc.target, err, out)
			}
		})
	}
}

// The browser test and the drop target each refuse before they drop a
// database, with or without WORKER.
func TestE2EAndDropRefuse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		env  []string
		args []string
		want string
	}{
		{"E2E_DB with capitals", nil, []string{"e2e-guard", "E2E_DB=Mine"}, "E2E_DB must be a lower-case identifier"},
		{"E2E_DB the household's", nil, []string{"e2e-guard", "E2E_DB=homedashboard"}, "E2E_DB is the household's database"},
		{"E2E_DB the dev database", nil, []string{"e2e-guard", "E2E_DB=homedashboard_x", "DEV_DB=homedashboard_x"}, "E2E_DB cannot be 'homedashboard_x'"},
		{"E2E_DB postgres", nil, []string{"e2e-guard", "E2E_DB=postgres"}, "E2E_DB cannot be 'postgres'"},
		{"E2E_DB a template", nil, []string{"e2e-guard", "E2E_DB=template0"}, "E2E_DB cannot be 'template0'"},
		{"E2E_ADDR without a port", nil, []string{"e2e-guard", "E2E_ADDR=localhost"}, "E2E_ADDR must be a host and a port"},
		{"E2E_BASE_URL from the environment", []string{"E2E_BASE_URL=http://127.0.0.1:8080"}, []string{"e2e-guard"}, "E2E_BASE_URL is set"},
		{"E2E_BASE_URL from the command line", nil, []string{"e2e-guard", "E2E_BASE_URL=http://127.0.0.1:8080"}, "E2E_BASE_URL is set"},
		{"E2E_BASE_URL under a worker", nil, []string{"e2e-guard", "WORKER=3", "E2E_BASE_URL=http://127.0.0.1:8080"}, "E2E_BASE_URL is set"},
		{"ui-e2e with the household's E2E_DB", nil, []string{"ui-e2e", "E2E_DB=homedashboard"}, "E2E_DB is the household's database"},
		{"E2E_DB whose day database is the dev database", nil, []string{"e2e-guard", "E2E_DB=wt", "DEV_DB=wt_day"}, "E2E_DB's day database cannot be 'wt_day'"},
		{"ui-e2e whose day database is a worker's dev database", nil, []string{"ui-e2e", "WORKER=3", "E2E_DB=homedashboard_w3", "DEV_DB=homedashboard_w3_day"}, "E2E_DB's day database cannot be 'homedashboard_w3_day'"},
		{"E2E_ADDR with the day server on the household's", nil, []string{"e2e-guard", "E2E_ADDR=127.0.0.1:7680"}, "on a household port"},
		{"E2E_ADDR with the restart proxy on the household's", nil, []string{"e2e-guard", "E2E_ADDR=127.0.0.1:7780"}, "on a household port"},
		{"E2E_ADDR with the restart server on the household's", nil, []string{"e2e-guard", "E2E_ADDR=127.0.0.1:7880"}, "on a household port"},
		{"E2E_ADDR with the evening server on the household's", nil, []string{"e2e-guard", "E2E_ADDR=127.0.0.1:7980"}, "on a household port"},
		{"E2E_ADDR with a test server on the household's Vite", nil, []string{"e2e-guard", "E2E_ADDR=127.0.0.1:4873"}, "on a household port"},
		{"ui-e2e under a worker with the day server on the household's", nil, []string{"ui-e2e", "WORKER=3", "E2E_ADDR=127.0.0.1:7680"}, "on a household port"},
		{"db-drop without a name", nil, []string{"db-drop"}, "say which: make db-drop DB=<name>"},
		{"db-drop of capitals", nil, []string{"db-drop", "DB=Mine"}, "say which: make db-drop DB=<name>"},
		{"db-drop of the household's", nil, []string{"db-drop", "DB=homedashboard"}, "homedashboard is not dropped from here"},
		{"db-drop of postgres", nil, []string{"db-drop", "DB=postgres"}, "postgres is not dropped from here"},
		{"db-drop of a template", nil, []string{"db-drop", "DB=template1"}, "template1 is not dropped from here"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, tc.env, tc.args...)
			if err == nil || !strings.Contains(out, tc.want) {
				t.Fatalf("want a refusal with %q (err=%v):\n%s", tc.want, err, out)
			}
		})
	}
	t.Run("a database of its own is dropped", func(t *testing.T) {
		t.Parallel()
		out, err := runMake(t, nil, "db-drop", "DB=homedashboard_goals_p3_4")
		if err != nil || !strings.Contains(out, "dropdb -U homedashboard --if-exists --force homedashboard_goals_p3_4") {
			t.Fatalf("db-drop must drop a database of its own (err=%v):\n%s", err, out)
		}
	})
}

// An exported variable the Makefile reads must not reach the cases above.
// It sets the environment, so it is not parallel.
func TestRunMakeInheritsNothingTheMakefileReads(t *testing.T) {
	for _, name := range []string{"LISTEN_ADDR", "VITE_PORT", "DB_PORT", "MOCK_ADDR", "E2E_DB", "TEST_DB_PORT", "TEST_DATABASE_URL"} {
		t.Setenv(name, "nope")
	}
	out, err := runMake(t, nil, "ports")
	if err != nil || strings.Contains(out, "nope") {
		t.Fatalf("an exported variable reached make (err=%v):\n%s", err, out)
	}
}

// A dev server's pool is capped in the DATABASE_URL make builds, so a few
// servers and browser test runs cannot fill the dev Postgres (pgxpool's
// default is one connection per CPU). The database of the Makefile is read
// with -p, which prints every variable without running anything.
func TestDevServersPoolsAreCapped(t *testing.T) {
	t.Parallel()
	const poolCap = "pool_max_conns=10"
	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{"without WORKER", []string{"-p", "ports"}, []string{"\nDEV_DATABASE_URL := "}},
		{"with WORKER", []string{"-p", "ports", "WORKER=2"}, []string{"\nDEV_DATABASE_URL := ", "\nDATABASE_URL := "}},
		{"the browser tests' database", []string{"ui-e2e", "WORKER=2"}, []string{"E2E_DATABASE_URL='"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, nil, tc.args...)
			if err != nil {
				t.Fatalf("make failed: %v\n%s", err, out)
			}
			for _, prefix := range tc.want {
				_, rest, ok := strings.Cut(out, prefix)
				if !ok {
					t.Fatalf("no %q in the output", prefix)
				}
				line, _, _ := strings.Cut(rest, "\n")
				if !strings.Contains(line, "?sslmode=disable&"+poolCap) {
					t.Fatalf("%q is not capped (want %s):\n%s", prefix, poolCap, line)
				}
			}
		})
	}
}

// DB_POOL_MAX is a constant of the Makefile: a value from the command line or
// the environment (a dollar sign, a semicolon, a space, a second parameter)
// changes nothing in the URLs make builds.
func TestPoolCapIsNotSetFromOutside(t *testing.T) {
	t.Parallel()
	for _, hostile := range []string{"$(shell id)", "$$HOME", "10;id", "10 20", "10&sslmode=disable", "50", ""} {
		for _, via := range []string{"command line", "environment"} {
			t.Run(via+" "+hostile, func(t *testing.T) {
				t.Parallel()
				var env, args []string
				if via == "environment" {
					env = []string{"DB_POOL_MAX=" + hostile}
				} else {
					args = []string{"DB_POOL_MAX=" + hostile}
				}
				for _, run := range [][]string{{"-p", "ports", "WORKER=2"}, {"ui-e2e", "WORKER=2"}} {
					out, err := runMake(t, env, append(append([]string{}, run...), args...)...)
					if err != nil {
						t.Fatalf("make failed: %v\n%s", err, out)
					}
					if n := strings.Count(out, "pool_max_conns=10"); n == 0 {
						t.Fatalf("the cap is gone from %v:\n%s", run, out)
					}
					if strings.Contains(out, "pool_max_conns=10&") || strings.Contains(out, "pool_max_conns=10;") {
						t.Fatalf("something follows the cap in %v:\n%s", run, out)
					}
					// One cap for each URL: ui-e2e names two on one line.
					for _, line := range strings.Split(out, "\n") {
						if strings.Contains(line, "DATABASE_URL") && strings.Contains(line, "pool_max_conns") &&
							strings.Count(line, "pool_max_conns=") != strings.Count(line, "postgres://") {
							t.Fatalf("the cap is more than once or changed: %s", line)
						}
					}
				}
			})
		}
	}
}
