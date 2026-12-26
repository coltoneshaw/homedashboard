package movies_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

func countRows(t *testing.T, env *apitest.Env, what, query string) int {
	t.Helper()
	n, err := store.QueryOne(t.Context(), env.DB, what, store.Value[int], query)
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	return n
}

func TestTheSyncKeepsPostersAheadAndASecondSyncAsksForNone(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	syncSeerr(t, env)

	withPath := countRows(t, env, "count films with a poster", `SELECT count(*) FROM movie_films WHERE poster_path IS NOT NULL`)
	kept := countRows(t, env, "count posters", `SELECT count(*) FROM movie_posters`)
	if withPath == 0 || kept != withPath || seer.count("poster") != kept {
		t.Fatalf("%d films with a poster, %d kept, %d proxy calls", withPath, kept, seer.count("poster"))
	}
	if seer.imageKeys.Load() != 0 {
		t.Fatal("the key was sent to the image proxy")
	}

	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodGet, filmPath(toyStory, "/poster"), nil), http.StatusOK)
	syncSeerr(t, env)
	if n := seer.count("poster"); n != kept {
		t.Fatalf("the proxy was called %d times after a first open and a second sync, want %d", n, kept)
	}
}

func TestABrokenImageProxyStopsTheFetchingAheadButNotTheSync(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	seer.set(func(s *stand) { s.posterBody = []byte("<html>not a picture</html>") })
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	syncSeerr(t, env)

	if n := seer.count("poster"); n != 3 {
		t.Fatalf("a broken proxy was asked %d times in one sync, want 3", n)
	}
	if n := countRows(t, env, "count posters", `SELECT count(*) FROM movie_posters`); n != 0 {
		t.Fatalf("%d posters kept", n)
	}
	if n := countRows(t, env, "count films", `SELECT count(*) FROM movie_films`); n == 0 {
		t.Fatal("the sync kept no films")
	}
}
