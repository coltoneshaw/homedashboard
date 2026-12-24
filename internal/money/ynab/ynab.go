// Package ynab reads a budget from YNAB and answers in Money's own shapes
// (internal/money/source). Everything that is YNAB's alone stays here: its
// addresses and JSON, its words for an account's type, a target and how
// often, how it counts its changes, and the two halves it keeps of a
// matched transaction.
package ynab

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// Key is YNAB's integration key. A parent connects it from Admin with
// OAuth; the application's id and secret are the environment's
// INTEGRATION_YNAB_CLIENT_ID and INTEGRATION_YNAB_CLIENT_SECRET.
const Key = "ynab"

// api is where YNAB answers, and web where a parent opens a budget.
const (
	api = "https://api.ynab.com/v1"
	web = "https://app.ynab.com"
)

// The made-up client id and secret the stand-in YNAB (internal/mock/ynab,
// MOCK_YNAB_URL) accepts. The server uses them in place of the real ones
// whenever it is rerouted to the stand-in.
const (
	StandInClientID     = "mock-id"
	StandInClientSecret = "mock-secret"
)

// StandIn is how the platform reroutes YNAB to its stand-in.
var StandIn = home.StandIn{
	Key: Key, Name: "YNAB", Made: "data", Variable: "MOCK_YNAB_URL",
	Secrets: map[string]string{"CLIENT_ID": StandInClientID, "CLIENT_SECRET": StandInClientSecret},
	Routes:  []home.StandInRoute{{From: "https://api.ynab.com"}, {From: web}},
	Browser: []string{web},
}

// App is YNAB.
type App struct{}

var _ source.App = App{}

// Integration declares YNAB: read-only OAuth, the household's one
// connection.
func (App) Integration() home.Integration {
	return home.Integration{
		Key:     Key,
		Name:    "YNAB",
		Detail:  "The budget from YNAB: a year of months, the accounts and what is scheduled. Never an amount on a screen.",
		Secrets: []home.Secret{{Name: "CLIENT_ID", Label: "Client ID"}, {Name: "CLIENT_SECRET", Label: "Client secret"}},
		StandIn: &StandIn,
		OAuth: &outside.OAuth{
			AuthURL:  web + "/oauth/authorize",
			TokenURL: web + "/oauth/token",
			// Reading is all that is asked for. Nothing writes to the budget.
			Scopes: []string{"read-only"},
			// The budget is the household's: one parent's connection reads it.
			Shared: true,
			// YNAB takes only an https redirect address, or this machine.
			NeedsHTTPS: true,
		},
	}
}

// Check asks YNAB who the connection belongs to: the cheapest call that
// proves the permission still stands.
func (App) Check(ctx context.Context, conn *outside.Conn) error {
	if err := conn.JSON(ctx, outside.Call{URL: api + "/user"}, nil); err != nil {
		return fmt.Errorf("ynab: check: %w", err)
	}
	return nil
}

// Budgets asks YNAB which budgets the connection can read. YNAB calls a
// budget a plan.
func (App) Budgets(ctx context.Context, conn *outside.Conn) ([]home.Choice, error) {
	var answer struct {
		Data struct {
			Plans []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"plans"`
		} `json:"data"`
	}
	if err := conn.JSON(ctx, outside.Call{URL: api + "/plans"}, &answer); err != nil {
		return nil, fmt.Errorf("ynab: list budgets: %w", err)
	}
	choices := make([]home.Choice, 0, len(answer.Data.Plans))
	for _, plan := range answer.Data.Plans {
		choices = append(choices, home.Choice{Value: plan.ID, Label: outside.Clip(plan.Name, 120)})
	}
	return choices, nil
}

// Open begins a read of one budget. YNAB needs nothing fetched first.
func (App) Open(_ context.Context, conn *outside.Conn, budget string) (source.Reader, error) {
	return &reader{conn: conn, plan: api + "/plans/" + url.PathEscape(budget)}, nil
}

// Link is the budget in YNAB's own app.
func (App) Link(budget string) (label, address string) {
	return "Open in YNAB", web + "/" + url.PathEscape(budget) + "/budget"
}

// reader is one read of one budget.
type reader struct {
	conn *outside.Conn
	plan string
}

// Months lists the months the budget has.
func (r *reader) Months(ctx context.Context) ([]dates.Date, error) {
	var answer struct {
		Data struct {
			Months []struct {
				Month string `json:"month"`
			} `json:"months"`
		} `json:"data"`
	}
	if err := r.conn.JSON(ctx, outside.Call{URL: r.plan + "/months"}, &answer); err != nil {
		return nil, fmt.Errorf("ynab: months: %w", err)
	}
	out := make([]dates.Date, 0, len(answer.Data.Months))
	for _, each := range answer.Data.Months {
		if month, err := dates.Parse(each.Month); err == nil {
			out = append(out, month)
		}
	}
	return out, nil
}

// monthCategory is one category of a month as YNAB sends it.
type monthCategory struct {
	ID          string  `json:"id"`
	GroupID     string  `json:"category_group_id"`
	GroupName   string  `json:"category_group_name"`
	Name        string  `json:"name"`
	Hidden      bool    `json:"hidden"`
	Deleted     bool    `json:"deleted"`
	Budgeted    int64   `json:"budgeted"`
	Activity    int64   `json:"activity"`
	Balance     int64   `json:"balance"`
	GoalType    *string `json:"goal_type"`
	GoalTarget  *int64  `json:"goal_target"`
	GoalPercent *int    `json:"goal_percentage_complete"`
	// GoalCadence and GoalFrequency say how often the target falls due.
	GoalCadence   *int `json:"goal_cadence"`
	GoalFrequency *int `json:"goal_cadence_frequency"`
	// GoalTargetMonth is the month a "by a date" target is to be reached by.
	GoalTargetMonth *string `json:"goal_target_month"`
}

// Month reads one month's income and categories. YNAB counts spending as
// activity below zero, and income as what came in to be assigned.
func (r *reader) Month(ctx context.Context, month dates.Date) (source.Month, error) {
	var answer struct {
		Data struct {
			Month struct {
				Income     int64           `json:"income"`
				Categories []monthCategory `json:"categories"`
			} `json:"month"`
		} `json:"data"`
	}
	if err := r.conn.JSON(ctx, outside.Call{URL: r.plan + "/months/" + month.String()}, &answer); err != nil {
		return source.Month{}, fmt.Errorf("ynab: month %s: %w", month, err)
	}
	out := make([]source.Category, 0, len(answer.Data.Month.Categories))
	for i := range answer.Data.Month.Categories {
		c := &answer.Data.Month.Categories[i]
		if c.Deleted || c.ID == "" || c.Name == "" || notSpending[c.GroupName] {
			continue
		}
		out = append(out, source.Category{
			Ref: c.ID, GroupRef: c.GroupID, Group: c.GroupName, Name: c.Name, Hidden: c.Hidden,
			BudgetedMilli: c.Budgeted, SpentMilli: -c.Activity, BalanceMilli: c.Balance,
			Target: source.Target{
				Kind: targetKind(deref(c.GoalType)), AmountMilli: deref(c.GoalTarget),
				Percent:     min(max(deref(c.GoalPercent), 0), 100),
				EveryMonths: everyMonths(c.GoalCadence, c.GoalFrequency),
				Due:         dueMonth(c.GoalTargetMonth),
			},
		})
	}
	return source.Month{IncomeMilli: answer.Data.Month.Income, Categories: out}, nil
}

// notSpending are the groups YNAB makes itself, by the names it gives them,
// which hold money that is not for spending: what is ready to assign, and
// what is set aside to pay each credit card. Counted as limits they would
// be "used up" every time a card is paid.
var notSpending = map[string]bool{"Internal Master Category": true, "Credit Card Payments": true}

// everyMonths is how many months apart YNAB's target falls due. Its cadence
// is 0 for none, 1 monthly, 2 weekly and 13 yearly, each repeated every
// frequency of them; or 3 to 12 for every 2 to 11 months and 14 for every
// two years, whatever the frequency. Weekly is every month or more often.
func everyMonths(cadence, frequency *int) int {
	often := max(deref(frequency), 1)
	switch c := deref(cadence); {
	case c == 1:
		return min(often, 120)
	case c == 2:
		return 1
	case c >= 3 && c <= 12:
		return c - 1
	case c == 13:
		return min(12*often, 120)
	case c == 14:
		return 24
	default:
		return 0
	}
}

// targetKind is YNAB's goal type in Money's words.
func targetKind(goal string) source.TargetKind {
	switch goal {
	case "NEED":
		return source.TargetSpend
	case "MF":
		return source.TargetSetAside
	case "TB":
		return source.TargetBalance
	case "TBD":
		return source.TargetBalanceBy
	case "DEBT":
		return source.TargetDebt
	default:
		return source.TargetNone
	}
}

// accountKind is YNAB's account type in Money's words. A type YNAB adds
// later is another asset.
func accountKind(kind string) source.AccountKind {
	switch kind {
	case "checking":
		return source.AccountChecking
	case "savings":
		return source.AccountSavings
	case "cash":
		return source.AccountCash
	case "creditCard":
		return source.AccountCreditCard
	case "lineOfCredit":
		return source.AccountLineOfCredit
	case "mortgage":
		return source.AccountMortgage
	case "autoLoan", "studentLoan", "personalLoan", "medicalDebt", "otherDebt":
		return source.AccountLoan
	case "otherLiability":
		return source.AccountOtherLiability
	default:
		return source.AccountOtherAsset
	}
}

// frequency is YNAB's word for how often in Money's.
func frequency(every string) source.Frequency {
	switch every {
	case "never":
		return source.FrequencyOnce
	case "daily":
		return source.FrequencyDaily
	case "weekly":
		return source.FrequencyWeekly
	case "everyOtherWeek":
		return source.FrequencyEveryOtherWeek
	case "twiceAMonth":
		return source.FrequencyTwiceAMonth
	case "every4Weeks":
		return source.FrequencyEvery4Weeks
	case "monthly":
		return source.FrequencyMonthly
	case "everyOtherMonth":
		return source.FrequencyEveryOtherMon
	case "every3Months":
		return source.FrequencyEvery3Months
	case "every4Months":
		return source.FrequencyEvery4Months
	case "twiceAYear":
		return source.FrequencyTwiceAYear
	case "yearly":
		return source.FrequencyYearly
	case "everyOtherYear":
		return source.FrequencyEveryOtherYear
	default:
		return source.FrequencyOther
	}
}

// cleared is YNAB's word for how far the bank has got in Money's. They
// are the same words; anything else is not cleared.
func cleared(state string) source.Cleared {
	switch state {
	case "cleared":
		return source.IsCleared
	case "reconciled":
		return source.Reconciled
	default:
		return source.Uncleared
	}
}

// deref is what a value YNAB may leave out points at, or its zero.
func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

// knowledge is YNAB's count of its changes as a cursor, and back.
func knowledge(c source.Cursor) string { return string(c) }

func cursor(knowledge int64) source.Cursor { return source.Cursor(strconv.FormatInt(knowledge, 10)) }

// dueMonth is the first day of the month YNAB's "by a date" target is
// due, or the zero Date when it has none or says something unreadable.
func dueMonth(s *string) dates.Date {
	if s == nil {
		return dates.Date{}
	}
	d, err := dates.Parse(*s)
	if err != nil {
		return dates.Date{}
	}
	return d.MonthStart()
}
