package home

import (
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// daysFrom is a window from its first day, one value a day, in whole units.
func daysFrom(first string, values ...int64) []DayValue {
	from := dates.MustParse(first)
	out := make([]DayValue, len(values))
	for i, v := range values {
		out[i] = DayValue{On: from.AddDays(i), Value: quantity.Whole(v)}
	}
	return out
}

func TestDayFacts(t *testing.T) {
	t.Parallel()
	// 2027-03-01 is a Monday.
	fourteen := func(first, second int64) []int64 {
		v := make([]int64, 14)
		v[0], v[7] = first, second
		return v
	}
	for _, c := range []struct {
		name  string
		days  []DayValue
		words *DayWords
		want  []DayFact
	}{
		{"no days", nil, nil, []DayFact{}},
		{"a month with nothing in it so far", daysFrom("2027-03-01", 0, 0, 0, 0, 0), nil, []DayFact{}},
		{
			"nothing in it for two weeks: the weeks are the same",
			daysFrom("2027-03-01", make([]int64, 14)...), nil,
			[]DayFact{{DayFactWeek, "Same as last week"}},
		},
		{
			"one day", daysFrom("2027-03-01", 0, 0, 4), nil,
			[]DayFact{{DayFactWeekday, "Most on Wednesdays"}, {DayFactBiggest, "Top day: Wed 3"}},
		},
		{
			"a tie between weekdays goes to the earlier in the week, the biggest day to the earlier in the window",
			daysFrom("2027-03-01", 0, 0, 0, 0, 0, 0, 5, 5), nil,
			[]DayFact{{DayFactWeekday, "Most on Mondays"}, {DayFactBiggest, "Top day: Sun 7"}},
		},
		{
			"a weekday wins on its days together, not its biggest day",
			daysFrom("2027-03-01", 3, 0, 5, 0, 0, 0, 0, 3), nil,
			[]DayFact{{DayFactWeekday, "Most on Mondays"}, {DayFactBiggest, "Top day: Wed 3"}},
		},
		{
			"thirteen days: no week yet", daysFrom("2027-03-01", fourteen(6, 2)[:13]...), nil,
			[]DayFact{{DayFactWeekday, "Most on Mondays"}, {DayFactBiggest, "Top day: Mon 1"}},
		},
		{
			"fourteen days, less this week", daysFrom("2027-03-01", fourteen(6, 2)...), nil,
			[]DayFact{{DayFactWeekday, "Most on Mondays"}, {DayFactWeek, "Less than last week"}, {DayFactBiggest, "Top day: Mon 1"}},
		},
		{
			"fourteen days, more this week", daysFrom("2027-03-01", fourteen(2, 6)...), nil,
			[]DayFact{{DayFactWeekday, "Most on Mondays"}, {DayFactWeek, "More than last week"}, {DayFactBiggest, "Top day: Mon 8"}},
		},
		{
			"fourteen days, the same", daysFrom("2027-03-01", fourteen(3, 3)...), nil,
			[]DayFact{{DayFactWeekday, "Most on Mondays"}, {DayFactWeek, "Same as last week"}, {DayFactBiggest, "Top day: Mon 1"}},
		},
		{
			"only the last fourteen days are weighed",
			daysFrom("2027-03-01", append([]int64{9, 0, 0, 0, 0, 0}, fourteen(1, 2)...)...), nil,
			[]DayFact{{DayFactWeekday, "Most on Mondays"}, {DayFactWeek, "More than last week"}, {DayFactBiggest, "Top day: Mon 1"}},
		},
		{
			"a week that crosses the month names the day of its own month",
			daysFrom("2027-03-29", 1, 0, 0, 0, 2), nil,
			[]DayFact{{DayFactWeekday, "Most on Fridays"}, {DayFactBiggest, "Top day: Fri 2"}},
		},
		{
			"a module's own words", daysFrom("2027-03-01", fourteen(6, 2)...),
			&DayWords{
				Weekday: func(w string) string { return w + "!" }, Less: "less", More: "more", Same: "same",
				Biggest: func(d string) string { return "on " + d },
			},
			[]DayFact{{DayFactWeekday, "Mondays!"}, {DayFactWeek, "less"}, {DayFactBiggest, "on Mon 1"}},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := DayFactsOf(c.days).Say(c.words); !slices.Equal(got, c.want) {
				t.Errorf("facts %v, want %v", got, c.want)
			}
		})
	}
}

func TestDayWordsMustSayEveryFact(t *testing.T) {
	t.Parallel()
	o := Output{Number: Number{Shape: GoalShapeTotal, Unit: GoalUnit{Kind: "distance", Step: quantity.Whole(1)}}}
	if fault := numberFault(&o); fault != "" {
		t.Fatalf("no day words: %s", fault)
	}
	o.DayWords = &DayWords{Weekday: DefaultDayWords.Weekday, Less: "less", More: "more", Same: "same"}
	if fault := numberFault(&o); fault == "" {
		t.Error("day words with no line for the biggest day were taken")
	}
}
