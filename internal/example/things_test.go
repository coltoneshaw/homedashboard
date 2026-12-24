package example_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// yard is one test's world: the example listed with example.Entry, started,
// with the plants Fern, Basil and Fig. Fern is Wren's.
type yard struct {
	env *apitest.Env
}

func newYard(t *testing.T) yard {
	t.Helper()
	env := moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		return []modules.Module{example.Entry(deps)}
	}))
	if err := env.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	y := yard{env: env}
	// Only a parent with a PIN behind the write may say who looks after a plant.
	apitest.WantStatus(t, apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/plants/Fern/owner",
		map[string]int64{"ownerId": env.Person(t, "Wren").ID}), http.StatusOK)
	return y
}

// hide keeps a plant from everyone but the parents.
func (y yard) hide(t *testing.T, thing string) {
	t.Helper()
	body := map[string]any{"audience": "parents", "personIds": []int64{}}
	apitest.WantStatus(t, apitest.Do(t, y.env.AsParent(t), http.MethodPut, "/api/v1/visibility/"+thing, body), http.StatusOK)
}

func (y yard) plants(t *testing.T, c *apitest.Client) example.PlantList {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/plants", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[example.PlantList](t, resp)
}

func names(list example.PlantList) []string {
	out := make([]string, 0, len(list.Plants))
	for _, p := range list.Plants {
		out = append(out, p.Name)
	}
	return out
}

// A thing a parent hid is not there for anyone else: left out of a list
// (with only "something was left out" said), a 404 when asked for by name,
// and still the parents' own.
func TestTheExampleHidesWhatAParentHid(t *testing.T) {
	t.Parallel()
	y := newYard(t)
	y.hide(t, "example.plant.Fig")
	tests := []struct {
		name      string
		as        func() *apitest.Client
		want      []string
		wantKept  bool
		wantWater int
	}{
		{
			"a parent sees every plant", func() *apitest.Client { return y.env.AsParent(t) },
			[]string{"Basil", "Fern", "Fig"},
			false, http.StatusOK,
		},
		{
			"the wall is told something was left out", func() *apitest.Client { return y.env.AsDevice(t) },
			[]string{"Basil", "Fern"},
			true, http.StatusNotFound,
		},
		{
			"a kid is told the same", func() *apitest.Client { return y.env.AsPerson(t, y.env.Person(t, "Fi").ID) },
			[]string{"Basil", "Fern"},
			true, http.StatusNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := tt.as()
			got := y.plants(t, c)
			if !slices.Equal(names(got), tt.want) || got.IsKept != tt.wantKept {
				t.Fatalf("plants %v kept %v, want %v kept %v", names(got), got.IsKept, tt.want, tt.wantKept)
			}
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, "/api/v1/plants/Fig/watered", nil), tt.wantWater)
		})
	}
}

// ActFor: a kid changes their own plants and the family's, not a sibling's;
// the wall with nobody signed in changes any.
func TestTheExampleKeepsOneKidFromAnothersPlant(t *testing.T) {
	t.Parallel()
	y := newYard(t)
	tests := []struct {
		name  string
		as    func() *apitest.Client
		plant string
		want  int
	}{
		{"the owner", func() *apitest.Client { return y.env.AsPerson(t, y.env.Person(t, "Wren").ID) }, "Fern", http.StatusOK},
		{"a sibling", func() *apitest.Client { return y.env.AsPerson(t, y.env.Person(t, "Fi").ID) }, "Fern", http.StatusForbidden},
		{"a sibling, for the family's plant", func() *apitest.Client { return y.env.AsPerson(t, y.env.Person(t, "Fi").ID) }, "Fig", http.StatusOK},
		{"a parent", func() *apitest.Client { return y.env.AsParent(t) }, "Fern", http.StatusOK},
		{"the wall", func() *apitest.Client { return y.env.AsDevice(t) }, "Fern", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, tt.as(), http.MethodPut, "/api/v1/plants/"+tt.plant+"/watered", nil), tt.want)
		})
	}
}

// NeedsPIN: setting who looks after a plant needs a parent, and a PIN
// behind it.
func TestTheExampleAsksAParentsPINToSetAnOwner(t *testing.T) {
	t.Parallel()
	y := newYard(t)
	fi := y.env.Person(t, "Fi").ID
	tests := []struct {
		name string
		as   func() *apitest.Client
		want int
	}{
		{"the wall", func() *apitest.Client { return y.env.AsDevice(t) }, http.StatusForbidden},
		{"a kid", func() *apitest.Client { return y.env.AsPerson(t, fi) }, http.StatusForbidden},
		{"a parent signed in by PIN", func() *apitest.Client { return y.env.AsParent(t) }, http.StatusOK},
		{"a parent's PIN on the request", func() *apitest.Client { return y.env.AsParentWithPIN(t) }, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := apitest.Do(t, tt.as(), http.MethodPut, "/api/v1/plants/Basil/owner", map[string]int64{"ownerId": fi})
			apitest.WantStatus(t, resp, tt.want)
		})
	}
	// Someone who is not there is refused with the module's sentence.
	apitest.WantStatus(t, apitest.Do(t, y.env.AsParent(t), http.MethodPut, "/api/v1/plants/Basil/owner",
		map[string]int64{"ownerId": 99999}), http.StatusConflict)
}

// Quiet: a misting tells nobody, and a watering tells the screens and goes
// in the owner's log, once the write has answered.
func TestTheExampleTellsAndLogsOnlyWhatChanged(t *testing.T) {
	t.Parallel()
	y := newYard(t)
	events := y.env.Published(t)
	wren := y.env.Person(t, "Wren")
	kid := y.env.AsPerson(t, wren.ID)
	events()

	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPut, "/api/v1/plants/Fern/misted", nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPut, "/api/v1/plants/Cactus/misted", nil), http.StatusNotFound)
	if got := events(); len(got) != 0 {
		t.Fatalf("a quiet write told %v", got)
	}

	// A refused watering logs nothing; a real one logs once.
	apitest.WantStatus(t, apitest.Do(t, y.env.AsPerson(t, y.env.Person(t, "Fi").ID), http.MethodPut, "/api/v1/plants/Fern/watered", nil),
		http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPut, "/api/v1/plants/Fern/watered", nil), http.StatusOK)
	logged := func() []wire.PersonLogEntry {
		resp := apitest.Do(t, kid, http.MethodGet, fmt.Sprintf("/api/v1/log?personId=%d", wren.ID), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.PersonLog](t, resp).Entries
	}
	got := logged()
	if len(got) != 1 || got[0].Module != example.ID || got[0].Kind != "watered" || got[0].Title != "Watered Fern" {
		t.Fatalf("the owner's log: %+v", got)
	}
	if told := events(); !slices.Contains(told, "example.watered: example") || !slices.Contains(told, kit.LogAdded+": "+kit.LogTopic) {
		t.Fatalf("a watering told %v, want its own event and the log's", told)
	}

	// The family's plant is nobody's: nothing goes in a log.
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPut, "/api/v1/plants/Basil/watered", nil), http.StatusOK)
	if got := logged(); len(got) != 1 {
		t.Fatalf("the family's plant was logged: %+v", got)
	}

	// The line carries its plant as its Thing: once a parent hides Fern, the
	// line is there for a parent and not for the owner, a sibling or the wall.
	y.hide(t, "example.plant.Fern")
	logLines := func(c *apitest.Client) []string {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/log?personId=%d", wren.ID), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		entries := apitest.Decode[wire.PersonLog](t, resp).Entries
		out := make([]string, 0, len(entries))
		for _, e := range entries {
			out = append(out, e.Title)
		}
		return out
	}
	tests := []struct {
		name string
		as   *apitest.Client
		want []string
	}{
		{"a parent sees the line", y.env.AsParent(t), []string{"Watered Fern"}},
		{"the owner does not", kid, []string{}},
		{"a sibling does not", y.env.AsPerson(t, y.env.Person(t, "Fi").ID), []string{}},
		{"the wall does not", y.env.AsDevice(t), []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := logLines(tt.as); !slices.Equal(got, tt.want) {
				t.Fatalf("the log shows %v, want %v", got, tt.want)
			}
		})
	}
}

// The to-do list: a dry plant that is someone's is a todo for them, ticking
// it waters the plant, and a plant a parent hid is not listed to a reader
// who may not see it.
func TestTheExamplePlantsAreTodos(t *testing.T) {
	t.Parallel()
	y := newYard(t)
	ctx := t.Context()
	wren := y.env.Person(t, "Wren")
	fi := y.env.Person(t, "Fi")
	apitest.WantStatus(t, apitest.Do(t, y.env.AsParent(t), http.MethodPut, "/api/v1/plants/Fig/owner",
		map[string]int64{"ownerId": fi.ID}), http.StatusOK)
	y.hide(t, "example.plant.Fig")
	// Three days is dry by the default, and a day or so is room.
	y.env.Clock.Advance(4 * 24 * time.Hour)

	listed := func(c *apitest.Client) []string {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/todos", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		var out []string
		for _, it := range apitest.Decode[wire.TodoList](t, resp).Items {
			if it.Source == "plant" {
				out = append(out, fmt.Sprintf("%s for %d", it.Title, it.PersonID))
			}
		}
		slices.Sort(out)
		return out
	}
	tests := []struct {
		name string
		as   *apitest.Client
		want []string
	}{
		{"a parent is listed both", y.env.AsParent(t), []string{fmt.Sprintf("Water Fern for %d", wren.ID), fmt.Sprintf("Water Fig for %d", fi.ID)}},
		{"the wall is not listed the hidden one", y.env.AsDevice(t), []string{fmt.Sprintf("Water Fern for %d", wren.ID)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := listed(tt.as); !slices.Equal(got, tt.want) {
				t.Fatalf("listed %v, want %v", got, tt.want)
			}
		})
	}

	// Ticking is the source's own: a sibling is refused, the owner waters.
	deps := y.env.Modules.Deps()
	local, err := home.LocalNow(ctx, deps)
	if err != nil {
		t.Fatal(err)
	}
	as := func(personID int64) (context.Context, auth.Principal) {
		p := auth.Principal{Kind: auth.KindPIN, PersonID: personID, Role: auth.RoleKid}
		return auth.With(ctx, auth.Identity{Principal: p}), p
	}
	sibling, siblingBy := as(fi.ID)
	if _, err := home.SetTodoDone(sibling, deps, "plant", "Fern", local.Today, true, siblingBy, 0); err == nil {
		t.Fatal("a sibling ticked Fern")
	}
	owner, ownerBy := as(wren.ID)
	if _, err := home.SetTodoDone(owner, deps, "plant", "Fern", local.Today, false, ownerBy, 0); err == nil {
		t.Fatal("a watering was taken back")
	}
	change, err := home.SetTodoDone(owner, deps, "plant", "Fern", local.Today, true, ownerBy, 0)
	if err != nil || !change.Todo.Done {
		t.Fatalf("the owner's tick: %+v, %v", change, err)
	}
	if got := listed(y.env.AsDevice(t)); len(got) != 1 || got[0] != fmt.Sprintf("Water Fern for %d", wren.ID) {
		t.Fatalf("after the tick the wall lists %v, want Fern as done", got)
	}
	// A plant that is not there, or hidden from the one asking, is a 404 to them.
	if _, err := home.SetTodoDone(owner, deps, "plant", "Fig", local.Today, true, ownerBy, 0); err == nil {
		t.Fatal("a kid ticked a plant hidden from them")
	}
}

// A Page: the module's screen is on offer to whoever may open it, and a
// parent can keep it from the rest through its id.
func TestTheExamplePageFollowsVisibility(t *testing.T) {
	t.Parallel()
	y := newYard(t)
	pages := func(c *apitest.Client) []string {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/modules", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		for _, m := range apitest.Decode[wire.ModuleList](t, resp).Modules {
			if m.ID == example.ID {
				return m.Pages
			}
		}
		t.Fatal("the example is not among the modules")
		return nil
	}
	kid := y.env.AsPerson(t, y.env.Person(t, "Fi").ID)
	if got := pages(kid); !slices.Equal(got, []string{"/plants"}) {
		t.Fatalf("a kid is sent %v, want /plants", got)
	}
	y.hide(t, "example.page")
	if got := pages(kid); len(got) != 0 {
		t.Fatalf("a kid is sent %v after the page was hidden", got)
	}
	if got := pages(y.env.AsParent(t)); !slices.Equal(got, []string{"/plants"}) {
		t.Fatalf("a parent is sent %v, want /plants", got)
	}
}

// Show: a plant added for the parents is theirs from the moment it is there,
// whoever added it, a child included; one added for everyone inherits.
func TestTheExampleShowsANewPlantToWhoItIsFor(t *testing.T) {
	t.Parallel()
	y := newYard(t)
	fi := y.env.Person(t, "Fi").ID
	add := func(c *apitest.Client, name string, parentsOnly bool) {
		t.Helper()
		body := map[string]any{"name": name, "isParentsOnly": parentsOnly}
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodPost, "/api/v1/plants", body), http.StatusCreated)
	}
	add(y.env.AsPerson(t, fi), "Ivy", true)
	add(y.env.AsDevice(t), "Moss", false)
	// A name already there is refused with the module's sentence.
	apitest.WantStatus(t, apitest.Do(t, y.env.AsParent(t), http.MethodPost, "/api/v1/plants",
		map[string]any{"name": "Fern", "isParentsOnly": false}), http.StatusConflict)
	tests := []struct {
		name string
		as   func() *apitest.Client
		want []string
	}{
		{"a parent", func() *apitest.Client { return y.env.AsParent(t) }, []string{"Basil", "Fern", "Fig", "Ivy", "Moss"}},
		{"the wall", func() *apitest.Client { return y.env.AsDevice(t) }, []string{"Basil", "Fern", "Fig", "Moss"}},
		{"the kid who added it", func() *apitest.Client { return y.env.AsPerson(t, fi) }, []string{"Basil", "Fern", "Fig", "Moss"}},
		{"another kid", func() *apitest.Client { return y.env.AsPerson(t, y.env.Person(t, "Wren").ID) }, []string{"Basil", "Fern", "Fig", "Moss"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := names(y.plants(t, tt.as())); !slices.Equal(got, tt.want) {
				t.Fatalf("plants %v, want %v", got, tt.want)
			}
		})
	}
}
