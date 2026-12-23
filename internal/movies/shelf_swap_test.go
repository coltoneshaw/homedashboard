package movies_test

import (
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// editRows runs f on every row of a list answer; f returns false to drop it.
func editRows(f func(row map[string]any) bool) func(string, int, map[string]any) {
	return func(_ string, _ int, m map[string]any) {
		rs, _ := m["results"].([]any)
		var keep []any
		for _, r := range rs {
			if row, ok := r.(map[string]any); ok && !f(row) {
				continue
			}
			keep = append(keep, r)
		}
		m["results"] = keep
	}
}

func dropFilm(id float64) func(string, int, map[string]any) {
	return editRows(func(row map[string]any) bool { return row["id"] != id })
}

func TestAFailureInTheSwapLeavesTheOldShelfWhole(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	syncSeerr(t, env)
	first := readShelf(t, parent, "&limit=40")

	// The database refuses the new shelf after the old one was cleared.
	ctx := t.Context()
	if err := store.Exec(ctx, env.DB, "make the fill fail", `
CREATE FUNCTION refuse_shelf() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$`); err != nil {
		t.Fatal(err)
	}
	if err := store.Exec(ctx, env.DB, "make the fill fail", `
CREATE TRIGGER refuse_shelf BEFORE INSERT ON movie_shelf_films FOR EACH ROW EXECUTE FUNCTION refuse_shelf()`); err != nil {
		t.Fatal(err)
	}
	seer.set(func(s *stand) { s.listEdit = dropFilm(1101) })
	env.Clock.Advance(7 * time.Hour)
	resp := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/seerr/sync", nil)
	if resp.StatusCode == http.StatusOK {
		t.Fatal("a sync whose swap failed answered 200")
	}
	_ = resp.Body.Close()
	got := readShelf(t, env.AsParent(t), "&limit=40")
	if !slices.Equal(shelfIDs(got), standShelf) || got.SyncedAt == nil || !got.SyncedAt.Equal(*first.SyncedAt) {
		t.Fatalf("after a failed swap: %v at %v, want %v at %v", shelfIDs(got), got.SyncedAt, standShelf, first.SyncedAt)
	}
}

func TestAReaderNeverSeesAnEmptyShelfDuringASync(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	syncSeerr(t, env)
	reader := env.AsParent(t)
	if n := len(readShelf(t, reader, "&limit=40").Films); n == 0 {
		t.Fatal("the shelf is empty after the first sync")
	}

	start := make(chan struct{})
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			<-start
			for {
				select {
				case <-stop:
					return
				default:
				}
				resp := apitest.Do(t, reader, http.MethodGet, shelfPath+"&limit=40", nil)
				if resp.StatusCode != http.StatusOK {
					t.Errorf("shelf read: %d", resp.StatusCode)
					_ = resp.Body.Close()
					return
				}
				if l := apitest.Decode[wire.FilmList](t, resp); len(l.Films) == 0 {
					t.Error("a reader saw an empty shelf during a sync")
					return
				}
			}
		})
	}
	close(start)
	for range 15 {
		env.Clock.Advance(time.Hour)
		syncSeerr(t, env)
	}
	close(stop)
	wg.Wait()
}

func TestAListWriteTakesSeerrsMediaStatus(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	syncSeerr(t, env)
	state := func(id int64) (shelf, one string) {
		t.Helper()
		for _, f := range readShelf(t, parent, "&limit=40").Films {
			if f.ID == id {
				shelf = f.State
			}
		}
		resp := apitest.Do(t, parent, http.MethodGet, filmPath(int(id), ""), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return shelf, apitest.Decode[wire.Film](t, resp).State
	}
	// 1201 is just out and, in the stand-in, not on the home server yet.
	setStatus := func(st any) {
		seer.set(func(s *stand) {
			s.listEdit = editRows(func(row map[string]any) bool {
				if row["id"] == float64(1201) {
					if st == nil {
						delete(row, "mediaInfo")
					} else {
						row["mediaInfo"] = map[string]any{"status": st}
					}
				}
				return true
			})
		})
	}
	for _, tc := range []struct {
		name string
		st   any
		want string
	}{
		{"becomes available", 5, "home"},
		{"becomes processing", 3, "coming"},
		{"sent none keeps the last", nil, "coming"},
	} {
		setStatus(tc.st)
		env.Clock.Advance(time.Hour)
		syncSeerr(t, env)
		if shelf, one := state(1201); shelf != tc.want || one != tc.want {
			t.Fatalf("%s: shelf says %q, film says %q, want %q", tc.name, shelf, one, tc.want)
		}
	}
}

func TestAHostileFilmIsLeftOutAndTheRunGoesOn(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, field, val string }{
		{"NUL in the title", "title", "Bad\x00Title"},
		{"NUL in the overview", "overview", "Bad\x00 overview"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			env := seerrEnv(t, seer.URL, seerr.APIKey)
			seer.set(func(s *stand) {
				s.listEdit = editRows(func(row map[string]any) bool {
					if row["id"] == float64(1202) {
						row[tc.field] = tc.val
					}
					return true
				})
			})
			syncSeerr(t, env)
			want := slices.DeleteFunc(slices.Clone(standShelf), func(id int64) bool { return id == 1202 })
			if got := readShelf(t, env.AsParent(t), "&limit=40"); !slices.Equal(shelfIDs(got), want) {
				t.Fatalf("shelf %v, want %v", shelfIDs(got), want)
			}
		})
	}
}

func TestTheFirstRealSyncKeepsASeededFilmSeerrHasAndRemovesTheRest(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, "", seerr.APIKey)
	env.Seeded(t)
	// Seerr does not list 1207, which the seed also wrote.
	seer.set(func(s *stand) { s.listEdit = dropFilm(1207) })
	apitest.WantStatus(t, apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/seerr",
		wire.IntegrationInput{Settings: map[string]string{"address": seer.URL}}), http.StatusOK)
	syncSeerr(t, env)

	sample := func(id int64) (bool, error) {
		return store.QueryOne(t.Context(), env.DB, "is sample", store.Value[bool],
			`SELECT is_sample FROM movie_films WHERE tmdb_key = $1`, id)
	}
	if is, err := sample(1201); err != nil || is {
		t.Fatalf("film 1201: is_sample %v, err %v: want kept and no longer sample", is, err)
	}
	if _, err := sample(1207); err == nil {
		t.Fatal("seeded film 1207, on no shelf, was kept")
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodGet, filmPath(1201, ""), nil), http.StatusOK)
	n, err := store.QueryOne(t.Context(), env.DB, "count samples", store.Value[int], `SELECT count(*) FROM movie_films WHERE is_sample`)
	if err != nil || n != 0 {
		t.Fatalf("%d sample films left (%v)", n, err)
	}
}
