package store_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	registerRoundTrip("84_calendar_leave_alerts", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO calendar_leave_alerts (subject, said_hash, starts_at, raised_at)
			VALUES ('event-1-1797000000', $1, $2, $3)`,
			strings.Repeat("a", 64), foundationAt.Add(time.Hour), foundationAt)
	})
}
