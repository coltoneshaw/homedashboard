package themes

import (
	"context"
	"errors"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The module's own tables, theme_runs and theme_shown, and every query on
// them. A module keeps its SQL here, in its own package, and runs it through
// the store's helpers (docs/sql.md): each function takes a store.Querier, so
// it works on the database or inside a transaction, and the time it writes
// is handed to it.

// run is the stretch of every year a theme shows by itself, by month and
// day. From after To is a run that crosses the new year.
type run struct {
	Theme     string
	Kind      string
	FromMonth int
	FromDay   int
	ToMonth   int
	ToDay     int
	// FromDays and ToDays are days from Easter Sunday.
	FromDays int
	ToDays   int
}

// The kinds of run.
const (
	byDates  = "dates"
	byEaster = "easter"
)

const runColumns = `theme, kind, COALESCE(from_month, 0), COALESCE(from_day, 0),
	COALESCE(to_month, 0), COALESCE(to_day, 0), COALESCE(from_days, 0), COALESCE(to_days, 0)`

func scanRun(row store.Row) (run, error) {
	var r run
	err := row.Scan(&r.Theme, &r.Kind, &r.FromMonth, &r.FromDay, &r.ToMonth, &r.ToDay, &r.FromDays, &r.ToDays)
	return r, err
}

// listRuns returns every theme's run, by theme.
func listRuns(ctx context.Context, q store.Querier) ([]run, error) {
	return store.QueryAll(ctx, q, "list theme runs", scanRun,
		`SELECT `+runColumns+` FROM theme_runs ORDER BY theme`)
}

// setRun gives a theme its run, in place of any it had. Only the columns of
// the run's kind are filled.
func setRun(ctx context.Context, q store.Querier, r run, at time.Time) error {
	var fromMonth, fromDay, toMonth, toDay, fromDays, toDays *int
	if r.Kind == byEaster {
		fromDays, toDays = &r.FromDays, &r.ToDays
	} else {
		fromMonth, fromDay, toMonth, toDay = &r.FromMonth, &r.FromDay, &r.ToMonth, &r.ToDay
	}
	return store.Exec(ctx, q, "set theme run", `
		INSERT INTO theme_runs (theme, kind, from_month, from_day, to_month, to_day, from_days, to_days, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (theme) DO UPDATE SET
			kind = EXCLUDED.kind, from_month = EXCLUDED.from_month, from_day = EXCLUDED.from_day,
			to_month = EXCLUDED.to_month, to_day = EXCLUDED.to_day,
			from_days = EXCLUDED.from_days, to_days = EXCLUDED.to_days, updated_at = EXCLUDED.updated_at`,
		r.Theme, r.Kind, fromMonth, fromDay, toMonth, toDay, fromDays, toDays, at)
}

// deleteRun stops a theme running by itself. One that never did is not an
// error.
func deleteRun(ctx context.Context, q store.Querier, theme string) error {
	return store.Exec(ctx, q, "delete theme run", `DELETE FROM theme_runs WHERE theme = $1`, theme)
}

// shownTheme returns the theme a parent picked over the dates, or "" when
// the dates decide.
func shownTheme(ctx context.Context, q store.Querier) (string, error) {
	theme, err := store.QueryOne(ctx, q, "read shown theme", store.Value[string], `SELECT theme FROM theme_shown`)
	if errors.Is(err, store.ErrNotFound) {
		return "", nil
	}
	return theme, err
}

// showTheme picks a theme over the dates. "" hands the choice back to them.
func showTheme(ctx context.Context, q store.Querier, theme string, at time.Time) error {
	if theme == "" {
		return store.Exec(ctx, q, "show theme", `DELETE FROM theme_shown`)
	}
	return store.Exec(ctx, q, "show theme", `
		INSERT INTO theme_shown (is_only, theme, updated_at) VALUES (TRUE, $1, $2)
		ON CONFLICT (is_only) DO UPDATE SET theme = EXCLUDED.theme, updated_at = EXCLUDED.updated_at`,
		theme, at)
}

// custom is a theme a parent made by copying a preset (theme_custom).
type custom struct {
	Key        string
	Name       string
	CopiedFrom string
	Look       look
}

const customColumns = `key, name, copied_from, ground, primary_shades, accent_shades, active_shades,
	banner_shades, COALESCE(banner_greeting, ''), decoration`

func scanCustom(row store.Row) (custom, error) {
	var c custom
	err := row.Scan(&c.Key, &c.Name, &c.CopiedFrom, &c.Look.Ground, &c.Look.Primary, &c.Look.Accent,
		&c.Look.Active, &c.Look.Banner, &c.Look.Greeting, &c.Look.Decoration)
	return c, err
}

// listCustom returns every custom theme, oldest first.
func listCustom(ctx context.Context, q store.Querier) ([]custom, error) {
	return store.QueryAll(ctx, q, "list custom themes", scanCustom,
		`SELECT `+customColumns+` FROM theme_custom ORDER BY id`)
}

// holdCustom locks a custom theme's row until q's transaction ends, so it
// is not deleted under a write that names it. One that is not there is
// store.ErrNotFound.
func holdCustom(ctx context.Context, q store.Querier, key string) error {
	_, err := store.QueryOne(ctx, q, "hold custom theme", store.Value[string],
		`SELECT key FROM theme_custom WHERE key = $1 FOR SHARE`, key)
	return err
}

// takeCustom locks a custom theme's row for deleting until q's transaction
// ends: a write naming it waits, then finds it gone. One that is not there
// is store.ErrNotFound.
func takeCustom(ctx context.Context, q store.Querier, key string) error {
	_, err := store.QueryOne(ctx, q, "take custom theme", store.Value[string],
		`SELECT key FROM theme_custom WHERE key = $1 FOR UPDATE`, key)
	return err
}

// countCustom says how many custom themes there are.
func countCustom(ctx context.Context, q store.Querier) (int, error) {
	return store.QueryOne(ctx, q, "count custom themes", store.Value[int], `SELECT count(*)::int FROM theme_custom`)
}

// greeting is a look's banner greeting for the database: NULL without a banner.
func greeting(l *look) *string {
	if l.Banner == nil {
		return nil
	}
	return &l.Greeting
}

// addCustom stores a new custom theme and returns it with its key. A name
// another one has is store.ErrConflict.
func addCustom(ctx context.Context, q store.Querier, c *custom, at time.Time) (custom, error) {
	return store.QueryOne(ctx, q, "add custom theme", scanCustom, `
		INSERT INTO theme_custom (name, copied_from, ground, primary_shades, accent_shades, active_shades,
			banner_shades, banner_greeting, decoration, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10)
		RETURNING `+customColumns,
		c.Name, c.CopiedFrom, c.Look.Ground, c.Look.Primary, c.Look.Accent, c.Look.Active,
		c.Look.Banner, greeting(&c.Look), c.Look.Decoration, at)
}

// putCustom replaces a custom theme's name and look. One that does not
// exist is store.ErrNotFound; a name another one has, store.ErrConflict.
func putCustom(ctx context.Context, q store.Querier, c *custom, at time.Time) (custom, error) {
	return store.QueryOne(ctx, q, "put custom theme", scanCustom, `
		UPDATE theme_custom SET name = $2, ground = $3, primary_shades = $4, accent_shades = $5,
			active_shades = $6, banner_shades = $7, banner_greeting = $8, decoration = $9, updated_at = $10
		WHERE key = $1
		RETURNING `+customColumns,
		c.Key, c.Name, c.Look.Ground, c.Look.Primary, c.Look.Accent, c.Look.Active,
		c.Look.Banner, greeting(&c.Look), c.Look.Decoration, at)
}

// deleteCustom removes a custom theme. One that does not exist is
// store.ErrNotFound.
func deleteCustom(ctx context.Context, q store.Querier, key string) error {
	return store.ExecOne(ctx, q, "delete custom theme", `DELETE FROM theme_custom WHERE key = $1`, key)
}
