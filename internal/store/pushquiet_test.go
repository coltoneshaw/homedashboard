package store_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

func TestPushQuietHolds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, from, to, at string
		want               bool
	}{
		{"off", "", "", "23:00", false},
		{"in the night", "22:00", "06:00", "23:00", true},
		{"after midnight", "22:00", "06:00", "05:59", true},
		{"its first minute", "22:00", "06:00", "22:00", true},
		{"its last minute is not in it", "22:00", "06:00", "06:00", false},
		{"before the night", "22:00", "06:00", "21:59", false},
		{"in a nap", "13:00", "15:00", "14:00", true},
		{"after a nap", "13:00", "15:00", "15:00", false},
		{"before a nap", "13:00", "15:00", "12:59", false},
		{"no length", "13:00", "13:00", "13:00", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			parse := func(s string) *dates.TimeOfDay {
				if s == "" {
					return nil
				}
				at, err := dates.ParseTimeOfDay(s)
				if err != nil {
					t.Fatal(err)
				}
				return &at
			}
			q := store.PushQuiet{From: parse(tc.from), To: parse(tc.to)}
			if got := q.Holds(*parse(tc.at)); got != tc.want {
				t.Fatalf("holds %s: %t, want %t", tc.at, got, tc.want)
			}
		})
	}
}
