package money

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What the Money screens read. Everything here is a share of something
// (percent of a limit used, percent of the way to a target), and only a
// parent is also sent the amounts behind it (auth.Principal.Parent: the PIN
// at the wall, the proxy, or an admin token). Every answer is first cut down
// to what its reader may see.

// The kinds of category a screen is sent.
const (
	kindLimit = "limit"
	kindPot   = "pot"
)

// mostPercent is the most a share is ever said to be: a category spent ten
// times over says no more than one spent twenty times over.
const mostPercent = 999

// Routes are the module's endpoints.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("get-money-budget", http.MethodGet, "/money/budget",
		"This month's budget, as shares", "Money", auth.CapWall,
		kit.Describe("Each category as how much of its limit is used, or how far along its target is, with the "+
			"same for each month of the year that is kept. Amounts, in whole cents, only to a parent. A reader is sent only the categories a "+
			"parent has said they may see (Admin, Visibility): the parents all of them, a child what is for everyone and what names them, and a screen "+
			"with nobody signed in only what is for everyone. isMoreForParents says a category was left out for this "+
			"reader. Money in against money out (flow) is its own thing, Money in and out: sent only to a reader a parent has given it, "+
			"and its amounts only to a parent.")), s.getBudget)
	huma.Register(api, kit.Op("get-money-coming", http.MethodGet, "/money/coming",
		"What is scheduled in the next two weeks", "Money", auth.CapWall,
		kit.Describe("Each scheduled transaction that comes in the next fourteen days, by who is paid and when, "+
			"soonest first, with the amount to a parent alone. Sent only to a reader a parent has given Transactions and bills "+
			"(Admin, Visibility); anyone else is sent no items at all and isMoreForParents.")), s.getComing)
	huma.Register(api, kit.Op("get-money-review", http.MethodGet, "/money/review",
		"What waits for a parent in the budget app", "Money", auth.CapWall,
		kit.Describe("How many transactions wait to be approved and how many have no category, with where to open "+
			"the budget, and the newest few with why each waits (the amount to a parent alone). Sent only to a reader a parent has given Transactions and bills; anyone else "+
			"is sent no counts at all and isMoreForParents.")), s.getReview)
	huma.Register(api, kit.Op("get-money-accounts", http.MethodGet, "/money/accounts",
		"The budget's open accounts", "Money", auth.CapWall,
		kit.Describe("Each open account by name and kind, and whether it is money owed. A reader is sent only the accounts a "+
			"parent has given them (Admin, Visibility; closed until then), with isMoreForParents when one was left out. "+
			"The balance, in whole cents, only to a parent. An account number is never sent.")), s.getAccounts)
	s.kindRoutes(api)
	s.categoryRoutes(api)
	s.kidRoutes(api)
	s.checkinRoutes(api)
}

type accountsOutput struct {
	Body wire.MoneyAccounts
}

func (s *Service) getAccounts(ctx context.Context, _ *struct{}) (*accountsOutput, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("money: accounts: %w", err))
	}
	rows, err := listAccounts(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("money: accounts: %w", err))
	}
	amounts := auth.From(ctx).Parent()
	out := wire.MoneyAccounts{Accounts: []wire.MoneyAccount{}}
	for i := range rows {
		a := &rows[i]
		if a.Closed {
			continue
		}
		if !sight.Can(false, accountThing(a.Ref), accountsThing) {
			out.IsMoreForParents = true
			continue
		}
		item := wire.MoneyAccount{Ref: a.Ref, Name: a.Name, Kind: string(a.Kind), IsOwed: a.Kind.IsOwed(), OnBudget: a.OnBudget}
		if amounts {
			item.BalanceCents = kit.Ptr(cents(a.BalanceMilli))
		}
		out.Accounts = append(out.Accounts, item)
	}
	return &accountsOutput{Body: out}, nil
}

type budgetOutput struct {
	Body wire.MoneyBudget
}

func (s *Service) getBudget(ctx context.Context, _ *struct{}) (*budgetOutput, error) {
	budget, err := s.budget(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &budgetOutput{Body: budget}, nil
}

// budget reads this month's budget for whoever is asking.
func (s *Service) budget(ctx context.Context) (wire.MoneyBudget, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return wire.MoneyBudget{}, fmt.Errorf("money: budget: %w", err)
	}
	this := local.Today.MonthStart()
	days := local.Today.DaysInMonth()
	out := wire.MoneyBudget{
		Month: kit.Date(this), Day: local.Today.Day, Days: days, Gone: local.Today.Day * 100 / days,
		Categories: []wire.MoneyCategory{}, Groups: []wire.MoneyGroup{},
		Spending: []wire.MoneyDay{}, Savings: []wire.MoneySavings{}, Went: []wire.MoneyWentShare{},
		Goals: []wire.MoneyGoal{}, BiggestDays: []wire.MoneyBigDay{},
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyBudget{}, fmt.Errorf("money: budget: %w", err)
	}
	// Only a parent is sent amounts. For anyone else they are never put
	// into the answer, so they are not in its JSON to be found.
	amounts := auth.From(ctx).Parent()
	rows, err := listShownCategories(ctx, s.deps.DB, this.AddMonths(-monthsKept))
	if err != nil {
		return wire.MoneyBudget{}, fmt.Errorf("money: budget: %w", err)
	}
	chosen, err := listCategoryKinds(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyBudget{}, fmt.Errorf("money: budget: %w", err)
	}
	for i := range rows {
		rows[i].Chosen = chosen[rows[i].Ref]
	}
	// seen are the limits this reader is sent this month, by the budget's id.
	seen := map[string]bool{}
	// names are those limits' names, for what a day's money went on.
	names := map[string]string{}
	// shown are all the categories this reader is sent, limits and pots.
	shown := map[string]bool{}
	// groups are the groups this reader may see, by the budget's id, of the
	// categories they are sent. A category given on its own, in a group
	// that is still the parents', is sent under the whole budget: no group
	// name and no row for the group.
	groups := map[string]bool{}
	// The year of each category, by the budget's id for it: the rows come
	// oldest month first.
	year := map[string][]wire.MoneyMonth{}
	for i := range rows {
		c := &rows[i]
		if percent, ok := c.share(); ok && !c.Month.After(this) {
			year[c.Ref] = append(year[c.Ref], wire.MoneyMonth{Month: kit.Date(c.Month), Percent: percent})
		}
	}
	for i := range rows {
		c := &rows[i]
		if c.Month != this {
			continue
		}
		percent, ok := c.share()
		// Every category is the parents' alone until one of them says. A
		// reader is sent what Can says: what is for everyone and, for a
		// child, what names them. The wall is sent no less than that.
		chain := chainOf(c.Ref, c.GroupRef)
		if !ok || !sight.Can(false, chain...) {
			continue
		}
		shown[c.Ref] = true
		if _, asked := groups[c.GroupRef]; !asked && c.GroupRef != "" {
			groups[c.GroupRef] = sight.Can(false, groupThing(c.GroupRef), budgetThing)
		}
		category := wire.MoneyCategory{
			ID: categoryThing(c.Ref), Name: c.Name, Kind: c.kind(), Percent: percent, Months: year[c.Ref],
		}
		if groups[c.GroupRef] {
			category.Group = c.Group
		}
		if amounts {
			category.Amounts = c.amounts()
		}
		out.Categories = append(out.Categories, category)
		if c.kind() == kindLimit {
			seen[c.Ref] = true
			names[c.Ref] = c.Name
		}
	}
	out.Groups, out.Total = together(rows, seen, groups, this, amounts)
	out.PerDayCents = perDay(out.Total, local.Today.Day, days)
	// A pot is shown for every month it was kept, so its history is judged
	// by this month's sight of it.
	out.Savings = savingsOverTime(rows, shown, this, amounts)
	out.Went = wentShares(rows, seen, this)
	out.Goals = savingGoals(rows, shown, this, amounts)
	if out.Spending, out.BiggestDays, err = s.dailySpending(ctx, this, local.Today, names, amounts); err != nil {
		return wire.MoneyBudget{}, fmt.Errorf("money: budget: %w", err)
	}
	out.SpendingFacts = spendingFacts(out.Spending, this)
	// Whether a category was kept back, read after the last question about
	// one. Money in and out is not asked yet: its absence says it is not
	// this reader's, and asking first would tell every child there is
	// more, even of a budget with nothing in it.
	out.IsMoreForParents = sight.Kept()
	// A reader who may not see money in and out is sent no flow at all,
	// not an empty one that says there is something to see.
	if sight.Can(false, flowThing) {
		if out.Flow, err = s.flow(ctx, this, amounts); err != nil {
			return wire.MoneyBudget{}, fmt.Errorf("money: budget: %w", err)
		}
	}
	return out, nil
}

// sum is several limits' money, added up.
//
// Added up, a limit brings this month's money only: what was spent, and of
// what is left, no more than was set aside this month. A fund saved up over
// many months (for Christmas, or a yearly bill) is spending money only once
// it is spent: counted whole, it would make the month look untouched. What
// went over counts whole, since it comes off what else is left.
type sum struct{ spent, left int64 }

func (t *sum) add(c *category) {
	t.spent += max(c.SpentMilli, 0)
	if c.BalanceMilli < 0 {
		t.left += c.BalanceMilli
		return
	}
	t.left += min(c.BalanceMilli, max(c.BudgetedMilli, 0))
}

// used is how much of a limit is used this month, as a share of what there
// was to spend: what is still available and what has been spent this month,
// which is the money that was there whether it was set aside this month or
// carried over from before. 100 is exactly used up, more is over (there is
// less than nothing left), and a limit with nothing to spend and nothing
// spent has no share. Money that came back (a refund) is not less than
// nothing used. Only a limit with something left is under 100, so rounding
// never calls one over that is not, or used up while money is left.
func used(spent, balance int64) (int, bool) {
	spent = max(spent, 0)
	there := spent + balance
	switch {
	case balance < 0 && there <= 0:
		return mostPercent, true
	case balance < 0:
		return int(min(max((spent*100+there/2)/there, 101), mostPercent)), true
	case balance == 0 && spent == 0:
		return 0, false
	case balance == 0:
		return 100, true
	default:
		return int(min((spent*100+there/2)/there, 99)), true
	}
}

// together takes the limits a reader sees (seen, by the budget's id) group by
// group and all at once, for this month and each month kept before it.
// Only those limits are added: a group a reader sees one category of is
// that category, and nothing of the rest of the group reaches them. A group
// the reader may not see (shownGroups, by the budget's id) has no row: its
// limits count only in the whole.
func together(rows []category, seen, shownGroups map[string]bool, this dates.Date, amounts bool) (groups []wire.MoneyGroup, total *wire.MoneyGroup) {
	type tally struct {
		name   string
		months map[dates.Date]*sum
	}
	byGroup := map[string]*tally{}
	var order []string
	all := &tally{name: "The whole budget", months: map[dates.Date]*sum{}}
	for i := range rows {
		c := &rows[i]
		if _, ok := c.share(); !ok || !seen[c.Ref] || c.kind() != kindLimit || c.Month.After(this) {
			continue
		}
		g, ok := byGroup[c.GroupRef]
		if !ok {
			g = &tally{months: map[dates.Date]*sum{}}
			byGroup[c.GroupRef] = g
			order = append(order, c.GroupRef)
		}
		for _, t := range []*tally{g, all} {
			if t.months[c.Month] == nil {
				t.months[c.Month] = &sum{}
			}
			t.months[c.Month].add(c)
		}
		if c.Month == this {
			g.name = cmp.Or(c.Group, "No group")
		}
	}
	shareOf := func(id string, t *tally) (wire.MoneyGroup, bool) {
		now, ok := t.months[this]
		if !ok {
			return wire.MoneyGroup{}, false
		}
		percent, ok := used(now.spent, now.left)
		if !ok {
			return wire.MoneyGroup{}, false
		}
		g := wire.MoneyGroup{ID: id, Name: t.name, Percent: percent, Months: []wire.MoneyMonth{}}
		if amounts {
			g.Amounts = &wire.MoneySpend{SpentCents: cents(max(now.spent, 0)), LimitCents: cents(max(max(now.spent, 0)+now.left, 0))}
		}
		months := slices.SortedFunc(maps.Keys(t.months), dates.Date.Compare)
		for _, m := range months {
			if p, ok := used(t.months[m].spent, t.months[m].left); ok {
				g.Months = append(g.Months, wire.MoneyMonth{Month: kit.Date(m), Percent: p})
			}
		}
		return g, true
	}
	groups = []wire.MoneyGroup{}
	for _, ref := range order {
		// A category the app keeps in no group, or in one the reader may
		// not see, counts only in the whole.
		if ref == "" || !shownGroups[ref] {
			continue
		}
		if g, ok := shareOf(groupThing(ref), byGroup[ref]); ok {
			groups = append(groups, g)
		}
	}
	if whole, ok := shareOf(budgetThing, all); ok {
		total = &whole
	}
	return groups, total
}

// kind says whether a category is a pot being filled or a limit to stay
// under.
//
// A pot builds up: a savings or debt target, or a sinking fund (a spending
// target that falls due less often than every month). What a parent has
// said a category is comes before what its target makes it.
func (c *category) kind() string {
	switch {
	case c.Chosen == chosenBuilding:
		return kindPot
	case c.Chosen == chosenSpending:
		return kindLimit
	case c.TargetKind.IsPot(), c.target().IsSinking():
		return kindPot
	default:
		return kindLimit
	}
}

// cents is an amount the budget app keeps in thousandths, in whole cents.
func cents(milli int64) int64 {
	if milli < 0 {
		return -((-milli + 5) / 10)
	}
	return (milli + 5) / 10
}

// amounts is the category in money, for a parent: what a limit has spent
// and had to spend (the two its share is worked out from), or what a pot
// holds and aims for.
func (c *category) amounts() *wire.MoneyAmounts {
	if c.kind() == kindPot {
		a := &wire.MoneyAmounts{SavedCents: kit.Ptr(cents(c.BalanceMilli))}
		if c.TargetMilli > 0 {
			a.TargetCents = kit.Ptr(cents(c.TargetMilli))
		}
		return a
	}
	spent := max(c.SpentMilli, 0)
	return &wire.MoneyAmounts{
		SpentCents: kit.Ptr(cents(spent)),
		LimitCents: kit.Ptr(cents(max(spent+c.BalanceMilli, 0))),
	}
}

// target is the row's target as the budget app gave it.
func (c *category) target() source.Target {
	return source.Target{Kind: c.TargetKind, AmountMilli: c.TargetMilli, Percent: c.TargetPercent, EveryMonths: c.TargetEvery}
}

// share is the one number a screen is sent about a category in a month: how
// far along a pot is, as the budget app works it out, or how much of what
// there was to spend this month has been spent (used). False for a category with neither, which
// has nothing to show.
func (c *category) share() (int, bool) {
	if c.kind() == kindPot {
		return c.TargetPercent, c.TargetMilli > 0 || c.TargetPercent > 0
	}
	return used(c.SpentMilli, c.BalanceMilli)
}

// perDay is what the limits have left shared over the days still to come:
// today is not counted, so on the last day it is all of what is left. A
// budget overspent has none left. Nothing for a reader with no amounts.
func perDay(total *wire.MoneyGroup, day, days int) *int64 {
	if total == nil || total.Amounts == nil {
		return nil
	}
	left := max(total.Amounts.LimitCents-total.Amounts.SpentCents, 0)
	return kit.Ptr(left / int64(max(days-day, 1)))
}
