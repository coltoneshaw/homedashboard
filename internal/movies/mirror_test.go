package movies_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What the stand-in Seerr says of requests and films at home (see
// internal/mock/seerr): 1008 is pending (tern asked), 1010 approved (heron),
// 1006 declined (tern), 1009 failed (heron) and 1011 completed (marlow).
// 1001 to 1004, 1007 and 1011 to 1013 are available. Films at home are read by
// title; the ones rated PG-13 are for grown-ups.
var (
	standHome   = []int64{1007, 1011, 1003, 1012, 1004, 1013, 1002, 1001}
	standComing = []int64{1010}
	// What Seerr could not get, answered apart on the coming shelf.
	standFailed  = []int64{1009}
	standWaiting = []int64{1008}
	// What a kid may see of them: nothing rated PG-13 or R.
	kidHome = []int64{1007, 1011, 1003, 1004, 1002, 1001}
)

func readSet(t *testing.T, c *apitest.Client, shelf, query string) wire.FilmList {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/movies/films?shelf="+shelf+query, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.FilmList](t, resp)
}

// editRequests runs f on every row of the stand-in's request list.
func editRequests(f func(row map[string]any)) func(string, map[string]any) {
	return func(path string, m map[string]any) {
		if path != "/api/v1/request" {
			return
		}
		rs, _ := m["results"].([]any)
		for _, r := range rs {
			if row, ok := r.(map[string]any); ok {
				f(row)
			}
		}
	}
}

// requestFor finds the request row for a film.
func requestFor(row map[string]any, tmdb float64) (map[string]any, bool) {
	media, _ := row["media"].(map[string]any)
	return media, media != nil && media["tmdbId"] == tmdb
}

func TestTheSyncKeepsWhatIsAtHomeOnItsWayAndWaiting(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	if l := readSet(t, parent, "home", ""); len(l.Films) != 0 || l.SyncedAt != nil || l.Kept {
		t.Fatalf("before the first sync: %+v", l)
	}
	syncSeerr(t, env)
	for _, tc := range []struct {
		shelf string
		want  []int64
		state string
		names map[int64]string
	}{
		{"home", standHome, "home", map[int64]string{1011: "marlow"}},
		{"coming", standComing, "coming", map[int64]string{1010: "heron"}},
		{"waiting", standWaiting, "waiting", map[int64]string{1008: "tern"}},
	} {
		got := readSet(t, parent, tc.shelf, "&limit=100")
		if !slices.Equal(shelfIDs(got), tc.want) || got.SyncedAt == nil || !got.SyncedAt.Equal(apitest.Now) || got.Kept {
			t.Fatalf("%s: %v at %v kept %v, want %v", tc.shelf, shelfIDs(got), got.SyncedAt, got.Kept, tc.want)
		}
		for _, f := range got.Films {
			name, asked := tc.names[f.ID]
			if f.State != tc.state || f.AskedBy != nil || f.IsFriday ||
				asked != (f.AskedByName != nil) || (asked && *f.AskedByName != name) {
				t.Errorf("%s %d: %+v", tc.shelf, f.ID, f)
			}
		}
	}
	// What Seerr could not get is answered apart from what is on its way, and
	// only on the coming shelf.
	coming := readSet(t, parent, "coming", "&limit=100")
	failed := make([]int64, 0, len(coming.Failed))
	for _, f := range coming.Failed {
		failed = append(failed, f.ID)
		if f.SeerrStatus == nil || *f.SeerrStatus != "failed" || f.AskedByName == nil || *f.AskedByName != "heron" {
			t.Errorf("failed %d: %+v", f.ID, f)
		}
	}
	if !slices.Equal(failed, standFailed) {
		t.Errorf("failed: %v, want %v", failed, standFailed)
	}
	for _, shelf := range []string{"home", "waiting", "new"} {
		if got := readSet(t, parent, shelf, "&limit=100"); len(got.Failed) != 0 {
			t.Errorf("%s answered failed films: %v", shelf, got.Failed)
		}
	}
	// A declined request is neither at home nor on its way, and the film
	// says so wherever it is read; a film nobody asked for is available.
	for id, want := range map[int]string{1006: "declined", 1005: "available", 1010: "coming", 1001: "home"} {
		resp := apitest.Do(t, parent, http.MethodGet, filmPath(id, ""), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		if got := apitest.Decode[wire.Film](t, resp).State; got != want {
			t.Errorf("film %d is %q, want %q", id, got, want)
		}
	}
	// New releases says the same.
	for _, f := range readShelf(t, parent, "&limit=40").Films {
		if f.State != "available" {
			t.Errorf("new release %d is %q", f.ID, f.State)
		}
	}
	// One list call each: a household of this size reads Seerr in two calls.
	if r, m := seer.count("request"), seer.count("media"); r != 1 || m != 1 {
		t.Fatalf("%d request calls and %d media calls, want 1 and 1", r, m)
	}
}

func TestEachReaderSeesTheFilmsOfEachSetTheyMay(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, shelf string
		query       string
		parent, kid []int64
		keptKid     bool
	}{
		{"home", "home", "&limit=100", standHome, kidHome, true},
		// Only a parent is told which request failed: anyone else is told it
		// was approved, so for them it stays among the films on their way.
		{"coming", "coming", "&limit=100", standComing, []int64{1010, 1009}, false},
		{"waiting", "waiting", "&limit=100", standWaiting, standWaiting, false},
		// The cut is before the limit: a kid asking for four gets four.
		{"home with a limit", "home", "&limit=4", standHome[:4], []int64{1007, 1011, 1003, 1004}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			env := seerrEnv(t, seer.URL, seerr.APIKey)
			syncSeerr(t, env)
			fi := env.Person(t, "Fi").ID
			for who, c := range map[string]*apitest.Client{"parent": env.AsParent(t), "kid": env.AsPerson(t, fi), "wall": env.AsDevice(t)} {
				want, kept := tc.parent, false
				if who != "parent" {
					want, kept = tc.kid, tc.keptKid
				}
				got := readSet(t, c, tc.shelf, tc.query)
				if !slices.Equal(shelfIDs(got), want) || got.Kept != kept {
					t.Errorf("%s sees %v (kept %v), want %v (kept %v)", who, shelfIDs(got), got.Kept, want, kept)
				}
			}
		})
	}
	t.Run("Films closed", func(t *testing.T) {
		t.Parallel()
		seer := newStand(t)
		env := seerrEnv(t, seer.URL, seerr.APIKey)
		syncSeerr(t, env)
		setRule(t, env, "movies.films", wire.VisibilityInput{Audience: "parents"})
		fi := env.Person(t, "Fi").ID
		for who, c := range map[string]*apitest.Client{"wall": env.AsDevice(t), "kid": env.AsPerson(t, fi)} {
			for _, shelf := range []string{"new", "home", "coming", "waiting"} {
				if got := readSet(t, c, shelf, ""); len(got.Films) != 0 || !got.Kept {
					t.Errorf("%s %s: %+v", who, shelf, got)
				}
			}
		}
	})
}

func TestAFilmMovesBetweenSetsAcrossTwoSyncs(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	syncSeerr(t, env)
	rows := filmRows(t, env)

	sets := func() (home, coming, waiting []int64) {
		t.Helper()
		parent := env.AsParent(t)
		return shelfIDs(readSet(t, parent, "home", "&limit=100")), shelfIDs(readSet(t, parent, "coming", "&limit=100")),
			shelfIDs(readSet(t, parent, "waiting", "&limit=100"))
	}
	// Five minutes on: the yes was given (1008 approved), 1010 finished
	// downloading, and Seerr's retry of 1009 turned it into a decline.
	seer.set(func(s *stand) {
		s.mirrorEdit = editRequests(func(row map[string]any) {
			if media, ok := requestFor(row, 1008); ok {
				row["status"] = 2
				media["status"] = 3
			}
			if media, ok := requestFor(row, 1010); ok {
				row["status"] = 5
				media["status"] = 5
			}
			if _, ok := requestFor(row, 1009); ok {
				row["status"] = 3
			}
		})
	})
	env.Clock.Advance(5 * time.Minute)
	syncSeerr(t, env)
	home, coming, waiting := sets()
	if !slices.Contains(home, 1010) || !slices.Equal(coming, []int64{1008}) || len(waiting) != 0 {
		t.Fatalf("after the first change: home %v coming %v waiting %v", home, coming, waiting)
	}
	if got := apitest.Decode[wire.Film](t, apitest.Do(t, parent, http.MethodGet, filmPath(1009, ""), nil)); got.State != "declined" {
		t.Fatalf("1009 is %q, want declined", got.State)
	}
	// An hour on, the library list drops 1001: it leaves the set, and its row
	// stays for the purge.
	seer.set(func(s *stand) {
		s.mirrorEdit = func(path string, m map[string]any) {
			if path != "/api/v1/media" {
				return
			}
			rs, _ := m["results"].([]any)
			var keep []any
			for _, r := range rs {
				if row, ok := r.(map[string]any); ok && row["tmdbId"] == float64(1001) {
					continue
				}
				keep = append(keep, r)
			}
			m["results"] = keep
		}
	})
	env.Clock.Advance(time.Hour)
	syncSeerr(t, env)
	home, _, _ = sets()
	if slices.Contains(home, 1001) || len(home) != len(standHome)-1 {
		t.Fatalf("after the library list dropped 1001: %v", home)
	}
	if got := filmRows(t, env); got < rows {
		t.Fatalf("%d film rows, was %d: a film that left the set was deleted", got, rows)
	}
	if got := apitest.Decode[wire.Film](t, apitest.Do(t, env.AsParent(t), http.MethodGet, filmPath(1001, ""), nil)); got.State != "available" {
		t.Fatalf("1001 is %q after leaving Seerr's lists, want available", got.State)
	}
}

func TestAFilmAskedForTwiceIsOneFurthestAlong(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	// A second request for 1008, a declined one made by marlow, listed after.
	seer.set(func(s *stand) {
		s.mirrorEdit = func(path string, m map[string]any) {
			if path != "/api/v1/request" {
				return
			}
			rs, _ := m["results"].([]any)
			for _, r := range rs {
				if row, ok := r.(map[string]any); ok {
					if _, ok := requestFor(row, 1008); ok {
						twin := map[string]any{}
						for k, v := range row {
							twin[k] = v
						}
						twin["status"] = 3
						m["results"] = append(rs, twin)
						return
					}
				}
			}
		}
	})
	syncSeerr(t, env)
	if got := shelfIDs(readSet(t, env.AsParent(t), "waiting", "")); !slices.Equal(got, standWaiting) {
		t.Fatalf("waiting %v, want %v", got, standWaiting)
	}
}

func TestSeerrDownKeepsTheLastSets(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	syncSeerr(t, env)
	before := map[string]wire.FilmList{}
	for _, shelf := range []string{"home", "coming", "waiting"} {
		before[shelf] = readSet(t, parent, shelf, "&limit=100")
	}

	seer.set(func(s *stand) { s.down = true })
	env.Clock.Advance(2 * time.Hour)
	resp := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/seerr/sync", nil)
	if resp.StatusCode == http.StatusOK {
		t.Fatal("a sync against a Seerr that is down answered 200")
	}
	_ = resp.Body.Close()
	for shelf, was := range before {
		got := readSet(t, env.AsParent(t), shelf, "&limit=100")
		if !slices.Equal(shelfIDs(got), shelfIDs(was)) || got.SyncedAt == nil || !got.SyncedAt.Equal(*was.SyncedAt) {
			t.Errorf("%s after a failed sync: %v at %v, want %v at %v", shelf, shelfIDs(got), got.SyncedAt, shelfIDs(was), was.SyncedAt)
		}
	}
}

func TestAFailureInTheMirrorSwapLeavesTheOldSetsWhole(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	syncSeerr(t, env)
	first := readSet(t, parent, "coming", "&limit=100")

	ctx := t.Context()
	if err := store.Exec(ctx, env.DB, "make the fill fail", `
CREATE FUNCTION refuse_mirror() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$`); err != nil {
		t.Fatal(err)
	}
	if err := store.Exec(ctx, env.DB, "make the fill fail", `
CREATE TRIGGER refuse_mirror BEFORE INSERT ON movie_seerr_films FOR EACH ROW EXECUTE FUNCTION refuse_mirror()`); err != nil {
		t.Fatal(err)
	}
	seer.set(func(s *stand) {
		s.mirrorEdit = editRequests(func(row map[string]any) {
			if media, ok := requestFor(row, 1010); ok {
				row["status"] = 5
				media["status"] = 5
			}
		})
	})
	env.Clock.Advance(5 * time.Minute)
	resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/integrations/seerr/sync", nil)
	if resp.StatusCode == http.StatusOK {
		t.Fatal("a sync whose swap failed answered 200")
	}
	_ = resp.Body.Close()
	for _, shelf := range []string{"home", "coming", "waiting"} {
		got := readSet(t, parent, shelf, "&limit=100")
		if len(got.Films) == 0 && shelf != "waiting" {
			t.Errorf("%s is empty after a failed swap", shelf)
		}
	}
	// Read as a parent again: the clock has passed the first one's PIN, and
	// only a parent is told which request failed.
	got := readSet(t, env.AsParent(t), "coming", "&limit=100")
	if !slices.Equal(shelfIDs(got), shelfIDs(first)) || !got.SyncedAt.Equal(*first.SyncedAt) {
		t.Fatalf("coming after a failed swap: %v at %v, want %v at %v", shelfIDs(got), got.SyncedAt, shelfIDs(first), first.SyncedAt)
	}
}

func failedNotices(t *testing.T, c *apitest.Client) []wire.Notice {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var out []wire.Notice
	for _, n := range apitest.Decode[wire.NoticeList](t, resp).Notices {
		if n.Type == "movies.failed" {
			out = append(out, n)
		}
	}
	return out
}

func TestAFailedRequestRaisesANoticeForParentsAndClearsWhenItRecovers(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	syncSeerr(t, env)
	fi := env.Person(t, "Fi").ID

	got := failedNotices(t, env.AsParent(t))
	if len(got) != 1 || got[0].Subject != "1009" {
		t.Fatalf("parent sees %+v, want one notice for 1009", got)
	}
	for who, c := range map[string]*apitest.Client{"kid": env.AsPerson(t, fi), "wall": env.AsDevice(t)} {
		if n := failedNotices(t, c); len(n) != 0 {
			t.Errorf("%s sees a failed notice: %+v", who, n)
		}
	}
	// Run again: still one, not two.
	env.Clock.Advance(5 * time.Minute)
	syncSeerr(t, env)
	if n := failedNotices(t, env.AsParent(t)); len(n) != 1 {
		t.Fatalf("after a second sync: %d notices, want 1", len(n))
	}
	// Seerr has it now: the notice goes.
	seer.set(func(s *stand) {
		s.mirrorEdit = editRequests(func(row map[string]any) {
			if media, ok := requestFor(row, 1009); ok {
				row["status"] = 2
				media["status"] = 3
			}
		})
	})
	env.Clock.Advance(5 * time.Minute)
	syncSeerr(t, env)
	if n := failedNotices(t, env.AsParent(t)); len(n) != 0 {
		t.Fatalf("after it recovered: %+v", n)
	}
	// Seerr is getting it now, so it is on its way.
	if got := shelfIDs(readSet(t, env.AsParent(t), "coming", "")); !slices.Equal(got, []int64{1010, 1009}) {
		t.Fatalf("coming %v, want 1010 and 1009", got)
	}
}

func TestTheMirrorReadsAreBounded(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	// Both lists claim fifty pages, and the request list has 60 more made-up
	// films waiting for a yes on its first page.
	seer.set(func(s *stand) {
		s.mirrorEdit = func(path string, m map[string]any) {
			m["pageInfo"] = map[string]any{"pages": 50, "page": 1, "pageSize": 100, "results": 5000}
			if path != "/api/v1/request" {
				return
			}
			rs, _ := m["results"].([]any)
			for i := range 60 {
				rs = append(rs, map[string]any{
					"id": 100 + i, "status": 1, "type": "movie",
					"media":       map[string]any{"tmdbId": 7000 + i, "status": 2},
					"requestedBy": map[string]any{"id": 2, "username": "tern", "displayName": "tern"},
				})
			}
			m["results"] = rs
		}
	})
	syncSeerr(t, env)
	if r, m := seer.count("request"), seer.count("media"); r != 10 || m != 10 {
		t.Fatalf("%d request calls and %d media calls, want 10 and 10", r, m)
	}
	// 40 films with no row are read in a run, in the order the requests came.
	first := shelfIDs(readSet(t, parent, "waiting", "&limit=100"))
	if len(first) != 37 {
		t.Fatalf("%d waiting after the first run, want 37 (40 read, 3 of them on their way, declined or failed)", len(first))
	}
	env.Clock.Advance(5 * time.Minute)
	syncSeerr(t, env)
	if second := shelfIDs(readSet(t, parent, "waiting", "&limit=100")); len(second) != 61 {
		t.Fatalf("%d waiting after the second run, want 61", len(second))
	}
	if got := readSet(t, parent, "waiting", "&limit=100"); !slices.Contains(shelfIDs(got), 7000) {
		t.Fatal("a made-up film is not waiting")
	}
}

func TestASeededMirrorTravelsTheSameRoutesAndTheFirstRealSyncReplacesIt(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, "", seerr.APIKey)
	env.Seeded(t)
	wall := env.AsDevice(t)

	for shelf, want := range map[string][]int64{"home": {1003, 1002, 1001}, "coming": {1010}, "waiting": {1008}} {
		got := readSet(t, wall, shelf, "")
		if !slices.Equal(shelfIDs(got), want) || got.SyncedAt == nil {
			t.Errorf("seeded %s: %v at %v, want %v", shelf, shelfIDs(got), got.SyncedAt, want)
		}
	}
	for _, id := range []int{1001, 1010, 1008} {
		resp := apitest.Do(t, wall, http.MethodGet, filmPath(id, "/poster"), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/seerr",
		wire.IntegrationInput{Settings: map[string]string{"address": seer.URL}}), http.StatusOK)
	syncSeerr(t, env)
	if got := shelfIDs(readSet(t, env.AsParent(t), "home", "&limit=100")); !slices.Equal(got, standHome) {
		t.Fatalf("after the real sync: %v, want %v", got, standHome)
	}
	n, err := store.QueryOne(t.Context(), env.DB, "count samples", store.Value[int], `SELECT count(*) FROM movie_films WHERE is_sample`)
	if err != nil || n != 0 {
		t.Fatalf("%d sample films left (%v)", n, err)
	}
}

func TestSeerrStatusIsOnFilmsWithARequestAndFailedIsOnlyForParents(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	syncSeerr(t, env)
	fi := env.Person(t, "Fi").ID
	status := func(c *apitest.Client, id int) (state, seerrStatus string) {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, filmPath(id, ""), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		f := apitest.Decode[wire.Film](t, resp)
		if f.SeerrStatus != nil {
			seerrStatus = *f.SeerrStatus
		}
		return f.State, seerrStatus
	}
	for _, tc := range []struct {
		name          string
		reader        *apitest.Client
		id            int
		state, status string
	}{
		{"parent, waiting", env.AsParent(t), 1008, "waiting", "pendingApproval"},
		{"parent, approved", env.AsParent(t), 1010, "coming", "approved"},
		{"parent, failed", env.AsParent(t), 1009, "coming", "failed"},
		{"parent, declined", env.AsParent(t), 1006, "declined", "declined"},
		{"parent, at home with no request detail", env.AsParent(t), 1001, "home", ""},
		{"parent, nobody asked", env.AsParent(t), 1005, "available", ""},
		{"kid, failed", env.AsPerson(t, fi), 1009, "coming", "approved"},
		{"bare wall, failed", env.AsDevice(t), 1009, "coming", "approved"},
		{"kid, waiting", env.AsPerson(t, fi), 1008, "waiting", "pendingApproval"},
	} {
		if state, st := status(tc.reader, tc.id); state != tc.state || st != tc.status {
			t.Errorf("%s: state %q status %q, want %q %q", tc.name, state, st, tc.state, tc.status)
		}
	}
	// The shelf says the same as the film.
	for who, c := range map[string]*apitest.Client{"parent": env.AsParent(t), "wall": env.AsDevice(t)} {
		want := map[string]string{"parent": "failed", "wall": "approved"}[who]
		for _, f := range readSet(t, c, "coming", "").Films {
			if f.ID == 1009 && (f.SeerrStatus == nil || *f.SeerrStatus != want) {
				t.Errorf("%s: shelf says %v for 1009, want %s", who, f.SeerrStatus, want)
			}
		}
	}
}
