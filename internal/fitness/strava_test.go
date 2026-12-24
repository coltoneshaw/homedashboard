package fitness_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/fitness"
	"github.com/coltoneshaw/homedashboard/internal/mock/strava"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// stravaWorld is a server rerouted to the stand-in Strava, whose activities
// are dated back from Monday 14 December, with the made-up client set up. The
// address is the stand-in's, for sending a person's browser there.
func stravaWorld(t *testing.T) (env *apitest.Env, mock string) {
	t.Helper()
	return stravaWorldThatCanFail(t, new(atomic.Bool))
}

// stravaWorldThatCanFail is the same, with a Strava that answers 503 to the
// list of activities while down is set.
func stravaWorldThatCanFail(t *testing.T, down *atomic.Bool) (env *apitest.Env, mock string) {
	t.Helper()
	inner := strava.New(func() time.Time { return apitest.Now })
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() && strings.HasSuffix(r.URL.Path, "/athlete/activities") {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		inner.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return moduletest.New(t,
		apitest.WithOutside("https://www.strava.com", server.URL),
		apitest.WithSecrets(map[string]map[string]string{
			fitness.Strava: {"CLIENT_ID": strava.ClientID, "CLIENT_SECRET": strava.ClientSecret},
		}),
	), server.URL
}

// connect is a parent giving their permission as a Strava account: sent to
// Strava, which sends the browser back with a code that the server trades.
func connect(t *testing.T, env *apitest.Env, mock, who, account string) {
	t.Helper()
	// A parent starts it for the person, as Admin does.
	begun := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/strava/authorize",
		struct {
			PersonID int64 `json:"personId"`
		}{env.Person(t, who).ID})
	apitest.WantStatus(t, begun, http.StatusOK)
	sent, err := url.Parse(apitest.Decode[struct {
		URL string `json:"url"`
	}](t, begun).URL)
	if err != nil {
		t.Fatal(err)
	}
	var browser string
	for _, set := range begun.Cookies() {
		if set.Name == "hd_oauth" {
			browser = set.Value
		}
	}
	q := sent.Query()
	q.Set("account", account)
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, mock+sent.Path+"?"+q.Encode(), http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	signedIn, err := noFollow.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = signedIn.Body.Close()
	back, err := url.Parse(signedIn.Header.Get("Location"))
	if err != nil || back.Query().Get("code") == "" {
		t.Fatalf("Strava sent the browser to %q", signedIn.Header.Get("Location"))
	}
	if where := apitest.CallbackFrom(t, env, "strava", back.Query().Get("state"), browser, back.Query().Get("code")); where == "" {
		t.Fatal("the callback went nowhere")
	}
}

// syncStrava runs the sync job once, as every parent who has connected.
func syncStrava(t *testing.T, env *apitest.Env) {
	t.Helper()
	for _, job := range env.Modules.Jobs() {
		if job.Name == "strava.sync" {
			if err := job.Run(t.Context()); err != nil {
				t.Fatalf("the sync failed: %v", err)
			}
			return
		}
	}
	t.Fatal("the Strava job is not among the registry's")
}

// history is the workouts the reader may see from the start of December.
func history(t *testing.T, c *apitest.Client, personID int64) []wire.FitnessWorkout {
	t.Helper()
	path := base + "/workouts?from=2026-12-01&to=2026-12-14"
	if personID != 0 {
		path += "&personId=" + itoa(personID)
	}
	resp := apitest.Do(t, c, http.MethodGet, path, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.FitnessWorkouts](t, resp).Workouts
}

func detailOf(t *testing.T, c *apitest.Client, id int64) wire.FitnessWorkoutDetail {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, base+"/workouts/"+itoa(id), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.FitnessWorkoutDetail](t, resp)
}

// Each parent's Strava brings in their own runs with their miles one by
// one and their weight sessions, nothing else, and reading again adds nothing.
func TestStravaBringsInEachParentsOwn(t *testing.T) {
	t.Parallel()
	env, mock := stravaWorld(t)
	alex, jo := env.Person(t, "Alex").ID, env.Person(t, "Jo").ID
	connect(t, env, mock, "Alex", "alex")
	connect(t, env, mock, "Jo", "jo")
	syncStrava(t, env)
	parent := env.AsParent(t)

	mine, hers := history(t, parent, alex), history(t, parent, jo)
	if len(mine) != 4 || len(hers) != 3 {
		t.Fatalf("Alex has %d workouts and Jo %d, want 4 (three runs and a lift, not the walk) and 3", len(mine), len(hers))
	}
	runs, lifts := 0, 0
	for _, w := range mine {
		if w.PersonID != alex {
			t.Errorf("a workout of %d is in Alex's", w.PersonID)
		}
		if w.Kind == "run" {
			runs++
			if w.HundredthMiles == nil || w.PaceSeconds == nil {
				t.Errorf("a run with no miles: %+v", w)
			}
			continue
		}
		lifts++
		if w.LiftCount == nil || *w.LiftCount != 0 {
			t.Errorf("a Strava lift has no exercises: %+v", w)
		}
	}
	if runs != 3 || lifts != 1 {
		t.Errorf("Alex has %d runs and %d lifts, want 3 and 1", runs, lifts)
	}
	for _, w := range mine {
		if w.Kind == "run" && w.HundredthMiles != nil && *w.HundredthMiles == 310 {
			got := detailOf(t, parent, w.ID)
			if !slices.Equal(got.Splits, []int{900, 900, 900}) || w.Title != "Morning run" || w.Day != "2026-12-13" {
				t.Errorf("the 3.1 mile run: %+v on %s, splits %v", w, w.Day, got.Splits)
			}
		}
	}

	syncStrava(t, env)
	if again := history(t, parent, 0); len(again) != 7 {
		t.Errorf("reading again left %d workouts, want the same 7", len(again))
	}
}

// What a person typed is never replaced: a Strava run that is the same run
// takes the place of nothing, gives the typed one its id and fills only
// what was left empty. A run too far off is another run, and with two typed
// runs on a day the nearest is the one.
func TestStravaNeverReplacesWhatWasTyped(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// hand are the runs typed for Sunday 13 December, the day of Alex's
		// 3.10 mile run, in hundredths of a mile.
		hand []int
		// runs is how many runs Alex has afterwards, and own how many of them
		// are Strava's own rather than a typed one that took its id.
		runs, own int
		// filled is the typed run that was given its miles, 0 for none.
		filled int
	}{
		{"the same run", []int{310}, 3, 0, 310},
		{"a tenth of a mile off", []int{300}, 3, 0, 300},
		{"a near miss", []int{325}, 4, 1, 0},
		{"two typed runs, the nearest is the one", []int{315, 309}, 4, 0, 309},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, mock := stravaWorld(t)
			alex := env.Person(t, "Alex").ID
			parent := env.AsParent(t)
			for _, miles := range tc.hand {
				in := runOf(alex, "2026-12-13", miles, 2800)
				in.Title = "Mine"
				logAs(t, parent, in)
			}
			connect(t, env, mock, "Alex", "alex")
			syncStrava(t, env)
			syncStrava(t, env)

			runs, own, filled := 0, 0, 0
			for _, w := range history(t, parent, alex) {
				if w.Kind != "run" {
					continue
				}
				runs++
				if w.Title == "Morning run" {
					own++
				}
				if w.Title != "Mine" {
					continue
				}
				if valueOf(w.Seconds) != 2800 || !slices.Contains(tc.hand, valueOf(w.HundredthMiles)) {
					t.Errorf("a typed run was changed: %+v", w)
				}
				if len(detailOf(t, parent, w.ID).Splits) > 0 {
					filled = valueOf(w.HundredthMiles)
				}
			}
			if runs != tc.runs || own != tc.own || filled != tc.filled {
				t.Errorf("%d runs, %d Strava's own, the miles filled in on the %d one; want %d, %d and %d",
					runs, own, filled, tc.runs, tc.own, tc.filled)
			}
		})
	}
}

func valueOf(n *int) int {
	if n == nil {
		return 0
	}
	return *n
}

// A typed run that takes Strava's id gets its miles one by one, and keeps the
// ones it had.
func TestATypedRunGetsItsMilesFromStrava(t *testing.T) {
	t.Parallel()
	env, mock := stravaWorld(t)
	alex := env.Person(t, "Alex").ID
	parent := env.AsParent(t)
	plain := runOf(alex, "2026-12-13", 310, 2790)
	kept := runOf(alex, "2026-12-12", 500, 4650)
	kept.Splits = []int{950, 940, 930, 920, 910}
	typed := logAs(t, parent, plain)
	own := logAs(t, parent, kept)
	connect(t, env, mock, "Alex", "alex")
	syncStrava(t, env)

	if got := detailOf(t, parent, typed.Workout.ID); !slices.Equal(got.Splits, []int{900, 900, 900}) {
		t.Errorf("the typed run's miles are %v", got.Splits)
	}
	if got := detailOf(t, parent, own.Workout.ID); !slices.Equal(got.Splits, []int{950, 940, 930, 920, 910}) {
		t.Errorf("miles that were typed were changed: %v", got.Splits)
	}
}

// A person's first real read takes away their own sample workouts and no
// one else's.
func TestStravaReplacesOnlyThatPersonsSample(t *testing.T) {
	t.Parallel()
	env, mock := stravaWorld(t)
	env.Seeded(t)
	alex, jo := env.Person(t, "Alex").ID, env.Person(t, "Jo").ID
	parent := env.AsParent(t)
	before := len(history(t, parent, alex))
	joBefore := len(history(t, parent, jo))
	if before == 0 || joBefore == 0 {
		t.Fatalf("the seed gave Alex %d and Jo %d workouts", before, joBefore)
	}

	connect(t, env, mock, "Alex", "alex")
	syncStrava(t, env)
	for _, w := range history(t, parent, alex) {
		if w.Title != "Morning run" && w.Title != "Long run" && w.Title != "Easy run" && w.Title != "Weights" {
			t.Errorf("a sample workout is left among Alex's: %+v", w)
		}
	}
	if got := len(history(t, parent, jo)); got != joBefore {
		t.Errorf("Jo had %d workouts and has %d after Alex read Strava", joBefore, got)
	}
}

// The module says its rows are sample while a seed holds them and nothing was
// read from Strava, and not after.
func TestSampleEndsWithTheFirstRealRead(t *testing.T) {
	t.Parallel()
	env, mock := stravaWorld(t)
	sample := fitness.New(env.Modules.Deps().For("fitness")).Integrations()[0].Sample
	says := func() bool {
		t.Helper()
		got, err := sample(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if says() {
		t.Error("an empty module says it is sample")
	}
	env.Seeded(t)
	if !says() {
		t.Error("a seeded module does not say it is sample")
	}
	connect(t, env, mock, "Alex", "alex")
	syncStrava(t, env)
	if says() {
		t.Error("the module is still sample after a read from Strava")
	}
}

// Two reads at the same moment keep each activity once and fail nowhere.
func TestStravaReadTwiceAtOnce(t *testing.T) {
	t.Parallel()
	env, mock := stravaWorld(t)
	connect(t, env, mock, "Alex", "alex")
	connect(t, env, mock, "Jo", "jo")
	var jobs []func(context.Context) error
	for _, job := range env.Modules.Jobs() {
		if job.Name == "strava.sync" {
			jobs = append(jobs, job.Run)
		}
	}
	var wg sync.WaitGroup
	failed := make([]error, 6)
	for i := range failed {
		wg.Add(1)
		go func() {
			defer wg.Done()
			failed[i] = jobs[0](t.Context())
		}()
	}
	wg.Wait()
	for i, err := range failed {
		if err != nil {
			t.Errorf("read %d failed: %v", i, err)
		}
	}
	if got := len(history(t, env.AsParent(t), 0)); got != 7 {
		t.Errorf("%d workouts after six reads at once, want 7", got)
	}
}

// A first read that fails leaves the person's sample as it was and keeps
// nothing; the next read that works takes the sample away and brings the
// real rows in, in one go.
func TestAFailedFirstReadKeepsTheSample(t *testing.T) {
	t.Parallel()
	down := new(atomic.Bool)
	env, mock := stravaWorldThatCanFail(t, down)
	env.Seeded(t)
	alex := env.Person(t, "Alex").ID
	parent := env.AsParent(t)
	sample := history(t, parent, alex)
	if len(sample) == 0 {
		t.Fatal("the seed gave Alex nothing")
	}
	// Connecting reads once at once, so Strava is down before it.
	down.Store(true)
	connect(t, env, mock, "Alex", "alex")
	for _, job := range env.Modules.Jobs() {
		if job.Name == "strava.sync" {
			_ = job.Run(t.Context())
		}
	}
	if got := history(t, parent, alex); len(got) != len(sample) || got[0].ID != sample[0].ID {
		t.Fatalf("after a failed read Alex has %d workouts, want the %d sample ones", len(got), len(sample))
	}
	down.Store(false)
	env.Clock.Advance(3 * time.Hour)
	syncStrava(t, env)
	parent = env.AsParent(t)
	for _, w := range history(t, parent, alex) {
		for _, old := range sample {
			if w.ID == old.ID {
				t.Errorf("a sample workout is left after a read that worked: %+v", w)
			}
		}
	}
	if got := history(t, parent, alex); len(got) != 4 {
		t.Errorf("Alex has %d workouts after the read, want 4", len(got))
	}
}

// Two people on one Strava account: the first to read keeps the activities,
// the second is given none of them and changes nothing of the first's.
func TestTwoPeopleOnOneStravaAccount(t *testing.T) {
	t.Parallel()
	env, mock := stravaWorld(t)
	alex, jo := env.Person(t, "Alex").ID, env.Person(t, "Jo").ID
	parent := env.AsParent(t)
	connect(t, env, mock, "Alex", "alex")
	syncStrava(t, env)
	mine := history(t, parent, alex)
	if len(mine) != 4 {
		t.Fatalf("Alex has %d workouts, want 4", len(mine))
	}
	connect(t, env, mock, "Jo", "alex")
	syncStrava(t, env)
	syncStrava(t, env)
	if got := history(t, parent, jo); len(got) != 0 {
		t.Errorf("Jo was given %d of Alex's activities", len(got))
	}
	after := history(t, parent, alex)
	if len(after) != len(mine) {
		t.Fatalf("Alex has %d workouts after Jo read, want %d", len(after), len(mine))
	}
	for i := range after {
		if after[i].ID != mine[i].ID || after[i].PersonID != alex || after[i].Day != mine[i].Day || after[i].Title != mine[i].Title {
			t.Errorf("Alex's workout changed: %+v, was %+v", after[i], mine[i])
		}
	}
}

// A kid's connection reads nothing: only a parent's training is kept.
func TestAKidsStravaReadsNothing(t *testing.T) {
	t.Parallel()
	env, mock := stravaWorld(t)
	fi := env.Person(t, "Fi").ID
	connect(t, env, mock, "Fi", "alex")
	syncStrava(t, env)
	if got := apitest.Do(t, env.AsParent(t), http.MethodGet, base+"/workouts?personId="+itoa(fi), nil); got.StatusCode == http.StatusOK {
		if list := apitest.Decode[wire.FitnessWorkouts](t, got); len(list.Workouts) != 0 {
			t.Errorf("a kid has %d workouts", len(list.Workouts))
		}
	}
	for _, w := range history(t, env.AsParent(t), 0) {
		if w.PersonID == fi {
			t.Errorf("a kid has a workout: %+v", w)
		}
	}
}
