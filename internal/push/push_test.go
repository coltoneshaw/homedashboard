package push_test

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/webpush"
	"github.com/coltoneshaw/homedashboard/internal/wire"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

const (
	// marker is in every address these tests subscribe with: it must never
	// be in an answer or a log.
	marker = "marker-address-never-shown"

	subscriptionPath  = "/api/v1/push/subscription"
	subscriptionsPath = "/api/v1/push/subscriptions"
	pushPath          = "/api/v1/push"
)

// vapidKey is a key made for this test alone.
func vapidKey(t *testing.T) string {
	t.Helper()
	key, err := webpush.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func withKey(key string) apitest.Option {
	return apitest.WithSecrets(map[string]map[string]string{webpush.IntegrationKey: {webpush.SecretVAPIDKey: key}})
}

func withHTTPS() apitest.Option {
	return apitest.WithPublicURL("https://dash.example.test")
}

// ready is a server that can send to phones.
func ready(t *testing.T, opts ...apitest.Option) *apitest.Env {
	t.Helper()
	return moduletest.New(t, append([]apitest.Option{withKey(vapidKey(t)), withHTTPS()}, opts...)...)
}

// phone signs a person in by PIN on a new browser of their own. A parent's
// has their PIN set, for a write to carry (typed).
func phone(t *testing.T, ts *apitest.Env, name string) *apitest.Client {
	t.Helper()
	person := ts.Person(t, name)
	if person.Role == "parent" {
		if err := ts.Auth.SetPIN(t.Context(), person.ID, pinOf(name)); err != nil {
			t.Fatal(err)
		}
	}
	c := ts.AsPerson(t, person.ID)
	setKind(t, ts, c.DeviceID, "browser")
	return c
}

func pinOf(name string) string {
	return map[string]string{"Alex": apitest.ParentPIN, "Jo": "58203917"}[name]
}

// typed is the client with this parent's PIN on its request, or as it is for
// a kid, who types none.
func typed(c *apitest.Client, name string) *apitest.Client {
	if pin := pinOf(name); pin != "" {
		return c.With(auth.ParentPINHeader, pin)
	}
	return c
}

func setKind(t *testing.T, ts *apitest.Env, deviceID int64, kind string) {
	t.Helper()
	d, err := ts.DB.DeviceGet(t.Context(), deviceID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ts.DB.DeviceUpdate(t.Context(), deviceID, store.DeviceParams{
		Name: d.Name, Kind: kind, LayoutMode: d.LayoutMode, ColorScheme: d.ColorScheme,
	}); err != nil {
		t.Fatal(err)
	}
}

// browser is what a browser's own subscription looks like, at an address of
// its own.
func browser(t *testing.T, address string) wire.PushSubscribe {
	t.Helper()
	private, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	secret := make([]byte, 16)
	if _, err := rand.Read(secret); err != nil {
		t.Fatal(err)
	}
	return wire.PushSubscribe{
		Endpoint: "https://web.push.apple.com/" + marker + "-" + address,
		Keys: wire.PushKeys{
			P256dh: base64.RawURLEncoding.EncodeToString(private.PublicKey().Bytes()),
			Auth:   base64.RawURLEncoding.EncodeToString(secret),
		},
	}
}

func send(t *testing.T, c *apitest.Client, method, path string, body any, want int) string {
	t.Helper()
	resp := apitest.Do(t, c, method, path, body)
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != want {
		t.Fatalf("%s %s: %d %s, want %d", method, path, resp.StatusCode, raw, want)
	}
	return string(raw)
}

func subscribe(t *testing.T, c *apitest.Client, address string) {
	t.Helper()
	send(t, c, http.MethodPut, subscriptionPath, browser(t, address), http.StatusOK)
}

func where(t *testing.T, c *apitest.Client) wire.Push {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, pushPath, nil)
	defer func() { _ = resp.Body.Close() }()
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.Push](t, resp)
}

func phones(t *testing.T, ts *apitest.Env) wire.PushPhones {
	t.Helper()
	resp := apitest.Do(t, ts.AsParent(t), http.MethodGet, subscriptionsPath, nil)
	defer func() { _ = resp.Body.Close() }()
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.PushPhones](t, resp)
}

func rows(t *testing.T, ts *apitest.Env) int {
	t.Helper()
	got, err := ts.DB.PushSealedAll(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return len(got)
}

// logged is the titles in a person's log about their phones, newest first,
// each with who did it.
func logged(t *testing.T, ts *apitest.Env, personID int64) []string {
	t.Helper()
	got, err := store.QueryAll(t.Context(), ts.DB, "read rows", store.Value[string], fmt.Sprintf(
		`SELECT title || ' by ' || coalesce(actor_id::text, 'nobody') FROM person_log_entries WHERE person_id = %d AND kind = 'phone' ORDER BY id DESC`, personID))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestTurningNoticesOnAndOff(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"Alex", "Fi"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ts := ready(t)
			c := phone(t, ts, name)
			if got := where(t, c); !got.Enabled || got.PublicKey == "" || got.ThisPhone.Subscribed {
				t.Fatalf("before: %+v, want enabled with a key and not on", got)
			}
			subscribe(t, typed(c, name), "one")
			if !where(t, c).ThisPhone.Subscribed {
				t.Fatal("not on after turning it on")
			}
			// Again, from a browser that was given a new address.
			subscribe(t, typed(c, name), "two")
			list := phones(t, ts)
			if len(list.Phones) != 1 || list.Phones[0].PersonID != c.PersonID || list.Phones[0].DeviceID != c.DeviceID ||
				list.Phones[0].Service != "apple" || list.Phones[0].NeedsTurningOnAgain {
				t.Fatalf("Admin lists %+v, want the one phone", list.Phones)
			}
			send(t, c, http.MethodDelete, subscriptionPath, nil, http.StatusNoContent)
			if where(t, c).ThisPhone.Subscribed || rows(t, ts) != 0 {
				t.Fatal("still on after turning it off")
			}
			send(t, c, http.MethodDelete, subscriptionPath, nil, http.StatusNotFound)
			device := list.Phones[0].Device
			on, off := fmt.Sprintf("Notices turned on on %s by %d", device, c.PersonID), fmt.Sprintf("Notices turned off on %s by %d", device, c.PersonID)
			if got, want := logged(t, ts, c.PersonID), []string{off, on, on}; strings.Join(got, "|") != strings.Join(want, "|") {
				t.Fatalf("log says %q, want %q", got, want)
			}
		})
	}
}

// Only the person signed in on their own phone, by their own face or PIN,
// turns notices on, and only for themselves.
func TestWhoMayNotTurnNoticesOn(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		client func(t *testing.T, ts *apitest.Env) *apitest.Client
		status int
		says   string
	}{
		{"nobody at all", func(_ *testing.T, ts *apitest.Env) *apitest.Client { return ts.Anonymous() }, http.StatusUnauthorized, ""},
		{"a phone with nobody signed in", func(t *testing.T, ts *apitest.Env) *apitest.Client {
			c := ts.AsDevice(t)
			setKind(t, ts, c.DeviceID, "browser")
			return c
		}, http.StatusForbidden, "Sign in on this phone"},
		{"a kid at the wall", func(t *testing.T, ts *apitest.Env) *apitest.Client {
			return ts.AsPerson(t, ts.Person(t, "Fi").ID)
		}, http.StatusForbidden, "A wall screen"},
		{"a parent at the wall", func(t *testing.T, ts *apitest.Env) *apitest.Client { return ts.AsParentWithPIN(t) }, http.StatusForbidden, "A wall screen"},
		{"a parent without their PIN", func(t *testing.T, ts *apitest.Env) *apitest.Client {
			return phone(t, ts, "Alex")
		}, http.StatusForbidden, "This needs a parent"},
		{"a kid's phone with a parent's PIN typed over it", func(t *testing.T, ts *apitest.Env) *apitest.Client {
			phone(t, ts, "Alex")
			return typed(phone(t, ts, "Fi"), "Alex")
		}, http.StatusForbidden, "Sign in as yourself"},
		{"a parent's phone with the other parent's PIN", func(t *testing.T, ts *apitest.Env) *apitest.Client {
			phone(t, ts, "Alex")
			return typed(phone(t, ts, "Jo"), "Alex")
		}, http.StatusForbidden, "Sign in as yourself"},
		{"a service token", func(t *testing.T, ts *apitest.Env) *apitest.Client { return ts.AsService(t, "admin") }, http.StatusForbidden, "Sign in on this phone"},
		{"the household's sign-in", func(t *testing.T, ts *apitest.Env) *apitest.Client { return ts.AsHouseholdKid(t) }, http.StatusForbidden, "Sign in on this phone"},
		{"a locked screen", func(t *testing.T, ts *apitest.Env) *apitest.Client { return ts.AsLockedWall(t) }, http.StatusLocked, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := ready(t, apitest.WithHousehold())
			body := send(t, tc.client(t, ts), http.MethodPut, subscriptionPath, browser(t, "x"), tc.status)
			if !strings.Contains(body, tc.says) || strings.Contains(body, marker) {
				t.Fatalf("answered %s, want %q and no address", body, tc.says)
			}
			if rows(t, ts) != 0 {
				t.Fatal("a refused request kept a subscription")
			}
		})
	}
}

func TestAnAddressOrKeysThatWillNotDo(t *testing.T) {
	t.Parallel()
	ts := ready(t)
	good := browser(t, "x")
	ts.People(t) // Made once, before the cases ask for them side by side.
	for i, tc := range []struct {
		name string
		body any
	}{
		{"not a push service", wire.PushSubscribe{Endpoint: "https://example.test/" + marker, Keys: good.Keys}},
		{"inside the house", wire.PushSubscribe{Endpoint: "https://192.0.2.1/" + marker, Keys: good.Keys}},
		{"a query, as Edge on Windows has", wire.PushSubscribe{Endpoint: good.Endpoint + "?token=" + marker, Keys: good.Keys}},
		{"plain http", wire.PushSubscribe{Endpoint: "http://web.push.apple.com/" + marker, Keys: good.Keys}},
		{"keys that are no keys", wire.PushSubscribe{Endpoint: good.Endpoint, Keys: wire.PushKeys{P256dh: "AAAA", Auth: marker}}},
		{"too long", wire.PushSubscribe{Endpoint: good.Endpoint + strings.Repeat("a", 1100), Keys: good.Keys}},
		{"the wrong type", map[string]any{"endpoint": []string{good.Endpoint}, "keys": good.Keys}},
		{"a person named", map[string]any{"endpoint": good.Endpoint, "keys": good.Keys, "personId": 1, marker: marker}},
		{"no keys", map[string]any{"endpoint": good.Endpoint}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := phone(t, ts, []string{"Fi", "Wren"}[i%2])
			if body := send(t, c, http.MethodPut, subscriptionPath, tc.body, http.StatusUnprocessableEntity); strings.Contains(body, marker) && tc.name != "a person named" {
				t.Fatalf("the refusal repeats what was sent: %s", body)
			}
			if where(t, c).ThisPhone.Subscribed {
				t.Fatal("a refused address was kept")
			}
		})
	}
}

func TestAPhoneIsOnePersonsAndAnAddressOnePhones(t *testing.T) {
	t.Parallel()
	ts := ready(t)
	fi := phone(t, ts, "Fi")
	subscribe(t, fi, "fi")

	// Wren signs in on Fi's phone.
	wren := ts.Person(t, "Wren")
	token, _, err := ts.Auth.OpenPinSession(t.Context(), fi.DeviceID, wren.ID)
	if err != nil {
		t.Fatal(err)
	}
	onFis := fi.With("X-Signed-In", "yes")
	onFis.SetCookie(auth.PinCookieName, token)
	if body := send(t, onFis, http.MethodPut, subscriptionPath, browser(t, "wren"), http.StatusConflict); !strings.Contains(body, "This phone is set up for someone else.") {
		t.Fatalf("answered %s", body)
	}
	if where(t, onFis).ThisPhone.Subscribed {
		t.Fatal("Wren is told notices are on for them on Fi's phone")
	}
	send(t, onFis, http.MethodDelete, subscriptionPath, nil, http.StatusForbidden)

	// The same browser, enrolled as another device: the same answer whoever
	// that device belongs to, and nothing moved.
	names := []string{"Fi", "Wren"}
	answers := make([]string, 0, len(names))
	for _, name := range names {
		c := phone(t, ts, name)
		answers = append(answers, send(t, c, http.MethodPut, subscriptionPath, browser(t, "fi"), http.StatusConflict))
	}
	if answers[0] != answers[1] || strings.Contains(answers[0], "Fi") || strings.Contains(answers[0], marker) {
		t.Fatalf("the two answers are %q and %q, want one that names nobody", answers[0], answers[1])
	}
	if list := phones(t, ts).Phones; len(list) != 1 || list[0].DeviceID != fi.DeviceID || list[0].PersonID != fi.PersonID {
		t.Fatalf("Admin lists %+v, want Fi's phone as it was", list)
	}
}

func TestAPhoneThatCanGetNothingHoldsNoAddress(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, sql string }{
		{"its device is revoked", `UPDATE devices SET revoked_at = now() WHERE id = %d`},
		{"its person is not active", `UPDATE people SET active = false WHERE id = (SELECT person_id FROM push_subscriptions WHERE device_id = %d)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := ready(t)
			old := phone(t, ts, "Fi")
			subscribe(t, old, "same")
			// Straight to the row, so nothing has cleaned up after it.
			if err := store.Exec(t.Context(), ts.DB, "change rows", fmt.Sprintf(tc.sql, old.DeviceID)); err != nil {
				t.Fatal(err)
			}
			if list := phones(t, ts).Phones; len(list) != 0 {
				t.Fatalf("Admin still lists %+v", list)
			}
			subscribe(t, phone(t, ts, "Wren"), "same")
			if n := rows(t, ts); n != 1 {
				t.Fatalf("%d subscriptions, want only the new one", n)
			}
		})
	}
}

func TestTurningNoticesOnTooOften(t *testing.T) {
	t.Parallel()
	ts := ready(t)
	c := phone(t, ts, "Fi")
	for i := range 5 {
		subscribe(t, c, fmt.Sprint(i))
	}
	resp := apitest.Do(t, c, http.MethodPut, subscriptionPath, browser(t, "six"))
	defer func() { _ = resp.Body.Close() }()
	apitest.WantStatus(t, resp, http.StatusTooManyRequests)
	if resp.Header.Get("Retry-After") == "" {
		t.Fatal("no Retry-After")
	}
	subscribe(t, phone(t, ts, "Wren"), "other")
	ts.Clock.Advance(time.Hour)
	token, _, err := ts.Auth.OpenPinSession(t.Context(), c.DeviceID, c.PersonID)
	if err != nil {
		t.Fatal(err)
	}
	c.SetCookie(auth.PinCookieName, token)
	subscribe(t, c, "six")
}

func TestWhatTheServerNeeds(t *testing.T) {
	t.Parallel()
	key := vapidKey(t)
	for _, tc := range []struct {
		name string
		opts []apitest.Option
		says string
	}{
		{"no key", []apitest.Option{withHTTPS()}, "INTEGRATION_WEBPUSH_VAPID_KEY"},
		{"a key that is no key", []apitest.Option{withHTTPS(), withKey("marker-key-never-shown")}, "INTEGRATION_WEBPUSH_VAPID_KEY"},
		{"no seal key", []apitest.Option{withHTTPS(), withKey(key), apitest.WithSealKey("")}, "INTEGRATIONS_SEAL_KEY"},
		{"no https", []apitest.Option{withKey(key)}, "PUBLIC_URL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := moduletest.New(t, tc.opts...)
			c := phone(t, ts, "Fi")
			if got := where(t, c); got.Enabled || got.PublicKey != "" {
				t.Fatalf("answered %+v, want off and no key", got)
			}
			send(t, c, http.MethodPut, subscriptionPath, browser(t, "x"), http.StatusConflict)
			list := phones(t, ts)
			if list.Enabled || len(list.Missing) != 1 || !strings.Contains(list.Missing[0], tc.says) || strings.Contains(list.Missing[0], "never-shown") {
				t.Fatalf("Admin is told %q, want %s", list.Missing, tc.says)
			}
		})
	}
}

// Whatever changes who holds a device, or what it is, ends the notices on
// it, in the same step.
func TestADeviceThatChangesHandsStopsGettingNotices(t *testing.T) {
	t.Parallel()
	device := func(c *apitest.Client) string { return fmt.Sprintf("/api/v1/devices/%d", c.DeviceID) }
	for _, tc := range []struct {
		name   string
		change func(t *testing.T, ts *apitest.Env, parent, phone *apitest.Client)
		byWhom func(parent *apitest.Client) string
		kept   bool
	}{
		{"a parent removes it", func(t *testing.T, _ *apitest.Env, parent, phone *apitest.Client) {
			send(t, parent, http.MethodDelete, device(phone), nil, http.StatusNoContent)
		}, byParent, false},
		{"a parent gives it a new token", func(t *testing.T, _ *apitest.Env, parent, phone *apitest.Client) {
			send(t, parent, http.MethodPost, device(phone)+"/rotate", nil, http.StatusOK)
		}, byParent, false},
		{"it is enrolled again with a link", func(t *testing.T, ts *apitest.Env, _, phone *apitest.Client) {
			code := strings.Repeat("a", 32)
			if err := ts.DB.DeviceEnrollCodeAdd(t.Context(), phone.DeviceID, auth.HashToken(code), ts.DB.Now().Add(time.Hour)); err != nil {
				t.Fatal(err)
			}
			send(t, ts.Anonymous(), http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: code}, http.StatusNoContent)
		}, byNobody, false},
		{"a parent makes it a wall", func(t *testing.T, _ *apitest.Env, parent, phone *apitest.Client) {
			send(t, parent, http.MethodPut, device(phone), wire.DeviceInput{Name: "Hall", Kind: "wall", LayoutMode: "auto", ColorScheme: "auto"}, http.StatusOK)
		}, byParent, false},
		{"a parent renames it", func(t *testing.T, _ *apitest.Env, parent, phone *apitest.Client) {
			send(t, parent, http.MethodPut, device(phone), wire.DeviceInput{Name: "Fi's phone", Kind: "browser", LayoutMode: "auto", ColorScheme: "auto"}, http.StatusOK)
		}, byParent, true},
		{"a parent stops it in Admin", func(t *testing.T, ts *apitest.Env, parent, _ *apitest.Client) {
			id := phones(t, ts).Phones[0].ID
			send(t, parent, http.MethodDelete, fmt.Sprintf("%s/%d", subscriptionsPath, id), nil, http.StatusNoContent)
			send(t, parent, http.MethodDelete, fmt.Sprintf("%s/%d", subscriptionsPath, id), nil, http.StatusNotFound)
		}, byParent, false},
		{"signing out", func(t *testing.T, _ *apitest.Env, _, phone *apitest.Client) {
			send(t, phone, http.MethodDelete, "/api/v1/session/pin", nil, http.StatusNoContent)
		}, byParent, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := ready(t)
			c := phone(t, ts, "Fi")
			subscribe(t, c, "x")
			parent := ts.AsParent(t)
			tc.change(t, ts, parent, c)
			if got := rows(t, ts) == 1; got != tc.kept {
				t.Fatalf("notices still on: %t, want %t", got, tc.kept)
			}
			lines := logged(t, ts, c.PersonID)
			if tc.kept {
				if len(lines) != 1 {
					t.Fatalf("log says %q, want only that they were turned on", lines)
				}
				return
			}
			if len(lines) != 2 || !strings.HasPrefix(lines[0], "Notices turned off on ") || !strings.HasSuffix(lines[0], tc.byWhom(parent)) {
				t.Fatalf("log says %q, want one line that they were turned off%s", lines, tc.byWhom(parent))
			}
		})
	}
}

func byNobody(*apitest.Client) string { return " by nobody" }

func byParent(parent *apitest.Client) string { return fmt.Sprintf(" by %d", parent.PersonID) }

func TestOnlyAParentSeesAndStopsOtherPhones(t *testing.T) {
	t.Parallel()
	ts := ready(t)
	fi := phone(t, ts, "Fi")
	subscribe(t, fi, "x")
	id := phones(t, ts).Phones[0].ID
	for _, c := range []*apitest.Client{fi, ts.AsDevice(t)} {
		send(t, c, http.MethodGet, subscriptionsPath, nil, http.StatusForbidden)
		send(t, c, http.MethodDelete, fmt.Sprintf("%s/%d", subscriptionsPath, id), nil, http.StatusForbidden)
	}
}

func jobOf(t *testing.T, ts *apitest.Env, name string) worker.Job {
	t.Helper()
	for _, job := range ts.Modules.Jobs() {
		if job.Name == name {
			return job
		}
	}
	t.Fatalf("no job %s", name)
	return worker.Job{}
}

func runJob(t *testing.T, ts *apitest.Env, name string) {
	t.Helper()
	if err := jobOf(t, ts, name).Run(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func sweep(t *testing.T, ts *apitest.Env) { t.Helper(); runJob(t, ts, "push.sweep") }

func TestTheSweep(t *testing.T) {
	t.Parallel()
	exec := func(sql string) func(*testing.T, *apitest.Env) {
		return func(t *testing.T, ts *apitest.Env) {
			t.Helper()
			if err := store.Exec(t.Context(), ts.DB, "change rows", sql); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, tc := range []struct {
		name   string
		change func(*testing.T, *apitest.Env)
		kept   bool
	}{
		{"one that works", func(*testing.T, *apitest.Env) {}, true},
		{"a revoked device's", exec(`UPDATE devices SET revoked_at = now()`), false},
		{"an inactive person's", exec(`UPDATE people SET active = false WHERE name = 'Fi'`), false},
		{"another device's sealed address", exec(`UPDATE push_subscriptions SET device_id = (SELECT max(id) FROM devices)`), false},
		{"an old key's, lately", exec(`UPDATE push_subscriptions SET vapid_id = '0123456789abcdef'`), true},
		{"an old key's, a month on", func(t *testing.T, ts *apitest.Env) {
			exec(`UPDATE push_subscriptions SET vapid_id = '0123456789abcdef'`)(t, ts)
			ts.Clock.Advance(31 * 24 * time.Hour)
		}, false},
		{"this key's, a month on", func(_ *testing.T, ts *apitest.Env) { ts.Clock.Advance(31 * 24 * time.Hour) }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := ready(t)
			subscribe(t, phone(t, ts, "Fi"), "x")
			ts.AsDevice(t)
			tc.change(t, ts)
			sweep(t, ts)
			if got := rows(t, ts) == 1; got != tc.kept {
				t.Fatalf("kept: %t, want %t", got, tc.kept)
			}
		})
	}
}

func TestAnOldKeyIsSaidInAdmin(t *testing.T) {
	t.Parallel()
	ts := ready(t)
	subscribe(t, phone(t, ts, "Fi"), "x")
	if err := store.Exec(t.Context(), ts.DB, "change rows", `UPDATE push_subscriptions SET vapid_id = '0123456789abcdef'`); err != nil {
		t.Fatal(err)
	}
	if list := phones(t, ts).Phones; len(list) != 1 || !list[0].NeedsTurningOnAgain {
		t.Fatalf("Admin lists %+v, want one that needs turning on again", list)
	}
}

// A phone's address reaches no answer, no server log and no Admin log, and
// is not in the row in the open.
func TestAnAddressIsNeverShown(t *testing.T) {
	t.Parallel()
	log := &apitest.LogBuffer{}
	key := vapidKey(t)
	ts := moduletest.New(t, withKey(key), withHTTPS(), apitest.WithLog(slog.New(slog.NewTextHandler(log, &slog.HandlerOptions{Level: slog.LevelDebug}))))
	parent := ts.AsParent(t)
	fi := phone(t, ts, "Fi")
	other := phone(t, ts, "Wren")
	sub := browser(t, "x")
	secrets := []string{marker, sub.Keys.P256dh, sub.Keys.Auth, key}

	var said strings.Builder
	keep := func(c *apitest.Client, method, path string, body any, want int) {
		t.Helper()
		resp := apitest.Do(t, c, method, path, body)
		defer func() { _ = resp.Body.Close() }()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != want {
			t.Fatalf("%s %s: %d %s, want %d", method, path, resp.StatusCode, raw, want)
		}
		_, _ = fmt.Fprintf(&said, "%s %s %v\n%s\n", method, path, resp.Header, raw)
	}
	keep(fi, http.MethodPut, subscriptionPath, sub, http.StatusOK)
	keep(fi, http.MethodPut, subscriptionPath, sub, http.StatusOK)
	keep(other, http.MethodPut, subscriptionPath, sub, http.StatusConflict)
	bad := sub
	bad.Endpoint += "?" + marker
	keep(other, http.MethodPut, subscriptionPath, bad, http.StatusUnprocessableEntity)
	keep(fi, http.MethodGet, pushPath, nil, http.StatusOK)
	for _, path := range []string{subscriptionsPath, "/api/v1/integrations", "/api/v1/devices", "/api/v1/notices", fmt.Sprintf("/api/v1/log?personId=%d", fi.PersonID)} {
		keep(parent, http.MethodGet, path, nil, http.StatusOK)
	}
	// A row that does not open is the one place an error could carry it.
	if err := store.Exec(t.Context(), ts.DB, "change rows", fmt.Sprintf(`UPDATE push_subscriptions SET device_id = %d`, parent.DeviceID)); err != nil {
		t.Fatal(err)
	}
	sweep(t, ts)
	if rows(t, ts) != 0 {
		t.Fatal("the sweep kept a row that does not open")
	}
	keep(fi, http.MethodPut, subscriptionPath, sub, http.StatusOK)
	keep(parent, http.MethodGet, "/api/v1/logs", nil, http.StatusOK)
	stored, err := store.QueryAll(t.Context(), ts.DB, "read rows", store.Value[string], `SELECT row_to_json(s)::text FROM push_subscriptions s UNION ALL SELECT row_to_json(l)::text FROM person_log_entries l`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(said.String(), "Notices turned on on") || !strings.Contains(said.String(), "Removed phones that can get no notices") {
		t.Fatal("the answers read do not hold the log lines this test looks through")
	}
	for name, text := range map[string]string{"an answer": said.String(), "the server's log": log.String(), "the tables": strings.Join(stored, "\n")} {
		for i, secret := range secrets {
			if strings.Contains(text, secret) {
				t.Errorf("%s holds secret %d", name, i)
			}
		}
	}
}
