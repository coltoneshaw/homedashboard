package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/config"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/leader"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

var testNow = time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC)

// newApp assembles the app over a scratch database, as New does over a real
// one.
func newApp(t *testing.T, db *store.DB, clk clock.Clock) *App {
	t.Helper()
	cfg := config.Config{
		PublicURL:       "http://wall.test",
		ShutdownTimeout: 5 * time.Second,
		PinIdleTimeout:  5 * time.Minute,
		PinMaxAge:       30 * time.Minute,
	}
	return assemble(cfg, db, clk, "test", slog.New(slog.DiscardHandler))
}

// cli runs one host command and returns what it printed.
func cli(t *testing.T, a *App, stdin string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	c := CLI{Version: "test", Log: slog.New(slog.DiscardHandler), In: strings.NewReader(stdin), Out: &out}
	positional, flags, err := splitArgs(args)
	if err != nil {
		return "", err
	}
	err = c.run(t.Context(), a, positional, flags)
	return out.String(), err
}

var enrollLink = regexp.MustCompile(`http://wall\.test/enroll#(\S+)`)

// browser is a cookie jar and a server, enough to walk the enroll flow.
type browser struct {
	t       *testing.T
	url     string
	client  *http.Client
	cookies map[string]string
}

func (b *browser) do(method, path string, body any) *http.Response {
	b.t.Helper()
	var r io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			b.t.Fatal(err)
		}
		r = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(b.t.Context(), method, b.url+path, r)
	if err != nil {
		b.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for name, value := range b.cookies {
		req.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	resp, err := b.client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	b.t.Cleanup(func() { _ = resp.Body.Close() })
	for _, c := range resp.Cookies() {
		b.cookies[c.Name] = c.Value
	}
	return resp
}

// The whole way in, from nothing: no sample data, no seed. Two commands on
// the host, then a browser reaches Admin.
func TestAnEmptyDatabaseReachesAdminWithTwoCommands(t *testing.T) {
	t.Parallel()
	a := newApp(t, storetest.OpenAt(t, clock.Fixed(testNow)), clock.Fixed(testNow))
	srv := httptest.NewServer(a.Handler())
	t.Cleanup(srv.Close)
	b := &browser{t: t, url: srv.URL, client: srv.Client(), cookies: map[string]string{}}

	// Nothing is set up: the API says so.
	if resp := b.do(http.MethodGet, "/api/v1/people/details", nil); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("before anything: status %d, want 401", resp.StatusCode)
	}

	// homedashboard parent add Dana --pin 2468
	out, err := cli(t, a, "", "parent", "add", "Dana", "--pin", "2468")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Added Dana as a parent") {
		t.Fatalf("parent add printed %q", out)
	}
	// homedashboard device add "Hall tablet" --kind browser
	out, err = cli(t, a, "", "device", "add", "Hall", "tablet", "--kind", "browser")
	if err != nil {
		t.Fatal(err)
	}
	link := enrollLink.FindStringSubmatch(out)
	if link == nil || !strings.Contains(out, `Added the browser device "Hall tablet"`) {
		t.Fatalf("device add printed %q", out)
	}

	// The browser opens the link: the page posts the token from the fragment.
	if resp := b.do(http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: link[1]}); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("enrolling: status %d", resp.StatusCode)
	}
	// Enrolled, but nobody is signed in yet.
	if resp := b.do(http.MethodGet, "/api/v1/people/details", nil); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("enrolled but not signed in: status %d, want 403", resp.StatusCode)
	}
	// The PIN pad lists the household.
	resp := b.do(http.MethodGet, "/api/v1/people", nil)
	var people wire.PersonList
	if err := json.NewDecoder(resp.Body).Decode(&people); err != nil {
		t.Fatal(err)
	}
	if len(people.People) != 1 || people.People[0].Name != "Dana" || !people.People[0].HasPin || people.People[0].Role != "parent" {
		t.Fatalf("people: %+v", people.People)
	}
	if resp := b.do(http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: "2468"}); resp.StatusCode != http.StatusOK {
		t.Fatalf("the PIN: status %d", resp.StatusCode)
	}

	// Admin.
	resp = b.do(http.MethodGet, "/api/v1/people/details", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /people/details as the first parent: status %d", resp.StatusCode)
	}
	var details wire.PersonDetailList
	if err := json.NewDecoder(resp.Body).Decode(&details); err != nil {
		t.Fatal(err)
	}
	if len(details.People) != 1 || details.People[0].Name != "Dana" || details.People[0].Initial != "D" || !details.People[0].Active {
		t.Fatalf("details: %+v", details.People)
	}
}

// TestParentAddTakesAFreeColor: a parent added from the host gets the first
// color nobody holds, on a database that already has people.
func TestParentAddTakesAFreeColor(t *testing.T) {
	t.Parallel()
	colors := []string{"#9ec9ff", "#ffb3d4", "#9be7b8", "#cbb8ff", "#9fe0e8", "#cfe89b", "#e3cfb4", "#b9c4d6"}
	for _, tc := range []struct {
		name string
		// held are the colors already taken, by index into colors.
		held []int
		// want is the index of the color the new parent gets; -1 refuses.
		want int
	}{
		{"an empty household", nil, 0},
		{"four people", []int{0, 1, 2, 3}, 4},
		{"a gap in the middle", []int{0, 2, 3}, 1},
		{"the last one free", []int{0, 1, 2, 3, 4, 5, 6}, 7},
		{"all eight taken", []int{0, 1, 2, 3, 4, 5, 6, 7}, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newApp(t, storetest.Open(t), clock.System())
			for i, held := range tc.held {
				if _, err := a.DB.PersonCreate(t.Context(), store.PersonParams{
					Name: fmt.Sprintf("Person %d", i), Initial: "P", Color: colors[held], Role: "kid", Active: true,
				}); err != nil {
					t.Fatal(err)
				}
			}
			_, err := cli(t, a, "", "parent", "add", "Zed", "--pin", "2468")
			if tc.want < 0 {
				if err == nil || err.Error() != "All eight colors are taken. Remove a person or change a color first." {
					t.Fatalf("with every color taken: %v", err)
				}
				if _, err := a.DB.PersonByName(t.Context(), "Zed"); !errors.Is(err, store.ErrNotFound) {
					t.Fatalf("a refused add still made a parent: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			zed, err := a.DB.PersonByName(t.Context(), "Zed")
			if err != nil || zed.Color != colors[tc.want] {
				t.Fatalf("Zed: %+v %v, want %s", zed, err, colors[tc.want])
			}
		})
	}
}

// TestParentAddsAtOnceGetDifferentColors: adds that run together may pick the
// same free color; the one refused for it looks again, so everybody is made,
// each with a color of their own, and nobody is told a name is taken.
func TestParentAddsAtOnceGetDifferentColors(t *testing.T) {
	t.Parallel()
	a := newApp(t, storetest.Open(t), clock.System())
	const adds = 6
	errs := make(chan error, adds)
	for i := range adds {
		go func() {
			_, err := cli(t, a, "", "parent", "add", fmt.Sprintf("Parent %d", i), "--pin", fmt.Sprintf("24%02d", 10+i))
			errs <- err
		}()
	}
	for range adds {
		if err := <-errs; err != nil {
			t.Fatalf("a parent add at the same time as others: %v", err)
		}
	}
	people, err := a.DB.PeopleList(t.Context(), false)
	if err != nil || len(people) != adds {
		t.Fatalf("people: %d %v, want %d", len(people), err, adds)
	}
	seen := map[string]bool{}
	for i := range people {
		if seen[people[i].Color] {
			t.Fatalf("two people hold %s", people[i].Color)
		}
		seen[people[i].Color] = true
	}
}

func TestParentAddAsksForThePINWhenNotGiven(t *testing.T) {
	t.Parallel()
	a := newApp(t, storetest.Open(t), clock.System())
	out, err := cli(t, a, "13579\n", "parent", "add", "Sam")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "PIN (4 to 8 digits): ") || strings.Contains(out, "13579") {
		t.Fatalf("printed %q", out)
	}
	sam, err := a.DB.PersonByName(t.Context(), "Sam")
	if err != nil || !sam.HasPin() || sam.Role != "parent" {
		t.Fatalf("Sam: %+v %v", sam, err)
	}

	// A PIN typed without a newline at the end still counts; nothing typed,
	// or not a PIN, does not, and nobody is created.
	if _, err := cli(t, a, "2468", "parent", "add", "Robin"); err != nil {
		t.Fatalf("a PIN with no newline: %v", err)
	}
	for _, stdin := range []string{"", "\n", "12\n", "abcd\n"} {
		if _, err := cli(t, a, stdin, "parent", "add", "Nope"); err == nil {
			t.Errorf("stdin %q was accepted as a PIN", stdin)
		}
	}
	if _, err := a.DB.PersonByName(t.Context(), "Nope"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a refused PIN still created the parent: %v", err)
	}

	// A name that is taken.
	if _, err := cli(t, a, "", "parent", "add", "Sam", "--pin", "1234"); err == nil || !strings.Contains(err.Error(), `already someone called "Sam"`) {
		t.Fatalf("a taken name: %v", err)
	}
}

func TestPinResetFromTheHost(t *testing.T) {
	t.Parallel()
	a := newApp(t, storetest.Open(t), clock.System())
	ctx := t.Context()
	if _, err := cli(t, a, "", "parent", "add", "Dana", "--pin", "2468"); err != nil {
		t.Fatal(err)
	}
	dana, _ := a.DB.PersonByName(ctx, "Dana")
	device, _, err := a.Auth.DeviceAdd(ctx, store.DeviceParams{Name: "Wall", Kind: "wall"})
	if err != nil {
		t.Fatal(err)
	}
	// Dana forgets her PIN and locks herself out; she is also still signed in
	// on another screen.
	token, _, err := a.Auth.OpenPinSession(ctx, device.ID, dana.ID)
	if err != nil {
		t.Fatal(err)
	}
	phone, _, _ := a.Auth.DeviceAdd(ctx, store.DeviceParams{Name: "Phone", Kind: "browser"})
	for range 5 {
		_, _, _ = a.Auth.StartPIN(ctx, phone.ID, "0000", false)
	}

	out, err := cli(t, a, "", "pin", "reset", "Dana", "--pin=1357")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Dana has a new PIN") {
		t.Fatalf("printed %q", out)
	}
	// The new PIN works at once, on the phone that was locked; the old one
	// does not; the old session is over.
	if _, _, err := a.Auth.StartPIN(ctx, phone.ID, "1357", false); err != nil {
		t.Fatalf("the new PIN on the locked phone: %v", err)
	}
	if _, _, err := a.Auth.StartPIN(ctx, device.ID, "2468", false); err == nil {
		t.Fatal("the old PIN still works")
	}
	sess, err := a.DB.PinSessionByTokenHash(ctx, hashOf(token))
	if err != nil || sess.EndedAt == nil {
		t.Fatalf("the session from before the reset is still open: %+v %v", sess, err)
	}

	if _, err := cli(t, a, "", "pin", "reset", "Nobody", "--pin", "1357"); err == nil || !strings.Contains(err.Error(), `nobody called "Nobody"`) {
		t.Fatalf("resetting nobody: %v", err)
	}
	if _, err := cli(t, a, "", "pin", "reset", "Dana", "--pin", "12"); err == nil {
		t.Fatal("a short PIN was accepted")
	}
}

func TestDeviceAdd(t *testing.T) {
	t.Parallel()
	a := newApp(t, storetest.Open(t), clock.System())
	out, err := cli(t, a, "", "device", "add", "--kind", "wall", "Living room wall")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `Added the wall device "Living room wall"`) || enrollLink.FindString(out) == "" {
		t.Fatalf("printed %q", out)
	}
	// The link is a line of its own with nothing before or after it, so it
	// survives a terminal, a copy and a paste; the words say it works once.
	var own []string
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "/enroll#") {
			own = append(own, line)
		}
	}
	if len(own) != 1 || own[0] != strings.TrimSpace(own[0]) || !enrollLink.MatchString(own[0]) || enrollLink.FindString(own[0]) != own[0] {
		t.Fatalf("the link is not alone on its line: %q", own)
	}
	if !strings.Contains(out, "works once and lapses in an hour") {
		t.Fatalf("printed %q, which does not say when the link lapses", out)
	}
	// The default kind is the wall.
	if _, err := cli(t, a, "", "device", "add", "Kitchen"); err != nil {
		t.Fatal(err)
	}
	devices, _ := a.DB.DeviceList(t.Context())
	if len(devices) != 2 || devices[0].Kind != "wall" || devices[1].Kind != "wall" {
		t.Fatalf("devices: %+v", devices)
	}

	if _, err := cli(t, a, "", "device", "add", "Kitchen"); err == nil || !strings.Contains(err.Error(), `already a device called "Kitchen"`) {
		t.Fatalf("a taken name: %v", err)
	}
	if _, err := cli(t, a, "", "device", "add", "Fridge", "--kind", "fridge"); !errors.Is(err, errUsage) {
		t.Fatalf("an unknown kind: %v", err)
	}
	if _, err := cli(t, a, "", "device", "add", "Fridge", "--color", "red"); !errors.Is(err, errUsage) {
		t.Fatalf("an unknown flag: %v", err)
	}
}

func TestSeedCommand(t *testing.T) {
	t.Parallel()
	a := newApp(t, storetest.OpenAt(t, clock.Fixed(testNow)), clock.Fixed(testNow))
	out, err := cli(t, a, "", "seed")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Seeded the sample family", "http://wall.test/enroll#hde_", "Alex  1234", "Jo  4321", "Fi  2580", "Wren  1357", "Living room wall"} {
		if !strings.Contains(out, want) {
			t.Errorf("seed printed %q, which lacks %q", out, want)
		}
	}
	// Twice: refused, with the way on.
	if _, err := cli(t, a, "", "seed"); err == nil || !strings.Contains(err.Error(), "--reset") {
		t.Fatalf("a second seed: %v", err)
	}
	name, err := a.DB.DatabaseName(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// A reset names the database it empties, exactly.
	for _, args := range [][]string{
		{"seed", "--reset"}, {"seed", "--reset", "--database", "homedashboard"}, {"seed", "--reset", "--database=" + name + " "},
	} {
		if _, err := cli(t, a, "", args...); !errors.Is(err, seed.ErrResetUnnamed) || !strings.Contains(err.Error(), "--database "+name) {
			t.Fatalf("%v: %v", args, err)
		}
	}
	if _, err := cli(t, a, "", "seed", "--database", name); !errors.Is(err, errUsage) {
		t.Fatalf("--database without --reset: %v", err)
	}
	if _, err := cli(t, a, "", "seed", "--reset", "--database", name, "--theme", "everyday"); err != nil {
		t.Fatalf("seed --reset: %v", err)
	}
	if n, _ := a.DB.PeopleCount(t.Context()); n != 4 {
		t.Fatalf("%d people after a reset, want 4", n)
	}
	if _, err := cli(t, a, "", "seed", "--rest"); !errors.Is(err, errUsage) {
		t.Fatalf("a misspelt flag: %v", err)
	}
}

// A seeded kid taps their face, enters their sample PIN and is answered by
// their Money page, not refused. No budget is connected, so it is empty.
func TestASeededKidOpensTheirMoneyPage(t *testing.T) {
	t.Parallel()
	a := newApp(t, storetest.OpenAt(t, clock.Fixed(testNow)), clock.Fixed(testNow))
	out, err := cli(t, a, "", "seed")
	if err != nil {
		t.Fatal(err)
	}
	link := enrollLink.FindStringSubmatch(out)
	if link == nil {
		t.Fatalf("seed printed %q", out)
	}
	srv := httptest.NewServer(a.Handler())
	t.Cleanup(srv.Close)
	b := &browser{t: t, url: srv.URL, client: srv.Client(), cookies: map[string]string{}}
	if resp := b.do(http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: link[1]}); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("enrolling: status %d", resp.StatusCode)
	}
	if resp := b.do(http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: "2580"}); resp.StatusCode != http.StatusOK {
		t.Fatalf("Fi's PIN: status %d", resp.StatusCode)
	}
	resp := b.do(http.MethodGet, "/api/v1/money/kid", nil)
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /money/kid as Fi: status %d: %s", resp.StatusCode, body)
	}
	t.Logf("Fi's Money page on a fresh seed: %s", body)
}

// seed --reset builds the schema itself, so it works on a database nobody
// has migrated; every other command says to migrate first.
func TestCommandsOnAnUnmigratedDatabase(t *testing.T) {
	t.Parallel()
	a := newApp(t, storetest.OpenUnmigrated(t), clock.System())
	for _, args := range [][]string{
		{"seed"}, {"parent", "add", "Dana", "--pin", "2468"}, {"device", "add", "Wall"}, {"pin", "reset", "Dana", "--pin", "2468"}, {"away", "off"},
	} {
		if _, err := cli(t, a, "", args...); err == nil || !strings.Contains(err.Error(), "unapplied migrations") {
			t.Errorf("%v on an unmigrated database: %v", args, err)
		}
	}
	name, err := a.DB.DatabaseName(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cli(t, a, "", "seed", "--reset"); !errors.Is(err, seed.ErrResetUnnamed) || !strings.Contains(err.Error(), "which holds 0 people") {
		t.Fatalf("seed --reset without a name on an unmigrated database: %v", err)
	}
	if _, err := cli(t, a, "", "seed", "--reset", "--database", name); err != nil {
		t.Fatalf("seed --reset on an unmigrated database: %v", err)
	}
	if n, _ := a.DB.PeopleCount(t.Context()); n != 4 {
		t.Fatalf("%d people, want 4", n)
	}
}

func TestCommandLine(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		{"seed"}, {"device", "add", "x"}, {"parent", "add", "x"}, {"pin", "reset", "x"}, {"seed", "--reset"}, {"away", "off"},
	} {
		if !Handles(args) {
			t.Errorf("Handles(%v) = false", args)
		}
	}
	for _, args := range [][]string{nil, {}, {"serve"}, {"healthcheck"}, {"version"}, {"--reset"}} {
		if Handles(args) {
			t.Errorf("Handles(%v) = true", args)
		}
	}

	positional, flags, err := splitArgs([]string{"device", "--kind=browser", "add", "Hall", "tablet", "--reset"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(positional, " ") != "device add Hall tablet" || flags["kind"] != "browser" || flags["reset"] != "true" || len(flags) != 2 {
		t.Fatalf("got %v %v", positional, flags)
	}
	for _, args := range [][]string{{"parent", "add", "x", "--pin"}, {"seed", "--reset=yes"}} {
		if _, _, err := splitArgs(args); !errors.Is(err, errUsage) {
			t.Errorf("splitArgs(%v): %v", args, err)
		}
	}

	// Commands that are not commands never reach the database.
	a := &App{}
	for _, args := range [][]string{
		{"device"},
		{"device", "add"},
		{"device", "remove", "x"},
		{"parent", "add"},
		{"pin", "reset"},
		{"pin", "show", "x"},
		{"seed", "everything"},
		{"away"},
		{"away", "on"},
		{"away", "off", "now"},
		{"device", "off"},
		{},
	} {
		if _, err := cli(t, a, "", args...); !errors.Is(err, errUsage) || !strings.Contains(err.Error(), "homedashboard seed") {
			t.Errorf("%v: %v", args, err)
		}
	}
	// And the real entry point refuses them before reading any configuration.
	c := CLI{Out: io.Discard, In: strings.NewReader("")}
	if err := c.Run(t.Context(), []string{"device", "add"}); !errors.Is(err, errUsage) {
		t.Fatalf("Run: %v", err)
	}
}

func TestEnsureSchema(t *testing.T) {
	t.Parallel()
	// Migrated: fine either way.
	a := newApp(t, storetest.Open(t), clock.System())
	if err := a.EnsureSchema(t.Context()); err != nil {
		t.Fatal(err)
	}

	// Not migrated: refused by name, unless told to migrate on start.
	a = newApp(t, storetest.OpenUnmigrated(t), clock.System())
	err := a.EnsureSchema(t.Context())
	if err == nil || !strings.Contains(err.Error(), "make migrate") {
		t.Fatalf("an unmigrated database: %v", err)
	}
	a.Config.MigrateOnStart = true
	if err := a.EnsureSchema(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := a.DB.SettingsGet(t.Context()); err != nil {
		t.Fatalf("after migrating on start: %v", err)
	}
}

// A schema newer than the binary refuses in both modes and names both versions;
// the same version starts.
func TestEnsureSchemaRefusesNewer(t *testing.T) {
	t.Parallel()
	for _, migrate := range []bool{false, true} {
		t.Run(fmt.Sprintf("migrate_on_start=%v", migrate), func(t *testing.T) {
			t.Parallel()
			db, address := storetest.OpenWithURL(t)
			a := newApp(t, db, clock.System())
			a.Config.MigrateOnStart = migrate
			if err := a.EnsureSchema(t.Context()); err != nil {
				t.Fatalf("same version: %v", err)
			}
			storetest.PretendNewerSchema(t, address, 99999)
			err := a.EnsureSchema(t.Context())
			if !errors.Is(err, store.ErrSchemaAhead) {
				t.Fatalf("newer schema: %v", err)
			}
			for _, want := range []string{"99999", "newer image", "migrate down"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("message %q lacks %q", err, want)
				}
			}
		})
	}
}

// Run serves, runs the jobs, and stops cleanly when told to, even with an
// event stream open.
func TestRunServesAndShutsDown(t *testing.T) {
	t.Parallel()
	a := newApp(t, storetest.OpenAt(t, clock.Fixed(testNow)), clock.Fixed(testNow))
	a.DrainDelay = 50 * time.Millisecond
	_, code, err := a.Auth.DeviceAdd(t.Context(), store.DeviceParams{Name: "Wall", Kind: "wall"})
	if err != nil {
		t.Fatal(err)
	}
	_, token, err := a.Auth.EnrollDevice(t.Context(), code, false)
	if err != nil {
		t.Fatal(err)
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx, ln, "test") }()
	base := "http://" + ln.Addr().String()

	hc := &http.Client{Transport: &http.Transport{}}
	t.Cleanup(hc.CloseIdleConnections)
	get := func(path string) *http.Response {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+path, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(&http.Cookie{Name: "hd_device", Value: token})
		resp, err := hc.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = resp.Body.Close() })
		return resp
	}
	if resp := get("/healthz"); resp.StatusCode != http.StatusOK {
		t.Fatalf("/healthz: status %d", resp.StatusCode)
	}
	if resp := get("/api/v1/todos"); resp.StatusCode != http.StatusOK {
		t.Fatalf("/api/v1/todos: status %d", resp.StatusCode)
	}

	// An open stream must not hold the shutdown.
	events := get("/api/v1/events")
	buf := make([]byte, 64)
	if n, err := events.Body.Read(buf); err != nil || !strings.Contains(string(buf[:n]), "hello") {
		t.Fatalf("the stream's first bytes: %q %v", buf[:n], err)
	}

	if got := events.Header.Get("X-Accel-Buffering"); got != "no" {
		t.Errorf("X-Accel-Buffering on /events = %q, want no", got)
	}

	// The day job ran at start: its state is there.
	deadline := clock.System().Now().Add(5 * time.Second)
	for {
		if _, err := a.DB.WorkerStateGet(t.Context(), "day.changed"); err == nil {
			break
		}
		if clock.System().Now().After(deadline) {
			t.Fatal("the day job never ran")
		}
		time.Sleep(10 * time.Millisecond)
	}

	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v after a clean stop", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return within 5 seconds of being told to stop")
	}
	if resp, err := hc.Get(base + "/healthz"); err == nil {
		_ = resp.Body.Close()
		t.Fatal("the server is still listening after Run returned")
	}
}

// On a stop, readiness answers 503 and the listener stays open for the drain,
// liveness stays 200, and only then does the listener close. It waits in real
// time: the test ends the drain itself, so no load can end it early.
func TestRunDrainsBeforeItClosesTheListener(t *testing.T) {
	t.Parallel()
	a := newApp(t, storetest.OpenAt(t, clock.Fixed(testNow)), clock.Fixed(testNow))
	endDrain := make(chan time.Time)
	a.drainWait = func(time.Duration) <-chan time.Time { return endDrain }
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx, ln, "test") }()
	base := "http://" + ln.Addr().String()

	// One connection per request: a kept-alive connection the client opened
	// and never used would make Shutdown wait out its five second grace.
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	status := func(path string) (int, error) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+path, http.NoBody)
		if err != nil {
			return 0, err
		}
		resp, err := client.Do(req)
		if err != nil {
			return 0, err
		}
		_ = resp.Body.Close()
		return resp.StatusCode, nil
	}
	if code, err := status("/api/v1/health"); err != nil || code != http.StatusOK {
		t.Fatalf("health before the stop: %d %v", code, err)
	}

	stop()
	// Readiness flips; the listener is still up.
	deadline := time.Now().Add(5 * time.Second)
	for {
		code, err := status("/api/v1/health")
		if err != nil {
			t.Fatalf("the listener closed before readiness answered 503: %v", err)
		}
		if code == http.StatusServiceUnavailable {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("readiness never answered 503 after the stop")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if code, err := status("/healthz"); err != nil || code != http.StatusOK {
		t.Fatalf("liveness during the drain: %d %v", code, err)
	}
	if code, err := status("/api/v1/health"); err != nil || code != http.StatusServiceUnavailable {
		t.Fatalf("readiness during the drain: %d %v", code, err)
	}
	close(endDrain)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after the drain")
	}
	if _, err := status("/healthz"); err == nil {
		t.Fatal("the listener is still open after Run returned")
	}
}

// A request in flight when the stop comes is not canceled: it commits and
// answers. The event streams end as soon as the drain is over, without
// waiting for it, and Run returns once the request has finished.
func TestRunLetsARequestInFlightFinish(t *testing.T) {
	t.Parallel()
	a := newApp(t, storetest.OpenAt(t, clock.Fixed(testNow)), clock.Fixed(testNow))
	endDrain, draining := make(chan time.Time), make(chan struct{})
	a.drainWait = func(time.Duration) <-chan time.Time {
		close(draining)
		return endDrain
	}
	started := make(chan struct{})
	release := make(chan struct{})
	a.wrap = func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/slow" {
				next.ServeHTTP(w, r)
				return
			}
			close(started)
			<-release
			if err := r.Context().Err(); err != nil {
				http.Error(w, "canceled: "+err.Error(), http.StatusInternalServerError)
				return
			}
			if err := a.DB.Ping(r.Context()); err != nil {
				http.Error(w, "write failed: "+err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	}
	_, code, err := a.Auth.DeviceAdd(t.Context(), store.DeviceParams{Name: "Wall", Kind: "wall"})
	if err != nil {
		t.Fatal(err)
	}
	_, token, err := a.Auth.EnrollDevice(t.Context(), code, false)
	if err != nil {
		t.Fatal(err)
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx, ln, "test") }()
	base := "http://" + ln.Addr().String()
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

	slow := make(chan int, 1)
	go func() {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, base+"/slow", http.NoBody)
		if err != nil {
			slow <- -1
			return
		}
		resp, err := client.Do(req)
		if err != nil {
			slow <- -1
			return
		}
		_ = resp.Body.Close()
		slow <- resp.StatusCode
	}()
	<-started

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+"/api/v1/events", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(&http.Cookie{Name: "hd_device", Value: token})
	events, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = events.Body.Close() })
	buf := make([]byte, 64)
	if n, err := events.Body.Read(buf); err != nil || !strings.Contains(string(buf[:n]), "hello") {
		t.Fatalf("the stream's first bytes: %q %v", buf[:n], err)
	}

	stop()
	// During the drain the stream is still open. Wait until the drain has
	// begun, so the short wait below is a look at a drain that is held, not
	// at a stop that has not been noticed yet.
	<-draining
	streamEnded := make(chan struct{})
	go func() {
		_, _ = io.Copy(io.Discard, events.Body)
		close(streamEnded)
	}()
	select {
	case <-streamEnded:
		t.Fatal("the stream ended during the drain")
	case <-time.After(50 * time.Millisecond):
	}
	close(endDrain)
	select {
	case <-streamEnded:
	case <-time.After(5 * time.Second):
		t.Fatal("the stream did not end after the drain")
	}
	select {
	case err := <-done:
		t.Fatalf("Run returned %v with a request still in flight", err)
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	if got := <-slow; got != http.StatusNoContent {
		t.Fatalf("the request in flight answered %d, want 204", got)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after the request finished")
	}
}

func TestNewRefusesADatabaseItCannotUse(t *testing.T) {
	t.Parallel()
	const password = "s3cret-pass"
	_, err := New(t.Context(), config.Config{
		DatabaseURL: "postgres://user:" + password + "@db:5432/%zz", ClockFixed: testNow,
	}, "test", nil)
	if err == nil {
		t.Fatal("New accepted a DSN that does not parse")
	}
	// The DSN carries the password; it must not come back in the error.
	if strings.Contains(err.Error(), password) {
		t.Fatalf("the password leaked into the error: %v", err)
	}
}

func hashOf(token string) string { return auth.HashToken(token) }

// A start with MOCK_YNAB_URL set is refused over a database that holds a YNAB
// connection that was not made against the stand-in, before any call goes
// out. A stand-in's own connection, another system's, or none, is fine, and
// so is a start without the variable. Each row goes through New.
func TestMockYNABStartOverWhatTheDatabaseHolds(t *testing.T) {
	t.Parallel()
	const token = "sealed-token-value"
	for _, tc := range []struct {
		name    string
		mock    string
		holds   string // the integration of the connection kept, "" for none
		standIn bool
		refused bool
	}{
		{"stand-in set, nothing connected", "http://127.0.0.1:8590", "", false, false},
		{"stand-in set, another system", "http://127.0.0.1:8590", "google_calendar", false, false},
		{"stand-in set, a real YNAB connection", "http://127.0.0.1:8590", "ynab", false, true},
		{"stand-in set, the stand-in's own connection", "http://127.0.0.1:8590", "ynab", true, false},
		{"unset, a real YNAB connection", "", "ynab", false, false},
		{"unset, the stand-in's connection", "", "ynab", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db, address := storetest.OpenWithURL(t)
			if tc.holds != "" {
				parent, err := db.PersonCreate(t.Context(), store.PersonParams{Name: "Alex", Initial: "A", Color: "#7b5cd6", Role: "parent"})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := db.IntegrationAccountSave(t.Context(), tc.holds, parent.ID, token, "read-only", tc.standIn); err != nil {
					t.Fatal(err)
				}
			}
			a, err := New(t.Context(), config.Config{DatabaseURL: address, MockYNABURL: tc.mock, PublicURL: "http://wall.test"}, "test", nil)
			if err == nil {
				a.Close()
			}
			if tc.refused {
				if err == nil || !strings.Contains(err.Error(), "MOCK_YNAB_URL") || strings.Contains(err.Error(), token) {
					t.Fatalf("start was not refused, or the error is wrong: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("start was refused: %v", err)
			}
		})
	}
}

// A first start with the stand-ins set and MIGRATE_ON_START has no table to
// read yet: New does not fail on it (the staging build crash-looped), and the
// check is made again by Serve once the schema is current.
func TestStandInStartOnAnUnmigratedDatabase(t *testing.T) {
	t.Parallel()
	db := storetest.OpenUnmigrated(t)
	cfg := config.Config{MockYNABURL: "http://mock:8501", MockGoogleURL: "http://mock:8501"}
	if err := refuseRealConnections(t.Context(), cfg, db); err != nil {
		t.Fatalf("an unmigrated database was refused: %v", err)
	}
}

// New cannot ask while migrations are pending, so EnsureSchema asks once the
// schema is current: Serve and the commands never go on over a real
// connection with a stand-in's variable set.
func TestEnsureSchemaRefusesARealConnectionWithAStandIn(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		standIn bool
		refused bool
	}{
		{"a real connection", false, true},
		{"the stand-in's own", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db := storetest.Open(t)
			parent, err := db.PersonCreate(t.Context(), store.PersonParams{Name: "Alex", Initial: "A", Color: "#7b5cd6", Role: "parent"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.IntegrationAccountSave(t.Context(), "ynab", parent.ID, "sealed-token-value", "read-only", tc.standIn); err != nil {
				t.Fatal(err)
			}
			cfg := config.Config{MockYNABURL: "http://127.0.0.1:8590"}
			a := assemble(cfg, db, clock.System(), "test", slog.New(slog.DiscardHandler))
			err = a.EnsureSchema(t.Context())
			if tc.refused != (err != nil) || (err != nil && !strings.Contains(err.Error(), "MOCK_YNAB_URL")) {
				t.Fatalf("EnsureSchema = %v, refused want %v", err, tc.refused)
			}
		})
	}
}

// MOCK_PUBLIC_URL does nothing without a stand-in to send a browser to, and
// the start says so.
func TestMockPublicURLAloneWarns(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		cfg  config.Config
		warn bool
	}{
		{"alone", config.Config{MockPublicURL: "http://127.0.0.1:8501"}, true},
		{"with YNAB", config.Config{MockPublicURL: "http://127.0.0.1:8501", MockYNABURL: "http://mock:8501"}, false},
		{"with Google", config.Config{MockPublicURL: "http://127.0.0.1:8501", MockGoogleURL: "http://mock:8501"}, false},
		{"unset", config.Config{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var out strings.Builder
			assemble(tc.cfg, storetest.Open(t), clock.System(), "test", slog.New(slog.NewTextHandler(&out, nil)))
			if got := strings.Contains(out.String(), "MOCK_PUBLIC_URL is set but"); got != tc.warn {
				t.Fatalf("warned = %v, want %v:\n%s", got, tc.warn, out.String())
			}
		})
	}
}

// With MOCK_YNAB_URL set, YNAB gets the made-up id and secret whatever the
// environment holds, so the real secret is never sent to the stand-in. Without
// it the environment's is used.
func TestMockYNABUsesMadeUpSecrets(t *testing.T) {
	t.Parallel()
	held := outside.SecretsOf(map[string]map[string]string{
		"ynab": {"CLIENT_ID": "real-id", "CLIENT_SECRET": "real-secret"}, "google_calendar": {"CLIENT_SECRET": "g-secret"},
	})
	for _, tc := range []struct {
		name, mock, id, secret string
	}{
		{"stand-in", "http://127.0.0.1:8590", "mock-id", "mock-secret"},
		{"real", "", "real-id", "real-secret"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := config.Config{PublicURL: "http://wall.test", MockYNABURL: tc.mock, Secrets: held}
			a := assemble(cfg, storetest.Open(t), clock.System(), "test", slog.New(slog.DiscardHandler))
			secrets := a.Modules.Deps().Secrets
			for name, want := range map[string]string{"CLIENT_ID": tc.id, "CLIENT_SECRET": tc.secret} {
				got, ok := secrets.Get("ynab", name)
				if !ok || got.Reveal() != want {
					t.Fatalf("ynab %s is not %q", name, want)
				}
			}
			if got, _ := secrets.Get("google_calendar", "CLIENT_SECRET"); got.Reveal() != "g-secret" {
				t.Fatal("another system's secret was changed")
			}
		})
	}
}

// MOCK_GOOGLE_URL is held to the same rules as MOCK_YNAB_URL: a start is
// refused over a real Google Calendar connection, and not over the stand-in's
// own, another system's, or none. Each system's variable looks at its own
// connections only.
func TestMockGoogleStartOverWhatTheDatabaseHolds(t *testing.T) {
	t.Parallel()
	const token = "sealed-token-value"
	for _, tc := range []struct {
		name          string
		google, ynab  string
		holds         string
		standIn       bool
		refusedByWhat string
	}{
		{"nothing connected", "http://127.0.0.1:8590", "", "", false, ""},
		{"another system", "http://127.0.0.1:8590", "", "ynab", false, ""},
		{"a real connection", "http://127.0.0.1:8590", "", "google_calendar", false, "MOCK_GOOGLE_URL"},
		{"the stand-in's own connection", "http://127.0.0.1:8590", "", "google_calendar", true, ""},
		{"unset, a real connection", "", "", "google_calendar", false, ""},
		{"unset, the stand-in's connection", "", "", "google_calendar", true, ""},
		{"only YNAB rerouted, a real Google connection", "", "http://127.0.0.1:8590", "google_calendar", false, ""},
		{"both rerouted, a real YNAB connection", "http://127.0.0.1:8590", "http://127.0.0.1:8590", "ynab", false, "MOCK_YNAB_URL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db, address := storetest.OpenWithURL(t)
			if tc.holds != "" {
				parent, err := db.PersonCreate(t.Context(), store.PersonParams{Name: "Alex", Initial: "A", Color: "#7b5cd6", Role: "parent"})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := db.IntegrationAccountSave(t.Context(), tc.holds, parent.ID, token, "read-only", tc.standIn); err != nil {
					t.Fatal(err)
				}
			}
			a, err := New(t.Context(), config.Config{DatabaseURL: address, MockGoogleURL: tc.google, MockYNABURL: tc.ynab, PublicURL: "http://wall.test"}, "test", nil)
			if err == nil {
				a.Close()
			}
			if tc.refusedByWhat != "" {
				if err == nil || !strings.Contains(err.Error(), tc.refusedByWhat) || strings.Contains(err.Error(), token) {
					t.Fatalf("start was not refused, or the error is wrong: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("start was refused: %v", err)
			}
		})
	}
}

// With MOCK_GOOGLE_URL set, Google Calendar gets the made-up id and secret
// whatever the environment holds, and its three addresses (and no other of
// Google's) lead to the stand-in, the sign-in address a browser is sent to
// included. Without it nothing is rerouted and the environment's is used.
func TestMockGoogleReroutesAndUsesMadeUpSecrets(t *testing.T) {
	t.Parallel()
	held := outside.SecretsOf(map[string]map[string]string{
		"google_calendar": {"CLIENT_ID": "real-id", "CLIENT_SECRET": "real-secret"}, "ynab": {"CLIENT_SECRET": "y-secret"},
	})
	const mock = "http://127.0.0.1:8590"
	for _, tc := range []struct {
		name, mock, id, secret string
		routes                 map[string]string
	}{
		{"stand-in", mock, "mock-google-id", "mock-google-secret", map[string]string{
			"https://accounts.google.com/o/oauth2/v2/auth?x=1":             mock + "/o/oauth2/v2/auth?x=1",
			"https://oauth2.googleapis.com/token":                          mock + "/token",
			"https://www.googleapis.com/calendar/v3/users/me/calendarList": mock + "/calendar/v3/users/me/calendarList",
			"https://www.googleapis.com/drive/v3/files":                    "https://www.googleapis.com/drive/v3/files",
			"https://api.ynab.com/v1/user":                                 "https://api.ynab.com/v1/user",
		}},
		{"real", "", "real-id", "real-secret", map[string]string{
			"https://oauth2.googleapis.com/token":                          "https://oauth2.googleapis.com/token",
			"https://www.googleapis.com/calendar/v3/users/me/calendarList": "https://www.googleapis.com/calendar/v3/users/me/calendarList",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := config.Config{PublicURL: "http://wall.test", MockGoogleURL: tc.mock, Secrets: held}
			a := assemble(cfg, storetest.Open(t), clock.System(), "test", slog.New(slog.DiscardHandler))
			deps := a.Modules.Deps()
			for name, want := range map[string]string{"CLIENT_ID": tc.id, "CLIENT_SECRET": tc.secret} {
				got, ok := deps.Secrets.Get("google_calendar", name)
				if !ok || got.Reveal() != want {
					t.Fatalf("google_calendar %s is not %q", name, want)
				}
			}
			if got, _ := deps.Secrets.Get("ynab", "CLIENT_SECRET"); got.Reveal() != "y-secret" {
				t.Fatal("another system's secret was changed")
			}
			for from, want := range tc.routes {
				if got := deps.Outside.Routed(from); got != want {
					t.Errorf("%s leads to %s, want %s", from, got, want)
				}
			}
		})
	}
}

func TestTheJobsNoticeIsRaisedForParentsAndClearedWhenTheCopyLeads(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	a := newApp(t, db, clock.Fixed(testNow))
	ctx := t.Context()
	up := func() int {
		list, err := db.NoticeList(ctx, store.ParentReader)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for i := range list {
			if list[i].Type == jobsNotice {
				n++
			}
		}
		return n
	}
	elsewhere, err := db.NoticeList(ctx, store.NoticeReader{})
	if err != nil || len(elsewhere) != 0 {
		t.Fatalf("a non-parent reads %d notices before, %v", len(elsewhere), err)
	}

	a.leaderChanged(ctx, leader.Trouble, errors.New("too many connections"))
	if up() != 1 {
		t.Fatal("trouble raised no notice for the parents")
	}
	if list, _ := db.NoticeList(ctx, store.NoticeReader{}); len(list) != 0 {
		t.Fatalf("a reader who is not a parent sees %d of them", len(list))
	}
	a.leaderChanged(ctx, leader.Lost, nil)
	if up() != 1 {
		t.Fatal("losing a connection took the notice down")
	}
	a.leaderChanged(ctx, leader.Leading, nil)
	if up() != 0 {
		t.Fatal("leading did not clear the notice")
	}
}

func TestTheBusNoticeIsRaisedForParentsAndClearedWhenTheCopyListensAgain(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	a := newApp(t, db, clock.Fixed(testNow))
	ctx := t.Context()
	up := func(reader store.NoticeReader) int {
		list, err := db.NoticeList(ctx, reader)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for i := range list {
			if list[i].Type == busNotice {
				n++
			}
		}
		return n
	}
	steps := []struct {
		name  string
		state events.State
		why   error
		// parents and others are how many of the notice each reader sees after.
		parents, others int
	}{
		{"trouble raises it for parents alone", events.Trouble, errors.New("connection lost"), 1, 0},
		{"trouble again keeps one", events.Trouble, errors.New("connection lost"), 1, 0},
		{"listening clears it", events.Listening, nil, 0, 0},
	}
	for _, s := range steps {
		a.busChanged(ctx, s.state, s.why)
		if got := up(store.ParentReader); got != s.parents {
			t.Fatalf("%s: a parent sees %d, want %d", s.name, got, s.parents)
		}
		if got := up(store.NoticeReader{}); got != s.others {
			t.Fatalf("%s: a reader who is not a parent sees %d, want %d", s.name, got, s.others)
		}
	}
}
