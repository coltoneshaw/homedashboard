package goals

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerPutAway registers the Put away list and "do again" (P6.2). Putting
// away, bringing back and reopening are registered with the containers and
// the goals.
func (s *Service) registerPutAway(api huma.API) {
	huma.Register(api, kit.Op("list-goal-put-away", http.MethodGet, "/goal-put-away",
		"The Put away list", tag, auth.CapWall,
		kit.Describe("Every put-away container the reader may see, newest first, with the goals that were in it "+
			"on the day it was put away, scored as of that day; then one last group of closed goals whose "+
			"container is still live. Archived goals are not in it.")), s.listPutAway)
	s.registerRepeat(api)
}

type putAwayListOutput struct {
	Body wire.GoalPutAwayList
}

// farPast is a day before any goal.
var farPast = dates.New(1, 1, 1)

func (s *Service) listPutAway(ctx context.Context, _ *struct{}) (*putAwayListOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	rows, err := listGoalsOverlapping(ctx, s.deps.DB, farPast, v.today)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	ids := make([]int64, len(rows))
	for i := range rows {
		ids[i] = rows[i].ID
	}
	moves, err := listContainerMoves(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var segs []segment
	for i := range rows {
		var own []revisionRow
		for j := range moves {
			if moves[j].GoalID == rows[i].ID {
				own = append(own, moves[j])
			}
		}
		cut := segmentsOf(rows[i], own, v.tree, farPast, v.today, v.today)
		for j := range cut {
			sg := cut[j]
			if v.seen(places[sg.goal.ID].SeriesID, sg.goal.ContainerID) && s.wanted(v, sg) {
				segs = append(segs, sg)
			}
		}
	}
	loaded, err := s.load(ctx, v, goalsOf(segs), v.today)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	byID := make(map[int64]*scoredGoal, len(loaded))
	for _, g := range loaded {
		byID[g.row.ID] = g
	}
	keptNames := map[int64]string{}
	for i := range segs {
		if to := segs[i].keptTo; to != 0 && v.sight.Can(true, v.tree.containerChain(to)...) {
			c, _ := v.tree.Get(to)
			keptNames[to] = c.Name
		}
	}
	live := map[int64]bool{} // goals a live goal continues
	for _, l := range v.links {
		if l.ContinuesGoalID != nil && l.ArchivedAt == nil {
			live[*l.ContinuesGoalID] = true
		}
	}

	groups := map[int64]*putAwayGroup{} // by the container that holds the stamp
	var last []putAwayEntry
	for i := range segs {
		sg := segs[i]
		l := &lookbackLine{seg: sg, g: byID[sg.goal.ID]}
		l.listed = s.listedUnder(v, sg.container)
		s.score(v, l, farPast, v.today, keptNames)
		row := wire.GoalPutAwayRow{Goal: l.line.Goal, KeptIn: l.line.KeptIn, CanRepeat: !sg.goal.DueOn.IsZero() && !live[sg.goal.ID]}
		stamp := stampedAbove(v.tree, sg.container)
		if stamp == 0 {
			row.EndedLabel = endedWords(l.g)
			last = append(last, putAwayEntry{row: row, line: l, on: sg.goal.ClosedOn})
			continue
		}
		c, _ := v.tree.Get(stamp)
		if sg.isOld || sg.goal.ClosedOn == c.PutAwayOn {
			row.EndedLabel = "Put away with " + c.Name
		} else {
			row.EndedLabel = endedWords(l.g)
		}
		g := groups[stamp]
		if g == nil {
			g = &putAwayGroup{container: c}
			groups[stamp] = g
		}
		g.entries = append(g.entries, putAwayEntry{row: row, line: l})
	}

	out := wire.GoalPutAwayList{Groups: []wire.GoalPutAwayGroup{}, IsMoreForParents: v.sight.Kept()}
	ordered := make([]*putAwayGroup, 0, len(groups))
	for id, g := range groups {
		if v.sight.Can(true, v.tree.containerChain(id)...) {
			ordered = append(ordered, g)
		}
	}
	slices.SortFunc(ordered, func(a, b *putAwayGroup) int {
		return cmp.Or(b.container.PutAwayOn.Compare(a.container.PutAwayOn), cmp.Compare(b.container.ID, a.container.ID))
	})
	for _, g := range ordered {
		sortEntries(g.entries, func(e putAwayEntry) dates.Date { return e.line.seg.ends })
		lines := make([]*lookbackLine, len(g.entries))
		goals := make([]wire.GoalPutAwayRow, len(g.entries))
		for i := range g.entries {
			lines[i], goals[i] = g.entries[i].line, g.entries[i].row
		}
		c := presentContainer(v, g.container, lookbackRollup(lines))
		out.Groups = append(out.Groups, wire.GoalPutAwayGroup{Container: &c, Goals: goals})
	}
	if len(last) > 0 {
		sortEntries(last, func(e putAwayEntry) dates.Date { return e.on })
		goals := make([]wire.GoalPutAwayRow, len(last))
		for i := range last {
			goals[i] = last[i].row
		}
		out.Groups = append(out.Groups, wire.GoalPutAwayGroup{Goals: goals})
	}
	return &putAwayListOutput{Body: out}, nil
}

type putAwayEntry struct {
	row  wire.GoalPutAwayRow
	line *lookbackLine
	on   dates.Date
}

type putAwayGroup struct {
	container containerRow
	entries   []putAwayEntry
}

// sortEntries puts the newest day first, goal id breaking a tie.
func sortEntries(es []putAwayEntry, day func(putAwayEntry) dates.Date) {
	slices.SortStableFunc(es, func(a, b putAwayEntry) int {
		return cmp.Or(day(b).Compare(day(a)), cmp.Compare(b.row.Goal.ID, a.row.Goal.ID))
	})
}

// wanted keeps a line the list shows: one in a container that is put away or
// under one, or the line of a closed goal whose container is live. An open
// goal in a live container is on the boards, not here.
func (s *Service) wanted(v *view, sg segment) bool {
	if stampedAbove(v.tree, sg.container) != 0 {
		return true
	}
	return !sg.isOld && !sg.goal.ClosedOn.IsZero()
}

// stampedAbove is the nearest container, from this one up, with a put-away
// day of its own; 0 when none.
func stampedAbove(tree containerTree, id int64) int64 {
	path := tree.Path(id)
	for i := len(path) - 1; i >= 0; i-- {
		if !path[i].PutAwayOn.IsZero() {
			return path[i].ID
		}
	}
	return 0
}

// goalsOf is each goal of some segments once.
func goalsOf(segs []segment) []goalRow {
	var out []goalRow
	for i := range segs {
		if !slices.ContainsFunc(out, func(r goalRow) bool { return r.ID == segs[i].goal.ID }) {
			out = append(out, segs[i].goal)
		}
	}
	return out
}

// endedWords says how a closed goal ended: "Reached in October", or "Ended in
// December · 9 of 12" with the weeks, days or months it hit when it was a
// habit.
func endedWords(g *scoredGoal) string {
	r := g.row
	if r.ClosedOn.IsZero() {
		return ""
	}
	switch r.Outcome {
	case outcomeReplaced:
		return "Changed to a new goal in " + r.ClosedOn.Month.String()
	case outcomeReached:
		return "Reached in " + r.ClosedOn.Month.String()
	}
	say := "Ended in " + r.ClosedOn.Month.String()
	if len(g.tracks) == 0 {
		return say
	}
	t := g.tracks[0]
	hits, judged := 0, 0
	for _, st := range score.Within(g.def, t.trk, g.kSteps, t.kEntries, t.revs, t.skips, r.StartOn, r.ClosedOn) {
		hits += st.Hits
		judged += st.Hits + st.Misses
	}
	if judged > 0 {
		say += " · " + strconv.Itoa(hits) + " of " + strconv.Itoa(judged)
	}
	return say
}
