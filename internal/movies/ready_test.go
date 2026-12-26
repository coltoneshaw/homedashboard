package movies_test

import (
	"net/http"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// arrives makes the stand-in say these requested films are at home.
func arrives(seer *stand, films ...float64) {
	seer.set(func(s *stand) {
		s.mirrorEdit = editRequests(func(row map[string]any) {
			for _, film := range films {
				if media, ok := requestFor(row, film); ok {
					row["status"] = 2
					media["status"] = 5
				}
			}
		})
	})
}

// refile makes the request for one film a request for another.
func refile(row map[string]any, from, to float64) (map[string]any, bool) {
	media, ok := requestFor(row, from)
	if ok {
		media["tmdbId"] = to
	}
	return media, ok
}

func readyNotices(t *testing.T, c *apitest.Client) []wire.Notice {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var out []wire.Notice
	for _, n := range apitest.Decode[wire.NoticeList](t, resp).Notices {
		if n.Type == "movies.ready" {
			out = append(out, n)
		}
	}
	return out
}

func TestAFilmSomebodyAskedForTellsWhenItIsReady(t *testing.T) {
	t.Parallel()
	const wall = "wall"
	// 1010 is a request made in Seerr by its user 3, on its way.
	const inSeerr = 1010
	for _, tc := range []struct {
		name string
		// asker asks on the dashboard; wall is nobody signed in, empty is
		// nobody at all.
		asker string
		// mapped is who Seerr's user 3 is.
		mapped string
		film   int
		// open is who a parent has opened Grown-ups to.
		open string
		// told and not are who reads the notice and who does not.
		told, not []string
	}{
		{name: "a kid asked", asker: "Fi", film: askable, told: []string{"Fi", "Alex"}, not: []string{"Wren", wall}},
		{name: "a parent asked", asker: "Alex", film: askable, told: []string{"Alex", "Jo"}, not: []string{"Fi", wall}},
		{name: "asked at the bare wall", asker: wall, film: askable, told: []string{"Alex"}, not: []string{"Fi", wall}},
		{name: "a kid asked in Seerr", mapped: "Wren", film: inSeerr, told: []string{"Wren", "Alex"}, not: []string{"Fi", wall}},
		{name: "a kid asked in Seerr for a Grown-ups film", mapped: "Wren", film: alien, told: []string{"Alex"}, not: []string{"Wren", wall}},
		{name: "a kid with Grown-ups open to them", mapped: "Wren", film: alien, open: "Wren", told: []string{"Wren", "Alex"}, not: []string{"Fi", wall}},
		{name: "asked in Seerr by nobody in the family", film: inSeerr, not: []string{"Alex", "Fi", wall}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			env := asking(t, seer)
			as := func(who string) *apitest.Client {
				if who == wall {
					return env.AsDevice(t)
				}
				return env.AsPerson(t, env.Person(t, who).ID)
			}
			if tc.mapped != "" {
				resp := apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, mapPath(3),
					wire.SeerrUserMap{PersonID: new(env.Person(t, tc.mapped).ID)})
				apitest.WantStatus(t, resp, http.StatusOK)
			}
			if tc.film == alien {
				// The stand-in's request on its way is for Alien instead.
				seer.set(func(s *stand) {
					s.mirrorEdit = editRequests(func(row map[string]any) { refile(row, inSeerr, alien) })
				})
			}
			if tc.open != "" {
				setRule(t, env, "movies.films.grownups",
					wire.VisibilityInput{Audience: "people", PersonIDs: []int64{env.Person(t, tc.open).ID}})
			}
			syncSeerr(t, env)
			if tc.asker != "" {
				ask(t, as(tc.asker), tc.film)
				syncSeerr(t, env)
			}
			if n := readyNotices(t, env.AsParent(t)); len(n) != 0 {
				t.Fatalf("before it is ready: %+v", n)
			}
			if tc.film == alien {
				seer.set(func(s *stand) {
					s.mirrorEdit = editRequests(func(row map[string]any) {
						if media, ok := refile(row, inSeerr, alien); ok {
							row["status"] = 2
							media["status"] = 5
						}
					})
				})
			} else {
				arrives(seer, float64(tc.film))
			}
			env.Clock.Advance(5 * time.Minute)
			syncSeerr(t, env)
			for _, who := range tc.told {
				n := readyNotices(t, as(who))
				if len(n) != 1 || n[0].Subject != strconv.Itoa(tc.film) || n[0].Kind != "event" {
					t.Fatalf("%s reads %+v, want one for %d", who, n, tc.film)
				}
			}
			for _, who := range tc.not {
				if n := readyNotices(t, as(who)); len(n) != 0 {
					t.Errorf("%s reads %+v", who, n)
				}
			}
			if len(tc.told) == 0 {
				return
			}
			// Dismissed, then synced again: it stays down.
			parent := env.AsParent(t)
			first := readyNotices(t, parent)[0]
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/notices/"+strconv.FormatInt(first.ID, 10), nil), http.StatusNoContent)
			env.Clock.Advance(time.Hour)
			syncSeerr(t, env)
			if n := readyNotices(t, parent); len(n) != 0 {
				t.Fatalf("told again: %+v", n)
			}
		})
	}
}

func TestFilmsAlreadyAtHomeWhenFirstReadTellNobody(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		seeded bool
	}{
		{name: "the first sync"},
		// The seeded sets hold 1010 on its way, filed by Seerr's user 3.
		{name: "the first sync over seeded films", seeded: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			arrives(seer, 1010, 1008)
			env := seerrEnv(t, "", seerr.APIKey)
			if tc.seeded {
				env.Seeded(t)
			}
			apitest.WantStatus(t, apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/seerr",
				wire.IntegrationInput{Settings: map[string]string{"address": seer.URL}}), http.StatusOK)
			resp := apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, mapPath(3),
				wire.SeerrUserMap{PersonID: new(env.Person(t, "Wren").ID)})
			apitest.WantStatus(t, resp, http.StatusOK)
			syncSeerr(t, env)
			env.Clock.Advance(time.Hour)
			syncSeerr(t, env)
			if got := shelfIDs(readSet(t, env.AsParent(t), "home", "&limit=100")); !slices.Contains(got, 1010) {
				t.Fatalf("home %v, want 1010 in it", got)
			}
			if n := readyNotices(t, env.AsParent(t)); len(n) != 0 {
				t.Fatalf("told of %+v", n)
			}
		})
	}
}
