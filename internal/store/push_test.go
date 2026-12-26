package store_test

import (
	"context"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// pushSubscriptionInsert is one good subscription for the newest device and
// the newest person.
const pushSubscriptionInsert = `
INSERT INTO push_subscriptions (device_id, person_id, endpoint_sealed, keys_sealed, endpoint_hash, service, vapid_id, created_at, updated_at)
SELECT (SELECT max(id) FROM devices), (SELECT max(id) FROM people), 'sealed', 'sealed', 'hash-1', 'mozilla', '0123456789abcdef', now(), now()`

// pushDeliveryInsert is one good delivery of the newest notice to it.
const pushDeliveryInsert = `
INSERT INTO push_deliveries (subscription_id, notice_id, next_try_at, created_at, updated_at)
SELECT (SELECT max(id) FROM push_subscriptions), (SELECT max(id) FROM notices), now(), now(), now()`

// seedPush puts one row in each of the tables for notices on phones.
func seedPush(ctx context.Context, t *testing.T, db *store.DB) {
	t.Helper()
	if _, err := db.PersonCreate(ctx, store.PersonParams{
		Name: "Push person", Initial: "P", Color: "#a1b2c3", Role: "kid", SortOrder: 90, Active: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DeviceCreate(ctx, store.DeviceParams{
		Name: "Push phone", Kind: "browser", LayoutMode: "auto", ColorScheme: "auto", TokenHash: "hash-push-phone",
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := db.NoticeRaise(ctx, store.NoticeParams{
		Type: "movies.push", Kind: "event", Level: "attention", Title: "A film is ready", Count: 1,
	}); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		pushSubscriptionInsert,
		pushDeliveryInsert,
		`INSERT INTO push_state (id, notices_read_to, updated_at) VALUES (1, 0, now())`,
	} {
		if err := db.ExecForTest(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
}

func init() {
	registerRoundTrip("114_push", seedPush)
}

func TestThePushTablesRefuseWhatCannotBe(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, sql, constraint string
	}{
		{"a second person on a device", strings.Replace(pushSubscriptionInsert, "hash-1", "hash-2", 1), "push_subscriptions_device_key"},
		{"an address twice", `INSERT INTO push_subscriptions (device_id, person_id, endpoint_sealed, keys_sealed, endpoint_hash, service, vapid_id, created_at, updated_at)
			SELECT (SELECT min(id) FROM devices), person_id, 'sealed', 'sealed', endpoint_hash, service, vapid_id, now(), now() FROM push_subscriptions`, "push_subscriptions_endpoint_key"},
		{"no address", `UPDATE push_subscriptions SET endpoint_sealed = ''`, "push_subscriptions_endpoint_check"},
		{"no keys", `UPDATE push_subscriptions SET keys_sealed = ''`, "push_subscriptions_keys_check"},
		{"a service not on the list", `UPDATE push_subscriptions SET service = 'microsoft'`, "push_subscriptions_service_check"},
		{"a malformed key id", `UPDATE push_subscriptions SET vapid_id = 'short'`, "push_subscriptions_vapid_check"},
		{"failures with no first one", `UPDATE push_subscriptions SET failures = 1`, "push_subscriptions_failures_check"},
		{"a notice twice to one phone", pushDeliveryInsert, "push_deliveries_subscription_notice_key"},
		{"an unknown state", `UPDATE push_deliveries SET state = 'lost'`, "push_deliveries_state_check"},
		{"a token with no time", `UPDATE push_deliveries SET token_hash = 'hash'`, "push_deliveries_token_check"},
		{"sent with no time", `UPDATE push_deliveries SET state = 'sent'`, "push_deliveries_sent_check"},
		{"a second state row", `INSERT INTO push_state (id, notices_read_to, updated_at) VALUES (2, 0, now())`, "push_state_id_check"},
		{"quiet hours with no end", `UPDATE household_settings SET push_quiet_to = NULL`, "household_settings_push_quiet_check"},
	}
	db := storetest.Open(t)
	ctx := t.Context()
	// An older device with no subscription, for the address used twice.
	foundationDevice(t, db, "Hall", "hash-push-hall")
	seedPush(ctx, t, db)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := db.ExecForTest(t.Context(), tt.sql)
			if err == nil || !strings.Contains(err.Error(), tt.constraint) {
				t.Fatalf("got %v, want a refusal by %s", err, tt.constraint)
			}
		})
	}
}

func TestAPushSubscriptionGoesWithItsDevice(t *testing.T) {
	t.Parallel()
	for _, table := range []string{"devices", "people"} {
		t.Run(table, func(t *testing.T) {
			t.Parallel()
			db := storetest.Open(t)
			ctx := t.Context()
			seedPush(ctx, t, db)
			if err := db.ExecForTest(ctx, `DELETE FROM `+table); err != nil {
				t.Fatal(err)
			}
			rows, err := db.RowsForTest(ctx, `SELECT id::text FROM push_subscriptions UNION ALL SELECT id::text FROM push_deliveries`)
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != 0 {
				t.Fatalf("%d rows left after the delete, want none", len(rows))
			}
		})
	}
}
