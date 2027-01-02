package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	// 00141_people_contacts.sql: a contact outside the house with a birthday.
	registerRoundTrip("141_contacts", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `INSERT INTO contacts (name, who, created_at, updated_at) VALUES ('Rose', 'A neighbor', $1, $1)`, foundationAt)
		foundationExec(ctx, t, db, `INSERT INTO contact_dates (contact_id, kind, month, day, year, created_at)
			SELECT id, 'birthday', 2, 29, 1948, $1 FROM contacts`, foundationAt)
	})
}
