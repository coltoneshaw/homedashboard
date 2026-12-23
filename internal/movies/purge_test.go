package movies

import (
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

var start = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

func world(t *testing.T) (*Service, *store.DB, *clock.Manual) {
	t.Helper()
	clk := clock.Fixed(start)
	db := storetest.OpenAt(t, clk)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(home.Deps{DB: db, Clock: clk, Log: log, Bus: events.NewBus(clk, log)}), db, clk
}

func ptr[T any](v T) *T { return &v }

func film(id int64, title string, fetched time.Time) Film {
	return Film{ID: id, Title: title, Age: AgeEveryone, FetchedAt: fetched}
}

func addPoster(t *testing.T, db *store.DB, id int64, fetched time.Time) {
	t.Helper()
	err := store.Exec(t.Context(), db, "test poster",
		`INSERT INTO movie_posters (tmdb_key, poster_path, content_type, bytes, fetched_at) VALUES ($1, '/abc.jpg', 'image/jpeg', '\xffd8', $2)`, id, fetched)
	if err != nil {
		t.Fatal(err)
	}
}

func count(t *testing.T, db *store.DB, table string) int {
	t.Helper()
	n, err := store.QueryOne(t.Context(), db, "count", store.Value[int], `SELECT count(*) FROM `+table)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func logged(t *testing.T, db *store.DB) int {
	t.Helper()
	entries, err := db.LogEntries(t.Context(), store.LogFilter{Module: ID, Kind: "purge", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	return len(entries)
}

func TestThePurgeKeepsNothingOlderThan150Days(t *testing.T) {
	t.Parallel()
	s, db, clk := world(t)
	ctx := t.Context()
	day := 24 * time.Hour
	for _, f := range []Film{
		film(1, "Old", start.Add(-151*day)),
		film(2, "Edge", start.Add(-149*day)),
		film(3, "New", start),
	} {
		if err := upsertFilm(ctx, db, f); err != nil {
			t.Fatal(err)
		}
	}
	addPoster(t, db, 1, start.Add(-151*day))
	addPoster(t, db, 2, start.Add(-151*day)) // fresh film, stale bytes
	addPoster(t, db, 3, start)

	if err := s.Purge(ctx); err != nil {
		t.Fatal(err)
	}
	if got := count(t, db, "movie_films"); got != 2 {
		t.Fatalf("films after the purge = %d, want 2", got)
	}
	if _, err := getFilm(ctx, db, 1); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("the old film: %v, want ErrNotFound", err)
	}
	if got := count(t, db, "movie_posters"); got != 1 {
		t.Fatalf("posters after the purge = %d, want only the new one", got)
	}
	if got := logged(t, db); got != 1 {
		t.Fatalf("log entries = %d, want 1", got)
	}

	// Nothing to do: nothing said.
	if err := s.Purge(ctx); err != nil || logged(t, db) != 1 {
		t.Fatalf("a purge with nothing to delete: %v, %d entries", err, logged(t, db))
	}

	// Time passes: the rest ages out.
	clk.Advance(200 * day)
	if err := s.Purge(ctx); err != nil {
		t.Fatal(err)
	}
	if got := count(t, db, "movie_films") + count(t, db, "movie_posters"); got != 0 {
		t.Fatalf("rows left after 200 more days: %d", got)
	}
}

func TestAFilmALaterTableNeedsSurvivesThePurge(t *testing.T) {
	t.Parallel()
	s, db, _ := world(t)
	ctx := t.Context()
	old := start.Add(-300 * 24 * time.Hour)
	for _, id := range []int64{1, 2} {
		if err := upsertFilm(ctx, db, film(id, "Old", old)); err != nil {
			t.Fatal(err)
		}
	}
	// What a later job's table does: point at the film and restrict.
	exec := func(sql string) {
		t.Helper()
		if err := store.Exec(ctx, db, "test", sql); err != nil {
			t.Fatal(err)
		}
	}
	exec(`CREATE TABLE movie_test_holds (id BIGINT PRIMARY KEY REFERENCES movie_films (tmdb_key) ON DELETE RESTRICT)`)
	exec(`INSERT INTO movie_test_holds VALUES (1)`)

	if err := s.Purge(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := getFilm(ctx, db, 1); err != nil {
		t.Fatalf("the held film: %v", err)
	}
	if _, err := getFilm(ctx, db, 2); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("the free film: %v, want ErrNotFound", err)
	}
}

func TestFilmQueries(t *testing.T) {
	t.Parallel()
	_, db, _ := world(t)
	ctx := t.Context()
	released := time.Date(1995, 11, 22, 0, 0, 0, 0, time.UTC)
	detail := start

	// A detail read classes the film.
	rated := Film{
		ID: 7, Title: "Toy Story", ReleaseDate: &released, RuntimeMin: ptr(81), Certification: ptr("G"),
		Age: AgeEveryone, Overview: ptr("Toys."), PosterPath: ptr("/abc.jpg"), FetchedAt: start, DetailFetchedAt: &detail,
	}
	if err := upsertFilm(ctx, db, rated); err != nil {
		t.Fatal(err)
	}
	got, err := getFilm(ctx, db, 7)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Toy Story" || got.Age != AgeEveryone || *got.Certification != "G" || *got.RuntimeMin != 81 ||
		!got.ReleaseDate.Equal(released) || got.DetailFetchedAt == nil || got.IsSample {
		t.Fatalf("read back: %+v", got)
	}

	// A list sees the film again with no detail: what the detail found stays.
	later := start.Add(time.Hour)
	if err := upsertFilm(ctx, db, Film{ID: 7, Title: "Toy Story (1995)", Age: AgeGrownUps, FetchedAt: later}); err != nil {
		t.Fatal(err)
	}
	got, _ = getFilm(ctx, db, 7)
	if got.Title != "Toy Story (1995)" || got.Age != AgeEveryone || got.Certification == nil || *got.RuntimeMin != 81 ||
		got.DetailFetchedAt == nil || !got.FetchedAt.Equal(later) {
		t.Fatalf("after a list wrote it: %+v", got)
	}

	// An adult flag makes it grown-ups whatever age was given.
	if err := upsertFilm(ctx, db, Film{ID: 8, Title: "Adult", Age: AgeEveryone, Adult: true, FetchedAt: start}); err != nil {
		t.Fatal(err)
	}
	if a, _ := getFilm(ctx, db, 8); a.Age != AgeGrownUps {
		t.Fatalf("adult film age = %q", a.Age)
	}

	// Many, in the order asked, leaving out what is not kept.
	if err := upsertFilm(ctx, db, film(9, "Nine", start)); err != nil {
		t.Fatal(err)
	}
	many, err := getFilms(ctx, db, []int64{9, 404, 7})
	if err != nil || len(many) != 2 || many[0].ID != 9 || many[1].ID != 7 {
		t.Fatalf("getFilms = %+v, %v", many, err)
	}
	none, err := getFilms(ctx, db, nil)
	if err != nil || none == nil || len(none) != 0 {
		t.Fatalf("getFilms(nil) = %v, %v", none, err)
	}
	if _, err := getFilm(ctx, db, 404); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a film not kept: %v", err)
	}

	// The schema holds what the wire will rely on.
	for _, bad := range []Film{
		{ID: 0, Title: "x", Age: AgeEveryone, FetchedAt: start},
		{ID: 10, Title: "", Age: AgeEveryone, FetchedAt: start},
		{ID: 10, Title: "x", Age: "kids", FetchedAt: start},
		{ID: 10, Title: "x", Age: AgeEveryone, PosterPath: ptr("/../x.jpg"), FetchedAt: start},
		{ID: 10, Title: "x", Age: AgeEveryone, Certification: ptr("TOO-LONG-1"), FetchedAt: start},
	} {
		if err := upsertFilm(ctx, db, bad); err == nil {
			t.Errorf("the schema took %+v", bad)
		}
	}
}
