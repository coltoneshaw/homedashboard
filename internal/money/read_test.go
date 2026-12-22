package money_test

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The budget is read out as shares, and each reader is sent what the
// parents have said they may see and nothing else: a parent everything, a
// child what names them, the wall with nobody signed in only what is for
// everyone.
func TestTheBudgetIsSentToWhoMaySeeIt(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	ctx := context.WithoutCancel(t.Context())
	this := dates.Of(apitest.Now).MonthStart()
	keep := func(month dates.Date, ref, groupRef, group, name string, budgeted, spent int64, more func(*money.Category)) {
		t.Helper()
		c := money.Category{
			Ref: ref, Month: month, GroupRef: groupRef, Group: group, Name: name,
			// Nothing carried over: what is left is what was set aside, less what was spent.
			BudgetedMilli: budgeted, SpentMilli: spent, BalanceMilli: budgeted - spent,
		}
		if more != nil {
			more(&c)
		}
		if err := money.SaveCategory(ctx, env.DB, &c); err != nil {
			t.Fatal(err)
		}
	}
	everyday := func(group string) {
		keep(this, "c-groceries", "g-everyday", group, "Groceries", 800_000, 412_340, nil)
		keep(this, "c-eating", "g-everyday", group, "Eating out", 200_000, 263_000, nil)
	}
	everyday("Everyday")
	keep(this.AddMonths(-1), "c-eating", "g-everyday", "Everyday", "Eating out", 200_000, 150_000, nil)
	keep(this, "c-pocket", "g-kids", "Kids", "Philip's pocket money", 40_000, 10_000, nil)
	keep(this, "c-camp", "g-saving", "Saving", "Summer camp", 0, 0, func(c *money.Category) {
		c.TargetKind, c.TargetMilli, c.TargetPercent = source.TargetBalance, 2_000_000, 42
	})
	// Neither of these has anything to show: one the budget hides, one with
	// nothing set aside and no target.
	keep(this, "c-hidden", "g-everyday", "Everyday", "Old", 100_000, 50_000, func(c *money.Category) { c.Hidden = true })
	keep(this, "c-empty", "g-everyday", "Everyday", "Unused", 0, 0, nil)

	philip, winston := env.Person(t, "Philip").ID, env.Person(t, "Winston").ID
	parent, wall := env.AsParent(t), env.AsDevice(t)
	read := func(c *apitest.Client) wire.MoneyBudget {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/money/budget", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.MoneyBudget](t, resp)
	}
	names := func(c *apitest.Client) []string {
		t.Helper()
		categories := read(c).Categories
		got := make([]string, 0, len(categories))
		for _, category := range categories {
			got = append(got, category.Name)
		}
		slices.Sort(got)
		return got
	}
	want := func(who string, c *apitest.Client, names_ ...string) {
		t.Helper()
		if got := names(c); !slices.Equal(got, append([]string{}, names_...)) {
			t.Fatalf("%s is sent %v, want %v", who, got, names_)
		}
	}
	rule := func(thing string, in wire.VisibilityInput) {
		t.Helper()
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/"+thing, in), http.StatusOK)
	}
	all := []string{"Eating out", "Groceries", "Philip's pocket money", "Summer camp"}

	// A parent is sent all of it, as shares: the month, how much of each
	// limit is used, how far along the pot is, and the year of each.
	whole := read(parent)
	if whole.Month != this.String() || whole.Day != 14 || whole.Days != 31 || whole.Gone != 45 || len(whole.Categories) != 4 {
		t.Fatalf("the month a parent is sent: %+v", whole)
	}
	by := map[string]wire.MoneyCategory{}
	for _, category := range whole.Categories {
		by[category.Name] = category
	}
	eating, camp := by["Eating out"], by["Summer camp"]
	if by["Groceries"].Percent != 52 || by["Groceries"].Kind != "limit" || by["Groceries"].Group != "Everyday" ||
		eating.Percent != 132 || eating.ID != "money.category.c-eating" || len(eating.Months) != 2 ||
		eating.Months[0].Percent != 75 || eating.Months[0].Month != this.AddMonths(-1).String() || eating.Months[1].Percent != 132 ||
		camp.Kind != "pot" || camp.Percent != 42 || by["Philip's pocket money"].Percent != 25 {
		t.Fatalf("the shares a parent is sent: %+v", whole.Categories)
	}
	// Never an amount: nothing in the answer is as long as the smallest of
	// the amounts kept, and none of them is in it.
	resp := apitest.Do(t, parent, http.MethodGet, "/api/v1/money/budget", nil)
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil || regexp.MustCompile(`\d{5,}|412|263|milli|budgeted|spent`).Match(body) {
		t.Fatalf("an amount in the answer (%v): %s", err, body)
	}

	// Until a parent says otherwise it is the parents' alone.
	want("the wall", wall)
	want("a child", env.AsPerson(t, philip))
	want("a token that only reads", env.AsService(t, "read"))
	want("the other parent", env.AsPerson(t, env.Person(t, "Haley").ID), all...)
	want("a token with the admin scope", env.AsService(t, "admin"), all...)
	apitest.WantStatus(t, apitest.Do(t, env.Anonymous(), http.MethodGet, "/api/v1/money/budget", nil), http.StatusUnauthorized)

	// One category given to one child: he is sent that and nothing else,
	// and nobody else is sent anything.
	rule("money.category.c-pocket", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{philip}})
	want("the child it was given to", env.AsPerson(t, philip), "Philip's pocket money")
	want("another child", env.AsPerson(t, winston))
	want("the wall", wall)
	want("a parent", parent, all...)

	// A group given to everyone covers the categories in it; a rule on one
	// of them is nearer, and wins.
	rule("money.group.g-everyday", wire.VisibilityInput{Audience: "everyone"})
	want("the wall", wall, "Eating out", "Groceries")
	want("the child", env.AsPerson(t, philip), "Eating out", "Groceries", "Philip's pocket money")
	want("another child", env.AsPerson(t, winston), "Eating out", "Groceries")
	rule("money.category.c-eating", wire.VisibilityInput{Audience: "parents"})
	want("the wall", wall, "Groceries")
	want("the child", env.AsPerson(t, philip), "Groceries", "Philip's pocket money")
	want("a parent", parent, all...)

	// The whole budget given to everyone still leaves what a nearer rule
	// holds back.
	rule("money.budget", wire.VisibilityInput{Audience: "everyone"})
	want("the wall", wall, "Groceries", "Summer camp")
	want("another child", env.AsPerson(t, winston), "Groceries", "Summer camp")
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/visibility/money.budget", nil), http.StatusNoContent)

	// A group renamed in the budget is the same group: its rule stays, and
	// Admin lists it under its new name and the id it had.
	everyday("Day to day")
	want("the wall, after the group was renamed", wall, "Groceries")
	listed := apitest.Decode[wire.Visibility](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/visibility", nil))
	if !slices.ContainsFunc(listed.Things, func(thing wire.VisibleThing) bool {
		return thing.ID == "money.group.g-everyday" && thing.Name == "Day to day" && thing.Parent == "money.budget" && !thing.IsOpen
	}) || !slices.ContainsFunc(listed.Things, func(thing wire.VisibleThing) bool {
		return thing.ID == "money.category.c-groceries" && thing.Parent == "money.group.g-everyday"
	}) {
		t.Fatalf("the renamed group as Admin lists it: %+v", listed.Things)
	}
}

// What the budget says depends on who asks, so no browser may keep it: every
// answer, the refusal too, says no-store.
func TestTheBudgetIsNeverCached(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	for _, tc := range []struct {
		name   string
		client *apitest.Client
		status int
	}{
		{"a parent", env.AsParent(t), http.StatusOK},
		{"the wall", env.AsDevice(t), http.StatusOK},
		{"nobody signed in", env.Anonymous(), http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, tc.client, http.MethodGet, "/api/v1/money/budget", nil)
			defer func() { _ = resp.Body.Close() }()
			apitest.WantStatus(t, resp, tc.status)
			if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
				t.Fatalf("Cache-Control = %q, want no-store", cc)
			}
		})
	}
}
