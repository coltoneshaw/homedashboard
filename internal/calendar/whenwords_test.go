package calendar

import (
	"testing"
	"time"
)

func TestWhenWordsSayTheSpanAndTheStart(t *testing.T) {
	t.Parallel()
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	at := func(day, hour, minute int) time.Time { return time.Date(2026, 12, day, hour, minute, 0, 0, chicago) }
	for _, tc := range []struct {
		name       string
		start, end time.Time
		allDay     bool
		span, from string
	}{
		{"timed", at(15, 17, 0), at(15, 18, 30), false, "5:00 to 6:30", "5:00"},
		{"all day", at(18, 0, 0), at(20, 0, 0), true, "All day", "All day"},
		{"across midnight", at(15, 22, 30), at(16, 1, 15), false, "10:30 to 1:15", "10:30"},
		{"in the household's zone", at(15, 9, 5).UTC().In(chicago), at(15, 10, 0), false, "9:05 to 10:00", "9:05"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			span, from := whenWords(tc.start, tc.end, tc.allDay)
			if span != tc.span || from != tc.from {
				t.Fatalf("whenWords = %q, %q; want %q, %q", span, from, tc.span, tc.from)
			}
		})
	}
}
