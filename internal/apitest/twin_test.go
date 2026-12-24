package apitest_test

import (
	"net/http"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/httpapi"
)

// twinEnv is a whole server and its twin, as moduletest.New would start
// them (moduletest imports apitest, so this test builds the same handler).
func twinEnv(t *testing.T) (a, b *apitest.Env) {
	t.Helper()
	a = apitest.Start(t, func(p apitest.Parts) http.Handler {
		return httpapi.New(httpapi.Deps{
			Home: p.Home, Modules: p.Modules, Auth: p.Auth,
			UI: fstest.MapFS{"index.html": {Data: []byte("<html></html>")}},
		}).Handler()
	})
	return a, a.Twin(t)
}

func TestTwinSharesRowsSessionsAndTheBus(t *testing.T) {
	t.Parallel()
	a, b := twinEnv(t)
	if a.URL == b.URL || a.Bus == b.Bus || a.Auth == b.Auth || a.DB == b.DB {
		t.Fatal("a twin must be a second server with its own parts")
	}

	// A row written through A is read through B.
	if got := len(a.People(t)); got == 0 {
		t.Fatal("A made no family")
	}
	people, err := b.DB.PeopleList(t.Context(), false)
	if err != nil || len(people) != len(a.People(t)) {
		t.Fatalf("B reads %d people (err %v), want %d", len(people), err, len(a.People(t)))
	}

	// A session made on A is honored on B: sessions are rows.
	parent := a.AsParent(t)
	apitest.WantStatus(t, apitest.Do(t, parent.At(b.URL), http.MethodGet, "/api/v1/devices", nil), http.StatusOK)

	// An event published on A reaches B through the bridge.
	onB := b.Published(t)
	a.Bus.Publish(t.Context(), events.Event{Type: "test.ping", Topics: []string{"example"}})
	deadline := time.Now().Add(5 * time.Second)
	for {
		got := onB()
		if len(got) == 1 && got[0] == "test.ping: example" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("B heard %v from A, want test.ping", got)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestTwinMakesClientsOnBothCopies(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		make func(t *testing.T, a, b *apitest.Env)
	}{
		{"a device on each", func(t *testing.T, a, b *apitest.Env) { a.AsDevice(t); b.AsDevice(t) }},
		{"a token on each", func(t *testing.T, a, b *apitest.Env) {
			a.AsService(t, "read")
			b.AsService(t, "read")
		}},
		{"the family asked of the twin first", func(t *testing.T, a, b *apitest.Env) { b.AsParent(t); a.AsParent(t) }},
		{"the family asked of each", func(t *testing.T, a, b *apitest.Env) { a.People(t); b.People(t) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a, b := twinEnv(t)
			tt.make(t, a, b)
		})
	}
}

func TestTwinAndFirstShareOneFamily(t *testing.T) {
	t.Parallel()
	a, b := twinEnv(t)
	fromTwin := b.People(t)
	fromFirst := a.People(t)
	if len(fromTwin) == 0 || len(fromTwin) != len(fromFirst) || fromTwin[0].ID != fromFirst[0].ID {
		t.Fatalf("the copies see different families: %v and %v", fromTwin, fromFirst)
	}
}
