package goals_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A goal whose module is off is scored as of the day of its source's last
// read, and still reads as open. When the module is on again, the whole days
// it was off are a paused gap, written by the read that finds it live, and
// not misses.
func TestAPausedGoalIsScoredAsOfItsLastReadAndItsDaysOffAreAGap(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		back     dates.Date // the day the module is on again
		wantGap  bool
		gapFrom  dates.Date
		gapTo    dates.Date
		weekLate bool // back in a later week, where a live goal is due more
	}{
		{name: "back the same day", back: march10},
		{name: "back the next day", back: dates.New(2027, 3, 11)},
		{name: "back after two days", back: dates.New(2027, 3, 12), wantGap: true, gapFrom: dates.New(2027, 3, 11), gapTo: dates.New(2027, 3, 11)},
		{name: "back weeks later", back: dates.New(2027, 4, 5), wantGap: true, gapFrom: dates.New(2027, 3, 11), gapTo: dates.New(2027, 4, 4), weekLate: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(liters, reading("a", march1, 2))
			body := aFedGoal(box.ID, liters)
			body.Rhythm = "week"
			made := g.makeFed(t, body)
			path := fmt.Sprintf("/api/v1/goals/%d", made.ID)
			asRead := read[wire.GoalDetail](t, g.parent(t), path).Tracks[0]

			g.switchPlants(t, false)
			g.setToday(tc.back)
			paused := read[wire.GoalDetail](t, g.parent(t), path)
			if paused.Source == nil || paused.Source.State != "paused" {
				t.Fatalf("source while off = %+v", paused.Source)
			}
			got := paused.Tracks[0]
			if deref(got.DueFraction) != deref(asRead.DueFraction) || got.Health != "none" || got.HealthLabel != "Paused" || got.Tone != "quiet" {
				t.Errorf("paused on %s: due %v %s %q, want as read: due %v, and none, Paused, quiet", tc.back,
					deref(got.DueFraction), got.Health, got.HealthLabel, deref(asRead.DueFraction))
			}

			g.switchPlants(t, true)
			g.run(t)
			back := read[wire.GoalDetail](t, g.parent(t), path)
			var gaps []wire.GoalSkip
			for _, s := range back.Skips {
				if s.Kind == "paused" {
					gaps = append(gaps, s)
				}
			}
			switch {
			case !tc.wantGap && len(gaps) != 0:
				t.Errorf("paused gaps = %+v, want none", gaps)
			case tc.wantGap && (len(gaps) != 1 || gaps[0].FromOn != tc.gapFrom.String() || gaps[0].ToOn != tc.gapTo.String() || gaps[0].PersonID != nil || gaps[0].CreatedByID != nil):
				t.Errorf("paused gaps = %+v, want one from %s to %s", gaps, tc.gapFrom, tc.gapTo)
			}
			if tc.weekLate && deref(back.Tracks[0].DueFraction) == deref(asRead.DueFraction) {
				t.Errorf("live again, due %v as on the last read: the case shows nothing", deref(asRead.DueFraction))
			}

			g.run(t)
			if again := read[wire.GoalDetail](t, g.parent(t), path); len(again.Skips) != len(back.Skips) {
				t.Errorf("a second read wrote skips again: %+v", again.Skips)
			}
		})
	}
}

func deref(f *float64) float64 {
	if f == nil {
		return -1
	}
	return *f
}

// A paused goal says so on every track, on the list and on its own answer,
// and the roll-up counts it as paused and in no other group. A live goal
// reads as it did.
func TestAPausedGoalSaysSoAndTheRollupCountsItApart(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		isPaused   bool
		wantHealth string
		wantLabel  string
		wantPaused int
		wantOther  int // tracks in the other counts
	}{
		{name: "paused", isPaused: true, wantHealth: "none", wantLabel: "Paused", wantPaused: 1, wantOther: 0},
		{name: "live", wantPaused: 0, wantOther: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(liters, reading("a", march1, 2))
			made := g.makeFed(t, aFedGoal(box.ID, liters))
			if tc.isPaused {
				g.switchPlants(t, false)
			}
			detail := read[wire.GoalDetail](t, g.parent(t), fmt.Sprintf("/api/v1/goals/%d", made.ID))
			list := read[wire.GoalList](t, g.parent(t), "/api/v1/goals")
			if len(list.Goals) != 1 {
				t.Fatalf("list has %d goals, want 1", len(list.Goals))
			}
			for where, tracks := range map[string][]wire.GoalTrack{"detail": detail.Tracks, "list": list.Goals[0].Tracks} {
				if len(tracks) == 0 {
					t.Fatalf("%s has no tracks", where)
				}
				for _, tr := range tracks {
					if tc.isPaused && (tr.Health != tc.wantHealth || tr.HealthLabel != tc.wantLabel || tr.Tone != "quiet") {
						t.Errorf("%s track = %s %q %s, want none Paused quiet", where, tr.Health, tr.HealthLabel, tr.Tone)
					}
					if !tc.isPaused && tr.HealthLabel == "Paused" {
						t.Errorf("%s: a live track says Paused", where)
					}
				}
			}
			r := list.Rollup
			if r.Paused != tc.wantPaused {
				t.Errorf("rollup paused = %d, want %d", r.Paused, tc.wantPaused)
			}
			if other := r.Counts.OnTrack + r.Counts.Push + r.Counts.Behind + r.Counts.Over + r.Counts.None; other != tc.wantOther {
				t.Errorf("rollup counts %+v hold %d tracks, want %d", r.Counts, other, tc.wantOther)
			}
		})
	}
}

// pausedGaps is a goal's paused gaps as a parent is sent them.
func pausedGaps(t *testing.T, g *garden, goalID int64) []wire.GoalSkip {
	t.Helper()
	var out []wire.GoalSkip
	for _, s := range read[wire.GoalDetail](t, g.parent(t), fmt.Sprintf("/api/v1/goals/%d", goalID)).Skips {
		if s.Kind == "paused" {
			out = append(out, s)
		}
	}
	return out
}

// A read that fails writes nothing; when a read works again more than a day
// after the last good one, the days between are a paused gap, as for a
// module that was off. This is the rule as it stands, whatever the reason
// the reads stopped.
func TestAReadThatWorksAgainAfterFailingLeavesAPausedGap(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		back    dates.Date // the day a read works again
		wantGap bool
		gapTo   dates.Date
	}{
		{name: "works the same day", back: march10},
		{name: "works the next day", back: dates.New(2027, 3, 11)},
		{name: "works three days later", back: dates.New(2027, 3, 13), wantGap: true, gapTo: dates.New(2027, 3, 12)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(liters, reading("a", march1, 2))
			made := g.makeFed(t, aFedGoal(box.ID, liters))
			g.run(t)

			g.plants.fail(errDown)
			g.env.Bus.Publish(t.Context(), events.Event{Type: "plants.poured", Topics: []string{plantsID}})
			g.run(t)
			if gaps := pausedGaps(t, g, made.ID); len(gaps) != 0 {
				t.Fatalf("a failed read wrote gaps %+v", gaps)
			}

			g.setToday(tc.back)
			g.run(t) // the failed module was marked again
			gaps := pausedGaps(t, g, made.ID)
			switch {
			case !tc.wantGap && len(gaps) != 0:
				t.Errorf("paused gaps = %+v, want none", gaps)
			case tc.wantGap && (len(gaps) != 1 || gaps[0].FromOn != "2027-03-11" || gaps[0].ToOn != tc.gapTo.String()):
				t.Errorf("paused gaps = %+v, want one from 2027-03-11 to %s", gaps, tc.gapTo)
			}
		})
	}
}

// A parent takes a paused gap back like a skip; a kid may not. Once taken
// back, the next read does not write it again.
func TestAParentRemovesAPausedGap(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		client func(g *garden) *apitest.Client
		want   int
		isGone bool
	}{
		{name: "a parent", client: (*garden).asParent, want: http.StatusNoContent, isGone: true},
		{name: "Fi, a kid", client: func(g *garden) *apitest.Client { return g.env.AsPerson(g.t, g.fi.ID) }, want: http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(liters, reading("a", march1, 2))
			made := g.makeFed(t, aFedGoal(box.ID, liters))
			g.switchPlants(t, false)
			g.setToday(dates.New(2027, 3, 20))
			g.switchPlants(t, true)
			g.run(t)
			gaps := pausedGaps(t, g, made.ID)
			if len(gaps) != 1 {
				t.Fatalf("paused gaps = %+v, want one", gaps)
			}

			resp := send(t, tc.client(g), http.MethodDelete, fmt.Sprintf("/api/v1/goal-skips/%d", gaps[0].ID), nil)
			apitest.WantStatus(t, resp, tc.want)
			g.run(t)
			if left := pausedGaps(t, g, made.ID); (len(left) == 0) != tc.isGone {
				t.Errorf("paused gaps after the delete = %+v, gone %v", left, tc.isGone)
			}
		})
	}
}

// A closed goal is not read, and the days it was closed are not a gap: opened
// again, it writes only a real gap from before the close, and its source is
// read at once. When that read fails, the stamp of the reopening stands and
// the job tries again.
func TestAGoalOpenedAgainHasNoGapForTheDaysItWasClosed(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		offBefore bool // the module was off for days before the close
		failsOnce bool // the read at the reopening fails
		wantGaps  []string
	}{
		{name: "closed ten days"},
		{name: "a gap before the close is kept", offBefore: true, wantGaps: []string{"2027-03-11..2027-03-14"}},
		{name: "the read at the reopening fails", failsOnce: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(liters, reading("a", march1, 2))
			made := g.makeFed(t, aFedGoal(box.ID, liters))
			path := fmt.Sprintf("/api/v1/goals/%d", made.ID)
			if tc.offBefore {
				g.switchPlants(t, false)
				g.setToday(dates.New(2027, 3, 15))
			}
			closed, dropped, open := "closed", "dropped", "active"
			apitest.WantStatus(t, send(t, g.parent(t), http.MethodPatch, path, wire.GoalChange{State: &closed, Outcome: &dropped}), http.StatusOK)

			g.setToday(dates.New(2027, 3, 25))
			if tc.offBefore {
				g.switchPlants(t, true)
			}
			g.run(t) // a closed goal is not read
			if tc.failsOnce {
				g.plants.fail(errDown)
			}
			reads := g.plants.readCount()
			apitest.WantStatus(t, send(t, g.parent(t), http.MethodPatch, path, wire.GoalChange{State: &open}), http.StatusOK)
			if g.plants.readCount() != reads+1 {
				t.Errorf("reads at the reopening = %d, want 1", g.plants.readCount()-reads)
			}
			src := read[wire.GoalDetail](t, g.parent(t), path).Source
			if src == nil || src.LastReadAt == nil || *src.LastReadAt != "2027-03-25T18:00:00Z" {
				t.Errorf("source after the reopening = %+v, want last read at the reopening", src)
			}
			if tc.failsOnce {
				reads = g.plants.readCount()
				g.run(t)
				if g.plants.readCount() != reads+1 {
					t.Error("the job did not try the failed read again")
				}
			}

			g.setToday(dates.New(2027, 3, 26))
			g.env.Bus.Publish(t.Context(), events.Event{Type: "plants.poured", Topics: []string{plantsID}})
			g.run(t)
			gaps := pausedGaps(t, g, made.ID)
			got := make([]string, 0, len(gaps))
			for _, s := range gaps {
				got = append(got, s.FromOn+".."+s.ToOn)
			}
			if fmt.Sprint(got) != fmt.Sprint(tc.wantGaps) {
				t.Errorf("paused gaps = %v, want %v", got, tc.wantGaps)
			}
		})
	}
}

// A paused goal takes no entry by hand and sends no to-do: its answers say
// nobody may log, the list leaves it out and an entry is refused with one
// sentence. A live goal does all three.
func TestAPausedGoalTakesNoEntryAndSendsNoTodo(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		isPaused bool
		wantLog  int // the answer to logging by hand
	}{
		{name: "paused", isPaused: true, wantLog: http.StatusConflict},
		{name: "live", wantLog: http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(waterings, reading("a", march1, 1))
			body := aFedGoal(box.ID, waterings)
			body.Audience, body.Tracking, body.OwnerIDs = "people", "each", []int64{g.fi.ID}
			made := g.makeFed(t, body)
			if tc.isPaused {
				g.switchPlants(t, false)
			}
			path := fmt.Sprintf("/api/v1/goals/%d", made.ID)
			detail := read[wire.GoalDetail](t, g.parent(t), path)
			if len(detail.Tracks) != 1 {
				t.Fatalf("tracks = %d, want 1", len(detail.Tracks))
			}
			if detail.Can.CanLogByHand == tc.isPaused || detail.Tracks[0].Can.CanLog == tc.isPaused {
				t.Errorf("can log by hand %v, track can log %v, want %v", detail.Can.CanLogByHand, detail.Tracks[0].Can.CanLog, !tc.isPaused)
			}
			if todos := goalTodos(t, g.parent(t), march10.String()); (len(todos) == 0) != tc.isPaused {
				t.Errorf("to-dos = %+v, paused %v", todos, tc.isPaused)
			}
			resp := send(t, g.parent(t), http.MethodPost, path+"/entries", wire.GoalEntryLog{TrackID: detail.Tracks[0].TrackID, ValueMilli: 1000})
			if !tc.isPaused {
				apitest.WantStatus(t, resp, tc.wantLog)
				return
			}
			if got := apitest.WantProblem(t, resp, tc.wantLog); got != "This goal is paused." {
				t.Errorf("refused with %q", got)
			}
		})
	}
}

// A paused goal whose source was never read is scored as of the day it
// starts, not to today: it does not slide while nothing can be read.
func TestAPausedGoalNeverReadIsScoredAsOfItsStart(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		today dates.Date
	}{
		{name: "the day it starts", today: march1},
		{name: "a week later", today: dates.New(2027, 3, 8)},
		{name: "months later", today: dates.New(2027, 6, 1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march1)
			box := goals.AContainer(t, g.db)
			g.plants.fail(errDown)
			body := aFedGoal(box.ID, liters)
			body.Rhythm = "week"
			made := g.makeFed(t, body)
			path := fmt.Sprintf("/api/v1/goals/%d", made.ID)
			start := read[wire.GoalDetail](t, g.parent(t), path).Tracks[0]

			g.switchPlants(t, false)
			g.setToday(tc.today)
			got := read[wire.GoalDetail](t, g.parent(t), path)
			if got.Source == nil || got.Source.State != "paused" || got.Source.LastReadAt != nil {
				t.Fatalf("source = %+v, want paused and never read", got.Source)
			}
			if deref(got.Tracks[0].DueFraction) != deref(start.DueFraction) {
				t.Errorf("due %v, want %v as on the day it starts", deref(got.Tracks[0].DueFraction), deref(start.DueFraction))
			}
		})
	}
}
