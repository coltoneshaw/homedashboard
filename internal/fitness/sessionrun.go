package fitness

import (
	"context"
	"errors"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A run in a live session is one set: its distance and its time, filled in
// from the plan so the person only checks them and finishes.

// Without a plan or an earlier run, a run starts at 3 miles at 10 minutes a
// mile.
const (
	defaultRunHundredths = 300
	defaultRunPace       = 600 // seconds a mile
	maxRunSeconds        = 86400
	maxLiftSeconds       = 3600
)

// lastRun is the distance and time of the person's latest run, on this
// regular when it has one.
type lastRun struct {
	HundredthMiles int
	Seconds        int
}

func (s *Service) lastRun(ctx context.Context, personID int64, regularID int64) (lastRun, error) {
	return store.QueryOne(ctx, s.deps.DB, "last fitness run", func(row store.Row) (lastRun, error) {
		var l lastRun
		err := row.Scan(&l.HundredthMiles, &l.Seconds)
		return l, err
	}, `
		SELECT hundredth_miles, seconds FROM fitness_workouts
		WHERE person_id = $1 AND kind = 'run' AND hundredth_miles IS NOT NULL AND seconds IS NOT NULL
		ORDER BY (regular_id IS NOT DISTINCT FROM $2) DESC, day DESC, id DESC
		LIMIT 1`, personID, regularID)
}

// plannedRun is the one set a run session starts with: the plan's distance,
// else the last run's, and a time at the person's last pace.
func (s *Service) plannedRun(ctx context.Context, r *regular) (plannedSet, error) {
	miles, secs := defaultRunHundredths, 0
	last, err := s.lastRun(ctx, r.PersonID, r.ID)
	switch {
	case errors.Is(err, store.ErrNotFound):
	case err != nil:
		return plannedSet{}, err
	default:
		miles = last.HundredthMiles
	}
	if r.HundredthMiles != nil {
		miles = *r.HundredthMiles
	}
	if last.HundredthMiles > 0 {
		secs = last.Seconds * miles / last.HundredthMiles
	} else {
		secs = defaultRunPace * miles / 100
	}
	secs = min(max(secs, 1), maxRunSeconds)
	return plannedSet{sessionSet: sessionSet{N: 1, Order: 1, Lift: "Run", Seconds: secs, HundredthMiles: miles}, order: 1}, nil
}

// setFits says no to a set that does not fit its session: a run has a time
// and a distance, a lift's set has reps or a held time of at most an hour.
func setFits(kind string, in wire.FitnessSessionSetInput) error {
	if kind == kindRun {
		if in.Seconds < 1 || in.HundredthMiles < 1 || in.Reps > 0 || in.Tenths > 0 {
			return kit.Invalid(sentenceRun)
		}
		return nil
	}
	if (in.Reps > 0) == (in.Seconds > 0) || in.Seconds > maxLiftSeconds || in.HundredthMiles > 0 {
		return kit.Invalid(sentenceSet)
	}
	return nil
}

// finishedRun is the run a run session logs for the day.
func finishedRun(ss session, day dates.Date) newWorkout {
	n := newWorkout{PersonID: ss.PersonID, Day: day, Kind: kindRun, Title: ss.Title, RegularID: ss.RegularID, Source: sourceHand}
	if len(ss.Sets) > 0 {
		miles, secs := ss.Sets[0].HundredthMiles, ss.Sets[0].Seconds
		n.HundredthMiles, n.Seconds = &miles, &secs
	}
	return n
}

// loggedTitle is the line finishing a session adds to the person's log.
func loggedTitle(kind string) string {
	if kind == kindRun {
		return "Logged a run"
	}
	return "Logged a lift"
}
