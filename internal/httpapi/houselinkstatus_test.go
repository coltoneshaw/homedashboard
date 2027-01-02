package httpapi

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestHouseLinkStatus(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	typing := ts.AsParentWithPIN(t)
	parent := ts.AsParent(t)
	const path = "/api/v1/house/link/status"
	read := func() (wire.HouseLinkStatus, []string) {
		t.Helper()
		keys := apitest.Decode[map[string]any](t, apitest.Do(t, parent, http.MethodGet, path, nil))
		names := make([]string, 0, len(keys))
		for k := range keys {
			names = append(names, k)
		}
		slices.Sort(names)
		return apitest.Decode[wire.HouseLinkStatus](t, apitest.Do(t, parent, http.MethodGet, path, nil)), names
	}

	// Nothing yet: not linked, and every field is sent so a screen reads one shape.
	got, keys := read()
	all := []string{
		"address", "connectedSince", "downSince", "hasToken", "homeAssistantVersion",
		"integrationVersion", "linked", "refusal", "things", "token",
	}
	if !slices.Equal(keys, all) {
		t.Fatalf("fields: %v", keys)
	}
	if got.HasToken || got.Token != nil || got.Linked || got.Address != nil || got.Refusal != nil {
		t.Fatalf("before anything: %+v", got)
	}

	apitest.WantStatus(t, apitest.Do(t, typing, http.MethodPost, "/api/v1/house/link/token", nil), http.StatusCreated)
	at := testNow.Add(time.Minute)
	fake := &fakeLinkReporter{}
	ts.Server.link = fake
	fake.set(home.LinkStatus{
		Linked: true, Since: at, Caller: "192.0.2.7", Integration: "1.0.0", HomeAssistant: "2027.1.0",
		Things: 14, Refusal: "already_linked", RefusedAt: at.Add(time.Minute),
	})
	got, keys = read()
	if !slices.Equal(keys, all) {
		t.Fatalf("fields when linked: %v", keys)
	}
	if !got.HasToken || got.Token == nil || *got.Token.CreatedBy != "Alex" || !got.Linked ||
		got.ConnectedSince == nil || !got.ConnectedSince.Equal(at) || got.DownSince != nil ||
		*got.Address != "192.0.2.7" || *got.IntegrationVersion != "1.0.0" || *got.HomeAssistantVersion != "2027.1.0" ||
		got.Things != 14 || got.Refusal == nil || got.Refusal.Code != "already_linked" ||
		got.Refusal.Sentence != "Another Home Assistant is already linked." || !got.Refusal.At.Equal(at.Add(time.Minute)) {
		t.Fatalf("linked: %+v", got)
	}

	// A token never gets the caller's address, not even an admin one; the rest it reads as a parent does.
	admin := ts.AsService(t, auth.ScopeAdmin)
	byToken := apitest.Decode[map[string]any](t, apitest.Do(t, admin, http.MethodGet, path, nil))
	if a, ok := byToken["address"]; !ok || a != nil || byToken["linked"] != true || byToken["integrationVersion"] != "1.0.0" {
		t.Fatalf("admin token: %v", byToken)
	}

	// Down: no address, versions or count, whatever the holder still has.
	fake.set(home.LinkStatus{Since: at.Add(2 * time.Minute), Caller: "192.0.2.7", Things: 3, Refusal: "revoked"})
	got, _ = read()
	if got.Linked || got.Address != nil || got.IntegrationVersion != nil || got.Things != 0 ||
		got.DownSince == nil || !got.DownSince.Equal(at.Add(2*time.Minute)) || got.ConnectedSince != nil ||
		got.Refusal == nil || got.Refusal.Code != "revoked" {
		t.Fatalf("down: %+v", got)
	}

	// A word the wall does not know is not sent.
	fake.set(home.LinkStatus{Refusal: "something_new"})
	if got, _ = read(); got.Refusal != nil || got.DownSince != nil {
		t.Fatalf("unknown refusal: %+v", got)
	}

	// A parent only: the address is never shown to anyone else.
	kid := ts.Person(t, "Fi")
	for name, c := range map[string]*apitest.Client{
		"nobody": ts.Anonymous(), "a device": ts.AsDevice(t), "a kid": ts.AsPerson(t, kid.ID),
		"a write token": ts.AsService(t, auth.ScopeWrite), "the link token": asHomeAssistant(t, ts),
	} {
		if got := apitest.Do(t, c, http.MethodGet, path, nil).StatusCode; got != http.StatusUnauthorized && got != http.StatusForbidden {
			t.Errorf("%s: status %d, want refused", name, got)
		}
	}
}

// fakeLinkReporter stands in for the service holding the link.
type fakeLinkReporter struct {
	mu sync.Mutex
	s  home.LinkStatus
}

func (f *fakeLinkReporter) set(s home.LinkStatus) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.s = s
}

func (f *fakeLinkReporter) LinkStatus(context.Context) home.LinkStatus {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.s
}

func TestEveryLinkRefusalHasASentence(t *testing.T) {
	t.Parallel()
	for _, code := range []string{"already_linked", "version", "too_big", "too_fast", "not_protocol", "revoked"} {
		if s := linkRefusals[code]; s == "" || len(s) > 200 {
			t.Errorf("%s: %q", code, s)
		}
	}
	if len(linkRefusals) != 6 {
		t.Errorf("%d refusals, want the 6 the wire lists", len(linkRefusals))
	}
}
