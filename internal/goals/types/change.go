package types

import (
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/goals/score"
)

// RefusedError says why a goal cannot change its type as an edit. Sentence
// is for a parent to read; the change can still be made as a replacement.
type RefusedError struct{ Sentence string }

// Error is the sentence, prefixed with the package.
func (e *RefusedError) Error() string { return "types: " + e.Sentence }

// refuse is a RefusedError with the sentence.
func refuse(sentence string) error { return &RefusedError{Sentence: sentence} }

// CanBecome reports whether a goal now of type from, with the definition d,
// may be changed to type to as an edit, keeping its entries. The error says
// why not, in a sentence a parent can read.
//
// The change keeps the goal's own columns, so every entry logged so far must
// mean the same under the new type: the same shape, unit kind, log control
// and counting; a frame, period and weekdays the new type offers; nothing it
// pins that differs from the goal. A change to a type whose entries are kept
// only by a module is always a replacement, since the entries already
// logged would sit beside a number kept elsewhere. Among the built-in types
// nothing may become anything else.
func CanBecome(from, to Type, d score.Definition) error {
	switch {
	case from.Shape != to.Shape:
		return refuse("That kind of goal keeps a different kind of number.")
	case from.Unit.Kind != to.Unit.Kind && !to.Unit.IsKindEditable:
		return refuse("That kind of goal measures in a different unit.")
	case from.Log != to.Log || from.Counting != to.Counting:
		return refuse("That kind of goal is logged a different way.")
	case to.Hand == HandNone && from.Key != to.Key:
		return refuse("That kind of goal is kept up somewhere else, so the entries logged here would sit beside it. Make it a new goal instead.")
	}
	if err := keepsTheFrame(to, d); err != nil {
		return err
	}
	return keepsThePins(from, to, d)
}

// keepsTheFrame checks that to offers the goal's frame, period and weekdays.
func keepsTheFrame(to Type, d score.Definition) error {
	switch {
	case !slices.Contains(to.Frames, d.Frame):
		return refuse("That kind of goal is not offered over this goal's time frame.")
	case d.Frame == score.FrameRepeating && !slices.Contains(periodsOf(to), d.Period):
		return refuse("That kind of goal does not repeat over this goal's period.")
	case d.Weekdays != 0 && !to.Weekdays:
		return refuse("That kind of goal does not keep to set days of the week.")
	}
	return nil
}

// keepsThePins checks that to pins nothing that differs from the goal.
func keepsThePins(from, to Type, d score.Definition) error {
	f := to.Fixed
	switch {
	case f.Direction != nil && *f.Direction != d.Direction:
		return refuse("That kind of goal faces the other way: one is a target to reach, the other a limit.")
	case f.Aggregate != nil && *f.Aggregate != d.Aggregate:
		return refuse("That kind of goal counts a different reading.")
	case ordered(to) && !ordered(from):
		// The definition holds no order: a list that must be kept in order
		// cannot be assumed of a goal whose type did not keep one.
		return refuse("That kind of goal keeps its steps in order, and this one does not.")
	}
	return nil
}

// ordered reports whether t pins its steps to be done in order.
func ordered(t Type) bool { return t.Fixed.StepsOrdered != nil && *t.Fixed.StepsOrdered }
