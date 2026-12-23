package types

import (
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// checklistType is a list of steps to tick, in any order. It is the generic
// type of steps.
var checklistType = Type{
	Key:           "checklist",
	Label:         "Checklist",
	Blurb:         "Tick off a list of steps.",
	Shape:         score.ShapeSteps,
	Fixed:         Fixed{StepsOrdered: pin(false)},
	Frames:        []score.Frame{score.FrameByDate, score.FrameYear, score.FrameOpen},
	SuggestRhythm: score.RhythmEach,
	Unit: Unit{
		Kind: UnitNone,
		Step: quantity.Scale,
	},
	Log:         LogStep,
	Drawings:    []Drawing{DrawList, DrawBoxes, DrawBar},
	DefaultSize: Size1x2,
	Words: Words{
		Standing: Line{Amount: "{done} of {of} {unit}", InWords: "Some steps done", Short: "{done}/{of}"},
		Running:  Line{Amount: "{done} of {of} {unit} this {rhythm}", InWords: "Steps this {rhythm}", Short: "{done}/{of}"},
		Share:    Line{Amount: "{of} {unit} each {rhythm}", InWords: "A step each {rhythm}", Short: "{of} a {rhythm}"},
		Ask:      Line{Amount: "Next step by {by}", InWords: "Next step by {by}", Short: "Next"},
		Last:     Line{Amount: "Last step ticked {ago}", InWords: "Last step ticked {ago}", Short: "{ago}"},
	},
}
