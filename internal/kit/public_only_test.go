package kit_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func outsideDeps(t *testing.T, declared ...home.Integration) home.Deps {
	t.Helper()
	runtime, err := outside.NewRuntime("test", "")
	if err != nil {
		t.Fatal(err)
	}
	now := clock.Fixed(time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC))
	return home.Deps{
		DB: storetest.Open(t), Clock: now, Bus: events.NewBus(now, nil), Outside: runtime,
		Src: &home.Sources{
			Integrations: declared,
			ModuleOn:     func(context.Context, string) (bool, error) { return true, nil },
		},
	}
}

// A system declared PublicOnly never reaches an address inside the house.
func TestAPublicOnlySystemNeverReachesTheHouse(t *testing.T) {
	t.Parallel()
	var reached atomic.Int32
	inside := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached.Add(1) }))
	t.Cleanup(inside.Close)
	d := outsideDeps(t, home.Integration{Key: "beacon", Name: "Beacon", PublicOnly: true})
	conn, err := kit.Connect(t.Context(), d, "beacon")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Bytes(t.Context(), outside.Call{URL: inside.URL}); !errors.Is(err, outside.ErrUnreachable) {
		t.Errorf("a call inside the house answered %v", err)
	}
	if n := reached.Load(); n != 0 {
		t.Errorf("the server inside the house was reached %d times", n)
	}
}

// A call that hides its path leaves it out of the Admin log, worked or not.
func TestAHiddenPathIsNotInTheAdminLog(t *testing.T) {
	t.Parallel()
	const marker = "marker-7f3d91c2"
	for _, status := range []int{http.StatusCreated, http.StatusGone} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
			t.Cleanup(server.Close)
			d := outsideDeps(t, home.Integration{Key: "beacon", Name: "Beacon"})
			conn, err := kit.Connect(t.Context(), d, "beacon")
			if err != nil {
				t.Fatal(err)
			}
			ctx, trace := kit.Traced(t.Context())
			_, callErr := conn.Bytes(ctx, outside.Call{
				Method: http.MethodPost, URL: server.URL + "/" + marker, Raw: []byte("x"),
				ContentType: "application/octet-stream", HidePath: true, NoNote: true, Most: 1024,
			})
			if (callErr != nil) != (status == http.StatusGone) {
				t.Fatalf("the call answered %v", callErr)
			}
			kit.Record(ctx, d, kit.Entry{
				Module: "beacon", Kind: "send", Source: kit.SourceSync, Title: "Sent", Err: callErr, Calls: trace,
			})
			entries, err := d.DB.LogEntries(ctx, store.LogFilter{Limit: 10})
			if err != nil || len(entries) != 1 {
				t.Fatalf("logged %d entries, %v", len(entries), err)
			}
			steps := fmt.Sprintf("%+v", entries[0].Steps)
			said := entries[0].Title + entries[0].Detail + entries[0].Error + steps
			if strings.Contains(said, marker) {
				t.Errorf("the log has the path: %s", said)
			}
			if !strings.Contains(steps, "POST") {
				t.Errorf("the log lost the call itself: %s", steps)
			}
		})
	}
}
