package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// ThemeRun is the stretch of every year a theme shows by itself, by month
// and day. From after To is a run that crosses the new year.
type ThemeRun struct {
	Theme     string
	FromMonth int
	FromDay   int
	ToMonth   int
	ToDay     int
}

func scanThemeRun(row pgx.Row) (ThemeRun, error) {
	var r ThemeRun
	err := row.Scan(&r.Theme, &r.FromMonth, &r.FromDay, &r.ToMonth, &r.ToDay)
	return r, err
}

// ThemeRuns returns every theme's run, by theme.
func (db *DB) ThemeRuns(ctx context.Context) ([]ThemeRun, error) {
	return queryAll(ctx, db.pool, "list theme runs", scanThemeRun,
		`SELECT theme, from_month, from_day, to_month, to_day FROM theme_runs ORDER BY theme`)
}

// ThemeRunSet says when a theme runs by itself, replacing when it did.
func (db *DB) ThemeRunSet(ctx context.Context, r ThemeRun) error {
	return exec(ctx, db.pool, "set theme run", `
		INSERT INTO theme_runs (theme, from_month, from_day, to_month, to_day, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (theme) DO UPDATE SET from_month = EXCLUDED.from_month, from_day = EXCLUDED.from_day,
			to_month = EXCLUDED.to_month, to_day = EXCLUDED.to_day, updated_at = EXCLUDED.updated_at`,
		r.Theme, r.FromMonth, r.FromDay, r.ToMonth, r.ToDay, db.now())
}

// ThemeRunDelete stops a theme running by itself. One that never did is not
// an error.
func (db *DB) ThemeRunDelete(ctx context.Context, theme string) error {
	return exec(ctx, db.pool, "delete theme run", `DELETE FROM theme_runs WHERE theme = $1`, theme)
}

// ThemeShown returns the theme a parent picked over the dates, or "" when
// the dates decide.
func (db *DB) ThemeShown(ctx context.Context) (string, error) {
	theme, err := queryOne(ctx, db.pool, "read shown theme", scanValue[string], `SELECT theme FROM theme_shown`)
	if errors.Is(err, ErrNotFound) {
		return "", nil
	}
	return theme, err
}

// ThemeShow picks a theme over the dates. "" hands the choice back to them.
func (db *DB) ThemeShow(ctx context.Context, theme string) error {
	if theme == "" {
		return exec(ctx, db.pool, "show theme", `DELETE FROM theme_shown`)
	}
	return exec(ctx, db.pool, "show theme", `
		INSERT INTO theme_shown (is_only, theme, updated_at) VALUES (TRUE, $1, $2)
		ON CONFLICT (is_only) DO UPDATE SET theme = EXCLUDED.theme, updated_at = EXCLUDED.updated_at`,
		theme, db.now())
}
