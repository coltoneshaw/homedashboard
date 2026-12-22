package types

import (
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// habitType is something done on so many days of every period: three times a
// week, piano on Mondays and Wednesdays. One tick is one day; two on a day
// count once.
var habitType = Type{
	Key:      "habit",
	Label:    "Habit",
	Blurb:    "Do something so many days a week, or on set days.",
	Shape:    score.ShapeTotal,
	Fixed:    Fixed{Direction: pin(score.AtLeast)},
	Frames:   []score.Frame{score.FrameRepeating},
	Weekdays: true,
	Unit: Unit{
		Kind:  UnitCount,
		Label: "times",
		Step:  quantity.Scale,
	},
	Counting:    score.CountDays,
	Log:         LogTick,
	QuickAdds:   []quantity.Quantity{quantity.Scale},
	Drawings:    []Drawing{DrawDays, DrawPeriods, DrawNumber},
	DefaultSize: Size2x1,
	Words: Words{
		Standing: Line{Amount: "{done} of {of} {unit}", InWords: "Under way", Short: "{done}/{of}"},
		Running:  Line{Amount: "{done} of {of} {unit} this {rhythm}", InWords: "Under way this {rhythm}", Short: "{done}/{of}"},
		Share:    Line{Amount: "{of} {unit} a {rhythm}", InWords: "Some days each {rhythm}", Short: "{of} a {rhythm}"},
		Ask:      Line{Amount: "{left} more by {by}", InWords: "More to do by {by}", Short: "+{left}"},
		Last:     Line{Amount: "Last done {ago}", InWords: "Last done {ago}", Short: "{ago}"},
	},
}
