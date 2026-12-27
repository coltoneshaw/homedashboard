package money

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/money/ynab"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// The budget as shares a tile can follow: a category's share, and money out
// against money in. A share is a percent and never an amount, so a parent
// may give one to a child (docs/money/README.md).
const (
	outputShare = ID + ".share"
	outputFlow  = ID + ".flow"
	// fieldCategory is the one category a share is of.
	fieldCategory = "category"
)

// percent is a share's unit: whole percents.
var percent = home.GoalUnit{Kind: "percent", Label: "%", Step: quantity.Whole(1)}

// Outputs are the shares a tile can follow. Who reads one is the category's
// or the flow's own rule (Admin, Visibility), asked by the platform.
func (s *Service) Outputs() []home.Output {
	return []home.Output{{
		Key:          outputShare,
		Label:        "A budget category",
		Blurb:        "How much of a limit is used, or how far along a pot is.",
		Kind:         home.OutputNumber,
		For:          []string{home.GoalForHousehold},
		Fields:       []home.GoalField{{Key: fieldCategory, Label: "Category", Kind: home.GoalFieldOne, Required: true, Choices: s.shareChoices}},
		Reveals:      s.revealsShare,
		Goal:         home.OutputGoalNo,
		GivesStatus:  true,
		Integrations: []string{ynab.Key},
		Open:         openBudget,
		OldLink:      oldShareLink,
		Number: home.Number{
			Shape:     home.GoalShapeLevel,
			Aggregate: home.GoalLatest,
			Unit:      percent,
			Now:       s.nowShare,
			Months:    s.shareMonths,
		},
	}, {
		Key:          outputFlow,
		Label:        "Money in and out",
		Blurb:        "Money out this month as a share of money in.",
		Kind:         home.OutputNumber,
		For:          []string{home.GoalForHousehold},
		Reveals:      revealsFlow,
		Goal:         home.OutputGoalNo,
		GivesStatus:  true,
		Integrations: []string{ynab.Key},
		Open:         openBudget,
		OldLink:      oldFlowLink,
		Number: home.Number{
			Shape:     home.GoalShapeLevel,
			Aggregate: home.GoalLatest,
			Unit:      percent,
			Now:       s.nowFlow,
			Months:    s.flowMonths,
		},
	}}
}

// oldShareLink reads a tile link saved before outputs: a category's thing,
// "money.category.<ref>", is that category's share. Kept for good, since
// saved boards are never rewritten (docs/api.md).
func oldShareLink(link string) (home.GoalPicked, bool) {
	ref, ok := strings.CutPrefix(link, categoryThing(""))
	if !ok || ref == "" || strings.ContainsAny(ref, ". ") {
		return nil, false
	}
	return home.GoalPicked{fieldCategory: {ref}}, true
}

// oldFlowLink reads the old link to money in and out, "money.flow". Kept
// for good, as oldShareLink.
func oldFlowLink(link string) (home.GoalPicked, bool) {
	if link != flowThing {
		return nil, false
	}
	return home.GoalPicked{}, true
}

// shareChoices lists every category the reader may see, as the latest month
// kept has it, tagged pot or limit.
func (s *Service) shareChoices(ctx context.Context) ([]home.GoalChoice, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("money: share choices: %w", err)
	}
	this, _, err := s.monthGone(ctx)
	if err != nil {
		return nil, fmt.Errorf("money: share choices: %w", err)
	}
	rows, err := s.keptRows(ctx, this)
	if err != nil {
		return nil, fmt.Errorf("money: share choices: %w", err)
	}
	latest := map[string]*category{}
	var order []string
	for i := range rows {
		c := &rows[i]
		if c.Month.After(this) {
			continue
		}
		if latest[c.Ref] == nil {
			order = append(order, c.Ref)
		}
		latest[c.Ref] = c
	}
	out := []home.GoalChoice{}
	for _, ref := range order {
		c := latest[ref]
		if !sight.Can(false, chainOf(c.Ref, c.GroupRef)...) {
			continue
		}
		out = append(out, home.GoalChoice{Value: c.Ref, Label: c.Name, Group: c.Group, Thing: categoryThing(c.Ref), Tag: c.kind()})
	}
	return out, nil
}

// revealsShare is the picked category in its group, as shareChoices asks
// about it; a category no longer in the budget is named in the budget alone,
// as revealsSpending does.
func (s *Service) revealsShare(ctx context.Context, picked home.GoalPicked, person int64) ([][]string, error) {
	return s.revealsSpending(ctx, home.GoalPicked{fieldCategories: picked[fieldCategory]}, person)
}

// revealsFlow is money in and out, whatever was picked.
func revealsFlow(context.Context, home.GoalPicked, int64) ([][]string, error) {
	return [][]string{{flowThing}}, nil
}

// nowShare is the picked category's share this month, with its words and
// status. Empty while the month has no row for it, as on the 1st before the
// budget is read.
func (s *Service) nowShare(ctx context.Context, ask home.NowAsk) (home.NowAnswer, error) {
	this, gone, err := s.monthGone(ctx)
	if err != nil {
		return home.NowAnswer{}, fmt.Errorf("money: now share: %w", err)
	}
	rows, err := s.keptRows(ctx, this)
	if err != nil {
		return home.NowAnswer{}, fmt.Errorf("money: now share: %w", err)
	}
	answer := shareNow(rows, pickedRef(ask.Picked), this, gone)
	return s.withFreshness(ctx, answer)
}

// shareMonths is the picked category's share for each month kept, oldest
// first, this month last.
func (s *Service) shareMonths(ctx context.Context, ask home.NowAsk) ([]home.MonthValue, error) {
	this, _, err := s.monthGone(ctx)
	if err != nil {
		return nil, fmt.Errorf("money: share months: %w", err)
	}
	rows, err := s.keptRows(ctx, this)
	if err != nil {
		return nil, fmt.Errorf("money: share months: %w", err)
	}
	return shareMonthsOf(rows, pickedRef(ask.Picked), this), nil
}

// nowFlow is money out this month as a share of money in.
func (s *Service) nowFlow(ctx context.Context, _ home.NowAsk) (home.NowAnswer, error) {
	this, _, err := s.monthGone(ctx)
	if err != nil {
		return home.NowAnswer{}, fmt.Errorf("money: now flow: %w", err)
	}
	flow, err := s.flow(ctx, this, false)
	if err != nil {
		return home.NowAnswer{}, fmt.Errorf("money: now flow: %w", err)
	}
	if flow.InOutPercent == nil {
		return home.NowAnswer{Standing: home.NowEmpty}, nil
	}
	return s.withFreshness(ctx, flowNow(*flow.InOutPercent))
}

// flowMonths is money out as a share of money in for each month kept.
func (s *Service) flowMonths(ctx context.Context, _ home.NowAsk) ([]home.MonthValue, error) {
	this, _, err := s.monthGone(ctx)
	if err != nil {
		return nil, fmt.Errorf("money: flow months: %w", err)
	}
	flow, err := s.flow(ctx, this, false)
	if err != nil {
		return nil, fmt.Errorf("money: flow months: %w", err)
	}
	out := make([]home.MonthValue, 0, len(flow.Months))
	for _, m := range flow.Months {
		month, err := dates.Parse(m.Month)
		if err != nil {
			return nil, fmt.Errorf("money: flow months: %w", err)
		}
		out = append(out, home.MonthValue{Month: month, Value: quantity.Whole(int64(m.InOutPercent))})
	}
	return out, nil
}

// monthGone is this month's first day and how much of it has gone, in
// percent, as the budget page says it.
func (s *Service) monthGone(ctx context.Context) (dates.Date, int, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return dates.Date{}, 0, err
	}
	return local.Today.MonthStart(), local.Today.Day * 100 / local.Today.DaysInMonth(), nil
}

// keptRows are the categories of every month kept, oldest first, each with
// what a parent says it is.
func (s *Service) keptRows(ctx context.Context, this dates.Date) ([]category, error) {
	rows, err := listShownCategories(ctx, s.deps.DB, this.AddMonths(-monthsKept))
	if err != nil {
		return nil, err
	}
	chosen, err := listCategoryKinds(ctx, s.deps.DB)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].Chosen = chosen[rows[i].Ref]
	}
	return rows, nil
}

// withFreshness says a number with a value is stale while the budget app is
// not answering, as of the last time it did.
func (s *Service) withFreshness(ctx context.Context, a home.NowAnswer) (home.NowAnswer, error) {
	if a.Standing == home.NowEmpty {
		return a, nil
	}
	asOf, failing, err := s.lastRead(ctx)
	if err != nil {
		return home.NowAnswer{}, err
	}
	a.AsOf = asOf
	if failing && !asOf.IsZero() {
		a.Standing = home.NowStale
	}
	return a, nil
}

// lastRead is when the budget app last answered, and whether it is failing
// now.
func (s *Service) lastRead(ctx context.Context) (time.Time, bool, error) {
	in, err := s.deps.DB.Integration(ctx, ynab.Key)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("money: last read: %w", err)
	}
	reads, err := listReads(ctx, s.deps.DB)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("money: last read: %w", err)
	}
	var asOf time.Time
	switch {
	case in.OKAt != nil:
		asOf = *in.OKAt
	case reads[readTransactions].FilledAt != nil:
		asOf = *reads[readTransactions].FilledAt
	}
	return asOf, in.Failures > 0, nil
}

// pickedRef is the one category picked, or "".
func pickedRef(picked home.GoalPicked) string {
	if refs := picked[fieldCategory]; len(refs) == 1 {
		return refs[0]
	}
	return ""
}

// shareNow is a category's share this month, from the kept rows: a limit as
// how much of it is used, capped at 100, against how much of the month has
// gone (gone, in percent); a pot as how far along it is, past 100 when it
// is. Empty when this month has no share for it. No amount goes in, in the
// value, the name or the words.
func shareNow(rows []category, ref string, this dates.Date, gone int) home.NowAnswer {
	for i := range rows {
		c := &rows[i]
		if c.Ref != ref || c.Month != this {
			continue
		}
		share, ok := c.share()
		if !ok {
			break
		}
		if c.kind() == kindPot {
			status := home.NowStatus{Tone: home.NowToneQuiet, Words: "On track"}
			if share >= 100 {
				status = home.NowStatus{Tone: home.NowToneGood, Words: "Done"}
			}
			return home.NowAnswer{Name: c.Name, Value: quantity.Whole(int64(share)), Standing: home.NowOK, Words: "of the way", Status: &status}
		}
		words := "of the limit used"
		if share >= 100 {
			words = "Limit reached"
		}
		return home.NowAnswer{
			Name: c.Name + " budget", Value: quantity.Whole(int64(min(max(share, 0), 100))),
			Standing: home.NowOK, Words: words, Status: limitStatus(share, gone),
		}
	}
	return home.NowAnswer{Standing: home.NowEmpty}
}

// limitStatus is how a limit is going: on track while the month has gone
// faster than the money, a push once the money has gone faster, and behind
// once it is all used.
func limitStatus(used, gone int) *home.NowStatus {
	switch {
	case used >= 100:
		return &home.NowStatus{Tone: home.NowToneAlert, Words: "Behind"}
	case used > gone:
		return &home.NowStatus{Tone: home.NowToneAttention, Words: "Needs a push"}
	default:
		return &home.NowStatus{Tone: home.NowToneQuiet, Words: "On track"}
	}
}

// shareMonthsOf is a category's share for each month kept up to this one,
// oldest first, as the budget page's year of it.
func shareMonthsOf(rows []category, ref string, this dates.Date) []home.MonthValue {
	out := []home.MonthValue{}
	for i := range rows {
		c := &rows[i]
		if c.Ref != ref || c.Month.After(this) {
			continue
		}
		if share, ok := c.share(); ok {
			out = append(out, home.MonthValue{Month: c.Month, Value: quantity.Whole(int64(share))})
		}
	}
	return out
}

// flowNow is money out as a share of money in, with its words and status:
// more out than in once it passes 100.
func flowNow(share int) home.NowAnswer {
	status := home.NowStatus{Tone: home.NowToneQuiet, Words: "On track"}
	if share > 100 {
		status = home.NowStatus{Tone: home.NowToneAlert, Words: "More out than in"}
	}
	return home.NowAnswer{
		Name: "Money out against money in", Value: quantity.Whole(int64(share)),
		Standing: home.NowOK, Words: "of what came in went out", Status: &status,
	}
}

var _ home.Outputter = (*Service)(nil)
