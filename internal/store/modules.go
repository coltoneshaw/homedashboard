package store

import (
	"context"
	"errors"
)

type moduleSwitch struct {
	id      string
	enabled bool
}

func scanModuleSwitch(row Row) (moduleSwitch, error) {
	var s moduleSwitch
	err := row.Scan(&s.id, &s.enabled)
	return s, err
}

// ModuleSwitches returns whether each module a parent has ever switched is
// on. A module that is not in the map has never been switched, and is on.
func (db *DB) ModuleSwitches(ctx context.Context) (map[string]bool, error) {
	switches, err := QueryAll(ctx, db, "list module switches", scanModuleSwitch,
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
	return Exec(ctx, db, "switch module", `
		INSERT INTO module_switches (module_id, enabled, updated_at) VALUES ($1, $2, $3)
		ON CONFLICT (module_id) DO UPDATE SET enabled = EXCLUDED.enabled, updated_at = EXCLUDED.updated_at`,
		id, enabled, db.Now())
}

// ModuleSettings returns what a parent has set for one module, as the JSON
// object the module keeps. A module nobody has set anything for has "{}".
func (db *DB) ModuleSettings(ctx context.Context, id string) ([]byte, error) {
	settings, err := QueryOne(ctx, db, "read module settings", Value[[]byte],
		`SELECT settings FROM module_settings WHERE module_id = $1`, id)
	if errors.Is(err, ErrNotFound) {
		return []byte("{}"), nil
	}
	return settings, err
}

// ModuleSettingsSet replaces what a parent has set for one module. The
// settings must be a JSON object.
func (db *DB) ModuleSettingsSet(ctx context.Context, id string, settings []byte) error {
	return Exec(ctx, db, "set module settings", `
		INSERT INTO module_settings (module_id, settings, updated_at) VALUES ($1, $2, $3)
		ON CONFLICT (module_id) DO UPDATE SET settings = EXCLUDED.settings, updated_at = EXCLUDED.updated_at`,
		id, settings, db.Now())
}

// ModuleSettingsChange stores what change makes of one module's stored
// settings. Changes to one module take turns, so none undoes another. An
// error from change is returned as it is and nothing is written.
func (db *DB) ModuleSettingsChange(ctx context.Context, id string, change func(stored []byte) ([]byte, error)) error {
	return db.InTx(ctx, func(tx Tx) error {
		if err := Exec(ctx, tx, "lock module settings",
			`SELECT pg_advisory_xact_lock(hashtext($1))`, "module-settings:"+id); err != nil {
			return err
		}
		stored, err := QueryOne(ctx, tx, "read module settings", Value[[]byte],
			`SELECT settings FROM module_settings WHERE module_id = $1`, id)
		if errors.Is(err, ErrNotFound) {
			stored = []byte("{}")
		} else if err != nil {
			return err
		}
		next, err := change(stored)
		if err != nil {
			return err
		}
		return Exec(ctx, tx, "set module settings", `
			INSERT INTO module_settings (module_id, settings, updated_at) VALUES ($1, $2, $3)
			ON CONFLICT (module_id) DO UPDATE SET settings = EXCLUDED.settings, updated_at = EXCLUDED.updated_at`,
			id, next, tx.Now())
	})
}
