package money

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The sync makes Money's tables match what a budget app answers, in the
// app's own order of things: the months, then the accounts, the payees,
// the transactions and what is scheduled. It knows nothing of any app but
// what source.Reader says, so every app is kept the same way.
//
// Each read is compared with what is kept before anything is written: a
// row that is already kept just so is left alone. So the log says what
// really changed, however much was read to find it out, and it says which
// thing and what about it, never how much.

// wholeEvery is how often each kind is read whole, whatever an app's cursor
// says: what a read of changes got wrong does not last past a day.
const wholeEvery = 24 * time.Hour

// pull reads the budget from one app and makes the tables match. This month
// and the last are read every time, since last month's numbers still
// settle; a month further back is read once, the first time it is found
// missing, and again once a day with everything else. The month is the
// household's, not the server's or the app's.
func (s *Service) pull(ctx context.Context, app source.App, key string, conn *outside.Conn) (home.SyncReport, error) {
	report := home.SyncReport{}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return report, fmt.Errorf("money: pull budget: %w", err)
	}
	this := local.Today.MonthStart()
	oldest := this.AddMonths(-monthsKept)
	id, err := budgetID(ctx, app, conn)
	if err != nil {
		return report, err
	}
	reader, err := app.Open(ctx, conn, id)
	if err != nil {
		return report, fmt.Errorf("money: open budget: %w", err)
	}
	// What was read from another budget, or another app, is not this one's.
	reads, err := listReads(ctx, s.deps.DB)
	if err != nil {
		return report, fmt.Errorf("money: pull budget: %w", err)
	}
	if len(reads) == 0 {
		// A budget with months and no read of any app is what a seed wrote:
		// it goes before the first real month comes in.
		if err := s.deps.DB.InTx(ctx, func(tx store.Tx) error { return deleteEverything(ctx, tx) }); err != nil {
			return report, fmt.Errorf("money: forget the sample budget: %w", err)
		}
	}
	for _, r := range reads {
		if r.App != key || r.Budget != id {
			if err := s.deps.DB.InTx(ctx, func(tx store.Tx) error { return deleteEverything(ctx, tx) }); err != nil {
				return report, fmt.Errorf("money: forget the other budget: %w", err)
			}
			reads = map[string]read{}
			break
		}
	}

	whole := isWholeDue(reads[readTransactions], s.deps.Clock.Now())
	months, err := reader.Months(ctx)
	if err != nil {
		return report, fmt.Errorf("money: pull months: %w", err)
	}
	kept, err := listMonths(ctx, s.deps.DB)
	if err != nil {
		return report, fmt.Errorf("money: pull budget: %w", err)
	}
	have := map[dates.Date]bool{}
	for _, m := range kept {
		have[m.Month] = true
	}
	// The latest month first, as a person reads back through the year.
	slices.SortFunc(months, func(a, b dates.Date) int { return b.Compare(a) })
	for _, month := range slices.Compact(months) {
		if month.Before(oldest) || month.After(this) {
			continue
		}
		if have[month] && month.Before(this.AddMonths(-1)) && !whole {
			// An older month that is already kept has all but stopped
			// moving: it is read again once a day, with the rest.
			continue
		}
		if err := s.pullMonth(ctx, reader, month, this, &report); err != nil {
			return report, fmt.Errorf("money: pull %s: %w", month, err)
		}
	}
	gone, err := deleteMonthsBefore(ctx, s.deps.DB, oldest)
	if err != nil {
		return report, fmt.Errorf("money: pull budget: %w", err)
	}
	report.Changed += gone

	l := &ledger{s: s, reader: reader, at: read{App: key, Budget: id}, reads: reads, report: &report}
	accounts, err := l.accounts(ctx)
	if err != nil {
		return report, err
	}
	if err := l.payees(ctx); err != nil {
		return report, err
	}
	if err := l.transactions(ctx, oldest, accounts); err != nil {
		return report, err
	}
	if err := l.scheduled(ctx); err != nil {
		return report, err
	}
	return report, s.noteWaiting(ctx)
}

// noticeWaiting is raised, for parents, while transactions wait for one of
// them: unapproved, or with no category. It carries how many and no
// amounts, and is cleared when none wait.
const noticeWaiting = ID + ".waiting"

// noteWaiting makes the parents' notice match what waits now. Money has no
// way to approve in the app, so it is read after each sync.
func (s *Service) noteWaiting(ctx context.Context) error {
	w, err := countWaiting(ctx, s.deps.DB)
	if err != nil {
		return fmt.Errorf("money: count what waits: %w", err)
	}
	n := w.Unapproved + w.Uncategorized
	if n == 0 {
		if err := kit.Clear(ctx, s.deps, noticeWaiting, ""); err != nil {
			return fmt.Errorf("money: clear the waiting notice: %w", err)
		}
		return nil
	}
	title := "Waiting for a parent"
	detail := fmt.Sprintf("%d transactions need a look.", n)
	if n == 1 {
		detail = "1 transaction needs a look."
	}
	if _, err := kit.Raise(ctx, s.deps, store.NoticeParams{Type: noticeWaiting, Title: title, Detail: detail, Count: n}, kit.ForParents()); err != nil {
		return fmt.Errorf("money: raise the waiting notice: %w", err)
	}
	return nil
}

// pullMonth reads one month's categories and makes its rows match.
func (s *Service) pullMonth(
	ctx context.Context, reader source.Reader, month, this dates.Date, report *home.SyncReport,
) error {
	answer, err := reader.Month(ctx, month)
	if err != nil {
		return err
	}
	got := answer.Categories
	// An app sends a month's categories in no promised order, so where one
	// comes says nothing: they are kept by group, then name.
	slices.SortStableFunc(got, func(a, b source.Category) int {
		return cmp.Or(cmp.Compare(a.Group, b.Group), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Ref, b.Ref))
	})
	// A change in an earlier month says which month.
	in := func(group string) string {
		if month == this {
			return group
		}
		return monthWords(month) + ", " + group
	}

	var fetched, changed int
	var changes []home.Change
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		fetched, changed, changes = 0, 0, nil
		kept, err := listCategories(ctx, tx, month)
		if err != nil {
			return err
		}
		before := make(map[string]*category, len(kept))
		for i := range kept {
			before[kept[i].Ref] = &kept[i]
		}
		refs := []string{}
		for order := range got {
			c := &got[order]
			if c.Ref == "" || c.Name == "" {
				continue
			}
			fetched++
			refs = append(refs, c.Ref)
			next := category{
				Ref: outside.Clip(c.Ref, 100), Month: month, GroupRef: outside.Clip(c.GroupRef, 100),
				Group: outside.Clip(c.Group, 120), Name: outside.Clip(c.Name, 120), Hidden: c.Hidden,
				BudgetedMilli: c.BudgetedMilli, SpentMilli: c.SpentMilli, BalanceMilli: c.BalanceMilli,
				TargetKind: c.Target.Kind, TargetMilli: max(c.Target.AmountMilli, 0),
				TargetPercent: min(max(c.Target.Percent, 0), 100), TargetEvery: min(max(c.Target.EveryMonths, 0), 120),
				TargetDue: dueOf(c.Target),
				SortOrder: order,
			}
			was, had := before[c.Ref]
			if had && was.same(&next) {
				continue
			}
			if _, err := saveCategory(ctx, tx, &next, s.deps.Clock.Now()); err != nil {
				return err
			}
			changed++
			// Which category, never how much.
			if had {
				change := home.Altered("category", next.Name, in(next.Group))
				change.How = was.differs(&next)
				changes = append(changes, change)
			} else {
				changes = append(changes, home.Added("category", next.Name, in(next.Group)))
			}
		}
		for i := range kept {
			if !slices.Contains(refs, kept[i].Ref) {
				changes = append(changes, home.Removed("category", kept[i].Name, in(kept[i].Group)))
			}
		}
		gone, err := deleteCategoriesExcept(ctx, tx, month, refs)
		if err != nil {
			return err
		}
		changed += gone
		// What came in is kept with the month and never said in the log,
		// not even that it changed.
		return saveIncome(ctx, tx, income{Month: month, IncomeMilli: answer.IncomeMilli}, s.deps.Clock.Now())
	})
	report.Fetched += fetched
	report.Changed += changed
	report.Changes = append(report.Changes, changes...)
	return err
}

// ledger is one read of the ledger: what it reads from, what it has found.
type ledger struct {
	s      *Service
	reader source.Reader
	// at is the app and budget being read, for what is recorded.
	at     read
	reads  map[string]read
	report *home.SyncReport
}

// isWholeDue says whether a read is due to be made whole: never read, or not
// read whole for a day.
func isWholeDue(r read, now time.Time) bool {
	return r.Cursor == "" || r.FilledAt == nil || now.Sub(*r.FilledAt) >= wholeEvery
}

// from is where a kind's next read starts: nothing, when it is due whole.
func (l *ledger) from(kind string) source.Cursor {
	if isWholeDue(l.reads[kind], l.s.deps.Clock.Now()) {
		return ""
	}
	return l.reads[kind].Cursor
}

// keep runs one kind's writes and records how far its read got, together.
func (l *ledger) keep(ctx context.Context, kind string, cursor source.Cursor, whole bool, write func(tx store.Tx) error) error {
	err := l.s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := write(tx); err != nil {
			return err
		}
		now := l.s.deps.Clock.Now()
		r := l.at
		r.Cursor, r.FilledAt = cursor, l.reads[kind].FilledAt
		if whole {
			r.FilledAt = &now
		}
		return saveRead(ctx, tx, kind, r, now)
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

// changed notes a row that was written: an addition, or a change with what
// about it changed.
func (l *ledger) changed(isNew bool, what, name, in, how string) {
	if isNew {
		l.note(home.Added(what, name, in))
		return
	}
	change := home.Altered(what, name, in)
	change.How = how
	l.note(change)
}

// differing joins the names of the aspects that differ: "renamed, closed".
func differing(aspects ...aspect) string {
	var how []string
	for _, each := range aspects {
		if each.differs {
			how = append(how, each.name)
		}
	}
	return strings.Join(how, ", ")
}

// aspect is one thing about a row that may differ from what is kept.
type aspect struct {
	differs bool
	name    string
}

// accounts reads the accounts and answers each one's name by its ref.
func (l *ledger) accounts(ctx context.Context) (map[string]string, error) {
	got, err := l.reader.Accounts(ctx, l.from(readAccounts))
	if err != nil {
		return nil, fmt.Errorf("money: pull accounts: %w", err)
	}
	err = l.keep(ctx, readAccounts, got.Cursor, got.Whole, func(tx store.Tx) error {
		kept, err := listAccounts(ctx, tx)
		if err != nil {
			return err
		}
		was := make(map[string]account, len(kept))
		for _, a := range kept {
			was[a.Ref] = a
		}
		l.report.Fetched += len(got.Items) + len(got.Deleted)
		refs := []string{}
		for _, a := range got.Items {
			row := a
			row.Ref, row.Name = outside.Clip(a.Ref, 100), outside.Clip(a.Name, 200)
			if !slices.Contains(source.AccountKinds, row.Kind) {
				row.Kind = source.AccountOtherAsset
			}
			refs = append(refs, row.Ref)
			old, had := was[row.Ref]
			if had && old == row {
				continue
			}
			if err := saveAccount(ctx, tx, &row, l.s.deps.Clock.Now()); err != nil {
				return err
			}
			l.changed(!had, "account", row.Name, "", differing(
				aspect{old.Name != row.Name, "renamed"}, aspect{old.Kind != row.Kind, "kind"},
				aspect{old.Closed != row.Closed, "closed or reopened"}, aspect{old.OnBudget != row.OnBudget, "on or off budget"},
				aspect{old.BalanceMilli != row.BalanceMilli || old.ClearedMilli != row.ClearedMilli ||
					old.UnclearedMilli != row.UnclearedMilli, "balance"}))
		}
		names, err := deleteAccounts(ctx, tx, got.Deleted)
		if err == nil && got.Whole {
			names, err = deleteAccountsExcept(ctx, tx, refs)
		}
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
	got, err := l.reader.Payees(ctx, l.from(readPayees))
	if err != nil {
		return fmt.Errorf("money: pull payees: %w", err)
	}
	return l.keep(ctx, readPayees, got.Cursor, got.Whole, func(tx store.Tx) error {
		kept, err := listPayees(ctx, tx)
		if err != nil {
			return err
		}
		was := make(map[string]payee, len(kept))
		for _, p := range kept {
			was[p.Ref] = p
		}
		l.report.Fetched += len(got.Items) + len(got.Deleted)
		refs := []string{}
		for _, p := range got.Items {
			row := payee{
				Ref: outside.Clip(p.Ref, 100), Name: outside.Clip(p.Name, 300),
				TransferAccountRef: outside.Clip(p.TransferAccountRef, 100),
			}
			refs = append(refs, row.Ref)
			old, had := was[row.Ref]
			if had && old == row {
				continue
			}
			if err := savePayee(ctx, tx, &row, l.s.deps.Clock.Now()); err != nil {
				return err
			}
			l.changed(!had, "payee", row.Name, "", differing(
				aspect{old.Name != row.Name, "renamed"}, aspect{old.TransferAccountRef != row.TransferAccountRef, "transfer"}))
		}
		names, err := deletePayees(ctx, tx, got.Deleted)
		if err == nil && got.Whole {
			names, err = deletePayeesExcept(ctx, tx, refs)
		}
		l.gone("payee", names)
		return err
	})
}

// differs says what about a transaction differs from another, in words.
// Never how much.
func (t *transaction) differs(o *transaction) string {
	return differing(
		aspect{t.On != o.On, "day"}, aspect{t.AmountMilli != o.AmountMilli, "amount"},
		aspect{t.PayeeRef != o.PayeeRef || t.PayeeName != o.PayeeName, "payee"},
		aspect{t.CategoryRef != o.CategoryRef || t.CategoryName != o.CategoryName, "category"},
		aspect{t.Memo != o.Memo, "memo"}, aspect{t.Cleared != o.Cleared, "cleared"},
		aspect{t.Approved != o.Approved, "approved"}, aspect{t.AccountRef != o.AccountRef, "account"},
		aspect{t.TransferAccountRef != o.TransferAccountRef, "transfer"})
}

// asTransaction is a transaction or a line of one, as it is kept.
func asTransaction(t *source.Transaction, l *source.Line, parent string) transaction {
	return transaction{
		Ref: outside.Clip(l.Ref, 100), ParentRef: parent, AccountRef: outside.Clip(t.AccountRef, 100), On: t.On,
		AmountMilli: l.AmountMilli, PayeeRef: outside.Clip(l.PayeeRef, 100), PayeeName: outside.Clip(l.PayeeName, 300),
		CategoryRef: outside.Clip(l.CategoryRef, 100), CategoryName: outside.Clip(l.CategoryName, 200),
		Memo: outside.Clip(l.Memo, 600), Cleared: cleared(t.Cleared), Approved: t.Approved,
		TransferAccountRef: outside.Clip(l.TransferAccountRef, 100),
	}
}

// cleared is an app's answer held to the three the table keeps.
func cleared(c source.Cleared) source.Cleared {
	if c == source.IsCleared || c == source.Reconciled {
		return c
	}
	return source.Uncleared
}

// transactions reads the transactions from a day on, whole or only what
// changed. A split is kept as its transaction and a row for each line; when
// either differs from what is kept, the transaction's lines are written
// afresh. A line with nobody paid of its own pays who its transaction pays.
func (l *ledger) transactions(ctx context.Context, from dates.Date, accounts map[string]string) error {
	got, err := l.reader.Transactions(ctx, from, l.from(readTransactions), func(ctx context.Context, refs []string) ([]string, error) {
		return listHeldTransactions(ctx, l.s.deps.DB, refs)
	})
	if err != nil {
		return fmt.Errorf("money: pull transactions: %w", err)
	}
	return l.keep(ctx, readTransactions, got.Cursor, got.Whole, func(tx store.Tx) error {
		l.report.Fetched += len(got.Items) + len(got.Deleted)
		names, err := deleteTransactions(ctx, tx, got.Deleted)
		if err != nil {
			return err
		}
		l.gone("transaction", names)

		sent := make([]string, 0, len(got.Items))
		for i := range got.Items {
			sent = append(sent, got.Items[i].Ref)
		}
		// What is kept of the ones that were sent, each with its lines.
		kept, err := listTransactionsWithLines(ctx, tx, sent)
		if err != nil {
			return err
		}
		was := make(map[string]transaction, len(kept))
		wasLines := map[string]map[string]transaction{}
		for i := range kept {
			if k := &kept[i]; k.ParentRef == "" {
				was[k.Ref] = *k
			} else {
				if wasLines[k.ParentRef] == nil {
					wasLines[k.ParentRef] = map[string]transaction{}
				}
				wasLines[k.ParentRef][k.Ref] = *k
			}
		}

		refs := []string{}
		for i := range got.Items {
			t := &got.Items[i]
			if t.On.Before(from) {
				continue
			}
			row := asTransaction(t, &t.Line, "")
			refs = append(refs, row.Ref)
			lines := make([]transaction, 0, len(t.Lines))
			sameLines := true
			for j := range t.Lines {
				line := asTransaction(t, &t.Lines[j], row.Ref)
				if line.PayeeName == "" {
					line.PayeeRef, line.PayeeName = row.PayeeRef, row.PayeeName
				}
				refs = append(refs, line.Ref)
				lines = append(lines, line)
				sameLines = sameLines && wasLines[row.Ref][line.Ref] == line
			}
			sameLines = sameLines && len(lines) == len(wasLines[row.Ref])
			old, had := was[row.Ref]
			if had && old == row && sameLines {
				continue
			}
			if err := deleteLines(ctx, tx, []string{row.Ref}); err != nil {
				return err
			}
			if err := saveTransaction(ctx, tx, &row, l.s.deps.Clock.Now()); err != nil {
				return err
			}
			for j := range lines {
				if err := saveTransaction(ctx, tx, &lines[j], l.s.deps.Clock.Now()); err != nil {
					return err
				}
			}
			// Who was paid and from which account, and what about it
			// changed. Never how much.
			how := row.differs(&old)
			if !sameLines {
				how = strings.TrimPrefix(how+", split", ", ")
			}
			l.changed(!had, "transaction", row.PayeeName, accounts[row.AccountRef], how)
		}
		if got.Whole {
			names, err := deleteTransactionsExcept(ctx, tx, refs)
			if err != nil {
				return err
			}
			l.gone("transaction", names)
		}
		// A year is kept, so the oldest days fall off as it moves.
		_, err = deleteTransactionsBefore(ctx, tx, from)
		return err
	})
}

// scheduled reads all that is scheduled and makes the table match: there
// are few, and what is next moves each time one comes due. One that is
// split is kept as itself and a row for each line, like a transaction.
func (l *ledger) scheduled(ctx context.Context) error {
	got, err := l.reader.Scheduled(ctx)
	if err != nil {
		return fmt.Errorf("money: pull scheduled: %w", err)
	}
	err = l.s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		before, err := listScheduled(ctx, tx)
		if err != nil {
			return err
		}
		was := make(map[string]scheduled, len(before))
		for i := range before {
			was[before[i].Ref] = before[i]
		}
		refs := []string{}
		// write keeps one row when it is not kept just so, and says whether
		// it wrote.
		write := func(row *scheduled) (wrote, isNew bool, err error) {
			refs = append(refs, row.Ref)
			old, had := was[row.Ref]
			if had && old == *row {
				return false, false, nil
			}
			return true, !had, saveScheduled(ctx, tx, row, l.s.deps.Clock.Now())
		}
		for i := range got {
			s := &got[i]
			l.report.Fetched++
			every := s.Every
			if !slices.Contains(source.Frequencies, every) {
				every = source.FrequencyOther
			}
			row := scheduled{
				Ref: outside.Clip(s.Ref, 100), AccountRef: outside.Clip(s.AccountRef, 100), FirstOn: s.FirstOn,
				NextOn: s.NextOn, Every: every, AmountMilli: s.AmountMilli, PayeeRef: outside.Clip(s.PayeeRef, 100),
				PayeeName: outside.Clip(s.PayeeName, 300), CategoryRef: outside.Clip(s.CategoryRef, 100),
				CategoryName: outside.Clip(s.CategoryName, 200), Memo: outside.Clip(s.Memo, 600),
			}
			wrote, isNew, err := write(&row)
			if err != nil {
				return err
			}
			old := was[row.Ref]
			how := differing(
				aspect{old.NextOn != row.NextOn || old.FirstOn != row.FirstOn, "day"},
				aspect{old.Every != row.Every, "how often"}, aspect{old.AmountMilli != row.AmountMilli, "amount"},
				aspect{old.PayeeRef != row.PayeeRef || old.PayeeName != row.PayeeName, "payee"},
				aspect{old.CategoryRef != row.CategoryRef || old.CategoryName != row.CategoryName, "category"},
				aspect{old.Memo != row.Memo, "memo"}, aspect{old.AccountRef != row.AccountRef, "account"})
			splitChanged := false
			for j := range s.Lines {
				each := &s.Lines[j]
				line := row
				line.Ref, line.ParentRef, line.AmountMilli = outside.Clip(each.Ref, 100), row.Ref, each.AmountMilli
				line.CategoryRef, line.CategoryName = outside.Clip(each.CategoryRef, 100), outside.Clip(each.CategoryName, 200)
				line.Memo = outside.Clip(each.Memo, 600)
				if each.PayeeName != "" {
					line.PayeeRef, line.PayeeName = "", outside.Clip(each.PayeeName, 300)
				}
				lineWrote, _, err := write(&line)
				if err != nil {
					return err
				}
				splitChanged = splitChanged || lineWrote
			}
			if splitChanged && !isNew {
				how = strings.TrimPrefix(how+", split", ", ")
			}
			if wrote || splitChanged {
				l.changed(isNew, "scheduled", row.PayeeName, row.CategoryName, how)
			}
		}
		for i := range before {
			if before[i].ParentRef == "" && !slices.Contains(refs, before[i].Ref) {
				l.note(home.Removed("scheduled", before[i].PayeeName, before[i].CategoryName))
			}
		}
		return deleteScheduledExcept(ctx, tx, refs)
	})
	if err != nil {
		return fmt.Errorf("money: keep scheduled: %w", err)
	}
	return nil
}

// dueOf is the month a target is due, nil when it has no date.
func dueOf(t source.Target) *dates.Date {
	if t.Due.IsZero() {
		return nil
	}
	return kit.Ptr(t.Due.MonthStart())
}

// holdsSample says whether the budget kept is the sample one: it has months
// and no app was ever read for it.
func (s *Service) holdsSample(ctx context.Context) (bool, error) {
	months, err := listMonths(ctx, s.deps.DB)
	if err != nil || len(months) == 0 {
		return false, err
	}
	reads, err := listReads(ctx, s.deps.DB)
	return len(reads) == 0, err
}
