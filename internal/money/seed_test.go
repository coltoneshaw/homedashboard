package money_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/seed"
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
