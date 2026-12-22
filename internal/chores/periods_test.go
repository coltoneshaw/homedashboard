package chores

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

func TestPeriodStart(t *testing.T) {
	t.Parallel()
	tests := []struct {
		cadence, on, want string
	}{
		{"daily", "2026-12-31", "2026-12-31"},
		{"weekly", "2026-12-27", "2026-12-21"}, // a Sunday belongs to the week before
		{"weekly", "2026-12-28", "2026-12-28"}, // the Monday starts it
		{"weekly", "2027-01-01", "2026-12-28"}, // a week across the new year
		{"monthly", "2026-12-31", "2026-12-01"},
		{"monthly", "2027-01-01", "2027-01-01"},
		{"once", "2026-12-31", "2026-12-31"},
	}
	for _, tt := range tests {
		t.Run(tt.cadence+" "+tt.on, func(t *testing.T) {
			t.Parallel()
			got := periodStart(&job{Cadence: tt.cadence}, dates.MustParse(tt.on))
			if got.String() != tt.want {
				t.Fatalf("period = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestDue(t *testing.T) {
	t.Parallel()
	thursday, none := 4, (*int)(nil)
	friday := dates.MustParse("2026-12-18")
	tests := []struct {
		name string
		j    job
		on   string
		want string
	}{
		{"a daily job is today", job{Cadence: "daily"}, "2026-12-16", home.DueToday},
		{"weekly before its day", job{Cadence: "weekly", DueWeekday: &thursday}, "2026-12-16", home.DueLater},
		{"weekly on its day", job{Cadence: "weekly", DueWeekday: &thursday}, "2026-12-17", home.DueToday},
		{"weekly after its day", job{Cadence: "weekly", DueWeekday: &thursday}, "2026-12-18", home.DueLate},
		{"weekly with no day waits", job{Cadence: "weekly", DueWeekday: none}, "2026-12-19", home.DueLater},
		{"weekly with no day on Sunday", job{Cadence: "weekly", DueWeekday: none}, "2026-12-20", home.DueToday},
		{"monthly early", job{Cadence: "monthly"}, "2026-12-24", home.DueMonth},
		{"monthly in its last 7 days", job{Cadence: "monthly"}, "2026-12-25", home.DueToday},
		{"monthly in a short month", job{Cadence: "monthly"}, "2027-02-22", home.DueToday},
		{"monthly just before that", job{Cadence: "monthly"}, "2027-02-21", home.DueMonth},
		{"a one-off before its day", job{Cadence: "once", DueOn: &friday}, "2026-12-17", home.DueLater},
		{"a one-off on its day", job{Cadence: "once", DueOn: &friday}, "2026-12-18", home.DueToday},
		{"a one-off after its day", job{Cadence: "once", DueOn: &friday}, "2026-12-19", home.DueLate},
		{"a one-off with no day", job{Cadence: "once"}, "2026-12-19", home.DueLater},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, _ := due(&tt.j, dates.MustParse(tt.on))
			if got != tt.want {
				t.Fatalf("due = %s, want %s", got, tt.want)
			}
		})
	}
}
