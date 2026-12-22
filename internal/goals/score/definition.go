package score

import (
	"errors"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// Shape is what kind of number a goal is.
type Shape string

// The shapes, as the schema stores them.
const (
	ShapeTotal Shape = "total" // amounts or ticks that add up
	ShapeLevel Shape = "level" // a reading that moves toward a target
	ShapeSteps Shape = "steps" // a list of steps to tick
	ShapeDate  Shape = "date"  // a day to count down to
)

// Valid reports whether s is one of the shapes.
func (s Shape) Valid() bool {
	switch s {
	case ShapeTotal, ShapeLevel, ShapeSteps, ShapeDate:
		return true
	default:
		return false
	}
}

// Direction is which way a total's target faces.
type Direction string

// The directions, as the schema stores them.
const (
	AtLeast Direction = "at_least" // a target to reach
	AtMost  Direction = "at_most"  // a cap
)

// Valid reports whether x is one of the directions.
func (x Direction) Valid() bool { return x == AtLeast || x == AtMost }

// Aggregate is which reading of a level counts.
type Aggregate string

// The aggregates, as the schema stores them.
const (
	Latest Aggregate = "latest" // the newest reading
	Best   Aggregate = "best"   // the reading furthest toward the target
)

// Valid reports whether x is one of the aggregates.
func (x Aggregate) Valid() bool { return x == Latest || x == Best }

// Frame is what a goal's target is over.
type Frame string

// The frames, as the schema stores them.
const (
	FrameByDate    Frame = "by_date"   // from its start to an end date
	FrameYear      Frame = "year"      // a year, which is an end date too
	FrameRepeating Frame = "repeating" // every period afresh
	FrameOpen      Frame = "open"      // no end and no window
)

// Valid reports whether x is one of the frames.
func (x Frame) Valid() bool {
	switch x {
	case FrameByDate, FrameYear, FrameRepeating, FrameOpen:
		return true
	default:
		return false
	}
}

// Period is what a repeating target is over: "10 miles a week".
type Period string

// The periods, as the schema stores them. Only a repeating goal has one.
const (
	PeriodNone  Period = ""
	PeriodDay   Period = "day"
	PeriodWeek  Period = "week"
	PeriodMonth Period = "month"
	PeriodYear  Period = "year"
)

// Valid reports whether x is one of the periods, no period among them.
func (x Period) Valid() bool {
	switch x {
	case PeriodNone, PeriodDay, PeriodWeek, PeriodMonth, PeriodYear:
		return true
	default:
		return false
	}
}

// Rhythm is what a goal is paced by: the stretch a share comes due in.
type Rhythm string

// The rhythms, as the schema stores them.
const (
	RhythmEach    Rhythm = "each" // item by item
	RhythmDay     Rhythm = "day"
	RhythmWeek    Rhythm = "week"
	RhythmMonth   Rhythm = "month"
	RhythmQuarter Rhythm = "quarter"
	RhythmYear    Rhythm = "year"
	RhythmWhole   Rhythm = "whole" // not paced: all of it at the end
)

// Valid reports whether x is one of the rhythms.
func (x Rhythm) Valid() bool {
	switch x {
	case RhythmEach, RhythmDay, RhythmWeek, RhythmMonth, RhythmQuarter, RhythmYear, RhythmWhole:
		return true
	default:
		return false
	}
}

// Counting is how a total's entries add up.
type Counting string

// The ways of counting, as the schema stores them.
const (
	CountSum  Counting = "sum"  // the entries' values add up
	CountDays Counting = "days" // one for each day that has an entry
)

// Valid reports whether x is one of the ways of counting.
func (x Counting) Valid() bool { return x == CountSum || x == CountDays }

// Weekdays is a set of ISO weekdays as a bit mask: Monday 1, Tuesday 2,
// Wednesday 4 and so on to Sunday 64. Zero is any day.
type Weekdays uint8

// everyWeekday is the seven bits a Weekdays may hold.
const everyWeekday Weekdays = 1<<7 - 1

// Has reports whether the ISO weekday (1 is Monday, 7 is Sunday) is in the set.
func (w Weekdays) Has(isoWeekday int) bool {
	return isoWeekday >= 1 && isoWeekday <= 7 && w&(1<<(isoWeekday-1)) != 0
}

// Count is how many weekdays are in the set.
func (w Weekdays) Count() int {
	n := 0
	for iso := 1; iso <= 7; iso++ {
		if w.Has(iso) {
			n++
		}
	}
	return n
}

// Valid reports whether w holds nothing but weekdays.
func (w Weekdays) Valid() bool { return w&^everyWeekday == 0 }

// Field names the column a Revision changed.
type Field string

// The fields a dated edit can change, by the column that holds them.
const (
	FieldTarget   Field = "target_milli"
	FieldStart    Field = "start_milli"
	FieldFloor    Field = "floor_milli"
	FieldDueOn    Field = "due_on"
	FieldStartOn  Field = "start_on"
	FieldFrame    Field = "frame"
	FieldPeriod   Field = "period"
	FieldWeekdays Field = "weekdays"
	FieldRhythm   Field = "rhythm"
	FieldCatchUp  Field = "is_catch_up"
)

// Valid reports whether x is one of the fields.
func (x Field) Valid() bool {
	switch x {
	case FieldTarget, FieldStart, FieldFloor, FieldDueOn, FieldStartOn,
		FieldFrame, FieldPeriod, FieldWeekdays, FieldRhythm, FieldCatchUp:
		return true
	default:
		return false
	}
}

// Definition is what a goal is, as it stands today: the typed columns of the
// goals row that scoring reads, and nothing formatting needs.
type Definition struct {
	Shape      Shape
	Direction  Direction // total only
	Aggregate  Aggregate // level only
	Counting   Counting  // total only; copied from the goal's type by the service
	Frame      Frame
	Period     Period   // repeating only
	Weekdays   Weekdays // a habit on fixed days: period week, rhythm each
	Rhythm     Rhythm
	StartOn    dates.Date
	DueOn      dates.Date        // required by a date and for a year; optional when repeating; zero when open
	Step       quantity.Quantity // the unit's step; zero is treated as one thousandth
	WeekBound  bool              // a list of steps that belong to weeks
	ScoreUntil dates.Date        // closed or paused on this day; zero while live
	StreakFrom dates.Date        // the day the family started the streak again; zero when never
	Slide      Slide             // rule 2's thresholds; the zero value is the defaults
	CatchUp    bool              // the goal's own switch; false unless a parent turned it on
}

// Slide is the two thresholds of rule 2. A Slide that is not
// 1 <= PushAfter < BehindAfter <= 12 reads as the defaults.
type Slide struct {
	PushAfter   int // misses in a row that read "push"; zero means 2
	BehindAfter int // misses in a row that read "behind"; zero means 3
}

// Track is one scored number in a goal: the shared one, or one person's.
type Track struct {
	HasTarget    bool
	Target       quantity.Quantity
	Start        quantity.Quantity // level only
	HasFloor     bool
	Floor        quantity.Quantity // level only
	Before       []Mark            // the record of the goal this one repeats, oldest first
	BeforeLastOn dates.Date        // that goal's last entry
}

// Step is one row of a steps goal.
type Step struct {
	ID     int64
	Order  int
	WeekOf dates.Date // a Monday, for a week-bound plan; zero otherwise
	DueOn  dates.Date // zero when it has none
	IsGate bool       // only a parent ticks it; left out of what comes due
}

// Entry is one dated fact on a track. Voided entries are not handed in. It
// says nothing of where it came from, and must never: an entry typed by hand
// and one read from a module score alike.
type Entry struct {
	On     dates.Date
	Value  quantity.Quantity // an amount, a reading, or 1000 for a tick or a step
	StepID int64             // steps only
}

// Skip is a run of days that are not time for this track, both ends included.
// The service hands in one for each stored row that applies to the track: a
// parent's skip of one window (its days as stored), time away (widened with
// Away), and a gap a module could not answer for (its days as stored).
type Skip struct{ From, To dates.Date }

// Revision is one dated edit: from EffectiveOn the field holds the new value,
// and before it the old one.
type Revision struct {
	EffectiveOn dates.Date
	Field       Field
	OldText     string            // frame, period, rhythm
	OldMilli    quantity.Quantity // target, start, floor
	OldIsEmpty  bool              // the target or floor was not set before
	OldDate     dates.Date        // due_on, start_on
	OldWeekdays Weekdays
	OldBool     bool // catch_up
}

// The refusals of Validate that name no word of the definition.
var (
	errNoPeriod      = errors.New("score: a repeating goal needs a period")
	errPeriod        = errors.New("score: only a repeating goal has a period")
	errWholePeriod   = errors.New(`score: rhythm "whole" cannot pace a period`)
	errWeekdays      = errors.New("score: fixed weekdays need a repeating total by the week, paced by each one")
	errUnknownDay    = errors.New("score: weekdays holds a day that is not one of the seven")
	errDateTarget    = errors.New("score: a date goal has no target")
	errNoDueOn       = errors.New("score: a goal by a date or for a year needs its end date")
	errDueBeforeOpen = errors.New("score: the end date is before the start")
)

// Validate reports the first thing about d and t that Score cannot work with.
// It does not refuse CatchUp on a goal that cannot be caught up: the kernel
// ignores the switch there. It does not refuse a Slide either: the thresholds
// are settings with defaults, and one that is not in order scores with 2 and 3
// rather than stop a goal from scoring.
func Validate(d Definition, t Track) error {
	if err := validWords(d); err != nil {
		return err
	}
	if err := validPacing(d); err != nil {
		return err
	}
	switch {
	case d.Shape == ShapeDate && t.HasTarget:
		return errDateTarget
	case (d.Frame == FrameByDate || d.Frame == FrameYear) && d.DueOn.IsZero():
		return errNoDueOn
	case !d.DueOn.IsZero() && d.DueOn.Before(d.StartOn):
		return errDueBeforeOpen
	}
	return nil
}

// validWords refuses a word the schema does not store. A field that does not
// belong to the goal's shape may be empty.
func validWords(d Definition) error {
	switch {
	case !d.Shape.Valid():
		return fmt.Errorf("score: unknown shape %q", string(d.Shape))
	case !d.Direction.Valid() && (d.Shape == ShapeTotal || d.Direction != ""):
		return fmt.Errorf("score: unknown direction %q", string(d.Direction))
	case !d.Aggregate.Valid() && (d.Shape == ShapeLevel || d.Aggregate != ""):
		return fmt.Errorf("score: unknown aggregate %q", string(d.Aggregate))
	case !d.Counting.Valid() && (d.Shape == ShapeTotal || d.Counting != ""):
		return fmt.Errorf("score: unknown counting %q", string(d.Counting))
	case !d.Frame.Valid():
		return fmt.Errorf("score: unknown frame %q", string(d.Frame))
	case !d.Period.Valid():
		return fmt.Errorf("score: unknown period %q", string(d.Period))
	case !d.Rhythm.Valid():
		return fmt.Errorf("score: unknown rhythm %q", string(d.Rhythm))
	case !d.Weekdays.Valid():
		return errUnknownDay
	}
	return nil
}

// validPacing refuses a frame, period, rhythm and weekdays that do not fit
// each other.
func validPacing(d Definition) error {
	repeating := d.Frame == FrameRepeating
	switch {
	case repeating && d.Period == PeriodNone:
		return errNoPeriod
	case !repeating && d.Period != PeriodNone:
		return errPeriod
	case repeating && d.Rhythm == RhythmWhole:
		return errWholePeriod
	case repeating && length(d.Rhythm) > length(Rhythm(d.Period)):
		return fmt.Errorf("score: rhythm %q is longer than period %q", string(d.Rhythm), string(d.Period))
	case d.Weekdays != 0 && (d.Shape != ShapeTotal || d.Period != PeriodWeek || d.Rhythm != RhythmEach):
		return errWeekdays
	}
	return nil
}

// length orders the rhythms that have a calendar unit, shortest first. Each
// and whole have none and are shorter than any.
func length(r Rhythm) int {
	switch r {
	case RhythmDay:
		return 1
	case RhythmWeek:
		return 2
	case RhythmMonth:
		return 3
	case RhythmQuarter:
		return 4
	case RhythmYear:
		return 5
	case RhythmEach, RhythmWhole:
		return 0
	default: // an unknown word, which validWords has already refused
		return 0
	}
}

// valid reports whether both thresholds are set and in order.
func (s Slide) valid() bool {
	return s.PushAfter >= 1 && s.PushAfter < s.BehindAfter && s.BehindAfter <= 12
}
