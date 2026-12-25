package httpapi

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/modules"

	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestModules(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	wall := ts.AsDevice(t)
	events := ts.Published(t)

	find := func(list wire.ModuleList, id string) wire.Module {
		t.Helper()
		for _, m := range list.Modules {
			if m.ID == id {
				return m
			}
		}
		t.Fatalf("no module %q in %+v", id, list.Modules)
		return wire.Module{}
	}

	// Everything starts on, but the modules that say they start off.
	list := apitest.Decode[wire.ModuleList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/modules", nil))
	if len(list.Modules) < 5 || list.Modules[0].ID != "today" {
		t.Fatalf("the list: %+v", list.Modules)
	}
	for _, m := range list.Modules {
		if want := !ts.Server.home.Src.StartsOff[m.ID]; m.IsEnabled != want {
			t.Errorf("%s starts with its switch %v, want %v", m.ID, m.IsEnabled, want)
		}
	}
	if !find(list, "today").IsCore || find(list, "movies").IsCore {
		t.Fatalf("which modules are core: %+v", list.Modules)
	}

	off := wire.ModuleInput{IsEnabled: false}
	// Only a parent switches.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, "/api/v1/modules/movies", off), http.StatusForbidden)
	// Not a module, and not a key.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/nope", off), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/Not%20One", off), http.StatusUnprocessableEntity)
	// The wall itself stays.
	if got := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/today", off), http.StatusConflict); got != "Today cannot be switched off" {
		t.Fatalf("detail %q", got)
	}
	if got := events(); len(got) != 0 {
		t.Fatalf("refused writes published %v", got)
	}

	resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/movies", off)
	apitest.WantStatus(t, resp, http.StatusOK)
	if after := apitest.Decode[wire.ModuleList](t, resp); find(after, "movies").IsEnabled || !find(after, "meals").IsEnabled {
		t.Fatalf("after switching movies off: %+v", after.Modules)
	}
	if got := events(); !slices.Equal(got, []string{"module.updated: modules,todos,people"}) {
		t.Fatalf("events: %v", got)
	}
	// Every screen sees it.
	list = apitest.Decode[wire.ModuleList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/modules", nil))
	if find(list, "movies").IsEnabled {
		t.Fatal("the wall still has movies on")
	}

	// And back on. Switching a core module on is allowed and changes nothing.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/movies", wire.ModuleInput{IsEnabled: true}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/today", wire.ModuleInput{IsEnabled: true}), http.StatusOK)
	list = apitest.Decode[wire.ModuleList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/modules", nil))
	if !find(list, "movies").IsEnabled || !find(list, "today").IsEnabled {
		t.Fatalf("after switching back on: %+v", list.Modules)
	}
}

func TestModuleSettings(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	wall := ts.AsDevice(t)
	events := ts.Published(t)

	read := func(id string) string {
		t.Helper()
		resp := apitest.Do(t, parent, http.MethodGet, "/api/v1/modules/"+id+"/settings", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return compactJSON(t, apitest.Decode[wire.ModuleSettings](t, resp).Settings)
	}
	if got := read("meals"); got != "{}" {
		t.Fatalf("before anything is set: %s", got)
	}

	set := func(c *apitest.Client, id, settings string) *http.Response {
		t.Helper()
		return apitest.Do(t, c, http.MethodPut, "/api/v1/modules/"+id+"/settings",
			map[string]json.RawMessage{"settings": json.RawMessage(settings)})
	}
	// Only a parent sets them.
	apitest.WantStatus(t, set(wall, "meals", `{"store":"Costco"}`), http.StatusForbidden)
	resp := set(parent, "meals", `{"store":"Costco","days":[1,4]}`)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := compactJSON(t, apitest.Decode[wire.ModuleSettings](t, resp).Settings); got != `{"days":[1,4],"store":"Costco"}` {
		t.Fatalf("what came back: %s", got)
	}
	if got := events(); !slices.Equal(got, []string{"module.settings.updated: modules"}) {
		t.Fatalf("events: %v", got)
	}
	// The whole object is replaced, and each module keeps its own.
	apitest.WantStatus(t, set(parent, "meals", `{"store":"Trader Joe's"}`), http.StatusOK)
	if got := read("meals"); got != `{"store":"Trader Joe's"}` {
		t.Fatalf("after replacing: %s", got)
	}
	if got := read("chores"); got != "{}" {
		t.Fatalf("another module's settings: %s", got)
	}
	events()

	for name, settings := range map[string]string{
		"a list":   `[1,2]`,
		"a string": `"x"`,
		"null":     `null`,
		"too long": `{"x":"` + strings.Repeat("a", 9000) + `"}`,
	} {
		if resp := set(parent, "meals", settings); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d, want 422", name, resp.StatusCode)
		}
	}
	apitest.WantStatus(t, set(parent, "garden", `{}`), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, "/api/v1/modules/garden/settings", nil), http.StatusNotFound)
	if got := events(); len(got) != 0 {
		t.Fatalf("refused settings published %v", got)
	}
}

// compactJSON is JSON with its keys in order and no spaces, so two spellings
// of the same object compare equal.
func compactJSON(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("not JSON: %s", raw)
	}
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// The design gallery is for the people building the app: a dev build lists
// it, a release build does not name it or any of its pages.
func TestModulesDevOnly(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, version string
		want          bool
	}{
		{"a dev build", modules.DevVersion, true},
		{"a release build", "1.4.0", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := apitest.Start(t, func(p apitest.Parts) http.Handler {
				h := p.Home
				h.Version = tc.version
				return New(Deps{Home: h, Modules: p.Modules, Auth: p.Auth}).Handler()
			})
			list := apitest.Decode[wire.ModuleList](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/modules", nil))
			vis := apitest.Decode[wire.Visibility](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/visibility", nil))
			var listed bool
			for _, th := range vis.Things {
				if th.Module == "design" {
					listed = true
				}
			}
			for _, m := range list.Modules {
				if m.ID == "design" || slices.ContainsFunc(m.Pages, func(p string) bool { return strings.HasPrefix(p, "/design") }) {
					listed = true
				}
			}
			if listed != tc.want {
				t.Fatalf("design listed %v, want %v: %+v", listed, tc.want, list.Modules)
			}
		})
	}
}

// A module's settings are a parent's, but for the keys its manifest lists as
// everyone's: a module that lists none sends everyone else an empty object,
// so a new setting is closed until it is listed.
func TestModuleSettingsSendEachReaderOnlyWhatIsEveryones(t *testing.T) {
	t.Parallel()
	ts := startTestServer(t, []apitest.Option{apitest.WithHousehold()})
	pip := ts.AsHouseholdKid(t)
	fi, wren := ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	put := func(id, settings string) {
		t.Helper()
		resp := apitest.Do(t, ts.AsParent(t), http.MethodPut, "/api/v1/modules/"+id+"/settings",
			map[string]json.RawMessage{"settings": json.RawMessage(settings)})
		apitest.WantStatus(t, resp, http.StatusOK)
	}
	put("calendar", `{"monthView":"rolling","other":"closed"}`)
	put("idle", `{"album":"Hidden","dimPercent":50}`)
	put("meals", `{"store":"Costco"}`)
	put("fitness", `{"weightUnit":"kg","barTenth":150}`)
	everything := map[string]string{
		"calendar": `{"monthView":"rolling","other":"closed"}`,
		"idle":     `{"album":"Hidden","dimPercent":50}`,
		"meals":    `{"store":"Costco"}`,
		"fitness":  `{"weightUnit":"kg","barTenth":150}`,
	}
	open := map[string]string{
		"calendar": `{"monthView":"rolling"}`, "idle": `{}`, "meals": `{}`, "fitness": `{"weightUnit":"kg"}`,
	}
	for _, c := range []struct {
		name string
		as   func() *apitest.Client
		want map[string]string
	}{
		{"a parent", func() *apitest.Client { return ts.AsParent(t) }, everything},
		{"the other parent", func() *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Jo").ID) }, everything},
		{"an admin token", func() *apitest.Client { return ts.AsService(t, "admin") }, everything},
		{"Fi", func() *apitest.Client { return ts.AsPerson(t, fi) }, open},
		{"Wren, a sibling", func() *apitest.Client { return ts.AsPerson(t, wren) }, open},
		{"a kid by the household sign-in", func() *apitest.Client { return pip }, open},
		{"the bare wall", func() *apitest.Client { return ts.AsDevice(t) }, open},
		{"a kid locked wall", func() *apitest.Client { return ts.AsLockedWall(t) }, open},
		{"a token that only reads", func() *apitest.Client { return ts.AsService(t, "read") }, open},
		{"a token that writes", func() *apitest.Client { return ts.AsService(t, "write") }, open},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			client := c.as()
			for id, want := range c.want {
				resp := apitest.Do(t, client, http.MethodGet, "/api/v1/modules/"+id+"/settings", nil)
				apitest.WantStatus(t, resp, http.StatusOK)
				if got := compactJSON(t, apitest.Decode[wire.ModuleSettings](t, resp).Settings); got != compactJSON(t, json.RawMessage(want)) {
					t.Errorf("%s: %s, want %s", id, got, want)
				}
			}
		})
	}
}

// A module that is switched off lists no open settings: only a parent reads
// what it keeps, as with everything else it offers.
func TestAnOffModuleSendsNoOpenSettings(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/calendar/settings",
		map[string]json.RawMessage{"settings": json.RawMessage(`{"monthView":"rolling"}`)}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/calendar", wire.ModuleInput{IsEnabled: false}), http.StatusOK)
	for _, c := range []struct {
		name string
		as   *apitest.Client
		want string
	}{
		{"a parent", parent, `{"monthView":"rolling"}`},
		{"the bare wall", ts.AsDevice(t), `{}`},
		{"a kid", ts.AsPerson(t, ts.Person(t, "Fi").ID), `{}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			resp := apitest.Do(t, c.as, http.MethodGet, "/api/v1/modules/calendar/settings", nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			if got := compactJSON(t, apitest.Decode[wire.ModuleSettings](t, resp).Settings); got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}

// Talk is on for a household that never touched it, for a parent, a kid and the
// bare wall, and a household whose parent switched it off keeps it off for all.
func TestTalkIsOnUntilAParentSwitchesItOff(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	kid := ts.AsPerson(t, ts.Person(t, "Fi").ID)
	wall := ts.AsDevice(t)

	isOn := func(c *apitest.Client) bool {
		t.Helper()
		list := apitest.Decode[wire.ModuleList](t, apitest.Do(t, c, http.MethodGet, "/api/v1/modules", nil))
		for _, m := range list.Modules {
			if m.ID == "voice" {
				return m.IsEnabled
			}
		}
		return false
	}
	for name, c := range map[string]*apitest.Client{"parent": parent, "kid": kid, "wall": wall} {
		if !isOn(c) {
			t.Errorf("Talk is off for the %s of a household that never touched it", name)
		}
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/voice", wire.ModuleInput{IsEnabled: false}), http.StatusOK)
	for name, c := range map[string]*apitest.Client{"parent": parent, "kid": kid, "wall": wall} {
		if isOn(c) {
			t.Errorf("Talk is on for the %s after a parent switched it off", name)
		}
	}
}
