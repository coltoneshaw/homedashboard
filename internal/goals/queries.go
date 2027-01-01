package goals

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Every query on Goals' own tables (00034_goals.sql, 00088_goal_sources.sql,
// 00091_goal_skips.sql): goal_containers, goals, goal_people, goal_tracks,
// goal_steps, goal_entries, goal_sources and goal_skips. Each runs through
// the store's helpers (docs/sql.md), takes a store.Querier so it works alone
// or inside db.InTx, and is handed the time it writes and the day it reads:
// nothing here reads a clock. No query joins a platform table; the service
// reads people through the store.
//
// In the row types a nullable column the service reads as "not set" is held
// as its zero value: "" for a word, 0 for the weekday mask, the zero
// dates.Date for a day. A column whose NULL means something different from
// its zero (an id, an amount on a track, an instant) is a pointer. A value is
// a quantity.Quantity, whole thousandths, and never a float.

// containerRow is one goal_containers row: a name that holds goals and other
// containers, up to four levels deep.
type containerRow struct {
	ID                int64
	ParentContainerID *int64 // nil: a top container
	Depth             int
	Name              string
	Note              string
	Question          string // what the container asks the family; "" for none
	NoteByID          *int64 // who last wrote the note
	NoteOn            dates.Date
	StartOn           dates.Date // information only
	EndOn             dates.Date
	SortOrder         int
	PutAwayOn         dates.Date // its own stamp; one above it may be stamped instead
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

const containerColumns = `id, parent_container_id, depth, name, note, question, note_by_id, note_on, start_on, end_on, sort_order, put_away_on,
	created_at, updated_at`

func scanContainer(row store.Row) (containerRow, error) {
	var c containerRow
	err := row.Scan(&c.ID, &c.ParentContainerID, &c.Depth, &c.Name, &c.Note, &c.Question, &c.NoteByID, &c.NoteOn, &c.StartOn, &c.EndOn, &c.SortOrder,
		&c.PutAwayOn, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// insertContainer writes a container as it is given. The depth rule, which
// compares two rows, is createContainer's (rules.go).
func insertContainer(ctx context.Context, q store.Querier, c containerRow, at time.Time) (containerRow, error) {
	return store.QueryOne(ctx, q, "insert goal container", scanContainer, `
		INSERT INTO goal_containers (parent_container_id, depth, name, note, question, note_by_id, note_on, start_on,
			end_on, sort_order, put_away_on, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12)
		RETURNING `+containerColumns,
		c.ParentContainerID, c.Depth, c.Name, c.Note, c.Question, c.NoteByID, c.NoteOn, c.StartOn, c.EndOn,
		c.SortOrder, c.PutAwayOn, at)
}

// getContainer reads one container. store.ErrNotFound when there is none.
func getContainer(ctx context.Context, q store.Querier, id int64) (containerRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get goal container %d", id), scanContainer,
		`SELECT `+containerColumns+` FROM goal_containers WHERE id = $1`, id)
}

// updateContainer writes a container's own words, dates and place among its
// siblings. Its parent and depth do not change here. store.ErrNotFound when
// there is none.
func updateContainer(ctx context.Context, q store.Querier, c containerRow, at time.Time) (containerRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("update goal container %d", c.ID), scanContainer, `
		UPDATE goal_containers
		SET name = $2, note = $3, question = $4, note_by_id = $5, note_on = $6, start_on = $7, end_on = $8,
			sort_order = $9, updated_at = $10
		WHERE id = $1
		RETURNING `+containerColumns,
		c.ID, c.Name, c.Note, c.Question, c.NoteByID, c.NoteOn, c.StartOn, c.EndOn, c.SortOrder, at)
}

// stampContainerPutAway sets a container's own put-away day, or clears it
// with the zero date. store.ErrNotFound when there is none.
func stampContainerPutAway(ctx context.Context, q store.Querier, id int64, day dates.Date, at time.Time) (containerRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("put away goal container %d", id), scanContainer, `
		UPDATE goal_containers SET put_away_on = $2, updated_at = $3 WHERE id = $1
		RETURNING `+containerColumns, id, day, at)
}

// countOpenGoalsIn counts the goals still running in any of the containers.
func countOpenGoalsIn(ctx context.Context, q store.Querier, containerIDs []int64) (int, error) {
	return store.QueryOne(ctx, q, "count open goals in containers", func(r store.Row) (n int, err error) {
		err = r.Scan(&n)
		return n, err
	}, `SELECT count(*) FROM goals WHERE container_id = ANY($1) AND outcome IS NULL AND archived_at IS NULL`, containerIDs)
}

// listContainers reads every container, put away or not, a level at a time:
// by depth, then parent, then the order a parent gave them. The tree
// (tree.go) is built from this one read.
func listContainers(ctx context.Context, q store.Querier) ([]containerRow, error) {
	return store.QueryAll(ctx, q, "list goal containers", scanContainer, `
		SELECT `+containerColumns+` FROM goal_containers
		ORDER BY depth, parent_container_id NULLS FIRST, sort_order, id`)
}

// goalRow is one goals row: the definition the kernel scores, the goal's
// place, and its life.
type goalRow struct {
	ID          int64
	ContainerID int64
	SeriesID    int64 // set when the goal is read; insertGoal makes or finds it
	Title       string
	ShortTitle  string
	LogLabel    string
	IsUnderPlus bool
	Why         string

	TypeKey      string
	Shape        string
	Direction    string // "" unless a total
	Aggregate    string // "" unless a level
	Counting     string // "" unless a total
	StepsOrdered bool
	UnitKind     string
	UnitLabel    string
	Decimals     int
	StepMilli    quantity.Quantity

	Frame    string
	StartOn  dates.Date
	DueOn    dates.Date // zero: no end date
	Period   string     // "" unless repeating
	Weekdays int        // a bit mask, Monday 1 ... Sunday 64; 0: any day
	Rhythm   string     // "" for a date goal

	Audience  string
	Tracking  string
	IsCatchUp bool

	ClosedOn        dates.Date // zero: open
	Outcome         string     // "" while open
	ContinuesGoalID *int64
	ContinuesKind   string // "" unless ContinuesGoalID is set
	StreakFromOn    dates.Date
	ArchivedAt      *time.Time
	// PausedOn is the day a parent paused the goal, and PausedByID who did;
	// zero and nil while it is not paused by a parent.
	PausedOn    dates.Date
	PausedByID  *int64
	CreatedByID *int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

const goalColumns = `id, container_id, series_id, title, short_title, log_label, is_under_plus, why,
	type_key, shape, direction, aggregate, counting, steps_ordered, unit_kind, unit_label, decimals, step_milli,
	frame, start_on, due_on, period, weekdays, rhythm, audience, tracking, is_catch_up,
	closed_on, outcome, continues_goal_id, continues_kind, streak_from_on, archived_at, created_by_id,
	created_at, updated_at, paused_on, paused_by_id`

func scanGoal(row store.Row) (goalRow, error) {
	var (
		g                                                                  goalRow
		direction, aggregate, counting, period, rhythm, outcome, continues *string
		weekdays                                                           *int
	)
	err := row.Scan(&g.ID, &g.ContainerID, &g.SeriesID, &g.Title, &g.ShortTitle, &g.LogLabel, &g.IsUnderPlus, &g.Why,
		&g.TypeKey, &g.Shape, &direction, &aggregate, &counting, &g.StepsOrdered, &g.UnitKind, &g.UnitLabel,
		&g.Decimals, &g.StepMilli,
		&g.Frame, &g.StartOn, &g.DueOn, &period, &weekdays, &rhythm, &g.Audience, &g.Tracking, &g.IsCatchUp,
		&g.ClosedOn, &outcome, &g.ContinuesGoalID, &continues, &g.StreakFromOn, &g.ArchivedAt, &g.CreatedByID,
		&g.CreatedAt, &g.UpdatedAt, &g.PausedOn, &g.PausedByID)
	g.Direction, g.Aggregate, g.Counting = text(direction), text(aggregate), text(counting)
	g.Period, g.Rhythm, g.Outcome, g.ContinuesKind = text(period), text(rhythm), text(outcome), text(continues)
	if weekdays != nil {
		g.Weekdays = *weekdays
	}
	return g, err
}

// insertGoal writes a goal's own row as it is given, closed or archived
// included (the seed and the tests make both). The rules that span its
// people, tracks and steps are createGoal's (rules.go).
func insertGoal(ctx context.Context, q store.Querier, g goalRow, at time.Time) (goalRow, error) {
	seriesID, containerID, err := seriesFor(ctx, q, g)
	if err != nil {
		return goalRow{}, err
	}
	g.ContainerID = containerID
	return store.QueryOne(ctx, q, "insert goal", scanGoal, `
		INSERT INTO goals (container_id, series_id, title, short_title, log_label, is_under_plus, why,
			type_key, shape, direction, aggregate, counting, steps_ordered, unit_kind, unit_label, decimals, step_milli,
			frame, start_on, due_on, period, weekdays, rhythm, audience, tracking, is_catch_up,
			closed_on, outcome, continues_goal_id, continues_kind, streak_from_on, archived_at, created_by_id,
			created_at, updated_at)
		VALUES ($1, $32, $2, $3, $33, $34, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
			$21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $31)
		RETURNING `+goalColumns,
		g.ContainerID, g.Title, g.ShortTitle, g.Why,
		g.TypeKey, g.Shape, orNull(g.Direction), orNull(g.Aggregate), orNull(g.Counting), g.StepsOrdered,
		g.UnitKind, g.UnitLabel, g.Decimals, g.StepMilli,
		g.Frame, g.StartOn, g.DueOn, orNull(g.Period), maskOrNull(g.Weekdays), orNull(g.Rhythm),
		g.Audience, g.Tracking, g.IsCatchUp,
		g.ClosedOn, orNull(g.Outcome), g.ContinuesGoalID, orNull(g.ContinuesKind), g.StreakFromOn, g.ArchivedAt,
		g.CreatedByID, at, seriesID, g.LogLabel, g.IsUnderPlus)
}

// scanID reads a row of one id.
func scanID(row store.Row) (int64, error) {
	var id int64
	err := row.Scan(&id)
	return id, err
}

// seriesFor answers the series a goal about to be written belongs to, and
// the container it stands in. A goal that continues another is in that
// goal's series, in the series' container whatever the goal asked for; a
// goal that continues nothing starts a series of its own in its container.
func seriesFor(ctx context.Context, q store.Querier, g goalRow) (seriesID, containerID int64, err error) {
	if g.ContinuesGoalID == nil {
		seriesID, err = store.QueryOne(ctx, q, "insert goal series", scanID,
			`INSERT INTO goal_series (container_id) VALUES ($1) RETURNING id`, g.ContainerID)
		return seriesID, g.ContainerID, err
	}
	type place struct{ series, container int64 }
	p, err := store.QueryOne(ctx, q, "get the series of the goal continued",
		func(r store.Row) (place, error) { var p place; return p, r.Scan(&p.series, &p.container) },
		`SELECT series_id, container_id FROM goals WHERE id = $1`, *g.ContinuesGoalID)
	return p.series, p.container, err
}

// getGoal reads one goal, closed or archived included. store.ErrNotFound
// when there is none.
func getGoal(ctx context.Context, q store.Querier, id int64) (goalRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get goal %d", id), scanGoal,
		`SELECT `+goalColumns+` FROM goals WHERE id = $1`, id)
}

// listGoalsByIDs reads the goals named, closed or archived included, in id
// order: one statement however many. An id with no goal gives no row.
func listGoalsByIDs(ctx context.Context, q store.Querier, ids []int64) ([]goalRow, error) {
	return store.QueryAll(ctx, q, "list goals by id", scanGoal, `
		SELECT `+goalColumns+` FROM goals WHERE id = ANY($1::bigint[]) ORDER BY id`, ids)
}

// listGoalsLive reads every goal live on a day: started, not closed and not
// archived. Whether its container is put away is the tree's to answer, not
// this query's.
func listGoalsLive(ctx context.Context, q store.Querier, today dates.Date) ([]goalRow, error) {
	return store.QueryAll(ctx, q, "list live goals", scanGoal, `
		SELECT `+goalColumns+` FROM goals
		WHERE start_on <= $1 AND closed_on IS NULL AND archived_at IS NULL
		ORDER BY id`, today)
}

// listGoalsOverlapping reads every goal that is not archived whose life
// touches the days from to to, both included: it started by the last day and
// was not closed before the first. A goal across three years is one row,
// found for a range in any of them.
func listGoalsOverlapping(ctx context.Context, q store.Querier, from, to dates.Date) ([]goalRow, error) {
	return store.QueryAll(ctx, q, "list goals in a range", scanGoal, `
		SELECT `+goalColumns+` FROM goals
		WHERE start_on <= $2 AND (closed_on IS NULL OR closed_on >= $1) AND archived_at IS NULL
		ORDER BY id`, from, to)
}

// The states listGoalsByState answers. Active and done are live goals and are
// read with listGoalsLive.
const (
	goalsClosed   = "closed"   // closed and not archived, whatever the container
	goalsArchived = "archived" // archived, closed or not
)

// listGoalsByState reads every closed goal that is not archived
// (goalsClosed), or every archived goal (goalsArchived).
func listGoalsByState(ctx context.Context, q store.Querier, state string) ([]goalRow, error) {
	if state != goalsClosed && state != goalsArchived {
		return nil, fmt.Errorf("goals: list goals by state: no state %q", state)
	}
	return store.QueryAll(ctx, q, "list goals by state", scanGoal, `
		SELECT `+goalColumns+` FROM goals
		WHERE ($1 = 'closed' AND closed_on IS NOT NULL AND archived_at IS NULL)
		   OR ($1 = 'archived' AND archived_at IS NOT NULL)
		ORDER BY id`, state)
}

// goalLink is what the series walk and the list of things need of every
// goal: what it continues, how, where it is, its title and whether it is
// archived.
type goalLink struct {
	ID              int64
	ContinuesGoalID *int64
	ContinuesKind   string // "repeat" or "replacement"; "" when it continues nothing
	ContainerID     int64
	SeriesID        int64
	Title           string
	ArchivedAt      *time.Time
}

const goalLinkColumns = `id, continues_goal_id, continues_kind, container_id, series_id, title, archived_at`

func scanGoalLink(row store.Row) (goalLink, error) {
	var (
		l    goalLink
		kind *string
	)
	err := row.Scan(&l.ID, &l.ContinuesGoalID, &kind, &l.ContainerID, &l.SeriesID, &l.Title, &l.ArchivedAt)
	l.ContinuesKind = text(kind)
	return l, err
}

// listGoalLinks reads the links of every goal, archived ones included.
func listGoalLinks(ctx context.Context, q store.Querier) ([]goalLink, error) {
	return store.QueryAll(ctx, q, "list goal links", scanGoalLink,
		`SELECT `+goalLinkColumns+` FROM goals ORDER BY id`)
}

// goalPersonRow is one goal_people row: a person a goal is for (an owner) or
// who backs it (a supporter).
type goalPersonRow struct {
	GoalID    int64
	PersonID  int64
	Role      string // "owner" or "support"
	Note      string
	LeftOn    dates.Date // zero: still on the goal
	CreatedAt time.Time
	UpdatedAt time.Time
}

const goalPersonColumns = `goal_id, person_id, role, note, left_on, created_at, updated_at`

func scanGoalPerson(row store.Row) (goalPersonRow, error) {
	var p goalPersonRow
	err := row.Scan(&p.GoalID, &p.PersonID, &p.Role, &p.Note, &p.LeftOn, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

// insertGoalPerson puts a person on a goal. store.ErrConflict when they are
// on it already.
func insertGoalPerson(ctx context.Context, q store.Querier, p goalPersonRow, at time.Time) (goalPersonRow, error) {
	return store.QueryOne(ctx, q, "insert goal person", scanGoalPerson, `
		INSERT INTO goal_people (goal_id, person_id, role, note, left_on, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		RETURNING `+goalPersonColumns,
		p.GoalID, p.PersonID, p.Role, p.Note, p.LeftOn, at)
}

// listGoalPeople reads the people of every goal named, those who have left
// included, goal by goal.
func listGoalPeople(ctx context.Context, q store.Querier, goalIDs []int64) ([]goalPersonRow, error) {
	return store.QueryAll(ctx, q, "list goal people", scanGoalPerson, `
		SELECT `+goalPersonColumns+` FROM goal_people
		WHERE goal_id = ANY($1::bigint[])
		ORDER BY goal_id, person_id`, goalIDs)
}

// listOnGoals lists which of these people are still on an open goal. The
// platform's store says who is inactive; goals asks it, never its table.
func listOnGoals(ctx context.Context, q store.Querier, personIDs []int64) ([]goalPersonRow, error) {
	return store.QueryAll(ctx, q, "list people on goals", scanGoalPerson, `
		SELECT `+goalPersonColumns+` FROM goal_people
		WHERE left_on IS NULL
		  AND person_id = ANY($1)
		  AND goal_id IN (SELECT id FROM goals WHERE closed_on IS NULL AND archived_at IS NULL)
		ORDER BY goal_id, person_id`, personIDs)
}

// trackRow is one goal_tracks row: one scored number of a goal, a person's
// or, with no person, the goal's shared or household one.
type trackRow struct {
	ID          int64
	GoalID      int64
	PersonID    *int64 // nil: the shared or household number
	StartMilli  *quantity.Quantity
	TargetMilli *quantity.Quantity
	FloorMilli  *quantity.Quantity
	SortOrder   int
	EndedOn     dates.Date // zero: live
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

const trackColumns = `id, goal_id, person_id, start_milli, target_milli, floor_milli, sort_order, ended_on,
	created_at, updated_at`

func scanTrack(row store.Row) (trackRow, error) {
	var tr trackRow
	err := row.Scan(&tr.ID, &tr.GoalID, &tr.PersonID, &tr.StartMilli, &tr.TargetMilli, &tr.FloorMilli,
		&tr.SortOrder, &tr.EndedOn, &tr.CreatedAt, &tr.UpdatedAt)
	return tr, err
}

// insertTrack adds a track to a goal. store.ErrReferenced when its person is
// not on the goal; store.ErrConflict when the goal has a track for that
// person, or one with no person, already.
func insertTrack(ctx context.Context, q store.Querier, tr trackRow, at time.Time) (trackRow, error) {
	return store.QueryOne(ctx, q, "insert goal track", scanTrack, `
		INSERT INTO goal_tracks (goal_id, person_id, start_milli, target_milli, floor_milli, sort_order, ended_on,
			created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
		RETURNING `+trackColumns,
		tr.GoalID, tr.PersonID, tr.StartMilli, tr.TargetMilli, tr.FloorMilli, tr.SortOrder, tr.EndedOn, at)
}

// listTracks reads the tracks of every goal named, ended ones included, in
// each goal's order.
func listTracks(ctx context.Context, q store.Querier, goalIDs []int64) ([]trackRow, error) {
	return store.QueryAll(ctx, q, "list goal tracks", scanTrack, `
		SELECT `+trackColumns+` FROM goal_tracks
		WHERE goal_id = ANY($1::bigint[])
		ORDER BY goal_id, sort_order, id`, goalIDs)
}

// stepRow is one goal_steps row: one thing to tick on a list.
type stepRow struct {
	ID        int64
	GoalID    int64
	Title     string
	SortOrder int
	WeekOf    dates.Date // the Monday of the week it belongs to; zero: none
	DueOn     dates.Date // zero: none
	IsGate    bool       // only a parent ticks it, and it is left out of the count
	RemovedAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

const stepColumns = `id, goal_id, title, sort_order, week_of, due_on, is_gate, removed_at, created_at, updated_at`

func scanStep(row store.Row) (stepRow, error) {
	var s stepRow
	err := row.Scan(&s.ID, &s.GoalID, &s.Title, &s.SortOrder, &s.WeekOf, &s.DueOn, &s.IsGate, &s.RemovedAt,
		&s.CreatedAt, &s.UpdatedAt)
	return s, err
}

// insertStep adds a step to a goal's list.
func insertStep(ctx context.Context, q store.Querier, s stepRow, at time.Time) (stepRow, error) {
	return store.QueryOne(ctx, q, "insert goal step", scanStep, `
		INSERT INTO goal_steps (goal_id, title, sort_order, week_of, due_on, is_gate, removed_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
		RETURNING `+stepColumns,
		s.GoalID, s.Title, s.SortOrder, s.WeekOf, s.DueOn, s.IsGate, s.RemovedAt, at)
}

// listSteps reads the steps of every goal named, removed ones included, in
// each list's order. The kernel is handed only the ones not removed.
func listSteps(ctx context.Context, q store.Querier, goalIDs []int64) ([]stepRow, error) {
	return store.QueryAll(ctx, q, "list goal steps", scanStep, `
		SELECT `+stepColumns+` FROM goal_steps
		WHERE goal_id = ANY($1::bigint[])
		ORDER BY goal_id, sort_order, id`, goalIDs)
}

// entryRow is one goal_entries row: one dated fact on one track.
type entryRow struct {
	ID           int64
	GoalID       int64
	TrackID      int64
	StepID       *int64
	OnDate       dates.Date
	ValueMilli   quantity.Quantity
	PersonID     *int64 // who it is for; always nil on a household goal
	RecordedByID *int64 // who entered it; the audit trail only
	Origin       string // "hand", "todo" or "reset"
	Note         string
	Detail       json.RawMessage // a JSON object: reps, minutes
	VoidedAt     *time.Time
	VoidedByID   *int64 // who took it back; nil when not voided, or no person did
	CreatedAt    time.Time
	UpdatedAt    time.Time

	// A fed entry's source and the module's name for its fact; nil and ""
	// on an entry logged in Goals.
	SourceID  *int64
	SourceRef string
	// SupersededByID is the fed entry that took this hand entry's place.
	SupersededByID *int64
}

const entryColumns = `id, goal_id, track_id, step_id, on_date, value_milli, person_id, recorded_by_id, origin, note,
	detail, voided_at, voided_by_id, created_at, updated_at, source_id, source_ref, superseded_by_id`

func scanEntry(row store.Row) (entryRow, error) {
	var e entryRow
	err := row.Scan(&e.ID, &e.GoalID, &e.TrackID, &e.StepID, &e.OnDate, &e.ValueMilli, &e.PersonID,
		&e.RecordedByID, &e.Origin, &e.Note, &e.Detail, &e.VoidedAt, &e.VoidedByID, &e.CreatedAt, &e.UpdatedAt,
		&e.SourceID, &e.SourceRef, &e.SupersededByID)
	return e, err
}

// insertEntry writes an entry as it is given: no rule of 02 section 13.7 is
// checked here (the household credit and the entry bounds are phase 5's).
// An empty origin is "hand" and an empty detail is {}.
func insertEntry(ctx context.Context, q store.Querier, e entryRow, at time.Time) (entryRow, error) {
	origin, detail := e.Origin, []byte(e.Detail)
	if origin == "" {
		origin = "hand"
	}
	if len(detail) == 0 {
		detail = []byte(`{}`)
	}
	return store.QueryOne(ctx, q, "insert goal entry", scanEntry, `
		INSERT INTO goal_entries (goal_id, track_id, step_id, on_date, value_milli, person_id, recorded_by_id, origin,
			note, detail, voided_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12)
		RETURNING `+entryColumns,
		e.GoalID, e.TrackID, e.StepID, e.OnDate, e.ValueMilli, e.PersonID, e.RecordedByID, origin,
		e.Note, detail, e.VoidedAt, at)
}

// getEntry reads one entry by id, voided or not.
func getEntry(ctx context.Context, q store.Querier, id int64) (entryRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get goal entry %d", id), scanEntry,
		`SELECT `+entryColumns+` FROM goal_entries WHERE id = $1`, id)
}

// voidEntry marks an entry removed at a time. An entry already voided is not
// found, and keeps the time and the person it was voided at and by. By is nil
// when no person did it.
func voidEntry(ctx context.Context, q store.Querier, id int64, at time.Time, by *int64) (entryRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("void goal entry %d", id), scanEntry, `
		UPDATE goal_entries SET voided_at = $2, voided_by_id = $3, updated_at = $2
		WHERE id = $1 AND voided_at IS NULL
		RETURNING `+entryColumns, id, at, by)
}

// listLiveEntries reads what scoring reads: every entry on the tracks named
// that is not voided, track by track, oldest first.
func listLiveEntries(ctx context.Context, q store.Querier, trackIDs []int64) ([]entryRow, error) {
	return store.QueryAll(ctx, q, "list live goal entries", scanEntry, `
		SELECT `+entryColumns+` FROM goal_entries
		WHERE track_id = ANY($1::bigint[]) AND voided_at IS NULL
		ORDER BY track_id, on_date, id`, trackIDs)
}

// listEntriesInRange reads the entries of the goals named dated from to to,
// both included, voided ones too, newest first.
func listEntriesInRange(ctx context.Context, q store.Querier, goalIDs []int64, from, to dates.Date) ([]entryRow, error) {
	return store.QueryAll(ctx, q, "list goal entries in a range", scanEntry, `
		SELECT `+entryColumns+` FROM goal_entries
		WHERE goal_id = ANY($1::bigint[]) AND on_date BETWEEN $2 AND $3
		ORDER BY on_date DESC, id DESC`, goalIDs, from, to)
}

// text is a nullable word as the row types hold it: "" for NULL.
func text(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// orNull binds "" as NULL, for a nullable word.
func orNull(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// maskOrNull binds a weekday mask of 0 (any day) as NULL.
func maskOrNull(mask int) *int {
	if mask == 0 {
		return nil
	}
	return &mask
}

// updateGoal writes what a parent may change on a goal: its place, words,
// end day, pace and closing. It never touches the goal's type, frame or
// people. store.ErrNotFound when there is no such goal.
func updateGoal(ctx context.Context, q store.Querier, g goalRow, at time.Time) (goalRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("update goal %d", g.ID), scanGoal, `
		UPDATE goals SET title = $2, short_title = $3, why = $4, due_on = $5, rhythm = $6,
			closed_on = $7, outcome = $8, streak_from_on = $9, updated_at = $10, paused_on = $11, paused_by_id = $12,
			log_label = $13, is_under_plus = $14
		WHERE id = $1
		RETURNING `+goalColumns,
		g.ID, g.Title, g.ShortTitle, g.Why, g.DueOn, orNull(g.Rhythm), g.ClosedOn, orNull(g.Outcome), g.StreakFromOn, at,
		g.PausedOn, g.PausedByID, g.LogLabel, g.IsUnderPlus)
}

// setGoalType writes a goal's type key.
func setGoalType(ctx context.Context, q store.Querier, id int64, typeKey string, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("set goal %d type", id), `
		UPDATE goals SET type_key = $2, updated_at = $3 WHERE id = $1`, id, typeKey, at)
}

// endSource ends a goal's source on a day. Its entries stay and point at it.
func endSource(ctx context.Context, q store.Querier, id int64, on dates.Date, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("end goal source %d", id), `
		UPDATE goal_sources SET ended_on = $2, updated_at = $3 WHERE id = $1`, id, on, at)
}

// updateTrackTargets writes a track's target and floor.
func updateTrackTargets(ctx context.Context, q store.Querier, tr trackRow, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("update goal track %d", tr.ID), `
		UPDATE goal_tracks SET target_milli = $2, floor_milli = $3, updated_at = $4 WHERE id = $1`,
		tr.ID, tr.TargetMilli, tr.FloorMilli, at)
}

// setGoalPerson sets a person's role on a goal and whether they have left it.
func setGoalPerson(ctx context.Context, q store.Querier, goalID, personID int64, role string, leftOn dates.Date, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("update goal %d person %d", goalID, personID), `
		UPDATE goal_people SET role = $3, left_on = $4, updated_at = $5 WHERE goal_id = $1 AND person_id = $2`,
		goalID, personID, role, leftOn, at)
}

// setTrackEnded puts a track away from a day, or brings it back with a zero day.
func setTrackEnded(ctx context.Context, q store.Querier, trackID int64, endedOn dates.Date, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("end goal track %d", trackID), `
		UPDATE goal_tracks SET ended_on = $2, updated_at = $3 WHERE id = $1`, trackID, endedOn, at)
}

// lockGoal reads a goal and holds it until the transaction ends, so two
// changes to it follow one another. store.ErrNotFound when there is none.
func lockGoal(ctx context.Context, q store.Querier, id int64) (goalRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("lock goal %d", id), scanGoal,
		`SELECT `+goalColumns+` FROM goals WHERE id = $1 FOR UPDATE`, id)
}

// lockSeries holds a series' row until the transaction ends. A move updates
// that row and its goals follow, so a write to a goal takes it before the
// goal's own row: two writes to goals of one series then queue on it, and
// neither holds a goal the other's move needs.
func lockSeries(ctx context.Context, q store.Querier, seriesID int64) error {
	_, err := store.QueryOne(ctx, q, fmt.Sprintf("lock goal series %d", seriesID), scanID,
		`SELECT id FROM goal_series WHERE id = $1 FOR UPDATE`, seriesID)
	return err
}

// lockContainerRead holds the containers against a put away until the
// transaction ends, and says whether any of them is put away now. Putting
// one away takes the same locks the other way, so a goal is never made in a
// container as it is put away.
func lockContainerRead(ctx context.Context, q store.Querier, ids []int64) (bool, error) {
	away, err := store.QueryAll(ctx, q, "lock goal containers", func(r store.Row) (bool, error) {
		var a bool
		err := r.Scan(&a)
		return a, err
	}, `SELECT put_away_on IS NOT NULL AS is_away FROM goal_containers WHERE id = ANY($1) ORDER BY id FOR SHARE`, ids)
	return slices.Contains(away, true), err
}

// lockContainerWrite holds one container against any goal made inside it,
// and answers it as it stands. store.ErrNotFound when there is none.
func lockContainerWrite(ctx context.Context, q store.Querier, id int64) (containerRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("lock goal container %d", id), scanContainer,
		`SELECT `+containerColumns+` FROM goal_containers WHERE id = $1 FOR UPDATE`, id)
}

// deleteGoal removes a goal and, with it, its tracks, steps and people.
// store.ErrReferenced when an entry or a goal that continues it holds on to
// it, store.ErrNotFound when there is none.
// The series goes with its last goal.
func deleteGoal(ctx context.Context, q store.Querier, id int64) error {
	seriesID, err := store.QueryOne(ctx, q, fmt.Sprintf("delete goal %d", id), scanID,
		`DELETE FROM goals WHERE id = $1 RETURNING series_id`, id)
	if err != nil {
		return err
	}
	return store.Exec(ctx, q, "delete an empty goal series", `
		DELETE FROM goal_series WHERE id = $1 AND NOT EXISTS (SELECT 1 FROM goals WHERE series_id = $1)`, seriesID)
}

// moveSeries puts a series in a container. Its goals follow: the foreign key
// from goals to the series row carries the container to each of them.
func moveSeries(ctx context.Context, q store.Querier, seriesID, containerID int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("move goal series %d", seriesID), `
		UPDATE goal_series SET container_id = $2 WHERE id = $1`, seriesID, containerID)
}

// sourceRow is one goal_sources row: one module's offer bound to one goal.
type sourceRow struct {
	ID          int64
	GoalID      int64
	OfferKey    string
	Module      string
	Picked      json.RawMessage // a JSON object: field key to the values picked
	ReadsFrom   dates.Date
	EndedOn     dates.Date // zero while it is live
	State       string     // ok, partial or missing: what the last read said
	StateDetail string
	Hand        string     // beside when a parent keeps logging by hand; empty is the offer's own
	LastReadAt  *time.Time // last read, or opened again: reopenSource moves it so a closed goal's days are no gap
	AsOf        *time.Time // when the last read's numbers were current; nil while they are (home.GoalAnswer.AsOf)
	AsOfFrom    string     // the outside system's name while AsOf is set; empty is the module's title
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

const sourceColumns = `id, goal_id, offer_key, module, picked, reads_from, ended_on, state, state_detail,
	COALESCE(hand, ''), last_read_at, current_at, current_from, created_at, updated_at`

func scanSource(row store.Row) (sourceRow, error) {
	var r sourceRow
	err := row.Scan(&r.ID, &r.GoalID, &r.OfferKey, &r.Module, &r.Picked, &r.ReadsFrom, &r.EndedOn, &r.State,
		&r.StateDetail, &r.Hand, &r.LastReadAt, &r.AsOf, &r.AsOfFrom, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

// insertSource binds an offer to a goal, reading from a day.
func insertSource(ctx context.Context, q store.Querier, r sourceRow, at time.Time) (sourceRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("insert goal %d source", r.GoalID), scanSource, `
		INSERT INTO goal_sources (goal_id, offer_key, module, picked, reads_from, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		RETURNING `+sourceColumns,
		r.GoalID, r.OfferKey, r.Module, []byte(r.Picked), r.ReadsFrom, at)
}

// listLiveSources reads the live source of each goal named that has one.
func listLiveSources(ctx context.Context, q store.Querier, goalIDs []int64) ([]sourceRow, error) {
	return store.QueryAll(ctx, q, "list live goal sources", scanSource, `
		SELECT `+sourceColumns+` FROM goal_sources
		WHERE goal_id = ANY($1::bigint[]) AND ended_on IS NULL
		ORDER BY goal_id`, goalIDs)
}

// lockSource reads a source and holds it until the transaction ends, so two
// reads of it take turns. store.ErrNotFound when there is none.
func lockSource(ctx context.Context, q store.Querier, id int64) (sourceRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("lock goal source %d", id), scanSource,
		`SELECT `+sourceColumns+` FROM goal_sources WHERE id = $1 FOR UPDATE`, id)
}

// setSourcePick keeps a new pick on a source and clears what the last read
// said, until it is read again. The new pick counts from the day it was made
// (never earlier than the source already read from): what the old pick fed
// before that day stays as it was.
func setSourcePick(ctx context.Context, q store.Querier, id int64, picked json.RawMessage, from dates.Date, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("set goal source %d pick", id), `
		UPDATE goal_sources SET picked = $2, state = 'ok', state_detail = '', reads_from = GREATEST(reads_from, $3), updated_at = $4
		WHERE id = $1`, id, []byte(picked), from, at)
}

// setSourceHand lets entries logged by hand count beside the module's.
func setSourceHand(ctx context.Context, q store.Querier, id int64, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("set goal source %d hand", id), `
		UPDATE goal_sources SET hand = 'beside', updated_at = $2 WHERE id = $1`, id, at)
}

// setSourceRead keeps what a read of a source said, and when.
func setSourceRead(ctx context.Context, q store.Querier, id int64, state, detail string, asOf *time.Time, asOfFrom string, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("set goal source %d read", id), `
		UPDATE goal_sources SET state = $2, state_detail = $3, last_read_at = $4, updated_at = $4,
			current_at = $5, current_from = $6 WHERE id = $1`,
		id, state, detail, at, asOf, asOfFrom)
}

// listReadableSources reads the sources the job reads: live, of
// a goal that is open, not archived and not paused by a parent. An empty module is every module.
func listReadableSources(ctx context.Context, q store.Querier, module string) ([]sourceRow, error) {
	return store.QueryAll(ctx, q, "list readable goal sources", scanSource, `
		SELECT `+sourceColumns+` FROM goal_sources
		WHERE ended_on IS NULL AND ($1 = '' OR module = $1)
			AND goal_id IN (SELECT id FROM goals WHERE closed_on IS NULL AND archived_at IS NULL AND paused_on IS NULL)
		ORDER BY id`, module)
}

// listFedEntries reads the live entries copied from a source, oldest first.
func listFedEntries(ctx context.Context, q store.Querier, sourceID int64) ([]entryRow, error) {
	return store.QueryAll(ctx, q, fmt.Sprintf("list goal source %d entries", sourceID), scanEntry, `
		SELECT `+entryColumns+` FROM goal_entries
		WHERE source_id = $1 AND voided_at IS NULL
		ORDER BY on_date, id`, sourceID)
}

// insertFedEntry writes one entry copied from a source: nobody recorded it.
func insertFedEntry(ctx context.Context, q store.Querier, e entryRow, at time.Time) (entryRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("insert goal source %d entry", *e.SourceID), scanEntry, `
		INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, person_id, origin, detail, source_id,
			source_ref, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 'source', $6, $7, $8, $9, $9)
		RETURNING `+entryColumns,
		e.GoalID, e.TrackID, e.OnDate, e.ValueMilli, e.PersonID, []byte(e.Detail), e.SourceID, e.SourceRef, at)
}

// updateFedEntry moves a fed entry to the day, value and detail the module
// now answers for its fact.
func updateFedEntry(ctx context.Context, q store.Querier, e entryRow, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("update goal entry %d", e.ID), `
		UPDATE goal_entries SET on_date = $2, value_milli = $3, detail = $4, updated_at = $5
		WHERE id = $1 AND origin = 'source' AND voided_at IS NULL`,
		e.ID, e.OnDate, e.ValueMilli, []byte(e.Detail), at)
}

// listSupersedeCandidates reads the live entries logged in Goals on a track
// and day that no fed entry has taken the place of, oldest written first.
func listSupersedeCandidates(ctx context.Context, q store.Querier, trackID int64, day dates.Date) ([]entryRow, error) {
	return store.QueryAll(ctx, q, fmt.Sprintf("list goal track %d hand entries", trackID), scanEntry, `
		SELECT `+entryColumns+` FROM goal_entries
		WHERE track_id = $1 AND on_date = $2 AND origin <> 'source' AND voided_at IS NULL AND step_id IS NULL
		ORDER BY created_at, id`, trackID, day)
}

// supersedeEntry voids a hand entry in favor of a fed one. Nobody voided it.
func supersedeEntry(ctx context.Context, q store.Querier, id, fedID int64, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("supersede goal entry %d", id), `
		UPDATE goal_entries SET voided_at = $3, voided_by_id = NULL, superseded_by_id = $2, updated_at = $3
		WHERE id = $1 AND voided_at IS NULL AND origin <> 'source'`, id, fedID, at)
}

// restoreSuperseded brings back the hand entry a fed entry took the place
// of, if there is one.
func restoreSuperseded(ctx context.Context, q store.Querier, fedID int64, at time.Time) (int, error) {
	return store.ExecCount(ctx, q, fmt.Sprintf("restore goal entry superseded by %d", fedID), `
		UPDATE goal_entries SET voided_at = NULL, voided_by_id = NULL, superseded_by_id = NULL, updated_at = $2
		WHERE superseded_by_id = $1`, fedID, at)
}

// goalsWithSourceOf is the goals whose live source is of a module.
func goalsWithSourceOf(ctx context.Context, q store.Querier, module string) ([]int64, error) {
	return store.QueryAll(ctx, q, "list goals with a source of a module", store.Value[int64], `
		SELECT goal_id FROM goal_sources WHERE module = $1 AND ended_on IS NULL ORDER BY goal_id`, module)
}

// skipRow is one goal_skips row: a window of a goal that is not time for it.
type skipRow struct {
	ID          int64
	GoalID      int64
	PersonID    *int64 // nil: everyone on the goal
	FromOn      dates.Date
	ToOn        dates.Date
	Kind        string // skip or paused
	Reason      string
	CreatedByID *int64
	CreatedAt   time.Time
}

const skipColumns = `id, goal_id, person_id, from_on, to_on, kind, reason, created_by_id, created_at`

func scanSkip(row store.Row) (skipRow, error) {
	var r skipRow
	err := row.Scan(&r.ID, &r.GoalID, &r.PersonID, &r.FromOn, &r.ToOn, &r.Kind, &r.Reason, &r.CreatedByID, &r.CreatedAt)
	return r, err
}

// insertSkip writes a parent's skip of one window. The same goal, person and
// window twice is store.ErrConflict.
func insertSkip(ctx context.Context, q store.Querier, r skipRow, at time.Time) (skipRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("insert goal %d skip", r.GoalID), scanSkip, `
		INSERT INTO goal_skips (goal_id, person_id, from_on, to_on, kind, reason, created_by_id, created_at)
		VALUES ($1, $2, $3, $4, 'skip', $5, $6, $7)
		RETURNING `+skipColumns,
		r.GoalID, r.PersonID, r.FromOn, r.ToOn, r.Reason, r.CreatedByID, at)
}

// insertPausedGap writes the days a goal's source was not read as a paused
// gap, everyone's and nobody's doing. The same window again writes nothing.
func insertPausedGap(ctx context.Context, q store.Querier, goalID int64, from, to dates.Date, at time.Time) error {
	return store.Exec(ctx, q, fmt.Sprintf("insert goal %d paused gap", goalID), `
		INSERT INTO goal_skips (goal_id, from_on, to_on, kind, created_at)
		VALUES ($1, $2, $3, 'paused', $4)
		ON CONFLICT DO NOTHING`, goalID, from, to, at)
}

// getSkip reads one skip.
func getSkip(ctx context.Context, q store.Querier, id int64) (skipRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get goal skip %d", id), scanSkip, `
		SELECT `+skipColumns+` FROM goal_skips WHERE id = $1`, id)
}

// deleteSkip removes a skip.
func deleteSkip(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("delete goal skip %d", id), `
		DELETE FROM goal_skips WHERE id = $1`, id)
}

// listSkips reads the skips of the goals named, by goal and first day.
func listSkips(ctx context.Context, q store.Querier, goalIDs []int64) ([]skipRow, error) {
	return store.QueryAll(ctx, q, "list goal skips", scanSkip, `
		SELECT `+skipColumns+` FROM goal_skips
		WHERE goal_id = ANY($1::bigint[])
		ORDER BY goal_id, from_on, id`, goalIDs)
}

// revisionRow is one goal_revisions row: a field as it was before a dated edit.
type revisionRow struct {
	ID          int64
	GoalID      int64
	TrackID     *int64 // the number a target or floor belongs to; nil for the goal itself
	EffectiveOn dates.Date
	Field       string // target_milli, floor_milli or rhythm
	OldText     *string
	OldMilli    *quantity.Quantity
	OldIsEmpty  bool
	CreatedByID *int64
	CreatedAt   time.Time
}

const revisionColumns = `id, goal_id, track_id, effective_on, field, old_text, old_milli, old_is_empty, created_by_id, created_at`

func scanRevision(row store.Row) (revisionRow, error) {
	var r revisionRow
	err := row.Scan(&r.ID, &r.GoalID, &r.TrackID, &r.EffectiveOn, &r.Field, &r.OldText, &r.OldMilli, &r.OldIsEmpty,
		&r.CreatedByID, &r.CreatedAt)
	return r, err
}

// insertRevision writes the old value of a field that is changing from a day.
func insertRevision(ctx context.Context, q store.Querier, r revisionRow, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("insert goal %d revision", r.GoalID), `
		INSERT INTO goal_revisions (goal_id, track_id, effective_on, field, old_text, old_milli, old_is_empty,
			created_by_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		r.GoalID, r.TrackID, r.EffectiveOn, r.Field, r.OldText, r.OldMilli, r.OldIsEmpty, r.CreatedByID, at)
}

// listRevisions reads the revisions of the goals named, oldest first.
func listRevisions(ctx context.Context, q store.Querier, goalIDs []int64) ([]revisionRow, error) {
	return store.QueryAll(ctx, q, "list goal revisions", scanRevision, `
		SELECT `+revisionColumns+` FROM goal_revisions
		WHERE goal_id = ANY($1::bigint[])
		ORDER BY goal_id, effective_on, id`, goalIDs)
}

// listGoalsUnderPlus reads the goals set to show under +, open and started,
// not paused: one query, no scoring.
func listGoalsUnderPlus(ctx context.Context, q store.Querier, today dates.Date) ([]goalRow, error) {
	return store.QueryAll(ctx, q, "list goals under plus", scanGoal, `
		SELECT `+goalColumns+` FROM goals
		WHERE is_under_plus AND start_on <= $1 AND closed_on IS NULL AND archived_at IS NULL AND paused_on IS NULL
		ORDER BY id`, today)
}

// seriesChain is one series and the containers it stands in, its own first
// and then each one up.
type seriesChain struct {
	SeriesID   int64
	Containers []int64
}

func scanSeriesChain(row store.Row) (seriesChain, error) {
	var c seriesChain
	err := row.Scan(&c.SeriesID, &c.Containers)
	return c, err
}

// listSeriesChains is, for each of ids that is a series, the containers it
// stands in, nearest first. An id that is no series is not in the answer.
func listSeriesChains(ctx context.Context, q store.Querier, ids []int64) (map[int64][]int64, error) {
	rows, err := store.QueryAll(ctx, q, "list series chains", scanSeriesChain, `
		WITH RECURSIVE up (series_id, container_id, depth) AS (
			SELECT s.id, s.container_id, 0 FROM goal_series s WHERE s.id = ANY($1)
			UNION ALL
			SELECT u.series_id, c.parent_container_id, u.depth + 1
			FROM up u JOIN goal_containers c ON c.id = u.container_id
			WHERE c.parent_container_id IS NOT NULL
		)
		SELECT series_id, array_agg(container_id ORDER BY depth) FROM up GROUP BY series_id`, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int64][]int64, len(rows))
	for _, r := range rows {
		out[r.SeriesID] = r.Containers
	}
	return out, nil
}
