package goals

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Every query on Goals' own tables (00029_goals.sql): goal_containers, goals,
// goal_people, goal_tracks, goal_steps and goal_entries. Each runs through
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
	StartOn           dates.Date // information only
	EndOn             dates.Date
	SortOrder         int
	PutAwayOn         dates.Date // its own stamp; one above it may be stamped instead
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

const containerColumns = `id, parent_container_id, depth, name, note, start_on, end_on, sort_order, put_away_on,
	created_at, updated_at`

func scanContainer(row store.Row) (containerRow, error) {
	var c containerRow
	err := row.Scan(&c.ID, &c.ParentContainerID, &c.Depth, &c.Name, &c.Note, &c.StartOn, &c.EndOn, &c.SortOrder,
		&c.PutAwayOn, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// insertContainer writes a container as it is given. The depth rule, which
// compares two rows, is createContainer's (rules.go).
func insertContainer(ctx context.Context, q store.Querier, c containerRow, at time.Time) (containerRow, error) {
	return store.QueryOne(ctx, q, "insert goal container", scanContainer, `
		INSERT INTO goal_containers (parent_container_id, depth, name, note, start_on, end_on, sort_order, put_away_on,
			created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)
		RETURNING `+containerColumns,
		c.ParentContainerID, c.Depth, c.Name, c.Note, c.StartOn, c.EndOn, c.SortOrder, c.PutAwayOn, at)
}

// getContainer reads one container. store.ErrNotFound when there is none.
func getContainer(ctx context.Context, q store.Querier, id int64) (containerRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get goal container %d", id), scanContainer,
		`SELECT `+containerColumns+` FROM goal_containers WHERE id = $1`, id)
}

// listContainers reads every container, put away or not, a level at a time:
// by depth, then parent, then the order a parent gave them. The tree
// (tree.go) is built from this one read.
func listContainers(ctx context.Context, q store.Querier) ([]containerRow, error) {
	return store.QueryAll(ctx, q, "list goal containers", scanContainer, `
		SELECT `+containerColumns+` FROM goal_containers
		ORDER BY depth, parent_container_id NULLS FIRST, sort_order, id`)
}

// deleteContainer removes a container. store.ErrReferenced while it holds a
// container or a goal; store.ErrNotFound when there is no such container.
func deleteContainer(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("delete goal container %d", id),
		`DELETE FROM goal_containers WHERE id = $1`, id)
}

// goalRow is one goals row: the definition the kernel scores, the goal's
// place, and its life.
type goalRow struct {
	ID          int64
	ContainerID int64
	Title       string
	ShortTitle  string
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
	CreatedByID     *int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

const goalColumns = `id, container_id, title, short_title, why,
	type_key, shape, direction, aggregate, counting, steps_ordered, unit_kind, unit_label, decimals, step_milli,
	frame, start_on, due_on, period, weekdays, rhythm, audience, tracking, is_catch_up,
	closed_on, outcome, continues_goal_id, continues_kind, streak_from_on, archived_at, created_by_id,
	created_at, updated_at`

func scanGoal(row store.Row) (goalRow, error) {
	var (
		g                                                                  goalRow
		direction, aggregate, counting, period, rhythm, outcome, continues *string
		weekdays                                                           *int
	)
	err := row.Scan(&g.ID, &g.ContainerID, &g.Title, &g.ShortTitle, &g.Why,
		&g.TypeKey, &g.Shape, &direction, &aggregate, &counting, &g.StepsOrdered, &g.UnitKind, &g.UnitLabel,
		&g.Decimals, &g.StepMilli,
		&g.Frame, &g.StartOn, &g.DueOn, &period, &weekdays, &rhythm, &g.Audience, &g.Tracking, &g.IsCatchUp,
		&g.ClosedOn, &outcome, &g.ContinuesGoalID, &continues, &g.StreakFromOn, &g.ArchivedAt, &g.CreatedByID,
		&g.CreatedAt, &g.UpdatedAt)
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
	return store.QueryOne(ctx, q, "insert goal", scanGoal, `
		INSERT INTO goals (container_id, title, short_title, why,
			type_key, shape, direction, aggregate, counting, steps_ordered, unit_kind, unit_label, decimals, step_milli,
			frame, start_on, due_on, period, weekdays, rhythm, audience, tracking, is_catch_up,
			closed_on, outcome, continues_goal_id, continues_kind, streak_from_on, archived_at, created_by_id,
			created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
			$21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $31)
		RETURNING `+goalColumns,
		g.ContainerID, g.Title, g.ShortTitle, g.Why,
		g.TypeKey, g.Shape, orNull(g.Direction), orNull(g.Aggregate), orNull(g.Counting), g.StepsOrdered,
		g.UnitKind, g.UnitLabel, g.Decimals, g.StepMilli,
		g.Frame, g.StartOn, g.DueOn, orNull(g.Period), maskOrNull(g.Weekdays), orNull(g.Rhythm),
		g.Audience, g.Tracking, g.IsCatchUp,
		g.ClosedOn, orNull(g.Outcome), g.ContinuesGoalID, orNull(g.ContinuesKind), g.StreakFromOn, g.ArchivedAt,
		g.CreatedByID, at)
}

// getGoal reads one goal, closed or archived included. store.ErrNotFound
// when there is none.
func getGoal(ctx context.Context, q store.Querier, id int64) (goalRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get goal %d", id), scanGoal,
		`SELECT `+goalColumns+` FROM goals WHERE id = $1`, id)
}

// lockGoal reads one goal and holds its row until the transaction ends, so
// two writes to the same goal take turns. store.ErrNotFound when there is none.
func lockGoal(ctx context.Context, q store.Querier, id int64) (goalRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("lock goal %d", id), scanGoal,
		`SELECT `+goalColumns+` FROM goals WHERE id = $1 FOR UPDATE`, id)
}

// lockTimeAway takes the one lock every write of time away takes, so two
// overlapping runs cannot both pass the check for an overlap. There is no row
// to lock for a run that does not exist yet.
func lockTimeAway(ctx context.Context, q store.Querier) error {
	return store.Exec(ctx, q, "lock time away", `SELECT pg_advisory_xact_lock(hashtext('goals.time-away'))`)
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
	Title           string
	ArchivedAt      *time.Time
}

const goalLinkColumns = `id, continues_goal_id, continues_kind, container_id, title, archived_at`

func scanGoalLink(row store.Row) (goalLink, error) {
	var (
		l    goalLink
		kind *string
	)
	err := row.Scan(&l.ID, &l.ContinuesGoalID, &kind, &l.ContainerID, &l.Title, &l.ArchivedAt)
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

// lockTrack holds a track's row until the transaction ends, so two writes to
// the same track take turns.
func lockTrack(ctx context.Context, q store.Querier, id int64) (trackRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("lock goal track %d", id), scanTrack,
		`SELECT `+trackColumns+` FROM goal_tracks WHERE id = $1 FOR UPDATE`, id)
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
	Origin       string // "hand", "todo", "reset" or "source"
	Note         string
	Detail       json.RawMessage // a JSON object: reps, minutes
	VoidedAt     *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time

	// SourceID and SourceRef are set on a fed entry (origin "source") and on
	// no other: the source it was read for and the module's own name for
	// the fact. SupersededByID is set on a hand entry a fed entry took the
	// place of; that entry is voided.
	SourceID       *int64
	SourceRef      string
	SupersededByID *int64
}

const entryColumns = `id, goal_id, track_id, step_id, on_date, value_milli, person_id, recorded_by_id, origin, note,
	detail, voided_at, created_at, updated_at, source_id, source_ref, superseded_by_id`

func scanEntry(row store.Row) (entryRow, error) {
	var e entryRow
	err := row.Scan(&e.ID, &e.GoalID, &e.TrackID, &e.StepID, &e.OnDate, &e.ValueMilli, &e.PersonID,
		&e.RecordedByID, &e.Origin, &e.Note, &e.Detail, &e.VoidedAt, &e.CreatedAt, &e.UpdatedAt,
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

// goal_revisions (00030_goal_changes.sql): what a goal said before a day and
// what it says from it. Written once, never changed.

// revisionRow is one goal_revisions row. Only the pair of columns for its
// field is set: a change of a number holds the two amounts, a change of the
// weekdays the two masks, and so on. A pair's "not set" is the zero value (no
// end date, any day, not repeating); an amount is a pointer because a floor
// that was never set is not a floor of nothing.
type revisionRow struct {
	ID             int64
	GoalID         int64
	TrackID        *int64 // the track whose number changed; nil for the goal's own fields
	Field          string
	OldMilli       *quantity.Quantity
	NewMilli       *quantity.Quantity
	OldMask        int
	NewMask        int
	OldDate        dates.Date
	NewDate        dates.Date
	OldText        string
	NewText        string
	OldContainerID *int64
	NewContainerID *int64
	EffectiveOn    dates.Date
	Reason         string
	ChangedByID    *int64
	CreatedAt      time.Time
}

const revisionColumns = `id, goal_id, track_id, field, old_milli, new_milli, old_mask, new_mask, old_date, new_date,
	old_text, new_text, old_container_id, new_container_id, effective_on, reason, changed_by_id, created_at`

func scanRevision(row store.Row) (revisionRow, error) {
	var (
		r                revisionRow
		oldMask, newMask *int
		oldText, newText *string
	)
	err := row.Scan(&r.ID, &r.GoalID, &r.TrackID, &r.Field, &r.OldMilli, &r.NewMilli, &oldMask, &newMask, &r.OldDate,
		&r.NewDate, &oldText, &newText, &r.OldContainerID, &r.NewContainerID, &r.EffectiveOn, &r.Reason, &r.ChangedByID,
		&r.CreatedAt)
	r.OldText, r.NewText = text(oldText), text(newText)
	if oldMask != nil {
		r.OldMask = *oldMask
	}
	if newMask != nil {
		r.NewMask = *newMask
	}
	return r, err
}

// createRevision writes a change as it is given. The schema refuses a row
// whose columns do not fit its field.
func createRevision(ctx context.Context, q store.Querier, r revisionRow, at time.Time) (revisionRow, error) {
	return store.QueryOne(ctx, q, "create goal revision", scanRevision, `
		INSERT INTO goal_revisions (goal_id, track_id, field, old_milli, new_milli, old_mask, new_mask, old_date,
			new_date, old_text, new_text, old_container_id, new_container_id, effective_on, reason, changed_by_id,
			created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING `+revisionColumns,
		r.GoalID, r.TrackID, r.Field, r.OldMilli, r.NewMilli, maskOrNull(r.OldMask), maskOrNull(r.NewMask),
		r.OldDate, r.NewDate, orNull(r.OldText), orNull(r.NewText), r.OldContainerID, r.NewContainerID,
		r.EffectiveOn, r.Reason, r.ChangedByID, at)
}

// listRevisions reads the changes of every goal named, goal by goal in the
// order they take effect.
func listRevisions(ctx context.Context, q store.Querier, goalIDs []int64) ([]revisionRow, error) {
	return store.QueryAll(ctx, q, "list goal revisions", scanRevision, `
		SELECT `+revisionColumns+` FROM goal_revisions
		WHERE goal_id = ANY($1::bigint[])
		ORDER BY goal_id, effective_on, id`, goalIDs)
}

// goal_skips (00030_goal_changes.sql): the days that are not time. One table
// holds a parent's skip of one window of one goal (kind "skip"), a pause
// Goals made for a gap a module cannot answer for (kind "paused") and time
// away for a person or the household (kind "away", no goal).

// skipRow is one goal_skips row.
type skipRow struct {
	ID          int64
	GoalID      *int64 // nil: time away, which is for every goal
	PersonID    *int64 // nil: everyone on the goal; for time away, the household
	FromOn      dates.Date
	ToOn        dates.Date
	Kind        string // "skip", "away" or "paused"
	Reason      string
	CreatedByID *int64
	CreatedAt   time.Time
}

const skipColumns = `id, goal_id, person_id, from_on, to_on, kind, reason, created_by_id, created_at`

func scanSkip(row store.Row) (skipRow, error) {
	var s skipRow
	err := row.Scan(&s.ID, &s.GoalID, &s.PersonID, &s.FromOn, &s.ToOn, &s.Kind, &s.Reason, &s.CreatedByID, &s.CreatedAt)
	return s, err
}

func insertSkip(ctx context.Context, q store.Querier, what string, s skipRow, at time.Time) (skipRow, error) {
	return store.QueryOne(ctx, q, what, scanSkip, `
		INSERT INTO goal_skips (goal_id, person_id, from_on, to_on, kind, reason, created_by_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+skipColumns,
		s.GoalID, s.PersonID, s.FromOn, s.ToOn, s.Kind, s.Reason, s.CreatedByID, at)
}

// createSkip writes a skip of one window of one goal. An empty kind is
// "skip"; a "paused" row is phase 7's. The schema refuses a row with no goal.
func createSkip(ctx context.Context, q store.Querier, s skipRow, at time.Time) (skipRow, error) {
	if s.Kind == "" {
		s.Kind = "skip"
	}
	return insertSkip(ctx, q, "create goal skip", s, at)
}

// getSkip reads one skip or pause of a goal. store.ErrNotFound when there is
// none, and for a row of time away.
func getSkip(ctx context.Context, q store.Querier, id int64) (skipRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get goal skip %d", id), scanSkip,
		`SELECT `+skipColumns+` FROM goal_skips WHERE id = $1 AND kind <> 'away'`, id)
}

// listSkips reads the skips and pauses of every goal named, goal by goal.
// Time away is listAway's.
func listSkips(ctx context.Context, q store.Querier, goalIDs []int64) ([]skipRow, error) {
	return store.QueryAll(ctx, q, "list goal skips", scanSkip, `
		SELECT `+skipColumns+` FROM goal_skips
		WHERE goal_id = ANY($1::bigint[]) AND kind <> 'away'
		ORDER BY goal_id, from_on, id`, goalIDs)
}

// deleteSkip removes a skip or pause. store.ErrNotFound when there is none,
// and for a row of time away.
func deleteSkip(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("delete goal skip %d", id),
		`DELETE FROM goal_skips WHERE id = $1 AND kind <> 'away'`, id)
}

// findSameSkip reads the skip of this goal and person that covers exactly
// these days, so a second tap on "skip this week" finds the first.
// store.ErrNotFound when there is none. A nil person is a skip for everyone
// on the goal.
func findSameSkip(ctx context.Context, q store.Querier, goalID int64, personID *int64, fromOn, toOn dates.Date) (skipRow, error) {
	return store.QueryOne(ctx, q, "find the same goal skip", scanSkip, `
		SELECT `+skipColumns+` FROM goal_skips
		WHERE goal_id = $1 AND kind = 'skip' AND person_id IS NOT DISTINCT FROM $2 AND from_on = $3 AND to_on = $4
		ORDER BY id LIMIT 1`, goalID, personID, fromOn, toOn)
}

// createAway writes time away for a person, or for the household when no
// person is named. Its goal is always empty and its kind "away".
func createAway(ctx context.Context, q store.Querier, a skipRow, at time.Time) (skipRow, error) {
	a.GoalID, a.Kind = nil, "away"
	return insertSkip(ctx, q, "create time away", a, at)
}

// getAway reads one run of time away. store.ErrNotFound when there is none,
// and for a skip.
func getAway(ctx context.Context, q store.Querier, id int64) (skipRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get time away %d", id), scanSkip,
		`SELECT `+skipColumns+` FROM goal_skips WHERE id = $1 AND kind = 'away'`, id)
}

// listAway reads every run of time away, the household's and each person's,
// oldest first.
func listAway(ctx context.Context, q store.Querier) ([]skipRow, error) {
	return store.QueryAll(ctx, q, "list time away", scanSkip, `
		SELECT `+skipColumns+` FROM goal_skips WHERE kind = 'away'
		ORDER BY from_on, id`)
}

// deleteAway removes a run of time away. store.ErrNotFound when there is
// none, and for a skip.
func deleteAway(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("delete time away %d", id),
		`DELETE FROM goal_skips WHERE id = $1 AND kind = 'away'`, id)
}

// findOverlappingAway reads a run of time away for this person (nil: the
// household) that shares a day with from to to, both included, the earliest
// first. store.ErrNotFound when there is none.
func findOverlappingAway(ctx context.Context, q store.Querier, personID *int64, fromOn, toOn dates.Date) (skipRow, error) {
	return store.QueryOne(ctx, q, "find overlapping time away", scanSkip, `
		SELECT `+skipColumns+` FROM goal_skips
		WHERE kind = 'away' AND person_id IS NOT DISTINCT FROM $1 AND from_on <= $3 AND to_on >= $2
		ORDER BY from_on, id LIMIT 1`, personID, fromOn, toOn)
}

// goal_entry_edits (00030_goal_changes.sql): the record of every change to a
// hand entry. Written once, never changed.

// entryEditRow is one goal_entry_edits row. An edit holds the entry's day,
// value, note and detail before and after; a removal, a restore and a
// supersede hold who and when only, and every old and new field is empty.
type entryEditRow struct {
	ID            int64
	EntryID       int64
	Action        string // "edit", "remove", "restore" or "supersede"
	OldOnDate     dates.Date
	NewOnDate     dates.Date
	OldValueMilli *quantity.Quantity
	NewValueMilli *quantity.Quantity
	OldNote       *string
	NewNote       *string
	OldDetail     json.RawMessage // nil: not an edit
	NewDetail     json.RawMessage
	ChangedByID   *int64 // nil for a supersede, and for a restore a job made
	CreatedAt     time.Time
}

const entryEditColumns = `id, entry_id, action, old_on_date, new_on_date, old_value_milli, new_value_milli, old_note,
	new_note, old_detail, new_detail, changed_by_id, created_at`

func scanEntryEdit(row store.Row) (entryEditRow, error) {
	var e entryEditRow
	err := row.Scan(&e.ID, &e.EntryID, &e.Action, &e.OldOnDate, &e.NewOnDate, &e.OldValueMilli, &e.NewValueMilli,
		&e.OldNote, &e.NewNote, &e.OldDetail, &e.NewDetail, &e.ChangedByID, &e.CreatedAt)
	return e, err
}

// createEntryEdit writes one row of an entry's record. The schema refuses an
// "edit" without all eight old and new fields and any other action with one.
func createEntryEdit(ctx context.Context, q store.Querier, e entryEditRow, at time.Time) (entryEditRow, error) {
	return store.QueryOne(ctx, q, "create goal entry edit", scanEntryEdit, `
		INSERT INTO goal_entry_edits (entry_id, action, old_on_date, new_on_date, old_value_milli, new_value_milli,
			old_note, new_note, old_detail, new_detail, changed_by_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING `+entryEditColumns,
		e.EntryID, e.Action, e.OldOnDate, e.NewOnDate, e.OldValueMilli, e.NewValueMilli, e.OldNote, e.NewNote,
		jsonOrNull(e.OldDetail), jsonOrNull(e.NewDetail), e.ChangedByID, at)
}

// listEntryEdits reads one entry's record, oldest first.
func listEntryEdits(ctx context.Context, q store.Querier, entryID int64) ([]entryEditRow, error) {
	return store.QueryAll(ctx, q, "list goal entry edits", scanEntryEdit, `
		SELECT `+entryEditColumns+` FROM goal_entry_edits
		WHERE entry_id = $1
		ORDER BY id`, entryID)
}

// listEditedEntryIDs reads which of the entries named have a record, so a
// list of entries is marked "edited" in one read.
func listEditedEntryIDs(ctx context.Context, q store.Querier, entryIDs []int64) ([]int64, error) {
	return store.QueryAll(ctx, q, "list edited goal entries", store.Value[int64], `
		SELECT DISTINCT entry_id FROM goal_entry_edits
		WHERE entry_id = ANY($1::bigint[])
		ORDER BY entry_id`, entryIDs)
}

// jsonOrNull binds an empty JSON value as NULL.
func jsonOrNull(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	return []byte(raw)
}

// goal_entries (00029_goals.sql), the writes phase 5 adds to insertEntry.

// getEntry reads one entry, voided or not. store.ErrNotFound when there is none.
func getEntry(ctx context.Context, q store.Querier, id int64) (entryRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get goal entry %d", id), scanEntry,
		`SELECT `+entryColumns+` FROM goal_entries WHERE id = $1`, id)
}

// findLiveTick reads the live entry on a track and day, for a goal that
// counts days and so holds one a day. store.ErrNotFound when there is none.
func findLiveTick(ctx context.Context, q store.Querier, trackID int64, on dates.Date) (entryRow, error) {
	return store.QueryOne(ctx, q, "find the live tick", scanEntry, `
		SELECT `+entryColumns+` FROM goal_entries
		WHERE track_id = $1 AND on_date = $2 AND voided_at IS NULL
		ORDER BY id LIMIT 1`, trackID, on)
}

// findLiveStepTick reads the live entry that ticks a step on a track.
// store.ErrNotFound when there is none.
func findLiveStepTick(ctx context.Context, q store.Querier, trackID, stepID int64) (entryRow, error) {
	return store.QueryOne(ctx, q, "find the live step tick", scanEntry, `
		SELECT `+entryColumns+` FROM goal_entries
		WHERE track_id = $1 AND step_id = $2 AND voided_at IS NULL
		ORDER BY id LIMIT 1`, trackID, stepID)
}

// updateEntry changes an entry's day, value, note and detail, and nothing
// else: whose it is and which step it ticks do not change.
func updateEntry(ctx context.Context, q store.Querier, e entryRow, at time.Time) (entryRow, error) {
	detail := []byte(e.Detail)
	if len(detail) == 0 {
		detail = []byte(`{}`)
	}
	return store.QueryOne(ctx, q, fmt.Sprintf("update goal entry %d", e.ID), scanEntry, `
		UPDATE goal_entries SET on_date = $2, value_milli = $3, note = $4, detail = $5, updated_at = $6
		WHERE id = $1
		RETURNING `+entryColumns,
		e.ID, e.OnDate, e.ValueMilli, e.Note, detail, at)
}

// voidEntry removes an entry from the score; the row stays. store.ErrNotFound
// when there is none or it is voided already.
func voidEntry(ctx context.Context, q store.Querier, id int64, at time.Time) (entryRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("void goal entry %d", id), scanEntry, `
		UPDATE goal_entries SET voided_at = $2, updated_at = $2
		WHERE id = $1 AND voided_at IS NULL
		RETURNING `+entryColumns, id, at)
}

// countEntries counts every entry a goal has, live and voided, to tell a goal
// that was used from one that was not.
func countEntries(ctx context.Context, q store.Querier, goalID int64) (int, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("count entries of goal %d", goalID), store.Value[int],
		`SELECT count(*)::int FROM goal_entries WHERE goal_id = $1`, goalID)
}

// moveEntriesToTrack moves every entry of one track, voided ones included,
// onto another track of the same goal. When the track they go to is a
// person's, the entries become that person's; on a shared track each keeps
// its person. It returns how many moved.
func moveEntriesToTrack(ctx context.Context, q store.Querier, fromTrackID int64, to trackRow, at time.Time) (int, error) {
	return store.ExecCount(ctx, q, fmt.Sprintf("move entries of track %d", fromTrackID), `
		UPDATE goal_entries SET track_id = $2, person_id = COALESCE($3::bigint, person_id), updated_at = $4
		WHERE track_id = $1 AND goal_id = $5`, fromTrackID, to.ID, to.PersonID, at, to.GoalID)
}

// countUnownedEntries counts the live entries of a shared track that are no
// current owner's: done by nobody, or by someone not among ownerIDs.
func countUnownedEntries(ctx context.Context, q store.Querier, trackID int64, ownerIDs []int64) (int, error) {
	if ownerIDs == nil {
		ownerIDs = []int64{} // a nil slice binds as NULL, and NOT (x = ANY(NULL)) is not true
	}
	return store.QueryOne(ctx, q, fmt.Sprintf("count unowned entries of track %d", trackID), store.Value[int], `
		SELECT count(*)::int FROM goal_entries
		WHERE track_id = $1 AND voided_at IS NULL AND (person_id IS NULL OR NOT (person_id = ANY($2::bigint[])))`,
		trackID, ownerIDs)
}

// goal_containers, the writes phase 5 adds to insertContainer.

// updateContainer changes a container's name, note, dates and order. Where it
// sits is setContainerDepths'.
func updateContainer(ctx context.Context, q store.Querier, c containerRow, at time.Time) (containerRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("update goal container %d", c.ID), scanContainer, `
		UPDATE goal_containers SET name = $2, note = $3, start_on = $4, end_on = $5, sort_order = $6, updated_at = $7
		WHERE id = $1
		RETURNING `+containerColumns,
		c.ID, c.Name, c.Note, c.StartOn, c.EndOn, c.SortOrder, at)
}

// nextContainerSortOrder is the place after every container under a parent
// (nil: among the top containers).
func nextContainerSortOrder(ctx context.Context, q store.Querier, parentID *int64) (int, error) {
	return store.QueryOne(ctx, q, "next container order", store.Value[int], `
		SELECT COALESCE(max(sort_order), 0) + 1 FROM goal_containers
		WHERE parent_container_id IS NOT DISTINCT FROM $1`, parentID)
}

// listContainersUnder reads everything below a container at any depth, not
// the container itself, a level at a time.
func listContainersUnder(ctx context.Context, q store.Querier, id int64) ([]containerRow, error) {
	return store.QueryAll(ctx, q, fmt.Sprintf("list containers under %d", id), scanContainer, `
		WITH RECURSIVE below AS (
			SELECT id FROM goal_containers WHERE parent_container_id = $1
			UNION ALL
			SELECT c.id FROM goal_containers c JOIN below ON c.parent_container_id = below.id
		)
		SELECT `+containerColumns+` FROM goal_containers
		WHERE id IN (SELECT id FROM below)
		ORDER BY depth, parent_container_id, sort_order, id`, id)
}

// setContainerDepths moves a container under a parent (nil: to the top) and
// changes the depth of it and everything below it by delta, in one statement,
// so each row is judged against its parent as the statement ends (the schema
// holds a container one deeper than its parent). It returns how many rows
// were renumbered. A depth past four is the schema's refusal; the caller
// checks first.
func setContainerDepths(ctx context.Context, q store.Querier, id int64, parentID *int64, delta int, at time.Time) (int, error) {
	return store.ExecCount(ctx, q, fmt.Sprintf("move goal container %d", id), `
		WITH RECURSIVE moving AS (
			SELECT id FROM goal_containers WHERE id = $1
			UNION ALL
			SELECT c.id FROM goal_containers c JOIN moving ON c.parent_container_id = moving.id
		)
		UPDATE goal_containers SET depth = depth + $3::int, updated_at = $4,
			parent_container_id = CASE WHEN id = $1 THEN $2::bigint ELSE parent_container_id END
		WHERE id IN (SELECT id FROM moving)`, id, parentID, delta, at)
}

// setContainerPutAway puts a container away from a day.
func setContainerPutAway(ctx context.Context, q store.Querier, id int64, on dates.Date, at time.Time) (containerRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("put away goal container %d", id), scanContainer, `
		UPDATE goal_containers SET put_away_on = $2, updated_at = $3
		WHERE id = $1
		RETURNING `+containerColumns, id, on, at)
}

// clearContainerPutAway brings a container back.
func clearContainerPutAway(ctx context.Context, q store.Querier, id int64, at time.Time) (containerRow, error) {
	return setContainerPutAway(ctx, q, id, dates.Date{}, at)
}

// countOpenGoalsUnder counts the goals in a container, or in any container
// below it, that are not closed and not archived.
func countOpenGoalsUnder(ctx context.Context, q store.Querier, id int64) (int, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("count open goals under %d", id), store.Value[int], `
		WITH RECURSIVE inside AS (
			SELECT id FROM goal_containers WHERE id = $1
			UNION ALL
			SELECT c.id FROM goal_containers c JOIN inside ON c.parent_container_id = inside.id
		)
		SELECT count(*)::int FROM goals
		WHERE container_id IN (SELECT id FROM inside) AND closed_on IS NULL AND archived_at IS NULL`, id)
}

// goals, goal_people, goal_tracks and goal_steps: the writes phase 5 adds to
// the inserts.

// updateGoal changes what a goal's form may change: its words, its unit
// label and decimals, its dates, period, weekdays and rhythm, catch-up, its
// type key and tracking, who it is for and where it sits. Shape, direction,
// aggregate, counting and unit kind never change; closing, archiving, the
// streak and the series have their own writes.
func updateGoal(ctx context.Context, q store.Querier, g goalRow, at time.Time) (goalRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("update goal %d", g.ID), scanGoal, `
		UPDATE goals SET container_id = $2, title = $3, short_title = $4, why = $5, type_key = $6, steps_ordered = $7,
			unit_label = $8, decimals = $9, step_milli = $10, frame = $11, start_on = $12, due_on = $13, period = $14,
			weekdays = $15, rhythm = $16, audience = $17, tracking = $18, is_catch_up = $19, updated_at = $20
		WHERE id = $1
		RETURNING `+goalColumns,
		g.ID, g.ContainerID, g.Title, g.ShortTitle, g.Why, g.TypeKey, g.StepsOrdered, g.UnitLabel, g.Decimals,
		g.StepMilli, g.Frame, g.StartOn, g.DueOn, orNull(g.Period), maskOrNull(g.Weekdays), orNull(g.Rhythm),
		g.Audience, g.Tracking, g.IsCatchUp, at)
}

// setGoalPersonLeft marks a person as off a goal from a day; a zero day puts
// them back on it. The row stays either way. store.ErrNotFound when they are
// not on the goal.
func setGoalPersonLeft(ctx context.Context, q store.Querier, goalID, personID int64, left dates.Date, at time.Time) (goalPersonRow, error) {
	return store.QueryOne(ctx, q, "set goal person left", scanGoalPerson, `
		UPDATE goal_people SET left_on = $3, updated_at = $4
		WHERE goal_id = $1 AND person_id = $2
		RETURNING `+goalPersonColumns, goalID, personID, left, at)
}

// updateTrack changes a track's start, target, floor and place in the list.
// Whose it is does not change.
func updateTrack(ctx context.Context, q store.Querier, tr trackRow, at time.Time) (trackRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("update goal track %d", tr.ID), scanTrack, `
		UPDATE goal_tracks SET start_milli = $2, target_milli = $3, floor_milli = $4, sort_order = $5, updated_at = $6
		WHERE id = $1
		RETURNING `+trackColumns,
		tr.ID, tr.StartMilli, tr.TargetMilli, tr.FloorMilli, tr.SortOrder, at)
}

// endTrack puts a track away from a day: its person left, or a tracking
// change replaced it. Its entries stay.
func endTrack(ctx context.Context, q store.Querier, id int64, on dates.Date, at time.Time) (trackRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("end goal track %d", id), scanTrack, `
		UPDATE goal_tracks SET ended_on = $2, updated_at = $3
		WHERE id = $1
		RETURNING `+trackColumns, id, on, at)
}

// reopenTrack takes a track back from being put away.
func reopenTrack(ctx context.Context, q store.Querier, id int64, at time.Time) (trackRow, error) {
	return endTrack(ctx, q, id, dates.Date{}, at)
}

// updateStep changes a step's words, place, week, day and gate.
func updateStep(ctx context.Context, q store.Querier, s stepRow, at time.Time) (stepRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("update goal step %d", s.ID), scanStep, `
		UPDATE goal_steps SET title = $2, sort_order = $3, week_of = $4, due_on = $5, is_gate = $6, updated_at = $7
		WHERE id = $1
		RETURNING `+stepColumns,
		s.ID, s.Title, s.SortOrder, s.WeekOf, s.DueOn, s.IsGate, at)
}

// removeStep takes a step off its list; the row stays so entries that tick it
// keep their step.
func removeStep(ctx context.Context, q store.Querier, id int64, at time.Time) (stepRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("remove goal step %d", id), scanStep, `
		UPDATE goal_steps SET removed_at = $2, updated_at = $2
		WHERE id = $1 AND removed_at IS NULL
		RETURNING `+stepColumns, id, at)
}

// setGoalOutcome closes a goal on a day with an outcome.
func setGoalOutcome(ctx context.Context, q store.Querier, id int64, on dates.Date, outcome string, at time.Time) (goalRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("close goal %d", id), scanGoal, `
		UPDATE goals SET closed_on = $2, outcome = $3, updated_at = $4
		WHERE id = $1
		RETURNING `+goalColumns, id, on, outcome, at)
}

// clearGoalOutcome opens a closed goal again.
func clearGoalOutcome(ctx context.Context, q store.Querier, id int64, at time.Time) (goalRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("reopen goal %d", id), scanGoal, `
		UPDATE goals SET closed_on = NULL, outcome = NULL, updated_at = $2
		WHERE id = $1
		RETURNING `+goalColumns, id, at)
}

// setGoalArchived archives a goal at an instant, or with nil brings it back.
func setGoalArchived(ctx context.Context, q store.Querier, id int64, archivedAt *time.Time, at time.Time) (goalRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("archive goal %d", id), scanGoal, `
		UPDATE goals SET archived_at = $2, updated_at = $3
		WHERE id = $1
		RETURNING `+goalColumns, id, archivedAt, at)
}

// setGoalStreakFrom starts a goal's streak again from a day; a zero day clears it.
func setGoalStreakFrom(ctx context.Context, q store.Querier, id int64, on dates.Date, at time.Time) (goalRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("restart streak of goal %d", id), scanGoal, `
		UPDATE goals SET streak_from_on = $2, updated_at = $3
		WHERE id = $1
		RETURNING `+goalColumns, id, on, at)
}

// deleteGoal removes a goal and what hangs from it (people, tracks, steps,
// entries, revisions, skips). store.ErrReferenced while another goal
// continues it; store.ErrNotFound when there is none.
func deleteGoal(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("delete goal %d", id), `DELETE FROM goals WHERE id = $1`, id)
}

// moveEntryToTrack puts one entry on another track of its goal. When the track
// is a person's the entry becomes that person's (person); on a shared track it
// keeps its own. It leaves the entry's edits alone: a tracking change is
// recorded by its revision, not by an edit.
func moveEntryToTrack(ctx context.Context, q store.Querier, id, trackID int64, person *int64, at time.Time) (int, error) {
	return store.ExecCount(ctx, q, fmt.Sprintf("move goal entry %d", id), `
		UPDATE goal_entries SET track_id = $2, person_id = COALESCE($3::bigint, person_id), updated_at = $4
		WHERE id = $1`, id, trackID, person, at)
}

// P6.1: the look-back

// listContainerMoves reads the container_id revisions of every goal named,
// goal by goal in the order they took effect: each says the container a goal
// left, the one it went to, and the day.
func listContainerMoves(ctx context.Context, q store.Querier, goalIDs []int64) ([]revisionRow, error) {
	return store.QueryAll(ctx, q, "list goal container moves", scanRevision, `
		SELECT `+revisionColumns+` FROM goal_revisions
		WHERE goal_id = ANY($1::bigint[]) AND field = 'container_id'
		ORDER BY goal_id, effective_on, id`, goalIDs)
}

// listOpenGoalsIn reads the goals, not closed and not archived, that sit in
// any of the containers named, oldest first.
func listOpenGoalsIn(ctx context.Context, q store.Querier, containerIDs []int64) ([]goalRow, error) {
	return store.QueryAll(ctx, q, "list open goals in containers", scanGoal, `
		SELECT `+goalColumns+` FROM goals
		WHERE container_id = ANY($1) AND closed_on IS NULL AND archived_at IS NULL
		ORDER BY id`, containerIDs)
}

// lockContainer reads a container and takes its row until the transaction
// ends, so writes to it take turns.
func lockContainer(ctx context.Context, q store.Querier, id int64) (containerRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("lock goal container %d", id), scanContainer,
		`SELECT `+containerColumns+` FROM goal_containers WHERE id = $1 FOR UPDATE`, id)
}

// goal_sources (00032_goal_sources.sql): one offer bound to one goal, and the
// entries copied from it (origin "source").

// sourceRow is one goal_sources row.
type sourceRow struct {
	ID          int64
	GoalID      int64
	OfferKey    string
	Module      string          // the first part of OfferKey, kept so a module's sources are found without parsing a key
	Picked      json.RawMessage // a JSON object: field key to a list of values; never a secret or an amount
	ReadsFrom   dates.Date      // the first day it supplies
	EndedOn     dates.Date      // zero: live
	State       string          // "ok", "partial" or "missing": what the last read said
	StateDetail string
	PausedOn    dates.Date // zero: not paused
	LastReadAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

const sourceColumns = `id, goal_id, offer_key, module, picked, reads_from, ended_on, state, state_detail, paused_on,
	last_read_at, created_at, updated_at`

func scanSource(row store.Row) (sourceRow, error) {
	var r sourceRow
	err := row.Scan(&r.ID, &r.GoalID, &r.OfferKey, &r.Module, &r.Picked, &r.ReadsFrom, &r.EndedOn, &r.State,
		&r.StateDetail, &r.PausedOn, &r.LastReadAt, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

// sourceInsert binds an offer to a goal. An empty state is "ok" and an empty
// picked is {}. The schema refuses a second live source for the goal.
func sourceInsert(ctx context.Context, q store.Querier, r sourceRow, at time.Time) (sourceRow, error) {
	picked := []byte(r.Picked)
	if len(picked) == 0 {
		picked = []byte(`{}`)
	}
	state := r.State
	if state == "" {
		state = "ok"
	}
	return store.QueryOne(ctx, q, "insert goal source", scanSource, `
		INSERT INTO goal_sources (goal_id, offer_key, module, picked, reads_from, state, state_detail, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
		RETURNING `+sourceColumns,
		r.GoalID, r.OfferKey, r.Module, picked, r.ReadsFrom, state, r.StateDetail, at)
}

// sourceLiveForGoal reads the goal's live source. store.ErrNotFound when it
// has none: a goal of a built-in type, or one whose source was ended.
func sourceLiveForGoal(ctx context.Context, q store.Querier, goalID int64) (sourceRow, error) {
	return store.QueryOne(ctx, q, "get the live goal source", scanSource, `
		SELECT `+sourceColumns+` FROM goal_sources
		WHERE goal_id = $1 AND ended_on IS NULL`, goalID)
}

// sourceLock reads a source and holds it until the transaction ends, so a
// request and the job read one source in turn.
func sourceLock(ctx context.Context, q store.Querier, id int64) (sourceRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("lock goal source %d", id), scanSource, `
		SELECT `+sourceColumns+` FROM goal_sources WHERE id = $1 FOR UPDATE`, id)
}

// sourceEnd ends a live source on a day. It is never deleted: its entries
// point at it. store.ErrNotFound when it is not live.
func sourceEnd(ctx context.Context, q store.Querier, id int64, on dates.Date, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("end goal source %d", id), `
		UPDATE goal_sources SET ended_on = $2, updated_at = $3
		WHERE id = $1 AND ended_on IS NULL`, id, on, at)
}

// sourceSetState records how the last read went.
func sourceSetState(ctx context.Context, q store.Querier, id int64, state, detail string, readAt, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("set goal source %d state", id), `
		UPDATE goal_sources SET state = $2, state_detail = $3, last_read_at = $4, updated_at = $5
		WHERE id = $1`, id, state, detail, readAt, at)
}

// sourceSetPaused sets the day reads stopped, or clears it with the zero day.
func sourceSetPaused(ctx context.Context, q store.Querier, id int64, pausedOn dates.Date, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("set goal source %d paused", id), `
		UPDATE goal_sources SET paused_on = $2, updated_at = $3
		WHERE id = $1`, id, pausedOn, at)
}

// sourceSetReadsFrom moves the first day a source supplies.
func sourceSetReadsFrom(ctx context.Context, q store.Querier, id int64, from dates.Date, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("set goal source %d reads from", id), `
		UPDATE goal_sources SET reads_from = $2, updated_at = $3
		WHERE id = $1`, id, from, at)
}

// readableSourcesWhere picks the sources a job reads: those of a goal that is
// open and not archived, live or ended no earlier than yesterday so the day
// it ended is filled in. $1 is the module ("" for every module), $2 today.
const readableSourcesWhere = `
	FROM goal_sources s JOIN goals g ON g.id = s.goal_id
	WHERE g.closed_on IS NULL AND g.archived_at IS NULL
	  AND (s.ended_on IS NULL OR s.ended_on >= $2::date - 1)
	  AND ($1 = '' OR s.module = $1)`

// sourcesReadable reads the sources of open, unarchived goals whose ended_on
// is empty or not before yesterday. An empty module means every module.
func sourcesReadable(ctx context.Context, q store.Querier, module string, today dates.Date) ([]sourceRow, error) {
	return store.QueryAll(ctx, q, "list readable goal sources", scanSource, `
		SELECT `+prefixed("s", sourceColumns)+readableSourcesWhere+`
		ORDER BY s.id`, module, today)
}

// sourcesModules reads the distinct modules among sourcesReadable's rows.
func sourcesModules(ctx context.Context, q store.Querier, today dates.Date) ([]string, error) {
	return store.QueryAll(ctx, q, "list goal source modules", store.Value[string], `
		SELECT DISTINCT s.module`+readableSourcesWhere+`
		ORDER BY s.module`, "", today)
}

// prefixed puts a table alias before every column of a column list.
func prefixed(alias, columns string) string {
	out := ""
	for i, c := range strings.Split(columns, ",") {
		if i > 0 {
			out += ", "
		}
		out += alias + "." + strings.TrimSpace(c)
	}
	return out
}

// entryInsertFed writes an entry copied from a source. It has origin "source"
// and no recorder; the schema refuses a fed entry without a source and a ref.
func entryInsertFed(ctx context.Context, q store.Querier, e entryRow, at time.Time) (entryRow, error) {
	detail := []byte(e.Detail)
	if len(detail) == 0 {
		detail = []byte(`{}`)
	}
	return store.QueryOne(ctx, q, "insert fed goal entry", scanEntry, `
		INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, person_id, origin, detail, source_id,
			source_ref, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 'source', $6, $7, $8, $9, $9)
		RETURNING `+entryColumns,
		e.GoalID, e.TrackID, e.OnDate, e.ValueMilli, e.PersonID, detail, e.SourceID, e.SourceRef, at)
}

// entryUpdateFed changes the day, value and detail of a live fed entry in
// place. store.ErrNotFound when it is not a live fed entry.
func entryUpdateFed(ctx context.Context, q store.Querier, e entryRow, at time.Time) (entryRow, error) {
	detail := []byte(e.Detail)
	if len(detail) == 0 {
		detail = []byte(`{}`)
	}
	return store.QueryOne(ctx, q, fmt.Sprintf("update fed goal entry %d", e.ID), scanEntry, `
		UPDATE goal_entries SET on_date = $2, value_milli = $3, detail = $4, updated_at = $5
		WHERE id = $1 AND origin = 'source' AND voided_at IS NULL
		RETURNING `+entryColumns,
		e.ID, e.OnDate, e.ValueMilli, detail, at)
}

// entriesLiveOfSource reads the live fed entries of one source dated from to
// to, both included, oldest first.
func entriesLiveOfSource(ctx context.Context, q store.Querier, sourceID int64, from, to dates.Date) ([]entryRow, error) {
	return store.QueryAll(ctx, q, "list live entries of a goal source", scanEntry, `
		SELECT `+entryColumns+` FROM goal_entries
		WHERE source_id = $1 AND voided_at IS NULL AND on_date BETWEEN $2 AND $3
		ORDER BY on_date, id`, sourceID, from, to)
}

// entriesLiveHandOn reads the live hand entries (origin hand, todo or reset)
// on one track and day, earliest written first. A superseded entry is voided
// and so is not among them.
func entriesLiveHandOn(ctx context.Context, q store.Querier, trackID int64, day dates.Date) ([]entryRow, error) {
	return store.QueryAll(ctx, q, "list live hand entries on a day", scanEntry, `
		SELECT `+entryColumns+` FROM goal_entries
		WHERE track_id = $1 AND on_date = $2 AND voided_at IS NULL AND origin <> 'source'
		ORDER BY created_at, id`, trackID, day)
}

// entrySupersede voids a live hand entry and names the fed entry that took
// its place. store.ErrNotFound when it is not a live hand entry;
// store.ErrConflict when the fed entry already took another's place.
func entrySupersede(ctx context.Context, q store.Querier, handID, fedID int64, at time.Time) (entryRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("supersede goal entry %d", handID), scanEntry, `
		UPDATE goal_entries SET voided_at = $3, superseded_by_id = $2, updated_at = $3
		WHERE id = $1 AND voided_at IS NULL AND origin <> 'source'
		RETURNING `+entryColumns, handID, fedID, at)
}

// entryRestoreSuperseded gives back the hand entry a fed entry took the place
// of: it is live again and names no one. store.ErrNotFound when the fed entry
// superseded nothing.
func entryRestoreSuperseded(ctx context.Context, q store.Querier, fedID int64, at time.Time) (entryRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("restore the entry superseded by %d", fedID), scanEntry, `
		UPDATE goal_entries SET voided_at = NULL, superseded_by_id = NULL, updated_at = $2
		WHERE superseded_by_id = $1
		RETURNING `+entryColumns, fedID, at)
}

// entryVoidFed voids a live fed entry whose fact the module no longer
// reports. store.ErrNotFound when it is not a live fed entry.
func entryVoidFed(ctx context.Context, q store.Querier, id int64, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("void fed goal entry %d", id), `
		UPDATE goal_entries SET voided_at = $2, updated_at = $2
		WHERE id = $1 AND origin = 'source' AND voided_at IS NULL`, id, at)
}
