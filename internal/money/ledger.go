package money

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strconv"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The ledger is the rest of the budget: accounts, payees, the year's
// transactions and what is scheduled. YNAB counts every change it makes
// ("server knowledge"); a read that says how far the last one got is sent
// only what changed since, a deleted thing included. So the first read is
// everything and each one after is small.

// ynabAccount, ynabPayee, ynabTransaction, ynabLine and ynabScheduled are
// these things as YNAB sends them (its OpenAPI document, 1.95).
type ynabAccount struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	OnBudget  bool   `json:"on_budget"`
	Closed    bool   `json:"closed"`
	Balance   int64  `json:"balance"`
	Cleared   int64  `json:"cleared_balance"`
	Uncleared int64  `json:"uncleared_balance"`
	Deleted   bool   `json:"deleted"`
}

type ynabPayee struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	TransferAccountID *string `json:"transfer_account_id"`
	Deleted           bool    `json:"deleted"`
}

type ynabLine struct {
	ID                string  `json:"id"`
	Amount            int64   `json:"amount"`
	Memo              *string `json:"memo"`
	PayeeID           *string `json:"payee_id"`
	PayeeName         *string `json:"payee_name"`
	CategoryID        *string `json:"category_id"`
	CategoryName      *string `json:"category_name"`
	TransferAccountID *string `json:"transfer_account_id"`
	Deleted           bool    `json:"deleted"`
}

type ynabTransaction struct {
	ynabLine
	Date      string     `json:"date"`
	Cleared   string     `json:"cleared"`
	Approved  bool       `json:"approved"`
	FlagColor *string    `json:"flag_color"`
	AccountID string     `json:"account_id"`
	Lines     []ynabLine `json:"subtransactions"`
}

type ynabScheduled struct {
	ID           string  `json:"id"`
	DateFirst    string  `json:"date_first"`
	DateNext     string  `json:"date_next"`
	Frequency    string  `json:"frequency"`
	Amount       int64   `json:"amount"`
	Memo         *string `json:"memo"`
	AccountID    string  `json:"account_id"`
	PayeeName    *string `json:"payee_name"`
	CategoryName *string `json:"category_name"`
	Deleted      bool    `json:"deleted"`
}

// ledgerAnswer is any of YNAB's lists with how far it got.
type ledgerAnswer struct {
	Data struct {
		Accounts     []ynabAccount     `json:"accounts"`
		Payees       []ynabPayee       `json:"payees"`
		Transactions []ynabTransaction `json:"transactions"`
		Scheduled    []ynabScheduled   `json:"scheduled_transactions"`
		Knowledge    int64             `json:"server_knowledge"`
	} `json:"data"`
}

// ledger is one read of the ledger: where it reads, what it has found.
type ledger struct {
	s      *Service
	conn   *outside.Conn
	plan   string
	budget string
	reads  map[string]read
	report *home.SyncReport
}

// since reads one kind of thing from where the last read of it stopped.
func (l *ledger) since(ctx context.Context, kind, path string, query url.Values) (ledgerAnswer, error) {
	var answer ledgerAnswer
	if known := l.reads[kind].Knowledge; known > 0 {
		query.Set("last_knowledge_of_server", strconv.FormatInt(known, 10))
	}
	address := l.plan + path
	if len(query) > 0 {
		address += "?" + query.Encode()
	}
	if err := l.conn.JSON(ctx, outside.Call{URL: address}, &answer); err != nil {
		return answer, fmt.Errorf("money: pull %s: %w", kind, err)
	}
	return answer, nil
}

// keep runs one kind's writes and records how far its read got, together.
func (l *ledger) keep(ctx context.Context, kind string, knowledge int64, write func(tx store.Tx) error) error {
	err := l.s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := write(tx); err != nil {
			return err
		}
		if kind == "" {
			return nil
		}
		return saveRead(ctx, tx, kind, read{Budget: l.budget, Knowledge: knowledge}, l.s.deps.Clock.Now())
	})
	if err != nil {
		return fmt.Errorf("money: keep %s: %w", kind, err)
	}
	return nil
}

// note counts one thing that was fetched and written, and says which.
func (l *ledger) note(change home.Change) {
	l.report.Changed++
	l.report.Changes = append(l.report.Changes, change)
}

// gone notes the things that were removed.
func (l *ledger) gone(what string, names []string) {
	for _, name := range names {
		if name != "" {
			l.note(home.Removed(what, name, ""))
		}
	}
}

// written is the change a write was: an addition or a change.
func written(isNew bool, what, name, in string) home.Change {
	if isNew {
		return home.Added(what, name, in)
	}
	return home.Altered(what, name, in)
}

func (l *ledger) accounts(ctx context.Context) (map[string]string, error) {
	got, err := l.since(ctx, readAccounts, "/accounts", url.Values{})
	if err != nil {
		return nil, err
	}
	err = l.keep(ctx, readAccounts, got.Data.Knowledge, func(tx store.Tx) error {
		var deleted []string
		for _, a := range got.Data.Accounts {
			l.report.Fetched++
			if a.Deleted {
				deleted = append(deleted, a.ID)
				continue
			}
			row := account{
				Ref: a.ID, Name: outside.Clip(a.Name, 200), Kind: outside.Clip(a.Type, 40), OnBudget: a.OnBudget,
				Closed: a.Closed, BalanceMilli: a.Balance, ClearedMilli: a.Cleared, UnclearedMilli: a.Uncleared,
			}
			isNew, err := saveAccount(ctx, tx, &row, l.s.deps.Clock.Now())
			if err != nil {
				return err
			}
			// A balance moves with every transaction; only a new account
			// is worth a line.
			if isNew {
				l.note(home.Added("account", row.Name, ""))
			} else {
				l.report.Changed++
			}
		}
		names, err := deleteAccounts(ctx, tx, deleted)
		l.gone("account", names)
		return err
	})
	if err != nil {
		return nil, err
	}
	all, err := listAccounts(ctx, l.s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("money: pull accounts: %w", err)
	}
	names := make(map[string]string, len(all))
	for _, a := range all {
		names[a.Ref] = a.Name
	}
	return names, nil
}

func (l *ledger) payees(ctx context.Context) error {
	got, err := l.since(ctx, readPayees, "/payees", url.Values{})
	if err != nil {
		return err
	}
	return l.keep(ctx, readPayees, got.Data.Knowledge, func(tx store.Tx) error {
		var deleted []string
		for _, p := range got.Data.Payees {
			l.report.Fetched++
			if p.Deleted {
				deleted = append(deleted, p.ID)
				continue
			}
			row := payee{Ref: p.ID, Name: outside.Clip(p.Name, 300), TransferAccountRef: deref(p.TransferAccountID)}
			isNew, err := savePayee(ctx, tx, &row, l.s.deps.Clock.Now())
			if err != nil {
				return err
			}
			l.note(written(isNew, "payee", row.Name, ""))
		}
		names, err := deletePayees(ctx, tx, deleted)
		l.gone("payee", names)
		return err
	})
}

// transactions reads what changed among the transactions from a day on. A
// split is kept as its transaction and a row for each line; a changed
// transaction's lines are written afresh.
func (l *ledger) transactions(ctx context.Context, from dates.Date, accounts map[string]string) error {
	got, err := l.since(ctx, readTransactions, "/transactions", url.Values{"since_date": {from.String()}})
	if err != nil {
		return err
	}
	return l.keep(ctx, readTransactions, got.Data.Knowledge, func(tx store.Tx) error {
		var deleted, changed []string
		for i := range got.Data.Transactions {
			l.report.Fetched++
			if t := &got.Data.Transactions[i]; t.Deleted {
				deleted = append(deleted, t.ID)
			} else {
				changed = append(changed, t.ID)
			}
		}
		names, err := deleteTransactions(ctx, tx, deleted)
		if err != nil {
			return err
		}
		l.gone("transaction", names)
		if err := deleteLines(ctx, tx, changed); err != nil {
			return err
		}
		for i := range got.Data.Transactions {
			t := &got.Data.Transactions[i]
			on, err := dates.Parse(t.Date)
			if t.Deleted || err != nil || on.Before(from) {
				continue
			}
			row := asTransaction(&t.ynabLine, "", t.AccountID, on)
			row.Cleared, row.Approved, row.Flag = t.Cleared, t.Approved, outside.Clip(deref(t.FlagColor), 20)
			isNew, err := saveTransaction(ctx, tx, &row, l.s.deps.Clock.Now())
			if err != nil {
				return err
			}
			// Who was paid and from which account, never how much.
			l.note(written(isNew, "transaction", row.PayeeName, accounts[t.AccountID]))
			for j := range t.Lines {
				if t.Lines[j].Deleted {
					continue
				}
				line := asTransaction(&t.Lines[j], t.ID, t.AccountID, on)
				line.Cleared, line.Approved = t.Cleared, t.Approved
				if line.PayeeName == "" {
					line.PayeeRef, line.PayeeName = row.PayeeRef, row.PayeeName
				}
				if _, err := saveTransaction(ctx, tx, &line, l.s.deps.Clock.Now()); err != nil {
					return err
				}
			}
		}
		// A year is kept, so the oldest days fall off as it moves.
		_, err = deleteTransactionsBefore(ctx, tx, from)
		return err
	})
}

// asTransaction is a transaction or a line of one, as it is kept.
func asTransaction(t *ynabLine, parent, accountRef string, on dates.Date) transaction {
	return transaction{
		Ref: t.ID, ParentRef: parent, AccountRef: accountRef, On: on, AmountMilli: t.Amount,
		PayeeRef: deref(t.PayeeID), PayeeName: outside.Clip(deref(t.PayeeName), 300),
		CategoryRef: deref(t.CategoryID), CategoryName: outside.Clip(deref(t.CategoryName), 200),
		Memo: outside.Clip(deref(t.Memo), 600), Cleared: "uncleared", TransferAccountRef: deref(t.TransferAccountID),
	}
}

// scheduled reads all that is scheduled and makes the table match: there
// are few, and what is next moves each time one comes due.
func (l *ledger) scheduled(ctx context.Context) error {
	var got ledgerAnswer
	if err := l.conn.JSON(ctx, outside.Call{URL: l.plan + "/scheduled_transactions"}, &got); err != nil {
		return fmt.Errorf("money: pull scheduled: %w", err)
	}
	return l.keep(ctx, "", 0, func(tx store.Tx) error {
		before, err := listScheduled(ctx, tx)
		if err != nil {
			return err
		}
		was := make(map[string]*scheduled, len(before))
		for i := range before {
			was[before[i].Ref] = &before[i]
		}
		refs := []string{}
		for _, s := range got.Data.Scheduled {
			first, errFirst := dates.Parse(s.DateFirst)
			next, errNext := dates.Parse(s.DateNext)
			if s.Deleted || errFirst != nil || errNext != nil {
				continue
			}
			l.report.Fetched++
			refs = append(refs, s.ID)
			row := scheduled{
				Ref: s.ID, AccountRef: s.AccountID, FirstOn: first, NextOn: next, Frequency: outside.Clip(s.Frequency, 40),
				AmountMilli: s.Amount, PayeeName: outside.Clip(deref(s.PayeeName), 300),
				CategoryName: outside.Clip(deref(s.CategoryName), 200), Memo: outside.Clip(deref(s.Memo), 600),
			}
			old, had := was[s.ID]
			if had && old.same(&row) {
				continue
			}
			if err := saveScheduled(ctx, tx, &row, l.s.deps.Clock.Now()); err != nil {
				return err
			}
			l.note(written(!had, "scheduled", row.PayeeName, row.CategoryName))
		}
		for i := range before {
			if _, still := was[before[i].Ref]; still && !slices.Contains(refs, before[i].Ref) {
				l.note(home.Removed("scheduled", before[i].PayeeName, before[i].CategoryName))
			}
		}
		return deleteScheduledExcept(ctx, tx, refs)
	})
}

// pullLedger reads the accounts, payees, transactions since a day and what
// is scheduled.
func (s *Service) pullLedger(
	ctx context.Context, conn *outside.Conn, plan string, from dates.Date, reads map[string]read, report *home.SyncReport,
) error {
	l := &ledger{s: s, conn: conn, plan: plan, budget: conn.Setting("budget"), reads: reads, report: report}
	accounts, err := l.accounts(ctx)
	if err != nil {
		return err
	}
	if err := l.payees(ctx); err != nil {
		return err
	}
	if err := l.transactions(ctx, from, accounts); err != nil {
		return err
	}
	return l.scheduled(ctx)
}
