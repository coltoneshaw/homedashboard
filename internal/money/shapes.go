package money

import (
	"cmp"
	"context"
	"maps"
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
func (s *Service) dailySpending(ctx context.Context, this, today dates.Date, spent map[string]string, amounts bool) ([]wire.MoneyDay, []wire.MoneyBigDay, error) {
	rows, err := listSpent(ctx, s.deps.DB, this, this.AddMonths(1))
	if err != nil {
		return nil, nil, err
	}
	perDay := make([]int64, today.Day+1)
	byCategory := make([]map[string]int64, today.Day+1)
	var busiest int64
	for i := range rows {
		r := &rows[i]
		if _, ok := spent[r.CategoryRef]; !ok || r.On.Day > today.Day {
			continue
		}
		perDay[r.On.Day] -= r.AmountMilli
		busiest = max(busiest, perDay[r.On.Day])
		if byCategory[r.On.Day] == nil {
			byCategory[r.On.Day] = map[string]int64{}
		}
		byCategory[r.On.Day][r.CategoryRef] -= r.AmountMilli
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
	return out, biggestDays(out, perDay, byCategory, spent, amounts), nil
}

// biggestDays are the five days that cost the most, the biggest first (the
// earlier day first when two cost the same), each with the categories it
// went on, the most spent first and three at most.
func biggestDays(days []wire.MoneyDay, perDay []int64, byCategory []map[string]int64, names map[string]string, amounts bool) []wire.MoneyBigDay {
	var order []int
	for _, d := range days {
		if perDay[d.Day] > 0 {
			order = append(order, d.Day)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(perDay[b], perDay[a]) })
	out := make([]wire.MoneyBigDay, 0, min(len(order), 5))
	for _, day := range order[:min(len(order), 5)] {
		refs := slices.SortedFunc(maps.Keys(byCategory[day]), func(a, b string) int {
			return cmp.Or(cmp.Compare(byCategory[day][b], byCategory[day][a]), cmp.Compare(a, b))
		})
		big := wire.MoneyBigDay{Day: day, Percent: days[day-1].Percent, Categories: []wire.MoneyBigDayCategory{}}
		for _, ref := range refs[:min(len(refs), 3)] {
			big.Categories = append(big.Categories, wire.MoneyBigDayCategory{ID: categoryThing(ref), Name: names[ref]})
		}
		if amounts {
			big.SpentCents = kit.Ptr(cents(perDay[day]))
		}
		out = append(out, big)
	}
	return out
}

// savingsOverTime adds the pots the reader sees at the end of each month
// kept, as a share of the highest of those months and of their targets.
func savingsOverTime(rows []category, shown map[string]bool, this dates.Date, amounts bool) []wire.MoneySavings {
	type tally struct{ held, target, needed int64 }
	// plan is a pot's way to its due date: a straight line from what it held
	// in its first month kept to its target.
	type plan struct {
		start dates.Date
		held  int64
		due   *dates.Date
	}
	plans := map[string]*plan{}
	for i := range rows {
		c := &rows[i]
		if c.kind() != kindPot || !shown[c.Ref] || c.Month.After(this) {
			continue
		}
		p := plans[c.Ref]
		if p == nil {
			p = &plan{start: c.Month, held: max(c.BalanceMilli, 0)}
			plans[c.Ref] = p
		}
		// The latest date the budget gave it is the one it is held to.
		if c.TargetDue != nil {
			p.due = c.TargetDue
		}
	}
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
		if target, p := max(c.TargetMilli, 0), plans[c.Ref]; target > 0 {
			t.needed += neededBy(c.Month, max(c.BalanceMilli, 0), target, p.start, p.held, p.due)
		}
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
			p.NeededOfTarget = kit.Ptr(int(min((t.needed*100+t.target/2)/t.target, 100)))
		}
		if amounts {
			p.SavedCents = kit.Ptr(cents(t.held))
			if t.target > 0 {
				p.TargetCents = kit.Ptr(cents(t.target))
				p.NeededCents = kit.Ptr(cents(t.needed))
			}
		}
		out = append(out, p)
	}
	return out
}

// neededBy is what a pot with a target must hold at the end of a month to
// be on time: a straight line from what it held in its first month kept
// (start, startHeld) to its target in the month it is due. With no date, or
// nothing left to climb, it needs only what it holds.
func neededBy(month dates.Date, held, target int64, start dates.Date, startHeld int64, due *dates.Date) int64 {
	if due == nil || startHeld >= target {
		return held
	}
	span := monthsBetween(start, *due)
	if span <= 0 || !month.Before(*due) {
		return target
	}
	return startHeld + (target-startHeld)*int64(monthsBetween(start, month))/int64(span)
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
// settles the odd ones), the biggest first. Each carries last month's share
// of the same limits, when anything was spent last month.
func wentShares(rows []category, seen map[string]bool, this dates.Date) []wire.MoneyWentShare {
	now := spendShares(rows, seen, this)
	last := spendShares(rows, seen, this.AddMonths(-1))
	lastBy := map[string]int{}
	for _, p := range last {
		lastBy[p.c.Ref] = p.percent
	}
	out := make([]wire.MoneyWentShare, 0, len(now))
	for _, p := range now {
		share := wire.MoneyWentShare{ID: categoryThing(p.c.Ref), Name: p.c.Name, Percent: p.percent}
		if len(last) > 0 {
			share.LastMonthPercent = kit.Ptr(lastBy[p.c.Ref])
		}
		out = append(out, share)
	}
	slices.SortStableFunc(out, func(a, b wire.MoneyWentShare) int { return cmp.Compare(b.Percent, a.Percent) })
	return out
}

// share is a limit's whole-number share of what the limits spent in a month.
type share struct {
	c       *category
	percent int
}

// spendShares is each limit that spent something in a month (the ones in
// seen) as a share of what they spent together: whole numbers that add up
// to 100, the largest remainder settling the odd ones. A limit whose share
// rounds to nothing is left out.
func spendShares(rows []category, seen map[string]bool, month dates.Date) []share {
	type part struct {
		c     *category
		whole int
		rest  int64
	}
	var parts []part
	var total int64
	for i := range rows {
		c := &rows[i]
		if c.Month != month || !seen[c.Ref] || c.SpentMilli <= 0 {
			continue
		}
		parts = append(parts, part{c: c})
		total += c.SpentMilli
	}
	if total == 0 {
		return nil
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
	var out []share
	for _, p := range parts {
		if pc := p.whole + extra[p.c.Ref]; pc > 0 {
			out = append(out, share{c: p.c, percent: pc})
		}
	}
	return out
}

// monthsBetween is how many months later b is than a, both first of the month.
func monthsBetween(a, b dates.Date) int {
	return (b.Year-a.Year)*12 + int(b.Month) - int(a.Month)
}

// maxForecast is the furthest ahead, in months, a goal is said to be done by.
const maxForecast = 240

// savingGoals is each pot with a target that the reader sees, this month,
// with its pace. A month adds the average climb over the months kept (a
// pot's first month kept to this one); the forecast is when that climb
// reaches the target; a month needs what is left over the months to its
// due date. Everything is a share of the target, and money beside it for a
// parent alone.
func savingGoals(rows []category, shown map[string]bool, this dates.Date, amounts bool) []wire.MoneyGoal {
	first := map[string]*category{}
	for i := range rows {
		c := &rows[i]
		if c.kind() != kindPot || !shown[c.Ref] || c.Month.After(this) {
			continue
		}
		if _, ok := first[c.Ref]; !ok {
			first[c.Ref] = c
		}
	}
	out := []wire.MoneyGoal{}
	for i := range rows {
		c := &rows[i]
		if c.Month != this || c.kind() != kindPot || !shown[c.Ref] || c.TargetMilli <= 0 {
			continue
		}
		held, target := max(c.BalanceMilli, 0), c.TargetMilli
		g := wire.MoneyGoal{ID: categoryThing(c.Ref), Name: c.Name, Percent: min(c.TargetPercent, 100)}
		var perMonth int64
		if months := monthsBetween(first[c.Ref].Month, this); months > 0 {
			perMonth = max((held-max(first[c.Ref].BalanceMilli, 0))/int64(months), 0)
		}
		g.AddsPercent = int(min((perMonth*100+target/2)/target, 100))
		if c.TargetDue != nil {
			g.Due = kit.Ptr(kit.Date(*c.TargetDue))
		}
		if held < target && perMonth > 0 {
			if n := (target - held + perMonth - 1) / perMonth; n <= maxForecast {
				at := this.AddMonths(int(n))
				g.Forecast = kit.Ptr(kit.Date(at))
				if c.TargetDue != nil {
					g.LateMonths = kit.Ptr(max(min(monthsBetween(*c.TargetDue, at), maxForecast), -maxForecast))
				}
			}
		}
		var needs int64
		if c.TargetDue != nil && held < target {
			left := int64(max(monthsBetween(this, *c.TargetDue), 1))
			needs = (target - held + left - 1) / left
			g.NeedsPercent = kit.Ptr(int(min((needs*100+target/2)/target, 100)))
		}
		if amounts {
			g.AddsCents = kit.Ptr(cents(perMonth))
			if g.NeedsPercent != nil {
				g.NeedsCents = kit.Ptr(cents(needs))
			}
		}
		out = append(out, g)
	}
	return out
}
