package movies_test

import (
	"net/http"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The stand-in's shelf, in the order the sync writes it: the six films just
// out in the order Seerr lists them, then the six coming, soonest first.
var standShelf = []int64{1101, 1103, 1201, 1202, 1203, 1204, 1205, 1104, 1105, 1206, 1207, 1102}

// mirrorFilms is how many films the stand-in's requests and library name:
// the Sync reads each in full once.
const mirrorFilms = 12

const shelfPath = "/api/v1/movies/films?shelf=new"

func syncSeerr(t *testing.T, env *apitest.Env) {
	t.Helper()
	resp := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/seerr/sync", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
}

func readShelf(t *testing.T, c *apitest.Client, query string) wire.FilmList {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, shelfPath+query, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.FilmList](t, resp)
}

func shelfIDs(l wire.FilmList) []int64 {
	out := make([]int64, 0, len(l.Films))
	for _, f := range l.Films {
		out = append(out, f.ID)
	}
	return out
}

func TestTheSyncFillsTheShelf(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)

	if l := readShelf(t, parent, ""); len(l.Films) != 0 || l.SyncedAt != nil || l.Kept {
		t.Fatalf("before the first sync: %+v", l)
	}
	syncSeerr(t, env)
	got := readShelf(t, parent, "&limit=40")
	if !slices.Equal(shelfIDs(got), standShelf) || got.SyncedAt == nil || !got.SyncedAt.Equal(apitest.Now) || got.Kept {
		t.Fatalf("shelf %v syncedAt %v kept %v, want %v", shelfIDs(got), got.SyncedAt, got.Kept, standShelf)
	}
	for _, f := range got.Films {
		if f.IsFriday || f.AskedBy != nil || (f.ID != 1105 && f.PosterVersion == nil) || (f.ID == 1105 && f.PosterVersion != nil) {
			t.Errorf("film %d: %+v", f.ID, f)
		}
	}
	// The details came with it: the age is the certification's.
	byID := map[int64]wire.Film{}
	for _, f := range got.Films {
		byID[f.ID] = f
	}
	if byID[1105].Age != "everyone" || byID[1201].Age != "sevenUp" || byID[1206].Age != "grownUps" ||
		byID[1201].Certification == nil || *byID[1201].Certification != "PG" || byID[1201].RuntimeMin == nil {
		t.Fatalf("details: %+v %+v", byID[1201], byID[1206])
	}
	if n := seer.count("list"); n != 2 {
		t.Fatalf("the sync made %d list calls, want 2", n)
	}
	// The limit cuts after the order.
	if l := readShelf(t, parent, "&limit=3"); !slices.Equal(shelfIDs(l), standShelf[:3]) {
		t.Fatalf("limit 3: %v", shelfIDs(l))
	}
	for _, q := range []string{"?shelf=new&limit=0", "?shelf=new&limit=101", "?shelf=new&limit=x", "?shelf=declined", "?shelf=Home"} {
		resp := apitest.Do(t, parent, http.MethodGet, "/api/v1/movies/films"+q, nil)
		if resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("%s: %d, want 422", q, resp.StatusCode)
		}
		_ = resp.Body.Close()
	}
	// The sync keeps a shelf film's poster, so a first open asks Seerr for none.
	fetched := seer.count("poster")
	if fetched == 0 {
		t.Fatal("the sync kept no posters")
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, filmPath(1201, "/poster"), nil), http.StatusOK)
	if n := seer.count("poster"); n != fetched {
		t.Fatalf("a first open of a shelf poster asked Seerr again: %d calls, want %d", n, fetched)
	}
}

func TestEachReaderSeesTheFilmsTheyMay(t *testing.T) {
	t.Parallel()
	// Everyone's and 7 and up are open at the start; Grown-ups is closed.
	kids := []int64{1201, 1202, 1203, 1204, 1205, 1105, 1207}
	type rule struct {
		thing string
		in    func(fi int64) wire.VisibilityInput
	}
	parents := func(int64) wire.VisibilityInput { return wire.VisibilityInput{Audience: "parents"} }
	fiOnly := func(fi int64) wire.VisibilityInput {
		return wire.VisibilityInput{Audience: "people", PersonIDs: []int64{fi}}
	}
	for _, tc := range []struct {
		name  string
		rules []rule
		// want is what each reader sees, and kept is whether they are told
		// something was left out.
		parent, kid, wall, wren []int64
	}{
		{"as it starts", nil, standShelf, kids, kids, kids},
		{"Grown-ups open to Fi", []rule{{"movies.films.grownups", fiOnly}}, standShelf, standShelf, kids, kids},
		{"7 and up closed", []rule{{"movies.films.sevenup", parents}}, standShelf, []int64{1105}, []int64{1105}, []int64{1105}},
		{"Films closed", []rule{{"movies.films", parents}}, standShelf, nil, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			env := seerrEnv(t, seer.URL, seerr.APIKey)
			fi, wren := env.Person(t, "Fi").ID, env.Person(t, "Wren").ID
			syncSeerr(t, env)
			for _, r := range tc.rules {
				setRule(t, env, r.thing, r.in(fi))
			}
			for who, want := range map[string][]int64{"parent": tc.parent, "kid": tc.kid, "wall": tc.wall, "wren": tc.wren} {
				c := map[string]*apitest.Client{"parent": env.AsParent(t), "kid": env.AsPerson(t, fi), "wall": env.AsDevice(t), "wren": env.AsPerson(t, wren)}[who]
				got := readShelf(t, c, "&limit=40")
				wantKept := !slices.Equal(want, standShelf)
				if !slices.Equal(shelfIDs(got), want) || got.Kept != wantKept {
					t.Errorf("%s sees %v (kept %v), want %v (kept %v)", who, shelfIDs(got), got.Kept, want, wantKept)
				}
			}
		})
	}
}

func TestWithoutSeerrTheShelfIsEmpty(t *testing.T) {
	t.Parallel()
	env := seerrEnv(t, "", "")
	for name, c := range map[string]*apitest.Client{"parent": env.AsParent(t), "wall": env.AsDevice(t)} {
		l := readShelf(t, c, "")
		if len(l.Films) != 0 || l.SyncedAt != nil || l.Kept {
			t.Errorf("%s: %+v", name, l)
		}
	}
	// Set up with no key is the same.
	env = seerrEnv(t, "http://seerr.invalid", "")
	if l := readShelf(t, env.AsParent(t), ""); len(l.Films) != 0 || l.SyncedAt != nil {
		t.Errorf("no key: %+v", l)
	}
}

func TestSeerrDownKeepsTheLastShelf(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	syncSeerr(t, env)
	first := readShelf(t, parent, "&limit=40")

	seer.set(func(s *stand) { s.down = true })
	env.Clock.Advance(7 * time.Hour)
	// Seerr is down: the sync fails, and says so.
	resp := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/seerr/sync", nil)
	if resp.StatusCode == http.StatusOK {
		t.Fatal("a sync against a Seerr that is down answered 200")
	}
	_ = resp.Body.Close()
	got := readShelf(t, env.AsParent(t), "&limit=40")
	if !slices.Equal(shelfIDs(got), standShelf) || got.SyncedAt == nil || !got.SyncedAt.Equal(*first.SyncedAt) {
		t.Fatalf("after a failed sync: %v at %v, want %v at %v", shelfIDs(got), got.SyncedAt, standShelf, first.SyncedAt)
	}
}

func TestAFilmLeavingTheListLeavesTheShelfAndKeepsItsRow(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	syncSeerr(t, env)
	rows := filmRows(t, env)

	seer.set(func(s *stand) {
		s.listEdit = func(_ string, _ int, m map[string]any) {
			rs, _ := m["results"].([]any)
			var keep []any
			for _, r := range rs {
				if row, ok := r.(map[string]any); ok && row["id"] == float64(1101) {
					continue
				}
				keep = append(keep, r)
			}
			m["results"] = keep
		}
	})
	env.Clock.Advance(7 * time.Hour)
	syncSeerr(t, env)
	want := slices.DeleteFunc(slices.Clone(standShelf), func(id int64) bool { return id == 1101 })
	if got := readShelf(t, env.AsParent(t), "&limit=40"); !slices.Equal(shelfIDs(got), want) {
		t.Fatalf("shelf %v, want %v", shelfIDs(got), want)
	}
	if n := filmRows(t, env); n != rows {
		t.Fatalf("%d film rows, want %d kept for the purge", n, rows)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodGet, filmPath(1101, ""), nil), http.StatusOK)
}

func TestTheShelfReadsAreBounded(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	// Every list claims ten pages and sends 50 made-up films a page.
	seer.set(func(s *stand) {
		s.listEdit = func(path string, page int, m map[string]any) {
			m["totalPages"] = 10
			rows := make([]any, 0, 50)
			base := 7000 + page*100
			if path == "/api/v1/discover/movies/upcoming" {
				base += 50000
			}
			for i := range 50 {
				id := base + i
				rows = append(rows, map[string]any{
					"id": id, "mediaType": "movie", "title": "Made up " + strconv.Itoa(id), "releaseDate": "2026-12-20",
					"posterPath": "/p" + strconv.Itoa(id) + ".jpg", "adult": false,
				})
			}
			m["results"] = rows
		}
	})
	syncSeerr(t, env)
	if n := seer.count("list"); n != 4 {
		t.Fatalf("the sync made %d list calls, want 4 (2 pages of each of 2 lists)", n)
	}
	got := readShelf(t, parent, "&limit=40")
	if len(got.Films) != 40 {
		t.Fatalf("%d films on the shelf, want 40", len(got.Films))
	}
	if n := seer.count("movie"); n != 20+mirrorFilms {
		t.Fatalf("the sync read %d film details, want %d (20 for the shelf)", n, 20+mirrorFilms)
	}
	// The next run reads the rest of the shelf.
	env.Clock.Advance(7 * time.Hour)
	syncSeerr(t, env)
	if n := seer.count("movie"); n != 40+mirrorFilms {
		t.Fatalf("two syncs read %d film details, want %d (40 for the shelf)", n, 40+mirrorFilms)
	}
}

func TestShelfFilmsAreReadAgainBeforeTheyAreTooOld(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	syncSeerr(t, env)
	if n := seer.count("movie"); n != len(standShelf)+mirrorFilms {
		t.Fatalf("first sync read %d details, want %d", n, len(standShelf)+mirrorFilms)
	}
	env.Clock.Advance(29 * 24 * time.Hour)
	syncSeerr(t, env)
	if n := seer.count("movie"); n != len(standShelf)+mirrorFilms {
		t.Fatalf("details read again at 29 days: %d", n)
	}
	env.Clock.Advance(2 * 24 * time.Hour)
	syncSeerr(t, env)
	// The stand-in's own dates stand still, so the window of films just out
	// has moved on and some have left the shelf: every film still on it was
	// read again.
	on := len(readShelf(t, env.AsParent(t), "&limit=40").Films)
	if n := seer.count("movie"); on == 0 || n != len(standShelf)+mirrorFilms+on+mirrorFilms {
		t.Fatalf("details after 31 days: %d, want %d (%d on the shelf)", n, len(standShelf)+mirrorFilms+on+mirrorFilms, on)
	}
	fresh, err := store.QueryOne(t.Context(), env.DB, "refreshed films", store.Value[int], `
SELECT count(*) FROM movie_films f JOIN movie_shelf_films s ON s.tmdb_key = f.tmdb_key
WHERE f.fetched_at > $1`, apitest.Now.Add(30*24*time.Hour))
	if err != nil || fresh != on {
		t.Fatalf("%d of %d shelf films were refreshed (%v)", fresh, on, err)
	}
}

func TestASeededShelfHasPostersAndTheFirstRealSyncReplacesIt(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, "", seerr.APIKey)
	env.Seeded(t)
	wall := env.AsDevice(t)

	// Seeded, with no Seerr at all: films and posters through the same routes.
	got := readShelf(t, wall, "&limit=40")
	if len(got.Films) != 6 || got.SyncedAt == nil {
		t.Fatalf("seeded shelf: %v at %v", shelfIDs(got), got.SyncedAt)
	}
	for _, f := range got.Films {
		resp := apitest.Do(t, wall, http.MethodGet, filmPath(int(f.ID), "/poster"), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		b := readBody(t, resp)
		if len(b) < 1000 || len(b) > 2<<20 || b[0] != 0xFF || b[1] != 0xD8 {
			t.Errorf("film %d: poster of %d bytes is not a JPEG", f.ID, len(b))
		}
	}

	// Connecting a real Seerr and its first sync makes the shelf its own.
	apitest.WantStatus(t, apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/seerr",
		wire.IntegrationInput{Settings: map[string]string{"address": seer.URL}}), http.StatusOK)
	syncSeerr(t, env)
	if got := readShelf(t, env.AsParent(t), "&limit=40"); !slices.Equal(shelfIDs(got), standShelf) {
		t.Fatalf("after the real sync: %v, want %v", shelfIDs(got), standShelf)
	}
	n, err := store.QueryOne(t.Context(), env.DB, "count samples", store.Value[int], `SELECT count(*) FROM movie_films WHERE is_sample`)
	if err != nil || n != 0 {
		t.Fatalf("%d sample films left (%v)", n, err)
	}
}
