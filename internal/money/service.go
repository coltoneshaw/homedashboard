// Package money is the parents' budget, read from the budget app (YNAB)
// into the module's own tables: a year of months with each category, the
// accounts, who is paid, the year's transactions and what is scheduled.
//
// The sync fetches and keeps (this file and ledger.go); read.go answers the
// Money screens from what is kept. Two rules hold for every answer: an
// amount of money is kept, to work out shares and limits from, and is never
// sent to a screen; and a reader is sent only what the parents have said
// they may see (things.go, kit.Sees).
package money

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Budget is the key of the budget app's integration. YNAB is connected by
// a parent from Admin with OAuth; the application's id and secret are the
// environment's INTEGRATION_BUDGET_CLIENT_ID and
// INTEGRATION_BUDGET_CLIENT_SECRET.
const Budget = "budget"

// syncEvery is how often the budget is read. It moves slowly, and YNAB
// allows a connection two hundred calls an hour.
const syncEvery = time.Hour

// monthsKept is how far back the budget is kept: this month and the year
// before it.
const monthsKept = 12

// ynab is where YNAB answers.
const ynab = "https://api.ynab.com/v1"

// Service is the money module's backend.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Integrations declares the budget app. The platform makes the hourly job,
// "Sync now", the log and the failure notice from it, and connects a
// parent to it from Admin.
func (s *Service) Integrations() []home.Integration {
	return []home.Integration{{
		Key:     Budget,
		Name:    "Budget",
		Detail:  "A year of the budget from YNAB. Never an amount on a screen.",
		Secrets: []string{"CLIENT_ID", "CLIENT_SECRET"},
		//nolint:gosec // G101: these are YNAB's public addresses, not a credential
		OAuth: &outside.OAuth{
			AuthURL:  "https://app.ynab.com/oauth/authorize",
			TokenURL: "https://app.ynab.com/oauth/token",
			// Reading is all that is asked for. Nothing writes to the budget.
			Scopes: []string{"read-only"},
			// The budget is the household's: one parent's connection reads it.
			Shared: true,
		},
		Fields: []home.Field{{
			Key: "budget", Label: "Budget",
			Help:    "Which YNAB budget to read. With only one, it is that one.",
			Choices: s.budgets,
		}},
		Check: s.check,
		Holds: &home.Holdings{Label: "Budget", List: s.holds, Open: s.held},
		Sync:  &home.Sync{Every: syncEvery, Run: s.pull},
	}}
}

// check asks YNAB who the connection belongs to: the cheapest call that
// proves the permission still stands.
func (s *Service) check(ctx context.Context, conn *outside.Conn) error {
	if err := conn.JSON(ctx, outside.Call{URL: ynab + "/user"}, nil); err != nil {
		return fmt.Errorf("money: check budget: %w", err)
	}
	return nil
}

// budgets asks YNAB which budgets the connection can read, for a parent to
// choose from.
func (s *Service) budgets(ctx context.Context, conn *outside.Conn) ([]home.Choice, error) {
	var answer struct {
		Data struct {
			Budgets []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"plans"`
		} `json:"data"`
	}
	if err := conn.JSON(ctx, outside.Call{URL: ynab + "/plans"}, &answer); err != nil {
		return nil, fmt.Errorf("money: list budgets: %w", err)
	}
	choices := make([]home.Choice, 0, len(answer.Data.Budgets))
	for _, budget := range answer.Data.Budgets {
		choices = append(choices, home.Choice{Value: budget.ID, Label: outside.Clip(budget.Name, 120)})
	}
	return choices, nil
}

// budgetID is the id of the budget to read: the one a parent picked in
// Admin, or the only one the connection has. With several and none picked
// it reads nothing, and says so.
func (s *Service) budgetID(ctx context.Context, conn *outside.Conn) (string, error) {
	// "last-used" is what the setting once held for "whichever was opened
	// last": it names no budget, so it is not a pick.
	if picked := conn.Setting("budget"); picked != "" && picked != "last-used" {
		return picked, nil
	}
	choices, err := s.budgets(ctx, conn)
	if err != nil {
		return "", err
	}
	if len(choices) != 1 {
		return "", fmt.Errorf("money: %d budgets and none picked: %w", len(choices),
			kit.Refuse("Pick which budget to read, under Admin, Integrations."))
	}
	return choices[0].Value, nil
}

// monthAnswer is YNAB's answer for one month of one budget.
type monthAnswer struct {
	Data struct {
		Month struct {
			Categories []monthCategory `json:"categories"`
		} `json:"month"`
	} `json:"data"`
}

// monthCategory is one category of a month as YNAB sends it.
type monthCategory struct {
	ID string `json:"id"`
	// GroupID is the group's own id, which a rename leaves alone.
	GroupID   string `json:"category_group_id"`
	GroupName string `json:"category_group_name"`
	Name      string `json:"name"`
	Hidden    bool   `json:"hidden"`
	Deleted   bool   `json:"deleted"`
	// Budgeted is what was set aside and Activity what moved, in
	// milliunits. Spending is negative activity.
	Budgeted int64 `json:"budgeted"`
	Activity int64 `json:"activity"`
	// Balance is what is left in it. The target is left out for a
	// category that has none.
	Balance     int64   `json:"balance"`
	GoalType    *string `json:"goal_type"`
	GoalTarget  *int64  `json:"goal_target"`
	GoalPercent *int    `json:"goal_percentage_complete"`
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
			detail := a.Kind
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
			out = append(out, home.Held{ID: r.Ref, Name: r.PayeeName, Detail: r.NextOn.String() + ", " + r.Frequency})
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

// monthsAnswer is YNAB's list of the months a budget has.
type monthsAnswer struct {
	Data struct {
		Months []struct {
			Month string `json:"month"`
		} `json:"months"`
	} `json:"data"`
}

// pull reads the budget month by month and makes the table match. This
// month and the last are read every time, since last month's numbers still
// settle; a month further back is read once, the first time it is found
// missing, up to a year. The month is the household's, not the server's or
// YNAB's.
func (s *Service) pull(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
	report := home.SyncReport{}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return report, fmt.Errorf("money: pull budget: %w", err)
	}
	this := local.Today.MonthStart()
	oldest := this.AddMonths(-monthsKept)
	// Which budget: the one a parent picked, or the only one there is. It
	// is always named by its own id, never as "whichever was opened last",
	// so what is kept is known to be one budget's.
	id, err := s.budgetID(ctx, conn)
	if err != nil {
		return report, err
	}
	// YNAB calls a budget a plan.
	budget := ynab + "/plans/" + url.PathEscape(id)
	// What was read from another budget is not this one's.
	reads, err := listReads(ctx, s.deps.DB)
	if err != nil {
		return report, fmt.Errorf("money: pull budget: %w", err)
	}
	for _, r := range reads {
		if r.Budget != id {
			if err := s.deps.DB.InTx(ctx, func(tx store.Tx) error { return deleteEverything(ctx, tx) }); err != nil {
				return report, fmt.Errorf("money: forget the other budget: %w", err)
			}
			reads = nil
			break
		}
	}

	// Once a day everything is read whole, the older months with it.
	whole := isWholeDue(reads[readTransactions], s.deps.Clock.Now())
	var has monthsAnswer
	if err := conn.JSON(ctx, outside.Call{URL: budget + "/months"}, &has); err != nil {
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
	for _, each := range has.Data.Months {
		month, err := dates.Parse(each.Month)
		if err != nil || month.Before(oldest) || month.After(this) {
			continue
		}
		if have[month] && month.Before(this.AddMonths(-1)) && !whole {
			// An older month that is already kept has all but stopped
			// moving: it is read again once a day, with the rest.
			continue
		}
		if err := s.pullMonth(ctx, conn, budget, month, this, &report); err != nil {
			return report, fmt.Errorf("money: pull %s: %w", month, err)
		}
	}
	gone, err := deleteMonthsBefore(ctx, s.deps.DB, oldest)
	if err != nil {
		return report, fmt.Errorf("money: pull budget: %w", err)
	}
	report.Changed += gone
	if err := s.pullLedger(ctx, conn, budget, id, oldest, reads, &report); err != nil {
		return report, err
	}
	return report, nil
}

// pullMonth reads one month's categories and makes its rows match.
func (s *Service) pullMonth(
	ctx context.Context, conn *outside.Conn, budget string, month, this dates.Date, report *home.SyncReport,
) error {
	var answer monthAnswer
	if err := conn.JSON(ctx, outside.Call{URL: budget + "/months/" + month.String()}, &answer); err != nil {
		return err
	}
	// YNAB sends a month's categories in no promised order, so where one
	// comes in its answer says nothing: they are kept by group, then name.
	got := answer.Data.Month.Categories
	slices.SortStableFunc(got, func(a, b monthCategory) int {
		return cmp.Or(cmp.Compare(a.GroupName, b.GroupName), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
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
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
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
		for order, got := range got {
			if got.Deleted || got.ID == "" || got.Name == "" {
				continue
			}
			fetched++
			refs = append(refs, got.ID)
			next := category{
				Ref: got.ID, Month: month, GroupRef: outside.Clip(got.GroupID, 100), Group: outside.Clip(got.GroupName, 120), Name: outside.Clip(got.Name, 120), Hidden: got.Hidden,
				BudgetedMilli: got.Budgeted, SpentMilli: -got.Activity, SortOrder: order, BalanceMilli: got.Balance,
				GoalType: outside.Clip(deref(got.GoalType), 20), GoalTargetMilli: deref(got.GoalTarget),
				GoalPercent: min(max(deref(got.GoalPercent), 0), 100),
			}
			was, had := before[got.ID]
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
		changed += gone
		return err
	})
	report.Fetched += fetched
	report.Changed += changed
	report.Changes = append(report.Changes, changes...)
	return err
}

// deref is what a value YNAB may leave out points at, or its zero.
func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}
