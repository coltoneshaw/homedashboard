package money_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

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

// The balance offer holds the contract (P8.3 adds the spending offer to
// this test). An account's balance is worked back from today's, a debt reads as its
// size, and a closed account is missing and never an error.
func TestMoneyOffersHoldTheContract(t *testing.T) {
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

// Both offers read real amounts, so both are for parents only and lock a
// goal made from them to parents: no read or goal of theirs may reach a
// child or the wall (docs/money/README.md, sections 1 and 8).
func TestBothOffersAreForParentsOnly(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	for _, offer := range []home.GoalOffer{o.balance, o.spends} {
		if !offer.ParentsOnly || offer.Goal != home.OutputGoalLocked {
			t.Errorf("%s: parents only %v, goal %q, want parents only and locked", offer.Key, offer.ParentsOnly, offer.Goal)
		}
		if err := home.ValidGoalOffer(offer); err != nil {
			t.Errorf("%s: %v", offer.Key, err)
		}
	}
}

// Every kind of account the budget app lists is owed or held, and an unknown
// kind is held: an owed balance reads as its size, so a debt falls toward a
// target of zero, by kind and never by today's sign.
func TestWhichAccountsAreOwed(t *testing.T) {
	t.Parallel()
	for kind, want := range map[source.AccountKind]bool{
		source.AccountChecking: false, source.AccountSavings: false, source.AccountCash: false,
		source.AccountInvestment: false, source.AccountOtherAsset: false, "something_new": false,
		source.AccountCreditCard: true, source.AccountLineOfCredit: true, source.AccountMortgage: true,
		source.AccountLoan: true, source.AccountOtherLiability: true,
	} {
		if got := kind.IsOwed(); got != want {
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
		Kind: auth.KindPIN, Role: auth.RoleKid, PersonID: o.env.Person(t, "Fi").ID,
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

// Every account a parent reads carries its ref: the value the balance offer's
// account choice carries for it, never shared by two, and kept when the
// budget renames the account.
func TestAnAccountCarriesTheRefItsChoiceCarries(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	base := context.WithoutCancel(t.Context())
	save := func(a money.Account) {
		t.Helper()
		if err := money.SaveAccount(base, o.env.DB, &a); err != nil {
			t.Fatal(err)
		}
	}
	save(money.Account{Ref: "a-one", Name: "One", Kind: source.AccountSavings})
	save(money.Account{Ref: "a-two", Name: "Two", Kind: source.AccountChecking})
	save(money.Account{Ref: "a-three", Name: "One", Kind: source.AccountCash})
	read := func() map[string]string {
		t.Helper()
		got := apitest.Decode[wire.MoneyAccounts](t, apitest.Do(t, o.env.AsParent(t), http.MethodGet, "/api/v1/money/accounts", nil))
		names := map[string]string{}
		for _, a := range got.Accounts {
			if _, twice := names[a.Ref]; twice || a.Ref == "" {
				t.Fatalf("an account's ref is empty or shared: %+v", got.Accounts)
			}
			names[a.Ref] = a.Name
		}
		return names
	}
	names := read()
	parent := auth.Identity{Principal: auth.Principal{Kind: auth.KindPIN, Role: auth.RoleParent}}
	choices, err := o.balance.Fields[0].Choices(auth.With(base, parent))
	if err != nil {
		t.Fatal(err)
	}
	if len(choices) != len(names) || len(names) != 3 {
		t.Fatalf("accounts %v, choices %+v", names, choices)
	}
	for _, c := range choices {
		if names[c.Value] != c.Label {
			t.Errorf("choice %+v is not the account read as %v", c, names)
		}
	}
	save(money.Account{Ref: "a-two", Name: "Bills", Kind: source.AccountChecking})
	if got := read(); got["a-two"] != "Bills" || len(got) != 3 {
		t.Fatalf("after a rename: %v", got)
	}
}

// A balance is today's less what came after each day, over a table of worlds.
func TestABalanceIsWorkedBackFromTransactions(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	ctx := context.WithoutCancel(t.Context())
	d := o.today
	for _, a := range []money.Account{
		{Ref: "a-flat", Name: "Flat", Kind: source.AccountSavings, BalanceMilli: 400_000},
		{Ref: "a-split", Name: "Split", Kind: source.AccountChecking, BalanceMilli: 900_000},
		{Ref: "a-card", Name: "Card", Kind: source.AccountCreditCard, BalanceMilli: -300_000},
		{Ref: "a-credit", Name: "Credit", Kind: source.AccountCreditCard, BalanceMilli: 50_000},
		{Ref: "a-edit", Name: "Edit", Kind: source.AccountChecking, BalanceMilli: 1_000_000},
		{Ref: "a-shut", Name: "Shut", Kind: source.AccountChecking, Closed: true},
	} {
		if err := money.SaveAccount(ctx, o.env.DB, &a); err != nil {
			t.Fatal(err)
		}
	}
	// A split counts once: its own row, not its lines.
	o.save(t, money.Transaction{Ref: "s1", AccountRef: "a-split", On: d, AmountMilli: 100_000})
	o.save(t, money.Transaction{Ref: "s1a", ParentRef: "s1", AccountRef: "a-split", On: d, AmountMilli: 60_000, CategoryRef: "c1"})
	o.save(t, money.Transaction{Ref: "s1b", ParentRef: "s1", AccountRef: "a-split", On: d, AmountMilli: 40_000, CategoryRef: "c2"})
	// A card paid down: it was owed 500, 300 now.
	o.save(t, money.Transaction{Ref: "p1", AccountRef: "a-card", On: d.AddDays(-1), AmountMilli: 200_000})
	// A row from before the kept year changes nothing asked for.
	o.save(t, money.Transaction{Ref: "old", AccountRef: "a-flat", On: d.AddDays(-800), AmountMilli: 77_000})
	o.save(t, money.Transaction{Ref: "e1", AccountRef: "a-edit", On: d.AddDays(-1), AmountMilli: 100_000})

	read := func(ref string, from, to dates.Date) home.GoalAnswer {
		t.Helper()
		ask := home.GoalAsk{Picked: home.GoalPicked{"account": {ref}}, People: []int64{0}, From: from, To: to}
		got, err := o.balance.Read(ctx, ask)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	day := func(n int) string { return "day:" + d.AddDays(n).String() }
	for _, tc := range []struct {
		name string
		ref  string
		want map[string]int64
	}{
		{"a split counts once", "a-split", map[string]int64{day(-1): 800_000, day(0): 900_000}},
		{"no transactions is flat", "a-flat", map[string]int64{day(-2): 400_000, day(-1): 400_000, day(0): 400_000}},
		{"an owed account falls as it is paid", "a-card", map[string]int64{day(-2): 500_000, day(-1): 300_000, day(0): 300_000}},
		{"an owed account in credit is below zero", "a-credit", map[string]int64{day(-1): -50_000, day(0): -50_000}},
	} {
		from := d.AddDays(-len(tc.want) + 1)
		got := read(tc.ref, from, d)
		if v := values(got); len(v) != len(tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, v, tc.want)
		} else {
			for ref, w := range tc.want {
				if v[ref] != w {
					t.Errorf("%s: %s is %d, want %d", tc.name, ref, v[ref], w)
				}
			}
		}
	}

	// A corrected transaction changes every day from its date on and adds no ref.
	before := read("a-edit", d.AddDays(-2), d)
	o.save(t, money.Transaction{Ref: "e1", AccountRef: "a-edit", On: d.AddDays(-1), AmountMilli: 250_000})
	after := read("a-edit", d.AddDays(-2), d)
	b, a := values(before), values(after)
	if len(a) != len(b) {
		t.Errorf("a correction changed the refs: %v then %v", b, a)
	}
	if a[day(-2)] != 750_000 || a[day(-1)] != 1_000_000 || a[day(0)] != 1_000_000 || b[day(-2)] != 900_000 {
		t.Errorf("a corrected transaction: %v then %v", b, a)
	}

	// A day before keptSince gives nothing; the range starts where it is kept.
	kept, err := o.balance.Since(ctx, home.GoalPicked{"account": {"a-flat"}})
	if err != nil {
		t.Fatal(err)
	}
	got := read("a-flat", kept.AddDays(-2), d)
	if len(got.Readings) == 0 || got.Readings[0].On != kept {
		t.Errorf("first reading %+v, want %s", got.Readings, kept)
	}
	for _, r := range got.Readings {
		if r.On.Before(kept) {
			t.Errorf("a reading before keptSince: %s", r.On)
		}
	}
	if early := read("a-flat", kept.AddDays(-30), kept.AddDays(-10)); len(early.Readings) != 0 {
		t.Errorf("days before keptSince gave %d readings", len(early.Readings))
	}

	// A closed account and a deleted one are missing, with no readings.
	for _, ref := range []string{"a-shut", "a-deleted"} {
		if got := read(ref, d.AddDays(-1), d); got.State.State != home.GoalSourceMissing || len(got.Readings) != 0 {
			t.Errorf("%s: %+v", ref, got)
		}
	}
}

// The check says Invalid to a pick that is not one account, and refuses
// before the budget has been read whole.
func TestTheBalanceCheckInvalidAndRefused(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	ctx := context.WithoutCancel(t.Context())
	if err := money.SaveAccount(ctx, o.env.DB, &money.Account{Ref: "a1", Name: "One", Kind: source.AccountSavings}); err != nil {
		t.Fatal(err)
	}
	for name, picked := range map[string]home.GoalPicked{
		"none": {}, "two": {"account": {"a1", "a2"}},
	} {
		_, err := o.balance.Check(ctx, picked)
		var he huma.StatusError
		if !errors.As(err, &he) || he.GetStatus() != http.StatusUnprocessableEntity {
			t.Errorf("%s: %v, want an invalid error", name, err)
		}
	}
	// A budget never read whole: refused, not invalid.
	fresh := moduletest.New(t)
	offer := money.New(fresh.Modules.Deps().For("money")).GoalOffers()[0]
	_, err := offer.Check(ctx, home.GoalPicked{"account": {"a1"}})
	var refused home.Refused
	if !errors.As(err, &refused) {
		t.Errorf("an unread budget: %v, want a refusal", err)
	}
}

// The balance reads for a tile as it stands: a debt as its size, stale while
// the budget app is not answering, and nothing for an account that is closed.
// Who may ask is the platform's rule on ParentsOnly (kit.MayRead).
func TestTheBalanceReadsForATile(t *testing.T) {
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
	if o.balance.Now == nil || !o.balance.ParentsOnly {
		t.Fatalf("the balance needs Now and parents only: now %v, parents only %v", o.balance.Now != nil, o.balance.ParentsOnly)
	}
	ask := func(ref string) home.NowAsk { return home.NowAsk{Picked: home.GoalPicked{"account": {ref}}} }
	cases := []struct {
		name     string
		ref      string
		fail     string
		label    string
		value    int64
		standing string
		refused  bool
	}{
		{name: "savings", ref: "a-save", label: "Savings", value: 1_000_000, standing: home.NowOK},
		{name: "a debt is its size", ref: "a-card", label: "Card", value: 300_000, standing: home.NowOK},
		{name: "the budget app not answering", ref: "a-save", fail: "down", label: "Savings", value: 1_000_000, standing: home.NowStale},
		{name: "a closed account", ref: "a-old", refused: true},
	}
	for _, c := range cases {
		if c.fail != "" {
			if _, err := o.env.DB.IntegrationChecked(ctx, ynab.Key, c.fail, "unreachable", ""); err != nil {
				t.Fatal(err)
			}
		}
		got, err := o.balance.Now(ctx, ask(c.ref))
		if c.refused {
			if err == nil {
				t.Errorf("%s: answered %+v", c.name, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got.Name != c.label || got.Value.Reveal() != c.value || got.Standing != c.standing || got.AsOf.IsZero() {
			t.Errorf("%s: %+v, want %s %d %s", c.name, got, c.label, c.value, c.standing)
		}
	}
}

// A goal's numbers are as of the same moment a tile's stale balance is:
// current while the budget app answers, and its last answer while it does
// not, from the app by its own name.
func TestAGoalReadIsAsOfWhatATileSays(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	ctx := context.WithoutCancel(t.Context())
	a := money.Account{Ref: "a-save", Name: "Savings", Kind: source.AccountSavings, BalanceMilli: 1_000_000}
	if err := money.SaveAccount(ctx, o.env.DB, &a); err != nil {
		t.Fatal(err)
	}
	if _, err := o.env.DB.IntegrationChecked(ctx, ynab.Key, "", "", ""); err != nil {
		t.Fatal(err)
	}
	picked := home.GoalPicked{"account": {"a-save"}}
	for _, c := range []struct {
		name    string
		fail    string
		current bool
	}{
		{name: "answering", current: true},
		{name: "not answering", fail: "down"},
	} {
		if c.fail != "" {
			if _, err := o.env.DB.IntegrationChecked(ctx, ynab.Key, c.fail, "unreachable", ""); err != nil {
				t.Fatal(err)
			}
		}
		tile, err := o.balance.Now(ctx, home.NowAsk{Picked: picked})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		goal, err := o.balance.Read(ctx, home.GoalAsk{Picked: picked, People: []int64{0}, From: o.today.AddDays(-1), To: o.today})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		switch {
		case c.current && (!goal.AsOf.IsZero() || tile.Standing != home.NowOK):
			t.Errorf("%s: goal as of %v, tile %s: want current", c.name, goal.AsOf, tile.Standing)
		case !c.current && (!goal.AsOf.Equal(tile.AsOf) || tile.Standing != home.NowStale || goal.AsOfFrom != "YNAB"):
			t.Errorf("%s: goal as of %v from %q, tile %s as of %v", c.name, goal.AsOf, goal.AsOfFrom, tile.Standing, tile.AsOf)
		}
	}
}
