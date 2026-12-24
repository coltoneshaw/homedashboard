package tasks

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// task is one row of tasks.
type task struct {
	ID        int64
	Title     string
	Note      string
	PersonID  int64
	DueOn     *dates.Date
	CreatedBy *int64
	DoneOn    *dates.Date
	DoneBy    *int64
	CreatedAt time.Time
	DoneAt    *time.Time
	UpdatedAt time.Time
}

const taskColumns = `id, title, note, person_id, due_on, created_by_id, done_on, done_by_id, done_at, created_at, updated_at`

func scanTask(row store.Row) (task, error) {
	var t task
	err := row.Scan(&t.ID, &t.Title, &t.Note, &t.PersonID, &t.DueOn, &t.CreatedBy, &t.DoneOn, &t.DoneBy, &t.DoneAt, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

// listTasks returns the open tasks and those done on or after since, for one
// person or, with zero, everyone.
func listTasks(ctx context.Context, q store.Querier, personID int64, since dates.Date) ([]task, error) {
	return store.QueryAll(ctx, q, "list tasks", scanTask, `
		SELECT `+taskColumns+` FROM tasks
		WHERE ($1 = 0 OR person_id = $1) AND (done_on IS NULL OR done_on >= $2)
		ORDER BY id`, personID, since)
}

// getTask returns one task. ErrNotFound when there is none.
func getTask(ctx context.Context, q store.Querier, id int64) (task, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get task %d", id), scanTask,
		`SELECT `+taskColumns+` FROM tasks WHERE id = $1`, id)
}

// lockPerson takes a row lock on a person and says whether they are active,
// so that counting their open tasks and adding or moving one to them is a
// single step: two requests for the same person queue here. It is a row lock
// on people, not an advisory lock, because the lock follows the person who is
// both the thing counted and the thing the new task points at (the tasks
// foreign key takes only a key-share lock, which this does not block).
// ErrNotFound when there is no such person. Call it inside a transaction.
func lockPerson(ctx context.Context, q store.Querier, id int64) (bool, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("lock person %d", id), func(r store.Row) (bool, error) {
		var active bool
		err := r.Scan(&active)
		return active, err
	}, `SELECT active FROM people WHERE id = $1 FOR NO KEY UPDATE`, id)
}

// countOpen is how many tasks a person has not done.
func countOpen(ctx context.Context, q store.Querier, personID int64) (int, error) {
	return store.QueryOne(ctx, q, "count open tasks", func(r store.Row) (int, error) {
		var n int
		err := r.Scan(&n)
		return n, err
	}, `SELECT count(*) FROM tasks WHERE person_id = $1 AND done_on IS NULL`, personID)
}

// createTask adds a task.
func createTask(ctx context.Context, q store.Querier, t task, at time.Time) (task, error) {
	return store.QueryOne(ctx, q, "create task", scanTask, `
		INSERT INTO tasks (title, note, person_id, due_on, created_by_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		RETURNING `+taskColumns,
		t.Title, t.Note, t.PersonID, t.DueOn, t.CreatedBy, at)
}

// updateTask changes what a person can change on a task that is not done.
// ErrNotFound when there is none, or when it was ticked in the meantime.
func updateTask(ctx context.Context, q store.Querier, t task, at time.Time) (task, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("update task %d", t.ID), scanTask, `
		UPDATE tasks SET title = $2, note = $3, person_id = $4, due_on = $5, updated_at = $6
		WHERE id = $1 AND done_on IS NULL
		RETURNING `+taskColumns,
		t.ID, t.Title, t.Note, t.PersonID, t.DueOn, at)
}

// tickTask ticks a task on a day. ErrNotFound when it is already ticked, so of
// two ticks at once the first wins and done_by is the first tapper.
func tickTask(ctx context.Context, q store.Querier, id int64, on dates.Date, by int64, at time.Time) (task, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("tick task %d", id), scanTask, `
		UPDATE tasks SET done_on = $2, done_by_id = $3, done_at = $4, updated_at = $4
		WHERE id = $1 AND done_on IS NULL
		RETURNING `+taskColumns, id, on, by, at)
}

// untickTask takes a tick back. ErrNotFound when it is not ticked.
func untickTask(ctx context.Context, q store.Querier, id int64, at time.Time) (task, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("untick task %d", id), scanTask, `
		UPDATE tasks SET done_on = NULL, done_by_id = NULL, done_at = NULL, updated_at = $2
		WHERE id = $1 AND done_on IS NOT NULL
		RETURNING `+taskColumns, id, at)
}

// deleteTask removes a task. ErrNotFound when there is none.
func deleteTask(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("delete task %d", id), `DELETE FROM tasks WHERE id = $1`, id)
}

// taskByTitle returns a person's task with this title, the first if there are
// several. ErrNotFound when they have none.
func taskByTitle(ctx context.Context, q store.Querier, personID int64, title string) (task, error) {
	return store.QueryOne(ctx, q, "task by title", scanTask,
		`SELECT `+taskColumns+` FROM tasks WHERE person_id = $1 AND title = $2 ORDER BY id LIMIT 1`,
		personID, title)
}
