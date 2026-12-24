package money_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// keepBudget writes a small budget: three limits in Everyday (one a fund
// saved up over many months), last month's Eating out, Fi's pocket money
// in Kids, and a pot.
func keepBudget(t *testing.T, env *apitest.Env) {
	t.Helper()
	ctx := context.WithoutCancel(t.Context())
	this := dates.Of(apitest.Now).MonthStart()
	for _, c := range []money.Category{
		{Ref: "c-groceries", Month: this, GroupRef: "g-everyday", Group: "Everyday", Name: "Groceries", BudgetedMilli: 800_000, SpentMilli: 412_340, BalanceMilli: 387_660},
		{Ref: "c-eating", Month: this, GroupRef: "g-everyday", Group: "Everyday", Name: "Eating out", BudgetedMilli: 200_000, SpentMilli: 263_000, BalanceMilli: -63_000},
		{Ref: "c-eating", Month: this.AddMonths(-1), GroupRef: "g-everyday", Group: "Everyday", Name: "Eating out", BudgetedMilli: 200_000, SpentMilli: 150_000, BalanceMilli: 50_000},
		// Saved up over many months and not spent yet: only this month's 50,000 counts.
		{Ref: "c-fund", Month: this, GroupRef: "g-everyday", Group: "Everyday", Name: "Christmas", BudgetedMilli: 50_000, BalanceMilli: 1_500_000},
		{Ref: "c-pocket", Month: this, GroupRef: "g-kids", Group: "Kids", Name: "Fi's pocket money", BudgetedMilli: 40_000, SpentMilli: 10_000, BalanceMilli: 30_000},
		{Ref: "c-camp", Month: this, GroupRef: "g-saving", Group: "Saving", Name: "Summer camp", TargetKind: source.TargetBalance, TargetMilli: 2_000_000, TargetPercent: 42},
	} {
		if err := money.SaveCategory(ctx, env.DB, &c); err != nil {
			t.Fatal(err)
		}
	}
}

// A visibility rule a case sets before it reads.
type rule struct {
	thing string
	in    wire.VisibilityInput
}

// Groups and the whole budget are added up from the limits the reader is
// sent and nothing else: a child given one category learns nothing of the
// rest of its group or of the budget.
func TestGroupsAddUpOnlyWhatTheReaderSees(t *testing.T) {
	t.Parallel()
	type group struct {
		id      string
		percent int
		months  int
	}
	for _, tc := range []struct {
		name   string
		rules  []rule
		reader func(env *apitest.Env) *apitest.Client
		groups []group
		total  *group
	}{
		{
			name:   "a parent, everything",
			reader: func(env *apitest.Env) *apitest.Client { return env.AsParent(t) },
			// Everyday: 675,340 spent, and 324,660 left plus the fund's 50,000
			// set aside this month (not its 1,500,000); last month only Eating
			// out, 75%.
			groups: []group{{"money.group.g-everyday", 64, 2}, {"money.group.g-kids", 25, 1}},
			total:  &group{"money.budget", 63, 2},
		},
		{
			name:   "the wall, nothing given",
			reader: func(env *apitest.Env) *apitest.Client { return env.AsDevice(t) },
		},
		{
			name:   "a child given his own category",
			rules:  []rule{{"money.category.c-pocket", wire.VisibilityInput{Audience: "people"}}},
			reader: func(env *apitest.Env) *apitest.Client { return env.AsPerson(t, env.Person(t, "Fi").ID) },
			// The group is still the parents', so it has no row; the whole
			// is over what the child may see.
			total: &group{"money.budget", 25, 1},
		},
		{
			name: "a child given his own category and its group",
			rules: []rule{
				{"money.category.c-pocket", wire.VisibilityInput{Audience: "people"}},
				{"money.group.g-kids", wire.VisibilityInput{Audience: "people"}},
			},
			reader: func(env *apitest.Env) *apitest.Client { return env.AsPerson(t, env.Person(t, "Fi").ID) },
			// The group and the whole are over what the child may see.
			groups: []group{{"money.group.g-kids", 25, 1}},
			total:  &group{"money.budget", 25, 1},
		},
		{
			name: "the wall, a group given but one category in it held back",
			rules: []rule{
				{"money.group.g-everyday", wire.VisibilityInput{Audience: "everyone"}},
				{"money.category.c-eating", wire.VisibilityInput{Audience: "parents"}},
			},
			reader: func(env *apitest.Env) *apitest.Client { return env.AsDevice(t) },
			// Groceries and the fund: 412,340 of 850,000.
			groups: []group{{"money.group.g-everyday", 49, 1}},
			total:  &group{"money.budget", 49, 1},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			keepBudget(t, env)
			for _, r := range tc.rules {
				if r.in.Audience == "people" {
					r.in.PersonIDs = []int64{env.Person(t, "Fi").ID}
				}
				apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/"+r.thing, r.in), http.StatusOK)
			}
			got := apitest.Decode[wire.MoneyBudget](t, apitest.Do(t, tc.reader(env), http.MethodGet, "/api/v1/money/budget", nil))
			if len(got.Groups) != len(tc.groups) {
				t.Fatalf("groups %+v, want %+v", got.Groups, tc.groups)
			}
			for i, want := range tc.groups {
				if g := got.Groups[i]; g.ID != want.id || g.Percent != want.percent || len(g.Months) != want.months {
					t.Errorf("group %d is %+v, want %+v", i, g, want)
				}
			}
			switch {
			case tc.total == nil && got.Total != nil:
				t.Errorf("a total was sent: %+v", got.Total)
			case tc.total != nil && (got.Total == nil || got.Total.ID != tc.total.id || got.Total.Percent != tc.total.percent ||
				len(got.Total.Months) != tc.total.months):
				t.Errorf("total %+v, want %+v", got.Total, tc.total)
			}
		})
	}
}

// keepLedger writes an account on the budget and one off it, transactions
// that wait for a parent and ones that do not, and what is scheduled.
func keepLedger(t *testing.T, env *apitest.Env) {
	t.Helper()
	ctx := context.WithoutCancel(t.Context())
	today := dates.Of(apitest.Now)
	for _, a := range []money.Account{
		{Ref: "a-check", Name: "Checking", Kind: source.AccountChecking, OnBudget: true},
		{Ref: "a-house", Name: "House", Kind: source.AccountMortgage},
	} {
		if err := money.SaveAccount(ctx, env.DB, &a); err != nil {
			t.Fatal(err)
		}
	}
	for _, tr := range []money.Transaction{
		// Waits for approval, and has a category.
		{Ref: "t-cafe", AccountRef: "a-check", On: today, AmountMilli: -4500, PayeeName: "Cafe", CategoryRef: "c-eating", Cleared: source.Uncleared},
		// Approved, no category: counts once.
		{Ref: "t-new", AccountRef: "a-check", On: today, AmountMilli: -900, PayeeName: "Shop", Cleared: source.IsCleared, Approved: true},
		// A transfer needs no category.
		{Ref: "t-move", AccountRef: "a-check", On: today, AmountMilli: -100, PayeeName: "Transfer", TransferAccountRef: "a-house", Cleared: source.IsCleared, Approved: true},
		// Off the budget: no category is right.
		{Ref: "t-house", AccountRef: "a-house", On: today, AmountMilli: 100, PayeeName: "Transfer", Cleared: source.IsCleared, Approved: true},
		// A split with no category of its own: its lines count, one has none.
		{Ref: "t-split", AccountRef: "a-check", On: today, AmountMilli: -3000, PayeeName: "Market", Cleared: source.IsCleared, Approved: true},
		{Ref: "t-split-1", ParentRef: "t-split", AccountRef: "a-check", On: today, AmountMilli: -2000, PayeeName: "Market", CategoryRef: "c-groceries", Cleared: source.IsCleared, Approved: true},
		{Ref: "t-split-2", ParentRef: "t-split", AccountRef: "a-check", On: today, AmountMilli: -1000, PayeeName: "Market", Cleared: source.IsCleared, Approved: true},
	} {
		if err := money.SaveTransaction(ctx, env.DB, &tr); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range []money.Scheduled{
		{Ref: "s-rent", AccountRef: "a-check", FirstOn: today, NextOn: today.AddDays(3), Every: source.FrequencyMonthly, AmountMilli: -1_500_000, PayeeName: "Rent", CategoryRef: "c-home", CategoryName: "Home"},
		{Ref: "s-pay", AccountRef: "a-check", FirstOn: today, NextOn: today.AddDays(1), Every: source.FrequencyEveryOtherWeek, AmountMilli: 3_000_000, PayeeName: "Work"},
		{Ref: "s-pay-line", ParentRef: "s-pay", AccountRef: "a-check", FirstOn: today, NextOn: today.AddDays(1), Every: source.FrequencyEveryOtherWeek, AmountMilli: 3_000_000, PayeeName: "Work"},
		{Ref: "s-later", AccountRef: "a-check", FirstOn: today, NextOn: today.AddDays(20), Every: source.FrequencyYearly, AmountMilli: -50_000, PayeeName: "Insurance"},
	} {
		if err := money.SaveScheduled(ctx, env.DB, &s); err != nil {
			t.Fatal(err)
		}
	}
	if err := money.SaveRead(ctx, env.DB, "transactions", "ynab", "family"); err != nil {
		t.Fatal(err)
	}
}

// What is coming and what waits for a parent are the thing "Transactions
// and bills": the parents' until one of them gives it, and a category given
// to a child does not open it. Every reader is a row under each rule, in a
// world of its own. A reader who may not see it is sent no items and no
// counts at all, and told there is more for the parents, so a screen never
// says nothing is coming when it is only not theirs to see.
func TestTheLedgerIsSentOnlyToWhoMaySeeIt(t *testing.T) {
	t.Parallel()
	readers := []string{"a parent", "Fi", "Wren", "the wall", "a locked wall", "a reading token", "a writing token"}
	for _, tc := range []struct {
		name  string
		rules []rule
		// sees are the readers sent the ledger.
		sees []string
		// named are the readers also told the category of what is
		// scheduled; the rest are sent it blank.
		named []string
	}{
		{name: "no rule", sees: []string{"a parent"}, named: []string{"a parent"}},
		{
			name:  "the whole budget for everyone",
			rules: []rule{{"money.budget", wire.VisibilityInput{Audience: "everyone"}}},
			sees:  []string{"a parent"}, named: []string{"a parent"},
		},
		{
			name:  "the ledger for Fi",
			rules: []rule{{"money.ledger", wire.VisibilityInput{Audience: "people"}}},
			sees:  []string{"a parent", "Fi"}, named: []string{"a parent"},
		},
		{
			name: "the ledger and the category for Fi",
			rules: []rule{
				{"money.ledger", wire.VisibilityInput{Audience: "people"}},
				{"money.category.c-home", wire.VisibilityInput{Audience: "people"}},
			},
			sees: []string{"a parent", "Fi"}, named: []string{"a parent", "Fi"},
		},
		{
			name:  "the ledger for everyone",
			rules: []rule{{"money.ledger", wire.VisibilityInput{Audience: "everyone"}}},
			sees:  readers, named: []string{"a parent"},
		},
		{
			name: "the ledger and the category for everyone",
			rules: []rule{
				{"money.ledger", wire.VisibilityInput{Audience: "everyone"}},
				{"money.category.c-home", wire.VisibilityInput{Audience: "everyone"}},
			},
			sees: readers, named: readers,
		},
		{
			name:  "the ledger for the parents",
			rules: []rule{{"money.ledger", wire.VisibilityInput{Audience: "parents"}}},
			sees:  []string{"a parent"}, named: []string{"a parent"},
		},
	} {
		for _, reader := range readers {
			t.Run(tc.name+", "+reader, func(t *testing.T) {
				t.Parallel()
				env := moduletest.New(t)
				keepLedger(t, env)
				for _, r := range tc.rules {
					if r.in.Audience == "people" {
						r.in.PersonIDs = []int64{env.Person(t, "Fi").ID}
					}
					apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/"+r.thing, r.in), http.StatusOK)
				}
				c := readerOf(t, env, reader)
				comingRaw, coming := decodeRaw[wire.MoneyComing](t, apitest.Do(t, c, http.MethodGet, "/api/v1/money/coming", nil))
				reviewRaw, review := decodeRaw[wire.MoneyReview](t, apitest.Do(t, c, http.MethodGet, "/api/v1/money/review", nil))
				if !slices.Contains(tc.sees, reader) {
					if strings.Contains(comingRaw, `"items"`) || !coming.IsMoreForParents || coming.Until == "" {
						t.Fatalf("coming, for a reader who may not see it: %s", comingRaw)
					}
					if review != (wire.MoneyReview{IsMoreForParents: true}) || strings.Contains(reviewRaw, `"unapproved"`) {
						t.Fatalf("review, for a reader who may not see it: %s", reviewRaw)
					}
					return
				}
				named := slices.Contains(tc.named, reader)
				// The two weeks ahead, soonest first, split once; never the
				// one three weeks out, never an amount. A category kept back
				// is more for the parents.
				if coming.Items == nil || coming.Until != dates.Of(apitest.Now).AddDays(13).String() || len(*coming.Items) != 2 ||
					coming.IsMoreForParents == named {
					t.Fatalf("coming: %s", comingRaw)
				}
				items := *coming.Items
				if items[0].Payee != "Work" || !items[0].IsIncome || items[0].Every != "every_other_week" || items[0].Category != "" ||
					items[1].Payee != "Rent" || items[1].IsIncome || items[1].Category != map[bool]string{true: "Home", false: ""}[named] {
					t.Fatalf("coming: %s", comingRaw)
				}
				if review.Unapproved == nil || *review.Unapproved != 1 || review.Uncategorized == nil || *review.Uncategorized != 2 ||
					review.App != "YNAB" || review.LinkLabel != "Open in YNAB" || review.Link != "https://app.ynab.com/family/budget" ||
					review.IsMoreForParents {
					t.Fatalf("review: %s", reviewRaw)
				}
				// What waits is named, with why; its amount, like what is
				// coming, goes to a parent alone.
				if review.Items == nil || len(*review.Items) == 0 {
					t.Fatalf("review has no items: %s", reviewRaw)
				}
				for _, item := range *review.Items {
					if item.Payee == "" || item.On == "" || (item.Reason != "uncategorized" && item.Reason != "unapproved") {
						t.Fatalf("a waiting item: %+v", item)
					}
				}
				isParent := reader == "a parent"
				if strings.Contains(reviewRaw, `"amountCents"`) != isParent || strings.Contains(comingRaw, `"amountCents"`) != isParent {
					t.Fatalf("amounts for %s: %s, %s", reader, comingRaw, reviewRaw)
				}
			})
		}
	}
	// Nobody signed in is refused outright.
	env := moduletest.New(t)
	for _, path := range []string{"/api/v1/money/coming", "/api/v1/money/review"} {
		apitest.WantStatus(t, apitest.Do(t, env.Anonymous(), http.MethodGet, path, nil), http.StatusUnauthorized)
	}
}

// Whoever may see the ledger, the wall is sent it only when a kid is, and a
// kid only when a parent is.
func TestTheLedgerGoesWallWithinKidWithinParent(t *testing.T) {
	t.Parallel()
	for _, audience := range []string{"none", "parents", "people", "everyone"} {
		t.Run(audience, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			keepLedger(t, env)
			if audience != "none" {
				in := wire.VisibilityInput{Audience: audience}
				if audience == "people" {
					in.PersonIDs = []int64{env.Person(t, "Fi").ID}
				}
				apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/money.ledger", in), http.StatusOK)
			}
			has := func(reader string) bool {
				c := readerOf(t, env, reader)
				coming := apitest.Decode[wire.MoneyComing](t, apitest.Do(t, c, http.MethodGet, "/api/v1/money/coming", nil))
				review := apitest.Decode[wire.MoneyReview](t, apitest.Do(t, c, http.MethodGet, "/api/v1/money/review", nil))
				if (coming.Items != nil) != (review.Unapproved != nil) {
					t.Fatalf("%s is sent one half of the ledger: %+v, %+v", reader, coming, review)
				}
				return coming.Items != nil
			}
			wall, kid, parent := has("the wall"), has("Fi"), has("a parent")
			if (wall && !kid) || (kid && !parent) || !parent {
				t.Fatalf("wall %v, kid %v, parent %v", wall, kid, parent)
			}
		})
	}
}

// The budget tells a reader when a category was left out for them, so an
// empty or short list is not taken for the whole budget; a budget with
// nothing in it says nothing is kept back. Every reader is a row under
// each rule, in a world of its own.
func TestTheBudgetSaysWhenThereIsMoreForTheParents(t *testing.T) {
	t.Parallel()
	readers := []string{"a parent", "Fi", "Wren", "the wall", "a locked wall", "a reading token", "a writing token"}
	for _, tc := range []struct {
		name  string
		empty bool
		rules []rule
		// more are the readers told there is more; count is how many
		// categories each reader is sent, by reader (the five that have
		// something to show this month).
		more  []string
		count map[string]int
	}{
		{name: "nothing in the budget", empty: true, count: map[string]int{}},
		{
			name: "no rule", more: readers[1:],
			count: map[string]int{"a parent": 5},
		},
		{
			name:  "Fi's pocket money for Fi",
			rules: []rule{{"money.category.c-pocket", wire.VisibilityInput{Audience: "people"}}},
			more:  readers[1:], count: map[string]int{"a parent": 5, "Fi": 1},
		},
		{
			name:  "the whole budget for everyone",
			rules: []rule{{"money.budget", wire.VisibilityInput{Audience: "everyone"}}},
			count: map[string]int{"a parent": 5, "Fi": 5, "Wren": 5, "the wall": 5, "a locked wall": 5, "a reading token": 5, "a writing token": 5},
		},
	} {
		for _, reader := range readers {
			t.Run(tc.name+", "+reader, func(t *testing.T) {
				t.Parallel()
				env := moduletest.New(t)
				if !tc.empty {
					keepBudget(t, env)
				}
				for _, r := range tc.rules {
					if r.in.Audience == "people" {
						r.in.PersonIDs = []int64{env.Person(t, "Fi").ID}
					}
					apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/"+r.thing, r.in), http.StatusOK)
				}
				raw, got := decodeRaw[wire.MoneyBudget](t, apitest.Do(t, readerOf(t, env, reader), http.MethodGet, "/api/v1/money/budget", nil))
				if got.IsMoreForParents != slices.Contains(tc.more, reader) || len(got.Categories) != tc.count[reader] {
					t.Fatalf("%s: %s", reader, raw)
				}
			})
		}
	}
}
