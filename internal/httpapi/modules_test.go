package httpapi

import (
	"encoding/json"
	"net/http"
	"reflect"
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
	if got := events(); !slices.Equal(got, []string{"module.settings.updated: modules,push"}) {
		t.Fatalf("events: %v", got)
	}
	// A key that is sent replaces, and each module keeps its own.
	apitest.WantStatus(t, set(parent, "meals", `{"store":"Trader Joe's"}`), http.StatusOK)
	if got := read("meals"); got != `{"days":[1,4],"store":"Trader Joe's"}` {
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

// The Admin phones section reads a module's per-type switches under the
// 'push' topic, so every settings write is told there too.
func TestASettingsWriteIsToldToModulesAndPush(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, module, settings string }{
		{"a module's own settings", "meals", `{"store":"Costco"}`},
		{"which notices go to phones", "chores", `{"phone":{}}`},
		{"nothing set", "meals", `{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			parent := ts.AsParent(t)
			events := ts.Published(t)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/"+tc.module+"/settings",
				map[string]json.RawMessage{"settings": json.RawMessage(tc.settings)}), http.StatusOK)
			if got, want := events(), []string{"module.settings.updated: modules,push"}; !slices.Equal(got, want) {
				t.Errorf("events: %v, want %v", got, want)
			}
		})
	}
}

// A save merges at the top level, so a form that knows only some of a
// module's settings loses none of the others. The rows for calendar and
// fitness send what their Admin forms send.
func TestSavingSettingsKeepsWhatIsNotSent(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, module, stored, sent, want string
	}{
		{
			"a key not sent is kept, a key sent replaces", "meals",
			`{"store":"Aldi","day":"sat"}`, `{"store":"Costco"}`, `{"store":"Costco","day":"sat"}`,
		},
		{"null removes", "meals", `{"store":"Aldi","day":"sat"}`, `{"day":null}`, `{"store":"Aldi"}`},
		{"null for a key never kept", "meals", `{"store":"Aldi"}`, `{"day":null}`, `{"store":"Aldi"}`},
		{"nothing sent", "meals", `{"store":"Aldi"}`, `{}`, `{"store":"Aldi"}`},
		{
			"a value is replaced whole", "calendar",
			`{"phone":{"calendar.leave":false,"other":false}}`, `{"phone":{"calendar.leave":true}}`,
			`{"phone":{"calendar.leave":true}}`,
		},
		{
			"the calendar form", "calendar",
			`{"weatherSource":"sample","phone":{"calendar.leave":false},"monthView":"calendar"}`,
			`{"monthView":"rolling","leaveAlert":true,"leaveMinutes":45}`,
			`{"weatherSource":"sample","phone":{"calendar.leave":false},"monthView":"rolling","leaveAlert":true,"leaveMinutes":45}`,
		},
		{
			"the fitness form", "fitness",
			`{"other":1,"phone":{"fitness.done":false},"weightUnit":"lb"}`, `{"weightUnit":"kg","barTenth":200}`,
			`{"other":1,"phone":{"fitness.done":false},"weightUnit":"kg","barTenth":200}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			parent := ts.AsParent(t)
			path := "/api/v1/modules/" + tc.module + "/settings"
			put := func(settings string) *http.Response {
				return apitest.Do(t, parent, http.MethodPut, path,
					map[string]json.RawMessage{"settings": json.RawMessage(settings)})
			}
			apitest.WantStatus(t, put(tc.stored), http.StatusOK)
			resp := put(tc.sent)
			apitest.WantStatus(t, resp, http.StatusOK)
			saved := apitest.Decode[wire.ModuleSettings](t, resp).Settings
			read := apitest.Decode[wire.ModuleSettings](t, apitest.Do(t, parent, http.MethodGet, path, nil)).Settings
			for what, got := range map[string]json.RawMessage{"answered": saved, "read": read} {
				var have, want any
				if err := json.Unmarshal(got, &have); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(have, want) {
					t.Errorf("%s %s, want %s", what, got, tc.want)
				}
			}
		})
	}
}

// The 8 KB limit is held twice: on what is sent and on what it would make.
func TestSettingsSize(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		saves []map[string]any
	}{
		{
			// A removed key leaves nothing behind, so only the sent size can
			// refuse this one.
			name:  "what is sent is too long",
			saves: []map[string]any{{strings.Repeat("x", 9000): nil}},
		},
		{
			name: "what is kept would be too long",
			saves: []map[string]any{
				{"one": strings.Repeat("x", 5000)},
				{"two": strings.Repeat("x", 5000)},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			parent := ts.AsParent(t)
			const path = "/api/v1/modules/meals/settings"
			read := func() string {
				return string(apitest.Decode[wire.ModuleSettings](t,
					apitest.Do(t, parent, http.MethodGet, path, nil)).Settings)
			}
			last := len(tt.saves) - 1
			for _, settings := range tt.saves[:last] {
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, path,
					map[string]any{"settings": settings}), http.StatusOK)
			}
			before := read()
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, path,
				map[string]any{"settings": tt.saves[last]}), http.StatusUnprocessableEntity)
			if after := read(); after != before {
				t.Errorf("a refused save changed what is kept: %.60s", after)
			}
		})
	}
}
