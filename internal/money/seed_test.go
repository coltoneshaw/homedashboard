package money_test

import (
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/seed"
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
