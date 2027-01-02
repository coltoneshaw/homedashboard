package modules

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// gate is the one place a module's switch is read for what it offers other
// screens. connect wraps every source it gathers from a module a parent can
// switch off in the wrapper below that matches its interface; the wrapper
// asks the switch on every call and, for a module that is off, answers what
// the source would answer if the module offered nothing: no events, no
// dinners, no trips, no things, no to-dos. The inner source is not called.
//
// The switch is read on each call, not cached: Switch writes one row, so a
// call sees either the row before or the row after, never a mix, and a
// switch takes effect at once on every call that starts after it commits,
// with no event to follow and nothing to go stale. A failed read is an
// error to the consumer, never a guess.
//
// A new interface in internal/home that connect gathers needs a wrapper
// here; TestEverySourceInterfaceIsGated holds the two together.
type gate struct {
	r      *Registry
	module string
	core   bool
}

// gateOf is the gate for one module's sources.
func (r *Registry) gateOf(m *Module) gate { return gate{r: r, module: m.ID, core: m.Core} }

// The wrappers below are what connect gathers. A core module is always on,
// so its sources are gathered as they are.

func (g gate) todos(v home.TodoSource) home.TodoSource {
	if g.core {
		return v
	}
	return gatedTodos{g, v}
}

func (g gate) events(v home.EventSource) home.EventSource {
	if g.core {
		return v
	}
	return gatedEvents{g, v}
}

func (g gate) day(v home.DaySource) home.DaySource {
	if g.core {
		return v
	}
	return gatedDay{g, v}
}

func (g gate) dates(v home.DateContributor) home.DateContributor {
	if g.core {
		return v
	}
	return gatedDates{g, v}
}

func (g gate) weather(v home.WeatherSource) home.WeatherSource {
	if g.core {
		return v
	}
	return gatedWeather{g, v}
}

func (g gate) dinners(v home.DinnerSource) home.DinnerSource {
	if g.core {
		return v
	}
	return gatedDinners{g, v}
}

func (g gate) planner(v home.DinnerPlanner) home.DinnerPlanner {
	if g.core {
		return v
	}
	return gatedPlanner{g, v}
}

func (g gate) chores(v home.ChoreSource) home.ChoreSource {
	if g.core {
		return v
	}
	return gatedChores{g, v}
}

func (g gate) year(v home.YearSource) home.YearSource {
	if g.core {
		return v
	}
	return gatedYear{g, v}
}

func (g gate) goalUser(v home.GoalUser) home.GoalUser {
	if g.core {
		return v
	}
	return gatedGoalUser{g, v}
}

func (g gate) moneySeer(v home.MoneySeer) home.MoneySeer {
	if g.core {
		return v
	}
	return gatedMoneySeer{g, v}
}

func (g gate) contactSeer(v home.ContactSeer) home.ContactSeer {
	if g.core {
		return v
	}
	return gatedContactSeer{g, v}
}

func (g gate) guestSeer(v home.GuestSeer) home.GuestSeer {
	if g.core {
		return v
	}
	return gatedGuestSeer{g, v}
}

func (g gate) goalSeer(v home.GoalSeer) home.GoalSeer {
	if g.core {
		return v
	}
	return gatedGoalSeer{g, v}
}

func (g gate) heldSeer(v home.HeldSeer) home.HeldSeer {
	if g.core {
		return v
	}
	return gatedHeldSeer{g, v}
}

func (g gate) tileSeer(v home.TileSeer) home.TileSeer {
	if g.core {
		return v
	}
	return gatedTileSeer{g, v}
}

func (g gate) quiet(v home.QuietHours) home.QuietHours {
	if g.core {
		return v
	}
	return gatedQuiet{g, v}
}

func (g gate) things(v home.Visibles) home.Visibles {
	if g.core {
		return v
	}
	return gatedThings{g, v}
}

// off says whether the module is switched off. A registry with no database
// has nothing to read and everything is on.
func (g gate) off(ctx context.Context) (bool, error) {
	if g.r.deps.DB == nil {
		return false, nil
	}
	on, err := g.r.Enabled(ctx, g.module)
	if err != nil {
		return false, fmt.Errorf("modules: %s switch: %w", g.module, err)
	}
	return !on, nil
}

type gatedTodos struct {
	gate
	inner home.TodoSource
}

func (g gatedTodos) Key() string { return g.inner.Key() }

func (g gatedTodos) Todos(ctx context.Context, q home.TodoQuery) ([]home.Todo, error) {
	if off, err := g.off(ctx); off || err != nil {
		return nil, err
	}
	return g.inner.Todos(ctx, q)
}

// SetDone is store.ErrNotFound for a module that is off: its to-dos are not
// listed, so none can be ticked.
func (g gatedTodos) SetDone(
	ctx context.Context, id string, on dates.Date, done bool, by auth.Principal, forID int64,
) (home.TodoChange, error) {
	off, err := g.off(ctx)
	if err != nil {
		return home.TodoChange{}, err
	}
	if off {
		return home.TodoChange{}, fmt.Errorf("modules: todo source %q: %w", g.inner.Key(), store.ErrNotFound)
	}
	return g.inner.SetDone(ctx, id, on, done, by, forID)
}

type gatedEvents struct {
	gate
	inner home.EventSource
}

func (g gatedEvents) Events(ctx context.Context, from, to dates.Date, viewer auth.Principal) ([]home.Event, error) {
	if off, err := g.off(ctx); off || err != nil {
		return nil, err
	}
	return g.inner.Events(ctx, from, to, viewer)
}

type gatedDay struct {
	gate
	inner home.DaySource
}

func (g gatedDay) DayEvents(ctx context.Context, on dates.Date, viewer auth.Principal) ([]home.Event, bool, error) {
	if off, err := g.off(ctx); off || err != nil {
		return nil, false, err
	}
	return g.inner.DayEvents(ctx, on, viewer)
}

type gatedDates struct {
	gate
	inner home.DateContributor
}

func (g gatedDates) Dates(ctx context.Context, from, to dates.Date, viewer auth.Principal) ([]home.Event, error) {
	if off, err := g.off(ctx); off || err != nil {
		return nil, err
	}
	return g.inner.Dates(ctx, from, to, viewer)
}

type gatedWeather struct {
	gate
	inner home.WeatherSource
}

// Current is a reading that is not connected for a module that is off.
func (g gatedWeather) Current(ctx context.Context) (home.Weather, bool, error) {
	if off, err := g.off(ctx); off || err != nil {
		return home.Weather{}, false, err
	}
	return g.inner.Current(ctx)
}

type gatedDinners struct {
	gate
	inner home.DinnerSource
}

// Dinners is one unplanned dinner for each day, as the interface says for a
// day with none.
func (g gatedDinners) Dinners(ctx context.Context, from, to dates.Date) ([]home.Dinner, error) {
	off, err := g.off(ctx)
	if err != nil {
		return nil, err
	}
	if !off {
		return g.inner.Dinners(ctx, from, to)
	}
	var out []home.Dinner
	for day := from; !day.After(to); day = day.AddDays(1) {
		out = append(out, home.Dinner{Date: day})
	}
	return out, nil
}

func (g gatedDinners) GetAhead(ctx context.Context, on dates.Date) (*home.GetAhead, error) {
	if off, err := g.off(ctx); off || err != nil {
		return nil, err
	}
	return g.inner.GetAhead(ctx, on)
}

func (g gatedDinners) PlannedNights(ctx context.Context, monday dates.Date) (planned, total int, err error) {
	if off, err := g.off(ctx); off || err != nil {
		return 0, 0, err
	}
	return g.inner.PlannedNights(ctx, monday)
}

type gatedChores struct {
	gate
	inner home.ChoreSource
}

func (g gatedChores) WeekStats(ctx context.Context, monday dates.Date) (home.ChoreWeekStats, error) {
	if off, err := g.off(ctx); off || err != nil {
		return home.ChoreWeekStats{}, err
	}
	return g.inner.WeekStats(ctx, monday)
}

func (g gatedChores) Pairings(ctx context.Context, monday dates.Date) ([]home.Pairing, bool, error) {
	if off, err := g.off(ctx); off || err != nil {
		return nil, false, err
	}
	return g.inner.Pairings(ctx, monday)
}

// Travel is the one method that stays readable while the module is off, and
// only for days before today: Goals forgives days away, and a switch must not
// take back what a goal already forgave. Today and later stay behind the
// switch, so a switched-off module still tells no one when the house is empty.
func (g gatedChores) Travel(ctx context.Context, from, to dates.Date) ([]home.Travel, error) {
	off, err := g.off(ctx)
	if err != nil {
		return nil, err
	}
	if off {
		local, err := home.LocalNow(ctx, g.r.deps)
		if err != nil {
			return nil, fmt.Errorf("modules: %s past travel: %w", g.module, err)
		}
		yesterday := local.Today.AddDays(-1)
		if to.After(yesterday) {
			to = yesterday
		}
		if to.Before(from) {
			return nil, nil
		}
	}
	return g.inner.Travel(ctx, from, to)
}

type gatedYear struct {
	gate
	inner home.YearSource
}

// Current is no current plan for a module that is off.
func (g gatedYear) Current(ctx context.Context) (year int, word string, ok bool, err error) {
	if off, err := g.off(ctx); off || err != nil {
		return 0, "", false, err
	}
	return g.inner.Current(ctx)
}

type gatedGoalUser struct {
	gate
	inner home.GoalUser
}

// GoalUses is no goals for a module that is off: it has none running.
func (g gatedGoalUser) GoalUses(ctx context.Context, q home.GoalUseQuery) (home.GoalUseAnswer, error) {
	if off, err := g.off(ctx); off || err != nil {
		return home.GoalUseAnswer{}, err
	}
	return g.inner.GoalUses(ctx, q)
}

type gatedMoneySeer struct {
	gate
	inner home.MoneySeer
}

// SeenCategories is none for a module that is off: its budget is on no screen.
func (g gatedMoneySeer) SeenCategories(ctx context.Context, refs []string) ([]string, error) {
	if off, err := g.off(ctx); off || err != nil {
		return nil, err
	}
	return g.inner.SeenCategories(ctx, refs)
}

type gatedContactSeer struct {
	gate
	inner home.ContactSeer
}

// SeenContacts is none for a module that is off: its contacts are on no
// screen.
func (g gatedContactSeer) SeenContacts(ctx context.Context, ids []int64) ([]home.SeenContact, error) {
	if off, err := g.off(ctx); off || err != nil {
		return nil, err
	}
	return g.inner.SeenContacts(ctx, ids)
}

type gatedGuestSeer struct {
	gate
	inner home.GuestSeer
}

// ComingTo is none for a module that is off: its projects are on no screen.
func (g gatedGuestSeer) ComingTo(ctx context.Context, contactID int64) ([]home.GuestProject, error) {
	if off, err := g.off(ctx); off || err != nil {
		return nil, err
	}
	return g.inner.ComingTo(ctx, contactID)
}

type gatedGoalSeer struct {
	gate
	inner home.GoalSeer
}

// SeenGoals is none for a module that is off: its goals are on no screen.
func (g gatedGoalSeer) SeenGoals(ctx context.Context, seriesIDs []int64) ([]int64, error) {
	if off, err := g.off(ctx); off || err != nil {
		return nil, err
	}
	return g.inner.SeenGoals(ctx, seriesIDs)
}

type gatedHeldSeer struct {
	gate
	inner home.HeldSeer
}

// SeenHeld is none for a module that is off: what it holds is on no screen.
func (g gatedHeldSeer) SeenHeld(ctx context.Context, unders []string) ([]string, error) {
	if off, err := g.off(ctx); off || err != nil {
		return nil, err
	}
	return g.inner.SeenHeld(ctx, unders)
}

// HeldForParents is true for a module that is off, or on an error: a
// list under it is told to the parents alone.
func (g gatedHeldSeer) HeldForParents(ctx context.Context, under string) (bool, error) {
	if off, err := g.off(ctx); off || err != nil {
		return true, err
	}
	return g.inner.HeldForParents(ctx, under)
}

type gatedTileSeer struct {
	gate
	inner home.TileSeer
}

// NamingWidgets is the inner module's.
func (g gatedTileSeer) NamingWidgets() []string { return g.inner.NamingWidgets() }

// HiddenTiles hides every tile of a module that is off: what it names is on
// no screen.
func (g gatedTileSeer) HiddenTiles(ctx context.Context, tiles []home.Tile) ([]bool, error) {
	off, err := g.off(ctx)
	if err != nil {
		return nil, err
	}
	if off {
		out := make([]bool, len(tiles))
		for i := range out {
			out[i] = true
		}
		return out, nil
	}
	return g.inner.HiddenTiles(ctx, tiles)
}

type gatedQuiet struct {
	gate
	inner home.QuietHours
}

// QuietNow is not quiet for a module that is off: it has no hours to keep.
func (g gatedQuiet) QuietNow(ctx context.Context) (bool, error) {
	if off, err := g.off(ctx); off || err != nil {
		return false, err
	}
	return g.inner.QuietNow(ctx)
}

type gatedThings struct {
	gate
	inner home.Visibles
}

func (g gatedThings) Things(ctx context.Context) ([]home.Thing, error) {
	if off, err := g.off(ctx); off || err != nil {
		return nil, err
	}
	return g.inner.Things(ctx)
}

type gatedPlanner struct {
	gate
	inner home.DinnerPlanner
}

// PlanNightTx plans nothing for a module that is off, and says so.
func (g gatedPlanner) PlanNightTx(ctx context.Context, tx store.Tx, on dates.Date, by int64) (home.NightPlan, error) {
	if off, err := g.off(ctx); off || err != nil {
		return home.NightOff, err
	}
	return g.inner.PlanNightTx(ctx, tx, on, by)
}
