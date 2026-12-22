package money

import (
	"cmp"
	"context"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The shapes of the month a wall tile draws: spending day by day, savings
// over time, and where the month's money went. Each is a share of something
// (the busiest day, the highest month, the month's spending), with the
// amounts beside it for a parent alone, and each is over the categories its reader may see and no others.

// dailySpending is each day of the month up to today as a share of the
// busiest day. spent are the limits the reader sees, by the budget's id.
func (s *Service) dailySpending(ctx context.Context, this, today dates.Date, spent map[string]bool, amounts bool) ([]wire.MoneyDay, error) {
	rows, err := listSpent(ctx, s.deps.DB, this, this.AddMonths(1))
	if err != nil {
		return nil, err
	}
	perDay := make([]int64, today.Day+1)
	var busiest int64
	for i := range rows {
		r := &rows[i]
		if !spent[r.CategoryRef] || r.On.Day > today.Day {
			continue
		}
		perDay[r.On.Day] -= r.AmountMilli
		busiest = max(busiest, perDay[r.On.Day])
	}
	out := make([]wire.MoneyDay, 0, today.Day)
	for day := 1; day <= today.Day; day++ {
		d := wire.MoneyDay{Day: day}
		if busiest > 0 && perDay[day] > 0 {
			d.Percent = int(max((perDay[day]*100+busiest/2)/busiest, 1))
			d.Level = int(min((perDay[day]*4+busiest-1)/busiest, 4))
		}
		if amounts {
			d.SpentCents = kit.Ptr(cents(max(perDay[day], 0)))
		}
		out = append(out, d)
	}
	return out, nil
}

// savingsOverTime adds the pots the reader sees at the end of each month
// kept, as a share of the highest of those months and of their targets.
func savingsOverTime(rows []category, shown map[string]bool, this dates.Date, amounts bool) []wire.MoneySavings {
	type tally struct{ held, target int64 }
	months := map[dates.Date]*tally{}
	for i := range rows {
		c := &rows[i]
		if c.kind() != kindPot || !shown[c.Ref] || c.Month.After(this) {
			continue
		}
		t := months[c.Month]
		if t == nil {
			t = &tally{}
			months[c.Month] = t
		}
		t.held += max(c.BalanceMilli, 0)
		t.target += max(c.TargetMilli, 0)
	}
	var highest int64
	for _, t := range months {
		highest = max(highest, t.held)
	}
	out := make([]wire.MoneySavings, 0, len(months))
	for _, m := range slices.SortedFunc(mapKeys(months), dates.Date.Compare) {
		t := months[m]
		p := wire.MoneySavings{Month: kit.Date(m)}
		if highest > 0 {
			p.OfHighest = int((t.held*100 + highest/2) / highest)
		}
		if t.target > 0 {
			of := int(min((t.held*100+t.target/2)/t.target, 100))
			p.OfTarget = &of
		}
		if amounts {
			p.SavedCents = kit.Ptr(cents(t.held))
			if t.target > 0 {
				p.TargetCents = kit.Ptr(cents(t.target))
			}
		}
		out = append(out, p)
	}
	return out
}

func mapKeys[V any](m map[dates.Date]V) func(yield func(dates.Date) bool) {
	return func(yield func(dates.Date) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// wentShares is each limit the reader sees as a share of what those limits
// spent this month, whole numbers that add up to 100 (the largest remainder
// settles the odd ones), the biggest first.
func wentShares(rows []category, seen map[string]bool, this dates.Date) []wire.MoneyWentShare {
	type part struct {
		c     *category
		whole int
		rest  int64
	}
	var parts []part
	var total int64
	for i := range rows {
		c := &rows[i]
		if c.Month != this || !seen[c.Ref] || c.SpentMilli <= 0 {
			continue
		}
		parts = append(parts, part{c: c})
		total += c.SpentMilli
	}
	if total == 0 {
		return []wire.MoneyWentShare{}
	}
	left := 100
	for i := range parts {
		parts[i].whole = int(parts[i].c.SpentMilli * 100 / total)
		parts[i].rest = parts[i].c.SpentMilli * 100 % total
		left -= parts[i].whole
	}
	byRest := slices.SortedStableFunc(slices.Values(parts), func(a, b part) int { return cmp.Compare(b.rest, a.rest) })
	extra := map[string]int{}
	for _, p := range byRest[:left] {
		extra[p.c.Ref] = 1
	}
	out := []wire.MoneyWentShare{}
	for _, p := range parts {
		if pc := p.whole + extra[p.c.Ref]; pc > 0 {
			out = append(out, wire.MoneyWentShare{ID: categoryThing(p.c.Ref), Name: p.c.Name, Percent: pc})
		}
	}
	slices.SortStableFunc(out, func(a, b wire.MoneyWentShare) int { return cmp.Compare(b.Percent, a.Percent) })
	return out
}
