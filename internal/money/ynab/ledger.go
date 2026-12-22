package ynab

import (
	"context"
	"fmt"
	"net/url"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// The ledger is the accounts, payees, transactions and what is scheduled.
// YNAB counts every change it makes ("server knowledge"); a read that says
// how far the last one got is sent only what changed since, a deleted thing
// included. That count is the cursor Money keeps.
//
// What YNAB sends as changed is not always what it would send whole. When
// a bank's transaction is matched to one entered by hand, YNAB keeps both
// and shows one. A whole read brings only the one that shows; a read of
// changes brings the hidden one too, not marked as deleted (seen against a
// real budget: 61 of them in a year). Keeping it would count that money
// twice. So when a read of changes brings a matched transaction Money does
// not keep, the transactions are read whole at once instead. A changed
// transaction does come with all its lines, changed or not.

// account, payee, line, transaction and scheduled are these things as
// YNAB sends them (its OpenAPI document, 1.95).
type account struct {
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

type payee struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	TransferAccountID *string `json:"transfer_account_id"`
	Deleted           bool    `json:"deleted"`
}

type line struct {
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

type transaction struct {
	line
	Date      string  `json:"date"`
	Cleared   string  `json:"cleared"`
	Approved  bool    `json:"approved"`
	MatchedID *string `json:"matched_transaction_id"`
	AccountID string  `json:"account_id"`
	Lines     []line  `json:"subtransactions"`
}

type scheduled struct {
	ID           string  `json:"id"`
	DateFirst    string  `json:"date_first"`
	DateNext     string  `json:"date_next"`
	Frequency    string  `json:"frequency"`
	Amount       int64   `json:"amount"`
	Memo         *string `json:"memo"`
	AccountID    string  `json:"account_id"`
	PayeeID      *string `json:"payee_id"`
	PayeeName    *string `json:"payee_name"`
	CategoryID   *string `json:"category_id"`
	CategoryName *string `json:"category_name"`
	Deleted      bool    `json:"deleted"`
	Lines        []line  `json:"subtransactions"`
}

// answer is any of YNAB's lists with how far it got.
type answer struct {
	Data struct {
		Accounts     []account     `json:"accounts"`
		Payees       []payee       `json:"payees"`
		Transactions []transaction `json:"transactions"`
		Scheduled    []scheduled   `json:"scheduled_transactions"`
		Knowledge    int64         `json:"server_knowledge"`
	} `json:"data"`
}

// read reads one kind: whole from "", or the changes since a cursor.
func (r *reader) read(ctx context.Context, kind, path string, query url.Values, from source.Cursor) (answer, error) {
	var got answer
	if from != "" {
		query.Set("last_knowledge_of_server", knowledge(from))
	}
	address := r.plan + path
	if len(query) > 0 {
		address += "?" + query.Encode()
	}
	if err := r.conn.JSON(ctx, outside.Call{URL: address, Large: from == ""}, &got); err != nil {
		return got, fmt.Errorf("ynab: %s: %w", kind, err)
	}
	return got, nil
}

// Accounts reads the accounts.
func (r *reader) Accounts(ctx context.Context, from source.Cursor) (source.Batch[source.Account], error) {
	got, err := r.read(ctx, "accounts", "/accounts", url.Values{}, from)
	if err != nil {
		return source.Batch[source.Account]{}, err
	}
	out := source.Batch[source.Account]{Whole: from == "", Cursor: cursor(got.Data.Knowledge)}
	for _, a := range got.Data.Accounts {
		if a.Deleted {
			out.Deleted = append(out.Deleted, a.ID)
			continue
		}
		out.Items = append(out.Items, source.Account{
			Ref: a.ID, Name: a.Name, Kind: accountKind(a.Type), OnBudget: a.OnBudget, Closed: a.Closed,
			BalanceMilli: a.Balance, ClearedMilli: a.Cleared, UnclearedMilli: a.Uncleared,
		})
	}
	return out, nil
}

// Payees reads who is paid.
func (r *reader) Payees(ctx context.Context, from source.Cursor) (source.Batch[source.Payee], error) {
	got, err := r.read(ctx, "payees", "/payees", url.Values{}, from)
	if err != nil {
		return source.Batch[source.Payee]{}, err
	}
	out := source.Batch[source.Payee]{Whole: from == "", Cursor: cursor(got.Data.Knowledge)}
	for _, p := range got.Data.Payees {
		if p.Deleted {
			out.Deleted = append(out.Deleted, p.ID)
			continue
		}
		out.Items = append(out.Items, source.Payee{Ref: p.ID, Name: p.Name, TransferAccountRef: deref(p.TransferAccountID)})
	}
	return out, nil
}

// Transactions reads the transactions from a day on. A read of changes that
// brings a matched transaction Money does not keep is thrown away and the
// transactions are read whole instead (see the top of this file).
func (r *reader) Transactions(
	ctx context.Context, since dates.Date, from source.Cursor, kept source.Kept,
) (source.Batch[source.Transaction], error) {
	query := func() url.Values { return url.Values{"since_date": {since.String()}} }
	got, err := r.read(ctx, "transactions", "/transactions", query(), from)
	if err != nil {
		return source.Batch[source.Transaction]{}, err
	}
	if from != "" {
		unknown, err := bringsUnknownMatch(ctx, got.Data.Transactions, kept)
		if err != nil {
			return source.Batch[source.Transaction]{}, err
		}
		if unknown {
			from = ""
			if got, err = r.read(ctx, "transactions", "/transactions", query(), from); err != nil {
				return source.Batch[source.Transaction]{}, err
			}
		}
	}
	out := source.Batch[source.Transaction]{Whole: from == "", Cursor: cursor(got.Data.Knowledge)}
	for i := range got.Data.Transactions {
		t := &got.Data.Transactions[i]
		if t.Deleted {
			out.Deleted = append(out.Deleted, t.ID)
			continue
		}
		on, err := dates.Parse(t.Date)
		if err != nil {
			continue
		}
		row := source.Transaction{
			Line: asLine(&t.line), AccountRef: t.AccountID, On: on, Cleared: cleared(t.Cleared), Approved: t.Approved,
		}
		for j := range t.Lines {
			if !t.Lines[j].Deleted {
				row.Lines = append(row.Lines, asLine(&t.Lines[j]))
			}
		}
		out.Items = append(out.Items, row)
	}
	return out, nil
}

// bringsUnknownMatch says whether a read of changes brought a matched
// transaction Money does not keep.
func bringsUnknownMatch(ctx context.Context, changed []transaction, kept source.Kept) (bool, error) {
	matched := []string{}
	for i := range changed {
		if t := &changed[i]; !t.Deleted && deref(t.MatchedID) != "" {
			matched = append(matched, t.ID)
		}
	}
	if len(matched) == 0 {
		return false, nil
	}
	held, err := kept(ctx, matched)
	if err != nil {
		return false, fmt.Errorf("ynab: transactions: %w", err)
	}
	return len(held) < len(matched), nil
}

// asLine is a transaction or a line of one in Money's shape.
func asLine(l *line) source.Line {
	return source.Line{
		Ref: l.ID, AmountMilli: l.Amount, PayeeRef: deref(l.PayeeID), PayeeName: deref(l.PayeeName),
		CategoryRef: deref(l.CategoryID), CategoryName: deref(l.CategoryName), Memo: deref(l.Memo),
		TransferAccountRef: deref(l.TransferAccountID),
	}
}

// Scheduled reads everything set to come.
func (r *reader) Scheduled(ctx context.Context) ([]source.Scheduled, error) {
	var got answer
	if err := r.conn.JSON(ctx, outside.Call{URL: r.plan + "/scheduled_transactions"}, &got); err != nil {
		return nil, fmt.Errorf("ynab: scheduled: %w", err)
	}
	out := make([]source.Scheduled, 0, len(got.Data.Scheduled))
	for i := range got.Data.Scheduled {
		s := &got.Data.Scheduled[i]
		first, errFirst := dates.Parse(s.DateFirst)
		next, errNext := dates.Parse(s.DateNext)
		if s.Deleted || errFirst != nil || errNext != nil {
			continue
		}
		row := source.Scheduled{
			Ref: s.ID, AccountRef: s.AccountID, FirstOn: first, NextOn: next, Every: frequency(s.Frequency),
			AmountMilli: s.Amount, PayeeRef: deref(s.PayeeID), PayeeName: deref(s.PayeeName),
			CategoryRef: deref(s.CategoryID), CategoryName: deref(s.CategoryName), Memo: deref(s.Memo),
		}
		for j := range s.Lines {
			if l := &s.Lines[j]; !l.Deleted {
				row.Lines = append(row.Lines, source.ScheduledLine{
					Ref: l.ID, AmountMilli: l.Amount, PayeeName: deref(l.PayeeName),
					CategoryRef: deref(l.CategoryID), CategoryName: deref(l.CategoryName), Memo: deref(l.Memo),
				})
			}
		}
		out = append(out, row)
	}
	return out, nil
}
