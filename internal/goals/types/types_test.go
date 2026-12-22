package types

import (
	"reflect"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// day is a date written as 2027-01-04.
func day(s string) dates.Date { return dates.MustParse(s) }

// q is a quantity written as a person would say it: "3.2" is 3200.
func q(s string) quantity.Quantity {
	v, err := quantity.Parse(s)
	if err != nil {
		panic(err)
	}
	return v
}

// waterings is the test-local offered type the doc names: what the fake
// offer in internal/example becomes once the service converts it. This
// package may not import either, so it is written out here.
func waterings() Type {
	return Type{
		Key:         "example.waterings",
		Label:       "Times a plant was watered",
		Blurb:       "Water a plant so many days a week.",
		Shape:       score.ShapeTotal,
		Fixed:       Fixed{Direction: pin(score.AtLeast)},
		Frames:      []score.Frame{score.FrameRepeating, score.FrameByDate, score.FrameYear, score.FrameOpen},
		Unit:        Unit{Kind: UnitCount, Label: "times", Step: quantity.Scale},
		Counting:    score.CountDays,
		Log:         LogTick,
		QuickAdds:   []quantity.Quantity{quantity.Scale},
		Drawings:    []Drawing{DrawDays, DrawNumber},
		DefaultSize: Size2x1,
		Words:       habitType.Words,
		Module:      "example",
		Hand:        HandBeside,
	}
}

// pages is a second test-local offered type: a total that counts a sum of a
// count unit, the one kind of offer a count goal may become and come back
// from.
func pages() Type {
	t := clone(countType)
	t.Key, t.Label, t.Module, t.Hand = "example.pages", "Pages read", "example", HandBeside
	return t
}

// registry is a registry of the built-ins and the test-local extra.
func registry(t *testing.T) *Registry {
	t.Helper()
	r, err := NewRegistry(waterings())
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestEveryTypeIsWellFormed holds WellFormed for every type a registry holds,
// and each refusal, one mutation at a time.
func TestEveryTypeIsWellFormed(t *testing.T) {
	t.Parallel()
	t.Run("every_type_is_well_formed", func(t *testing.T) {
		t.Parallel()
		all := registry(t).All()
		if len(all) != 6 {
			t.Fatalf("the registry holds %d types, want 6", len(all))
		}
		for _, typ := range all {
			if err := WellFormed(typ); err != nil {
				t.Errorf("%s: %v", typ.Key, err)
			}
		}
		refusals := []struct {
			name   string
			of     func() Type
			change func(*Type)
			want   string
		}{
			{"a key with an upper-case letter", waterings, func(x *Type) { x.Key = "example.Waterings" }, "lower-case"},
			{"a key with two dots", waterings, func(x *Type) { x.Key = "example.waterings.more" }, "lower-case"},
			{"a key of one character", func() Type { return clone(countType) }, func(x *Type) { x.Key = "x" }, "lower-case"},
			{"a built-in key with a dot", func() Type { return clone(countType) }, func(x *Type) { x.Key = "count.extra" }, "first part"},
			{"a dotted key whose first part is not its module", waterings, func(x *Type) { x.Module = "garden" }, "first part"},
			{"catch-up on counting days", waterings, func(x *Type) { x.CatchUp = true }, "caught up"},
			{"catch-up on a cap", func() Type { return clone(countType) }, func(x *Type) { x.Fixed.Direction = pin(score.AtMost) }, "caught up"},
			{"a drawing its shape does not allow", func() Type { return clone(countType) }, func(x *Type) { x.Drawings = append(x.Drawings, DrawList) }, "cannot be drawn"},
			{"no drawing", func() Type { return clone(measureType) }, func(x *Type) { x.Drawings = nil }, "no drawing"},
			{"a level that repeats", func() Type { return clone(measureType) }, func(x *Type) { x.Frames = append(x.Frames, score.FrameRepeating) }, "frame"},
			{"a date that is open", func() Type { return clone(countdownType) }, func(x *Type) { x.Frames = []score.Frame{score.FrameOpen} }, "frame"},
			{"periods without repeating", func() Type { return clone(measureType) }, func(x *Type) { x.Periods = []score.Period{score.PeriodWeek} }, "periods"},
			{"weekdays without repeating", func() Type { return clone(measureType) }, func(x *Type) { x.Weekdays = true }, "weekdays"},
			{"a rhythm no frame can hold", func() Type { return clone(measureType) }, func(x *Type) { x.Frames = []score.Frame{score.FrameOpen}; x.SuggestRhythm = score.RhythmMonth }, "rhythm"},
			{"counting on a level", func() Type { return clone(measureType) }, func(x *Type) { x.Counting = score.CountSum }, "counting"},
			{"ticks that count a sum", func() Type { return clone(countType) }, func(x *Type) { x.Log, x.CatchUp = LogTick, false }, "ticks"},
			{"a step of zero", func() Type { return clone(countType) }, func(x *Type) { x.Unit.Step = 0 }, "step"},
			{"a quick add of zero", func() Type { return clone(countType) }, func(x *Type) { x.QuickAdds = []quantity.Quantity{0} }, "quick add"},
			{"money with one decimal", func() Type { return clone(countType) }, func(x *Type) { x.Unit.Kind, x.Unit.Decimals = UnitMoney, 1 }, "a money unit"},
			{"a unit on a list of steps", func() Type { return clone(checklistType) }, func(x *Type) { x.Unit.Kind = UnitCount }, "none exactly"},
			{"no unit on a total", func() Type { return clone(countType) }, func(x *Type) { x.Unit.Kind = UnitNone }, "none exactly"},
			{"a hand mode on a built-in", func() Type { return clone(habitType) }, func(x *Type) { x.Hand = HandBeside }, "built-in"},
			{"an offered type with no hand mode", waterings, func(x *Type) { x.Hand = "" }, "hand mode"},
			{"a missing form of a line", func() Type { return clone(habitType) }, func(x *Type) { x.Words.Ask.Short = "" }, "missing a form"},
			{"an unknown placeholder", func() Type { return clone(habitType) }, func(x *Type) { x.Words.Last.Amount = "Last done {when}" }, "{when}"},
			{"a size that is not a board size", func() Type { return clone(habitType) }, func(x *Type) { x.DefaultSize = "3x3" }, "board size"},
		}
		for _, c := range refusals {
			typ := c.of()
			c.change(&typ)
			err := WellFormed(typ)
			switch {
			case err == nil:
				t.Errorf("%s: accepted", c.name)
			case !strings.Contains(err.Error(), c.want):
				t.Errorf("%s: refused with %q, want it to say %q", c.name, err, c.want)
			}
		}
	})
	t.Run("a_dotted_key_is_accepted_and_a_bad_one_refused", func(t *testing.T) {
		t.Parallel()
		if err := WellFormed(waterings()); err != nil {
			t.Errorf("example.waterings is refused: %v", err)
		}
		long := "example.a" + strings.Repeat("b", 31)
		for _, key := range []string{"Example.waterings", "a.b.c", "x", long} {
			typ := waterings()
			typ.Key = key
			if err := WellFormed(typ); err == nil {
				t.Errorf("the key %q is accepted", key)
			}
		}
		builtIn := clone(countType)
		builtIn.Key = "count.extra"
		if err := WellFormed(builtIn); err == nil {
			t.Error("count.extra is accepted as a built-in")
		}
		thirty := "example.a" + strings.Repeat("b", 29)
		typ := waterings()
		typ.Key = thirty
		if err := WellFormed(typ); err != nil {
			t.Errorf("a part of 30 characters is refused: %v", err)
		}
	})
}

// TestNoTypeFixesARhythm holds that Fixed cannot name a rhythm, and that a
// goal of every built-in type scores under every rhythm its frames can hold.
func TestNoTypeFixesARhythm(t *testing.T) {
	t.Parallel()
	t.Run("no_type_fixes_a_rhythm", func(t *testing.T) {
		t.Parallel()
		rhythm := reflect.TypeFor[score.Rhythm]()
		fixed := reflect.TypeFor[Fixed]()
		for i := range fixed.NumField() {
			f := fixed.Field(i)
			if f.Type == rhythm || (f.Type.Kind() == reflect.Pointer && f.Type.Elem() == rhythm) {
				t.Errorf("Fixed.%s names a rhythm", f.Name)
			}
		}
		for _, typ := range builtIns() {
			for _, def := range everyDefinition(typ) {
				trk := score.Track{HasTarget: typ.Shape != score.ShapeDate, Target: q("12"), Start: q("1")}
				if err := score.Validate(def, trk); err != nil {
					t.Errorf("%s over %s %s by %s: %v", typ.Key, def.Frame, def.Period, def.Rhythm, err)
					continue
				}
				f := score.Score(def, trk, nil, nil, nil, nil, day("2027-03-01"))
				if f.Family == "" {
					t.Errorf("%s over %s %s by %s scored no family", typ.Key, def.Frame, def.Period, def.Rhythm)
				}
			}
		}
	})
}

// everyDefinition is a definition of t for every frame, period and rhythm it
// can hold, and its set days where it offers them.
func everyDefinition(t Type) []score.Definition {
	var out []score.Definition
	base := ownDefinition(t)
	base.StartOn = day("2027-01-04")
	for _, frame := range t.Frames {
		periods := []score.Period{score.PeriodNone}
		if frame == score.FrameRepeating {
			periods = periodsOf(t)
		}
		for _, period := range periods {
			for _, r := range rhythmsFor(frame, period) {
				d := base
				d.Frame, d.Period, d.Rhythm = frame, period, r
				if frame == score.FrameByDate || frame == score.FrameYear {
					d.DueOn = day("2027-12-31")
				}
				out = append(out, d)
				if t.Weekdays && period == score.PeriodWeek && r == score.RhythmEach {
					d.Weekdays = 1 | 4 // Monday and Wednesday
					out = append(out, d)
				}
			}
		}
	}
	return out
}

// TestScoreByType scores one goal of each built-in type and of the extra.
// The extra is handed the habit's definition and entries and must read the
// same facts: the kernel sees no difference between a built-in type and an
// offered one.
func TestScoreByType(t *testing.T) {
	t.Parallel()
	t.Run("score_by_type", func(t *testing.T) {
		t.Parallel()
		r := registry(t)
		of := func(key string) Type {
			typ, ok := r.Get(key)
			if !ok {
				t.Fatalf("no type %q", key)
			}
			return typ
		}
		defOf := func(typ Type, frame score.Frame, rhythm score.Rhythm, from, to string) score.Definition {
			d := ownDefinition(typ)
			d.Frame, d.Rhythm, d.StartOn = frame, rhythm, day(from)
			if to != "" {
				d.DueOn = day(to)
			}
			return d
		}
		tick := func(on string) score.Entry { return score.Entry{On: day(on), Value: quantity.Scale} }

		count := defOf(of("count"), score.FrameByDate, score.RhythmMonth, "2027-01-01", "2027-12-31")
		f := score.Score(count, score.Track{HasTarget: true, Target: q("12")}, nil, nil, nil, nil, day("2027-02-01"))
		if f.Due != q("1") || f.Health != score.Push {
			t.Errorf("count: due %s and %s, want due 1 and push", f.Due.Format(3), f.Health)
		}

		habit := defOf(of("habit"), score.FrameRepeating, score.RhythmWeek, "2027-01-04", "")
		habit.Period = score.PeriodWeek
		habitTrack := score.Track{HasTarget: true, Target: q("3")}
		habitTicks := []score.Entry{tick("2027-01-04"), tick("2027-01-05"), tick("2027-01-06")}
		habitFacts := score.Score(habit, habitTrack, nil, habitTicks, nil, nil, day("2027-01-14"))
		// Week 1 is met (three days ticked); week 2 runs with nothing yet, so
		// no window was missed and only week 1 is in the streak.
		if habitFacts.Family != score.FamilyStandsAlone || habitFacts.LastOn != day("2027-01-06") {
			t.Errorf("habit: %s, last on %s, want stands alone, last on 2027-01-06", habitFacts.Family, habitFacts.LastOn)
		}
		if habitFacts.Health != score.OnTrack || habitFacts.Streak.Count != 1 {
			t.Errorf("habit: %s with a streak of %d, want on track with a streak of 1", habitFacts.Health, habitFacts.Streak.Count)
		}

		measure := defOf(of("measure"), score.FrameByDate, score.RhythmMonth, "2027-01-01", "2027-12-31")
		fund := score.Track{HasTarget: true, Target: q("2200"), Start: q("1000")}
		f = score.Score(measure, fund, nil, []score.Entry{{On: day("2027-02-20"), Value: q("1200")}}, nil, nil, day("2027-03-01"))
		if f.Done != q("200") || f.Health != score.OnTrack {
			t.Errorf("measure: done %s and %s, want done 200 and on track", f.Done.Format(3), f.Health)
		}

		checklist := defOf(of("checklist"), score.FrameByDate, score.RhythmEach, "2027-01-01", "2027-03-31")
		steps := []score.Step{{ID: 1, Order: 1}, {ID: 2, Order: 2}, {ID: 3, Order: 3}}
		f = score.Score(checklist, score.Track{}, steps, nil, nil, nil, day("2027-02-01"))
		if f.Health != score.Push {
			t.Errorf("checklist: %s, want push", f.Health)
		}

		countdown := defOf(of("countdown"), score.FrameByDate, score.RhythmWhole, "2027-12-01", "2027-12-25")
		if fam := score.FamilyOf(countdown, score.Track{}, nil); fam != score.FamilyNone {
			t.Errorf("countdown: family %s, want none", fam)
		}
		if f = score.Score(countdown, score.Track{}, nil, nil, nil, nil, day("2027-12-15")); f.DaysLeft != 10 {
			t.Errorf("countdown: %d days left, want 10", f.DaysLeft)
		}

		extra := defOf(of("example.waterings"), score.FrameRepeating, score.RhythmWeek, "2027-01-04", "")
		extra.Period = score.PeriodWeek
		if !reflect.DeepEqual(extra, habit) {
			t.Fatalf("the extra's definition %+v is not the habit's %+v", extra, habit)
		}
		extraFacts := score.Score(extra, habitTrack, nil, habitTicks, nil, nil, day("2027-01-14"))
		if !reflect.DeepEqual(extraFacts, habitFacts) {
			t.Errorf("the extra reads %+v, the habit %+v", extraFacts, habitFacts)
		}
	})
}
