package types

import (
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// countdownType is a day to count down to. Nothing is logged; it is the days
// left and nothing else. It is the generic type of a date.
var countdownType = Type{
	Key:    "countdown",
	Label:  "Countdown",
	Blurb:  "Count the days to something.",
	Shape:  score.ShapeDate,
	Frames: []score.Frame{score.FrameByDate},
	Unit: Unit{
		Kind: UnitNone,
		Step: quantity.Scale,
	},
	Log:         LogNone,
	Drawings:    []Drawing{DrawCountdown},
	DefaultSize: Size1x1,
	Words: Words{
		Standing: Line{Amount: "{left} days to go", InWords: "Coming up", Short: "{left}d"},
		Running:  Line{Amount: "{left} days to go", InWords: "Coming up", Short: "{left}d"},
		Share:    Line{Amount: "One day at a time", InWords: "One day at a time", Short: "1 a day"},
		Ask:      Line{Amount: "Ready by {by}", InWords: "Ready by {by}", Short: "{by}"},
		Last:     Line{Amount: "Set {ago}", InWords: "Set {ago}", Short: "{ago}"},
	},
}
