package httpapi

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func newDeviceInput(name string) wire.DeviceInput {
	return wire.DeviceInput{Name: name, Kind: "wall", LayoutMode: "auto", ColorScheme: "auto"}
}

func TestDeviceLifecycle(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	events := ts.Published(t)

	// Create: the token and the enroll link are shown once.
	resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/devices", newDeviceInput(" Kitchen tablet "))
	apitest.WantStatus(t, resp, http.StatusCreated)
	created := apitest.Decode[wire.DeviceCreated](t, resp)
	if created.Device.ID == 0 || created.Device.Name != "Kitchen tablet" || created.Device.Kind != "wall" ||
		created.Device.IdleSeconds != nil || created.Device.LastSeenAt != nil || !created.Device.CreatedAt.Equal(testNow) {
		t.Fatalf("created: %+v", created.Device)
	}
	createdCode := strings.TrimPrefix(created.EnrollURL, testPublicURL+"/enroll#")
	if !strings.HasPrefix(createdCode, "hde_") || strings.Contains(mustJSON(t, created), "hdd_") {
		t.Fatalf("enroll link %q, answer %s", created.EnrollURL, mustJSON(t, created))
	}
	if got := events(); !slices.Equal(got, []string{"device.created: devices"}) {
		t.Fatalf("events after create: %v", got)
	}
	id := itoa(created.Device.ID)

	// The code works, and no token is anywhere in the list.
	tablet := ts.Anonymous()
	apitest.WantStatus(t, apitest.Do(t, tablet, http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: createdCode}), http.StatusNoContent)
	if s := getSession(t, tablet); s.Kind != "device" {
		t.Fatalf("the enrolled tablet: %+v", s)
	}
	resp = apitest.Do(t, parent, http.MethodGet, "/api/v1/devices", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	raw := apitest.Decode[map[string]any](t, resp)
	if strings.Contains(strings.ToLower(mustJSON(t, raw)), "hdd_") || strings.Contains(mustJSON(t, raw), "token") {
		t.Fatalf("the device list carries a token: %s", mustJSON(t, raw))
	}
	list := apitest.Decode[wire.DeviceList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/devices", nil))
	var seen *wire.Device
	for i := range list.Devices {
		if list.Devices[i].ID == created.Device.ID {
			seen = &list.Devices[i]
		}
	}
	if seen == nil || seen.LastSeenAt == nil || !seen.LastSeenAt.Equal(testNow) {
		t.Fatalf("the enrolled device in the list: %+v", seen)
	}

	// Update: its own idle time, layout and scheme reach its session.
	in := wire.DeviceInput{Name: "Kitchen", Kind: "browser", IdleSeconds: kit.Ptr(30), LayoutMode: "stack", ColorScheme: "dark"}
	resp = apitest.Do(t, parent, http.MethodPut, "/api/v1/devices/"+id, in)
	apitest.WantStatus(t, resp, http.StatusOK)
	updated := apitest.Decode[wire.Device](t, resp)
	if updated.Name != "Kitchen" || updated.Kind != "browser" || updated.IdleSeconds == nil || *updated.IdleSeconds != 30 ||
		updated.LayoutMode != "stack" || updated.ColorScheme != "dark" {
		t.Fatalf("updated: %+v", updated)
	}
	if got := events(); !slices.Equal(got, []string{"device.enrolled: push", "device.updated: devices,session,push"}) {
		t.Fatalf("events after update: %v", got)
	}
	if s := getSession(t, tablet); s.IdleSeconds != 30 || s.LayoutMode != "stack" || s.ColorScheme != "dark" || *s.DeviceKind != "browser" {
		t.Fatalf("the device's session after the update: %+v", s)
	}

	// Rotate: a new token, and the old one is dead at once.
	resp = apitest.Do(t, parent, http.MethodPost, "/api/v1/devices/"+id+"/rotate", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	rotated := apitest.Decode[wire.DeviceCreated](t, resp)
	rotatedCode := strings.TrimPrefix(rotated.EnrollURL, testPublicURL+"/enroll#")
	if rotatedCode == createdCode || !strings.HasPrefix(rotatedCode, "hde_") || rotated.Device.ID != created.Device.ID {
		t.Fatalf("rotated: %+v", rotated)
	}
	if got := events(); !slices.Equal(got, []string{"device.updated: devices,push"}) {
		t.Fatalf("events after rotate: %v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, tablet, http.MethodGet, "/api/v1/people", nil), http.StatusUnauthorized)
	apitest.WantStatus(t, apitest.Do(t, tablet, http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: createdCode}), http.StatusUnauthorized)
	apitest.WantStatus(t, apitest.Do(t, tablet, http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: rotatedCode}), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, tablet, http.MethodGet, "/api/v1/people", nil), http.StatusOK)

	// Revoke.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/devices/"+id, nil), http.StatusNoContent)
	if got := events(); !slices.Equal(got, []string{"device.enrolled: push", "device.revoked: devices,session,push"}) {
		t.Fatalf("events after revoke: %v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, tablet, http.MethodGet, "/api/v1/people", nil), http.StatusUnauthorized)
	list = apitest.Decode[wire.DeviceList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/devices", nil))
	for _, d := range list.Devices {
		if d.ID == created.Device.ID {
			t.Fatal("a revoked device is still listed")
		}
	}

	// A revoked device is gone for every operation.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/devices/"+id, nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/devices/"+id, in), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, "/api/v1/devices/"+id+"/rotate", nil), http.StatusNotFound)
	if got := events(); len(got) != 0 {
		t.Fatalf("refused writes published %v", got)
	}

	// And its name is free: the wall that died gets replaced under the same
	// name.
	resp = apitest.Do(t, parent, http.MethodPost, "/api/v1/devices", newDeviceInput("Kitchen"))
	apitest.WantStatus(t, resp, http.StatusCreated)
	if again := apitest.Decode[wire.DeviceCreated](t, resp); again.Device.ID == created.Device.ID {
		t.Fatal("a reused name gave the old device back")
	}
	// While it is live, the name is taken.
	resp = apitest.Do(t, parent, http.MethodPost, "/api/v1/devices", newDeviceInput("Kitchen"))
	if got := apitest.WantProblemOf(t, resp, http.StatusConflict); got.Detail != "Another screen already has that name." || got.Type != "device_name_taken" {
		t.Fatalf("detail %q, type %q", got.Detail, got.Type)
	}
}

func TestDeviceValidation(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/devices", newDeviceInput("Wall"))
	apitest.WantStatus(t, resp, http.StatusCreated)
	id := itoa(apitest.Decode[wire.DeviceCreated](t, resp).Device.ID)

	bad := map[string]func(*wire.DeviceInput){
		"no name":             func(d *wire.DeviceInput) { d.Name = "" },
		"a blank name":        func(d *wire.DeviceInput) { d.Name = "   " },
		"a name too long":     func(d *wire.DeviceInput) { d.Name = strings.Repeat("a", 61) },
		"an unknown kind":     func(d *wire.DeviceInput) { d.Kind = "fridge" },
		"an idle too short":   func(d *wire.DeviceInput) { d.IdleSeconds = kit.Ptr(14) },
		"an idle too long":    func(d *wire.DeviceInput) { d.IdleSeconds = kit.Ptr(3601) },
		"an unknown layout":   func(d *wire.DeviceInput) { d.LayoutMode = "sideways" },
		"an unknown scheme":   func(d *wire.DeviceInput) { d.ColorScheme = "sepia" },
		"no layout or scheme": func(d *wire.DeviceInput) { d.LayoutMode, d.ColorScheme = "", "" },
	}
	for name, mutate := range bad {
		in := newDeviceInput("Other")
		mutate(&in)
		if resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/devices", in); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("create with %s: status %d, want 422", name, resp.StatusCode)
		}
		if resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/devices/"+id, in); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("update with %s: status %d, want 422", name, resp.StatusCode)
		}
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/devices/999999", newDeviceInput("Other")), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, "/api/v1/devices/999999/rotate", nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/devices/999999", nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/devices/0", nil), http.StatusUnprocessableEntity)
}

// Revoking the device a parent is signed in on ends their session with it.
func TestRevokingTheDeviceYouAreOn(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/devices/"+itoa(parent.DeviceID), nil), http.StatusNoContent)
	if s := getSession(t, parent); s.Authenticated {
		t.Fatalf("still signed in on a revoked device: %+v", s)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, "/api/v1/devices", nil), http.StatusUnauthorized)
}

func TestAPITokenLifecycle(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	// Making a token asks for a parent's PIN on the write itself. Setting
	// that PIN signs Alex out elsewhere, so it comes first.
	typing := ts.AsParentWithPIN(t)
	parent := ts.AsParent(t)
	events := ts.Published(t)

	resp := apitest.Do(t, typing, http.MethodPost, "/api/v1/tokens", wire.ApiTokenInput{Name: " Home Assistant ", Scope: "write"})
	apitest.WantStatus(t, resp, http.StatusCreated)
	created := apitest.Decode[wire.ApiTokenCreated](t, resp)
	if created.Token.ID == 0 || created.Token.Name != "Home Assistant" || created.Token.Scope != "write" ||
		created.Token.LastUsedAt != nil || !strings.HasPrefix(created.Secret, "hds_") {
		t.Fatalf("created: %+v", created)
	}
	if got := events(); !slices.Equal(got, []string{"token.created: tokens"}) {
		t.Fatalf("events after create: %v", got)
	}

	// The secret works with exactly its scope.
	script := ts.Anonymous().With("Authorization", "Bearer "+created.Secret)
	apitest.WantStatus(t, apitest.Do(t, script, http.MethodGet, "/api/v1/people", nil), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, script, http.MethodDelete, "/api/v1/session/pin", nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, script, http.MethodGet, "/api/v1/tokens", nil), http.StatusForbidden)
	if s := getSession(t, script); s.Kind != "service" || !s.Authenticated || s.CanAdmin || s.DeviceID != nil {
		t.Fatalf("a write token's session: %+v", s)
	}

	// The list shows it was used, and never the secret.
	resp = apitest.Do(t, parent, http.MethodGet, "/api/v1/tokens", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	raw := mustJSON(t, apitest.Decode[map[string]any](t, resp))
	if strings.Contains(raw, "hds_") || strings.Contains(raw, "secret") || strings.Contains(raw, "hash") {
		t.Fatalf("the token list carries a secret: %s", raw)
	}
	list := apitest.Decode[wire.ApiTokenList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/tokens", nil))
	if len(list.Tokens) != 1 || list.Tokens[0].LastUsedAt == nil || !list.Tokens[0].LastUsedAt.Equal(testNow) {
		t.Fatalf("list: %+v", list.Tokens)
	}

	// The name is taken while the token lives.
	resp = apitest.Do(t, typing, http.MethodPost, "/api/v1/tokens", wire.ApiTokenInput{Name: "Home Assistant", Scope: "read"})
	apitest.WantStatus(t, resp, http.StatusConflict)

	// Validation.
	for name, in := range map[string]wire.ApiTokenInput{
		"no name":          {Name: "", Scope: "read"},
		"a blank name":     {Name: "  ", Scope: "read"},
		"a name too long":  {Name: strings.Repeat("a", 61), Scope: "read"},
		"an unknown scope": {Name: "Other", Scope: "root"},
		"no scope":         {Name: "Other"},
	} {
		if resp := apitest.Do(t, typing, http.MethodPost, "/api/v1/tokens", in); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("create with %s: status %d, want 422", name, resp.StatusCode)
		}
	}
	events()

	// Revoke: dead at once, gone from the list, and the name is free.
	id := itoa(created.Token.ID)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/tokens/"+id, nil), http.StatusNoContent)
	if got := events(); !slices.Equal(got, []string{"token.revoked: tokens"}) {
		t.Fatalf("events after revoke: %v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, script, http.MethodGet, "/api/v1/people", nil), http.StatusUnauthorized)
	if list := apitest.Decode[wire.ApiTokenList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/tokens", nil)); len(list.Tokens) != 0 {
		t.Fatalf("a revoked token is still listed: %+v", list.Tokens)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/tokens/"+id, nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/tokens/999999", nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, typing, http.MethodPost, "/api/v1/tokens", wire.ApiTokenInput{Name: "Home Assistant", Scope: "read"}), http.StatusCreated)
}

// An admin token can do what a parent can, apart from being a person.
func TestAnAdminTokenIsAParent(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	admin := ts.AsService(t, auth.ScopeAdmin)
	apitest.WantStatus(t, apitest.Do(t, admin, http.MethodGet, "/api/v1/people/details", nil), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, admin, http.MethodPost, "/api/v1/devices", newDeviceInput("Scripted")), http.StatusCreated)
	if s := getSession(t, admin); !s.CanAdmin || s.PersonID != nil || s.Role != nil {
		t.Fatalf("an admin token's session: %+v", s)
	}
}
