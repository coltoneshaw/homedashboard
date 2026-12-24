package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	registerRoundTrip("75_person_log", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO person_log_entries (person_id, happened_at, module, kind, title, actor_id, audience, thing,
				link_module, link_key, created_at)
			SELECT id, $1, 'chores', 'done', 'Done: Feed the cat (+1 star)', id, 'everyone', 'chores.race',
				'chores', '1', $1 FROM people ORDER BY id LIMIT 1`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO person_log_seens (person_id, seen_at, updated_at) SELECT id, $1, $1 FROM people ORDER BY id LIMIT 1`,
			foundationAt)
	})
}
