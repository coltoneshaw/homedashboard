package score

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// The 2.3 rows of group I that look back.
func TestWithin(t *testing.T) {
	t.Parallel()

	t.Run("overlap", func(t *testing.T) {
		t.Parallel()
		first, last, ok := Overlap(day("2026-03-01"), day("2028-06-30"), day("2027-01-01"), day("2027-12-31"))
		if !ok || first != day("2027-01-01") || last != day("2027-12-31") {
			t.Errorf("a life over 2027 overlaps it as %s to %s (%t)", first, last, ok)
		}
		if _, _, ok := Overlap(day("2026-03-01"), day("2026-12-31"), day("2027-01-01"), day("2027-12-31")); ok {
			t.Error("a life that ended in 2026 overlaps 2027")
		}
		for _, from := range []string{"2026-03-01", "2027-06-01", "2031-01-01"} {
			first, last, ok := Overlap(day("2026-03-01"), dates.Date{}, day(from), day(from).AddDays(30))
			if !ok || first != day(from) || last != day(from).AddDays(30) {
				t.Errorf("a life still running does not overlap the month from %s: %s to %s (%t)", from, first, last, ok)
			}
		}
		if first, _, ok := Overlap(day("2026-03-01"), dates.Date{}, day("2026-01-01"), day("2026-12-31")); !ok || first != day("2026-03-01") {
			t.Errorf("a life that began inside a range overlaps it from %s (%t)", first, ok)
		}

		long := with(tenMilesAWeek(), func(d *Definition) { d.StartOn, d.DueOn = day("2026-03-02"), day("2028-06-30") })
		got := Within(long, target("10"), nil, nil, nil, nil, day("2027-01-01"), day("2027-12-31"))
		if len(got) != 1 || !got[0].StartsBefore || !got[0].RunsOn || got[0].From != day("2027-01-01") || got[0].To != day("2027-12-31") {
			t.Errorf("2027 of a life from 2026 to 2028 is %+v", got)
		}
		ended := with(long, func(d *Definition) { d.DueOn = day("2026-12-31") })
		if got := Within(ended, target("10"), nil, nil, nil, nil, day("2027-01-01"), day("2027-12-31")); len(got) != 0 {
			t.Errorf("a life that ended in 2026 has %+v in 2027", got)
		}
	})

	t.Run("the_week_that_straddles_new_year_is_scored_once", func(t *testing.T) {
		t.Parallel()
		entries := []Entry{add("2027-12-29", "10"), add("2027-12-20", "10")}
		y2027 := Within(tenMilesAWeek(), target("10"), nil, entries, nil, nil, day("2027-01-01"), day("2027-12-31"))
		if len(y2027) != 1 {
			t.Fatalf("2027 is %d stretches", len(y2027))
		}
		marks := y2027[0].Marks
		if len(marks) != 51 || marks[0].From != day("2027-01-04") || marks[50] != (Mark{From: day("2027-12-20"), To: day("2027-12-26"), Outcome: Hit}) {
			t.Errorf("2027 holds %d marks, the last %+v", len(marks), marks[len(marks)-1])
		}
		if y2027[0].Hits != 1 || y2027[0].Misses != 50 || y2027[0].StartsBefore || !y2027[0].RunsOn {
			t.Errorf("2027 is %+v", y2027[0])
		}
		same(t, "added in 2027", y2027[0].Added, q("20"))

		y2028 := Within(tenMilesAWeek(), target("10"), nil, entries, nil, nil, day("2028-01-01"), day("2028-12-31"))
		if len(y2028) != 1 || len(y2028[0].Marks) == 0 {
			t.Fatalf("2028 is %+v", y2028)
		}
		if first := y2028[0].Marks[0]; first != (Mark{From: day("2027-12-27"), To: day("2028-01-02"), Outcome: Hit}) {
			t.Errorf("2028's first mark is %+v", first)
		}
		if !y2028[0].StartsBefore {
			t.Error("2028 does not know the goal began before it")
		}
		same(t, "added in 2028", y2028[0].Added, 0)
	})

	t.Run("a_period_changed_mid_week", func(t *testing.T) {
		t.Parallel()
		// Three a week, changed on Wednesday 16 June 2027 to twelve a month:
		// the part-week 14 to 15 June and the rest of June are both left out.
		monthly := with(threeAWeek(), func(d *Definition) { d.Period, d.Rhythm = PeriodMonth, RhythmMonth })
		change := []Revision{
			{EffectiveOn: day("2027-06-16"), Field: FieldPeriod, OldText: "week"},
			{EffectiveOn: day("2027-06-16"), Field: FieldRhythm, OldText: "week"},
			{EffectiveOn: day("2027-06-16"), Field: FieldTarget, OldMilli: q("3")},
		}
		ticked := ticksOn("2027-06-01", "2027-06-02", "2027-06-03", "2027-06-08", "2027-06-09", "2027-06-10", "2027-06-14", "2027-06-15", "2027-06-17")
		got := Within(monthly, target("12"), nil, ticked, change, nil, day("2027-06-01"), day("2027-06-30"))
		if len(got) != 2 {
			t.Fatalf("June is %d stretches: %+v", len(got), got)
		}
		weeks, months := got[0], got[1]
		want := []Mark{
			{From: day("2027-05-31"), To: day("2027-06-06"), Outcome: Hit},
			{From: day("2027-06-07"), To: day("2027-06-13"), Outcome: Hit},
			{From: day("2027-06-14"), To: day("2027-06-15"), Outcome: LeftOut},
		}
		if len(weeks.Marks) != 3 || weeks.Marks[0] != want[0] || weeks.Marks[1] != want[1] || weeks.Marks[2] != want[2] {
			t.Errorf("the weeks of June are %+v", weeks.Marks)
		}
		if weeks.From != day("2027-06-01") || weeks.To != day("2027-06-15") || !weeks.StartsBefore || weeks.RunsOn || weeks.Hits != 2 || weeks.Family != FamilyStandsAlone {
			t.Errorf("the weeks are %+v", weeks)
		}
		same(t, "ticked in the weeks", weeks.Added, q("8"))
		if len(months.Marks) != 1 || months.Marks[0] != (Mark{From: day("2027-06-16"), To: day("2027-06-30"), Outcome: LeftOut}) {
			t.Errorf("the rest of June is %+v", months.Marks)
		}
		if months.From != day("2027-06-16") || months.StartsBefore || !months.RunsOn || months.Hits != 0 || months.Misses != 0 {
			t.Errorf("the months are %+v", months)
		}
		same(t, "ticked in the months", months.Added, q("1"))
	})

	t.Run("a paced goal is told by its periods", func(t *testing.T) {
		t.Parallel()
		got := Within(twelveAYear(), target("12"), nil, oneEachMonth(12), nil, nil, day("2027-01-01"), day("2028-12-31"))
		if len(got) != 1 || len(got[0].Marks) != 2 || got[0].Marks[0].Outcome != Hit || got[0].Marks[1].Outcome != Missed {
			t.Fatalf("2027 and 2028 are %+v", got)
		}
		if got[0].Family != FamilyAddsUp || got[0].Hits != 1 || got[0].Misses != 1 {
			t.Errorf("the stretch is %+v", got[0])
		}
		same(t, "added", got[0].Added, q("12"))
	})

	t.Run("a goal by a date has no marks", func(t *testing.T) {
		t.Parallel()
		got := Within(hundredByMarch(), target("100"), nil, monthEnds(5), nil, nil, day("2027-01-01"), day("2027-12-31"))
		if len(got) != 1 || got[0].Marks != nil || got[0].From != day("2027-01-01") || got[0].To != day("2027-03-31") || got[0].RunsOn || !got[0].StartsBefore {
			t.Errorf("2027 of a hundred by March is %+v", got)
		}
		same(t, "added in 2027", got[0].Added, q("60"))
	})

	t.Run("caught up the way Score says", func(t *testing.T) {
		t.Parallel()
		on := with(tenMilesAWeek(), func(d *Definition) { d.CatchUp = true })
		got := Within(on, target("10"), nil, milesFrom("10", "9", "11"), nil, nil, day("2027-01-01"), day("2027-01-24"))
		if len(got) != 1 || len(got[0].Marks) != 3 || got[0].Marks[1].Outcome != CaughtUp || got[0].Hits != 3 {
			t.Errorf("January is %+v", got)
		}
	})

	t.Run("a level and a list", func(t *testing.T) {
		t.Parallel()
		up := Track{HasTarget: true, Start: q("1000"), Target: q("2200")}
		readings := []Entry{add("2027-02-20", "1200"), add("2027-05-10", "1150"), add("2027-08-10", "1500")}
		got := Within(fund(), up, nil, readings, nil, nil, day("2027-03-01"), day("2027-06-30"))
		if len(got) != 1 || got[0].Marks != nil {
			t.Fatalf("a fund is %+v", got)
		}
		same(t, "a fund that slipped back", got[0].Added, q("-50"))

		steps := []Step{{ID: 1, Order: 1}, {ID: 2, Order: 2}, {ID: 3, Order: 3, IsGate: true}}
		ticks := []Entry{stepDone("2027-01-10", 1), stepDone("2027-02-10", 2), stepDone("2027-02-12", 1), stepDone("2027-02-14", 3)}
		got = Within(checklist("2027-01-01", "2027-03-31"), Track{}, steps, ticks, nil, nil, day("2027-02-01"), day("2027-02-28"))
		if len(got) != 1 {
			t.Fatalf("a checklist is %+v", got)
		}
		same(t, "steps first ticked in February", got[0].Added, q("1"))

		countdown := Definition{Shape: ShapeDate, Frame: FrameByDate, Rhythm: RhythmWhole, StartOn: day("2027-12-01"), DueOn: day("2027-12-25")}
		got = Within(countdown, Track{}, nil, nil, nil, nil, day("2027-12-01"), day("2027-12-31"))
		if len(got) != 1 || got[0].Family != FamilyNone || got[0].Added != 0 || got[0].Marks != nil {
			t.Errorf("a countdown is %+v", got)
		}
	})

	t.Run("an open log is told by its weeks", func(t *testing.T) {
		t.Parallel()
		got := Within(wrensLog(), target("100"), nil, []Entry{add("2027-01-05", "30"), add("2027-01-21", "25")}, nil, nil, day("2027-01-01"), day("2027-01-31"))
		if len(got) != 1 || len(got[0].Marks) != 4 || got[0].Hits != 2 || got[0].Misses != 2 || got[0].Family != FamilyNone {
			t.Errorf("January is %+v", got)
		}
	})

	t.Run("a closed goal is told as Score tells it", func(t *testing.T) {
		t.Parallel()
		closed := with(tenMilesAWeek(), func(d *Definition) { d.ScoreUntil = day("2027-01-20") })
		got := Within(closed, target("10"), nil, milesFrom("10", "10", "10"), nil, nil, day("2027-01-01"), day("2027-12-31"))
		if len(got) != 1 || len(got[0].Marks) != 2 || got[0].To != day("2027-01-20") || got[0].RunsOn {
			t.Errorf("a goal closed on 20 January is %+v", got)
		}
		f := Score(closed, target("10"), nil, milesFrom("10", "10", "10"), nil, nil, day("2027-06-01"))
		if len(f.Record) != len(got[0].Marks) {
			t.Errorf("Score's record is %v and Within's marks %v", f.Record, got[0].Marks)
		}
	})

	t.Run("nothing to look back on", func(t *testing.T) {
		t.Parallel()
		if got := Within(tenMilesAWeek(), target("10"), nil, nil, nil, nil, day("2027-02-01"), day("2027-01-01")); got != nil {
			t.Errorf("a range that ends before it begins is %+v", got)
		}
		if got := Within(Definition{Shape: "wish"}, target("10"), nil, nil, nil, nil, day("2027-01-01"), day("2027-12-31")); got != nil {
			t.Errorf("a refused definition is %+v", got)
		}
		// A term that was not valid has no rule and no marks.
		was := []Revision{{EffectiveOn: day("2027-01-01"), Field: FieldRhythm, OldText: "hourly"}}
		got := Within(hundredByMarch(), target("100"), nil, monthEnds(1), was, nil, day("2026-11-01"), day("2026-11-30"))
		if len(got) != 1 || got[0].Family != FamilyNone || got[0].Marks != nil {
			t.Errorf("a refused term is %+v", got)
		}
		same(t, "added under a refused term", got[0].Added, q("20"))
	})
}
