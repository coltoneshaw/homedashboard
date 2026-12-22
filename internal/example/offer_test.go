package example_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/home/offertest"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// garden is one test's world with the example switched on: the server, the
// service behind it and the one thing it offers as a goal.
type garden struct {
	env   *apitest.Env
	svc   *example.Service
	offer home.GoalOffer
}

func newGarden(t *testing.T) garden {
	t.Helper()
	var svc *example.Service
	env := moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		svc = example.New(deps)
		return []modules.Module{
			{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{svc}},
		}
	}))
	if err := env.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	offers := svc.GoalOffers()
	if len(offers) != 1 || offers[0].Key != "example.waterings" {
		t.Fatalf("the example offers %+v, want example.waterings alone", offers)
	}
	return garden{env: env, svc: svc, offer: offers[0]}
}

// water says a plant was watered, as a screen would.
func (g garden) water(t *testing.T, plant string) {
	t.Helper()
	resp := apitest.Do(t, g.env.AsDevice(t), http.MethodPut, "/api/v1/plants/"+plant+"/watered", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
}

// today is the household's day by the test's stopped clock.
func (g garden) today(t *testing.T) dates.Date {
	t.Helper()
	local, err := home.LocalNow(t.Context(), g.env.Modules.Deps())
	if err != nil {
		t.Fatal(err)
	}
	return local.Today
}

// tomorrow moves the stopped clock on a day.
func (g garden) tomorrow() { g.env.Clock.Advance(24 * time.Hour) }

// ask is a read of one plant's waterings for the household.
func ask(plant string, from, to dates.Date) home.GoalAsk {
	return home.GoalAsk{Picked: home.GoalPicked{"plant": {plant}}, People: []int64{0}, From: from, To: to}
}

// refs reads a plant's waterings and returns their refs in order.
func (g garden) refs(t *testing.T, plant string, from, to dates.Date) []string {
	t.Helper()
	got, err := g.offer.Read(t.Context(), ask(plant, from, to))
	if err != nil {
		t.Fatal(err)
	}
	if got.State.State != home.GoalSourceOK {
		t.Fatalf("the state of %s is %+v, want ok", plant, got.State)
	}
	out := make([]string, 0, len(got.Readings))
	for _, r := range got.Readings {
		if r.Value != quantity.Whole(1) || r.PersonID != 0 || r.Detail != nil || r.Ref != plant+":"+r.On.String() {
			t.Fatalf("a reading of %s is not one day of the household's: ref %q on %s for person %d", plant, r.Ref, r.On, r.PersonID)
		}
		out = append(out, r.Ref)
	}
	slices.Sort(out)
	return out
}

// The offer is the pattern a real plug-in copies, so it is held to the
// contract Goals relies on: over waterings made through the module's own
// endpoint, on days the stopped clock was moved to.
func TestTheWateringsOfferHoldsTheContract(t *testing.T) {
	t.Parallel()
	g := newGarden(t)
	first := g.today(t)
	g.water(t, "Fern")
	g.tomorrow()
	g.water(t, "Fern")
	g.water(t, "Basil")
	g.tomorrow()
	g.water(t, "Fern")
	last := g.today(t)
	if last != first.AddDays(2) {
		t.Fatalf("the clock moved from %s to %s, want two days", first, last)
	}

	offertest.Contract(t, g.offer, ask("Fern", first, last))
	// A wider range holds it too, and the days around the waterings are empty.
	offertest.Contract(t, g.offer, ask("Fern", first.AddDays(-30), last.AddDays(30)))

	want := []string{"Fern:" + first.String(), "Fern:" + first.AddDays(1).String(), "Fern:" + last.String()}
	if got := g.refs(t, "Fern", first, last); !slices.Equal(got, want) {
		t.Errorf("the fern's waterings: %v, want %v", got, want)
	}
	// One plant's days are not another's.
	if got := g.refs(t, "Basil", first, last); !slices.Equal(got, []string{"Basil:" + first.AddDays(1).String()}) {
		t.Errorf("the basil's waterings: %v", got)
	}
	if got := g.refs(t, "Fig", first, last); len(got) != 0 {
		t.Errorf("the fig was never watered and has %v", got)
	}

	// The waterings are the household's: asked for a person alone, there
	// are none, and the plant is still there.
	forOne := ask("Fern", first, last)
	forOne.People = []int64{7}
	if got, err := g.offer.Read(t.Context(), forOne); err != nil || len(got.Readings) != 0 || got.State.State != home.GoalSourceOK {
		t.Errorf("asked for one person: %d readings, state %q, error %v", len(got.Readings), got.State.State, err)
	}

	// A range longer than Goals ever asks for is refused, and the longest
	// it does ask for is not.
	if _, err := g.offer.Read(t.Context(), ask("Fern", first, first.AddDays(home.GoalAskMaxDays))); err == nil ||
		err.Error() != "example: read waterings: range too long" {
		t.Errorf("a read of %d days: %v", home.GoalAskMaxDays+1, err)
	}
	if _, err := g.offer.Read(t.Context(), ask("Fern", first, first.AddDays(home.GoalAskMaxDays-1))); err != nil {
		t.Errorf("a read of %d days: %v", home.GoalAskMaxDays, err)
	}
}

func TestTheWateringsOfferListsThePlants(t *testing.T) {
	t.Parallel()
	g := newGarden(t)
	if len(g.offer.Fields) != 1 || g.offer.Fields[0].Key != "plant" || !g.offer.Fields[0].Required {
		t.Fatalf("the fields: %+v, want the plant alone and required", g.offer.Fields)
	}
	choices, err := g.offer.Fields[0].Choices(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := []home.GoalChoice{
		{Value: "Basil", Label: "Basil"}, {Value: "Fern", Label: "Fern"}, {Value: "Fig", Label: "Fig"},
	}
	if !slices.Equal(choices, want) {
		t.Errorf("the choices: %+v, want %+v", choices, want)
	}
}

func TestWateringTwiceInADayIsOneReading(t *testing.T) {
	t.Parallel()
	g := newGarden(t)
	today := g.today(t)
	g.water(t, "Fig")
	// Later the same day.
	g.env.Clock.Advance(time.Hour)
	g.water(t, "Fig")
	if g.today(t) != today {
		t.Fatalf("an hour on it is %s, no longer %s", g.today(t), today)
	}
	// refs holds each reading to a value of exactly one.
	if got := g.refs(t, "Fig", today.AddDays(-1), today.AddDays(1)); !slices.Equal(got, []string{"Fig:" + today.String()}) {
		t.Errorf("two waterings in a day: %v, want one reading", got)
	}
}

func TestAWateringTakenOutLeavesTheAnswer(t *testing.T) {
	t.Parallel()
	g := newGarden(t)
	first := g.today(t)
	for range 3 {
		g.water(t, "Fern")
		g.water(t, "Fig")
		g.tomorrow()
	}
	last := g.today(t)
	gone := first.AddDays(1)

	before := g.refs(t, "Fern", first, last)
	if !g.svc.Unwater("Fern", gone) {
		t.Fatal("there was no watering to take out")
	}
	after := g.refs(t, "Fern", first, last)
	want := slices.DeleteFunc(slices.Clone(before), func(ref string) bool { return ref == "Fern:"+gone.String() })
	if len(before) != 3 || !slices.Equal(after, want) {
		t.Errorf("after taking out %s: %v, was %v", gone, after, before)
	}
	// Another plant's day of the same date is untouched, and there is
	// nothing to take out twice.
	if got := g.refs(t, "Fig", first, last); len(got) != 3 {
		t.Errorf("the fig's waterings after the fern lost one: %v", got)
	}
	if g.svc.Unwater("Fern", gone) || g.svc.Unwater("Cactus", gone) {
		t.Error("a watering that is not there was taken out")
	}
}

// A real module's rows outlive its switch, and a goal reads across one, so
// the example's days do too.
func TestSwitchingOffKeepsTheWaterings(t *testing.T) {
	t.Parallel()
	g := newGarden(t)
	ctx := t.Context()
	first := g.today(t)
	g.water(t, "Basil")
	g.tomorrow()
	g.water(t, "Basil")
	last := g.today(t)
	before := g.refs(t, "Basil", first, last)
	if len(before) != 2 {
		t.Fatalf("before the switch: %v, want two waterings", before)
	}

	if err := g.env.Modules.Switch(ctx, example.ID, false); err != nil {
		t.Fatal(err)
	}
	// While it is off it cannot say what it has, and says so: an error, and
	// never "that plant is gone".
	if _, err := g.offer.Read(ctx, ask("Basil", first, last)); err == nil || !strings.HasPrefix(err.Error(), "example: read waterings: ") {
		t.Errorf("a read while the module is off: %v, want an error", err)
	}
	if _, err := g.offer.Check(ctx, home.GoalPicked{"plant": {"Basil"}}); err == nil {
		t.Error("a check while the module is off answered")
	}
	g.tomorrow()
	if err := g.env.Modules.Switch(ctx, example.ID, true); err != nil {
		t.Fatal(err)
	}

	if after := g.refs(t, "Basil", first, g.today(t)); !slices.Equal(after, before) {
		t.Errorf("after off and on: %v, was %v", after, before)
	}
}

func TestAPlantThatIsNotThere(t *testing.T) {
	t.Parallel()
	g := newGarden(t)
	ctx := t.Context()
	today := g.today(t)
	g.water(t, "Fern")

	cases := []struct {
		name   string
		picked home.GoalPicked
		detail string
	}{
		{"a plant that was never here", home.GoalPicked{"plant": {"Cactus"}}, "That plant is no longer here."},
		{"nothing picked", home.GoalPicked{}, "No plant is picked."},
	}
	for _, tc := range cases {
		want := home.GoalSourceState{State: home.GoalSourceMissing, Detail: tc.detail}
		if got, err := g.offer.Check(ctx, tc.picked); err != nil || got != want {
			t.Errorf("%s: Check answered %+v, %v, want %+v", tc.name, got, err, want)
		}
		got, err := g.offer.Read(ctx, home.GoalAsk{Picked: tc.picked, People: []int64{0}, From: today, To: today.AddDays(1)})
		if err != nil || got.State != want || len(got.Readings) != 0 {
			t.Errorf("%s: Read answered %d readings, %+v, %v, want none and %+v", tc.name, len(got.Readings), got.State, err, want)
		}
	}
	// A plant that is there checks out.
	if got, err := g.offer.Check(ctx, home.GoalPicked{"plant": {"Fern"}}); err != nil || got != (home.GoalSourceState{State: home.GoalSourceOK}) {
		t.Errorf("the fern: Check answered %+v, %v", got, err)
	}
}
