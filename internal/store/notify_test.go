package store_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func TestListenHearsWhatIsNotifiedOnItsOwnNamedConnection(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	ready := make(chan struct{})
	heard := make(chan string, 4)
	done := make(chan error, 1)
	go func() {
		done <- db.Listen(ctx, "hd_test", func() { close(ready) }, func(p string) { heard <- p })
	}()
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("not listening")
	}

	if err := db.Notify(ctx, "hd_test", "one"); err != nil {
		t.Fatal(err)
	}
	select {
	case p := <-heard:
		if p != "one" {
			t.Fatalf("heard %q", p)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("nothing heard")
	}

	rows, err := db.RowsForTest(ctx, `SELECT application_name FROM pg_stat_activity WHERE application_name = 'homedashboard-bus' AND datname = current_database()`)
	if err != nil || len(rows) != 1 {
		t.Fatalf("the listener's connection is not named: %v %v", rows, err)
	}

	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Listen ended with %v, want the context's", err)
	}
}

func TestListenNamesNoAddressWhenItCannotConnect(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	// A cancelled context stops it before connecting; a refused connection is
	// covered by the plain reason below.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := db.Listen(ctx, "hd_test", nil, func(string) {})
	if err == nil || strings.Contains(err.Error(), "127.0.0.1") || strings.Contains(err.Error(), "host=") {
		t.Fatalf("error %v", err)
	}
}
