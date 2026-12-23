package ynab

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/money/source"
)

// Every word YNAB's document lists is said in Money's words, and one it adds
// later falls to the safe side.
func TestYNABWordsAreMoneysWords(t *testing.T) {
	t.Parallel()
	for ynab, want := range map[string]source.AccountKind{
		"checking": source.AccountChecking, "savings": source.AccountSavings, "cash": source.AccountCash,
		"creditCard": source.AccountCreditCard, "lineOfCredit": source.AccountLineOfCredit,
		"otherAsset": source.AccountOtherAsset, "otherLiability": source.AccountOtherLiability,
		"mortgage": source.AccountMortgage, "autoLoan": source.AccountLoan, "studentLoan": source.AccountLoan,
		"personalLoan": source.AccountLoan, "medicalDebt": source.AccountLoan, "otherDebt": source.AccountLoan,
		"somethingNew": source.AccountOtherAsset,
	} {
		if got := accountKind(ynab); got != want {
			t.Errorf("account %q is %q, want %q", ynab, got, want)
		}
	}
	for ynab, want := range map[string]source.TargetKind{
		"NEED": source.TargetSpend, "MF": source.TargetSetAside, "TB": source.TargetBalance,
		"TBD": source.TargetBalanceBy, "DEBT": source.TargetDebt, "": source.TargetNone, "NEW": source.TargetNone,
	} {
		if got := targetKind(ynab); got != want {
			t.Errorf("goal %q is %q, want %q", ynab, got, want)
		}
	}
	for ynab, want := range map[string]source.Frequency{
		"never": source.FrequencyOnce, "daily": source.FrequencyDaily, "weekly": source.FrequencyWeekly,
		"everyOtherWeek": source.FrequencyEveryOtherWeek, "twiceAMonth": source.FrequencyTwiceAMonth,
		"every4Weeks": source.FrequencyEvery4Weeks, "monthly": source.FrequencyMonthly,
		"everyOtherMonth": source.FrequencyEveryOtherMon, "every3Months": source.FrequencyEvery3Months,
		"every4Months": source.FrequencyEvery4Months, "twiceAYear": source.FrequencyTwiceAYear,
		"yearly": source.FrequencyYearly, "everyOtherYear": source.FrequencyEveryOtherYear, "hourly": source.FrequencyOther,
	} {
		if got := frequency(ynab); got != want {
			t.Errorf("frequency %q is %q, want %q", ynab, got, want)
		}
	}
	if !source.AccountCreditCard.IsOwed() || source.AccountSavings.IsOwed() || !source.TargetDebt.IsPot() ||
		source.TargetSpend.IsPot() {
		t.Error("owed or pot is wrong")
	}
}

// How often a YNAB target falls due is said in months, and only a spending
// target due less often than every month is a sinking fund.
func TestHowOftenATargetFallsDue(t *testing.T) {
	t.Parallel()
	n := func(v int) *int { return &v }
	for _, tc := range []struct {
		name               string
		cadence, frequency *int
		kind               source.TargetKind
		months             int
		sinking            bool
	}{
		{name: "YNAB does not say", kind: source.TargetSpend, months: 0},
		{name: "no repeat", cadence: n(0), kind: source.TargetSpend, months: 0},
		{name: "every month", cadence: n(1), frequency: n(1), kind: source.TargetSpend, months: 1},
		{name: "every month, no frequency", cadence: n(1), kind: source.TargetSpend, months: 1},
		{name: "every other month", cadence: n(1), frequency: n(2), kind: source.TargetSpend, months: 2, sinking: true},
		{name: "weekly is spending", cadence: n(2), frequency: n(3), kind: source.TargetSpend, months: 1},
		{name: "every 3 months", cadence: n(4), kind: source.TargetSpend, months: 3, sinking: true},
		{name: "every 11 months", cadence: n(12), kind: source.TargetSpend, months: 11, sinking: true},
		{name: "yearly", cadence: n(13), frequency: n(1), kind: source.TargetSpend, months: 12, sinking: true},
		{name: "every other year, by frequency", cadence: n(13), frequency: n(2), kind: source.TargetSpend, months: 24, sinking: true},
		{name: "every two years", cadence: n(14), kind: source.TargetSetAside, months: 24, sinking: true},
		{name: "a yearly savings balance is a pot already, not a sinking fund", cadence: n(13), kind: source.TargetBalance, months: 12},
		{name: "a cadence YNAB adds later", cadence: n(99), kind: source.TargetSpend, months: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := everyMonths(tc.cadence, tc.frequency)
			if got != tc.months {
				t.Errorf("months = %d, want %d", got, tc.months)
			}
			if sinking := (source.Target{Kind: tc.kind, EveryMonths: got}).IsSinking(); sinking != tc.sinking {
				t.Errorf("sinking = %v, want %v", sinking, tc.sinking)
			}
		})
	}
}

// A "by a date" target is due the month it names, whatever day of it YNAB
// says, and one with no date, or one that cannot be read, has none.
func TestATargetIsDueInTheMonthYNABNames(t *testing.T) {
	t.Parallel()
	s := func(v string) *string { return &v }
	for _, tc := range []struct {
		name string
		in   *string
		want string
	}{
		{"none", nil, ""},
		{"a month", s("2027-03-01"), "2027-03-01"},
		{"a day in it", s("2027-03-17"), "2027-03-01"},
		{"unreadable", s("soon"), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := dueMonth(tc.in)
			if tc.want == "" && !got.IsZero() || tc.want != "" && got.String() != tc.want {
				t.Errorf("due = %q, want %q", got, tc.want)
			}
		})
	}
}

// YNAB takes only an https redirect address, or this machine's, so Admin
// says so when the public address is neither.
func TestYNABNeedsAnHTTPSRedirect(t *testing.T) {
	t.Parallel()
	got := App{}.Integration()
	if got.OAuth == nil || !got.OAuth.NeedsHTTPS {
		t.Fatal("YNAB's redirect address must be https")
	}
}
