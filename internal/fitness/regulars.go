package fitness

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	eventRegulars = ID + ".regulars"

	sentenceRegularName   = "A regular workout needs a name."
	sentenceRegularTwice  = "You already have a regular workout with that name."
	sentenceRegularMany   = "That is as many regular workouts as one person keeps."
	sentenceRegularRun    = "A regular run has no exercises."
	sentenceRegularLift   = "A regular lift needs at least one exercise."
	sentenceRegularMiles  = "A regular lift has no distance."
	sentenceRegularLifts  = "An exercise is listed twice."
	sentenceRegularSet    = "An exercise has reps or seconds, not both and not neither."
	sentenceRegularNotYou = "That regular workout is not that person's, or is not that kind of session."
)

// mostRegulars is how many regular workouts one person keeps.
const mostRegulars = 30

// Default steps when a lift is added without one, in tenths of the unit: 5,
// and 10 for a deadlift.
const (
	stepDefault  = 50
	stepDeadlift = 100
)

// regular is a person's regular workout.
type regular struct {
	ID             int64
	PersonID       int64
	Name           string
	Kind           string
	HundredthMiles *int
	Lifts          []regularLift
}

// regularLift is one exercise of a regular lift.
type regularLift struct {
	Exercise   string
	Sets       int
	Reps       int
	Seconds    int
	Tenths     int
	StepTenths int
	// Equipment is what it is done with: barbell, dumbbell or other.
	Equipment string
}

func scanRegular(row store.Row) (regular, error) {
	var r regular
	err := row.Scan(&r.ID, &r.PersonID, &r.Name, &r.Kind, &r.HundredthMiles)
	return r, err
}

const regularColumns = `id, person_id, name, kind, planned_hundredth_miles`

// listRegulars returns the regular workouts of everyone or one person, each
// person's in the order they were made, with their exercises.
func listRegulars(ctx context.Context, q store.Querier, people []int64) ([]regular, error) {
	rows, err := store.QueryAll(ctx, q, "list fitness regulars", scanRegular, `
		SELECT `+regularColumns+` FROM fitness_regulars
		WHERE person_id = ANY($1)
		ORDER BY person_id, id`, people)
	if err != nil || len(rows) == 0 {
		return rows, err
	}
	ids := make([]int64, len(rows))
	at := make(map[int64]int, len(rows))
	for i := range rows {
		ids[i], at[rows[i].ID] = rows[i].ID, i
		rows[i].Lifts = []regularLift{}
	}
	type liftRow struct {
		regularID int64
		lift      regularLift
	}
	lifts, err := store.QueryAll(ctx, q, "list fitness regulars' lifts", func(row store.Row) (liftRow, error) {
		var r liftRow
		var reps, seconds *int
		err := row.Scan(&r.regularID, &r.lift.Exercise, &r.lift.Sets, &reps, &seconds, &r.lift.Tenths, &r.lift.StepTenths, &r.lift.Equipment)
		r.lift.Reps, r.lift.Seconds = deref(reps), deref(seconds)
		return r, err
	}, `
		SELECT regular_id, exercise, sets, reps, seconds, tenth_lb, step_tenth_lb, equipment FROM fitness_regular_lifts
		WHERE regular_id = ANY($1) ORDER BY regular_id, position`, ids)
	if err != nil {
		return nil, err
	}
	for _, l := range lifts {
		i := at[l.regularID]
		rows[i].Lifts = append(rows[i].Lifts, l.lift)
	}
	return rows, nil
}

// getRegular returns one regular workout. ErrNotFound when there is none.
func getRegular(ctx context.Context, q store.Querier, id int64) (regular, error) {
	r, err := store.QueryOne(ctx, q, fmt.Sprintf("get fitness regular %d", id), scanRegular,
		`SELECT `+regularColumns+` FROM fitness_regulars WHERE id = $1`, id)
	if err != nil {
		return r, err
	}
	r.Lifts, err = listRegularLifts(ctx, q, id)
	return r, err
}

func scanRegularLift(row store.Row) (regularLift, error) {
	var l regularLift
	var reps, seconds *int
	err := row.Scan(&l.Exercise, &l.Sets, &reps, &seconds, &l.Tenths, &l.StepTenths, &l.Equipment)
	l.Reps, l.Seconds = deref(reps), deref(seconds)
	return l, err
}

func listRegularLifts(ctx context.Context, q store.Querier, id int64) ([]regularLift, error) {
	return store.QueryAll(ctx, q, "list fitness regular lifts", scanRegularLift, `
		SELECT exercise, sets, reps, seconds, tenth_lb, step_tenth_lb, equipment FROM fitness_regular_lifts
		WHERE regular_id = $1 ORDER BY position`, id)
}

// writeRegularLifts keeps a regular's exercises in order.
func writeRegularLifts(ctx context.Context, q store.Querier, id int64, lifts []regularLift) error {
	for i, l := range lifts {
		if err := store.Exec(ctx, q, "keep fitness regular lift", `
			INSERT INTO fitness_regular_lifts (regular_id, position, exercise, sets, reps, seconds, tenth_lb, step_tenth_lb, equipment)
			VALUES ($1, $2, $3, $4, NULLIF($5, 0), NULLIF($6, 0), $7, $8, $9)`,
			id, i+1, l.Exercise, l.Sets, l.Reps, l.Seconds, l.Tenths, l.StepTenths, equipmentOf(l.Equipment)); err != nil {
			return err
		}
	}
	return nil
}

// createRegular keeps a new regular workout for a person, up to mostRegulars
// of them: the person's row is locked first so two makes take turns.
// ErrConflict for a name the person has, errTooMany at the limit.
func createRegular(ctx context.Context, db *store.DB, r regular, at time.Time) (regular, error) {
	var out regular
	err := db.InTx(ctx, func(tx store.Tx) error {
		if _, err := db.PersonGetForUpdateTx(ctx, tx, r.PersonID); err != nil {
			return err
		}
		n, err := store.QueryOne(ctx, tx, "count fitness regulars", store.Value[int],
			`SELECT COUNT(*) FROM fitness_regulars WHERE person_id = $1`, r.PersonID)
		if err != nil {
			return err
		}
		if n >= mostRegulars {
			return errTooMany
		}
		id, err := store.QueryOne(ctx, tx, "create fitness regular", store.Value[int64], `
			INSERT INTO fitness_regulars (person_id, name, kind, planned_hundredth_miles, created_at)
			VALUES ($1, $2, $3, $4, $5) RETURNING id`, r.PersonID, r.Name, r.Kind, r.HundredthMiles, at)
		if err != nil {
			return err
		}
		if err := writeRegularLifts(ctx, tx, id, r.Lifts); err != nil {
			return err
		}
		out, err = getRegular(ctx, tx, id)
		return err
	})
	return out, err
}

// replaceRegular makes a regular workout what r says: its name, distance and
// exercises. Its person and kind never change. ErrNotFound when there is
// none, ErrConflict for a name the person has.
func replaceRegular(ctx context.Context, db *store.DB, id int64, r regular) (regular, error) {
	var out regular
	err := db.InTx(ctx, func(tx store.Tx) error {
		if err := store.ExecOne(ctx, tx, fmt.Sprintf("edit fitness regular %d", id), `
			UPDATE fitness_regulars SET name = $2, planned_hundredth_miles = $3 WHERE id = $1`,
			id, r.Name, r.HundredthMiles); err != nil {
			return err
		}
		if err := store.Exec(ctx, tx, "clear fitness regular lifts", `DELETE FROM fitness_regular_lifts WHERE regular_id = $1`, id); err != nil {
			return err
		}
		if err := writeRegularLifts(ctx, tx, id, r.Lifts); err != nil {
			return err
		}
		var err error
		out, err = getRegular(ctx, tx, id)
		return err
	})
	return out, err
}

// deleteRegular removes a regular workout. The plan days and the workouts
// that named it stay and name nothing. ErrNotFound when there is none.
func deleteRegular(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("delete fitness regular %d", id), `DELETE FROM fitness_regulars WHERE id = $1`, id)
}

// errTooMany says a person keeps as many regular workouts as they may.
var errTooMany = errors.New("fitness: too many regular workouts")

// ------------------------------------------------------------------ routes

func (s *Service) regularRoutes(api huma.API) {
	huma.Register(api, kit.Op("list-fitness-regulars", http.MethodGet, "/fitness/regulars", "Regular workouts", "Fitness", auth.CapWall,
		kit.Describe("The regular workouts of everyone the reader may see or one person's with `personId`, each person's in the order they were made. "+
			"404 for a person the reader may not see; `isKept` says there is more for the parents.")), s.regulars)
	huma.Register(api, kit.Op("make-fitness-regular", http.MethodPost, "/fitness/regulars", "Make a regular workout", "Fitness", auth.CapParent,
		kit.Status(http.StatusCreated), kit.Tells(eventRegulars, ID),
		kit.Describe("Keeps a regular workout for `personId`, a parent: a run (a name and maybe a planned distance) or a lift (exercises in order, each with sets, reps or seconds, "+
			"a starting weight and a step). Any parent may make one for either parent (kit.ActFor). 409 for someone who is not an active parent, 409 \""+sentenceRegularTwice+"\" "+
			"for a name that person has, whatever the case; 422 for a run with exercises, a lift with none or with a distance, an exercise twice, or a set with reps and seconds or neither.")), s.makeRegular)
	huma.Register(api, kit.Op("change-fitness-regular", http.MethodPut, "/fitness/regulars/{id}", "Change a regular workout", "Fitness", auth.CapParent,
		kit.Tells(eventRegulars, ID),
		kit.Describe("Replaces a regular workout's name, planned distance and exercises whole. Its person and kind never change. The plan days and workouts that name it keep naming it. "+
			"Any parent may change either parent's; 404 when there is none; the same 409 and 422 as making one.")), s.changeRegular)
	huma.Register(api, kit.Op("remove-fitness-regular", http.MethodDelete, "/fitness/regulars/{id}", "Remove a regular workout", "Fitness", auth.CapParent,
		kit.Status(http.StatusNoContent), kit.Tells(eventRegulars, ID),
		kit.Describe("Takes a regular workout away. The plan days and workouts that named it stay, and name nothing. 404 when there is none.")), s.removeRegular)
}

func regularWire(r regular) wire.FitnessRegular {
	out := wire.FitnessRegular{
		ID: r.ID, PersonID: r.PersonID, Name: r.Name, Kind: r.Kind, HundredthMiles: r.HundredthMiles,
		Lifts: make([]wire.FitnessRegularLift, 0, len(r.Lifts)),
	}
	for _, l := range r.Lifts {
		step := l.StepTenths
		out.Lifts = append(out.Lifts, wire.FitnessRegularLift{
			Exercise: l.Exercise, Sets: l.Sets, Reps: l.Reps, Seconds: l.Seconds, Tenths: l.Tenths, StepTenths: &step,
			Equipment: equipmentOf(l.Equipment),
		})
	}
	return out
}

type regularsInput struct{ kit.ForPerson }

type regularsOutput struct{ Body wire.FitnessRegulars }

func (s *Service) regulars(ctx context.Context, in *regularsInput) (*regularsOutput, error) {
	fail := func(err error) (*regularsOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	people, sight, err := s.visible(ctx)
	if err != nil {
		return fail(err)
	}
	ids := peopleIDs(people)
	if id, ok := in.Person(); ok {
		if !canSee(people, id) {
			return fail(fmt.Errorf("fitness: regulars of %d: %w", id, store.ErrNotFound))
		}
		ids = []int64{id}
	}
	found, err := listRegulars(ctx, s.deps.DB, ids)
	if err != nil {
		return fail(fmt.Errorf("fitness: regulars: %w", err))
	}
	out := wire.FitnessRegulars{Regulars: make([]wire.FitnessRegular, 0, len(found)), IsKept: sight.Kept()}
	for _, r := range found {
		out.Regulars = append(out.Regulars, regularWire(r))
	}
	return &regularsOutput{Body: out}, nil
}

// regularOf checks a request body and turns it into what is kept: every
// refusal is a 422 with its sentence. Names are cleaned before their length
// and their uniqueness are looked at.
func regularOf(personID int64, kind, name string, miles int, lifts []wire.FitnessRegularLift) (regular, error) {
	r := regular{PersonID: personID, Kind: kind, Name: plainText(name)}
	if r.Name == "" {
		return regular{}, kit.Invalid(sentenceRegularName)
	}
	switch kind {
	case kindRun:
		if len(lifts) > 0 {
			return regular{}, kit.Invalid(sentenceRegularRun)
		}
		if miles > 0 {
			r.HundredthMiles = &miles
		}
	case kindLift:
		if miles != 0 {
			return regular{}, kit.Invalid(sentenceRegularMiles)
		}
		if len(lifts) == 0 {
			return regular{}, kit.Invalid(sentenceRegularLift)
		}
		seen := map[string]bool{}
		for _, l := range lifts {
			name := plainText(l.Exercise)
			if name == "" {
				return regular{}, kit.Invalid(sentenceLiftName)
			}
			key := strings.ToLower(name)
			if seen[key] {
				return regular{}, kit.Invalid(sentenceRegularLifts)
			}
			seen[key] = true
			if (l.Reps > 0) == (l.Seconds > 0) {
				return regular{}, kit.Invalid(sentenceRegularSet)
			}
			step := stepDefault
			if key == "deadlift" {
				step = stepDeadlift
			}
			if l.StepTenths != nil {
				step = *l.StepTenths
			}
			r.Lifts = append(r.Lifts, regularLift{Exercise: name, Sets: l.Sets, Reps: l.Reps, Seconds: l.Seconds, Tenths: l.Tenths, StepTenths: step, Equipment: equipmentOf(l.Equipment)})
		}
	}
	return r, nil
}

// regularFailure gives a refusal its sentence.
func regularFailure(err error) error {
	if errors.Is(err, errTooMany) {
		return kit.Refuse(sentenceRegularMany)
	}
	return kit.When(err, store.ErrConflict, sentenceRegularTwice)
}

type makeRegularInput struct{ Body wire.FitnessRegularInput }

type regularOutput struct{ Body wire.FitnessRegular }

func (s *Service) makeRegular(ctx context.Context, in *makeRegularInput) (*regularOutput, error) {
	fail := func(err error) (*regularOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	b := in.Body
	if err := s.keeper(ctx, b.PersonID); err != nil {
		return fail(err)
	}
	r, err := regularOf(b.PersonID, b.Kind, b.Name, b.HundredthMiles, b.Lifts)
	if err != nil {
		return fail(err)
	}
	made, err := createRegular(ctx, s.deps.DB, r, s.deps.Clock.Now())
	if err != nil {
		return fail(regularFailure(err))
	}
	return &regularOutput{Body: regularWire(made)}, nil
}

type changeRegularInput struct {
	kit.IDPath
	Body wire.FitnessRegularEdit
}

func (s *Service) changeRegular(ctx context.Context, in *changeRegularInput) (*regularOutput, error) {
	fail := func(err error) (*regularOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	cur, err := getRegular(ctx, s.deps.DB, in.ID)
	if err != nil {
		return fail(err)
	}
	if err := kit.ActFor(ctx, cur.PersonID); err != nil {
		return fail(err)
	}
	b := in.Body
	r, err := regularOf(cur.PersonID, cur.Kind, b.Name, b.HundredthMiles, b.Lifts)
	if err != nil {
		return fail(err)
	}
	made, err := replaceRegular(ctx, s.deps.DB, cur.ID, r)
	if err != nil {
		return fail(regularFailure(err))
	}
	return &regularOutput{Body: regularWire(made)}, nil
}

type removeRegularInput struct{ kit.IDPath }

func (s *Service) removeRegular(ctx context.Context, in *removeRegularInput) (*struct{}, error) {
	fail := func(err error) (*struct{}, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	cur, err := getRegular(ctx, s.deps.DB, in.ID)
	if err != nil {
		return fail(err)
	}
	if err := kit.ActFor(ctx, cur.PersonID); err != nil {
		return fail(err)
	}
	if err := deleteRegular(ctx, s.deps.DB, cur.ID); err != nil {
		return fail(fmt.Errorf("fitness: remove regular: %w", err))
	}
	return nil, nil
}

// regularFor checks that a workout or a plan day names a regular workout of
// that person and of that kind, and returns it. 422 otherwise.
func (s *Service) regularFor(ctx context.Context, q store.Querier, id, personID int64, kind string) (regular, error) {
	r, err := getRegular(ctx, q, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return regular{}, kit.Invalid(sentenceRegularNotYou)
		}
		return regular{}, err
	}
	if r.PersonID != personID || r.Kind != kind {
		return regular{}, kit.Invalid(sentenceRegularNotYou)
	}
	return r, nil
}

// The things a lift is done with.
const (
	equipmentBarbell  = "barbell"
	equipmentDumbbell = "dumbbell"
	equipmentOther    = "other"
)

// equipmentOf is what a lift is done with: what was said, else other. Plates
// are drawn only for a lift someone said is a barbell lift.
func equipmentOf(said string) string {
	switch said {
	case equipmentBarbell, equipmentDumbbell:
		return said
	default:
		return equipmentOther
	}
}
