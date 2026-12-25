package buildtest

import (
	"os"
	"path/filepath"
	"regexp"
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
