package types

import (
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/goals/score"
)

// Description is a type as plain data: strings, whole numbers, yes or no,
// and lists of them. It holds no function and no kernel type. Words never
// leave the server and are not in it.
type Description struct {
	Key, Label, Blurb   string
	Shape               string
	Direction           string // "" when the form asks
	Aggregate           string // "" when the form asks or it does not apply
	Counting            string
	Frames              []string
	Periods             []string
	AllowsWeekdays      bool
	SuggestedRhythm     string
	UnitKind            string
	UnitLabel           string
	UnitLabelOne        string
	IsUnitLabelEditable bool
	IsUnitKindEditable  bool
	Decimals            int
	IsDecimalsEditable  bool
	StepMilli           int64
	Log                 string
	QuickAddsMilli      []int64
	Detail              []ParamDescription
	Drawings            []string
	DefaultSize         string
	Module              string // "" for a built-in
	Hand                string
	IsCatchUpAllowed    bool
}

// ParamDescription is a Param as plain data.
type ParamDescription struct {
	Key, Label, Kind string
	Options          []string
	Default          string
}

// Describe is t as plain data, for the service to put on the wire. A type
// that repeats and names no periods is described with all four.
func Describe(t Type) Description {
	d := Description{
		Key: t.Key, Label: t.Label, Blurb: t.Blurb,
		Shape:               string(t.Shape),
		Counting:            string(t.Counting),
		AllowsWeekdays:      t.Weekdays,
		SuggestedRhythm:     string(t.SuggestRhythm),
		UnitKind:            string(t.Unit.Kind),
		UnitLabel:           t.Unit.Label,
		UnitLabelOne:        t.Unit.LabelOne,
		IsUnitLabelEditable: t.Unit.IsLabelEditable,
		IsUnitKindEditable:  t.Unit.IsKindEditable,
		Decimals:            t.Unit.Decimals,
		IsDecimalsEditable:  t.Unit.IsDecimalsEditable,
		StepMilli:           t.Unit.Step.Reveal(),
		Log:                 string(t.Log),
		DefaultSize:         t.DefaultSize,
		Module:              t.Module,
		Hand:                string(t.Hand),
		IsCatchUpAllowed:    t.CatchUp,
	}
	if t.Fixed.Direction != nil {
		d.Direction = string(*t.Fixed.Direction)
	}
	if t.Fixed.Aggregate != nil {
		d.Aggregate = string(*t.Fixed.Aggregate)
	}
	for _, f := range t.Frames {
		d.Frames = append(d.Frames, string(f))
		if f == score.FrameRepeating {
			for _, p := range periodsOf(t) {
				d.Periods = append(d.Periods, string(p))
			}
		}
	}
	for _, q := range t.QuickAdds {
		d.QuickAddsMilli = append(d.QuickAddsMilli, q.Reveal())
	}
	for _, p := range t.Detail {
		d.Detail = append(d.Detail, ParamDescription{
			Key: p.Key, Label: p.Label, Kind: p.Kind, Options: slices.Clone(p.Options), Default: p.Default,
		})
	}
	for _, dr := range t.Drawings {
		d.Drawings = append(d.Drawings, string(dr))
	}
	return d
}
