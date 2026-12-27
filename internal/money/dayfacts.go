package money

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// dayWords are Money's words for the facts under its day squares, on the
// budget's Spending tile and on a spending output read by day.
var dayWords = home.DayWords{
	Weekday: func(weekdays string) string { return weekdays + " cost the most" },
	Less:    "Quieter than last week",
	More:    "Busier than last week",
	Same:    "Same as last week",
	Biggest: func(day string) string { return "Biggest: " + day },
}

// spendingFacts are the facts of the month's spending so far, worked out
// from each day's share of the busiest day and never from an amount, so a
// reader who is sent only shares is told nothing more by them.
func spendingFacts(spending []wire.MoneyDay, month dates.Date) []wire.OutputFact {
	days := make([]home.DayValue, 0, len(spending))
	for _, d := range spending {
		days = append(days, home.DayValue{On: month.AddDays(d.Day - 1), Value: quantity.Whole(int64(d.Percent))})
	}
	return kit.DayFacts(days, &dayWords)
}
