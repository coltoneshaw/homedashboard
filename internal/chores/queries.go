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
