package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// logTitles reads a person's log as a client and answers its titles.
func logTitles(t *testing.T, c *apitest.Client, personID int64) []string {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/log?personId=%d", personID), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	entries := apitest.Decode[wire.PersonLog](t, resp).Entries
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Title)
	}
	return out
}

// A check-in goes in the person's log with the goal's name, a refused one
// logs nothing, and a reader who may not see the goal is not sent the
// entry: it is absent, not reworded.
func TestACheckInLogsUnderTheGoalsRule(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.fi, w.wren))
	fiTrack, wrenTrack := habit.Tracks[0].ID, habit.Tracks[1].ID
	path := fmt.Sprintf("/api/v1/goals/%d/entries", habit.Goal.ID)
	wren := w.env.AsPerson(t, w.wren.ID)

	apitest.WantStatus(t, send(t, wren, http.MethodPost, path, logBody(fiTrack)), http.StatusForbidden)
	apitest.WantStatus(t, send(t, w.parent(t), http.MethodPost, path, logBody(fiTrack)), http.StatusOK)
	apitest.WantStatus(t, send(t, wren, http.MethodPost, path, logBody(wrenTrack)), http.StatusOK)

	want := []string{"Checked in: " + habit.Goal.Title}
	for name, c := range map[string]*apitest.Client{"Fi": w.env.AsPerson(t, w.fi.ID), "Wren": wren, "the wall": w.wall(t)} {
		if got := logTitles(t, c, w.fi.ID); !slices.Equal(got, want) {
			t.Errorf("%s reads %q in Fi's log, want %q", name, got, want)
		}
	}

	w.forParents(t, fmt.Sprintf("goals.goal.%d", habit.Goal.ID))
	for name, c := range map[string]*apitest.Client{"Fi": w.env.AsPerson(t, w.fi.ID), "Wren": wren, "the wall": w.wall(t)} {
		for _, who := range []int64{w.fi.ID, w.wren.ID} {
			if got := logTitles(t, c, who); len(got) != 0 {
				t.Errorf("%s reads %q about a goal for the parents", name, got)
			}
		}
	}
	if got := logTitles(t, w.parent(t), w.fi.ID); !slices.Equal(got, want) {
		t.Errorf("a parent reads %q, want %q", got, want)
	}
}

// A goal made for people is in each one's log, under the goal's own rule; one
// who made it themselves, and a goal for the household, make no entry.
func TestAGoalMadeForSomeoneIsInTheirLog(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	box := goals.AContainer(t, w.db)
	body := aNewHabit(w, box.ID)
	body.OwnerIDs = []int64{w.fi.ID, w.alex.ID}
	apitest.WantStatus(t, send(t, w.parent(t), http.MethodPost, "/api/v1/goals", body), http.StatusOK)

	want := []string{"New goal: " + body.Title}
	if got := logTitles(t, w.env.AsPerson(t, w.fi.ID), w.fi.ID); !slices.Equal(got, want) {
		t.Errorf("Fi reads %q in her log, want %q", got, want)
	}
	if got := logTitles(t, w.parent(t), w.alex.ID); len(got) != 0 {
		t.Errorf("the parent who made their own goal reads %q", got)
	}
	// A goal for the household is for nobody in particular.
	household := body
	household.Title, household.Audience, household.Tracking, household.OwnerIDs = "Read twelve books", "household", "shared", []int64{}
	apitest.WantStatus(t, send(t, w.parent(t), http.MethodPost, "/api/v1/goals", household), http.StatusOK)
	if got := logTitles(t, w.parent(t), w.fi.ID); !slices.Equal(got, want) {
		t.Errorf("a household goal changed Fi's log: %q", got)
	}
	// Under the goal's rule: a goal only the parents may see is for them alone.
	for _, g := range read[wire.GoalList](t, w.parent(t), "/api/v1/goals").Goals {
		if g.Title == body.Title {
			w.forParents(t, fmt.Sprintf("goals.goal.%d", g.SeriesID))
		}
	}
	if got := logTitles(t, w.env.AsPerson(t, w.wren.ID), w.fi.ID); len(got) != 0 {
		t.Errorf("a sibling reads %q about a goal for the parents", got)
	}
}
