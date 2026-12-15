package store

import (
	"context"
	"errors"
	"fmt"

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

// ThemeRuns returns every theme's run, by theme.
func (db *DB) ThemeRuns(ctx context.Context) ([]ThemeRun, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT theme, from_month, from_day, to_month, to_day FROM theme_runs ORDER BY theme`)
	if err != nil {
		return nil, fmt.Errorf("store: list theme runs: %w", pgErr(err))
	}
	defer rows.Close()
	var out []ThemeRun
	for rows.Next() {
		var r ThemeRun
		if err := rows.Scan(&r.Theme, &r.FromMonth, &r.FromDay, &r.ToMonth, &r.ToDay); err != nil {
			return nil, fmt.Errorf("store: scan theme run: %w", pgErr(err))
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list theme runs: %w", pgErr(err))
	}
	return out, nil
}

// ThemeRunSet says when a theme runs by itself, replacing when it did.
func (db *DB) ThemeRunSet(ctx context.Context, r ThemeRun) error {
	_, err := db.pool.Exec(ctx, `
		INSERT INTO theme_runs (theme, from_month, from_day, to_month, to_day, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (theme) DO UPDATE SET from_month = EXCLUDED.from_month, from_day = EXCLUDED.from_day,
			to_month = EXCLUDED.to_month, to_day = EXCLUDED.to_day, updated_at = EXCLUDED.updated_at`,
		r.Theme, r.FromMonth, r.FromDay, r.ToMonth, r.ToDay, db.now())
	if err != nil {
		return fmt.Errorf("store: set theme run: %w", pgErr(err))
	}
	return nil
}

// ThemeRunDelete stops a theme running by itself. One that never did is not
// an error.
func (db *DB) ThemeRunDelete(ctx context.Context, theme string) error {
	if _, err := db.pool.Exec(ctx, `DELETE FROM theme_runs WHERE theme = $1`, theme); err != nil {
		return fmt.Errorf("store: delete theme run: %w", pgErr(err))
	}
	return nil
}

// ThemeShown returns the theme a parent picked over the dates, or "" when
// the dates decide.
func (db *DB) ThemeShown(ctx context.Context) (string, error) {
	var theme string
	err := db.pool.QueryRow(ctx, `SELECT theme FROM theme_shown`).Scan(&theme)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("store: read shown theme: %w", pgErr(err))
	}
	return theme, nil
}

// ThemeShow picks a theme over the dates. "" hands the choice back to them.
func (db *DB) ThemeShow(ctx context.Context, theme string) error {
	var err error
	if theme == "" {
		_, err = db.pool.Exec(ctx, `DELETE FROM theme_shown`)
	} else {
		_, err = db.pool.Exec(ctx, `
			INSERT INTO theme_shown (is_only, theme, updated_at) VALUES (TRUE, $1, $2)
			ON CONFLICT (is_only) DO UPDATE SET theme = EXCLUDED.theme, updated_at = EXCLUDED.updated_at`,
			theme, db.now())
	}
	if err != nil {
		return fmt.Errorf("store: show theme: %w", pgErr(err))
	}
	return nil
}
