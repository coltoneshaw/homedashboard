package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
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
		Number:  home.Number{Unit: home.GoalUnit{Kind: "count", Label: "times", LabelOne: "time", Step: quantity.Scale}, Shape: home.GoalShapeTotal},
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
	plain := home.GoalChoice{Value: "5", Label: "Plain", Tag: "pot"}
	level := fakeOutput("level", open)
	level.Shape, level.Counting = home.GoalShapeLevel, ""
	money := fakeOutput("money", open)
	money.ParentsOnly, money.Goal = true, home.OutputGoalLocked
	money.Unit = home.GoalUnit{Kind: "money", Label: "$", Decimals: 2, Step: quantity.Scale}
	fed := fakeOutput("fed", open)
	fed.Integrations = []string{"zz.system"}
	// For people only, and for nobody this reader may read it for: left out.
	solo := fakeOutput("solo", open)
	// The rest are for the household too, so they stay with no people.
	count := fakeOutput("count", open, closed, inside, unknown, plain)
	for _, o := range []*home.Output{&count, &level, &money, &fed} {
		o.For = []string{home.GoalForHousehold, home.GoalForPeople}
	}
	src.Outputs = append(src.Outputs, solo, count, level, money, fed)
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
				if c.Value == "5" && c.Tag != "pot" {
					t.Errorf("the choice's tag is %q, want pot", c.Tag)
				}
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
	movies.For = []string{home.GoalForHousehold, home.GoalForPeople}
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

// TestListOutputsSaysWhichAnswerByDay: only a total the platform adds up
// from its Read, with no Now of its own.
func TestListOutputsSaysWhichAnswerByDay(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	withReadOutputs(ts)
	list := apitest.Decode[wire.OutputList](t, apitest.Do(t, ts.AsParent(t), http.MethodGet, "/api/v1/outputs", nil))
	got := map[string]bool{}
	for _, o := range list.Outputs {
		got[o.Key] = o.IsByDay
	}
	for _, c := range []struct {
		key   string
		byDay bool
	}{
		{"movies.added", true},
		{"movies.now", false},
		{"movies.level", false},
		{"movies.bare", false},
	} {
		if v, ok := got[c.key]; !ok || v != c.byDay {
			t.Errorf("%s: listed %v, isByDay %v, want %v", c.key, ok, v, c.byDay)
		}
	}
}

// onModule is a test output moved onto a real module, whose switch reads.
// A module the registry does not know reads as off.
func onModule(o home.Output, module string) home.Output {
	o.Key, o.Module = module+"."+strings.TrimPrefix(o.Key, "zz."), module
	return o
}

// withReadOutputs adds outputs with Now to a server that has answered
// nothing yet, on movies with zz's things: movies.now answers by what was
// picked, movies.added has no Now, movies.money is for parents,
// chores.now is on a module a test switches off, and movies.bare is a total
// with neither Now nor Read.
func withReadOutputs(ts *testServer) {
	withFakeOutputs(ts)
	src := ts.Server.home.Src
	src.Visibles = append(src.Visibles, home.ModuleThings{Module: "movies", Source: fakeThings{
		{ID: "zz.open", Name: "Open", Open: true},
		{ID: "zz.closed", Name: "Closed", Open: false},
	}})
	now := fakeOutput("now")
	now.For = []string{home.GoalForPeople, home.GoalForHousehold}
	now.Reveals = func(_ context.Context, picked home.GoalPicked, _ int64) ([][]string, error) {
		if slices.Contains(picked["which"], "hidden") {
			return [][]string{{"zz.closed"}}, nil
		}
		return [][]string{{"zz.open"}}, nil
	}
	asOf := time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC)
	now.Now = func(ctx context.Context, ask home.NowAsk) (home.NowAnswer, error) {
		ok := home.NowAnswer{Value: quantity.Whole(4), Standing: home.NowOK, AsOf: asOf}
		switch ask.Picked["which"][0] {
		case "stale":
			ok.Standing, ok.Name = home.NowStale, "Last known"
		case "stale-no-time":
			ok.Standing, ok.AsOf = home.NowStale, time.Time{}
		case "no-standing":
			ok.Standing = ""
		case "slow":
			<-ctx.Done()
			return home.NowAnswer{}, ctx.Err()
		case "deaf":
			// It does not stop when asked to.
			time.Sleep(3 * outputReadLimit)
		case "boom":
			return home.NowAnswer{}, errors.New("the module broke")
		case "panic":
			panic("the module panicked")
		}
		return ok, nil
	}
	money := now
	money.Key, money.ParentsOnly, money.Goal = "zz.money", true, home.OutputGoalLocked
	level := fakeOutput("level")
	level.Shape = home.GoalShapeLevel
	// added is a total with no Now: the read adds up its Read over the
	// window, by what was picked.
	added := fakeOutput("added")
	added.Read = func(_ context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
		on := func(day dates.Date, whole int64) home.GoalReading {
			return home.GoalReading{Ref: "day:" + day.String(), On: day, Value: quantity.Whole(whole)}
		}
		switch ask.Picked["which"][0] {
		case "ok":
			return home.GoalAnswer{Readings: []home.GoalReading{on(ask.From, 2), on(ask.To, 3)}}, nil
		case "partial":
			return home.GoalAnswer{Readings: []home.GoalReading{on(ask.From, 1)}, State: home.GoalSourceState{State: home.GoalSourcePartial}}, nil
		case "empty":
			return home.GoalAnswer{}, nil
		}
		return home.GoalAnswer{}, errors.New("the module broke")
	}
	src.Outputs = append(src.Outputs, onModule(level, "movies"),
		onModule(now, "movies"), onModule(added, "movies"), onModule(money, "movies"), onModule(now, "chores"),
		onModule(fakeOutput("bare"), "movies"))
}

// readAsks is the path of GET /outputs/read for these asks.
func readAsks(t *testing.T, asks ...wire.OutputAsk) string {
	t.Helper()
	b, err := json.Marshal(asks)
	if err != nil {
		t.Fatal(err)
	}
	return readPath(string(b))
}

// readPath is the path of GET /outputs/read with ask as given.
func readPath(ask string) string {
	return "/api/v1/outputs/read?" + url.Values{"ask": {ask}}.Encode()
}

func TestReadOutputs(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	withReadOutputs(ts)
	kid := ts.Person(t, "Fi")
	parent := ts.AsParent(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/chores", wire.ModuleInput{IsEnabled: false}), http.StatusOK)
	// Wren has left the family: still a row, no longer active.
	wren := ts.Person(t, "Wren")
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/people/%d", wren.ID),
		wire.PersonInput{Name: wren.Name, Initial: wren.Initial, Color: wren.Color, Role: wren.Role, Active: false}),
		http.StatusOK)

	pick := func(key, which string) wire.OutputAsk {
		return wire.OutputAsk{Key: key, Picked: wire.GoalPicked{"which": {which}}, PersonID: kid.ID, Window: home.WindowWeek}
	}
	// The test clock's day is Monday 14 December: the month so far is 14 days.
	byDay := func(which string) wire.OutputAsk {
		return wire.OutputAsk{Key: "movies.added", Picked: wire.GoalPicked{"which": {which}}, PersonID: kid.ID, Window: home.WindowMonth, ByDay: true}
	}
	asks := []wire.OutputAsk{
		pick("movies.now", "ok"),
		pick("movies.now", "stale"),
		pick("movies.now", "hidden"),
		pick("zz.gone", "ok"),
		pick("chores.now", "ok"),
		{Key: "movies.now", Picked: wire.GoalPicked{"which": {"ok"}}, PersonID: 999999, Window: home.WindowWeek},
		pick("movies.money", "ok"),
		pick("movies.added", "ok"),
		pick("movies.now", "stale-no-time"),
		pick("movies.now", "no-standing"),
		pick("movies.now", "boom"),
		pick("movies.now", "panic"),
		pick("movies.added", "partial"),
		pick("movies.added", "empty"),
		pick("movies.added", "boom"),
		{Key: "movies.now", Picked: wire.GoalPicked{"which": {"ok"}}, PersonID: wren.ID, Window: home.WindowWeek},
		byDay("ok"),
		byDay("partial"),
		byDay("empty"),
	}
	type want struct{ standing, reason, detail string }
	ok := want{"ok", "", ""}
	stale := want{"stale", "", ""}
	failed := want{"failed", "", outputFailed}
	hidden := want{"unavailable", "", outputUnavailable}
	asParent := []want{
		ok, stale, ok,
		{"unavailable", "gone", outputGone},
		{"unavailable", "off", outputOff},
		{"unavailable", "gone", outputGone},
		ok, ok, failed, failed, failed, failed,
		{"partial", "", ""},
		{"empty", "", ""},
		failed,
		{"unavailable", "gone", outputGone},
		ok,
		{"partial", "", ""},
		{"empty", "", ""},
	}
	// Off, gone, no such person, one who has left and not theirs are one
	// answer to a kid.
	asOthers := []want{
		ok, stale, hidden,
		hidden, hidden, hidden,
		hidden, ok, failed, failed, failed, failed,
		{"partial", "", ""},
		{"empty", "", ""},
		failed,
		hidden,
		ok,
		{"partial", "", ""},
		{"empty", "", ""},
	}
	cases := []struct {
		name   string
		client func() *apitest.Client
		want   []want
	}{
		{"a parent", func() *apitest.Client { return parent }, asParent},
		{"a kid", func() *apitest.Client { return ts.AsPerson(t, kid.ID) }, asOthers},
		{"a wall", func() *apitest.Client { return ts.AsDevice(t) }, asOthers},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := apitest.Decode[wire.OutputReadList](t, apitest.Do(t, tc.client(), http.MethodGet, readAsks(t, asks...), nil))
			if len(got.Answers) != len(asks) {
				t.Fatalf("%d answers to %d asks", len(got.Answers), len(asks))
			}
			for i, a := range got.Answers {
				w := tc.want[i]
				if a.Key != asks[i].Key || a.Standing != w.standing || a.Reason != w.reason || a.Detail != w.detail {
					t.Errorf("ask %d (%s %v): %s %q %q, want %s %q %q",
						i, asks[i].Key, asks[i].Picked, a.Standing, a.Reason, a.Detail, w.standing, w.reason, w.detail)
				}
				if w.standing == "empty" && a.ValueMilli != nil {
					t.Errorf("ask %d is empty and has the value %d", i, *a.ValueMilli)
				}
				noNumber := w.standing == "failed" || w.standing == "unavailable"
				if noNumber && (a.ValueMilli != nil || a.Unit != nil || a.OfMilli != nil || a.AsOf != nil) {
					t.Errorf("ask %d is %s and has a number", i, a.Standing)
				}
				if noNumber && a.Name != "" {
					t.Errorf("ask %d is %s and has the name %q", i, a.Standing, a.Name)
				}
				if hasDays := asks[i].ByDay && (w.standing == "ok" || w.standing == "partial"); hasDays != (a.Days != nil) {
					t.Errorf("ask %d is %s and has the days %v", i, a.Standing, a.Days)
				}
				if a.Days == nil && a.Facts != nil {
					t.Errorf("ask %d has facts and no days: %v", i, a.Facts)
				}
			}
			first := got.Answers[0]
			if first.Name != "now" || first.ValueMilli == nil || *first.ValueMilli != 4000 || first.OfMilli != nil ||
				first.Unit == nil || first.Unit.Kind != "count" || first.Status != nil || first.AsOf == nil {
				t.Errorf("the first answer %+v", first)
			}
			if got.Answers[1].Name != "Last known" || got.Answers[1].AsOf == nil {
				t.Errorf("a stale answer %+v", got.Answers[1])
			}
			// Two readings in the week, 2 and 3, added up.
			if a := got.Answers[7]; a.Name != "added" || a.ValueMilli == nil || *a.ValueMilli != 5000 {
				t.Errorf("a total added over its window %+v", a)
			}
			// The same readings by day: 2 on the 1st and 3 today, the 14th.
			a := got.Answers[16]
			if a.ValueMilli == nil || *a.ValueMilli != 5000 || len(a.Days) != 14 {
				t.Fatalf("a total by day %+v", a)
			}
			var sum int64
			for i, d := range a.Days {
				if want := fmt.Sprintf("2026-12-%02d", i+1); d.On != want {
					t.Errorf("day %d is %s, want %s", i, d.On, want)
				}
				sum += d.ValueMilli
			}
			if a.Days[0].ValueMilli != 2000 || a.Days[13].ValueMilli != 3000 || sum != *a.ValueMilli {
				t.Errorf("the days %v add up to %d", a.Days, sum)
			}
			// The platform's words, as the output gives none.
			if want := []wire.OutputFact{
				{Label: "weekday", Words: "Most on Mondays"},
				{Label: "week", Words: "More than last week"},
				{Label: "biggest", Words: "Top day: Mon 14"},
			}; !slices.Equal(a.Facts, want) {
				t.Errorf("the facts %v, want %v", a.Facts, want)
			}
		})
	}
}

func TestReadOutputsDoesNotWaitOnASlowModule(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	withReadOutputs(ts)
	kid := ts.Person(t, "Fi")
	pick := func(which string) wire.OutputAsk {
		return wire.OutputAsk{Key: "movies.now", Picked: wire.GoalPicked{"which": {which}}, PersonID: kid.ID, Window: home.WindowToday}
	}
	got := apitest.Decode[wire.OutputReadList](t, apitest.Do(t, ts.AsDevice(t), http.MethodGet,
		readAsks(t, pick("slow"), pick("ok"), pick("deaf")), nil))
	standings := make([]string, 0, len(got.Answers))
	for _, a := range got.Answers {
		standings = append(standings, a.Standing)
	}
	if want := []string{"failed", "ok", "failed"}; !slices.Equal(standings, want) {
		t.Fatalf("standings %v, want %v", standings, want)
	}
}

func TestReadOutputsRefusesAMalformedAsk(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	withReadOutputs(ts)
	kid := ts.Person(t, "Fi")
	good := wire.OutputAsk{Key: "movies.now", Picked: wire.GoalPicked{"which": {"ok"}}, PersonID: kid.ID, Window: home.WindowWeek}
	cases := []struct {
		name string
		path string
	}{
		{"no ask", "/api/v1/outputs/read"},
		{"not JSON", readPath("[{not json")},
		{"one ask, not a list", readPath(`{"key":"movies.now","window":"week"}`)},
		{"an empty list", readPath("[]")},
		{"two lists", readPath(`[{"key":"movies.now","window":"week"}][]`)},
		{"a field it does not know", readPath(`[{"key":"movies.now","window":"week","who":"all"}]`)},
		{"33 asks", readAsks(t, slices.Repeat([]wire.OutputAsk{good}, 33)...)},
		{"too long", readPath(`[{"key":"movies.now","picked":{"which":["` + strings.Repeat("x", outputAsksMax) + `"]}}]`)},
		{"a total with no window", readAsks(t, good, wire.OutputAsk{Key: "movies.now", PersonID: kid.ID})},
		{"a level with a window", readAsks(t, wire.OutputAsk{Key: "movies.level", PersonID: kid.ID, Window: home.WindowWeek})},
		{"a window that is not one", readAsks(t, wire.OutputAsk{Key: "movies.now", PersonID: kid.ID, Window: "decade"})},
		{"nobody for a person's number", readAsks(t, wire.OutputAsk{Key: "movies.added", Window: home.WindowWeek})},
		{"by day of a level", readAsks(t, wire.OutputAsk{Key: "movies.level", PersonID: kid.ID, ByDay: true})},
		{"by day of a total with its own Now", readAsks(t, wire.OutputAsk{Key: "movies.now", PersonID: kid.ID, Window: home.WindowWeek, ByDay: true})},
		{"by day of a total with no Read", readAsks(t, wire.OutputAsk{Key: "movies.bare", PersonID: kid.ID, Window: home.WindowWeek, ByDay: true})},
		{"by day over today", readAsks(t, wire.OutputAsk{Key: "movies.added", PersonID: kid.ID, Window: home.WindowToday, ByDay: true})},
		{"by day over a year", readAsks(t, wire.OutputAsk{Key: "movies.added", PersonID: kid.ID, Window: home.WindowYear, ByDay: true})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, ts.AsParent(t), http.MethodGet, tc.path, nil), http.StatusUnprocessableEntity)
		})
	}
	// An output a kid may not read is not there for them, however it is asked.
	got := apitest.Decode[wire.OutputReadList](t, apitest.Do(t, ts.AsPerson(t, kid.ID), http.MethodGet,
		readAsks(t, wire.OutputAsk{Key: "movies.money", PersonID: kid.ID}), nil))
	if a := got.Answers[0]; a.Standing != "unavailable" || a.Detail != outputUnavailable {
		t.Errorf("a malformed ask of a hidden output: %+v", a)
	}
}

// TestReadOutputsLeavesOutWhatIsAbsent holds the JSON itself: a value that
// is not there has no key, not a null.
func TestReadOutputsLeavesOutWhatIsAbsent(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	withReadOutputs(ts)
	kid := ts.Person(t, "Fi")
	parent := ts.AsParent(t)
	asks := []wire.OutputAsk{
		{Key: "movies.now", Picked: wire.GoalPicked{"which": {"ok"}}, PersonID: kid.ID, Window: home.WindowWeek},
		{Key: "movies.added", Picked: wire.GoalPicked{"which": {"empty"}}, PersonID: kid.ID, Window: home.WindowWeek},
		{Key: "movies.now", Picked: wire.GoalPicked{"which": {"boom"}}, PersonID: kid.ID, Window: home.WindowWeek},
	}
	resp := apitest.Do(t, parent, http.MethodGet, readAsks(t, asks...), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	defer resp.Body.Close()
	var raw struct {
		Answers []map[string]json.RawMessage `json:"answers"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		t.Fatal(err)
	}
	if len(raw.Answers) != len(asks) {
		t.Fatalf("%d answers to %d asks", len(raw.Answers), len(asks))
	}
	cases := []struct {
		name    string
		answer  int
		absent  []string
		present []string
	}{
		{"an answer with no of", 0, []string{"ofMilli", "status", "days"}, []string{"valueMilli", "unit", "asOf"}},
		{"an empty answer", 1, []string{"valueMilli", "ofMilli", "status", "days"}, nil},
		{"a failed answer", 2, []string{"valueMilli", "ofMilli", "unit", "status", "asOf", "days"}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := raw.Answers[tc.answer]
			for _, k := range tc.absent {
				if v, has := a[k]; has {
					t.Errorf("has %s: %s", k, v)
				}
			}
			for _, k := range tc.present {
				if _, has := a[k]; !has {
					t.Errorf("has no %s", k)
				}
			}
		})
	}
}
