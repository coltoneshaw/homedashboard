package money

import (
	"context"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What a child's Money screen reads. Which category is whose comes from what
// a parent has already kept under Admin, Visibility: the spending category
// given to the child (a rule that names them) is their spending money, the
// building-up category given to them is their saving goal, and a building-up
// category shown to everyone is a goal the family shares. Everything is a
// share, a count or a word; never an amount.

// kidSix is how many months the goal's climb and streak look back, this
// month included.
const kidSix = 6

// kidRoutes are the endpoints a child's Money screen reads.
func (s *Service) kidRoutes(api huma.API) {
	huma.Register(api, kit.Op("get-money-kid", http.MethodGet, "/money/kid",
		"A child's own goal and spending money, as shares", "Money", auth.CapWall,
		kit.Describe("The saving goal and the spending money a parent gave the child who is asking, and the "+
			"goals the family shares, as percentages, counts and words. Never an amount. Only a child signed in "+
			"as themselves (on their own phone, or with their PIN at the wall) is answered; a wall with nobody "+
			"signed in, a parent and a token are refused. A child with no goal or no spending category is sent "+
			"an answer without it.")), s.getKid)
}

type kidOutput struct {
	Body wire.MoneyKid
}

// The thing of the Money page, and of a child's own screen under it. The
// modules list declares the second (Page.KidName); a test holds the two equal.
const (
	pageThing      = "money.page"
	kidScreenThing = "money.page.kid"
)

// getKid answers the child who asks, unless a parent has hidden the page or
// the child's own screen from them.
func (s *Service) getKid(ctx context.Context, _ *struct{}) (*kidOutput, error) {
	if !auth.From(ctx).Kid() {
		return nil, kit.Fail(ctx, s.deps.Log, home.ErrForbidden)
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("money: kid: %w", err))
	}
	// The page's rule is held here, not only left out of GET /modules.
	if !sight.Can(true, kidScreenThing, pageThing) {
		return nil, kit.Fail(ctx, s.deps.Log, home.ErrForbidden)
	}
	out, err := s.kid(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &kidOutput{Body: out}, nil
}

// kid reads the Money screen of the child who is asking.
func (s *Service) kid(ctx context.Context) (wire.MoneyKid, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return wire.MoneyKid{}, fmt.Errorf("money: kid: %w", err)
	}
	today := local.Today
	this := today.MonthStart()
	days := today.DaysInMonth()
	out := wire.MoneyKid{Family: []wire.MoneyKidFamilyGoal{}, Gone: today.Day * 100 / days, DaysLeft: days - today.Day + 1}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyKid{}, fmt.Errorf("money: kid: %w", err)
	}
	rows, err := listShownCategories(ctx, s.deps.DB, this.AddMonths(-monthsKept))
	if err != nil {
		return wire.MoneyKid{}, fmt.Errorf("money: kid: %w", err)
	}
	chosen, err := listCategoryKinds(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyKid{}, fmt.Errorf("money: kid: %w", err)
	}
	history := map[string][]*category{}
	for i := range rows {
		rows[i].Chosen = chosen[rows[i].Ref]
		if !rows[i].Month.After(this) {
			history[rows[i].Ref] = append(history[rows[i].Ref], &rows[i])
		}
	}
	var spendingRef string
	for i := range rows {
		c := &rows[i]
		if c.Month != this {
			continue
		}
		percent, ok := c.share()
		if !ok {
			continue
		}
		chain := chainOf(c.Ref, c.GroupRef)
		switch {
		case sight.Names(chain...) && c.kind() == kindPot && out.Goal == nil:
			out.Goal = kidGoal(c, history[c.Ref], this)
		case sight.Names(chain...) && c.kind() == kindLimit && out.Spending == nil:
			spendingRef = c.Ref
			out.Spending = kidSpending(c, history[c.Ref], this)
		case !sight.Names(chain...) && sight.ForEveryone(chain...) && c.kind() == kindPot:
			percent = min(percent, 100)
			out.Family = append(out.Family, wire.MoneyKidFamilyGoal{
				ID: categoryThing(c.Ref), Name: c.Name, Percent: percent, Words: familyWords(percent),
			})
		}
	}
	if out.Spending != nil {
		if err := s.kidBuys(ctx, out.Spending, spendingRef, today); err != nil {
			return wire.MoneyKid{}, fmt.Errorf("money: kid: %w", err)
		}
	}
	return out, nil
}

// kidGoal is a child's saving goal. Its plan is the month's set-aside: with
// that and a target, the goal is on pace when it has climbed by as much of
// the target as the plan sets aside each month since the first month kept;
// with no plan, it is on pace by definition. It is done by the month that
// the climb so far reaches the target.
func kidGoal(c *category, history []*category, this dates.Date) *wire.MoneyKidGoal {
	percent := min(c.TargetPercent, 100)
	g := &wire.MoneyKidGoal{Name: c.Name, Percent: percent, Climb: []wire.MoneyMonth{}, LastSix: make([]bool, kidSix)}
	var first *category
	byMonth := map[dates.Date]*category{}
	for _, h := range history {
		byMonth[h.Month] = h
		if _, ok := h.share(); ok && first == nil {
			first = h
		}
	}
	for i := range kidSix {
		m := this.AddMonths(i - kidSix + 1)
		h := byMonth[m]
		if h == nil {
			continue
		}
		g.LastSix[i] = h.BudgetedMilli > 0
		if p, ok := h.share(); ok {
			g.Climb = append(g.Climb, wire.MoneyMonth{Month: kit.Date(m), Percent: min(p, 100)})
		}
	}
	for i := kidSix - 1; i >= 0 && g.LastSix[i]; i-- {
		g.Streak++
	}
	g.Pace = percent
	if first != nil {
		months := (this.Year-first.Month.Year)*12 + int(this.Month) - int(first.Month.Month)
		if months > 0 {
			gained := percent - min(first.TargetPercent, 100)
			if c.TargetMilli > 0 && c.BudgetedMilli > 0 {
				plan := int(c.BudgetedMilli * 100 / c.TargetMilli)
				g.Pace = min(min(first.TargetPercent, 100)+plan*months, 100)
			}
			if gained > 0 && percent < 100 {
				left := (100 - percent) * months
				at := this.AddMonths((left + gained - 1) / gained)
				done := kit.Date(at)
				g.DoneBy = &done
			}
		}
	}
	switch {
	case percent >= 100:
		g.Words = "Reached"
	case percent >= g.Pace+5:
		g.Words = "Ahead of plan"
	case percent >= g.Pace-5:
		g.Words = "On track"
	default:
		g.Words = "A little behind"
	}
	return g
}

// kidSpending is a child's spending money this month, and what was left over
// at the end of the months before. The buys are counted apart (kidBuys).
func kidSpending(c *category, history []*category, this dates.Date) *wire.MoneyKidSpending {
	spent, _ := used(c.SpentMilli, c.BalanceMilli)
	left := max(100-spent, 0)
	s := &wire.MoneyKidSpending{Left: left, BuysByDay: make([]int, 7), KeptByMonth: []wire.MoneyMonth{}}
	switch {
	case left >= 50:
		s.Words = "Room to spare"
	case left >= 20:
		s.Words = "Some left"
	case left > 0:
		s.Words = "Nearly gone"
	default:
		s.Words = "All used up"
	}
	for _, h := range history {
		if !h.Month.Before(this) {
			continue
		}
		if p, ok := used(h.SpentMilli, h.BalanceMilli); ok {
			s.KeptByMonth = append(s.KeptByMonth, wire.MoneyMonth{Month: kit.Date(h.Month), Percent: max(100-p, 0)})
		}
	}
	if len(s.KeptByMonth) > kidSix {
		s.KeptByMonth = s.KeptByMonth[len(s.KeptByMonth)-kidSix:]
	}
	return s
}

// kidBuys counts the buys in a category this week, by day, Monday first.
func (s *Service) kidBuys(ctx context.Context, spending *wire.MoneyKidSpending, ref string, today dates.Date) error {
	monday := today.Monday()
	rows, err := listSpent(ctx, s.deps.DB, monday, monday.AddDays(7))
	if err != nil {
		return err
	}
	for i := range rows {
		if rows[i].CategoryRef != ref {
			continue
		}
		if day := rows[i].On.Weekday() - 1; day >= 0 && day < 7 {
			spending.BuysByDay[day]++
			spending.BuysThisWeek++
		}
	}
	return nil
}

// familyWords says how far along a shared goal is, kindly.
func familyWords(percent int) string {
	switch {
	case percent >= 100:
		return "Reached"
	case percent >= 80:
		return "Almost there"
	case percent >= 50:
		return "On track"
	case percent > 0:
		return "Getting there"
	default:
		return "Just starting"
	}
}
