package types

import (
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// measureType is a reading that moves toward a target: a weight, a fund, a
// best time. The parent picks what it measures and whether the newest or the
// best reading counts. It is the generic type of a level.
var measureType = Type{
	Key:    "measure",
	Label:  "Measure",
	Blurb:  "Move a reading toward a target.",
	Shape:  score.ShapeLevel,
	Frames: []score.Frame{score.FrameByDate, score.FrameYear, score.FrameOpen},
	Unit: Unit{
		Kind:               UnitCount,
		Step:               quantity.Scale,
		IsLabelEditable:    true,
		IsDecimalsEditable: true,
		IsKindEditable:     true,
	},
	Log:         LogReading,
	Drawings:    []Drawing{DrawNumber, DrawTrend, DrawBar, DrawRing},
	DefaultSize: Size1x1,
	Words: Words{
		Standing: Line{Amount: "{done} of {of} {unit}", InWords: "Moving along", Short: "{done}/{of}"},
		Heading:  Line{Amount: "{done} {unit}, heading to {of}", InWords: "Moving along", Short: "{done} to {of}"},
		Running:  Line{Amount: "{done} {unit} closer this {rhythm}", InWords: "Moving this {rhythm}", Short: "{done}"},
		Still:    Line{Amount: "No closer yet this {rhythm}", InWords: "Not moving this {rhythm}", Short: "{done}"},
		Share:    Line{Amount: "{of} {unit} closer each {rhythm}", InWords: "A step each {rhythm}", Short: "{of} a {rhythm}"},
		Ask:      Line{Amount: "Get {left} {unit} closer by {by}", InWords: "A little further by {by}", Short: "{left} closer"},
		Last:     Line{Amount: "Read {ago}", InWords: "Read {ago}", Short: "{ago}"},
	},
}
