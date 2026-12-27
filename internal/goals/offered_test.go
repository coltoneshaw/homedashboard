package goals_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Days of the seam's tests: the goals start on a Monday and today is the
// Wednesday after next.
var (
	march1 = dates.New(2027, 3, 1)
	march2 = dates.New(2027, 3, 2)
	march3 = dates.New(2027, 3, 3)
)

// aFedGoal is a body that makes a household goal from an offer, watching
// the fern.
func aFedGoal(containerID int64, key string) wire.GoalNew {
	target := int64(20000)
	return wire.GoalNew{
		ContainerID: containerID, Title: "Water the fern", TypeKey: key, Frame: "by_date", DueOn: "2027-12-31", Rhythm: "month",
		TargetMilli: &target, StartOn: march1.String(), Audience: "household", Tracking: "shared",
		OwnerIDs: []int64{}, Picked: wire.GoalPicked{"plant": {"fern"}},
	}
}

// makeFed makes a goal from an offer as a parent and answers it.
func (g *garden) makeFed(t *testing.T, body wire.GoalNew) wire.GoalDetail {
	t.Helper()
	resp := send(t, g.parent(t), http.MethodPost, "/api/v1/goals", body)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.GoalDetail](t, resp)
}

// entriesOf is a goal's entries as a reader is sent them, newest first.
func entriesOf(t *testing.T, c *apitest.Client, goalID int64) []wire.GoalEntry {
	t.Helper()
	return read[wire.GoalEntryList](t, c, fmt.Sprintf("/api/v1/goals/%d/entries?from=2027-03-01&to=2027-03-10", goalID)).Entries
}

func TestOfferedTypesAreListedWhileTheirModuleIsOn(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	keys := func() []string {
		list := read[wire.GoalTypeList](t, g.wall(t), "/api/v1/goal-types").Types
		out := make([]string, 0, len(list))
		for _, typ := range list {
			out = append(out, typ.Key)
		}
		return out
	}
	builtIn := []string{"count", "habit", "measure", "checklist", "countdown"}
	if got, want := keys(), append(slices.Clone(builtIn), waterings, liters, rain); !slices.Equal(got, want) {
		t.Fatalf("types = %v, want %v", got, want)
	}
	list := read[wire.GoalTypeList](t, g.wall(t), "/api/v1/goal-types").Types
	water := list[slices.IndexFunc(list, func(t wire.GoalType) bool { return t.Key == waterings })]
	if water.Module != plantsID || water.Hand != "beside" || len(water.Fields) != 1 || water.Fields[0] != (wire.GoalTypeField{
		Key: "plant", Label: "Plant", Help: "Which plant.", Kind: "one", IsRequired: true,
	}) || water.Unit.Label != "times" || !slices.Equal(water.Drawings, []string{"days", "periods", "number"}) {
		t.Errorf("the waterings type = %+v", water)
	}
	poured := list[slices.IndexFunc(list, func(t wire.GoalType) bool { return t.Key == liters })]
	// Only an offer whose goals are locked to parents says "parents", and
	// the wall is not offered one.
	if poured.Audience != "" || water.Audience != "" {
		t.Errorf("audiences = %q and %q, want none", poured.Audience, water.Audience)
	}

	if err := g.db.ModuleSwitch(t.Context(), plantsID, false); err != nil {
		t.Fatal(err)
	}
	if got := keys(); !slices.Equal(got, builtIn) {
		t.Fatalf("types with the module off = %v, want the built-ins alone", got)
	}
}

func TestMakeAGoalFromAnOffer(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	g.plants.set(waterings, reading("fern:1", march1, 1), reading("fern:2", march2, 3), reading("cactus:3", march3, 1))
	published := g.env.Published(t)

	made := g.makeFed(t, aFedGoal(box.ID, waterings))
	if made.TypeKey != waterings || made.Source == nil || made.Source.OfferKey != waterings || made.Source.Module != plantsID ||
		made.Source.State != "ok" || made.Source.LastReadAt == nil || made.Source.OpenURL != "https://garden.test/fern" ||
		!slices.Equal(made.Source.Picked["plant"], []string{"fern"}) {
		t.Fatalf("the made goal's source = %+v", made.Source)
	}
	if got := made.Tracks[0].Standing; got != "3 of 20 times" {
		t.Errorf("the made goal stands at %q, want the three days read at once", got)
	}
	entries := entriesOf(t, g.parent(t), made.ID)
	if len(entries) != 3 || entries[0].Origin != "source" || entries[1].ValueMilli != 1000 {
		t.Fatalf("entries = %+v, want three ticks from the module, each 1000", entries)
	}
	if got := published(); !slices.Equal(got, []string{"goals.goal.created: goals,todos,people"}) {
		t.Errorf("events = %v", got)
	}
	if got := read[wire.GoalList](t, g.parent(t), "/api/v1/goals?module="+plantsID).Goals; len(got) != 1 || got[0].ID != made.ID {
		t.Errorf("goals of the module = %v", titles(got))
	}
	if got := read[wire.GoalList](t, g.parent(t), "/api/v1/goals?module=other").Goals; len(got) != 0 {
		t.Errorf("goals of another module = %v", titles(got))
	}
}

func TestMakeAGoalFromAnOfferRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		client   func(g *garden) *apitest.Client
		change   func(*wire.GoalNew)
		off      bool
		status   int
		sentence string
	}{
		{"its module is off", (*garden).asParent, nil, true, http.StatusConflict, "Switch that module on to make this goal."},
		{
			"a required field left out", (*garden).asParent, func(b *wire.GoalNew) { b.Picked = nil }, false,
			http.StatusUnprocessableEntity, "Pick Plant.",
		},
		{
			"a field it does not have", (*garden).asParent, func(b *wire.GoalNew) { b.Picked["pot"] = []string{"big"} }, false,
			http.StatusUnprocessableEntity, "That goal type has no such field.",
		},
		{
			"two of a field of one", (*garden).asParent, func(b *wire.GoalNew) { b.Picked["plant"] = []string{"fern", "gone"} }, false,
			http.StatusUnprocessableEntity, "Pick one Plant.",
		},
		{
			"a value that is not a choice", (*garden).asParent, func(b *wire.GoalNew) { b.Picked["plant"] = []string{"rose"} }, false,
			http.StatusUnprocessableEntity, "That is not one of the choices for Plant.",
		},
		{
			"a value of control marks only", (*garden).asParent, func(b *wire.GoalNew) { b.Picked["plant"] = []string{"\u202e\x00"} }, false,
			http.StatusUnprocessableEntity, "A picked value is empty or too long.",
		},
		{
			"too much picked", (*garden).asParent, func(b *wire.GoalNew) { b.Picked["plant"] = slices.Repeat([]string{"fern"}, 700) }, false,
			http.StatusUnprocessableEntity, "That is too much to pick.",
		},
		{
			"a pick the module cannot read", (*garden).asParent, func(b *wire.GoalNew) { b.Picked["plant"] = []string{"gone"} }, false,
			http.StatusUnprocessableEntity, "That plant is no longer here.",
		},
		{"a number for people the offer does not keep", (*garden).asParent, func(b *wire.GoalNew) {
			b.TypeKey, b.Picked = rain, wire.GoalPicked{}
			b.Audience, b.Tracking = "people", "each"
		}, false, http.StatusUnprocessableEntity, "That goal type does not keep a number for that."},
		{
			"a pick on a built-in type", (*garden).asParent, func(b *wire.GoalNew) { b.TypeKey = "count" }, false,
			http.StatusUnprocessableEntity, "Only a goal that follows another screen takes a pick.",
		},
		{"a kid", func(g *garden) *apitest.Client { return g.env.AsPerson(g.t, g.fi.ID) }, nil, false, http.StatusForbidden, ""},
		{"the wall with nobody on it", func(g *garden) *apitest.Client { return g.wall(g.t) }, nil, false, http.StatusForbidden, ""},
		{"a write token", func(g *garden) *apitest.Client { return g.env.AsService(g.t, "write") }, nil, false, http.StatusForbidden, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			if tc.off {
				if err := g.db.ModuleSwitch(t.Context(), plantsID, false); err != nil {
					t.Fatal(err)
				}
			}
			body := aFedGoal(box.ID, waterings)
			if tc.change != nil {
				tc.change(&body)
			}
			got := apitest.WantProblem(t, send(t, tc.client(g), http.MethodPost, "/api/v1/goals", body), tc.status)
			if tc.sentence != "" && got != tc.sentence {
				t.Errorf("refused with %q, want %q", got, tc.sentence)
			}
			if n := len(read[wire.GoalList](t, g.parent(t), "/api/v1/goals").Goals); n != 0 {
				t.Errorf("%d goals made, want none", n)
			}
		})
	}
}

// asParent is Alex, signed in.
func (g *garden) asParent() *apitest.Client { return g.env.AsPerson(g.t, g.alex.ID) }

func TestChoicesAndCheckReaders(t *testing.T) {
	t.Parallel()
	choices := "/api/v1/goal-types/" + waterings + "/fields/plant/choices"
	for _, tc := range []struct {
		name   string
		client func(g *garden) *apitest.Client
		status int
	}{
		{"a parent", (*garden).asParent, http.StatusOK},
		{"Fi, a kid", func(g *garden) *apitest.Client { return g.env.AsPerson(g.t, g.fi.ID) }, http.StatusForbidden},
		{"Wren, a kid", func(g *garden) *apitest.Client { return g.env.AsPerson(g.t, g.wren.ID) }, http.StatusForbidden},
		{"the bare wall", func(g *garden) *apitest.Client { return g.wall(g.t) }, http.StatusForbidden},
		{"a kid-locked wall", (*garden).lockedWall, http.StatusForbidden},
		{"a read token", func(g *garden) *apitest.Client { return g.env.AsService(g.t, "read") }, http.StatusForbidden},
		{"a write token", func(g *garden) *apitest.Client { return g.env.AsService(g.t, "write") }, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			c := tc.client(g)
			resp := apitest.Do(t, c, http.MethodGet, choices, nil)
			apitest.WantStatus(t, resp, tc.status)
			checked := send(t, c, http.MethodPost, "/api/v1/goal-types/"+waterings+"/check", wire.GoalSourcePick{Picked: wire.GoalPicked{"plant": {"fern"}}})
			apitest.WantStatus(t, checked, tc.status)
			if tc.status != http.StatusOK {
				return
			}
			got := apitest.Decode[wire.GoalChoiceList](t, resp).Choices
			want := []wire.GoalChoice{
				{Value: "fern", Label: "Fern", Thing: "plants.plant.fern"},
				{Value: "gone", Label: "Gone"},
				{Value: "cactus", Label: "Secret cactus", Group: "Indoors", Thing: "plants.plant.cactus"},
			}
			if !slices.Equal(got, want) {
				t.Errorf("choices = %+v, want %+v", got, want)
			}
			if !slices.Equal(g.plants.choicesBy, []bool{true, true}) {
				t.Errorf("the module was asked for choices as a parent %v, want both times", g.plants.choicesBy)
			}
			said := apitest.Decode[wire.GoalSourceCheck](t, checked)
			if said.State != "ok" || said.SuggestedTargetMilli == nil || *said.SuggestedTargetMilli != 3000 ||
				said.OpenLabel != "Open the garden" || said.OpenURL != "https://garden.test/fern" || said.Since != nil {
				t.Errorf("check = %+v", said)
			}
		})
	}
}

func TestChoicesAndCheckNotFound(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, path string
		off        bool
		sentence   string
	}{
		{"a built-in type's choices", "/api/v1/goal-types/count/fields/plant/choices", false, "That choice list is not there."},
		{"a field it does not have", "/api/v1/goal-types/" + waterings + "/fields/pot/choices", false, "That choice list is not there."},
		{"a module that is off", "/api/v1/goal-types/" + waterings + "/fields/plant/choices", true, "That choice list is not there."},
		{"checking a built-in type", "/api/v1/goal-types/count/check", false, "There is no goal of that type."},
		{"checking with the module off", "/api/v1/goal-types/" + waterings + "/check", true, "There is no goal of that type."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			if tc.off {
				if err := g.db.ModuleSwitch(t.Context(), plantsID, false); err != nil {
					t.Fatal(err)
				}
			}
			method, body := http.MethodGet, any(nil)
			if strings.HasSuffix(tc.path, "/check") {
				method, body = http.MethodPost, wire.GoalSourcePick{Picked: wire.GoalPicked{}}
			}
			if got := apitest.WantProblem(t, send(t, g.parent(t), method, tc.path, body), http.StatusNotFound); got != tc.sentence {
				t.Errorf("refused with %q, want %q", got, tc.sentence)
			}
		})
	}
}

func TestWhatEachReaderIsSentOfAFedGoal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		client func(g *garden) *apitest.Client
		parent bool
	}{
		{"a parent", (*garden).asParent, true},
		{"Fi, a kid", func(g *garden) *apitest.Client { return g.env.AsPerson(g.t, g.fi.ID) }, false},
		{"Wren, a kid", func(g *garden) *apitest.Client { return g.env.AsPerson(g.t, g.wren.ID) }, false},
		{"the bare wall", func(g *garden) *apitest.Client { return g.wall(g.t) }, false},
		{"a kid-locked wall", (*garden).lockedWall, false},
		{"a read token", func(g *garden) *apitest.Client { return g.env.AsService(g.t, "read") }, false},
		{"a write token", func(g *garden) *apitest.Client { return g.env.AsService(g.t, "write") }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			r := reading("fern:1", march2, 4)
			r.Detail = map[string]string{"pot": "the hidden cactus pot"}
			g.plants.set(liters, r)
			g.plants.state = home.GoalSourceState{State: home.GoalSourcePartial, Detail: "The cactus is no longer here."}
			made := g.makeFed(t, aFedGoal(box.ID, liters))
			c := tc.client(g)

			got := read[wire.GoalDetail](t, c, fmt.Sprintf("/api/v1/goals/%d", made.ID))
			src := got.Source
			if src == nil || src.OfferKey != liters || src.Module != plantsID || src.State != "partial" || src.Hand != "beside" || src.LastReadAt == nil {
				t.Fatalf("source = %+v", src)
			}
			shown := src.Detail != "" || src.Picked != nil
			if shown != tc.parent {
				t.Errorf("sent the module's sentence or the pick: %v, want %v (%+v)", shown, tc.parent, src)
			}
			if tc.parent && (src.Detail != "The cactus is no longer here." || src.Picked["plant"][0] != "fern") {
				t.Errorf("a parent's source = %+v", src)
			}
			entries := entriesOf(t, c, made.ID)
			if len(entries) != 1 || entries[0].ValueMilli != 4000 {
				t.Fatalf("entries = %+v, want the one reading, its number shown", entries)
			}
			if hasDetail := string(entries[0].Detail) != "{}"; hasDetail != tc.parent {
				t.Errorf("entry detail %s, sent to this reader: %v, want %v", entries[0].Detail, hasDetail, tc.parent)
			}
		})
	}
}

// lockedWall is a wall a parent has locked, with nobody signed in.
func (g *garden) lockedWall() *apitest.Client { return lockedWall(g.t, g.world) }

func TestTheJobCopiesWhatTheModuleAnswers(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	made := g.makeFed(t, aFedGoal(box.ID, liters))
	all := g.env.Published(t)
	published := func() []string {
		return slices.DeleteFunc(all(), func(e string) bool { return !strings.HasPrefix(e, "goals.") })
	}
	g.run(t) // the first run reads everything: there is nothing yet
	if got := published(); len(got) != 0 {
		t.Fatalf("events of a run that changed nothing = %v", got)
	}
	live := func() map[string]int64 {
		out := map[string]int64{}
		for _, e := range goals.AllEntries(t, g.db, made.ID) {
			if e.VoidedAt == nil {
				out[e.SourceRef+" "+e.OnDate.String()] = e.ValueMilli.Reveal()
			}
		}
		return out
	}
	poke := func() {
		g.env.Bus.Publish(t.Context(), events.Event{Type: "plants.poured", Topics: []string{plantsID}})
	}

	for _, step := range []struct {
		name     string
		readings []home.GoalReading
		want     map[string]int64
		events   int
	}{
		{
			"two readings are written",
			[]home.GoalReading{reading("a", march1, 2), reading("b", march2, 3)},
			map[string]int64{"a 2027-03-01": 2000, "b 2027-03-02": 3000},
			1,
		},
		{
			"read again, nothing changes",
			[]home.GoalReading{reading("a", march1, 2), reading("b", march2, 3)},
			map[string]int64{"a 2027-03-01": 2000, "b 2027-03-02": 3000},
			0,
		},
		{
			"a changed reading is changed in place",
			[]home.GoalReading{reading("a", march3, 5), reading("b", march2, 3)},
			map[string]int64{"a 2027-03-03": 5000, "b 2027-03-02": 3000},
			1,
		},
		{
			"a vanished reading is voided",
			[]home.GoalReading{reading("a", march3, 5)},
			map[string]int64{"a 2027-03-03": 5000},
			1,
		},
	} {
		g.plants.set(liters, step.readings...)
		poke()
		g.run(t)
		if got := live(); fmt.Sprint(got) != fmt.Sprint(step.want) {
			t.Fatalf("%s: live entries %v, want %v", step.name, got, step.want)
		}
		if got := published(); len(got) != step.events || (step.events == 1 && got[0] != "goals.sources.read: goals,todos,people") {
			t.Fatalf("%s: events %v", step.name, got)
		}
	}

	// With nothing marked a run reads nothing, until an hour has passed.
	before := g.plants.readCount()
	g.run(t)
	if g.plants.readCount() != before {
		t.Fatal("a run with nothing marked read the module")
	}
	g.env.Clock.Advance(61 * time.Minute)
	g.run(t)
	if g.plants.readCount() == before {
		t.Fatal("the hourly run did not read the module")
	}

	// Each run that did something is logged, with counts only.
	logged := read[wire.LogList](t, g.parent(t), "/api/v1/logs?source=service&module=goals").Entries
	if len(logged) != 3 || logged[0].Kind != "sources" || logged[0].Fields[liters+" voided"] != "1" ||
		logged[2].Fields[liters+" written"] != "2" {
		t.Fatalf("the log = %+v", logged)
	}
	for _, e := range logged {
		for label, value := range e.Fields {
			if strings.Contains(label+value, "5000") || strings.Contains(label+value, "fern") {
				t.Errorf("the log holds a value or a pick: %s = %s", label, value)
			}
		}
	}
}

func TestAFailedReadWritesNothingAndIsTriedAgain(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	made := g.makeFed(t, aFedGoal(box.ID, liters))
	g.run(t)
	g.plants.set(liters, reading("a", march1, 2))
	g.plants.fail(errDown)
	g.env.Bus.Publish(t.Context(), events.Event{Type: "plants.poured", Topics: []string{plantsID}})
	g.run(t)
	if n := len(goals.AllEntries(t, g.db, made.ID)); n != 0 {
		t.Fatalf("%d entries after a failed read, want none", n)
	}
	logged := read[wire.LogList](t, g.parent(t), "/api/v1/logs?source=service&module=goals").Entries
	if len(logged) != 1 || logged[0].Level != "error" || logged[0].Fields[liters+" failed"] != "1" {
		t.Fatalf("the log after a failed read = %+v", logged)
	}
	g.run(t) // the failed module was marked again
	if n := len(goals.AllEntries(t, g.db, made.ID)); n != 1 {
		t.Fatalf("%d entries after the next run, want 1", n)
	}
}

func TestABadAnswerWritesNothing(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("r", 121)
	for _, tc := range []struct {
		name     string
		readings []home.GoalReading
		state    string
	}{
		{"too many readings", slices.Repeat([]home.GoalReading{reading("a", march1, 1)}, home.GoalAnswerMax+1), home.GoalSourceOK},
		{"a day outside the range", []home.GoalReading{reading("a", march10.AddDays(1), 1)}, home.GoalSourceOK},
		{"a day before the goal", []home.GoalReading{reading("a", march1.AddDays(-1), 1)}, home.GoalSourceOK},
		{"someone not asked for", []home.GoalReading{{Ref: "a", On: march1, Value: 1000, PersonID: 99}}, home.GoalSourceOK},
		{"a ref given twice", []home.GoalReading{reading("a", march1, 1), reading("a", march2, 1)}, home.GoalSourceOK},
		{"a ref that is too long", []home.GoalReading{reading(long, march1, 1)}, home.GoalSourceOK},
		{"an empty ref", []home.GoalReading{reading("", march1, 1)}, home.GoalSourceOK},
		{"a state it does not know", []home.GoalReading{reading("a", march1, 1)}, "fine"},
		{"a detail that is too long", []home.GoalReading{{Ref: "a", On: march1, Value: 1000, Detail: map[string]string{"x": strings.Repeat("y", 600)}}}, home.GoalSourceOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			made := g.makeFed(t, aFedGoal(box.ID, liters))
			source := goals.LiveSourceOf(t, g.db, made.ID)
			g.plants.set(liters, tc.readings...)
			g.plants.state = home.GoalSourceState{State: tc.state}
			g.plants.raw = true
			if _, err := goals.ReadSource(t.Context(), g.goals, source, g.offer(t, liters)); err == nil {
				t.Fatal("the read did not fail")
			}
			if n := len(goals.AllEntries(t, g.db, made.ID)); n != 0 {
				t.Errorf("%d entries written, want none", n)
			}
			if got := read[wire.GoalDetail](t, g.parent(t), fmt.Sprintf("/api/v1/goals/%d", made.ID)).Source.State; got != "ok" {
				t.Errorf("state = %q, want it left as it was", got)
			}
		})
	}
}

func TestAFedEntrySupersedesTheClosestHandEntry(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		key  string
		hand []int64 // hand entries on March 2, in thousandths, oldest first
		fed  int64   // the reading on March 2, whole
		want int     // which hand entry is voided, -1 for none
	}{
		{"within one step", liters, []int64{9000}, 10, 0},
		{"within ten percent", liters, []int64{46000}, 50, 0},
		{"outside both", liters, []int64{7000}, 10, -1},
		{"the closer of two", liters, []int64{8000, 9500}, 10, 1},
		{"a tie goes to the earlier", liters, []int64{9000, 11000}, 10, 0},
		{"a tick on a goal of days", waterings, []int64{1000}, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			made := g.makeFed(t, aFedGoal(box.ID, tc.key))
			hand := make([]int64, 0, len(tc.hand))
			for _, v := range tc.hand {
				body := wire.GoalEntryLog{TrackID: made.Tracks[0].TrackID, On: march2.String(), ValueMilli: v}
				resp := send(t, g.parent(t), http.MethodPost, fmt.Sprintf("/api/v1/goals/%d/entries", made.ID), body)
				apitest.WantStatus(t, resp, http.StatusOK)
				hand = append(hand, apitest.Decode[wire.GoalEntry](t, resp).ID)
			}
			total := func() int64 {
				return read[wire.GoalDetail](t, g.parent(t), fmt.Sprintf("/api/v1/goals/%d", made.ID)).Tracks[0].Amounts.CurrentMilli
			}
			before := total()
			// What the goal holds once the reading lands: the reading in place
			// of the hand entry it supersedes. A goal of days counts the day once.
			want := before + tc.fed*1000
			if tc.want >= 0 {
				want -= tc.hand[tc.want]
			}
			if tc.key == waterings {
				want = before
			}
			g.plants.set(tc.key, reading("fed", march2, tc.fed))
			counts, err := goals.ReadSource(t.Context(), g.goals, goals.LiveSourceOf(t, g.db, made.ID), g.offer(t, tc.key))
			if err != nil {
				t.Fatal(err)
			}
			listed := entriesOf(t, g.parent(t), made.ID)
			for i, id := range hand {
				e := listed[slices.IndexFunc(listed, func(e wire.GoalEntry) bool { return e.ID == id })]
				if voided := i == tc.want; e.IsSuperseded != voided || e.IsVoided != voided || e.IsPossibleDuplicate == voided {
					t.Errorf("hand entry %d: %+v, want superseded %v and otherwise a possible duplicate", i, e, voided)
				}
			}
			if want := min(tc.want+1, 1); counts.Superseded != want {
				t.Errorf("superseded %d, want %d", counts.Superseded, want)
			}
			if got := total(); got != want {
				t.Errorf("the goal holds %d once the reading landed, want %d (it held %d)", got, want, before)
			}

			// The reading vanishes: its entry is voided and the hand entry comes back.
			g.plants.set(tc.key)
			counts, err = goals.ReadSource(t.Context(), g.goals, goals.LiveSourceOf(t, g.db, made.ID), g.offer(t, tc.key))
			if err != nil {
				t.Fatal(err)
			}
			if counts.Voided != 1 || counts.Restored != min(tc.want+1, 1) {
				t.Errorf("after the reading went: %+v", counts)
			}
			if got := total(); got != before {
				t.Errorf("the goal holds %d after the reading went, want %d as before it", got, before)
			}
			for _, e := range entriesOf(t, g.parent(t), made.ID) {
				if e.Origin != "source" && (e.IsVoided || e.IsSuperseded) {
					t.Errorf("hand entry %d is still voided: %+v", e.ID, e)
				}
			}
		})
	}
}

func TestAGoalTheModuleAloneKeepsTakesNoHandEntry(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	body := aFedGoal(box.ID, rain)
	body.Picked = nil
	made := g.makeFed(t, body)
	if made.Can.CanLogByHand {
		t.Error("canLogByHand is true for a goal the module alone keeps")
	}
	entry := wire.GoalEntryLog{TrackID: made.Tracks[0].TrackID, ValueMilli: 1000}
	got := apitest.WantProblem(t, send(t, g.parent(t), http.MethodPost, fmt.Sprintf("/api/v1/goals/%d/entries", made.ID), entry), http.StatusConflict)
	if got != "This goal counts what another screen keeps." {
		t.Errorf("refused with %q", got)
	}
}

func TestTwoReadsOfOneSourceAtOnce(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	made := g.makeFed(t, aFedGoal(box.ID, liters))
	source, offer := goals.LiveSourceOf(t, g.db, made.ID), g.offer(t, liters)
	g.plants.set(liters, reading("a", march1, 2), reading("b", march2, 3))
	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Go(func() { _, errs[i] = goals.ReadSource(t.Context(), g.goals, source, offer) })
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("a read failed: %v", err)
		}
	}
	if n := len(goals.AllEntries(t, g.db, made.ID)); n != 2 {
		t.Fatalf("%d entries after eight reads at once, want 2", n)
	}
}

// spendBody is a goal made from the offer only parents may see.
func spendBody(containerID int64) wire.GoalNew {
	body := aFedGoal(containerID, spend)
	body.Title, body.Picked, body.Frame, body.Period, body.DueOn = "Plant spending", nil, "repeating", "month", ""
	return body
}

func TestAnOfferOnlyParentsMaySeeIsListedForAParentAlone(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		listed bool
	}{
		{"a parent", func() *apitest.Client { return g.asParent() }, true},
		{"the other parent", func() *apitest.Client { return g.env.AsPerson(t, g.jo.ID) }, true},
		{"a child", func() *apitest.Client { return g.env.AsPerson(t, g.fi.ID) }, false},
		{"the wall with nobody on it", func() *apitest.Client { return g.wall(t) }, false},
		// A parent who has not signed in on a screen the kid lock holds is the wall.
		{"a parent on a locked wall", func() *apitest.Client { return g.lockedWall() }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			list := read[wire.GoalTypeList](t, tc.client(), "/api/v1/goal-types").Types
			listed := slices.ContainsFunc(list, func(typ wire.GoalType) bool { return typ.Key == spend })
			if listed != tc.listed {
				t.Errorf("spend listed = %v, want %v", listed, tc.listed)
			}
		})
	}
}

func TestAGoalFromAnOfferOnlyParentsMaySeeIsOnlyTheirs(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	made := g.makeFed(t, spendBody(box.ID))
	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		sees   bool
	}{
		{"a parent", func() *apitest.Client { return g.asParent() }, true},
		{"the other parent", func() *apitest.Client { return g.env.AsPerson(t, g.jo.ID) }, true},
		{"a child", func() *apitest.Client { return g.env.AsPerson(t, g.fi.ID) }, false},
		{"the wall with nobody on it", func() *apitest.Client { return g.wall(t) }, false},
		{"a parent on a locked wall", func() *apitest.Client { return g.lockedWall() }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.client()
			inList := slices.ContainsFunc(read[wire.GoalList](t, c, "/api/v1/goals").Goals, func(goal wire.Goal) bool { return goal.ID == made.ID })
			if inList != tc.sees {
				t.Errorf("in the list = %v, want %v", inList, tc.sees)
			}
			resp := send(t, c, http.MethodGet, fmt.Sprintf("/api/v1/goals/%d", made.ID), nil)
			if tc.sees {
				apitest.WantStatus(t, resp, http.StatusOK)
			} else {
				apitest.WantStatus(t, resp, http.StatusNotFound)
			}
		})
	}
}

func TestAGoalFromAnOfferOnlyParentsMaySeeCannotBeOpenedToOthers(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	made := g.makeFed(t, spendBody(box.ID))
	// Moving it keeps its rule: the goal is locked to parents for good.
	other := goals.AContainer(t, g.db)
	resp := send(t, g.asParent(), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", made.ID), wire.GoalChange{ContainerID: &other.ID})
	apitest.WantStatus(t, resp, http.StatusOK)
	if inList := slices.ContainsFunc(read[wire.GoalList](t, g.env.AsPerson(t, g.fi.ID), "/api/v1/goals").Goals, func(goal wire.Goal) bool { return goal.ID == made.ID }); inList {
		t.Error("a child sees the goal after it moved")
	}
}

func TestAFailedMakeOfAnOfferOnlyParentsMaySeeLeavesNoGoal(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	body := spendBody(box.ID)
	body.TargetMilli = nil
	apitest.WantStatus(t, send(t, g.asParent(), http.MethodPost, "/api/v1/goals", body), http.StatusUnprocessableEntity)
	if n := len(read[wire.GoalList](t, g.asParent(), "/api/v1/goals").Goals); n != 0 {
		t.Errorf("%d goals after a refused make, want none", n)
	}
}

// A reading's detail is measured as JSON (512 bytes), and the column holds
// twice that as the database measures it. The rows at the edge: the largest
// detail is kept whole, one byte more is refused, and none of the shapes that
// make the stored form biggest (many tiny pairs, multi-byte text, escapes)
// reaches the column's limit.
func TestADetailAtTheEdgeIsKeptAndOneMoreByteIsRefused(t *testing.T) {
	t.Parallel()
	// pairs builds a detail whose JSON is exactly size bytes: n pairs of
	// {"kNN":"v"} then the last value padded.
	pairs := func(n int, value string, size int) map[string]string {
		d := map[string]string{}
		for i := range n {
			d[fmt.Sprintf("k%03d", i)] = value
		}
		raw, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		d["k000"] += strings.Repeat("v", size-len(raw))
		return d
	}
	for _, tc := range []struct {
		name   string
		detail map[string]string
		kept   bool
	}{
		{"one long value, 512 bytes", map[string]string{"x": strings.Repeat("y", 512-len(`{"x":""}`))}, true},
		{"one long value, 513 bytes", map[string]string{"x": strings.Repeat("y", 513-len(`{"x":""}`))}, false},
		{"many tiny pairs, 512 bytes", pairs(40, "", 512), true},
		{"multi-byte text, 512 bytes", map[string]string{"x": strings.Repeat("é", (512-len(`{"x":""}`))/2)}, true},
		{"escapes, 512 bytes", map[string]string{"x": strings.Repeat("\n", (512-len(`{"x":""}`))/2)}, true},
		{"many tiny pairs, 513 bytes", pairs(40, "", 513), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			made := g.makeFed(t, aFedGoal(box.ID, liters))
			source := goals.LiveSourceOf(t, g.db, made.ID)
			g.plants.set(liters, home.GoalReading{Ref: "a", On: march1, Value: 1000, Detail: tc.detail})
			g.plants.raw = true
			_, err := goals.ReadSource(t.Context(), g.goals, source, g.offer(t, liters))
			got := len(goals.AllEntries(t, g.db, made.ID))
			switch {
			case tc.kept && (err != nil || got != 1):
				t.Fatalf("a detail of %d bytes was not kept: %d entries, error %v", len(mustJSON(t, tc.detail)), got, err)
			case !tc.kept && (err == nil || got != 0):
				t.Fatalf("a detail of %d bytes was kept: %d entries, error %v", len(mustJSON(t, tc.detail)), got, err)
			}
		})
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
