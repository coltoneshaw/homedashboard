package goals

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The asks of goals as to-dos (P6.4; 07 sections 6.2, 8.2). A to-do is the ask
// in a track's running rhythm, for a person or for the owners of a shared
// goal. A household goal is not an individual ask, and a date goal has no
// track. Nothing here writes a rule: ticking goes through logEntry, the
// function the entry route uses, and mayLog.

const (
	originTodo    = "todo"
	noWayToTickIt = "Log this one from its tile."
)

// viewAs is the view of a request made on behalf of viewer.
func (s *Service) viewAs(ctx context.Context, viewer auth.Principal) (*view, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	if v.sight, err = kit.SeesAs(ctx, s.deps.DB, viewer); err != nil {
		return nil, fmt.Errorf("goals: view as: %w", err)
	}
	v.who = viewer
	return v, nil
}

// Todos lists the goals' asks for a date.
func (s *Service) Todos(ctx context.Context, q home.TodoQuery) ([]home.Todo, error) {
	v, err := s.viewAs(ctx, q.Viewer)
	if err != nil {
		return nil, err
	}
	rows, err := listGoalsLive(ctx, s.deps.DB, q.Date)
	if err != nil {
		return nil, fmt.Errorf("goals: todos: %w", err)
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return nil, err
	}
	kept := rows[:0]
	for i := range rows {
		g := rows[i]
		if g.Audience == audienceHousehold || g.Shape == shapeDate || g.Rhythm == "" {
			continue
		}
		if _, away := v.tree.PutAwayOn(g.ContainerID); away || !v.seen(places[g.ID].SeriesID, g.ContainerID) {
			continue
		}
		kept = append(kept, g)
	}
	loaded, err := s.load(ctx, v, kept, q.Date)
	if err != nil {
		return nil, err
	}
	var out []home.Todo
	order := 0
	for _, g := range loaded {
		for _, t := range g.tracks {
			owners := trackOwners(g, t, v, q.Date)
			if len(owners) == 0 {
				continue
			}
			made := g.todosOf(t, owners, q.Date)
			for i := range made {
				made[i].Order = order
				order++
			}
			out = append(out, made...)
		}
	}
	return out, nil
}

// trackOwners is who a track's to-do is for, in family order: the track's
// person, or the owners of a shared track.
func trackOwners(g *scoredGoal, t *scoredTrack, v *view, day dates.Date) []int64 {
	if t.row.PersonID != nil {
		return []int64{*t.row.PersonID}
	}
	return ownerIDsOf(g.people, v.people, day)
}

// todosOf is the to-dos of one track on a day: one for its ask, or one for
// each step of a list that falls in the running rhythm.
func (g *scoredGoal) todosOf(t *scoredTrack, owners []int64, day dates.Date) []home.Todo {
	f := t.facts
	base := home.Todo{
		Source: "goal", PersonID: owners[0], NeedsPerson: true, Stars: 0, DayPart: home.DayPartAnytime,
		Due: dueOf(score.Rhythm(g.row.Rhythm)),
	}
	if len(owners) > 1 || t.row.PersonID == nil {
		base.OwnerIDs = owners
	}
	if g.row.Shape == shapeSteps {
		return g.stepTodos(t, base, day)
	}
	todoEntry := onTrackOn(t, day, 0)
	if f.Ask == nil && todoEntry == nil {
		return nil
	}
	if f.Ask != nil && f.Ask.Amount <= 0 && todoEntry == nil {
		return nil
	}
	from := day
	if f.Running != nil {
		from = f.Running.From
	}
	base.ID = fmt.Sprintf("%d-%d-%02d-%02d", t.row.ID, from.Year, int(from.Month), from.Day)
	base.Title = askTitle(g.row.Title, g.row.Rhythm)
	base.Done = todoEntry != nil || f.Running != nil && f.Running.Met
	return []home.Todo{base}
}

// stepTodos is a to-do for each live step, not a gate, that is due in the
// running rhythm (or is the ask when there is none). A ticked step keeps its
// place on the day this to-do ticked it.
func (g *scoredGoal) stepTodos(t *scoredTrack, base home.Todo, day dates.Date) []home.Todo {
	f := t.facts
	var out []home.Todo
	for i := range g.steps {
		st := &g.steps[i]
		if st.IsGate || !stepIsDue(st, f, day) {
			continue
		}
		ticked := false
		var viaTodo bool
		for i := range t.entries {
			e := &t.entries[i]
			if e.StepID != nil && *e.StepID == st.ID {
				ticked = true
				viaTodo = e.Origin == originTodo && e.OnDate == day
			}
		}
		if ticked && !viaTodo {
			continue
		}
		td := base
		td.ID = fmt.Sprintf("%d-0-%d", t.row.ID, st.ID)
		td.Title = st.Title
		td.Done = ticked
		td.Order = st.SortOrder
		out = append(out, td)
	}
	return out
}

// stepIsDue says whether a step is part of the running rhythm: due or planned
// inside the window, or the step the ask names when there is no window.
func stepIsDue(st *stepRow, f score.Facts, day dates.Date) bool {
	if f.Running != nil {
		in := func(d dates.Date) bool { return !d.IsZero() && d.Between(f.Running.From, f.Running.To) }
		return in(st.DueOn) || in(st.WeekOf)
	}
	return f.Ask != nil && f.Ask.StepID == st.ID || st.DueOn == day
}

// onTrackOn finds the live entry the to-do seam wrote on a track and day, for
// a step when stepID is not zero.
func onTrackOn(t *scoredTrack, day dates.Date, stepID int64) *entryRow {
	var found *entryRow
	for i := range t.entries {
		e := &t.entries[i]
		if e.Origin != originTodo || e.OnDate != day {
			continue
		}
		if stepID == 0 && e.StepID != nil || stepID != 0 && (e.StepID == nil || *e.StepID != stepID) {
			continue
		}
		found = e
	}
	return found
}

// dueOf is how pressing an ask is: it is never late, only today's, this
// week's or this month's.
func dueOf(r score.Rhythm) string {
	switch r {
	case score.RhythmWeek:
		return home.DueLater
	case score.RhythmMonth, score.RhythmQuarter, score.RhythmYear, score.RhythmWhole:
		return home.DueMonth
	default:
		return home.DueToday
	}
}

// askTitle is the words of an ask, with no amount in them.
func askTitle(title, rhythm string) string {
	switch score.Rhythm(rhythm) {
	case score.RhythmMonth:
		return title + ": this month's share"
	case score.RhythmQuarter, score.RhythmYear:
		return title + ": this period's share"
	default:
		return title
	}
}

// todoRef is a parsed to-do id: a track and a day, or a track and a step.
type todoRef struct {
	trackID, stepID int64
}

func parseTodoID(id string) (todoRef, error) {
	notFound := fmt.Errorf("goals: todo %q: %w", id, store.ErrNotFound)
	parts := strings.Split(id, "-")
	nums := make([]int64, len(parts))
	for i, p := range parts {
		n, err := strconv.ParseInt(p, 10, 64)
		if err != nil || n < 0 {
			return todoRef{}, notFound
		}
		nums[i] = n
	}
	switch {
	case len(nums) == 3 && nums[1] == 0 && nums[2] > 0:
		return todoRef{trackID: nums[0], stepID: nums[2]}, nil
	case len(nums) == 4 && nums[1] > 0:
		return todoRef{trackID: nums[0]}, nil
	}
	return todoRef{}, notFound
}

// SetDone ticks or un-ticks a goal's ask.
func (s *Service) SetDone(ctx context.Context, id string, on dates.Date, done bool, personID int64, by auth.Principal) (home.TodoChange, error) {
	ref, err := parseTodoID(id)
	if err != nil {
		return home.TodoChange{}, err
	}
	v, err := s.viewAs(ctx, by)
	if err != nil {
		return home.TodoChange{}, err
	}
	var g goalRow
	var t trackRow
	var wrote bool
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		var err error
		if t, err = lockTrack(ctx, tx, ref.trackID); err != nil {
			return fmt.Errorf("goals: todo %q: %w", id, err)
		}
		if !t.EndedOn.IsZero() {
			return fmt.Errorf("goals: todo %q: %w", id, store.ErrNotFound)
		}
		if g, err = s.findGoal(ctx, tx, v, t.GoalID); err != nil {
			return err
		}
		if g.Audience == audienceHousehold || g.Shape == shapeDate {
			return fmt.Errorf("goals: todo %q: %w", id, store.ErrNotFound)
		}
		if done {
			wrote, err = s.tickTodo(ctx, tx, v, g, t, ref, on, personID)
		} else {
			wrote, err = s.untickTodo(ctx, tx, g, t, ref, on, personID)
		}
		return err
	})
	if err != nil {
		return home.TodoChange{}, err
	}
	if wrote {
		s.publishLogged(ctx, v, g, t, on)
	}
	return s.todoAnswer(ctx, id, on, done, by)
}

// tickTodo writes the entry a tile tap would, through the entry route's own
// function, with the origin "todo".
func (s *Service) tickTodo(ctx context.Context, tx store.Tx, v *view, g goalRow, t trackRow, ref todoRef, on dates.Date, personID int64) (bool, error) {
	ty := s.types.For(g.TypeKey, score.Shape(g.Shape))
	in := wire.GoalEntryInput{TrackID: &t.ID, On: kit.Ptr(kit.Date(on)), Via: originTodo}
	if personID != 0 {
		in.PersonID = &personID
	}
	switch {
	case ref.stepID != 0:
		in.StepID = &ref.stepID
	case ty.Log == types.LogAmount || ty.Log == types.LogReading:
		if len(ty.QuickAdds) == 0 {
			return false, kit.Refuse(noWayToTickIt)
		}
		in.ValueMilli = int64(ty.QuickAdds[0])
	case ty.Log != types.LogTick:
		return false, kit.Refuse(noWayToTickIt)
	}
	before, err := countEntries(ctx, tx, g.ID)
	if err != nil {
		return false, fmt.Errorf("goals: todo: %w", err)
	}
	if _, _, err := s.logEntry(ctx, tx, v, g.ID, in); err != nil {
		return false, err
	}
	after, err := countEntries(ctx, tx, g.ID)
	if err != nil {
		return false, fmt.Errorf("goals: todo: %w", err)
	}
	return after > before, nil
}

// untickTodo voids the live entry this seam wrote on the track and day, with
// its record, as delete-goal-entry does.
func (s *Service) untickTodo(ctx context.Context, tx store.Tx, g goalRow, t trackRow, ref todoRef, on dates.Date, personID int64) (bool, error) {
	entries, err := listLiveEntries(ctx, tx, []int64{t.ID})
	if err != nil {
		return false, fmt.Errorf("goals: todo: %w", err)
	}
	var found *entryRow
	for i := range entries {
		e := &entries[i]
		if e.Origin != originTodo || e.OnDate != on {
			continue
		}
		if ref.stepID == 0 && e.StepID != nil || ref.stepID != 0 && (e.StepID == nil || *e.StepID != ref.stepID) {
			continue
		}
		found = e
	}
	if found == nil {
		return false, nil
	}
	changedBy, err := s.mayChangeEntry(ctx, *found, personID)
	if err != nil {
		return false, err
	}
	if isClosed(g) {
		return false, kit.Refuse(putAwayGoal)
	}
	at := s.deps.Clock.Now()
	if _, err := voidEntry(ctx, tx, found.ID, at); err != nil {
		return false, fmt.Errorf("goals: remove entry %d: %w", found.ID, err)
	}
	_, err = createEntryEdit(ctx, tx, entryEditRow{EntryID: found.ID, Action: actionRemove, ChangedByID: &changedBy}, at)
	if err != nil {
		return false, fmt.Errorf("goals: record the removal of entry %d: %w", found.ID, err)
	}
	return true, nil
}

// publishLogged tells open screens, and webhooks when a screen with nobody
// signed in may see the goal, that something was logged: where, never how
// much. This is one of the two places Goals publishes outside kit.Tells; the
// platform's to-do routes publish nothing.
func (s *Service) publishLogged(ctx context.Context, v *view, g goalRow, t trackRow, on dates.Date) {
	ev := events.Event{Type: eventLogged, Topics: []string{topicGoals, topicTodos}}
	if places, err := s.series(ctx, v); err == nil {
		if wall, err := s.bareWall(ctx); err == nil && wall.Can(true, v.tree.thingChain(places[g.ID].SeriesID, g.ContainerID)...) {
			ev.Data = loggedSaying{GoalID: g.ID, TrackID: t.ID, On: kit.Date(on)}
		}
	}
	s.deps.Bus.Publish(ctx, ev)
}

// todoAnswer reads the to-do back as the list now has it.
func (s *Service) todoAnswer(ctx context.Context, id string, on dates.Date, done bool, by auth.Principal) (home.TodoChange, error) {
	todos, err := s.Todos(ctx, home.TodoQuery{Date: on, Viewer: by})
	if err != nil {
		return home.TodoChange{}, err
	}
	for i := range todos {
		if todos[i].ID == id {
			return home.TodoChange{Todo: todos[i]}, nil
		}
	}
	return home.TodoChange{Todo: home.Todo{Source: "goal", ID: id, Done: done, NeedsPerson: true}}, nil
}
