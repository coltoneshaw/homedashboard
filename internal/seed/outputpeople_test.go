package seed_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestMayReadEachIsMayReadOverTheSeed holds the batch to the rule asked
// one person at a time, for every viewer of a seeded household and every
// output, with nothing picked.
func TestMayReadEachIsMayReadOverTheSeed(t *testing.T) {
	t.Parallel()
	o := &outward{t: t}
	env := moduletest.New(t, o.connected()...)
	env.Seeded(t)
	d := env.Modules.Deps()
	family := env.People(t)
	people := make([]int64, len(family))
	viewers := make([]auth.Principal, 0, 1+len(family))
	viewers = append(viewers, auth.Principal{Kind: auth.KindDevice, DeviceID: 1})
	for i, p := range family {
		people[i] = p.ID
		viewers = append(viewers, auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: p.ID, Role: p.Role})
	}
	outputs, err := home.LiveOutputs(t.Context(), d)
	if err != nil {
		t.Fatal(err)
	}
	for _, viewer := range viewers {
		sight, err := kit.SeesAs(t.Context(), env.DB, viewer)
		if err != nil {
			t.Fatal(err)
		}
		for i := range outputs {
			out := &outputs[i]
			got, err := kit.MayReadEach(t.Context(), d, sight, out, home.GoalPicked{}, people)
			if err != nil {
				t.Fatalf("%s: %v", out.Key, err)
			}
			var want []int64
			for _, person := range people {
				ok, err := kit.MayRead(t.Context(), d, sight, out, home.GoalPicked{}, person)
				if err != nil {
					t.Fatalf("%s: %v", out.Key, err)
				}
				if ok {
					want = append(want, person)
				}
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s as person %d (%s): MayReadEach %v, MayRead %v", out.Key, viewer.PersonID, viewer.Role, got, want)
			}
		}
	}
}

// TestOutputsListWhoEachIsFor reads GET /outputs over a seeded household:
// an output with a number per person lists the active people this reader
// may read it for, each of whom GET /outputs/read then answers and no one
// else; a person set inactive is not listed; a household's number lists
// nobody; an output of a module that is
// off is not there.
func TestOutputsListWhoEachIsFor(t *testing.T) {
	t.Parallel()
	o := &outward{t: t}
	env := moduletest.New(t, o.connected()...)
	env.Seeded(t)
	var active []int64
	for _, p := range env.People(t) {
		if p.Active {
			active = append(active, p.ID)
		}
	}
	list := func(t *testing.T, c *apitest.Client) map[string]wire.Output {
		t.Helper()
		got := apitest.Decode[wire.OutputList](t, apitest.Do(t, c, http.MethodGet, "/api/v1/outputs", nil))
		byKey := map[string]wire.Output{}
		for _, out := range got.Outputs {
			byKey[out.Key] = out
		}
		return byKey
	}
	readable := func(t *testing.T, c *apitest.Client, key string, person int64) bool {
		t.Helper()
		b, err := json.Marshal([]wire.OutputAsk{{Key: key, PersonID: person, Window: "month"}})
		if err != nil {
			t.Fatal(err)
		}
		got := apitest.Decode[wire.OutputReadList](t, apitest.Do(t, c, http.MethodGet,
			"/api/v1/outputs/read?"+url.Values{"ask": {string(b)}}.Encode(), nil))
		return len(got.Answers) == 1 && got.Answers[0].Standing != "unavailable"
	}

	viewers := []struct {
		name   string
		client *apitest.Client
		miles  bool
		parent bool
		chores bool
	}{
		{"a parent", env.AsParent(t), true, true, true},
		{"a kid", env.AsPerson(t, env.Person(t, "Fi").ID), false, false, true},
		{"the wall", env.AsDevice(t), false, false, false},
	}
	for _, v := range viewers {
		byKey := list(t, v.client)
		miles, ok := byKey["fitness.miles"]
		if ok != v.miles {
			t.Fatalf("%s: fitness.miles listed %v, want %v", v.name, ok, v.miles)
		}
		if !ok {
			if _, has := byKey["fitness.workouts"]; has {
				t.Errorf("%s: fitness.workouts is listed for nobody", v.name)
			}
		}
		if v.parent {
			if len(miles.PersonIDs) == 0 || len(miles.PersonIDs) >= len(active) {
				t.Errorf("%s: miles for %v, want only the people with a Fitness thing of %v", v.name, miles.PersonIDs, active)
			}
		}
		for _, person := range miles.PersonIDs {
			if !readable(t, v.client, "fitness.miles", person) {
				t.Errorf("%s: person %d is listed but read refuses", v.name, person)
			}
		}
		if v.chores {
			if jobs := byKey["chores.jobs_done"]; len(jobs.PersonIDs) == 0 {
				t.Errorf("%s: chores.jobs_done lists nobody", v.name)
			}
		}
		for key, out := range byKey {
			if !slices.Contains(out.For, home.GoalForPeople) && out.PersonIDs != nil {
				t.Errorf("%s: %s has only the household's number and lists %v", v.name, key, out.PersonIDs)
			}
		}
	}

	listed := list(t, env.AsParent(t))["fitness.miles"].PersonIDs
	gone := listed[len(listed)-1]
	if err := store.ExecOne(t.Context(), env.DB, "set a person inactive", `UPDATE people SET active = false WHERE id = $1`, gone); err != nil {
		t.Fatal(err)
	}
	if ids := list(t, env.AsParent(t))["fitness.miles"].PersonIDs; slices.Contains(ids, gone) || len(ids) != len(listed)-1 {
		t.Errorf("with person %d inactive, miles for %v", gone, ids)
	}

	if err := env.DB.ModuleSwitch(t.Context(), "fitness", false); err != nil {
		t.Fatal(err)
	}
	if _, ok := list(t, env.AsParent(t))["fitness.miles"]; ok {
		t.Error("fitness.miles is listed with Fitness off")
	}
}
