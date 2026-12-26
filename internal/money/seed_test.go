package money_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// After a seed a kid's Money page has something on it: Fi a goal and
// spending money, Wren spending money, and the family the Emergency fund. A
// second seed changes nothing.
func TestSeedGivesTheSampleKidsSomethingOnTheirMoneyPage(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.People(t)
	today := dates.Of(apitest.Now.In(time.UTC))
	senv := &seed.Env{DB: env.DB, Clock: env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
	for range 2 {
		if err := new(money.Service).Seed(t.Context(), senv); err != nil {
			t.Fatal(err)
		}
	}
	rules, err := env.DB.VisibilityList(t.Context())
	if err != nil || len(rules) != 4 {
		t.Fatalf("visibility rules after seeding twice: %v, %v", rules, err)
	}

	fi, raw := readKid(t, env.AsPerson(t, env.Person(t, "Fi").ID))
	if fi.Goal == nil || fi.Goal.Name != "Summer camp" {
		t.Fatalf("Fi's goal: %s", raw)
	}
	if fi.Spending == nil {
		t.Fatalf("Fi has no spending money: %s", raw)
	}
	if len(fi.Family) != 1 || fi.Family[0].Name != "Emergency fund" {
		t.Fatalf("the family goals Fi is sent: %s", raw)
	}

	wren, raw := readKid(t, env.AsPerson(t, env.Person(t, "Wren").ID))
	if wren.Goal != nil || wren.Spending == nil || len(wren.Family) != 1 {
		t.Fatalf("Wren's page: %s", raw)
	}
}

// After a seed a parent has money in and out for each month seeded, and one
// quiet category to answer for in Admin: the gifts put by and not touched.
// Nobody else is sent money in and out.
func TestSeedGivesAParentMoneyInAndOutAndAQuietCategory(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.People(t)
	today := dates.Of(apitest.Now.In(time.UTC))
	senv := &seed.Env{DB: env.DB, Clock: env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
	if err := new(money.Service).Seed(t.Context(), senv); err != nil {
		t.Fatal(err)
	}
	parent := env.AsParent(t)
	_, budget := readBudget(t, parent)
	if budget.Flow == nil || budget.Flow.InOutPercent == nil || len(budget.Flow.Months) != 7 || budget.Flow.InCents == nil {
		t.Fatalf("a parent's money in and out after a seed: %+v", budget.Flow)
	}
	if _, kid := readBudget(t, env.AsPerson(t, env.Person(t, "Fi").ID)); kid.Flow != nil {
		t.Fatalf("a kid is sent money in and out after a seed: %+v", kid.Flow)
	}
	var quiet []string
	for _, c := range apitest.Decode[wire.MoneyCategoryKinds](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/money/categories", nil)).Categories {
		if c.Quiet {
			quiet = append(quiet, c.Name)
		}
	}
	if !slices.Equal(quiet, []string{"Gifts"}) {
		t.Fatalf("quiet after a seed: %v", quiet)
	}
}

// After a seed, Coming up has the next two weeks of bills and a pay day,
// none of them today or past; what is set further out waits its turn. A kid
// who was not given the ledger is sent none of it.
func TestSeedGivesComingUpBillsAndAPayDay(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.People(t)
	today := dates.Of(apitest.Now.In(time.UTC))
	senv := &seed.Env{DB: env.DB, Clock: env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
	if err := new(money.Service).Seed(t.Context(), senv); err != nil {
		t.Fatal(err)
	}
	raw, coming := decodeRaw[wire.MoneyComing](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/money/coming", nil))
	if coming.Items == nil || len(*coming.Items) != 6 || coming.IsMoreForParents {
		t.Fatalf("coming up after a seed: %s", raw)
	}
	var paid, bills int
	for _, item := range *coming.Items {
		on, err := dates.Parse(item.On)
		if err != nil || !on.After(today) {
			t.Fatalf("%s comes on %s, not after %s", item.Payee, item.On, today)
		}
		if item.IsIncome {
			paid++
		} else {
			bills++
		}
	}
	if paid != 1 || bills != 5 {
		t.Fatalf("coming up after a seed: %d pay days, %d bills: %s", paid, bills, raw)
	}
	if _, kid := decodeRaw[wire.MoneyComing](t, apitest.Do(t, env.AsPerson(t, env.Person(t, "Fi").ID), http.MethodGet, "/api/v1/money/coming", nil)); kid.Items != nil {
		t.Fatalf("a kid is sent coming up after a seed: %+v", kid)
	}
}

// After a seed every table Money keeps has rows, and the pages a parent
// opens answer with them: the accounts and their balances, the bills and pay
// day coming up, the payees, what came in each month, and last month's
// check-in with a note on each step.
func TestSeedFillsEveryMoneyTableAndEveryReadAnswersWithRows(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.People(t)
	today := dates.Of(apitest.Now.In(time.UTC))
	senv := &seed.Env{DB: env.DB, Clock: env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
	if err := new(money.Service).Seed(t.Context(), senv); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{
		"money_categories", "money_income", "money_accounts", "money_payees", "money_transactions",
		"money_scheduled", "money_checkins", "money_checkin_notes",
	} {
		n, err := store.QueryOne(t.Context(), env.DB, "count "+table, store.Value[int],
			"SELECT count(*) FROM "+table)
		if err != nil || n == 0 {
			t.Errorf("%s after a seed: %d rows, %v", table, n, err)
		}
	}
	parent := env.AsParent(t)
	if _, accounts := decodeRaw[wire.MoneyAccounts](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/money/accounts", nil)); len(accounts.Accounts) < 4 {
		t.Errorf("accounts after a seed: %+v", accounts)
	}
	if _, budget := readBudget(t, parent); len(budget.Categories) == 0 {
		t.Errorf("budget after a seed: no categories")
	}
	if _, kinds := decodeRaw[wire.MoneyCategoryKinds](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/money/categories", nil)); len(kinds.Categories) == 0 {
		t.Errorf("categories after a seed: none")
	}
	if _, coming := decodeRaw[wire.MoneyComing](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/money/coming", nil)); coming.Items == nil || len(*coming.Items) == 0 {
		t.Errorf("coming up after a seed: none")
	}
	if _, review := decodeRaw[wire.MoneyReview](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/money/review", nil)); review.Unapproved == nil {
		t.Errorf("review after a seed: not sent to a parent")
	}
	_, checkin := decodeRaw[wire.MoneyCheckin](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/money/checkin", nil))
	if len(checkin.Last) != 4 || checkin.Finished {
		t.Errorf("check-in after a seed: %+v", checkin)
	}
	if kid, _ := readKid(t, env.AsPerson(t, env.Person(t, "Fi").ID)); kid.Goal == nil {
		t.Errorf("a kid's page after a seed has no goal")
	}
}

// The seeded who-sees-what rules follow the budget they sit beside: the
// seeded budget's refs, the stand-in's refs once it has replaced them, and
// none at all when a connected app has brought nothing they point at.
func TestSeedWritesVisibilityOnlyForCategoriesTheBudgetHas(t *testing.T) {
	t.Parallel()
	things := func(t *testing.T, env *apitest.Env) []string {
		t.Helper()
		rules, err := env.DB.VisibilityList(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, 0, len(rules))
		for _, r := range rules {
			out = append(out, r.Thing)
		}
		slices.Sort(out)
		return out
	}
	run := func(t *testing.T, env *apitest.Env) {
		t.Helper()
		today := dates.Of(apitest.Now.In(time.UTC))
		senv := &seed.Env{DB: env.DB, Clock: env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
		if err := new(money.Service).Seed(t.Context(), senv); err != nil {
			t.Fatal(err)
		}
	}
	rows := func(t *testing.T, env *apitest.Env) int {
		t.Helper()
		n, err := store.QueryOne(t.Context(), env.DB, "count categories", store.Value[int], "SELECT count(*) FROM money_categories")
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	t.Run("the seeded budget gets rules on its own refs", func(t *testing.T) {
		t.Parallel()
		env := moduletest.New(t)
		env.People(t)
		run(t, env)
		want := []string{"money.category.s-camp", "money.category.s-emergency", "money.category.s-fun", "money.category.s-pocket"}
		if got := things(t, env); !slices.Equal(got, want) {
			t.Errorf("rules after a seed: %v, want %v", got, want)
		}
	})
	t.Run("the stand-in's budget gets rules on the stand-in's refs", func(t *testing.T) {
		t.Parallel()
		env := moduletest.New(t)
		env.People(t)
		run(t, env)
		for _, r := range []string{"s-pocket", "s-camp", "s-fun", "s-emergency"} {
			if err := env.DB.VisibilityDelete(t.Context(), "money.category."+r); err != nil {
				t.Fatal(err)
			}
		}
		for from, to := range map[string]string{"s-pocket": "c-activities", "s-camp": "c-vacation", "s-fun": "c-kids", "s-emergency": "c-savings"} {
			if err := store.Exec(t.Context(), env.DB, "rename "+from, "UPDATE money_categories SET outside_ref = $2 WHERE outside_ref = $1", from, to); err != nil {
				t.Fatal(err)
			}
		}
		if err := env.DB.IntegrationSet(t.Context(), "ynab", map[string]string{"budget": "stand-in"}); err != nil {
			t.Fatal(err)
		}
		run(t, env)
		want := []string{"money.category.c-activities", "money.category.c-kids", "money.category.c-savings", "money.category.c-vacation"}
		if got := things(t, env); !slices.Equal(got, want) {
			t.Errorf("rules beside the stand-in: %v, want %v", got, want)
		}
	})
	t.Run("a connected app with no matching category gets no rules and no seeded budget", func(t *testing.T) {
		t.Parallel()
		env := moduletest.New(t)
		env.People(t)
		if err := env.DB.IntegrationSet(t.Context(), "ynab", map[string]string{"budget": "real"}); err != nil {
			t.Fatal(err)
		}
		run(t, env)
		if got := things(t, env); len(got) != 0 {
			t.Errorf("rules beside a real budget: %v", got)
		}
		if n := rows(t, env); n != 0 {
			t.Errorf("seeded categories beside a connected app: %d", n)
		}
	})
}
