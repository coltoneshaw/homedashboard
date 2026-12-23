package money_test

import (
	"context"
	"net/http"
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
// to a child does not open it.
func TestTheLedgerIsSentOnlyToWhoMaySeeIt(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		rules  []rule
		reader func(env *apitest.Env) *apitest.Client
		sees   bool
		// blank says the reader is not told the category, which is not theirs.
		blank bool
	}{
		{name: "a parent", reader: func(env *apitest.Env) *apitest.Client { return env.AsParent(t) }, sees: true},
		{name: "the wall", reader: func(env *apitest.Env) *apitest.Client { return env.AsDevice(t) }},
		{name: "a child", reader: func(env *apitest.Env) *apitest.Client { return env.AsPerson(t, env.Person(t, "Fi").ID) }},
		{name: "a token that only reads", reader: func(env *apitest.Env) *apitest.Client { return env.AsService(t, "read") }},
		{
			name:   "a child given the whole budget",
			rules:  []rule{{"money.budget", wire.VisibilityInput{Audience: "everyone"}}},
			reader: func(env *apitest.Env) *apitest.Client { return env.AsPerson(t, env.Person(t, "Fi").ID) },
		},
		{
			name:   "a child given the transactions and bills",
			rules:  []rule{{"money.ledger", wire.VisibilityInput{Audience: "people"}}},
			reader: func(env *apitest.Env) *apitest.Client { return env.AsPerson(t, env.Person(t, "Fi").ID) },
			sees:   true,
			blank:  true,
		},
		{
			name: "a child given the bills and the category",
			rules: []rule{
				{"money.ledger", wire.VisibilityInput{Audience: "people"}},
				{"money.category.c-home", wire.VisibilityInput{Audience: "people"}},
			},
			reader: func(env *apitest.Env) *apitest.Client { return env.AsPerson(t, env.Person(t, "Fi").ID) },
			sees:   true,
		},
		{
			name:   "the wall, given the bills but not the category",
			rules:  []rule{{"money.ledger", wire.VisibilityInput{Audience: "everyone"}}},
			reader: func(env *apitest.Env) *apitest.Client { return env.AsDevice(t) },
			sees:   true,
			blank:  true,
		},
		{
			name: "the wall, given the bills and the category",
			rules: []rule{
				{"money.ledger", wire.VisibilityInput{Audience: "everyone"}},
				{"money.category.c-home", wire.VisibilityInput{Audience: "everyone"}},
			},
			reader: func(env *apitest.Env) *apitest.Client { return env.AsDevice(t) },
			sees:   true,
		},
		{
			name:   "another child, when it was given to one",
			rules:  []rule{{"money.ledger", wire.VisibilityInput{Audience: "people"}}},
			reader: func(env *apitest.Env) *apitest.Client { return env.AsPerson(t, env.Person(t, "Wren").ID) },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			keepLedger(t, env)
			for _, r := range tc.rules {
				if r.in.Audience == "people" {
					r.in.PersonIDs = []int64{env.Person(t, "Fi").ID}
				}
				apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/"+r.thing, r.in), http.StatusOK)
			}
			reader := tc.reader(env)
			coming := apitest.Decode[wire.MoneyComing](t, apitest.Do(t, reader, http.MethodGet, "/api/v1/money/coming", nil))
			review := apitest.Decode[wire.MoneyReview](t, apitest.Do(t, reader, http.MethodGet, "/api/v1/money/review", nil))
			if !tc.sees {
				if len(coming.Items) != 0 || review != (wire.MoneyReview{}) {
					t.Fatalf("sent what it may not see: %+v, %+v", coming, review)
				}
				return
			}
			// The two weeks ahead, soonest first, split once; never the one
			// three weeks out, never an amount.
			if coming.Until != dates.Of(apitest.Now).AddDays(13).String() || len(coming.Items) != 2 ||
				coming.Items[0].Payee != "Work" || !coming.Items[0].IsIncome || coming.Items[0].Every != "every_other_week" ||
				coming.Items[1].Payee != "Rent" || coming.Items[1].IsIncome || coming.Items[1].Category != map[bool]string{false: "Home", true: ""}[tc.blank] {
				t.Fatalf("coming: %+v", coming)
			}
			if review.Unapproved != 1 || review.Uncategorized != 2 || review.App != "YNAB" ||
				review.LinkLabel != "Open in YNAB" || review.Link != "https://app.ynab.com/family/budget" {
				t.Fatalf("review: %+v", review)
			}
		})
	}
	// Nobody signed in is refused outright.
	env := moduletest.New(t)
	for _, path := range []string{"/api/v1/money/coming", "/api/v1/money/review"} {
		apitest.WantStatus(t, apitest.Do(t, env.Anonymous(), http.MethodGet, path, nil), http.StatusUnauthorized)
	}
}
