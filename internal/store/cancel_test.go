package store_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// TestCanceledContextKeepsItsCause holds that an error caused by the caller's
// context ending still says so after the store has mapped it, before and
// during a statement, through every helper and a transaction.
func TestCanceledContextKeepsItsCause(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	one := func(r store.Row) (int, error) { return store.Value[int](r) }

	type run func(ctx context.Context) error
	sleep := `SELECT 1 FROM pg_sleep(5)`
	helpers := []struct {
		name string
		do   run
	}{
		{"QueryOne", func(ctx context.Context) error {
			_, err := store.QueryOne(ctx, db, "one", one, sleep)
			return err
		}},
		{"QueryAll", func(ctx context.Context) error {
			_, err := store.QueryAll(ctx, db, "all", one, sleep)
			return err
		}},
		{"Exec", func(ctx context.Context) error { return store.Exec(ctx, db, "exec", sleep) }},
		{"ExecOne", func(ctx context.Context) error { return store.ExecOne(ctx, db, "execone", sleep) }},
		{"InTx", func(ctx context.Context) error {
			return db.InTx(ctx, func(tx store.Tx) error { return store.Exec(ctx, tx, "in tx", sleep) })
		}},
	}
	whens := []struct {
		name   string
		cancel func() (context.Context, context.CancelFunc)
		want   error
	}{
		{"before", func() (context.Context, context.CancelFunc) {
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			return ctx, cancel
		}, context.Canceled},
		{"during", func() (context.Context, context.CancelFunc) {
			ctx, cancel := context.WithCancel(t.Context())
			time.AfterFunc(150*time.Millisecond, cancel)
			return ctx, cancel
		}, context.Canceled},
		{"deadline during", func() (context.Context, context.CancelFunc) {
			return context.WithTimeout(t.Context(), 150*time.Millisecond)
		}, context.DeadlineExceeded},
	}
	for _, h := range helpers {
		for _, w := range whens {
			t.Run(h.name+" "+w.name, func(t *testing.T) {
				ctx, cancel := w.cancel()
				defer cancel()
				err := h.do(ctx)
				if !errors.Is(err, w.want) {
					t.Fatalf("got %v, want it to wrap %v", err, w.want)
				}
			})
		}
	}
}

// TestAStatementTheServerStopsIsStillAFault holds the other half: Postgres
// stopping a statement (its own timeout, an admin's cancel) while the
// caller's context is live is not the caller leaving, so it must not read as
// a cancel.
func TestAStatementTheServerStopsIsStillAFault(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	err := db.InTx(t.Context(), func(tx store.Tx) error {
		if err := store.Exec(t.Context(), tx, "set timeout", `SET LOCAL statement_timeout = '100ms'`); err != nil {
			return err
		}
		return store.Exec(t.Context(), tx, "sleep", `SELECT pg_sleep(5)`)
	})
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) ||
		!strings.Contains(err.Error(), "SQLSTATE 57014") {
		t.Fatalf("got %v, want an opaque 57014 that is no cancel", err)
	}
}

// TestDriverErrorsAreCancelsOnlyForACanceledCaller holds pgErr's rule: what
// the driver says is the caller leaving only when the caller's context is
// done, and a Postgres answer that is a fault in its own right stays one.
func TestDriverErrorsAreCancelsOnlyForACanceledCaller(t *testing.T) {
	t.Parallel()
	gone, cancel := context.WithCancel(t.Context())
	cancel()
	late, cancelLate := context.WithTimeout(t.Context(), time.Nanosecond)
	defer cancelLate()
	<-late.Done()

	tests := []struct {
		name         string
		ctx          func() context.Context
		code         string
		plain        error
		wantCanceled bool
		wantDeadline bool
	}{
		{"query_canceled, caller gone", func() context.Context { return gone }, "57014", nil, true, false},
		{"query_canceled, caller's deadline passed", func() context.Context { return late }, "57014", nil, false, true},
		{"query_canceled, caller live", t.Context, "57014", nil, false, false},
		{"closed connection, caller gone", func() context.Context { return gone }, "", errors.New("conn closed"), true, false},
		{"closed connection, caller live", t.Context, "", errors.New("conn closed"), false, false},
		{"a real fault, caller gone", func() context.Context { return gone }, "42P01", nil, false, false},
		{"a constraint, caller gone", func() context.Context { return gone }, "23505", nil, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := store.MapDriverError(tc.ctx(), tc.code, tc.plain)
			if got := errors.Is(err, context.Canceled); got != tc.wantCanceled {
				t.Errorf("Is(Canceled) = %v, want %v: %v", got, tc.wantCanceled, err)
			}
			if got := errors.Is(err, context.DeadlineExceeded); got != tc.wantDeadline {
				t.Errorf("Is(DeadlineExceeded) = %v, want %v: %v", got, tc.wantDeadline, err)
			}
		})
	}
}
