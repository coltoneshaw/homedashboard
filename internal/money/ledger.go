package money

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What the Money screens read of the ledger: what is coming and what waits
// for a parent. Both are the thing "Transactions and bills" (ledgerThing),
// the parents' alone until one of them gives it to someone. A reader who
// may not see it is sent none of it, with no member for it at all, and
// told only that there is more for the parents (kit.Sight.Kept): never a
// count of zero or an empty list, which would say nothing is there.

// comingDays is how far ahead "coming up" looks, today included.
const comingDays = 14

type comingOutput struct {
	Body wire.MoneyComing
}

func (s *Service) getComing(ctx context.Context, _ *struct{}) (*comingOutput, error) {
	coming, err := s.coming(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &comingOutput{Body: coming}, nil
}

// coming reads what is scheduled in the next days for whoever is asking.
func (s *Service) coming(ctx context.Context) (wire.MoneyComing, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return wire.MoneyComing{}, fmt.Errorf("money: coming: %w", err)
	}
	until := local.Today.AddDays(comingDays - 1)
	out := wire.MoneyComing{Until: kit.Date(until)}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyComing{}, fmt.Errorf("money: coming: %w", err)
	}
	if !sight.Can(false, ledgerThing) {
		out.IsMoreForParents = sight.Kept()
		return out, nil
	}
	items := []wire.MoneyComingItem{}
	groups, err := categoryGroups(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyComing{}, fmt.Errorf("money: coming: %w", err)
	}
	rows, err := listScheduled(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyComing{}, fmt.Errorf("money: coming: %w", err)
	}
	for i := range rows {
		r := &rows[i]
		// A line of a split is part of its transaction, which is listed.
		if r.ParentRef != "" || r.NextOn.Before(local.Today) || r.NextOn.After(until) {
			continue
		}
		item := wire.MoneyComingItem{
			ID: r.Ref, Payee: r.PayeeName, On: kit.Date(r.NextOn), Category: r.CategoryName, Every: string(r.Every),
			IsIncome: r.AmountMilli > 0,
		}
		// Whoever was given the ledger is told who is paid and when, and
		// not which category of the family's budget it comes out of unless
		// that category is theirs to see: it may be a sibling's, or the
		// parents'. The wall with nobody signed in is held to the same rule.
		// One with no category (pay coming in, a transfer) has none to keep.
		if auth.From(ctx).Parent() {
			item.AmountCents = kit.Ptr(cents(abs64(r.AmountMilli)))
		}
		if r.CategoryRef != "" && !sight.Can(false, chainOf(r.CategoryRef, groups[r.CategoryRef])...) {
			item.Category = ""
		}
		items = append(items, item)
	}
	out.Items = &items
	out.IsMoreForParents = sight.Kept()
	return out, nil
}

type reviewOutput struct {
	Body wire.MoneyReview
}

func (s *Service) getReview(ctx context.Context, _ *struct{}) (*reviewOutput, error) {
	review, err := s.review(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &reviewOutput{Body: review}, nil
}

// review counts what waits for a parent in the budget app, for whoever is
// asking.
func (s *Service) review(ctx context.Context) (wire.MoneyReview, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyReview{}, fmt.Errorf("money: review: %w", err)
	}
	if !sight.Can(false, ledgerThing) {
		return wire.MoneyReview{IsMoreForParents: sight.Kept()}, nil
	}
	counts, err := countWaiting(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyReview{}, fmt.Errorf("money: review: %w", err)
	}
	out := wire.MoneyReview{Unapproved: kit.Ptr(counts.Unapproved), Uncategorized: kit.Ptr(counts.Uncategorized)}
	waits, err := listWaiting(ctx, s.deps.DB, waitingShown)
	if err != nil {
		return wire.MoneyReview{}, fmt.Errorf("money: review: %w", err)
	}
	items := make([]wire.MoneyWaitingItem, 0, len(waits))
	parent := auth.From(ctx).Parent()
	for i := range waits {
		w := &waits[i]
		item := wire.MoneyWaitingItem{ID: w.Ref, Payee: w.Payee, On: kit.Date(w.On), Reason: w.Reason}
		was, err := s.priorAmount(ctx, w)
		if err != nil {
			return wire.MoneyReview{}, fmt.Errorf("money: review: %w", err)
		}
		if was != 0 {
			// The reason is said to every reader; the old amount only to a parent.
			item.Reason = "amountChanged"
			if parent {
				item.PreviousAmountCents = kit.Ptr(cents(was))
			}
		}
		if parent {
			item.AmountCents = kit.Ptr(cents(abs64(w.AmountMilli)))
		}
		items = append(items, item)
	}
	out.Items = &items
	reads, err := listReads(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyReview{}, fmt.Errorf("money: review: %w", err)
	}
	// Every kind is read from the one app and budget; any says which.
	for _, r := range reads {
		for _, app := range s.apps {
			if i := app.Integration(); i.Key == r.App {
				out.App = i.Name
				out.LinkLabel, out.Link = app.Link(r.Budget)
			}
		}
		break
	}
	return out, nil
}

// categoryGroups maps each category to the group it is in, for the chain
// kit.Sees is asked about.
func categoryGroups(ctx context.Context, q store.Querier) (map[string]string, error) {
	categories, err := listCategoryNames(ctx, q)
	if err != nil {
		return nil, err
	}
	groups := make(map[string]string, len(categories))
	for i := range categories {
		groups[categories[i].Ref] = categories[i].GroupRef
	}
	return groups, nil
}

// waitingShown is how many waiting transactions a tile is sent.
const waitingShown = 5

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

// A bill repeats when the payee's last two payments out were between
// billGapMin and billGapMax days apart, and this one comes as far after the
// last: a grocery shop, paid every few days, never says it went up.
const (
	billGapMin = 20
	billGapMax = 45
)

// priorAmount is what the payee's last payment out was, in milli and
// positive, when the payee is a bill whose amount this one changes: it waits
// only for approval, goes out, and differs by a cent or more from the last.
// Otherwise it is 0.
func (s *Service) priorAmount(ctx context.Context, w *waits) (int64, error) {
	if w.Reason != "unapproved" || w.AmountMilli >= 0 || w.PayeeRef == "" {
		return 0, nil
	}
	before, err := listEarlierPayments(ctx, s.deps.DB, w.PayeeRef, w.On)
	if err != nil {
		return 0, err
	}
	if len(before) < 2 {
		return 0, nil
	}
	gap := func(later, sooner dates.Date) bool {
		days := later.Sub(sooner)
		return days >= billGapMin && days <= billGapMax
	}
	if !gap(w.On, before[0].On) || !gap(before[0].On, before[1].On) {
		return 0, nil
	}
	if cents(before[0].AmountMilli) == cents(w.AmountMilli) {
		return 0, nil
	}
	return abs64(before[0].AmountMilli), nil
}
