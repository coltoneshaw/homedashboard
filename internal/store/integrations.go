package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Integration is what is kept for one outside system: what a parent set for
// it and how the last attempt to reach it went. Its secrets are not kept.
type Integration struct {
	Key string
	// Settings are the non-secret fields a parent filled in, by field key.
	Settings map[string]string
	// CheckedAt is when it was last tried; nil when it never has been.
	CheckedAt *time.Time
	// OKAt is when it last answered.
	OKAt *time.Time
	// Failure says why the last try failed, "" when it did not.
	Failure string
	// Failures is how many tries in a row have failed.
	Failures int
	// FailureKind is wrong_key, missing_permission or unreachable while the
	// last try failed, "" otherwise. FailureMissing names the permission a
	// missing_permission lacks, when the system said.
	FailureKind, FailureMissing string
	// NeedsField and NeedsMessage say what a parent must choose before it
	// can be read: the setting's key and a sentence. "" when nothing.
	NeedsField, NeedsMessage string
}

const integrationColumns = `integration_key, settings, checked_at, ok_at, failure, failures, failure_kind, failure_missing, needs_field, needs_message`

func scanIntegration(row Row) (Integration, error) {
	var (
		i   Integration
		raw []byte
	)
	if err := row.Scan(&i.Key, &raw, &i.CheckedAt, &i.OKAt, &i.Failure, &i.Failures, &i.FailureKind, &i.FailureMissing, &i.NeedsField, &i.NeedsMessage); err != nil {
		return i, err
	}
	if err := json.Unmarshal(raw, &i.Settings); err != nil {
		// Written by another build: nothing set is the safe reading.
		i.Settings = nil
	}
	if i.Settings == nil {
		i.Settings = map[string]string{}
	}
	return i, nil
}

// Integrations returns what is kept for every outside system that has ever
// been set up or tried, by key.
func (db *DB) Integrations(ctx context.Context) (map[string]Integration, error) {
	rows, err := QueryAll(ctx, db, "list integrations", scanIntegration,
		`SELECT `+integrationColumns+` FROM integrations`)
	if err != nil {
		return nil, err
	}
	out := make(map[string]Integration, len(rows))
	for n := range rows {
		out[rows[n].Key] = rows[n]
	}
	return out, nil
}

// Integration returns what is kept for one outside system. One nobody has
// set up or tried is not an error: it has no settings and no history.
func (db *DB) Integration(ctx context.Context, key string) (Integration, error) {
	all, err := QueryAll(ctx, db, "get integration "+key, scanIntegration,
		`SELECT `+integrationColumns+` FROM integrations WHERE integration_key = $1`, key)
	if err != nil {
		return Integration{}, err
	}
	if len(all) == 0 {
		return Integration{Key: key, Settings: map[string]string{}}, nil
	}
	return all[0], nil
}

// IntegrationSet replaces what a parent has set for an outside system. What
// is known about reaching it is forgotten, because it was learned with the
// old settings.
func (db *DB) IntegrationSet(ctx context.Context, key string, settings map[string]string) error {
	return integrationSet(ctx, db, db.Now(), key, settings)
}

func integrationSet(ctx context.Context, q Querier, now time.Time, key string, settings map[string]string) error {
	raw, err := json.Marshal(settings)
	if err != nil {
		return fmt.Errorf("store: set integration %s: %w", key, err)
	}
	return Exec(ctx, q, "set integration "+key, `
		INSERT INTO integrations (integration_key, settings, failure, updated_at) VALUES ($1, $2, '', $3)
		ON CONFLICT (integration_key) DO UPDATE
		SET settings = EXCLUDED.settings, checked_at = NULL, ok_at = NULL, failure = '', failures = 0,
		    failure_kind = '', failure_missing = '', needs_field = '', needs_message = '',
		    updated_at = EXCLUDED.updated_at`,
		key, raw, now)
}

// IntegrationChecked records an attempt to reach an outside system: failure
// is "" when it answered, and kind and missing say what sort of failure it
// was (both "" when it did not fail). It reports whether that is a change
// from last time (it started failing, failed differently, or came back), so
// a caller can tell the screens only then.
func (db *DB) IntegrationChecked(ctx context.Context, key, failure, kind, missing string) (changed bool, err error) {
	if len(failure) > 300 {
		failure = failure[:300]
	}
	before, err := db.Integration(ctx, key)
	if err != nil {
		return false, err
	}
	now := db.Now()
	err = Exec(ctx, db, "record check of integration "+key, `
		INSERT INTO integrations (integration_key, settings, checked_at, ok_at, failure, failures, failure_kind, failure_missing, updated_at)
		VALUES ($1, '{}', $2, CASE WHEN $3 = '' THEN $2::timestamptz END, $3, CASE WHEN $3 = '' THEN 0 ELSE 1 END, $4, $5, $2)
		ON CONFLICT (integration_key) DO UPDATE
		SET checked_at = EXCLUDED.checked_at, ok_at = COALESCE(EXCLUDED.ok_at, integrations.ok_at),
		    failure = EXCLUDED.failure,
		    failures = CASE WHEN EXCLUDED.failure = '' THEN 0 ELSE integrations.failures + 1 END,
		    failure_kind = EXCLUDED.failure_kind, failure_missing = EXCLUDED.failure_missing,
		    needs_field = '', needs_message = '',
		    updated_at = EXCLUDED.updated_at`,
		key, now, failure, kind, missing)
	if err != nil {
		return false, err
	}
	return before.CheckedAt == nil || before.Failure != failure || before.FailureMissing != missing || before.NeedsField != "", nil
}

// IntegrationNeeds records an attempt that reached an outside system and
// found it waiting for a parent to choose something: field is the setting's
// key and message the sentence. It is not a failure: the system answered, so
// the failure count and kind are cleared. It reports whether that is a
// change from last time, so a caller can tell the screens only then.
func (db *DB) IntegrationNeeds(ctx context.Context, key, field, message string) (changed bool, err error) {
	before, err := db.Integration(ctx, key)
	if err != nil {
		return false, err
	}
	now := db.Now()
	err = Exec(ctx, db, "record choice needed by integration "+key, `
		INSERT INTO integrations (integration_key, settings, checked_at, ok_at, failure, needs_field, needs_message, updated_at)
		VALUES ($1, '{}', $2, $2, '', $3, $4, $2)
		ON CONFLICT (integration_key) DO UPDATE
		SET checked_at = EXCLUDED.checked_at, ok_at = EXCLUDED.ok_at,
		    failure = '', failures = 0, failure_kind = '', failure_missing = '',
		    needs_field = EXCLUDED.needs_field, needs_message = EXCLUDED.needs_message,
		    updated_at = EXCLUDED.updated_at`,
		key, now, field, message)
	if err != nil {
		return false, err
	}
	return before.CheckedAt == nil || before.Failure != "" || before.NeedsField != field || before.NeedsMessage != message, nil
}
