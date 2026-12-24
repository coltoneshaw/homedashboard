package fitness

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Strava is the key of the Strava integration. Its client id and secret are
// the environment's INTEGRATION_STRAVA_CLIENT_ID and
// INTEGRATION_STRAVA_CLIENT_SECRET, from the Strava app the owner makes.
const Strava = "strava"

// strava is where Strava's API answers.
const strava = "https://www.strava.com/api/v3"

// The made-up client id and secret the stand-in Strava (internal/mock/strava,
// MOCK_STRAVA_URL) accepts. The server uses them in place of the real ones
// whenever it is rerouted to the stand-in.
const (
	StandInClientID     = "mock-strava-id"
	StandInClientSecret = "mock-strava-secret" //nolint:gosec // G101: made up, and the only one the stand-in takes
)

const (
	// syncEvery is how often each parent's activities are read.
	syncEvery = 30 * time.Minute
	// daysBack is how far back a read reaches. It is the whole of what a new
	// connection brings and the overlap that mends what a sync missed.
	daysBack = 90
	// perPage and maxPages bound one read of the list.
	perPage  = 100
	maxPages = 3
	// detailsPerRun is how many activities are looked into for their miles
	// in one run, so a first read stays inside Strava's allowance. What is
	// not reached is read by the next run.
	detailsPerRun = 20
	// matchWithin is how near, in hundredths of a mile, a hand-logged run
	// must be to a Strava run to be the same run.
	matchWithin = 10
	// metersPerMile turns Strava's distances into miles.
	metersPerMile = 1609.344
)

// StandIn is how the platform reroutes Strava to its stand-in.
var StandIn = home.StandIn{
	Key: Strava, Name: "Strava", Made: "data", Variable: "MOCK_STRAVA_URL",
	Secrets: map[string]string{"CLIENT_ID": StandInClientID, "CLIENT_SECRET": StandInClientSecret},
	Routes:  []home.StandInRoute{{From: "https://www.strava.com"}},
	Browser: []string{"https://www.strava.com"},
}

// Integrations declares Strava. Each parent connects their own, and the
// platform runs the sync once as each of them.
func (s *Service) Integrations() []home.Integration {
	return []home.Integration{{
		Key:     Strava,
		Name:    "Strava",
		Detail:  "Each parent's runs and weight sessions, read into their training.",
		Secrets: []home.Secret{{Name: "CLIENT_ID", Label: "Client ID"}, {Name: "CLIENT_SECRET", Label: "Client secret"}},
		StandIn: &StandIn,
		//nolint:gosec // G101: these are Strava's public addresses, not a credential
		OAuth: &outside.OAuth{
			AuthURL:  "https://www.strava.com/oauth/authorize",
			TokenURL: "https://www.strava.com/oauth/token",
			// Strava wants its scopes in one comma-separated word.
			Scopes: []string{"read,activity:read_all"},
		},
		Check:  s.checkStrava,
		Sample: func(ctx context.Context) (bool, error) { return holdsSample(ctx, s.deps.DB) },
		Sync:   &home.Sync{Every: syncEvery, Run: s.pullStrava},
	}}
}

// checkStrava asks Strava who the person is: the cheapest call that proves
// their permission still stands.
func (s *Service) checkStrava(ctx context.Context, conn *outside.Conn) error {
	if err := conn.JSON(ctx, outside.Call{URL: strava + "/athlete"}, nil); err != nil {
		return fmt.Errorf("fitness: check strava: %w", err)
	}
	return nil
}

// activity is one thing a person did, as Strava lists it. Its day is the
// local one: Strava writes the local time with a Z.
type activity struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	SportType      string  `json:"sport_type"`
	Type           string  `json:"type"`
	Distance       float64 `json:"distance"`
	MovingTime     int     `json:"moving_time"`
	StartDateLocal string  `json:"start_date_local"`
}

// activityDetail is what one activity adds: its miles one by one.
type activityDetail struct {
	SplitsStandard []struct {
		Distance   float64 `json:"distance"`
		MovingTime int     `json:"moving_time"`
	} `json:"splits_standard"`
}

// kindOf is what a Strava activity is to Fitness: a run or a lift, and
// whether it is either at all.
func (a *activity) kindOf() (string, bool) {
	sport := a.SportType
	if sport == "" {
		sport = a.Type
	}
	switch sport {
	case "Run", "TrailRun", "VirtualRun":
		return kindRun, true
	case "WeightTraining":
		return kindLift, true
	}
	return "", false
}

// workout turns an activity into what is kept: miles to the hundredth for a
// run, and nothing but the day for a lift, which Strava has no sets for. It
// says false for one that Fitness cannot keep (no distance, no time, a day
// that is not one).
func (a *activity) workout(personID int64) (newWorkout, bool) {
	kind, ok := a.kindOf()
	if !ok || len(a.StartDateLocal) < len("2006-01-02") {
		return newWorkout{}, false
	}
	day, err := dates.Parse(a.StartDateLocal[:len("2006-01-02")])
	if err != nil || day.Before(earliestDay) {
		return newWorkout{}, false
	}
	id := a.ID
	n := newWorkout{
		PersonID: personID, Day: day, Kind: kind, Title: plainText(outside.Clip(a.Name, 60)),
		Source: sourceStrava, StravaID: &id,
	}
	if kind == kindRun {
		miles := int(math.Round(a.Distance / metersPerMile * 100))
		if miles < 1 || miles > 10000 || a.MovingTime < 1 || a.MovingTime > 172800 {
			return newWorkout{}, false
		}
		n.HundredthMiles, n.Seconds = &miles, &a.MovingTime
	}
	return n, true
}

// splitsOf is the seconds of each whole mile of an activity. A last part of
// a mile is not one.
func (d *activityDetail) splitsOf() []int {
	var out []int
	for _, sp := range d.SplitsStandard {
		if sp.Distance < metersPerMile*0.99 || sp.MovingTime < 1 || sp.MovingTime > 7200 || len(out) == 100 {
			break
		}
		out = append(out, sp.MovingTime)
	}
	return out
}

// pullStrava makes the person's workouts match what their Strava has done
// in the last 90 days. It is safe to run again: an activity already read
// changes only its own row, and one a person typed is never changed, only
// given Strava's id and, when it has none, its miles one by one.
func (s *Service) pullStrava(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
	var report home.SyncReport
	person, err := s.deps.DB.PersonGet(ctx, conn.PersonID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		report.Summary = "Only a parent's training is kept, so nothing was read."
		return report, nil
	case err != nil:
		return report, fmt.Errorf("fitness: pull strava: %w", err)
	case !person.Active || person.Role != auth.RoleParent:
		report.Summary = "Only a parent's training is kept, so nothing was read."
		return report, nil
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return report, fmt.Errorf("fitness: pull strava: %w", err)
	}
	// What a seed wrote for this person goes before their first real
	// workout comes in, so sample and real never mix. Nobody else's goes.
	removed, err := deleteSeeded(ctx, s.deps.DB, person.ID)
	if err != nil {
		return report, fmt.Errorf("fitness: pull strava: %w", err)
	}
	report.Changed += removed

	acts, err := s.activities(ctx, conn, local.Today.AddDays(-daysBack).Start(local.Loc))
	if err != nil {
		return report, err
	}
	report.Fetched = len(acts)
	details := 0
	for i := range acts {
		n, ok := acts[i].workout(person.ID)
		if !ok {
			continue
		}
		if k, err := getByStrava(ctx, s.deps.DB, acts[i].ID); err == nil {
			changed, err := s.refresh(ctx, &k, n)
			if err != nil {
				return report, err
			}
			if changed {
				report.Changed++
			}
			continue
		} else if !errors.Is(err, store.ErrNotFound) {
			return report, fmt.Errorf("fitness: pull strava: %w", err)
		}
		if n.Kind == kindRun {
			if details == detailsPerRun {
				// The rest are new to the next run.
				report.Summary = "Some runs were left for the next read."
				break
			}
			details++
			splits, err := s.splits(ctx, conn, acts[i].ID)
			if err != nil {
				return report, err
			}
			n.Splits = splits
		}
		if err := s.take(ctx, n); err != nil {
			return report, err
		}
		report.Changed++
	}
	return report, nil
}

// activities lists a person's activities since a time, newest first, a few
// pages at most.
func (s *Service) activities(ctx context.Context, conn *outside.Conn, since time.Time) ([]activity, error) {
	var all []activity
	for page := 1; page <= maxPages; page++ {
		var got []activity
		q := url.Values{"after": {strconv.FormatInt(since.Unix(), 10)}, "per_page": {strconv.Itoa(perPage)}, "page": {strconv.Itoa(page)}}
		if err := conn.JSON(ctx, outside.Call{URL: strava + "/athlete/activities?" + q.Encode()}, &got); err != nil {
			return nil, fmt.Errorf("fitness: pull strava activities: %w", err)
		}
		all = append(all, got...)
		if len(got) < perPage {
			break
		}
	}
	return all, nil
}

// splits reads one run's miles one by one.
func (s *Service) splits(ctx context.Context, conn *outside.Conn, id int64) ([]int, error) {
	var detail activityDetail
	if err := conn.JSON(ctx, outside.Call{URL: strava + "/activities/" + strconv.FormatInt(id, 10)}, &detail); err != nil {
		return nil, fmt.Errorf("fitness: pull strava activity: %w", err)
	}
	return detail.splitsOf(), nil
}

// refresh brings a workout that has this activity's id up to date. Its own
// Strava row says what Strava now says; a hand row that took the id is only
// given its miles one by one when it has none. It says whether anything
// changed.
func (s *Service) refresh(ctx context.Context, k *known, n newWorkout) (bool, error) {
	if k.Source == sourceHand {
		return false, nil
	}
	cur, err := getWorkout(ctx, s.deps.DB, k.ID)
	if err != nil {
		return false, fmt.Errorf("fitness: refresh strava %d: %w", *n.StravaID, err)
	}
	if cur.Day == n.Day && cur.Title == n.Title && equalInt(cur.HundredthMiles, n.HundredthMiles) && equalInt(cur.Seconds, n.Seconds) {
		return false, nil
	}
	if err := updateStrava(ctx, s.deps.DB, k.ID, n); err != nil {
		return false, fmt.Errorf("fitness: refresh strava %d: %w", *n.StravaID, err)
	}
	return true, nil
}

func equalInt(a, b *int) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }

// take keeps a new activity. A hand workout of the same person, kind and day
// that is the same one (for a run, within a tenth of a mile; the nearest of
// those) keeps its place and takes the activity's id, so it counts once and
// the next read does not add it again. Otherwise the activity is a workout
// of its own.
func (s *Service) take(ctx context.Context, n newWorkout) error {
	mine, err := handMatches(ctx, s.deps.DB, n.PersonID, n.Day, n.Kind)
	if err != nil {
		return fmt.Errorf("fitness: take strava %d: %w", *n.StravaID, err)
	}
	if best := nearest(mine, n); best != nil {
		err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
			if err := claimWorkout(ctx, tx, best.ID, *n.StravaID); err != nil {
				return err
			}
			if best.Splits > 0 {
				return nil
			}
			return keepSplits(ctx, tx, best.ID, n.Splits)
		})
		return takenOrErr(err, n)
	}
	_, err = createWorkout(ctx, s.deps.DB, n, s.deps.Clock.Now())
	return takenOrErr(err, n)
}

// takenOrErr lets an activity another run of the sync took first stand: its
// id is kept once, which is what was wanted.
func takenOrErr(err error, n newWorkout) error {
	if err == nil || errors.Is(err, store.ErrConflict) {
		return nil
	}
	return fmt.Errorf("fitness: take strava %d: %w", *n.StravaID, err)
}

// nearest is the hand workout that is the same as an activity, or nil. A
// run must be within matchWithin hundredths of a mile and the nearest wins;
// a lift has no number to compare, so the first on the day is it.
func nearest(hand []known, n newWorkout) *known {
	var best *known
	bestGap := matchWithin + 1
	for i := range hand {
		if n.Kind == kindLift {
			return &hand[i]
		}
		if hand[i].HundredthMiles == nil || n.HundredthMiles == nil {
			continue
		}
		gap := *hand[i].HundredthMiles - *n.HundredthMiles
		if gap < 0 {
			gap = -gap
		}
		if gap < bestGap {
			best, bestGap = &hand[i], gap
		}
	}
	return best
}
