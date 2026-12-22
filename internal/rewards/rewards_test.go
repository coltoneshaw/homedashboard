package rewards_test

import (
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestAddingARewardChecksTheRequest(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	published := env.Published(t)

	base := func(change func(*wire.RewardInput)) wire.RewardInput {
		in := wire.RewardInput{Title: "Pick the movie", Cost: 10, IsOnWheel: true}
		change(&in)
		return in
	}
	tests := []struct {
		name   string
		in     wire.RewardInput
		status int
	}{
		{"a reward on the wheel", base(func(*wire.RewardInput) {}), http.StatusCreated},
		{"a reward off the wheel with a detail", base(func(in *wire.RewardInput) { in.IsOnWheel = false; in.Detail = "Friday" }), http.StatusCreated},
		{"no title", base(func(in *wire.RewardInput) { in.Title = "" }), http.StatusUnprocessableEntity},
		{"a title too long", base(func(in *wire.RewardInput) { in.Title = string(make([]byte, 41)) }), http.StatusUnprocessableEntity},
		{"no price", base(func(in *wire.RewardInput) { in.Cost = 0 }), http.StatusUnprocessableEntity},
		{"a price over 500", base(func(in *wire.RewardInput) { in.Cost = 501 }), http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/rewards", tt.in)
			apitest.WantStatus(t, resp, tt.status)
			if tt.status == http.StatusCreated {
				got := apitest.Decode[wire.Reward](t, resp)
				if got.ID == 0 || got.Title != tt.in.Title || got.Cost != tt.in.Cost || got.IsOnWheel != tt.in.IsOnWheel {
					t.Fatalf("reward = %+v", got)
				}
			}
		})
	}
	n := 0
	for _, e := range published() {
		if e == "chores.changed: chores" {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("published %d chores.changed, want 2", n)
	}
}

func TestOnlyAParentManagesRewardsAndStars(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	routes := []struct {
		name, method, path string
		body               any
	}{
		{"list rewards", http.MethodGet, "/api/v1/rewards", nil},
		{"add a reward", http.MethodPost, "/api/v1/rewards", wire.RewardInput{Title: "x", Cost: 5}},
		{"get the rules", http.MethodGet, "/api/v1/stars/rules", nil},
		{"change the rules", http.MethodPut, "/api/v1/stars/rules", wire.StarRules{StarsPerWeeklyJob: 1, StarsPerMonthlyJob: 3, SpinCost: 20}},
		{"adjust the bank", http.MethodPost, "/api/v1/stars/adjust", wire.StarAdjust{Amount: 5, Note: "x"}},
		{"read the ledger", http.MethodGet, "/api/v1/stars/ledger", nil},
	}
	clients := []struct {
		name   string
		client *apitest.Client
	}{
		{"a kid", env.AsPerson(t, env.Person(t, "Fi").ID)},
		{"the bare wall", env.AsDevice(t)},
	}
	for _, r := range routes {
		for _, c := range clients {
			t.Run(r.name+" as "+c.name, func(t *testing.T) {
				resp := apitest.Do(t, c.client, r.method, r.path, r.body)
				apitest.WantStatus(t, resp, http.StatusForbidden)
			})
		}
	}
}

func TestChangeOrderAndRemoveRewards(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	ids := make([]int64, 0, 3)
	for _, title := range []string{"One", "Two", "Three"} {
		r := apitest.Decode[wire.Reward](t, apitest.Do(t, parent, http.MethodPost, "/api/v1/rewards",
			wire.RewardInput{Title: title, Cost: 10}))
		ids = append(ids, r.ID)
	}

	changed := apitest.Decode[wire.Reward](t, apitest.Do(t, parent, http.MethodPut, "/api/v1/rewards/"+itoa(ids[0]),
		wire.RewardInput{Title: "Uno", Cost: 12, IsOnWheel: true}))
	if changed.Title != "Uno" || changed.Cost != 12 || !changed.IsOnWheel {
		t.Fatalf("changed = %+v", changed)
	}

	reversed := []int64{ids[2], ids[1], ids[0]}
	tests := []struct {
		name   string
		ids    []int64
		status int
	}{
		{"every reward once", reversed, http.StatusOK},
		{"one left out", reversed[:2], http.StatusUnprocessableEntity},
		{"one twice", []int64{ids[0], ids[0], ids[1]}, http.StatusUnprocessableEntity},
		{"one that is not there", []int64{ids[0], ids[1], 9999}, http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/rewards/order", wire.RewardOrder{IDs: tt.ids})
			apitest.WantStatus(t, resp, tt.status)
		})
	}
	list := apitest.Decode[wire.Rewards](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/rewards", nil))
	got := make([]int64, 0, len(list.Rewards))
	for _, r := range list.Rewards {
		got = append(got, r.ID)
	}
	if !slices.Equal(got, reversed) {
		t.Fatalf("order = %v, want %v", got, reversed)
	}

	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/rewards/"+itoa(ids[1]), nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/rewards/"+itoa(ids[1]), nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/rewards/"+itoa(ids[1]),
		wire.RewardInput{Title: "Gone", Cost: 1}), http.StatusNotFound)
	list = apitest.Decode[wire.Rewards](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/rewards", nil))
	if len(list.Rewards) != 2 {
		t.Fatalf("%d rewards after a remove, want 2", len(list.Rewards))
	}
}

func TestStarRules(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	published := env.Published(t)

	tests := []struct {
		name   string
		in     wire.StarRules
		status int
	}{
		{"new values", wire.StarRules{StarsPerWeeklyJob: 2, StarsPerMonthlyJob: 5, SpinCost: 30}, http.StatusOK},
		{"a spin not in fives", wire.StarRules{StarsPerWeeklyJob: 2, StarsPerMonthlyJob: 5, SpinCost: 22}, http.StatusUnprocessableEntity},
		{"a spin under 5", wire.StarRules{StarsPerWeeklyJob: 2, StarsPerMonthlyJob: 5, SpinCost: 0}, http.StatusUnprocessableEntity},
		{"a spin over 200", wire.StarRules{StarsPerWeeklyJob: 2, StarsPerMonthlyJob: 5, SpinCost: 205}, http.StatusUnprocessableEntity},
		{"no weekly stars", wire.StarRules{StarsPerWeeklyJob: 0, StarsPerMonthlyJob: 5, SpinCost: 20}, http.StatusUnprocessableEntity},
		{"too many monthly stars", wire.StarRules{StarsPerWeeklyJob: 1, StarsPerMonthlyJob: 21, SpinCost: 20}, http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/stars/rules", tt.in)
			apitest.WantStatus(t, resp, tt.status)
		})
	}
	got := apitest.Decode[wire.StarRules](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/stars/rules", nil))
	if got != tests[0].in {
		t.Fatalf("rules = %+v", got)
	}
	bank := apitest.Decode[wire.StarBank](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/stars", nil))
	if bank.SpinCost != 30 {
		t.Fatalf("bank spin cost = %d, want 30", bank.SpinCost)
	}
	events := published()
	if !slices.Contains(events, "stars.rules_changed: stars,chores") {
		t.Fatalf("published %v", events)
	}
}

func TestAdjustingTheBank(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)

	// The bank starts empty.
	tests := []struct {
		name    string
		in      wire.StarAdjust
		status  int
		balance int
	}{
		{"add some", wire.StarAdjust{Amount: 5, Note: "Birthday"}, http.StatusCreated, 5},
		{"take some out", wire.StarAdjust{Amount: -3, Note: "Mistake"}, http.StatusCreated, 2},
		{"take out more than there is", wire.StarAdjust{Amount: -3, Note: "Too many"}, http.StatusConflict, 2},
		{"nothing", wire.StarAdjust{Amount: 0, Note: "x"}, http.StatusUnprocessableEntity, 2},
		{"no note", wire.StarAdjust{Amount: 1}, http.StatusUnprocessableEntity, 2},
		{"too many at once", wire.StarAdjust{Amount: 501, Note: "x"}, http.StatusUnprocessableEntity, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/stars/adjust", tt.in)
			apitest.WantStatus(t, resp, tt.status)
			if tt.status == http.StatusCreated {
				e := apitest.Decode[wire.StarEntry](t, resp)
				if e.Kind != "adjust" || e.Amount != tt.in.Amount || e.Note != tt.in.Note {
					t.Fatalf("entry = %+v", e)
				}
			}
			bank := apitest.Decode[wire.StarBank](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/stars", nil))
			if bank.Balance != tt.balance {
				t.Fatalf("balance = %d, want %d", bank.Balance, tt.balance)
			}
		})
	}

	ledger := apitest.Decode[wire.StarLedger](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/stars/ledger?limit=2", nil))
	if len(ledger.Entries) != 2 || ledger.Entries[0].Amount != -3 || ledger.Entries[1].Amount != 5 {
		t.Fatalf("ledger = %+v", ledger.Entries)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, "/api/v1/stars/ledger?limit=201", nil), http.StatusUnprocessableEntity)

	// Each adjust that worked is in the log, by the parent who made it.
	looked := apitest.Do(t, parent, http.MethodGet, "/api/v1/logs?source=service&module=chores", nil)
	apitest.WantStatus(t, looked, http.StatusOK)
	logged := apitest.Decode[wire.LogList](t, looked).Entries
	if len(logged) != 2 {
		t.Fatalf("%d log lines, want 2: %+v", len(logged), logged)
	}
	// Newest first: the take-out, then the birthday.
	for i, want := range []wire.StarAdjust{{Amount: -3, Note: "Mistake"}, {Amount: 5, Note: "Birthday"}} {
		got := logged[i]
		if got.Module != "chores" || got.Kind != "adjust" || got.Detail != want.Note ||
			got.Fields["stars"] != itoa(int64(want.Amount)) || got.Actor.Kind != "person" || got.Actor.Name != "Alex" {
			t.Fatalf("log line %d = %+v, want an adjust of %+v by Alex", i, got, want)
		}
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// A log line that cannot be written must not undo or hide an adjust that
// already moved the stars: the answer is still the success it earned.
func TestAnAdjustAnswersWhenItsLogLineFails(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	ctx := t.Context()
	if err := store.Exec(ctx, env.DB, "break the adjust log line", `
		CREATE FUNCTION refuse_adjust_line() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'no adjust lines'; END $$;
		CREATE TRIGGER refuse_adjust_line BEFORE INSERT ON log_entries
		FOR EACH ROW WHEN (NEW.module = 'chores' AND NEW.kind = 'adjust')
		EXECUTE FUNCTION refuse_adjust_line()`); err != nil {
		t.Fatal(err)
	}

	resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/stars/adjust", wire.StarAdjust{Amount: 4, Note: "Kept"})
	apitest.WantStatus(t, resp, http.StatusCreated)
	if e := apitest.Decode[wire.StarEntry](t, resp); e.Amount != 4 || e.Note != "Kept" {
		t.Fatalf("entry = %+v", e)
	}
	bank := apitest.Decode[wire.StarBank](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/stars", nil))
	if bank.Balance != 4 {
		t.Fatalf("balance = %d, want 4", bank.Balance)
	}
	ledger := apitest.Decode[wire.StarLedger](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/stars/ledger", nil))
	if len(ledger.Entries) != 1 || ledger.Entries[0].Amount != 4 {
		t.Fatalf("ledger = %+v", ledger.Entries)
	}
}
