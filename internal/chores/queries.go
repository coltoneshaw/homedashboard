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
		SELECT t.id, t.job_id, t.period_start, t.person_id, t.ticked_by_id, t.ticked_on, t.star_entry_id, l.amount
		FROM chore_ticks t
		JOIN star_ledger l ON l.id = t.star_entry_id
		JOIN chore_jobs j ON j.id = t.job_id
		WHERE ($1::bigint = 0 OR t.job_id = $1)
		  AND (t.period_start BETWEEN $2 AND $3 OR t.ticked_on BETWEEN $2 AND $3 OR j.cadence = 'once')
		ORDER BY t.id`, jobID, from, to)
}

// insertTick records a job done for a period. ErrConflict when it already is.
func insertTick(ctx context.Context, q store.Querier, t tick, at time.Time) (int64, error) {
	return store.QueryOne(ctx, q, "insert chore tick", store.Value[int64], `
		INSERT INTO chore_ticks (job_id, period_start, person_id, ticked_by_id, ticked_on, star_entry_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`,
		t.JobID, t.PeriodStart, t.PersonID, t.TickedByID, t.TickedOn, t.StarEntryID, at)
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
		SELECT t.id, t.job_id, t.period_start, t.person_id, t.ticked_by_id, t.ticked_on, t.star_entry_id, l.amount
		FROM chore_ticks t
		JOIN star_ledger l ON l.id = t.star_entry_id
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
		SELECT t.id, t.job_id, t.period_start, t.person_id, t.ticked_by_id, t.ticked_on, t.star_entry_id, l.amount,
		       j.title, j.cadence
		FROM chore_ticks t
		JOIN star_ledger l ON l.id = t.star_entry_id
		JOIN chore_jobs j ON j.id = t.job_id
		WHERE t.ticked_on BETWEEN $1 AND $2
		ORDER BY t.ticked_on DESC, t.id DESC`, from, to)
}
