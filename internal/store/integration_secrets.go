package store

import (
	"context"
	"time"
)

// IntegrationSecret is a secret a parent typed in Admin for an outside
// system, as it is kept: sealed. Only the kit opens it (internal/kit), and
// nothing sends it anywhere but the system it is for.
type IntegrationSecret struct {
	Key, Name string
	// Sealed is the value as outside.Runtime.Seal made it.
	Sealed string
	// SetBy is the person who typed it; nil once they are gone.
	SetBy *int64
	SetAt time.Time
}

const integrationSecretColumns = `integration_key, secret_name, sealed_value, set_by_id, set_at`

func scanIntegrationSecret(row Row) (IntegrationSecret, error) {
	var s IntegrationSecret
	err := row.Scan(&s.Key, &s.Name, &s.Sealed, &s.SetBy, &s.SetAt)
	return s, err
}

// IntegrationSecrets returns the typed secrets of one outside system, or of
// every one when key is "", by integration and name.
func (db *DB) IntegrationSecrets(ctx context.Context, key string) ([]IntegrationSecret, error) {
	return QueryAll(ctx, db, "list typed secrets of integration "+key, scanIntegrationSecret, `
		SELECT `+integrationSecretColumns+` FROM integration_secrets
		WHERE ($1 = '' OR integration_key = $1)
		ORDER BY integration_key, secret_name`, key)
}

// IntegrationSecretSet keeps a sealed secret for an outside system in place
// of any it had under that name, and forgets what is known about reaching
// the system, which was learned with the old one.
func (db *DB) IntegrationSecretSet(ctx context.Context, key, name, sealed string, setBy *int64) error {
	return db.InTx(ctx, func(tx Tx) error {
		err := Exec(ctx, tx, "set typed secret "+name+" of integration "+key, `
			INSERT INTO integration_secrets (integration_key, secret_name, sealed_value, set_by_id, set_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (integration_key, secret_name) DO UPDATE
			SET sealed_value = EXCLUDED.sealed_value, set_by_id = EXCLUDED.set_by_id, set_at = EXCLUDED.set_at`,
			key, name, sealed, setBy, db.Now())
		if err != nil {
			return err
		}
		return integrationUnchecked(ctx, tx, db.Now(), key)
	})
}

// IntegrationSecretClear forgets one typed secret, and what is known about
// reaching the system with it. It reports whether there was one.
func (db *DB) IntegrationSecretClear(ctx context.Context, key, name string) (bool, error) {
	var found bool
	err := db.InTx(ctx, func(tx Tx) error {
		n, err := ExecCount(ctx, tx, "clear typed secret "+name+" of integration "+key, `
			DELETE FROM integration_secrets WHERE integration_key = $1 AND secret_name = $2`, key, name)
		if err != nil || n == 0 {
			return err
		}
		found = true
		return integrationUnchecked(ctx, tx, db.Now(), key)
	})
	return found, err
}

// IntegrationSetClearing is IntegrationSet that, when forget is set, also
// forgets every typed secret of the system in the same transaction: its
// address changed, and a key must not follow it somewhere new. It returns
// the names of the secrets it cleared.
func (db *DB) IntegrationSetClearing(ctx context.Context, key string, settings map[string]string, forget bool) ([]string, error) {
	var cleared []string
	err := db.InTx(ctx, func(tx Tx) error {
		if err := integrationSet(ctx, tx, db.Now(), key, settings); err != nil {
			return err
		}
		if !forget {
			return nil
		}
		names, err := QueryAll(ctx, tx, "clear typed secrets of integration "+key, Value[string], `
			DELETE FROM integration_secrets WHERE integration_key = $1 RETURNING secret_name`, key)
		cleared = names
		return err
	})
	if err != nil {
		return nil, err
	}
	return cleared, nil
}

// integrationUnchecked forgets what is known about reaching an outside
// system, as a change of its settings does.
func integrationUnchecked(ctx context.Context, q Querier, now time.Time, key string) error {
	return Exec(ctx, q, "forget checks of integration "+key, `
		UPDATE integrations SET checked_at = NULL, ok_at = NULL, failure = '', failures = 0, updated_at = $2
		WHERE integration_key = $1`, key, now)
}
