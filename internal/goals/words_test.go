package goals

import (
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// sentenceRow is every sentence a family meets for one goal when the amount
// done is n of 2, the amount asked is n and the pace is n.
type sentenceRow struct {
	name                                     string
	n                                        int64
	standing, standingWords, pace, paceShort string
	running, ask, askShort                   string
}

// TestSentencesAtZeroOneAndTwo lists the exact sentences of each goal type
// at 0, 1 and 2, daily, weekly, monthly and one-off: a number beside a noun
// is singular only beside exactly one, and the period is the goal's own.
func TestSentencesAtZeroOneAndTwo(t *testing.T) {
	t.Parallel()
	reg, err := types.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	repeating := func(r score.Rhythm, p score.Period, days score.Weekdays) score.Definition {
		return score.Definition{Shape: score.ShapeTotal, Frame: score.FrameRepeating, Period: p, Rhythm: r, Weekdays: days}
	}
	goals := []struct {
		name, key, unit string
		def             score.Definition
	}{
		{"habit weekly", "habit", "times", repeating(score.RhythmEach, score.PeriodWeek, 0)},
		{"habit on set days", "habit", "times", repeating(score.RhythmEach, score.PeriodWeek, 1|4)},
		{"habit daily", "habit", "times", repeating(score.RhythmEach, score.PeriodDay, 0)},
		{"habit monthly", "habit", "times", repeating(score.RhythmEach, score.PeriodMonth, 0)},
		{"count weekly", "count", "pull-ups", repeating(score.RhythmWeek, score.PeriodWeek, 0)},
		{"count daily", "count", "pull-ups", repeating(score.RhythmDay, score.PeriodDay, 0)},
		{"count monthly", "count", "pull-ups", repeating(score.RhythmMonth, score.PeriodMonth, 0)},
		{"count one-off", "count", "pull-ups", score.Definition{Shape: score.ShapeTotal, Frame: score.FrameByDate, Rhythm: score.RhythmWeek}},
		{"count one-off by item", "count", "pull-ups", score.Definition{Shape: score.ShapeTotal, Frame: score.FrameByDate, Rhythm: score.RhythmEach}},
		{"count open", "count", "pull-ups", score.Definition{Shape: score.ShapeTotal, Frame: score.FrameOpen, Rhythm: score.RhythmWhole}},
		{"measure monthly", "measure", "pounds", score.Definition{Shape: score.ShapeLevel, Frame: score.FrameByDate, Rhythm: score.RhythmMonth}},
		{"measure open", "measure", "pounds", score.Definition{Shape: score.ShapeLevel, Frame: score.FrameOpen, Rhythm: score.RhythmWhole}},
		{"checklist one-off", "checklist", "steps", score.Definition{Shape: score.ShapeSteps, Frame: score.FrameByDate, Rhythm: score.RhythmEach}},
	}
	want := []sentenceRow{
		{"habit weekly", 0, "0 of 2 times", "Under way", "2 times a week", "2 a week", "0 of 2 times this week", "", ""},
		{"habit weekly", 1, "1 of 2 times", "Under way", "2 times a week", "2 a week", "1 of 2 times this week", "1 more by Tue, Jan 5", "+1"},
		{"habit weekly", 2, "2 of 2 times", "Under way", "2 times a week", "2 a week", "2 of 2 times this week", "2 more by Tue, Jan 5", "+2"},
		{"habit on set days", 0, "0 of 2 times", "Under way", "2 times a week", "2 a week", "0 of 2 times this week", "", ""},
		{"habit on set days", 1, "1 of 2 times", "Under way", "2 times a week", "2 a week", "1 of 2 times this week", "1 more by Tue, Jan 5", "+1"},
		{"habit on set days", 2, "2 of 2 times", "Under way", "2 times a week", "2 a week", "2 of 2 times this week", "2 more by Tue, Jan 5", "+2"},
		{"habit daily", 0, "0 of 2 times", "Under way", "2 times a day", "2 a day", "0 of 2 times today", "", ""},
		{"habit daily", 1, "1 of 2 times", "Under way", "2 times a day", "2 a day", "1 of 2 times today", "1 more by Tue, Jan 5", "+1"},
		{"habit daily", 2, "2 of 2 times", "Under way", "2 times a day", "2 a day", "2 of 2 times today", "2 more by Tue, Jan 5", "+2"},
		{"habit monthly", 0, "0 of 2 times", "Under way", "2 times a month", "2 a month", "0 of 2 times this month", "", ""},
		{"habit monthly", 1, "1 of 2 times", "Under way", "2 times a month", "2 a month", "1 of 2 times this month", "1 more by Tue, Jan 5", "+1"},
		{"habit monthly", 2, "2 of 2 times", "Under way", "2 times a month", "2 a month", "2 of 2 times this month", "2 more by Tue, Jan 5", "+2"},
		{"count weekly", 0, "0 of 2 pull-ups", "Under way", "0 pull-ups each week", "0 a week", "0 of 2 pull-ups this week", "", ""},
		{"count weekly", 1, "1 of 2 pull-ups", "Under way", "1 pull-up each week", "1 a week", "1 of 2 pull-ups this week", "Add 1 pull-up by Tue, Jan 5", "+1"},
		{"count weekly", 2, "2 of 2 pull-ups", "Under way", "2 pull-ups each week", "2 a week", "2 of 2 pull-ups this week", "Add 2 pull-ups by Tue, Jan 5", "+2"},
		{"count daily", 0, "0 of 2 pull-ups", "Under way", "0 pull-ups each day", "0 a day", "0 of 2 pull-ups today", "", ""},
		{"count daily", 1, "1 of 2 pull-ups", "Under way", "1 pull-up each day", "1 a day", "1 of 2 pull-ups today", "Add 1 pull-up by Tue, Jan 5", "+1"},
		{"count daily", 2, "2 of 2 pull-ups", "Under way", "2 pull-ups each day", "2 a day", "2 of 2 pull-ups today", "Add 2 pull-ups by Tue, Jan 5", "+2"},
		{"count monthly", 0, "0 of 2 pull-ups", "Under way", "0 pull-ups each month", "0 a month", "0 of 2 pull-ups this month", "", ""},
		{"count monthly", 1, "1 of 2 pull-ups", "Under way", "1 pull-up each month", "1 a month", "1 of 2 pull-ups this month", "Add 1 pull-up by Tue, Jan 5", "+1"},
		{"count monthly", 2, "2 of 2 pull-ups", "Under way", "2 pull-ups each month", "2 a month", "2 of 2 pull-ups this month", "Add 2 pull-ups by Tue, Jan 5", "+2"},
		{"count one-off", 0, "0 of 2 pull-ups", "Under way", "0 pull-ups each week", "0 a week", "0 of 2 pull-ups this week", "", ""},
		{"count one-off", 1, "1 of 2 pull-ups", "Under way", "1 pull-up each week", "1 a week", "1 of 2 pull-ups this week", "Add 1 pull-up by Tue, Jan 5", "+1"},
		{"count one-off", 2, "2 of 2 pull-ups", "Under way", "2 pull-ups each week", "2 a week", "2 of 2 pull-ups this week", "Add 2 pull-ups by Tue, Jan 5", "+2"},
		{"count one-off by item", 0, "0 of 2 pull-ups", "Under way", "0 pull-ups each time", "0 a time", "0 of 2 pull-ups this time", "", ""},
		{"count one-off by item", 1, "1 of 2 pull-ups", "Under way", "1 pull-up each time", "1 a time", "1 of 2 pull-ups this time", "Add 1 pull-up by Tue, Jan 5", "+1"},
		{"count one-off by item", 2, "2 of 2 pull-ups", "Under way", "2 pull-ups each time", "2 a time", "2 of 2 pull-ups this time", "Add 2 pull-ups by Tue, Jan 5", "+2"},
		{"count open", 0, "0 of 2 pull-ups", "Under way", "0 pull-ups each stretch", "0 a stretch", "0 of 2 pull-ups this stretch", "", ""},
		{"count open", 1, "1 of 2 pull-ups", "Under way", "1 pull-up each stretch", "1 a stretch", "1 of 2 pull-ups this stretch", "Add 1 pull-up by Tue, Jan 5", "+1"},
		{"count open", 2, "2 of 2 pull-ups", "Under way", "2 pull-ups each stretch", "2 a stretch", "2 of 2 pull-ups this stretch", "Add 2 pull-ups by Tue, Jan 5", "+2"},
		{"measure monthly", 0, "0 of 2 pounds", "Moving along", "0 pounds closer each month", "0 a month", "No closer yet this month", "", ""},
		{"measure monthly", 1, "1 of 2 pounds", "Moving along", "1 pound closer each month", "1 a month", "1 pound closer this month", "Get 1 pound closer by Tue, Jan 5", "1 closer"},
		{"measure monthly", 2, "2 of 2 pounds", "Moving along", "2 pounds closer each month", "2 a month", "2 pounds closer this month", "Get 2 pounds closer by Tue, Jan 5", "2 closer"},
		{"measure open", 0, "0 of 2 pounds", "Moving along", "0 pounds closer each stretch", "0 a stretch", "No closer yet this stretch", "", ""},
		{"measure open", 1, "1 of 2 pounds", "Moving along", "1 pound closer each stretch", "1 a stretch", "1 pound closer this stretch", "Get 1 pound closer by Tue, Jan 5", "1 closer"},
		{"measure open", 2, "2 of 2 pounds", "Moving along", "2 pounds closer each stretch", "2 a stretch", "2 pounds closer this stretch", "Get 2 pounds closer by Tue, Jan 5", "2 closer"},
		{"checklist one-off", 0, "0 of 2 steps", "Some steps done", "0 steps each time", "0 a time", "0 of 2 steps this time", "", ""},
		{"checklist one-off", 1, "1 of 2 steps", "Some steps done", "1 step each time", "1 a time", "1 of 2 steps this time", "Next step by Tue, Jan 5", "Next"},
		{"checklist one-off", 2, "2 of 2 steps", "Some steps done", "2 steps each time", "2 a time", "2 of 2 steps this time", "Next step by Tue, Jan 5", "Next"},
	}
	i := 0
	for _, g := range goals {
		typ, _ := reg.Get(g.key)
		w := wording{words: typ.Words, unit: g.unit, def: g.def, shape: g.def.Shape, today: dates.New(2027, time.January, 4)}
		for n := int64(0); n <= 2; n++ {
			q, two := quantity.Whole(n), quantity.Whole(2)
			facts := score.Facts{HasTarget: true, Done: q, Of: two, Current: q, Share: q, Running: &score.Running{Done: q, Of: two}}
			standing, standingWords := w.standing(facts, score.Track{HasTarget: true, Target: two})
			pace := w.pace(facts)
			running := w.running(facts)
			got := sentenceRow{
				name: g.name, n: n, standing: standing, standingWords: standingWords,
				pace: pace.Text, paceShort: pace.Short, running: running.Label,
			}
			if ask := w.ask(score.Facts{Ask: &score.Ask{Amount: q, By: dates.New(2027, time.January, 5)}}); ask != nil {
				got.ask, got.askShort = ask.Text, ask.Short
			}
			if i >= len(want) || got != want[i] {
				t.Errorf("%s at %d:\n got  %+v\n want %+v", g.name, n, got, want[min(i, len(want)-1)])
			}
			i++
		}
	}
}

// TestPaceOfAHabit is what "N times a week" says for what the period holds:
// the number is the period's, never one item, and the period is a word.
func TestPaceOfAHabit(t *testing.T) {
	t.Parallel()
	reg, err := types.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	habit, _ := reg.Get("habit")
	for _, tc := range []struct {
		name   string
		period score.Period
		held   int64
		want   string
		short  string
	}{
		{"one a week", score.PeriodWeek, 1, "1 time a week", "1 a week"},
		{"three a week", score.PeriodWeek, 3, "3 times a week", "3 a week"},
		{"one a day", score.PeriodDay, 1, "1 time a day", "1 a day"},
		{"two a day", score.PeriodDay, 2, "2 times a day", "2 a day"},
		{"four a month", score.PeriodMonth, 4, "4 times a month", "4 a month"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			def := score.Definition{Shape: score.ShapeTotal, Frame: score.FrameRepeating, Period: tc.period, Rhythm: score.RhythmEach}
			w := wording{words: habit.Words, unit: "times", def: def, shape: def.Shape}
			held := quantity.Whole(tc.held)
			pace := w.pace(score.Facts{Share: quantity.Whole(1), Running: &score.Running{Of: held}})
			if pace.Text != tc.want || pace.Short != tc.short {
				t.Errorf("pace = %q, %q; want %q, %q", pace.Text, pace.Short, tc.want, tc.short)
			}
		})
	}
}

// TestSingularUnit holds what the singular rule does with the words a parent
// types, including the words it leaves alone.
func TestSingularUnit(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ in, want string }{
		{"pull-ups", "pull-up"},
		{"push-ups", "push-up"},
		{"minutes", "minute"},
		{"pages", "page"},
		{"glasses", "glass"},
		{"glasses of water", "glass of water"},
		{"laps", "lap"},
		{"miles", "mile"},
		{"books", "book"},
		{"dollars", "dollar"},
		{"classes", "class"},
		{"berries", "berries"},
		{"feet", "feet"},
		{"km", "km"},
		{"KM", "KM"},
		{"sheep", "sheep"},
		{"times", "time"},
		{"headaches", "headaches"},
		{"potatoes", "potatoes"},
		{"loaves", "loaves"},
		{"buses", "buses"},
		{"quizzes", "quizzes"},
		{"boxes", "box"},
		{"dishes", "dish"},
		{"lunches", "lunches"},
		{"lbs", "lbs"},
		{"mins", "min"},
		{"Pages", "Page"},
		{"Pull-Ups", "Pull-Up"},
		{"bonus", "bonus"},
		{"glass", "glass"},
		{"", ""},
		{"page", "page"},
	} {
		if got := singularUnit(tc.in); got != tc.want {
			t.Errorf("singularUnit(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestUnitBesideTheNumber is that the unit agrees with the number just
// before it, not with another one in the sentence.
func TestUnitBesideTheNumber(t *testing.T) {
	t.Parallel()
	one, two := quantity.Whole(1), quantity.Whole(2)
	for _, tc := range []struct {
		template string
		nums     map[string]quantity.Quantity
		want     string
	}{
		{"{done} {unit} of {of} so far", map[string]quantity.Quantity{"{done}": one, "{of}": two}, "{done} pull-up of {of} so far"},
		{"{done} of {of} {unit}", map[string]quantity.Quantity{"{done}": one, "{of}": two}, "{done} of {of} pull-ups"},
		{"{done} of {of} {unit}", map[string]quantity.Quantity{"{done}": two, "{of}": one}, "{done} of {of} pull-up"},
		{"Add {left} {unit} by {by}", map[string]quantity.Quantity{"{left}": quantity.Scale / 2}, "Add {left} pull-ups by {by}"},
		{"Done {unit}", map[string]quantity.Quantity{"{left}": one}, "Done pull-ups"},
	} {
		if got := unitBeside(tc.template, "pull-ups", tc.nums); got != tc.want {
			t.Errorf("unitBeside(%q) = %q, want %q", tc.template, got, tc.want)
		}
	}
}

// TestChipOfADailyGoal is that a daily goal is done today, not "this day".
func TestChipOfADailyGoal(t *testing.T) {
	t.Parallel()
	daily := score.Definition{Shape: score.ShapeTotal, Frame: score.FrameRepeating, Period: score.PeriodDay, Rhythm: score.RhythmDay}
	for _, tc := range []struct {
		name  string
		facts score.Facts
		past  bool
		want  string
	}{
		{"done", score.Facts{Family: score.FamilyAddsUp, Health: score.OnTrack, Reason: score.ReasonDone}, false, "Done today"},
		{"over", score.Facts{Family: score.FamilyAddsUp, Health: score.Over, Reason: score.ReasonCapPassed}, false, "Over today"},
		{"done, a past day", score.Facts{Family: score.FamilyAddsUp, Health: score.OnTrack, Reason: score.ReasonDone}, true, "Done that day"},
		{"over, a past day", score.Facts{Family: score.FamilyAddsUp, Health: score.Over, Reason: score.ReasonCapPassed}, true, "Over that day"},
	} {
		if got, _ := chip(tc.facts, daily, tc.past); got != tc.want {
			t.Errorf("%s: chip = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestThisDayOfAPastDay is that "this day" reads "today" only for today.
func TestThisDayOfAPastDay(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		past bool
		want string
	}{
		{false, "1 of 2 times today"},
		{true, "1 of 2 times that day"},
	} {
		if got := thisDay("1 of 2 times this day", tc.past); got != tc.want {
			t.Errorf("thisDay(past=%v) = %q, want %q", tc.past, got, tc.want)
		}
	}
}

// TestRunningLineOfALevelThatHasNotMoved is the exact running sentence of a
// level whose reading has not moved, or moved the wrong way, this window: it
// comes from the type's templates like every other running line.
func TestRunningLineOfALevelThatHasNotMoved(t *testing.T) {
	t.Parallel()
	reg, err := types.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	typ, _ := reg.Get("measure")
	for _, tc := range []struct {
		name          string
		window        score.Rhythm
		done          int64
		label, inWord string
	}{
		{"month, unmoved", score.RhythmMonth, 0, "No closer yet this month", "Not moving this month"},
		{"month, wrong way", score.RhythmMonth, -2, "No closer yet this month", "Not moving this month"},
		{"week, unmoved", score.RhythmWeek, 0, "No closer yet this week", "Not moving this week"},
		{"week, wrong way", score.RhythmWeek, -2, "No closer yet this week", "Not moving this week"},
		{"year, unmoved", score.RhythmYear, 0, "No closer yet this year", "Not moving this year"},
		{"year, wrong way", score.RhythmYear, -2, "No closer yet this year", "Not moving this year"},
		{"month, moved", score.RhythmMonth, 2, "2 pounds closer this month", "Moving this month"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			def := score.Definition{Shape: score.ShapeLevel, Frame: score.FrameByDate, Rhythm: tc.window}
			w := wording{words: typ.Words, unit: "pounds", def: def, shape: def.Shape, today: dates.New(2027, time.January, 4)}
			got := w.running(score.Facts{HasTarget: true, Family: score.FamilyAddsUp, Running: &score.Running{Done: quantity.Whole(tc.done), Of: quantity.Whole(5)}})
			if got.Label != tc.label || got.LabelInWords != tc.inWord {
				t.Errorf("got %q / %q, want %q / %q", got.Label, got.LabelInWords, tc.label, tc.inWord)
			}
		})
	}
}
