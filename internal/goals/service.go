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
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Service is the goals feature. It serves the goal reads, lists the goals
// and their containers as things, is the to-do source "goal" and a date
// contributor.
type Service struct {
	deps home.Deps

	// The goal types, built on first use (registry).
	typesOnce sync.Once
	types     *types.Registry
	typesErr  error

	// The modules whose events mean their readings may have changed, for
	// the job goals.sources (sink.go).
	dirty dirtySet
}

// New builds the service. It reads nothing from deps.Src: that is empty
// until every service is constructed.
func New(deps home.Deps) *Service {
	return &Service{deps: deps}
}

// Routes are the module's endpoints, one call per area.
func (s *Service) Routes(api huma.API) {
	s.registerReads(api)
	s.registerPlus(api)
	s.registerContainerReads(api)
	s.registerEntryWrites(api)
	s.registerContainerWrites(api)
	s.registerGoalWrites(api)
	s.registerSourceRoutes(api)
	s.registerSkipRoutes(api)
}

// view is what one request reads the goals through: who is asking, the
// household's day, the tree and the settings. It is built once per request
// by open.
type view struct {
	sight  kit.Sight
	today  dates.Date
	now    time.Time      // the clock when the request began; zero in a test that names only today
	loc    *time.Location // the household's zone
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
		sight: sight, today: local.Today, now: local.Now, loc: local.Loc, tree: newContainerTree(rows), set: set, people: people,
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

// seenGoal reports whether the reader may see a goal among the links, by
// its id: false for one the links do not hold.
func (v *view) seenGoal(id int64) bool {
	i := slices.IndexFunc(v.links, func(l goalLink) bool { return l.ID == id })
	return i >= 0 && v.seen(v.places[id].SeriesID, v.links[i].ContainerID)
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

	// source is the goal's live source, and offer the offer it reads, for a
	// goal made from a module's offer; offer is nil when it is gone from code.
	// pause is why the source is paused, pauseNone while it is not
	// (sourcePause). Nothing reads a paused source, and the goal is scored
	// as of pausedOn.
	source *sourceRow
	offer  *home.GoalOffer
	pause  sourcePause
	// held is that a parent paused the goal (row.PausedOn): it is judged as
	// of that day and counted, logged and read as a paused goal is.
	held bool
	// stoppedOn is the day the goal was closed or put away, the earlier;
	// zero while neither. def.ScoreUntil is judgedUntil, which may be
	// earlier.
	stoppedOn dates.Date
	// skips are the goal's goal_skips rows, by first day.
	skips []skipRow
	// ownerless is true for a goal of some of the family whose every owner
	// has left it or is no longer active. It stops counting: no entry by
	// hand, no to-do, and on the roll-up in byGoal.none.
	ownerless bool
	// unread is set while the goal's source is live but its reads fail
	// (unreadGap). Its gap, gapFrom to gapTo when gapOK, is scored as a
	// paused gap, not misses, and stored as one by the next good read.
	unread bool
	// unreadSince is the household's day of an unread source's last good
	// read; zero when it was never read or the goal is not unread.
	unreadSince dates.Date
	gapFrom     dates.Date
	gapTo       dates.Date
	gapOK       bool
	// gone is set when what the goal's source was picked from is gone (the
	// last read said missing) and the goal is not paused: it is judged as of
	// its last number and counted apart.
	gone bool
}

// scoredTrack is one live track of a goal.
type scoredTrack struct {
	row      trackRow
	trk      score.Track
	entries  []entryRow // live, oldest first, none on a removed step
	kEntries []score.Entry
	// kSkips are the goal's skips that apply to the track, and kAway the
	// time away (skips.go); the kernel is handed both.
	kSkips []score.Skip
	// kRevs are the dated edits to the goal and to this track, oldest first:
	// a week already gone is judged by what was true in it.
	kRevs  []score.Revision
	kAway  []score.Skip
	kernel score.Facts // what the kernel said; read only through readTrack (reading.go)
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
// reader's Sight about every goal first, whatever the request, so that Kept
// means "something was left out for this reader" and never depends on the
// reader's own person, state, container or range filters (docs/visibility.md).
func (s *Service) goals(ctx context.Context, v *view, f goalFilter) ([]*scoredGoal, error) {
	if err := s.askSight(ctx, v); err != nil {
		return nil, err
	}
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
		loaded = slices.DeleteFunc(loaded, func(g *scoredGoal) bool { return stateOf(g, readTracks(g, false)) != f.state })
	}
	return slices.DeleteFunc(loaded, func(g *scoredGoal) bool {
		return !v.seen(g.place.SeriesID, g.row.ContainerID)
	}), nil
}

// askSight asks the reader's Sight about every goal there is, unfiltered, so
// its Kept answer does not change with what the reader asked for.
func (s *Service) askSight(ctx context.Context, v *view) error {
	return s.askSightAbout(ctx, v, nil)
}

// askSightAbout asks the reader's Sight about every goal there is that keep
// accepts (all of them when keep is nil), whatever range or person the
// reader asked for.
func (s *Service) askSightAbout(ctx context.Context, v *view, keep func(goalRow) bool) error {
	places, err := s.series(ctx, v)
	if err != nil {
		return err
	}
	all, err := s.allGoals(ctx)
	if err != nil {
		return err
	}
	for id := range all {
		if keep != nil && !keep(all[id]) {
			continue
		}
		v.seen(places[id].SeriesID, all[id].ContainerID)
	}
	return nil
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

// stateOf is a goal's state on the wire, from its tracks' readings: closed
// once it has an outcome, done while open with every live track at its
// target, and active otherwise (a goal
// with no track, such as a countdown, among them).
func stateOf(g *scoredGoal, reads []reading) string {
	switch {
	case g.row.Outcome != "":
		return stateClosed
	case len(reads) == 0:
		return stateActive
	}
	for i := range reads {
		if !reads[i].facts.ReachedTarget {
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
		scoreTracks(g, asOf)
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

	sources, err := listLiveSources(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("goals: read: %w", err)
	}
	skips, err := listSkips(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("goals: read: %w", err)
	}
	revisions, err := listRevisions(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("goals: read: %w", err)
	}
	first := rows[0].StartOn
	for i := range rows {
		if rows[i].StartOn.Before(first) {
			first = rows[i].StartOn
		}
	}
	yesterday := v.today.AddDays(-1)
	travel, err := s.travelIn(ctx, first, yesterday)
	if err != nil {
		return nil, err
	}
	registry, err := s.registry()
	if err != nil {
		return nil, err
	}

	out := make([]*scoredGoal, 0, len(rows))
	byID := make(map[int64]*scoredGoal, len(rows))
	for i := range rows {
		g := &scoredGoal{
			row: rows[i], place: places[rows[i].ID],
			typ: registry.For(rows[i].TypeKey, score.Shape(rows[i].Shape)),
		}
		out = append(out, g)
		byID[g.row.ID] = g
	}
	var live []home.GoalOffer
	if len(sources) > 0 {
		if live, err = home.LiveGoalOffers(ctx, s.deps); err != nil {
			return nil, fmt.Errorf("goals: read: %w", err)
		}
	}
	for i := range sources {
		g := byID[sources[i].GoalID]
		g.source = &sources[i]
		if sources[i].Hand == home.GoalHandBeside {
			g.typ.Hand = types.HandBeside
		}
		if o, ok := s.offer(sources[i].OfferKey); ok {
			g.offer = &o
		}
		switch {
		case g.offer == nil:
			g.pause = pauseRetired
		case !slices.ContainsFunc(live, func(o home.GoalOffer) bool { return o.Key == sources[i].OfferKey }):
			g.pause = pauseOff
		case isStale(g.source, v.loc, v.today):
			g.pause = pauseStale
		}
	}
	for i := range people {
		g := byID[people[i].GoalID]
		g.people = append(g.people, people[i])
	}
	for _, g := range out {
		g.ownerless = g.row.Audience != audienceHousehold && !slices.ContainsFunc(g.people, func(gp goalPersonRow) bool {
			return gp.Role == roleOwner && gp.LeftOn.IsZero() && isActive(v.people, gp.PersonID)
		})
	}
	for i := range skips {
		g := byID[skips[i].GoalID]
		g.skips = append(g.skips, skips[i])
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
	for i := range revisions {
		r := revisions[i]
		k := kernelRevision(r)
		if r.TrackID != nil {
			if t, ok := byTrack[*r.TrackID]; ok {
				t.kRevs = append(t.kRevs, k)
			}
			continue
		}
		for _, t := range byID[r.GoalID].tracks {
			t.kRevs = append(t.kRevs, k)
		}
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
		g.def, g.stoppedOn = def, def.ScoreUntil
		g.gone = g.pause == pauseNone && g.source != nil && g.source.State == home.GoalSourceMissing
		g.held = !g.row.PausedOn.IsZero()
		g.def.ScoreUntil = judgedUntil(g, v.loc)
		g.unread, g.gapFrom, g.gapTo, g.gapOK = unreadGap(g, v.now, v.loc, v.today)
		if g.unread && g.source.LastReadAt != nil {
			g.unreadSince = dates.Of(g.source.LastReadAt.In(v.loc))
		}
		for _, t := range g.tracks {
			if err := score.Validate(def, t.trk); err != nil {
				return nil, fmt.Errorf("goals: goal %d: track %d: %w", g.row.ID, t.row.ID, err)
			}
		}
		skipsOf(g, v, travel, yesterday)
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
		Weekdays:   dates.Weekdays(g.Weekdays), //nolint:gosec // G115: the schema holds weekdays between 1 and 127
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

// halted says whether the goal stands still: its source is paused or a
// parent paused it. It takes no entries, is not read and counts as paused.
func (g *scoredGoal) halted() bool { return g.pause != pauseNone || g.held }

// sourcePause is why a goal's source is paused. Live offers are a subset of
// the offers in code, so a retired offer is never live, and a source is
// stale only while its offer is live.
type sourcePause int

// The reasons a source is paused.
const (
	pauseNone    sourcePause = iota // read as usual
	pauseOff                        // its module is switched off
	pauseStale                      // its numbers lag more than staleAfterDays whole days (isStale)
	pauseRetired                    // no module's code offers it: paused until a parent logs the goal by hand or puts it away
)

// standing is what keeps an open goal from being scored as it runs, apart
// from closing or putting it away. The constants are in the one order every
// reader takes, and the first that holds wins.
type standing int

// The standings a goal can have, in order.
const (
	standingLive   standing = iota // scored by the kernel
	standingEnded                  // no owner left (ownerless)
	standingPaused                 // its source is paused or a parent paused it (halted)
	standingGone                   // what its source was picked from is gone
	standingUnread                 // its source's reads fail
)

// standing is the goal's standing: ended, then paused, then gone, then
// unread, then live.
func (g *scoredGoal) standing() standing {
	switch {
	case g.ownerless:
		return standingEnded
	case g.halted():
		return standingPaused
	case g.gone:
		return standingGone
	case g.unread:
		return standingUnread
	default:
		return standingLive
	}
}

// pausedOn is the day a paused goal is scored as of: the household's day
// of its source's last read, or the day the goal starts when its source was
// never read; for a stale source, the day its numbers were last current.
// Zero for a goal that is not paused.
func pausedOn(g *scoredGoal, loc *time.Location) dates.Date {
	switch {
	case g.pause == pauseNone || g.source == nil:
		return dates.Date{}
	case g.pause == pauseStale:
		return dates.Of(g.source.AsOf.In(loc))
	case g.source.LastReadAt == nil:
		return g.row.StartOn
	}
	return dates.Of(g.source.LastReadAt.In(loc))
}

// goneOn is the day a goal whose pick is gone is judged as of: the last day
// it had a number from its source, or its first day when it never had one.
// It is zero for any other goal.
func goneOn(g *scoredGoal) dates.Date {
	if !g.gone {
		return dates.Date{}
	}
	last := g.row.StartOn
	for _, t := range g.tracks {
		for i := range t.entries {
			e := t.entries[i]
			if e.SourceID != nil && *e.SourceID == g.source.ID && e.OnDate.After(last) {
				last = e.OnDate
			}
		}
	}
	return last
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

// judgedUntil is the day a goal is judged as of, the earliest of: the day
// it was closed or put away (g.stoppedOn), the day its numbers were last
// current while its module is off or they lag, the last day its gone pick
// gave a number, the day a parent paused it, and the day its last owner
// left. Zero while none is set. The days after are neither scored nor drawn
// as misses, and nothing is asked for them.
func judgedUntil(g *scoredGoal, loc *time.Location) dates.Date {
	return earliest(g.stoppedOn, pausedOn(g, loc), goneOn(g), g.row.PausedOn, endedOn(g))
}

// judged reports whether a goal is judged as of a day on or before the day
// it is read for: it asks for nothing and its cells after that day are off.
func judged(g *scoredGoal) bool {
	return !g.def.ScoreUntil.IsZero() && !g.def.ScoreUntil.After(g.asOf)
}

// noCells reports whether nobody can tick a goal, so it sends no cells: every
// owner has left it (ended), what its pick was made from is gone, it has an
// outcome (closed) or it is archived. A paused goal of any kind, even one whose
// pick is gone, keeps its strip, as judged() has it: the standing decides.
func noCells(g *scoredGoal) bool {
	if g.row.Outcome != "" || g.row.ArchivedAt != nil {
		return true
	}
	st := g.standing()
	return st == standingEnded || st == standingGone
}

// earliest is the earliest of the days that are set, or the zero day when
// none is.
func earliest(days ...dates.Date) dates.Date {
	var out dates.Date
	for _, d := range days {
		if !d.IsZero() && (out.IsZero() || d.Before(out)) {
			out = d
		}
	}
	return out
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
		// A goal the reader may not see is not part of what they are shown,
		// so neither its entries nor its marks reach their series or streak.
		if !v.seen(g.place.SeriesID, g.row.ContainerID) {
			continue
		}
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

// Key, Todos and SetDone (todos.go) are the to-do source "goal". Dates is a
// date contributor, answering nothing until phase 6.

// Dates contributes planned nights and look-forward dates to the calendar.
func (s *Service) Dates(context.Context, dates.Date, dates.Date, auth.Principal) ([]home.Event, error) {
	return nil, nil
}

// DayTopics are what an open screen reads again when the day changes
// (home.DayBound).
func (s *Service) DayTopics() []string { return []string{"goals"} }
