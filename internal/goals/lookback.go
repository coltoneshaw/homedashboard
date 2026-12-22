package goals

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The look-back (02 section 11, 03 sections 2.3 and 15, 07 section 10.1):
// any range of days laid over the container tree. Nothing here is stored. A
// goal is listed where it was on the last day scored, read from its
// container_id revisions, and what happened inside the range comes from
// score.Within, so the same past reads the same later.

// The results a line may carry besides a goal's own outcomes.
const resultGoing = "going"

// segment is one line of the look-back before it is scored: a goal, the
// container it is listed under, and the days it covers.
type segment struct {
	goal      goalRow
	container int64      // where it is listed, before the reader's sight is asked
	begins    dates.Date // the first day of the segment; zero for the goal's own start
	ends      dates.Date // the last day scored
	keptTo    int64      // the container the goal went on in, for a line under a put-away one
	isOld     bool       // the line under a put-away container, for a goal kept going
}

// containerAt is the container a goal was in on a day: its container today,
// then back through each move that took effect after the day.
func containerAt(g goalRow, moves []revisionRow, day dates.Date) int64 {
	c := g.ContainerID
	for i := len(moves) - 1; i >= 0; i-- {
		m := &moves[i]
		if !m.EffectiveOn.After(day) || m.OldContainerID == nil {
			break
		}
		c = *m.OldContainerID
	}
	return c
}

// segmentsOf cuts one goal into the lines it has in from..to. A goal has one,
// under the container it was in on the last day scored. A goal that was kept
// going out of a container that was put away also has one under that
// container for each time, scored as of the day it was put away.
func segmentsOf(g goalRow, moves []revisionRow, tree containerTree, from, to, today dates.Date) []segment {
	end := earliest(to, today)
	if !g.ClosedOn.IsZero() && g.ClosedOn.Before(end) {
		end = g.ClosedOn
	}
	c := containerAt(g, moves, end)
	if p, away := tree.PutAwayOn(c); away && p.Before(end) {
		end = p
	}
	var out []segment
	begins := dates.Date{}
	for i := range moves {
		m := &moves[i]
		if m.OldContainerID == nil || m.NewContainerID == nil {
			continue
		}
		p, away := tree.PutAwayOn(*m.OldContainerID)
		if !away || p != m.EffectiveOn || p.After(today) {
			continue
		}
		if _, _, ok := score.Overlap(later(g.StartOn, begins), p, from, to); ok {
			out = append(out, segment{
				goal: g, container: *m.OldContainerID, begins: begins, ends: p, keptTo: *m.NewContainerID, isOld: true,
			})
		}
		begins = p
	}
	if _, _, ok := score.Overlap(later(g.StartOn, begins), end, from, to); ok {
		out = append(out, segment{goal: g, container: containerAt(g, moves, end), begins: begins, ends: end})
	}
	return out
}

// lookbackLine is a line with what its roll-up counts.
type lookbackLine struct {
	seg    segment
	g      *scoredGoal
	line   wire.GoalLookbackLine
	rolled []rolled
	open   bool
	done   bool
	listed int64 // the container it is listed under, 0 for the top
}

// lookback answers the look-back for a range already read, narrowed to
// rootID and what is under it when that is not 0.
func (s *Service) lookback(ctx context.Context, v *view, from, to dates.Date, rootID int64) (wire.GoalLookback, error) {
	rows, err := listGoalsOverlapping(ctx, s.deps.DB, from, to)
	if err != nil {
		return wire.GoalLookback{}, fmt.Errorf("goals: look-back: %w", err)
	}
	ids := make([]int64, len(rows))
	for i := range rows {
		ids[i] = rows[i].ID
	}
	moves, err := listContainerMoves(ctx, s.deps.DB, ids)
	if err != nil {
		return wire.GoalLookback{}, fmt.Errorf("goals: look-back: %w", err)
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return wire.GoalLookback{}, err
	}
	var segs []segment
	for i := range rows {
		var own []revisionRow
		for j := range moves {
			if moves[j].GoalID == rows[i].ID {
				own = append(own, moves[j])
			}
		}
		segs = append(segs, segmentsOf(rows[i], own, v.tree, from, to, v.today)...)
	}
	if rootID != 0 {
		under := v.tree.Under(rootID)
		segs = slices.DeleteFunc(segs, func(sg segment) bool { return !slices.Contains(under, sg.container) })
	}
	segs = slices.DeleteFunc(segs, func(sg segment) bool {
		return !v.seen(places[sg.goal.ID].SeriesID, sg.goal.ContainerID)
	})

	var keep []goalRow
	for i := range segs {
		if !slices.ContainsFunc(keep, func(r goalRow) bool { return r.ID == segs[i].goal.ID }) {
			keep = append(keep, segs[i].goal)
		}
	}
	loaded, err := s.load(ctx, v, keep, v.today)
	if err != nil {
		return wire.GoalLookback{}, err
	}
	byID := make(map[int64]*scoredGoal, len(loaded))
	for _, g := range loaded {
		byID[g.row.ID] = g
	}

	lines := make([]*lookbackLine, 0, len(segs))
	included := map[int64]bool{} // containers that have a line at any depth
	for i := range segs {
		l := &lookbackLine{seg: segs[i], g: byID[segs[i].goal.ID]}
		l.listed = s.listedUnder(v, segs[i].container)
		path := v.tree.Path(l.listed)
		for i := range path {
			if v.sight.Can(true, v.tree.containerChain(path[i].ID)...) {
				included[path[i].ID] = true
			}
		}
		lines = append(lines, l)
	}
	keptNames := map[int64]string{}
	for _, l := range lines {
		if l.seg.keptTo != 0 && v.sight.Can(true, v.tree.containerChain(l.seg.keptTo)...) {
			c, _ := v.tree.Get(l.seg.keptTo)
			keptNames[l.seg.keptTo] = c.Name
		}
	}
	more := v.sight.Kept()

	for _, l := range lines {
		s.score(v, l, from, to, keptNames)
	}
	out := wire.GoalLookback{
		From: kit.Date(from), To: kit.Date(to),
		Containers: []wire.GoalContainer{}, Lines: []wire.GoalLookbackLine{}, Ranges: []wire.GoalLookbackRange{},
	}
	out.Containers = lookbackContainers(v, lines, included)
	position := map[int64]int{}
	for i := range out.Containers {
		position[out.Containers[i].ID] = i + 1
	}
	slices.SortStableFunc(lines, func(a, b *lookbackLine) int {
		return cmp.Or(cmp.Compare(position[a.listed], position[b.listed]),
			a.g.row.StartOn.Compare(b.g.row.StartOn), cmp.Compare(a.g.row.ID, b.g.row.ID), cmp.Compare(boolInt(b.seg.isOld), boolInt(a.seg.isOld)))
	})
	for _, l := range lines {
		out.Lines = append(out.Lines, l.line)
	}
	if out.Ranges, err = s.lookbackRanges(ctx, v); err != nil {
		return wire.GoalLookback{}, err
	}
	out.IsMoreForParents = more
	return out, nil
}

// boolInt is 1 for true and 0 for false.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// listedUnder is the container a line is listed under: the nearest one, from
// the line's own up, that the reader may see; 0 when there is none.
func (s *Service) listedUnder(v *view, id int64) int64 {
	path := v.tree.Path(id)
	for i := len(path) - 1; i >= 0; i-- {
		if v.sight.Can(true, v.tree.containerChain(path[i].ID)...) {
			return path[i].ID
		}
	}
	return 0
}

// score fills one line: the goal as the reader is sent it, the result, the
// sentences, and each track's standing and what happened inside.
func (s *Service) score(v *view, l *lookbackLine, from, to dates.Date, keptNames map[int64]string) {
	g, sg := l.g, l.seg
	r := g.row
	l.line = wire.GoalLookbackLine{Result: resultGoing, Tracks: make([]wire.GoalLookbackTrack, 0, len(g.tracks))}
	// The goal is sent as it stood on the line's last day, so the same past
	// reads the same later.
	g.asOf = sg.ends
	for _, t := range g.tracks {
		t.facts = score.Score(g.def, t.trk, g.kSteps, t.kEntries, t.revs, t.skips, sg.ends)
	}
	l.line.Goal = presentGoal(v, g, presentOpts{marks: marksOnAList})
	if l.listed != 0 {
		l.line.ContainerID = kit.Ptr(l.listed)
	}
	closedInside := !sg.isOld && !r.ClosedOn.IsZero() && r.ClosedOn.Between(from, to)
	if closedInside {
		l.line.Result = r.Outcome
	}
	if r.StartOn.Before(from) {
		l.line.Since = "Since " + monthYear(r.StartOn)
	}
	if !sg.isOld && (r.ClosedOn.IsZero() || r.ClosedOn.After(to)) {
		l.line.RunsTo = "Still going"
		if !r.DueOn.IsZero() {
			l.line.RunsTo = "Runs to " + monthYear(r.DueOn)
		}
	}
	if sg.isOld {
		if name, ok := keptNames[sg.keptTo]; ok {
			l.line.KeptIn = "Still going in " + name
		}
	}
	l.open = l.line.Result == resultGoing
	l.done = l.open && len(g.tracks) > 0
	first := later(from, sg.begins)
	for _, t := range g.tracks {
		f := t.facts
		l.rolled = append(l.rolled, rolled{facts: f, gentle: isGentle(f, g.def)})
		l.done = l.done && f.ReachedTarget
		stretches := score.Within(g.def, t.trk, g.kSteps, t.kEntries, t.revs, t.skips, first, sg.ends)
		w := wordsFor(g)
		standing, _ := w.standing(f)
		track := wire.GoalLookbackTrack{TrackID: t.row.ID, PersonID: t.row.PersonID, Standing: standing}
		if r.Audience == audienceHousehold {
			track.PersonID = nil
		}
		track.Inside = insideWords(g, t, f, stretches, closedInside, from, to)
		l.line.Tracks = append(l.line.Tracks, track)
	}
}

// insideWords is what happened inside the range, said in the server's words:
// one sentence for each stretch of the track's life, joined, and the way the
// goal ended in front when it ended inside. It counts what was done and
// never what was not.
func insideWords(g *scoredGoal, t *scoredTrack, f score.Facts, stretches []score.Stretch, closed bool, from, to dates.Date) string {
	var parts []string
	if closed {
		switch g.row.Outcome {
		case outcomeReplaced:
			return "Changed to a new goal in " + g.row.ClosedOn.Month.String()
		case outcomeReached:
			parts = append(parts, "Reached in "+g.row.ClosedOn.Month.String())
		default:
			parts = append(parts, "Ended in "+g.row.ClosedOn.Month.String())
		}
	}
	var told []string
	for i := range stretches {
		st := &stretches[i]
		said := stretchWords(g, t, f, st, from, to)
		if said == "" {
			continue
		}
		if len(stretches) > 1 {
			switch {
			case i+1 < len(stretches):
				said = "to " + stretches[i+1].From.Month.String() + ": " + said
			default:
				said = "from " + st.From.Month.String() + ": " + said
			}
		}
		told = append(told, said)
	}
	parts = append(parts, strings.Join(told, " · "))
	return strings.Join(slices.DeleteFunc(parts, func(p string) bool { return p == "" }), " · ")
}

// The outcomes a goal is closed with, as the look-back words them.
const (
	outcomeReplaced = "replaced"
	outcomeReached  = "reached"
)

// stretchWords is one stretch in a sentence, by what the kernel said it was.
func stretchWords(g *scoredGoal, t *scoredTrack, f score.Facts, st *score.Stretch, from, to dates.Date) string {
	w := wordsFor(g)
	unit := ""
	if g.def.Shape != score.ShapeSteps && w.unit != "" {
		unit = " " + w.unit
	}
	when := rangeWords(from, to)
	if st.Family == score.FamilyStandsAlone {
		return habitWords(g, st)
	}
	switch g.def.Shape {
	case score.ShapeTotal:
		say := grouped(f.Done, w.decimals) + unit
		if f.HasTarget {
			say += " of " + grouped(f.Of, w.decimals)
		}
		return say + " so far, " + ofThem(st.Added, w.decimals, when)
	case score.ShapeLevel:
		startAt, endAt := levelOn(t, from.AddDays(-1)), levelOn(t, to)
		if len(t.kEntries) == 0 || endAt == nil {
			return ""
		}
		begin := t.trk.Start
		if startAt != nil {
			begin = *startAt
		}
		return "From " + grouped(begin, w.decimals) + " to " + grouped(*endAt, w.decimals) + unit + " in " + when
	case score.ShapeSteps:
		return grouped(f.Done, 0) + " of " + grouped(f.Of, 0) + " steps, " + ofThem(st.Added, 0, when)
	default: // a date has nothing to add up
		return ""
	}
}

// ofThem is "310 of them in 2027", or "none of them in 2027".
func ofThem(added quantity.Quantity, decimals int, when string) string {
	if added <= 0 {
		return "none of them in " + when
	}
	return grouped(added, decimals) + " of them in " + when
}

// levelOn is the last reading on or before a day, nil when there is none.
func levelOn(t *scoredTrack, day dates.Date) *quantity.Quantity {
	var out *quantity.Quantity
	for i := range t.kEntries {
		if t.kEntries[i].On.After(day) {
			break
		}
		out = &t.kEntries[i].Value
	}
	return out
}

// habitWords says how many windows were hit of those that were judged. A
// window that was skipped or left out is in neither number, and a window that
// was not hit is only ever the difference.
func habitWords(g *scoredGoal, st *score.Stretch) string {
	judged := st.Hits + st.Misses
	if judged == 0 {
		return ""
	}
	say := "Hit " + strconv.Itoa(st.Hits) + " of " + strconv.Itoa(judged) + " " + plural(windowWord(g.def))
	caught, run, best := 0, 0, 0
	for _, m := range st.Marks {
		switch m.Outcome {
		case score.CaughtUp:
			caught++
			run++
		case score.Hit:
			run++
		case score.Missed:
			run = 0
		case score.LeftOut, score.Skipped:
		}
		best = max(best, run)
	}
	if caught > 0 {
		say += ", " + strconv.Itoa(caught) + " of them caught up"
	}
	if best >= 2 {
		say += " · best run " + strconv.Itoa(best) + " " + plural(windowWord(g.def))
	}
	return say
}

// plural is a window word in the plural: "week" to "weeks".
func plural(word string) string {
	if strings.HasSuffix(word, "ch") {
		return word + "es"
	}
	return word + "s"
}

// monthYear is "March 2026".
func monthYear(d dates.Date) string { return d.Month.String() + " " + strconv.Itoa(d.Year) }

// rangeWords names the days a sentence is about: a calendar year by its
// number, a month by its name, anything else by its two ends.
func rangeWords(from, to dates.Date) string {
	switch {
	case from == dates.New(from.Year, 1, 1) && to == dates.New(from.Year, 12, 31):
		return strconv.Itoa(from.Year)
	case from == from.MonthStart() && to == from.MonthEnd():
		return monthYear(from)
	case from.Year == to.Year:
		return strconv.Itoa(from.Day) + " " + from.MonthShort() + " to " + strconv.Itoa(to.Day) + " " + to.MonthShort() + " " + strconv.Itoa(to.Year)
	default:
		return strconv.Itoa(from.Day) + " " + from.MonthShort() + " " + strconv.Itoa(from.Year) + " to " +
			strconv.Itoa(to.Day) + " " + to.MonthShort() + " " + strconv.Itoa(to.Year)
	}
}

// grouped is a value with its decimals and a comma between thousands.
func grouped(q quantity.Quantity, decimals int) string {
	s := q.Format(decimals)
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	whole, frac, _ := strings.Cut(s, ".")
	var b strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if frac != "" {
		b.WriteString("." + frac)
	}
	return sign + b.String()
}

// lookbackContainers is the tree of the look-back: the live containers that
// have a line under them in tree order, then the put-away ones, newest first.
func lookbackContainers(v *view, lines []*lookbackLine, included map[int64]bool) []wire.GoalContainer {
	type listed struct {
		row  containerRow
		on   dates.Date
		away bool
	}
	var all []listed
	ordered := v.tree.Ordered()
	for i := range ordered {
		if !included[ordered[i].ID] {
			continue
		}
		on, away := v.tree.PutAwayOn(ordered[i].ID)
		all = append(all, listed{row: ordered[i], on: on, away: away})
	}
	slices.SortStableFunc(all, func(a, b listed) int {
		switch {
		case a.away != b.away:
			return boolInt(a.away) - boolInt(b.away)
		case a.away:
			return b.on.Compare(a.on)
		default:
			return 0
		}
	})
	out := make([]wire.GoalContainer, 0, len(all))
	for i := range all {
		c := &all[i]
		var under []*lookbackLine
		for _, l := range lines {
			if slices.ContainsFunc(v.tree.Path(l.listed), func(p containerRow) bool { return p.ID == c.row.ID }) {
				under = append(under, l)
			}
		}
		out = append(out, presentContainer(v, c.row, lookbackRollup(under)))
	}
	return out
}

// lookbackRollup counts the tracks of some lines in the chip's words, with
// no part for a goal that is behind: a look-back never dwells on a miss. The
// counts are all there.
func lookbackRollup(lines []*lookbackLine) wire.GoalRollup {
	var tracks []rolled
	open, done := 0, 0
	for _, l := range lines {
		tracks = append(tracks, l.rolled...)
		if l.open {
			open++
		}
		if l.done {
			done++
		}
	}
	r := presentRollup(tracks, open, done)
	r.Parts = slices.DeleteFunc(r.Parts, func(p wire.GoalRollupPart) bool { return p.Tone == toneAlert })
	words := make([]string, len(r.Parts))
	r.Tone = toneQuiet
	for i, p := range r.Parts {
		words[i] = p.Label
		if gravity(p.Tone) > gravity(r.Tone) {
			r.Tone = p.Tone
		}
	}
	r.Label = strings.Join(words, " · ")
	return r
}

// lookbackRanges are the quick picks, worked out on each read.
func (s *Service) lookbackRanges(ctx context.Context, v *view) ([]wire.GoalLookbackRange, error) {
	rows, err := listGoalsOverlapping(ctx, s.deps.DB, dates.New(1, 1, 1), v.today)
	if err != nil {
		return nil, fmt.Errorf("goals: look-back ranges: %w", err)
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return nil, err
	}
	seen := map[int]bool{}
	for i := range rows {
		g := &rows[i]
		if !v.seen(places[g.ID].SeriesID, g.ContainerID) {
			continue
		}
		last := v.today
		if !g.ClosedOn.IsZero() && g.ClosedOn.Before(last) {
			last = g.ClosedOn
		}
		for y := g.StartOn.Year; y <= last.Year; y++ {
			seen[y] = true
		}
	}
	years := make([]int, 0, len(seen))
	for y := range seen {
		years = append(years, y)
	}
	slices.SortFunc(years, func(a, b int) int { return b - a })
	out := []wire.GoalLookbackRange{}
	for _, y := range years {
		pick := wire.GoalLookbackRange{Label: strconv.Itoa(y), From: kit.Date(dates.New(y, 1, 1)), To: kit.Date(dates.New(y, 12, 31))}
		if y == v.today.Year {
			pick.Label, pick.To = "This year", kit.Date(v.today)
		}
		out = append(out, pick)
	}
	var newest dates.Date
	ordered := v.tree.Ordered()
	for i := range ordered {
		c := &ordered[i]
		if !c.PutAwayOn.IsZero() && c.PutAwayOn.After(newest) && v.sight.Can(true, v.tree.containerChain(c.ID)...) {
			newest = c.PutAwayOn
		}
	}
	if !newest.IsZero() && !newest.After(v.today) {
		out = append(out, wire.GoalLookbackRange{
			Label: "Since we last put something away", From: kit.Date(newest), To: kit.Date(v.today),
		})
	}
	for i := range ordered {
		c := &ordered[i]
		if c.StartOn.IsZero() || c.EndOn.IsZero() || !v.sight.Can(true, v.tree.containerChain(c.ID)...) {
			continue
		}
		out = append(out, wire.GoalLookbackRange{
			Label: c.Name, From: kit.Date(c.StartOn), To: kit.Date(c.EndOn), ContainerID: kit.Ptr(c.ID),
		})
	}
	return out, nil
}
