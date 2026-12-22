package goals

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Kernel facts to wire values, for every reader alike: there is one form of
// each wire type and no switch for amounts. This is the only file that
// turns a quantity.Quantity into a number for the wire (Reveal), and the
// only one that words a status. Every sentence that holds an amount is sent
// again in words that hold none, both from the type's Words, because the
// server cannot know whether a screen is hiding its numbers. Nothing here
// scolds (03 section 15).

// The tones a chip is drawn in. They are meanings; the screens map them to
// the design system's tones.
const (
	toneQuiet     = "quiet"
	toneCalm      = "calm"
	toneGood      = "good"
	toneAttention = "attention"
	toneAlert     = "alert"
)

// How many marks a record holds: the newest twelve on a list, the newest 53
// (a year of weeks and one) on one goal.
const (
	marksOnAList  = 12
	marksOnAGoal  = 53
	maxDailyPoint = 400 // past this a series has one point a week
)

// The spans a goal's series can reach (get-goal-series).
const (
	spanPeriod = "period"
	spanYear   = "year"
	spanAll    = "all"
)

// drawRows is the drawing every goal tracked one each may also take: a row
// per person.
const drawRows = "rows"

// presentOpts is what a read asks of the goals it sends.
type presentOpts struct {
	marks   int                   // marksOnAList or marksOnAGoal
	span    string                // how far each track's series reaches
	earlier map[int64]*scoredGoal // the goals each one repeats, for span all
}

// presentGoal is one scored goal on the wire.
func presentGoal(v *view, g *scoredGoal, o presentOpts) wire.Goal {
	r := g.row
	out := wire.Goal{
		ID: r.ID, SeriesID: g.place.SeriesID, ContainerID: r.ContainerID,
		ContainerPath: v.pathTo(r.ContainerID), ContinuesGoalID: r.ContinuesGoalID, ContinuesKind: r.ContinuesKind,
		Title: r.Title, ShortTitle: r.ShortTitle, TypeKey: r.TypeKey,
		Shape: r.Shape, Frame: r.Frame, Rhythm: r.Rhythm, Period: r.Period, Weekdays: r.Weekdays, Aggregate: r.Aggregate,
		IsStepsOrdered: r.StepsOrdered,
		Unit:           wire.GoalUnit{Kind: r.UnitKind, Label: r.UnitLabel, Decimals: r.Decimals, StepMilli: r.StepMilli.Reveal()},
		Audience:       r.Audience, Tracking: r.Tracking,
		OwnerIDs: []int64{}, SupportIDs: []int64{},
		State: stateOf(g), Outcome: r.Outcome, StartOn: kit.Date(r.StartOn), IsCatchUp: r.IsCatchUp,
		Tracks:   make([]wire.GoalTrack, 0, len(g.tracks)),
		Drawings: drawingsOf(g),
		Can:      wire.GoalCan{CanManage: canManage(v.who), CanLogByHand: canLogByHand(r, g.typ)},
	}
	if g.place.After != 0 && neighbourSeen(v, g, g.place.After) {
		out.ContinuedByGoalID = kit.Ptr(g.place.After)
	}
	out.OwnerIDs = append(out.OwnerIDs, orderedPeople(v, g, roleOwner)...)
	out.SupportIDs = append(out.SupportIDs, orderedPeople(v, g, roleSupport)...)
	if r.ArchivedAt != nil {
		out.ArchivedAt = kit.Ptr(r.ArchivedAt.UTC().Format(time.RFC3339))
	}
	if !r.DueOn.IsZero() {
		out.DueOn = kit.Ptr(kit.Date(r.DueOn))
		out.DaysLeft = kit.Ptr(score.DaysLeft(r.DueOn, g.asOf))
	}
	for _, t := range g.tracks {
		out.Tracks = append(out.Tracks, presentTrack(v, g, t, o))
	}
	return out
}

// roleSupport is a person who backs a goal and has no number on it.
const roleSupport = "support"

// orderedPeople is the people on a goal in a role who are still on it, in
// family order.
func orderedPeople(v *view, g *scoredGoal, role string) []int64 {
	var out []int64
	for i := range v.people {
		p := &v.people[i]
		if slices.ContainsFunc(g.people, func(gp goalPersonRow) bool {
			return gp.PersonID == p.ID && gp.Role == role && (gp.LeftOn.IsZero() || gp.LeftOn.After(g.asOf))
		}) {
			out = append(out, p.ID)
		}
	}
	return out
}

// drawingsOf is the ways a tile may draw a goal: its type's, the default
// first, and a row per person for a goal tracked one each.
func drawingsOf(g *scoredGoal) []string {
	out := make([]string, 0, len(g.typ.Drawings)+1)
	for _, d := range g.typ.Drawings {
		out = append(out, string(d))
	}
	if g.row.Tracking == trackingEach {
		out = append(out, drawRows)
	}
	return out
}

// pathTo is the containers from the top down to id, cut to start below the
// nearest container the reader may not see. A goal whose own container is
// hidden has an empty path. No name the reader was not shown is sent.
func (v *view) pathTo(id int64) []wire.GoalContainerRef {
	path := v.tree.Path(id)
	cut := 0
	for i := len(path) - 1; i >= 0; i-- {
		if !v.sight.Can(true, v.tree.containerChain(path[i].ID)...) {
			cut = i + 1
			break
		}
	}
	out := make([]wire.GoalContainerRef, 0, len(path)-cut)
	shown := path[cut:]
	for i := range shown {
		c := &shown[i]
		out = append(out, wire.GoalContainerRef{ID: c.ID, Name: c.Name})
	}
	return out
}

// presentDetail is one goal with everything about it.
func presentDetail(v *view, g *scoredGoal, o presentOpts) wire.GoalDetail {
	out := wire.GoalDetail{
		Goal: presentGoal(v, g, o), Why: g.row.Why,
		Steps: make([]wire.GoalStep, 0, len(g.steps)), People: make([]wire.GoalPerson, 0, len(g.people)),
		Revisions: presentRevisions(g.revRows), Skips: presentSkips(g.skipRows, canManage(v.who)),
	}
	ticked := map[int64]bool{}
	for _, t := range g.tracks {
		for i := range t.entries {
			e := &t.entries[i]
			if e.StepID != nil {
				ticked[*e.StepID] = true
			}
		}
	}
	for i := range g.steps {
		s := &g.steps[i]
		out.Steps = append(out.Steps, wire.GoalStep{
			ID: s.ID, Title: s.Title, SortOrder: s.SortOrder, WeekOf: optDate(s.WeekOf), DueOn: optDate(s.DueOn),
			IsGate: s.IsGate, IsDone: ticked[s.ID],
		})
	}
	for _, p := range g.people {
		out.People = append(out.People, wire.GoalPerson{PersonID: p.PersonID, Role: p.Role, Note: p.Note, LeftOn: optDate(p.LeftOn)})
	}
	for _, l := range v.links {
		// A neighbour in a container the reader may not see is not named: a
		// move of a goal there must not give its title away through the goal
		// it follows or is followed by.
		if !v.seen(g.place.SeriesID, l.ContainerID) {
			continue
		}
		switch {
		case g.place.Before != 0 && l.ID == g.place.Before:
			out.Before = &wire.GoalNeighbour{ID: l.ID, Title: l.Title, Kind: g.row.ContinuesKind}
		case g.place.After != 0 && l.ID == g.place.After:
			out.After = &wire.GoalNeighbour{ID: l.ID, Title: l.Title, Kind: l.ContinuesKind}
		}
	}
	return out
}

// presentRevisions is a goal's dated changes for the screen. A move between
// containers, a change of type and a change of tracking are history only: the
// first would name a container the reader may not see.
func presentRevisions(rows []revisionRow) []wire.GoalRevision {
	out := make([]wire.GoalRevision, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		if !score.Field(r.Field).Valid() {
			continue
		}
		w := wire.GoalRevision{
			ID: r.ID, TrackID: r.TrackID, Field: r.Field, EffectiveOn: kit.Date(r.EffectiveOn), Reason: r.Reason,
			ByID: r.ChangedByID, At: r.CreatedAt.UTC().Format(time.RFC3339),
			OldDate: optDate(r.OldDate), NewDate: optDate(r.NewDate),
			OldText: orNull(r.OldText), NewText: orNull(r.NewText),
		}
		if r.OldMilli != nil {
			w.OldMilli = kit.Ptr(r.OldMilli.Reveal())
		}
		if r.NewMilli != nil {
			w.NewMilli = kit.Ptr(r.NewMilli.Reveal())
		}
		if r.OldMask != 0 {
			w.OldMask = kit.Ptr(r.OldMask)
		}
		if r.NewMask != 0 {
			w.NewMask = kit.Ptr(r.NewMask)
		}
		out = append(out, w)
	}
	return out
}

// presentSkips is a goal's skips and pauses for the screen. A reason on a
// skip is free text a parent typed, so it goes only to a parent (withReason);
// a pause's reason is Goals' own words and goes to everyone.
func presentSkips(rows []skipRow, withReason bool) []wire.GoalSkip {
	out := make([]wire.GoalSkip, 0, len(rows))
	for i := range rows {
		s := &rows[i]
		if s.GoalID == nil {
			continue
		}
		reason := s.Reason
		if s.Kind != "paused" && !withReason {
			reason = ""
		}
		out = append(out, wire.GoalSkip{
			ID: s.ID, GoalID: *s.GoalID, PersonID: s.PersonID, FromOn: kit.Date(s.FromOn), ToOn: kit.Date(s.ToOn),
			Kind: s.Kind, Reason: reason, CreatedByID: s.CreatedByID, CreatedAt: s.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return out
}

// optDate is a day for the wire, or nil for the zero day.
func optDate(d dates.Date) *string {
	if d.IsZero() {
		return nil
	}
	return kit.Ptr(kit.Date(d))
}

// presentTrack is one scored track on the wire.
func presentTrack(v *view, g *scoredGoal, t *scoredTrack, o presentOpts) wire.GoalTrack {
	f := t.facts
	w := wordsFor(g)
	label, tone := chip(f, g.def)
	ids := logPersonIDs(g.row, t.row, g.people, v.people, g.asOf)
	out := wire.GoalTrack{
		TrackID: t.row.ID, PersonID: t.row.PersonID,
		Health: string(f.Health), HealthLabel: label, Tone: tone,
		HasReachedTarget: f.ReachedTarget,
		Cells:            cellsOf(g, t),
		Series:           seriesOfTrack(g, t, o),
		Can:              wire.GoalTrackCan{CanLog: canLogByHand(g.row, g.typ) && canLog(v.who, t.row, ids), LogPersonIDs: ids},
	}
	if g.row.Audience == audienceHousehold {
		out.PersonID = nil
	}
	out.Standing, out.StandingInWords = w.standing(f)
	if f.HasTarget {
		out.Fraction = fraction(f.PerMille)
	}
	if f.HasDue {
		out.DueFraction = fraction(f.DuePerMille)
		out.Pace = w.pace(f)
	}
	if f.Running != nil {
		out.Running = w.running(f)
	}
	if hasStreak(g, f) {
		out.Streak = &wire.GoalStreak{Count: f.Streak.Count, Best: f.Streak.Best, Label: streakLabel(f.Streak.Count, g.def)}
	}
	out.Record = recordOf(g, t, o.marks)
	if !f.LastOn.IsZero() {
		out.LastOn = kit.Ptr(kit.Date(f.LastOn))
		out.LastLabel = fill(g.typ.Words.Last.InWords, map[string]string{"{ago}": agoWords(f.LastOn, g.asOf)})
	}
	if g.row.Outcome == "" {
		out.Ask = w.ask(f)
	}
	out.Amounts = amountsOf(g, t)
	return out
}

// fraction is parts per thousand as a number from 0 to 1.
func fraction(perMille int) *float64 {
	return kit.Ptr(float64(min(max(perMille, 0), 1000)) / 1000)
}

// chip is a status's words and tone, by the rule the goal follows (03
// sections 15.1 and 15.2). A goal that stands alone, and a habit on fixed
// days, lead with the streak: push and behind share the tone attention and
// invite rather than warn. A goal with no status has no chip.
func chip(f score.Facts, d score.Definition) (label, tone string) {
	window := windowWord(d)
	gentle := isGentle(f, d)
	switch f.Health {
	case score.OnTrack:
		switch {
		case f.Reason == score.ReasonDone:
			return "Done this " + window, toneCalm
		case f.Reason == score.ReasonReached && !gentle:
			return "Reached", toneGood
		default:
			return "On track", toneCalm
		}
	case score.Push:
		if gentle {
			return "Pick it back up", toneAttention
		}
		return "Needs a push", toneAttention
	case score.Behind:
		switch {
		case gentle:
			return "Start a new streak", toneAttention
		case f.Reason == score.ReasonOverdue:
			return "Overdue", toneAlert
		case f.Reason == score.ReasonBelowFloor:
			return "Below the floor", toneAlert
		default:
			return "Behind", toneAlert
		}
	case score.Over:
		if f.Reason == score.ReasonCapPassed {
			return "Over this " + window, toneAttention
		}
		return "Over", toneAttention
	case score.NoHealth:
		if f.Reason == score.ReasonNotStarted {
			return "Not started", toneQuiet
		}
		return "", toneQuiet
	default: // a status the kernel does not give has no chip
		return "", toneQuiet
	}
}

// isGentle reports whether a track is worded by 03 section 15.2: a goal
// that stands alone, or a habit on fixed days.
func isGentle(f score.Facts, d score.Definition) bool {
	return f.Family == score.FamilyStandsAlone || d.Weekdays != 0
}

// windowWord is the goal's own window in a word: its period when it
// repeats, the week for a list bound to weeks, its rhythm otherwise.
func windowWord(d score.Definition) string {
	switch {
	case d.Frame == score.FrameRepeating:
		return rhythmWord(score.Rhythm(d.Period))
	case d.WeekBound:
		return rhythmWord(score.RhythmWeek)
	default:
		return rhythmWord(d.Rhythm)
	}
}

// rhythmWord is a rhythm as it reads in a sentence: "this week", "each
// month".
func rhythmWord(r score.Rhythm) string {
	switch r {
	case score.RhythmDay:
		return "day"
	case score.RhythmWeek:
		return "week"
	case score.RhythmMonth:
		return "month"
	case score.RhythmQuarter:
		return "quarter"
	case score.RhythmYear:
		return "year"
	case score.RhythmEach:
		return "time"
	case score.RhythmWhole:
		return "stretch"
	default: // a goal with no rhythm, a date
		return "stretch"
	}
}

// streakLabel is a streak in the goal's own window: "5 wk", "12 days".
func streakLabel(n int, d score.Definition) string {
	window := score.RhythmWeek
	if d.Frame == score.FrameRepeating {
		window = score.Rhythm(d.Period)
	}
	switch window {
	case score.RhythmDay:
		return dates.Count(n, "day", "days")
	case score.RhythmMonth:
		return strconv.Itoa(n) + " mo"
	case score.RhythmYear:
		return strconv.Itoa(n) + " yr"
	default:
		return strconv.Itoa(n) + " wk"
	}
}

// hasStreak reports whether a track has a streak to show (03 section 10): a
// goal that stands alone, a repeating goal, and a total or a level with no
// status. A goal by a date that adds up has none.
func hasStreak(g *scoredGoal, f score.Facts) bool {
	switch {
	case f.Family == score.FamilyStandsAlone, g.def.Frame == score.FrameRepeating:
		return true
	case f.Family == score.FamilyNone:
		return g.def.Shape == score.ShapeTotal || g.def.Shape == score.ShapeLevel
	default:
		return false
	}
}

// wording fills one goal's sentences.
type wording struct {
	words    types.Words
	unit     string
	decimals int
	def      score.Definition
	shape    score.Shape
	isTick   bool
}

// wordsFor is the wording of a goal: its type's templates with its own unit.
func wordsFor(g *scoredGoal) wording {
	w := wording{
		words: g.typ.Words, unit: g.row.UnitLabel, decimals: g.row.Decimals, def: g.def, shape: g.def.Shape,
		isTick: g.def.Counting == score.CountDays || g.def.Shape == score.ShapeSteps,
	}
	if w.shape == score.ShapeSteps {
		w.unit, w.decimals = "", 0
	}
	return w
}

// amount is a value as a sentence shows it.
func (w wording) amount(q quantity.Quantity) string { return q.Format(w.decimals) }

// line fills each form of a line: with the amount, in words, short.
func (w wording) line(l types.Line, values map[string]string) (amount, inWords, short string) {
	values["{unit}"] = w.unit
	return fill(l.Amount, values), fill(l.InWords, values), fill(l.Short, values)
}

// standing is where a track stands, in a sentence and in words.
func (w wording) standing(f score.Facts) (amount, inWords string) {
	l := w.words.Standing
	done := f.Done
	if w.shape == score.ShapeLevel && !f.HasTarget {
		done = f.Current
	}
	if !f.HasTarget && w.shape != score.ShapeSteps {
		l.Amount = withoutOf(l.Amount)
	}
	amount, inWords, _ = w.line(l, map[string]string{"{done}": w.amount(done), "{of}": w.amount(f.Of)})
	return amount, inWords
}

// withoutOf takes "of {of}" out of a template, for a track with no target.
func withoutOf(template string) string {
	return strings.Replace(template, " of {of}", "", 1)
}

// pace is what each rhythm should hold, for a goal that adds up.
func (w wording) pace(f score.Facts) *wire.GoalPace {
	text, inWords, short := w.line(w.words.Share, map[string]string{
		"{of}": w.amount(f.Share), "{rhythm}": rhythmWord(w.def.Rhythm),
	})
	return &wire.GoalPace{
		Text: text, TextInWords: inWords, Short: short,
		ShareMilli: f.Share.Reveal(), DueMilli: f.Due.Reveal(), ShortBy: float64(max(f.ShortPerMille, 0)) / 1000,
	}
}

// running is the rhythm or window that holds today.
func (w wording) running(f score.Facts) *wire.GoalRunning {
	r := f.Running
	l := w.words.Running
	if !f.HasTarget {
		l.Amount = withoutOf(l.Amount)
	}
	word := rhythmWord(w.def.Rhythm)
	if f.Family != score.FamilyAddsUp {
		word = windowWord(w.def)
	}
	label, inWords, _ := w.line(l, map[string]string{
		"{done}": w.amount(r.Done), "{of}": w.amount(r.Of), "{rhythm}": word,
	})
	out := &wire.GoalRunning{
		From: kit.Date(r.From), To: kit.Date(r.To), DoneMilli: r.Done.Reveal(), IsMet: r.Met,
		Label: label, LabelInWords: inWords,
	}
	if f.HasTarget {
		out.OfMilli = kit.Ptr(r.Of.Reveal())
		out.Fraction = fraction(perMille(r.Done, r.Of))
	}
	if w.def.Direction == score.AtMost {
		out.LeftMilli = kit.Ptr(r.Left.Reveal())
	}
	return out
}

// perMille is done over of in parts per thousand, held at 1000.
func perMille(done, of quantity.Quantity) int {
	if of <= 0 || done <= 0 {
		return 0
	}
	return int(min(quantity.MulDiv(done, 1000, int64(of)), 1000))
}

// ask is the next thing to do, or nil when there is nothing to ask: no ask,
// or one for nothing.
func (w wording) ask(f score.Facts) *wire.GoalAsk {
	a := f.Ask
	if a == nil || (a.StepID == 0 && a.Amount <= 0) {
		return nil
	}
	text, inWords, short := w.line(w.words.Ask, map[string]string{
		"{left}": w.amount(a.Amount), "{by}": dayWords(a.By),
	})
	out := &wire.GoalAsk{Text: text, TextInWords: inWords, Short: short, By: kit.Date(a.By), IsTickable: w.isTick}
	if a.StepID != 0 {
		out.StepID = kit.Ptr(a.StepID)
	} else {
		out.AmountMilli = kit.Ptr(a.Amount.Reveal())
	}
	return out
}

// fill puts each value in its placeholder, then closes the gap an empty
// value leaves.
func fill(template string, values map[string]string) string {
	pairs := make([]string, 0, 2*len(values))
	for k, v := range values {
		pairs = append(pairs, k, v)
	}
	return strings.Join(strings.Fields(strings.NewReplacer(pairs...).Replace(template)), " ")
}

// dayWords is a day as a sentence names it: "Sun 20 Dec".
func dayWords(d dates.Date) string {
	return d.WeekdayShort() + " " + strconv.Itoa(d.Day) + " " + d.MonthShort()
}

// agoWords is how long ago a day was: "earlier today", "yesterday", "3
// days ago".
func agoWords(day, today dates.Date) string {
	switch n := today.Sub(day); {
	case n <= 0:
		return "earlier today"
	case n == 1:
		return "yesterday"
	default:
		return strconv.Itoa(n) + " days ago"
	}
}

// recordOf is a track's finished windows, oldest first: the newest twelve
// on a list (the kernel's record), the newest 53 on one goal (from Within).
// The twelve are the last twelve of the 53. Nil when there are none.
func recordOf(g *scoredGoal, t *scoredTrack, n int) *wire.GoalRecord {
	f := t.facts
	marks := f.Record
	if n > marksOnAList {
		marks = longRecord(g, t, n)
	}
	if len(marks) == 0 {
		return nil
	}
	out := &wire.GoalRecord{Marks: make([]wire.GoalMark, 0, len(marks))}
	for _, m := range marks {
		out.Marks = append(out.Marks, wire.GoalMark{
			From: kit.Date(m.From), To: kit.Date(m.To), Outcome: string(m.Outcome), Label: markLabel(m),
		})
	}
	switch {
	case f.MissedLast:
		out.NewWindowLabel = "A new " + windowWord(g.def)
	case marks[len(marks)-1].Outcome == score.CaughtUp:
		out.NewWindowLabel = "Caught up"
	}
	if c := f.CatchUp; c != nil {
		out.CatchUp = &wire.GoalCatchUp{ShortMilli: c.Short.Reveal(), NeedMilli: c.Need.Reveal(), By: kit.Date(c.By)}
	}
	return out
}

// longRecord is the newest n finished windows of a track as of the day it
// is scored for: every window that ended before that day.
func longRecord(g *scoredGoal, t *scoredTrack, n int) []score.Mark {
	last := g.asOf.AddDays(-1)
	if last.Before(g.row.StartOn) {
		return nil
	}
	var marks []score.Mark
	for _, st := range score.Within(g.def, t.trk, g.kSteps, t.kEntries, t.revs, t.skips, g.row.StartOn, last) {
		marks = append(marks, st.Marks...)
	}
	if len(marks) > n {
		marks = marks[len(marks)-n:]
	}
	return marks
}

// markLabel is a window in words: "28 Jun to 4 Jul". A week whose first and
// last day fall in different months says so.
func markLabel(m score.Mark) string {
	day := func(d dates.Date) string { return strconv.Itoa(d.Day) + " " + d.MonthShort() }
	if m.From == m.To {
		return day(m.From)
	}
	label := day(m.From) + " to " + day(m.To)
	if m.To.Sub(m.From) == 6 && m.From.Month != m.To.Month {
		label += " · spans two months"
	}
	return label
}

// cellsOf is what a tile can tick: a day of the running window for a goal
// that counts days, a step for a list, and nothing for anything else.
func cellsOf(g *scoredGoal, t *scoredTrack) []wire.GoalCell {
	cells := []wire.GoalCell{}
	switch {
	case g.def.Shape == score.ShapeSteps:
		ticks := map[int64]int64{}
		for i := range t.entries {
			e := &t.entries[i]
			if e.StepID != nil {
				ticks[*e.StepID] = e.ID
			}
		}
		for i := range g.steps {
			s := &g.steps[i]
			c := wire.GoalCell{StepID: kit.Ptr(s.ID), State: "open", Label: s.Title}
			if id, ok := ticks[s.ID]; ok {
				c.State, c.EntryID = "done", kit.Ptr(id)
			}
			cells = append(cells, c)
		}
	case g.def.Shape == score.ShapeTotal && g.def.Counting == score.CountDays:
		from, to, ok := runningDays(g, t.facts)
		if !ok {
			return cells
		}
		ticks := map[dates.Date]int64{}
		for i := range t.entries {
			e := &t.entries[i]
			if _, done := ticks[e.OnDate]; !done {
				ticks[e.OnDate] = e.ID
			}
		}
		for day := from; !day.After(to); day = day.AddDays(1) {
			c := wire.GoalCell{On: kit.Date(day), Label: day.WeekdayShort()}
			id, done := ticks[day]
			switch {
			case done:
				c.State, c.EntryID = "done", kit.Ptr(id)
			case day.Before(g.row.StartOn), g.def.Weekdays != 0 && !g.def.Weekdays.Has(day.Weekday()):
				c.State = "off"
			case day.Before(g.asOf):
				c.State = "past"
			default:
				c.State = "open"
			}
			cells = append(cells, c)
		}
	}
	return cells
}

// maxCellDays is the longest running window drawn as a cell per day.
const maxCellDays = 31

// runningDays is the window a goal that counts days shows a cell per day
// for: its period when it repeats, else its running rhythm. False when there
// is none, or it is longer than a month.
func runningDays(g *scoredGoal, f score.Facts) (from, to dates.Date, ok bool) {
	switch {
	case g.def.Frame == score.FrameRepeating:
		from, to, ok = score.WindowOf(g.def, g.asOf)
	case f.Running != nil:
		from, to, ok = f.Running.From, f.Running.To, true
	}
	if !ok || to.Sub(from) >= maxCellDays {
		return dates.Date{}, dates.Date{}, false
	}
	return from, to, true
}

// amountsOf is a track's numbers as they stand; nil for a list and a date.
func amountsOf(g *scoredGoal, t *scoredTrack) *wire.GoalAmounts {
	f := t.facts
	switch g.def.Shape {
	case score.ShapeTotal:
		out := &wire.GoalAmounts{CurrentMilli: f.Done.Reveal()}
		if f.HasTarget {
			out.TargetMilli = kit.Ptr(f.Of.Reveal())
			out.RemainingMilli = kit.Ptr(max(f.Of-f.Done, 0).Reveal())
		}
		return out
	case score.ShapeLevel:
		out := &wire.GoalAmounts{CurrentMilli: f.Current.Reveal()}
		if t.row.StartMilli != nil {
			out.StartMilli = kit.Ptr(t.row.StartMilli.Reveal())
		}
		if f.HasTarget && t.row.TargetMilli != nil {
			out.TargetMilli = kit.Ptr(t.row.TargetMilli.Reveal())
			out.RemainingMilli = kit.Ptr(max(f.Of-f.Done, 0).Reveal())
		}
		if t.row.FloorMilli != nil {
			out.FloorMilli = kit.Ptr(t.row.FloorMilli.Reveal())
		}
		return out
	default: // a list and a date have no amounts
		return nil
	}
}

// seriesOfTrack is a track's history as far as the read asks: the running
// period (a goal's whole life so far when it does not repeat), the 366 days
// up to today, or back through every goal it repeats.
func seriesOfTrack(g *scoredGoal, t *scoredTrack, o presentOpts) []wire.GoalPoint {
	if g.def.Shape != score.ShapeTotal && g.def.Shape != score.ShapeLevel {
		return []wire.GoalPoint{}
	}
	to := g.asOf
	from := g.row.StartOn
	switch o.span {
	case spanYear:
		from = later(to.AddDays(-365), g.row.StartOn)
	case spanAll:
	default:
		if g.def.Frame == score.FrameRepeating {
			if start, _, ok := score.WindowOf(g.def, to); ok {
				from = later(start, g.row.StartOn)
			}
		}
	}
	withDue := t.facts.HasDue
	var out []wire.GoalPoint
	if o.span == spanAll {
		for _, prev := range repeatChain(g, o.earlier) {
			if pt := prev.track(t.row.PersonID); pt != nil {
				out = append(out, pointsOf(prev, pt, prev.row.StartOn, lastDayOf(prev.def, to.AddDays(1)), false)...)
			}
		}
	}
	out = append(out, pointsOf(g, t, from, to, withDue)...)
	return thin(out)
}

// later is the later of two days.
func later(a, b dates.Date) dates.Date {
	if a.After(b) {
		return a
	}
	return b
}

// repeatChain is the goals g repeats, oldest first, back through "do again"
// links and never through a replacement.
func repeatChain(g *scoredGoal, earlier map[int64]*scoredGoal) []*scoredGoal {
	var out []*scoredGoal
	cur := g
	for range len(earlier) {
		if cur.row.ContinuesKind != kindRepeat || cur.row.ContinuesGoalID == nil {
			break
		}
		prev, ok := earlier[*cur.row.ContinuesGoalID]
		if !ok {
			break
		}
		out = append(out, prev)
		cur = prev
	}
	slices.Reverse(out)
	return out
}

// pointsOf is one point per day with an entry, from..to, oldest first.
func pointsOf(g *scoredGoal, t *scoredTrack, from, to dates.Date, withDue bool) []wire.GoalPoint {
	var out []wire.GoalPoint
	for i := 0; i < len(t.kEntries); {
		day := t.kEntries[i].On
		j := i
		for j < len(t.kEntries) && t.kEntries[j].On == day {
			j++
		}
		if day.Between(from, to) {
			value := valueOn(g, t, day, j)
			p := wire.GoalPoint{On: kit.Date(day), ValueMilli: value.Reveal()}
			if t.trk.HasTarget {
				p.Fraction = fraction(pointPerMille(g, t, value))
			}
			if withDue {
				due := score.Score(g.def, t.trk, g.kSteps, t.kEntries, t.revs, t.skips, day).Due
				p.DueMilli = kit.Ptr(due.Reveal())
			}
			out = append(out, p)
		}
		i = j
	}
	return out
}

// valueOn is a track's value on a day that has an entry: for a total,
// everything counted in its window up to the day (its period when it
// repeats, its life otherwise); for a level, the reading that day. upTo is
// the index just past the day's last entry.
func valueOn(g *scoredGoal, t *scoredTrack, day dates.Date, upTo int) quantity.Quantity {
	if g.def.Shape == score.ShapeLevel {
		return t.kEntries[upTo-1].Value
	}
	from := g.row.StartOn
	if g.def.Frame == score.FrameRepeating {
		if start, _, ok := score.WindowOf(g.def, day); ok {
			from = later(start, from)
		}
	}
	var sum quantity.Quantity
	var last dates.Date
	for _, e := range t.kEntries[:upTo] {
		if e.On.Before(from) {
			continue
		}
		switch {
		case g.def.Counting != score.CountDays:
			sum += e.Value
		case e.On != last:
			sum += quantity.Scale
		}
		last = e.On
	}
	return sum
}

// pointPerMille is a point's value against the target: a total's share of
// its target, or how far a level has moved from its start toward it.
func pointPerMille(g *scoredGoal, t *scoredTrack, value quantity.Quantity) int {
	if g.def.Shape != score.ShapeLevel {
		return perMille(value, t.trk.Target)
	}
	distance, moved := t.trk.Target-t.trk.Start, value-t.trk.Start
	if distance < 0 {
		distance, moved = -distance, -moved
	}
	return perMille(moved, distance)
}

// thin keeps a series at one point a day up to maxDailyPoint points, and
// past that one a week: the first of each week, and the newest.
func thin(points []wire.GoalPoint) []wire.GoalPoint {
	if len(points) <= maxDailyPoint {
		if points == nil {
			return []wire.GoalPoint{}
		}
		return points
	}
	out := make([]wire.GoalPoint, 0, len(points)/7+2)
	var week dates.Date
	for _, p := range points {
		monday := dates.MustParse(p.On).Monday()
		if monday != week {
			out = append(out, p)
			week = monday
		}
	}
	if newest := points[len(points)-1]; out[len(out)-1].On != newest.On {
		out = append(out, newest)
	}
	return out
}

// presentEntry is one entry on the wire. A household entry names nobody;
// who entered an entry is sent only when it is for one parent and the other
// entered it. withGoal adds the goal's id and title, for a list across
// goals. CanChange says whether who may edit or remove it now.
func presentEntry(who auth.Principal, e entryRow, g goalRow, roles map[int64]string, isEdited, withGoal bool) wire.GoalEntry {
	out := wire.GoalEntry{
		ID: e.ID, TrackID: e.TrackID, StepID: e.StepID, On: kit.Date(e.OnDate), ValueMilli: e.ValueMilli.Reveal(),
		PersonID: e.PersonID, Note: e.Note, Detail: e.Detail, Origin: e.Origin, IsVoided: e.VoidedAt != nil,
		IsEdited: isEdited, CanChange: canChange(who, e) && e.VoidedAt == nil && !isClosed(g),
	}
	if len(out.Detail) == 0 {
		out.Detail = []byte(`{}`)
	}
	if g.Audience == audienceHousehold {
		out.PersonID = nil
	}
	if e.PersonID != nil && e.RecordedByID != nil && *e.PersonID != *e.RecordedByID &&
		roles[*e.PersonID] == auth.RoleParent && roles[*e.RecordedByID] == auth.RoleParent {
		out.EnteredByID = kit.Ptr(*e.RecordedByID)
	}
	if withGoal {
		out.GoalID, out.GoalTitle = kit.Ptr(g.ID), g.Title
	}
	return out
}

// rolled is one track as a roll-up counts it: its facts, and whether it is
// worded as a goal that stands alone.
type rolled struct {
	facts  score.Facts
	gentle bool
}

// rolledOf is every track of the goals, for a roll-up.
func rolledOf(goals []*scoredGoal) []rolled {
	var out []rolled
	for _, g := range goals {
		for _, t := range g.tracks {
			out = append(out, rolled{facts: t.facts, gentle: isGentle(t.facts, g.def)})
		}
	}
	return out
}

// presentRollup is how tracks stand, in counts and the chip's words (03
// section 15.4): "4 on track · 2 to pick up · 1 behind". To pick up is every
// push, and every behind of a goal that stands alone; behind is only a goal
// that adds up. Nothing is averaged and no amount is added.
func presentRollup(tracks []rolled, goalsOpen, goalsDone int) wire.GoalRollup {
	facts := make([]score.Facts, len(tracks))
	pickUp, behind := 0, 0
	for i := range tracks {
		r := &tracks[i]
		facts[i] = r.facts
		switch {
		case r.facts.Health == score.Push, r.facts.Health == score.Behind && r.gentle:
			pickUp++
		case r.facts.Health == score.Behind:
			behind++
		}
	}
	c := score.Count(facts)
	out := wire.GoalRollup{
		Counts: wire.GoalHealthCounts{OnTrack: c.OnTrack, Push: c.Push, Behind: c.Behind, Over: c.Over, None: c.None},
		Worst:  string(c.Worst), Tone: toneQuiet, Parts: []wire.GoalRollupPart{},
		GoalsOpen: goalsOpen, GoalsDone: goalsDone,
	}
	parts := []wire.GoalRollupPart{
		{Tone: toneCalm, Count: c.OnTrack, Label: "on track"},
		{Tone: toneAttention, Count: pickUp, Label: "to pick up"},
		{Tone: toneAlert, Count: behind, Label: "behind"},
		{Tone: toneAttention, Count: c.Over, Label: "over"},
	}
	words := []string{}
	for _, p := range parts {
		if p.Count == 0 {
			continue
		}
		p.Label = strconv.Itoa(p.Count) + " " + p.Label
		out.Parts = append(out.Parts, p)
		words = append(words, p.Label)
		if gravity(p.Tone) > gravity(out.Tone) {
			out.Tone = p.Tone
		}
	}
	out.Label = strings.Join(words, " · ")
	return out
}

// gravity orders the tones from quiet to alert.
func gravity(tone string) int {
	return slices.Index([]string{toneQuiet, toneCalm, toneGood, toneAttention, toneAlert}, tone)
}

// describeType is one type as the new-goal form reads it.
func describeType(t types.Type) wire.GoalType {
	d := types.Describe(t)
	out := wire.GoalType{
		Key: d.Key, Label: d.Label, Blurb: d.Blurb, Shape: d.Shape, Direction: d.Direction, Aggregate: d.Aggregate,
		Unit:           wire.GoalUnit{Kind: d.UnitKind, Label: d.UnitLabel, Decimals: d.Decimals, StepMilli: d.StepMilli},
		Frames:         orEmpty(d.Frames),
		Periods:        orEmpty(d.Periods),
		Rhythms:        rhythmsOf(t),
		QuickAddsMilli: d.QuickAddsMilli,
		Drawings:       orEmpty(d.Drawings),
		CanCatchUp:     d.IsCatchUpAllowed,
	}
	if out.QuickAddsMilli == nil {
		out.QuickAddsMilli = []int64{}
	}
	return out
}

// orEmpty is a list that is never null on the wire.
func orEmpty(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

// rhythmsOf is every rhythm a goal of the type can be paced by, shortest
// first: none for a date, item by item for a list, and otherwise what its
// frames can hold (02 section 5.3): any for a goal by a date or a year, item
// by item or not paced for an open one, and nothing longer than its period
// for a repeating one.
func rhythmsOf(t types.Type) []string {
	all := []score.Rhythm{
		score.RhythmEach, score.RhythmDay, score.RhythmWeek, score.RhythmMonth,
		score.RhythmQuarter, score.RhythmYear, score.RhythmWhole,
	}
	allowed := map[score.Rhythm]bool{}
	switch t.Shape {
	case score.ShapeDate:
	case score.ShapeSteps:
		allowed[score.RhythmEach] = true
	default:
		for _, f := range t.Frames {
			switch f {
			case score.FrameByDate, score.FrameYear:
				for _, r := range all {
					allowed[r] = true
				}
			case score.FrameOpen:
				allowed[score.RhythmEach], allowed[score.RhythmWhole] = true, true
			case score.FrameRepeating:
				allowed[score.RhythmEach] = true
				for _, p := range types.Describe(t).Periods {
					for _, r := range all[1:6] {
						allowed[r] = allowed[r] || slices.Index(all, r) <= slices.Index(all, score.Rhythm(p))
					}
				}
			}
		}
	}
	out := []string{}
	for _, r := range all {
		if allowed[r] {
			out = append(out, string(r))
		}
	}
	return out
}

// presentEntryEdit is one row of an entry's record on the wire.
func presentEntryEdit(r entryEditRow) wire.GoalEntryEdit {
	out := wire.GoalEntryEdit{At: r.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"), ByID: r.ChangedByID}
	switch r.Action {
	case actionEdit:
		out.Kind = "changed"
		out.OldOn, out.NewOn = optDate(r.OldOnDate), optDate(r.NewOnDate)
		if r.OldValueMilli != nil {
			out.OldValueMilli = kit.Ptr(r.OldValueMilli.Reveal())
		}
		if r.NewValueMilli != nil {
			out.NewValueMilli = kit.Ptr(r.NewValueMilli.Reveal())
		}
		out.OldNote, out.NewNote = r.OldNote, r.NewNote
		out.OldDetail, out.NewDetail = r.OldDetail, r.NewDetail
	case actionRemove:
		out.Kind = "removed"
	case "restore":
		out.Kind = "restored"
	default:
		out.Kind = "superseded"
	}
	return out
}

// neighbourSeen reports whether the reader may see the goal next to g in its
// series.
func neighbourSeen(v *view, g *scoredGoal, id int64) bool {
	for _, l := range v.links {
		if l.ID == id {
			return v.seen(g.place.SeriesID, l.ContainerID)
		}
	}
	return false
}
