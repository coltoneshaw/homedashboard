package money

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What the Money screens read of the ledger: what is coming and what waits
// for a parent. Both are the thing "Transactions and bills" (ledgerThing),
// the parents' alone until one of them gives it to someone. A reader who
// may not see it is sent nothing, never a refusal that says there is
// something to see.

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
	out := wire.MoneyComing{Until: kit.Date(until), Items: []wire.MoneyComingItem{}}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyComing{}, fmt.Errorf("money: coming: %w", err)
	}
	if !sight.Can(false, ledgerThing) {
		return out, nil
	}
	kid := auth.From(ctx).Kid()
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
		// A child a parent gave the ledger to is told who is paid and when,
		// and not which category of the family's budget it comes out of:
		// that may be a sibling's, or the parents'.
		if kid {
			item.Category = ""
		}
		out.Items = append(out.Items, item)
	}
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
		return wire.MoneyReview{}, nil
	}
	counts, err := countWaiting(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyReview{}, fmt.Errorf("money: review: %w", err)
	}
	out := wire.MoneyReview{Unapproved: counts.Unapproved, Uncategorized: counts.Uncategorized}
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
