package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Wren is made inactive and the job takes them off: a goal keeps them on its
// people with the day they left and their name, for any reader who may see
// the goal, and names them on no owner, support or track list. Its audience
// stays as it was.
func TestAGoalKeepsAPersonWhoLeftWithTheirName(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	box := goals.AContainer(t, w.db)
	shared := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.SharedBy(w.fi, w.wren))
	backed := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi), goals.SupportedBy(w.jo, w.wren))
	w.makeActive(t, w.wren, false)
	w.runSources(t)

	for _, r := range []struct {
		name string
		c    *apitest.Client
	}{
		{"a parent", w.parent(t)},
		{"Fi, a kid", w.env.AsPerson(t, w.fi.ID)},
	} {
		for _, tc := range []struct {
			name string
			id   int64
			role string
		}{
			{"shared", shared.Goal.ID, "owner"},
			{"supported", backed.Goal.ID, "support"},
		} {
			t.Run(r.name+": "+tc.name, func(t *testing.T) {
				t.Parallel()
				g := read[wire.GoalDetail](t, r.c, fmt.Sprintf("/api/v1/goals/%d", tc.id))
				at := slices.IndexFunc(g.People, func(p wire.GoalPerson) bool { return p.PersonID == w.wren.ID })
				if at < 0 {
					t.Fatalf("people %+v leave Wren out", g.People)
				}
				p := g.People[at]
				if p.Name != w.wren.Name || p.Role != tc.role || p.LeftOn == nil || *p.LeftOn != "2027-03-10" {
					t.Errorf("Wren is %+v, want name %q, role %s, left on 2027-03-10", p, w.wren.Name, tc.role)
				}
				if slices.Contains(g.OwnerIDs, w.wren.ID) || slices.Contains(g.SupportIDs, w.wren.ID) {
					t.Errorf("owners %v, support %v name Wren", g.OwnerIDs, g.SupportIDs)
				}
				if g.Audience != "people" {
					t.Errorf("audience %q, want people", g.Audience)
				}
				for _, other := range g.People {
					if other.PersonID != w.wren.ID && other.Name == "" {
						t.Errorf("%+v has no name", other)
					}
				}
			})
		}
	}
}

// A goal whose every owner has left stops counting: it takes no entry by
// hand and sends no to-do, a parent may still put it away, and the roll-up
// counts it open in byGoal.none and counts none of its numbers.
func TestAGoalWithNoOwnerLeftStopsCounting(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		each bool
		// refused is how an entry on the goal's number is refused: Wren's
		// own number is put away, the shared one stays.
		refused int
		// tracks is how many numbers are still sent: the shared one, or
		// none once Wren's own is left out.
		tracks int
	}{
		{"shared", false, http.StatusConflict, 1},
		{"one each", true, http.StatusUnprocessableEntity, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			box := goals.AContainer(t, w.db)
			owners := goals.SharedBy(w.wren)
			if tc.each {
				owners = goals.ForEach(w.wren)
			}
			made := goals.AHabit(t, w.db, goals.PlacedIn(box), owners)
			fis := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi))
			w.makeActive(t, w.wren, false)
			w.runSources(t)
			c := w.parent(t)

			g := read[wire.GoalDetail](t, c, fmt.Sprintf("/api/v1/goals/%d", made.Goal.ID))
			if g.Can.CanLogByHand || !g.Can.CanManage {
				t.Errorf("can %+v, want no logging and a parent who manages", g.Can)
			}
			if g.EndedOn == nil || *g.EndedOn != "2027-03-10" {
				t.Errorf("ended on %v, want the day Wren left, 2027-03-10", g.EndedOn)
			}
			if len(g.Tracks) != tc.tracks {
				t.Errorf("%d tracks sent, want %d", len(g.Tracks), tc.tracks)
			}
			for _, tr := range g.Tracks {
				if tr.Can.CanLog {
					t.Errorf("track %d may be logged", tr.TrackID)
				}
				if tr.Health != "none" || tr.HealthLabel != "Ended Mar 10" || tr.Tone != "quiet" {
					t.Errorf("track %d reads %s %q %s, want none \"Ended Mar 10\" quiet", tr.TrackID, tr.Health, tr.HealthLabel, tr.Tone)
				}
			}
			body := wire.GoalEntryLog{TrackID: made.Tracks[0].ID, ValueMilli: 1000}
			apitest.WantStatus(t, send(t, c, http.MethodPost, fmt.Sprintf("/api/v1/goals/%d/entries", made.Goal.ID), body), tc.refused)
			for _, td := range goalTodos(t, c, march10.String()) {
				if td.PersonID != w.fi.ID {
					t.Errorf("a to-do is not Fi's: %+v", td)
				}
			}

			list := read[wire.GoalList](t, c, fmt.Sprintf("/api/v1/goals?containerId=%d", box.ID))
			for _, lg := range list.Goals {
				want := ""
				if lg.ID == made.Goal.ID {
					want = "2027-03-10"
				}
				got := ""
				if lg.EndedOn != nil {
					got = *lg.EndedOn
				}
				if got != want {
					t.Errorf("goal %d on the list ended on %q, want %q", lg.ID, got, want)
				}
			}
			if fis.Goal.ID == made.Goal.ID {
				t.Fatal("the two goals are one")
			}
			r := list.Rollup
			if r.GoalsOpen != 2 || r.ByGoal.None != 1 {
				t.Errorf("roll-up open %d, by goal %+v, want 2 open and 1 in none", r.GoalsOpen, r.ByGoal)
			}
			if got := tracksCounted(r); got != 1 {
				t.Errorf("roll-up counts %d numbers, want Fi's 1", got)
			}
		})
	}
}

// A shared goal whose every owner left on Wednesday the 10th is judged as of
// that day: the weeks after are not drawn as misses on its year.
func TestAGoalWithNoOwnerLeftDrawsNoMissAfterItEnded(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	box := goals.AContainer(t, w.db)
	made := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.SharedBy(w.wren))
	w.makeActive(t, w.wren, false)
	w.runSources(t)
	w.setToday(dates.New(2027, 4, 7))
	y := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goal-series/%d?span=year", made.Goal.SeriesID)).Tracks[0].Year
	if y == nil {
		t.Fatal("no year sent")
	}
	marks := map[string]string{}
	for _, m := range y.Marks {
		marks[m.From] = m.Mark
	}
	for _, tc := range []struct{ from, want string }{
		{"2027-03-01", "missed"},
		{"2027-03-15", "not_yet"},
		{"2027-03-22", "not_yet"},
		{"2027-03-29", "not_yet"},
		{"2027-04-05", "not_yet"},
	} {
		if got := marks[tc.from]; got != tc.want {
			t.Errorf("week of %s is %q, want %q", tc.from, got, tc.want)
		}
	}
}
