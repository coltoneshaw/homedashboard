package meals

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// prepLookAhead is how many days ahead an open step is listed as coming up.
const prepLookAhead = 14

// The events a prep step tells.
const (
	eventPrepGiven    = "meals.prep.given"
	eventPrepTicked   = "meals.prep.ticked"
	eventPrepUnticked = "meals.prep.unticked"
	prepDoneMessage   = "That step is done. Take the tick back first."
	prepPersonMessage = "That person is not someone in the family."
	// untickMessage is the refusal for a reader who sees a ticked step but may
	// not take the tick back.
	untickMessage = "Only who ticked it can take that back."
)

// prepRow is one row of meal_prep_steps with its day. Person is who it is for:
// the one a parent gave it to, else the day's cook, else the recipe's usual
// cook, else nobody (the family's), 0.
type prepRow struct {
	ID       int64
	Text     string
	DoOn     dates.Date
	AtTime   *string
	Given    *int64
	Person   int64
	DoneAt   *time.Time
	DoneBy   *int64
	DinnerOn dates.Date
	Dinner   string
}

// prepColumns read a step with whose it is: the person it was given to, else
// the day's cook, else the recipe's, each only while active (activePerson), so
// a person who is made inactive is never named or credited and the step falls
// to the next in the chain, then to the family (0).
var prepColumns = `
	s.id, s.text, s.do_on, to_char(s.at_time, 'HH24:MI'), ` + activePerson("s.person_id") + `,
	COALESCE(` + activePerson("s.person_id") + `, ` + activePerson("p.cook_person_id") + `, ` + activePerson("r.cook_person_id") + `, 0),
	s.done_at, s.done_by_id, p.on_date, COALESCE(p.title, r.title, '')`

const prepFrom = `
	FROM meal_prep_steps s
	JOIN meal_plan p ON p.id = s.plan_id
	LEFT JOIN meal_recipes r ON r.id = p.recipe_id AND r.archived_at IS NULL`

func scanPrepRow(row store.Row) (prepRow, error) {
	var r prepRow
	err := row.Scan(&r.ID, &r.Text, &r.DoOn, &r.AtTime, &r.Given, &r.Person, &r.DoneAt, &r.DoneBy, &r.DinnerOn, &r.Dinner)
	return r, err
}

// getPrepRow reads one step. ErrNotFound when there is none.
func getPrepRow(ctx context.Context, q store.Querier, id int64) (prepRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get prep step %d", id), scanPrepRow,
		`SELECT `+prepColumns+prepFrom+` WHERE s.id = $1`, id)
}

// prepBetween reads the steps of the dinners from one date to another.
func prepBetween(ctx context.Context, q store.Querier, from, to dates.Date) ([]prepRow, error) {
	return store.QueryAll(ctx, q, "list prep steps of days", scanPrepRow,
		`SELECT `+prepColumns+prepFrom+` WHERE p.on_date BETWEEN $1 AND $2 ORDER BY p.on_date, s.do_on, s.at_time NULLS FIRST, s.id`, from, to)
}

// prepFor reads what a list for a date shows: the open steps due up to
// prepLookAhead days ahead whose dinner is that day or later, and the ones
// ticked that day in the household's zone.
func prepFor(ctx context.Context, q store.Querier, on dates.Date) ([]prepRow, error) {
	return store.QueryAll(ctx, q, "list prep todos", scanPrepRow, `
		SELECT `+prepColumns+prepFrom+`
		WHERE (s.done_at IS NULL AND p.on_date >= $1 AND s.do_on <= $2)
		   OR (s.done_at IS NOT NULL
		       AND (s.done_at AT TIME ZONE (SELECT timezone FROM household_settings WHERE id = 1))::date = $1)
		ORDER BY s.do_on, s.at_time NULLS FIRST, s.id`, on, on.AddDays(prepLookAhead))
}

// copyPrep copies a recipe's prep steps onto a planned day, each due its days
// before the dinner, leaving out any already past and any the day already has
// ticked (so a recipe that comes back does not bring a done step again).
func copyPrep(ctx context.Context, q store.Querier, planID, recipeID int64, on, today dates.Date, at time.Time) error {
	return store.Exec(ctx, q, "copy prep steps", `
		INSERT INTO meal_prep_steps (plan_id, text, do_on, at_time, created_at)
		SELECT $1, t.text, $3::date - t.days_before, t.at_time, $5
		FROM meal_prep_templates t
		WHERE t.recipe_id = $2 AND $3::date - t.days_before >= $4::date
		  AND NOT EXISTS (SELECT 1 FROM meal_prep_steps x
		                  WHERE x.plan_id = $1 AND x.done_at IS NOT NULL AND x.text = t.text
		                    AND x.do_on = $3::date - t.days_before)
		ORDER BY t.sort_order, t.id`, planID, recipeID, on, today, at)
}

// dropOpenPrep takes a day's steps that are not ticked off it.
func dropOpenPrep(ctx context.Context, q store.Querier, planID int64) error {
	return store.Exec(ctx, q, "drop open prep steps", `DELETE FROM meal_prep_steps WHERE plan_id = $1 AND done_at IS NULL`, planID)
}

// toWirePrep draws a step for a plan day.
func toWirePrep(ctx context.Context, r *prepRow) wire.MealPlanPrep {
	out := wire.MealPlanPrep{
		ID: r.ID, Text: r.Text, DoOn: r.DoOn.String(), CanTick: canTick(ctx, r.Person),
		CanUntick: mayUntick(ctx, auth.From(ctx), r),
	}
	if r.AtTime != nil {
		out.AtTime = *r.AtTime
	}
	if r.Person != 0 {
		p := r.Person
		out.PersonID = &p
	}
	if r.DoneAt != nil {
		out.DoneAt = r.DoneAt.UTC().Format(time.RFC3339)
	}
	return out
}

// prepByDay groups steps by their dinner's day.
func prepByDay(ctx context.Context, rows []prepRow) map[dates.Date][]wire.MealPlanPrep {
	out := map[dates.Date][]wire.MealPlanPrep{}
	for i := range rows {
		out[rows[i].DinnerOn] = append(out[rows[i].DinnerOn], toWirePrep(ctx, &rows[i]))
	}
	return out
}

// dayPart is the part of the day a step with a time belongs to.
func dayPart(at *string) int {
	if at == nil {
		return home.DayPartAnytime
	}
	t, err := dates.ParseTimeOfDay(*at)
	switch {
	case err != nil:
		return home.DayPartAnytime
	case t.Hour < 12:
		return home.DayPartMorning
	case t.Hour >= 17:
		return home.DayPartEvening
	}
	return home.DayPartAnytime
}

// toTodo draws a step for a list on a date.
func toTodo(r *prepRow, on dates.Date) home.Todo {
	due := home.DueToday
	switch c := r.DoOn.Compare(on); {
	case c < 0:
		due = home.DueLate
	case c > 0:
		due = home.DueLater
	}
	note := "For " + r.Dinner + " on " + r.DinnerOn.WithWeekday() + "."
	if r.AtTime != nil {
		if t, err := dates.ParseTimeOfDay(*r.AtTime); err == nil {
			note = "By " + t.Spoken() + ". " + note
		}
	}
	do := r.DoOn
	return home.Todo{
		Source: "mealPrep", ID: strconv.FormatInt(r.ID, 10), Title: r.Text, PersonID: r.Person,
		Done: r.DoneAt != nil, Due: due, Note: note, DueOn: &do, DayPart: dayPart(r.AtTime),
	}
}

// Todos lists the prep steps for a date. Meals belong to the family, so every
// reader sees every step, as they see the plan.
func (s *Service) Todos(ctx context.Context, q home.TodoQuery) ([]home.Todo, error) {
	rows, err := prepFor(ctx, s.deps.DB, q.Date)
	if err != nil {
		return nil, fmt.Errorf("meals: %w", err)
	}
	out := make([]home.Todo, 0, len(rows))
	for i := range rows {
		if q.PersonID != 0 && rows[i].Person != q.PersonID {
			continue
		}
		todo := toTodo(&rows[i], q.Date)
		todo.Order = i
		out = append(out, todo)
	}
	return out, nil
}

// canTick says whether the reader of this request may tick a step that is
// person's (0 for the family's). It is the tick route's own who rule asked as
// a yes or no, so the plan's canTick and the route agree: a service token and
// a proxy sign-in linked to nobody are written down as nobody (kit.DoneBy
// refuses them); a screen with nobody signed in may, since the tick then asks
// which of you; otherwise kit.ActFor decides, a parent anyone's and a kid
// their own. A locked screen is not part of it: the platform answers 423 to a
// change there before the route runs.
func canTick(ctx context.Context, person int64) bool {
	p := auth.From(ctx)
	if p.Kind == auth.KindService || p.Kind == auth.KindSSO && p.PersonID == 0 {
		return false
	}
	return kit.ActFor(ctx, person) == nil
}

// mayUntick says whether the reader may take back the tick of this step: it
// must be ticked, the reader must be one who may act for its person (canTick),
// and a step nobody has is taken back only by the one who ticked it or a
// parent. The route and the plan's canUntick both ask it, so they agree. A
// locked screen is not part of it (the platform answers 423).
func mayUntick(ctx context.Context, by auth.Principal, r *prepRow) bool {
	if r.DoneAt == nil || !canTick(ctx, r.Person) {
		return false
	}
	if r.Person == 0 && by.Role == auth.RoleKid && (r.DoneBy == nil || *r.DoneBy != by.PersonID) {
		return false
	}
	return true
}

// SetDone ticks a step or takes the tick back. The same rule as the other
// sources: somebody has to be signed in (a bare wall is asked "which of
// you?"), a kid ticks only their own steps, a parent anyone's, and a step
// nobody has is anyone's. Doing it again changes nothing and tells nobody.
func (s *Service) SetDone(ctx context.Context, id string, on dates.Date, done bool, by auth.Principal, forID int64) (home.TodoChange, error) {
	stepID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || stepID < 1 {
		return home.TodoChange{}, fmt.Errorf("meals: todo %q: %w", id, store.ErrNotFound)
	}
	r, err := getPrepRow(ctx, s.deps.DB, stepID)
	if err != nil {
		return home.TodoChange{}, fmt.Errorf("meals: %w", err)
	}
	credit, _, err := kit.DoneBy(ctx, s.deps.DB, forID)
	if err != nil {
		return home.TodoChange{}, err
	}
	if !done && r.DoneAt != nil {
		// The reader can see the step; taking the tick back is not theirs.
		if !mayUntick(ctx, by, &r) {
			return home.TodoChange{}, huma.Error403Forbidden(untickMessage)
		}
	} else if !canTick(ctx, r.Person) {
		// The reader can see the step; it is not theirs. The house's words
		// for that, naming no one.
		return home.TodoChange{}, huma.Error403Forbidden(kit.NotYours)
	}
	if forID != 0 && r.Person != 0 && forID != r.Person {
		return home.TodoChange{}, kit.Invalid(kit.NotYours)
	}
	at := s.deps.Clock.Now()
	changed := false
	switch {
	case done && r.DoneAt == nil:
		changed, err = setPrepDone(ctx, s.deps.DB, r.ID, &at, &credit)
	case !done && r.DoneAt != nil:
		changed, err = setPrepDone(ctx, s.deps.DB, r.ID, nil, nil)
	}
	if err != nil {
		return home.TodoChange{}, fmt.Errorf("meals: %w", err)
	}
	if changed {
		if r, err = getPrepRow(ctx, s.deps.DB, stepID); err != nil {
			return home.TodoChange{}, fmt.Errorf("meals: %w", err)
		}
		// The line goes on the page of whose step it is, and of the one who
		// did it when nobody's was. It carries no Thing: the plan is the
		// family's, so every reader of a person's log may see it. A module
		// whose things a parent can hide must name the Thing.
		who := r.Person
		if who == 0 {
			who = credit
		}
		event, line := eventPrepUnticked, "Taken back: "+r.Text
		if done {
			event, line = eventPrepTicked, "Done: "+r.Text
		}
		kind := "undone"
		if done {
			kind = "done"
		}
		kit.Logs(ctx, kit.LogLine{
			PersonID: who, Kind: kind, Title: line,
			Link: &kit.LogLink{Module: ID, Key: r.DinnerOn.String()},
		})
		// The to-do route tells nobody for a source, so the source does.
		s.deps.Bus.Publish(ctx, events.Event{Type: event, Topics: []string{ID, "todos", "people"}})
	}
	return home.TodoChange{Todo: toTodo(&r, on)}, nil
}

// setPrepDone ticks or un-ticks a step and says whether it changed. A request
// that lost the race to another changes nothing.
func setPrepDone(ctx context.Context, q store.Querier, id int64, at *time.Time, by *int64) (bool, error) {
	n, err := store.ExecCount(ctx, q, "tick prep step", `
		UPDATE meal_prep_steps SET done_at = $2, done_by_id = $3
		WHERE id = $1 AND (done_at IS NULL) = ($2::timestamptz IS NOT NULL)`, id, at, by)
	return n > 0, err
}

// registerPrepRoutes wires the one write on a step: who it is for.
func (s *Service) registerPrepRoutes(api huma.API) {
	huma.Register(api, kit.Op("give-meal-prep", http.MethodPut, "/meals/prep/{id}/person", "Give a get-ahead step to someone", "Meals", auth.CapParent,
		kit.Describe("Gives the step to a person, or takes it back to the day's cook (and the family's when the day has none) "+
			"when personId is left out. Answers the step as the plan sends it, with personId the one it is now for. 404 for a step "+
			"that is not there; 409 for one that is ticked; 422 for a person who is not in the family. A parent only: a bare wall is "+
			"answered parent_needed. Ticking is PUT /todos/mealPrep/{id}/done."),
		kit.Tells(eventPrepGiven, ID, "todos", "people")), s.givePrep)
}

type givePrepInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The step's id, as the plan and the to-do list send it."`
	Body wire.GiveMealPrep
}

type prepOutput struct{ Body wire.MealPlanPrep }

func (s *Service) givePrep(ctx context.Context, in *givePrepInput) (*prepOutput, error) {
	r, err := s.give(ctx, in.ID, in.Body.PersonID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &prepOutput{Body: toWirePrep(ctx, &r)}, nil
}

func (s *Service) give(ctx context.Context, id int64, person *int64) (prepRow, error) {
	r, err := getPrepRow(ctx, s.deps.DB, id)
	if err != nil {
		return prepRow{}, fmt.Errorf("meals: %w", err)
	}
	if r.DoneAt != nil {
		return prepRow{}, kit.Refuse(prepDoneMessage)
	}
	if person != nil {
		p, err := s.deps.DB.PersonGet(ctx, *person)
		if errors.Is(err, store.ErrNotFound) || err == nil && !p.Active {
			return prepRow{}, kit.Invalid(prepPersonMessage)
		}
		if err != nil {
			return prepRow{}, fmt.Errorf("meals: person: %w", err)
		}
	}
	if err := store.ExecOne(ctx, s.deps.DB, "give prep step", `UPDATE meal_prep_steps SET person_id = $2 WHERE id = $1 AND done_at IS NULL`, id, person); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return prepRow{}, kit.Refuse(prepDoneMessage)
		}
		return prepRow{}, fmt.Errorf("meals: %w", err)
	}
	if r, err = getPrepRow(ctx, s.deps.DB, id); err != nil {
		return prepRow{}, fmt.Errorf("meals: %w", err)
	}
	if person != nil {
		// No Thing: the plan is the family's, see SetDone.
		kit.Logs(ctx, kit.LogLine{
			PersonID: *person, Kind: "given", Title: "Given: " + r.Text + ", due " + r.DoOn.WithWeekday(),
			Link: &kit.LogLink{Module: ID, Key: r.DinnerOn.String()},
		})
	}
	return r, nil
}

// GetAhead is the earliest open step that is due today or before for a dinner
// later than today, or nil.
func (s *Service) GetAhead(ctx context.Context, on dates.Date) (*home.GetAhead, error) {
	rows, err := prepFor(ctx, s.deps.DB, on)
	if err != nil {
		return nil, fmt.Errorf("meals: %w", err)
	}
	for i := range rows {
		r := &rows[i]
		if r.DoneAt == nil && !r.DoOn.After(on) && r.DinnerOn.After(on) {
			return &home.GetAhead{PrepStepID: r.ID, Heading: "Get ahead", Text: r.Text, ForLabel: r.Dinner}, nil
		}
	}
	return nil, nil
}
