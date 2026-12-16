package money

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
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

// potGoals are the budget app's targets that build towards something: a
// balance to reach, a balance to reach by a date, a debt to pay down. The
// others are money to be spent in the month, which is a limit.
var potGoals = []string{"TB", "TBD", "DEBT"}

// Routes are the module's endpoints.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("get-money-budget", http.MethodGet, "/money/budget",
		"This month's budget, as shares", "Money", auth.CapWall,
		kit.Describe("Each category as how much of its limit is used, or how far along its target is, with the "+
			"same for each month of the year that is kept. Never an amount. A reader is sent only the categories a "+
			"parent has said they may see (Admin, Visibility): the parents all of them, a child theirs, and a screen "+
			"with nobody signed in only what is for everyone.")), s.getBudget)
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
		Categories: []wire.MoneyCategory{},
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyBudget{}, fmt.Errorf("money: budget: %w", err)
	}
	rows, err := listShownCategories(ctx, s.deps.DB, this.AddMonths(-monthsKept))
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
	}
	return out, nil
}

// kind says whether a category is a pot being filled or a limit to stay
// under.
func (c *category) kind() string {
	if slices.Contains(potGoals, c.GoalType) {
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
		return c.GoalPercent, c.GoalTargetMilli > 0 || c.GoalPercent > 0
	}
	if c.BudgetedMilli <= 0 {
		return 0, false
	}
	// Money that came back (a refund) is not less than nothing used.
	spent := max(c.SpentMilli, 0)
	return int(min((spent*100+c.BudgetedMilli/2)/c.BudgetedMilli, mostPercent)), true
}
