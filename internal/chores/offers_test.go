package chores_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/chores"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/home/offertest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Jobs done holds the read contract, one reading for each person and day,
// and an undone tick is gone from the next read.
func TestJobsDoneHoldsTheContract(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	fiJob, wrenJob := w.owned(t, w.fiID, "weekly", 3), w.owned(t, w.wrenID, "weekly", 3)
	for _, c := range []struct {
		job  int64
		date string
	}{{wrenJob, "2026-11-17"}, {fiJob, "2026-12-01"}, {wrenJob, "2026-12-01"}, {wrenJob, "2026-12-14"}} {
		tick(t, w.parent, c.job, c.date, nil, http.StatusOK)
	}
	svc := chores.New(w.env.Modules.Deps().For("chores"))
	offers := svc.GoalOffers()
	if len(offers) != 1 || offers[0].Key != "chores.jobs_done" || offers[0].Goal != home.OutputGoalYes || offers[0].ParentsOnly {
		t.Fatalf("offers = %+v, want chores.jobs_done, a goal anyone may be shown", offers)
	}
	o := offers[0]
	from, to := dates.MustParse("2026-11-16"), dates.MustParse("2026-12-14")
	offertest.Contract(t, o, home.GoalAsk{People: []int64{w.fiID, w.wrenID}, From: from, To: to})

	read := func() map[string]quantity.Quantity {
		t.Helper()
		got, err := o.Read(t.Context(), home.GoalAsk{People: []int64{w.wrenID}, From: from, To: to})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]quantity.Quantity{}
		for _, r := range got.Readings {
			if r.PersonID != w.wrenID {
				t.Errorf("a reading of person %d was sent for %d", r.PersonID, w.wrenID)
			}
			out[r.On.String()] += r.Value
		}
		return out
	}
	one := quantity.Whole(1)
	tests := []struct {
		name string
		undo bool
		want map[string]quantity.Quantity
	}{
		{"each day Wren ticked", false, map[string]quantity.Quantity{"2026-11-17": one, "2026-12-01": one, "2026-12-14": one}},
		{"after this week's tick is undone", true, map[string]quantity.Quantity{"2026-11-17": one, "2026-12-01": one}},
	}
	for _, tc := range tests {
		if tc.undo {
			untick(t, w.parent, wrenJob, "2026-12-14", http.StatusOK)
		}
		if got := read(); fmt.Sprint(got) != fmt.Sprint(tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The stars output is the bank as it stands, the household's, and no goal
// is made from it.
func TestStarsIsTheBank(t *testing.T) {
	t.Parallel()
	w := raceWorld(t)
	outputs := chores.New(w.env.Modules.Deps().For("chores")).Outputs()
	if len(outputs) != 1 || outputs[0].Key != "chores.stars" || outputs[0].Goal != home.OutputGoalNo || outputs[0].Read != nil {
		t.Fatalf("outputs = %+v, want chores.stars with no goal and no Read", outputs)
	}
	got, err := outputs[0].Now(t.Context(), home.NowAsk{})
	if err != nil {
		t.Fatal(err)
	}
	if want := quantity.Whole(int64(w.balance(t))); got.Value != want || got.Standing != home.NowOK {
		t.Errorf("now = %+v, want %d and ok", got, want)
	}
}

// Over the seed, Wren's jobs this week and the bank answer ok through
// GET /outputs/read, to a parent, to Wren and to the wall.
func TestTheSeedAnswersThroughOutputsRead(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	wren := env.Person(t, "Wren").ID
	asks := []wire.OutputAsk{
		{Key: "chores.jobs_done", PersonID: wren, Window: home.WindowWeek},
		{Key: "chores.stars"},
	}
	b, err := json.Marshal(asks)
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/outputs/read?" + url.Values{"ask": {string(b)}}.Encode()
	readers := []struct {
		name   string
		client func() *apitest.Client
	}{
		{"a parent", func() *apitest.Client { return env.AsParent(t) }},
		{"Wren", func() *apitest.Client { return env.AsPerson(t, wren) }},
		{"the wall", func() *apitest.Client { return env.AsDevice(t) }},
	}
	for _, r := range readers {
		got := apitest.Decode[wire.OutputReadList](t, apitest.Do(t, r.client(), http.MethodGet, path, nil))
		if len(got.Answers) != len(asks) {
			t.Fatalf("%s: %d answers, want %d", r.name, len(got.Answers), len(asks))
		}
		for i, a := range got.Answers {
			if a.Standing != "ok" || a.ValueMilli == nil {
				t.Errorf("%s: %s is %q %q, want ok with a number", r.name, asks[i].Key, a.Standing, a.Detail)
			}
		}
		// The seed ticks two of Wren's jobs today.
		if v := got.Answers[0].ValueMilli; v != nil && *v < quantity.Whole(2).Reveal() {
			t.Errorf("%s: Wren's jobs this week = %d thousandths, want at least two jobs", r.name, *v)
		}
	}
}

// Every place a unit goes out says the word for one as well as for many:
// the read's answer, the outputs list and the goal types.
func TestJobsDoneSaysJobAndJobsOnEveryRoute(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	wren := env.Person(t, "Wren").ID
	parent := env.AsParent(t)
	b, err := json.Marshal([]wire.OutputAsk{{Key: "chores.jobs_done", PersonID: wren, Window: home.WindowWeek}})
	if err != nil {
		t.Fatal(err)
	}
	read := apitest.Decode[wire.OutputReadList](t, apitest.Do(t, parent, http.MethodGet,
		"/api/v1/outputs/read?"+url.Values{"ask": {string(b)}}.Encode(), nil))
	outputs := apitest.Decode[wire.OutputList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/outputs", nil))
	goalTypes := apitest.Decode[wire.GoalTypeList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/goal-types", nil))

	got := map[string]wire.GoalUnit{}
	if len(read.Answers) != 1 || read.Answers[0].Unit == nil {
		t.Fatalf("the read answered %+v, want one answer with a unit", read.Answers)
	}
	got["GET /outputs/read"] = *read.Answers[0].Unit
	for _, o := range outputs.Outputs {
		if o.Key == "chores.jobs_done" {
			got["GET /outputs"] = o.Unit
		}
	}
	for _, typ := range goalTypes.Types {
		if typ.Key == "chores.jobs_done" {
			got["GET /goal-types"] = typ.Unit
		}
	}
	for _, route := range []string{"GET /outputs/read", "GET /outputs", "GET /goal-types"} {
		u, ok := got[route]
		if !ok {
			t.Errorf("%s does not list chores.jobs_done", route)
			continue
		}
		if u.Label != "jobs" || u.LabelOne != "job" {
			t.Errorf("%s: unit says %q and %q, want jobs and job", route, u.Label, u.LabelOne)
		}
	}
}
