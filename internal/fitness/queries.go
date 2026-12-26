package fitness

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// planDay is one session of a person's weekly plan.
type planDay struct {
	PersonID  int64
	Weekday   int
	Kind      string
	RegularID *int64
}

func scanPlanDay(row store.Row) (planDay, error) {
	var p planDay
	err := row.Scan(&p.PersonID, &p.Weekday, &p.Kind, &p.RegularID)
	return p, err
}

// listPlans returns every person's plan, or one person's, in week order.
func listPlans(ctx context.Context, q store.Querier, personID *int64) ([]planDay, error) {
	return store.QueryAll(ctx, q, "list fitness plans", scanPlanDay, `
		SELECT person_id, weekday, kind, regular_id FROM fitness_plan_days
		WHERE ($1::bigint IS NULL OR person_id = $1)
		ORDER BY person_id, weekday, kind`, personID)
}

// replacePlan keeps days as the person's whole plan. The person's row is
// locked first so that two replacements take turns and neither meets the
// other's rows halfway.
func replacePlan(ctx context.Context, db *store.DB, personID int64, days []planDay) error {
	return db.InTx(ctx, func(tx store.Tx) error {
		if _, err := db.PersonGetForUpdateTx(ctx, tx, personID); err != nil {
			return err
		}
		if err := store.Exec(ctx, tx, "clear fitness plan", `DELETE FROM fitness_plan_days WHERE person_id = $1`, personID); err != nil {
			return err
		}
		for _, d := range days {
			if err := store.Exec(ctx, tx, "keep fitness plan day",
				`INSERT INTO fitness_plan_days (person_id, weekday, kind, regular_id) VALUES ($1, $2, $3, $4)`, personID, d.Weekday, d.Kind, d.RegularID); err != nil {
				return err
			}
		}
		return nil
	})
}

// workout is a run or a lift as the lists have it. A run has miles and
// seconds; a lift has how many exercises it had and what its sets add up to.
type workout struct {
	ID             int64
	PersonID       int64
	Day            dates.Date
	Kind           string
	Title          string
	HundredthMiles *int
	Seconds        *int
	Lifts          int
	TenthLifted    int64
	Note           string
	RegularID      *int64
	// CountsTowardPlan is true only for an other session that stands in for
	// its day's planned session.
	CountsTowardPlan bool
	// FromStrava is true only for a row read from Strava, whose day, title,
	// distance and time Strava keeps: the one rule the wire flag and an
	// edit's refusal share.
	FromStrava bool
}

const workoutColumns = `w.id, w.person_id, w.day, w.kind, w.title, w.hundredth_miles, w.seconds, w.note, w.regular_id, w.source = 'strava', w.counts_toward_plan,
	(SELECT COUNT(DISTINCT s.lift_order) FROM fitness_sets s WHERE s.workout_id = w.id),
	(SELECT COALESCE(SUM(s.reps::bigint * s.tenths), 0) FROM fitness_sets s WHERE s.workout_id = w.id AND NOT s.is_warmup)`

func scanWorkout(row store.Row) (workout, error) {
	var w workout
	err := row.Scan(&w.ID, &w.PersonID, &w.Day, &w.Kind, &w.Title, &w.HundredthMiles, &w.Seconds, &w.Note, &w.RegularID, &w.FromStrava, &w.CountsTowardPlan, &w.Lifts, &w.TenthLifted)
	return w, err
}

// listWorkouts returns the workouts from a day to a day, both included,
// newest first: everyone's or one person's.
func listWorkouts(ctx context.Context, q store.Querier, personID *int64, from, to dates.Date) ([]workout, error) {
	return store.QueryAll(ctx, q, "list fitness workouts", scanWorkout, `
		SELECT `+workoutColumns+` FROM fitness_workouts w
		WHERE ($1::bigint IS NULL OR w.person_id = $1) AND w.day BETWEEN $2 AND $3
		ORDER BY w.day DESC, w.id DESC`, personID, from, to)
}

// getWorkout returns one workout. ErrNotFound when there is none.
func getWorkout(ctx context.Context, q store.Querier, id int64) (workout, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get fitness workout %d", id), scanWorkout,
		`SELECT `+workoutColumns+` FROM fitness_workouts w WHERE w.id = $1`, id)
}

// newWorkout is what logging one needs: the workout and what is kept with it.
type newWorkout struct {
	PersonID       int64
	Day            dates.Date
	Kind           string
	Title          string
	HundredthMiles *int
	Seconds        *int
	Splits         []int
	Lifts          []lift
	Note           string
	RegularID      *int64
	// CountsTowardPlan is for an other session only.
	CountsTowardPlan bool
	// Source is where it came from: sourceHand, sourceStrava or sourceHealth.
	// One from outside has the SourceID it has there. Seeded marks sample
	// content.
	Source   string
	SourceID *string
	Seeded   bool
}

// lift is one exercise of a workout and its sets, in order.
type lift struct {
	Name string
	Sets []set
}

// set is one set: reps at a weight in tenths of the unit, or for a timed set
// the seconds held (Reps is then 0). A warmup set is kept and shown but
// counts for nothing: not the weight lifted, not as planned, not the next load.
type set struct {
	Reps, Seconds, Tenths int
	Warmup                bool
}

// working is the sets that are not warmups, in order.
func working(sets []set) []set {
	out := make([]set, 0, len(sets))
	for _, s := range sets {
		if !s.Warmup {
			out = append(out, s)
		}
	}
	return out
}

// createWorkout keeps a workout, its splits and its sets together, and
// returns it as a list reads it. ErrReferenced when the person is gone.
func createWorkout(ctx context.Context, db *store.DB, n newWorkout, at time.Time) (workout, error) {
	var out workout
	err := db.InTx(ctx, func(tx store.Tx) error {
		id, err := insertWorkout(ctx, tx, n, at)
		if err != nil {
			return err
		}
		out, err = getWorkout(ctx, tx, id)
		return err
	})
	return out, err
}

// errTaken says a workout's source id is kept already: by this person's
// earlier read, or for Strava by another person on the same Strava account.
var errTaken = errors.New("fitness: source id already kept")

// insertWorkout writes a workout, its splits and its sets inside a
// transaction and returns its id. One whose source id is kept already
// is errTaken, and nothing is written: it is a conflict the statement
// answers, so the transaction goes on.
func insertWorkout(ctx context.Context, q store.Querier, n newWorkout, at time.Time) (int64, error) {
	id, err := store.QueryOne(ctx, q, "create fitness workout", store.Value[int64], `
		INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, source, source_id, seeded, note, regular_id, counts_toward_plan)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT DO NOTHING
		RETURNING id`,
		n.PersonID, n.Day, n.Kind, n.Title, n.HundredthMiles, n.Seconds, at, n.Source, n.SourceID, n.Seeded, n.Note, n.RegularID, n.CountsTowardPlan)
	if errors.Is(err, store.ErrNotFound) && n.SourceID != nil {
		return 0, errTaken
	}
	if err != nil {
		return 0, err
	}
	if err := keepContents(ctx, q, id, n); err != nil {
		return 0, err
	}
	return id, nil
}

// keepContents writes a workout's miles one by one and its sets.
func keepContents(ctx context.Context, q store.Querier, id int64, n newWorkout) error {
	for i, secs := range n.Splits {
		if err := store.Exec(ctx, q, "keep fitness split",
			`INSERT INTO fitness_splits (workout_id, mile, seconds) VALUES ($1, $2, $3)`, id, i+1, secs); err != nil {
			return err
		}
	}
	for i, l := range n.Lifts {
		for j, s := range l.Sets {
			if err := store.Exec(ctx, q, "keep fitness set", `
				INSERT INTO fitness_sets (workout_id, lift_order, lift, set_no, reps, seconds, tenths, is_warmup)
				VALUES ($1, $2, $3, $4, NULLIF($5, 0), NULLIF($6, 0), $7, $8)`, id, i+1, l.Name, j+1, s.Reps, s.Seconds, s.Tenths, s.Warmup); err != nil {
				return err
			}
		}
	}
	return nil
}

// replaceWorkout makes a workout what n says: its day, title, note, miles,
// miles one by one and sets. Its person, kind, creation time and where it came
// from (source, source id, seeded) are not touched, so an edit never loses the
// link to it. The row is locked first and check sees it as it is. ErrNotFound
// when there is none.
func replaceWorkout(ctx context.Context, db *store.DB, id int64, n newWorkout, check func(cur workout) error) (workout, error) {
	var out workout
	err := db.InTx(ctx, func(tx store.Tx) error {
		if _, err := store.QueryOne(ctx, tx, fmt.Sprintf("lock fitness workout %d", id), store.Value[int64],
			`SELECT id FROM fitness_workouts WHERE id = $1 FOR UPDATE`, id); err != nil {
			return err
		}
		cur, err := getWorkout(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := check(cur); err != nil {
			return err
		}
		if err := store.ExecOne(ctx, tx, fmt.Sprintf("edit fitness workout %d", id), `
			UPDATE fitness_workouts SET day = $2, title = $3, note = $4, hundredth_miles = $5, seconds = $6, regular_id = $7, counts_toward_plan = $8 WHERE id = $1`,
			id, n.Day, n.Title, n.Note, n.HundredthMiles, n.Seconds, n.RegularID, n.CountsTowardPlan); err != nil {
			return err
		}
		if err := store.Exec(ctx, tx, "clear fitness splits", `DELETE FROM fitness_splits WHERE workout_id = $1`, id); err != nil {
			return err
		}
		if err := store.Exec(ctx, tx, "clear fitness sets", `DELETE FROM fitness_sets WHERE workout_id = $1`, id); err != nil {
			return err
		}
		if err := keepContents(ctx, tx, id, n); err != nil {
			return err
		}
		out, err = getWorkout(ctx, tx, id)
		return err
	})
	return out, err
}

// deleteWorkout removes a workout with its splits and sets. ErrNotFound when
// there is none.
func deleteWorkout(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("delete fitness workout %d", id), `DELETE FROM fitness_workouts WHERE id = $1`, id)
}

// listSplits returns a run's seconds for each whole mile, in order.
func listSplits(ctx context.Context, q store.Querier, id int64) ([]int, error) {
	return store.QueryAll(ctx, q, "list fitness splits", store.Value[int],
		`SELECT seconds FROM fitness_splits WHERE workout_id = $1 ORDER BY mile`, id)
}

// setRow is one set with the exercise it belongs to.
type setRow struct {
	Order   int
	Name    string
	Reps    *int
	Seconds *int
	Tenths  int
	Warmup  bool
}

func scanSetRow(row store.Row) (setRow, error) {
	var s setRow
	err := row.Scan(&s.Order, &s.Name, &s.Reps, &s.Seconds, &s.Tenths, &s.Warmup)
	return s, err
}

// listLifts returns a lift workout's exercises with their sets, in order.
func listLifts(ctx context.Context, q store.Querier, id int64) ([]lift, error) {
	rows, err := store.QueryAll(ctx, q, "list fitness sets", scanSetRow, `
		SELECT lift_order, lift, reps, seconds, tenths, is_warmup FROM fitness_sets
		WHERE workout_id = $1 ORDER BY lift_order, set_no`, id)
	if err != nil {
		return nil, err
	}
	var out []lift
	last := 0
	for _, r := range rows {
		if r.Order != last {
			out = append(out, lift{Name: r.Name})
			last = r.Order
		}
		out[len(out)-1].Sets = append(out[len(out)-1].Sets, set{Reps: deref(r.Reps), Seconds: deref(r.Seconds), Tenths: r.Tenths, Warmup: r.Warmup})
	}
	return out, nil
}

// strength is the heaviest set a person ever did of an exercise. The key is
// the exercise folded by liftKey, the one folding every lookup uses; the
// exercise is named from its last session.
type strength struct {
	PersonID int64
	Key      string
	Best     int
}

// listStrength returns the heaviest set of every exercise of the people asked
// for, in one query bounded to them. The query groups by the exercise as it
// was typed and the folding is Go's alone (liftKey), so a key is never one
// the database made and one Go made.
func listStrength(ctx context.Context, q store.Querier, people []int64) ([]strength, error) {
	type typed struct {
		PersonID int64
		Lift     string
		Best     int
	}
	rows, err := store.QueryAll(ctx, q, "list fitness strength", func(row store.Row) (typed, error) {
		var t typed
		err := row.Scan(&t.PersonID, &t.Lift, &t.Best)
		return t, err
	}, `
		SELECT w.person_id, s.lift, MAX(s.tenths)
		FROM fitness_sets s JOIN fitness_workouts w ON w.id = s.workout_id
		WHERE w.person_id = ANY($1) AND NOT s.is_warmup
		GROUP BY w.person_id, s.lift`, people)
	if err != nil {
		return nil, err
	}
	at := map[string]int{}
	out := make([]strength, 0, len(rows))
	for _, r := range rows {
		key := fmt.Sprintf("%d/%s", r.PersonID, liftKey(r.Lift))
		if i, ok := at[key]; ok {
			out[i].Best = max(out[i].Best, r.Best)
			continue
		}
		at[key] = len(out)
		out = append(out, strength{PersonID: r.PersonID, Key: liftKey(r.Lift), Best: r.Best})
	}
	slices.SortFunc(out, func(a, b strength) int {
		return cmp.Or(cmp.Compare(a.PersonID, b.PersonID), strings.Compare(a.Key, b.Key))
	})
	return out, nil
}

// readings are the rows a goal offer reads: a day, a workout and a person.
type reading struct {
	ID             int64
	PersonID       int64
	Day            dates.Date
	HundredthMiles *int
}

func scanReading(row store.Row) (reading, error) {
	var r reading
	err := row.Scan(&r.ID, &r.PersonID, &r.Day, &r.HundredthMiles)
	return r, err
}

// listReadings returns the workouts of some people from a day to a day, of
// one kind or of every kind when kind is empty.
func listReadings(ctx context.Context, q store.Querier, people []int64, kind string, from, to dates.Date) ([]reading, error) {
	return store.QueryAll(ctx, q, "list fitness readings", scanReading, `
		SELECT id, person_id, day, hundredth_miles FROM fitness_workouts
		WHERE person_id = ANY($1) AND ($2 = '' OR kind = $2) AND day BETWEEN $3 AND $4
		ORDER BY day, id`, people, kind, from, to)
}

// hasWorkouts says whether anything has been logged yet.
func hasWorkouts(ctx context.Context, q store.Querier) (bool, error) {
	n, err := store.QueryOne(ctx, q, "count fitness workouts", store.Value[int], `SELECT COUNT(*) FROM fitness_workouts`)
	return n > 0, err
}

// The places a workout comes from.
const (
	sourceHand   = "hand"
	sourceHealth = "health"
	sourceStrava = "strava"
)

// known is a workout as the sync finds it: where it came from and whether
// it has its miles one by one.
type known struct {
	ID             int64
	Source         string
	HundredthMiles *int
	Splits         int
}

func scanKnown(row store.Row) (known, error) {
	var k known
	err := row.Scan(&k.ID, &k.Source, &k.HundredthMiles, &k.Splits)
	return k, err
}

const knownColumns = `w.id, w.source, w.hundredth_miles, (SELECT COUNT(*) FROM fitness_splits s WHERE s.workout_id = w.id)`

// getByStrava returns the workout that has a Strava activity's id: its own
// row, or a hand row that took the id. ErrNotFound when there is none.
func getByStrava(ctx context.Context, q store.Querier, personID int64, stravaID string) (known, error) {
	return store.QueryOne(ctx, q, "get fitness workout by strava id", scanKnown,
		`SELECT `+knownColumns+` FROM fitness_workouts w WHERE w.person_id = $1 AND w.source <> 'health' AND w.source_id = $2`, personID, stravaID)
}

// getBySource returns the person's workout filed from a source under an id.
func getBySource(ctx context.Context, q store.Querier, personID int64, source, sourceID string) (workout, error) {
	return store.QueryOne(ctx, q, "get fitness workout by source id", scanWorkout,
		`SELECT `+workoutColumns+` FROM fitness_workouts w WHERE w.person_id = $1 AND w.source = $2 AND w.source_id = $3`, personID, source, sourceID)
}

// handMatches returns the person's hand workouts of a kind on a day that
// have no Strava id yet, oldest first.
func handMatches(ctx context.Context, q store.Querier, personID int64, day dates.Date, kind string) ([]known, error) {
	return store.QueryAll(ctx, q, "list fitness hand workouts", scanKnown, `
		SELECT `+knownColumns+` FROM fitness_workouts w
		WHERE w.person_id = $1 AND w.day = $2 AND w.kind = $3 AND w.source = 'hand' AND w.source_id IS NULL AND NOT w.seeded
		ORDER BY w.id`, personID, day, kind)
}

// claimWorkout gives a hand workout a Strava activity's id. ErrNotFound when
// it is not a hand workout without one, or the id is kept already.
func claimWorkout(ctx context.Context, q store.Querier, id int64, stravaID string) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("claim fitness workout %d", id), `
		UPDATE fitness_workouts SET source_id = $2
		WHERE id = $1 AND source = 'hand' AND source_id IS NULL
			AND NOT EXISTS (SELECT 1 FROM fitness_workouts WHERE source <> 'health' AND source_id = $2)`, id, stravaID)
}

// keepSplits keeps a run's miles one by one. A mile that is there is left as
// it is: what a person typed is never replaced.
func keepSplits(ctx context.Context, q store.Querier, id int64, splits []int) error {
	for i, secs := range splits {
		if err := store.Exec(ctx, q, "keep fitness split", `
			INSERT INTO fitness_splits (workout_id, mile, seconds) VALUES ($1, $2, $3)
			ON CONFLICT (workout_id, mile) DO NOTHING`,
			id, i+1, secs); err != nil {
			return err
		}
	}
	return nil
}

// updateStrava makes a Strava workout say what Strava now says, and
// ErrNotFound when it is not one.
func updateStrava(ctx context.Context, q store.Querier, personID, id int64, n newWorkout) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("update fitness workout %d", id), `
		UPDATE fitness_workouts SET day = $3, title = $4, hundredth_miles = $5, seconds = $6
		WHERE id = $1 AND person_id = $2 AND source = 'strava'`, id, personID, n.Day, n.Title, n.HundredthMiles, n.Seconds)
}

// deleteSeeded removes the sample workouts of one person, and says how many.
func deleteSeeded(ctx context.Context, q store.Querier, personID int64) (int, error) {
	return store.ExecCount(ctx, q, "delete seeded fitness workouts",
		`DELETE FROM fitness_workouts WHERE person_id = $1 AND seeded`, personID)
}

// holdsSample says whether the module holds sample workouts and nothing read
// from Strava.
func holdsSample(ctx context.Context, q store.Querier) (bool, error) {
	return store.QueryOne(ctx, q, "check fitness sample", store.Value[bool], `
		SELECT EXISTS (SELECT 1 FROM fitness_workouts WHERE seeded)
		   AND NOT EXISTS (SELECT 1 FROM fitness_workouts WHERE source = 'strava')`)
}

// deref is a number that may be absent, as 0.
func deref(n *int) int {
	if n == nil {
		return 0
	}
	return *n
}
