// Package money is the parents' budget, read from the family's budget app
// into the module's own tables: a year of months with each category, the
// accounts, who is paid, the year's transactions and what is scheduled.
//
// Each budget app is a source.App (internal/money/source), in its own
// package: YNAB is internal/money/ynab. It answers in Money's words, and
// the sync (sync.go) makes the tables match; read.go answers the Money
// screens from the tables alone, so no screen knows which app it is. Two
// rules hold for every answer: an amount of money is kept, to work out
// shares and limits from, and is never sent to a screen; and a reader is
// sent only what the parents have said they may see (things.go, kit.Sees).
package money

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/money/ynab"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// syncEvery is how often the budget is read. It moves slowly, and YNAB
// allows a connection two hundred calls an hour.
const syncEvery = time.Hour

// monthsKept is how far back the budget is kept: this month and the year
// before it.
const monthsKept = 12

// budgetField is the setting that says which of the connection's budgets is
// read.
const budgetField = "budget"

// Service is the money module's backend.
type Service struct {
	deps home.Deps
	// apps are the budget apps it can read, each an integration of its own.
	apps []source.App
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps, apps: []source.App{ynab.App{}}} }

// Integrations declares each budget app. The platform makes each one's
// hourly job, "Sync now", the log and the failure notice, and connects a
// parent to it from Admin. Money adds what every app shares: which budget
// to read, the check, the sync and what is kept.
func (s *Service) Integrations() []home.Integration {
	out := make([]home.Integration, 0, len(s.apps))
	for _, app := range s.apps {
		i := app.Integration()
		i.Fields = append(slices.Clone(i.Fields), home.Field{
			Key: budgetField, Label: "Budget",
			Help:    "Which budget to read. With only one, it is that one.",
			Choices: app.Budgets,
		})
		i.Check = func(ctx context.Context, conn *outside.Conn) error {
			if err := app.Check(ctx, conn); err != nil {
				return err
			}
			// Only a choice to make is the check's to say; a budget list
			// that cannot be read is the sync's to fail on.
			if _, err := budgetID(ctx, app, conn); errors.As(err, new(home.NeedsChoice)) {
				return err
			}
			return nil
		}
		i.Sample = s.holdsSample
		i.Holds = &home.Holdings{Label: "Budget", List: s.holds, Open: s.held}
		i.Sync = &home.Sync{Every: syncEvery, Run: func(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
			return s.pull(ctx, app, i.Key, conn)
		}}
		out = append(out, i)
	}
	return out
}

// budgetID is the id of the budget to read: the one a parent picked in
// Admin, or the only one the connection has. With several and none picked
// it reads nothing and says a parent has to choose (kit.NeedsChoice).
func budgetID(ctx context.Context, app source.App, conn *outside.Conn) (string, error) {
	if picked := conn.Setting(budgetField); picked != "" {
		return picked, nil
	}
	choices, err := app.Budgets(ctx, conn)
	if err != nil {
		return "", fmt.Errorf("money: which budget: %w", err)
	}
	if len(choices) == 0 {
		return "", fmt.Errorf("money: no budgets: %w", kit.Refuse("This account has no budgets to read."))
	}
	if len(choices) != 1 {
		// Not a failure: the connection works and a parent chooses next.
		return "", kit.NeedsChoice(budgetField, "Pick which budget to use.")
	}
	return choices[0].Value, nil
}

// The ids of what the budget holds.
const (
	heldMonths       = "months"
	heldAccounts     = "accounts"
	heldTransactions = "transactions"
	heldScheduled    = "scheduled"
	heldPayees       = "payees"
)

// heldTransactionsShown is how many of the latest transactions Admin lists.
const heldTransactionsShown = 200

// holds says how much of the budget is kept. Never an amount.
func (s *Service) holds(ctx context.Context) ([]home.Held, error) {
	months, err := listMonths(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("money: holds: %w", err)
	}
	k, err := countKept(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("money: holds: %w", err)
	}
	return []home.Held{
		{ID: heldMonths, Name: "Months", Detail: strconv.Itoa(len(months))},
		{ID: heldAccounts, Name: "Accounts", Detail: strconv.Itoa(k.Accounts)},
		{ID: heldTransactions, Name: "Transactions", Detail: strconv.Itoa(k.Transactions)},
		{ID: heldScheduled, Name: "Scheduled", Detail: strconv.Itoa(k.Scheduled)},
		{ID: heldPayees, Name: "Payees", Detail: strconv.Itoa(k.Payees)},
	}, nil
}

// held lists one of the things the budget holds, by name: which account,
// who was paid and when. Never an amount.
func (s *Service) held(ctx context.Context, id string) ([]home.Held, error) {
	out := []home.Held{}
	switch id {
	case heldMonths:
		months, err := listMonths(ctx, s.deps.DB)
		if err != nil {
			return nil, fmt.Errorf("money: held months: %w", err)
		}
		for _, m := range months {
			out = append(out, home.Held{
				ID: m.Month.String(), Name: monthWords(m.Month),
				Detail: fmt.Sprintf("%d categories", m.Categories),
			})
		}
	case heldAccounts:
		accounts, err := listAccounts(ctx, s.deps.DB)
		if err != nil {
			return nil, fmt.Errorf("money: held accounts: %w", err)
		}
		for _, a := range accounts {
			detail := words(string(a.Kind))
			if a.Closed {
				detail += ", closed"
			}
			out = append(out, home.Held{ID: a.Ref, Name: a.Name, Detail: detail})
		}
	case heldTransactions:
		rows, err := listTransactions(ctx, s.deps.DB, heldTransactionsShown)
		if err != nil {
			return nil, fmt.Errorf("money: held transactions: %w", err)
		}
		for i := range rows {
			t := &rows[i]
			out = append(out, home.Held{ID: t.Ref, Name: t.PayeeName, Detail: t.On.String() + ", " + t.CategoryName})
		}
	case heldPayees:
		rows, err := listPayees(ctx, s.deps.DB)
		if err != nil {
			return nil, fmt.Errorf("money: held payees: %w", err)
		}
		slices.SortFunc(rows, func(a, b payee) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
		for i := range rows {
			out = append(out, home.Held{ID: rows[i].Ref, Name: rows[i].Name})
		}
	case heldScheduled:
		rows, err := listScheduled(ctx, s.deps.DB)
		if err != nil {
			return nil, fmt.Errorf("money: held scheduled: %w", err)
		}
		for i := range rows {
			r := &rows[i]
			if r.ParentRef != "" {
				continue
			}
			out = append(out, home.Held{ID: r.Ref, Name: r.PayeeName, Detail: r.NextOn.String() + ", " + words(string(r.Every))})
		}
	default:
		return nil, store.ErrNotFound
	}
	return out, nil
}

// monthWords is a month as a person says it: "December 2026".
func monthWords(month dates.Date) string {
	return month.Month.String() + " " + strconv.Itoa(month.Year)
}

// words is one of Money's words as a person reads it: "credit card".
func words(word string) string { return strings.ReplaceAll(word, "_", " ") }
