package buildtest

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestLayoutDayIsTheGuardsMorning holds the Makefile's layout day equal to the
// browser guard's fixed morning, so the layout report and the guard measure
// the same seeded week.
func TestLayoutDayIsTheGuardsMorning(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	read := func(rel string) string {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	mk := regexp.MustCompile(`(?m)^override LAYOUT_NOW := (\S+)$`).FindStringSubmatch(read("Makefile"))
	ts := regexp.MustCompile(`(?m)^export const MORNING = '([^']+)';$`).FindStringSubmatch(read("web/e2e/clock.ts"))
	if mk == nil || ts == nil {
		t.Fatalf("LAYOUT_NOW in the Makefile or MORNING in web/e2e/clock.ts is gone")
	}
	if mk[1] != ts[1] {
		t.Fatalf("Makefile LAYOUT_NOW %s, web/e2e/clock.ts MORNING %s: they must be one moment", mk[1], ts[1])
	}
}

// TestLayoutDayStopsTheDevClock checks that LAYOUT_DAY=yes reaches the dev
// server and the seed as a fixed clock, and that nothing else does.
func TestLayoutDayStopsTheDevClock(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		args []string
		want bool
	}{
		{"seed at the layout day", []string{"seed", "LAYOUT_DAY=yes"}, true},
		{"seed on the real clock", []string{"seed"}, false},
		{"any other value is the real clock", []string{"seed", "LAYOUT_DAY=1"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, []string{"WORKER=7"}, c.args...)
			if err != nil {
				t.Fatalf("make -n %v: %v\n%s", c.args, err, out)
			}
			got := strings.Contains(out, "APP_ENV=dev CLOCK_FIXED=2026-12-14T07:30:00-06:00 ")
			if got != c.want {
				t.Fatalf("make -n %v: fixed clock %v, want %v\n%s", c.args, got, c.want, out)
			}
		})
	}
}

// TestLayoutPagesAreChecked refuses a LAYOUT_PAGES that is not paths, before
// any of it reaches a shell.
func TestLayoutPagesAreChecked(t *testing.T) {
	t.Parallel()
	for _, pages := range []string{"today", "/to day", "/today;ls", "/Today"} {
		t.Run(pages, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, []string{"WORKER=7"}, "ui-layout-report", "LAYOUT_PAGES="+pages)
			if err == nil || !strings.Contains(out, "LAYOUT_PAGES must be paths") {
				t.Fatalf("LAYOUT_PAGES=%q was not refused: %v\n%s", pages, err, out)
			}
		})
	}
}

// TestLayoutReportIsAWorkersAlone refuses ui-layout-report, which reseeds the
// dev database, without WORKER (the owner's opt-in included) and with any of
// the household's values; and refuses LAYOUT_DAY=yes without WORKER on every
// target that starts the server or the seed, so the household's clock is never
// stopped. Each case runs in every way make can be told to skip a step.
func TestLayoutReportIsAWorkersAlone(t *testing.T) {
	t.Parallel()
	const url = "DATABASE_URL=postgres://u@127.0.0.1:5440/homedashboard"
	cases := []struct {
		name string
		env  []string
		args []string
		want string
	}{
		{"report without WORKER", nil, []string{"ui-layout-report"}, "needs WORKER=N"},
		{"report with the owner's opt-in", nil, []string{"ui-layout-report", "HOUSEHOLD_OK=yes"}, "needs WORKER=N"},
		{"report on the household's database", nil, []string{"ui-layout-report", "DEV_DB=homedashboard"}, "needs WORKER=N"},
		{"report with a URL from outside", []string{url}, []string{"ui-layout-report"}, "needs WORKER=N"},
		{"worker report on the household's database", []string{"WORKER=7"}, []string{"ui-layout-report", "DEV_DB=homedashboard"}, "the household's database"},
		{"worker report on the household's server", []string{"WORKER=7"}, []string{"ui-layout-report", "LISTEN_ADDR=127.0.0.1:8080"}, "the household's port"},
		{"worker report on the household's Vite", []string{"WORKER=7"}, []string{"ui-layout-report", "VITE_PORT=5173"}, "the household's port"},
		{"worker report with a URL in the environment", []string{"WORKER=7", url}, []string{"ui-layout-report"}, "DATABASE_URL is set from outside make"},
		{"worker report with a URL on the command line", []string{"WORKER=7"}, []string{"ui-layout-report", url}, "DATABASE_URL is set from outside make"},
		{"dev at the layout day without WORKER", nil, []string{"dev", "LAYOUT_DAY=yes"}, "LAYOUT_DAY=yes needs WORKER=N"},
		{"dev-backend at the layout day without WORKER", nil, []string{"dev-backend", "LAYOUT_DAY=yes"}, "LAYOUT_DAY=yes needs WORKER=N"},
		{"run at the layout day without WORKER", nil, []string{"run", "LAYOUT_DAY=yes"}, "LAYOUT_DAY=yes needs WORKER=N"},
		{"seed at the layout day without WORKER", nil, []string{"seed", "LAYOUT_DAY=yes"}, "LAYOUT_DAY=yes needs WORKER=N"},
		{"seed at the layout day with the owner's opt-in", nil, []string{"seed", "LAYOUT_DAY=yes", "HOUSEHOLD_OK=yes"}, "LAYOUT_DAY=yes needs WORKER=N"},
		{"ui-e2e whose day database is the dev database", nil, []string{"ui-e2e", "E2E_DB=wt", "DEV_DB=wt_day"}, "E2E_DB's day database cannot be 'wt_day'"},
		{"ui-e2e with the day server on the household's", nil, []string{"ui-e2e", "E2E_ADDR=127.0.0.1:7680"}, "on a household port"},
	}
	for _, c := range cases {
		for _, mode := range []string{"", "-k", "-j4", "-o worker-guard", "-i"} {
			t.Run(c.name+"/"+mode, func(t *testing.T) {
				t.Parallel()
				args := append(strings.Fields(mode), c.args...)
				if mode == "-i" && slices.Contains(c.env, "WORKER=7") {
					return // make refuses -i under WORKER before any recipe
				}
				out, err := runMake(t, c.env, args...)
				if err == nil || !strings.Contains(out, c.want) {
					t.Fatalf("make -n %v with %v was not refused with %q: %v\n%s", args, c.env, c.want, err, out)
				}
			})
		}
	}
}

// TestNamedDayStopsTheDevClock: DEV_NOW stops a worker's server and seed at
// that day, in the seed household's zone whatever the season, and anything
// else is refused before it reaches a shell. The report keeps its own day.
func TestNamedDayStopsTheDevClock(t *testing.T) {
	t.Parallel()
	worker := []string{"WORKER=7"}
	cases := []struct {
		name    string
		env     []string
		args    []string
		want    string // in the output; a refusal when refused is true
		refused bool
	}{
		{"dev in winter", worker, []string{"dev", "DEV_NOW=2027-01-03T09:00"}, "APP_ENV=dev CLOCK_FIXED=2027-01-03T09:00:00-06:00 ", false},
		{"backend in summer", worker, []string{"dev-backend", "DEV_NOW=2027-07-04T09:00"}, "APP_ENV=dev CLOCK_FIXED=2027-07-04T09:00:00-05:00 ", false},
		{"run", worker, []string{"run", "DEV_NOW=2027-01-03T09:00"}, "CLOCK_FIXED=2027-01-03T09:00:00-06:00 ", false},
		{"seed", worker, []string{"seed", "DEV_NOW=2027-01-03T09:00"}, "CLOCK_FIXED=2027-01-03T09:00:00-06:00 ", false},
		{"report keeps the layout day", worker, []string{"ui-layout-report", "DEV_NOW=2027-01-03T09:00"}, "APP_ENV=dev CLOCK_FIXED=2026-12-14T07:30:00-06:00 go run", false},
		{"dev without WORKER", nil, []string{"dev", "DEV_NOW=2027-01-03T09:00"}, "DEV_NOW needs WORKER=N", true},
		{"backend without WORKER", nil, []string{"dev-backend", "DEV_NOW=2027-01-03T09:00"}, "DEV_NOW needs WORKER=N", true},
		{"run without WORKER", nil, []string{"run", "DEV_NOW=2027-01-03T09:00"}, "DEV_NOW needs WORKER=N", true},
		{"seed without WORKER, opted in", nil, []string{"seed", "DEV_NOW=2027-01-03T09:00", "HOUSEHOLD_OK=yes"}, "DEV_NOW needs WORKER=N", true},
		{"from the environment", []string{"DEV_NOW=2027-01-03T09:00"}, []string{"run"}, "DEV_NOW needs WORKER=N", true},
		{"the household's database", worker, []string{"seed", "DEV_NOW=2027-01-03T09:00", "DEV_DB=homedashboard"}, "the household's database", true},
		{"with the layout day", worker, []string{"run", "DEV_NOW=2027-01-03T09:00", "LAYOUT_DAY=yes"}, "not both", true},
		{"no time", worker, []string{"run", "DEV_NOW=2027-01-03"}, "DEV_NOW must be", true},
		{"two words", worker, []string{"run", "DEV_NOW=2027-01-03T09:00 x"}, "DEV_NOW must be", true},
		{"a quote", worker, []string{"run", "DEV_NOW=2027-01-03T09:00';id;'"}, "DEV_NOW must be", true},
		{"no such day", worker, []string{"run", "DEV_NOW=2027-02-30T09:00"}, "DEV_NOW must be", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, tc.env, tc.args...)
			if (err != nil) != tc.refused || !strings.Contains(out, tc.want) {
				t.Fatalf("make %v: refused %v, want %v and %q\n%s", tc.args, err != nil, tc.refused, tc.want, out)
			}
		})
	}
}
