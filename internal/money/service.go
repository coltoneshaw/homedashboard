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
	"time"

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
		Detail:  "This month's categories from YNAB: how much of each is used, never an amount.",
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
		Holds: &home.Holdings{Label: "Budget", List: s.holds},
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
}

// holds says how much of this month's budget is kept. Never an amount.
func (s *Service) holds(ctx context.Context) ([]home.Held, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, fmt.Errorf("money: holds: %w", err)
	}
	kept, err := listCategories(ctx, s.deps.DB, local.Today.MonthStart())
	if err != nil {
		return nil, fmt.Errorf("money: holds: %w", err)
	}
	if len(kept) == 0 {
		return nil, nil
	}
	detail := fmt.Sprintf("%d categories", len(kept))
	if len(kept) == 1 {
		detail = "1 category"
	}
	return []home.Held{{ID: "month", Name: "This month", Detail: detail}}, nil
}

// pull reads this month's categories and makes the table match: the month
// is the household's, not the server's or YNAB's.
func (s *Service) pull(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("money: pull budget: %w", err)
	}
	month := local.Today.MonthStart()
	var answer monthAnswer
	address := ynab + "/budgets/" + url.PathEscape(conn.Setting("budget")) + "/months/" + month.String()
	if err := conn.JSON(ctx, outside.Call{URL: address}, &answer); err != nil {
		return home.SyncReport{}, fmt.Errorf("money: pull budget: %w", err)
	}

	// YNAB sends a month's categories in no steady order, so where one
	// comes in its answer says nothing: they are kept by group, then name.
	got := answer.Data.Month.Categories
	slices.SortStableFunc(got, func(a, b monthCategory) int {
		return cmp.Or(cmp.Compare(a.GroupName, b.GroupName), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})

	report := home.SyncReport{}
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		report = home.SyncReport{}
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
			report.Fetched++
			refs = append(refs, got.ID)
			next := category{
				Ref: got.ID, Month: month, Group: outside.Clip(got.GroupName, 120), Name: outside.Clip(got.Name, 120), Hidden: got.Hidden,
				BudgetedMilli: got.Budgeted, SpentMilli: -got.Activity, SortOrder: order,
			}
			was, had := before[got.ID]
			if had && was.same(&next) {
				continue
			}
			if _, err := saveCategory(ctx, tx, &next, s.deps.Clock.Now()); err != nil {
				return err
			}
			report.Changed++
			// Which category, never how much.
			if had {
				change := home.Altered("category", next.Name, next.Group)
				change.How = was.differs(&next)
				report.Changes = append(report.Changes, change)
			} else {
				report.Changes = append(report.Changes, home.Added("category", next.Name, next.Group))
			}
		}
		for i := range kept {
			if !slices.Contains(refs, kept[i].Ref) {
				report.Changes = append(report.Changes, home.Removed("category", kept[i].Name, kept[i].Group))
			}
		}
		gone, err := deleteCategoriesExcept(ctx, tx, month, refs)
		report.Changed += gone
		return err
	})
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("money: pull budget: %w", err)
	}
	return report, nil
}
