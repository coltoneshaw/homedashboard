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
