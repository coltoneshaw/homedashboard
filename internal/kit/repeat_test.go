package kit

import (
	"errors"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/dates/repeat"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestRepeatOf(t *testing.T) {
	t.Parallel()
	start := dates.New(2027, 1, 6)
	cases := []struct {
		name     string
		in       *wire.Repeat
		want     *repeat.Rule
		sentence string
	}{
		{"once", nil, nil, ""},
		{
			"every 2 weeks on Mon, Wed until June",
			&wire.Repeat{Every: "week", Interval: 2, Weekdays: 5, EndsOn: "2027-06-30"},
			&repeat.Rule{Every: repeat.Week, Interval: 2, Weekdays: dates.WeekdaysOf(1, 3), EndsOn: dates.New(2027, 6, 30)}, "",
		},
		{
			"the last Friday, 10 times",
			&wire.Repeat{Every: "month", Interval: 1, Nth: -1, Weekday: 5, Count: 10},
			&repeat.Rule{Every: repeat.Month, Interval: 1, Nth: repeat.Last, Weekday: 5, Count: 10}, "",
		},
		{
			"the 15th", &wire.Repeat{Every: "month", Interval: 1, MonthDay: 15},
			&repeat.Rule{Every: repeat.Month, Interval: 1, MonthDay: 15}, "",
		},
		{"weekdays past Sunday", &wire.Repeat{Every: "week", Interval: 1, Weekdays: 300}, nil, "Weekdays are Monday to Sunday."},
		{"weekdays off a week", &wire.Repeat{Every: "day", Interval: 1, Weekdays: 3}, nil, "Only a weekly repeat takes weekdays."},
		{"not a date", &wire.Repeat{Every: "day", Interval: 1, EndsOn: "June"}, nil, "endsOn must be a date, as YYYY-MM-DD"},
		{"ends before it starts", &wire.Repeat{Every: "day", Interval: 1, EndsOn: "2027-01-05"}, nil, "A repeat cannot end before it starts."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, err := RepeatOf(c.in, start)
			if c.sentence != "" {
				var status huma.StatusError
				if !errors.As(err, &status) || status.GetStatus() != http.StatusUnprocessableEntity {
					t.Fatalf("err = %v, want 422", err)
				}
				var model *huma.ErrorModel
				if !errors.As(err, &model) || model.Detail != c.sentence {
					t.Fatalf("err = %v, want %q", err, c.sentence)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if (got == nil) != (c.want == nil) || got != nil && *got != *c.want {
				t.Fatalf("RepeatOf = %+v, want %+v", got, c.want)
			}
			if back := WireRepeat(got); (back == nil) != (c.in == nil) || back != nil && *back != *c.in {
				t.Errorf("WireRepeat = %+v, want %+v", back, c.in)
			}
		})
	}
}
