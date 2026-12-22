package score

import (
	"reflect"
	"testing"
)

// TestUnwind holds the terms, the stretch and the segments of a goal with no
// revision, with one, with two on one day, and with one after the day asked
// about.
func TestUnwind(t *testing.T) {
	t.Parallel()
	d, trk := hundredByMarch(), target("150")
	raise := Revision{EffectiveOn: day("2027-01-01"), Field: FieldTarget, OldMilli: q("100")}
	weekly := Revision{EffectiveOn: day("2027-01-01"), Field: FieldRhythm, OldText: "month"}
	old := d

	t.Run("no revision is one term from the start", func(t *testing.T) {
		t.Parallel()
		terms := unwind(d, trk, nil)
		if len(terms) != 1 || terms[0].From != d.StartOn || terms[0].Def != d || !reflect.DeepEqual(terms[0].Trk, trk) {
			t.Fatalf("terms are %+v", terms)
		}
		st := stretchAt(terms, day("2027-02-01"))
		if st.Start != d.StartOn || len(st.Terms) != 1 {
			t.Errorf("the stretch is %+v", st)
		}
		segs := segmentsOf(st.Terms, st.Start)
		if len(segs) != 1 || segs[0].From != d.StartOn || !segs[0].To.IsZero() {
			t.Errorf("the segments are %+v", segs)
		}
	})

	t.Run("one revision is two terms and two segments", func(t *testing.T) {
		t.Parallel()
		terms := unwind(d, trk, []Revision{raise})
		if len(terms) != 2 {
			t.Fatalf("terms are %+v", terms)
		}
		if terms[0].From != d.StartOn || terms[0].Trk.Target != q("100") || !terms[0].Trk.HasTarget {
			t.Errorf("the first term is %+v", terms[0])
		}
		if terms[1].From != day("2027-01-01") || terms[1].Trk.Target != q("150") {
			t.Errorf("the second term is %+v", terms[1])
		}
		st := stretchAt(terms, day("2027-02-01"))
		if st.Start != d.StartOn || len(st.Terms) != 2 {
			t.Fatalf("the stretch is %+v", st)
		}
		segs := segmentsOf(st.Terms, st.Start)
		if len(segs) != 2 || segs[0].From != d.StartOn || segs[0].To != day("2026-12-31") ||
			segs[1].From != day("2027-01-01") || !segs[1].To.IsZero() || segs[1].Term.Trk.Target != q("150") {
			t.Errorf("the segments are %+v", segs)
		}
		// The term in force on the last day of the first is still the first.
		if st := stretchAt(terms, day("2026-12-31")); len(st.Terms) != 1 || st.Terms[0].Trk.Target != q("100") {
			t.Errorf("the stretch on 31 December is %+v", st)
		}
		if st := stretchAt(terms, day("2027-01-01")); len(st.Terms) != 2 {
			t.Errorf("the stretch on 1 January is %+v", st)
		}
	})

	t.Run("two revisions on one day are one term", func(t *testing.T) {
		t.Parallel()
		now := d
		now.Rhythm = RhythmWeek
		for _, revisions := range [][]Revision{{raise, weekly}, {weekly, raise}} {
			terms := unwind(now, trk, revisions)
			if len(terms) != 2 {
				t.Fatalf("terms are %+v", terms)
			}
			if terms[0].Def != old || terms[0].Trk.Target != q("100") || terms[1].Def != now || terms[1].From != day("2027-01-01") {
				t.Errorf("terms are %+v", terms)
			}
			if segs := segmentsOf(terms, d.StartOn); len(segs) != 2 {
				t.Errorf("the segments are %+v", segs)
			}
		}
		// Of two edits of one field on one day, the one handed in last is
		// the newer: undone first, so the older one's old value is the term's.
		twice := []Revision{
			{EffectiveOn: day("2027-01-01"), Field: FieldTarget, OldMilli: q("100")},
			{EffectiveOn: day("2027-01-01"), Field: FieldTarget, OldMilli: q("120")},
		}
		if terms := unwind(d, trk, twice); len(terms) != 2 || terms[0].Trk.Target != q("100") {
			t.Errorf("terms are %+v", terms)
		}
	})

	t.Run("a revision after the day asked about is never looked at", func(t *testing.T) {
		t.Parallel()
		terms := unwind(d, trk, []Revision{raise})
		st := stretchAt(terms, day("2026-12-15"))
		if len(st.Terms) != 1 || st.Terms[0].Trk.Target != q("100") {
			t.Errorf("the stretch is %+v", st)
		}
		if segs := segmentsOf(st.Terms, st.Start); len(segs) != 1 || !segs[0].To.IsZero() {
			t.Errorf("the segments are %+v", segs)
		}
		// A day before the goal's first is still its first term.
		if st := stretchAt(terms, day("2026-10-01")); len(st.Terms) != 1 || st.Terms[0].Trk.Target != q("100") {
			t.Errorf("the stretch before the start is %+v", st)
		}
	})

	t.Run("every field is undone", func(t *testing.T) {
		t.Parallel()
		now := Definition{
			Shape: ShapeTotal, Frame: FrameRepeating, Period: PeriodWeek, Rhythm: RhythmEach, Weekdays: 5,
			StartOn: day("2027-01-04"), DueOn: day("2027-06-30"), CatchUp: true,
		}
		track := Track{HasTarget: true, Target: q("3"), Start: q("10"), HasFloor: true, Floor: q("5")}
		on := day("2027-03-01")
		terms := unwind(now, track, []Revision{
			{EffectiveOn: on, Field: FieldTarget, OldIsEmpty: true},
			{EffectiveOn: on, Field: FieldStart, OldMilli: q("12")},
			{EffectiveOn: on, Field: FieldFloor, OldIsEmpty: true},
			{EffectiveOn: on, Field: FieldDueOn},
			{EffectiveOn: on, Field: FieldStartOn, OldDate: day("2027-01-11")},
			{EffectiveOn: on, Field: FieldFrame, OldText: "by_date"},
			{EffectiveOn: on, Field: FieldPeriod, OldText: ""},
			{EffectiveOn: on, Field: FieldWeekdays, OldWeekdays: 0},
			{EffectiveOn: on, Field: FieldRhythm, OldText: "month"},
			{EffectiveOn: on, Field: FieldCatchUp, OldBool: false},
			{EffectiveOn: on, Field: "type_key", OldText: "count"},
		})
		wantDef := Definition{Shape: ShapeTotal, Frame: FrameByDate, Rhythm: RhythmMonth, StartOn: day("2027-01-11")}
		wantTrk := Track{Start: q("12")}
		if len(terms) != 2 || terms[0].Def != wantDef || !reflect.DeepEqual(terms[0].Trk, wantTrk) || terms[0].From != day("2027-01-11") {
			t.Errorf("the first term is %+v", terms[0])
		}
		if terms[1].Def != now || !reflect.DeepEqual(terms[1].Trk, track) {
			t.Errorf("the second term is %+v", terms[1])
		}
	})

	t.Run("a change of frame or period starts a new stretch", func(t *testing.T) {
		t.Parallel()
		now := Definition{
			Shape: ShapeTotal, Frame: FrameRepeating, Period: PeriodMonth, Rhythm: RhythmWeek,
			StartOn: day("2027-01-01"),
		}
		revisions := []Revision{
			{EffectiveOn: day("2027-03-01"), Field: FieldTarget, OldMilli: q("90")},
			{EffectiveOn: day("2027-06-01"), Field: FieldFrame, OldText: "by_date"},
			{EffectiveOn: day("2027-06-01"), Field: FieldPeriod, OldText: ""},
			{EffectiveOn: day("2027-06-01"), Field: FieldDueOn, OldDate: day("2027-12-31")},
			{EffectiveOn: day("2027-09-01"), Field: FieldTarget, OldMilli: q("40")},
			{EffectiveOn: day("2027-11-01"), Field: FieldPeriod, OldText: "month"},
		}
		later := now
		later.Period = PeriodYear
		terms := unwind(later, target("500"), revisions)
		if len(terms) != 5 {
			t.Fatalf("terms are %+v", terms)
		}
		cases := []struct {
			on, start string
			terms     int
			target    string
		}{
			{"2027-02-15", "2027-01-01", 1, "90"},
			{"2027-05-31", "2027-01-01", 2, "40"},
			{"2027-06-01", "2027-06-01", 1, "40"},
			{"2027-10-31", "2027-06-01", 2, "500"},
			{"2027-11-01", "2027-11-01", 1, "500"},
			{"2028-03-01", "2027-11-01", 1, "500"},
		}
		for _, c := range cases {
			st := stretchAt(terms, day(c.on))
			in := st.Terms[len(st.Terms)-1]
			if st.Start != day(c.start) || len(st.Terms) != c.terms || in.Trk.Target != q(c.target) {
				t.Errorf("on %s the stretch starts %s with %d terms and target %s, want %s, %d and %s",
					c.on, st.Start, len(st.Terms), in.Trk.Target.Format(0), c.start, c.terms, c.target)
			}
		}
	})

	t.Run("segments", func(t *testing.T) {
		t.Parallel()
		// Raised in December and again in February, with an edit of the
		// floor between them that changes no pace.
		revisions := []Revision{
			{EffectiveOn: day("2026-12-01"), Field: FieldTarget, OldMilli: q("100")},
			{EffectiveOn: day("2027-01-01"), Field: FieldFloor, OldIsEmpty: true},
			{EffectiveOn: day("2027-02-01"), Field: FieldTarget, OldMilli: q("120")},
		}
		terms := unwind(d, Track{HasTarget: true, Target: q("150"), HasFloor: true, Floor: q("1")}, revisions)
		if len(terms) != 4 {
			t.Fatalf("terms are %+v", terms)
		}
		segs := segmentsOf(terms, d.StartOn)
		if len(segs) != 3 {
			t.Fatalf("the segments are %+v", segs)
		}
		want := []struct{ from, to, target string }{
			{"2026-11-01", "2026-11-30", "100"},
			{"2026-12-01", "2027-01-31", "120"},
			{"2027-02-01", "", "150"},
		}
		for i, w := range want {
			to := ""
			if !segs[i].To.IsZero() {
				to = segs[i].To.String()
			}
			if segs[i].From != day(w.from) || to != w.to || segs[i].Term.Trk.Target != q(w.target) {
				t.Errorf("segment %d is %s to %q with target %s, want %s to %q with %s",
					i, segs[i].From, to, segs[i].Term.Trk.Target.Format(0), w.from, w.to, w.target)
			}
		}
		// The middle run is the newer of its two terms: the one with a floor.
		if !segs[1].Term.Trk.HasFloor {
			t.Error("the middle segment is not its newest term")
		}
		// A window that begins in January holds nothing of the first two terms.
		segs = segmentsOf(terms, day("2027-01-01"))
		if len(segs) != 2 || segs[0].From != day("2027-01-01") || segs[0].To != day("2027-01-31") || segs[1].From != day("2027-02-01") {
			t.Errorf("from January the segments are %+v", segs)
		}
		// A change of start value, rhythm or end date is a new segment too.
		for _, r := range []Revision{
			{EffectiveOn: day("2027-01-01"), Field: FieldStart, OldMilli: q("5")},
			{EffectiveOn: day("2027-01-01"), Field: FieldRhythm, OldText: "week"},
			{EffectiveOn: day("2027-01-01"), Field: FieldDueOn, OldDate: day("2027-06-30")},
			{EffectiveOn: day("2027-01-01"), Field: FieldTarget, OldIsEmpty: true, OldMilli: q("150")},
		} {
			if segs := segmentsOf(unwind(d, trk, []Revision{r}), d.StartOn); len(segs) != 2 {
				t.Errorf("a change of %s makes %d segments", r.Field, len(segs))
			}
		}
	})
}
