package fitness

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

func TestOnPace(t *testing.T) {
	t.Parallel()
	week := dates.MustParse("2026-12-14")
	for _, tc := range []struct {
		name          string
		planned, done int
		today         dates.Date
		want          bool
	}{
		{"nothing planned is a rest week", 0, 0, week, false},
		{"nothing done on Monday is behind", 3, 0, week, false},
		{"two of three by Thursday", 3, 2, week.AddDays(3), true},
		{"one of three by Thursday", 3, 1, week.AddDays(3), false},
		{"all of three on Sunday", 3, 3, week.AddDays(6), true},
		{"two of three on Sunday", 3, 2, week.AddDays(6), false},
		{"a week that is over asks for all of it", 3, 2, week.AddDays(7), false},
		{"a week that is over, all done", 3, 3, week.AddDays(20), true},
		{"a week that has not begun asks for none", 3, 0, week.AddDays(-1), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := onPace(tc.planned, tc.done, week, tc.today); got != tc.want {
				t.Errorf("onPace(%d, %d) = %v, want %v", tc.planned, tc.done, got, tc.want)
			}
		})
	}
}

func TestPaceSeconds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ miles, seconds, want int }{
		{100, 600, 600}, {300, 2700, 900}, {310, 2790, 900}, {50, 301, 602}, {301, 2760, 917},
	} {
		if got := paceSeconds(tc.miles, tc.seconds); got != tc.want {
			t.Errorf("paceSeconds(%d, %d) = %d, want %d", tc.miles, tc.seconds, got, tc.want)
		}
	}
}
