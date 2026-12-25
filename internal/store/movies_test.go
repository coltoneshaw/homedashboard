package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	registerRoundTrip("62_movies", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO movie_films (tmdb_key, title, age, fetched_at) VALUES (1, 'Round trip film', 'everyone', $1)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO movie_posters (tmdb_key, poster_path, content_type, bytes, fetched_at)
			VALUES (1, '/roundtrip.jpg', 'image/jpeg', '\xffd8', $1)`, foundationAt)
		foundationExec(ctx, t, db, `INSERT INTO movie_shelves (shelf_key, synced_at) VALUES ('new', $1)`, foundationAt)
		foundationExec(ctx, t, db, `INSERT INTO movie_shelf_films (shelf_key, position, tmdb_key) VALUES ('new', 0, 1)`)
	})
}

func init() {
	registerRoundTrip("72_movie_seerr", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `INSERT INTO movie_shelves (shelf_key, synced_at) VALUES ('home', $1)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO movie_seerr_films (tmdb_key, state, seerr_status, asked_by_name, position)
			VALUES (1, 'coming', 'approved', 'tern', 0)`)
		foundationExec(ctx, t, db, `INSERT INTO movie_seerr_unread (tmdb_key, position, attempts, tried_at) VALUES (2, 0, 2, now())`)
	})
}

func init() {
	registerRoundTrip("74_movie_asks", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO movie_films (tmdb_key, title, age, fetched_at) VALUES (3, 'Asked film', 'everyone', $1)`, foundationAt)
		foundationExec(ctx, t, db, `INSERT INTO movie_asks (tmdb_key, person_id, asked_at, seerr_request) VALUES (3, NULL, $1, 7)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO movie_seerr_films (tmdb_key, state, seerr_status, asked_by_name, position, seerr_request)
			VALUES (3, 'waiting', 'pendingApproval', NULL, 1, 7)`)
	})
}

func init() {
	registerRoundTrip("76_movie_seerr_people", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO movie_seerr_people (seerr_user, person_id)
			VALUES (5, (SELECT id FROM people ORDER BY id LIMIT 1))`)
	})
}

func init() {
	registerRoundTrip("78_movie_friday", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO movie_films (tmdb_key, title, age, fetched_at) VALUES (4, 'Friday film', 'everyone', $1)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO movie_friday (friday_on, tmdb_key, person_id, picked_at)
			VALUES ('2026-12-18', 4, (SELECT id FROM people ORDER BY id LIMIT 1), $1)`, foundationAt)
	})
}

func init() {
	registerRoundTrip("102_movie_answered", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `INSERT INTO movie_answered (tmdb_key, number) VALUES (3, nextval('movie_answers_seq'))`)
		foundationExec(ctx, t, db, `INSERT INTO movie_answer_swaps (only_row, began) VALUES (true, 0)`)
	})
}
