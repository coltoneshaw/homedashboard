// Package money is the parents' budget: this month's categories, read from
// the budget app (YNAB) into the module's own table.
//
// It is the data half only. The sync fetches and keeps; the Money screens
// are still drawn from sample content and get their endpoints later. The
// one rule those endpoints will inherit is already true here: an amount of
// money is kept, to work out shares and limits from, and is never sent to a
// screen.
package money

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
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
		Detail:  "A year of the budget from YNAB, month by month. Never an amount on a screen.",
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
			Key: "budget", Label: "Budget", Default: lastUsed,
			Help:    "Which of your YNAB budgets to read.",
			Choices: s.budgets,
		}},
		Check: s.check,
		Holds: &home.Holdings{Label: "Months", List: s.holds},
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

// lastUsed is YNAB's own name for whichever budget was opened last.
const lastUsed = "last-used"

// budgets asks YNAB which budgets the connection can read, for a parent to
// choose from.
func (s *Service) budgets(ctx context.Context, conn *outside.Conn) ([]home.Choice, error) {
	var answer struct {
		Data struct {
			Budgets []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"budgets"`
		} `json:"data"`
	}
	if err := conn.JSON(ctx, outside.Call{URL: ynab + "/budgets"}, &answer); err != nil {
		return nil, fmt.Errorf("money: list budgets: %w", err)
	}
	choices := []home.Choice{{Value: lastUsed, Label: "Whichever was opened last"}}
	for _, budget := range answer.Data.Budgets {
		choices = append(choices, home.Choice{Value: budget.ID, Label: outside.Clip(budget.Name, 120)})
	}
	return choices, nil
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
	ID        string `json:"id"`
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

// holds lists the months that are kept, the latest first, with how many
// categories each has. Never an amount.
func (s *Service) holds(ctx context.Context) ([]home.Held, error) {
	months, err := listMonths(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("money: holds: %w", err)
	}
	out := make([]home.Held, 0, len(months))
	for _, m := range months {
		detail := fmt.Sprintf("%d categories", m.Categories)
		if m.Categories == 1 {
			detail = "1 category"
		}
		out = append(out, home.Held{ID: m.Month.String(), Name: monthWords(m.Month), Detail: detail})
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
	budget := ynab + "/budgets/" + url.PathEscape(conn.Setting("budget"))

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
	read := 0
	for _, each := range has.Data.Months {
		month, err := dates.Parse(each.Month)
		if err != nil || month.Before(oldest) || month.After(this) {
			continue
		}
		if have[month] && month.Before(this.AddMonths(-1)) {
			// An older month that is already kept has stopped moving.
			continue
		}
		if err := s.pullMonth(ctx, conn, budget, month, this, &report); err != nil {
			return report, fmt.Errorf("money: pull %s: %w", month, err)
		}
		read++
	}
	gone, err := deleteMonthsBefore(ctx, s.deps.DB, oldest)
	if err != nil {
		return report, fmt.Errorf("money: pull budget: %w", err)
	}
	report.Changed += gone
	report.Summary = fmt.Sprintf("%d months read.", read)
	if read == 1 {
		report.Summary = "1 month read."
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
				Ref: got.ID, Month: month, Group: outside.Clip(got.GroupName, 120), Name: outside.Clip(got.Name, 120), Hidden: got.Hidden,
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
