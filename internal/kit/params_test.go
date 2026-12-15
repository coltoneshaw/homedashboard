package kit

import (
	"errors"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

func TestDayRange(t *testing.T) {
	t.Parallel()
	today := dates.New(2026, 12, 14)
	for _, c := range []struct {
		name     string
		in       DayRange
		from, to dates.Date
		status   int
	}{
		{name: "nothing is today", from: today, to: today},
		{name: "one day", in: DayRange{From: "2026-12-20"}, from: dates.New(2026, 12, 20), to: dates.New(2026, 12, 20)},
		{name: "a week", in: DayRange{From: "2026-12-14", To: "2026-12-20"}, from: today, to: dates.New(2026, 12, 20)},
		{name: "to alone runs from today", in: DayRange{To: "2026-12-16"}, from: today, to: dates.New(2026, 12, 16)},
		{name: "not a date", in: DayRange{From: "next week"}, status: http.StatusUnprocessableEntity},
		{name: "February 30", in: DayRange{To: "2027-02-30"}, status: http.StatusUnprocessableEntity},
		{name: "backwards", in: DayRange{From: "2026-12-20", To: "2026-12-14"}, status: http.StatusUnprocessableEntity},
		{name: "too long", in: DayRange{From: "2026-01-01", To: "2028-01-01"}, status: http.StatusUnprocessableEntity},
	} {
		from, to, err := c.in.Dates(today)
		if c.status != 0 {
			var status huma.StatusError
			if !errors.As(err, &status) || status.GetStatus() != c.status {
				t.Errorf("%s: %v, want a %d", c.name, err, c.status)
			}
			continue
		}
		if err != nil || from != c.from || to != c.to {
			t.Errorf("%s: %s to %s, %v; want %s to %s", c.name, from, to, err, c.from, c.to)
		}
	}
}

func TestForPerson(t *testing.T) {
	t.Parallel()
	if _, asked := (ForPerson{}).Person(); asked {
		t.Error("nobody was asked for")
	}
	if id, asked := (ForPerson{PersonID: 3}).Person(); !asked || id != 3 {
		t.Errorf("person 3: %d, %v", id, asked)
	}
}
