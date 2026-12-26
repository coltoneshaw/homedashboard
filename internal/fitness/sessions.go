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

// A live session is a lift a parent starts and fills in set by set, or a run
// that is one set with its distance and its time. Each person has at most one
// open; finishing a lift makes a workout of the sets marked done, finishing a
// run logs the run, and either drops the session.

// sessionRoutes registers the live session endpoints.
func (s *Service) sessionRoutes(api huma.API) {
	huma.Register(api, kit.Op("list-fitness-sessions", http.MethodGet, "/fitness/sessions", "Workouts going on now", "Fitness", auth.CapWall,
		kit.Describe("The open sessions of everyone the reader may see, or one person's with `personId`. "+
			"404 for a person the reader may not see.")), s.sessions)
	huma.Register(api, kit.Op("start-fitness-session", http.MethodPost, "/fitness/sessions", "Start a lift or a run", "Fitness", auth.CapParent,
		kit.Status(http.StatusCreated), kit.Tells(eventSession, ID),
		kit.Describe("Starts a live session for a parent with the sets they mean to do, none done yet. "+
			"409 when they have one open already.")), s.startSession)
	huma.Register(api, kit.Op("change-fitness-session-set", http.MethodPatch, "/fitness/sessions/{id}/sets/{n}", "Change a set of a lift going on", "Fitness", auth.CapParent,
		kit.Tells(eventSession, ID),
		kit.Describe("Replaces one set's reps or seconds, weight and done mark. `n` counts the session's sets from 1. "+
			"404 for no such session or set.")), s.changeSessionSet)
	huma.Register(api, kit.Op("add-fitness-session-set", http.MethodPost, "/fitness/sessions/{id}/lifts/{name}/sets", "Add a set to a lift going on", "Fitness", auth.CapParent,
		kit.Status(http.StatusCreated), kit.Tells(eventSession, ID),
		kit.Describe("Adds a set after the last set of the exercise `name`, with that set's reps or seconds and weight, not done. "+
			"The sets after it move down one. 404 for no such session or exercise; 422 when the session holds 400 sets.")), s.addSessionSet)
	huma.Register(api, kit.Op("add-fitness-session-lift", http.MethodPost, "/fitness/sessions/{id}/lifts", "Add an exercise to a lift going on", "Fitness", auth.CapParent,
		kit.Status(http.StatusCreated), kit.Tells(eventSession, ID),
		kit.Describe("Adds an exercise after the last one: so many sets alike, none done, and on a bar its regular plans the warmup ramp before them. "+
			"404 for no such session; 422 for an exercise it has already, a 21st exercise or more than 400 sets.")), s.addSessionLift)
	huma.Register(api, kit.Op("remove-fitness-session-set", http.MethodDelete, "/fitness/sessions/{id}/sets/{n}", "Remove a set of a lift going on", "Fitness", auth.CapParent,
		kit.Tells(eventSession, ID),
		kit.Describe("Removes one set, done or not. The sets after it move up one, so `n` keeps counting the session's sets from 1. "+
			"404 for no such session or set; 422 for the only set of its exercise.")), s.removeSessionSet)
	s.sessionLiftRoutes(api)
	huma.Register(api, kit.Op("finish-fitness-session", http.MethodPost, "/fitness/sessions/{id}/finish", "Finish a lift or a run", "Fitness", auth.CapParent,
		kit.Tells(eventLogged, ID),
		kit.Describe("Logs the session for today and drops it: a lift with only the sets marked done, adding \"Logged a lift\" to the person's log, "+
			"a run with its distance and time, adding \"Logged a run\". 422 for a lift with no set done.")), s.finishSession)
	huma.Register(api, kit.Op("remove-fitness-session", http.MethodDelete, "/fitness/sessions/{id}", "Drop a lift going on", "Fitness", auth.CapParent,
		kit.Status(http.StatusNoContent), kit.Tells(eventSession, ID),
		kit.Describe("Drops a live session and its sets without logging anything. 404 when there is none.")), s.removeSession)
}

// session is one live session as kept.
type session struct {
	ID        int64
	PersonID  int64
	RegularID *int64
	Kind      string
	Title     string
	StartedAt time.Time
	Sets      []sessionSet
}

// sessionSet is one kept set of a live session.
type sessionSet struct {
	N       int
	Order   int
	Lift    string
	Reps    int
	Seconds int
	Tenths  int
	Done    bool
	Warmup  bool
	// HundredthMiles is a run's distance; a lift's sets have none.
	HundredthMiles int
}

type sessionsInput struct{ kit.ForPerson }

type sessionsOutput struct{ Body wire.FitnessSessions }

func (s *Service) sessions(ctx context.Context, in *sessionsInput) (*sessionsOutput, error) {
	fail := func(err error) (*sessionsOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	people, _, err := s.visible(ctx)
	if err != nil {
		return fail(err)
	}
	if id, ok := in.Person(); ok && !canSee(people, id) {
		return fail(fmt.Errorf("fitness: sessions of %d: %w", id, store.ErrNotFound))
	}
	found, err := listSessions(ctx, s.deps.DB)
	if err != nil {
		return fail(fmt.Errorf("fitness: sessions: %w", err))
	}
	only, one := in.Person()
	out := wire.FitnessSessions{Sessions: []wire.FitnessSession{}}
	for _, ss := range found {
		if !canSee(people, ss.PersonID) || (one && ss.PersonID != only) {
			continue
		}
		out.Sessions = append(out.Sessions, sessionWire(ss))
	}
	return &sessionsOutput{Body: out}, nil
}

type startSessionInput struct{ Body wire.FitnessSessionInput }

type sessionOutput struct{ Body wire.FitnessSession }

func (s *Service) startSession(ctx context.Context, in *startSessionInput) (*sessionOutput, error) {
	fail := func(err error) (*sessionOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	if err := s.keeper(ctx, in.Body.PersonID); err != nil {
		return fail(err)
	}
	title := plainText(in.Body.Title)
	lifts := in.Body.Lifts
	kind := kindLift
	var run *plannedSet
	if in.Body.RegularID != nil {
		// A run regular starts a run; regularFor then says no to anyone else's.
		if peek, err := getRegular(ctx, s.deps.DB, *in.Body.RegularID); err == nil && peek.Kind == kindRun {
			kind = kindRun
		}
		r, err := s.regularFor(ctx, s.deps.DB, *in.Body.RegularID, in.Body.PersonID, kind)
		if err != nil {
			return fail(err)
		}
		if title == "" {
			title = r.Name
		}
		switch {
		case kind == kindRun:
			st, err := s.plannedRun(ctx, &r)
			if err != nil {
				return fail(err)
			}
			run = &st
		case len(lifts) == 0:
			if lifts, err = s.prefilled(ctx, &r); err != nil {
				return fail(err)
			}
		}
	}
	var sets []plannedSet
	if run != nil {
		sets = []plannedSet{*run}
	} else {
		var err error
		if sets, err = sessionSetsOf(lifts); err != nil {
			return fail(err)
		}
	}
	var out session
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		now := s.deps.Clock.Now()
		id, err := store.QueryOne(ctx, tx, "start fitness session", store.Value[int64], `
			INSERT INTO fitness_sessions (person_id, regular_id, kind, title, started_at, touched_at)
			VALUES ($1, $2, $3, $4, $5, $5) RETURNING id`, in.Body.PersonID, in.Body.RegularID, kind, title, now)
		if err != nil {
			return err
		}
		for _, st := range sets {
			if err := store.Exec(ctx, tx, "keep fitness session set", `
				INSERT INTO fitness_session_sets (session_id, set_no, lift_order, lift, reps, seconds, tenths, is_warmup, hundredth_miles)
				VALUES ($1, $2, $3, $4, NULLIF($5, 0), NULLIF($6, 0), $7, $8, NULLIF($9, 0))`,
				id, st.N, st.order, st.Lift, st.Reps, st.Seconds, st.Tenths, st.Warmup, st.HundredthMiles); err != nil {
				return err
			}
		}
		out, err = getSession(ctx, tx, id, false)
		return err
	})
	if errors.Is(err, store.ErrConflict) {
		return fail(kit.Refuse(sentenceSessionOpen))
	}
	if err != nil {
		return fail(regularGone(newWorkout{RegularID: in.Body.RegularID}, fmt.Errorf("fitness: start session: %w", err)))
	}
	return &sessionOutput{Body: sessionWire(out)}, nil
}

// plannedSet is a set to start a session with, and its exercise's place.
type plannedSet struct {
	sessionSet
	order int
}

// sessionSetsOf checks the exercises a session starts with, as a logged lift
// is checked, and numbers their sets from 1 across the session.
// maxSessionSets is as many sets as a session holds, the schema's CHECK on
// set_no: 20 exercises of 20 sets. A session filled from a regular adds a
// warmup ramp to each, so it can ask for more.
const maxSessionSets = 400

func sessionSetsOf(lifts []wire.FitnessLift) ([]plannedSet, error) {
	if len(lifts) == 0 {
		return nil, kit.Invalid(sentenceLift)
	}
	var out []plannedSet
	seen := map[string]bool{}
	for i, l := range lifts {
		name := plainText(l.Name)
		if name == "" {
			return nil, kit.Invalid(sentenceLiftName)
		}
		key := strings.ToLower(name)
		if seen[key] {
			return nil, kit.Invalid(sentenceLiftTwice)
		}
		seen[key] = true
		for _, st := range l.Sets {
			if (st.Reps > 0) == (st.Seconds > 0) {
				return nil, kit.Invalid(sentenceSet)
			}
			if len(out) == maxSessionSets {
				return nil, kit.Invalid(sentenceSessionMany)
			}
			out = append(out, plannedSet{
				sessionSet: sessionSet{N: len(out) + 1, Lift: name, Reps: st.Reps, Seconds: st.Seconds, Tenths: st.Tenths, Warmup: st.IsWarmup},
				order:      i + 1,
			})
		}
	}
	return out, nil
}

type changeSessionSetInput struct {
	ID   int64 `path:"id" minimum:"1"`
	N    int   `path:"n" minimum:"1" maximum:"400"`
	Body wire.FitnessSessionSetInput
}

func (s *Service) changeSessionSet(ctx context.Context, in *changeSessionSetInput) (*sessionOutput, error) {
	fail := func(err error) (*sessionOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	if err := s.sessionKeeper(ctx, in.ID); err != nil {
		return fail(err)
	}
	var out session
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		ss, err := getSession(ctx, tx, in.ID, true)
		if err != nil {
			return err
		}
		if err := setFits(ss.Kind, in.Body); err != nil {
			return err
		}
		if err := store.ExecOne(ctx, tx, fmt.Sprintf("change fitness session %d set %d", in.ID, in.N), `
			UPDATE fitness_session_sets SET reps = NULLIF($3, 0), seconds = NULLIF($4, 0), tenths = $5, done = $6, is_warmup = $7,
				hundredth_miles = NULLIF($8, 0)
			WHERE session_id = $1 AND set_no = $2`,
			in.ID, in.N, in.Body.Reps, in.Body.Seconds, in.Body.Tenths, in.Body.Done, in.Body.IsWarmup, in.Body.HundredthMiles); err != nil {
			return err
		}
		if err := store.ExecOne(ctx, tx, fmt.Sprintf("touch fitness session %d", in.ID),
			`UPDATE fitness_sessions SET touched_at = $2 WHERE id = $1`, in.ID, s.deps.Clock.Now()); err != nil {
			return err
		}
		out, err = getSession(ctx, tx, in.ID, false)
		return err
	})
	if err != nil {
		return fail(fmt.Errorf("fitness: change session set: %w", err))
	}
	return &sessionOutput{Body: sessionWire(out)}, nil
}

type addSessionSetInput struct {
	ID   int64  `path:"id" minimum:"1"`
	Name string `path:"name" minLength:"1" maxLength:"40"`
}

// addSessionSet copies the exercise's last set to just after it. The primary
// key is checked row by row, so the sets after it move down one at a time
// from the end.
func (s *Service) addSessionSet(ctx context.Context, in *addSessionSetInput) (*sessionOutput, error) {
	fail := func(err error) (*sessionOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	if err := s.sessionKeeper(ctx, in.ID); err != nil {
		return fail(err)
	}
	var out session
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		ss, err := getSession(ctx, tx, in.ID, true)
		if err != nil {
			return err
		}
		if ss.Kind == kindRun {
			return kit.Invalid(sentenceRunOneSet)
		}
		last := 0
		for _, st := range ss.Sets {
			if strings.EqualFold(st.Lift, plainText(in.Name)) {
				last = st.N
			}
		}
		if last == 0 {
			return fmt.Errorf("fitness session %d has no %q: %w", in.ID, in.Name, store.ErrNotFound)
		}
		if len(ss.Sets) >= maxSessionSets {
			return kit.Invalid(sentenceSessionMany)
		}
		for n := ss.Sets[len(ss.Sets)-1].N; n > last; n-- {
			if err := store.ExecOne(ctx, tx, fmt.Sprintf("move fitness session %d set %d", in.ID, n),
				`UPDATE fitness_session_sets SET set_no = set_no + 1 WHERE session_id = $1 AND set_no = $2`, in.ID, n); err != nil {
				return err
			}
		}
		if err := store.ExecOne(ctx, tx, fmt.Sprintf("add fitness session %d set %d", in.ID, last+1), `
			INSERT INTO fitness_session_sets (session_id, set_no, lift_order, lift, reps, seconds, tenths, done, is_warmup)
			SELECT session_id, $3, lift_order, lift, reps, seconds, tenths, false, is_warmup
			FROM fitness_session_sets WHERE session_id = $1 AND set_no = $2`,
			in.ID, last, last+1); err != nil {
			return err
		}
		if err := store.ExecOne(ctx, tx, fmt.Sprintf("touch fitness session %d", in.ID),
			`UPDATE fitness_sessions SET touched_at = $2 WHERE id = $1`, in.ID, s.deps.Clock.Now()); err != nil {
			return err
		}
		out, err = getSession(ctx, tx, in.ID, false)
		return err
	})
	if err != nil {
		return fail(fmt.Errorf("fitness: add session set: %w", err))
	}
	return &sessionOutput{Body: sessionWire(out)}, nil
}

type removeSessionSetInput struct {
	ID int64 `path:"id" minimum:"1"`
	N  int   `path:"n" minimum:"1" maximum:"400"`
}

// removeSessionSet drops one set and renumbers the sets after it, so a set's
// number stays its place in the session. The primary key is checked row by
// row, so they move up one at a time from the front.
func (s *Service) removeSessionSet(ctx context.Context, in *removeSessionSetInput) (*sessionOutput, error) {
	fail := func(err error) (*sessionOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	if err := s.sessionKeeper(ctx, in.ID); err != nil {
		return fail(err)
	}
	var out session
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		ss, err := getSession(ctx, tx, in.ID, true)
		if err != nil {
			return err
		}
		if ss.Kind == kindRun {
			return kit.Invalid(sentenceRunOneSet)
		}
		var gone *sessionSet
		same := 0
		for i := range ss.Sets {
			if ss.Sets[i].N == in.N {
				gone = &ss.Sets[i]
			}
		}
		if gone == nil {
			return fmt.Errorf("fitness session %d has no set %d: %w", in.ID, in.N, store.ErrNotFound)
		}
		all := 0
		for _, st := range ss.Sets {
			if st.Lift != gone.Lift {
				continue
			}
			all++
			if !st.Warmup {
				same++
			}
		}
		if all < 2 || (!gone.Warmup && same < 2) {
			return kit.Invalid(sentenceSessionLastSet)
		}
		if err := store.ExecOne(ctx, tx, fmt.Sprintf("remove fitness session %d set %d", in.ID, in.N),
			`DELETE FROM fitness_session_sets WHERE session_id = $1 AND set_no = $2`, in.ID, in.N); err != nil {
			return err
		}
		for n := in.N + 1; n <= ss.Sets[len(ss.Sets)-1].N; n++ {
			if err := store.ExecOne(ctx, tx, fmt.Sprintf("move fitness session %d set %d", in.ID, n),
				`UPDATE fitness_session_sets SET set_no = set_no - 1 WHERE session_id = $1 AND set_no = $2`, in.ID, n); err != nil {
				return err
			}
		}
		if err := store.ExecOne(ctx, tx, fmt.Sprintf("touch fitness session %d", in.ID),
			`UPDATE fitness_sessions SET touched_at = $2 WHERE id = $1`, in.ID, s.deps.Clock.Now()); err != nil {
			return err
		}
		out, err = getSession(ctx, tx, in.ID, false)
		return err
	})
	if err != nil {
		return fail(fmt.Errorf("fitness: remove session set: %w", err))
	}
	return &sessionOutput{Body: sessionWire(out)}, nil
}

type addSessionLiftInput struct {
	ID   int64 `path:"id" minimum:"1"`
	Body wire.FitnessSessionLiftInput
}

// maxSessionLifts is as many exercises as a session holds, the schema's CHECK
// on lift_order.
const maxSessionLifts = 20

func (s *Service) addSessionLift(ctx context.Context, in *addSessionLiftInput) (*sessionOutput, error) {
	fail := func(err error) (*sessionOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	if err := s.sessionKeeper(ctx, in.ID); err != nil {
		return fail(err)
	}
	name := plainText(in.Body.Name)
	if name == "" {
		return fail(kit.Invalid(sentenceLiftName))
	}
	if (in.Body.Reps > 0) == (in.Body.Seconds > 0) {
		return fail(kit.Invalid(sentenceSet))
	}
	set, err := kit.Settings(ctx, s.deps.DB, moduleID, defaults())
	if err != nil {
		return fail(fmt.Errorf("fitness: add session lift: %w", err))
	}
	var out session
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		ss, err := getSession(ctx, tx, in.ID, true)
		if err != nil {
			return err
		}
		if ss.Kind == kindRun {
			return kit.Invalid(sentenceRunOneSet)
		}
		lifts := map[string]bool{}
		for _, st := range ss.Sets {
			lifts[liftKey(st.Lift)] = true
		}
		if lifts[liftKey(name)] {
			return kit.Invalid(sentenceLiftTwice)
		}
		if len(lifts) >= maxSessionLifts {
			return kit.Invalid(sentenceLiftsMany)
		}
		sets, err := newLiftSets(ctx, tx, ss.PersonID, name, in.Body, set)
		if err != nil {
			return err
		}
		if len(ss.Sets)+len(sets) > maxSessionSets {
			return kit.Invalid(sentenceSessionMany)
		}
		order, err := store.QueryOne(ctx, tx, fmt.Sprintf("next fitness session %d exercise", in.ID), store.Value[int], `
			SELECT COALESCE(MAX(lift_order), 0) + 1 FROM fitness_session_sets WHERE session_id = $1`, in.ID)
		if err != nil {
			return err
		}
		for i, st := range sets {
			n := len(ss.Sets) + i + 1
			if err := store.ExecOne(ctx, tx, fmt.Sprintf("add fitness session %d set %d", in.ID, n), `
				INSERT INTO fitness_session_sets (session_id, set_no, lift_order, lift, reps, seconds, tenths, is_warmup)
				VALUES ($1, $2, $3, $4, NULLIF($5, 0), NULLIF($6, 0), $7, $8)`,
				in.ID, n, order, name, st.Reps, st.Seconds, st.Tenths, st.IsWarmup); err != nil {
				return err
			}
		}
		if err := store.ExecOne(ctx, tx, fmt.Sprintf("touch fitness session %d", in.ID),
			`UPDATE fitness_sessions SET touched_at = $2 WHERE id = $1`, in.ID, s.deps.Clock.Now()); err != nil {
			return err
		}
		out, err = getSession(ctx, tx, in.ID, false)
		return err
	})
	if err != nil {
		return fail(fmt.Errorf("fitness: add session lift: %w", err))
	}
	return &sessionOutput{Body: sessionWire(out)}, nil
}

// newLiftSets is the sets of an exercise added to a session: the warmup ramp
// its regular plans at the weight asked, then the working sets.
func newLiftSets(ctx context.Context, q store.Querier, personID int64, name string, in wire.FitnessSessionLiftInput, set Settings) ([]wire.FitnessSet, error) {
	regulars, err := listRegulars(ctx, q, []int64{personID})
	if err != nil {
		return nil, err
	}
	sets := []wire.FitnessSet{}
	if planned := plannedLift(regulars, personID, name); planned != nil {
		sets = warmupsOf(planned, in.Tenths, set)
	}
	for range in.Sets {
		sets = append(sets, wire.FitnessSet{Reps: in.Reps, Seconds: in.Seconds, Tenths: in.Tenths})
	}
	return sets, nil
}

type finishSessionInput struct{ kit.IDPath }

func (s *Service) finishSession(ctx context.Context, in *finishSessionInput) (*logOutput, error) {
	fail := func(err error) (*logOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	if err := s.sessionKeeper(ctx, in.ID); err != nil {
		return fail(err)
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fail(err)
	}
	var (
		w workout
		n newWorkout
	)
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		ss, err := getSession(ctx, tx, in.ID, true)
		if err != nil {
			return err
		}
		if ss.Kind == kindRun {
			n = finishedRun(ss, local.Today)
		} else if n = finishedWorkout(ss, local.Today); len(n.Lifts) == 0 {
			return kit.Invalid(sentenceNothingDone)
		}
		id, err := insertWorkout(ctx, tx, n, s.deps.Clock.Now())
		if err != nil {
			return err
		}
		if err := store.ExecOne(ctx, tx, fmt.Sprintf("drop fitness session %d", in.ID),
			`DELETE FROM fitness_sessions WHERE id = $1`, in.ID); err != nil {
			return err
		}
		w, err = getWorkout(ctx, tx, id)
		return err
	})
	if err != nil {
		return fail(regularGone(n, fmt.Errorf("fitness: finish session: %w", err)))
	}
	kit.Logs(ctx, kit.LogLine{PersonID: w.PersonID, Kind: "logged", Title: loggedTitle(w.Kind), Thing: personThing(w.PersonID)})
	out, err := s.detail(ctx, w)
	if err != nil {
		return fail(err)
	}
	return &logOutput{Body: out}, nil
}

// finishedWorkout is the lift a session logs: its sets marked done, in
// order, under their exercises. An exercise with no set done is left out.
func finishedWorkout(ss session, day dates.Date) newWorkout {
	n := newWorkout{PersonID: ss.PersonID, Day: day, Kind: kindLift, Title: ss.Title, RegularID: ss.RegularID, Source: sourceHand}
	for _, st := range ss.Sets {
		if !st.Done {
			continue
		}
		if len(n.Lifts) == 0 || n.Lifts[len(n.Lifts)-1].Name != st.Lift {
			n.Lifts = append(n.Lifts, lift{Name: st.Lift})
		}
		last := &n.Lifts[len(n.Lifts)-1]
		last.Sets = append(last.Sets, set{Reps: st.Reps, Seconds: st.Seconds, Tenths: st.Tenths, Warmup: st.Warmup})
	}
	return n
}

type removeSessionInput struct{ kit.IDPath }

func (s *Service) removeSession(ctx context.Context, in *removeSessionInput) (*struct{}, error) {
	fail := func(err error) (*struct{}, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	if err := s.sessionKeeper(ctx, in.ID); err != nil {
		return fail(err)
	}
	if err := store.ExecOne(ctx, s.deps.DB, fmt.Sprintf("drop fitness session %d", in.ID),
		`DELETE FROM fitness_sessions WHERE id = $1`, in.ID); err != nil {
		return fail(fmt.Errorf("fitness: remove session: %w", err))
	}
	return nil, nil
}

// sessionKeeper checks that the signed-in parent may keep the person's
// training whose session this is. 404 for no such session.
func (s *Service) sessionKeeper(ctx context.Context, id int64) error {
	personID, err := store.QueryOne(ctx, s.deps.DB, fmt.Sprintf("fitness session %d owner", id), store.Value[int64],
		`SELECT person_id FROM fitness_sessions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("fitness: session %d: %w", id, err)
	}
	return s.keeper(ctx, personID)
}

const sessionColumns = `s.id, s.person_id, s.regular_id, s.kind, s.title, s.started_at`

func scanSession(row store.Row) (session, error) {
	var ss session
	err := row.Scan(&ss.ID, &ss.PersonID, &ss.RegularID, &ss.Kind, &ss.Title, &ss.StartedAt)
	return ss, err
}

func scanSessionSet(row store.Row) (sessionSet, error) {
	var st sessionSet
	err := row.Scan(&st.N, &st.Order, &st.Lift, &st.Reps, &st.Seconds, &st.Tenths, &st.Done, &st.Warmup, &st.HundredthMiles)
	return st, err
}

const sessionSetColumns = `set_no, lift_order, lift, COALESCE(reps, 0), COALESCE(seconds, 0), tenths, done, is_warmup, COALESCE(hundredth_miles, 0)`

// getSession reads one session and its sets; lock holds its row to the end
// of the transaction, so two finishes cannot both log it.
func getSession(ctx context.Context, q store.Querier, id int64, lock bool) (session, error) {
	query := `SELECT ` + sessionColumns + ` FROM fitness_sessions s WHERE s.id = $1`
	if lock {
		query += ` FOR UPDATE`
	}
	ss, err := store.QueryOne(ctx, q, fmt.Sprintf("get fitness session %d", id), scanSession, query, id)
	if err != nil {
		return session{}, err
	}
	ss.Sets, err = store.QueryAll(ctx, q, fmt.Sprintf("fitness session %d sets", id), scanSessionSet,
		`SELECT `+sessionSetColumns+` FROM fitness_session_sets WHERE session_id = $1 ORDER BY set_no`, id)
	return ss, err
}

// listSessions reads every open session and its sets, oldest first.
func listSessions(ctx context.Context, q store.Querier) ([]session, error) {
	found, err := store.QueryAll(ctx, q, "list fitness sessions", scanSession,
		`SELECT `+sessionColumns+` FROM fitness_sessions s ORDER BY s.started_at, s.id`)
	if err != nil {
		return nil, err
	}
	type owned struct {
		sessionSet
		SessionID int64
	}
	sets, err := store.QueryAll(ctx, q, "list fitness session sets", func(row store.Row) (owned, error) {
		var o owned
		err := row.Scan(&o.SessionID, &o.N, &o.Order, &o.Lift, &o.Reps, &o.Seconds, &o.Tenths, &o.Done, &o.Warmup, &o.HundredthMiles)
		return o, err
	}, `SELECT session_id, `+sessionSetColumns+` FROM fitness_session_sets ORDER BY session_id, set_no`)
	if err != nil {
		return nil, err
	}
	for i := range found {
		for _, o := range sets {
			if o.SessionID == found[i].ID {
				found[i].Sets = append(found[i].Sets, o.sessionSet)
			}
		}
	}
	return found, nil
}

// sessionWire is a session as the wire carries it, its sets under their
// exercises in order.
func sessionWire(ss session) wire.FitnessSession {
	out := wire.FitnessSession{ID: ss.ID, PersonID: ss.PersonID, RegularID: ss.RegularID, Kind: ss.Kind, Title: ss.Title, StartedAt: ss.StartedAt, Lifts: []wire.FitnessSessionLift{}}
	for _, st := range ss.Sets {
		i := slices.IndexFunc(out.Lifts, func(l wire.FitnessSessionLift) bool { return l.Name == st.Lift })
		if i < 0 {
			out.Lifts = append(out.Lifts, wire.FitnessSessionLift{Order: st.Order, Name: st.Lift, Sets: []wire.FitnessSessionSet{}})
			i = len(out.Lifts) - 1
		}
		out.Lifts[i].Sets = append(out.Lifts[i].Sets, wire.FitnessSessionSet{N: st.N, Reps: st.Reps, Seconds: st.Seconds, Tenths: st.Tenths, Done: st.Done, IsWarmup: st.Warmup, HundredthMiles: st.HundredthMiles})
	}
	return out
}
