package money

import (
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Money in against money out: what went out of every category in a month
// (hidden ones too) as a share of what came in, as the budget app counts
// it. It is its own thing (flowThing), the parents' alone until one of them
// gives it to someone, and only a parent is ever sent the amounts.

// flow is money in and out for this month and each month kept before it,
// the oldest first.
func (s *Service) flow(ctx context.Context, this dates.Date, amounts bool) (*wire.MoneyFlow, error) {
	from := this.AddMonths(-monthsKept)
	in, err := listIncome(ctx, s.deps.DB, from)
	if err != nil {
		return nil, fmt.Errorf("money: flow: %w", err)
	}
	out, err := listMonthsSpent(ctx, s.deps.DB, from)
	if err != nil {
		return nil, fmt.Errorf("money: flow: %w", err)
	}
	return flowOf(in, out, this, amounts), nil
}

// flowOf puts the months of income and spending together. A month with
// income and no category, or categories and no income, still counts: what
// is not there is nothing.
func flowOf(in []income, out []monthSpent, this dates.Date, amounts bool) *wire.MoneyFlow {
	type both struct{ in, out int64 }
	byMonth := map[dates.Date]*both{}
	var months []dates.Date
	at := func(m dates.Date) *both {
		if byMonth[m] == nil {
			byMonth[m] = &both{}
			months = append(months, m)
		}
		return byMonth[m]
	}
	for _, i := range in {
		at(i.Month).in = i.IncomeMilli
	}
	for _, o := range out {
		at(o.Month).out = o.SpentMilli
	}
	slices.SortFunc(months, dates.Date.Compare)
	flow := &wire.MoneyFlow{Months: []wire.MoneyFlowMonth{}}
	for _, m := range months {
		if m.After(this) {
			continue
		}
		b := byMonth[m]
		percent, ok := outOfIn(b.in, b.out)
		if !ok {
			continue
		}
		month := wire.MoneyFlowMonth{Month: kit.Date(m), InOutPercent: percent}
		if amounts {
			month.InCents, month.OutCents = kit.Ptr(cents(max(b.in, 0))), kit.Ptr(cents(max(b.out, 0)))
		}
		flow.Months = append(flow.Months, month)
		if m == this {
			flow.InOutPercent = kit.Ptr(percent)
			flow.InCents, flow.OutCents = month.InCents, month.OutCents
		}
	}
	return flow
}

// outOfIn is money out as a share of money in. Money back (more refunds
// than spending) is nothing out, and money out with nothing in is the most
// a share is said to be. False when nothing came in and nothing went out.
func outOfIn(in, out int64) (int, bool) {
	in, out = max(in, 0), max(out, 0)
	switch {
	case in == 0 && out == 0:
		return 0, false
	case in == 0:
		return mostPercent, true
	default:
		return int(min((out*100+in/2)/in, mostPercent)), true
	}
}
