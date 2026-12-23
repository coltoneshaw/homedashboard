package rewards_test

import (
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/rewards"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// withPick serves the rewards with a wheel that always lands on pick(n).
func withPick(pick func(n int) int) apitest.Option {
	return apitest.WithModules(func(deps home.Deps) []modules.Module {
		return []modules.Module{{
			ID: "chores", Name: "Chores", About: "Jobs, stars and what is up for grabs.",
			Services: []any{rewards.New(deps.For("chores"), rewards.WithPick(pick))},
		}}
	})
}

func fund(t *testing.T, parent *apitest.Client, stars int) {
	t.Helper()
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, "/api/v1/stars/adjust",
		wire.StarAdjust{Amount: stars, Note: "Test funds"}), http.StatusCreated)
}

func addReward(t *testing.T, parent *apitest.Client, title string, cost int, onWheel bool) wire.Reward {
	t.Helper()
	return apitest.Decode[wire.Reward](t, apitest.Do(t, parent, http.MethodPost, "/api/v1/rewards",
		wire.RewardInput{Title: title, Cost: cost, IsOnWheel: onWheel}))
}

func balance(t *testing.T, c *apitest.Client) int {
	t.Helper()
	return apitest.Decode[wire.RewardShop](t, apitest.Do(t, c, http.MethodGet, "/api/v1/rewards", nil)).Balance
}

func ptr(n int64) *int64 { return &n }

func TestBuyingAReward(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fi, wren, alex := env.Person(t, "Fi"), env.Person(t, "Wren"), env.Person(t, "Alex")
	gone := env.Person(t, "Jo")
	if err := store.Exec(t.Context(), env.DB, "deactivate", `UPDATE people SET active = false WHERE id = $1`, gone.ID); err != nil {
		t.Fatal(err)
	}
	fund(t, parent, 100)
	movie := addReward(t, parent, "Pick the movie", 10, true)
	published := env.Published(t)

	tests := []struct {
		name   string
		client *apitest.Client
		id     int64
		body   wire.RewardChoice
		status int
		person *int64
	}{
		{"a kid signed in is who chose", env.AsPerson(t, fi.ID), movie.ID, wire.RewardChoice{}, http.StatusOK, ptr(fi.ID)},
		{"a kid cannot name a sibling", env.AsPerson(t, fi.ID), movie.ID, wire.RewardChoice{PersonID: ptr(wren.ID)}, http.StatusOK, ptr(fi.ID)},
		{"a parent signed in is who chose", env.AsPerson(t, alex.ID), movie.ID, wire.RewardChoice{}, http.StatusOK, ptr(alex.ID)},
		{"the bare wall with a face", env.AsDevice(t), movie.ID, wire.RewardChoice{PersonID: ptr(wren.ID)}, http.StatusOK, ptr(wren.ID)},
		{"the bare wall and Skip", env.AsDevice(t), movie.ID, wire.RewardChoice{}, http.StatusOK, nil},
		{"the bare wall names nobody who is there", env.AsDevice(t), movie.ID, wire.RewardChoice{PersonID: ptr(9999)}, http.StatusUnprocessableEntity, nil},
		{"the bare wall names someone who left", env.AsDevice(t), movie.ID, wire.RewardChoice{PersonID: ptr(gone.ID)}, http.StatusUnprocessableEntity, nil},
		{"a reward that is not there", env.AsDevice(t), 9999, wire.RewardChoice{}, http.StatusNotFound, nil},
	}
	want := 100
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := apitest.Do(t, tt.client, http.MethodPost, "/api/v1/rewards/"+itoa(tt.id)+"/buy", tt.body)
			apitest.WantStatus(t, resp, tt.status)
			if tt.status != http.StatusOK {
				return
			}
			want -= movie.Cost
			got := apitest.Decode[wire.RedemptionResult](t, resp)
			d := got.Redemption
			if d.Kind != "buy" || d.RewardID != movie.ID || d.Title != movie.Title || d.Cost != movie.Cost || d.IsRefunded {
				t.Fatalf("redemption = %+v", d)
			}
			if (tt.person == nil) != (d.PersonID == nil) || tt.person != nil && *tt.person != *d.PersonID {
				t.Fatalf("who chose = %v, want %v", d.PersonID, tt.person)
			}
			if got.StarBalance != want {
				t.Fatalf("balance = %d, want %d", got.StarBalance, want)
			}
		})
	}
	if got := balance(t, env.AsDevice(t)); got != want {
		t.Fatalf("balance = %d, want %d", got, want)
	}

	// Each spend is a ledger entry that names its redemption.
	ledger := apitest.Decode[wire.StarLedger](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/stars/ledger", nil)).Entries
	spends := 0
	for _, e := range ledger {
		if e.Kind == "spend" {
			spends++
			if e.Amount != -movie.Cost || e.Source != "reward" {
				t.Fatalf("spend entry = %+v", e)
			}
		}
	}
	if spends != 5 {
		t.Fatalf("%d spend entries, want 5", spends)
	}
	n := 0
	for _, e := range published() {
		if e == "chores.reward_chosen: chores,stars" {
			n++
		}
	}
	if n != 5 {
		t.Fatalf("published %d chores.reward_chosen, want 5", n)
	}
}

func TestAnArchivedRewardCannotBeBought(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fund(t, parent, 50)
	r := addReward(t, parent, "Old one", 10, false)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/rewards/"+itoa(r.ID), nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodPost, "/api/v1/rewards/"+itoa(r.ID)+"/buy", wire.RewardChoice{}), http.StatusNotFound)
	if got := balance(t, parent); got != 50 {
		t.Fatalf("balance = %d, want 50", got)
	}
}

func TestNotEnoughStars(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		path func(r wire.Reward) string
	}{
		{"buying", func(r wire.Reward) string { return "/api/v1/rewards/" + itoa(r.ID) + "/buy" }},
		{"spinning", func(wire.Reward) string { return "/api/v1/rewards/spin" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			parent := env.AsParent(t)
			// A reward costs 30 and a spin 20 by default; the bank holds 19.
			r := addReward(t, parent, "Big one", 30, true)
			fund(t, parent, 19)
			resp := apitest.Do(t, env.AsDevice(t), http.MethodPost, tt.path(r), wire.RewardChoice{})
			apitest.WantStatus(t, resp, http.StatusConflict)
			if got := balance(t, parent); got != 19 {
				t.Fatalf("balance = %d, want 19", got)
			}
			list := apitest.Decode[wire.Redemptions](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/rewards/redemptions", nil))
			if len(list.Redemptions) != 0 {
				t.Fatalf("redemptions = %+v", list.Redemptions)
			}
		})
	}
}

func TestSpinningTheWheel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		pick int
		want string
	}{
		{"the first on the wheel", 0, "First"},
		{"the middle", 1, "Second"},
		{"the last", 2, "Third"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var mu sync.Mutex
			var asked []int
			env := moduletest.New(t, withPick(func(n int) int {
				mu.Lock()
				defer mu.Unlock()
				asked = append(asked, n)
				return tt.pick
			}))
			parent := env.AsParent(t)
			fund(t, parent, 50)
			addReward(t, parent, "First", 10, true)
			addReward(t, parent, "Off the wheel", 5, false)
			addReward(t, parent, "Second", 10, true)
			addReward(t, parent, "Third", 10, true)
			fi := env.Person(t, "Fi")

			resp := apitest.Do(t, env.AsPerson(t, fi.ID), http.MethodPost, "/api/v1/rewards/spin", wire.RewardChoice{})
			apitest.WantStatus(t, resp, http.StatusOK)
			got := apitest.Decode[wire.RedemptionResult](t, resp)
			d := got.Redemption
			if d.Kind != "spin" || d.Title != tt.want || d.Cost != 20 || d.PersonID == nil || *d.PersonID != fi.ID {
				t.Fatalf("redemption = %+v, want a spin of %q for 20", d, tt.want)
			}
			if got.StarBalance != 30 {
				t.Fatalf("balance = %d, want 30", got.StarBalance)
			}
			// Only the three on the wheel were in the draw.
			if !slices.Equal(asked, []int{3}) {
				t.Fatalf("the wheel was asked %v, want [3]", asked)
			}
			// The ledger says spin, at the price of a spin.
			entry := apitest.Decode[wire.StarLedger](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/stars/ledger?limit=1", nil)).Entries[0]
			if entry.Kind != "spin" || entry.Amount != -20 {
				t.Fatalf("entry = %+v", entry)
			}
		})
	}
}

func TestSpinningUsesTheSpinPrice(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t, withPick(func(int) int { return 0 }))
	parent := env.AsParent(t)
	fund(t, parent, 100)
	addReward(t, parent, "Only one", 1, true)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/stars/rules",
		wire.StarRules{StarsPerWeeklyJob: 1, StarsPerMonthlyJob: 3, SpinCost: 35}), http.StatusOK)
	resp := apitest.Do(t, env.AsDevice(t), http.MethodPost, "/api/v1/rewards/spin", wire.RewardChoice{})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.RedemptionResult](t, resp); got.Redemption.Cost != 35 || got.StarBalance != 65 {
		t.Fatalf("result = %+v", got)
	}
}

func TestTheWheelWithoutAPickInjectedStillGives(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fund(t, parent, 100)
	addReward(t, parent, "Only one", 10, true)
	for range 5 {
		// No body at all is the same as Skip.
		resp := apitest.Do(t, env.AsDevice(t), http.MethodPost, "/api/v1/rewards/spin", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		if got := apitest.Decode[wire.RedemptionResult](t, resp); got.Redemption.Title != "Only one" {
			t.Fatalf("redemption = %+v", got.Redemption)
		}
	}
}

func TestNothingOnTheWheel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		setup func(t *testing.T, parent *apitest.Client)
	}{
		{"no rewards at all", func(*testing.T, *apitest.Client) {}},
		{"rewards, none on the wheel", func(t *testing.T, p *apitest.Client) { addReward(t, p, "Shop only", 10, false) }},
		{"the only one on the wheel was removed", func(t *testing.T, p *apitest.Client) {
			r := addReward(t, p, "Gone", 10, true)
			apitest.WantStatus(t, apitest.Do(t, p, http.MethodDelete, "/api/v1/rewards/"+itoa(r.ID), nil), http.StatusNoContent)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t, withPick(func(int) int { t.Error("the wheel was asked with nothing on it"); return 0 }))
			parent := env.AsParent(t)
			fund(t, parent, 100)
			tt.setup(t, parent)
			resp := apitest.Do(t, env.AsDevice(t), http.MethodPost, "/api/v1/rewards/spin", wire.RewardChoice{})
			apitest.WantStatus(t, resp, http.StatusConflict)
			if got := balance(t, parent); got != 100 {
				t.Fatalf("balance = %d, want 100", got)
			}
		})
	}
}

func TestGivingAChoiceBack(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fi := env.Person(t, "Fi")
	fund(t, parent, 40)
	r := addReward(t, parent, "Ice cream", 25, false)
	kid := env.AsPerson(t, fi.ID)
	bought := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, kid, http.MethodPost, "/api/v1/rewards/"+itoa(r.ID)+"/buy", wire.RewardChoice{})).Redemption
	if got := balance(t, parent); got != 15 {
		t.Fatalf("balance = %d, want 15", got)
	}
	path := "/api/v1/rewards/redemptions/" + itoa(bought.ID) + "/refund"
	published := env.Published(t)

	// Only a parent gives a choice back.
	for name, c := range map[string]*apitest.Client{"a kid": kid, "the bare wall": env.AsDevice(t)} {
		t.Run(name+" cannot", func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodPost, path, nil), http.StatusForbidden)
		})
	}
	if got := balance(t, parent); got != 15 {
		t.Fatalf("balance after refused refunds = %d, want 15", got)
	}

	tests := []struct {
		name    string
		path    string
		status  int
		balance int
	}{
		{"the first time", path, http.StatusOK, 40},
		{"the second time", path, http.StatusConflict, 40},
		{"a redemption that is not there", "/api/v1/rewards/redemptions/9999/refund", http.StatusNotFound, 40},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := apitest.Do(t, parent, http.MethodPost, tt.path, nil)
			apitest.WantStatus(t, resp, tt.status)
			if tt.status == http.StatusOK {
				if d := apitest.Decode[wire.Redemption](t, resp); !d.IsRefunded || d.ID != bought.ID {
					t.Fatalf("redemption = %+v", d)
				}
			}
			if got := balance(t, parent); got != tt.balance {
				t.Fatalf("balance = %d, want %d", got, tt.balance)
			}
		})
	}

	// The ledger holds the refund, pointing at the spend it reverses.
	ledger := apitest.Decode[wire.StarLedger](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/stars/ledger", nil)).Entries
	refunds := 0
	for _, e := range ledger {
		if e.Kind != "refund" {
			continue
		}
		refunds++
		if e.Amount != 25 || e.ReversesID == nil || e.PersonID == nil || *e.PersonID != fi.ID {
			t.Fatalf("refund entry = %+v", e)
		}
	}
	if refunds != 1 {
		t.Fatalf("%d refund entries, want 1", refunds)
	}
	if n := countOf(published(), "chores.refunded: chores,stars"); n != 1 {
		t.Fatalf("published %d chores.refunded, want 1", n)
	}

	// It is in the log, by the parent who did it.
	looked := apitest.Do(t, parent, http.MethodGet, "/api/v1/logs?source=service&module=chores", nil)
	apitest.WantStatus(t, looked, http.StatusOK)
	var found bool
	for _, l := range apitest.Decode[wire.LogList](t, looked).Entries {
		if l.Kind == "refund" && l.Detail == "Ice cream" && l.Actor.Name == "Alex" {
			found = true
		}
	}
	if !found {
		t.Fatal("no log line for the refund by Alex")
	}

	// The list says it was given back.
	list := apitest.Decode[wire.Redemptions](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/rewards/redemptions", nil)).Redemptions
	if len(list) != 1 || !list[0].IsRefunded {
		t.Fatalf("redemptions = %+v", list)
	}
}

func countOf(list []string, want string) int {
	n := 0
	for _, e := range list {
		if e == want {
			n++
		}
	}
	return n
}

func TestOnlyAParentListsRedemptions(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	for name, c := range map[string]*apitest.Client{"a kid": env.AsPerson(t, env.Person(t, "Fi").ID), "the bare wall": env.AsDevice(t)} {
		t.Run(name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, "/api/v1/rewards/redemptions", nil), http.StatusForbidden)
		})
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/rewards/redemptions?limit=201", nil), http.StatusUnprocessableEntity)
}

func TestTwoSpendsRacingForTheLastStars(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fund(t, parent, 10)
	r := addReward(t, parent, "Last of it", 10, true)
	const racers = 8
	clients := make([]*apitest.Client, racers)
	for i := range clients {
		clients[i] = env.AsDevice(t)
	}

	// Plain requests from goroutines: a test's Fatal belongs to its own.
	statuses := make([]int, racers)
	errs := make([]error, racers)
	start := make(chan struct{})
	hc := &http.Client{Transport: &http.Transport{}}
	t.Cleanup(hc.CloseIdleConnections)
	var wg sync.WaitGroup
	for i := range clients {
		wg.Go(func() {
			<-start
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost,
				env.URL+"/api/v1/rewards/"+itoa(r.ID)+"/buy", strings.NewReader("{}"))
			if err != nil {
				errs[i] = err
				return
			}
			req.Header.Set("Content-Type", "application/json")
			clients[i].Sign(req)
			resp, err := hc.Do(req)
			if err != nil {
				errs[i] = err
				return
			}
			statuses[i] = resp.StatusCode
			errs[i] = resp.Body.Close()
		})
	}
	close(start)
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	won, refused := 0, 0
	for _, s := range statuses {
		switch s {
		case http.StatusOK:
			won++
		case http.StatusConflict:
			refused++
		default:
			t.Fatalf("statuses = %v", statuses)
		}
	}
	if won != 1 || refused != racers-1 {
		t.Fatalf("%d got it and %d were told no, want 1 and %d: %v", won, refused, racers-1, statuses)
	}
	if got := balance(t, parent); got != 0 {
		t.Fatalf("balance = %d, want 0", got)
	}
	list := apitest.Decode[wire.Redemptions](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/rewards/redemptions", nil))
	if len(list.Redemptions) != 1 {
		t.Fatalf("%d redemptions, want 1", len(list.Redemptions))
	}
}

func TestTheShop(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	wall := env.AsDevice(t)
	fi := env.Person(t, "Fi")

	empty := apitest.Decode[wire.RewardShop](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/rewards", nil))
	if empty.Balance != 0 || empty.SpinCost != 20 || len(empty.Rewards) != 0 || empty.LastRedemption != nil {
		t.Fatalf("empty shop = %+v", empty)
	}

	fund(t, parent, 100)
	a := addReward(t, parent, "Movie", 10, true)
	b := addReward(t, parent, "Dinner", 20, false)
	addReward(t, parent, "Untouched", 30, false)
	apitest.WantStatus(t, apitest.Do(t, env.AsPerson(t, fi.ID), http.MethodPost, "/api/v1/rewards/"+itoa(a.ID)+"/buy", wire.RewardChoice{}), http.StatusOK)
	second := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, wall, http.MethodPost, "/api/v1/rewards/"+itoa(b.ID)+"/buy", wire.RewardChoice{})).Redemption
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, "/api/v1/rewards/redemptions/"+itoa(second.ID)+"/refund", nil), http.StatusOK)

	got := apitest.Decode[wire.RewardShop](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/rewards", nil))
	if got.Balance != 90 || len(got.Rewards) != 3 {
		t.Fatalf("shop = %+v", got)
	}
	if g := got.Rewards[0].LastGot; g == nil || g.PersonID == nil || *g.PersonID != fi.ID {
		t.Fatalf("movie lastGot = %+v", g)
	}
	// A choice that was given back is not "last got"; a reward never chosen has none.
	if got.Rewards[1].LastGot != nil || got.Rewards[2].LastGot != nil {
		t.Fatalf("lastGot = %+v, %+v", got.Rewards[1].LastGot, got.Rewards[2].LastGot)
	}
	// The newest choice is the refunded dinner, and it says so.
	if l := got.LastRedemption; l == nil || l.ID != second.ID || !l.IsRefunded || l.Title != "Dinner" {
		t.Fatalf("lastRedemption = %+v", l)
	}
	// Nobody has spun the wheel.
	if got.SpinLastGot != nil {
		t.Fatalf("spinLastGot = %+v, want none", got.SpinLastGot)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsPerson(t, fi.ID), http.MethodPost, "/api/v1/rewards/spin", wire.RewardChoice{}), http.StatusOK)
	spun := apitest.Decode[wire.RewardShop](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/rewards", nil))
	if g := spun.SpinLastGot; g == nil || g.PersonID == nil || *g.PersonID != fi.ID || g.At.IsZero() {
		t.Fatalf("spinLastGot = %+v, want Fi", g)
	}
}
