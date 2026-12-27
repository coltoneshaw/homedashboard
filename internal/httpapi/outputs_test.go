package httpapi

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// fakeThings is a module's things for a test.
type fakeThings []home.Thing

func (f fakeThings) Things(context.Context) ([]home.Thing, error) { return f, nil }

// fakeOutput is an output of the test module zz.
func fakeOutput(name string, choices ...home.GoalChoice) home.Output {
	return home.Output{
		Key: "zz." + name, Module: "zz", Label: name, Blurb: "A test number", Kind: home.OutputNumber,
		For: []string{home.GoalForPeople},
		Fields: []home.GoalField{{
			Key: "which", Label: "Which", Kind: home.GoalFieldOne, Required: true,
			Choices: func(context.Context) ([]home.GoalChoice, error) { return choices, nil },
		}},
		Reveals: func(context.Context, home.GoalPicked, int64) ([][]string, error) { return [][]string{{"zz.open"}}, nil },
		Goal:    home.OutputGoalNo,
		Number:  home.Number{Unit: home.GoalUnit{Kind: "count", Label: "times", Step: quantity.Scale}, Shape: home.GoalShapeTotal},
	}
}

// withFakeOutputs adds the test module zz's things and outputs to a server
// that has answered nothing yet.
func withFakeOutputs(ts *testServer) {
	src := ts.Server.home.Src
	src.Visibles = append(src.Visibles, home.ModuleThings{Module: "zz", Source: fakeThings{
		{ID: "zz.open", Name: "Open", Open: true},
		{ID: "zz.closed", Name: "Closed", Open: false},
		{ID: "zz.inside", Name: "Inside closed", Parent: "zz.closed", Open: true},
	}})
	open := home.GoalChoice{Value: "1", Label: "Open", Thing: "zz.open"}
	// The module slips: it offers what it should have kept from a kid.
	closed := home.GoalChoice{Value: "2", Label: "Closed", Thing: "zz.closed"}
	inside := home.GoalChoice{Value: "3", Label: "Inside", Thing: "zz.inside"}
	unknown := home.GoalChoice{Value: "4", Label: "Not a thing", Thing: "zz.nope"}
	plain := home.GoalChoice{Value: "5", Label: "Plain"}
	level := fakeOutput("level", open)
	level.Shape, level.Counting = home.GoalShapeLevel, ""
	money := fakeOutput("money", open)
	money.ParentsOnly, money.Goal = true, home.OutputGoalLocked
	money.Unit = home.GoalUnit{Kind: "money", Label: "$", Decimals: 2, Step: quantity.Scale}
	fed := fakeOutput("fed", open)
	fed.Integrations = []string{"zz.system"}
	src.Outputs = append(src.Outputs, fakeOutput("count", open, closed, inside, unknown, plain), level, money, fed)
}

func TestListOutputs(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	withFakeOutputs(ts)
	kid := ts.Person(t, "Fi")

	all := []string{"1", "2", "3", "4", "5"}
	cases := []struct {
		name    string
		client  func() *apitest.Client
		keys    []string
		choices []string
	}{
		{"a parent", func() *apitest.Client { return ts.AsParent(t) }, []string{"zz.count", "zz.level", "zz.money"}, all},
		// The thing inside a closed one starts open itself, and nobody has
		// said otherwise of it.
		{"a kid", func() *apitest.Client { return ts.AsPerson(t, kid.ID) }, []string{"zz.count", "zz.level"}, []string{"1", "3", "5"}},
		{"a wall", func() *apitest.Client { return ts.AsDevice(t) }, []string{"zz.count", "zz.level"}, []string{"1", "3", "5"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			list := apitest.Decode[wire.OutputList](t, apitest.Do(t, tc.client(), http.MethodGet, "/api/v1/outputs", nil))
			byKey := map[string]wire.Output{}
			var keys []string
			for _, o := range list.Outputs {
				if o.Module == "zz" {
					keys = append(keys, o.Key)
					byKey[o.Key] = o
				}
			}
			if !slices.Equal(keys, tc.keys) {
				t.Fatalf("outputs %v, want %v", keys, tc.keys)
			}
			choices := byKey["zz.count"].Fields[0].Choices
			got := make([]string, 0, len(choices))
			for _, c := range choices {
				got = append(got, c.Value)
			}
			if !slices.Equal(got, tc.choices) {
				t.Errorf("choices %v, want %v", got, tc.choices)
			}
			if w := byKey["zz.count"].Windows; !slices.Equal(w, home.OutputWindows) {
				t.Errorf("a total's windows %v", w)
			}
			if w := byKey["zz.level"].Windows; w == nil || len(w) != 0 {
				t.Errorf("a level's windows %v, want none", w)
			}
		})
	}
}

func TestListOutputsLeavesOutAnOffModule(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	// An output hung on a real module, so it can be switched off.
	movies := fakeOutput("count")
	movies.Key, movies.Module = "movies.count", "movies"
	ts.Server.home.Src.Outputs = append(ts.Server.home.Src.Outputs, movies)
	parent := ts.AsParent(t)
	listed := func() bool {
		list := apitest.Decode[wire.OutputList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/outputs", nil))
		return slices.ContainsFunc(list.Outputs, func(o wire.Output) bool { return o.Key == "movies.count" })
	}
	if !listed() {
		t.Fatal("the movies output is not listed while it is on")
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/movies", wire.ModuleInput{IsEnabled: false}), http.StatusOK)
	if listed() {
		t.Fatal("the movies output is listed while it is off")
	}
}
