package goals_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A goal whose pick is gone says "No longer there" on its tracks, is
// counted apart in the roll-up, takes no entry by hand, sends no to-do and
// is judged as of the last day it had a number: weeks on it reads the same.
// A live goal does none of that.
func TestAGoalWhosePickIsGoneSaysSoAndIsJudgedAsOfItsLastNumber(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		isGone  bool
		wantLog int // the answer to logging by hand
	}{
		{name: "gone", isGone: true, wantLog: http.StatusConflict},
		{name: "live", wantLog: http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			fis := func(r home.GoalReading) home.GoalReading { r.PersonID = g.fi.ID; return r }
			g.plants.set(waterings, fis(reading("a", march1, 1)), fis(reading("b", dates.New(2027, 3, 3), 1)))
			body := aFedGoal(box.ID, waterings)
			body.Audience, body.Tracking, body.OwnerIDs = "people", "each", []int64{g.fi.ID}
			made := g.makeFed(t, body)
			if tc.isGone {
				g.plants.state = home.GoalSourceState{State: home.GoalSourceMissing, Detail: "That plant is no longer here."}
				g.run(t)
			}
			path := fmt.Sprintf("/api/v1/goals/%d", made.ID)
			detail := read[wire.GoalDetail](t, g.parent(t), path)
			if len(detail.Tracks) != 1 {
				t.Fatalf("tracks = %d, want 1", len(detail.Tracks))
			}
			tr := detail.Tracks[0]
			if tr.Standing != "2 of 20 times" {
				t.Fatalf("standing %q, want both readings in", tr.Standing)
			}
			if got := tr.HealthLabel == "No longer there" && tr.Health == "none" && tr.Tone == "quiet"; got != tc.isGone {
				t.Errorf("track = %s %q %s, gone %v", tr.Health, tr.HealthLabel, tr.Tone, tc.isGone)
			}
			if detail.Can.CanLogByHand == tc.isGone || tr.Can.CanLog == tc.isGone {
				t.Errorf("can log by hand %v, track can log %v, want %v", detail.Can.CanLogByHand, tr.Can.CanLog, !tc.isGone)
			}
			if todos := goalTodos(t, g.parent(t), march10.String()); (len(todos) == 0) != tc.isGone {
				t.Errorf("to-dos = %+v, gone %v", todos, tc.isGone)
			}

			r := read[wire.GoalList](t, g.parent(t), "/api/v1/goals").Rollup
			gone, other := 0, 1
			if tc.isGone {
				gone, other = 1, 0
			}
			if r.Gone != gone || r.ByGoal.Gone != gone || r.Paused != 0 || r.GoalsOpen != 1 {
				t.Errorf("rollup gone %d, by goal gone %d, paused %d, open %d; want gone %d", r.Gone, r.ByGoal.Gone, r.Paused, r.GoalsOpen, gone)
			}
			if n := r.Counts.OnTrack + r.Counts.Push + r.Counts.Behind + r.Counts.Over + r.Counts.None; n != other {
				t.Errorf("rollup counts %+v hold %d tracks, want %d", r.Counts, n, other)
			}

			resp := send(t, g.parent(t), http.MethodPost, path+"/entries", wire.GoalEntryLog{TrackID: tr.TrackID, ValueMilli: 1000})
			if !tc.isGone {
				apitest.WantStatus(t, resp, tc.wantLog)
				return
			}
			if got := apitest.WantProblem(t, resp, tc.wantLog); got != "What this goal counts is no longer there." {
				t.Errorf("refused with %q", got)
			}
			g.setToday(dates.New(2027, 4, 20))
			later := read[wire.GoalDetail](t, g.parent(t), path).Tracks[0]
			if deref(later.DueFraction) != deref(tr.DueFraction) || later.Standing != tr.Standing {
				t.Errorf("weeks on: due %v %q; on the day: due %v %q",
					deref(later.DueFraction), later.Standing, deref(tr.DueFraction), tr.Standing)
			}
		})
	}
}
