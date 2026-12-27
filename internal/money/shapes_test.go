package money_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The month's shapes (spending by day, savings over time, where the money
// went) are shares of what the reader may see and never an amount.
func TestTheMonthsShapesAreSharesOfWhatTheReaderMaySee(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	ctx := context.WithoutCancel(t.Context())
	this := dates.Of(apitest.Now).MonthStart()
	for _, c := range []money.Category{
		{Ref: "c-groceries", Month: this, GroupRef: "g-everyday", Group: "Everyday", Name: "Groceries", BudgetedMilli: 800_000, SpentMilli: 300_000, BalanceMilli: 500_000},
		{Ref: "c-eating", Month: this, GroupRef: "g-everyday", Group: "Everyday", Name: "Eating out", BudgetedMilli: 200_000, SpentMilli: 100_000, BalanceMilli: 100_000},
		{Ref: "c-pocket", Month: this, GroupRef: "g-kids", Group: "Kids", Name: "Pocket money", BudgetedMilli: 40_000, SpentMilli: 0, BalanceMilli: 40_000},
		{Ref: "c-camp", Month: this.AddMonths(-2), GroupRef: "g-saving", Group: "Saving", Name: "Camp", BalanceMilli: 500_000, TargetKind: source.TargetBalance, TargetMilli: 2_000_000},
		{Ref: "c-camp", Month: this.AddMonths(-1), GroupRef: "g-saving", Group: "Saving", Name: "Camp", BalanceMilli: 1_000_000, TargetKind: source.TargetBalance, TargetMilli: 2_000_000},
		{Ref: "c-camp", Month: this, GroupRef: "g-saving", Group: "Saving", Name: "Camp", BalanceMilli: 1_500_000, TargetKind: source.TargetBalance, TargetMilli: 2_000_000, TargetPercent: 75},
	} {
		if err := money.SaveCategory(ctx, env.DB, &c); err != nil {
			t.Fatal(err)
		}
	}
	spend := func(ref, category string, day int, amount int64) {
		t.Helper()
		err := money.SaveTransaction(ctx, env.DB, &money.Transaction{
			Ref: ref, On: this.AddDays(day - 1), AmountMilli: -amount, CategoryRef: category, CategoryName: category, Cleared: source.IsCleared,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	spend("t1", "c-groceries", 2, 200_000)
	spend("t2", "c-groceries", 5, 100_000)
	spend("t3", "c-eating", 5, 100_000)
	spend("t4", "c-eating", 9, 50_000)
	// Not spending: a transfer, money in, a day to come and last month.
	err := money.SaveTransaction(ctx, env.DB, &money.Transaction{Ref: "t5", On: this.AddDays(3), AmountMilli: -900_000, Cleared: source.IsCleared, CategoryRef: "c-groceries", TransferAccountRef: "a"})
	if err != nil {
		t.Fatal(err)
	}
	spend("t6", "c-groceries", 20, 700_000)
	spend("t7", "c-groceries", 0, 700_000)

	parent := env.AsParent(t)
	read := func(c *apitest.Client) (wire.MoneyBudget, []byte) {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/money/budget", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		return apitest.Decode[wire.MoneyBudget](t, apitest.Do(t, c, http.MethodGet, "/api/v1/money/budget", nil)), body
	}
	got, body := read(parent)
	if len(got.Spending) != 14 {
		t.Fatalf("a day for each day so far: %+v", got.Spending)
	}
	// Day 2 is 200, day 5 is 200 (100 + 100), day 9 is 50: the busiest is 200.
	day := func(n int) wire.MoneyDay { return got.Spending[n-1] }
	if day(2).Percent != 100 || day(2).Level != 4 || day(5).Percent != 100 || day(9).Percent != 25 || day(9).Level != 1 ||
		day(1).Percent != 0 || day(1).Level != 0 || day(4).Percent != 0 {
		t.Fatalf("spending by day: %+v", got.Spending)
	}
	if len(got.Went) != 2 || got.Went[0].ID != "money.category.c-groceries" || got.Went[0].Percent != 75 ||
		got.Went[1].Name != "Eating out" || got.Went[1].Percent != 25 {
		t.Fatalf("where the money went: %+v", got.Went)
	}
	if len(got.Savings) != 3 || got.Savings[0].OfHighest != 33 || got.Savings[2].OfHighest != 100 ||
		got.Savings[0].OfTarget == nil || *got.Savings[0].OfTarget != 25 || *got.Savings[2].OfTarget != 75 ||
		got.Savings[0].Month != this.AddMonths(-2).String() {
		t.Fatalf("savings over time: %+v", got.Savings)
	}
	// A parent is sent the money behind each day and each month, in cents.
	if day(2).SpentCents == nil || *day(2).SpentCents != 20_000 || *day(9).SpentCents != 5_000 || *day(1).SpentCents != 0 ||
		got.Savings[0].SavedCents == nil || *got.Savings[0].SavedCents != 50_000 || *got.Savings[2].TargetCents != 200_000 {
		t.Fatalf("the amounts behind the shapes: %s", body)
	}
	// The last week (day 9) is quieter than the one before (days 2 and 5),
	// and day 2's weekday has day 9 as well.
	facts := func(of wire.MoneyBudget) string { return fmt.Sprint(of.SpendingFacts) }
	on := func(n int) dates.Date { return this.AddDays(n - 1) }
	if want := fmt.Sprint([]wire.OutputFact{
		{Label: "weekday", Words: on(2).WeekdayName() + "s cost the most"},
		{Label: "week", Words: "Quieter than last week"},
		{Label: "biggest", Words: "Biggest: " + on(2).WeekdayShort() + " 2"},
	}); facts(got) != want {
		t.Fatalf("the facts of the month: %s, want %s", facts(got), want)
	}
	if regexp.MustCompile(`milli`).Match(body) {
		t.Fatalf("a thousandth in the answer: %s", body)
	}

	// The wall is sent none of it until a parent gives it something.
	wall, _ := read(env.AsDevice(t))
	if len(wall.Went) != 0 || len(wall.Savings) != 0 || len(wall.Spending) != 14 || wall.Spending[1].Percent != 0 {
		t.Fatalf("the wall is sent: %+v", wall)
	}
	if want := fmt.Sprint([]wire.OutputFact{{Label: "week", Words: "Same as last week"}}); facts(wall) != want {
		t.Fatalf("the wall's facts: %s, want %s", facts(wall), want)
	}

	// Only the pocket money is given to a child, and it has nothing spent.
	fi := env.Person(t, "Fi").ID
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/money.category.c-eating",
		wire.VisibilityInput{Audience: "people", PersonIDs: []int64{fi}}), http.StatusOK)
	child, _ := read(env.AsPerson(t, fi))
	if len(child.Went) != 1 ||
		child.Spending[4].Percent != 100 || child.Spending[1].Percent != 0 || len(child.Savings) != 0 {
		t.Fatalf("a child is sent only what they were given: %+v", child)
	}
	// A child's facts are of what they were given alone: day 5 and day 9.
	if want := fmt.Sprint([]wire.OutputFact{
		{Label: "weekday", Words: on(5).WeekdayName() + "s cost the most"},
		{Label: "week", Words: "Quieter than last week"},
		{Label: "biggest", Words: "Biggest: " + on(5).WeekdayShort() + " 5"},
	}); facts(child) != want {
		t.Fatalf("a child's facts: %s, want %s", facts(child), want)
	}
}
