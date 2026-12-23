package goals_test

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// ruleSet is one way of setting who sees a thing, by its place in the list.
type ruleSet struct {
	name string
	put  func(w *world, thing string, i int) *store.VisibilityRule
}

// TestTheWallIsInsideEveryKidInsideAParent reads every Goals GET as the wall
// with nobody signed in, as each kid and as a parent, under rules that
// rotate, and holds the shape docs/visibility.md gives: what the wall is
// sent a kid is sent, what a kid is sent a parent is sent, and a goal or
// container a reader is not sent is a 404 by id, as an unknown id is. The
// counts of a container's rollup follow the same order.
func TestTheWallIsInsideEveryKidInsideAParent(t *testing.T) {
	t.Parallel()
	rules := []ruleSet{
		{"as seeded", func(*world, string, int) *store.VisibilityRule { return nil }},
		{"parents only", func(_ *world, thing string, _ int) *store.VisibilityRule {
			return &store.VisibilityRule{Thing: thing, Audience: store.AudienceParents}
		}},
		{"Fi only", func(w *world, thing string, _ int) *store.VisibilityRule {
			return &store.VisibilityRule{Thing: thing, Audience: store.AudiencePeople, PersonIDs: []int64{w.fi.ID}}
		}},
		{"everyone", func(_ *world, thing string, _ int) *store.VisibilityRule {
			return &store.VisibilityRule{Thing: thing, Audience: store.AudienceEveryone}
		}},
		{"alternating", func(w *world, thing string, i int) *store.VisibilityRule {
			switch i % 3 {
			case 0:
				return &store.VisibilityRule{Thing: thing, Audience: store.AudienceParents}
			case 1:
				return &store.VisibilityRule{Thing: thing, Audience: store.AudiencePeople, PersonIDs: []int64{w.wren.ID}}
			}
			return &store.VisibilityRule{Thing: thing, Audience: store.AudienceEveryone}
		}},
	}
	scopes := []struct {
		name string
		has  func(thing string) bool
	}{
		{"every thing", func(string) bool { return true }},
		{"containers", func(thing string) bool { return strings.HasPrefix(thing, "goals.container.") }},
		{"goals", func(thing string) bool { return strings.HasPrefix(thing, "goals.goal.") }},
		{"all of Goals", func(thing string) bool { return thing == "goals.everything" }},
	}
	for _, rc := range rules {
		for _, sc := range scopes {
			t.Run(rc.name+" over "+sc.name, func(t *testing.T) {
				t.Parallel()
				w := seededWorld(t)
				parent := w.parent(t)
				things := []string{"goals.everything"}
				for _, c := range read[wire.GoalContainerList](t, parent, "/api/v1/goal-containers?state=all").Containers {
					things = append(things, fmt.Sprintf("goals.container.%d", c.ID))
				}
				seenSeries := map[int64]bool{}
				for _, g := range read[wire.GoalList](t, parent, "/api/v1/goals?from=2026-01-01&to=2026-12-31").Goals {
					if !seenSeries[g.SeriesID] {
						seenSeries[g.SeriesID] = true
						things = append(things, fmt.Sprintf("goals.goal.%d", g.SeriesID))
					}
				}
				for i, thing := range things {
					if !sc.has(thing) {
						continue
					}
					if r := rc.put(w, thing, i); r != nil {
						if err := w.db.VisibilityPut(t.Context(), *r); err != nil {
							t.Fatal(err)
						}
					}
				}
				readers := []struct {
					name   string
					client *apitest.Client
				}{{"the wall", w.wall(t)}, {"Fi", w.env.AsPerson(t, w.fi.ID)}, {"Wren", w.env.AsPerson(t, w.wren.ID)}, {"a parent", parent}}
				sets := make([]map[string]int, len(readers))
				for i, r := range readers {
					sets[i] = readEverything(t, r.client, parent)
				}
				// isMoreForParents is true exactly when the parents are sent a
				// goal in the list that this reader is not.
				for i := range 3 {
					missing := 0
					for key := range sets[3] {
						if listedGoal.MatchString(key) && sets[i][key] == 0 {
							missing++
						}
					}
					if got := sets[i][keptKey] == 1; got != (missing > 0) {
						t.Errorf("%s: isMoreForParents is %v and the parents are sent %d goals more", readers[i].name, got, missing)
					}
				}
				// The wall in each kid, each kid in the parent; a count is no
				// smaller for a wider reader.
				for key, n := range sets[0] {
					if key == keptKey {
						continue
					}
					for _, i := range []int{1, 2} {
						if sets[i][key] < n {
							t.Errorf("%s is sent %s (%d) and %s is sent %d", readers[0].name, key, n, readers[i].name, sets[i][key])
						}
					}
				}
				for i := range 3 {
					for key, n := range sets[i] {
						if key == keptKey {
							continue
						}
						if sets[3][key] < n {
							t.Errorf("%s is sent %s (%d) and %s is sent %d", readers[i].name, key, n, readers[3].name, sets[3][key])
						}
					}
				}
			})
		}
	}
}

// listedGoal is the key of a goal GET /goals sent.
var listedGoal = regexp.MustCompile(`^goal \d+$`)

// keptKey is where readEverything puts GET /goals' isMoreForParents.
const keptKey = "isMoreForParents"

// readEverything reads every Goals GET as c and answers what it was sent as
// keys, each true; a goal or container by id is a key only when it answered
// 200, and must be 404 otherwise. all is a parent's client, for the ids.
func readEverything(t *testing.T, c, all *apitest.Client) map[string]int {
	t.Helper()
	out := map[string]int{}
	list := read[wire.GoalList](t, c, "/api/v1/goals?from=2026-01-01&to=2026-12-31")
	for _, g := range list.Goals {
		out[fmt.Sprintf("goal %d", g.ID)] = 1
	}
	if list.IsMoreForParents {
		out[keptKey] = 1
	}
	out["goals open"] = list.Rollup.GoalsOpen
	out["goals done"] = list.Rollup.GoalsDone
	for _, g := range read[wire.GoalList](t, c, "/api/v1/goals").Goals {
		out[fmt.Sprintf("live goal %d", g.ID)] = 1
	}
	for _, e := range read[wire.GoalEntryList](t, c, "/api/v1/goal-entries?from=2026-01-01&to=2026-12-31").Entries {
		out[fmt.Sprintf("entry %d", e.ID)] = 1
	}
	conts := read[wire.GoalContainerList](t, c, "/api/v1/goal-containers?state=all").Containers
	for _, ct := range conts {
		out[fmt.Sprintf("container %d", ct.ID)] = 1
		out[fmt.Sprintf("container %d open", ct.ID)] = ct.Rollup.GoalsOpen
		out[fmt.Sprintf("container %d done", ct.ID)] = ct.Rollup.GoalsDone
	}
	for _, ct := range read[wire.GoalContainerList](t, all, "/api/v1/goal-containers?state=all").Containers {
		key := fmt.Sprintf("container %d", ct.ID)
		path := fmt.Sprintf("/api/v1/goal-containers/%d", ct.ID)
		resp := apitest.Do(t, c, http.MethodGet, path, nil)
		inList := out[key] == 1
		switch resp.StatusCode {
		case http.StatusOK:
			if !inList {
				t.Errorf("%s is answered by id and not in the list", key)
			}
			d := apitest.Decode[wire.GoalContainerDetail](t, resp)
			for _, g := range d.Goals {
				out[fmt.Sprintf("goal %d under container", g.ID)] = 1
			}
			for _, ch := range d.Containers {
				out[fmt.Sprintf("container %d under container", ch.ID)] = 1
			}
			ents := read[wire.GoalEntryList](t, c, path+"/entries?from=2026-01-01&to=2026-12-31")
			for _, e := range ents.Entries {
				out[fmt.Sprintf("entry %d by container", e.ID)] = 1
			}
		case http.StatusNotFound:
			if inList {
				t.Errorf("%s is in the list and 404 by id", key)
			}
		default:
			t.Fatalf("GET %s: status %d", path, resp.StatusCode)
		}
	}
	listed := read[wire.GoalList](t, all, "/api/v1/goals?from=2026-01-01&to=2026-12-31").Goals
	var series []int64
	for _, g := range listed {
		path := fmt.Sprintf("/api/v1/goals/%d", g.ID)
		resp := apitest.Do(t, c, http.MethodGet, path, nil)
		switch resp.StatusCode {
		case http.StatusOK:
			out[fmt.Sprintf("goal %d by id", g.ID)] = 1
			for _, e := range read[wire.GoalEntryList](t, c, path+"/entries?from=2026-01-01&to=2026-12-31").Entries {
				out[fmt.Sprintf("entry %d by goal", e.ID)] = 1
			}
		case http.StatusNotFound:
			if out[fmt.Sprintf("goal %d", g.ID)] == 1 {
				t.Errorf("goal %d is in the list and 404 by id", g.ID)
			}
		default:
			t.Fatalf("GET %s: status %d", path, resp.StatusCode)
		}
		if !slices.Contains(series, g.SeriesID) {
			series = append(series, g.SeriesID)
			resp := apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/goal-series/%d", g.SeriesID), nil)
			if resp.StatusCode == http.StatusOK {
				out[fmt.Sprintf("series %d", g.SeriesID)] = 1
			} else if resp.StatusCode != http.StatusNotFound {
				t.Fatalf("goal-series %d: status %d", g.SeriesID, resp.StatusCode)
			}
		}
	}
	return out
}

// TestAGoalTheWallAndAKidAreBothSentDiffersOnlyInWhatTheyMayDo holds that the
// one thing that differs on a goal both are sent is the can flags: neither
// the wall nor a kid may change a goal (a parent does), the wall logs
// nothing, and a kid logs a track only when it lists them. Everything else
// on the goal is the same answer. Goals keeps no private goal: nothing here
// is the owner's alone, so there is no such goal to hold back.
func TestAGoalTheWallAndAKidAreBothSentDiffersOnlyInWhatTheyMayDo(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	wall := read[wire.GoalList](t, w.wall(t), "/api/v1/goals").Goals
	for _, kid := range []store.Person{w.fi, w.wren} {
		sent := map[int64]wire.Goal{}
		for _, g := range read[wire.GoalList](t, w.env.AsPerson(t, kid.ID), "/api/v1/goals").Goals {
			sent[g.ID] = g
		}
		for _, g := range wall {
			k, ok := sent[g.ID]
			if !ok {
				t.Errorf("%s is not sent goal %d, which the wall is", kid.Name, g.ID)
				continue
			}
			if g.Can.CanManage || k.Can.CanManage {
				t.Errorf("goal %d: the wall (%v) or %s (%v) may manage", g.ID, g.Can.CanManage, kid.Name, k.Can.CanManage)
			}
			if len(g.Tracks) != len(k.Tracks) {
				t.Fatalf("goal %d: the wall is sent %d tracks and %s %d", g.ID, len(g.Tracks), kid.Name, len(k.Tracks))
			}
			for i := range g.Tracks {
				if g.Tracks[i].Can.CanLog {
					t.Errorf("goal %d: the wall may log a track", g.ID)
				}
				if want := slices.Contains(k.Tracks[i].Can.LogPersonIDs, kid.ID) && k.Can.CanLogByHand; k.Tracks[i].Can.CanLog != want {
					t.Errorf("goal %d: %s canLog is %v, want %v", g.ID, kid.Name, k.Tracks[i].Can.CanLog, want)
				}
				if !slices.Equal(g.Tracks[i].Can.LogPersonIDs, k.Tracks[i].Can.LogPersonIDs) {
					t.Errorf("goal %d: who may log differs by reader", g.ID)
				}
			}
		}
	}
}
