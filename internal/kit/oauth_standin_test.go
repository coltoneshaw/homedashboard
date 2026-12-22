package kit

import (
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// A connection made against a stand-in is only ever refreshed against the
// stand-in, and a real one only against the real system: a token never goes
// to the other. The other case reads as needing to be connected again, and
// the system is not called.
func TestARefreshKeepsStandInAndRealApart(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		standIn  bool // how the account was made
		rerouted bool // whether this start is rerouted
		works    bool
	}{
		{"stand-in account, rerouted", true, true, true},
		{"real account, not rerouted", false, false, true},
		{"stand-in account, not rerouted", true, false, false},
		{"real account, rerouted", false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			system := &rotatingSystem{current: "refresh-0"}
			server := httptest.NewServer(system)
			t.Cleanup(server.Close)
			clk := clock.Fixed(time.Date(2026, 12, 14, 16, 5, 0, 0, time.UTC))
			db := storetest.OpenAt(t, clk)
			runtime, err := outside.NewRuntime("test", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
			if err != nil {
				t.Fatal(err)
			}
			if tc.rerouted {
				runtime.Reroute("https://app.ynab.com", "http://127.0.0.1:1")
			}
			person, err := db.PersonCreate(t.Context(), store.PersonParams{Name: "Alex", Initial: "A", Color: "#7b5cd6", Role: "parent"})
			if err != nil {
				t.Fatal(err)
			}
			sealed, err := runtime.Seal(whose("ynab", person.ID), outside.NewSecret("refresh-0"))
			if err != nil {
				t.Fatal(err)
			}
			account, err := db.IntegrationAccountSave(t.Context(), "ynab", person.ID, sealed, "read", tc.standIn)
			if err != nil {
				t.Fatal(err)
			}
			d := home.Deps{DB: db, Clock: clk, Outside: runtime}
			integration := &home.Integration{Key: "ynab", OAuth: &outside.OAuth{
				AuthURL: "https://app.ynab.com/oauth/authorize", TokenURL: server.URL,
			}}
			conn := outside.NewConn("ynab", nil, outside.SecretsOf(map[string]map[string]string{
				"ynab": {"CLIENT_ID": "id", "CLIENT_SECRET": "shh"},
			}), runtime.Client())
			_, err = accessFor(d, integration, conn, account.ID)(t.Context(), true)
			system.mu.Lock()
			calls := system.issued
			system.mu.Unlock()
			if tc.works {
				if err != nil || calls != 1 {
					t.Fatalf("refresh: %v after %d calls", err, calls)
				}
				return
			}
			if !errors.Is(err, outside.ErrRevoked) || calls != 0 {
				t.Fatalf("refresh: %v after %d calls; want revoked and no call", err, calls)
			}
		})
	}
}
