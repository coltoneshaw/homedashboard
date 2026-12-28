package tasks

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/dates/repeat"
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
	// Rule is how it repeats, counted from StartsOn; nil for once.
	Rule     *repeat.Rule
	StartsOn dates.Date
	// Follows is the done to-do this one was made from.
	Follows *int64
}

const taskColumns = `id, title, note, person_id, due_on, created_by_id, done_on, done_by_id, done_at, created_at,
	follows_id, starts_on, repeat_every, repeat_interval, repeat_weekdays, repeat_month_day, repeat_nth,
	repeat_weekday, repeat_ends_on, repeat_count`

// ruleColumns is a rule as its columns hold it: all null for none.
type ruleColumns struct {
	StartsOn *dates.Date
	Every    *string
	Interval *int
	Weekdays *int
	MonthDay *int
	Nth      *int
	Weekday  *int
	EndsOn   *dates.Date
	Count    *int
}

func scanTask(row store.Row) (task, error) {
	var t task
	var c ruleColumns
	err := row.Scan(&t.ID, &t.Title, &t.Note, &t.PersonID, &t.DueOn, &t.CreatedBy, &t.DoneOn, &t.DoneBy, &t.DoneAt, &t.CreatedAt,
		&t.Follows, &c.StartsOn, &c.Every, &c.Interval, &c.Weekdays, &c.MonthDay, &c.Nth, &c.Weekday, &c.EndsOn, &c.Count)
	if err != nil || c.Every == nil {
		return t, err
	}
	r := repeat.Rule{
		Every: repeat.Every(*c.Every), Interval: deref(c.Interval),
		Weekdays: dates.Weekdays(deref(c.Weekdays)), //nolint:gosec // G115: the column's CHECK holds it to 1..127
		MonthDay: deref(c.MonthDay), Nth: deref(c.Nth), Weekday: deref(c.Weekday), Count: deref(c.Count),
	}
	if c.EndsOn != nil {
		r.EndsOn = *c.EndsOn
	}
	t.Rule = &r
	if c.StartsOn != nil {
		t.StartsOn = *c.StartsOn
	}
	return t, nil
}

func deref(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

// columnsOf is a task's rule as its columns hold it: null for nothing set.
func columnsOf(t *task) ruleColumns {
	if t.Rule == nil {
		return ruleColumns{}
	}
	r := t.Rule
	set := func(n int) *int {
		if n == 0 {
			return nil
		}
		return &n
	}
	every := string(r.Every)
	starts := t.StartsOn
	var ends *dates.Date
	if !r.EndsOn.IsZero() {
		ends = &r.EndsOn
	}
	return ruleColumns{
		StartsOn: &starts, Every: &every, Interval: set(max(r.Interval, 1)), Weekdays: set(int(r.Weekdays)),
		MonthDay: set(r.MonthDay), Nth: set(r.Nth), Weekday: set(r.Weekday), EndsOn: ends, Count: set(r.Count),
	}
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
	c := columnsOf(&t)
	return store.QueryOne(ctx, q, "create task", scanTask, `
		INSERT INTO tasks (title, note, person_id, due_on, created_by_id, created_at, updated_at, follows_id,
		    is_as_made, starts_on, repeat_every, repeat_interval, repeat_weekdays, repeat_month_day, repeat_nth,
		    repeat_weekday, repeat_ends_on, repeat_count)
		VALUES ($1, $2, $3, $4, $5, $6, $6, $7, $7::bigint IS NOT NULL, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING `+taskColumns,
		t.Title, t.Note, t.PersonID, t.DueOn, t.CreatedBy, at, t.Follows,
		c.StartsOn, c.Every, c.Interval, c.Weekdays, c.MonthDay, c.Nth, c.Weekday, c.EndsOn, c.Count)
}

// updateTask changes what a person can change on a task that is not done.
// ErrNotFound when there is none, or when it was ticked in the meantime.
func updateTask(ctx context.Context, q store.Querier, t task, at time.Time) (task, error) {
	c := columnsOf(&t)
	return store.QueryOne(ctx, q, fmt.Sprintf("update task %d", t.ID), scanTask, `
		UPDATE tasks SET title = $2, note = $3, person_id = $4, due_on = $5, updated_at = $6, is_as_made = false,
		    starts_on = $7, repeat_every = $8, repeat_interval = $9, repeat_weekdays = $10, repeat_month_day = $11,
		    repeat_nth = $12, repeat_weekday = $13, repeat_ends_on = $14, repeat_count = $15
		WHERE id = $1 AND done_on IS NULL
		RETURNING `+taskColumns,
		t.ID, t.Title, t.Note, t.PersonID, t.DueOn, at,
		c.StartsOn, c.Every, c.Interval, c.Weekdays, c.MonthDay, c.Nth, c.Weekday, c.EndsOn, c.Count)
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

// follower is the to-do made when this one was ticked: whether it is done,
// and whether it is still as it was made, nobody having changed it since.
// The row is locked for the rest of the transaction, so a tick of it waits.
type follower struct {
	Done, AsMade bool
}

// lockFollower reads and locks the to-do made when this one was ticked.
// ErrNotFound when there is none.
func lockFollower(ctx context.Context, q store.Querier, id int64) (follower, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("the to-do after %d", id), func(r store.Row) (follower, error) {
		var f follower
		err := r.Scan(&f.Done, &f.AsMade)
		return f, err
	}, `SELECT done_on IS NOT NULL AS done, is_as_made FROM tasks WHERE follows_id = $1 FOR UPDATE`, id)
}

// dropFollower removes the to-do made when this one was ticked, if it is
// still open and as it was made.
func dropFollower(ctx context.Context, q store.Querier, id int64) error {
	return store.Exec(ctx, q, fmt.Sprintf("drop the to-do after %d", id),
		`DELETE FROM tasks WHERE follows_id = $1 AND done_on IS NULL AND is_as_made`, id)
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
