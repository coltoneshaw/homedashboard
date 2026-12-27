package goals

import (
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
)

// A weekly goal that counts days, judged as of a day before the one it is
// read for, shows the week holding that day: its days after are off, never
// past, so never drawn as a miss, and it asks for nothing. One rule for each
// way a goal comes to be judged as of a day.
func TestAGoalJudgedAsOfADayDrawsNoMissAfterIt(t *testing.T) {
	t.Parallel()
	start, wed, asOf := dates.New(2027, 1, 4), dates.New(2027, 1, 13), dates.New(2027, 1, 22)
	noon := time.Date(2027, 1, 13, 12, 0, 0, 0, time.UTC)
	judgedWeek := "11 done,12 past,13 past,14 off,15 off,16 off,17 off"
	cases := []struct {
		name  string
		set   func(g *scoredGoal)
		cells string
		ask   bool
	}{
		{
			name: "open, read for its own day", set: func(*scoredGoal) {},
			cells: "18 past,19 past,20 past,21 past,22 open,23 open,24 open", ask: true,
		},
		{name: "every owner left", set: func(g *scoredGoal) {
			g.ownerless, g.people = true, []goalPersonRow{{Role: roleOwner, LeftOn: wed}}
		}, cells: ""},
		{name: "a parent paused it", set: func(g *scoredGoal) { g.row.PausedOn, g.held = wed, true }, cells: judgedWeek},
		{name: "archived", set: func(g *scoredGoal) {
			g.stoppedOn, g.row.ArchivedAt = wed, &noon
		}, cells: ""},
		{name: "put away", set: func(g *scoredGoal) { g.stoppedOn = wed }, cells: judgedWeek},
		{name: "closed", set: func(g *scoredGoal) { g.stoppedOn, g.row.Outcome = wed, "missed" }, cells: ""},
		{name: "its pick is gone", set: func(g *scoredGoal) {
			g.gone, g.source = true, &sourceRow{ID: 7}
			g.tracks[0].entries = append(g.tracks[0].entries, entryRow{ID: 2, OnDate: wed, SourceID: new(int64(7))})
		}, cells: ""},
		{name: "its numbers lag three days", set: func(g *scoredGoal) {
			g.paused, g.stale, g.source = true, true, &sourceRow{AsOf: &noon}
		}, cells: judgedWeek},
		{name: "its module is off", set: func(g *scoredGoal) {
			g.paused, g.source = true, &sourceRow{LastReadAt: &noon}
		}, cells: judgedWeek},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := &scoredGoal{def: score.Definition{
				Shape: score.ShapeTotal, Counting: score.CountDays, Frame: score.FrameRepeating, Period: score.PeriodWeek,
			}}
			g.row.StartOn = start
			tr := &scoredTrack{entries: []entryRow{{ID: 1, OnDate: dates.New(2027, 1, 11)}}}
			g.tracks = []*scoredTrack{tr}
			tc.set(g)
			g.def.ScoreUntil = judgedUntil(g, time.UTC)
			g.asOf = asOf
			cells := cellsOf(g, tr, score.Facts{})
			got := make([]string, 0, len(cells))
			for _, c := range cells {
				got = append(got, c.On[len(c.On)-2:]+" "+c.State)
			}
			if s := strings.Join(got, ","); s != tc.cells {
				t.Errorf("cells %s, want %s", s, tc.cells)
			}
			if judged(g) == tc.ask {
				t.Errorf("judged %v, want asks %v", judged(g), tc.ask)
			}
		})
	}
}

// A list goal nobody can tick sends no steps; an open one sends them all.
func TestAClosedListGoalSendsNoSteps(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		set  func(g *scoredGoal)
		want int
	}{
		{name: "open", set: func(*scoredGoal) {}, want: 2},
		{name: "closed", set: func(g *scoredGoal) { g.row.Outcome = "done" }, want: 0},
		{name: "archived", set: func(g *scoredGoal) { g.row.ArchivedAt = new(time.Time) }, want: 0},
		{name: "ended", set: func(g *scoredGoal) { g.ownerless = true }, want: 0},
		{name: "gone", set: func(g *scoredGoal) { g.gone = true }, want: 0},
		{name: "paused", set: func(g *scoredGoal) { g.paused = true }, want: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := &scoredGoal{def: score.Definition{Shape: score.ShapeSteps}, steps: []stepRow{{ID: 1, Title: "a"}, {ID: 2, Title: "b"}}}
			tr := &scoredTrack{}
			tc.set(g)
			if n := len(cellsOf(g, tr, score.Facts{})); n != tc.want {
				t.Errorf("%d cells, want %d", n, tc.want)
			}
		})
	}
}
