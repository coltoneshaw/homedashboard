package fitness

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	eventLogged  = ID + ".logged"
	eventRemoved = ID + ".removed"
	eventChanged = ID + ".changed"
	eventPlanned = ID + ".planned"
	eventSession = ID + ".session"

	sentenceNothingDone    = "Mark a set done first."
	sentenceSessionOpen    = "You already have a workout going."
	sentenceRunOneSet      = "A run is one set."
	sentenceSessionMany    = "That is more sets than one lift holds."
	sentenceSessionLastSet = "An exercise keeps at least one set."

	sentenceNotParent = "Only a parent keeps workouts here."
	sentenceFuture    = "That day has not come."
	sentenceFarAhead  = "That day is too far ahead."
	sentenceLongAgo   = "That day is too long ago."
	sentenceRun       = "A run needs a distance and a time."
	sentenceSplit     = "A mile is between 1 second and 2 hours."
	sentenceSplits    = "There are more miles than the run went."
	sentenceMinutes   = "Only an other session has minutes."
	sentenceOther     = "An other session is a name and minutes."
	sentenceOtherName = "An other session needs a name."
	sentenceOtherMins = "An other session needs its minutes."
	sentenceCounts    = "Only an other session can count toward the plan."
	sentenceRunLifts  = "A run has no lifts."
	sentenceLift      = "A lift needs at least one exercise."
	sentenceLiftRun   = "A lift has no distance, time or miles."
	sentenceLiftName  = "An exercise needs a name."
	sentenceLiftTwice = "An exercise is listed twice."
	sentenceLiftsMany = "A lift holds at most 20 exercises."
	sentenceLiftOnly  = "A lift needs one exercise."
	sentenceLiftPlace = "There is no such place in this lift."
	sentenceSet       = "A set has reps or seconds, not both and not neither."
	sentenceStravaFix = "Strava keeps the day, name, distance and time of a workout it read."
	sentencePlanTwice = "A day lists the same kind twice."
)

// earliestDay is the first day a workout may be logged for.
var earliestDay = dates.New(2000, time.January, 1)

// historyDays is how many days of workouts a list answers for when it is
// not told: today and the 27 before it.
const historyDays = 28

// Routes registers the module's endpoints.
func (s *Service) Routes(api huma.API) {
	s.regularRoutes(api)
	s.importRoutes(api)
	s.sessionRoutes(api)
	s.nextRoutes(api)
	s.plateRoutes(api)
	s.historyRoutes(api)
	huma.Register(api, kit.Op("get-fitness-week", http.MethodGet, "/fitness/week", "Each parent's training week", "Fitness", auth.CapWall,
		kit.Describe("The week that holds `day` (today when left out), Monday to Sunday, for each active parent the reader may see: "+
			"their plan, each day with what is planned and what was done, how many planned sessions were met, whether they are on pace, "+
			"the miles run and last week's score. A reader who may not see a person is not sent them; `isKept` says there is more for the parents.")), s.week)
	huma.Register(api, kit.Op("list-fitness-workouts", http.MethodGet, "/fitness/workouts", "Runs and lifts, newest first", "Fitness", auth.CapWall,
		kit.Describe("The workouts from `from` to `to` (the last 28 days when both are left out), everyone's the reader may see or one "+
			"person's with `personId`. 404 for a person the reader may not see.")), s.workouts)
	huma.Register(api, kit.Op("get-fitness-workout", http.MethodGet, "/fitness/workouts/{id}", "One run or lift", "Fitness", auth.CapWall,
		kit.Describe("A run with its miles one by one, or a lift with its exercises and sets. 404 when the reader may not see whose it is.")), s.workout)
	huma.Register(api, kit.Op("list-fitness-strength", http.MethodGet, "/fitness/strength", "Best and latest weight of each lift", "Fitness", auth.CapWall,
		kit.Describe("For each exercise a person has done: the heaviest set ever and the heaviest set of the latest day. "+
			"404 for a `personId` the reader may not see.")), s.strength)
	huma.Register(api, kit.Op("list-fitness-exercises", http.MethodGet, "/fitness/exercises", "A person's exercises, filled to add", "Fitness", auth.CapWall,
		kit.Describe("Every exercise `personId`'s regular workouts plan, then every other one they have lifted, "+
			"each with its sets and reps and today's next weight. 404 for a person the reader may not see.")), s.exercises)
	huma.Register(api, kit.Op("log-fitness-workout", http.MethodPost, "/fitness/workouts", "Log a run or a lift", "Fitness", auth.CapParent,
		kit.Status(http.StatusCreated), kit.Tells(eventLogged, ID),
		kit.Describe("Keeps a workout for `personId`, a parent. Any parent may log for either parent (kit.ActFor), so a parent logs their own "+
			"by naming themselves. 409 for someone who is not an active parent; 422 for a day that has not come or is before 2000, a run without a distance "+
			"and a time, a lift without an exercise, or a lift with a distance. Adds a line to the person's log, with no weight or pace in it.")), s.log)
	huma.Register(api, kit.Op("edit-fitness-workout", http.MethodPut, "/fitness/workouts/{id}", "Change a run or a lift whole", "Fitness", auth.CapParent,
		kit.Tells(eventChanged, ID),
		kit.Describe("Replaces a workout's day, name, note, distance, time, miles one by one and exercises with the body; what is left out is taken away. "+
			"The person and the kind never change, and where it came from (a Strava link included) is kept. A workout read from Strava keeps its day, "+
			"name, distance and time (422 for a change), and its note, miles one by one and exercises can be edited. The same 422s as logging one. "+
			"Any parent may edit either parent's (kit.ActFor); 404 when there is none. Adds a line to the person's log, with no weight or pace in it.")), s.edit)
	huma.Register(api, kit.Op("remove-fitness-workout", http.MethodDelete, "/fitness/workouts/{id}", "Remove a workout", "Fitness", auth.CapParent,
		kit.Status(http.StatusNoContent), kit.Tells(eventRemoved, ID),
		kit.Describe("Takes a workout away with its miles and sets, and adds \"Removed a run\" or \"Removed a lift\" to the person's log, "+
			"who did it recorded as for any write. 404 when there is none.")), s.remove)
	huma.Register(api, kit.Op("put-fitness-plan", http.MethodPut, "/fitness/plan/{personId}", "Set a person's weekly plan", "Fitness", auth.CapParent,
		kit.Tells(eventPlanned, ID),
		kit.Describe("Replaces the person's plan whole: the runs and lifts they mean to do on each weekday, which repeats every week. "+
			"An empty list is no plan, and a week of it is a rest week. 409 for someone who is not an active parent; 422 for a kind twice on a day.")), s.plan)
}

// toWire is a workout as a list shows it.
func toWire(w workout) wire.FitnessWorkout {
	out := wire.FitnessWorkout{ID: w.ID, PersonID: w.PersonID, Day: w.Day.String(), Kind: w.Kind, Title: w.Title, Note: w.Note, RegularID: w.RegularID, IsFromStrava: w.FromStrava, CountsTowardPlan: w.CountsTowardPlan}
	if w.Kind == kindOther {
		if w.Seconds != nil {
			minutes := *w.Seconds / 60
			out.Minutes = &minutes
		}
		return out
	}
	if w.Kind == kindRun && w.HundredthMiles != nil && w.Seconds != nil {
		pace := paceSeconds(*w.HundredthMiles, *w.Seconds)
		out.HundredthMiles, out.Seconds, out.PaceSeconds = w.HundredthMiles, w.Seconds, &pace
		return out
	}
	lifts, lifted := w.Lifts, w.TenthLifted
	out.LiftCount, out.TenthsLifted = &lifts, &lifted
	return out
}

func toWires(ws []workout) []wire.FitnessWorkout {
	out := make([]wire.FitnessWorkout, 0, len(ws))
	for i := range ws {
		out = append(out, toWire(ws[i]))
	}
	return out
}

func planWire(plan []planDay) []wire.FitnessPlanDay {
	out := make([]wire.FitnessPlanDay, 0, len(plan))
	for _, p := range plan {
		out = append(out, wire.FitnessPlanDay{Weekday: p.Weekday, Kind: p.Kind, RegularID: p.RegularID})
	}
	return out
}

// ---------------------------------------------------------------- the week

type weekInput struct {
	Day string `query:"day" doc:"Any day of the week to read, as YYYY-MM-DD. Left out, today."`
}

type weekOutput struct{ Body wire.FitnessWeek }

func (s *Service) week(ctx context.Context, in *weekInput) (*weekOutput, error) {
	fail := func(err error) (*weekOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fail(err)
	}
	day := local.Today
	if in.Day != "" {
		if day, err = kit.ParseDate("day", in.Day); err != nil {
			return fail(err)
		}
	}
	monday := day.Monday()
	people, sight, err := s.visible(ctx)
	if err != nil {
		return fail(err)
	}
	plans, err := listPlans(ctx, s.deps.DB, nil)
	if err != nil {
		return fail(fmt.Errorf("fitness: week: %w", err))
	}
	done, err := listWorkouts(ctx, s.deps.DB, nil, monday.AddDays(-7), monday.AddDays(6))
	if err != nil {
		return fail(fmt.Errorf("fitness: week: %w", err))
	}
	out := wire.FitnessWeek{WeekOf: monday.String(), People: make([]wire.FitnessPerson, 0, len(people))}
	for i := range people {
		id := people[i].ID
		plan := slices.DeleteFunc(slices.Clone(plans), func(d planDay) bool { return d.PersonID != id })
		all := slices.DeleteFunc(slices.Clone(done), func(w workout) bool { return w.PersonID != id })
		out.People = append(out.People, personWeek(id, plan, all, monday, local.Today))
	}
	out.IsKept = sight.Kept()
	return &weekOutput{Body: out}, nil
}

// personWeek is one person's week: their plan, the workouts of this week
// and the one before (newest first), the Monday and today.
func personWeek(personID int64, plan []planDay, workouts []workout, monday, today dates.Date) wire.FitnessPerson {
	thisWeek := slices.DeleteFunc(slices.Clone(workouts), func(w workout) bool { return w.Day.Before(monday) })
	lastWeek := slices.DeleteFunc(slices.Clone(workouts), func(w workout) bool { return !w.Day.Before(monday) })
	planned, done := score(plan, thisWeek)
	lastPlanned, lastDone := score(plan, lastWeek)
	person := wire.FitnessPerson{
		PersonID: personID, Plan: planWire(plan), Planned: planned, Done: done, IsRestWeek: planned == 0,
		IsOnPace: onPace(planned, done, monday, today), HundredthMiles: runMiles(thisWeek),
		LastWeek: wire.FitnessLastWeek{Planned: lastPlanned, Done: lastDone},
		Days:     make([]wire.FitnessDay, 0, 7),
	}
	for i := range 7 {
		d := monday.AddDays(i)
		cell := wire.FitnessDay{Day: d.String(), IsToday: d == today, Planned: plannedKinds(plan, i+1), Workouts: []wire.FitnessWorkout{}}
		// A day's sessions read oldest first, as the day went.
		for i := len(thisWeek) - 1; i >= 0; i-- {
			if thisWeek[i].Day == d {
				cell.Workouts = append(cell.Workouts, toWire(thisWeek[i]))
			}
		}
		person.Days = append(person.Days, cell)
	}
	return person
}

// ------------------------------------------------------------ the history

type workoutsInput struct {
	kit.ForPerson
	kit.DayRange
}

type workoutsOutput struct{ Body wire.FitnessWorkouts }

func (s *Service) workouts(ctx context.Context, in *workoutsInput) (*workoutsOutput, error) {
	fail := func(err error) (*workoutsOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fail(err)
	}
	if in.From == "" && in.To == "" {
		in.From = local.Today.AddDays(1 - historyDays).String()
		in.To = local.Today.String()
	}
	from, to, err := in.Dates(local.Today)
	if err != nil {
		return fail(err)
	}
	people, sight, err := s.visible(ctx)
	if err != nil {
		return fail(err)
	}
	var only *int64
	if id, ok := in.Person(); ok {
		if !canSee(people, id) {
			return fail(fmt.Errorf("fitness: workouts of %d: %w", id, store.ErrNotFound))
		}
		only = &id
	}
	found, err := listWorkouts(ctx, s.deps.DB, only, from, to)
	if err != nil {
		return fail(fmt.Errorf("fitness: workouts: %w", err))
	}
	found = slices.DeleteFunc(found, func(w workout) bool { return !canSee(people, w.PersonID) })
	return &workoutsOutput{Body: wire.FitnessWorkouts{Workouts: toWires(found), IsKept: sight.Kept()}}, nil
}

type workoutInput struct{ kit.IDPath }

type workoutOutput struct{ Body wire.FitnessWorkoutDetail }

func (s *Service) workout(ctx context.Context, in *workoutInput) (*workoutOutput, error) {
	fail := func(err error) (*workoutOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	w, err := getWorkout(ctx, s.deps.DB, in.ID)
	if err != nil {
		return fail(err)
	}
	people, _, err := s.visible(ctx)
	if err != nil {
		return fail(err)
	}
	if !canSee(people, w.PersonID) {
		return fail(fmt.Errorf("fitness: workout %d: %w", w.ID, store.ErrNotFound))
	}
	out, err := s.detail(ctx, w)
	if err != nil {
		return fail(err)
	}
	return &workoutOutput{Body: out}, nil
}

// detail is a workout with its miles one by one or its exercises.
func (s *Service) detail(ctx context.Context, w workout) (wire.FitnessWorkoutDetail, error) {
	out := wire.FitnessWorkoutDetail{Workout: toWire(w), Splits: []int{}, Lifts: []wire.FitnessLift{}}
	splits, err := listSplits(ctx, s.deps.DB, w.ID)
	if err != nil {
		return out, fmt.Errorf("fitness: workout %d: %w", w.ID, err)
	}
	out.Splits = append(out.Splits, splits...)
	lifts, err := listLifts(ctx, s.deps.DB, w.ID)
	if err != nil {
		return out, fmt.Errorf("fitness: workout %d: %w", w.ID, err)
	}
	for _, l := range lifts {
		item := wire.FitnessLift{Name: l.Name, Sets: make([]wire.FitnessSet, 0, len(l.Sets))}
		for _, st := range l.Sets {
			item.Sets = append(item.Sets, wire.FitnessSet{Reps: st.Reps, Seconds: st.Seconds, Tenths: st.Tenths, IsWarmup: st.Warmup})
		}
		out.Lifts = append(out.Lifts, item)
	}
	return out, nil
}

// ------------------------------------------------------------- the strength

type strengthInput struct{ kit.ForPerson }

type strengthOutput struct{ Body wire.FitnessStrengthList }

func (s *Service) strength(ctx context.Context, in *strengthInput) (*strengthOutput, error) {
	fail := func(err error) (*strengthOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	people, sight, err := s.visible(ctx)
	if err != nil {
		return fail(err)
	}
	ids := peopleIDs(people)
	if id, ok := in.Person(); ok {
		if !canSee(people, id) {
			return fail(fmt.Errorf("fitness: strength of %d: %w", id, store.ErrNotFound))
		}
		ids = []int64{id}
	}
	bests, err := listStrength(ctx, s.deps.DB, ids)
	if err != nil {
		return fail(fmt.Errorf("fitness: strength: %w", err))
	}
	sessions, err := listLiftSessions(ctx, s.deps.DB, ids, nil, recentSessions)
	if err != nil {
		return fail(fmt.Errorf("fitness: strength: %w", err))
	}
	regulars, err := listRegulars(ctx, s.deps.DB, ids)
	if err != nil {
		return fail(fmt.Errorf("fitness: strength: %w", err))
	}
	set, err := kit.Settings(ctx, s.deps.DB, moduleID, defaults())
	if err != nil {
		return fail(fmt.Errorf("fitness: strength: %w", err))
	}
	out := wire.FitnessStrengthList{Lifts: []wire.FitnessStrength{}, IsKept: sight.Kept()}
	for _, r := range bests {
		mine := sessions[r.PersonID][r.Key]
		last := lastSession(mine)
		if last == nil {
			continue
		}
		planned := plannedLift(regulars, r.PersonID, r.Key)
		next, _ := nextWeight(planned, last)
		step := stepFor(r.Key)
		if planned != nil {
			step = planned.StepTenths
		}
		lift := wire.FitnessStrength{
			PersonID: r.PersonID, Lift: last.Name, BestTenths: r.Best, LastTenths: topWeight(last.Sets), LastDay: last.Day.String(),
			Recent: recentOf(mine), NextTenths: next, StepTenths: step,
			Unit: set.WeightUnit, Equipment: equipmentOther, PlatesPerSide: []int{},
		}
		if planned != nil {
			lift.Equipment = equipmentOf(planned.Equipment)
		}
		if lift.Equipment == equipmentBarbell {
			lift.BarTenth = set.bar()
			lift.PlatesPerSide = platesPerSide(set.WeightUnit, next, lift.BarTenth)
		}
		out.Lifts = append(out.Lifts, lift)
	}
	return &strengthOutput{Body: out}, nil
}

// ------------------------------------------------------------------ writes

// keeper checks that a parent may keep training for a person: the signed-in
// parent acts for them (403 otherwise), and they are an active parent (404
// for nobody, 409 for anyone else).
func (s *Service) keeper(ctx context.Context, personID int64) error {
	if err := kit.ActFor(ctx, personID); err != nil {
		return err
	}
	person, err := s.deps.DB.PersonGet(ctx, personID)
	if err != nil {
		return fmt.Errorf("fitness: person %d: %w", personID, err)
	}
	if !person.Active || person.Role != auth.RoleParent {
		return kit.Refuse(sentenceNotParent)
	}
	return nil
}

type logInput struct{ Body wire.FitnessWorkoutInput }

type logOutput struct{ Body wire.FitnessWorkoutDetail }

func (s *Service) log(ctx context.Context, in *logInput) (*logOutput, error) {
	fail := func(err error) (*logOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	if err := s.keeper(ctx, in.Body.PersonID); err != nil {
		return fail(err)
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fail(err)
	}
	n, err := newWorkoutOf(in.Body, local.Today)
	if err != nil {
		return fail(err)
	}
	if err := s.nameRegular(ctx, &n, in.Body.RegularID); err != nil {
		return fail(err)
	}
	w, err := createWorkout(ctx, s.deps.DB, n, s.deps.Clock.Now())
	if err != nil {
		return fail(regularGone(n, fmt.Errorf("fitness: log: %w", err)))
	}
	logged(ctx, w)
	out, err := s.detail(ctx, w)
	if err != nil {
		return fail(err)
	}
	return &logOutput{Body: out}, nil
}

// logged writes the log line for a workout just filed.
func logged(ctx context.Context, w workout) {
	title := "Logged a lift"
	switch w.Kind {
	case kindRun:
		title = "Logged a run"
	case kindOther:
		title = "Logged an other session, " + w.Title
	}
	kit.Logs(ctx, kit.LogLine{PersonID: w.PersonID, Kind: "logged", Title: title, Thing: personThing(w.PersonID)})
}

// newWorkoutOf checks a request and turns it into what is kept: every
// refusal is a 422 with its sentence. Words are cleaned before their length
// and their uniqueness are looked at.
func newWorkoutOf(in wire.FitnessWorkoutInput, today dates.Date) (newWorkout, error) {
	return checkedWorkout(in, today, false)
}

// checkedWorkout is newWorkoutOf, and with noLifts a lift may have no
// exercises: the workouts Strava read as lifts have none, and a person may
// add a note to one without inventing any.
func checkedWorkout(in wire.FitnessWorkoutInput, today dates.Date, noLifts bool) (newWorkout, error) {
	day, err := kit.ParseDate("day", in.Day)
	if err != nil {
		return newWorkout{}, err
	}
	if day.After(today) {
		return newWorkout{}, kit.Invalid(sentenceFuture)
	}
	if day.Before(earliestDay) {
		return newWorkout{}, kit.Invalid(sentenceLongAgo)
	}
	// The wire holds the length of what was typed, and cleaning only takes
	// characters away, so a cleaned title and name never grow past it.
	n := newWorkout{PersonID: in.PersonID, Day: day, Kind: in.Kind, Title: plainText(in.Title), Note: plainText(in.Note), Source: sourceHand}
	if in.CountsTowardPlan && in.Kind != kindOther {
		return newWorkout{}, kit.Invalid(sentenceCounts)
	}
	if in.Minutes != 0 && in.Kind != kindOther {
		return newWorkout{}, kit.Invalid(sentenceMinutes)
	}
	switch in.Kind {
	case kindOther:
		if in.HundredthMiles != 0 || in.Seconds != 0 || len(in.Splits) > 0 || len(in.Lifts) > 0 || in.RegularID != nil {
			return newWorkout{}, kit.Invalid(sentenceOther)
		}
		if n.Title == "" {
			return newWorkout{}, kit.Invalid(sentenceOtherName)
		}
		if in.Minutes < 1 {
			return newWorkout{}, kit.Invalid(sentenceOtherMins)
		}
		secs := in.Minutes * 60
		n.Seconds, n.CountsTowardPlan = &secs, in.CountsTowardPlan
	case kindRun:
		if in.HundredthMiles < 1 || in.Seconds < 1 {
			return newWorkout{}, kit.Invalid(sentenceRun)
		}
		if len(in.Lifts) > 0 {
			return newWorkout{}, kit.Invalid(sentenceRunLifts)
		}
		if len(in.Splits) > (in.HundredthMiles+99)/100 {
			return newWorkout{}, kit.Invalid(sentenceSplits)
		}
		for _, secs := range in.Splits {
			if secs < 1 || secs > 7200 {
				return newWorkout{}, kit.Invalid(sentenceSplit)
			}
		}
		n.HundredthMiles, n.Seconds, n.Splits = &in.HundredthMiles, &in.Seconds, in.Splits
	case kindLift:
		if in.HundredthMiles != 0 || in.Seconds != 0 || len(in.Splits) > 0 {
			return newWorkout{}, kit.Invalid(sentenceLiftRun)
		}
		if len(in.Lifts) == 0 && !noLifts {
			return newWorkout{}, kit.Invalid(sentenceLift)
		}
		seen := map[string]bool{}
		for _, l := range in.Lifts {
			name := plainText(l.Name)
			if name == "" {
				return newWorkout{}, kit.Invalid(sentenceLiftName)
			}
			key := strings.ToLower(name)
			if seen[key] {
				return newWorkout{}, kit.Invalid(sentenceLiftTwice)
			}
			seen[key] = true
			item := lift{Name: name}
			for _, st := range l.Sets {
				if (st.Reps > 0) == (st.Seconds > 0) {
					return newWorkout{}, kit.Invalid(sentenceSet)
				}
				item.Sets = append(item.Sets, set{Reps: st.Reps, Seconds: st.Seconds, Tenths: st.Tenths, Warmup: st.IsWarmup})
			}
			n.Lifts = append(n.Lifts, item)
		}
	}
	return n, nil
}

type editInput struct {
	kit.IDPath
	Body wire.FitnessWorkoutEdit
}

func (s *Service) edit(ctx context.Context, in *editInput) (*logOutput, error) {
	fail := func(err error) (*logOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	w, err := getWorkout(ctx, s.deps.DB, in.ID)
	if err != nil {
		return fail(err)
	}
	if err := kit.ActFor(ctx, w.PersonID); err != nil {
		return fail(err)
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fail(err)
	}
	b := in.Body
	n, err := checkedWorkout(wire.FitnessWorkoutInput{
		PersonID: w.PersonID, Day: b.Day, Kind: w.Kind, Title: b.Title, HundredthMiles: b.HundredthMiles,
		Seconds: b.Seconds, Splits: b.Splits, Lifts: b.Lifts, Note: b.Note, Minutes: b.Minutes, CountsTowardPlan: b.CountsTowardPlan, RegularID: b.RegularID,
	}, local.Today, w.FromStrava)
	if err != nil {
		return fail(err)
	}
	if err := s.nameRegular(ctx, &n, b.RegularID); err != nil {
		return fail(err)
	}
	// What Strava keeps is compared inside the transaction, with the row
	// locked, so a read of Strava between here and the write cannot be
	// overwritten with old values.
	w, err = replaceWorkout(ctx, s.deps.DB, w.ID, n, func(cur workout) error {
		if cur.FromStrava && (n.Day != cur.Day || n.Title != cur.Title || !equalInt(n.HundredthMiles, cur.HundredthMiles) || !equalInt(n.Seconds, cur.Seconds)) {
			return kit.Invalid(sentenceStravaFix)
		}
		return nil
	})
	if err != nil {
		return fail(regularGone(n, fmt.Errorf("fitness: edit: %w", err)))
	}
	title := "Changed a lift"
	switch w.Kind {
	case kindRun:
		title = "Changed a run"
	case kindOther:
		title = "Changed an other session, " + w.Title
	}
	kit.Logs(ctx, kit.LogLine{PersonID: w.PersonID, Kind: "changed", Title: title, Thing: personThing(w.PersonID)})
	out, err := s.detail(ctx, w)
	if err != nil {
		return fail(err)
	}
	return &logOutput{Body: out}, nil
}

// regularGone answers a write that named a regular workout taken away between
// the check and the write (the foreign key refuses it) with the sentence for a
// regular that is not there. Any other error passes through.
func regularGone(n newWorkout, err error) error {
	if n.RegularID != nil && errors.Is(err, store.ErrReferenced) {
		return kit.Invalid(sentenceRegularNotYou)
	}
	return err
}

// nameRegular says which regular workout a workout is, when it says: it must
// be the person's own and of the workout's kind (422 otherwise), and a
// workout with no title of its own takes the regular's name.
func (s *Service) nameRegular(ctx context.Context, n *newWorkout, id *int64) error {
	if id == nil {
		return nil
	}
	r, err := s.regularFor(ctx, s.deps.DB, *id, n.PersonID, n.Kind)
	if err != nil {
		return err
	}
	n.RegularID = id
	if n.Title == "" {
		n.Title = r.Name
	}
	return nil
}

type removeInput struct{ kit.IDPath }

func (s *Service) remove(ctx context.Context, in *removeInput) (*struct{}, error) {
	fail := func(err error) (*struct{}, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	w, err := getWorkout(ctx, s.deps.DB, in.ID)
	if err != nil {
		return fail(err)
	}
	if err := kit.ActFor(ctx, w.PersonID); err != nil {
		return fail(err)
	}
	if err := deleteWorkout(ctx, s.deps.DB, w.ID); err != nil {
		return fail(fmt.Errorf("fitness: remove: %w", err))
	}
	title := "Removed a lift"
	switch w.Kind {
	case kindRun:
		title = "Removed a run"
	case kindOther:
		title = "Removed an other session, " + w.Title
	}
	kit.Logs(ctx, kit.LogLine{PersonID: w.PersonID, Kind: "removed", Title: title, Thing: personThing(w.PersonID)})
	return nil, nil
}

type planInput struct {
	PersonID int64 `path:"personId" minimum:"1" doc:"Whose plan."`
	Body     wire.FitnessPlanInput
}

type planOutput struct{ Body wire.FitnessPlan }

func (s *Service) plan(ctx context.Context, in *planInput) (*planOutput, error) {
	fail := func(err error) (*planOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	if err := s.keeper(ctx, in.PersonID); err != nil {
		return fail(err)
	}
	days := make([]planDay, 0, len(in.Body.Days))
	for _, d := range in.Body.Days {
		item := planDay{PersonID: in.PersonID, Weekday: d.Weekday, Kind: d.Kind, RegularID: d.RegularID}
		if slices.ContainsFunc(days, func(o planDay) bool { return o.Weekday == item.Weekday && o.Kind == item.Kind }) {
			return fail(kit.Invalid(sentencePlanTwice))
		}
		if item.RegularID != nil {
			if _, err := s.regularFor(ctx, s.deps.DB, *item.RegularID, item.PersonID, item.Kind); err != nil {
				return fail(err)
			}
		}
		days = append(days, item)
	}
	slices.SortFunc(days, func(a, b planDay) int {
		if a.Weekday != b.Weekday {
			return a.Weekday - b.Weekday
		}
		return strings.Compare(b.Kind, a.Kind)
	})
	if err := replacePlan(ctx, s.deps.DB, in.PersonID, days); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fail(kit.Refuse(sentenceNotParent))
		}
		// A regular workout taken away between the check and the write.
		if errors.Is(err, store.ErrReferenced) {
			return fail(kit.Invalid(sentenceRegularNotYou))
		}
		return fail(fmt.Errorf("fitness: plan: %w", err))
	}
	return &planOutput{Body: wire.FitnessPlan{PersonID: in.PersonID, Days: planWire(days)}}, nil
}
