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
