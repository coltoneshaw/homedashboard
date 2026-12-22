// Package goals is the family's goals: containers that hold them, goals of
// five built-in types and any a module offers, their tracks and entries,
// and the reads that score each goal for today and send it to whoever may
// see it.
//
// A goal is scored on every read and never stored as a score: the kernel
// (internal/goals/score) is handed the goal's own columns, its tracks, steps
// and entries, and the household's day. The type (internal/goals/types) only
// words and draws it. Who sees a goal is the platform's rule on its thing
// (things.go), asked through kit.Sees; Goals reads no rule and keeps no
// switch of its own.
package goals

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Service is the goals feature. It serves the goal reads, lists the goals
// and their containers as things, is the to-do source "goal" and a date
// contributor.
type Service struct {
	deps  home.Deps
	types *types.Registry
}

// New builds the service. It reads nothing from deps.Src: that is empty
// until every service is constructed.
func New(deps home.Deps) *Service {
	registry, err := types.NewRegistry()
	if err != nil {
		// The built-in list is code: a bad one is a build mistake.
		panic(err)
	}
	return &Service{deps: deps, types: registry}
}

// Routes are the module's endpoints, one call per area.
func (s *Service) Routes(api huma.API) {
	s.registerReads(api)
	s.registerContainerReads(api)
	s.registerEntries(api)
	s.registerContainerWrites(api)
	s.registerGoalWrites(api)
	s.registerGoalChanges(api)
	s.registerLookback(api)
}

// view is what one request reads the goals through: who is asking, the
// household's day, the tree and the settings. It is built once per request
// by open.
type view struct {
	sight  kit.Sight
	today  dates.Date
	tree   containerTree
	set    Settings
	people []store.Person // everyone, those no longer active included, in family order
	who    auth.Principal

	// links and places are every goal's series links, read the first time a
	// request needs them.
	links  []goalLink
	places map[int64]seriesPlace
}

// open builds the view of this request.
func (s *Service) open(ctx context.Context) (*view, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("goals: open: %w", err)
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, fmt.Errorf("goals: open: %w", err)
	}
	rows, err := listContainers(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("goals: open: %w", err)
	}
	set, err := kit.Settings(ctx, s.deps.DB, moduleID, defaults())
	if err != nil {
		return nil, fmt.Errorf("goals: open: %w", err)
	}
	people, err := s.deps.DB.PeopleList(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("goals: open: %w", err)
	}
	return &view{
		sight: sight, today: local.Today, tree: newContainerTree(rows), set: set, people: people,
		who: auth.From(ctx),
	}, nil
}

// series answers every goal's place in its series, reading the links once
// per request.
func (s *Service) series(ctx context.Context, v *view) (map[int64]seriesPlace, error) {
	if v.places != nil {
		return v.places, nil
	}
	links, err := listGoalLinks(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("goals: series: %w", err)
	}
	v.links, v.places = links, seriesOf(links)
	return v.places, nil
}

// seen reports whether the reader may see a goal: its series' thing, each
// container up, then all of Goals.
func (v *view) seen(seriesID, containerID int64) bool {
	return v.sight.Can(true, v.tree.thingChain(seriesID, containerID)...)
}

// scoredGoal is one goal with what the kernel needs and what it said: its
// row, type and definition, its people and live steps, and each live track
// with its entries and facts.
type scoredGoal struct {
	row    goalRow
	typ    types.Type
	def    score.Definition
	place  seriesPlace
	people []goalPersonRow
	steps  []stepRow // live, in order
	kSteps []score.Step
	tracks []*scoredTrack // live, in order
	asOf   dates.Date

	revRows  []revisionRow // the goal's dated changes, in the order they take effect
	skipRows []skipRow     // its skips and pauses, oldest first
}

// scoredTrack is one live track of a goal.
type scoredTrack struct {
	row      trackRow
	trk      score.Track
	entries  []entryRow // live, oldest first, none on a removed step
	kEntries []score.Entry
	revs     []score.Revision // the goal's dated edits that apply to this track
	skips    []score.Skip     // the days that are not time for it
	facts    score.Facts
}

// track answers the goal's track for a person, or its shared one for nil.
func (g *scoredGoal) track(personID *int64) *scoredTrack {
	for _, t := range g.tracks {
		if samePerson(t.row.PersonID, personID) {
			return t
		}
	}
	return nil
}

// samePerson reports whether two tracks are for the same person, or both
// for nobody.
func samePerson(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// goalFilter is what a list of goals asks for.
type goalFilter struct {
	from, to    dates.Date
	hasRange    bool
	containerID int64
	personID    int64
	state       string // "", or active, done, closed, archived
}

// The values of a goal's state, and the list's one more.
const (
	stateActive   = "active"
	stateDone     = "done"
	stateClosed   = "closed"
	stateArchived = "archived"
)

// asOf is the day a list is scored for: today, or the end of the range when
// that is earlier. A range that runs past today is read as today.
func (f goalFilter) asOf(today dates.Date) dates.Date {
	if f.hasRange && f.to.Before(today) {
		return f.to
	}
	return today
}

// goals answers the goals a filter asks for that this reader may see, each
// with its tracks scored. It narrows by the request first and asks the
// reader's Sight only about what is left, so that Kept means "something this
// request asked for was left out".
func (s *Service) goals(ctx context.Context, v *view, f goalFilter) ([]*scoredGoal, error) {
	rows, err := s.candidates(ctx, v, f)
	if err != nil {
		return nil, err
	}
	if f.containerID != 0 {
		under := v.tree.Under(f.containerID)
		rows = slices.DeleteFunc(rows, func(g goalRow) bool { return !slices.Contains(under, g.ContainerID) })
	}
	asOf := f.asOf(v.today)
	loaded, err := s.load(ctx, v, rows, asOf)
	if err != nil {
		return nil, err
	}
	if f.personID != 0 {
		loaded = slices.DeleteFunc(loaded, func(g *scoredGoal) bool { return !g.owns(f.personID, asOf) })
	}
	if f.state == stateActive || f.state == stateDone || f.state == stateClosed {
		loaded = slices.DeleteFunc(loaded, func(g *scoredGoal) bool { return stateOf(g) != f.state })
	}
	return slices.DeleteFunc(loaded, func(g *scoredGoal) bool {
		return !v.seen(g.place.SeriesID, g.row.ContainerID)
	}), nil
}

// candidates reads the rows a filter starts from (07 section 5.1).
func (s *Service) candidates(ctx context.Context, v *view, f goalFilter) ([]goalRow, error) {
	var (
		rows []goalRow
		err  error
	)
	switch {
	case f.state == stateArchived:
		rows, err = listGoalsByState(ctx, s.deps.DB, goalsArchived)
		if f.hasRange {
			rows = slices.DeleteFunc(rows, func(g goalRow) bool { return !overlaps(g, f.from, f.to) })
		}
	case f.hasRange:
		rows, err = listGoalsOverlapping(ctx, s.deps.DB, f.from, f.to)
	case f.state == stateClosed:
		rows, err = listGoalsByState(ctx, s.deps.DB, goalsClosed)
	default:
		rows, err = listGoalsLive(ctx, s.deps.DB, v.today)
		rows = slices.DeleteFunc(rows, func(g goalRow) bool {
			_, away := v.tree.PutAwayOn(g.ContainerID)
			return away
		})
	}
	if err != nil {
		return nil, fmt.Errorf("goals: list: %w", err)
	}
	return rows, nil
}

// overlaps reports whether a goal's life touches from..to, as
// listGoalsOverlapping reads it.
func overlaps(g goalRow, from, to dates.Date) bool {
	return !g.StartOn.After(to) && (g.ClosedOn.IsZero() || !g.ClosedOn.Before(from))
}

// owns reports whether a person is an owner of the goal who had not left on
// the day.
func (g *scoredGoal) owns(personID int64, day dates.Date) bool {
	for _, p := range g.people {
		if p.PersonID == personID && p.Role == roleOwner && (p.LeftOn.IsZero() || p.LeftOn.After(day)) {
			return true
		}
	}
	return false
}

// stateOf is a goal's state: closed once it has an outcome, done while
// open with every live track at its target, and active otherwise (a goal
// with no track, such as a countdown, among them).
func stateOf(g *scoredGoal) string {
	switch {
	case g.row.Outcome != "":
		return stateClosed
	case len(g.tracks) == 0:
		return stateActive
	}
	for _, t := range g.tracks {
		if !t.facts.ReachedTarget {
			return stateActive
		}
	}
	return stateDone
}

// load reads everything the kernel needs for the goals given, one query per
// table for all of them, builds each definition, hands each repeat what the
// goal before it carried, and scores every live track as of asOf.
func (s *Service) load(ctx context.Context, v *view, rows []goalRow, asOf dates.Date) ([]*scoredGoal, error) {
	out, err := s.read(ctx, v, rows)
	if err != nil {
		return nil, err
	}
	if err := s.handOn(ctx, v, out); err != nil {
		return nil, err
	}
	for _, g := range out {
		g.asOf = asOf
		for _, t := range g.tracks {
			t.facts = score.Score(g.def, t.trk, g.kSteps, t.kEntries, t.revs, t.skips, asOf)
		}
	}
	return out, nil
}

// read reads the people, tracks, steps and live entries of the goals given
// and builds their definitions, without scoring.
func (s *Service) read(ctx context.Context, v *view, rows []goalRow) ([]*scoredGoal, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(rows))
	for i := range rows {
		ids[i] = rows[i].ID
	}
	people, err := listGoalPeople(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("goals: read: %w", err)
	}
	tracks, err := listTracks(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("goals: read: %w", err)
	}
	steps, err := listSteps(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("goals: read: %w", err)
	}
	revisions, err := listRevisions(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("goals: read: %w", err)
	}
	skips, err := listSkips(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("goals: read: %w", err)
	}
	away, err := listAway(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("goals: read: %w", err)
	}
	var trackIDs []int64
	for i := range tracks {
		if tracks[i].EndedOn.IsZero() {
			trackIDs = append(trackIDs, tracks[i].ID)
		}
	}
	var entries []entryRow
	if len(trackIDs) > 0 {
		if entries, err = listLiveEntries(ctx, s.deps.DB, trackIDs); err != nil {
			return nil, fmt.Errorf("goals: read: %w", err)
		}
	}

	out := make([]*scoredGoal, 0, len(rows))
	byID := make(map[int64]*scoredGoal, len(rows))
	for i := range rows {
		g := &scoredGoal{
			row: rows[i], place: places[rows[i].ID],
			typ: s.types.For(rows[i].TypeKey, score.Shape(rows[i].Shape)),
		}
		out = append(out, g)
		byID[g.row.ID] = g
	}
	for i := range people {
		g := byID[people[i].GoalID]
		g.people = append(g.people, people[i])
	}
	for i := range revisions {
		g := byID[revisions[i].GoalID]
		g.revRows = append(g.revRows, revisions[i])
	}
	for i := range skips {
		if g := byID[*skips[i].GoalID]; g != nil {
			g.skipRows = append(g.skipRows, skips[i])
		}
	}
	removed := map[int64]bool{}
	for i := range steps {
		st := steps[i]
		if st.RemovedAt != nil {
			removed[st.ID] = true
			continue
		}
		g := byID[st.GoalID]
		g.steps = append(g.steps, st)
		g.kSteps = append(g.kSteps, score.Step{ID: st.ID, Order: st.SortOrder, WeekOf: st.WeekOf, DueOn: st.DueOn, IsGate: st.IsGate})
	}
	byTrack := map[int64]*scoredTrack{}
	for i := range tracks {
		if !tracks[i].EndedOn.IsZero() {
			continue
		}
		t := &scoredTrack{row: tracks[i], trk: trackOf(tracks[i])}
		g := byID[t.row.GoalID]
		g.tracks = append(g.tracks, t)
		byTrack[t.row.ID] = t
	}
	for i := range entries {
		e := entries[i]
		if e.StepID != nil && removed[*e.StepID] {
			continue
		}
		t := byTrack[e.TrackID]
		t.entries = append(t.entries, e)
		k := score.Entry{On: e.OnDate, Value: e.ValueMilli}
		if e.StepID != nil {
			k.StepID = *e.StepID
		}
		t.kEntries = append(t.kEntries, k)
	}
	for _, g := range out {
		def, err := definitionOf(g.row, g.steps, g.typ, v)
		if err != nil {
			return nil, err
		}
		g.def = def
		owners := ownersOn(g.people, v.today)
		for _, t := range g.tracks {
			t.revs = revisionsFor(t.row, revisions)
			t.skips = skipsFor(g.row, t.row, owners, def, skips, away)
			if err := score.Validate(def, t.trk); err != nil {
				return nil, fmt.Errorf("goals: goal %d: track %d: %w", g.row.ID, t.row.ID, err)
			}
		}
	}
	return out, nil
}

// trackOf is the kernel's track from its row. What the goal before it
// carried is handed on by handOn.
func trackOf(r trackRow) score.Track {
	var t score.Track
	if r.TargetMilli != nil {
		t.HasTarget, t.Target = true, *r.TargetMilli
	}
	if r.StartMilli != nil {
		t.Start = *r.StartMilli
	}
	if r.FloorMilli != nil {
		t.HasFloor, t.Floor = true, *r.FloorMilli
	}
	return t
}

// errBadRow is a goal row the kernel cannot be handed: the schema should
// have refused it, so it is a 500 and never a guess.
var errBadRow = errors.New("a column holds a word the kernel does not know")

// definitionOf is the one place a score.Definition is made: from the goal's
// own columns, the live steps, the type it is drawn with, and the request's
// settings and tree. Every word is cast and checked; nothing reads a type
// key, and only CatchUp reads the type at all.
func definitionOf(g goalRow, steps []stepRow, t types.Type, v *view) (score.Definition, error) {
	d := score.Definition{
		Shape:      score.Shape(g.Shape),
		Direction:  score.Direction(g.Direction),
		Aggregate:  score.Aggregate(g.Aggregate),
		Counting:   score.Counting(g.Counting),
		Frame:      score.Frame(g.Frame),
		Period:     score.Period(g.Period),
		Weekdays:   score.Weekdays(g.Weekdays), //nolint:gosec // G115: the schema holds weekdays between 1 and 127
		Rhythm:     score.Rhythm(g.Rhythm),
		StartOn:    g.StartOn,
		DueOn:      g.DueOn,
		Step:       g.StepMilli,
		StreakFrom: g.StreakFromOn,
		Slide:      score.Slide{PushAfter: v.set.PushAfter, BehindAfter: v.set.BehindAfter},
		CatchUp:    g.IsCatchUp && t.CatchUp,
	}
	ok := d.Shape.Valid() && d.Frame.Valid() && d.Period.Valid() &&
		(g.Direction == "" || d.Direction.Valid()) &&
		(g.Aggregate == "" || d.Aggregate.Valid()) &&
		(g.Counting == "" || d.Counting.Valid()) &&
		(g.Rhythm == "" || d.Rhythm.Valid()) &&
		g.Weekdays >= 0 && g.Weekdays <= 127 && d.Weekdays.Valid()
	if !ok {
		return score.Definition{}, fmt.Errorf("goals: goal %d: %w", g.ID, errBadRow)
	}
	d.WeekBound = weekBound(d.Shape, steps)
	until, _ := v.tree.PutAwayOn(g.ContainerID)
	d.ScoreUntil = earliest(g.ClosedOn, until)
	return d, nil
}

// weekBound reports whether a list of steps belongs to weeks: it is a list,
// it has at least one live step that is not a gate, and every such step has
// a week.
func weekBound(shape score.Shape, steps []stepRow) bool {
	if shape != score.ShapeSteps {
		return false
	}
	counted := 0
	for i := range steps {
		if steps[i].RemovedAt != nil || steps[i].IsGate {
			continue
		}
		if steps[i].WeekOf.IsZero() {
			return false
		}
		counted++
	}
	return counted > 0
}

// earliest is the earlier of two days that are set, or the zero day when
// neither is.
func earliest(a, b dates.Date) dates.Date {
	switch {
	case a.IsZero():
		return b
	case b.IsZero(), a.Before(b):
		return a
	default:
		return b
	}
}

// one reads one goal by id for this reader, scored for today. A goal that
// does not exist and one the reader may not see answer alike:
// store.ErrNotFound.
func (s *Service) one(ctx context.Context, v *view, id int64) (*scoredGoal, error) {
	row, err := getGoal(ctx, s.deps.DB, id)
	if err != nil {
		return nil, fmt.Errorf("goals: goal %d: %w", id, err)
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return nil, err
	}
	if !v.seen(places[id].SeriesID, row.ContainerID) {
		return nil, fmt.Errorf("goals: goal %d: %w", id, store.ErrNotFound)
	}
	loaded, err := s.load(ctx, v, []goalRow{row}, v.today)
	if err != nil {
		return nil, err
	}
	return loaded[0], nil
}

// findGoal reads one goal for a write, in the transaction q is. A goal that
// does not exist and one the reader may not see answer alike:
// store.ErrNotFound, before any other refusal can say it exists.
func (s *Service) findGoal(ctx context.Context, q store.Querier, v *view, id int64) (goalRow, error) {
	row, err := getGoal(ctx, q, id)
	if err != nil {
		return goalRow{}, fmt.Errorf("goals: goal %d: %w", id, err)
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return goalRow{}, err
	}
	if !v.seen(places[id].SeriesID, row.ContainerID) {
		return goalRow{}, fmt.Errorf("goals: goal %d: %w", id, store.ErrNotFound)
	}
	return row, nil
}

// findGoalLocked is findGoal for a write: it takes the goal's row first, so
// writes to one goal take turns and each checks what the last one left.
func (s *Service) findGoalLocked(ctx context.Context, q store.Querier, v *view, id int64) (goalRow, error) {
	if _, err := lockGoal(ctx, q, id); err != nil {
		return goalRow{}, fmt.Errorf("goals: goal %d: %w", id, err)
	}
	return s.findGoal(ctx, q, v, id)
}

// findContainer reads one container for a write, in the transaction q is.
// One that does not exist and one the reader may not see answer alike:
// store.ErrNotFound.
func (s *Service) findContainer(ctx context.Context, q store.Querier, v *view, id int64) (containerRow, error) {
	if _, err := v.container(id); err != nil {
		return containerRow{}, err
	}
	return getContainer(ctx, q, id)
}

// foundEntry is an entry with the goal and the track it is on.
type foundEntry struct {
	entry entryRow
	goal  goalRow
	track trackRow
}

// findEntry reads one entry for a write with its goal and track. An entry
// that does not exist and one of a goal the reader may not see answer alike:
// store.ErrNotFound.
func (s *Service) findEntry(ctx context.Context, q store.Querier, v *view, id int64) (foundEntry, error) {
	e, err := getEntry(ctx, q, id)
	if err != nil {
		return foundEntry{}, fmt.Errorf("goals: entry %d: %w", id, err)
	}
	g, err := s.findGoal(ctx, q, v, e.GoalID)
	if err != nil {
		return foundEntry{}, fmt.Errorf("goals: entry %d: %w", id, err)
	}
	tracks, err := listTracks(ctx, q, []int64{g.ID})
	if err != nil {
		return foundEntry{}, fmt.Errorf("goals: entry %d: %w", id, err)
	}
	for i := range tracks {
		if tracks[i].ID == e.TrackID {
			return foundEntry{entry: e, goal: g, track: tracks[i]}, nil
		}
	}
	return foundEntry{}, fmt.Errorf("goals: entry %d: %w", id, store.ErrNotFound)
}

// bareWall is what a screen with nobody signed in may see: the sight an
// event's data and the check of a move that shows more to the wall are made
// with.
func (s *Service) bareWall(ctx context.Context) (kit.Sight, error) {
	return kit.SeesAs(ctx, s.deps.DB, auth.Principal{Kind: auth.KindDevice})
}

// seenBy says in words the platform has no rule for who sees a goal today:
// everyone when the bare wall sees it, otherwise the kids who do, otherwise
// parents. It is worked out with kit.SeesAs and reads no rule. Only a reader
// who may manage the goal is told.
func (s *Service) seenBy(ctx context.Context, v *view, g *scoredGoal) (*wire.GoalSeenBy, error) {
	if !canManage(v.who) {
		return nil, nil
	}
	chain := v.tree.thingChain(g.place.SeriesID, g.row.ContainerID)
	wall, err := s.bareWall(ctx)
	if err != nil {
		return nil, fmt.Errorf("goals: seen by: %w", err)
	}
	if wall.Can(true, chain...) {
		return &wire.GoalSeenBy{Audience: "everyone"}, nil
	}
	var kids []int64
	for i := range v.people {
		p := &v.people[i]
		if p.Role != auth.RoleKid {
			continue
		}
		sight, err := kit.SeesAs(ctx, s.deps.DB, auth.Principal{Kind: auth.KindPIN, PersonID: p.ID, Role: auth.RoleKid})
		if err != nil {
			return nil, fmt.Errorf("goals: seen by: %w", err)
		}
		if sight.Can(true, chain...) {
			kids = append(kids, p.ID)
		}
	}
	if len(kids) == 0 {
		return &wire.GoalSeenBy{Audience: "parents"}, nil
	}
	return &wire.GoalSeenBy{Audience: "people", PersonIDs: kids}, nil
}

// editedIDs says which of the entries have a record of changes.
func (s *Service) editedIDs(ctx context.Context, entries []entryRow) (map[int64]bool, error) {
	ids := make([]int64, len(entries))
	for i := range entries {
		ids[i] = entries[i].ID
	}
	edited, err := listEditedEntryIDs(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("goals: edited entries: %w", err)
	}
	out := make(map[int64]bool, len(edited))
	for _, id := range edited {
		out[id] = true
	}
	return out, nil
}

// allGoals reads every goal, archived ones included, for the walks that
// follow a series back. There is no query for a list of goals by id, so it
// reads every goal that is not archived (a range wider than any life) and
// every archived one.
func (s *Service) allGoals(ctx context.Context) (map[int64]goalRow, error) {
	live, err := listGoalsOverlapping(ctx, s.deps.DB, dates.New(1, 1, 1), dates.New(9999, 12, 31))
	if err != nil {
		return nil, fmt.Errorf("goals: every goal: %w", err)
	}
	archived, err := listGoalsByState(ctx, s.deps.DB, goalsArchived)
	if err != nil {
		return nil, fmt.Errorf("goals: every goal: %w", err)
	}
	out := make(map[int64]goalRow, len(live)+len(archived))
	for _, list := range [][]goalRow{live, archived} {
		for i := range list {
			out[list[i].ID] = list[i]
		}
	}
	return out, nil
}

// earlier reads the goals each goal given repeats, back through "do again"
// links to the first, unscored. It reads nothing when no goal given repeats
// another.
func (s *Service) earlier(ctx context.Context, v *view, goals []*scoredGoal) (map[int64]*scoredGoal, error) {
	repeats := false
	for _, g := range goals {
		repeats = repeats || g.row.ContinuesKind == kindRepeat
	}
	if !repeats {
		return map[int64]*scoredGoal{}, nil
	}
	all, err := s.allGoals(ctx)
	if err != nil {
		return nil, err
	}
	var need []goalRow
	seen := map[int64]bool{}
	for _, g := range goals {
		cur := g.row
		for range len(all) {
			if cur.ContinuesKind != kindRepeat || cur.ContinuesGoalID == nil {
				break
			}
			prev, ok := all[*cur.ContinuesGoalID]
			if !ok || seen[prev.ID] {
				break
			}
			seen[prev.ID] = true
			need = append(need, prev)
			cur = prev
		}
	}
	read, err := s.read(ctx, v, need)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]*scoredGoal, len(read))
	for _, g := range read {
		out[g.row.ID] = g
	}
	return out, nil
}

// handOn gives each repeat with no streak started again what the goal
// before it carried: its matching track's marks and last entry day (03
// section 10, "Counting on").
func (s *Service) handOn(ctx context.Context, v *view, goals []*scoredGoal) error {
	before, err := s.earlier(ctx, v, goals)
	if err != nil {
		return err
	}
	if len(before) == 0 {
		return nil
	}
	for _, g := range goals {
		for _, t := range g.tracks {
			c := carriedTo(g.row, t.row.PersonID, before, v.today)
			t.trk.Before, t.trk.BeforeLastOn = c.marks, c.lastOn
		}
	}
	return nil
}

// Stub seams. Key, Todos, SetDone and Dates are the to-do source "goal" and
// a date contributor, answering nothing until phase 6.

// Key names the to-do source.
func (s *Service) Key() string { return "goal" }

// Todos lists the goal week items for a date.
func (s *Service) Todos(context.Context, home.TodoQuery) ([]home.Todo, error) { return nil, nil }

// SetDone ticks or un-ticks a goal week item.
func (s *Service) SetDone(_ context.Context, id string, _ dates.Date, _ bool, _ int64, _ auth.Principal) (home.TodoChange, error) {
	return home.TodoChange{}, fmt.Errorf("goals: todo %q: %w", id, store.ErrNotFound)
}

// Dates contributes planned nights and look-forward dates to the calendar.
func (s *Service) Dates(context.Context, dates.Date, dates.Date, auth.Principal) ([]home.Event, error) {
	return nil, nil
}
