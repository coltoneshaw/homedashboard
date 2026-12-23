package movies_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/movies"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const searchPath = "/api/v1/movies/films?q="

func find(t *testing.T, c *apitest.Client, q string, want int) wire.FilmList {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, searchPath+url.QueryEscape(q), nil)
	apitest.WantStatus(t, resp, want)
	if want != http.StatusOK {
		return wire.FilmList{}
	}
	return apitest.Decode[wire.FilmList](t, resp)
}

// waitOut moves the clock past one reader's spacing so a test can search again.
func waitOut(env *apitest.Env) { env.Clock.Advance(2 * time.Second) }

func TestWhatEachReaderFindsByExactTitle(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	fi := env.Person(t, "Fi").ID
	readers := map[string]*apitest.Client{"parent": env.AsParent(t), "kid": env.AsPerson(t, fi), "wall": env.AsDevice(t)}

	rows := []struct {
		name   string
		reader string
		title  string
		id     int64
		found  bool
	}{
		{"parent finds G", "parent", "Toy Story", toyStory, true},
		{"parent finds PG", "parent", "Shrek", shrek, true},
		{"parent finds R", "parent", "Alien", alien, true},
		{"kid finds G", "kid", "Toy Story", toyStory, true},
		{"kid finds PG", "kid", "Shrek", shrek, true},
		{"kid does not find R", "kid", "Alien", alien, false},
		{"wall finds G", "wall", "Toy Story", toyStory, true},
		{"wall finds PG", "wall", "Shrek", shrek, true},
		{"wall does not find R", "wall", "Alien", alien, false},
	}
	for _, tc := range rows {
		t.Run(tc.name, func(t *testing.T) {
			waitOut(env)
			got := find(t, readers[tc.reader], tc.title, http.StatusOK)
			var ids []int64
			for _, f := range got.Films {
				ids = append(ids, f.ID)
			}
			if slices.Contains(ids, tc.id) != tc.found {
				t.Fatalf("%s searching %q: %v, found should be %v", tc.reader, tc.title, ids, tc.found)
			}
			if tc.found && got.Films[0].Age == "grownUps" && tc.reader != "parent" {
				t.Fatalf("a %s was shown a grown-ups film: %+v", tc.reader, got.Films[0])
			}
			if got.SyncedAt == nil || !got.SyncedAt.Equal(apitest.Now) && !got.SyncedAt.After(apitest.Now) {
				t.Fatalf("syncedAt %v", got.SyncedAt)
			}
			if tc.reader == "parent" && got.Kept {
				t.Fatal("a parent is never kept anything")
			}
			if tc.reader != "parent" && got.Kept != !tc.found && tc.id == alien {
				t.Fatalf("kept %v for %s", got.Kept, tc.reader)
			}
		})
	}
}

func TestSearchIsMoviesOnlyInSeerrsOrderAndCutBeforeTheLimit(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	kid := env.AsPerson(t, env.Person(t, "Fi").ID)
	// "the" matches The Lion King, The Princess Bride, E.T. the Extra-Terrestrial, The Avengers, and a show.
	parent := find(t, env.AsParent(t), "the", http.StatusOK)
	waitOut(env)
	got := find(t, kid, "the", http.StatusOK)
	for _, f := range got.Films {
		if f.Age == "grownUps" {
			t.Fatalf("a kid was shown %+v", f)
		}
	}
	if len(parent.Films) == 0 || len(parent.Films) > 10 || len(got.Films) > len(parent.Films) {
		t.Fatalf("parent %d, kid %d", len(parent.Films), len(got.Films))
	}
	// A limit counts what the reader may see.
	waitOut(env)
	one := apitest.Do(t, env.AsParent(t), http.MethodGet, searchPath+"the&limit=1", nil)
	apitest.WantStatus(t, one, http.StatusOK)
	if l := apitest.Decode[wire.FilmList](t, one); len(l.Films) != 1 || l.Films[0].ID != parent.Films[0].ID {
		t.Fatalf("limit 1: %+v", l.Films)
	}
}

func TestSearchNeverShowsAKidAFilmWhoseAgeIsUnknown(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	seer.set(func(s *stand) { s.detailsDown = true })
	kid := env.AsPerson(t, env.Person(t, "Fi").ID)
	wall := env.AsDevice(t)
	if got := find(t, kid, "Toy Story", http.StatusOK); len(got.Films) != 0 || !got.Kept {
		t.Fatalf("kid, details down: %+v", got)
	}
	waitOut(env)
	if got := find(t, wall, "Toy Story", http.StatusOK); len(got.Films) != 0 || !got.Kept {
		t.Fatalf("wall, details down: %+v", got)
	}
	// The film is kept, for grown-ups, and a parent sees it.
	waitOut(env)
	seer.set(func(s *stand) { s.down = true })
	if got := find(t, env.AsParent(t), "Toy Story", http.StatusOK); len(got.Films) != 1 || got.Films[0].Age != "grownUps" {
		t.Fatalf("parent: %+v", got.Films)
	}
	// Once the details can be read, the same search finds it for the kid.
	seer.set(func(s *stand) { s.down, s.detailsDown = false, false })
	env.Clock.Advance(2 * time.Minute)
	if got := find(t, kid, "Toy Story", http.StatusOK); len(got.Films) != 1 || got.Films[0].Age != "everyone" {
		t.Fatalf("kid, details up: %+v", got.Films)
	}
	// And a later list write never takes the age back.
	syncSeerr(t, env)
	waitOut(env)
	if got := find(t, kid, "Toy Story", http.StatusOK); len(got.Films) != 1 || got.Films[0].Age != "everyone" {
		t.Fatalf("kid, after a sync: %+v", got.Films)
	}
}

func TestClosingFilmsHidesEverySearchResult(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	setRule(t, env, "movies.films", wire.VisibilityInput{Audience: "parents"})
	for _, who := range []*apitest.Client{env.AsPerson(t, env.Person(t, "Fi").ID), env.AsDevice(t)} {
		waitOut(env)
		got := find(t, who, "Toy Story", http.StatusOK)
		if len(got.Films) != 0 || !got.Kept {
			t.Fatalf("Films closed: %+v", got)
		}
	}
	waitOut(env)
	if got := find(t, env.AsParent(t), "Toy Story", http.StatusOK); len(got.Films) != 1 {
		t.Fatalf("a parent: %+v", got)
	}
}

func TestSearchHasItsOwnAllowanceThatRefills(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)

	// One reader's searches are spaced.
	find(t, parent, "Toy Story", http.StatusOK)
	find(t, parent, "Shrek", http.StatusTooManyRequests)
	waitOut(env)
	find(t, parent, "Shrek", http.StatusOK)

	// The house has 20 a minute (a little more here, for what refilled while
	// the clock moved): spend it, each search from a reader of its own so that
	// spacing is not what refuses, with the clock standing still.
	spent := 2
	for ; spent < 30; spent++ {
		resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, searchPath+"toy+"+strings.Repeat("x", spent), nil)
		if resp.StatusCode == http.StatusTooManyRequests {
			if body := readBody(t, resp); !strings.Contains(string(body), "Try again") || strings.Contains(strings.ToLower(string(body)), "seerr") {
				t.Fatalf("refusal: %s", body)
			}
			break
		}
		apitest.WantStatus(t, resp, http.StatusOK)
		_ = resp.Body.Close()
	}
	if spent < 20 || spent > 21 {
		t.Fatalf("the house was refused after %d searches, want 20", spent)
	}
	// Another reader is refused too: the allowance is the house's.
	find(t, env.AsDevice(t), "nothing", http.StatusTooManyRequests)

	// A refused search never reached Seerr.
	if n := seer.count("search"); n != spent {
		t.Fatalf("%d searches reached Seerr, want %d", n, spent)
	}
	// It refills steadily: three seconds is one search.
	env.Clock.Advance(3 * time.Second)
	find(t, parent, "Coco", http.StatusOK)
	find(t, env.AsDevice(t), "Coco 2", http.StatusTooManyRequests)

	// A search answered from our rows spends nothing and calls nothing.
	before := seer.count("search")
	for range 5 {
		find(t, parent, "Coco", http.StatusOK)
	}
	if seer.count("search") != before {
		t.Fatal("a repeated search asked Seerr again")
	}
}

func TestTheSameSearchIsAnsweredFromOurRowsForAMinute(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	first := find(t, parent, "Shrek", http.StatusOK)
	if seer.count("search") != 1 || seer.count("movie") != 1 {
		t.Fatalf("first search: %d search, %d movie calls", seer.count("search"), seer.count("movie"))
	}
	// Same words, another case and spacing, inside the minute, by anyone.
	env.Clock.Advance(59 * time.Second)
	again := find(t, env.AsDevice(t), "  SHREK ", http.StatusOK)
	if seer.count("search") != 1 || seer.count("movie") != 1 || len(again.Films) != 1 ||
		again.SyncedAt == nil || !again.SyncedAt.Equal(*first.SyncedAt) {
		t.Fatalf("cached: %d search calls, %+v", seer.count("search"), again)
	}
	// After the minute Seerr is asked again, and the film, now read, is not.
	env.Clock.Advance(2 * time.Second)
	find(t, parent, "Shrek", http.StatusOK)
	if seer.count("search") != 2 || seer.count("movie") != 1 {
		t.Fatalf("after a minute: %d search, %d movie calls", seer.count("search"), seer.count("movie"))
	}
}

func TestSearchAnswersFromKeptFilmsWhenSeerrDoesNotAnswer(t *testing.T) {
	t.Parallel()
	t.Run("Seerr down", func(t *testing.T) {
		t.Parallel()
		seer := newStand(t)
		env := seerrEnv(t, seer.URL, seerr.APIKey)
		parent := env.AsParent(t)
		find(t, parent, "Shrek", http.StatusOK)
		env.Clock.Advance(2 * time.Minute)
		seer.set(func(s *stand) { s.down = true })
		got := find(t, env.AsPerson(t, env.Person(t, "Fi").ID), "shre", http.StatusOK)
		if len(got.Films) != 1 || got.Films[0].ID != shrek || got.SyncedAt != nil {
			t.Fatalf("kept films: %+v", got)
		}
		// What is not kept is not found, and it is not an error.
		waitOut(env)
		if got := find(t, parent, "Alien", http.StatusOK); len(got.Films) != 0 {
			t.Fatalf("not kept: %+v", got.Films)
		}
	})
	t.Run("not set up", func(t *testing.T) {
		t.Parallel()
		env := seerrEnv(t, "", "")
		got := find(t, env.AsParent(t), "Shrek", http.StatusOK)
		if len(got.Films) != 0 || got.SyncedAt != nil {
			t.Fatalf("%+v", got)
		}
	})
}

func TestBadSearchText(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	rows := []struct {
		name string
		q    string
		want int
	}{
		{"only spaces", "   ", http.StatusUnprocessableEntity},
		{"a tab inside", "to\ty", http.StatusUnprocessableEntity},
		{"a newline inside", "to\ny", http.StatusUnprocessableEntity},
		{"a NUL inside", "to\x00y", http.StatusUnprocessableEntity},
		{"81 characters", strings.Repeat("a", 81), http.StatusUnprocessableEntity},
		{"80 characters", strings.Repeat("a", 80), http.StatusOK},
		{"one character", "a", http.StatusOK},
		{"80 characters and spaces", " " + strings.Repeat("é", 80) + " ", http.StatusOK},
	}
	for _, tc := range rows {
		t.Run(tc.name, func(t *testing.T) {
			waitOut(env)
			find(t, parent, tc.q, tc.want)
		})
	}
	if n := seer.count("search"); n != 3 {
		t.Fatalf("%d searches reached Seerr, want the 3 good ones", n)
	}
}

func TestSearchRowsLeaveByThePurge(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	find(t, env.AsParent(t), "Shrek", http.StatusOK)
	env.Clock.Advance(151 * 24 * time.Hour)
	var purge func() error
	for _, j := range env.Modules.Jobs() {
		if j.Name == movies.ID+".purge" {
			purge = func() error { return j.Run(t.Context()) }
		}
	}
	if purge == nil {
		t.Fatal("no purge job")
	}
	if err := purge(); err != nil {
		t.Fatal(err)
	}
	seer.set(func(s *stand) { s.down = true })
	if got := find(t, env.AsParent(t), "Shrek", http.StatusOK); len(got.Films) != 0 {
		t.Fatalf("a searched film outlived the purge: %+v", got.Films)
	}
}
