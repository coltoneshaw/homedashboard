package money_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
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
	keep(this, "c-pocket", "g-kids", "Kids", "Fi's pocket money", 40_000, 10_000, nil)
	keep(this, "c-camp", "g-saving", "Saving", "Summer camp", 0, 0, func(c *money.Category) {
		c.TargetKind, c.TargetMilli, c.TargetPercent = source.TargetBalance, 2_000_000, 42
	})
	// Neither of these has anything to show: one the budget hides, one with
	// nothing set aside and no target.
	keep(this, "c-hidden", "g-everyday", "Everyday", "Old", 100_000, 50_000, func(c *money.Category) { c.Hidden = true })
	keep(this, "c-empty", "g-everyday", "Everyday", "Unused", 0, 0, nil)

	fi, wren := env.Person(t, "Fi").ID, env.Person(t, "Wren").ID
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
	all := []string{"Eating out", "Fi's pocket money", "Groceries", "Summer camp"}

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
		camp.Kind != "pot" || camp.Percent != 42 || by["Fi's pocket money"].Percent != 25 {
		t.Fatalf("the shares a parent is sent: %+v", whole.Categories)
	}
	// Until a parent says otherwise it is the parents' alone.
	want("the wall", wall)
	want("a child", env.AsPerson(t, fi))
	want("a token that only reads", env.AsService(t, "read"))
	want("the other parent", env.AsPerson(t, env.Person(t, "Jo").ID), all...)
	want("a token with the admin scope", env.AsService(t, "admin"), all...)
	apitest.WantStatus(t, apitest.Do(t, env.Anonymous(), http.MethodGet, "/api/v1/money/budget", nil), http.StatusUnauthorized)

	// One category given to one child: he is sent that and nothing else,
	// and nobody else is sent anything.
	rule("money.category.c-pocket", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{fi}})
	want("the child it was given to", env.AsPerson(t, fi), "Fi's pocket money")
	want("another child", env.AsPerson(t, wren))
	want("the wall", wall)
	want("a parent", parent, all...)

	// A group given to everyone covers the categories in it; a rule on one
	// of them is nearer, and wins.
	rule("money.group.g-everyday", wire.VisibilityInput{Audience: "everyone"})
	want("the wall", wall, "Eating out", "Groceries")
	// A child is sent what is for everyone, as the wall is, and what names
	// them.
	want("the child", env.AsPerson(t, fi), "Eating out", "Fi's pocket money", "Groceries")
	want("another child", env.AsPerson(t, wren), "Eating out", "Groceries")
	rule("money.category.c-eating", wire.VisibilityInput{Audience: "parents"})
	want("the wall", wall, "Groceries")
	want("the child", env.AsPerson(t, fi), "Fi's pocket money", "Groceries")
	want("a parent", parent, all...)

	// The whole budget given to everyone still leaves what a nearer rule
	// holds back.
	rule("money.budget", wire.VisibilityInput{Audience: "everyone"})
	want("the wall", wall, "Groceries", "Summer camp")
	want("another child", env.AsPerson(t, wren), "Groceries", "Summer camp")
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

// amountWords are the words of the amounts' fields: none of them is in an
// answer to anyone but a parent, and the figures behind them are not either.
var amountWords = regexp.MustCompile(`amounts|[sS]pentCents|limitCents|savedCents|targetCents|neededCents|addsCents|needsCents|perDayCents|amountCents|\d{5,}|412|263`)

// Amounts go to a parent and to nobody else: not the family view, not a
// child, not a locked wall, not a token that only reads, and not a parent
// whose PIN has run out. The amounts are not in their JSON at all.
func TestAmountsAreSentToAParentOnly(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	ctx := context.WithoutCancel(t.Context())
	this := dates.Of(apitest.Now).MonthStart()
	keep := func(month dates.Date, ref, name string, budgeted, spent int64, more func(*money.Category)) {
		t.Helper()
		c := money.Category{
			Ref: ref, Month: month, GroupRef: "g", Group: "Group", Name: name,
			BudgetedMilli: budgeted, SpentMilli: spent, BalanceMilli: budgeted - spent,
		}
		if more != nil {
			more(&c)
		}
		if err := money.SaveCategory(ctx, env.DB, &c); err != nil {
			t.Fatal(err)
		}
	}
	keep(this, "c-groceries", "Groceries", 800_000, 412_340, nil)
	keep(this, "c-eating", "Eating out", 200_000, 263_000, nil)
	keep(this, "c-camp", "Summer camp", 0, 0, func(c *money.Category) {
		c.BalanceMilli = 840_000
		c.TargetKind, c.TargetMilli, c.TargetPercent = source.TargetBalance, 2_000_000, 42
	})
	// Spending on two days.
	for i, amount := range []int64{-300_000, -112_340} {
		if err := money.SaveTransaction(ctx, env.DB, &money.Transaction{
			Ref: "t" + string(rune('a'+i)), AccountRef: "a", CategoryRef: "c-groceries",
			On: this.AddDays(i), AmountMilli: amount, Cleared: source.IsCleared,
		}); err != nil {
			t.Fatal(err)
		}
	}

	fi := env.Person(t, "Fi").ID
	parent := env.AsParent(t)
	everything := func(thing string) {
		t.Helper()
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/"+thing,
			wire.VisibilityInput{Audience: "everyone"}), http.StatusOK)
	}
	// The whole budget is for everyone, so every reader has something to be
	// sent, and the only difference between them is who they are.
	everything("money.budget")

	body := func(c *apitest.Client) (string, wire.MoneyBudget) {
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

	// A wall a parent has locked and left, with nobody on it.
	locked := env.AsDevice(t)
	pin, _, err := env.Auth.OpenPinSession(ctx, locked.DeviceID, env.Person(t, "Alex").ID)
	if err != nil {
		t.Fatal(err)
	}
	by := locked.With("X-Signed-In", "yes")
	by.SetCookie(auth.PinCookieName, pin)
	apitest.WantStatus(t, apitest.Do(t, by, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	// Locking signed them out; they sign in again on the locked wall.
	pin, _, err = env.Auth.OpenPinSession(ctx, locked.DeviceID, env.Person(t, "Alex").ID)
	if err != nil {
		t.Fatal(err)
	}
	by.SetCookie(auth.PinCookieName, pin)

	for name, c := range map[string]*apitest.Client{
		"the family view": env.AsDevice(t),
		"a locked wall":   locked,
		"a reading token": env.AsService(t, "read"),
		"a writing token": env.AsService(t, "write"),
	} {
		raw, got := body(c)
		if len(got.Categories) != 3 || amountWords.MatchString(raw) {
			t.Fatalf("%s is sent an amount (%d categories): %s", name, len(got.Categories), raw)
		}
	}

	// A child is sent what the wall is, and no amount.
	if raw, got := body(env.AsPerson(t, fi)); len(got.Categories) != 3 || amountWords.MatchString(raw) {
		t.Fatalf("a child is sent an amount (%d categories): %s", len(got.Categories), raw)
	}

	// A parent is sent them, in whole cents.
	raw, got := body(parent)
	named := map[string]wire.MoneyCategory{}
	for _, c := range got.Categories {
		named[c.Name] = c
	}
	g, e, camp := named["Groceries"].Amounts, named["Eating out"].Amounts, named["Summer camp"].Amounts
	if g == nil || e == nil || camp == nil {
		t.Fatalf("a parent is sent no amounts: %s", raw)
	}
	if *g.SpentCents != 41_234 || *g.LimitCents != 80_000 || *e.SpentCents != 26_300 || *e.LimitCents != 20_000 ||
		g.SavedCents != nil || *camp.SavedCents != 84_000 || *camp.TargetCents != 200_000 || camp.SpentCents != nil {
		t.Fatalf("the amounts a parent is sent: groceries %+v, eating out %+v, camp %+v", g, e, camp)
	}
	if got.Total == nil || got.Total.Amounts == nil || got.Total.Amounts.SpentCents != 67_534 || got.Total.Amounts.LimitCents != 100_000 ||
		len(got.Groups) != 1 || got.Groups[0].Amounts == nil {
		t.Fatalf("the month's amounts a parent is sent: %+v", got.Total)
	}
	if got.PerDayCents == nil {
		t.Fatal("a parent is sent no per-day figure")
	}
	if first := got.Spending[0]; first.SpentCents == nil || *first.SpentCents != 30_000 || *got.Spending[1].SpentCents != 11_234 ||
		*got.Spending[2].SpentCents != 0 {
		t.Fatalf("the days a parent is sent: %+v", got.Spending)
	}
	if len(got.Savings) == 0 || got.Savings[len(got.Savings)-1].SavedCents == nil ||
		*got.Savings[len(got.Savings)-1].SavedCents != 84_000 || *got.Savings[len(got.Savings)-1].TargetCents != 200_000 {
		t.Fatalf("the savings a parent is sent: %+v", got.Savings)
	}

	// A parent who is on a locked wall is still a parent.
	if _, onLocked := body(by); onLocked.Categories[0].Amounts == nil {
		t.Fatal("a parent on a locked wall is sent no amounts")
	}

	// A parent's PIN runs out when nobody touches the screen, and the next
	// read is shares only.
	env.Clock.Advance(6 * time.Minute)
	raw, got = body(parent)
	if len(got.Categories) != 3 || amountWords.MatchString(raw) {
		t.Fatalf("a PIN that has run out is sent an amount: %s", raw)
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

// A signed-in child is sent what the wall is sent, and what names them: the
// wall's answer is a subset of each child's, a child's is a subset of a
// parent's, and nobody but a parent is sent an amount. It holds for the
// categories and for everything made over them (groups, the total, where
// the money went, the pots, the year of each).
func TestAChildIsSentWhatTheWallIsSent(t *testing.T) {
	t.Parallel()
	type rule struct {
		thing, audience string
		people          []string
	}
	for _, tc := range []struct {
		name  string
		rules []rule
	}{
		{"no rule", nil},
		{"one category for everyone", []rule{{"money.category.c-groceries", "everyone", nil}}},
		{"one category naming Fi", []rule{{"money.category.c-fi", "people", []string{"Fi"}}}},
		{"one category naming Wren", []rule{{"money.category.c-wren", "people", []string{"Wren"}}}},
		{"a group for everyone with a category inside for parents", []rule{
			{"money.group.g-everyday", "everyone", nil}, {"money.category.c-eating", "parents", nil},
		}},
		{"a pot for everyone and a limit naming Fi", []rule{
			{"money.category.c-camp", "everyone", nil}, {"money.category.c-fi", "people", []string{"Fi"}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			ctx := context.WithoutCancel(t.Context())
			this := dates.Of(apitest.Now).MonthStart()
			keep := func(ref, groupRef, name string, budgeted, spent int64, more func(*money.Category)) {
				t.Helper()
				c := money.Category{
					Ref: ref, Month: this, GroupRef: groupRef, Group: groupRef, Name: name,
					BudgetedMilli: budgeted, SpentMilli: spent, BalanceMilli: budgeted - spent,
				}
				if more != nil {
					more(&c)
				}
				if err := money.SaveCategory(ctx, env.DB, &c); err != nil {
					t.Fatal(err)
				}
			}
			keep("c-groceries", "g-everyday", "Groceries", 800_000, 412_340, nil)
			keep("c-eating", "g-everyday", "Eating out", 200_000, 263_000, nil)
			keep("c-fi", "g-kids", "Fi spends", 40_000, 10_000, nil)
			keep("c-wren", "g-kids", "Wren spends", 40_000, 20_000, nil)
			keep("c-camp", "g-saving", "Summer camp", 0, 0, func(c *money.Category) {
				c.BalanceMilli = 840_000
				c.TargetKind, c.TargetMilli, c.TargetPercent = source.TargetBalance, 2_000_000, 42
			})
			parent := env.AsParent(t)
			for _, r := range tc.rules {
				in := wire.VisibilityInput{Audience: r.audience}
				for _, p := range r.people {
					in.PersonIDs = append(in.PersonIDs, env.Person(t, p).ID)
				}
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/"+r.thing, in), http.StatusOK)
			}
			type seen struct {
				raw string
				ids map[string]bool
			}
			read := func(c *apitest.Client) seen {
				t.Helper()
				resp := apitest.Do(t, c, http.MethodGet, "/api/v1/money/budget", nil)
				apitest.WantStatus(t, resp, http.StatusOK)
				raw, err := io.ReadAll(resp.Body)
				_ = resp.Body.Close()
				if err != nil {
					t.Fatal(err)
				}
				var b wire.MoneyBudget
				if err := json.Unmarshal(raw, &b); err != nil {
					t.Fatal(err)
				}
				ids := map[string]bool{}
				for _, c := range b.Categories {
					ids["category "+c.ID] = true
				}
				for _, g := range b.Groups {
					ids["group "+g.ID] = true
				}
				for _, w := range b.Went {
					ids["went "+w.ID] = true
				}
				for _, g := range b.Goals {
					ids["goal "+g.ID] = true
				}
				if len(b.Savings) > 0 {
					ids["savings"] = true
				}
				if b.Total != nil {
					ids["total"] = true
				}
				return seen{string(raw), ids}
			}
			within := func(inner, outer string, a, b seen) {
				t.Helper()
				for id := range a.ids {
					if !b.ids[id] {
						t.Errorf("%s is sent %q, which %s is not", inner, id, outer)
					}
				}
			}
			wall, all := read(env.AsDevice(t)), read(parent)
			for _, kid := range []string{"Fi", "Wren"} {
				child := read(env.AsPerson(t, env.Person(t, kid).ID))
				within("the wall", kid, wall, child)
				within(kid, "a parent", child, all)
				if amountWords.MatchString(child.raw) {
					t.Errorf("%s is sent an amount: %s", kid, child.raw)
				}
			}
			if amountWords.MatchString(wall.raw) {
				t.Errorf("the wall is sent an amount: %s", wall.raw)
			}
		})
	}
}
