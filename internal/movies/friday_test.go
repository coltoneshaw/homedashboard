package movies_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The films the Friday tests hold, by what makes them differ.
const (
	fToyStory  = 9001 // G, at home
	fMoana     = 9002 // PG, at home
	fJurassic  = 9003 // PG-13, at home: Grown-ups
	fFrozen    = 9004 // G, on its way: not at home
	fUnread    = 9005 // G, no Seerr row at all
	fUnknown   = 9999 // nobody knows it
	fridayPath = "/api/v1/movies/friday"
)

func addFilm(t *testing.T, env *apitest.Env, id int64, title, cert, age, state, status string) {
	t.Helper()
	ctx := t.Context()
	if err := store.Exec(ctx, env.DB, "add test film", `
INSERT INTO movie_films (tmdb_key, title, certification, age, fetched_at, detail_fetched_at)
VALUES ($1, $2, $3, $4, $5, $5)`, id, title, cert, age, apitest.Now); err != nil {
		t.Fatal(err)
	}
	if state == "" {
		return
	}
	if err := store.Exec(ctx, env.DB, "add test film state", `
INSERT INTO movie_seerr_films (tmdb_key, state, seerr_status, position) VALUES ($1, $2, $3, 0)`, id, state, status); err != nil {
		t.Fatal(err)
	}
}

// fridayWorld is a server with the Friday films kept and the library read.
func fridayWorld(t *testing.T) *apitest.Env {
	t.Helper()
	env := moduletest.New(t)
	addFilm(t, env, fToyStory, "Toy Story", "G", "everyone", "home", "available")
	addFilm(t, env, fMoana, "Moana", "PG", "sevenUp", "home", "available")
	addFilm(t, env, fJurassic, "Jurassic Park", "PG-13", "grownUps", "home", "available")
	addFilm(t, env, fFrozen, "Frozen", "G", "everyone", "coming", "approved")
	addFilm(t, env, fUnread, "Coco", "G", "everyone", "", "")
	if err := store.Exec(t.Context(), env.DB, "mark the library read", `
INSERT INTO movie_shelves (shelf_key, synced_at) VALUES ('coming', $1) ON CONFLICT (shelf_key) DO NOTHING`, apitest.Now); err != nil {
		t.Fatal(err)
	}
	return env
}

func putFriday(t *testing.T, c *apitest.Client, film, person int64) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPut, fridayPath, wire.FridayInput{FilmID: film, PersonID: person})
}

func getFriday(t *testing.T, c *apitest.Client) wire.Friday {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, fridayPath, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.Friday](t, resp)
}

func fridayFilms(t *testing.T, c *apitest.Client) []int64 {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/movies/films?shelf=friday&limit=100", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return shelfIDs(apitest.Decode[wire.FilmList](t, resp))
}

// fridayReaders is every kind of reader, with the rules each lives under and
// who they pick as. One predicate decides the list and the PUT, so for every
// reader the PUT takes exactly the films the list holds.
var fridayReaders = []struct {
	name  string
	rules func(*testing.T, *apitest.Env, int64)
	as    func(*testing.T, *apitest.Env) (*apitest.Client, int64)
	want  []int64
}{
	{"a parent", nil, func(t *testing.T, e *apitest.Env) (*apitest.Client, int64) {
		return e.AsParent(t), e.Person(t, "Alex").ID
	}, []int64{fToyStory, fMoana}},
	{"a bare wall", nil, func(t *testing.T, e *apitest.Env) (*apitest.Client, int64) {
		return e.AsDevice(t), e.Person(t, "Fi").ID
	}, []int64{fToyStory, fMoana}},
	{"a kid", nil, func(t *testing.T, e *apitest.Env) (*apitest.Client, int64) {
		fi := e.Person(t, "Fi").ID
		return e.AsPerson(t, fi), fi
	}, []int64{fToyStory, fMoana}},
	{"a kid with Grown-ups open to them", func(t *testing.T, e *apitest.Env, fi int64) {
		setRule(t, e, "movies.films.grownups", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{fi}})
	}, func(t *testing.T, e *apitest.Env) (*apitest.Client, int64) {
		fi := e.Person(t, "Fi").ID
		return e.AsPerson(t, fi), fi
	}, []int64{fToyStory, fMoana}},
	{"a kid with 7 and up closed", func(t *testing.T, e *apitest.Env, _ int64) {
		setRule(t, e, "movies.films.sevenup", wire.VisibilityInput{Audience: "parents"})
	}, func(t *testing.T, e *apitest.Env) (*apitest.Client, int64) {
		fi := e.Person(t, "Fi").ID
		return e.AsPerson(t, fi), fi
	}, []int64{fToyStory}},
	{"a wall with Films closed", func(t *testing.T, e *apitest.Env, _ int64) {
		setRule(t, e, "movies.films", wire.VisibilityInput{Audience: "parents"})
	}, func(t *testing.T, e *apitest.Env) (*apitest.Client, int64) {
		return e.AsDevice(t), e.Person(t, "Alex").ID
	}, nil},
}

func TestTheFridayListAndThePutAgree(t *testing.T) {
	t.Parallel()
	all := []int64{fToyStory, fMoana, fJurassic, fFrozen, fUnread, fUnknown}
	for _, tc := range fridayReaders {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := fridayWorld(t)
			fi := env.Person(t, "Fi").ID
			if tc.rules != nil {
				tc.rules(t, env, fi)
			}
			c, person := tc.as(t, env)
			got := fridayFilms(t, c)
			slices.Sort(got)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("the list holds %v, want %v", got, tc.want)
			}
			for _, id := range all {
				resp := putFriday(t, c, id, person)
				if slices.Contains(got, id) {
					apitest.WantStatus(t, resp, http.StatusOK)
					continue
				}
				if resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusUnprocessableEntity {
					t.Errorf("film %d is off the list but the PUT answered %d", id, resp.StatusCode)
				}
				_ = resp.Body.Close()
			}
		})
	}
}

func TestPickingFridayRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		do   func(*testing.T, *apitest.Env) *http.Response
		want int
	}{
		{"a service token", func(t *testing.T, e *apitest.Env) *http.Response {
			return putFriday(t, e.AsService(t, "admin"), fToyStory, e.Person(t, "Fi").ID)
		}, http.StatusForbidden},
		{"a kid naming another kid", func(t *testing.T, e *apitest.Env) *http.Response {
			return putFriday(t, e.AsPerson(t, e.Person(t, "Fi").ID), fToyStory, e.Person(t, "Wren").ID)
		}, http.StatusForbidden},
		{"a person nobody knows", func(t *testing.T, e *apitest.Env) *http.Response {
			return putFriday(t, e.AsDevice(t), fToyStory, 987654)
		}, http.StatusConflict},
		{"a film nobody knows", func(t *testing.T, e *apitest.Env) *http.Response {
			return putFriday(t, e.AsDevice(t), fUnknown, e.Person(t, "Fi").ID)
		}, http.StatusNotFound},
		{"a film not at home", func(t *testing.T, e *apitest.Env) *http.Response {
			return putFriday(t, e.AsDevice(t), fFrozen, e.Person(t, "Fi").ID)
		}, http.StatusUnprocessableEntity},
		{"a Grown-ups film, by a parent", func(t *testing.T, e *apitest.Env) *http.Response {
			return putFriday(t, e.AsParent(t), fJurassic, e.Person(t, "Alex").ID)
		}, http.StatusUnprocessableEntity},
		{"a Grown-ups film, hidden from the wall", func(t *testing.T, e *apitest.Env) *http.Response {
			return putFriday(t, e.AsDevice(t), fJurassic, e.Person(t, "Fi").ID)
		}, http.StatusNotFound},
		{"a film the named kid may not see, picked by a parent", func(t *testing.T, e *apitest.Env) *http.Response {
			setRule(t, e, "movies.films.sevenup", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{e.Person(t, "Alex").ID}})
			return putFriday(t, e.AsParent(t), fMoana, e.Person(t, "Fi").ID)
		}, http.StatusUnprocessableEntity},
		{"a person who is not active", func(t *testing.T, e *apitest.Env) *http.Response {
			fi := e.Person(t, "Fi").ID
			if err := store.Exec(t.Context(), e.DB, "deactivate", `UPDATE people SET active = false WHERE id = $1`, fi); err != nil {
				t.Fatal(err)
			}
			return putFriday(t, e.AsDevice(t), fToyStory, fi)
		}, http.StatusConflict},
		{"a person of zero", func(t *testing.T, e *apitest.Env) *http.Response {
			return putFriday(t, e.AsDevice(t), fToyStory, 0)
		}, http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := fridayWorld(t)
			resp := tc.do(t, env)
			apitest.WantStatus(t, resp, tc.want)
			if g := getFriday(t, env.AsParent(t)); g.IsPicked {
				t.Errorf("a refused pick left a pick: %+v", g)
			}
		})
	}
}

func TestTheFridayPickIsRead(t *testing.T) {
	t.Parallel()
	env := fridayWorld(t)
	fi, alex := env.Person(t, "Fi").ID, env.Person(t, "Alex").ID
	wall, parent, kid := env.AsDevice(t), env.AsParent(t), env.AsPerson(t, fi)

	if g := getFriday(t, wall); g.IsPicked || g.Film != nil || g.PickedBy != nil || g.On != "2026-12-18" {
		t.Fatalf("before any pick: %+v", g)
	}
	resp := putFriday(t, wall, fToyStory, fi)
	apitest.WantStatus(t, resp, http.StatusOK)
	for name, c := range map[string]*apitest.Client{"wall": wall, "parent": parent, "kid": kid} {
		g := getFriday(t, c)
		if !g.IsPicked || g.Film == nil || g.Film.ID != fToyStory || g.PickedBy == nil || *g.PickedBy != fi {
			t.Errorf("%s reads %+v", name, g)
		}
	}
	// A second pick replaces the first, by someone else.
	apitest.WantStatus(t, putFriday(t, parent, fMoana, alex), http.StatusOK)
	if g := getFriday(t, wall); g.Film == nil || g.Film.ID != fMoana || *g.PickedBy != alex {
		t.Errorf("after a second pick: %+v", g)
	}
	n, err := store.QueryOne(t.Context(), env.DB, "count fridays", store.Value[int], `SELECT count(*) FROM movie_friday`)
	if err != nil || n != 1 {
		t.Errorf("rows %d err %v, want one a Friday", n, err)
	}

	// The same film again changes nothing: no second line on the picker's page.
	logs := func() int {
		c, err := store.QueryOne(t.Context(), env.DB, "count log", store.Value[int], `SELECT count(*) FROM person_log_entries WHERE module = 'movies' AND kind = 'pick'`)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	before := logs()
	apitest.WantStatus(t, putFriday(t, parent, fMoana, alex), http.StatusOK)
	if before != 2 || logs() != before {
		t.Errorf("pick log lines %d then %d, want 2 and no new one", before, logs())
	}

	// A reader who may not see the film is told something is picked, not what.
	setRule(t, env, "movies.films.sevenup", wire.VisibilityInput{Audience: "parents"})
	if g := getFriday(t, kid); !g.IsPicked || g.Film != nil || g.PickedBy != nil {
		t.Errorf("a kid who may not see the film reads %+v", g)
	}
	if g := getFriday(t, parent); g.Film == nil {
		t.Errorf("a parent reads %+v", g)
	}
	// A film that leaves the library clears the pick.
	if err := store.Exec(t.Context(), env.DB, "leave home", `DELETE FROM movie_seerr_films WHERE tmdb_key = $1`, fMoana); err != nil {
		t.Fatal(err)
	}
	if g := getFriday(t, parent); g.IsPicked || g.Film != nil {
		t.Errorf("after the film left: %+v", g)
	}
}

func TestPickedByWhenThePersonGoes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		sql  string
	}{
		{"made inactive", `UPDATE people SET active = false WHERE id = $1`},
		{"removed", `DELETE FROM people WHERE id = $1`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := fridayWorld(t)
			fi := env.Person(t, "Fi").ID
			apitest.WantStatus(t, putFriday(t, env.AsDevice(t), fToyStory, fi), http.StatusOK)
			if err := store.Exec(t.Context(), env.DB, "change person", tc.sql, fi); err != nil {
				t.Fatal(err)
			}
			if g := getFriday(t, env.AsParent(t)); !g.IsPicked || g.Film == nil || g.PickedBy != nil {
				t.Errorf("%s: %+v, want the pick kept and pickedBy left out", tc.name, g)
			}
		})
	}
}

func TestWhichFridayAPickIsFor(t *testing.T) {
	t.Parallel()
	// The clock starts Monday 14 Dec 2026, 10:05 in Chicago.
	for _, tc := range []struct {
		name string
		at   time.Duration // after the start
		want string
	}{
		{"a Monday", 0, "2026-12-18"},
		{"Friday morning", 4*24*time.Hour - 3*time.Hour, "2026-12-18"},
		{"Friday night, before midnight", 4*24*time.Hour + 9*time.Hour, "2026-12-18"},
		{"Saturday morning", 4*24*time.Hour + 18*time.Hour, "2026-12-25"},
		{"the next Thursday", 10 * 24 * time.Hour, "2026-12-25"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := fridayWorld(t)
			env.Clock.Advance(tc.at)
			if g := getFriday(t, env.AsDevice(t)); g.On != tc.want {
				t.Errorf("on %s, want %s", g.On, tc.want)
			}
		})
	}
}

func TestAPickOfThisWeekIsNotNextWeeks(t *testing.T) {
	t.Parallel()
	env := fridayWorld(t)
	apitest.WantStatus(t, putFriday(t, env.AsDevice(t), fToyStory, env.Person(t, "Fi").ID), http.StatusOK)
	env.Clock.Advance(5 * 24 * time.Hour)
	if g := getFriday(t, env.AsDevice(t)); g.IsPicked || g.On != "2026-12-25" {
		t.Errorf("next week reads %+v", g)
	}
	apitest.WantStatus(t, putFriday(t, env.AsDevice(t), fMoana, env.Person(t, "Fi").ID), http.StatusOK)
	n, err := store.QueryOne(t.Context(), env.DB, "count fridays", store.Value[int], `SELECT count(*) FROM movie_friday`)
	if err != nil || n != 1 {
		t.Errorf("rows %d err %v, want last week's forgotten", n, err)
	}
}

func TestTheFridayListTakesNoSearchAndPages(t *testing.T) {
	t.Parallel()
	env := fridayWorld(t)
	c := env.AsDevice(t)
	apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, "/api/v1/movies/films?shelf=friday&q=toy", nil), http.StatusUnprocessableEntity)
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/movies/films?shelf=friday&limit=1", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if l := apitest.Decode[wire.FilmList](t, resp); len(l.Films) != 1 || l.Kept {
		t.Errorf("limit 1: %d films kept %v", len(l.Films), l.Kept)
	}
}

func TestTheSeedPicksAFridayFilm(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	g := getFriday(t, env.AsParent(t))
	if !g.IsPicked || g.Film == nil || g.Film.Title != "Toy Story" || g.PickedBy == nil {
		t.Errorf("the seeded Friday: %+v", g)
	}
	if ids := fridayFilms(t, env.AsDevice(t)); !slices.Contains(ids, 1001) {
		t.Errorf("the seeded list %v lacks the pick", ids)
	}
}

// fridayLogTitle is the picker's Log line for a film.
func fridayLogTitle(t *testing.T, c *apitest.Client, personID int64) (string, bool) {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/log?personId=%d", personID), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, e := range apitest.Decode[wire.PersonLog](t, resp).Entries {
		if strings.Contains(e.Title, "Moana") {
			return e.Title, true
		}
	}
	return "", false
}

func TestThePickersLogHidesTheTitleFromWhoMayNotSeeTheFilm(t *testing.T) {
	t.Parallel()
	env := fridayWorld(t)
	wren, alex, fi := env.Person(t, "Wren").ID, env.Person(t, "Alex").ID, env.Person(t, "Fi").ID
	// Moana is 7 and up. Wren and Alex may see it; Fi and the bare wall may not.
	setRule(t, env, "movies.films.sevenup", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{wren, alex}})
	apitest.WantStatus(t, putFriday(t, env.AsPerson(t, wren), fMoana, wren), http.StatusOK)
	for _, tc := range []struct {
		name string
		as   *apitest.Client
		want bool
	}{
		{"the picker", env.AsPerson(t, wren), true},
		{"a parent who may see it", env.AsParent(t), true},
		{"a sibling who may not", env.AsPerson(t, fi), false},
		{"the bare wall", env.AsDevice(t), false},
	} {
		if _, saw := fridayLogTitle(t, tc.as, wren); saw != tc.want {
			t.Errorf("%s: the title is shown %v, want %v", tc.name, saw, tc.want)
		}
	}
	// A sibling who may see it reads it.
	setRule(t, env, "movies.films.sevenup", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{wren, alex, fi}})
	if _, saw := fridayLogTitle(t, env.AsPerson(t, fi), wren); !saw {
		t.Error("a sibling who may see the film does not read the title")
	}
}

func TestTwoPicksAtOnceLeaveOneRow(t *testing.T) {
	t.Parallel()
	env := fridayWorld(t)
	wall := env.AsDevice(t)
	fi, wren := env.Person(t, "Fi").ID, env.Person(t, "Wren").ID
	for round := range 12 {
		var wg sync.WaitGroup
		codes := make([]int, 4)
		for i := range codes {
			wg.Add(1)
			go func() {
				defer wg.Done()
				film, who := int64(fToyStory), fi
				if i%2 == 1 {
					film, who = fMoana, wren
				}
				resp := putFriday(t, wall, film, who)
				codes[i] = resp.StatusCode
				_ = resp.Body.Close()
			}()
		}
		wg.Wait()
		for i, c := range codes {
			if c != http.StatusOK {
				t.Fatalf("round %d: put %d answered %d", round, i, c)
			}
		}
		n, err := store.QueryOne(t.Context(), env.DB, "count fridays", store.Value[int], `SELECT count(*) FROM movie_friday`)
		if err != nil || n != 1 {
			t.Fatalf("round %d: rows %d err %v, want one", round, n, err)
		}
		// The last pick wins.
		last := int64(fToyStory)
		if round%2 == 1 {
			last = fMoana
		}
		apitest.WantStatus(t, putFriday(t, wall, last, fi), http.StatusOK)
		if g := getFriday(t, wall); g.Film == nil || g.Film.ID != last {
			t.Fatalf("round %d: after a last pick of %d the Friday reads %+v", round, last, g)
		}
	}
}

func TestPickingFridayOnALockedScreen(t *testing.T) {
	t.Parallel()
	env := fridayWorld(t)
	wall := env.AsDevice(t)
	var alex int64
	for _, p := range env.People(t) {
		if p.Role == auth.RoleParent {
			alex = p.ID
			break
		}
	}
	token, _, err := env.Auth.OpenPinSession(t.Context(), wall.DeviceID, alex)
	if err != nil {
		t.Fatal(err)
	}
	by := wall.With("X-Signed-In", "yes")
	by.SetCookie(auth.PinCookieName, token)
	apitest.WantStatus(t, apitest.Do(t, by, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	apitest.WantStatus(t, putFriday(t, wall, fToyStory, env.Person(t, "Fi").ID), http.StatusLocked)
	if g := getFriday(t, env.AsParent(t)); g.IsPicked {
		t.Errorf("a locked screen made a pick: %+v", g)
	}
}

func TestWhichFridayInAnotherZone(t *testing.T) {
	t.Parallel()
	// The clock starts Monday 14 Dec 2026, 16:05 UTC. Friday 18 Dec 23:30 UTC
	// is still Friday in Chicago and already Saturday in Auckland, and
	// Friday 18 Dec 02:00 UTC is still Thursday in Chicago.
	for _, tc := range []struct {
		name string
		zone string
		at   time.Duration
		want string
	}{
		{"Chicago, Thursday evening there", "America/Chicago", 3*24*time.Hour + 10*time.Hour, "2026-12-18"},
		{"Chicago, Friday evening there", "America/Chicago", 4*24*time.Hour + 7*time.Hour + 25*time.Minute, "2026-12-18"},
		{"Auckland, already Saturday", "Pacific/Auckland", 4*24*time.Hour + 7*time.Hour + 25*time.Minute, "2026-12-25"},
		{"Auckland, Friday there", "Pacific/Auckland", 3*24*time.Hour + 10*time.Hour, "2026-12-18"},
		{"Honolulu, Friday there while UTC is Saturday", "Pacific/Honolulu", 4*24*time.Hour + 10*time.Hour, "2026-12-18"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := fridayWorld(t)
			if err := store.Exec(t.Context(), env.DB, "set zone", `UPDATE household_settings SET timezone = $1`, tc.zone); err != nil {
				t.Fatal(err)
			}
			env.Clock.Advance(tc.at)
			if g := getFriday(t, env.AsDevice(t)); g.On != tc.want {
				t.Errorf("on %s, want %s", g.On, tc.want)
			}
		})
	}
}

func TestAPersonOrFilmGoingBetweenTheCheckAndTheWrite(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		sql  string
		want int
	}{
		{"the person goes", `DELETE FROM people WHERE id = $1::bigint AND $2::bigint > 0`, http.StatusConflict},
		{"the film goes", `DELETE FROM movie_films WHERE tmdb_key = $2::bigint AND $1::bigint > 0`, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := fridayWorld(t)
			ctx := t.Context()
			fi := env.Person(t, "Fi").ID
			// The write waits a second after the checks, and the test removes
			// what the pick points at meanwhile.
			for _, q := range []string{
				`CREATE FUNCTION test_wait() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_sleep(1); RETURN NEW; END $$`,
				`CREATE TRIGGER test_wait BEFORE INSERT ON movie_friday FOR EACH ROW EXECUTE FUNCTION test_wait()`,
			} {
				if err := store.Exec(ctx, env.DB, "trigger", q); err != nil {
					t.Fatal(err)
				}
			}
			done := make(chan int)
			go func() {
				resp := putFriday(t, env.AsDevice(t), fToyStory, fi)
				_ = resp.Body.Close()
				done <- resp.StatusCode
			}()
			// Wait until the write is inside the trigger, so the delete always
			// lands between the checks and the write.
			waitUntil(t, "a backend sleeping in the trigger", func() bool {
				n, err := store.QueryOne(ctx, env.DB, "count sleepers", store.Value[int],
					`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event = 'PgSleep'`)
				return err == nil && n > 0
			})
			if err := store.Exec(ctx, env.DB, "take away", tc.sql, fi, int64(fToyStory)); err != nil {
				t.Fatal(err)
			}
			if got := <-done; got != tc.want {
				t.Errorf("the PUT answered %d, want %d", got, tc.want)
			}
		})
	}
}

// waitUntil polls every 5 ms, for up to 10 s, until ok says so.
func waitUntil(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("gave up waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestTheFridayMarkIsOnTheFilmWhereverItIsSent(t *testing.T) {
	t.Parallel()
	env := fridayWorld(t)
	fi := env.Person(t, "Fi").ID
	apitest.WantStatus(t, putFriday(t, env.AsDevice(t), fMoana, fi), http.StatusOK)
	marked := func(l wire.FilmList) []int64 {
		var out []int64
		for _, f := range l.Films {
			if f.IsFriday {
				out = append(out, f.ID)
			}
		}
		return out
	}
	for _, tc := range []struct {
		name  string
		rules func()
		as    *apitest.Client
		want  []int64
	}{
		{"the wall", nil, env.AsDevice(t), []int64{fMoana}},
		{"a parent", nil, env.AsParent(t), []int64{fMoana}},
		{"a kid who may not see the film", func() {
			setRule(t, env, "movies.films.sevenup", wire.VisibilityInput{Audience: "parents"})
		}, env.AsPerson(t, fi), nil},
	} {
		if tc.rules != nil {
			tc.rules()
		}
		if got := marked(readSet(t, tc.as, "home", "&limit=100")); !slices.Equal(got, tc.want) {
			t.Errorf("%s: home shelf marks %v, want %v", tc.name, got, tc.want)
		}
		if tc.want == nil {
			continue
		}
		if got := readFilm(t, tc.as, fMoana); !got.IsFriday {
			t.Errorf("%s: the one film is not marked", tc.name)
		}
	}
	if got := readFilm(t, env.AsParent(t), fToyStory); got.IsFriday {
		t.Error("a film that is not the pick is marked")
	}
	if got := marked(readSet(t, env.AsParent(t), "friday", "&limit=100")); !slices.Equal(got, []int64{fMoana}) {
		t.Errorf("friday shelf marks %v", got)
	}
}
