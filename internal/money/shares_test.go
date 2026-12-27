package money

import (
	"reflect"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// TestShareNow holds the rule a share's number, words and status follow,
// every branch of the screen's limitStatus among them. No amount is in any
// answer: the value is a percent and the name and words are fixed.
func TestShareNow(t *testing.T) {
	t.Parallel()
	this := dates.MustParse("2026-12-01")
	limit := func(spent, balance int64) category {
		return category{Ref: "r", Name: "Food", Month: this, SpentMilli: spent, BalanceMilli: balance, Chosen: chosenSpending}
	}
	pot := func(percent int) category {
		return category{Ref: "r", Name: "Camp", Month: this, TargetMilli: 1_000_000, TargetPercent: percent, Chosen: chosenBuilding}
	}
	lastMonth := limit(20_000, 80_000)
	lastMonth.Month = this.AddMonths(-1)
	status := func(tone, words string) *home.NowStatus { return &home.NowStatus{Tone: tone, Words: words} }
	ok := func(name string, value int64, words string, s *home.NowStatus) home.NowAnswer {
		return home.NowAnswer{Name: name, Value: quantity.Whole(value), Standing: home.NowOK, Words: words, Status: s}
	}
	empty := home.NowAnswer{Standing: home.NowEmpty}
	cases := []struct {
		name string
		rows []category
		ref  string
		gone int
		want home.NowAnswer
	}{
		{
			"a limit used slower than the month",
			[]category{limit(20_000, 80_000)},
			"r", 50,
			ok("Food budget", 20, "of the limit used", status(home.NowToneQuiet, "On track")),
		},
		{
			"a limit used as fast as the month",
			[]category{limit(50_000, 50_000)},
			"r", 50,
			ok("Food budget", 50, "of the limit used", status(home.NowToneQuiet, "On track")),
		},
		{
			"a limit used faster than the month",
			[]category{limit(60_000, 40_000)},
			"r", 50,
			ok("Food budget", 60, "of the limit used", status(home.NowToneAttention, "Needs a push")),
		},
		{
			"a limit all used",
			[]category{limit(100_000, 0)},
			"r", 50,
			ok("Food budget", 100, "Limit reached", status(home.NowToneAlert, "Behind")),
		},
		{
			"a limit over is capped at 100",
			[]category{limit(150_000, -50_000)},
			"r", 50,
			ok("Food budget", 100, "Limit reached", status(home.NowToneAlert, "Behind")),
		},
		{
			"a pot on its way",
			[]category{pot(40)},
			"r", 50,
			ok("Camp", 40, "of the way", status(home.NowToneQuiet, "On track")),
		},
		{
			"a pot done goes past 100",
			[]category{pot(120)},
			"r", 50,
			ok("Camp", 120, "of the way", status(home.NowToneGood, "Done")),
		},
		{"the 1st before this month's rows", []category{lastMonth}, "r", 3, empty},
		{"a limit with nothing set", []category{limit(0, 0)}, "r", 50, empty},
		{"a category not in the budget", []category{limit(20_000, 80_000)}, "nope", 50, empty},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := shareNow(tc.rows, tc.ref, this, tc.gone); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v (status %+v), want %+v (status %+v)", got, got.Status, tc.want, tc.want.Status)
			}
		})
	}
}

// TestFlowNow holds money in and out's words and status.
func TestFlowNow(t *testing.T) {
	t.Parallel()
	cases := []struct {
		share int
		tone  string
		words string
	}{
		{80, home.NowToneQuiet, "On track"},
		{100, home.NowToneQuiet, "On track"},
		{101, home.NowToneAlert, "More out than in"},
		{999, home.NowToneAlert, "More out than in"},
	}
	for _, tc := range cases {
		got := flowNow(tc.share)
		if got.Value != quantity.Whole(int64(tc.share)) || got.Words != "of what came in went out" ||
			got.Status == nil || got.Status.Tone != tc.tone || got.Status.Words != tc.words {
			t.Errorf("%d: got %+v (status %+v)", tc.share, got, got.Status)
		}
	}
}

// TestShareMonthsOf is a category's months kept, oldest first and none
// after this one.
func TestShareMonthsOf(t *testing.T) {
	t.Parallel()
	this := dates.MustParse("2026-12-01")
	row := func(month dates.Date, spent int64) category {
		return category{Ref: "r", Month: month, SpentMilli: spent, BalanceMilli: 100_000 - spent, Chosen: chosenSpending}
	}
	rows := []category{row(this.AddMonths(-1), 30_000), {Ref: "other", Month: this}, row(this, 10_000), row(this.AddMonths(1), 50_000)}
	want := []home.MonthValue{{Month: this.AddMonths(-1), Value: quantity.Whole(30)}, {Month: this, Value: quantity.Whole(10)}}
	if got := shareMonthsOf(rows, "r", this); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// TestOldLinks holds every form a saved tile's old link can take: Money
// reads it as the ask it stands for, in one place, for good.
func TestOldLinks(t *testing.T) {
	t.Parallel()
	outputs := (&Service{}).Outputs()
	cases := []struct {
		link   string
		key    string
		picked home.GoalPicked
	}{
		{"money.category.s-pocket", outputShare, home.GoalPicked{fieldCategory: {"s-pocket"}}},
		{"money.category.s-camp", outputShare, home.GoalPicked{fieldCategory: {"s-camp"}}},
		{"money.category.not-in-the-budget", outputShare, home.GoalPicked{fieldCategory: {"not-in-the-budget"}}},
		{"money.flow", outputFlow, home.GoalPicked{}},
		{"money.category.", "", nil},
		{"money.category.a.b", "", nil},
		{"money.category", "", nil},
		{"money.flows", "", nil},
		{"money.group.sg-family", "", nil},
		{"money.share", "", nil},
		{"chores.done", "", nil},
		{"", "", nil},
	}
	for _, tc := range cases {
		o, picked, ok := home.ResolveOldLink(outputs, tc.link)
		if ok != (tc.key != "") {
			t.Errorf("%q: resolved %v", tc.link, ok)
			continue
		}
		if ok && (o.Key != tc.key || !reflect.DeepEqual(picked, tc.picked)) {
			t.Errorf("%q: got %s %v, want %s %v", tc.link, o.Key, picked, tc.key, tc.picked)
		}
	}
}
