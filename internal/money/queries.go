package money

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// category is one budget category in one month, as the budget app has it.
// The amounts are milliunits and never leave this package as amounts.
type category struct {
	ID int64
	// Ref is the budget app's own id for it.
	Ref string
	// Month is the first day of the month the numbers are for.
	Month         dates.Date
	Group, Name   string
	Hidden        bool
	BudgetedMilli int64
	SpentMilli    int64
	// BalanceMilli is what is left in it at the end of the month.
	BalanceMilli int64
	// GoalType is the budget app's word for its target, "" for none;
	// GoalTargetMilli what the target is and GoalPercent how far along.
	GoalType        string
	GoalTargetMilli int64
	GoalPercent     int
	SortOrder       int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// same reports whether the budget app's side of two rows agrees.
func (c *category) same(o *category) bool {
	return c.Group == o.Group && c.Name == o.Name && c.Hidden == o.Hidden &&
		c.BudgetedMilli == o.BudgetedMilli && c.SpentMilli == o.SpentMilli && c.SortOrder == o.SortOrder &&
		c.BalanceMilli == o.BalanceMilli && c.GoalType == o.GoalType && c.GoalTargetMilli == o.GoalTargetMilli &&
		c.GoalPercent == o.GoalPercent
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
		{c.Hidden != o.Hidden, "hidden or shown"},
		{c.BudgetedMilli != o.BudgetedMilli, "set aside"},
		{c.SpentMilli != o.SpentMilli, "spent"},
		{c.BalanceMilli != o.BalanceMilli, "left"},
		{c.GoalType != o.GoalType || c.GoalTargetMilli != o.GoalTargetMilli, "target"},
		{c.GoalPercent != o.GoalPercent, "target progress"},
		{c.SortOrder != o.SortOrder, "order"},
	} {
		if each.is {
			how = append(how, each.what)
		}
	}
	return strings.Join(how, ", ")
}

const categoryColumns = `id, outside_ref, month, group_name, name, hidden, budgeted_milli, spent_milli, sort_order,
	created_at, updated_at, balance_milli, goal_type, goal_target_milli, goal_percent`

func scanCategory(row store.Row) (category, error) {
	var c category
	err := row.Scan(&c.ID, &c.Ref, &c.Month, &c.Group, &c.Name, &c.Hidden, &c.BudgetedMilli, &c.SpentMilli, &c.SortOrder,
		&c.CreatedAt, &c.UpdatedAt, &c.BalanceMilli, &c.GoalType, &c.GoalTargetMilli, &c.GoalPercent)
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
			(outside_ref, month, group_name, name, hidden, budgeted_milli, spent_milli, sort_order, created_at, updated_at,
			 balance_milli, goal_type, goal_target_milli, goal_percent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9, $10, $11, $12, $13)
		ON CONFLICT (month, outside_ref) DO UPDATE
		SET group_name = EXCLUDED.group_name, name = EXCLUDED.name, hidden = EXCLUDED.hidden,
		    budgeted_milli = EXCLUDED.budgeted_milli, spent_milli = EXCLUDED.spent_milli,
		    sort_order = EXCLUDED.sort_order, updated_at = EXCLUDED.updated_at, balance_milli = EXCLUDED.balance_milli,
		    goal_type = EXCLUDED.goal_type, goal_target_milli = EXCLUDED.goal_target_milli,
		    goal_percent = EXCLUDED.goal_percent
		RETURNING `+categoryColumns,
		c.Ref, c.Month, c.Group, c.Name, c.Hidden, c.BudgetedMilli, c.SpentMilli, c.SortOrder, at,
		c.BalanceMilli, c.GoalType, c.GoalTargetMilli, c.GoalPercent)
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

// deleteMonthsBefore forgets the months before one, and says how many
// categories that was.
func deleteMonthsBefore(ctx context.Context, q store.Querier, month dates.Date) (int, error) {
	return store.ExecCount(ctx, q, fmt.Sprintf("delete money categories before %s", month),
		`DELETE FROM money_categories WHERE month < $1`, month)
}

// deleteCategoriesExcept removes a month's categories the budget app no
// longer has, and says how many that was.
func deleteCategoriesExcept(ctx context.Context, q store.Querier, month dates.Date, refs []string) (int, error) {
	return store.ExecCount(ctx, q, fmt.Sprintf("delete money categories gone from %s", month), `
		DELETE FROM money_categories WHERE month = $1 AND outside_ref <> ALL($2::text[])`, month, refs)
}
