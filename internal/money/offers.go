package money

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/money/ynab"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The keys of what Money offers as goals, and of the fields a parent picks.
const (
	offerBalance  = ID + ".balance"
	offerSpending = ID + ".spending"

	fieldAccount    = "account"
	fieldCategories = "categories"
	fieldGroup      = "group"
)

// ID is Money's module id.
const ID = "money"

// money is the unit of both offers: dollars with two decimals, a cent a step.
var money = home.GoalUnit{Kind: "money", Label: "$", Decimals: 2, Step: quantity.Quantity(10)}

// GoalOffers are the numbers Money keeps that can become goals: an account's
// balance, and what went out of some categories. Money imports nothing of
// Goals and names none of its tables. Both answer real amounts from Money's
// own tables, so both are for parents only and lock a goal made from them to
// parents: no live read or goal of theirs reaches a child or the wall
// (docs/money/README.md, sections 1 and 8).
func (s *Service) GoalOffers() []home.GoalOffer {
	return []home.GoalOffer{{
		Output: home.Output{
			Key:          offerBalance,
			Label:        "An account's balance",
			Blurb:        "Save up in an account, or pay one down.",
			Kind:         home.OutputNumber,
			For:          []string{home.GoalForHousehold},
			Fields:       []home.GoalField{{Key: fieldAccount, Label: "Account", Kind: home.GoalFieldOne, Required: true, Choices: s.accountChoices}},
			Reveals:      revealsAccount,
			ParentsOnly:  true,
			Goal:         home.OutputGoalLocked,
			Integrations: []string{ynab.Key},
			Open:         openBudget,
			Check:        s.checkBalance,
			Since:        s.keptSince,
			Number: home.Number{
				Shape:     home.GoalShapeLevel,
				Aggregate: home.GoalLatest,
				Unit:      money,
				Read:      s.readBalance,
				Now:       s.nowBalance,
			},
		},
		Hand: home.GoalHandNone,
	}, {
		Output: home.Output{
			Key:   offerSpending,
			Label: "Spending in some categories",
			Blurb: "Keep what goes out under a limit, by week or by month.",
			Kind:  home.OutputNumber,
			For:   []string{home.GoalForHousehold},
			Fields: []home.GoalField{
				{Key: fieldCategories, Label: "Categories", Kind: home.GoalFieldMany, Choices: s.categoryChoices},
				{Key: fieldGroup, Label: "Group", Kind: home.GoalFieldOne, Choices: s.groupChoices},
			},
			Reveals:      s.revealsSpending,
			ParentsOnly:  true,
			Goal:         home.OutputGoalLocked,
			Integrations: []string{ynab.Key},
			Open:         openBudget,
			Check:        s.checkSpending,
			Since:        s.keptSince,
			Number: home.Number{
				Shape:    home.GoalShapeTotal,
				Counting: home.GoalCountSum,
				Unit:     money,
				Read:     s.readSpending,
				DayWords: &dayWords,
			},
		},
		Direction: home.GoalAtMost,
		Frames:    []string{home.GoalFrameRepeating},
		Periods:   []string{home.GoalPeriodWeek, home.GoalPeriodMonth},
		Hand:      home.GoalHandNone,
		Suggest:   s.suggestSpending,
	}}
}

// revealsAccount is the account that was picked, as accountChoices asks
// about it.
func revealsAccount(_ context.Context, picked home.GoalPicked, _ int64) ([][]string, error) {
	chains := make([][]string, 0, len(picked[fieldAccount]))
	for _, ref := range picked[fieldAccount] {
		chains = append(chains, []string{accountThing(ref), accountsThing})
	}
	return chains, nil
}

// revealsSpending is each category and the group that were picked, as
// categoryChoices and groupChoices ask about them. A category no longer in
// the budget is named in the budget alone; it is not one of Money's things,
// so the platform answers no for it.
func (s *Service) revealsSpending(ctx context.Context, picked home.GoalPicked, _ int64) ([][]string, error) {
	chains := [][]string{}
	if refs := picked[fieldCategories]; len(refs) > 0 {
		categories, err := listCategoryNames(ctx, s.deps.DB)
		if err != nil {
			return nil, fmt.Errorf("money: reveals spending: %w", err)
		}
		for _, ref := range refs {
			chain := []string{categoryThing(ref), budgetThing}
			for i := range categories {
				if categories[i].Ref == ref {
					chain = categories[i].chain()
					break
				}
			}
			chains = append(chains, chain)
		}
	}
	for _, ref := range picked[fieldGroup] {
		chains = append(chains, []string{groupThing(ref), budgetThing})
	}
	return chains, nil
}

// openBudget is where the budget is kept up: the budget app's front address,
// with no deep link.
func openBudget(home.GoalPicked) (label, url string) {
	return "Open in YNAB", "https://app.ynab.com"
}

// keptSince is the oldest day a transaction is kept for: the first day of the
// month a year before this one. When the ledger has never been read whole,
// it is today, as there is nothing yet to read back.
func (s *Service) keptSince(ctx context.Context, _ home.GoalPicked) (dates.Date, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return dates.Date{}, fmt.Errorf("money: offer since: %w", err)
	}
	read, err := ledgerReadWhole(ctx, s.deps.DB)
	if err != nil {
		return dates.Date{}, fmt.Errorf("money: offer since: %w", err)
	}
	if !read {
		return local.Today, nil
	}
	return local.Today.MonthStart().AddMonths(-monthsKept), nil
}

// accountChoices lists the accounts that are open and that the reader may
// see. A choice carries no balance.
func (s *Service) accountChoices(ctx context.Context) ([]home.GoalChoice, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("money: account choices: %w", err)
	}
	accounts, err := listAccounts(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("money: account choices: %w", err)
	}
	out := []home.GoalChoice{}
	for i := range accounts {
		a := &accounts[i]
		if a.Closed || !sight.Can(false, accountThing(a.Ref), accountsThing) {
			continue
		}
		group := "Held"
		if a.Kind.IsOwed() {
			group = "Owed"
		}
		out = append(out, home.GoalChoice{Value: a.Ref, Label: a.Name, Group: group, Thing: accountThing(a.Ref)})
	}
	return out, nil
}

// checkBalance says whether the account that was picked is still there and
// open. Exactly one account must be picked.
func (s *Service) checkBalance(ctx context.Context, picked home.GoalPicked) (home.GoalSourceState, error) {
	if len(picked[fieldAccount]) != 1 {
		return home.GoalSourceState{}, kit.Invalid("Pick one account.")
	}
	read, err := ledgerReadWhole(ctx, s.deps.DB)
	if err != nil {
		return home.GoalSourceState{}, fmt.Errorf("money: check balance: %w", err)
	}
	if !read {
		return home.GoalSourceState{}, kit.Refuse("The budget has not been read yet. Try again after the next sync.")
	}
	a, err := s.pickedAccount(ctx, picked)
	if err != nil {
		return home.GoalSourceState{}, err
	}
	if a == nil {
		return home.GoalSourceState{State: home.GoalSourceMissing, Detail: "The account is closed or no longer in the budget."}, nil
	}
	return home.GoalSourceState{State: home.GoalSourceOK}, nil
}

// pickedAccount is the open account that was picked, or nil when it is
// closed or gone.
func (s *Service) pickedAccount(ctx context.Context, picked home.GoalPicked) (*account, error) {
	if len(picked[fieldAccount]) != 1 {
		return nil, nil
	}
	a, err := getAccount(ctx, s.deps.DB, picked[fieldAccount][0])
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("money: picked account: %w", err)
	}
	if a.Closed {
		return nil, nil
	}
	return &a, nil
}

// readBalance answers the balance at the end of each day asked for: today's
// balance less everything that happened after that day. A day is answered
// whether or not anything happened on it, so the first day of a goal always
// has a value. It answers from the day Since gives up to today.
func (s *Service) readBalance(ctx context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
	if ask.To.Sub(ask.From) >= home.GoalAskMaxDays {
		return home.GoalAnswer{}, fmt.Errorf("money: read balance: range too long")
	}
	a, err := s.pickedAccount(ctx, ask.Picked)
	if err != nil {
		return home.GoalAnswer{}, err
	}
	if a == nil {
		return home.GoalAnswer{State: home.GoalSourceState{
			State: home.GoalSourceMissing, Detail: "The account is closed or no longer in the budget.",
		}}, nil
	}
	answer := home.GoalAnswer{State: home.GoalSourceState{State: home.GoalSourceOK}}
	if answer.AsOf, err = s.goalAsOf(ctx); err != nil {
		return home.GoalAnswer{}, fmt.Errorf("money: read balance: %w", err)
	}
	answer.AsOfFrom = budgetApp
	if !slices.Contains(ask.People, 0) {
		return answer, nil
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return home.GoalAnswer{}, fmt.Errorf("money: read balance: %w", err)
	}
	from, to := ask.From, ask.To
	if to.After(local.Today) {
		to = local.Today
	}
	if oldest, err := s.keptSince(ctx, ask.Picked); err != nil {
		return home.GoalAnswer{}, err
	} else if from.Before(oldest) {
		from = oldest
	}
	if from.After(to) {
		return answer, nil
	}
	after, err := listAccountDayTotals(ctx, s.deps.DB, a.Ref, from.AddDays(1))
	if err != nil {
		return home.GoalAnswer{}, fmt.Errorf("money: read balance: %w", err)
	}
	// Work back from the end of the range: what happened after a day is what
	// happened after the next day, and on it.
	later := int64(0)
	for _, d := range after {
		if d.On.After(to) {
			later += d.AmountMilli
		}
	}
	level := a.BalanceMilli - later
	byDay := map[dates.Date]int64{}
	for _, d := range after {
		byDay[d.On] = d.AmountMilli
	}
	readings := make([]home.GoalReading, 0, to.Sub(from)+1)
	for day := to; !day.Before(from); day = day.AddDays(-1) {
		value := level
		if a.Kind.IsOwed() {
			value = -level
		}
		readings = append(readings, home.GoalReading{Ref: "day:" + day.String(), On: day, Value: quantity.Quantity(value)})
		level -= byDay[day]
	}
	slices.Reverse(readings)
	answer.Readings = readings
	return answer, nil
}

// nowBalance is the picked account's balance as it stands, for a tile. It
// is stale while the budget app is not answering, as of the last time it
// did. The platform lets only a parent ask (the output is ParentsOnly); the
// balance is never answered to anyone else, whatever a parent has shown.
func (s *Service) nowBalance(ctx context.Context, ask home.NowAsk) (home.NowAnswer, error) {
	a, err := s.pickedAccount(ctx, ask.Picked)
	if err != nil {
		return home.NowAnswer{}, err
	}
	if a == nil {
		return home.NowAnswer{}, kit.Refuse("The account is closed or no longer in the budget.")
	}
	asOf, failing, err := s.lastRead(ctx)
	if err != nil {
		return home.NowAnswer{}, fmt.Errorf("money: now balance: %w", err)
	}
	value := a.BalanceMilli
	if a.Kind.IsOwed() {
		value = -value
	}
	standing := home.NowOK
	if failing {
		standing = home.NowStale
	}
	return home.NowAnswer{Name: a.Name, Value: quantity.Quantity(value), Standing: standing, AsOf: asOf}, nil
}

// categoryChoices lists the categories of the latest month kept that the
// budget does not hide and that the reader may see, under their groups.
func (s *Service) categoryChoices(ctx context.Context) ([]home.GoalChoice, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("money: category choices: %w", err)
	}
	categories, err := listCategoryNames(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("money: category choices: %w", err)
	}
	out := []home.GoalChoice{}
	for i := range categories {
		c := &categories[i]
		if !sight.Can(false, c.chain()...) {
			continue
		}
		out = append(out, home.GoalChoice{Value: c.Ref, Label: c.Name, Group: c.Group, Thing: categoryThing(c.Ref)})
	}
	return out, nil
}

// groupChoices lists the groups, by the budget's own id for each, that the
// reader may see. A group whose categories have no id for it yet is left
// out until the next read fills it.
func (s *Service) groupChoices(ctx context.Context) ([]home.GoalChoice, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("money: group choices: %w", err)
	}
	categories, err := listCategoryNames(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("money: group choices: %w", err)
	}
	out := []home.GoalChoice{}
	listed := map[string]bool{}
	for i := range categories {
		c := &categories[i]
		if c.GroupRef == "" || listed[c.GroupRef] || !sight.Can(false, groupThing(c.GroupRef), budgetThing) {
			continue
		}
		listed[c.GroupRef] = true
		out = append(out, home.GoalChoice{Value: c.GroupRef, Label: c.Group, Thing: groupThing(c.GroupRef)})
	}
	return out, nil
}

// checkSpending says whether what was picked is still in the budget. Exactly
// one of the categories or the group must be picked.
func (s *Service) checkSpending(ctx context.Context, picked home.GoalPicked) (home.GoalSourceState, error) {
	read, err := ledgerReadWhole(ctx, s.deps.DB)
	if err != nil {
		return home.GoalSourceState{}, fmt.Errorf("money: check spending: %w", err)
	}
	if !read {
		return home.GoalSourceState{}, kit.Refuse("The budget has not been read yet. Try again after the next sync.")
	}
	return s.spendingState(ctx, picked)
}

// spendingState is what is left of what was picked, as the budget has it.
func (s *Service) spendingState(ctx context.Context, picked home.GoalPicked) (home.GoalSourceState, error) {
	cats, groups := picked[fieldCategories], picked[fieldGroup]
	if (len(cats) == 0) == (len(groups) == 0) || len(groups) > 1 {
		return home.GoalSourceState{}, kit.Invalid("Pick some categories or one group.")
	}
	kept, keptGroups, err := listKeptRefs(ctx, s.deps.DB)
	if err != nil {
		return home.GoalSourceState{}, fmt.Errorf("money: check spending: %w", err)
	}
	if len(groups) == 1 {
		if keptGroups[groups[0]] {
			return home.GoalSourceState{State: home.GoalSourceOK}, nil
		}
		return home.GoalSourceState{State: home.GoalSourceMissing, Detail: "None of what was picked is in the budget any more."}, nil
	}
	gone := 0
	for _, ref := range cats {
		if !kept[ref] {
			gone++
		}
	}
	switch {
	case gone == 0:
		return home.GoalSourceState{State: home.GoalSourceOK}, nil
	case gone == len(cats):
		return home.GoalSourceState{State: home.GoalSourceMissing, Detail: "None of what was picked is in the budget any more."}, nil
	default:
		return home.GoalSourceState{
			State:  home.GoalSourcePartial,
			Detail: fmt.Sprintf("%d of %d categories is no longer in the budget.", gone, len(cats)),
		}, nil
	}
}

// readSpending answers one reading for each day with something counted in
// the picked categories (or the picked group's, as the budget has them that
// month): money out counts up and a refund counts down. A day, and not a
// transaction, so no payee or purchase crosses.
func (s *Service) readSpending(ctx context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
	if ask.To.Sub(ask.From) >= home.GoalAskMaxDays {
		return home.GoalAnswer{}, fmt.Errorf("money: read spending: range too long")
	}
	state, err := s.spendingState(ctx, ask.Picked)
	if err != nil {
		return home.GoalAnswer{}, fmt.Errorf("money: read spending: %w", err)
	}
	answer := home.GoalAnswer{State: state}
	if answer.AsOf, err = s.goalAsOf(ctx); err != nil {
		return home.GoalAnswer{}, fmt.Errorf("money: read spending: %w", err)
	}
	answer.AsOfFrom = budgetApp
	if state.State == home.GoalSourceMissing || !slices.Contains(ask.People, 0) {
		return answer, nil
	}
	days, err := listSpendingByDay(ctx, s.deps.DB, ask.Picked[fieldCategories], ask.Picked[fieldGroup], ask.From, ask.To)
	if err != nil {
		return home.GoalAnswer{}, fmt.Errorf("money: read spending: %w", err)
	}
	for _, d := range days {
		answer.Readings = append(answer.Readings, home.GoalReading{
			Ref: "day:" + d.On.String(), On: d.On, Value: quantity.Quantity(d.AmountMilli),
		})
	}
	return answer, nil
}

// suggestSpending is the budget's own target for what was picked, to be
// copied once into the form. Only a target to spend each month counts: the
// kind "spend", falling due every month. A pot (balance, balance by, debt),
// a set-aside and a yearly or other sinking target never do. When any picked
// category has no such target, nothing is suggested. The month's own
// percent and spent figure are never read.
func (s *Service) suggestSpending(ctx context.Context, picked home.GoalPicked) (quantity.Quantity, bool, error) {
	cats, groups := picked[fieldCategories], picked[fieldGroup]
	if (len(cats) == 0) == (len(groups) == 0) || len(groups) > 1 {
		return 0, false, nil
	}
	all, err := listTargets(ctx, s.deps.DB)
	if err != nil {
		return 0, false, fmt.Errorf("money: suggest spending: %w", err)
	}
	var sum int64
	found := 0
	for i := range all {
		c := &all[i]
		if len(groups) == 1 && c.GroupRef != groups[0] || len(cats) > 0 && !slices.Contains(cats, c.Ref) {
			continue
		}
		found++
		t := c.Target
		if t.Kind != source.TargetSpend || t.AmountMilli <= 0 || t.IsSinking() {
			return 0, false, nil
		}
		sum += t.AmountMilli
	}
	if found == 0 || (len(cats) > 0 && found != len(cats)) {
		return 0, false, nil
	}
	return quantity.Quantity(sum), true, nil
}

// budgetApp is the budget app's own name, for a parent's sentence about a
// goal whose numbers lag behind.
const budgetApp = "YNAB"

// goalAsOf is when a goal's numbers were last current: while the budget app
// is failing, the last time it answered, the same moment a tile's stale
// number is as of (withFreshness); zero while it answers.
func (s *Service) goalAsOf(ctx context.Context) (time.Time, error) {
	asOf, failing, err := s.lastRead(ctx)
	if err != nil || !failing {
		return time.Time{}, err
	}
	return asOf, nil
}
