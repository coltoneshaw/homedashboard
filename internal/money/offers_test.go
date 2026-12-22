package money_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/home/offertest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/money/ynab"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// offers is Money's two offers over a world the test wrote.
type offers struct {
	env             *apitest.Env
	balance, spends home.GoalOffer
	today           dates.Date
}

func newOffers(t *testing.T) offers {
	t.Helper()
	env := moduletest.New(t)
	ctx := context.WithoutCancel(t.Context())
	svc := money.New(env.Modules.Deps().For("money"))
	got := svc.GoalOffers()
	if len(got) != 2 || got[0].Key != "money.balance" || got[1].Key != "money.spending" {
		t.Fatalf("money offers %d, want money.balance and money.spending", len(got))
	}
	local, err := home.LocalNow(ctx, env.Modules.Deps())
	if err != nil {
		t.Fatal(err)
	}
	if err := money.SaveWholeRead(ctx, env.DB, "transactions", ynab.Key, "b1"); err != nil {
		t.Fatal(err)
	}
	return offers{env: env, balance: got[0], spends: got[1], today: local.Today}
}

func (o offers) save(t *testing.T, tx money.Transaction) {
	t.Helper()
	tx.Cleared = source.IsCleared
	if err := money.SaveTransaction(context.WithoutCancel(t.Context()), o.env.DB, &tx); err != nil {
		t.Fatal(err)
	}
}

func values(a home.GoalAnswer) map[string]int64 {
	out := map[string]int64{}
	for _, r := range a.Readings {
		out[r.Ref] = r.Value.Reveal()
	}
	return out
}

// An account's balance is worked back from today's, a debt reads as its
// size, and a closed account is missing and never an error.
func TestTheBalanceOfferHoldsTheContract(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	ctx := context.WithoutCancel(t.Context())
	for _, a := range []money.Account{
		{Ref: "a-save", Name: "Savings", Kind: source.AccountSavings, BalanceMilli: 1_000_000},
		{Ref: "a-card", Name: "Card", Kind: source.AccountCreditCard, BalanceMilli: -300_000},
		{Ref: "a-old", Name: "Old", Kind: source.AccountChecking, Closed: true},
	} {
		if err := money.SaveAccount(ctx, o.env.DB, &a); err != nil {
			t.Fatal(err)
		}
	}
	d := o.today
	// 200,000 went in two days ago; 50,000 more went in today. A split's
	// lines repeat their parent and are not counted.
	o.save(t, money.Transaction{Ref: "t1", AccountRef: "a-save", On: d.AddDays(-2), AmountMilli: 200_000})
	o.save(t, money.Transaction{Ref: "t2", AccountRef: "a-save", On: d, AmountMilli: 50_000})
	o.save(t, money.Transaction{Ref: "t2a", ParentRef: "t2", AccountRef: "a-save", On: d, AmountMilli: 50_000, CategoryRef: "c1"})
	o.save(t, money.Transaction{Ref: "t3", AccountRef: "a-card", On: d.AddDays(-1), AmountMilli: -100_000})

	ask := home.GoalAsk{Picked: home.GoalPicked{"account": {"a-save"}}, People: []int64{0}, From: d.AddDays(-3), To: d}
	offertest.Contract(t, o.balance, ask)
	got, err := o.balance.Read(ctx, ask)
	if err != nil {
		t.Fatal(err)
	}
	v := values(got)
	want := map[string]int64{
		"day:" + d.AddDays(-3).String(): 750_000, "day:" + d.AddDays(-2).String(): 950_000,
		"day:" + d.AddDays(-1).String(): 950_000, "day:" + d.String(): 1_000_000,
	}
	for ref, w := range want {
		if v[ref] != w {
			t.Errorf("%s is %d, want %d", ref, v[ref], w)
		}
	}

	card := home.GoalAsk{Picked: home.GoalPicked{"account": {"a-card"}}, People: []int64{0}, From: d.AddDays(-1), To: d}
	offertest.Contract(t, o.balance, card)
	if got, _ := o.balance.Read(ctx, card); values(got)["day:"+d.String()] != 300_000 || values(got)["day:"+d.AddDays(-1).String()] != 300_000 {
		t.Errorf("a debt reads as its size: %v", values(got))
	}

	// Days after today have no reading; a closed account is missing.
	future := ask
	future.To = d.AddDays(5)
	if got, _ := o.balance.Read(ctx, future); len(got.Readings) != 4 {
		t.Errorf("a range into the future answered %d readings, want 4", len(got.Readings))
	}
	closed := home.GoalAsk{Picked: home.GoalPicked{"account": {"a-old"}}, People: []int64{0}, From: d.AddDays(-1), To: d}
	if got, err := o.balance.Read(ctx, closed); err != nil || got.State.State != home.GoalSourceMissing || len(got.Readings) != 0 {
		t.Errorf("a closed account: %+v, %v", got, err)
	}
	if st, err := o.balance.Check(ctx, closed.Picked); err != nil || st.State != home.GoalSourceMissing {
		t.Errorf("check of a closed account: %+v, %v", st, err)
	}
}

// Choices are what the reader may see, with no amount.
func TestTheBalanceChoicesAreWhatTheReaderMaySee(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	ctx := context.WithoutCancel(t.Context())
	if err := money.SaveAccount(ctx, o.env.DB, &money.Account{Ref: "a1", Name: "Savings", Kind: source.AccountSavings}); err != nil {
		t.Fatal(err)
	}
	// A read with no reader sees nothing of the parents' alone.
	got, err := o.balance.Fields[0].Choices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("a reader with no rights was offered %+v", got)
	}
}

// What went out of the picked categories, by day; a split counts by its
// lines; a refund counts down; a group follows its members.
func TestTheSpendingOfferHoldsTheContract(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	ctx := context.WithoutCancel(t.Context())
	d := o.today
	month := d.MonthStart()
	for _, c := range []money.Category{
		{Ref: "c-food", Month: month, GroupRef: "g1", Group: "Everyday", Name: "Food"},
		{Ref: "c-fun", Month: month, GroupRef: "g1", Group: "Everyday", Name: "Fun"},
		{Ref: "c-rent", Month: month, GroupRef: "g2", Group: "Home", Name: "Rent"},
	} {
		if err := money.SaveCategory(ctx, o.env.DB, &c); err != nil {
			t.Fatal(err)
		}
	}
	o.save(t, money.Transaction{Ref: "t1", AccountRef: "a", On: d, AmountMilli: -40_000, CategoryRef: "c-food"})
	o.save(t, money.Transaction{Ref: "t2", AccountRef: "a", On: d, AmountMilli: -10_000, CategoryRef: "c-food"})
	o.save(t, money.Transaction{Ref: "t3", AccountRef: "a", On: d, AmountMilli: 5_000, CategoryRef: "c-food"})
	o.save(t, money.Transaction{Ref: "t4", AccountRef: "a", On: d, AmountMilli: -999_000, CategoryRef: "c-rent"})
	// A split: its row names no category, its lines do.
	o.save(t, money.Transaction{Ref: "t5", AccountRef: "a", On: d, AmountMilli: -30_000})
	o.save(t, money.Transaction{Ref: "t5a", ParentRef: "t5", AccountRef: "a", On: d, AmountMilli: -20_000, CategoryRef: "c-fun"})
	o.save(t, money.Transaction{Ref: "t5b", ParentRef: "t5", AccountRef: "a", On: d, AmountMilli: -10_000, CategoryRef: "c-rent"})
	o.save(t, money.Transaction{Ref: "t6", AccountRef: "a", On: d.AddDays(-1), AmountMilli: -7_000, CategoryRef: "c-food"})

	cats := home.GoalAsk{Picked: home.GoalPicked{"categories": {"c-food", "c-fun"}}, People: []int64{0}, From: d.AddDays(-1), To: d}
	offertest.Contract(t, o.spends, cats)
	got, err := o.spends.Read(ctx, cats)
	if err != nil {
		t.Fatal(err)
	}
	v := values(got)
	if v["day:"+d.String()] != 65_000 || v["day:"+d.AddDays(-1).String()] != 7_000 || len(v) != 2 {
		t.Errorf("spending by day: %v", v)
	}
	group := home.GoalAsk{Picked: home.GoalPicked{"group": {"g1"}}, People: []int64{0}, From: d.AddDays(-1), To: d}
	offertest.Contract(t, o.spends, group)
	if got, _ := o.spends.Read(ctx, group); values(got)["day:"+d.String()] != 65_000 {
		t.Errorf("a group's spending: %v", values(got))
	}

	// What was picked, and the state it leaves.
	for _, tc := range []struct {
		name    string
		picked  home.GoalPicked
		state   string
		invalid bool
	}{
		{"all there", home.GoalPicked{"categories": {"c-food"}}, home.GoalSourceOK, false},
		{"one gone", home.GoalPicked{"categories": {"c-food", "c-zzz"}}, home.GoalSourcePartial, false},
		{"all gone", home.GoalPicked{"categories": {"c-zzz"}}, home.GoalSourceMissing, false},
		{"group gone", home.GoalPicked{"group": {"g-zzz"}}, home.GoalSourceMissing, false},
		{"neither", home.GoalPicked{}, "", true},
		{"both", home.GoalPicked{"categories": {"c-food"}, "group": {"g1"}}, "", true},
	} {
		st, err := o.spends.Check(ctx, tc.picked)
		if tc.invalid != (err != nil) || st.State != tc.state {
			t.Errorf("%s: state %q, error %v", tc.name, st.State, err)
		}
	}
	if st, _ := o.spends.Check(ctx, home.GoalPicked{"categories": {"c-food", "c-zzz"}}); st.Detail != "1 of 2 categories is no longer in the budget." {
		t.Errorf("the sentence: %q", st.Detail)
	}
	_ = quantity.Whole
}

// Until the ledger has been read whole, a goal cannot be made.
func TestNoGoalIsMadeBeforeTheBudgetIsRead(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	svc := money.New(env.Modules.Deps().For("money"))
	for _, offer := range svc.GoalOffers() {
		picked := home.GoalPicked{"account": {"a"}, "categories": {"c"}}
		if _, err := offer.Check(t.Context(), picked); err == nil {
			t.Errorf("%s: a goal can be made before the budget is read", offer.Key)
		}
	}
}

// Both offers read real amounts, so both lock their audience to parents:
// no goal made from them may be shown to a child or the wall
// (docs/money/README.md, sections 1 and 8).
func TestBothOffersLockTheirAudienceToParents(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	for _, offer := range []home.GoalOffer{o.balance, o.spends} {
		if !offer.AudienceLocked || offer.Audience != home.GoalAudienceParents {
			t.Errorf("%s: audience %q locked %v, want parents and locked", offer.Key, offer.Audience, offer.AudienceLocked)
		}
		if err := home.ValidGoalOffer(offer); err != nil {
			t.Errorf("%s: %v", offer.Key, err)
		}
	}
}

// Every kind of account the budget app lists is owed or held, and an unknown
// kind is held.
func TestWhichAccountsAreOwed(t *testing.T) {
	t.Parallel()
	for kind, want := range map[source.AccountKind]bool{
		source.AccountChecking: false, source.AccountSavings: false, source.AccountCash: false,
		source.AccountInvestment: false, source.AccountOtherAsset: false, "something_new": false,
		source.AccountCreditCard: true, source.AccountLineOfCredit: true, source.AccountMortgage: true,
		source.AccountLoan: true, source.AccountOtherLiability: true,
	} {
		if got := money.IsOwed(kind); got != want {
			t.Errorf("%s owed is %v, want %v", kind, got, want)
		}
	}
}

// No reading, state sentence or choice carries a payee, memo or name.
func TestAReadingCarriesNoNames(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	ctx := context.WithoutCancel(t.Context())
	if err := money.SaveAccount(ctx, o.env.DB, &money.Account{Ref: "a1", Name: "Zebra Account", Kind: source.AccountSavings, BalanceMilli: 500_000}); err != nil {
		t.Fatal(err)
	}
	o.save(t, money.Transaction{
		Ref: "t1", AccountRef: "a1", On: o.today, AmountMilli: 10_000, CategoryRef: "c1",
		PayeeName: "Quokka Payee", Memo: "Narwhal memo", CategoryName: "Yak Category",
	})
	ask := home.GoalAsk{Picked: home.GoalPicked{"account": {"a1"}}, People: []int64{0}, From: o.today.AddDays(-2), To: o.today}
	got, err := o.balance.Read(ctx, ask)
	if err != nil || len(got.Readings) == 0 {
		t.Fatalf("read: %+v, %v", got, err)
	}
	text := got.State.Detail
	for _, r := range got.Readings {
		text += r.Ref
		if r.Detail != nil {
			t.Errorf("a reading carries detail: %+v", r)
		}
	}
	for _, name := range []string{"Zebra", "Quokka", "Narwhal", "Yak"} {
		if strings.Contains(text, name) {
			t.Errorf("a reading carries %q", name)
		}
	}
}

// A kid is offered no account until a parent shows them one, then exactly
// that one; a parent is offered every open account. No choice holds a figure.
func TestOfferChoicesAreOnlyWhatTheReaderSees(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	base := context.WithoutCancel(t.Context())
	for _, a := range []money.Account{
		{Ref: "a-one", Name: "One", Kind: source.AccountSavings, BalanceMilli: 123_456},
		{Ref: "a-two", Name: "Two", Kind: source.AccountChecking, BalanceMilli: 654_321},
	} {
		if err := money.SaveAccount(base, o.env.DB, &a); err != nil {
			t.Fatal(err)
		}
	}
	choices := func(id auth.Identity) []home.GoalChoice {
		t.Helper()
		got, err := o.balance.Fields[0].Choices(auth.With(base, id))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	kid := auth.Identity{Principal: auth.Principal{
		Kind: auth.KindPIN, Role: auth.RoleKid, PersonID: o.env.Person(t, "Philip").ID,
	}}
	parent := auth.Identity{Principal: auth.Principal{Kind: auth.KindPIN, Role: auth.RoleParent}}
	if got := choices(parent); len(got) != 2 {
		t.Errorf("a parent was offered %d accounts, want 2", len(got))
	}
	if got := choices(kid); len(got) != 0 {
		t.Errorf("a kid was offered %+v before being shown any", got)
	}
	in := wire.VisibilityInput{Audience: "people", PersonIDs: []int64{kid.Principal.PersonID}}
	apitest.WantStatus(t, apitest.Do(t, o.env.AsParent(t), http.MethodPut, "/api/v1/visibility/money.account.a-one", in), http.StatusOK)
	got := choices(kid)
	if len(got) != 1 || got[0].Value != "a-one" {
		t.Fatalf("a kid shown one account was offered %+v", got)
	}
	for _, c := range got {
		if strings.ContainsAny(c.Value+c.Label+c.Group, "0123456789") && c.Value != "a-one" {
			t.Errorf("a choice holds a figure: %+v", c)
		}
	}
}
