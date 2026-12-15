package store

import (
	"context"
	"fmt"
)

// ModuleSwitches returns whether each module a parent has ever switched is
// on. A module that is not in the map has never been switched, and is on.
func (db *DB) ModuleSwitches(ctx context.Context) (map[string]bool, error) {
	rows, err := db.pool.Query(ctx, `SELECT module_id, enabled FROM module_switches`)
	if err != nil {
		return nil, fmt.Errorf("store: list module switches: %w", pgErr(err))
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		var enabled bool
		if err := rows.Scan(&id, &enabled); err != nil {
			return nil, fmt.Errorf("store: scan module switch: %w", pgErr(err))
		}
		out[id] = enabled
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list module switches: %w", pgErr(err))
	}
	return out, nil
}

// ModuleSwitch records that a module is on or off.
func (db *DB) ModuleSwitch(ctx context.Context, id string, enabled bool) error {
	_, err := db.pool.Exec(ctx, `
		INSERT INTO module_switches (module_id, enabled, updated_at) VALUES ($1, $2, $3)
		ON CONFLICT (module_id) DO UPDATE SET enabled = EXCLUDED.enabled, updated_at = EXCLUDED.updated_at`,
		id, enabled, db.now())
	if err != nil {
		return fmt.Errorf("store: switch module: %w", pgErr(err))
	}
	return nil
}
