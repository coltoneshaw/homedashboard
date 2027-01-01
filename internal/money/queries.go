package money

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// category is one budget category in one month, as the budget app has it.
// The amounts are milli and never leave this package as amounts.
type category struct {
	ID int64
	// Ref is the budget app's own id for it.
	Ref string
	// Month is the first day of the month the numbers are for.
	Month dates.Date
	// GroupRef is the budget app's own id for the group it is in, which
	// outlasts the group's name.
	GroupRef      string
	Group, Name   string
	Hidden        bool
	BudgetedMilli int64
	SpentMilli    int64
	// BalanceMilli is what is left in it at the end of the month.
	BalanceMilli int64
	// TargetKind is what it aims for, TargetMilli how much and
	// TargetPercent how far along it is.
	TargetKind    source.TargetKind
	TargetMilli   int64
	TargetPercent int
	// TargetEvery is how many months apart the target falls due (Target.EveryMonths).
	TargetEvery int
	// TargetDue is the month the target is to be reached by, nil for none.
	TargetDue *dates.Date
	SortOrder int
	// Chosen is what a parent says it is (money_category_kinds), or ''.
	// It is not a column of the row: the reader that needs it fills it in.
	Chosen    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// same reports whether the budget app's side of two rows agrees.
func (c *category) same(o *category) bool {
	return c.GroupRef == o.GroupRef && c.Group == o.Group && c.Name == o.Name && c.Hidden == o.Hidden &&
		c.BudgetedMilli == o.BudgetedMilli && c.SpentMilli == o.SpentMilli && c.SortOrder == o.SortOrder &&
		c.BalanceMilli == o.BalanceMilli && c.TargetKind == o.TargetKind && c.TargetMilli == o.TargetMilli &&
		c.TargetPercent == o.TargetPercent && c.TargetEvery == o.TargetEvery && sameDue(c.TargetDue, o.TargetDue)
}

// differs says what about the budget app's side of two rows is not the
// same, in words and never in numbers.
func (c *category) differs(o *category) string {
	var how []string
	for _, each := range []struct {
		is   bool
		what string
	}{
		{c.Name != o.Name, "renamed"},
		{c.Group != o.Group, "moved group"},
		{c.GroupRef != o.GroupRef && c.Group == o.Group, "group's id"},
		{c.Hidden != o.Hidden, "hidden or shown"},
		{c.BudgetedMilli != o.BudgetedMilli, "set aside"},
		{c.SpentMilli != o.SpentMilli, "spent"},
		{c.BalanceMilli != o.BalanceMilli, "left"},
		{c.TargetKind != o.TargetKind || c.TargetMilli != o.TargetMilli || c.TargetEvery != o.TargetEvery || !sameDue(c.TargetDue, o.TargetDue), "target"},
		{c.TargetPercent != o.TargetPercent, "target progress"},
		{c.SortOrder != o.SortOrder, "order"},
	} {
		if each.is {
			how = append(how, each.what)
		}
	}
	return strings.Join(how, ", ")
}

const categoryColumns = `id, outside_ref, month, group_ref, group_name, name, hidden, budgeted_milli, spent_milli,
	balance_milli, target_kind, target_milli, target_percent, target_every_months, target_due, sort_order, created_at, updated_at`

// sameDue says two targets are due the same month, or neither has a date.
func sameDue(a, b *dates.Date) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func scanCategory(row store.Row) (category, error) {
	var c category
	var target string
	err := row.Scan(&c.ID, &c.Ref, &c.Month, &c.GroupRef, &c.Group, &c.Name, &c.Hidden, &c.BudgetedMilli, &c.SpentMilli,
		&c.BalanceMilli, &target, &c.TargetMilli, &c.TargetPercent, &c.TargetEvery, &c.TargetDue, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt)
	c.TargetKind = source.TargetKind(target)
	return c, err
}

// listCategories returns a month's categories by group, then name.
func listCategories(ctx context.Context, q store.Querier, month dates.Date) ([]category, error) {
	return store.QueryAll(ctx, q, fmt.Sprintf("list money categories of %s", month), scanCategory, `
		SELECT `+categoryColumns+` FROM money_categories
		WHERE month = $1
		ORDER BY sort_order, id`, month)
}

// saveCategory writes a category for its month: a new row, or the one that
// month already has for it with the new numbers.
func saveCategory(ctx context.Context, q store.Querier, c *category, at time.Time) (category, error) {
	return store.QueryOne(ctx, q, "save money category", scanCategory, `
		INSERT INTO money_categories
			(outside_ref, month, group_ref, group_name, name, hidden, budgeted_milli, spent_milli, balance_milli,
			 target_kind, target_milli, target_percent, target_every_months, target_due, sort_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $16)
		ON CONFLICT (month, outside_ref) DO UPDATE
		SET group_ref = EXCLUDED.group_ref, group_name = EXCLUDED.group_name, name = EXCLUDED.name,
		    hidden = EXCLUDED.hidden, budgeted_milli = EXCLUDED.budgeted_milli, spent_milli = EXCLUDED.spent_milli,
		    balance_milli = EXCLUDED.balance_milli, target_kind = EXCLUDED.target_kind,
		    target_milli = EXCLUDED.target_milli, target_percent = EXCLUDED.target_percent,
		    target_every_months = EXCLUDED.target_every_months, target_due = EXCLUDED.target_due, sort_order = EXCLUDED.sort_order, updated_at = EXCLUDED.updated_at
		RETURNING `+categoryColumns,
		c.Ref, c.Month, c.GroupRef, c.Group, c.Name, c.Hidden, c.BudgetedMilli, c.SpentMilli, c.BalanceMilli,
		string(c.TargetKind), c.TargetMilli, c.TargetPercent, c.TargetEvery, c.TargetDue, c.SortOrder, at)
}

// listShownCategories returns the categories the budget does not hide, of
// every month from one on: the oldest month first, and each month in the
// budget's own order.
func listShownCategories(ctx context.Context, q store.Querier, from dates.Date) ([]category, error) {
	return store.QueryAll(ctx, q, fmt.Sprintf("list money categories from %s", from), scanCategory, `
		SELECT `+categoryColumns+` FROM money_categories
		WHERE month >= $1 AND NOT hidden
		ORDER BY month, sort_order, id`, from)
}

// keptMonth is one month that is kept, with how many categories it has.
type keptMonth struct {
	Month      dates.Date
	Categories int
}

// listMonths returns the months that are kept, the latest first.
func listMonths(ctx context.Context, q store.Querier) ([]keptMonth, error) {
	return store.QueryAll(ctx, q, "list money months", func(row store.Row) (keptMonth, error) {
		var m keptMonth
		err := row.Scan(&m.Month, &m.Categories)
		return m, err
	}, `SELECT month, count(id) FROM money_categories GROUP BY month ORDER BY month DESC`)
}

// namedCategory is a category as a parent knows it: its name and its group.
type namedCategory struct {
	Ref, GroupRef, Group, Name string
}

// listCategoryNames returns the categories of the latest month kept that the
// budget does not hide, in the budget's own order.
func listCategoryNames(ctx context.Context, q store.Querier) ([]namedCategory, error) {
	return store.QueryAll(ctx, q, "list money category names", func(row store.Row) (namedCategory, error) {
		var c namedCategory
		err := row.Scan(&c.Ref, &c.GroupRef, &c.Group, &c.Name)
		return c, err
	}, `SELECT outside_ref, group_ref, group_name, name FROM money_categories
		WHERE NOT hidden AND month = (SELECT max(month) FROM money_categories)
		ORDER BY sort_order, id`)
}

// deleteMonthsBefore forgets the months before one, and says how many
// categories that was.
func deleteMonthsBefore(ctx context.Context, q store.Querier, month dates.Date) (int, error) {
	if err := store.Exec(ctx, q, fmt.Sprintf("delete money income before %s", month),
		`DELETE FROM money_income WHERE month < $1`, month); err != nil {
		return 0, err
	}
	return store.ExecCount(ctx, q, fmt.Sprintf("delete money categories before %s", month),
		`DELETE FROM money_categories WHERE month < $1`, month)
}

// income is what came in in one month, as the budget app counts it. It
// never leaves this package as an amount, and is never logged.
type income struct {
	Month       dates.Date
	IncomeMilli int64
}

const incomeColumns = `month, income_milli`

func scanIncome(row store.Row) (income, error) {
	var i income
	err := row.Scan(&i.Month, &i.IncomeMilli)
	return i, err
}

// saveIncome writes what came in in a month, over what was kept for it.
func saveIncome(ctx context.Context, q store.Querier, i income, at time.Time) error {
	return store.Exec(ctx, q, fmt.Sprintf("save money income of %s", i.Month), `
		INSERT INTO money_income (month, income_milli, created_at, updated_at)
		VALUES ($1, $2, $3, $3)
		ON CONFLICT (month) DO UPDATE
		SET income_milli = EXCLUDED.income_milli, updated_at = EXCLUDED.updated_at
		WHERE money_income.income_milli <> EXCLUDED.income_milli`, i.Month, i.IncomeMilli, at)
}

// listIncome returns what came in in each month from one on, the oldest
// first.
func listIncome(ctx context.Context, q store.Querier, from dates.Date) ([]income, error) {
	return store.QueryAll(ctx, q, fmt.Sprintf("list money income from %s", from), scanIncome, `
		SELECT `+incomeColumns+` FROM money_income
		WHERE month >= $1
		ORDER BY month, id`, from)
}

// monthSpent is what went out of every kept category in one month, hidden
// ones too: the money that left, whichever category it left from.
type monthSpent struct {
	Month      dates.Date
	SpentMilli int64
}

// listMonthsSpent returns what went out in each month from one on, the
// oldest first.
func listMonthsSpent(ctx context.Context, q store.Querier, from dates.Date) ([]monthSpent, error) {
	return store.QueryAll(ctx, q, fmt.Sprintf("list money spent by month from %s", from), func(row store.Row) (monthSpent, error) {
		var m monthSpent
		err := row.Scan(&m.Month, &m.SpentMilli)
		return m, err
	}, `SELECT month, COALESCE(sum(spent_milli), 0)::bigint FROM money_categories
		WHERE month >= $1
		GROUP BY month
		ORDER BY month`, from)
}

// deleteCategoriesExcept removes a month's categories the budget app no
// longer has, and says how many that was.
func deleteCategoriesExcept(ctx context.Context, q store.Querier, month dates.Date, refs []string) (int, error) {
	return store.ExecCount(ctx, q, fmt.Sprintf("delete money categories gone from %s", month), `
		DELETE FROM money_categories WHERE month = $1 AND outside_ref <> ALL($2::text[])`, month, refs)
}

// The kinds of thing that are read by how far the last read got.
const (
	readAccounts     = "accounts"
	readPayees       = "payees"
	readTransactions = "transactions"
)

// read is how far one kind of thing has been read, from which app's
// budget.
type read struct {
	App, Budget string
	Cursor      source.Cursor
	// FilledAt is when it was last read whole; nil for never.
	FilledAt *time.Time
}

// listReads returns how far each kind has been read, by kind.
func listReads(ctx context.Context, q store.Querier) (map[string]read, error) {
	type row struct {
		kind string
		read read
	}
	rows, err := store.QueryAll(ctx, q, "list money reads", func(r store.Row) (row, error) {
		var out row
		var cursor string
		err := r.Scan(&out.kind, &out.read.App, &out.read.Budget, &cursor, &out.read.FilledAt)
		out.read.Cursor = source.Cursor(cursor)
		return out, err
	}, `SELECT kind, app, budget, cursor, filled_at FROM money_reads ORDER BY kind, id`)
	if err != nil {
		return nil, err
	}
	out := make(map[string]read, len(rows))
	for _, r := range rows {
		out[r.kind] = r.read
	}
	return out, nil
}

// saveRead records how far a kind has been read.
func saveRead(ctx context.Context, q store.Querier, kind string, r read, at time.Time) error {
	return store.Exec(ctx, q, "save money read of "+kind, `
		INSERT INTO money_reads (kind, app, budget, cursor, filled_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		ON CONFLICT (kind) DO UPDATE
		SET app = EXCLUDED.app, budget = EXCLUDED.budget, cursor = EXCLUDED.cursor, filled_at = EXCLUDED.filled_at,
		    updated_at = EXCLUDED.updated_at`,
		kind, r.App, r.Budget, string(r.Cursor), r.FilledAt, at)
}

// deleteEverything forgets all that was read, for when a parent has picked
// another budget: nothing of the old one is left to be taken for the new.
func deleteEverything(ctx context.Context, q store.Querier) error {
	for _, table := range []string{
		"money_categories", "money_income", "money_accounts", "money_payees", "money_transactions", "money_scheduled",
		"money_reads",
	} {
		// The table is one of the names above, never a caller's.
		if err := store.Exec(ctx, q, "delete all of "+table, `DELETE FROM `+table+` WHERE id > 0`); err != nil {
			return err
		}
	}
	return nil
}

// account is one account of the budget.
type account = source.Account

// saveAccount writes an account.
func saveAccount(ctx context.Context, q store.Querier, a *account, at time.Time) error {
	return store.Exec(ctx, q, "save money account", `
		INSERT INTO money_accounts
			(outside_ref, name, kind, on_budget, closed, balance_milli, cleared_balance_milli, uncleared_balance_milli,
			 created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)
		ON CONFLICT (outside_ref) DO UPDATE
		SET name = EXCLUDED.name, kind = EXCLUDED.kind, on_budget = EXCLUDED.on_budget, closed = EXCLUDED.closed,
		    balance_milli = EXCLUDED.balance_milli, cleared_balance_milli = EXCLUDED.cleared_balance_milli,
		    uncleared_balance_milli = EXCLUDED.uncleared_balance_milli, updated_at = EXCLUDED.updated_at`,
		a.Ref, a.Name, string(a.Kind), a.OnBudget, a.Closed, a.BalanceMilli, a.ClearedMilli, a.UnclearedMilli, at)
}

// deleteAccounts removes accounts the budget app deleted, and names them.
func deleteAccounts(ctx context.Context, q store.Querier, refs []string) ([]string, error) {
	return store.QueryAll(ctx, q, "delete money accounts", store.Value[string],
		`DELETE FROM money_accounts WHERE outside_ref = ANY($1::text[]) RETURNING name`, refs)
}

// deleteAccountsExcept removes the accounts a whole read did not bring, and
// names them.
func deleteAccountsExcept(ctx context.Context, q store.Querier, refs []string) ([]string, error) {
	return store.QueryAll(ctx, q, "delete money accounts that are gone", store.Value[string],
		`DELETE FROM money_accounts WHERE outside_ref <> ALL($1::text[]) RETURNING name`, refs)
}

// listAccounts returns the accounts: the open ones first, by name.
func listAccounts(ctx context.Context, q store.Querier) ([]account, error) {
	return store.QueryAll(ctx, q, "list money accounts", func(row store.Row) (account, error) {
		var a account
		var kind string
		err := row.Scan(&a.Ref, &a.Name, &kind, &a.OnBudget, &a.Closed, &a.BalanceMilli, &a.ClearedMilli,
			&a.UnclearedMilli)
		a.Kind = source.AccountKind(kind)
		return a, err
	}, `SELECT outside_ref, name, kind, on_budget, closed, balance_milli, cleared_balance_milli, uncleared_balance_milli
		FROM money_accounts ORDER BY closed, name, id`)
}

// getAccount returns one account by the budget app's id, or store.ErrNotFound
// when it is gone.
func getAccount(ctx context.Context, q store.Querier, ref string) (account, error) {
	return store.QueryOne(ctx, q, "get money account", func(row store.Row) (account, error) {
		var a account
		var kind string
		err := row.Scan(&a.Ref, &a.Name, &kind, &a.OnBudget, &a.Closed, &a.BalanceMilli, &a.ClearedMilli,
			&a.UnclearedMilli)
		a.Kind = source.AccountKind(kind)
		return a, err
	}, `SELECT outside_ref, name, kind, on_budget, closed, balance_milli, cleared_balance_milli, uncleared_balance_milli
		FROM money_accounts WHERE outside_ref = $1`, ref)
}

// payee is who a transaction pays.
type payee = source.Payee

// listPayees returns every payee.
func listPayees(ctx context.Context, q store.Querier) ([]payee, error) {
	return store.QueryAll(ctx, q, "list money payees", func(row store.Row) (payee, error) {
		var p payee
		err := row.Scan(&p.Ref, &p.Name, &p.TransferAccountRef)
		return p, err
	}, `SELECT outside_ref, name, transfer_account_ref FROM money_payees ORDER BY id`)
}

// savePayee writes a payee.
func savePayee(ctx context.Context, q store.Querier, p *payee, at time.Time) error {
	return store.Exec(ctx, q, "save money payee", `
		INSERT INTO money_payees (outside_ref, name, transfer_account_ref, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $4)
		ON CONFLICT (outside_ref) DO UPDATE
		SET name = EXCLUDED.name, transfer_account_ref = EXCLUDED.transfer_account_ref, updated_at = EXCLUDED.updated_at`,
		p.Ref, p.Name, p.TransferAccountRef, at)
}

// deletePayees removes payees the budget app deleted, and names them.
func deletePayees(ctx context.Context, q store.Querier, refs []string) ([]string, error) {
	return store.QueryAll(ctx, q, "delete money payees", store.Value[string],
		`DELETE FROM money_payees WHERE outside_ref = ANY($1::text[]) RETURNING name`, refs)
}

// deletePayeesExcept removes the payees a whole read did not bring, and
// names them.
func deletePayeesExcept(ctx context.Context, q store.Querier, refs []string) ([]string, error) {
	return store.QueryAll(ctx, q, "delete money payees that are gone", store.Value[string],
		`DELETE FROM money_payees WHERE outside_ref <> ALL($1::text[]) RETURNING name`, refs)
}

// transaction is one transaction, or one line of a split when ParentRef
// names the transaction it is part of.
type transaction struct {
	Ref, ParentRef, AccountRef string
	On                         dates.Date
	AmountMilli                int64
	PayeeRef, PayeeName        string
	CategoryRef, CategoryName  string
	Memo                       string
	Cleared                    source.Cleared
	Approved                   bool
	TransferAccountRef         string
}

// saveTransaction writes a transaction or a line.
func saveTransaction(ctx context.Context, q store.Querier, t *transaction, at time.Time) error {
	return store.Exec(ctx, q, "save money transaction", `
		INSERT INTO money_transactions
			(outside_ref, parent_ref, account_ref, happened_on, amount_milli, payee_ref, payee_name, category_ref,
			 category_name, memo, cleared, approved, transfer_account_ref, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $14)
		ON CONFLICT (outside_ref) DO UPDATE
		SET parent_ref = EXCLUDED.parent_ref, account_ref = EXCLUDED.account_ref, happened_on = EXCLUDED.happened_on,
		    amount_milli = EXCLUDED.amount_milli, payee_ref = EXCLUDED.payee_ref, payee_name = EXCLUDED.payee_name,
		    category_ref = EXCLUDED.category_ref, category_name = EXCLUDED.category_name, memo = EXCLUDED.memo,
		    cleared = EXCLUDED.cleared, approved = EXCLUDED.approved,
		    transfer_account_ref = EXCLUDED.transfer_account_ref, updated_at = EXCLUDED.updated_at`,
		t.Ref, t.ParentRef, t.AccountRef, t.On, t.AmountMilli, t.PayeeRef, t.PayeeName, t.CategoryRef, t.CategoryName,
		t.Memo, string(t.Cleared), t.Approved, t.TransferAccountRef, at)
}

// deleteTransactions removes transactions the budget app deleted, with
// their lines, and names who each paid.
func deleteTransactions(ctx context.Context, q store.Querier, refs []string) ([]string, error) {
	return store.QueryAll(ctx, q, "delete money transactions", store.Value[string], `
		DELETE FROM money_transactions WHERE outside_ref = ANY($1::text[]) OR parent_ref = ANY($1::text[])
		RETURNING CASE WHEN parent_ref = '' THEN payee_name ELSE '' END`, refs)
}

// deleteTransactionsExcept removes every transaction and line a whole read
// did not bring, and names who each transaction paid.
func deleteTransactionsExcept(ctx context.Context, q store.Querier, refs []string) ([]string, error) {
	return store.QueryAll(ctx, q, "delete money transactions that are gone", store.Value[string], `
		DELETE FROM money_transactions WHERE outside_ref <> ALL($1::text[])
		RETURNING CASE WHEN parent_ref = '' THEN payee_name ELSE '' END`, refs)
}

// listHeldTransactions returns which of some transactions are kept.
func listHeldTransactions(ctx context.Context, q store.Querier, refs []string) ([]string, error) {
	return store.QueryAll(ctx, q, "list money transactions that are kept", store.Value[string],
		`SELECT outside_ref FROM money_transactions WHERE outside_ref = ANY($1::text[]) ORDER BY id`, refs)
}

// deleteLines removes the lines of transactions, before the lines each has
// now are written.
func deleteLines(ctx context.Context, q store.Querier, parents []string) error {
	return store.Exec(ctx, q, "delete money transaction lines",
		`DELETE FROM money_transactions WHERE parent_ref <> '' AND parent_ref = ANY($1::text[])`, parents)
}

// deleteTransactionsBefore forgets the transactions before a day.
func deleteTransactionsBefore(ctx context.Context, q store.Querier, day dates.Date) (int, error) {
	return store.ExecCount(ctx, q, fmt.Sprintf("delete money transactions before %s", day),
		`DELETE FROM money_transactions WHERE happened_on < $1`, day)
}

// listTransactions returns the latest transactions, without their lines.
func listTransactions(ctx context.Context, q store.Querier, limit int) ([]transaction, error) {
	return store.QueryAll(ctx, q, "list money transactions", scanTransaction, `
		SELECT `+transactionColumns+` FROM money_transactions
		WHERE parent_ref = '' ORDER BY happened_on DESC, id DESC LIMIT $1`, limit)
}

// listTransactionsWithLines returns some transactions and their lines, as
// they are kept.
func listTransactionsWithLines(ctx context.Context, q store.Querier, refs []string) ([]transaction, error) {
	return store.QueryAll(ctx, q, "list money transactions with lines", scanTransaction, `
		SELECT `+transactionColumns+` FROM money_transactions
		WHERE outside_ref = ANY($1::text[]) OR parent_ref = ANY($1::text[]) ORDER BY id`, refs)
}

// listSpent returns what was spent, as a transaction or a line of a split
// that is in a category, from one day up to and not including another.
// A transfer is not spending.
func listSpent(ctx context.Context, q store.Querier, from, until dates.Date) ([]transaction, error) {
	return store.QueryAll(ctx, q, fmt.Sprintf("list money spending from %s", from), scanTransaction, `
		SELECT `+transactionColumns+` FROM money_transactions
		WHERE happened_on >= $1 AND happened_on < $2 AND amount_milli < 0 AND category_ref <> ''
		  AND transfer_account_ref = ''
		ORDER BY happened_on, id`, from, until)
}

const transactionColumns = `outside_ref, parent_ref, account_ref, happened_on, amount_milli, payee_ref, payee_name,
	category_ref, category_name, memo, cleared, approved, transfer_account_ref`

func scanTransaction(row store.Row) (transaction, error) {
	var t transaction
	var cleared string
	err := row.Scan(&t.Ref, &t.ParentRef, &t.AccountRef, &t.On, &t.AmountMilli, &t.PayeeRef, &t.PayeeName,
		&t.CategoryRef, &t.CategoryName, &t.Memo, &cleared, &t.Approved, &t.TransferAccountRef)
	t.Cleared = source.Cleared(cleared)
	return t, err
}

// scheduled is a transaction that is set to come.
type scheduled struct {
	// ParentRef is the scheduled transaction this is a line of, "" for one
	// that is not a line.
	Ref, ParentRef, AccountRef string
	FirstOn, NextOn            dates.Date
	Every                      source.Frequency
	AmountMilli                int64
	PayeeRef, PayeeName        string
	CategoryRef, CategoryName  string
	Memo                       string
}

// saveScheduled writes a scheduled transaction.
func saveScheduled(ctx context.Context, q store.Querier, s *scheduled, at time.Time) error {
	return store.Exec(ctx, q, "save money scheduled", `
		INSERT INTO money_scheduled
			(outside_ref, parent_ref, account_ref, first_on, next_on, frequency, amount_milli, payee_ref, payee_name,
			 category_ref, category_name, memo, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $13)
		ON CONFLICT (outside_ref) DO UPDATE
		SET parent_ref = EXCLUDED.parent_ref, account_ref = EXCLUDED.account_ref, first_on = EXCLUDED.first_on,
		    next_on = EXCLUDED.next_on, frequency = EXCLUDED.frequency, amount_milli = EXCLUDED.amount_milli,
		    payee_ref = EXCLUDED.payee_ref, payee_name = EXCLUDED.payee_name, category_ref = EXCLUDED.category_ref,
		    category_name = EXCLUDED.category_name, memo = EXCLUDED.memo, updated_at = EXCLUDED.updated_at`,
		s.Ref, s.ParentRef, s.AccountRef, s.FirstOn, s.NextOn, string(s.Every), s.AmountMilli, s.PayeeRef, s.PayeeName,
		s.CategoryRef, s.CategoryName, s.Memo, at)
}

// listScheduled returns what is scheduled, the soonest first.
func listScheduled(ctx context.Context, q store.Querier) ([]scheduled, error) {
	return store.QueryAll(ctx, q, "list money scheduled", func(row store.Row) (scheduled, error) {
		var s scheduled
		var every string
		err := row.Scan(&s.Ref, &s.ParentRef, &s.AccountRef, &s.FirstOn, &s.NextOn, &every, &s.AmountMilli, &s.PayeeRef,
			&s.PayeeName, &s.CategoryRef, &s.CategoryName, &s.Memo)
		s.Every = source.Frequency(every)
		return s, err
	}, `SELECT outside_ref, parent_ref, account_ref, first_on, next_on, frequency, amount_milli, payee_ref, payee_name,
		       category_ref, category_name, memo
		FROM money_scheduled ORDER BY next_on, id`)
}

// deleteScheduledExcept removes what is no longer scheduled.
func deleteScheduledExcept(ctx context.Context, q store.Querier, refs []string) error {
	return store.Exec(ctx, q, "delete money scheduled that are gone",
		`DELETE FROM money_scheduled WHERE outside_ref <> ALL($1::text[])`, refs)
}

// kept is how many of each thing is kept.
type kept struct {
	Accounts, Payees, Transactions, Scheduled int
}

// countKept counts what is kept. A split counts once.
func countKept(ctx context.Context, q store.Querier) (kept, error) {
	return store.QueryOne(ctx, q, "count money kept", func(row store.Row) (kept, error) {
		var k kept
		err := row.Scan(&k.Accounts, &k.Payees, &k.Transactions, &k.Scheduled)
		return k, err
	}, `SELECT (SELECT count(id) FROM money_accounts), (SELECT count(id) FROM money_payees),
		(SELECT count(id) FROM money_transactions WHERE parent_ref = ''), (SELECT count(id) FROM money_scheduled WHERE parent_ref = '')`)
}

// waiting is how much in the ledger waits for a parent.
type waiting struct {
	Unapproved, Uncategorized int
}

// countWaiting counts the transactions not yet approved, and the
// transactions and lines in an account on the budget with no category. A
// split is counted by its lines, not itself; a transfer needs no category.
func countWaiting(ctx context.Context, q store.Querier) (waiting, error) {
	return store.QueryOne(ctx, q, "count money waiting", func(row store.Row) (waiting, error) {
		var w waiting
		err := row.Scan(&w.Unapproved, &w.Uncategorized)
		return w, err
	}, `SELECT
		(SELECT count(id) FROM money_transactions WHERE parent_ref = '' AND NOT approved),
		(SELECT count(t.id) FROM money_transactions t
		 JOIN money_accounts a ON a.outside_ref = t.account_ref AND a.on_budget
		 WHERE t.category_ref = '' AND t.transfer_account_ref = ''
		   AND NOT EXISTS (SELECT 1 FROM money_transactions l WHERE l.parent_ref <> '' AND l.parent_ref = t.outside_ref))`)
}

// waits is one transaction that waits for a parent.
type waits struct {
	Ref, Payee, PayeeRef, Reason string
	On                           dates.Date
	AmountMilli                  int64
}

// listWaiting returns the newest transactions that wait for a parent, up to
// limit: one with no category (a transfer needs none, and a split is judged by
// its lines) says so before one that is only not approved.
func listWaiting(ctx context.Context, q store.Querier, limit int) ([]waits, error) {
	return store.QueryAll(ctx, q, "list money waiting", func(row store.Row) (waits, error) {
		var w waits
		err := row.Scan(&w.Ref, &w.Payee, &w.PayeeRef, &w.On, &w.AmountMilli, &w.Reason)
		return w, err
	}, `SELECT outside_ref, payee_name, payee_ref, happened_on, amount_milli,
		       CASE WHEN bare THEN 'uncategorized' ELSE 'unapproved' END
		FROM (SELECT t.outside_ref, t.payee_name, t.payee_ref, t.happened_on, t.amount_milli, t.id, t.approved,
		             (t.category_ref = '' AND t.transfer_account_ref = ''
		              AND EXISTS (SELECT 1 FROM money_accounts a WHERE a.outside_ref = t.account_ref AND a.on_budget)
		              AND NOT EXISTS (SELECT 1 FROM money_transactions l
		                              WHERE l.parent_ref <> '' AND l.parent_ref = t.outside_ref)) AS bare
		      FROM money_transactions t WHERE t.parent_ref = '') w
		WHERE bare OR NOT approved
		ORDER BY happened_on DESC, id DESC
		LIMIT $1`, limit)
}

// earlier is one earlier payment to a payee.
type earlier struct {
	On          dates.Date
	AmountMilli int64
}

// listEarlierPayments returns the newest two payments out to a payee before a
// day, the newest first. A split counts by its whole, not its lines.
func listEarlierPayments(ctx context.Context, q store.Querier, payeeRef string, before dates.Date) ([]earlier, error) {
	return store.QueryAll(ctx, q, "list money earlier payments", func(row store.Row) (earlier, error) {
		var e earlier
		err := row.Scan(&e.On, &e.AmountMilli)
		return e, err
	}, `SELECT happened_on, amount_milli FROM money_transactions
		WHERE payee_ref = $1 AND payee_ref <> '' AND parent_ref = '' AND amount_milli < 0 AND happened_on < $2
		ORDER BY happened_on DESC, id DESC LIMIT 2`, payeeRef, before)
}

// What a parent can say a category is, whatever its target makes it.
// chosenTarget is not kept: it is what a category with no row is.
const (
	chosenTarget   = "target"
	chosenSpending = "spending"
	chosenBuilding = "building"
)

// listCategoryKinds returns what the parents have said each category is, by
// the app's id for it.
func listCategoryKinds(ctx context.Context, q store.Querier) (map[string]string, error) {
	type chosen struct{ Ref, Kind string }
	rows, err := store.QueryAll(ctx, q, "list money category kinds", func(row store.Row) (chosen, error) {
		var c chosen
		err := row.Scan(&c.Ref, &c.Kind)
		return c, err
	}, `SELECT outside_ref, kind FROM money_category_kinds ORDER BY outside_ref`)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, r := range rows {
		out[r.Ref] = r.Kind
	}
	return out, nil
}

// setCategoryKind keeps what a parent says a category is: chosenSpending,
// chosenBuilding, or chosenTarget to leave it to its target.
func setCategoryKind(ctx context.Context, q store.Querier, ref, kind string, at time.Time) error {
	if kind == chosenTarget {
		return store.Exec(ctx, q, "forget money category kind", `
			DELETE FROM money_category_kinds WHERE outside_ref = $1`, ref)
	}
	return store.Exec(ctx, q, "set money category kind", `
		INSERT INTO money_category_kinds (outside_ref, kind, created_at, updated_at)
		VALUES ($1, $2, $3, $3)
		ON CONFLICT (outside_ref) DO UPDATE SET kind = EXCLUDED.kind, updated_at = EXCLUDED.updated_at`,
		ref, kind, at)
}

// dayTotal is what one day's rows add up to, in thousandths.
type dayTotal struct {
	On          dates.Date
	AmountMilli int64
}

// listAccountDayTotals adds up an account's own rows by the day they happened
// on, from a day on. A split's lines are left out: they repeat the amount of
// the row that holds them.
func listAccountDayTotals(ctx context.Context, q store.Querier, accountRef string, from dates.Date) ([]dayTotal, error) {
	return store.QueryAll(ctx, q, "list money account day totals", func(row store.Row) (dayTotal, error) {
		var d dayTotal
		err := row.Scan(&d.On, &d.AmountMilli)
		return d, err
	}, `SELECT happened_on, sum(amount_milli)::bigint FROM money_transactions
		WHERE account_ref = $1 AND parent_ref = '' AND happened_on >= $2
		GROUP BY happened_on ORDER BY happened_on`, accountRef, from)
}

// listSpendingByDay adds up what went out of some categories by the day, for
// the days from one to another. A category counts through the lines of a
// split and through a transaction that has none; a split's own row names no
// category. Money out counts up and a refund counts down. When groupRefs is
// not empty, a category counts when its row for the month of the transaction
// is in one of those groups; a month read before groups were kept (no group id
// yet) takes the category's group from the nearest later month that has one.
func listSpendingByDay(
	ctx context.Context, q store.Querier, categoryRefs, groupRefs []string, from, to dates.Date,
) ([]dayTotal, error) {
	return store.QueryAll(ctx, q, "list money spending by day", func(row store.Row) (dayTotal, error) {
		var d dayTotal
		err := row.Scan(&d.On, &d.AmountMilli)
		return d, err
	}, `SELECT t.happened_on, (-sum(t.amount_milli))::bigint FROM money_transactions t
		WHERE t.happened_on BETWEEN $1 AND $2 AND t.category_ref <> ''
		  AND (t.category_ref = ANY($3::text[]) OR EXISTS (
		        SELECT 1 FROM money_categories c
		        WHERE c.outside_ref = t.category_ref AND c.month = date_trunc('month', t.happened_on)::date
		          AND (CASE WHEN c.group_ref <> '' THEN c.group_ref ELSE (
		                SELECT n.group_ref FROM money_categories n
		                WHERE n.outside_ref = c.outside_ref AND n.month > c.month AND n.group_ref <> ''
		                ORDER BY n.month LIMIT 1) END) = ANY($4::text[])))
		  AND NOT EXISTS (SELECT 1 FROM money_transactions l WHERE l.parent_ref = t.outside_ref AND t.parent_ref = '')
		GROUP BY t.happened_on ORDER BY t.happened_on`, from, to, categoryRefs, groupRefs)
}

// ledgerReadWhole says whether the ledger has ever been read whole.
func ledgerReadWhole(ctx context.Context, q store.Querier) (bool, error) {
	reads, err := listReads(ctx, q)
	if err != nil {
		return false, err
	}
	r, ok := reads[readTransactions]
	return ok && r.FilledAt != nil, nil
}

// listKeptRefs returns the categories and the groups that are in the latest
// month kept.
func listKeptRefs(ctx context.Context, q store.Querier) (categories, groups map[string]bool, err error) {
	rows, err := store.QueryAll(ctx, q, "list kept money refs", func(row store.Row) ([2]string, error) {
		var r [2]string
		err := row.Scan(&r[0], &r[1])
		return r, err
	}, `SELECT outside_ref, group_ref FROM money_categories
		WHERE month = (SELECT max(month) FROM money_categories)`)
	if err != nil {
		return nil, nil, err
	}
	categories, groups = map[string]bool{}, map[string]bool{}
	for _, r := range rows {
		categories[r[0]] = true
		if r[1] != "" {
			groups[r[1]] = true
		}
	}
	return categories, groups, nil
}

// targetedCategory is a category of the latest month kept, with what the
// budget aims for it, for a suggested limit.
type targetedCategory struct {
	Ref, GroupRef string
	Target        source.Target
}

// listTargets returns every category of the latest month kept, hidden or not,
// with its target.
func listTargets(ctx context.Context, q store.Querier) ([]targetedCategory, error) {
	return store.QueryAll(ctx, q, "list money targets", func(row store.Row) (targetedCategory, error) {
		var c targetedCategory
		var kind string
		var milli int64
		var every int
		err := row.Scan(&c.Ref, &c.GroupRef, &kind, &milli, &every)
		c.Target = source.Target{Kind: source.TargetKind(kind), AmountMilli: milli, EveryMonths: every}
		return c, err
	}, `SELECT outside_ref, group_ref, target_kind, target_milli, target_every_months FROM money_categories
		WHERE month = (SELECT max(month) FROM money_categories)`)
}

// checkinRow is one month's check-in as kept.
type checkinRow struct {
	ID       int64
	Finished bool
}

// findCheckin reads a month's check-in; ok is false when none was started.
func findCheckin(ctx context.Context, q store.Querier, month string) (row checkinRow, ok bool, err error) {
	rows, err := store.QueryAll(ctx, q, "find money check-in", func(r store.Row) (checkinRow, error) {
		var c checkinRow
		err := r.Scan(&c.ID, &c.Finished)
		return c, err
	}, `SELECT id, finished_at IS NOT NULL FROM money_checkins WHERE month = $1`, month)
	if err != nil || len(rows) == 0 {
		return checkinRow{}, false, err
	}
	return rows[0], true, nil
}

// listCheckinNotes reads a month's notes, in the steps' order. A month with
// no check-in has none.
func listCheckinNotes(ctx context.Context, q store.Querier, month string) ([]wire.MoneyCheckinNote, error) {
	return store.QueryAll(ctx, q, "list money check-in notes", func(r store.Row) (wire.MoneyCheckinNote, error) {
		var n wire.MoneyCheckinNote
		err := r.Scan(&n.Step, &n.Body, &n.WrittenBy)
		return n, err
	}, `SELECT n.step, n.body, n.written_by_id
		FROM money_checkin_notes n JOIN money_checkins c ON c.id = n.checkin_id
		WHERE c.month = $1
		ORDER BY array_position(ARRAY['goals','budget','savings','waiting'], n.step)`, month)
}

// startCheckin makes sure a month's check-in exists and returns its id.
func startCheckin(ctx context.Context, q store.Querier, month string, by *int64, at time.Time) (int64, error) {
	return store.QueryOne(ctx, q, "start money check-in", func(r store.Row) (int64, error) {
		var id int64
		err := r.Scan(&id)
		return id, err
	}, `INSERT INTO money_checkins (month, started_by_id, started_at) VALUES ($1, $2, $3)
		ON CONFLICT (month) DO UPDATE SET month = EXCLUDED.month
		RETURNING id`, month, by, at)
}

// setCheckinNote keeps a step's note; an empty body takes it away.
func setCheckinNote(ctx context.Context, q store.Querier, id int64, step, body string, by *int64, at time.Time) error {
	if body == "" {
		return store.Exec(ctx, q, "delete money check-in note",
			`DELETE FROM money_checkin_notes WHERE checkin_id = $1 AND step = $2`, id, step)
	}
	return store.Exec(ctx, q, "set money check-in note", `INSERT INTO money_checkin_notes
		(checkin_id, step, body, written_by_id, updated_at) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (checkin_id, step) DO UPDATE
		SET body = EXCLUDED.body, written_by_id = EXCLUDED.written_by_id, updated_at = EXCLUDED.updated_at`,
		id, step, body, by, at)
}

// finishCheckin marks a check-in finished; finishing twice keeps the first.
func finishCheckin(ctx context.Context, q store.Querier, id int64, by *int64, at time.Time) error {
	return store.Exec(ctx, q, "finish money check-in",
		`UPDATE money_checkins SET finished_at = $2, finished_by_id = $3 WHERE id = $1 AND finished_at IS NULL`,
		id, at, by)
}

// listLatestCategories returns the categories of the latest kept month not
// after this one that the budget does not hide, of those named by the
// budget's own ids, in the budget's order. A new month is not kept until
// the first sync in it, so until then it is the month before. A ref with no
// row that month is left out.
func listLatestCategories(ctx context.Context, q store.Querier, this dates.Date, refs []string) ([]category, error) {
	return store.QueryAll(ctx, q, fmt.Sprintf("list money categories up to %s", this), scanCategory, `
		SELECT `+categoryColumns+` FROM money_categories
		WHERE month = (SELECT max(month) FROM money_categories WHERE month <= $1)
		  AND outside_ref = ANY($2) AND NOT hidden
		ORDER BY sort_order, id`, this, refs)
}
