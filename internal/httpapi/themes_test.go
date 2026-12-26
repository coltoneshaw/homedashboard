package httpapi

import (
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/themes"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestThemes(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	wall := ts.AsDevice(t)
	kid := ts.AsPerson(t, ts.Person(t, "Fi").ID)
	// A parent's PIN session does not outlive the days this test moves the
	// clock by, so each use signs in again.
	parent := func() *apitest.Client { return ts.AsParent(t) }
	events := ts.Published(t)

	themes := func() wire.Themes {
		t.Helper()
		resp := apitest.Do(t, wall, http.MethodGet, "/api/v1/themes", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.Themes](t, resp)
	}
	run := func(fromMonth, fromDay, toMonth, toDay int) wire.ThemeRun {
		return wire.ThemeRun{
			Kind: "dates",
			From: &wire.MonthDay{Month: fromMonth, Day: fromDay}, To: &wire.MonthDay{Month: toMonth, Day: toDay},
		}
	}
	on := func(month time.Month, day int) string {
		t.Helper()
		ts.Clock.Set(time.Date(2027, month, day, 18, 0, 0, 0, time.UTC))
		return themes().Active
	}

	// With nothing set the wall is Everyday, and every theme is listed.
	first := themes()
	if first.Active != "everyday" || first.Shown != "" {
		t.Fatalf("nothing set: %+v", first)
	}
	if len(first.Themes) != 7 || first.Themes[0].Key != "everyday" || first.Themes[1].Run != nil {
		t.Fatalf("the themes: %+v", first.Themes)
	}

	// Only a parent changes the theme.
	for _, c := range []*apitest.Client{wall, kid} {
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, "/api/v1/themes/shown", wire.ThemeShownInput{Theme: "christmas"}),
			http.StatusForbidden)
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, "/api/v1/themes/christmas/run", run(12, 1, 1, 1)), http.StatusForbidden)
	}

	// A run decides by the date, both ends included, across the new year.
	resp := apitest.Do(t, parent(), http.MethodPut, "/api/v1/themes/christmas/run", run(12, 1, 1, 1))
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.Themes](t, resp); got.Themes[1].Run == nil || !reflect.DeepEqual(*got.Themes[1].Run, run(12, 1, 1, 1)) {
		t.Fatalf("the run as saved: %+v", got.Themes[1])
	}
	if got := events(); !slices.Equal(got, []string{"theme.changed: themes"}) {
		t.Fatalf("events after setting a run: %v", got)
	}
	for _, c := range []struct {
		month time.Month
		day   int
		want  string
	}{
		{time.November, 30, "everyday"},
		{time.December, 1, "christmas"},
		{time.December, 25, "christmas"},
		{time.January, 1, "christmas"},
		{time.January, 2, "everyday"},
		{time.July, 4, "everyday"},
	} {
		if got := on(c.month, c.day); got != c.want {
			t.Errorf("%s %d: %s, want %s", c.month, c.day, got, c.want)
		}
	}

	// A parent's pick beats the dates, either way, until it is handed back.
	on(time.July, 4)
	resp = apitest.Do(t, parent(), http.MethodPut, "/api/v1/themes/shown", wire.ThemeShownInput{Theme: "christmas"})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.Themes](t, resp); got.Active != "christmas" || got.Shown != "christmas" {
		t.Fatalf("Christmas in July: %+v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, parent(), http.MethodPut, "/api/v1/themes/shown", wire.ThemeShownInput{Theme: "everyday"}),
		http.StatusOK)
	if got := on(time.December, 25); got != "everyday" {
		t.Fatalf("Everyday picked, on Christmas day: %s", got)
	}
	events()
	apitest.WantStatus(t, apitest.Do(t, parent(), http.MethodDelete, "/api/v1/themes/shown", nil), http.StatusNoContent)
	if got := events(); !slices.Equal(got, []string{"theme.changed: themes"}) {
		t.Fatalf("events after handing back: %v", got)
	}
	if got := themes(); got.Active != "christmas" || got.Shown != "" {
		t.Fatalf("handed back to the dates on Christmas day: %+v", got)
	}

	// What is refused, and how.
	for _, c := range []struct {
		name   string
		method string
		path   string
		body   any
		want   int
	}{
		{"a theme that does not exist", http.MethodPut, "/api/v1/themes/shown", wire.ThemeShownInput{Theme: "spring"}, http.StatusUnprocessableEntity},
		{"a run for one that does not exist", http.MethodPut, "/api/v1/themes/spring/run", run(4, 1, 4, 20), http.StatusNotFound},
		{"a run for Everyday", http.MethodPut, "/api/v1/themes/everyday/run", run(1, 1, 12, 31), http.StatusConflict},
		{"February 30", http.MethodPut, "/api/v1/themes/christmas/run", run(2, 30, 3, 1), http.StatusUnprocessableEntity},
		{"month 13", http.MethodPut, "/api/v1/themes/christmas/run", run(13, 1, 1, 1), http.StatusUnprocessableEntity},
		{"stopping one that does not exist", http.MethodDelete, "/api/v1/themes/spring/run", nil, http.StatusNotFound},
	} {
		if resp := apitest.Do(t, parent(), c.method, c.path, c.body); resp.StatusCode != c.want {
			t.Errorf("%s: %d, want %d", c.name, resp.StatusCode, c.want)
		}
	}
	// February 29 is a day.
	apitest.WantStatus(t, apitest.Do(t, parent(), http.MethodPut, "/api/v1/themes/christmas/run", run(2, 29, 3, 1)), http.StatusOK)

	// Without a run it shows only when picked.
	apitest.WantStatus(t, apitest.Do(t, parent(), http.MethodDelete, "/api/v1/themes/christmas/run", nil), http.StatusNoContent)
	if got := themes(); got.Active != "everyday" || got.Themes[1].Run != nil {
		t.Fatalf("with no run: %+v", got)
	}
}

// Easter moves, so its run counts days from the Sunday of the year it is.
func TestTheEasterRun(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	days := func(from, to int) wire.ThemeRun {
		return wire.ThemeRun{Kind: "easter", FromDays: &from, ToDays: &to}
	}

	resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/themes/easter/run", days(-7, 1))
	apitest.WantStatus(t, resp, http.StatusOK)
	i := slices.Index(themes.Keys, "easter")
	if got := apitest.Decode[wire.Themes](t, resp).Themes[i].Run; got == nil || !reflect.DeepEqual(*got, days(-7, 1)) {
		t.Fatalf("the run as saved: %+v", got)
	}

	// Easter Sunday is 28 March 2027 and 16 April 2028.
	for _, c := range []struct {
		day  time.Time
		want string
	}{
		{time.Date(2027, 3, 20, 18, 0, 0, 0, time.UTC), "everyday"},
		{time.Date(2027, 3, 21, 18, 0, 0, 0, time.UTC), "easter"},
		{time.Date(2027, 3, 30, 18, 0, 0, 0, time.UTC), "everyday"},
		{time.Date(2028, 4, 16, 18, 0, 0, 0, time.UTC), "easter"},
	} {
		ts.Clock.Set(c.day)
		resp := apitest.Do(t, ts.AsDevice(t), http.MethodGet, "/api/v1/themes", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		if got := apitest.Decode[wire.Themes](t, resp).Active; got != c.want {
			t.Errorf("%s: %s, want %s", c.day.Format(time.DateOnly), got, c.want)
		}
	}

	// The clock is past the first session by now.
	parent = ts.AsParent(t)
	dates := wire.ThemeRun{Kind: "dates", From: &wire.MonthDay{Month: 4, Day: 1}, To: &wire.MonthDay{Month: 4, Day: 20}}
	mixed := days(-7, 1)
	mixed.From, mixed.To = dates.From, dates.To
	noDays := wire.ThemeRun{Kind: "easter"}
	noDates := wire.ThemeRun{Kind: "dates"}
	for _, c := range []struct {
		name string
		run  wire.ThemeRun
		want int
	}{
		{"both pairs", mixed, http.StatusUnprocessableEntity},
		{"Easter with no days", noDays, http.StatusUnprocessableEntity},
		{"dates with no dates", noDates, http.StatusUnprocessableEntity},
		{"ends before it starts", days(1, -1), http.StatusUnprocessableEntity},
		{"too far out", days(-61, 0), http.StatusUnprocessableEntity},
		{"a kind there is not", wire.ThemeRun{Kind: "moon"}, http.StatusUnprocessableEntity},
		{"fixed dates for Easter's theme", dates, http.StatusOK},
	} {
		if resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/themes/easter/run", c.run); resp.StatusCode != c.want {
			t.Errorf("%s: %d, want %d", c.name, resp.StatusCode, c.want)
		}
	}
}

// everydayLook is the Everyday preset as a screen copies it
// (web/src/shared/ds/theme/presets.ts).
func everydayLook() wire.ThemeLook {
	return wire.ThemeLook{
		Ground:     "#f2f0fa",
		Primary:    []string{"#f2f0fa", "#d9d6e6", "#b4b1c4", "#8a8799", "#4a4a5a", "#1d1d27", "#17171f", "#121218", "#0b0b10", "#050508"},
		Accent:     []string{"#fffbe6", "#fff6cc", "#fff0a8", "#ffea90", "#ffe682", "#ffe37a", "#f5d24a", "#e0bb2e", "#b89614", "#8a6f08"},
		Active:     []string{"#edf2ff", "#dbe4ff", "#bac8ff", "#91a7ff", "#748ffc", "#5c7cfa", "#4c6ef5", "#4263eb", "#3b5bdb", "#364fc7"},
		Decoration: "none",
	}
}

func TestCustomThemes(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	wall := ts.AsDevice(t)
	kid := ts.AsPerson(t, ts.Person(t, "Fi").ID)
	parent := ts.AsParent(t)
	events := ts.Published(t)

	themes := func() wire.Themes {
		t.Helper()
		resp := apitest.Do(t, wall, http.MethodGet, "/api/v1/themes", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.Themes](t, resp)
	}
	copyOf := func(name string) wire.ThemeCopyInput {
		return wire.ThemeCopyInput{CopiedFrom: "everyday", Name: name, Look: everydayLook()}
	}

	// A parent copies a preset; every screen gets its look.
	resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/themes", copyOf("  Ours  "))
	apitest.WantStatus(t, resp, http.StatusCreated)
	got := apitest.Decode[wire.Themes](t, resp)
	if len(got.Themes) != 8 {
		t.Fatalf("after a copy: %+v", got.Themes)
	}
	ours := got.Themes[7]
	if !ours.IsCustom || ours.Name != "Ours" || ours.CopiedFrom != "everyday" || ours.Look == nil ||
		ours.Look.Active[8] != "#3b5bdb" || ours.Look.Banner != nil || got.Themes[0].IsCustom || got.Themes[0].Look != nil {
		t.Fatalf("the copy: %+v", ours)
	}
	if got := events(); !slices.Equal(got, []string{"theme.changed: themes"}) {
		t.Fatalf("events after a copy: %v", got)
	}
	if listed := themes(); listed.Themes[7].Key != ours.Key || listed.Themes[7].Look == nil {
		t.Fatalf("the wall reads: %+v", listed.Themes)
	}
	path := "/api/v1/themes/" + ours.Key

	// It changes whole, banner and all.
	withBanner := wire.ThemeCustomInput{Name: "Ours", Look: everydayLook()}
	withBanner.Look.Banner = &wire.ThemeBanner{
		Fill:     []string{"#fff0f0", "#ffd9d9", "#f5b0b0", "#e98484", "#d94f4f", "#c92a2a", "#b02323", "#931c1c", "#741515", "#540e0e"},
		Greeting: " Happy holidays ",
	}
	resp = apitest.Do(t, parent, http.MethodPut, path, withBanner)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.Themes](t, resp).Themes[7]; got.Look.Banner == nil || got.Look.Banner.Greeting != "Happy holidays" {
		t.Fatalf("after a change: %+v", got.Look)
	}

	// It can be shown, and run by date.
	resp = apitest.Do(t, parent, http.MethodPut, "/api/v1/themes/shown", wire.ThemeShownInput{Theme: ours.Key})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.Themes](t, resp); got.Active != ours.Key || got.Shown != ours.Key {
		t.Fatalf("shown: %+v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, path+"/run",
		wire.ThemeRun{Kind: "dates", From: &wire.MonthDay{Month: 3, Day: 1}, To: &wire.MonthDay{Month: 3, Day: 31}}), http.StatusOK)

	tooFaint := copyOf("Faint")
	tooFaint.Look.Ground = "#333333"
	nameless := copyOf("Nameless")
	nameless.Name = "   "
	capitals := copyOf("Capitals")
	capitals.Look.Primary = slices.Clone(capitals.Look.Primary)
	capitals.Look.Primary[0] = "#F2F0FA"
	noGreeting := withBanner
	noGreeting.Look.Banner = &wire.ThemeBanner{Fill: withBanner.Look.Banner.Fill, Greeting: "  "}
	nine := copyOf("Nine")
	nine.Look.Accent = nine.Look.Accent[:9]
	snow := copyOf("Snow")
	snow.Look.Decoration = "snow"
	fromNothing := copyOf("From nothing")
	fromNothing.CopiedFrom = "spring"
	fromCustom := copyOf("From a copy")
	fromCustom.CopiedFrom = ours.Key
	greeting := func(words string) wire.ThemeCustomInput {
		in := withBanner
		in.Look.Banner = &wire.ThemeBanner{Fill: withBanner.Look.Banner.Fill, Greeting: words}
		return in
	}
	const hiddenName = "A name can only hold letters, numbers, spaces and marks."
	const hiddenGreeting = "A greeting can only hold letters, numbers, spaces and marks."

	// A wall kid lock is on, with Fi signed in at it. A parent's write asks
	// for a parent before the lock is looked at (lib/api.ts asks for a PIN
	// either way), so a child there is told it needs a parent.
	if err := ts.Auth.SetPIN(t.Context(), ts.Person(t, "Fi").ID, "2468"); err != nil {
		t.Fatal(err)
	}
	lockedWall := ts.AsDevice(t)
	at := func(personID int64) *apitest.Client {
		t.Helper()
		token, _, err := ts.Auth.OpenPinSession(t.Context(), lockedWall.DeviceID, personID)
		if err != nil {
			t.Fatal(err)
		}
		c := lockedWall.With("X-Signed-In", "yes")
		c.SetCookie(auth.PinCookieName, token)
		return c
	}
	apitest.WantStatus(t, apitest.Do(t, at(ts.Person(t, "Alex").ID), http.MethodPut, "/api/v1/session/lock",
		wire.ScreenLock{IsLocked: true}), http.StatusOK)
	kidLocked := at(ts.Person(t, "Fi").ID)
	readToken, writeToken := ts.AsService(t, "read"), ts.AsService(t, "write")

	// Who may, and what is refused, and how. Every write is a parent's.
	for _, c := range []struct {
		name   string
		as     *apitest.Client
		method string
		path   string
		body   any
		want   int
		says   string
	}{
		{"the wall copying", wall, http.MethodPost, "/api/v1/themes", copyOf("Wall"), http.StatusForbidden, ""},
		{"a child copying", kid, http.MethodPost, "/api/v1/themes", copyOf("Kid"), http.StatusForbidden, ""},
		{"the wall changing", wall, http.MethodPut, path, withBanner, http.StatusForbidden, ""},
		{"a child changing", kid, http.MethodPut, path, withBanner, http.StatusForbidden, ""},
		{"the wall deleting", wall, http.MethodDelete, path, nil, http.StatusForbidden, ""},
		{"a child deleting", kid, http.MethodDelete, path, nil, http.StatusForbidden, ""},
		{"a read token copying", readToken, http.MethodPost, "/api/v1/themes", copyOf("Read"), http.StatusForbidden, ""},
		{"a read token changing", readToken, http.MethodPut, path, withBanner, http.StatusForbidden, ""},
		{"a read token deleting", readToken, http.MethodDelete, path, nil, http.StatusForbidden, ""},
		{"a write token copying", writeToken, http.MethodPost, "/api/v1/themes", copyOf("Write"), http.StatusForbidden, ""},
		{"a write token changing", writeToken, http.MethodPut, path, withBanner, http.StatusForbidden, ""},
		{"a write token deleting", writeToken, http.MethodDelete, path, nil, http.StatusForbidden, ""},
		{"a child copying at a locked wall", kidLocked, http.MethodPost, "/api/v1/themes", copyOf("Locked"), http.StatusForbidden, "This needs a parent."},
		{"a child changing at a locked wall", kidLocked, http.MethodPut, path, withBanner, http.StatusForbidden, "This needs a parent."},
		{"a child deleting at a locked wall", kidLocked, http.MethodDelete, path, nil, http.StatusForbidden, "This needs a parent."},
		{"a NUL in the name", parent, http.MethodPost, "/api/v1/themes", copyOf("Ou\x00rs"), http.StatusUnprocessableEntity, hiddenName},
		{"a newline in the name", parent, http.MethodPost, "/api/v1/themes", copyOf("Two\nlines"), http.StatusUnprocessableEntity, hiddenName},
		{"a bidi override in the name", parent, http.MethodPost, "/api/v1/themes", copyOf("Ours\u202elive"), http.StatusUnprocessableEntity, hiddenName},
		{"a NUL in the greeting", parent, http.MethodPut, path, greeting("Merry\x00Christmas"), http.StatusUnprocessableEntity, hiddenGreeting},
		{"a newline in the greeting", parent, http.MethodPut, path, greeting("Merry\nChristmas"), http.StatusUnprocessableEntity, hiddenGreeting},
		{"a bidi override in the greeting", parent, http.MethodPut, path, greeting("Merry\u202eChristmas"), http.StatusUnprocessableEntity, hiddenGreeting},
		{
			"a preset's name", parent, http.MethodPost, "/api/v1/themes", copyOf("Christmas"), http.StatusUnprocessableEntity,
			"Christmas is a preset's name. Give the copy a name of its own.",
		},
		{
			"a preset's name in capitals", parent, http.MethodPut, path,
			wire.ThemeCustomInput{Name: "EVERYDAY", Look: everydayLook()},
			http.StatusUnprocessableEntity, "Everyday is a preset's name. Give the copy a name of its own.",
		},
		{
			"a preset's key", parent, http.MethodPost, "/api/v1/themes", copyOf(" christmas "), http.StatusUnprocessableEntity,
			"Christmas is a preset's name. Give the copy a name of its own.",
		},
		{
			"words that cannot be read", parent, http.MethodPost, "/api/v1/themes", tooFaint, http.StatusUnprocessableEntity,
			"The active color is too faint on the page.",
		},
		{"a blank name", parent, http.MethodPost, "/api/v1/themes", nameless, http.StatusUnprocessableEntity, "name cannot be blank"},
		{
			"a color in capitals", parent, http.MethodPost, "/api/v1/themes", capitals, http.StatusUnprocessableEntity,
			"Every shade of the primary color must be written #rrggbb.",
		},
		{"a banner with no greeting", parent, http.MethodPut, path, noGreeting, http.StatusUnprocessableEntity, "The banner needs a greeting."},
		{"nine shades", parent, http.MethodPost, "/api/v1/themes", nine, http.StatusUnprocessableEntity, ""},
		{"a decoration the wall cannot draw", parent, http.MethodPost, "/api/v1/themes", snow, http.StatusUnprocessableEntity, ""},
		{
			"a preset that does not exist", parent, http.MethodPost, "/api/v1/themes", fromNothing, http.StatusUnprocessableEntity,
			"there is no preset called spring",
		},
		{"a copy of a copy", parent, http.MethodPost, "/api/v1/themes", fromCustom, http.StatusUnprocessableEntity, ""},
		{
			"a name it already has", parent, http.MethodPost, "/api/v1/themes", copyOf("OURS"), http.StatusConflict,
			"There is already a theme with that name.",
		},
		{"changing a preset", parent, http.MethodPut, "/api/v1/themes/christmas", withBanner, http.StatusNotFound, ""},
		{"changing one that is not there", parent, http.MethodPut, "/api/v1/themes/custom-999", withBanner, http.StatusNotFound, ""},
		{"deleting a preset", parent, http.MethodDelete, "/api/v1/themes/everyday", nil, http.StatusNotFound, ""},
		{
			"deleting while it is shown", parent, http.MethodDelete, path, nil, http.StatusConflict,
			"That theme is shown now. Let the dates pick the theme first.",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			says := apitest.WantProblem(t, apitest.Do(t, c.as, c.method, c.path, c.body), c.want)
			if c.says != "" && says != c.says {
				t.Errorf("said %q, want %q", says, c.says)
			}
		})
	}

	// Deleting waits for the dates and the pick to let go of it.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/themes/shown", nil), http.StatusNoContent)
	if says := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodDelete, path, nil), http.StatusConflict); says != "That theme runs by date. Stop its run first." {
		t.Fatalf("deleting while it runs: %q", says)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, path+"/run", nil), http.StatusNoContent)
	events()
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, path, nil), http.StatusNoContent)
	if got := events(); !slices.Equal(got, []string{"theme.changed: themes"}) {
		t.Fatalf("events after deleting: %v", got)
	}
	if got := themes(); len(got.Themes) != 7 {
		t.Fatalf("after deleting: %+v", got.Themes)
	}

	// There is a cap.
	for i := range 12 {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, "/api/v1/themes", copyOf(fmt.Sprintf("Copy %d", i))), http.StatusCreated)
	}
	resp = apitest.Do(t, parent, http.MethodPost, "/api/v1/themes", copyOf("One too many"))
	if says := apitest.WantProblem(t, resp, http.StatusConflict); says != "There are already 12 custom themes. Delete one first." {
		t.Fatalf("over the cap: %q", says)
	}
}

// A delete and a write that names the same custom theme, at once, never
// both land: either the write went first and the delete is refused, or the
// delete went first and the write finds nothing. So GET /themes never names
// a theme that is gone, and no run or pick is left behind for one. And two
// copies at once cannot pass the cap together.
func TestCustomThemeRaces(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	both := func(one, other func() int) (int, int) {
		var a, b int
		var wg sync.WaitGroup
		wg.Go(func() { a = one() })
		wg.Go(func() { b = other() })
		wg.Wait()
		return a, b
	}
	status := func(method, path string, body any) func() int {
		return func() int {
			resp := apitest.Do(t, parent, method, path, body)
			_ = resp.Body.Close()
			return resp.StatusCode
		}
	}
	for _, c := range []struct {
		name  string
		write func(key string) func() int
		undo  func(key string)
	}{
		{"showing it", func(key string) func() int {
			return status(http.MethodPut, "/api/v1/themes/shown", wire.ThemeShownInput{Theme: key})
		}, func(string) {
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/themes/shown", nil), http.StatusNoContent)
		}},
		{"giving it a run", func(key string) func() int {
			return status(http.MethodPut, "/api/v1/themes/"+key+"/run",
				wire.ThemeRun{Kind: "dates", From: &wire.MonthDay{Month: 1, Day: 1}, To: &wire.MonthDay{Month: 12, Day: 31}})
		}, func(key string) {
			// Stopping a run for one that is gone is a 404, and that is fine.
			_ = apitest.Do(t, parent, http.MethodDelete, "/api/v1/themes/"+key+"/run", nil).Body.Close()
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			for i := range 10 {
				resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/themes",
					wire.ThemeCopyInput{CopiedFrom: "everyday", Name: fmt.Sprintf("%s %d", c.name, i), Look: everydayLook()})
				apitest.WantStatus(t, resp, http.StatusCreated)
				list := apitest.Decode[wire.Themes](t, resp).Themes
				key := list[len(list)-1].Key
				deleted, wrote := both(status(http.MethodDelete, "/api/v1/themes/"+key, nil), c.write(key))
				if deleted == http.StatusNoContent && wrote == http.StatusOK {
					t.Fatalf("round %d: both the delete and the write landed", i)
				}
				if deleted != http.StatusNoContent && deleted != http.StatusConflict {
					t.Fatalf("round %d: the delete answered %d", i, deleted)
				}
				c.undo(key)
				if deleted == http.StatusConflict {
					apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/themes/"+key, nil), http.StatusNoContent)
				}
			}
		})
	}

	t.Run("two copies at the cap", func(t *testing.T) {
		for i := range 11 {
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, "/api/v1/themes",
				wire.ThemeCopyInput{CopiedFrom: "everyday", Name: fmt.Sprintf("Kept %d", i), Look: everydayLook()}), http.StatusCreated)
		}
		copyAs := func(name string) func() int {
			return status(http.MethodPost, "/api/v1/themes", wire.ThemeCopyInput{CopiedFrom: "everyday", Name: name, Look: everydayLook()})
		}
		a, b := both(copyAs("Twelfth"), copyAs("Thirteenth"))
		if got := []int{min(a, b), max(a, b)}; !slices.Equal(got, []int{http.StatusCreated, http.StatusConflict}) {
			t.Fatalf("two copies at eleven: %d and %d, want one 201 and one 409", a, b)
		}
		resp := apitest.Do(t, ts.AsDevice(t), http.MethodGet, "/api/v1/themes", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		if got := len(apitest.Decode[wire.Themes](t, resp).Themes); got != 7+12 {
			t.Fatalf("%d themes after the race, want the seven presets and 12", got)
		}
	})
}
