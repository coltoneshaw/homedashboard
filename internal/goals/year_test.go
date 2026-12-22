package goals_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// everyDay is a goal asked for once a day.
func everyDay(start dates.Date) []goals.GoalOpt {
	return []goals.GoalOpt{
		goals.StartingOn(start), goals.Target(quantity.Whole(1)),
		goals.With(func(g *goals.GoalRow) { g.Title, g.Period, g.Rhythm = "Make the bed", "day", "day" }),
	}
}

// yearOfGoal reads a goal's year grid through its series.
func yearOfGoal(t *testing.T, w *world, g goals.MadeGoal) *wire.GoalYear {
	t.Helper()
	d := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goal-series/%d?span=year", g.Goal.ID))
	if len(d.Tracks) != 1 || d.Tracks[0].Year == nil {
		t.Fatalf("the series has %d tracks and no year on the first", len(d.Tracks))
	}
	return d.Tracks[0].Year
}

// markOn is the mark of the window that starts on a day.
func markOn(t *testing.T, y *wire.GoalYear, day dates.Date) wire.GoalYearWindow {
	t.Helper()
	for _, w := range y.Windows {
		if w.From == day.String() {
			return w
		}
	}
	t.Fatalf("no window starts on %s", day)
	return wire.GoalYearWindow{}
}

func logDays(t *testing.T, w *world, g goals.MadeGoal, from, to dates.Date) {
	t.Helper()
	for d := from; !d.After(to); d = d.AddDays(1) {
		goals.Logged(t, w.db, g.Tracks[0], d, quantity.Whole(1))
	}
}

func TestTheYearOfAnEveryDayGoalWithAStreakRunning(t *testing.T) {
	t.Parallel()
	today := dates.New(2027, 3, 10)
	w := newWorld(t, today)
	start := dates.New(2027, 2, 1)
	g := goals.AHabit(t, w.db, everyDay(start)...)
	logDays(t, w, g, start, dates.New(2027, 3, 4)) // 32 days
	logDays(t, w, g, dates.New(2027, 3, 7), today) // 4 days, today's too

	y := yearOfGoal(t, w, g)
	if y.Unit != "day" || len(y.Windows) != 364 {
		t.Fatalf("unit %q with %d windows, want day with 364", y.Unit, len(y.Windows))
	}
	if y.StreakNow != 4 || y.Best != 32 {
		t.Errorf("streak now %d, best %d, want 4 and 32", y.StreakNow, y.Best)
	}
	// Mar 5 broke a streak of 32; Mar 6 is a plain miss.
	for day, want := range map[dates.Date]string{
		dates.New(2027, 1, 31): "notYet", start: "done", dates.New(2027, 3, 4): "done",
		dates.New(2027, 3, 5): "streakEnded", dates.New(2027, 3, 6): "missed",
		dates.New(2027, 3, 9): "done", today: "done", dates.New(2027, 3, 11): "notYet",
	} {
		if got := markOn(t, y, day); got.Mark != want {
			t.Errorf("%s is %q, want %q", day, got.Mark, want)
		}
	}
	if y.MissedCount != 2 {
		t.Errorf("%d missed days, want 2", y.MissedCount)
	}
	if y.LastLost != nil {
		t.Errorf("a streak is running yet the last lost is %+v", y.LastLost)
	}
	for _, c := range []struct {
		day      dates.Date
		inStreak bool
	}{{dates.New(2027, 3, 4), false}, {dates.New(2027, 3, 6), false}, {dates.New(2027, 3, 7), true}, {today, true}, {dates.New(2027, 3, 11), false}} {
		if got := markOn(t, y, c.day); got.InStreak != c.inStreak {
			t.Errorf("%s inStreak %v, want %v", c.day, got.InStreak, c.inStreak)
		}
	}
	for _, win := range y.Windows {
		if win.IsToday != (win.From == today.String()) {
			t.Errorf("window %s isToday %v", win.From, win.IsToday)
		}
	}
}

func TestABrokenWeeklyStreakAndTheBannerNumbers(t *testing.T) {
	t.Parallel()
	mon := func(n int) dates.Date { return goals.FixtureDay.AddDays(7 * n) }
	w := newWorld(t, mon(4).AddDays(2)) // a Wednesday of week 5, nothing done yet
	g := goals.AHabit(t, w.db)
	for _, n := range []int{0, 1} {
		logDays(t, w, g, mon(n), mon(n).AddDays(2))
	}

	y := yearOfGoal(t, w, g)
	if y.Unit != "week" || len(y.Windows) != 52 {
		t.Fatalf("unit %q with %d windows, want week with 52", y.Unit, len(y.Windows))
	}
	for n, want := range map[int]string{0: "done", 1: "done", 2: "streakEnded", 3: "missed", 4: "notYet"} {
		if got := markOn(t, y, mon(n)); got.Mark != want {
			t.Errorf("week %d is %q, want %q", n+1, got.Mark, want)
		}
	}
	if !markOn(t, y, mon(4)).IsToday {
		t.Error("week 5 is not today's window")
	}
	if y.StreakNow != 0 || y.Best != 2 || y.MissedCount != 2 {
		t.Errorf("now %d best %d missed %d, want 0, 2 and 2", y.StreakNow, y.Best, y.MissedCount)
	}
	if l := y.LastLost; l == nil || l.Length != 2 || l.Unit != "week" || l.EndedOn != mon(2).String() {
		t.Errorf("last lost is %+v, want 2 weeks ended on %s", l, mon(2))
	}
	if y.Windows[0].Mark != "notYet" {
		t.Errorf("a window a year before the start is %q, want notYet", y.Windows[0].Mark)
	}
}

func TestASkippedWeekAndTimeAwayNeitherBreakNorExtendAStreak(t *testing.T) {
	t.Parallel()
	mon := func(n int) dates.Date { return goals.FixtureDay.AddDays(7 * n) }
	w := newWorld(t, mon(5).AddDays(1))
	g := goals.AHabit(t, w.db)
	for _, n := range []int{0, 2, 4} {
		logDays(t, w, g, mon(n), mon(n).AddDays(2))
	}
	alex := w.parent(t)
	send[wire.GoalSkip](t, alex, http.MethodPost, "/api/v1/goal-skips",
		body{"goalId": g.Goal.ID, "on": mon(1).AddDays(2).String(), "reason": "Away"}, http.StatusCreated)
	// Two days in the middle of week 4: the week is skipped whole.
	send[wire.GoalAway](t, alex, http.MethodPost, "/api/v1/goal-away",
		body{"fromOn": mon(3).AddDays(2).String(), "toOn": mon(3).AddDays(3).String()}, http.StatusCreated)

	y := yearOfGoal(t, w, g)
	for n, want := range map[int]string{0: "done", 1: "skipped", 2: "done", 3: "away", 4: "done", 5: "notYet"} {
		if got := markOn(t, y, mon(n)); got.Mark != want {
			t.Errorf("week %d is %q, want %q", n+1, got.Mark, want)
		}
	}
	if y.StreakNow != 3 || y.Best != 3 || y.MissedCount != 0 || y.LastLost != nil {
		t.Errorf("now %d best %d missed %d lost %+v, want 3, 3, 0 and none", y.StreakNow, y.Best, y.MissedCount, y.LastLost)
	}
	for n := range 5 {
		if got := markOn(t, y, mon(n)); !got.InStreak {
			t.Errorf("week %d is not in the streak", n+1)
		}
	}
	if markOn(t, y, mon(5)).InStreak {
		t.Error("today's week, not done yet, is in the streak")
	}
}

func TestTheYearIsLeftOutUnlessAskedForAndForWhatHasNoWeek(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 2, 1))
	h := goals.AHabit(t, w.db)
	c := goals.ACountdown(t, w.db)
	alex := w.parent(t)
	if d := read[wire.GoalDetail](t, alex, fmt.Sprintf("/api/v1/goal-series/%d", h.Goal.ID)); d.Tracks[0].Year != nil {
		t.Error("the series without span=year holds a year")
	}
	if d := read[wire.GoalDetail](t, alex, fmt.Sprintf("/api/v1/goals/%d", h.Goal.ID)); d.Tracks[0].Year != nil {
		t.Error("the one-goal read holds a year")
	}
	if d := read[wire.GoalDetail](t, alex, fmt.Sprintf("/api/v1/goal-series/%d?span=year", c.Goal.ID)); len(d.Tracks) != 0 {
		t.Errorf("a countdown has %d tracks", len(d.Tracks))
	}
}

func TestTheYearIsSeenByWhoMaySeeTheGoal(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 2, 1))
	g := goals.AHabit(t, w.db)
	w.forParents(t, goals.GoalThing(g.Goal.ID))
	path := fmt.Sprintf("/api/v1/goal-series/%d?span=year", g.Goal.ID)
	missing := refused(t, w.wall(t), "/api/v1/goal-series/99999999?span=year", http.StatusNotFound)

	if d := read[wire.GoalDetail](t, w.parent(t), path); d.Tracks[0].Year == nil {
		t.Error("a parent gets no year")
	}
	for name, got := range map[string]string{
		"the wall": refused(t, w.wall(t), path, http.StatusNotFound),
		"a kid":    refused(t, w.env.AsPerson(t, w.finn.ID), path, http.StatusNotFound),
	} {
		if got != missing || strings.Contains(got, "year") {
			t.Errorf("%s is told %q, a missing id is told %q", name, got, missing)
		}
	}
}
