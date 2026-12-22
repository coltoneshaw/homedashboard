package goals

import (
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// days builds the kernel's run of days from two days of January 2027.
func days(from, to int) score.Skip {
	return score.Skip{From: dates.New(2027, 1, from), To: dates.New(2027, 1, to)}
}

func in2027(day int) dates.Date { return dates.New(2027, 1, day) }

// TestWhichSkipsApplyToATrack is one case for each row of 02-model.md section
// 10's table, and the reading of a week of time away by what a goal is judged
// by. No server, no database: the rows are made by hand.
func TestWhichSkipsApplyToATrack(t *testing.T) {
	t.Parallel()
	const finn, wren, alex int64 = 1, 2, 3
	byTheWeek := score.Definition{Shape: score.ShapeTotal, Frame: score.FrameRepeating, Period: score.PeriodWeek, Rhythm: score.RhythmWeek}
	byTheMonth := score.Definition{Shape: score.ShapeTotal, Frame: score.FrameRepeating, Period: score.PeriodMonth, Rhythm: score.RhythmMonth}

	eachGoal := goalRow{ID: 10, Audience: "people", Tracking: "each"}
	sharedGoal := goalRow{ID: 11, Audience: "people", Tracking: "shared"}
	householdGoal := goalRow{ID: 12, Audience: "household", Tracking: "shared"}
	finnsTrack := trackRow{ID: 100, GoalID: 10, PersonID: ptr(finn)}
	wrensTrack := trackRow{ID: 101, GoalID: 10, PersonID: ptr(wren)}
	sharedTrack := trackRow{ID: 110, GoalID: 11}
	householdTrack := trackRow{ID: 120, GoalID: 12}

	skip := func(goal int64, person *int64, from, to int, kind string) skipRow {
		return skipRow{GoalID: &goal, PersonID: person, FromOn: in2027(from), ToOn: in2027(to), Kind: kind}
	}
	away := func(person *int64, from, to int) skipRow {
		return skipRow{PersonID: person, FromOn: in2027(from), ToOn: in2027(to), Kind: "away"}
	}

	skips := []skipRow{
		skip(10, ptr(finn), 4, 10, "skip"),  // one kid's week of the each goal
		skip(10, nil, 11, 17, "skip"),       // everyone's week of the each goal
		skip(10, nil, 18, 24, "paused"),     // a pause, as stored
		skip(10, ptr(wren), 25, 31, "skip"), // the other kid's
		skip(11, nil, 4, 10, "skip"),
		skip(11, ptr(finn), 11, 17, "skip"), // names a person on a shared goal: not the shared track's
		skip(12, nil, 4, 10, "skip"),
		skip(99, nil, 4, 10, "skip"), // another goal's
	}
	// Mondays 4, 11, 18 and 25 January 2027.
	everyone := []skipRow{away(nil, 11, 12), away(ptr(finn), 5, 6), away(ptr(wren), 6, 8), away(ptr(alex), 25, 26)}

	cases := []struct {
		name  string
		goal  goalRow
		track trackRow
		owner []int64
		def   score.Definition
		want  []score.Skip
	}{
		{
			"one kid's track takes their skips, everyone's, the pauses, their time away and the household's", eachGoal, finnsTrack,
			[]int64{finn, wren},
			byTheMonth,
			[]score.Skip{days(4, 10), days(11, 17), days(18, 24), days(11, 12), days(5, 6)},
		},
		{
			"the other kid's track does not take the first kid's", eachGoal, wrensTrack,
			[]int64{finn, wren},
			byTheMonth,
			[]score.Skip{days(11, 17), days(18, 24), days(25, 31), days(11, 12), days(6, 8)},
		},
		{
			"a shared track takes the rows that name nobody, the household's time away and days every owner is away", sharedGoal, sharedTrack,
			[]int64{finn, wren},
			byTheMonth,
			[]score.Skip{days(4, 10), days(11, 12), days(6, 6)},
		},
		{
			"a shared track with one owner takes that owner's days", sharedGoal, sharedTrack,
			[]int64{alex},
			byTheMonth,
			[]score.Skip{days(4, 10), days(11, 12), days(25, 26)},
		},
		{
			"a shared track nobody owns has no days of its own", sharedGoal, sharedTrack, nil, byTheMonth,
			[]score.Skip{days(4, 10), days(11, 12)},
		},
		{
			"the household's track takes only the household's time away", householdGoal, householdTrack,
			[]int64{finn, wren, alex},
			byTheMonth,
			[]score.Skip{days(4, 10), days(11, 12)},
		},
		{
			"a week of time away reaches Monday to Sunday for a weekly goal", eachGoal, finnsTrack,
			[]int64{finn, wren},
			byTheWeek,
			[]score.Skip{days(4, 10), days(11, 17), days(18, 24), days(11, 17), days(4, 10)},
		},
		{
			"and stays the days themselves for a monthly one", eachGoal, finnsTrack,
			[]int64{finn},
			byTheMonth,
			[]score.Skip{days(4, 10), days(11, 17), days(18, 24), days(11, 12), days(5, 6)},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := skipsFor(tc.goal, tc.track, tc.owner, tc.def, skips, everyone)
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %v\nwant %v", got, tc.want)
			}
		})
	}

	t.Run("a row of the wrong kind in the wrong list is ignored", func(t *testing.T) {
		t.Parallel()
		got := skipsFor(eachGoal, finnsTrack, nil, byTheMonth,
			[]skipRow{{GoalID: ptr(int64(10)), FromOn: in2027(4), ToOn: in2027(5), Kind: "away"}},
			[]skipRow{{GoalID: ptr(int64(10)), FromOn: in2027(4), ToOn: in2027(5), Kind: "skip"}})
		if len(got) != 0 {
			t.Errorf("got %v", got)
		}
	})

	t.Run("owners who are away on different days share none", func(t *testing.T) {
		t.Parallel()
		got := everyoneAway([]int64{finn, wren}, []skipRow{away(ptr(finn), 4, 5), away(ptr(wren), 6, 7)})
		if len(got) != 0 {
			t.Errorf("got %v", got)
		}
	})
}

func ptr[T any](v T) *T { return &v }

// TestRevisionsForATrack is the kernel's list of a track's dated edits: the
// goal's own fields and this track's numbers, and nothing the kernel does not
// read.
func TestRevisionsForATrack(t *testing.T) {
	t.Parallel()
	track := trackRow{ID: 7, GoalID: 3}
	other := int64(8)
	mine := int64(7)
	rows := []revisionRow{
		{GoalID: 3, TrackID: &mine, Field: "target_milli", OldMilli: ptr(quantity.Whole(8)), EffectiveOn: in2027(4)},
		{GoalID: 3, TrackID: &other, Field: "target_milli", OldMilli: ptr(quantity.Whole(9)), EffectiveOn: in2027(5)},
		{GoalID: 3, Field: "floor_milli", EffectiveOn: in2027(6)},
		{GoalID: 3, Field: "weekdays", OldMask: 5, EffectiveOn: in2027(7)},
		{GoalID: 3, Field: "is_catch_up", OldText: "on", EffectiveOn: in2027(8)},
		{GoalID: 3, Field: "tracking", OldText: "each", NewText: "shared", EffectiveOn: in2027(9)},
		{GoalID: 3, Field: "container_id", EffectiveOn: in2027(10)},
		{GoalID: 4, Field: "due_on", OldDate: in2027(20), EffectiveOn: in2027(11)},
	}
	got := revisionsFor(track, rows)
	want := []score.Revision{
		{EffectiveOn: in2027(4), Field: score.FieldTarget, OldMilli: quantity.Whole(8)},
		{EffectiveOn: in2027(6), Field: score.FieldFloor, OldIsEmpty: true},
		{EffectiveOn: in2027(7), Field: score.FieldWeekdays, OldWeekdays: 5},
		{EffectiveOn: in2027(8), Field: score.FieldCatchUp, OldText: "on", OldBool: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}
