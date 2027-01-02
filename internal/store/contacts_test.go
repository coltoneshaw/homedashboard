package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	// 00142_contacts.sql: a contact outside the house with a birthday.
	registerRoundTrip("142_contacts", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `INSERT INTO contacts (name, who, created_at, updated_at) VALUES ('Rose', 'A neighbor', $1, $1)`, foundationAt)
		foundationExec(ctx, t, db, `INSERT INTO contact_dates (contact_id, kind, month, day, year, created_at)
			SELECT id, 'birthday', 2, 29, 1948, $1 FROM contacts`, foundationAt)
	})
	// 00144_contact_details.sql: the contact gains a group, a relation and its
	// private part.
	registerRoundTrip("144_contact_details", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `UPDATE contacts SET contact_group = 'family', as_their = 'mother',
			related_to_id = (SELECT min(id) FROM people), likes = 'Tea', allergies = 'No nuts'`)
		foundationExec(ctx, t, db, `INSERT INTO contact_details (contact_id, phone, email, updated_at)
			SELECT id, '555-0100', 'rose@example.com', $1 FROM contacts`, foundationAt)
	})
	registerRoundTrip("145_contact_touches", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `UPDATE contacts SET every_weeks = 4`)
		foundationExec(ctx, t, db, `INSERT INTO contact_touches (contact_id, kind, day, by_id, created_at)
			SELECT id, 'call', DATE '2026-12-20', (SELECT min(id) FROM people), $1 FROM contacts`, foundationAt)
	})
}

// The schema holds the private part's limits, the new fields' choices, the
// rhythm and the touches as well as the wire.
func TestTheSchemaHoldsTheContactDetails(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	if err := db.ExecForTest(ctx, `INSERT INTO contacts (name, created_at, updated_at) VALUES ('Rose', now(), now())`); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, sql string }{
		{"an empty part", `INSERT INTO contact_details (contact_id, updated_at) SELECT id, now() FROM contacts`},
		{"an email without an at", `INSERT INTO contact_details (contact_id, email, updated_at) SELECT id, 'rose', now() FROM contacts`},
		{"a phone too long", `INSERT INTO contact_details (contact_id, phone, updated_at) SELECT id, repeat('5', 41), now() FROM contacts`},
		{"an untrimmed address", `INSERT INTO contact_details (contact_id, address, updated_at) SELECT id, ' 1 Lane', now() FROM contacts`},
		{"notes too long", `INSERT INTO contact_details (contact_id, notes, updated_at) SELECT id, repeat('a', 2001), now() FROM contacts`},
		{"a group not on the list", `UPDATE contacts SET contact_group = 'club'`},
		{"asTheir too long", `UPDATE contacts SET as_their = repeat('a', 41)`},
		{"likes too long", `UPDATE contacts SET likes = repeat('a', 201)`},
		{"a rhythm of no weeks", `UPDATE contacts SET every_weeks = 0`},
		{"a rhythm past a year", `UPDATE contacts SET every_weeks = 53`},
		{"a touch not a call or a visit", `INSERT INTO contact_touches (contact_id, kind, day, created_at) SELECT id, 'letter', DATE '2026-12-20', now() FROM contacts`},
		{"a touch with no day", `INSERT INTO contact_touches (contact_id, kind, created_at) SELECT id, 'call', now() FROM contacts`},
	} {
		if err := db.ExecForTest(ctx, tc.sql); err == nil {
			t.Errorf("%s was kept", tc.name)
		}
	}
	if err := db.ExecForTest(ctx, `INSERT INTO contact_details (contact_id, phone, updated_at) SELECT id, '555-0100', now() FROM contacts`); err != nil {
		t.Errorf("a phone alone was refused: %v", err)
	}
	// A contact's calls and visits go with it.
	if err := db.ExecForTest(ctx, `INSERT INTO contact_touches (contact_id, kind, day, created_at) SELECT id, 'visit', DATE '2026-12-20', now() FROM contacts`); err != nil {
		t.Fatalf("a visit was refused: %v", err)
	}
	if err := db.ExecForTest(ctx, `DELETE FROM contacts`); err != nil {
		t.Errorf("a contact with a visit could not be removed: %v", err)
	}
}
