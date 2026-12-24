package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// fillDay taps wrong PINs on a screen, waiting out each short lock, until the
// wrong PIN that fills its day. It returns that answer's sentence.
func fillDay(t *testing.T, ts *testServer, c *apitest.Client, try func(*apitest.Client) *http.Response) string {
	t.Helper()
	for range 200 {
		resp := try(c)
		if resp.StatusCode == http.StatusTooManyRequests {
			seconds, err := strconv.Atoi(resp.Header.Get("Retry-After"))
			_ = resp.Body.Close()
			if err != nil || seconds <= 0 {
				t.Fatalf("a 429 with Retry-After %q", resp.Header.Get("Retry-After"))
			}
			ts.Clock.Advance(time.Duration(seconds) * time.Second)
			continue
		}
		got := apitest.WantProblem(t, resp, http.StatusUnauthorized)
		if strings.Contains(got, "on this screen") {
			return got
		}
	}
	t.Fatal("the day never filled")
	return ""
}

// logOf is the entries of one kind in Admin's log.
func logOf(t *testing.T, ts *testServer, kind string) []store.LogEntry {
	t.Helper()
	entries, err := ts.DB.LogEntries(t.Context(), store.LogFilter{Kind: kind, Limit: 50, Levels: allLevels})
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

// A screen that fills its day: it says how to get back in, the parents read
// it in Admin's log once, Admin's device list shows it locked, and a parent
// on another device unlocks it. Nobody else can, the locked screen included.
func TestAParentUnlocksAScreenFromAnotherDevice(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, _, fi := pinPeople(t, ts)
	wall := ts.AsDevice(t)
	registerProbe(ts)

	sentence := fillDay(t, ts, wall, func(c *apitest.Client) *http.Response {
		return pinSignIn(t, c, wrongPIN)
	})
	if !strings.HasPrefix(sentence, "Too many wrong PINs on this screen. Try again after ") ||
		!strings.HasSuffix(sentence, ", or unlock it from Admin on another device.") {
		t.Fatalf("the day's sentence: %q", sentence)
	}

	// Locked: 429, the same sentence for any PIN, by any path.
	for name, try := range map[string]func() *http.Response{
		"a parent's PIN at sign-in": func() *http.Response { return pinSignIn(t, wall, alexPIN) },
		"a kid's PIN at sign-in":    func() *http.Response { return pinSignIn(t, wall, fiPIN) },
		"a parent's PIN in the header": func() *http.Response {
			return apitest.Do(t, withPIN(wall, alexPIN), http.MethodPost, "/api/v1/devices/"+itoa(wall.DeviceID)+"/pin-unlock", nil)
		},
	} {
		resp := try()
		if got := apitest.WantProblem(t, resp, http.StatusTooManyRequests); got != sentence {
			t.Errorf("%s: %q, want %q", name, got, sentence)
		}
		if resp.Header.Get("Retry-After") == "" {
			t.Errorf("%s: no Retry-After", name)
		}
	}

	// Admin's log says it once: which screen and how many, and nothing more.
	full := logOf(t, ts, "pin_day_full")
	if len(full) != 1 || full[0].Subject != "Test device 1" || full[0].Title != "Test device 1: 20 wrong PINs in a day" {
		t.Fatalf("the day's log line: %+v", full)
	}
	if text := mustJSON(t, full[0]); strings.Contains(text, wrongPIN) || strings.Contains(text, alexPIN) ||
		strings.Contains(text, "Alex") || strings.Contains(text, "Fi") {
		t.Fatalf("the log line says too much: %s", text)
	}

	// Admin's list shows it locked.
	parent := ts.AsParent(t)
	list := apitest.Decode[wire.DeviceList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/devices", nil))
	locked := 0
	for _, d := range list.Devices {
		if d.PinLockedUntil != nil {
			locked++
			if d.ID != wall.DeviceID || !d.PinLockedUntil.After(ts.Clock.Now()) {
				t.Errorf("locked: %+v", d)
			}
		}
	}
	if locked != 1 {
		t.Fatalf("%d screens show locked, want 1", locked)
	}

	unlock := func(c *apitest.Client, id int64) *http.Response {
		return apitest.Do(t, c, http.MethodPost, "/api/v1/devices/"+itoa(id)+"/pin-unlock", nil)
	}
	// Nobody but a parent: a kid on another screen, the locked wall itself.
	apitest.WantStatus(t, unlock(ts.AsPerson(t, fi.ID), wall.DeviceID), http.StatusForbidden)
	apitest.WantStatus(t, unlock(wall, wall.DeviceID), http.StatusForbidden)
	apitest.WantStatus(t, unlock(parent, 999999), http.StatusNotFound)
	if got := logOf(t, ts, "pin_unlocked"); len(got) != 0 {
		t.Fatalf("an unlock was recorded before one happened: %+v", got)
	}

	// A parent on another device: it takes PINs again, and it is recorded.
	got := apitest.Decode[wire.Device](t, unlock(parent, wall.DeviceID))
	if got.ID != wall.DeviceID || got.PinLockedUntil != nil {
		t.Fatalf("the unlocked device: %+v", got)
	}
	apitest.WantStatus(t, pinSignIn(t, wall, alexPIN), http.StatusOK)
	unlocked := logOf(t, ts, "pin_unlocked")
	if len(unlocked) != 1 || unlocked[0].Title != "Alex unlocked PIN sign-in on Test device 1" ||
		unlocked[0].ActorPersonID == nil || *unlocked[0].ActorPersonID != alex.ID {
		t.Fatalf("the unlock's log line: %+v", unlocked)
	}

	// The next fill tells the parents again, and each unlock is recorded.
	fillDay(t, ts, wall, func(c *apitest.Client) *http.Response {
		return apitest.Do(t, withPIN(c, wrongPIN), http.MethodPost, "/api/v1/pin-probe", nil)
	})
	if got := logOf(t, ts, "pin_day_full"); len(got) != 2 {
		t.Fatalf("%d day lines after a second fill, want 2", len(got))
	}
	// The first parent's session idled out while the day filled.
	apitest.WantStatus(t, unlock(ts.AsParent(t), wall.DeviceID), http.StatusOK)
	if got := logOf(t, ts, "pin_unlocked"); len(got) != 2 {
		t.Fatalf("%d unlock lines after two unlocks, want 2", len(got))
	}
}

// The attack through the header: a kid signed in on the wall guesses a
// parent's PIN on writes, four at a time, signing in as themselves between.
// The day's cap stops it at 20 counted wrong PINs.
func TestTheHeaderAttackStopsAtTheDayCap(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	pinPeople(t, ts)
	registerProbe(ts)
	wall := ts.AsDevice(t)
	wrong, refused := 0, 0
	for range 200 {
		for range 4 {
			resp := apitest.Do(t, withPIN(wall, wrongPIN), http.MethodPost, "/api/v1/pin-probe", nil)
			switch resp.StatusCode {
			case http.StatusUnauthorized:
				wrong++
			case http.StatusTooManyRequests:
				refused++
			default:
				t.Fatalf("a wrong PIN in the header: %d", resp.StatusCode)
			}
			_ = resp.Body.Close()
			ts.Clock.Advance(30 * time.Second)
		}
		resp := apitest.Do(t, wall, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: fiPIN})
		if resp.StatusCode == http.StatusUnauthorized {
			t.Fatal("the kid's own PIN was counted as wrong")
		}
		_ = resp.Body.Close()
		ts.Clock.Advance(30 * time.Second)
	}
	if wrong != 20 || refused != 780 {
		t.Fatalf("%d wrong PINs counted and %d refused, want 20 and 780", wrong, refused)
	}
}

// The single answers about a screen carry the same lock the list does: an
// update and a rotation of a locked screen say when it opens, and an unlock
// says nothing, because it is open.
func TestEveryAnswerAboutAScreenCarriesItsPinLock(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	pinPeople(t, ts)
	registerProbe(ts)
	wall := ts.AsDevice(t)
	fillDay(t, ts, wall, func(c *apitest.Client) *http.Response {
		return apitest.Do(t, withPIN(c, wrongPIN), http.MethodPost, "/api/v1/pin-probe", nil)
	})
	parent := ts.AsParent(t)
	path := "/api/v1/devices/" + itoa(wall.DeviceID)
	input := wire.DeviceInput{Name: "Kitchen", Kind: "wall", LayoutMode: "auto", ColorScheme: "auto"}

	for name, get := range map[string]func() *wire.Device{
		"list": func() *wire.Device {
			for _, d := range apitest.Decode[wire.DeviceList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/devices", nil)).Devices {
				if d.ID == wall.DeviceID {
					return &d
				}
			}
			return nil
		},
		"update": func() *wire.Device {
			d := apitest.Decode[wire.Device](t, apitest.Do(t, parent, http.MethodPut, path, input))
			return &d
		},
		"rotate": func() *wire.Device {
			d := apitest.Decode[wire.DeviceCreated](t, apitest.Do(t, parent, http.MethodPost, path+"/rotate", nil)).Device
			return &d
		},
	} {
		d := get()
		if d == nil || d.PinLockedUntil == nil || !d.PinLockedUntil.After(ts.Clock.Now()) {
			t.Errorf("%s of a locked screen: %+v", name, d)
		}
	}

	d := apitest.Decode[wire.Device](t, apitest.Do(t, parent, http.MethodPost, path+"/pin-unlock", nil))
	if d.PinLockedUntil != nil {
		t.Errorf("unlock answered a lock: %+v", d)
	}
	d = apitest.Decode[wire.Device](t, apitest.Do(t, parent, http.MethodPut, path, input))
	if d.PinLockedUntil != nil {
		t.Errorf("update of an unlocked screen: %+v", d)
	}
}

// The day slides: twenty wrong PINs lock a screen until the first is a day
// old, one second before that it is still locked, and at that moment one
// try opens and only one.
func TestTheDayWindowSlidesPastADay(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	pinPeople(t, ts)
	registerProbe(ts)
	wall := ts.AsDevice(t)
	first := ts.Clock.Now()
	try := func() int {
		resp := apitest.Do(t, withPIN(wall, wrongPIN), http.MethodPost, "/api/v1/pin-probe", nil)
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	// One wrong PIN every four minutes never fills the 15 minutes, and
	// twenty of them fill the day.
	for range 20 {
		if got := try(); got != http.StatusUnauthorized {
			t.Fatalf("a wrong PIN: %d", got)
		}
		ts.Clock.Advance(4 * time.Minute)
	}
	if got := try(); got != http.StatusTooManyRequests {
		t.Fatalf("the twenty-first try: %d, want 429", got)
	}
	ts.Clock.Set(first.Add(24*time.Hour - time.Second))
	if got := try(); got != http.StatusTooManyRequests {
		t.Fatalf("a second before the day is out: %d, want 429", got)
	}
	ts.Clock.Set(first.Add(24 * time.Hour))
	for i, want := range []int{http.StatusUnauthorized, http.StatusTooManyRequests} {
		if got := try(); got != want {
			t.Fatalf("try %d when the first miss is a day old: %d, want %d", i, got, want)
		}
	}
}

// Unlocking a removed screen is a 404 and says nothing in the log.
func TestUnlockingARemovedScreenIsNotLogged(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	wall := ts.AsDevice(t)
	parent := ts.AsParent(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/devices/"+itoa(wall.DeviceID), nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, "/api/v1/devices/"+itoa(wall.DeviceID)+"/pin-unlock", nil), http.StatusNotFound)
	if got := logOf(t, ts, "pin_unlocked"); len(got) != 0 {
		t.Fatalf("a removed screen's unlock was recorded: %+v", got)
	}
}
