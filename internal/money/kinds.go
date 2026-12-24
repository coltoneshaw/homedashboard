package money

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What a category is: spending money, or money that builds up. A budget
// app's target says it for most (a savings target builds, and so does a
// bill saved for over months); a parent says it for the rest, and what a
// parent says comes first.

// The module's id is its topic; eventKind is what setting a category's kind tells.
const (
	topic     = "money"
	eventKind = topic + ".category.kind"
)

// kindRoutes are the endpoints a parent sorts the categories with.
func (s *Service) kindRoutes(api huma.API) {
	huma.Register(api, kit.Op("list-money-category-kinds", http.MethodGet, "/money/categories",
		"Each category, as spending money or money that builds up", "Money", auth.CapParent,
		kit.Describe("This month's categories that the budget does not hide, in its order, each with what it is on "+
			"the screens, what its target makes it and why, and what a parent chose. Never an amount.")),
		s.listKinds)
	huma.Register(api, kit.Op("set-money-category-kind", http.MethodPut, "/money/categories/{ref}/kind",
		"Say whether a category is spending money or builds up", "Money", auth.CapParent,
		kit.Describe("A category that builds up (a sinking fund, savings) is a pot and is left out of what is left "+
			"to spend. The kind target leaves it to its target again."),
		kit.Tells(eventKind, topic)), s.setKind)
}

type kindsOutput struct {
	Body wire.MoneyCategoryKinds
}

func (s *Service) listKinds(ctx context.Context, _ *struct{}) (*kindsOutput, error) {
	out, err := s.kinds(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &kindsOutput{Body: out}, nil
}

// kinds lists this month's shown categories as a parent sorts them.
func (s *Service) kinds(ctx context.Context) (wire.MoneyCategoryKinds, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return wire.MoneyCategoryKinds{}, fmt.Errorf("money: kinds: %w", err)
	}
	this := local.Today.MonthStart()
	rows, err := listShownCategories(ctx, s.deps.DB, this.AddMonths(-monthsKept))
	if err != nil {
		return wire.MoneyCategoryKinds{}, fmt.Errorf("money: kinds: %w", err)
	}
	chosen, err := listCategoryKinds(ctx, s.deps.DB)
	if err != nil {
		return wire.MoneyCategoryKinds{}, fmt.Errorf("money: kinds: %w", err)
	}
	// The months of each category, by the budget's id for it, the latest
	// first: the rows come oldest month first.
	history := map[string][]*category{}
	for i := range rows {
		c := &rows[i]
		if !c.Month.After(this) {
			history[c.Ref] = append([]*category{c}, history[c.Ref]...)
		}
	}
	out := wire.MoneyCategoryKinds{Categories: []wire.MoneyCategoryKind{}}
	for i := range rows {
		c := &rows[i]
		if c.Month != this {
			continue
		}
		byTarget := sortOf(c.kind())
		c.Chosen = chosen[c.Ref]
		quiet := quietMonths(history[c.Ref], this)
		out.Categories = append(out.Categories, wire.MoneyCategoryKind{
			ID: categoryThing(c.Ref), Name: c.Name, Group: c.Group, Is: sortOf(c.kind()),
			ByTarget: byTarget, Target: targetWords(c.target()), Chosen: cmp.Or(c.Chosen, chosenTarget),
			QuietMonths: len(quiet), Quiet: looksBuilding(c, quiet),
		})
	}
	return out, nil
}

// quietLeast is how many months in a row with nothing spent make spending
// money look like money that builds up.
const quietLeast = 3

// quietMonths are a category's months in a row, from this one back, in
// which nothing was spent from it, the latest first. months is its kept
// months, the latest first; a month it was not kept for ends the run.
func quietMonths(months []*category, this dates.Date) []*category {
	var quiet []*category
	for i, m := range months {
		if m.Month != this.AddMonths(-i) || m.SpentMilli > 0 {
			break
		}
		quiet = append(quiet, m)
	}
	return quiet
}

// looksBuilding says a category looks like money that builds up and a
// parent has not said: spending money by its target, with money in it now,
// money set aside in its quiet months and nothing spent for quietLeast of
// them. A parent's choice, either way, ends the question.
func looksBuilding(c *category, quiet []*category) bool {
	if c.Chosen != "" || c.kind() != kindLimit || len(quiet) < quietLeast || c.BalanceMilli <= 0 {
		return false
	}
	return slices.ContainsFunc(quiet, func(m *category) bool { return m.BudgetedMilli > 0 })
}

// sortOf is a screen's kind of category in a parent's words for it.
func sortOf(kind string) string {
	if kind == kindPot {
		return chosenBuilding
	}
	return chosenSpending
}

// targetWords says what a target asks, as a parent would: why it makes a
// category spending money or money that builds up. Never an amount.
func targetWords(t source.Target) string {
	switch {
	case t.Kind == source.TargetNone:
		return "No target"
	case t.Kind == source.TargetDebt:
		return "Paying down a debt"
	case t.Kind.IsPot():
		return "Saving up to a balance"
	case t.EveryMonths == 12:
		return "Due once a year"
	case t.EveryMonths == 24:
		return "Due every two years"
	case t.EveryMonths > 1:
		return "Due every " + strconv.Itoa(t.EveryMonths) + " months"
	default:
		return "Spent every month"
	}
}

type setKindInput struct {
	Ref  string `path:"ref" minLength:"1" maxLength:"100" doc:"The budget app's own id for the category."`
	Body wire.MoneyCategoryKindInput
}

type setKindOutput struct {
	Body wire.MoneyCategoryKinds
}

func (s *Service) setKind(ctx context.Context, in *setKindInput) (*setKindOutput, error) {
	if err := setCategoryKind(ctx, s.deps.DB, in.Ref, in.Body.Kind, s.deps.Clock.Now()); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out, err := s.kinds(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &setKindOutput{Body: out}, nil
}
