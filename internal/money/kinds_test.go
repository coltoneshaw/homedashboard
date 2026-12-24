package money_test

import (
	"context"
	"net/http"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A category that builds up is a pot and out of what is left to spend: a
// savings target, a bill saved for over months, or whatever a parent says
// builds. What a parent says comes first, either way, and can be taken back.
func TestWhatBuildsUpIsNotSpendingMoney(t *testing.T) {
	t.Parallel()
	this := dates.Of(apitest.Now).MonthStart()
	keep := func(t *testing.T, env *apitest.Env) {
		t.Helper()
		ctx := context.WithoutCancel(t.Context())
		for _, c := range []money.Category{
			// Spent every month: 400 of 800 spent.
			{Ref: "c-food", Name: "Food", TargetKind: source.TargetSpend, TargetEvery: 1, BudgetedMilli: 800_000, SpentMilli: 400_000, BalanceMilli: 400_000},
			// The escrow, due once a year: nothing spent, a lot saved, 50% of the way.
			{
				Ref: "c-escrow", Name: "Home escrow", TargetKind: source.TargetSpend, TargetEvery: 12, TargetMilli: 6_000_000, TargetPercent: 50,
				BudgetedMilli: 500_000, BalanceMilli: 3_000_000,
			},
			// No target: money a parent may say builds up.
			{Ref: "c-rainy", Name: "Rainy day", BudgetedMilli: 200_000, BalanceMilli: 200_000},
		} {
			c.Month, c.GroupRef, c.Group = this, "g-home", "Home"
			if err := money.SaveCategory(ctx, env.DB, &c); err != nil {
				t.Fatal(err)
			}
		}
	}
	type sorted struct{ is, byTarget, target, chosen string }
	type step struct{ ref, kind string }
	for _, tc := range []struct {
		name   string
		set    []step
		sorts  map[string]sorted
		kinds  map[string]string
		total  int
		groups int
	}{
		{
			name: "as the targets say",
			sorts: map[string]sorted{
				"Food":        {"spending", "spending", "Spent every month", "target"},
				"Home escrow": {"building", "building", "Due once a year", "target"},
				"Rainy day":   {"spending", "spending", "No target", "target"},
			},
			kinds: map[string]string{"Food": "limit", "Home escrow": "pot", "Rainy day": "limit"},
			// Food and Rainy day only: 400 spent, 400 + 200 left.
			total: 40, groups: 1,
		},
		{
			name: "a parent says the rainy day fund builds, and the escrow is spending",
			set:  []step{{"c-rainy", "building"}, {"c-escrow", "spending"}},
			sorts: map[string]sorted{
				"Food":        {"spending", "spending", "Spent every month", "target"},
				"Home escrow": {"spending", "building", "Due once a year", "spending"},
				"Rainy day":   {"building", "spending", "No target", "building"},
			},
			kinds: map[string]string{"Food": "limit", "Home escrow": "limit"},
			// Food and the escrow: 400 spent, 400 + 500 (this month's) left.
			total: 31, groups: 1,
		},
		{
			name:  "and takes it back",
			set:   []step{{"c-rainy", "building"}, {"c-rainy", "target"}},
			kinds: map[string]string{"Food": "limit", "Home escrow": "pot", "Rainy day": "limit"},
			total: 40, groups: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			keep(t, env)
			parent := env.AsParent(t)
			for _, each := range tc.set {
				resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/money/categories/"+each.ref+"/kind",
					wire.MoneyCategoryKindInput{Kind: each.kind})
				apitest.WantStatus(t, resp, http.StatusOK)
			}
			list := apitest.Decode[wire.MoneyCategoryKinds](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/money/categories", nil))
			for _, c := range list.Categories {
				want, ok := tc.sorts[c.Name]
				if !ok {
					continue
				}
				if got := (sorted{c.Is, c.ByTarget, c.Target, c.Chosen}); got != want {
					t.Errorf("%s is sorted %+v, want %+v", c.Name, got, want)
				}
			}
			budget := apitest.Decode[wire.MoneyBudget](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/money/budget", nil))
			got := map[string]string{}
			for _, c := range budget.Categories {
				got[c.Name] = c.Kind
			}
			for name, kind := range tc.kinds {
				if got[name] != kind {
					t.Errorf("%s is a %q on the screens, want %q (all: %v)", name, got[name], kind, got)
				}
			}
			if budget.Total == nil || budget.Total.Percent != tc.total || len(budget.Groups) != tc.groups {
				t.Errorf("left to spend %+v, %d groups; want %d%% used, %d groups", budget.Total, len(budget.Groups), tc.total, tc.groups)
			}
		})
	}
}

// Only a parent sorts the categories, or sees them sorted with what looks
// quiet. Every reader is a row in a world of its own, and every refusal
// says the same.
func TestOnlyAParentSortsTheCategories(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		reader func(t *testing.T, env *apitest.Env) *apitest.Client
		want   int
	}{
		{"a parent", func(t *testing.T, env *apitest.Env) *apitest.Client { return env.AsParent(t) }, http.StatusOK},
		{"Fi", func(t *testing.T, env *apitest.Env) *apitest.Client { return env.AsPerson(t, env.Person(t, "Fi").ID) }, http.StatusForbidden},
		{"Wren", func(t *testing.T, env *apitest.Env) *apitest.Client { return env.AsPerson(t, env.Person(t, "Wren").ID) }, http.StatusForbidden},
		{"the wall with nobody signed in", func(t *testing.T, env *apitest.Env) *apitest.Client { return env.AsDevice(t) }, http.StatusForbidden},
		{"a locked wall", lockedWall, http.StatusForbidden},
		{"a reading token", func(t *testing.T, env *apitest.Env) *apitest.Client { return env.AsService(t, "read") }, http.StatusForbidden},
		{"a writing token", func(t *testing.T, env *apitest.Env) *apitest.Client { return env.AsService(t, "write") }, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			this := dates.Of(apitest.Now).MonthStart()
			for back := range 3 {
				c := money.Category{
					Ref: "c-gifts", Month: this.AddMonths(-back), GroupRef: "g", Group: "Family", Name: "Gifts",
					BudgetedMilli: 100_000, BalanceMilli: int64(3-back) * 100_000,
				}
				if err := money.SaveCategory(context.WithoutCancel(t.Context()), env.DB, &c); err != nil {
					t.Fatal(err)
				}
			}
			reader := tc.reader(t, env)
			list := apitest.Do(t, reader, http.MethodGet, "/api/v1/money/categories", nil)
			set := apitest.Do(t, reader, http.MethodPut, "/api/v1/money/categories/c-gifts/kind",
				wire.MoneyCategoryKindInput{Kind: "building"})
			if tc.want == http.StatusOK {
				apitest.WantStatus(t, list, http.StatusOK)
				if got := apitest.Decode[wire.MoneyCategoryKinds](t, list).Categories; len(got) != 1 || !got[0].Quiet {
					t.Fatalf("a parent's list: %+v", got)
				}
				apitest.WantStatus(t, set, http.StatusOK)
				return
			}
			for _, resp := range []*http.Response{list, set} {
				if said := apitest.WantProblem(t, resp, tc.want); said != onlyAParent {
					t.Fatalf("refused with %q", said)
				}
			}
		})
	}
}

// onlyAParent is what the server says to anyone but a parent.
const onlyAParent = "This needs a parent."

// A category that has had money put in it and nothing spent for months
// looks like money that builds up, and a parent is asked: until they say,
// either way. Each row is one category and its months, the latest first.
func TestAQuietCategoryLooksLikeMoneyThatBuildsUp(t *testing.T) {
	t.Parallel()
	this := dates.Of(apitest.Now).MonthStart()
	type month struct{ budgeted, spent, balance int64 }
	put := month{budgeted: 100_000, balance: 100_000}
	cases := []struct {
		name   string
		months []month
		target source.TargetKind
		// chosen is what a parent said, "" for nothing.
		chosen string
		// gap leaves out the month two back.
		gap   bool
		quiet int
		looks bool
	}{
		{name: "put by and not touched", months: []month{put, put, put, put}, quiet: 4, looks: true},
		{name: "put by for exactly three months", months: []month{put, put, put, {spent: 10_000}}, quiet: 3, looks: true},
		{name: "set aside once, three months back", months: []month{{balance: 100_000}, {balance: 100_000}, put}, quiet: 3, looks: true},
		{name: "money back this month", months: []month{{budgeted: 100_000, spent: -5_000, balance: 105_000}, put, put}, quiet: 3, looks: true},
		{name: "spent from two months back", months: []month{put, put, {budgeted: 100_000, spent: 50_000, balance: 50_000}, put}, quiet: 2},
		{name: "spent this month", months: []month{{budgeted: 100_000, spent: 1_000, balance: 99_000}, put, put, put}, quiet: 0},
		{name: "nothing set aside in the quiet months", months: []month{{balance: 300_000}, {balance: 300_000}, {balance: 300_000}}, quiet: 3},
		{name: "nothing left in it", months: []month{{budgeted: 100_000}, put, put}, quiet: 3},
		{name: "a month that was not kept", months: []month{put, put, put, put}, gap: true, quiet: 2},
		{name: "already builds by its target", months: []month{put, put, put}, target: source.TargetBalance, quiet: 3},
		{name: "a parent said it is spending money", months: []month{put, put, put}, chosen: "spending", quiet: 3},
		{name: "a parent said it builds", months: []month{put, put, put}, chosen: "building", quiet: 3},
	}
	env := moduletest.New(t)
	ctx := context.WithoutCancel(t.Context())
	parent := env.AsParent(t)
	for i, tc := range cases {
		ref := "c-" + strconv.Itoa(i)
		for back, m := range tc.months {
			if tc.gap && back == 2 {
				continue
			}
			c := money.Category{
				Ref: ref, Month: this.AddMonths(-back), GroupRef: "g", Group: "Home", Name: tc.name,
				BudgetedMilli: m.budgeted, SpentMilli: m.spent, BalanceMilli: m.balance, TargetKind: tc.target,
			}
			if tc.target != "" {
				c.TargetMilli = 1_000_000
			}
			if err := money.SaveCategory(ctx, env.DB, &c); err != nil {
				t.Fatal(err)
			}
		}
		if tc.chosen != "" {
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/money/categories/"+ref+"/kind",
				wire.MoneyCategoryKindInput{Kind: tc.chosen}), http.StatusOK)
		}
	}
	list := apitest.Decode[wire.MoneyCategoryKinds](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/money/categories", nil))
	got := map[string]wire.MoneyCategoryKind{}
	for _, c := range list.Categories {
		got[c.Name] = c
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, ok := got[tc.name]
			if !ok || c.QuietMonths != tc.quiet || c.Quiet != tc.looks {
				t.Fatalf("%+v, want %d quiet months and quiet %v", c, tc.quiet, tc.looks)
			}
		})
	}
}

// A parent answers the question in one step, either way, with the kind
// they already set: a category that builds is no longer asked about, and
// one a parent keeps as spending money is not asked about again.
func TestAParentAnswersForAQuietCategoryInOneStep(t *testing.T) {
	t.Parallel()
	this := dates.Of(apitest.Now).MonthStart()
	for _, kind := range []string{"building", "spending"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			ctx := context.WithoutCancel(t.Context())
			for back := range 4 {
				c := money.Category{
					Ref: "c-gifts", Month: this.AddMonths(-back), GroupRef: "g", Group: "Family", Name: "Gifts",
					BudgetedMilli: 100_000, BalanceMilli: int64(4-back) * 100_000,
				}
				if err := money.SaveCategory(ctx, env.DB, &c); err != nil {
					t.Fatal(err)
				}
			}
			parent := env.AsParent(t)
			gifts := func(list wire.MoneyCategoryKinds) wire.MoneyCategoryKind {
				t.Helper()
				if len(list.Categories) != 1 {
					t.Fatalf("categories: %+v", list.Categories)
				}
				return list.Categories[0]
			}
			before := gifts(apitest.Decode[wire.MoneyCategoryKinds](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/money/categories", nil)))
			if !before.Quiet || before.Is != "spending" {
				t.Fatalf("before a parent answers: %+v", before)
			}
			resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/money/categories/c-gifts/kind", wire.MoneyCategoryKindInput{Kind: kind})
			apitest.WantStatus(t, resp, http.StatusOK)
			after := gifts(apitest.Decode[wire.MoneyCategoryKinds](t, resp))
			if after.Quiet || after.Is != kind || after.Chosen != kind || after.QuietMonths != 4 {
				t.Fatalf("after a parent says %s: %+v", kind, after)
			}
		})
	}
}
