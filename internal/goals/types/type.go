package types

import (
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// Type is one goal type: a shape plus what the form, the log control and the
// drawing need to know. A type never changes how a goal is scored.
type Type struct {
	Key      string // stored in goals.type_key; never renamed once shipped
	Label    string
	LabelOne string // the word for exactly one; empty when it is the same as Label
	Blurb    string // one line for the picker
	Shape    score.Shape

	Fixed         Fixed          // what the type pins; a nil field means the form asks
	Frames        []score.Frame  // time frames the form may offer
	Periods       []score.Period // offered when the frame repeats; empty means all four
	Weekdays      bool           // the form may ask for fixed weekdays
	SuggestRhythm score.Rhythm   // a hint only; no type fixes a rhythm

	Unit      Unit
	Counting  score.Counting // total only: sum or days
	Log       LogControl     // tick | amount | reading | step | none
	QuickAdds []quantity.Quantity
	Detail    []Param // optional fields kept in an entry's detail

	Drawings    []Drawing // allowed; the first is the default
	DefaultSize string    // a board size: "1x1", "2x1", "1x2", "2x2"
	Words       Words

	// The three an offered type fills. A built-in type leaves Module and Hand
	// empty; only count sets CatchUp.
	Module  string // the id of the module that offered it
	Hand    Hand   // "" (always by hand), HandNone, HandBeside
	CatchUp bool   // the goal's catch-up switch may be shown
}

// Fixed is what a type pins, so the form does not ask it. A nil field is one
// the form asks.
type Fixed struct {
	Direction    *score.Direction
	Aggregate    *score.Aggregate
	StepsOrdered *bool
}

// Unit is what one value of a goal of the type is.
type Unit struct {
	Kind               UnitKind // none, count, distance, weight, duration, money, percent
	Label              string
	LabelOne           string // the word for exactly one; empty when it is the same as Label
	Decimals           int
	Step               quantity.Quantity
	IsLabelEditable    bool
	IsDecimalsEditable bool
	IsKindEditable     bool // measure: the parent picks the kind
}

// Text is q with the unit's decimals, a space and its label; the number
// alone when there is no label. It adds no currency sign.
func (u Unit) Text(q quantity.Quantity) string {
	if u.Label == "" {
		return q.Text(u.Decimals)
	}
	return q.Text(u.Decimals) + " " + u.Label
}

// UnitKind is what a unit measures. It is for formatting only: nothing
// decides who sees a goal, who logs it or how it scores by its unit's kind.
type UnitKind string

// The unit kinds, exactly as goals.unit_kind stores them.
const (
	UnitNone     UnitKind = "none" // steps and dates, and nothing else
	UnitCount    UnitKind = "count"
	UnitDistance UnitKind = "distance"
	UnitWeight   UnitKind = "weight"
	UnitDuration UnitKind = "duration"
	UnitMoney    UnitKind = "money"
	UnitPercent  UnitKind = "percent"
)

// Valid reports whether k is one of the unit kinds.
func (k UnitKind) Valid() bool {
	switch k {
	case UnitNone, UnitCount, UnitDistance, UnitWeight, UnitDuration, UnitMoney, UnitPercent:
		return true
	default:
		return false
	}
}

// Param is one optional field an entry of the type may keep in its detail:
// the reps of a set, the minutes of a session.
type Param struct {
	Key, Label, Kind string
	Options          []string
	Default          string
}

// LogControl is how one entry is logged on a tile.
type LogControl string

// The log controls.
const (
	LogTick    LogControl = "tick"    // one tap is one day done
	LogAmount  LogControl = "amount"  // an amount that adds up
	LogReading LogControl = "reading" // where the number stands now
	LogStep    LogControl = "step"    // one step of a list ticked
	LogNone    LogControl = "none"    // nothing to log: a date
)

// Hand is whether entries logged by hand may sit beside the ones a module
// supplies. A built-in type leaves it empty: it is always logged by hand.
type Hand string

// The two hand modes an offered type may have, as the seam names them.
const (
	HandNone   Hand = "none"   // the module is the only place the number is kept
	HandBeside Hand = "beside" // both count; a fed entry may take a hand entry's place
)

// Drawing is one way a tile draws a goal.
type Drawing string

// The drawings.
const (
	DrawBar       Drawing = "bar"
	DrawRing      Drawing = "ring"
	DrawBoxes     Drawing = "boxes"
	DrawNumber    Drawing = "number"
	DrawTrend     Drawing = "trend"
	DrawDays      Drawing = "days"
	DrawPeriods   Drawing = "periods"
	DrawList      Drawing = "list"
	DrawLadder    Drawing = "ladder"
	DrawCountdown Drawing = "countdown"
)

// The board sizes a tile may start at.
const (
	Size1x1 = "1x1"
	Size2x1 = "2x1"
	Size1x2 = "1x2"
	Size2x2 = "2x2"
)

// Words are the sentences a goal of the type is worded with. Each is a
// template whose placeholders come from a fixed set ({done}, {of}, {unit},
// {rhythm}, {left}, {by}, {ago}); the service fills them. Nothing here scolds.
// A level's standing states its reading against its target: Standing when
// the target is at or above the start, Heading when it is below.
//
// Still is a level's running line when its reading has not moved toward the
// target this window, or moved the wrong way; only a level has one.
type Words struct{ Standing, Heading, Running, Still, Share, Ask, Last Line }

// Line is one sentence in its three forms: with the amount, in words for a
// reader the amount is hidden from, and short for a small tile.
type Line struct{ Amount, InWords, Short string }

// clone is t with every list copied, so a caller who changes what it was
// handed changes nothing it was handed from.
func clone(t Type) Type {
	t.Frames = slices.Clone(t.Frames)
	t.Periods = slices.Clone(t.Periods)
	t.QuickAdds = slices.Clone(t.QuickAdds)
	t.Drawings = slices.Clone(t.Drawings)
	t.Detail = slices.Clone(t.Detail)
	for i := range t.Detail {
		t.Detail[i].Options = slices.Clone(t.Detail[i].Options)
	}
	t.Fixed = Fixed{
		Direction:    clonePtr(t.Fixed.Direction),
		Aggregate:    clonePtr(t.Fixed.Aggregate),
		StepsOrdered: clonePtr(t.Fixed.StepsOrdered),
	}
	return t
}

// clonePtr is a pointer to a copy of what p points at, or nil.
func clonePtr[T comparable](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// pin is a pointer to v, for a Fixed field.
func pin[T comparable](v T) *T { return &v }
