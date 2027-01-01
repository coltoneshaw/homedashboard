package goals

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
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
	reads := readTracks(g, g.asOf != v.today)
	out := wire.Goal{
		ID: r.ID, SeriesID: g.place.SeriesID,
		ContainerPath: v.pathTo(r.ContainerID),
		CreatedAt:     r.CreatedAt.UTC().Format(time.RFC3339),
		Title:         r.Title, ShortTitle: r.ShortTitle, LogLabel: r.LogLabel, IsUnderPlus: r.IsUnderPlus, TypeKey: r.TypeKey,
		Shape: r.Shape, Frame: r.Frame, Rhythm: r.Rhythm, Period: r.Period, Weekdays: r.Weekdays, Aggregate: r.Aggregate,
		IsStepsOrdered: r.StepsOrdered,
		Unit:           wire.GoalUnit{Kind: r.UnitKind, Label: r.UnitLabel, Decimals: r.Decimals, StepMilli: r.StepMilli.Reveal()},
		Audience:       r.Audience, Tracking: r.Tracking,
		OwnerIDs: []int64{}, SupportIDs: []int64{},
		State: stateOf(g, reads), Outcome: r.Outcome, StartOn: kit.Date(r.StartOn), IsCatchUp: r.IsCatchUp,
		Tracks:   make([]wire.GoalTrack, 0, len(g.tracks)),
		Drawings: drawingsOf(g),
		Can:      wire.GoalCan{CanManage: canManage(v.who), CanLogByHand: canLogByHand(g), CanSwitchToHand: canSwitchToHand(v, g), CanSkip: canSkip(v, g)},
	}
	// Its container is named only with a path: a reader who may not see the
	// container is not told its id.
	if len(out.ContainerPath) > 0 {
		out.ContainerID = r.ContainerID
	}
	// A neighbor in the series is named only to a reader who may see it.
	if r.ContinuesGoalID != nil && v.seenGoal(*r.ContinuesGoalID) {
		out.ContinuesGoalID, out.ContinuesKind = r.ContinuesGoalID, r.ContinuesKind
	}
	if g.place.After != 0 && v.seenGoal(g.place.After) {
		out.ContinuedByGoalID = kit.Ptr(g.place.After)
	}
	if g.source != nil {
		out.Source = presentSource(v, g)
	}
	out.OwnerIDs = append(out.OwnerIDs, orderedPeople(v, g, roleOwner)...)
	out.SupportIDs = append(out.SupportIDs, orderedPeople(v, g, roleSupport)...)
	if r.ArchivedAt != nil {
		out.ArchivedAt = kit.Ptr(r.ArchivedAt.UTC().Format(time.RFC3339))
	}
	if on := endedOn(g); !on.IsZero() {
		out.EndedOn = kit.Ptr(kit.Date(on))
	}
	if g.held {
		out.PausedOn, out.PausedByID = kit.Ptr(kit.Date(r.PausedOn)), r.PausedByID
	}
	if !r.DueOn.IsZero() {
		out.DueOn = kit.Ptr(kit.Date(r.DueOn))
		out.DaysLeft = kit.Ptr(score.DaysLeft(r.DueOn, g.asOf))
	}
	for i, t := range g.tracks {
		// A person who is not active is named on no read: their number is
		// left out, as they are from every list of people.
		if t.row.PersonID != nil && !isActive(v.people, *t.row.PersonID) {
			continue
		}
		out.Tracks = append(out.Tracks, presentTrack(v, g, t, reads[i], o))
	}
	return out
}

// roleSupport is a person who backs a goal and has no number on it.
const roleSupport = "support"

// orderedPeople is the active people on a goal in a role who are still on
// it, in family order.
func orderedPeople(v *view, g *scoredGoal, role string) []int64 {
	var out []int64
	for i := range v.people {
		p := &v.people[i]
		if p.Active && slices.ContainsFunc(g.people, func(gp goalPersonRow) bool {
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
		Skips: presentSkips(v, g),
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
		i := slices.IndexFunc(v.people, func(sp store.Person) bool { return sp.ID == p.PersonID })
		if i < 0 || (!v.people[i].Active && p.LeftOn.IsZero()) {
			continue // not active and not yet taken off: named on no read
		}
		out.People = append(out.People, wire.GoalPerson{
			PersonID: p.PersonID, Name: v.people[i].Name, Role: p.Role, Note: p.Note, LeftOn: optDate(p.LeftOn),
		})
	}
	for _, l := range v.links {
		if !v.seenGoal(l.ID) {
			continue
		}
		switch {
		case g.place.Before != 0 && l.ID == g.place.Before:
			out.Before = &wire.GoalNeighbor{ID: l.ID, Title: l.Title, Kind: g.row.ContinuesKind}
		case g.place.After != 0 && l.ID == g.place.After:
			out.After = &wire.GoalNeighbor{ID: l.ID, Title: l.Title, Kind: l.ContinuesKind}
		}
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
func presentTrack(v *view, g *scoredGoal, t *scoredTrack, r reading, o presentOpts) wire.GoalTrack {
	f := r.facts
	w := wordsFor(g)
	w.past = g.asOf != v.today
	ids := logPersonIDs(g.row, t.row, g.people, v.people, g.asOf)
	out := wire.GoalTrack{
		TrackID: t.row.ID, PersonID: t.row.PersonID,
		Health: string(r.health), HealthLabel: r.label, Tone: r.tone,
		HasReachedTarget: f.ReachedTarget,
		Cells:            cellsOf(g, t, f),
		Series:           seriesOfTrack(g, t, f, o),
		Year:             yearIn(g, t, v, o),
		Can:              wire.GoalTrackCan{CanLog: canLogByHand(g) && canLog(v.who, ids), LogPersonIDs: ids},
	}
	if g.row.Audience == audienceHousehold {
		out.PersonID = nil
	}
	out.Standing, out.StandingInWords = w.standing(f, t.trk)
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
	out.Record = recordOf(g, t, f, o.marks)
	if !f.LastOn.IsZero() {
		out.LastOn = kit.Ptr(kit.Date(f.LastOn))
		out.LastLabel = fill(g.typ.Words.Last.InWords, map[string]string{"{ago}": agoWords(f.LastOn, g.asOf)})
	}
	if !judged(g) {
		out.Ask = w.ask(f)
	}
	if out.Ask != nil {
		out.Ask.TodoID = todoIDOfAsk(v, g, t, out.Ask)
	}
	if r.life == lifeOpen && !w.past && !judged(g) {
		out.NextAsk = w.ask(nextWeek(g, t))
	}
	out.Amounts = amountsOf(g, t, f, w)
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
func chip(f score.Facts, d score.Definition, past bool) (label, tone string) {
	window := windowWord(d)
	gentle := isGentle(f, d)
	switch f.Health {
	case score.OnTrack:
		switch {
		case f.Reason == score.ReasonDone:
			return thisDay("Done this "+window, past), toneCalm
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
			return thisDay("Over this "+window, past), toneAttention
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

// streakLabel is a streak in the goal's own window, the whole phrase: "5 week
// streak", "1 day streak". The unit stays singular before "streak". It reads
// "0 week streak" at zero, which the screens never draw.
func streakLabel(n int, d score.Definition) string {
	window := score.RhythmWeek
	if d.Frame == score.FrameRepeating {
		window = score.Rhythm(d.Period)
	}
	var unit string
	switch window {
	case score.RhythmDay:
		unit = "day"
	case score.RhythmMonth:
		unit = "month"
	case score.RhythmYear:
		unit = "year"
	default:
		unit = "week"
	}
	return strconv.Itoa(n) + " " + unit + " streak"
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
	// isMoney is that the unit is money: its sign goes before each number
	// ("$186 of $300"), not after the last as the units of other goals do.
	isMoney bool
	def     score.Definition
	shape   score.Shape
	isTick  bool
	// today is the day the goal is shown as of; a sentence names a day
	// against its year.
	today dates.Date
	// past is that the goal is shown as of a day before the real today.
	past bool
}

// wordsFor is the wording of a goal: its type's templates with its own unit.
func wordsFor(g *scoredGoal) wording {
	w := wording{
		words: g.typ.Words, unit: g.row.UnitLabel, decimals: g.row.Decimals, def: g.def, shape: g.def.Shape, today: g.asOf,
		isMoney: types.UnitKind(g.row.UnitKind) == types.UnitMoney,
		isTick:  g.def.Counting == score.CountDays || g.def.Shape == score.ShapeSteps,
	}
	if w.shape == score.ShapeSteps {
		w.unit, w.decimals = "steps", 0
	}
	return w
}

// amount is a value as a sentence shows it. A whole value shows no decimals
// ("20", "$186"). Money keeps its cents ("$186.50"); any other unit shows the
// decimals the value has, up to the unit's, with no trailing zero: 20.5, 20.25.
func (w wording) amount(q quantity.Quantity) string {
	if q%quantity.Scale == 0 {
		return q.Text(0)
	}
	text := q.Text(w.decimals)
	if !w.isMoney && strings.Contains(text, ".") {
		text = strings.TrimSuffix(strings.TrimRight(text, "0"), ".")
	}
	return text
}

// say fills a template with its values and its unit. Money's sign goes before
// each number and the template's "{unit}" is dropped; any other unit follows
// its number, in the form that agrees with it.
func (w wording) say(template string, values map[string]string, nums map[string]quantity.Quantity) string {
	if !w.isMoney {
		return fill(unitBeside(template, w.unit, nums), values)
	}
	signed := make(map[string]string, len(values))
	for key, value := range values {
		_, isNumber := nums[key]
		if isNumber && value != "" {
			value = w.unit + value
		}
		signed[key] = value
	}
	return fill(strings.ReplaceAll(template, " {unit}", ""), signed)
}

// line fills each form of a line: with the amount, in words, short.
// nums holds the numbers the values were made from, so the unit agrees with
// the one beside it ("1 pull-up of 2").
func (w wording) line(l types.Line, values map[string]string, nums map[string]quantity.Quantity) (amount, inWords, short string) {
	one := func(t string) string {
		return w.say(t, values, nums)
	}
	return one(l.Amount), one(l.InWords), one(l.Short)
}

// standing is where a track stands, in a sentence and in words. A level
// states its reading and its target, never the distance it has covered of
// the distance asked: "4 of 5 pull-ups", or "20 miles, heading to 10" when
// its target is below its start.
func (w wording) standing(f score.Facts, trk score.Track) (amount, inWords string) {
	l := w.words.Standing
	done, of := f.Done, f.Of
	if w.shape == score.ShapeLevel {
		done, of = f.Current, trk.Target
		if isHeadingDown(trk) {
			l = w.words.Heading
		}
	}
	if !f.HasTarget && w.shape != score.ShapeSteps {
		l.Amount = withoutOf(l.Amount)
	}
	amount, inWords, _ = w.line(l, map[string]string{"{done}": w.amount(done), "{of}": w.amount(of)},
		map[string]quantity.Quantity{"{done}": done, "{of}": of})
	return amount, inWords
}

// isHeadingDown reports whether a level's target is below its start.
func isHeadingDown(trk score.Track) bool { return trk.HasTarget && trk.Target < trk.Start }

// beside is the words a big number of a track's reading is drawn with, the
// same reading as its standing line: "of 5 pull-ups", "heading to 10 miles",
// or the unit alone with no target.
func (w wording) beside(current, of quantity.Quantity, hasTarget, headingDown bool) string {
	template := "of {of} {unit}"
	switch {
	case !hasTarget:
		template = "{done} {unit}"
	case headingDown:
		template = "heading to {of} {unit}"
	}
	nums := map[string]quantity.Quantity{"{done}": current, "{of}": of}
	text := w.say(template, map[string]string{"{done}": "", "{of}": w.amount(of)}, nums)
	return strings.TrimSpace(text)
}

// withoutOf takes "of {of}" out of a template, for a track with no target.
func withoutOf(template string) string {
	return strings.Replace(template, " of {of}", "", 1)
}

// pace is what each rhythm should hold, for a goal that adds up, rounded up
// to the goal's step. A goal that
// repeats and is paced item by item (three times a week) is worded by its
// period and what the period holds: "3 times a week", not "1 time a time".
func (w wording) pace(f score.Facts) *wire.GoalPace {
	share, rhythm := f.Share, rhythmWord(w.def.Rhythm)
	if w.def.Frame == score.FrameRepeating && w.def.Rhythm == score.RhythmEach {
		rhythm = windowWord(w.def)
		if f.Running != nil {
			share = f.Running.Of
		}
	}
	// A share is rounded up to the goal's step, so a pace is never "0".
	share = share.CeilTo(w.def.Step)
	text, inWords, short := w.line(w.words.Share, map[string]string{
		"{of}": w.amount(share), "{rhythm}": rhythm,
	}, map[string]quantity.Quantity{"{of}": share})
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
	if w.shape == score.ShapeLevel && r.Done <= 0 {
		// A reading that has not moved, or moved the wrong way, is not
		// "0 miles closer".
		l = w.words.Still
	}
	label, inWords, _ := w.line(l, map[string]string{
		"{done}": w.amount(r.Done), "{of}": w.amount(r.Of), "{rhythm}": word,
	}, map[string]quantity.Quantity{"{done}": r.Done, "{of}": r.Of})
	label, inWords = thisDay(label, w.past), thisDay(inWords, w.past)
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

// thisDay says "today" for a daily window: "1 of 2 times today", not "this
// day". For a goal shown as of a past day it says "that day", which is
// right for any day.
func thisDay(s string, past bool) string {
	if past {
		return strings.ReplaceAll(s, " this day", " that day")
	}
	return strings.ReplaceAll(s, " this day", " today")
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
		"{left}": w.amount(a.Amount), "{by}": a.By.Sentence(w.today),
	}, map[string]quantity.Quantity{"{left}": a.Amount})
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
func recordOf(g *scoredGoal, t *scoredTrack, f score.Facts, n int) *wire.GoalRecord {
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
	for _, st := range score.Within(g.def, t.trk, g.kSteps, t.kEntries, t.kRevs, t.allSkips(), g.row.StartOn, last) {
		marks = append(marks, st.Marks...)
	}
	if len(marks) > n {
		marks = marks[len(marks)-n:]
	}
	return marks
}

// markLabel is a window in words: "Jun 28 to Jul 4". A week whose first and
// last day fall in different months says so.
func markLabel(m score.Mark) string {
	day := dates.Date.Short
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
// that counts days, a step for a list, and nothing for anything else. A goal
// judged as of a day because it is paused or put away shows the window
// holding that day, and the days after it are off: never past, so never drawn
// as a miss. A goal nobody can tick (noCells: ended, gone, closed or archived)
// sends an empty list, for days and for steps alike.
func cellsOf(g *scoredGoal, t *scoredTrack, f score.Facts) []wire.GoalCell {
	cells := []wire.GoalCell{}
	if noCells(g) {
		return cells
	}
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
		from, to, ok := runningDays(g, f)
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
			case day.Before(g.row.StartOn), g.def.Weekdays != 0 && !g.def.Weekdays.Has(day.Weekday()),
				judged(g) && day.After(g.def.ScoreUntil):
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
// for: its period when it repeats (the one holding the day it is judged as
// of, when that is earlier), else its running rhythm. False when there
// is none, or it is longer than a month.
func runningDays(g *scoredGoal, f score.Facts) (from, to dates.Date, ok bool) {
	switch {
	case g.def.Frame == score.FrameRepeating:
		from, to, ok = score.WindowOf(g.def, earliest(g.def.ScoreUntil, g.asOf))
	case f.Running != nil:
		from, to, ok = f.Running.From, f.Running.To, true
	}
	if !ok || to.Sub(from) >= maxCellDays {
		return dates.Date{}, dates.Date{}, false
	}
	return from, to, true
}

// next is the target a change has set that the window under way is not yet
// judged by, in words with the day it starts: "6 miles from next week". Empty
// when no change waits, or the target set is the one in force.
func (w wording) next(g *scoredGoal, t *scoredTrack) string {
	if t.row.TargetMilli == nil {
		return ""
	}
	var on dates.Date
	for _, r := range t.kRevs {
		if r.Field == score.FieldTarget && r.EffectiveOn.After(g.asOf) && (on.IsZero() || r.EffectiveOn.Before(on)) {
			on = r.EffectiveOn
		}
	}
	if on.IsZero() {
		return ""
	}
	to := *t.row.TargetMilli
	text := strings.TrimSpace(w.say("{of} {unit}", map[string]string{"{of}": w.amount(to)}, map[string]quantity.Quantity{"{of}": to}))
	return text + " from " + fromWords(g.def, on, g.asOf)
}

// fromWords is the day a change starts, as it reads after "from": "tomorrow",
// "next week", or the day itself when the goal has no window.
func fromWords(d score.Definition, on, today dates.Date) string {
	if on == today.AddDays(1) {
		return "tomorrow"
	}
	switch window := windowWord(d); window {
	case "week", "month", "quarter", "year":
		return "next " + window
	default:
		return on.Month.String()[:3] + " " + strconv.Itoa(on.Day)
	}
}

// amountsOf is a track's numbers as they stand; nil for a list and a date.
func amountsOf(g *scoredGoal, t *scoredTrack, f score.Facts, w wording) *wire.GoalAmounts {
	switch g.def.Shape {
	case score.ShapeTotal:
		out := &wire.GoalAmounts{CurrentMilli: f.Done.Reveal(), Beside: w.beside(f.Done, f.Of, f.HasTarget, false)}
		if f.HasTarget {
			// The target as it is set now, which a change that has not yet
			// taken effect leaves ahead of what the window under way is judged by.
			out.TargetMilli = kit.Ptr(f.Of.Reveal())
			if t.row.TargetMilli != nil {
				out.TargetMilli = kit.Ptr(t.row.TargetMilli.Reveal())
			}
			out.RemainingMilli = kit.Ptr(max(f.Of-f.Done, 0).Reveal())
			out.Next = w.next(g, t)
		}
		return out
	case score.ShapeLevel:
		out := &wire.GoalAmounts{
			CurrentMilli: f.Current.Reveal(),
			Beside:       w.beside(f.Current, t.trk.Target, f.HasTarget, isHeadingDown(t.trk)),
		}
		if t.row.StartMilli != nil {
			out.StartMilli = kit.Ptr(t.row.StartMilli.Reveal())
		}
		if f.HasTarget && t.row.TargetMilli != nil {
			out.TargetMilli = kit.Ptr(t.row.TargetMilli.Reveal())
			out.RemainingMilli = kit.Ptr(max(f.Of-f.Done, 0).Reveal())
			out.Next = w.next(g, t)
		}
		if t.row.FloorMilli != nil {
			out.FloorMilli = kit.Ptr(t.row.FloorMilli.Reveal())
		}
		return out
	default: // a list and a date have no amounts
		return nil
	}
}

// yearIn is a track's year grid on a read of span year or all.
func yearIn(g *scoredGoal, t *scoredTrack, v *view, o presentOpts) *wire.GoalYear {
	if o.span != spanYear && o.span != spanAll {
		return nil
	}
	return yearOf(g, t, v.today)
}

// seriesOfTrack is a track's history as far as the read asks: the running
// period (a goal's whole life so far when it does not repeat), the 366 days
// up to today, or back through every goal it repeats.
func seriesOfTrack(g *scoredGoal, t *scoredTrack, f score.Facts, o presentOpts) []wire.GoalPoint {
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
	withDue := f.HasDue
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
				due := score.Score(g.def, t.trk, g.kSteps, t.kEntries, t.kRevs, t.allSkips(), day).Due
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

// presentSource says where a goal's numbers come from. The module's
// sentence, where the number is kept up and what was picked go to a parent
// only: each may name a thing of the module's a reader may not see there.
// Anyone else is sent the state, the hand mode and when it was last read.
func presentSource(v *view, g *scoredGoal) *wire.GoalSourceState {
	src := g.source
	out := &wire.GoalSourceState{OfferKey: src.OfferKey, Module: src.Module, State: src.State, Hand: string(types.HandNone)}
	if g.offer != nil {
		out.Hand = g.offer.Hand
	}
	if src.Hand == home.GoalHandBeside {
		out.Hand = home.GoalHandBeside
	}
	if src.LastReadAt != nil {
		out.LastReadAt = kit.Ptr(src.LastReadAt.UTC().Format(time.RFC3339))
	}
	if src.AsOf != nil {
		out.AsOf = kit.Ptr(kit.Date(dates.Of(src.AsOf.In(v.loc))))
	}
	// While it is paused nothing reads the source: the last read's state
	// would no longer be true.
	state, detail := pauseWords(g.pause, src, v.loc)
	if state != "" {
		out.State = state
	}
	if g.unread {
		out.State = sourceUnread
	}
	if !v.who.Parent() {
		return out
	}
	out.Detail = src.StateDetail
	switch lag := lagDays(src, v.loc, v.today); {
	case detail != "":
		out.Detail = detail
	case lag > 0:
		out.Detail = strings.TrimSpace(lagSentence(lag) + " " + src.StateDetail)
	}
	picked := pickedOf(src.Picked)
	if len(picked) > 0 {
		out.Picked = wire.GoalPicked(picked)
	}
	if g.pause == pauseNone && g.offer != nil && g.offer.Open != nil {
		out.OpenLabel, out.OpenURL = g.offer.Open(picked)
	}
	return out
}

// pauseWords is what a reader is sent of a paused source: its state, and a
// parent's sentence. Both are empty for a source that is not paused.
func pauseWords(p sourcePause, src *sourceRow, loc *time.Location) (state, detail string) {
	switch p {
	case pauseOff:
		return sourcePaused, "Its module is switched off. Nothing is read until it is on."
	case pauseStale:
		return sourcePaused, staleSentence(src, loc)
	case pauseRetired:
		return sourceRetired, retiredWords
	case pauseNone:
	}
	return "", ""
}

// presentPickSaid is what a module said of a pick, for the parent who asked.
func presentPickSaid(said pickSaid) wire.GoalSourceCheck {
	out := wire.GoalSourceCheck{State: said.state, Detail: said.detail, OpenLabel: said.openLabel, OpenURL: said.openURL}
	if !said.since.IsZero() {
		out.Since = kit.Ptr(kit.Date(said.since))
	}
	if said.hasSuggest {
		out.SuggestedTargetMilli = kit.Ptr(said.suggest.Reveal())
	}
	return out
}

// entryReader is what presenting entries needs to know about the reader and
// the list: everyone's role, whether the reader is a parent, and which hand
// entries share a day with an entry from the module.
type entryReader struct {
	roles  map[int64]string
	parent bool
	dupes  map[int64]bool
}

// readerOf is the reader of a request, for presenting entries.
func readerOf(v *view) entryReader {
	return entryReader{roles: rolesOf(v), parent: v.who.Parent()}
}

// presentEntry is one entry on the wire. A household entry names nobody;
// who entered an entry is sent only when it is for one parent and the other
// entered it. withGoal adds the goal's id and title, for a list across
// goals.
func presentEntry(e entryRow, g goalRow, r entryReader, withGoal bool) wire.GoalEntry {
	roles := r.roles
	out := wire.GoalEntry{
		ID: e.ID, TrackID: e.TrackID, StepID: e.StepID, On: kit.Date(e.OnDate), ValueMilli: e.ValueMilli.Reveal(),
		PersonID: e.PersonID, Note: e.Note, Detail: e.Detail, Origin: e.Origin, IsVoided: e.VoidedAt != nil,
		EnteredAt:    e.CreatedAt.UTC().Format(time.RFC3339),
		IsSuperseded: e.SupersededByID != nil, IsPossibleDuplicate: r.dupes[e.ID],
	}
	// What a module keeps beside a value it gave is for a parent: it may
	// name more of the module's own things than the reader may see there.
	if len(out.Detail) == 0 || (e.Origin == originSource && !r.parent) {
		out.Detail = []byte(`{}`)
	}
	// A money goal's log shows its amounts to a parent only (owner, q449).
	if r.parent && types.UnitKind(g.UnitKind) == types.UnitMoney {
		w := wording{unit: g.UnitLabel, decimals: g.Decimals, isMoney: true}
		out.Amount = w.unit + w.amount(e.ValueMilli)
	}
	household := g.Audience == audienceHousehold
	if household {
		out.PersonID = nil
	}
	if e.PersonID != nil && e.RecordedByID != nil && *e.PersonID != *e.RecordedByID &&
		roles[*e.PersonID] == auth.RoleParent && roles[*e.RecordedByID] == auth.RoleParent {
		out.EnteredByID = kit.Ptr(*e.RecordedByID)
	}
	if e.VoidedAt != nil && !household {
		out.VoidedByID = e.VoidedByID
	}
	if withGoal {
		out.GoalID, out.GoalTitle = kit.Ptr(g.ID), g.Title
	}
	return out
}

// presentRollup is how tracks stand, in counts and the chip's words (03
// section 15.4): "4 on track · 2 to pick up · 1 behind". To pick up is every
// push, and every behind of a goal that stands alone; behind is only a goal
// that adds up. Nothing is averaged and no amount is added.
func presentRollup(tracks []reading, goalsOpen, goalsDone int) wire.GoalRollup {
	facts := make([]score.Facts, 0, len(tracks))
	pickUp, behind, paused, gone := 0, 0, 0, 0
	for i := range tracks {
		r := &tracks[i]
		if r.gone {
			gone++
			continue
		}
		if r.paused {
			paused++
			continue
		}
		if !r.counted {
			continue
		}
		facts = append(facts, score.Facts{Health: r.health})
		switch {
		case r.health == score.Push, r.health == score.Behind && r.gentle:
			pickUp++
		case r.health == score.Behind:
			behind++
		}
	}
	c := score.Count(facts)
	out := wire.GoalRollup{
		Counts: wire.GoalHealthCounts{OnTrack: c.OnTrack, Push: c.Push, Behind: c.Behind, Over: c.Over, None: c.None},
		Worst:  string(c.Worst), Tone: toneQuiet, Parts: []wire.GoalRollupPart{},
		GoalsOpen: goalsOpen, GoalsDone: goalsDone, Paused: paused, Gone: gone,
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
		Unit:           wire.GoalUnit{Kind: d.UnitKind, Label: d.UnitLabel, LabelOne: d.UnitLabelOne, Decimals: d.Decimals, StepMilli: d.StepMilli},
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

// describeOffered is an offered type for the new-goal form: the type, the
// rhythms its offer narrows it to, and what a parent picks for it.
func describeOffered(t types.Type, o home.GoalOffer) wire.GoalType {
	out := describeType(t)
	if len(o.Rhythms) > 0 {
		out.Rhythms = slices.DeleteFunc(out.Rhythms, func(r string) bool { return !slices.Contains(o.Rhythms, r) })
	}
	out.Module, out.Hand = o.Module, o.Hand
	if o.Goal == home.OutputGoalLocked {
		out.Audience = home.GoalAudienceParents
	}
	out.Fields = make([]wire.GoalTypeField, 0, len(o.Fields))
	for _, f := range o.Fields {
		out.Fields = append(out.Fields, wire.GoalTypeField{
			Key: f.Key, Label: f.Label, Help: f.Help, Kind: f.Kind, IsRequired: f.Required,
		})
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

// endedOn is the day the last owner left a goal with no owner left: the
// latest day any owner came off it. It is zero for a goal that has an owner,
// and for one whose owners are inactive but not yet taken off.
func endedOn(g *scoredGoal) dates.Date {
	var on dates.Date
	if !g.ownerless {
		return on
	}
	for i := range g.people {
		if p := g.people[i]; p.Role == roleOwner && p.LeftOn.After(on) {
			on = p.LeftOn
		}
	}
	return on
}

// retiredWords is a parent's sentence for a goal whose offer no module's
// code has any more (issue 216, comment 8121790035).
const retiredWords = "The number this goal followed is no longer offered, so nothing is read. Log by hand, or end it."

// The words a parent reads about a source whose numbers lag behind
// (home.GoalAnswer.AsOf), from the lead on issue 216 (comment 8124663187).
const (
	// staleWords is said once the goal is paused: the outside system's
	// name and the day its numbers were last current.
	staleWords = "No new numbers from %s since %s, so this goal is paused. It picks up when they come back."
	// lagWords and lagWordsOne are said before that, with the days.
	lagWords    = "Last read %d days ago"
	lagWordsOne = "Last read 1 day ago"
)

// staleSentence is a parent's sentence for a stale source.
func staleSentence(src *sourceRow, loc *time.Location) string {
	return fmt.Sprintf(staleWords, asOfName(src), dates.Of(src.AsOf.In(loc)).Short())
}

// lagSentence says how many days ago a source's numbers were current.
func lagSentence(days int) string {
	if days == 1 {
		return lagWordsOne
	}
	return fmt.Sprintf(lagWords, days)
}

// asOfName is the outside system a source's numbers come from, by the name
// its module gave, else the module's own: its id with a capital, which is
// its title for every module that sets AsOf without a name.
func asOfName(src *sourceRow) string {
	if src.AsOfFrom != "" {
		return src.AsOfFrom
	}
	if src.Module == "" {
		return ""
	}
	return strings.ToUpper(src.Module[:1]) + src.Module[1:]
}

// tapValue is what one tap of a goal's Log button logs: a tick is one, and
// a count is one step of its unit.
func tapValue(g goalRow, t types.Type) int64 {
	if step := g.StepMilli.Reveal(); t.Log == types.LogAmount && step > 0 {
		return step
	}
	return tickMilli
}
