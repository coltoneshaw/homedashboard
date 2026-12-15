package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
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

// ModuleSettings returns what a parent has set for one module, as the JSON
// object the module keeps. A module nobody has set anything for has "{}".
func (db *DB) ModuleSettings(ctx context.Context, id string) ([]byte, error) {
	var settings []byte
	err := db.pool.QueryRow(ctx, `SELECT settings FROM module_settings WHERE module_id = $1`, id).Scan(&settings)
	if errors.Is(err, pgx.ErrNoRows) {
		return []byte("{}"), nil
	}
	if err != nil {
		return nil, fmt.Errorf("store: read module settings: %w", pgErr(err))
	}
	return settings, nil
}

// ModuleSettingsSet replaces what a parent has set for one module. The
// settings must be a JSON object.
func (db *DB) ModuleSettingsSet(ctx context.Context, id string, settings []byte) error {
	_, err := db.pool.Exec(ctx, `
		INSERT INTO module_settings (module_id, settings, updated_at) VALUES ($1, $2, $3)
		ON CONFLICT (module_id) DO UPDATE SET settings = EXCLUDED.settings, updated_at = EXCLUDED.updated_at`,
		id, settings, db.now())
	if err != nil {
		return fmt.Errorf("store: set module settings: %w", pgErr(err))
	}
	return nil
}
