package money

import (
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The Spending tile's facts read as the screen wrote them in budgetFacts.ts
// (dearestWeekday, againstLastWeek, biggestDay), word for word.
func TestTheSpendingFactsReadAsTheScreenSaidThem(t *testing.T) {
	t.Parallel()
	march := dates.MustParse("2027-03-01") // a Monday
	// month is the shares of the days so far, the 1st first.
	month := func(percents ...int) []wire.MoneyDay {
		out := make([]wire.MoneyDay, len(percents))
		for i, p := range percents {
			out[i] = wire.MoneyDay{Day: i + 1, Percent: p}
		}
		return out
	}
	weeks := func(first, second int) []int {
		v := make([]int, 14)
		v[0], v[7] = first, second
		return v
	}
	for _, c := range []struct {
		name string
		days []wire.MoneyDay
		want []wire.OutputFact
	}{
		{"no spending yet on the 5th", month(0, 0, 0, 0, 0), nil},
		{"no spending on the 14th: only the week", month(make([]int, 14)...), []wire.OutputFact{{Label: home.DayFactWeek, Words: "Same as last week"}}},
		{"one day", month(0, 0, 100), []wire.OutputFact{
			{Label: home.DayFactWeekday, Words: "Wednesdays cost the most"},
			{Label: home.DayFactBiggest, Words: "Biggest: Wed 3"},
		}},
		{"two days at the top: the first is the biggest, and Monday wins a tie with Sunday", month(0, 0, 0, 0, 0, 0, 100, 100), []wire.OutputFact{
			{Label: home.DayFactWeekday, Words: "Mondays cost the most"},
			{Label: home.DayFactBiggest, Words: "Biggest: Sun 7"},
		}},
		{"the 13th: no week yet", month(weeks(100, 40)[:13]...), []wire.OutputFact{
			{Label: home.DayFactWeekday, Words: "Mondays cost the most"},
			{Label: home.DayFactBiggest, Words: "Biggest: Mon 1"},
		}},
		{"quieter", month(weeks(100, 40)...), []wire.OutputFact{
			{Label: home.DayFactWeekday, Words: "Mondays cost the most"},
			{Label: home.DayFactWeek, Words: "Quieter than last week"},
			{Label: home.DayFactBiggest, Words: "Biggest: Mon 1"},
		}},
		{"busier", month(weeks(40, 100)...), []wire.OutputFact{
			{Label: home.DayFactWeekday, Words: "Mondays cost the most"},
			{Label: home.DayFactWeek, Words: "Busier than last week"},
			{Label: home.DayFactBiggest, Words: "Biggest: Mon 8"},
		}},
		{"the same", month(weeks(100, 100)...), []wire.OutputFact{
			{Label: home.DayFactWeekday, Words: "Mondays cost the most"},
			{Label: home.DayFactWeek, Words: "Same as last week"},
			{Label: home.DayFactBiggest, Words: "Biggest: Mon 1"},
		}},
		{"the 20th weighs the 7th to the 13th against the 14th to the 20th", month(append([]int{100, 0, 0, 0, 0, 0}, weeks(10, 20)...)...), []wire.OutputFact{
			{Label: home.DayFactWeekday, Words: "Mondays cost the most"},
			{Label: home.DayFactWeek, Words: "Busier than last week"},
			{Label: home.DayFactBiggest, Words: "Biggest: Mon 1"},
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := spendingFacts(c.days, march); !slices.Equal(got, c.want) {
				t.Errorf("facts %v, want %v", got, c.want)
			}
		})
	}
}
