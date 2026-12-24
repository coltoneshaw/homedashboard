package movies_test

import (
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/movies"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// syncDetails are the sentences the Seerr Sync's log entries carry, newest
// first: what Admin shows of each run.
func syncDetails(t *testing.T, env *apitest.Env) []string {
	t.Helper()
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/logs?level=debug,info,warn,error&subject="+movies.SeerrKey, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var out []string
	for _, e := range apitest.Decode[wire.LogList](t, resp).Entries {
		if e.Detail != "" {
			out = append(out, e.Detail)
		}
	}
	return out
}

func TestALibraryLargerThanOneRunFillsOverFiveMinuteRuns(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	// Sixty more films at home than the stand-in has, all plain G films.
	seer.set(func(s *stand) {
		s.mirrorEdit = func(path string, m map[string]any) {
			if path != "/api/v1/media" {
				return
			}
			rs, _ := m["results"].([]any)
			for i := range 60 {
				rs = append(rs, map[string]any{"tmdbId": 7000 + i, "mediaType": "movie", "status": 5})
			}
			m["results"] = rs
		}
	})
	want := len(standHome) + 60
	var counts []int
	for run := 0; run < 6 && (len(counts) == 0 || counts[len(counts)-1] < want); run++ {
		if run > 0 {
			env.Clock.Advance(5 * time.Minute)
		}
		syncSeerr(t, env)
		// A parent signed in a while ago has idled back to a kid.
		counts = append(counts, len(readSet(t, env.AsParent(t), "home", "&limit=100").Films))
	}
	// Each run reads its 40 and the next run goes on, with no hourly read.
	if last := counts[len(counts)-1]; last != want || len(counts) > 4 || !slices.IsSorted(counts) || counts[0] >= want {
		t.Fatalf("films at home after each run: %v, want %d within four runs", counts, want)
	}
	if m := seer.count("media"); m != 1 {
		t.Fatalf("%d library reads, want 1: the rest filled from the films still to read", m)
	}
	if got := syncDetails(t, env); len(got) == 0 || !strings.Contains(got[len(got)-1], "still to read") {
		t.Fatalf("the first run says %q, want a count still to read", got)
	}
}

func TestTheSummarySaysWhenALibraryOrRequestListWasCut(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	seer.set(func(s *stand) {
		s.mirrorEdit = func(_ string, m map[string]any) {
			m["pageInfo"] = map[string]any{"pages": 50, "page": 1, "pageSize": 100, "results": 5000}
		}
	})
	syncSeerr(t, env)
	got := strings.Join(syncDetails(t, env), "\n")
	for _, want := range []string{"of 5000 requests; the rest is cut.", "of 5000 films at home; the rest is cut."} {
		if !strings.Contains(got, want) {
			t.Errorf("the log says %q, want it to say %q", got, want)
		}
	}
	// A list that fits says nothing of a cut.
	whole := seerrEnv(t, newStand(t).URL, seerr.APIKey)
	syncSeerr(t, whole)
	if got := strings.Join(syncDetails(t, whole), "\n"); strings.Contains(got, "cut") {
		t.Errorf("a whole library says %q", got)
	}
}

func TestWhoAskedIsPlainTextOrNothing(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	tern := "tern"
	for _, tc := range []struct {
		name    string
		film    float64
		display string
		user    string
		want    *string
	}{
		{"controls, bidi and zero width are dropped", 1008, "t\u202Ee\nr\u200Bn\t", "x", &tern},
		{"only invisible characters falls to the user name", 1010, "\u200B\n\u2066", "heron", ptr("heron")},
		{"an email address as the user name is no name", 1009, "", "heron@example.com", nil},
		{"nothing left of either is no name", 1006, "\r\n\u202E", "\u200B", nil},
	} {
		seer.set(func(s *stand) {
			prev := s.mirrorEdit
			s.mirrorEdit = func(path string, m map[string]any) {
				if prev != nil {
					prev(path, m)
				}
				editRequests(func(row map[string]any) {
					if _, ok := requestFor(row, tc.film); ok {
						row["requestedBy"] = map[string]any{"id": 2, "username": tc.user, "displayName": tc.display}
					}
				})(path, m)
			}
		})
	}
	syncSeerr(t, env)
	parent := env.AsParent(t)
	for _, tc := range []struct {
		film int
		want *string
	}{{1008, &tern}, {1010, ptr("heron")}, {1009, nil}, {1006, nil}} {
		resp := apitest.Do(t, parent, http.MethodGet, filmPath(tc.film, ""), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		got := apitest.Decode[wire.Film](t, resp).AskedByName
		if (got == nil) != (tc.want == nil) || (got != nil && *got != *tc.want) {
			t.Errorf("film %d: name %v, want %v", tc.film, got, tc.want)
		}
	}
}

func ptr(s string) *string { return &s }

func TestAKidAndTheWallNeverGetAGrownUpsFilmOnComingOrWaiting(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	// 1008 (waiting, asked by tern) is PG-13 and 1010 (on its way, asked by
	// heron) has no rating at all.
	seer.set(func(s *stand) {
		s.movieEdit = func(m map[string]any) {
			switch m["id"] {
			case float64(1008):
				m["releases"] = map[string]any{"results": []any{map[string]any{"iso_3166_1": "US", "release_dates": []any{
					map[string]any{"certification": "PG-13", "type": 3, "release_date": "1996-08-02T00:00:00.000Z"},
				}}}}
			case float64(1010):
				m["releases"] = map[string]any{"results": []any{}}
			}
		}
	})
	syncSeerr(t, env)
	fi := env.Person(t, "Fi").ID
	for name, c := range map[string]*apitest.Client{"kid": env.AsPerson(t, fi), "wall": env.AsDevice(t)} {
		if got := shelfIDs(readSet(t, c, "waiting", "&limit=100")); len(got) != 0 {
			t.Errorf("%s sees %v waiting", name, got)
		}
		coming := readSet(t, c, "coming", "&limit=100")
		if got := shelfIDs(coming); !slices.Equal(got, []int64{1009}) {
			t.Errorf("%s sees %v coming, want [1009]", name, got)
		}
		for _, id := range []int{1008, 1010} {
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, filmPath(id, ""), nil), http.StatusNotFound)
		}
		// Nothing in what they read says who asked for the films they may not see.
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/movies/films?shelf=waiting&limit=100", nil)
		if body := string(readBody(t, resp)); strings.Contains(body, "tern") || strings.Contains(body, "askedByName") {
			t.Errorf("%s reads %s", name, body)
		}
	}
	parent := env.AsParent(t)
	if got := shelfIDs(readSet(t, parent, "waiting", "")); !slices.Equal(got, []int64{1008}) {
		t.Errorf("a parent sees %v waiting", got)
	}
}

func TestAFailedRequestFoundBySearchIsApprovedForAKid(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	syncSeerr(t, env)
	fi := env.Person(t, "Fi").ID
	for _, tc := range []struct {
		name   string
		reader *apitest.Client
		status string
	}{
		{"parent", env.AsParent(t), "failed"},
		{"kid", env.AsPerson(t, fi), "approved"},
		{"wall", env.AsDevice(t), "approved"},
	} {
		waitOut(env)
		var found *wire.Film
		for _, f := range find(t, tc.reader, "Spirited Away", http.StatusOK).Films {
			if f.ID == 1009 {
				found = &f
			}
		}
		if found == nil || found.State != "coming" || found.SeerrStatus == nil || *found.SeerrStatus != tc.status {
			t.Errorf("%s: search finds %+v, want coming and %s", tc.name, found, tc.status)
		}
	}
}

func TestFilmsSeerrWillNotGiveAreParkedAndNeverStarveTheFill(t *testing.T) {
	t.Parallel()
	const marker = "Seerr could not give"
	libraryOf := func(bad, good int) func(string, map[string]any) {
		return func(path string, m map[string]any) {
			if path != "/api/v1/media" {
				return
			}
			rs, _ := m["results"].([]any)
			// The ones Seerr cannot give come first in its list.
			for i := range bad + good {
				id := 7000 + i
				if i >= bad {
					id = 7100 + i - bad
				}
				rs = append(rs, map[string]any{"tmdbId": id, "mediaType": "movie", "status": 5})
			}
			m["results"] = rs
		}
	}
	missing := func(n int) map[int]bool {
		out := map[int]bool{}
		for i := range n {
			out[7000+i] = true
		}
		return out
	}
	for _, tc := range []struct {
		name string
		bad  int
		good int
		// broke is whether Seerr answers 500 for the bad ones, not 404.
		broke bool
		// check runs after each five minute run, 1 first.
		runs  int
		check func(t *testing.T, run int, seer *stand, env *apitest.Env, logged string, home int)
	}{
		{
			"forty bad and sixty good: every good one arrives", 40, 60, false, 3,
			func(t *testing.T, run int, _ *stand, _ *apitest.Env, _ string, home int) {
				if want := len(standHome) + 60; run == 3 && home != want {
					t.Fatalf("after three runs %d films at home, want %d", home, want)
				}
			},
		},
		{
			"forty bad ones answering 500 and sixty good: every good one arrives", 40, 60, true, 3,
			func(t *testing.T, run int, _ *stand, _ *apitest.Env, _ string, home int) {
				if want := len(standHome) + 60; run == 3 && home != want {
					t.Fatalf("after three runs %d films at home, want %d", home, want)
				}
			},
		},
		{
			"a bad id answering 500 is counted, parked at three and logged once as news", 1, 5, true, 6,
			func(t *testing.T, run int, seer *stand, env *apitest.Env, logged string, _ int) {
				seer.mu.Lock()
				hits := seer.hits[7000]
				seer.mu.Unlock()
				if want := min(run, 3); hits != want {
					t.Fatalf("run %d: bad id read %d times, want %d", run, hits, want)
				}
				if n, want := strings.Count(logged, marker), min(run, 3)/run; n != want {
					t.Fatalf("run %d: %d log lines, want %d", run, n, want)
				}
				if warned := strings.Contains(logged, "level=WARN"); warned != (run == 1) {
					t.Fatalf("run %d: warned %v, want a warning on the first failure only\n%s", run, warned, logged)
				}
				if strings.Contains(logged, "127.0.0.1") || strings.Contains(logged, "localhost") {
					t.Fatalf("run %d: the log carries the service's address:\n%s", run, logged)
				}
			},
		},
		{
			"twenty films answering 500 beside ten that read is a partial outage: nobody is parked", 20, 10, true, 4,
			func(t *testing.T, run int, seer *stand, env *apitest.Env, _ string, _ int) {
				// Parked at three counted failures, a film is not read in run 4.
				// None was counted in run 1 (10 read, 20 failed), so each is read
				// in every run.
				seer.mu.Lock()
				hits := seer.hits[7000]
				seer.mu.Unlock()
				if hits != run {
					t.Fatalf("run %d: a failing film read %d times, want %d (it was counted against, or parked)", run, hits, run)
				}
			},
		},
		{
			"one bad film alone in a run, a kept film reads: it is counted and parked at three", 1, 0, true, 5,
			func(t *testing.T, run int, seer *stand, _ *apitest.Env, logged string, _ int) {
				seer.mu.Lock()
				hits := seer.hits[7000]
				seer.mu.Unlock()
				if want := min(run, 3); hits != want {
					t.Fatalf("run %d: film read %d times, want %d", run, hits, want)
				}
				if strings.Contains(logged, "127.0.0.1") || strings.Contains(logged, "localhost") {
					t.Fatalf("run %d: the log carries the service's address:\n%s", run, logged)
				}
			},
		},
		{
			"a bad id is tried three times, then parked", 1, 0, false, 6,
			func(t *testing.T, run int, seer *stand, env *apitest.Env, logged string, _ int) {
				seer.mu.Lock()
				hits := seer.hits[7000]
				seer.mu.Unlock()
				if want := min(run, 3); hits != want {
					t.Fatalf("run %d: bad id read %d times, want %d", run, hits, want)
				}
				if run >= 3 {
					if got := syncDetails(t, env); !strings.Contains(got[0], "Seerr could not give 1 films") {
						t.Fatalf("run %d: summary %q, want the parked count", run, got[0])
					}
				}
				if n, want := strings.Count(logged, marker), min(run, 3)/run; n != want {
					t.Fatalf("run %d: %d log lines, want %d", run, n, want)
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			var logbuf apitest.LogBuffer
			log := slog.New(slog.NewTextHandler(&logbuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
			env := seerrEnv(t, seer.URL, seerr.APIKey, apitest.WithLog(log))
			seer.set(func(s *stand) {
				s.mirrorEdit = libraryOf(tc.bad, tc.good)
				if tc.broke {
					s.broken = missing(tc.bad)
				} else {
					s.missing = missing(tc.bad)
				}
			})
			for run := 1; run <= tc.runs; run++ {
				if run > 1 {
					env.Clock.Advance(5 * time.Minute)
				}
				logbuf.Reset()
				syncSeerr(t, env)
				home := len(readSet(t, env.AsParent(t), "home", "&limit=100").Films)
				tc.check(t, run, seer, env, logbuf.String(), home)
			}
		})
	}
}

func TestAParkedFilmSeerrFixesArrivesOnTheDailyTry(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	seer.set(func(s *stand) {
		s.missing = map[int]bool{7000: true}
		s.mirrorEdit = func(path string, m map[string]any) {
			if path == "/api/v1/media" {
				rs, _ := m["results"].([]any)
				m["results"] = append(rs, map[string]any{"tmdbId": 7000, "mediaType": "movie", "status": 5})
			}
		}
	})
	for run := range 4 {
		if run > 0 {
			env.Clock.Advance(5 * time.Minute)
		}
		syncSeerr(t, env)
	}
	if got := len(readSet(t, env.AsParent(t), "home", "&limit=100").Films); got != len(standHome) {
		t.Fatalf("%d films at home with a parked one, want %d", got, len(standHome))
	}
	// Seerr fixes it; the runs of the next day leave it be until it is a day
	// since the last try.
	seer.set(func(s *stand) { s.missing = nil })
	for _, wait := range []time.Duration{5 * time.Minute, time.Hour, 22 * time.Hour} {
		env.Clock.Advance(wait)
		syncSeerr(t, env)
		if got := len(readSet(t, env.AsParent(t), "home", "&limit=100").Films); got != len(standHome) {
			t.Fatalf("%d films at home %v on, want %d", got, wait, len(standHome))
		}
	}
	env.Clock.Advance(2 * time.Hour)
	syncSeerr(t, env)
	if got := len(readSet(t, env.AsParent(t), "home", "&limit=100").Films); got != len(standHome)+1 {
		t.Fatalf("%d films at home after the daily try, want %d", got, len(standHome)+1)
	}
}

func TestAParkedFilmStillFailingIsTriedOnceADay(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	seer.set(func(s *stand) {
		s.broken = map[int]bool{7000: true}
		s.mirrorEdit = func(path string, m map[string]any) {
			if path == "/api/v1/media" {
				rs, _ := m["results"].([]any)
				m["results"] = append(rs, map[string]any{"tmdbId": 7000, "mediaType": "movie", "status": 5})
			}
		}
	})
	for run := range 5 {
		if run > 0 {
			env.Clock.Advance(5 * time.Minute)
		}
		syncSeerr(t, env)
	}
	hits := func() int {
		seer.mu.Lock()
		defer seer.mu.Unlock()
		return seer.hits[7000]
	}
	if got := hits(); got != 3 {
		t.Fatalf("%d reads in five runs, want 3", got)
	}
	env.Clock.Advance(25 * time.Hour)
	syncSeerr(t, env)
	if got := hits(); got != 4 {
		t.Fatalf("%d reads a day on, want 4", got)
	}
	env.Clock.Advance(time.Hour)
	syncSeerr(t, env)
	if got := hits(); got != 4 {
		t.Fatalf("%d reads an hour after the daily try, want 4", got)
	}
}

func TestAKeptFilmWhoseRefreshFailsIsParkedToo(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	syncSeerr(t, env)
	hits := func() int {
		seer.mu.Lock()
		defer seer.mu.Unlock()
		return seer.hits[1001]
	}
	before := hits()
	seer.set(func(s *stand) { s.broken = map[int]bool{1001: true} })
	// Its details are a month old, so every run asks again until it is parked.
	env.Clock.Advance(31 * 24 * time.Hour)
	for run := range 5 {
		if run > 0 {
			env.Clock.Advance(5 * time.Minute)
		}
		syncSeerr(t, env)
	}
	if got := hits() - before; got != 3 {
		t.Fatalf("%d refreshes in five runs, want 3", got)
	}
	// It stays on its set, with the details it had.
	if got := len(readSet(t, env.AsParent(t), "home", "&limit=100").Films); got != len(standHome) {
		t.Fatalf("%d films at home, want %d", got, len(standHome))
	}
}

func TestTheFirstKeptFilmAskedAboutBeingBadDoesNotMakeItAnOutage(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	syncSeerr(t, env)
	add := func(id float64) func(string, map[string]any) {
		return func(path string, m map[string]any) {
			if path == "/api/v1/media" {
				rs, _ := m["results"].([]any)
				m["results"] = append(rs, map[string]any{"tmdbId": id, "mediaType": "movie", "status": 5})
			}
		}
	}
	hitsOf := func() map[int]int {
		seer.mu.Lock()
		defer seer.mu.Unlock()
		out := map[int]int{}
		for id, n := range seer.hits {
			out[id] = n
		}
		return out
	}
	// Find the kept film a run asks about first.
	seer.set(func(s *stand) { s.mirrorEdit = add(7000); s.broken = map[int]bool{7000: true} })
	before := hitsOf()
	env.Clock.Advance(2 * time.Hour)
	syncSeerr(t, env)
	first := 0
	for id, n := range hitsOf() {
		if id != 7000 && n > before[id] {
			first = id
		}
	}
	if first == 0 {
		t.Fatal("no kept film was asked about")
	}
	// That film is bad too, another is good: the new bad film is counted.
	seer.set(func(s *stand) { s.mirrorEdit = add(7001); s.broken = map[int]bool{7001: true, first: true} })
	for run := 1; run <= 5; run++ {
		env.Clock.Advance(5 * time.Minute)
		if run == 1 {
			env.Clock.Advance(2 * time.Hour)
		}
		syncSeerr(t, env)
		if got, want := hitsOf()[7001], min(run, 3); got != want {
			t.Fatalf("run %d: film read %d times, want %d (counted, parked at three)", run, got, want)
		}
	}
}

func TestSeerrGivingNoFilmDetailsCountsAgainstNobodyAndIsNoOutage(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	syncSeerr(t, env)
	seer.set(func(s *stand) {
		s.detailsDown = true
		s.mirrorEdit = func(path string, m map[string]any) {
			if path == "/api/v1/media" {
				rs, _ := m["results"].([]any)
				m["results"] = append(rs, map[string]any{"tmdbId": 7000, "mediaType": "movie", "status": 5})
			}
		}
	})
	// The lists read, every film's details fail: five runs, none an outage,
	// and the new film is read in each, never parked.
	for run := 1; run <= 5; run++ {
		env.Clock.Advance(5 * time.Minute)
		if run == 1 {
			env.Clock.Advance(2 * time.Hour)
		}
		syncSeerr(t, env)
		seer.mu.Lock()
		hits := seer.hits[7000]
		seer.mu.Unlock()
		if hits != run {
			t.Fatalf("run %d: film read %d times, want %d (counted, or parked)", run, hits, run)
		}
	}
	if got := len(readSet(t, env.AsParent(t), "home", "&limit=100").Films); got != len(standHome) {
		t.Fatalf("%d films at home, want %d", got, len(standHome))
	}
	// Details come back: the film arrives on the next run.
	seer.set(func(s *stand) { s.detailsDown = false })
	env.Clock.Advance(5 * time.Minute)
	syncSeerr(t, env)
	if got := len(readSet(t, env.AsParent(t), "home", "&limit=100").Films); got != len(standHome)+1 {
		t.Fatalf("%d films at home after details came back, want %d", got, len(standHome)+1)
	}
}
