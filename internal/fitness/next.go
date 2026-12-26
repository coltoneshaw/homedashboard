package fitness

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// recentSessions is how many sessions of a lift the strength answer sends.
const recentSessions = 8

// mostTenths is the heaviest weight a set holds.
const mostTenths = 30000

// liftSession is what one workout did of one exercise: its sets, in order.
type liftSession struct {
	Day  dates.Date
	Name string // the exercise as that session typed it
	Sets []set
}

// topWeight is the heaviest weight of a session's sets.
func topWeight(sets []set) int {
	top := 0
	for _, s := range sets {
		top = max(top, s.Tenths)
	}
	return top
}

// doneAsPlanned says whether a session of a lift went as planned: every
// planned set was done, each at its planned reps (or, for a timed move, its
// planned seconds) or more. It is the one place that says so: the next
// weight and the strength answer both ask it.
func doneAsPlanned(planned regularLift, sets []set) bool {
	if len(sets) < planned.Sets {
		return false
	}
	for _, s := range sets[:planned.Sets] {
		if planned.Reps > 0 && s.Reps < planned.Reps {
			return false
		}
		if planned.Seconds > 0 && s.Seconds < planned.Seconds {
			return false
		}
	}
	return true
}

// nextWeight is what to lift next, in tenths of the unit, and whether the
// last session went as planned. Done as planned, it is the weight used plus
// the step; otherwise the weight used again, however light: there is no
// deload rule, and the plan's old weight plays no part. A lift never done
// starts at the regular's starting weight, or at nothing when no regular
// plans it. It is the one place that says so.
func nextWeight(planned *regularLift, last *liftSession) (next int, asPlanned bool) {
	if last == nil {
		if planned != nil {
			return planned.Tenths, false
		}
		return 0, false
	}
	sets := working(last.Sets)
	used := topWeight(sets)
	if planned != nil && doneAsPlanned(*planned, sets) {
		return min(used+planned.StepTenths, mostTenths), true
	}
	return used, false
}

// plannedLift is the exercise as a person's regular workouts plan it: the
// first regular, in the order they were made, that has it. Nil when none does.
func plannedLift(regulars []regular, personID int64, exercise string) *regularLift {
	for i := range regulars {
		if regulars[i].PersonID != personID {
			continue
		}
		for j := range regulars[i].Lifts {
			if liftKey(regulars[i].Lifts[j].Exercise) == liftKey(exercise) {
				return &regulars[i].Lifts[j]
			}
		}
	}
	return nil
}

// stepFor is the step a lift gets when no regular workout names one.
func stepFor(exercise string) int {
	if strings.EqualFold(exercise, "deadlift") {
		return stepDeadlift
	}
	return stepDefault
}

// lastSession is the last session of a lift, from sessions oldest first: the
// latest workout that has it. It is the one definition of "the last session":
// the next weight, lastTenths and the strength answer all read it.
func lastSession(sessions []liftSession) *liftSession {
	if len(sessions) == 0 {
		return nil
	}
	return &sessions[len(sessions)-1]
}

// recentOf is the last five sessions, oldest first, each its day and its
// heaviest weight.
func recentOf(sessions []liftSession) []wire.FitnessRecent {
	from := max(0, len(sessions)-recentSessions)
	out := make([]wire.FitnessRecent, 0, len(sessions)-from)
	for i := from; i < len(sessions); i++ {
		out = append(out, wire.FitnessRecent{Day: sessions[i].Day.String(), Tenths: topWeight(sessions[i].Sets)})
	}
	return out
}

// liftKey is how exercises are told apart here: by name, whatever the case.
func liftKey(name string) string { return strings.ToLower(plainText(name)) }

// sessionsByLift is every session of every exercise a person did, oldest
// first, by liftKey.
type sessionsByLift map[int64]map[string][]liftSession

type sessionRow struct {
	PersonID int64
	Workout  int64
	Day      dates.Date
	Lift     string
	Set      set
}

// listLiftSessions reads the last `keep` sessions of each exercise of the
// people asked for, each a workout's sets of one exercise, oldest first. With
// before, only workouts of an earlier day. The bound is in the query, so a
// household's whole history is never read for it.
func listLiftSessions(ctx context.Context, q store.Querier, people []int64, before *dates.Date, keep int) (sessionsByLift, error) {
	rows, err := store.QueryAll(ctx, q, "list fitness lift sessions", func(row store.Row) (sessionRow, error) {
		var r sessionRow
		var reps, seconds *int
		err := row.Scan(&r.PersonID, &r.Workout, &r.Day, &r.Lift, &reps, &seconds, &r.Set.Tenths)
		r.Set.Reps, r.Set.Seconds = deref(reps), deref(seconds)
		return r, err
	}, `
		SELECT person_id, workout_id, day, lift, reps, seconds, tenths FROM (
			SELECT w.person_id, w.id AS workout_id, w.day, s.lift, s.reps, s.seconds, s.tenths, s.lift_order, s.set_no,
				DENSE_RANK() OVER (PARTITION BY w.person_id, s.lift ORDER BY w.day DESC, w.id DESC) AS recency
			FROM fitness_sets s JOIN fitness_workouts w ON w.id = s.workout_id
			WHERE w.person_id = ANY($1) AND ($2::date IS NULL OR w.day < $2) AND NOT s.is_warmup
		) ranked
		WHERE recency <= $3
		ORDER BY person_id, day, workout_id, lift, lift_order, set_no`, people, before, keep)
	if err != nil {
		return nil, err
	}
	return groupSessions(rows), nil
}

// listLiftSessionsBetween reads every session of every exercise a person did
// from a day up to (not on) another, oldest first. The days bound it: at most
// nextDaysAhead of them.
func listLiftSessionsBetween(ctx context.Context, q store.Querier, personID int64, from, until dates.Date) (sessionsByLift, error) {
	rows, err := store.QueryAll(ctx, q, "list fitness lift sessions between", func(row store.Row) (sessionRow, error) {
		var r sessionRow
		var reps, seconds *int
		err := row.Scan(&r.PersonID, &r.Workout, &r.Day, &r.Lift, &reps, &seconds, &r.Set.Tenths)
		r.Set.Reps, r.Set.Seconds = deref(reps), deref(seconds)
		return r, err
	}, `
		SELECT w.person_id, w.id, w.day, s.lift, s.reps, s.seconds, s.tenths
		FROM fitness_sets s JOIN fitness_workouts w ON w.id = s.workout_id
		WHERE w.person_id = $1 AND w.day >= $2 AND w.day < $3 AND NOT s.is_warmup
		ORDER BY w.day, w.id, s.lift, s.lift_order, s.set_no`, personID, from, until)
	if err != nil {
		return nil, err
	}
	return groupSessions(rows), nil
}

// groupSessions turns set rows, ordered by person, day, workout and lift, into
// each person's sessions of each exercise, oldest first.
func groupSessions(rows []sessionRow) sessionsByLift {
	out := sessionsByLift{}
	type key struct {
		person  int64
		lift    string
		workout int64
	}
	var prev key
	for _, r := range rows {
		byLift := out[r.PersonID]
		if byLift == nil {
			byLift = map[string][]liftSession{}
			out[r.PersonID] = byLift
		}
		lk := liftKey(r.Lift)
		list := byLift[lk]
		if k := (key{r.PersonID, lk, r.Workout}); len(list) == 0 || k != prev {
			list = append(list, liftSession{Day: r.Day, Name: r.Lift})
		}
		prev = key{r.PersonID, lk, r.Workout}
		list[len(list)-1].Sets = append(list[len(list)-1].Sets, r.Set)
		byLift[lk] = list
	}
	return out
}

// latestWorkouts is a person's latest workout of each kind and regular workout
// (none among them) before a day, newest first. The latest of a kind is the
// first of that kind.
func latestWorkouts(ctx context.Context, q store.Querier, personID int64, before dates.Date) ([]workout, error) {
	return store.QueryAll(ctx, q, "latest fitness workouts", scanWorkout, `
		WITH latest AS (
			SELECT DISTINCT ON (kind, regular_id) id FROM fitness_workouts
			WHERE person_id = $1 AND day < $2
			ORDER BY kind, regular_id, day DESC, id DESC
		)
		SELECT `+workoutColumns+` FROM fitness_workouts w JOIN latest ON latest.id = w.id
		ORDER BY w.day DESC, w.id DESC`, personID, before)
}

// history is what filling a person's sessions reads, each part once however
// many sessions there are: their regular workouts, and before the first day
// the last session of each lift and the latest workout of each kind and
// regular, and from the first day up to the last every lift session and
// workout. The wall's computer is slow, so a request reads a few rows of each
// rather than a few queries for each session.
type history struct {
	regulars map[int64]*regular
	// liftsBefore is the last session of each lift before from, by liftKey.
	liftsBefore map[string][]liftSession
	// lifts is every session from from up to until, oldest first, by liftKey.
	lifts map[string][]liftSession
	// workoutsBefore is the latest of each kind and regular before from, and
	// workouts every one from from up to until, both newest first.
	workoutsBefore, workouts []workout
}

// loadHistory reads a person's history for the sessions on days from from up
// to and including until: what is before each of those days.
func loadHistory(ctx context.Context, q store.Querier, personID int64, from, until dates.Date) (*history, error) {
	regulars, err := listRegulars(ctx, q, []int64{personID})
	if err != nil {
		return nil, err
	}
	h := &history{regulars: map[int64]*regular{}}
	for i := range regulars {
		h.regulars[regulars[i].ID] = &regulars[i]
	}
	before, err := listLiftSessions(ctx, q, []int64{personID}, &from, 1)
	if err != nil {
		return nil, err
	}
	h.liftsBefore = before[personID]
	if h.workoutsBefore, err = latestWorkouts(ctx, q, personID, from); err != nil {
		return nil, err
	}
	if !until.After(from) {
		return h, nil
	}
	between, err := listLiftSessionsBetween(ctx, q, personID, from, until)
	if err != nil {
		return nil, err
	}
	h.lifts = between[personID]
	if h.workouts, err = listWorkouts(ctx, q, &personID, from, until.AddDays(-1)); err != nil {
		return nil, err
	}
	return h, nil
}

// lastLift is the last session of a lift before day.
func (h *history) lastLift(exercise string, day dates.Date) *liftSession {
	key := liftKey(exercise)
	list := h.lifts[key]
	for i := len(list) - 1; i >= 0; i-- {
		if list[i].Day.Before(day) {
			return &list[i]
		}
	}
	return lastSession(h.liftsBefore[key])
}

// lastWorkout is the latest workout of a kind before day, of one regular
// workout when one is given.
func (h *history) lastWorkout(kind string, regularID *int64, day dates.Date) *workout {
	for _, list := range [][]workout{h.workouts, h.workoutsBefore} {
		for i := range list {
			w := &list[i]
			if w.Kind == kind && w.Day.Before(day) && (regularID == nil || (w.RegularID != nil && *w.RegularID == *regularID)) {
				return w
			}
		}
	}
	return nil
}

// doneOn says whether a workout of a kind is logged on day, a day from from
// up to until.
func (h *history) doneOn(day dates.Date, kind string) bool {
	for i := range h.workouts {
		if h.workouts[i].Day == day && h.workouts[i].Kind == kind {
			return true
		}
	}
	return false
}

// ------------------------------------------------------------------ route

func (s *Service) nextRoutes(api huma.API) {
	huma.Register(api, kit.Op("get-fitness-next", http.MethodGet, "/fitness/next", "The next session, filled for its form", "Fitness", auth.CapWall,
		kit.Describe("The next session of `kind` for `personId` on `day` (today when left out), filled for the form that logs it: the regular workout the plan names for that weekday "+
			"(or the one asked for with `regularId`), its name, a run's planned distance, and each exercise with its sets, reps or seconds, the weight to lift and the step, "+
			"and the last session of the lift before that day. The weight to lift is the weight last used plus the step when the last session went as planned (every planned set at its planned reps or seconds), "+
			"else the weight last used again. 404 for a person the reader may not see; 422 for a day more than 13 days ahead, or a regular that is not that person's or not that kind.")), s.next)
	huma.Register(api, kit.Op("list-fitness-coming", http.MethodGet, "/fitness/coming", "The coming sessions, each filled for its form", "Fitness", auth.CapWall,
		kit.Describe("Every session `personId`'s plan has from today through 13 days on, in order, each filled as the next session is (its regular workout, a run's planned distance, "+
			"each exercise's weight to lift and the last session before its day). Today's sessions of a kind already done are left out. 404 for a person the reader may not see.")), s.coming)
	huma.Register(api, kit.Op("check-fitness-next-after", http.MethodPost, "/fitness/next/after", "What a session being entered would mean next time", "Fitness", auth.CapWall,
		kit.Quiet("it only answers from what it is sent and keeps nothing"),
		kit.Describe("For the exercises of a session as they are being entered, the same answer the next session gives after it is logged: for each, whether every planned set was done at its planned reps "+
			"or seconds, and the weight to lift next time (the weight used plus the step when as planned, else the weight used again). Judged against the regular workout asked for with `regularId`, "+
			"else the person's first regular workout that has the exercise; an exercise none plans is not as planned and repeats. Read by exactly who may read the next session of that person: "+
			"404 for a person the reader may not see. Keeps nothing and adds nothing to the log. 422 for a regular that is not that person's lift, an exercise with no name, or a set with reps and seconds or neither.")), s.nextAfter)
}

type nextInput struct {
	PersonID  int64  `query:"personId" minimum:"1" required:"true"`
	Kind      string `query:"kind" enum:"run,lift" required:"true"`
	Day       string `query:"day" doc:"YYYY-MM-DD, at most 13 days after today. Left out, today."`
	RegularID int64  `query:"regularId" minimum:"1" doc:"Fill from this regular workout of the person instead of the one the plan names."`
}

// nextDaysAhead is how far ahead the next session may be asked for: to the
// end of next week from a Monday.
const nextDaysAhead = 13

type nextOutput struct{ Body wire.FitnessNext }

func (s *Service) next(ctx context.Context, in *nextInput) (*nextOutput, error) {
	fail := func(err error) (*nextOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fail(err)
	}
	day := local.Today
	if in.Day != "" {
		if day, err = kit.ParseDate("day", in.Day); err != nil {
			return fail(err)
		}
		// A day ahead is read for the session coming up, this week and next.
		if day.After(local.Today.AddDays(nextDaysAhead)) {
			return fail(kit.Invalid(sentenceFarAhead))
		}
	}
	people, _, err := s.visible(ctx)
	if err != nil {
		return fail(err)
	}
	if !canSee(people, in.PersonID) {
		return fail(fmt.Errorf("fitness: next of %d: %w", in.PersonID, store.ErrNotFound))
	}
	plan, err := listPlans(ctx, s.deps.DB, &in.PersonID)
	if err != nil {
		return fail(fmt.Errorf("fitness: next: %w", err))
	}
	isPlanned, regularID := false, (*int64)(nil)
	for _, p := range plan {
		if p.Weekday == day.Weekday() && p.Kind == in.Kind {
			isPlanned, regularID = true, p.RegularID
		}
	}
	if in.RegularID != 0 {
		id := in.RegularID
		regularID = &id
	}
	h, err := loadHistory(ctx, s.deps.DB, in.PersonID, day, day)
	if err != nil {
		return fail(fmt.Errorf("fitness: next: %w", err))
	}
	set, err := kit.Settings(ctx, s.deps.DB, moduleID, defaults())
	if err != nil {
		return fail(fmt.Errorf("fitness: next: %w", err))
	}
	out, err := h.fill(in.PersonID, day, in.Kind, isPlanned, regularID, set)
	if err != nil {
		return fail(err)
	}
	return &nextOutput{Body: out}, nil
}

// fill is the session of kind for the person on day, filled for the form that
// logs it: from regularID when there is one, each lift's weight to lift and
// the last session before that day, and the warmups a session started from
// it is filled with (set is the household's unit and bar). 422 for a regular that is not the
// person's or not that kind.
func (h *history) fill(personID int64, day dates.Date, kind string, isPlanned bool, regularID *int64, set Settings) (wire.FitnessNext, error) {
	out := wire.FitnessNext{PersonID: personID, Day: day.String(), Kind: kind, IsPlanned: isPlanned, Lifts: []wire.FitnessNextLift{}}
	var reg *regular
	if regularID != nil {
		reg = h.regulars[*regularID]
		if reg == nil || reg.Kind != kind {
			return out, kit.Invalid(sentenceRegularNotYou)
		}
		out.RegularID, out.Name, out.HundredthMiles = regularID, reg.Name, reg.HundredthMiles
	}
	if reg != nil && reg.Kind == kindLift {
		for i := range reg.Lifts {
			planned := reg.Lifts[i]
			last := h.lastLift(planned.Exercise, day)
			weight, asPlanned := nextWeight(&planned, last)
			item := wire.FitnessNextLift{
				Exercise: planned.Exercise, Sets: planned.Sets, Reps: planned.Reps, Seconds: planned.Seconds,
				Tenths: weight, StepTenths: planned.StepTenths, IsAsPlanned: asPlanned,
				Warmups: len(warmupsOf(&planned, weight, set)),
			}
			if last != nil {
				top := topWeight(last.Sets)
				item.LastTenths, item.LastDay = &top, last.Day.String()
			}
			out.Lifts = append(out.Lifts, item)
		}
	}
	last := h.lastWorkout(kind, regularID, day)
	if last == nil && regularID != nil {
		last = h.lastWorkout(kind, nil, day)
	}
	if last != nil {
		w := toWire(*last)
		out.Last = &w
	}
	return out, nil
}

type comingInput struct {
	PersonID int64 `query:"personId" minimum:"1" required:"true"`
}

type comingOutput struct{ Body wire.FitnessComing }

// coming is every session a person's plan has from today through 13 days on,
// in order, each filled as the next session is; today's sessions already done
// are left out.
func (s *Service) coming(ctx context.Context, in *comingInput) (*comingOutput, error) {
	fail := func(err error) (*comingOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fail(err)
	}
	people, _, err := s.visible(ctx)
	if err != nil {
		return fail(err)
	}
	if !canSee(people, in.PersonID) {
		return fail(fmt.Errorf("fitness: coming of %d: %w", in.PersonID, store.ErrNotFound))
	}
	plan, err := listPlans(ctx, s.deps.DB, &in.PersonID)
	if err != nil {
		return fail(fmt.Errorf("fitness: coming: %w", err))
	}
	today := local.Today
	h, err := loadHistory(ctx, s.deps.DB, in.PersonID, today, today.AddDays(nextDaysAhead))
	if err != nil {
		return fail(fmt.Errorf("fitness: coming: %w", err))
	}
	set, err := kit.Settings(ctx, s.deps.DB, moduleID, defaults())
	if err != nil {
		return fail(fmt.Errorf("fitness: coming: %w", err))
	}
	out := wire.FitnessComing{PersonID: in.PersonID, Sessions: []wire.FitnessNext{}}
	for ahead := 0; ahead <= nextDaysAhead; ahead++ {
		day := today.AddDays(ahead)
		for _, p := range plan {
			if p.Weekday != day.Weekday() || (ahead == 0 && h.doneOn(day, p.Kind)) {
				continue
			}
			next, err := h.fill(in.PersonID, day, p.Kind, true, p.RegularID, set)
			if err != nil {
				return fail(err)
			}
			out.Sessions = append(out.Sessions, next)
		}
	}
	return &comingOutput{Body: out}, nil
}

type nextAfterInput struct{ Body wire.FitnessNextAfterInput }

type nextAfterOutput struct{ Body wire.FitnessNextAfter }

// nextAfter answers for the form that logs a workout, so it follows the rules
// of a write: a kid-locked screen answers 423 (the PIN prompt covers it and the
// logging together) and a read-only token 403. It is not EvenLocked on purpose.
func (s *Service) nextAfter(ctx context.Context, in *nextAfterInput) (*nextAfterOutput, error) {
	fail := func(err error) (*nextAfterOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	b := in.Body
	people, _, err := s.visible(ctx)
	if err != nil {
		return fail(err)
	}
	if !canSee(people, b.PersonID) {
		return fail(fmt.Errorf("fitness: next after of %d: %w", b.PersonID, store.ErrNotFound))
	}
	regulars, err := listRegulars(ctx, s.deps.DB, []int64{b.PersonID})
	if err != nil {
		return fail(fmt.Errorf("fitness: next after: %w", err))
	}
	if b.RegularID != nil {
		r, err := s.regularFor(ctx, s.deps.DB, *b.RegularID, b.PersonID, kindLift)
		if err != nil {
			return fail(err)
		}
		regulars = []regular{r}
	}
	out := wire.FitnessNextAfter{Lifts: make([]wire.FitnessNextAfterLift, 0, len(b.Lifts))}
	for _, l := range b.Lifts {
		name := plainText(l.Name)
		if name == "" {
			return fail(kit.Invalid(sentenceLiftName))
		}
		entered := liftSession{Sets: make([]set, 0, len(l.Sets))}
		for _, st := range l.Sets {
			if (st.Reps > 0) == (st.Seconds > 0) {
				return fail(kit.Invalid(sentenceSet))
			}
			entered.Sets = append(entered.Sets, set{Reps: st.Reps, Seconds: st.Seconds, Tenths: st.Tenths, Warmup: st.IsWarmup})
		}
		next, asPlanned := nextWeight(plannedLift(regulars, b.PersonID, name), &entered)
		out.Lifts = append(out.Lifts, wire.FitnessNextAfterLift{Exercise: name, IsAsPlanned: asPlanned, NextTenths: next})
	}
	return &nextAfterOutput{Body: out}, nil
}
