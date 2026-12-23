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
