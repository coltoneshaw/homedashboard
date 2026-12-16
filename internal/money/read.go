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
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What the Money screens read. Everything here is a share of something
// (percent of a limit used, percent of the way to a target) and never an
// amount, and every answer is first cut down to what its reader may see.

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
			"same for each month of the year that is kept. Never an amount. A reader is sent only the categories a "+
			"parent has said they may see (Admin, Visibility): the parents all of them, a child theirs, and a screen "+
			"with nobody signed in only what is for everyone.")), s.getBudget)
	huma.Register(api, kit.Op("get-money-coming", http.MethodGet, "/money/coming",
		"What is scheduled in the next two weeks", "Money", auth.CapWall,
		kit.Describe("Each scheduled transaction that comes in the next fourteen days, by who is paid and when, "+
			"soonest first. Never an amount. Sent only to a reader a parent has given Transactions and bills "+
			"(Admin, Visibility); anyone else is sent nothing.")), s.getComing)
	huma.Register(api, kit.Op("get-money-review", http.MethodGet, "/money/review",
		"What waits for a parent in the budget app", "Money", auth.CapWall,
		kit.Describe("How many transactions wait to be approved and how many have no category, with where to open "+
			"the budget. Counts only. Sent only to a reader a parent has given Transactions and bills; anyone else "+
			"is sent zeros.")), s.getReview)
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
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyBudget{}, fmt.Errorf("money: budget: %w", err)
	}
	rows, err := listShownCategories(ctx, s.deps.DB, this.AddMonths(-monthsKept))
	// seen are the limits this reader is sent this month, by the budget's id.
	seen := map[string]bool{}
	if err != nil {
		return wire.MoneyBudget{}, fmt.Errorf("money: budget: %w", err)
	}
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
		// Every category is the parents' alone until one of them says.
		if !ok || !sight.Can(false, chainOf(c.Ref, c.GroupRef)...) {
			continue
		}
		out.Categories = append(out.Categories, wire.MoneyCategory{
			ID: categoryThing(c.Ref), Name: c.Name, Group: c.Group, Kind: c.kind(), Percent: percent, Months: year[c.Ref],
		})
		if c.kind() == kindLimit {
			seen[c.Ref] = true
		}
	}
	out.Groups, out.Total = together(rows, seen, this)
	return out, nil
}

// sum is several limits' money, added up.
type sum struct{ budgeted, spent int64 }

func (t *sum) add(c *category) {
	t.budgeted += c.BudgetedMilli
	t.spent += max(c.SpentMilli, 0)
}

// percent is how much of the sum is used, as a share.
func (t *sum) percent() int {
	return int(min((t.spent*100+t.budgeted/2)/t.budgeted, mostPercent))
}

// together takes the limits a reader sees (seen, by the budget's id) group by
// group and all at once, for this month and each month kept before it.
// Only those limits are added: a group a reader sees one category of is
// that category, and nothing of the rest of the group reaches them.
func together(rows []category, seen map[string]bool, this dates.Date) (groups []wire.MoneyGroup, total *wire.MoneyGroup) {
	type tally struct {
		name   string
		months map[dates.Date]*sum
	}
	byGroup := map[string]*tally{}
	var order []string
	all := &tally{name: "The whole budget", months: map[dates.Date]*sum{}}
	for i := range rows {
		c := &rows[i]
		if !seen[c.Ref] || c.kind() != kindLimit || c.BudgetedMilli <= 0 || c.Month.After(this) {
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
		g := wire.MoneyGroup{ID: id, Name: t.name, Percent: now.percent(), Months: []wire.MoneyMonth{}}
		months := slices.SortedFunc(maps.Keys(t.months), dates.Date.Compare)
		for _, m := range months {
			g.Months = append(g.Months, wire.MoneyMonth{Month: kit.Date(m), Percent: t.months[m].percent()})
		}
		return g, true
	}
	groups = []wire.MoneyGroup{}
	for _, ref := range order {
		// A category the app keeps in no group counts only in the whole.
		if ref == "" {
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
func (c *category) kind() string {
	if c.TargetKind.IsPot() {
		return kindPot
	}
	return kindLimit
}

// share is the one number a screen is sent about a category in a month: how
// far along a pot is, as the budget app works it out, or how much of what
// was set aside has been spent. False for a category with neither, which
// has nothing to show.
func (c *category) share() (int, bool) {
	if c.kind() == kindPot {
		return c.TargetPercent, c.TargetMilli > 0 || c.TargetPercent > 0
	}
	if c.BudgetedMilli <= 0 {
		return 0, false
	}
	// Money that came back (a refund) is not less than nothing used.
	spent := max(c.SpentMilli, 0)
	return int(min((spent*100+c.BudgetedMilli/2)/c.BudgetedMilli, mostPercent)), true
}
