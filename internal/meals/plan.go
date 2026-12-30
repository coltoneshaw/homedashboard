package meals

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The plan's limits.
const (
	// MaxPlanDays is the most days one read may ask for.
	MaxPlanDays = 42
	// maxDaysAhead is how far ahead a day may be planned.
	maxDaysAhead = 365
	// maxDaysBack is how far back a day may be planned.
	maxDaysBack = 60
)

// The events a plan write tells.
const (
	eventPlanSet     = "meals.plan.set"
	eventPlanCleared = "meals.plan.cleared"
	eventPlanCopied  = "meals.plan.copied"
)

// registerPlanRoutes wires the plan's endpoints. Any enrolled screen reads;
// only a parent writes (CapParent: a bare wall is answered parent_needed, and
// X-Parent-Pin on the one write is accepted).
func (s *Service) registerPlanRoutes(api huma.API) {
	huma.Register(api, kit.Op("get-meal-plan", http.MethodGet, "/meals/plan", "The dinners of some days", "Meals", auth.CapWall,
		kit.Describe("One entry for every date from one day to another, both required, at most 42 days. A day with no dinner "+
			"is planned false. cookPersonId is the day's cook, else the recipe's usual cook. serveTime is the day's, else the "+
			"household's dinner time. servings is the day's, else the recipe's. A day whose recipe is archived or gone keeps its "+
			"title and has no recipeId. toBuy is the day's open grocery items: count, and the first one's name. prep is the day's get-ahead steps, copied from the recipe when the day was planned, each with the day to do it, its time, whose it is (the one a parent gave it to, else the day's cook) and when it was done.")), s.readPlan)
	huma.Register(api, kit.Op("set-meal-plan-day", http.MethodPut, "/meals/plan/{date}", "Plan a day's dinner", "Meals", auth.CapParent,
		kit.Describe("Sets or replaces the day: a recipe or a title of its own, exactly one. What the body leaves out is cleared. "+
			"Planning with a recipe copies its title onto the day, and its get-ahead steps as to-dos due their days before (a step already past is not copied). Planning the same recipe again leaves the steps alone; another recipe, or a title, replaces the ones not ticked. A ticked step stays. 422 for a recipe that is archived or unknown, a cook who is not "+
			"a person, a day more than a year ahead or more than 60 days back."),
		kit.Tells(eventPlanSet, ID, "today", "todos", "people")), s.setPlanDay)
	huma.Register(api, kit.Op("set-meal-plan-servings", http.MethodPut, "/meals/plan/{date}/servings", "Set how many a day serves", "Meals", servingsCap,
		kit.Describe("Sets only the day's servings and leaves its cook, time, note and recipe as they are. 404 when no dinner is planned "+
			"on that date; 422 for a day more than a year ahead or more than 60 days back, as the day's own write. Answers the day as GET /meals/plan sends it."),
		kit.Tells(eventPlanSet, ID, "today", "todos", "people")), s.setPlanServings)
	huma.Register(api, kit.Op("copy-meal-plan-week", http.MethodPost, "/meals/plan/copy", "Copy a week's dinners to another week", "Meals", auth.CapParent,
		kit.Describe("Copies each dinner of the week starting fromMonday onto the same weekday of the week starting toMonday: the recipe "+
			"(its title alone when the recipe is gone or put away), cook, time, servings and note. A target day that already has a dinner is "+
			"left as it is. The recipe's get-ahead steps come fresh and unticked, as when a day is planned; no tick and no person "+
			"given a step is copied, and nothing is added to the grocery list. Answers the seven days of the target week, and copiedDays, "+
			"the dates filled, [] when every day was already planned. 422 for a day that is not a Monday, the same week twice, a source "+
			"week with no dinners, or a target week outside the days a dinner may be planned."),
		kit.Tells(eventPlanCopied, ID, "today", "todos", "people")), s.copyPlanWeek)
	huma.Register(api, kit.Op("clear-meal-plan-day", http.MethodDelete, "/meals/plan/{date}", "Clear a day's dinner", "Meals", auth.CapParent,
		kit.Status(http.StatusNoContent),
		kit.Describe("Takes the day's dinner off, and its get-ahead steps with it. 204 whether or not the day was planned."),
		kit.Tells(eventPlanCleared, ID, "today", "todos", "people")), s.clearPlanDay)
}

// servingsCap is who may set a day's servings: a parent, like the rest of the
// plan (the owner's decision, 24 Dec). The one place the rule is written.
const servingsCap = auth.CapParent

// planned is one row of meal_plan with what a read falls back to. RecipeID is
// nil when the day has no recipe or it is archived or gone.
type planned struct {
	ID           int64
	On           dates.Date
	Title        string
	RecipeID     *int64
	CookPersonID *int64
	ServeTime    *string
	Servings     *int
	Note         string
	RecipeMin    int
	ImageToken   string
}

func scanPlanned(row store.Row) (planned, error) {
	var p planned
	err := row.Scan(&p.ID, &p.On, &p.Title, &p.RecipeID, &p.CookPersonID, &p.ServeTime, &p.Servings, &p.Note, &p.RecipeMin, &p.ImageToken)
	return p, err
}

// planColumns read a day with the fallbacks from its live recipe.
var planColumns = `
	p.id, p.on_date, COALESCE(p.title, r.title, ''), r.id,
	COALESCE(` + activePerson("p.cook_person_id") + `, ` + activePerson("r.cook_person_id") + `),
	to_char(p.serve_time, 'HH24:MI'),
	COALESCE(p.servings, r.servings), p.note,
	COALESCE(r.prep_min + r.cook_min, 0), COALESCE(r.image_token, '')`

// plannedBetween returns the planned days from one date to another, in order.
func plannedBetween(ctx context.Context, q store.Querier, from, to dates.Date) ([]planned, error) {
	return store.QueryAll(ctx, q, "planned days", scanPlanned, `
		SELECT `+planColumns+`
		FROM meal_plan p LEFT JOIN meal_recipes r ON r.id = p.recipe_id AND r.archived_at IS NULL
		WHERE p.on_date BETWEEN $1 AND $2
		ORDER BY p.on_date`, from, to)
}

// plannedOn returns one planned day. ErrNotFound when there is none.
func plannedOn(ctx context.Context, q store.Querier, on dates.Date) (planned, error) {
	return store.QueryOne(ctx, q, "planned day", scanPlanned, `
		SELECT `+planColumns+`
		FROM meal_plan p LEFT JOIN meal_recipes r ON r.id = p.recipe_id AND r.archived_at IS NULL
		WHERE p.on_date = $1`, on)
}

// countPlanned is how many days from one date to another have a dinner.
func countPlanned(ctx context.Context, q store.Querier, from, to dates.Date) (int, error) {
	return store.QueryOne(ctx, q, "count planned days", store.Value[int],
		`SELECT count(*) FROM meal_plan WHERE on_date BETWEEN $1 AND $2`, from, to)
}

// planWrite is a day as a parent sets it.
type planWrite struct {
	On           dates.Date
	RecipeID     *int64
	Title        string
	CookPersonID *int64
	ServeTime    *string
	Servings     *int
	Note         string
	SetBy        *int64
}

// savePlanned sets or replaces a day.
func savePlanned(ctx context.Context, q store.Querier, w *planWrite, at time.Time) (int64, error) {
	return store.QueryOne(ctx, q, "save planned day", store.Value[int64], `
		INSERT INTO meal_plan (on_date, recipe_id, title, cook_person_id, serve_time, servings, note, set_by_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5::time, $6, $7, $8, $9, $9)
		ON CONFLICT (on_date) DO UPDATE
		SET recipe_id = EXCLUDED.recipe_id, title = EXCLUDED.title, cook_person_id = EXCLUDED.cook_person_id,
		    serve_time = EXCLUDED.serve_time, servings = EXCLUDED.servings, note = EXCLUDED.note,
		    set_by_id = EXCLUDED.set_by_id, updated_at = EXCLUDED.updated_at
		RETURNING id`,
		w.On, w.RecipeID, w.Title, w.CookPersonID, w.ServeTime, w.Servings, w.Note, w.SetBy, at)
}

// clearPlanned takes a day off. It is fine when there was none.
func clearPlanned(ctx context.Context, q store.Querier, on dates.Date) error {
	return store.Exec(ctx, q, "clear planned day", `DELETE FROM meal_plan WHERE on_date = $1`, on)
}

// renamePlanned gives the days from today on that use a recipe its new title.
// Days already past keep what was on the table. Today is the household's day
// at the moment given.
func renamePlanned(ctx context.Context, q store.Querier, recipeID int64, title string, at time.Time) error {
	return store.Exec(ctx, q, "rename planned days", `
		UPDATE meal_plan SET title = $2, updated_at = $3
		WHERE recipe_id = $1 AND title IS DISTINCT FROM $2
		  AND on_date >= ($3::timestamptz AT TIME ZONE (SELECT timezone FROM household_settings WHERE id = 1))::date`,
		recipeID, title, at)
}

// toDay builds the wire day. dinnerTime is the household's.
func toDay(p *planned, dinnerTime dates.TimeOfDay, toBuy wire.MealToBuy) wire.MealPlanDay {
	serve := dinnerTime.String()
	if p.ServeTime != nil {
		serve = *p.ServeTime
	}
	var total *int
	if p.RecipeID != nil && p.RecipeMin > 0 {
		total = &p.RecipeMin
	}
	return wire.MealPlanDay{
		TotalMin: total,
		Date:     p.On.String(), Planned: true, Title: p.Title, RecipeID: p.RecipeID, CookPersonID: p.CookPersonID,
		ServeTime: serve, Servings: p.Servings, Note: p.Note, PhotoURL: photoURL(p.RecipeID, p.ImageToken),
		ToBuy: toBuy, Prep: []wire.MealPlanPrep{},
	}
}

func unplannedDay(on dates.Date, toBuy wire.MealToBuy) wire.MealPlanDay {
	return wire.MealPlanDay{Date: on.String(), ToBuy: toBuy, Prep: []wire.MealPlanPrep{}}
}

type planOutput struct{ Body wire.MealPlan }

type planInput struct {
	From string `query:"from" format:"date" required:"true" doc:"The first day."`
	To   string `query:"to" format:"date" required:"true" doc:"The last day, at most 42 days from the first."`
}

func (s *Service) readPlan(ctx context.Context, in *planInput) (*planOutput, error) {
	from, err := kit.ParseDate("from", in.From)
	if err == nil {
		var to dates.Date
		if to, err = kit.ParseDate("to", in.To); err == nil {
			var days []wire.MealPlanDay
			if days, err = s.planRange(ctx, from, to); err == nil {
				return &planOutput{Body: wire.MealPlan{Days: days}}, nil
			}
		}
	}
	return nil, kit.Fail(ctx, s.deps.Log, err)
}

// planRange is one entry for every date from one to another.
func (s *Service) planRange(ctx context.Context, from, to dates.Date) ([]wire.MealPlanDay, error) {
	if to.Before(from) {
		return nil, kit.Invalid("The last day is before the first.")
	}
	if to.Sub(from) >= MaxPlanDays {
		return nil, kit.Invalid(fmt.Sprintf("Ask for %d days or fewer.", MaxPlanDays))
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, fmt.Errorf("meals: %w", err)
	}
	rows, err := plannedBetween(ctx, s.deps.DB, from, to)
	if err != nil {
		return nil, fmt.Errorf("meals: %w", err)
	}
	byDay := make(map[dates.Date]*planned, len(rows))
	for i := range rows {
		byDay[rows[i].On] = &rows[i]
	}
	toBuy, err := s.toBuyBetween(ctx, from, to)
	if err != nil {
		return nil, fmt.Errorf("meals: %w", err)
	}
	prepRows, err := prepBetween(ctx, s.deps.DB, from, to)
	if err != nil {
		return nil, fmt.Errorf("meals: %w", err)
	}
	prep := prepByDay(ctx, prepRows)
	days := make([]wire.MealPlanDay, 0, to.Sub(from)+1)
	for d := from; !d.After(to); d = d.AddDays(1) {
		if p, ok := byDay[d]; ok {
			day := toDay(p, local.Settings.DinnerTime, toBuy[d])
			if steps := prep[d]; steps != nil {
				day.Prep = steps
			}
			days = append(days, day)
		} else {
			days = append(days, unplannedDay(d, toBuy[d]))
		}
	}
	return days, nil
}

type dayOutput struct{ Body wire.MealPlanDay }

type setDayInput struct {
	Date string `path:"date" format:"date" doc:"The day, YYYY-MM-DD."`
	Body wire.SetMealPlanDay
}

func (s *Service) setPlanDay(ctx context.Context, in *setDayInput) (*dayOutput, error) {
	on, err := s.checkedDay(ctx, in.Date)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	day, err := s.savePlan(ctx, on, &in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &dayOutput{Body: day}, nil
}

var _ home.DinnerPlanner = (*Service)(nil)

// heldNightTitle is the title of a night another feature asked for: always
// these words, never the asker's, so nothing it names reaches the meal plan,
// which the whole family reads.
const heldNightTitle = "Dinner"

// PlanNightTx plans a dinner on a night that has none, in the caller's
// transaction: a project's dinner, its recipe picked later. It is titled
// heldNightTitle. A night already planned is kept as it is, and a day the
// plan does not reach (as checkedDay) is not planned. It copies no get-ahead
// steps: a title has none.
func (s *Service) PlanNightTx(ctx context.Context, tx store.Tx, on dates.Date, by int64) (home.NightPlan, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return "", fmt.Errorf("meals: plan night: %w", err)
	}
	if on.After(local.Today.AddDays(maxDaysAhead)) || on.Before(local.Today.AddDays(-maxDaysBack)) {
		return home.NightOutOfReach, nil
	}
	w := planWrite{On: on, Title: heldNightTitle}
	if by != 0 {
		w.SetBy = &by
	}
	_, added, err := insertPlanned(ctx, tx, &w, tx.Now())
	if err != nil {
		return "", fmt.Errorf("meals: plan night %s: %w", on, err)
	}
	if added {
		return home.NightPlanned, nil
	}
	return home.NightKept, nil
}

// checkedDay reads a day that may be planned: not more than a year ahead and
// not more than 60 days back, by the household's today.
func (s *Service) checkedDay(ctx context.Context, raw string) (dates.Date, error) {
	on, err := kit.ParseDate("date", raw)
	if err != nil {
		return on, err
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return on, fmt.Errorf("meals: %w", err)
	}
	switch {
	case on.After(local.Today.AddDays(maxDaysAhead)):
		return on, kit.Invalid("That day is more than a year away.")
	case on.Before(local.Today.AddDays(-maxDaysBack)):
		return on, kit.Invalid("That day is too far back to plan.")
	}
	return on, nil
}

// savePlan checks the body, saves the day and answers it.
func (s *Service) savePlan(ctx context.Context, on dates.Date, b *wire.SetMealPlanDay) (wire.MealPlanDay, error) {
	w := planWrite{On: on, CookPersonID: b.CookPersonID, Servings: b.Servings, ServeTime: b.ServeTime}
	if b.Note != nil {
		w.Note = kit.PlainText(*b.Note)
	}
	title := ""
	if b.Title != nil {
		title = kit.PlainText(*b.Title)
	}
	switch {
	case b.RecipeID != nil && b.Title != nil:
		return wire.MealPlanDay{}, kit.Invalid("Give a recipe or a title, not both.")
	case b.RecipeID == nil && title == "":
		return wire.MealPlanDay{}, kit.Invalid("Give a recipe or a title.")
	}
	if b.ServeTime != nil {
		if _, err := dates.ParseTimeOfDay(*b.ServeTime); err != nil {
			return wire.MealPlanDay{}, kit.Invalid("The time must be HH:MM.")
		}
	}
	if b.CookPersonID != nil {
		if _, err := kit.ActivePerson(ctx, s.deps.DB, *b.CookPersonID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return wire.MealPlanDay{}, kit.Invalid("That cook is not someone in the family.")
			}
			return wire.MealPlanDay{}, fmt.Errorf("meals: cook: %w", err)
		}
	}
	if actor, ok := kit.Actor(ctx); ok {
		w.SetBy = &actor
	}
	if b.RecipeID != nil {
		r, err := getRecipe(ctx, s.deps.DB, *b.RecipeID)
		if errors.Is(err, store.ErrNotFound) {
			return wire.MealPlanDay{}, kit.Invalid("That recipe is gone or put away.")
		}
		if err != nil {
			return wire.MealPlanDay{}, fmt.Errorf("meals: recipe: %w", err)
		}
		w.RecipeID, title = &r.ID, r.Title
	}
	w.Title = title
	if err := s.planWithPrep(ctx, &w); err != nil {
		return wire.MealPlanDay{}, fmt.Errorf("meals: plan %s: %w", on, err)
	}
	return s.dayOn(ctx, on)
}

// planWithPrep saves a day and settles its get-ahead steps in one step. The
// same recipe again leaves the steps as they are. Another recipe, or a title,
// takes the steps nobody has ticked off the day, and a recipe brings its
// own, copied as text: nothing points back at the recipe's steps, so editing
// them or a sync replacing the recipe never changes a day already planned.
func (s *Service) planWithPrep(ctx context.Context, w *planWrite) error {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return err
	}
	at := s.deps.Clock.Now()
	return s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		before, err := store.QueryOne(ctx, tx, "planned recipe", func(r store.Row) (*int64, error) {
			var id *int64
			err := r.Scan(&id)
			return id, err
		}, `SELECT recipe_id FROM meal_plan WHERE on_date = $1 FOR UPDATE`, w.On)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return err
		}
		planID, err := savePlanned(ctx, tx, w, at)
		if err != nil {
			return err
		}
		if before != nil && w.RecipeID != nil && *before == *w.RecipeID {
			return nil
		}
		if err := dropOpenPrep(ctx, tx, planID); err != nil {
			return err
		}
		if w.RecipeID == nil {
			return nil
		}
		return copyPrep(ctx, tx, planID, *w.RecipeID, w.On, local.Today, at)
	})
}

// dayOn is one planned day as the wire has it.
func (s *Service) dayOn(ctx context.Context, on dates.Date) (wire.MealPlanDay, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return wire.MealPlanDay{}, fmt.Errorf("meals: %w", err)
	}
	p, err := plannedOn(ctx, s.deps.DB, on)
	if err != nil {
		return wire.MealPlanDay{}, fmt.Errorf("meals: plan %s: %w", on, err)
	}
	toBuy, err := s.toBuyBetween(ctx, on, on)
	if err != nil {
		return wire.MealPlanDay{}, fmt.Errorf("meals: plan %s: %w", on, err)
	}
	rows, err := prepBetween(ctx, s.deps.DB, on, on)
	if err != nil {
		return wire.MealPlanDay{}, fmt.Errorf("meals: plan %s: %w", on, err)
	}
	day := toDay(&p, local.Settings.DinnerTime, toBuy[on])
	if steps := prepByDay(ctx, rows)[on]; steps != nil {
		day.Prep = steps
	}
	return day, nil
}

type clearDayInput struct {
	Date string `path:"date" format:"date" doc:"The day, YYYY-MM-DD."`
}

func (s *Service) clearPlanDay(ctx context.Context, in *clearDayInput) (*struct{}, error) {
	on, err := kit.ParseDate("date", in.Date)
	if err == nil {
		err = clearPlanned(ctx, s.deps.DB, on)
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

// Dinners returns one dinner per day in the range, from the plan. The serve
// time is the day's, else the household's dinner time.
func (s *Service) Dinners(ctx context.Context, from, to dates.Date) ([]home.Dinner, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, fmt.Errorf("meals: %w", err)
	}
	rows, err := plannedBetween(ctx, s.deps.DB, from, to)
	if err != nil {
		return nil, fmt.Errorf("meals: %w", err)
	}
	byDay := make(map[dates.Date]*planned, len(rows))
	for i := range rows {
		byDay[rows[i].On] = &rows[i]
	}
	out := make([]home.Dinner, 0, max(to.Sub(from)+1, 0))
	for d := from; !d.After(to); d = d.AddDays(1) {
		p, ok := byDay[d]
		if !ok {
			out = append(out, home.Dinner{Date: d})
			continue
		}
		serve := local.Settings.DinnerTime
		if p.ServeTime != nil {
			if t, err := dates.ParseTimeOfDay(*p.ServeTime); err == nil {
				serve = t
			}
		}
		din := home.Dinner{
			Date: d, MealID: p.ID, Title: p.Title, Note: p.Note, ServeTime: serve, DurationMin: p.RecipeMin, Planned: true,
		}
		if p.RecipeID != nil {
			din.RecipeID = *p.RecipeID
		}
		if p.CookPersonID != nil {
			din.CookPersonID = *p.CookPersonID
		}
		out = append(out, din)
	}
	return out, nil
}

// PlannedNights counts the dinners planned in the seven days from monday.
func (s *Service) PlannedNights(ctx context.Context, monday dates.Date) (planned, total int, err error) {
	n, err := countPlanned(ctx, s.deps.DB, monday, monday.AddDays(6))
	if err != nil {
		return 0, 0, fmt.Errorf("meals: %w", err)
	}
	return n, 7, nil
}

type servingsInput struct {
	Date string `path:"date" format:"date" doc:"The day, YYYY-MM-DD."`
	Body wire.SetMealPlanServings
}

func (s *Service) setPlanServings(ctx context.Context, in *servingsInput) (*dayOutput, error) {
	on, err := s.checkedDay(ctx, in.Date)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// Who set it is the day's set_by_id, as in a plan write: the person at the
	// screen, or nobody for the wall.
	var by *int64
	if actor, ok := kit.Actor(ctx); ok {
		by = &actor
	}
	n, err := store.ExecCount(ctx, s.deps.DB, "set planned servings",
		`UPDATE meal_plan SET servings = $2, set_by_id = $3, updated_at = $4 WHERE on_date = $1`, on, in.Body.Servings, by, s.deps.Clock.Now())
	if err == nil && n == 0 {
		err = fmt.Errorf("meals: no dinner on %s: %w", on, store.ErrNotFound)
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	day, err := s.dayOn(ctx, on)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &dayOutput{Body: day}, nil
}

type copyWeekInput struct{ Body wire.CopyMealPlanWeek }

type copyWeekOutput struct{ Body wire.MealPlanCopy }

// copyDay is a dinner of the source week as the copy takes it: the day's own
// values (not the effective ones, which would pin what falls back to the
// recipe or the household).
type copyDay struct {
	Offset       int
	RecipeID     *int64
	Title        string
	CookPersonID *int64
	ServeTime    *string
	Servings     *int
	Note         string
}

// copyDaysOf reads the dinners of the week from a Monday. A recipe that is
// archived or gone leaves the title alone; a cook who is inactive is left out.
func copyDaysOf(ctx context.Context, q store.Querier, monday dates.Date) ([]copyDay, error) {
	return store.QueryAll(ctx, q, "days to copy", func(row store.Row) (copyDay, error) {
		var d copyDay
		var on dates.Date
		err := row.Scan(&on, &d.RecipeID, &d.Title, &d.CookPersonID, &d.ServeTime, &d.Servings, &d.Note)
		d.Offset = on.Sub(monday)
		return d, err
	}, `
		SELECT p.on_date, r.id, COALESCE(p.title, r.title, ''), `+activePerson("p.cook_person_id")+`,
		       to_char(p.serve_time, 'HH24:MI'), p.servings, p.note
		FROM meal_plan p LEFT JOIN meal_recipes r ON r.id = p.recipe_id AND r.archived_at IS NULL
		WHERE p.on_date BETWEEN $1 AND $2
		ORDER BY p.on_date`, monday, monday.AddDays(6))
}

// insertPlanned adds a day only when the date has none, and says whether it
// did, with the new day's id. It is the one place that says what a copy, or
// another feature's night (PlanNightTx), does with a day that already has a
// dinner: leave it (ON CONFLICT DO NOTHING). Refusing the whole copy instead
// is a change here and in copyWeek.
func insertPlanned(ctx context.Context, q store.Querier, w *planWrite, at time.Time) (id int64, added bool, err error) {
	id, err = store.QueryOne(ctx, q, "copy planned day", store.Value[int64], `
		INSERT INTO meal_plan (on_date, recipe_id, title, cook_person_id, serve_time, servings, note, set_by_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5::time, $6, $7, $8, $9, $9)
		ON CONFLICT (on_date) DO NOTHING
		RETURNING id`,
		w.On, w.RecipeID, w.Title, w.CookPersonID, w.ServeTime, w.Servings, w.Note, w.SetBy, at)
	if errors.Is(err, store.ErrNotFound) {
		return 0, false, nil
	}
	return id, err == nil, err
}

func (s *Service) copyPlanWeek(ctx context.Context, in *copyWeekInput) (*copyWeekOutput, error) {
	out, err := s.copyWeek(ctx, &in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &copyWeekOutput{Body: out}, nil
}

func (s *Service) copyWeek(ctx context.Context, b *wire.CopyMealPlanWeek) (wire.MealPlanCopy, error) {
	from, err := kit.ParseDate("fromMonday", b.FromMonday)
	if err != nil {
		return wire.MealPlanCopy{}, err
	}
	to, err := kit.ParseDate("toMonday", b.ToMonday)
	if err != nil {
		return wire.MealPlanCopy{}, err
	}
	switch {
	case from.Weekday() != 1 || to.Weekday() != 1:
		return wire.MealPlanCopy{}, kit.Invalid("A week starts on a Monday.")
	case from == to:
		return wire.MealPlanCopy{}, kit.Invalid("Pick two different weeks.")
	}
	// Both ends of the target week are days a dinner may be planned.
	for _, d := range []dates.Date{to, to.AddDays(6)} {
		if _, err := s.checkedDay(ctx, d.String()); err != nil {
			return wire.MealPlanCopy{}, err
		}
	}
	source, err := copyDaysOf(ctx, s.deps.DB, from)
	if err != nil {
		return wire.MealPlanCopy{}, fmt.Errorf("meals: %w", err)
	}
	if len(source) == 0 {
		return wire.MealPlanCopy{}, kit.Invalid("That week has no dinners to copy.")
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return wire.MealPlanCopy{}, fmt.Errorf("meals: %w", err)
	}
	var actor *int64
	if a, ok := kit.Actor(ctx); ok {
		actor = &a
	}
	at := s.deps.Clock.Now()
	copied := []string{}
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		copied = copied[:0]
		for _, d := range source {
			w := planWrite{
				On: to.AddDays(d.Offset), RecipeID: d.RecipeID, Title: d.Title, CookPersonID: d.CookPersonID,
				ServeTime: d.ServeTime, Servings: d.Servings, Note: d.Note, SetBy: actor,
			}
			id, added, err := insertPlanned(ctx, tx, &w, at)
			if err != nil {
				return err
			}
			if !added {
				continue
			}
			if w.RecipeID != nil {
				if err := copyPrep(ctx, tx, id, *w.RecipeID, w.On, local.Today, at); err != nil {
					return err
				}
			}
			copied = append(copied, w.On.String())
		}
		return nil
	})
	if err != nil {
		return wire.MealPlanCopy{}, fmt.Errorf("meals: copy week %s to %s: %w", from, to, err)
	}
	days, err := s.planRange(ctx, to, to.AddDays(6))
	if err != nil {
		return wire.MealPlanCopy{}, err
	}
	return wire.MealPlanCopy{Days: days, CopiedDays: copied}, nil
}
