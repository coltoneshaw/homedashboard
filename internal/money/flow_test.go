package money_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"slices"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// keepFlow writes a budget with money in and out: this month 7,400.00 in
// and 1,850.00 out over two categories (one the budget hides), last month
// 7,000.00 in and 7,700.00 out, and two months back a month with nothing in
// and nothing out, which has no share.
func keepFlow(t *testing.T, env *apitest.Env) {
	t.Helper()
	ctx := context.WithoutCancel(t.Context())
	this := dates.Of(apitest.Now).MonthStart()
	for _, c := range []money.Category{
		{Ref: "c-groceries", Month: this, GroupRef: "g", Group: "Everyday", Name: "Groceries", BudgetedMilli: 2_000_000, SpentMilli: 1_600_000, BalanceMilli: 400_000},
		{Ref: "c-old", Month: this, GroupRef: "g", Group: "Everyday", Name: "Old", Hidden: true, SpentMilli: 250_000, BalanceMilli: -250_000},
		{Ref: "c-groceries", Month: this.AddMonths(-1), GroupRef: "g", Group: "Everyday", Name: "Groceries", BudgetedMilli: 2_000_000, SpentMilli: 7_700_000, BalanceMilli: -5_700_000},
		{Ref: "c-groceries", Month: this.AddMonths(-2), GroupRef: "g", Group: "Everyday", Name: "Groceries", BalanceMilli: 0},
	} {
		if err := money.SaveCategory(ctx, env.DB, &c); err != nil {
			t.Fatal(err)
		}
	}
	for month, milli := range map[dates.Date]int64{this: 7_400_000, this.AddMonths(-1): 7_000_000, this.AddMonths(-2): 0} {
		if err := money.SaveIncome(ctx, env.DB, month, milli); err != nil {
			t.Fatal(err)
		}
	}
}

// readBudget reads GET /money/budget as a client, raw and decoded.
func readBudget(t *testing.T, c *apitest.Client) (string, wire.MoneyBudget) {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/money/budget", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	raw, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	var got wire.MoneyBudget
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	return string(raw), got
}

// lockedWall is a wall a parent has locked and left, with nobody on it.
func lockedWall(t *testing.T, env *apitest.Env) *apitest.Client {
	t.Helper()
	wall := env.AsDevice(t)
	pin, _, err := env.Auth.OpenPinSession(context.WithoutCancel(t.Context()), wall.DeviceID, env.Person(t, "Alex").ID)
	if err != nil {
		t.Fatal(err)
	}
	by := wall.With("X-Signed-In", "yes")
	by.SetCookie(auth.PinCookieName, pin)
	apitest.WantStatus(t, apitest.Do(t, by, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	return wall
}

// flowCents finds an amount of money in and out in a raw answer.
var flowCents = regexp.MustCompile(`inCents|outCents`)

// Money in and out is its own thing, the parents' alone until one of them
// gives it to someone, and giving the whole budget does not give it. Every
// reader is a row: a reader who may not see it is sent no flow at all, a
// reader who may sees the shares, and only a parent the amounts.
func TestMoneyInAndOutIsSentToWhoMaySeeIt(t *testing.T) {
	t.Parallel()
	readers := []string{"parent", "Fi", "Wren", "the wall", "a locked wall", "a reading token", "a writing token"}
	cases := []struct {
		name string
		// rules are what a parent saves under Admin, Visibility, by thing.
		rules map[string]wire.VisibilityInput
		// names are who a people rule names, by first name.
		names []string
		// sees are the readers sent a flow.
		sees []string
	}{
		{name: "no rule", sees: []string{"parent"}},
		{
			name:  "the whole budget for everyone",
			rules: map[string]wire.VisibilityInput{"money.budget": {Audience: "everyone"}},
			sees:  []string{"parent"},
		},
		{
			name:  "money in and out for Fi",
			rules: map[string]wire.VisibilityInput{"money.flow": {Audience: "people"}},
			names: []string{"Fi"},
			sees:  []string{"parent", "Fi"},
		},
		{
			name:  "money in and out for everyone",
			rules: map[string]wire.VisibilityInput{"money.flow": {Audience: "everyone"}},
			sees:  readers,
		},
		{
			name:  "money in and out for the parents",
			rules: map[string]wire.VisibilityInput{"money.flow": {Audience: "parents"}},
			sees:  []string{"parent"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			keepFlow(t, env)
			parent := env.AsParent(t)
			for thing, rule := range tc.rules {
				for _, name := range tc.names {
					rule.PersonIDs = append(rule.PersonIDs, env.Person(t, name).ID)
				}
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/"+thing, rule), http.StatusOK)
			}
			clients := map[string]*apitest.Client{
				"parent":          parent,
				"Fi":              env.AsPerson(t, env.Person(t, "Fi").ID),
				"Wren":            env.AsPerson(t, env.Person(t, "Wren").ID),
				"the wall":        env.AsDevice(t),
				"a locked wall":   lockedWall(t, env),
				"a reading token": env.AsService(t, "read"),
				"a writing token": env.AsService(t, "write"),
			}
			for _, reader := range readers {
				raw, got := readBudget(t, clients[reader])
				switch {
				case !slices.Contains(tc.sees, reader):
					if got.Flow != nil || regexp.MustCompile(`"flow"`).MatchString(raw) {
						t.Fatalf("%s is sent a flow: %s", reader, raw)
					}
				case reader == "parent":
					wantFlow(t, reader, got.Flow, true)
				default:
					wantFlow(t, reader, got.Flow, false)
					if flowCents.MatchString(raw) {
						t.Fatalf("%s is sent money in or out: %s", reader, raw)
					}
				}
			}
		})
	}
}

// wantFlow holds a flow to the budget keepFlow wrote: this month 25% out of
// what came in (hidden categories count: 1,850.00 of 7,400.00), last month
// 110%, and the month with nothing in or out left out.
func wantFlow(t *testing.T, reader string, flow *wire.MoneyFlow, amounts bool) {
	t.Helper()
	if flow == nil || flow.InOutPercent == nil || *flow.InOutPercent != 25 || len(flow.Months) != 2 ||
		flow.Months[0].InOutPercent != 110 || flow.Months[1].InOutPercent != 25 {
		t.Fatalf("the flow %s is sent: %+v", reader, flow)
	}
	if !amounts {
		if flow.InCents != nil || flow.OutCents != nil || flow.Months[0].InCents != nil {
			t.Fatalf("%s is sent amounts: %+v", reader, flow)
		}
		return
	}
	if flow.InCents == nil || *flow.InCents != 740_000 || *flow.OutCents != 185_000 ||
		*flow.Months[0].InCents != 700_000 || *flow.Months[0].OutCents != 770_000 {
		t.Fatalf("the amounts %s is sent: %+v", reader, flow)
	}
}

// What is set by money in and out, a reader at a time: the wall is sent no
// more than a kid, and a kid no more than a parent.
func TestMoneyInAndOutGoesWallWithinKidWithinParent(t *testing.T) {
	t.Parallel()
	for _, audience := range []string{"parents", "people", "everyone"} {
		t.Run(audience, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			keepFlow(t, env)
			parent := env.AsParent(t)
			rule := wire.VisibilityInput{Audience: audience}
			if audience == "people" {
				rule.PersonIDs = []int64{env.Person(t, "Fi").ID}
			}
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/money.flow", rule), http.StatusOK)
			has := func(c *apitest.Client) bool {
				_, got := readBudget(t, c)
				return got.Flow != nil
			}
			wall, kid, all := has(env.AsDevice(t)), has(env.AsPerson(t, env.Person(t, "Fi").ID)), has(parent)
			if (wall && !kid) || (kid && !all) || !all {
				t.Fatalf("wall %v, kid %v, parent %v", wall, kid, all)
			}
		})
	}
}

// The share is out of what came in, whatever the numbers: money back is
// nothing out, money out with nothing in is the most a share says, and a
// month with neither has no share.
func TestMoneyOutIsAShareOfMoneyIn(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		in, out  int64
		want     int
		hasShare bool
	}{
		{name: "a quarter", in: 7_400_000, out: 1_850_000, want: 25, hasShare: true},
		{name: "all of it", in: 1_000_000, out: 1_000_000, want: 100, hasShare: true},
		{name: "more out than in", in: 1_000_000, out: 1_100_000, want: 110, hasShare: true},
		{name: "rounded to the nearest", in: 3_000_000, out: 1_000_000, want: 33, hasShare: true},
		{name: "money back", in: 1_000_000, out: -50_000, want: 0, hasShare: true},
		{name: "out with nothing in", in: 0, out: 10_000, want: 999, hasShare: true},
		{name: "far more out than in", in: 1_000, out: 100_000_000, want: 999, hasShare: true},
		{name: "income taken back", in: -20_000, out: 0, hasShare: false},
		{name: "nothing either way", in: 0, out: 0, hasShare: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, ok := money.OutOfIn(tc.in, tc.out)
			if ok != tc.hasShare || (ok && got != tc.want) {
				t.Fatalf("OutOfIn(%d, %d) = %d, %v", tc.in, tc.out, got, ok)
			}
		})
	}
}

// Two reads of one month at once, as a sync and a "Sync now" can be, each
// keep what came in without an error, and the month has one row: the last
// one written.
func TestIncomeWrittenAtOnceKeepsOneRow(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	ctx := context.WithoutCancel(t.Context())
	month := dates.Of(apitest.Now).MonthStart()
	const writers = 8
	errs := make(chan error, writers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range writers {
		wg.Go(func() {
			<-start
			errs <- money.SaveIncome(ctx, env.DB, month, int64(i+1)*1_000_000)
		})
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	in, ok, err := money.IncomeOf(ctx, env.DB, month)
	if err != nil || !ok || in < 1_000_000 || in > writers*1_000_000 || in%1_000_000 != 0 {
		t.Fatalf("income after %d writes at once: %d, %v, %v", writers, in, ok, err)
	}
}
