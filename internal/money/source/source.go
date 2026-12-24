// Package source is the budget as Money keeps it, whichever app it came
// from, and the seam each budget app is read through.
//
// A budget app (YNAB today, Actual Budget next) is an App: it declares how
// it is reached and answers in this package's shapes and words. Nothing of
// an app's own (its JSON, its words for an account's type or a target, how
// it counts its changes) leaves its package. Money's sync makes its tables
// match what an App answers, and Money's screens read only those tables, so
// neither knows which app the budget is in.
//
// Amounts are whole thousandths of the budget's currency ("milli"): YNAB's
// own unit, and a cent is ten of them, so Actual's cents fit without loss.
package source

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// App is one budget app. Money declares an integration for each and reads
// the budget through whichever one a parent connected.
type App interface {
	// Integration is the app as Admin offers it: its key, its name, what it
	// needs (secrets, OAuth, the settings a parent types). Money fills in
	// the check, the sync and what it holds, and adds the choice of which
	// budget. The key is the app's own: "ynab", "actual".
	Integration() home.Integration
	// Check asks the app the cheapest thing that proves it still answers
	// to this connection.
	Check(ctx context.Context, conn *outside.Conn) error
	// Budgets lists the budgets the connection can read, for a parent to
	// pick one.
	Budgets(ctx context.Context, conn *outside.Conn) ([]home.Choice, error)
	// Open begins one read of one budget, by its id from Budgets.
	Open(ctx context.Context, conn *outside.Conn, budget string) (Reader, error)
	// Link is where a parent opens the budget in the app itself, and what
	// the link says: "Open in YNAB".
	Link(budget string) (label, url string)
}

// Reader is one read of one budget. Money asks it for each kind of thing in
// turn and keeps what it answers; it is dropped when the read ends.
type Reader interface {
	// Months lists the months the budget has numbers for, in any order.
	Months(ctx context.Context) ([]dates.Date, error)
	// Month is one month's income and every category's numbers in it. A
	// deleted category is left out.
	Month(ctx context.Context, month dates.Date) (Month, error)
	// Accounts, Payees and Transactions answer from a Cursor: everything
	// when it is "", or what changed since the read that gave it.
	Accounts(ctx context.Context, from Cursor) (Batch[Account], error)
	Payees(ctx context.Context, from Cursor) (Batch[Payee], error)
	// Transactions are those on or after a day. Kept says which of some
	// transactions Money already keeps, for an app whose changes cannot
	// always be trusted without knowing (YNAB's matched pairs).
	Transactions(ctx context.Context, since dates.Date, from Cursor, kept Kept) (Batch[Transaction], error)
	// Scheduled is everything set to come, whole every time: there are few.
	Scheduled(ctx context.Context) ([]Scheduled, error)
}

// Kept says which of some transactions, by Ref, Money keeps.
type Kept func(ctx context.Context, refs []string) ([]string, error)

// Cursor is how far an earlier read of one kind got, in the app's own
// terms, kept by Money and handed back untouched. "" is never read.
type Cursor string

// Batch is one read of one kind.
type Batch[T any] struct {
	// Items are the things that are, or changed.
	Items []T
	// Deleted are the Refs of things the app deleted since the cursor.
	Deleted []string
	// Whole says Items are everything there is, so what is kept and not
	// among them is gone. An app answers whole when it was asked from ""
	// or cannot say what changed.
	Whole bool
	// Cursor is where the next read starts from.
	Cursor Cursor
}

// Month is one month of the budget.
type Month struct {
	// IncomeMilli is what came in that month to be budgeted, as the app
	// counts it: never a transfer between the family's own accounts.
	IncomeMilli int64
	// Categories are the month's categories, in no promised order.
	Categories []Category
}

// Category is one category in one month.
type Category struct {
	// Ref is the app's id for it, the same every month. GroupRef is the
	// app's id for the group it is in, which a rename leaves alone.
	Ref, GroupRef string
	Group, Name   string
	Hidden        bool
	// Budgeted is what was set aside this month; Spent what went out of it,
	// above zero for spending (a refund makes it less); Balance what is
	// left at the end of the month.
	BudgetedMilli, SpentMilli, BalanceMilli int64
	// Target is what the budget aims for with it, if anything.
	Target Target
}

// Target is what a category aims for.
type Target struct {
	// Kind is TargetNone or another Target kind.
	Kind TargetKind
	// AmountMilli is what is aimed for, zero when the app does not say.
	AmountMilli int64
	// Percent is how far along it is, 0 to 100, as the app works it out.
	Percent int
	// EveryMonths is how many months apart it falls due: 1 for every month
	// or more often, 12 for a year, 0 when it does not repeat or the app
	// does not say.
	EveryMonths int
	// Due is the first day of the month a balance is to be reached by; the
	// zero Date when the target has no date.
	Due dates.Date
}

// IsSinking reports whether a spending target falls due less often than
// every month: money built up in the months between for the escrow,
// Christmas or a yearly bill, which is not this month's spending money.
func (t Target) IsSinking() bool {
	return (t.Kind == TargetSpend || t.Kind == TargetSetAside) && t.EveryMonths > 1
}

// TargetKind is what a category's target asks of it.
type TargetKind string

// What a target can ask. A category that spends ("spend", "set_aside", or
// none) is a limit on a screen; one that builds ("balance", "balance_by",
// "debt") is a pot.
const (
	TargetNone TargetKind = ""
	// TargetSpend is money planned to be spent each month.
	TargetSpend TargetKind = "spend"
	// TargetSetAside is a set amount put in each month, whatever is left.
	TargetSetAside TargetKind = "set_aside"
	// TargetBalance is a balance to reach and keep.
	TargetBalance TargetKind = "balance"
	// TargetBalanceBy is a balance to reach by a date.
	TargetBalanceBy TargetKind = "balance_by"
	// TargetDebt is a debt paid down by a set amount.
	TargetDebt TargetKind = "debt"
)

// IsPot says whether a target builds something up rather than limits
// spending.
func (k TargetKind) IsPot() bool {
	return k == TargetBalance || k == TargetBalanceBy || k == TargetDebt
}

// Account is one account of the budget.
type Account struct {
	Ref, Name string
	Kind      AccountKind
	// OnBudget says its money is budgeted; an account off budget (a
	// mortgage, an investment) is only tracked.
	OnBudget, Closed bool
	// Balance is all of it; Cleared what the bank has shown; Uncleared
	// what has not reached it yet.
	BalanceMilli, ClearedMilli, UnclearedMilli int64
}

// AccountKind is what sort of account it is.
type AccountKind string

// The kinds of account. An app's own kind that is none of these is
// AccountOtherAsset or AccountOtherLiability, by which way it runs.
const (
	AccountChecking       AccountKind = "checking"
	AccountSavings        AccountKind = "savings"
	AccountCash           AccountKind = "cash"
	AccountCreditCard     AccountKind = "credit_card"
	AccountLineOfCredit   AccountKind = "line_of_credit"
	AccountMortgage       AccountKind = "mortgage"
	AccountLoan           AccountKind = "loan"
	AccountInvestment     AccountKind = "investment"
	AccountOtherAsset     AccountKind = "other_asset"
	AccountOtherLiability AccountKind = "other_liability"
)

// AccountKinds is every kind an account can be, for the schema's check.
var AccountKinds = []AccountKind{
	AccountChecking, AccountSavings, AccountCash, AccountCreditCard, AccountLineOfCredit, AccountMortgage, AccountLoan,
	AccountInvestment, AccountOtherAsset, AccountOtherLiability,
}

// IsOwed says whether an account is money owed (a card, a loan) rather
// than money held. It goes by the kind, never by today's balance.
func (k AccountKind) IsOwed() bool {
	switch k {
	case AccountCreditCard, AccountLineOfCredit, AccountMortgage, AccountLoan, AccountOtherLiability:
		return true
	default:
		return false
	}
}

// Payee is who a transaction pays.
type Payee struct {
	Ref, Name string
	// TransferAccountRef is the account it stands for, when paying it is a
	// transfer; "" otherwise.
	TransferAccountRef string
}

// Cleared is how far the bank has got with a transaction.
type Cleared string

// How far the bank has got.
const (
	Uncleared  Cleared = "uncleared"
	IsCleared  Cleared = "cleared"
	Reconciled Cleared = "reconciled"
)

// Transaction is one transaction, with its split when it has one.
type Transaction struct {
	Line
	AccountRef string
	On         dates.Date
	Cleared    Cleared
	// Approved says a parent has looked at it in the app. An app that asks
	// nobody to approve anything answers true.
	Approved bool
	// Lines are its split: each line's amounts add up to the transaction's.
	Lines []Line
}

// Line is a transaction, or one line of a split.
type Line struct {
	Ref string
	// Amount is above zero for money in, below for money out.
	AmountMilli                     int64
	PayeeRef, PayeeName             string
	CategoryRef, CategoryName, Memo string
	// TransferAccountRef is the other account, when it is a transfer.
	TransferAccountRef string
}

// Scheduled is a transaction set to come, with its split.
type Scheduled struct {
	Ref, AccountRef string
	FirstOn, NextOn dates.Date
	Every           Frequency
	AmountMilli     int64
	PayeeRef        string
	PayeeName       string
	CategoryRef     string
	CategoryName    string
	Memo            string
	Lines           []ScheduledLine
}

// ScheduledLine is one line of a scheduled split.
type ScheduledLine struct {
	Ref                       string
	AmountMilli               int64
	PayeeName                 string
	CategoryRef, CategoryName string
	Memo                      string
}

// Frequency is how often a scheduled transaction comes.
type Frequency string

// How often. An app's rule that is none of these is FrequencyOther.
const (
	FrequencyOnce           Frequency = "once"
	FrequencyDaily          Frequency = "daily"
	FrequencyWeekly         Frequency = "weekly"
	FrequencyEveryOtherWeek Frequency = "every_other_week"
	FrequencyTwiceAMonth    Frequency = "twice_a_month"
	FrequencyEvery4Weeks    Frequency = "every_4_weeks"
	FrequencyMonthly        Frequency = "monthly"
	FrequencyEveryOtherMon  Frequency = "every_other_month"
	FrequencyEvery3Months   Frequency = "every_3_months"
	FrequencyEvery4Months   Frequency = "every_4_months"
	FrequencyTwiceAYear     Frequency = "twice_a_year"
	FrequencyYearly         Frequency = "yearly"
	FrequencyEveryOtherYear Frequency = "every_other_year"
	FrequencyOther          Frequency = "other"
)

// Frequencies is every frequency, for the schema's check.
var Frequencies = []Frequency{
	FrequencyOnce, FrequencyDaily, FrequencyWeekly, FrequencyEveryOtherWeek, FrequencyTwiceAMonth, FrequencyEvery4Weeks,
	FrequencyMonthly, FrequencyEveryOtherMon, FrequencyEvery3Months, FrequencyEvery4Months, FrequencyTwiceAYear,
	FrequencyYearly, FrequencyEveryOtherYear, FrequencyOther,
}
