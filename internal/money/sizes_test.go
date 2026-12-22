package money_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What the size sheet draws beyond the first budget answer: last month's
// share beside this month's, the savings line's "needed" pace, each goal's
// due date, forecast and pace, and the biggest days. Shares go to everyone;
// the amounts behind them go to a parent alone.
func TestTheSizeSheetFieldsAreSharesAndAParentGetsTheAmounts(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	ctx := context.WithoutCancel(t.Context())
	this := dates.Of(apitest.Now).MonthStart()
	keepLimit := func(month dates.Date, ref, name string, spent int64) {
		t.Helper()
		c := money.Category{
			Ref: ref, Month: month, GroupRef: "g", Group: "Everyday", Name: name,
			BudgetedMilli: 1_000_000, SpentMilli: spent, BalanceMilli: 1_000_000 - spent,
		}
		if err := money.SaveCategory(ctx, env.DB, &c); err != nil {
			t.Fatal(err)
		}
	}
	// Last month: groceries 300 and fuel 100, so 75 and 25. This month:
	// groceries 600, fuel 200 and eating out 200, so 60, 20 and 20.
	keepLimit(this.AddMonths(-1), "c-groceries", "Groceries", 300_000)
	keepLimit(this.AddMonths(-1), "c-fuel", "Fuel", 100_000)
	keepLimit(this, "c-groceries", "Groceries", 600_000)
	keepLimit(this, "c-fuel", "Fuel", 200_000)
	keepLimit(this, "c-eating", "Eating out", 200_000)
	// A goal of 1,000 that held 400 in September and 100 more each month
	// since, due in February: a month adds 10% and needs 15% to be on time,
	// and at 10% a month it is done in March, a month late.
	due := this.AddMonths(2)
	for back, held := range []int64{700_000, 600_000, 500_000, 400_000} {
		c := money.Category{
			Ref: "c-camp", Month: this.AddMonths(-back), GroupRef: "g2", Group: "Saving", Name: "Summer camp",
			BalanceMilli: held, TargetKind: source.TargetBalanceBy, TargetMilli: 1_000_000, TargetPercent: int(held / 10_000),
			TargetDue: kit.Ptr(due),
		}
		if err := money.SaveCategory(ctx, env.DB, &c); err != nil {
			t.Fatal(err)
		}
	}
	spend := func(ref string, ref2 string, day int, milli int64) {
		t.Helper()
		if err := money.SaveTransaction(ctx, env.DB, &money.Transaction{
			Ref: ref, AccountRef: "a", CategoryRef: ref2, On: this.AddDays(day - 1), AmountMilli: -milli, Cleared: source.IsCleared,
		}); err != nil {
			t.Fatal(err)
		}
	}
	spend("t1", "c-groceries", 1, 100_000)
	spend("t2", "c-groceries", 2, 10_000)
	spend("t3", "c-groceries", 3, 250_000)
	spend("t4", "c-fuel", 3, 50_000)
	spend("t5", "c-groceries", 4, 5_000)
	spend("t6", "c-eating", 5, 20_000)
	spend("t7", "c-fuel", 8, 30_000)

	parent := env.AsParent(t)
	for _, thing := range []string{"c-groceries", "c-fuel", "c-eating", "c-camp"} {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/money.category."+thing,
			wire.VisibilityInput{Audience: "everyone"}), http.StatusOK)
	}
	read := func(c *apitest.Client) (string, wire.MoneyBudget) {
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

	t.Run("last month's share sits beside this month's", func(t *testing.T) {
		_, got := read(env.AsDevice(t))
		type pair struct{ now, last int }
		want := map[string]pair{"Groceries": {60, 75}, "Fuel": {20, 25}, "Eating out": {20, 0}}
		if len(got.Went) != 3 {
			t.Fatalf("where the money went: %+v", got.Went)
		}
		for _, w := range got.Went {
			p := want[w.Name]
			if w.LastMonthPercent == nil || w.Percent != p.now || *w.LastMonthPercent != p.last {
				t.Errorf("%s: %d%% now and %v last month, want %+v", w.Name, w.Percent, w.LastMonthPercent, p)
			}
		}
	})

	t.Run("a month with nothing spent has nothing to compare with", func(t *testing.T) {
		env := moduletest.New(t)
		if err := money.SaveCategory(ctx, env.DB, &money.Category{
			Ref: "c-a", Month: this, GroupRef: "g", Group: "G", Name: "A", BudgetedMilli: 100_000, SpentMilli: 50_000, BalanceMilli: 50_000,
		}); err != nil {
			t.Fatal(err)
		}
		apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/money.category.c-a",
			wire.VisibilityInput{Audience: "everyone"}), http.StatusOK)
		resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/money/budget", nil)
		got := apitest.Decode[wire.MoneyBudget](t, resp)
		if len(got.Went) != 1 || got.Went[0].LastMonthPercent != nil {
			t.Fatalf("with no spending last month: %+v", got.Went)
		}
	})

	t.Run("the savings line says what each month needed", func(t *testing.T) {
		_, got := read(env.AsDevice(t))
		// Needed: 400 in September climbing in a straight line to 1,000 in
		// February, five months, so 400, 520, 640 and 760 of 1,000.
		needed, held := make([]int, 0, len(got.Savings)), make([]int, 0, len(got.Savings))
		for _, s := range got.Savings {
			if s.NeededOfTarget == nil || s.OfTarget == nil {
				t.Fatalf("a month with no needed share: %+v", s)
			}
			needed, held = append(needed, *s.NeededOfTarget), append(held, *s.OfTarget)
		}
		if !slices.Equal(needed, []int{40, 52, 64, 76}) || !slices.Equal(held, []int{40, 50, 60, 70}) {
			t.Fatalf("needed %v of target, held %v", needed, held)
		}
	})

	t.Run("a goal says when it is due, when it will be done and what a month needs", func(t *testing.T) {
		_, got := read(env.AsDevice(t))
		if len(got.Goals) != 1 {
			t.Fatalf("goals: %+v", got.Goals)
		}
		g := got.Goals[0]
		if g.ID != "money.category.c-camp" || g.Name != "Summer camp" || g.Percent != 70 || g.AddsPercent != 10 ||
			g.Due == nil || *g.Due != due.String() || g.Forecast == nil || *g.Forecast != this.AddMonths(3).String() ||
			g.LateMonths == nil || *g.LateMonths != 1 || g.NeedsPercent == nil || *g.NeedsPercent != 15 {
			t.Fatalf("the goal: %+v", g)
		}
	})

	t.Run("a goal that is done has no forecast and needs nothing", func(t *testing.T) {
		env := moduletest.New(t)
		for back := range 3 {
			if err := money.SaveCategory(ctx, env.DB, &money.Category{
				Ref: "c-done", Month: this.AddMonths(-back), GroupRef: "g", Group: "Saving", Name: "Done",
				BalanceMilli: 1_000_000 - int64(back)*100_000, TargetKind: source.TargetBalanceBy, TargetMilli: 1_000_000,
				TargetPercent: 100 - back*10, TargetDue: kit.Ptr(this.AddMonths(4)),
			}); err != nil {
				t.Fatal(err)
			}
		}
		apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/money.category.c-done",
			wire.VisibilityInput{Audience: "everyone"}), http.StatusOK)
		got := apitest.Decode[wire.MoneyBudget](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/money/budget", nil))
		if len(got.Goals) != 1 || got.Goals[0].Forecast != nil || got.Goals[0].NeedsPercent != nil || got.Goals[0].LateMonths != nil ||
			got.Goals[0].Percent != 100 {
			t.Fatalf("a goal that is done: %+v", got.Goals)
		}
	})

	t.Run("a due date far from the forecast keeps lateness within the wire range", func(t *testing.T) {
		for name, due := range map[string]dates.Date{"long past": this.AddMonths(-400), "far off": this.AddMonths(400)} {
			env := moduletest.New(t)
			for back := range 3 {
				if err := money.SaveCategory(ctx, env.DB, &money.Category{
					Ref: "c-far", Month: this.AddMonths(-back), GroupRef: "g", Group: "Saving", Name: "Far",
					BalanceMilli: 300_000 - int64(back)*100_000, TargetKind: source.TargetBalanceBy, TargetMilli: 1_000_000,
					TargetPercent: 30 - back*10, TargetDue: kit.Ptr(due),
				}); err != nil {
					t.Fatal(err)
				}
			}
			apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/money.category.c-far",
				wire.VisibilityInput{Audience: "everyone"}), http.StatusOK)
			got := apitest.Decode[wire.MoneyBudget](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/money/budget", nil))
			if len(got.Goals) != 1 || got.Goals[0].LateMonths == nil || *got.Goals[0].LateMonths < -240 || *got.Goals[0].LateMonths > 240 {
				t.Fatalf("%s: %+v", name, got.Goals)
			}
		}
	})

	t.Run("the five biggest days and what each went on", func(t *testing.T) {
		_, got := read(env.AsDevice(t))
		type day struct {
			day, percent int
			names        []string
		}
		want := []day{
			{3, 100, []string{"Groceries", "Fuel"}},
			{1, 33, []string{"Groceries"}},
			{8, 10, []string{"Fuel"}},
			{5, 7, []string{"Eating out"}},
			{2, 3, []string{"Groceries"}},
		}
		if len(got.BiggestDays) != len(want) {
			t.Fatalf("biggest days: %+v", got.BiggestDays)
		}
		for i, w := range want {
			b := got.BiggestDays[i]
			var names []string
			for _, c := range b.Categories {
				names = append(names, c.Name)
			}
			if b.Day != w.day || b.Percent != w.percent || !slices.Equal(names, w.names) {
				t.Errorf("biggest day %d: %+v, want %+v", i, b, w)
			}
		}
	})

	t.Run("only a parent is sent an amount", func(t *testing.T) {
		for name, c := range map[string]*apitest.Client{
			"the family view": env.AsDevice(t),
			"a reading token": env.AsService(t, "read"),
		} {
			raw, got := read(c)
			if amountWords.MatchString(raw) || len(got.Goals) != 1 || len(got.BiggestDays) != 5 {
				t.Fatalf("%s is sent an amount, or lost what it may see: %s", name, raw)
			}
		}
		_, got := read(parent)
		g, s, d := got.Goals[0], got.Savings[len(got.Savings)-1], got.BiggestDays[0]
		if g.AddsCents == nil || *g.AddsCents != 10_000 || g.NeedsCents == nil || *g.NeedsCents != 15_000 ||
			s.NeededCents == nil || *s.NeededCents != 76_000 || d.SpentCents == nil || *d.SpentCents != 30_000 {
			t.Fatalf("a parent's amounts: goal %+v, savings %+v, day %+v", g, s, d)
		}
	})
}
