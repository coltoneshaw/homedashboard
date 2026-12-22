package types

import (
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// countType is an amount that adds up toward a target: pages read, miles
// run, money put by. It is the generic type of a total, and the one built-in
// type whose catch-up switch may be shown.
var countType = Type{
	Key:   "count",
	Label: "Count",
	Blurb: "Add up an amount toward a target.",
	Shape: score.ShapeTotal,
	Fixed: Fixed{Direction: pin(score.AtLeast)},
	Frames: []score.Frame{
		score.FrameByDate, score.FrameYear, score.FrameRepeating, score.FrameOpen,
	},
	Unit: Unit{
		Kind:               UnitCount,
		Step:               quantity.Scale,
		IsLabelEditable:    true,
		IsDecimalsEditable: true,
	},
	Counting:    score.CountSum,
	Log:         LogAmount,
	QuickAdds:   []quantity.Quantity{quantity.Scale},
	Drawings:    []Drawing{DrawBoxes, DrawBar, DrawRing, DrawNumber, DrawTrend},
	DefaultSize: Size1x1,
	Words: Words{
		Standing: Line{Amount: "{done} of {of} {unit}", InWords: "Under way", Short: "{done}/{of}"},
		Running:  Line{Amount: "{done} of {of} {unit} this {rhythm}", InWords: "Under way this {rhythm}", Short: "{done}/{of}"},
		Share:    Line{Amount: "{of} {unit} each {rhythm}", InWords: "A little each {rhythm}", Short: "{of} a {rhythm}"},
		Ask:      Line{Amount: "Add {left} {unit} by {by}", InWords: "A little more by {by}", Short: "+{left}"},
		Last:     Line{Amount: "{done} {unit} added {ago}", InWords: "Last added {ago}", Short: "{ago}"},
	},
	CatchUp: true,
}
