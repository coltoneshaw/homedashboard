package home

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

func TestWindowDays(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, today, window, from, to string
	}{
		{"today", "2027-03-10", WindowToday, "2027-03-10", "2027-03-10"},
		{"a week from Monday, on a Wednesday", "2027-03-10", WindowWeek, "2027-03-08", "2027-03-14"},
		{"a week, on its Monday", "2027-03-08", WindowWeek, "2027-03-08", "2027-03-14"},
		{"a week, on its Sunday", "2027-03-14", WindowWeek, "2027-03-08", "2027-03-14"},
		{"a week that crosses a month", "2027-02-02", WindowWeek, "2027-02-01", "2027-02-07"},
		{"a week that crosses a month and a year", "2027-01-01", WindowWeek, "2026-12-28", "2027-01-03"},
		{"a month", "2027-02-10", WindowMonth, "2027-02-01", "2027-02-28"},
		{"a leap month", "2028-02-10", WindowMonth, "2028-02-01", "2028-02-29"},
		{"a December", "2027-12-31", WindowMonth, "2027-12-01", "2027-12-31"},
		{"a year", "2027-06-15", WindowYear, "2027-01-01", "2027-12-31"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			from, to, err := WindowDays(dates.MustParse(c.today), c.window)
			if err != nil {
				t.Fatal(err)
			}
			if from.String() != c.from || to.String() != c.to {
				t.Errorf("%s: %s to %s, want %s to %s", c.window, from, to, c.from, c.to)
			}
		})
	}
	if _, _, err := WindowDays(dates.MustParse("2027-03-10"), "decade"); err == nil {
		t.Error("an unknown window was accepted")
	}
}

func TestNowOver(t *testing.T) {
	t.Parallel()
	today := dates.MustParse("2027-01-01") // a Friday: its week began on 2026-12-28
	reading := func(on string, v int64) GoalReading {
		d := dates.MustParse(on)
		return GoalReading{Ref: "r:" + on + ":" + string(rune('a'+v)), On: d, Value: quantity.Whole(v)}
	}
	cases := []struct {
		name     string
		counting string
		window   string
		answer   GoalAnswer
		readErr  error
		value    quantity.Quantity
		standing string
		wantErr  bool
		shape    string
		// days are the whole values of the days from the window's first day
		// to today; nil when there are none.
		days []int64
	}{
		{
			name: "a sum over a week that crosses a month, so far", counting: GoalCountSum, window: WindowWeek,
			answer:   GoalAnswer{State: GoalSourceState{State: GoalSourceOK}, Readings: []GoalReading{reading("2026-12-28", 2), reading("2027-01-01", 3), reading("2027-01-03", 4)}},
			value:    quantity.Whole(5),
			standing: NowOK,
			days:     []int64{2, 0, 0, 0, 3},
		},
		{
			name: "two readings on one day add up in that day", counting: GoalCountSum, window: WindowWeek,
			answer:   GoalAnswer{State: GoalSourceState{State: GoalSourceOK}, Readings: []GoalReading{reading("2026-12-29", 1), reading("2026-12-29", 2)}},
			value:    quantity.Whole(3),
			standing: NowOK,
			days:     []int64{0, 3, 0, 0, 0},
		},
		{
			name: "a spend dated later this month is in neither the total nor the days", counting: GoalCountSum, window: WindowMonth,
			answer:   GoalAnswer{State: GoalSourceState{State: GoalSourceOK}, Readings: []GoalReading{reading("2027-01-01", 3), reading("2027-01-20", 50)}},
			value:    quantity.Whole(3),
			standing: NowOK,
			days:     []int64{3},
		},
		{
			name: "a reading outside the window is left out", counting: GoalCountSum, window: WindowToday,
			answer:   GoalAnswer{State: GoalSourceState{State: GoalSourceOK}, Readings: []GoalReading{reading("2026-12-31", 5), reading("2027-01-01", 1)}},
			value:    quantity.Whole(1),
			standing: NowOK,
			days:     []int64{1},
		},
		{
			name: "distinct days, not readings", counting: GoalCountDays, window: WindowWeek,
			answer:   GoalAnswer{State: GoalSourceState{State: GoalSourceOK}, Readings: []GoalReading{reading("2026-12-30", 1), reading("2026-12-30", 2), reading("2027-01-01", 1), reading("2027-01-02", 1)}},
			value:    quantity.Whole(2),
			standing: NowOK,
			days:     []int64{0, 0, 1, 0, 1},
		},
		{
			name: "nothing read is empty, not zero", counting: GoalCountSum, window: WindowYear,
			answer: GoalAnswer{State: GoalSourceState{State: GoalSourceOK}}, standing: NowEmpty,
		},
		{
			name: "what was picked is gone", counting: GoalCountSum, window: WindowYear,
			answer: GoalAnswer{State: GoalSourceState{State: GoalSourceMissing}}, standing: NowEmpty,
		},
		{
			name: "some of what was picked is gone", counting: GoalCountSum, window: WindowYear,
			answer:   GoalAnswer{State: GoalSourceState{State: GoalSourcePartial}, Readings: []GoalReading{reading("2027-01-01", 2)}},
			value:    quantity.Whole(2),
			standing: NowPartial,
			days:     []int64{2},
		},
		{name: "a read that fails", counting: GoalCountSum, window: WindowYear, readErr: errors.New("down"), wantErr: true},
		{
			name: "too many readings", counting: GoalCountSum, window: WindowYear,
			answer:  GoalAnswer{Readings: make([]GoalReading, GoalAnswerMax+1)},
			wantErr: true,
		},
		{name: "an unknown window", counting: GoalCountSum, window: "decade", wantErr: true},
		{name: "a level is not added up", counting: "", window: WindowToday, shape: GoalShapeLevel, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			o := &Output{Key: "pets.walks", Label: "Walks", Number: Number{
				Shape: GoalShapeTotal, Counting: c.counting,
				Read: func(_ context.Context, ask GoalAsk) (GoalAnswer, error) {
					if len(ask.People) != 1 || ask.People[0] != 7 || ask.To.Sub(ask.From) >= GoalAskMaxDays || ask.To.After(today) {
						t.Errorf("the ask was %+v", ask)
					}
					return c.answer, c.readErr
				},
			}}
			if c.shape != "" {
				o.Shape = c.shape
			}
			at := time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)
			got, days, err := nowOver(t.Context(), o, NowAsk{Person: 7}, c.window, today, at)
			if (err != nil) != c.wantErr {
				t.Fatalf("error %v, want error %v", err, c.wantErr)
			}
			if c.wantErr {
				return
			}
			if got.Value != c.value || got.Standing != c.standing || got.Name != "Walks" || !got.AsOf.Equal(at) {
				t.Errorf("got %+v, want value %v standing %s", got, c.value, c.standing)
			}
			from, _, _ := WindowDays(today, c.window)
			gotDays := []int64(nil)
			var sum quantity.Quantity
			for i, d := range days {
				if d.On != from.AddDays(i) {
					t.Errorf("day %d is %s, want %s", i, d.On, from.AddDays(i))
				}
				gotDays = append(gotDays, d.Value.Reveal()/1000)
				sum += d.Value
			}
			if !slices.Equal(gotDays, c.days) {
				t.Errorf("days %v, want %v", gotDays, c.days)
			}
			if days != nil && c.counting == GoalCountSum && sum != got.Value {
				t.Errorf("the days add up to %v, the total is %v", sum, got.Value)
			}
		})
	}
}
