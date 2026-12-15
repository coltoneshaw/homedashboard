package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type moduleSwitch struct {
	id      string
	enabled bool
}

func scanModuleSwitch(row pgx.Row) (moduleSwitch, error) {
	var s moduleSwitch
	err := row.Scan(&s.id, &s.enabled)
	return s, err
}

// ModuleSwitches returns whether each module a parent has ever switched is
// on. A module that is not in the map has never been switched, and is on.
func (db *DB) ModuleSwitches(ctx context.Context) (map[string]bool, error) {
	switches, err := queryAll(ctx, db.pool, "list module switches", scanModuleSwitch,
		`SELECT module_id, enabled FROM module_switches`)
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(switches))
	for _, s := range switches {
		out[s.id] = s.enabled
	}
	return out, nil
}

// ModuleSwitch records that a module is on or off.
func (db *DB) ModuleSwitch(ctx context.Context, id string, enabled bool) error {
	return exec(ctx, db.pool, "switch module", `
		INSERT INTO module_switches (module_id, enabled, updated_at) VALUES ($1, $2, $3)
		ON CONFLICT (module_id) DO UPDATE SET enabled = EXCLUDED.enabled, updated_at = EXCLUDED.updated_at`,
		id, enabled, db.now())
}

// ModuleSettings returns what a parent has set for one module, as the JSON
// object the module keeps. A module nobody has set anything for has "{}".
func (db *DB) ModuleSettings(ctx context.Context, id string) ([]byte, error) {
	settings, err := queryOne(ctx, db.pool, "read module settings", scanValue[[]byte],
		`SELECT settings FROM module_settings WHERE module_id = $1`, id)
	if errors.Is(err, ErrNotFound) {
		return []byte("{}"), nil
	}
	return settings, err
}

// ModuleSettingsSet replaces what a parent has set for one module. The
// settings must be a JSON object.
func (db *DB) ModuleSettingsSet(ctx context.Context, id string, settings []byte) error {
	return exec(ctx, db.pool, "set module settings", `
		INSERT INTO module_settings (module_id, settings, updated_at) VALUES ($1, $2, $3)
		ON CONFLICT (module_id) DO UPDATE SET settings = EXCLUDED.settings, updated_at = EXCLUDED.updated_at`,
		id, settings, db.now())
}
