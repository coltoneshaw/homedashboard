package chores_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func intPtr(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

// raceWorld has Fi and Wren with one weekly job each, ticked over five weeks
// (the clock is Monday 14 December):
//
//	week of  16 Nov  Wren 3
//	         23 Nov  nobody
//	         30 Nov  Fi 3, Wren 3 (a tie)
//	          7 Dec  Fi 3
//	         14 Dec  Wren 3, and Fi has two jobs left (3 and 2 stars)
func raceWorld(t *testing.T) *world {
	t.Helper()
	w := newWorld(t)
	fiJob := w.owned(t, w.fiID, "weekly", 3)
	wrenJob := w.owned(t, w.wrenID, "weekly", 3)
	w.owned(t, w.fiID, "daily", 2)
	for _, c := range []struct {
		job  int64
		date string
	}{
		{wrenJob, "2026-11-17"}, {fiJob, "2026-12-01"}, {wrenJob, "2026-12-01"}, {fiJob, "2026-12-08"}, {wrenJob, "2026-12-14"},
	} {
		tick(t, w.parent, c.job, c.date, nil, http.StatusOK)
	}
	return w
}

func TestThePlaceAndTheWeeksBefore(t *testing.T) {
	t.Parallel()
	w := raceWorld(t)
	b := w.board(t, w.parent, "")

	type week struct {
		start        string
		stars, place int
	}
	tests := []struct {
		name                string
		person              int64
		stars, last         int
		place, placeLast    any
		leftJobs, leftStars int
		weeks               []week
	}{
		{"Fi is second this week", w.fiID, 0, 3, 2, 1, 2, 5, []week{
			{"2026-11-16", 0, 2}, {"2026-11-23", 0, 0}, {"2026-11-30", 3, 1}, {"2026-12-07", 3, 1},
		}},
		{"Wren leads this week", w.wrenID, 3, 0, 1, 2, 0, 0, []week{
			{"2026-11-16", 3, 1}, {"2026-11-23", 0, 0}, {"2026-11-30", 3, 1}, {"2026-12-07", 0, 2},
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var p wire.ChorePerson
			for _, c := range b.People {
				if c.PersonID == tc.person {
					p = c
				}
			}
			if p.StarsThisWeek == nil || *p.StarsThisWeek != tc.stars || p.StarsLastWeek == nil || *p.StarsLastWeek != tc.last {
				t.Fatalf("stars = %v / %v, want %d / %d", intPtr(p.StarsThisWeek), intPtr(p.StarsLastWeek), tc.stars, tc.last)
			}
			if intPtr(p.Place) != tc.place || intPtr(p.PlaceLastWeek) != tc.placeLast {
				t.Fatalf("place = %v, last week %v, want %v and %v", intPtr(p.Place), intPtr(p.PlaceLastWeek), tc.place, tc.placeLast)
			}
			if p.LeftThisWeek != tc.leftJobs || p.LeftStars != tc.leftStars {
				t.Fatalf("left = %d jobs, %d stars", p.LeftThisWeek, p.LeftStars)
			}
			if len(p.Weeks) != len(tc.weeks) {
				t.Fatalf("weeks = %+v", p.Weeks)
			}
			for i, want := range tc.weeks {
				if got := p.Weeks[i]; got.WeekStart != want.start || got.Stars != want.stars || got.Place == nil || *got.Place != want.place {
					t.Errorf("week %d = %+v, want %+v", i, got, want)
				}
			}
		})
	}
	if f := b.Family; f.StarsThisWeek != 3 || f.StarsLastWeek != 3 || f.LastWeekWinner == nil ||
		f.LastWeekWinner.PersonID != w.fiID || f.LastWeekWinner.Stars != 3 {
		t.Fatalf("family = %+v", f)
	}
	if b.IsMoreForParents {
		t.Fatal("nothing was kept from a parent")
	}
}

func TestNoWinnerWithoutAStarOrWithATie(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		query string
	}{
		{"a tie", "?date=2026-12-07"},
		{"a week nobody earned", "?date=2026-11-30"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := raceWorld(t)
			b := w.board(t, w.parent, tc.query)
			if b.Family.LastWeekWinner != nil {
				t.Fatalf("winner = %+v", b.Family.LastWeekWinner)
			}
		})
	}
}

func TestAPersonLeftOutOfTheRaceHasNoPlaceOrTotal(t *testing.T) {
	t.Parallel()
	w := raceWorld(t)
	rule := apitest.Do(t, w.parent, http.MethodPut, "/api/v1/visibility/"+url.PathEscape("chores.race."+strconv.FormatInt(w.fiID, 10)),
		wire.VisibilityInput{Audience: "parents"})
	apitest.WantStatus(t, rule, http.StatusOK)

	tests := []struct {
		name   string
		client *apitest.Client
		fiSeen bool
		more   bool
		winner bool
	}{
		{"a parent sees every kid", w.parent, true, false, true},
		{"the kid whose stars they are does not", w.fi, false, true, false},
		{"a sibling does not", w.wren, false, true, false},
		{"the wall with nobody signed in does not", w.env.AsDevice(t), false, true, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			b := w.board(t, tc.client, "")
			var fi, wren wire.ChorePerson
			for _, p := range b.People {
				if p.PersonID == w.fiID {
					fi = p
				} else {
					wren = p
				}
			}
			if seen := fi.StarsThisWeek != nil || fi.StarsLastWeek != nil || fi.Place != nil || fi.PlaceLastWeek != nil || len(fi.Weeks) > 0; seen != tc.fiSeen {
				t.Fatalf("Fi's race places sent = %v: %+v", seen, fi)
			}
			if fi.PersonID != w.fiID || len(fi.Jobs) != 2 {
				t.Fatalf("Fi's jobs and their stars are the family's: %+v", fi)
			}
			if b.IsMoreForParents != tc.more || (b.Family.LastWeekWinner != nil) != tc.winner {
				t.Fatalf("more = %v, winner = %+v", b.IsMoreForParents, b.Family.LastWeekWinner)
			}
			if tc.fiSeen {
				return
			}
			// Without Fi in it Wren is first, and the family's stars are Wren's.
			// Places are the parents' alone, so the kid and the wall are sent
			// Wren's stars and no place.
			if wren.Place != nil || *wren.StarsThisWeek != 3 || b.Family.StarsThisWeek != 3 || b.Family.StarsLastWeek != 0 {
				t.Fatalf("wren = %+v, family = %+v", wren, b.Family)
			}
		})
	}
}

// A trip in the week: Fi is away Monday and Tuesday with a weekly job and a
// daily job. Wednesday the board is read, after Fi is back.
func TestTheRaceWithATripInTheWeek(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		jobs func(weekly, daily int64, w *world) []wire.ChoreTripJob
		// What each person's number is on Wednesday, as done and due.
		fi, wren [2]int
		// Whether Wren ticks the weekly job while Fi is away.
		wrenTicks bool
		// Wren's stars this week.
		wrenStars int
	}{
		{"excused", func(weekly, daily int64, _ *world) []wire.ChoreTripJob {
			return []wire.ChoreTripJob{excuse(weekly), excuse(daily)}
		}, [2]int{0, 2}, [2]int{0, 0}, false, 0},
		{"handed over and done by the stand-in", func(weekly, daily int64, w *world) []wire.ChoreTripJob {
			return []wire.ChoreTripJob{handTo(weekly, w.wrenID), excuse(daily)}
		}, [2]int{0, 1}, [2]int{1, 1}, true, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			weekly := w.owned(t, w.fiID, "weekly", 3)
			daily := w.owned(t, w.fiID, "daily", 2)
			w.trip(t, away(w.fiID, "2026-12-14", "2026-12-15", tt.jobs(weekly, daily, w)...), http.StatusCreated)
			if tt.wrenTicks {
				tick(t, w.wren, weekly, "", nil, http.StatusOK)
			}
			w.advance(t, 2*day)

			b := w.board(t, w.parent, "")
			for _, p := range b.People {
				switch p.PersonID {
				case w.fiID:
					if [2]int{p.DoneSoFar, p.DueSoFar} != tt.fi {
						t.Fatalf("Fi = %+v, want %v", p, tt.fi)
					}
				case w.wrenID:
					if [2]int{p.DoneSoFar, p.DueSoFar} != tt.wren || *p.StarsThisWeek != tt.wrenStars {
						t.Fatalf("Wren = %+v, want %v with %d stars", p, tt.wren, tt.wrenStars)
					}
				}
			}
		})
	}
}

// A rule that names people on Fi's race line: the parents and the named kid
// see Fi's places, a sibling and the wall do not, and the board says there is
// more for the parents. Tokens are held to the same rule on GET /chores, with
// no rule too, so a token is never told what a screen is not.
func TestARaceLineNamedToSomeoneIsKeptFromTheRest(t *testing.T) {
	t.Parallel()
	rules := []struct {
		name string
		rule *wire.VisibilityInput
		// Whether each reader is sent Fi's places: parent, Fi, Wren, wall, token.
		parent, fi, wren, wall, token bool
	}{
		{"no rule", nil, true, true, true, true, true},
		{"named to Fi", &wire.VisibilityInput{Audience: "people"}, true, true, false, false, false},
	}
	for _, r := range rules {
		readers := []struct {
			name   string
			client func(w *world, t *testing.T) *apitest.Client
			sees   bool
		}{
			{"a parent", func(w *world, _ *testing.T) *apitest.Client { return w.parent }, r.parent},
			{"Fi", func(w *world, _ *testing.T) *apitest.Client { return w.fi }, r.fi},
			{"Wren", func(w *world, _ *testing.T) *apitest.Client { return w.wren }, r.wren},
			{"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.env.AsDevice(t) }, r.wall},
			{"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }, r.token},
			{"a write token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "write") }, r.token},
		}
		for _, rd := range readers {
			t.Run(r.name+", read by "+rd.name, func(t *testing.T) {
				t.Parallel()
				w := raceWorld(t)
				if r.rule != nil {
					in := *r.rule
					in.PersonIDs = []int64{w.fiID}
					path := "/api/v1/visibility/" + url.PathEscape("chores.race."+strconv.FormatInt(w.fiID, 10))
					apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, path, in), http.StatusOK)
				}
				b := w.board(t, rd.client(w, t), "")
				var fi wire.ChorePerson
				for _, p := range b.People {
					if p.PersonID == w.fiID {
						fi = p
					}
				}
				seen := fi.StarsThisWeek != nil || fi.StarsLastWeek != nil || fi.Place != nil || fi.PlaceLastWeek != nil || len(fi.Weeks) > 0
				if seen != rd.sees {
					t.Errorf("Fi's places sent = %v, want %v: %+v", seen, rd.sees, fi)
				}
				if b.IsMoreForParents == rd.sees {
					t.Errorf("isMoreForParents = %v for a reader who sees = %v", b.IsMoreForParents, rd.sees)
				}
			})
		}
	}
}

// Places are for parents. A parent, signed in anywhere (on the wall by PIN
// too), is sent place, placeLastWeek, starsChange, behindNext, each week's
// place and the family's lastWeekWinner, as before. Any other reader (a kid,
// the screen with nobody signed in, a token without the admin scope) is sent
// the stars and none of those keys: absent from the JSON, not zero. People
// always come in the family's own order, never by stars (Wren leads this
// week, and Fi is still first in the list).
func TestPlacesAreForParentsAndTheListIsInTheFamilysOrder(t *testing.T) {
	t.Parallel()
	placeKeys := []string{`"place":`, `"placeLastWeek":`, `"starsChange":`, `"behindNext":`, `"lastWeekWinner":`}
	readers := []struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
		places bool
	}{
		{"a parent signed in at the wall by PIN", func(w *world, _ *testing.T) *apitest.Client { return w.parent }, true},
		{"an admin token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "admin") }, true},
		{"a kid", func(w *world, _ *testing.T) *apitest.Client { return w.fi }, false},
		{"the other kid", func(w *world, _ *testing.T) *apitest.Client { return w.wren }, false},
		{"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.env.AsDevice(t) }, false},
		{"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }, false},
		{"a write token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "write") }, false},
	}
	for _, rd := range readers {
		t.Run(rd.name, func(t *testing.T) {
			t.Parallel()
			w := raceWorld(t)
			resp := apitest.Do(t, rd.client(w, t), http.MethodGet, "/api/v1/chores", nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			raw, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			text := string(raw)
			for _, key := range placeKeys {
				if got := strings.Contains(text, key); got != rd.places {
					t.Errorf("the JSON holds %s = %v, want %v", key, got, rd.places)
				}
			}
			// The stars are sent to everyone: 'stars only'.
			if !strings.Contains(text, `"starsThisWeek":`) || !strings.Contains(text, `"starsLastWeek":`) {
				t.Errorf("a reader was not sent the stars: %s", text)
			}
			if rd.places && !strings.Contains(text, `"place":0`) {
				t.Errorf("a parent's week with no stars lost its place of 0: %s", text)
			}
			var b wire.ChoresBoard
			if err := json.Unmarshal(raw, &b); err != nil {
				t.Fatal(err)
			}
			if len(b.People) != 2 || b.People[0].PersonID != w.fiID || b.People[1].PersonID != w.wrenID {
				t.Fatalf("the list is not the family's order (Fi, then Wren): %+v", b.People)
			}
			if wren := b.People[1]; wren.StarsThisWeek == nil || *wren.StarsThisWeek != 3 || *b.People[0].StarsThisWeek != 0 {
				t.Fatalf("Wren leads on stars, and the order must not show it: %+v", b.People)
			}
		})
	}
}
