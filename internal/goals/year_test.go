package goals_test

import (
	"fmt"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestTheYearGrid(t *testing.T) {
	t.Parallel()
	monday := march10.Monday()
	first := monday.AddDays(-364)
	for _, tc := range []struct {
		name  string
		opts  []goals.GoalOpt
		marks int
		// first and last are the first and last windows.
		first, last [2]dates.Date
	}{
		{
			"a daily goal: 53 weeks of days, to Sunday",
			[]goals.GoalOpt{goals.With(func(g *goals.GoalRow) { g.Period, g.Rhythm = "day", "day" })},
			371,
			[2]dates.Date{first, first},
			[2]dates.Date{monday.AddDays(6), monday.AddDays(6)},
		},
		{
			"a weekly goal: 53 weeks, to this one", nil,
			53,
			[2]dates.Date{first, first.AddDays(6)},
			[2]dates.Date{monday, monday.AddDays(6)},
		},
		{
			"a monthly goal: the month of the first day, to this one",
			[]goals.GoalOpt{goals.With(func(g *goals.GoalRow) { g.Period, g.Rhythm = "month", "month" })},
			13,
			[2]dates.Date{first.MonthStart(), first.MonthEnd()},
			[2]dates.Date{march10.MonthStart(), march10.MonthEnd()},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			g := goals.AHabit(t, w.db, append(tc.opts, goals.Target(quantity.Whole(1)))...)
			y := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goal-series/%d?span=year", g.Goal.SeriesID)).Tracks[0].Year
			if y == nil || len(y.Marks) != tc.marks {
				t.Fatalf("the year = %+v, want %d marks", y, tc.marks)
			}
			at := func(m wire.GoalYearMark) [2]dates.Date {
				from, _ := dates.Parse(m.From)
				to, _ := dates.Parse(m.To)
				return [2]dates.Date{from, to}
			}
			if got := at(y.Marks[0]); got != tc.first {
				t.Errorf("the first window is %v, want %v", got, tc.first)
			}
			if got := at(y.Marks[len(y.Marks)-1]); got != tc.last {
				t.Errorf("the last window is %v, want %v", got, tc.last)
			}
			todays := 0
			for _, m := range y.Marks {
				w := at(m)
				switch {
				case w[1].Before(goals.FixtureDay) && m.Mark != "before_start":
					t.Errorf("%v is before the goal and reads %s", w, m.Mark)
				case !w[1].Before(march10) && m.Mark != "not_yet":
					t.Errorf("%v holds today or later and reads %s", w, m.Mark)
				}
				if m.IsToday {
					todays++
					if !march10.Between(w[0], w[1]) {
						t.Errorf("%v is marked today", w)
					}
				}
			}
			if todays != 1 {
				t.Errorf("%d windows are marked today, want 1", todays)
			}
		})
	}
}

// A run of weeks hit, a miss, then hit again: the miss ended a streak, the
// weeks since are the streak running now, and the counts add up.
func TestTheYearGridsStreaks(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db)
	hitEveryWeekBut(t, w, habit.Tracks[0], feb15)
	y := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goal-series/%d?span=all", habit.Goal.SeriesID)).Tracks[0].Year
	if y == nil {
		t.Fatal("span all has no year")
	}
	var inStreak []string
	for _, m := range y.Marks {
		if m.InStreak {
			inStreak = append(inStreak, m.From)
		}
	}
	if want := []string{feb22.String(), feb22.AddDays(7).String()}; fmt.Sprint(inStreak) != fmt.Sprint(want) {
		t.Errorf("the streak running now is %v, want %v", inStreak, want)
	}
	if y.DoneCount != 8 || y.MissedCount != 1 || y.SkippedCount != 0 || y.AwayCount != 0 {
		t.Errorf("counts done %d, missed %d, skipped %d, away %d; want 8, 1, 0, 0", y.DoneCount, y.MissedCount, y.SkippedCount, y.AwayCount)
	}
	if y.LostStreak == nil || y.LostStreak.Count != 6 || y.LostStreak.Label != "A 6 week streak ended" {
		t.Errorf("the lost streak = %+v", y.LostStreak)
	}
	if got := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", habit.Goal.ID)).Tracks[0].Year; got != nil {
		t.Error("a read of the running period sends a year")
	}
}
