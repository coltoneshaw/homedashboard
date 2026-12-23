package types

import (
	"errors"
	"fmt"
	"regexp"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/goals/score"
)

// Registry is every goal type the server knows: the built-in ones and the
// ones modules offered.
type Registry struct {
	types []Type // built-ins, then extras, in picker order
}

// builtIns is the five built-in types in picker order, each a fresh copy.
func builtIns() []Type {
	return []Type{clone(countType), clone(habitType), clone(measureType), clone(checklistType), clone(countdownType)}
}

// NewRegistry is the built-in types, then extra, in picker order. It fails
// when a key is malformed or listed twice, or a type is not well formed.
func NewRegistry(extra ...Type) (*Registry, error) {
	all := builtIns()
	for i := range extra {
		all = append(all, clone(extra[i]))
	}
	seen := make(map[string]bool, len(all))
	for i := range all {
		t := &all[i]
		if seen[t.Key] {
			return nil, fmt.Errorf("types: the key %q is listed twice", t.Key)
		}
		seen[t.Key] = true
		if i >= len(all)-len(extra) && !isOffered(t.Key) {
			return nil, fmt.Errorf("types: the extra type %q needs a key of two parts joined by a dot", t.Key)
		}
		if err := WellFormed(*t); err != nil {
			return nil, err
		}
	}
	return &Registry{types: all}, nil
}

// All is every type in picker order. It is a copy: changing it changes
// nothing in the registry.
func (r *Registry) All() []Type {
	out := make([]Type, 0, len(r.types))
	for i := range r.types {
		out = append(out, clone(r.types[i]))
	}
	return out
}

// Get is the type with the key, and whether there is one.
func (r *Registry) Get(key string) (Type, bool) {
	for i := range r.types {
		if r.types[i].Key == key {
			return clone(r.types[i]), true
		}
	}
	return Type{}, false
}

// For is the type a goal is drawn and logged with: its own when the key is
// known and of the goal's shape, and the generic type of its shape when it is
// not. A goal whose type has gone still draws and logs.
func (r *Registry) For(key string, shape score.Shape) Type {
	if t, ok := r.Get(key); ok && t.Shape == shape {
		return t
	}
	return Generic(shape)
}

// Generic is the built-in type a shape falls back to: count for a total,
// measure for a level, checklist for steps and countdown for a date.
func Generic(shape score.Shape) Type {
	switch shape {
	case score.ShapeLevel:
		return clone(measureType)
	case score.ShapeSteps:
		return clone(checklistType)
	case score.ShapeDate:
		return clone(countdownType)
	case score.ShapeTotal:
		return clone(countType)
	default: // an unknown shape is drawn as the commonest goal there is
		return clone(countType)
	}
}

// keyPattern is a type key: one or two parts of lower-case words. Its first
// group is the module's id when there are two.
var keyPattern = regexp.MustCompile(`^([a-z][a-z0-9_]{1,30})(\.[a-z][a-z0-9_]{1,30})?$`)

// isOffered reports whether a well-formed key has two parts.
func isOffered(key string) bool {
	m := keyPattern.FindStringSubmatch(key)
	return len(m) == 3 && m[2] != ""
}

// placeholder finds every {word} in a template, and known is the words a
// template may use.
var (
	placeholder = regexp.MustCompile(`\{[^{}]*\}`)
	known       = []string{"{done}", "{of}", "{unit}", "{rhythm}", "{left}", "{by}", "{ago}"}
)

// The board sizes a type may start at.
var sizes = []string{Size1x1, Size2x1, Size1x2, Size2x2}

// WellFormed reports the first thing wrong with one type: its key, what its
// shape allows, its unit and log control, its words, and the fields only an
// offered type may fill. NewRegistry calls it for every type it holds.
func WellFormed(t Type) error {
	checks := []func(Type) error{
		wellKeyed, wellFramed, wellCounted, wellUnit, wellDrawn, wellWorded, wellOffered,
	}
	for _, check := range checks {
		if err := check(t); err != nil {
			return fmt.Errorf("types: %q: %w", t.Key, err)
		}
	}
	if err := CanBecome(t, t, ownDefinition(t)); err != nil {
		return fmt.Errorf("types: %q cannot stay itself: %w", t.Key, err)
	}
	return nil
}

// wellKeyed checks the key's form, and that an offered key starts with the
// module that offered it.
func wellKeyed(t Type) error {
	m := keyPattern.FindStringSubmatch(t.Key)
	switch {
	case m == nil:
		return errors.New("the key is not one or two parts of lower-case letters, digits and underscores")
	case m[2] == "" && (t.Module != "" || t.Hand != ""):
		return errors.New("a built-in type names no module and no hand mode")
	case m[2] != "" && m[1] != t.Module:
		return fmt.Errorf("the key's first part is not its module %q", t.Module)
	}
	return nil
}

// wellFramed checks the frames, periods, weekdays and suggested rhythm
// against what the shape allows.
func wellFramed(t Type) error {
	if !t.Shape.Valid() {
		return fmt.Errorf("unknown shape %q", string(t.Shape))
	}
	if len(t.Frames) == 0 {
		return errors.New("it offers no time frame")
	}
	for _, f := range t.Frames {
		if !slices.Contains(framesOf(t.Shape), f) {
			return fmt.Errorf("a %s goal cannot be over the frame %q", t.Shape, string(f))
		}
	}
	repeats := slices.Contains(t.Frames, score.FrameRepeating)
	for _, p := range t.Periods {
		if p == score.PeriodNone || !p.Valid() {
			return fmt.Errorf("unknown period %q", string(p))
		}
	}
	switch {
	case len(t.Periods) > 0 && !repeats:
		return errors.New("periods are offered only with the repeating frame")
	case t.Weekdays && !repeats:
		return errors.New("fixed weekdays are offered only with the repeating frame")
	case t.SuggestRhythm != "" && !holdsSomewhere(t, t.SuggestRhythm):
		return fmt.Errorf("none of its frames can hold the rhythm %q", string(t.SuggestRhythm))
	}
	return nil
}

// wellCounted checks what is pinned, the counting and the log control.
func wellCounted(t Type) error {
	f := t.Fixed
	switch {
	case f.Direction != nil && (t.Shape != score.ShapeTotal || !f.Direction.Valid()):
		return errors.New("only a total pins a direction, and only to at least or at most")
	case f.Aggregate != nil && (t.Shape != score.ShapeLevel || !f.Aggregate.Valid()):
		return errors.New("only a level pins an aggregate, and only to latest or best")
	case f.StepsOrdered != nil && t.Shape != score.ShapeSteps:
		return errors.New("only a list of steps pins their order")
	case (t.Counting != "") != (t.Shape == score.ShapeTotal):
		return errors.New("counting is set exactly when the shape is a total")
	case t.Counting != "" && !t.Counting.Valid():
		return fmt.Errorf("unknown counting %q", string(t.Counting))
	case !slices.Contains(logsOf(t.Shape), t.Log):
		return fmt.Errorf("a %s goal is not logged with %q", t.Shape, string(t.Log))
	case (t.Log == LogTick) != (t.Counting == score.CountDays):
		return errors.New("a goal is logged by ticks exactly when it counts days")
	case t.CatchUp && !catchable(t):
		return errors.New("only a total to reach that counts a sum may be caught up")
	}
	for _, q := range t.QuickAdds {
		if q <= 0 {
			return errors.New("a quick add is not positive")
		}
	}
	return nil
}

// catchable reports whether a goal of the type could ever be caught up: a
// total that counts a sum, not pinned to a cap.
func catchable(t Type) bool {
	return t.Shape == score.ShapeTotal && t.Counting == score.CountSum &&
		(t.Fixed.Direction == nil || *t.Fixed.Direction != score.AtMost)
}

// wellUnit checks the unit.
func wellUnit(t Type) error {
	u := t.Unit
	noUnit := t.Shape == score.ShapeSteps || t.Shape == score.ShapeDate
	switch {
	case !u.Kind.Valid():
		return fmt.Errorf("unknown unit kind %q", string(u.Kind))
	case (u.Kind == UnitNone) != noUnit:
		return errors.New("the unit kind is none exactly for steps and dates")
	case noUnit && u.IsKindEditable:
		return errors.New("steps and dates have no unit kind to pick")
	case u.Step <= 0:
		return errors.New("the unit's step is not positive")
	case u.Decimals < 0 || u.Decimals > 3:
		return errors.New("the unit has fewer than 0 or more than 3 decimals")
	case u.Kind == UnitMoney && u.Decimals != 0 && u.Decimals != 2:
		return errors.New("a money unit has zero or two decimals")
	}
	return nil
}

// wellDrawn checks the drawings and the starting size.
func wellDrawn(t Type) error {
	if len(t.Drawings) == 0 {
		return errors.New("it has no drawing")
	}
	for i, d := range t.Drawings {
		if !slices.Contains(drawingsOf(t.Shape), d) {
			return fmt.Errorf("a %s goal cannot be drawn as %q", t.Shape, string(d))
		}
		if slices.Contains(t.Drawings[:i], d) {
			return fmt.Errorf("the drawing %q is listed twice", string(d))
		}
	}
	if !slices.Contains(sizes, t.DefaultSize) {
		return fmt.Errorf("the size %q is not a board size", t.DefaultSize)
	}
	keys := make([]string, 0, len(t.Detail))
	for _, p := range t.Detail {
		if p.Key == "" || slices.Contains(keys, p.Key) {
			return fmt.Errorf("the detail field %q is empty or listed twice", p.Key)
		}
		keys = append(keys, p.Key)
	}
	return nil
}

// wellWorded checks that every line has every form, using only known
// placeholders.
func wellWorded(t Type) error {
	w := t.Words
	lines := []struct {
		name string
		line Line
	}{{"standing", w.Standing}, {"running", w.Running}, {"share", w.Share}, {"ask", w.Ask}, {"last", w.Last}}
	if t.Shape == score.ShapeLevel {
		lines = append(lines, struct {
			name string
			line Line
		}{"heading", w.Heading}, struct {
			name string
			line Line
		}{"still", w.Still})
	}
	for _, l := range lines {
		for _, form := range []string{l.line.Amount, l.line.InWords, l.line.Short} {
			if form == "" {
				return fmt.Errorf("the %s line is missing a form", l.name)
			}
			for _, p := range placeholder.FindAllString(form, -1) {
				if !slices.Contains(known, p) {
					return fmt.Errorf("the %s line uses the unknown placeholder %s", l.name, p)
				}
			}
		}
	}
	return nil
}

// wellOffered checks the hand mode, which only an offered type has.
func wellOffered(t Type) error {
	switch {
	case t.Module != "" && t.Hand != HandNone && t.Hand != HandBeside:
		return fmt.Errorf("an offered type's hand mode is none or beside, not %q", string(t.Hand))
	case t.Module == "" && t.Hand != "":
		return errors.New("only an offered type has a hand mode")
	}
	return nil
}

// framesOf is the frames a shape allows: only a total repeats, and a date is
// only by a date.
func framesOf(s score.Shape) []score.Frame {
	switch s {
	case score.ShapeTotal:
		return []score.Frame{score.FrameByDate, score.FrameYear, score.FrameRepeating, score.FrameOpen}
	case score.ShapeLevel, score.ShapeSteps:
		return []score.Frame{score.FrameByDate, score.FrameYear, score.FrameOpen}
	case score.ShapeDate:
		return []score.Frame{score.FrameByDate}
	default: // an unknown shape allows nothing
		return nil
	}
}

// logsOf is the log controls a shape allows.
func logsOf(s score.Shape) []LogControl {
	switch s {
	case score.ShapeTotal:
		return []LogControl{LogTick, LogAmount}
	case score.ShapeLevel:
		return []LogControl{LogReading}
	case score.ShapeSteps:
		return []LogControl{LogStep}
	case score.ShapeDate:
		return []LogControl{LogNone}
	default: // an unknown shape allows nothing
		return nil
	}
}

// drawingsOf is the drawings a shape allows.
func drawingsOf(s score.Shape) []Drawing {
	switch s {
	case score.ShapeTotal:
		return []Drawing{DrawBar, DrawRing, DrawBoxes, DrawNumber, DrawTrend, DrawDays, DrawPeriods}
	case score.ShapeLevel:
		return []Drawing{DrawBar, DrawRing, DrawNumber, DrawTrend}
	case score.ShapeSteps:
		return []Drawing{DrawList, DrawLadder, DrawBoxes, DrawBar}
	case score.ShapeDate:
		return []Drawing{DrawCountdown}
	default: // an unknown shape allows nothing
		return nil
	}
}

// allPeriods is every period, shortest first.
var allPeriods = []score.Period{score.PeriodDay, score.PeriodWeek, score.PeriodMonth, score.PeriodYear}

// periodsOf is the periods a type offers when it repeats.
func periodsOf(t Type) []score.Period {
	if len(t.Periods) == 0 {
		return allPeriods
	}
	return t.Periods
}

// rhythmsFor is every rhythm a goal over the frame (and, when it repeats,
// the period) can be paced by. A goal by a date or for a year may take any;
// an open one is not paced, or is item by item; a repeating one is paced by
// nothing longer than its period, and never left unpaced.
func rhythmsFor(f score.Frame, p score.Period) []score.Rhythm {
	switch f {
	case score.FrameByDate, score.FrameYear:
		return []score.Rhythm{
			score.RhythmEach, score.RhythmDay, score.RhythmWeek, score.RhythmMonth,
			score.RhythmQuarter, score.RhythmYear, score.RhythmWhole,
		}
	case score.FrameOpen:
		return []score.Rhythm{score.RhythmEach, score.RhythmWhole}
	case score.FrameRepeating:
		out := []score.Rhythm{score.RhythmEach}
		for _, r := range []score.Rhythm{score.RhythmDay, score.RhythmWeek, score.RhythmMonth, score.RhythmQuarter, score.RhythmYear} {
			if span(r) <= span(score.Rhythm(p)) {
				out = append(out, r)
			}
		}
		return out
	default: // an unknown frame holds nothing
		return nil
	}
}

// holdsSomewhere reports whether one of t's frames can hold r.
func holdsSomewhere(t Type, r score.Rhythm) bool {
	for _, f := range t.Frames {
		if f != score.FrameRepeating {
			if slices.Contains(rhythmsFor(f, score.PeriodNone), r) {
				return true
			}
			continue
		}
		for _, p := range periodsOf(t) {
			if slices.Contains(rhythmsFor(f, p), r) {
				return true
			}
		}
	}
	return false
}

// span orders the rhythms that have a calendar unit, shortest first. Each and
// whole have none, and anything else is longer than all of them.
func span(r score.Rhythm) int {
	switch r {
	case score.RhythmEach, score.RhythmWhole:
		return 0
	case score.RhythmDay:
		return 1
	case score.RhythmWeek:
		return 2
	case score.RhythmMonth:
		return 3
	case score.RhythmQuarter:
		return 4
	case score.RhythmYear:
		return 5
	default: // not a rhythm: longer than any period, so never held
		return 6
	}
}

// ownDefinition is a definition a goal of t could have: what t pins, its
// first frame, and for a repeating one its first period.
func ownDefinition(t Type) score.Definition {
	d := score.Definition{Shape: t.Shape, Counting: t.Counting, Frame: t.Frames[0], Step: t.Unit.Step}
	if t.Shape == score.ShapeTotal {
		d.Direction = score.AtLeast
		if t.Fixed.Direction != nil {
			d.Direction = *t.Fixed.Direction
		}
	}
	if t.Shape == score.ShapeLevel {
		d.Aggregate = score.Latest
		if t.Fixed.Aggregate != nil {
			d.Aggregate = *t.Fixed.Aggregate
		}
	}
	if d.Frame == score.FrameRepeating {
		d.Period = periodsOf(t)[0]
	}
	return d
}
