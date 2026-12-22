package goals_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// countGoal is a weekly count of 3 a week, for the household, with the keys
// of with laid over it.
func countGoal(title string, with body) body {
	g := body{
		"title": title, "typeKey": "count", "frame": "repeating", "period": "week", "startOn": "2027-03-10",
		"audience": "household", "tracking": "shared",
		"unit":    body{"kind": "count", "label": "books", "decimals": 0, "stepMilli": 1000},
		"targets": []body{{"targetMilli": 3000}},
	}
	for k, v := range with {
		if v == nil {
			delete(g, k) // nil takes a key out
			continue
		}
		g[k] = v
	}
	return g
}

func makeGoal(t *testing.T, c *apitest.Client, in body) wire.GoalDetail {
	t.Helper()
	return send[wire.GoalDetail](t, c, http.MethodPost, "/api/v1/goals", in, http.StatusCreated)
}

func refuseGoal(t *testing.T, c *apitest.Client, in body, status int) string {
	t.Helper()
	return problem(t, c, http.MethodPost, "/api/v1/goals", in, status)
}

func TestMakingAGoal(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	people := func(role string, ids ...int64) []body {
		out := make([]body, 0, len(ids))
		for _, id := range ids {
			out = append(out, body{"personId": id, "role": role})
		}
		return out
	}

	// With no container anywhere, the family's one is made and the goal goes in it.
	household := makeGoal(t, alex, countGoal("Read together", nil))
	if len(household.Tracks) != 1 || household.Tracks[0].PersonID != nil {
		t.Errorf("a household goal reads back with tracks %+v, want one shared", household.Tracks)
	}
	if n := len(send[wire.GoalContainerList](t, alex, http.MethodGet, "/api/v1/goal-containers", nil, http.StatusOK).Containers); n != 1 {
		t.Errorf("a goal with no container made %d containers, want 1", n)
	}
	again := makeGoal(t, alex, countGoal("Another", nil))
	if again.ContainerID != household.ContainerID {
		t.Error("a second goal with no container went somewhere else than the family's one")
	}

	for _, tc := range []struct {
		name       string
		with       body
		wantTracks int
		person     []int64 // each track's person, in order; 0 for none
	}{
		{"one person", body{
			"audience": "people", "tracking": "each", "people": people("owner", w.finn.ID),
			"targets": []body{{"personId": w.finn.ID, "targetMilli": 3000}},
		}, 1, []int64{w.finn.ID}},
		{"several, one number", body{"audience": "people", "tracking": "shared", "people": people("owner", w.finn.ID, w.wren.ID)}, 1, []int64{0}},
		{"several, their own", body{
			"audience": "people", "tracking": "each", "people": people("owner", w.finn.ID, w.wren.ID),
			"targets": []body{{"personId": w.finn.ID, "targetMilli": 3000}, {"personId": w.wren.ID, "targetMilli": 2000}},
		}, 2, []int64{w.finn.ID, w.wren.ID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := makeGoal(t, alex, countGoal(tc.name, tc.with))
			if len(got.Tracks) != tc.wantTracks {
				t.Fatalf("%d tracks, want %d", len(got.Tracks), tc.wantTracks)
			}
			for i, tr := range got.Tracks {
				var p int64
				if tr.PersonID != nil {
					p = *tr.PersonID
				}
				if p != tc.person[i] {
					t.Errorf("track %d is for %d, want %d", i, p, tc.person[i])
				}
			}
		})
	}

	// A countdown has no track; a checklist has steps.
	cd := makeGoal(t, alex, body{
		"title": "Lake trip", "typeKey": "countdown", "frame": "by_date", "startOn": "2027-03-10",
		"dueOn": "2027-06-10", "audience": "household", "tracking": "shared",
	})
	if len(cd.Tracks) != 0 {
		t.Errorf("a countdown has %d tracks, want none", len(cd.Tracks))
	}
	list := makeGoal(t, alex, body{
		"title": "Pack", "typeKey": "checklist", "frame": "open", "startOn": "2027-03-10",
		"audience": "household", "tracking": "shared", "steps": []body{{"title": "Tent"}, {"title": "Stove", "isGate": true}},
	})
	if len(list.Steps) != 2 {
		t.Errorf("a checklist has %d steps, want 2", len(list.Steps))
	}

	// Each broken rule is 422 or 409 with a sentence and never a 500.
	for _, tc := range []struct {
		name   string
		in     body
		status int
	}{
		{"an offered-looking key", countGoal("x", body{"typeKey": "example.waterings"}), http.StatusConflict},
		{"a type that is not there", countGoal("x", body{"typeKey": "nonesuch"}), http.StatusConflict},
		{"a household with an owner", countGoal("x", body{"people": people("owner", w.finn.ID)}), http.StatusUnprocessableEntity},
		{"people with no owner", countGoal("x", body{"audience": "people"}), http.StatusUnprocessableEntity},
		{"a shared goal with two numbers", countGoal("x", body{"targets": []body{{"targetMilli": 1000}, {"targetMilli": 2000}}}), http.StatusUnprocessableEntity},
		{"each with a number for a stranger", countGoal("x", body{
			"audience": "people", "tracking": "each",
			"people": people("owner", w.finn.ID), "targets": []body{{"personId": w.wren.ID, "targetMilli": 1000}},
		}), http.StatusUnprocessableEntity},
		{"a household that tracks each", countGoal("x", body{"tracking": "each"}), http.StatusUnprocessableEntity},
		{"steps on a count", countGoal("x", body{"steps": []body{{"title": "No"}}}), http.StatusUnprocessableEntity},
		{"a person not in the family", countGoal("x", body{"audience": "people", "tracking": "shared", "people": people("owner", 99999)}), http.StatusUnprocessableEntity},
		{"a frame the type does not offer", countGoal("x", body{"typeKey": "measure", "frame": "repeating", "period": "week"}), http.StatusUnprocessableEntity},
		{"a rhythm longer than its period", countGoal("x", body{"rhythm": "month"}), http.StatusUnprocessableEntity},
		{"a due day before the start", countGoal("x", body{"frame": "by_date", "period": nil, "startOn": "2027-03-10", "dueOn": "2027-03-01"}), http.StatusUnprocessableEntity},
		{"a goal by a date with no due day", countGoal("x", body{"frame": "by_date", "period": nil}), http.StatusUnprocessableEntity},
		{"a year that ends mid-year", countGoal("x", body{"frame": "year", "period": nil, "dueOn": "2027-06-30"}), http.StatusUnprocessableEntity},
		{"a start and a target that are one", body{
			"title": "x", "typeKey": "measure", "frame": "open", "startOn": "2027-03-10",
			"audience": "household", "tracking": "shared", "targets": []body{{"startMilli": 5000, "targetMilli": 5000}},
		}, http.StatusUnprocessableEntity},
		{"a container that is not there", countGoal("x", body{"containerId": 99999}), http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := refuseGoal(t, alex, tc.in, tc.status); got == "" {
				t.Error("refused with no sentence")
			}
		})
	}

	// Not in a put-away container.
	away := makeContainer(t, alex, body{"name": "Old"})
	send[wire.GoalContainer](t, alex, http.MethodPut, fmt.Sprintf("/api/v1/goal-containers/%d/put-away", away.ID), body{"goals": []any{}}, http.StatusOK)
	if got := refuseGoal(t, alex, countGoal("x", body{"containerId": away.ID}), http.StatusConflict); got != "That one is put away." {
		t.Errorf("a goal in a put-away container says %q", got)
	}
	// Only a parent makes one.
	apitest.WantStatus(t, apitest.Do(t, w.env.AsPerson(t, w.finn.ID), http.MethodPost, "/api/v1/goals", countGoal("x", nil)), http.StatusForbidden)
}

func TestCatchUpIsOffUnlessAskedAndAllowed(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	if got := makeGoal(t, alex, countGoal("Plain", nil)); got.IsCatchUp {
		t.Error("a count made without the field reads isCatchUp true")
	}
	if got := makeGoal(t, alex, countGoal("Caught up", body{"isCatchUp": true})); !got.IsCatchUp {
		t.Error("a weekly count refused the switch")
	}
	const sentence = "Only an amount that adds up in a week or a month can be caught up."
	for name, in := range map[string]body{
		"a habit": {
			"title": "x", "typeKey": "habit", "frame": "repeating", "period": "week", "startOn": "2027-03-10",
			"audience": "household", "tracking": "shared", "isCatchUp": true, "targets": []body{{"targetMilli": 3000}},
		},
		"a count by a date": countGoal("x", body{"frame": "by_date", "period": nil, "dueOn": "2027-06-10", "isCatchUp": true}),
		"a measure": {
			"title": "x", "typeKey": "measure", "frame": "open", "startOn": "2027-03-10",
			"audience": "household", "tracking": "shared", "isCatchUp": true, "targets": []body{{"targetMilli": 3000}},
		},
		"a checklist": {
			"title": "x", "typeKey": "checklist", "frame": "open", "startOn": "2027-03-10",
			"audience": "household", "tracking": "shared", "isCatchUp": true,
		},
	} {
		if got := refuseGoal(t, alex, in, http.StatusUnprocessableEntity); got != sentence {
			t.Errorf("%s: says %q", name, got)
		}
	}
}

func TestANewThingIsNeverSeenByTheWrongReader(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	wall := w.wall(t)
	finn, wren := w.env.AsPerson(t, w.finn.ID), w.env.AsPerson(t, w.wren.ID)

	shared := makeContainer(t, alex, body{"name": "Everyone's"})
	secret := makeGoal(t, alex, countGoal("Surprise", body{"containerId": shared.ID, "seenBy": body{"audience": "parents"}}))
	if got := len(read[wire.GoalList](t, wall, "/api/v1/goals").Goals); got != 0 {
		t.Errorf("the wall's first read after the 201 lists %d goals, want none", got)
	}
	refused(t, wall, fmt.Sprintf("/api/v1/goals/%d", secret.ID), http.StatusNotFound)
	roll := send[wire.GoalContainerDetail](t, wall, http.MethodGet, fmt.Sprintf("/api/v1/goal-containers/%d", shared.ID), nil, http.StatusOK)
	if tracksCounted(roll.Rollup) != 0 {
		t.Errorf("the container's roll-up for the wall counts %d, want 0", tracksCounted(roll.Rollup))
	}

	hidden := makeContainer(t, alex, body{"name": "Parents' corner", "seenBy": body{"audience": "parents"}})
	for _, gc := range read[wire.GoalContainerList](t, wall, "/api/v1/goal-containers").Containers {
		if gc.ID == hidden.ID {
			t.Error("a container made for parents is on the wall's list")
		}
	}

	// People: Finn's face session reads it, Wren's does not.
	mine := makeGoal(t, alex, countGoal("Finn's own", body{"seenBy": body{"audience": "people", "personIds": []int64{w.finn.ID}}}))
	path := fmt.Sprintf("/api/v1/goals/%d", mine.ID)
	read[wire.GoalDetail](t, finn, path)
	refused(t, wren, path, http.StatusNotFound)

	// A create that fails after the rule would have been written leaves no rule.
	bad := countGoal("Same title", body{"seenBy": body{"audience": "parents"}, "rhythm": "month"})
	refuseGoal(t, alex, bad, http.StatusUnprocessableEntity)
	ok := makeGoal(t, alex, countGoal("Same title", nil))
	read[wire.GoalDetail](t, wall, fmt.Sprintf("/api/v1/goals/%d", ok.ID))
	if refuseGoal(t, alex, countGoal("x", body{"seenBy": body{"audience": "people", "personIds": []int64{99999}}}), http.StatusUnprocessableEntity) == "" {
		t.Error("a rule naming nobody in the family has no sentence")
	}
}

func TestWhoSeesItHasNoRuleByType(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	wall := w.wall(t)

	money := body{
		"typeKey": "measure", "frame": "open", "period": nil, "targets": []body{{"targetMilli": 100000}},
		"unit": body{"kind": "money", "label": "$", "decimals": 2, "stepMilli": 10},
	}
	habit := body{"typeKey": "habit", "frame": "repeating", "period": "week"}
	kinds := map[string]body{"a count": nil, "a habit": habit, "a money measure": money}

	// No seenBy: the device reads all three, money included.
	for name, with := range kinds {
		g := makeGoal(t, alex, countGoal(name, with))
		read[wire.GoalDetail](t, wall, fmt.Sprintf("/api/v1/goals/%d", g.ID))
	}
	// The same seenBy gives the same readers.
	for name, with := range kinds {
		in := countGoal(name+" for parents", with)
		in["seenBy"] = body{"audience": "parents"}
		g := makeGoal(t, alex, in)
		refused(t, wall, fmt.Sprintf("/api/v1/goals/%d", g.ID), http.StatusNotFound)
	}
}

func TestGoalPaceReadsNoDatabase(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	pace := func(q string) wire.GoalPaceOffer {
		return read[wire.GoalPaceOffer](t, alex, "/api/v1/goal-pace?"+q)
	}

	if p := pace("typeKey=count&frame=repeating&period=week&targetMilli=3000"); p.IsAsked || !p.CanCatchUp {
		t.Errorf("N a week: asked %v, canCatchUp %v, want not asked and true", p.IsAsked, p.CanCatchUp)
	}
	year := pace("typeKey=count&frame=by_date&startOn=2027-01-01&dueOn=2027-12-31&targetMilli=12000")
	if !year.IsAsked || len(year.Rhythms) == 0 || year.Chosen != "month" {
		t.Errorf("12 a year: asked %v, chosen %q, %d rhythms; want asked with month chosen", year.IsAsked, year.Chosen, len(year.Rhythms))
	}
	for _, r := range year.Rhythms {
		if r.Sentence == "" {
			t.Errorf("rhythm %q has no sentence", r.Rhythm)
		}
	}
	for name, q := range map[string]string{
		"a habit":         "typeKey=habit&frame=repeating&period=week",
		"a by-date count": "typeKey=count&frame=by_date&dueOn=2027-12-31&targetMilli=12000",
		"a measure":       "typeKey=measure&frame=open",
	} {
		if pace(q).CanCatchUp {
			t.Errorf("%s may be caught up", name)
		}
	}
	refused(t, alex, "/api/v1/goal-pace?typeKey=nonesuch&frame=open", http.StatusNotFound)
}
