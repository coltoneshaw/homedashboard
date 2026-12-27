package chores

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// job is one row of chore_jobs.
type job struct {
	ID         int64
	Title      string
	Note       string
	Cadence    string
	PersonID   *int64
	Stars      int
	DayPart    int
	DueWeekday *int
	DueOn      *dates.Date
	SortOrder  int
	ArchivedAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

const jobColumns = `id, title, note, cadence, person_id, stars, day_part, due_weekday, due_on, sort_order, archived_at, created_at, updated_at`

func scanJob(row store.Row) (job, error) {
	var j job
	err := row.Scan(&j.ID, &j.Title, &j.Note, &j.Cadence, &j.PersonID, &j.Stars, &j.DayPart,
		&j.DueWeekday, &j.DueOn, &j.SortOrder, &j.ArchivedAt, &j.CreatedAt, &j.UpdatedAt)
	return j, err
}

// listJobs returns the active jobs in order.
func listJobs(ctx context.Context, q store.Querier) ([]job, error) {
	return store.QueryAll(ctx, q, "list chore jobs", scanJob, `
		SELECT `+jobColumns+` FROM chore_jobs
		WHERE archived_at IS NULL
		ORDER BY sort_order, id`)
}

// createJob adds a job at the end of the order. ErrReferenced when the
// person does not exist.
func createJob(ctx context.Context, q store.Querier, j job, at time.Time) (job, error) {
	return store.QueryOne(ctx, q, "create chore job", scanJob, `
		INSERT INTO chore_jobs (title, note, cadence, person_id, stars, day_part, due_weekday, due_on, sort_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8,
		        (SELECT COALESCE(MAX(sort_order), 0) + 1 FROM chore_jobs WHERE archived_at IS NULL), $9, $9)
		RETURNING `+jobColumns,
		j.Title, j.Note, j.Cadence, j.PersonID, j.Stars, j.DayPart, j.DueWeekday, j.DueOn, at)
}

// updateJob changes an active job. ErrNotFound when there is none.
func updateJob(ctx context.Context, q store.Querier, id int64, j job, at time.Time) (job, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("update chore job %d", id), scanJob, `
		UPDATE chore_jobs
		SET title = $2, note = $3, cadence = $4, person_id = $5, stars = $6, day_part = $7,
		    due_weekday = $8, due_on = $9, updated_at = $10
		WHERE id = $1 AND archived_at IS NULL
		RETURNING `+jobColumns,
		id, j.Title, j.Note, j.Cadence, j.PersonID, j.Stars, j.DayPart, j.DueWeekday, j.DueOn, at)
}

// archiveJob retires an active job; its ticks stay. ErrNotFound when there
// is none.
func archiveJob(ctx context.Context, q store.Querier, id int64, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("archive chore job %d", id), `
		UPDATE chore_jobs SET archived_at = $2, updated_at = $2
		WHERE id = $1 AND archived_at IS NULL`, id, at)
}

// setJobOrder gives a job its place in the order.
func setJobOrder(ctx context.Context, q store.Querier, id int64, order int, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("order chore job %d", id), `
		UPDATE chore_jobs SET sort_order = $2, updated_at = $3
		WHERE id = $1 AND archived_at IS NULL`, id, order, at)
}

// getJob returns an active job. ErrNotFound when there is none.
func getJob(ctx context.Context, q store.Querier, id int64) (job, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get chore job %d", id), scanJob, `
		SELECT `+jobColumns+` FROM chore_jobs WHERE id = $1 AND archived_at IS NULL`, id)
}

// tick is one row of chore_ticks, with the stars its earn entry holds.
type tick struct {
	ID          int64
	JobID       int64
	PeriodStart dates.Date
	PersonID    int64
	TickedByID  *int64
	TickedOn    dates.Date
	StarEntryID int64
	Stars       int
}

func scanTick(row store.Row) (tick, error) {
	var t tick
	err := row.Scan(&t.ID, &t.JobID, &t.PeriodStart, &t.PersonID, &t.TickedByID, &t.TickedOn, &t.StarEntryID, &t.Stars)
	return t, err
}

// listTicks returns the ticks whose period started, or that were ticked, from
// one day to another inclusive, and every tick of a one-off job (it is done
// once, whenever that was). jobID narrows to one job; zero is every job.
func listTicks(ctx context.Context, q store.Querier, jobID int64, from, to dates.Date) ([]tick, error) {
	return store.QueryAll(ctx, q, "list chore ticks", scanTick, `
		SELECT t.id, t.job_id, t.period_start, t.person_id, t.ticked_by_id, t.ticked_on, t.star_entry_id, t.stars
		FROM chore_ticks t
		JOIN chore_jobs j ON j.id = t.job_id
		WHERE ($1::bigint = 0 OR t.job_id = $1)
		  AND (t.period_start BETWEEN $2 AND $3 OR t.ticked_on BETWEEN $2 AND $3 OR j.cadence = 'once')
		ORDER BY t.id`, jobID, from, to)
}

// insertTick records a job done for a period. ErrConflict when it already is.
func insertTick(ctx context.Context, q store.Querier, t tick, at time.Time) (int64, error) {
	return store.QueryOne(ctx, q, "insert chore tick", store.Value[int64], `
		INSERT INTO chore_ticks (job_id, period_start, person_id, ticked_by_id, ticked_on, star_entry_id, stars, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		t.JobID, t.PeriodStart, t.PersonID, t.TickedByID, t.TickedOn, t.StarEntryID, t.Stars, at)
}

// deleteTick takes a tick away. ErrNotFound when it is gone already.
func deleteTick(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("delete chore tick %d", id),
		`DELETE FROM chore_ticks WHERE id = $1`, id)
}

// getJobAny returns a job whether it is archived or not: a tick keeps its
// job after the job is removed. ErrNotFound when there is none.
func getJobAny(ctx context.Context, q store.Querier, id int64) (job, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get chore job %d", id), scanJob, `
		SELECT `+jobColumns+` FROM chore_jobs WHERE id = $1`, id)
}

// getTick returns one tick with its stars. ErrNotFound when there is none.
func getTick(ctx context.Context, q store.Querier, id int64) (tick, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get chore tick %d", id), scanTick, `
		SELECT t.id, t.job_id, t.period_start, t.person_id, t.ticked_by_id, t.ticked_on, t.star_entry_id, t.stars
		FROM chore_ticks t
		WHERE t.id = $1`, id)
}

// doneJob is a tick with what a parent needs to read it: the job's title and
// cadence, kept after the job is removed.
type doneJob struct {
	tick
	Title   string
	Cadence string
}

func scanDoneJob(row store.Row) (doneJob, error) {
	var d doneJob
	err := row.Scan(&d.ID, &d.JobID, &d.PeriodStart, &d.PersonID, &d.TickedByID, &d.TickedOn, &d.StarEntryID, &d.Stars,
		&d.Title, &d.Cadence)
	return d, err
}

// listDone returns the ticks made from one day to another inclusive, newest
// first, whether or not their jobs are still active.
func listDone(ctx context.Context, q store.Querier, from, to dates.Date) ([]doneJob, error) {
	return store.QueryAll(ctx, q, "list done chore jobs", scanDoneJob, `
		SELECT t.id, t.job_id, t.period_start, t.person_id, t.ticked_by_id, t.ticked_on, t.star_entry_id, t.stars,
		       j.title, j.cadence
		FROM chore_ticks t
		JOIN chore_jobs j ON j.id = t.job_id
		WHERE t.ticked_on BETWEEN $1 AND $2
		ORDER BY t.ticked_on DESC, t.id DESC`, from, to)
}

// tripJob is one of the traveler's jobs a trip deals with: excused when
// StandInID is nil, else handed to that person.
type tripJob struct {
	TripID    int64
	JobID     int64
	StandInID *int64
}

// trip is one row of chore_trips with its jobs.
type trip struct {
	ID          int64
	PersonID    *int64
	Title       string
	FirstDay    dates.Date
	LastDay     dates.Date
	CreatedByID *int64
	Jobs        []tripJob
}

const tripColumns = `id, person_id, title, first_day, last_day, created_by_id`

func scanTrip(row store.Row) (trip, error) {
	var t trip
	err := row.Scan(&t.ID, &t.PersonID, &t.Title, &t.FirstDay, &t.LastDay, &t.CreatedByID)
	return t, err
}

func scanTripJob(row store.Row) (tripJob, error) {
	var j tripJob
	err := row.Scan(&j.TripID, &j.JobID, &j.StandInID)
	return j, err
}

// withJobs fills in the jobs of each trip.
func withJobs(ctx context.Context, q store.Querier, trips []trip) ([]trip, error) {
	if len(trips) == 0 {
		return trips, nil
	}
	ids := make([]int64, len(trips))
	for i := range trips {
		ids[i] = trips[i].ID
	}
	jobs, err := store.QueryAll(ctx, q, "list chore trip jobs", scanTripJob, `
		SELECT trip_id, job_id, stand_in_id FROM chore_trip_jobs
		WHERE trip_id = ANY($1)
		ORDER BY trip_id, job_id`, ids)
	if err != nil {
		return nil, err
	}
	at := map[int64]int{}
	for i := range trips {
		at[trips[i].ID] = i
		trips[i].Jobs = []tripJob{}
	}
	for _, j := range jobs {
		trips[at[j.TripID]].Jobs = append(trips[at[j.TripID]].Jobs, j)
	}
	return trips, nil
}

// listTrips returns the trips that touch the days from to to inclusive,
// earliest first.
func listTrips(ctx context.Context, q store.Querier, from, to dates.Date) ([]trip, error) {
	trips, err := store.QueryAll(ctx, q, "list chore trips", scanTrip, `
		SELECT `+tripColumns+` FROM chore_trips
		WHERE last_day >= $1 AND first_day <= $2
		ORDER BY first_day, id`, from, to)
	if err != nil {
		return nil, err
	}
	return withJobs(ctx, q, trips)
}

// listTripsFrom returns the trips that end on or after a day, earliest first.
func listTripsFrom(ctx context.Context, q store.Querier, from dates.Date) ([]trip, error) {
	trips, err := store.QueryAll(ctx, q, "list chore trips from a day", scanTrip, `
		SELECT `+tripColumns+` FROM chore_trips
		WHERE last_day >= $1
		ORDER BY first_day, id`, from)
	if err != nil {
		return nil, err
	}
	return withJobs(ctx, q, trips)
}

// insertTrip adds a trip and its jobs. ErrConflict when the person is
// already away in those days, ErrReferenced for a person or job that is not
// there.
func insertTrip(ctx context.Context, q store.Querier, t trip, at time.Time) (trip, error) {
	made, err := store.QueryOne(ctx, q, "insert chore trip", scanTrip, `
		INSERT INTO chore_trips (person_id, title, first_day, last_day, created_by_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		RETURNING `+tripColumns, t.PersonID, t.Title, t.FirstDay, t.LastDay, t.CreatedByID, at)
	if err != nil {
		return trip{}, err
	}
	return putTripJobs(ctx, q, made, t.Jobs)
}

// updateTrip changes a trip and replaces its jobs. ErrNotFound when there
// is none; ErrConflict as insertTrip.
func updateTrip(ctx context.Context, q store.Querier, id int64, t trip, at time.Time) (trip, error) {
	made, err := store.QueryOne(ctx, q, fmt.Sprintf("update chore trip %d", id), scanTrip, `
		UPDATE chore_trips
		SET person_id = $2, title = $3, first_day = $4, last_day = $5, updated_at = $6
		WHERE id = $1
		RETURNING `+tripColumns, id, t.PersonID, t.Title, t.FirstDay, t.LastDay, at)
	if err != nil {
		return trip{}, err
	}
	if err := store.Exec(ctx, q, fmt.Sprintf("clear chore trip %d jobs", id),
		`DELETE FROM chore_trip_jobs WHERE trip_id = $1`, id); err != nil {
		return trip{}, err
	}
	return putTripJobs(ctx, q, made, t.Jobs)
}

func putTripJobs(ctx context.Context, q store.Querier, t trip, jobs []tripJob) (trip, error) {
	t.Jobs = []tripJob{}
	for _, j := range jobs {
		j.TripID = t.ID
		if err := store.ExecOne(ctx, q, fmt.Sprintf("add job %d to chore trip %d", j.JobID, t.ID), `
			INSERT INTO chore_trip_jobs (trip_id, job_id, stand_in_id) VALUES ($1, $2, $3)`,
			j.TripID, j.JobID, j.StandInID); err != nil {
			return trip{}, err
		}
		t.Jobs = append(t.Jobs, j)
	}
	return t, nil
}

// deleteTrip takes a trip away with its jobs. ErrNotFound when there is none.
func deleteTrip(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("delete chore trip %d", id),
		`DELETE FROM chore_trips WHERE id = $1`, id)
}

// dayDone is how many jobs one person ticked on one day.
type dayDone struct {
	PersonID int64
	Day      dates.Date
	Jobs     int64
}

func scanDayDone(row store.Row) (dayDone, error) {
	var d dayDone
	err := row.Scan(&d.PersonID, &d.Day, &d.Jobs)
	return d, err
}

// listDoneByDay counts the ticks of some people from one day to another
// inclusive, one row for each person and day with any.
func listDoneByDay(ctx context.Context, q store.Querier, people []int64, from, to dates.Date) ([]dayDone, error) {
	return store.QueryAll(ctx, q, "count done chore jobs by day", scanDayDone, `
		SELECT t.person_id, t.ticked_on, count(*) AS jobs
		FROM chore_ticks t
		WHERE t.person_id = ANY($1) AND t.ticked_on BETWEEN $2 AND $3
		GROUP BY t.person_id, t.ticked_on
		ORDER BY t.ticked_on, t.person_id`, people, from, to)
}
