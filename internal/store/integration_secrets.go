package store

import (
	"context"
	"slices"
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
		// The same lock a change of settings takes, so a key is never kept
		// for an address that is moving as it is typed.
		if _, err := lockIntegration(ctx, tx, db.Now(), key); err != nil {
			return err
		}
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
		// The same lock first as a set and a change of settings take, so
		// the three always write in one order and cannot deadlock.
		if _, err := lockIntegration(ctx, tx, db.Now(), key); err != nil {
			return err
		}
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

// lockIntegration makes sure an integration has a row and holds a lock on
// it until the transaction ends, and returns what the row held. A change of
// settings and the writing of a typed secret both take it, so they run one
// after the other.
func lockIntegration(ctx context.Context, tx Tx, now time.Time, key string) (Integration, error) {
	if err := Exec(ctx, tx, "make row for integration "+key, `
		INSERT INTO integrations (integration_key, settings, failure, updated_at) VALUES ($1, '{}', '', $2)
		ON CONFLICT (integration_key) DO NOTHING`, key, now); err != nil {
		return Integration{}, err
	}
	return QueryOne(ctx, tx, "lock integration "+key, scanIntegration, `
		SELECT `+integrationColumns+` FROM integrations WHERE integration_key = $1 FOR UPDATE`, key)
}

// SealedSecret is a typed secret that is already sealed, ready to be kept.
type SealedSecret struct {
	Name, Sealed string
}

// IntegrationSetClearing is IntegrationSet that also forgets every typed
// secret of the system, in the same transaction, when moved says its address
// changed: a key must not follow it somewhere new. moved is given the
// settings kept at that moment, read under a lock on the row, so a key typed
// at the same instant waits and is judged against what is really kept. An
// error from moved stops the change and is returned as it is. It returns
// the names of the secrets it cleared.
func (db *DB) IntegrationSetClearing(
	ctx context.Context, key string, settings map[string]string, moved func(kept map[string]string) (bool, error),
) ([]string, error) {
	return db.IntegrationSetWith(ctx, key, settings, nil, nil, moved)
}

// IntegrationSetWith is IntegrationSetClearing that also keeps sealed
// secrets in the same transaction: all of it is written or none. The
// secrets are written after any that moved cleared, so one sent with an
// address change is kept for the new address and is not among the names
// returned. moved is told what is kept, under the lock, and decides whether
// the address moved; it is the one place that may refuse for want of a PIN.
func (db *DB) IntegrationSetWith(
	ctx context.Context, key string, settings map[string]string, secrets []SealedSecret, setBy *int64,
	moved func(kept map[string]string) (bool, error),
) ([]string, error) {
	var cleared []string
	err := db.InTx(ctx, func(tx Tx) error {
		kept, err := lockIntegration(ctx, tx, db.Now(), key)
		if err != nil {
			return err
		}
		forget, err := moved(kept.Settings)
		if err != nil {
			return err
		}
		if err := integrationSet(ctx, tx, db.Now(), key, settings); err != nil {
			return err
		}
		cleared = nil
		if forget {
			names, err := QueryAll(ctx, tx, "clear typed secrets of integration "+key, Value[string], `
				DELETE FROM integration_secrets WHERE integration_key = $1 RETURNING secret_name`, key)
			if err != nil {
				return err
			}
			for _, name := range names {
				if !slices.ContainsFunc(secrets, func(s SealedSecret) bool { return s.Name == name }) {
					cleared = append(cleared, name)
				}
			}
		}
		for _, secret := range secrets {
			err := Exec(ctx, tx, "set typed secret "+secret.Name+" of integration "+key, `
				INSERT INTO integration_secrets (integration_key, secret_name, sealed_value, set_by_id, set_at)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (integration_key, secret_name) DO UPDATE
				SET sealed_value = EXCLUDED.sealed_value, set_by_id = EXCLUDED.set_by_id, set_at = EXCLUDED.set_at`,
				key, secret.Name, secret.Sealed, setBy, db.Now())
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.Sort(cleared)
	return cleared, nil
}

// integrationUnchecked forgets what is known about reaching an outside
// system, as a change of its settings does.
func integrationUnchecked(ctx context.Context, q Querier, now time.Time, key string) error {
	return Exec(ctx, q, "forget checks of integration "+key, `
		UPDATE integrations SET checked_at = NULL, ok_at = NULL, failure = '', failures = 0, failure_kind = '', failure_missing = '', needs_field = '', needs_message = '', updated_at = $2
		WHERE integration_key = $1`, key, now)
}
