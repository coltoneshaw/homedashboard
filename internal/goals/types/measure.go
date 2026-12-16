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
		Standing: Line{Amount: "{done} {unit} of {of} so far", InWords: "Moving along", Short: "{done}/{of}"},
		Running:  Line{Amount: "{done} {unit} this {rhythm}", InWords: "Moving this {rhythm}", Short: "{done}"},
		Share:    Line{Amount: "{of} {unit} each {rhythm}", InWords: "A step each {rhythm}", Short: "{of} a {rhythm}"},
		Ask:      Line{Amount: "{left} {unit} to go by {by}", InWords: "A little further by {by}", Short: "{left} to go"},
		Last:     Line{Amount: "Read {ago}", InWords: "Read {ago}", Short: "{ago}"},
	},
}
