package movies_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const usersPath = "/api/v1/movies/seerr-users"

func mapPath(user int) string { return fmt.Sprintf("%s/%d", usersPath, user) }

// asRequestedBy makes the stand-in say Seerr user id filed the film's request.
func asRequestedBy(seer *stand, film float64, id int) {
	seer.set(func(s *stand) {
		prev := s.mirrorEdit
		s.mirrorEdit = func(path string, m map[string]any) {
			if prev != nil {
				prev(path, m)
			}
			editRequests(func(row map[string]any) {
				if _, ok := requestFor(row, film); ok {
					row["requestedBy"] = map[string]any{"id": id, "username": "tern", "displayName": "tern"}
				}
			})(path, m)
		}
	})
}

func mapTo(t *testing.T, c *apitest.Client, user int, person *int64) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPut, mapPath(user), wire.SeerrUserMap{PersonID: person})
}

func TestOnlyAParentReadsOrSetsTheMapping(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	fi := env.Person(t, "Fi").ID
	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		status int
	}{
		{"a parent", func() *apitest.Client { return env.AsParent(t) }, http.StatusOK},
		{"a kid", func() *apitest.Client { return env.AsPerson(t, fi) }, http.StatusForbidden},
		{"a bare wall", func() *apitest.Client { return env.AsDevice(t) }, http.StatusForbidden},
		{"nobody", func() *apitest.Client { return env.Anonymous() }, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.client()
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, usersPath, nil), tc.status)
			apitest.WantStatus(t, mapTo(t, c, 2, &fi), tc.status)
		})
	}
}

func TestTheMappingListsSeerrsUsersByNameWithNoAddress(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	wren := env.Person(t, "Wren").ID
	apitest.WantStatus(t, mapTo(t, parent, 3, &wren), http.StatusOK)
	resp := apitest.Do(t, parent, http.MethodGet, usersPath, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	users := apitest.Decode[wire.SeerrUsers](t, resp).Users
	if len(users) < 3 {
		t.Fatalf("%+v", users)
	}
	for i, u := range users {
		if u.Name == "" || strings.Contains(u.Name, "@") {
			t.Errorf("name %q", u.Name)
		}
		if i > 0 && users[i-1].Name > u.Name && users[i-1].Name != "" {
			t.Errorf("not by name: %q before %q", users[i-1].Name, u.Name)
		}
		if (u.ID == 3) != (u.PersonID != nil) || (u.PersonID != nil && *u.PersonID != wren) {
			t.Errorf("user %d mapped to %v", u.ID, u.PersonID)
		}
	}
}

func TestAMappedSeerrUserShowsAFaceOnTheirRequestsAtOnce(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	asRequestedBy(seer, 1008, 2)
	asRequestedBy(seer, 1010, 3)
	syncSeerr(t, env)
	jo, fi := env.Person(t, "Jo").ID, env.Person(t, "Fi").ID

	askedBy := func(film int) *int64 { return readFilm(t, parent, film).AskedBy }
	if askedBy(1008) != nil || askedBy(1010) != nil {
		t.Fatal("a face before any mapping")
	}
	for _, tc := range []struct {
		name   string
		user   int
		person *int64
		film   int
		want   *int64
	}{
		{"mapped", 2, &jo, 1008, &jo},
		{"the other user stays unmapped", 2, &jo, 1010, nil},
		{"a person with two Seerr users", 3, &jo, 1010, &jo},
		{"a user moved to another person", 2, &fi, 1008, &fi},
		{"cleared", 2, nil, 1008, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apitest.WantStatus(t, mapTo(t, parent, tc.user, tc.person), http.StatusOK)
			got := askedBy(tc.film)
			if (got == nil) != (tc.want == nil) || (got != nil && *got != *tc.want) {
				t.Fatalf("askedBy %v, want %v", got, tc.want)
			}
			if name := readFilm(t, parent, tc.film).AskedByName; name == nil || *name != "tern" {
				t.Errorf("the name is the fallback and stays: %v", name)
			}
		})
	}
}

func TestEveryReaderOfAFilmSeesTheMappedFaceAndNothingOfTheSeerrUser(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	asRequestedBy(seer, 1008, 2)
	syncSeerr(t, env)
	jo := env.Person(t, "Jo").ID
	apitest.WantStatus(t, mapTo(t, env.AsParent(t), 2, &jo), http.StatusOK)
	for name, c := range map[string]*apitest.Client{
		"a parent": env.AsParent(t), "a kid": env.AsPerson(t, env.Person(t, "Wren").ID), "a wall": env.AsDevice(t),
	} {
		for _, path := range []string{filmPath(1008, ""), "/api/v1/movies/films?shelf=waiting"} {
			resp := apitest.Do(t, c, http.MethodGet, path, nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			body := string(readBody(t, resp))
			if !strings.Contains(body, fmt.Sprintf(`"askedBy":%d`, jo)) && name != "a kid" {
				t.Errorf("%s: no face in %s", name, path)
			}
			if strings.Contains(body, "seerrUser") || strings.Contains(body, "@") {
				t.Errorf("%s: a Seerr user's detail in %s", name, path)
			}
		}
	}
}

func TestTheWallsOwnAskKeepsItsAskerOverTheMapping(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := asking(t, seer)
	jo, fi := env.Person(t, "Jo").ID, env.Person(t, "Fi").ID
	parent := env.AsParent(t)
	// The kids' request user is mapped to Jo; Fi asks at the wall.
	apitest.WantStatus(t, mapTo(t, parent, 3, &jo), http.StatusOK)
	ask(t, env.AsPerson(t, fi), askable)
	syncSeerr(t, env)
	got := readFilm(t, parent, askable)
	if got.AskedBy == nil || *got.AskedBy != fi {
		t.Fatalf("askedBy %v, want Fi (%d)", got.AskedBy, fi)
	}
	// A bare wall asks as nobody, and the mapping does not name one.
	ask(t, env.AsDevice(t), 1201)
	syncSeerr(t, env)
	if got := readFilm(t, parent, 1201); got.AskedBy != nil {
		t.Fatalf("a bare wall's ask shows %d", *got.AskedBy)
	}
}

func TestARemovedPersonClearsTheirMapping(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	asRequestedBy(seer, 1008, 2)
	syncSeerr(t, env)
	wren := env.Person(t, "Wren").ID
	apitest.WantStatus(t, mapTo(t, parent, 2, &wren), http.StatusOK)
	if err := store.Exec(t.Context(), env.DB, "remove a person", `DELETE FROM people WHERE id = $1`, wren); err != nil {
		t.Fatal(err)
	}
	if got := readFilm(t, parent, 1008).AskedBy; got != nil {
		t.Fatalf("a removed person still shows: %d", *got)
	}
	n, err := store.QueryOne(t.Context(), env.DB, "count mappings", store.Value[int], `SELECT count(*) FROM movie_seerr_people`)
	if err != nil || n != 0 {
		t.Fatalf("%d mappings left, %v", n, err)
	}
}

func TestMappingRefusesWhatSeerrOrTheFamilyDoNotHave(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	jo := env.Person(t, "Jo").ID
	nobody := int64(99999)
	for _, tc := range []struct {
		name   string
		user   int
		person *int64
		status int
	}{
		{"a plain user", 2, &jo, http.StatusOK},
		{"the administrator", 1, &jo, http.StatusOK},
		{"clearing one never mapped", 3, nil, http.StatusOK},
		{"a user Seerr does not list", 99, &jo, http.StatusUnprocessableEntity},
		{"a person who is not in the family", 2, &nobody, http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apitest.WantStatus(t, mapTo(t, parent, tc.user, tc.person), tc.status)
		})
	}
}

func TestMappingNeedsAConnectedSeerr(t *testing.T) {
	t.Parallel()
	env := seerrEnv(t, "", "")
	parent := env.AsParent(t)
	jo := env.Person(t, "Jo").ID
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, usersPath, nil), http.StatusConflict)
	apitest.WantStatus(t, mapTo(t, parent, 2, &jo), http.StatusConflict)
}

func TestAnInactivePersonShowsNoFaceOnTheirRequests(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	asRequestedBy(seer, 1008, 2)
	syncSeerr(t, env)
	wren := env.Person(t, "Wren").ID
	apitest.WantStatus(t, mapTo(t, parent, 2, &wren), http.StatusOK)
	if got := readFilm(t, parent, 1008).AskedBy; got == nil || *got != wren {
		t.Fatalf("no face before the person goes inactive: %v", got)
	}
	if err := store.Exec(t.Context(), env.DB, "make a person inactive", `UPDATE people SET active = false WHERE id = $1`, wren); err != nil {
		t.Fatal(err)
	}
	film := readFilm(t, parent, 1008)
	if film.AskedBy != nil {
		t.Fatalf("an inactive person still shows: %d", *film.AskedBy)
	}
	if film.AskedByName == nil || *film.AskedByName != "tern" {
		t.Errorf("the name is the fallback: %v", film.AskedByName)
	}
}
