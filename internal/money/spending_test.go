package money_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
)

// The plain case, on made-up data: spending worked out from transactions by
// day, through the offer, adds up to the month's own figure. One split of
// three lines (its own row names no category and is never counted) and one
// refund. The 29 real category-months that disagree are unexplained until the
// swap to real data, so this proves the base rule and nothing about them.
func TestSpendingFromTransactionsMatchesTheMonth(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	ctx := context.WithoutCancel(t.Context())
	month := o.today.MonthStart()
	d := month
	for _, c := range []money.Category{
		{Ref: "c-food", Month: month, GroupRef: "g1", Group: "Everyday", Name: "Food", SpentMilli: 45_000},
		{Ref: "c-fun", Month: month, GroupRef: "g1", Group: "Everyday", Name: "Fun", SpentMilli: 10_000},
	} {
		if err := money.SaveCategory(ctx, o.env.DB, &c); err != nil {
			t.Fatal(err)
		}
	}
	// The split: 60 out, in three lines (two of them food).
	o.save(t, money.Transaction{Ref: "s", AccountRef: "a", On: d, AmountMilli: -60_000})
	o.save(t, money.Transaction{Ref: "s1", ParentRef: "s", AccountRef: "a", On: d, AmountMilli: -30_000, CategoryRef: "c-food"})
	o.save(t, money.Transaction{Ref: "s2", ParentRef: "s", AccountRef: "a", On: d, AmountMilli: -20_000, CategoryRef: "c-food"})
	o.save(t, money.Transaction{Ref: "s3", ParentRef: "s", AccountRef: "a", On: d, AmountMilli: -10_000, CategoryRef: "c-fun"})
	// The refund, on a later day of the same month.
	o.save(t, money.Transaction{Ref: "r", AccountRef: "a", On: d.AddDays(1), AmountMilli: 5_000, CategoryRef: "c-food"})

	for _, tc := range []struct {
		name   string
		picked home.GoalPicked
		want   int64
	}{
		{"food", home.GoalPicked{"categories": {"c-food"}}, 45_000},
		{"fun", home.GoalPicked{"categories": {"c-fun"}}, 10_000},
		{"the group", home.GoalPicked{"group": {"g1"}}, 55_000},
	} {
		got, err := o.spends.Read(ctx, home.GoalAsk{Picked: tc.picked, People: []int64{0}, From: d, To: d.AddDays(2)})
		if err != nil {
			t.Fatal(err)
		}
		var sum int64
		for _, v := range values(got) {
			sum += v
		}
		if sum != tc.want {
			t.Errorf("%s: the days add up to %d, want %d", tc.name, sum, tc.want)
		}
	}
	got, _ := o.spends.Read(ctx, home.GoalAsk{Picked: home.GoalPicked{"categories": {"c-food"}}, People: []int64{0}, From: d, To: d.AddDays(2)})
	v := values(got)
	if v["day:"+d.String()] != 50_000 || v["day:"+d.AddDays(1).String()] != -5_000 || len(v) != 2 {
		t.Errorf("by day: %v (a refund counts down, a day with no row has no reading)", v)
	}
}

// A month read before groups were kept takes each category's group from the
// nearest later month that has one, and a group moved out of leaves from the
// month it moved.
func TestAGroupFollowsMembershipAcrossMonths(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	ctx := context.WithoutCancel(t.Context())
	this := o.today.MonthStart()
	prev, older := this.AddMonths(-1), this.AddMonths(-2)
	for _, c := range []money.Category{
		{Ref: "c-a", Month: older, Group: "Old name", Name: "A"}, // no group_ref yet
		{Ref: "c-a", Month: prev, GroupRef: "g1", Group: "Old name", Name: "A"},
		{Ref: "c-a", Month: this, GroupRef: "g1", Group: "Renamed", Name: "A"},
		{Ref: "c-b", Month: prev, GroupRef: "g1", Group: "Old name", Name: "B"},
		{Ref: "c-b", Month: this, GroupRef: "g2", Group: "Other", Name: "B"}, // moved out this month
	} {
		if err := money.SaveCategory(ctx, o.env.DB, &c); err != nil {
			t.Fatal(err)
		}
	}
	o.save(t, money.Transaction{Ref: "t1", AccountRef: "a", On: older, AmountMilli: -1_000, CategoryRef: "c-a"})
	o.save(t, money.Transaction{Ref: "t2", AccountRef: "a", On: prev, AmountMilli: -2_000, CategoryRef: "c-b"})
	o.save(t, money.Transaction{Ref: "t3", AccountRef: "a", On: this, AmountMilli: -4_000, CategoryRef: "c-b"})
	o.save(t, money.Transaction{Ref: "t4", AccountRef: "a", On: this, AmountMilli: -8_000, CategoryRef: "c-a"})
	got, err := o.spends.Read(ctx, home.GoalAsk{Picked: home.GoalPicked{"group": {"g1"}}, People: []int64{0}, From: older, To: o.today})
	if err != nil {
		t.Fatal(err)
	}
	v := values(got)
	want := map[string]int64{"day:" + older.String(): 1_000, "day:" + prev.String(): 2_000, "day:" + this.String(): 8_000}
	if len(v) != len(want) {
		t.Fatalf("by day: %v, want %v", v, want)
	}
	for k, w := range want {
		if v[k] != w {
			t.Errorf("%s = %d, want %d (all: %v)", k, v[k], w, v)
		}
	}
}

// The budget's target is only a suggestion, copied once: a monthly spend
// target on every picked category, summed. Nothing else qualifies, and
// neither the month's percent nor its spent figure changes the answer.
func TestTheBudgetsTargetIsOnlyASuggestion(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	ctx := context.WithoutCancel(t.Context())
	month := o.today.MonthStart()
	save := func(c money.Category) {
		t.Helper()
		c.Month = month
		if err := money.SaveCategory(ctx, o.env.DB, &c); err != nil {
			t.Fatal(err)
		}
	}
	save(money.Category{Ref: "c-1", GroupRef: "g1", Group: "G", Name: "One", TargetKind: source.TargetSpend, TargetMilli: 100_000, TargetEvery: 1, TargetPercent: 100})
	save(money.Category{Ref: "c-2", GroupRef: "g1", Group: "G", Name: "Two", TargetKind: source.TargetSpend, TargetMilli: 50_000, TargetEvery: 1})
	save(money.Category{Ref: "c-pot", GroupRef: "g2", Group: "H", Name: "Pot", TargetKind: source.TargetBalance, TargetMilli: 900_000})
	save(money.Category{Ref: "c-year", GroupRef: "g2", Group: "H", Name: "Year", TargetKind: source.TargetSpend, TargetMilli: 900_000, TargetEvery: 12})
	save(money.Category{Ref: "c-none", GroupRef: "g3", Group: "I", Name: "None"})

	for _, tc := range []struct {
		name   string
		picked home.GoalPicked
		want   int64
		ok     bool
	}{
		{"two spend targets", home.GoalPicked{"categories": {"c-1", "c-2"}}, 150_000, true},
		{"their group", home.GoalPicked{"group": {"g1"}}, 150_000, true},
		{"a pot", home.GoalPicked{"categories": {"c-1", "c-pot"}}, 0, false},
		{"a yearly target", home.GoalPicked{"categories": {"c-year"}}, 0, false},
		{"no target", home.GoalPicked{"categories": {"c-none"}}, 0, false},
		{"a category that is gone", home.GoalPicked{"categories": {"c-1", "c-zzz"}}, 0, false},
		{"neither field", home.GoalPicked{}, 0, false},
	} {
		got, ok, err := o.spends.Suggest(ctx, tc.picked)
		if err != nil || ok != tc.ok || got.Reveal() != tc.want {
			t.Errorf("%s: %d, %v, %v; want %d, %v", tc.name, got.Reveal(), ok, err, tc.want, tc.ok)
		}
	}

	// The month's own figures change nothing.
	save(money.Category{Ref: "c-1", GroupRef: "g1", Group: "G", Name: "One", TargetKind: source.TargetSpend, TargetMilli: 100_000, TargetEvery: 1, TargetPercent: 3, SpentMilli: 77_000})
	if got, ok, _ := o.spends.Suggest(ctx, home.GoalPicked{"categories": {"c-1", "c-2"}}); !ok || got.Reveal() != 150_000 {
		t.Errorf("after the month's figures changed: %d, %v", got.Reveal(), ok)
	}
}

// Each amount is counted once, whatever happens to its transaction or to the
// month's own figures.
func TestSpendingCountsEachAmountOnce(t *testing.T) {
	t.Parallel()
	o := newOffers(t)
	ctx := context.WithoutCancel(t.Context())
	month := o.today.MonthStart()
	d := month
	for _, c := range []money.Category{
		{Ref: "c-hid", Month: month, GroupRef: "g1", Group: "G", Name: "Hidden", Hidden: true, SpentMilli: 1},
		{Ref: "c-b", Month: month, GroupRef: "g1", Group: "G", Name: "B", SpentMilli: 1},
		{Ref: "c-c", Month: month, GroupRef: "g2", Group: "H", Name: "C", SpentMilli: 1},
	} {
		if err := money.SaveCategory(ctx, o.env.DB, &c); err != nil {
			t.Fatal(err)
		}
	}
	read := func(picked home.GoalPicked, from, to dates.Date) map[string]int64 {
		t.Helper()
		got, err := o.spends.Read(ctx, home.GoalAsk{Picked: picked, People: []int64{0}, From: from, To: to})
		if err != nil {
			t.Fatal(err)
		}
		return values(got)
	}
	day := func(x dates.Date) string { return "day:" + x.String() }
	hid := home.GoalPicked{"categories": {"c-hid"}}

	// A hidden picked category still counts.
	o.save(t, money.Transaction{Ref: "h1", AccountRef: "a", On: d, AmountMilli: -7_000, CategoryRef: "c-hid"})
	if v := read(hid, d, d); v[day(d)] != 7_000 || len(v) != 1 {
		t.Errorf("hidden category: %v", v)
	}
	// A corrected amount changes that day's reading and keeps its ref.
	o.save(t, money.Transaction{Ref: "h1", AccountRef: "a", On: d, AmountMilli: -9_000, CategoryRef: "c-hid"})
	if v := read(hid, d, d); v[day(d)] != 9_000 || len(v) != 1 {
		t.Errorf("corrected amount: %v", v)
	}
	// A moved transaction changes two days.
	o.save(t, money.Transaction{Ref: "h1", AccountRef: "a", On: d.AddDays(2), AmountMilli: -9_000, CategoryRef: "c-hid"})
	if v := read(hid, d, d.AddDays(3)); v[day(d.AddDays(2))] != 9_000 || len(v) != 1 {
		t.Errorf("moved: %v (the old day has no reading, the new day has it)", v)
	}
	// A deleted transaction leaves the answer.
	if err := money.DeleteTransactions(ctx, o.env.DB, "h1"); err != nil {
		t.Fatal(err)
	}
	if v := read(hid, d, d.AddDays(3)); len(v) != 0 {
		t.Errorf("deleted: %v", v)
	}

	// A group gains a category and loses one, with nothing picked again.
	o.save(t, money.Transaction{Ref: "b1", AccountRef: "a", On: d, AmountMilli: -1_000, CategoryRef: "c-b"})
	o.save(t, money.Transaction{Ref: "c1", AccountRef: "a", On: d, AmountMilli: -2_000, CategoryRef: "c-c"})
	g1 := home.GoalPicked{"group": {"g1"}}
	if v := read(g1, d, d); v[day(d)] != 1_000 {
		t.Errorf("group before: %v", v)
	}
	next := month.AddMonths(1)
	for _, c := range []money.Category{
		{Ref: "c-b", Month: next, GroupRef: "g1", Group: "G", Name: "B"},
		{Ref: "c-c", Month: next, GroupRef: "g1", Group: "G", Name: "C"},        // gains c-c
		{Ref: "c-hid", Month: next, GroupRef: "g3", Group: "Z", Name: "Hidden"}, // loses c-hid
	} {
		if err := money.SaveCategory(ctx, o.env.DB, &c); err != nil {
			t.Fatal(err)
		}
	}
	o.save(t, money.Transaction{Ref: "b2", AccountRef: "a", On: next, AmountMilli: -4_000, CategoryRef: "c-b"})
	o.save(t, money.Transaction{Ref: "c2", AccountRef: "a", On: next, AmountMilli: -8_000, CategoryRef: "c-c"})
	o.save(t, money.Transaction{Ref: "h2", AccountRef: "a", On: next, AmountMilli: -16_000, CategoryRef: "c-hid"})
	v := read(g1, d, next)
	if v[day(d)] != 1_000 || v[day(next)] != 12_000 || len(v) != 2 {
		t.Errorf("group gains c-c and loses c-hid from next month: %v", v)
	}

	// A week that straddles a month end adds up the same both ways.
	end := month.MonthEnd()
	from, to := end.AddDays(-3), end.AddDays(3)
	for i := -3; i <= 3; i++ {
		o.save(t, money.Transaction{Ref: "w" + string(rune('a'+i+3)), AccountRef: "a", On: end.AddDays(i), AmountMilli: int64(-(i + 4)) * 100, CategoryRef: "c-b"})
	}
	sum := func(v map[string]int64) (n int64) {
		for _, x := range v {
			n += x
		}
		return n
	}
	pick := home.GoalPicked{"categories": {"c-b"}}
	whole := sum(read(pick, from, to))
	split := sum(read(pick, from, end)) + sum(read(pick, end.AddDays(1), to))
	if whole != split || whole == 0 {
		t.Errorf("straddling week: whole %d, in two months %d", whole, split)
	}

	// The month's own percent and spent figure change no reading.
	before := read(pick, from, to)
	if err := money.SaveCategory(ctx, o.env.DB, &money.Category{Ref: "c-b", Month: month, GroupRef: "g1", Group: "G", Name: "B", SpentMilli: 99_000, TargetPercent: 77}); err != nil {
		t.Fatal(err)
	}
	after := read(pick, from, to)
	if len(before) != len(after) {
		t.Fatalf("readings changed: %v then %v", before, after)
	}
	for k, x := range before {
		if after[k] != x {
			t.Errorf("%s changed from %d to %d", k, x, after[k])
		}
	}
}
