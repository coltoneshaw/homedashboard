package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// PinSession is a person signed in on a device with their PIN.
type PinSession struct {
	ID         int64
	DeviceID   int64
	PersonID   int64
	CreatedAt  time.Time
	LastSeenAt time.Time
	// ExpiresAt is when the session ends whatever happens.
	ExpiresAt time.Time
	// EndedAt is set when someone ended it: the person, the idle timer, or a
	// newer session on the same device.
	EndedAt *time.Time
	// PersonRole and PersonActive come from the person's row, so whoever
	// resolves a session does not need a second query.
	PersonRole   string
	PersonActive bool
}

// PinSessionParams is what opening a PIN session takes.
type PinSessionParams struct {
	// TokenHash is the SHA-256 of the session token.
	TokenHash string
	DeviceID  int64
	PersonID  int64
	// CreatedAt is zero for the store clock's now.
	CreatedAt time.Time
	ExpiresAt time.Time
}

// PinThrottle counts wrong PINs for one person on one device.
type PinThrottle struct {
	PersonID int64
	DeviceID int64
	Failures int
	// LockedUntil is set while the pair is locked out.
	LockedUntil *time.Time
}

const pinSessionColumns = `s.id, s.device_id, s.person_id, s.created_at, s.last_seen_at, s.expires_at, s.ended_at,
	p.role, p.active`

func scanPinSession(row pgx.Row) (PinSession, error) {
	var s PinSession
	err := row.Scan(&s.ID, &s.DeviceID, &s.PersonID, &s.CreatedAt, &s.LastSeenAt, &s.ExpiresAt, &s.EndedAt,
		&s.PersonRole, &s.PersonActive)
	return s, err
}

// PinSessionByTokenHash returns the session holding a token, ended or not.
// Whether it is still good is the caller's rule, not the store's.
func (db *DB) PinSessionByTokenHash(ctx context.Context, tokenHash string) (PinSession, error) {
	s, err := scanPinSession(db.pool.QueryRow(ctx, `
		SELECT `+pinSessionColumns+`
		FROM pin_sessions s JOIN people p ON p.id = s.person_id
		WHERE s.token_hash = $1`, tokenHash))
	if err != nil {
		return PinSession{}, fmt.Errorf("store: get pin session: %w", pgErr(err))
	}
	return s, nil
}

// PinSessionCreateTx opens a PIN session.
func (db *DB) PinSessionCreateTx(ctx context.Context, tx Tx, p PinSessionParams) (PinSession, error) {
	at := db.timeOr(p.CreatedAt)
	s, err := scanPinSession(tx.tx.QueryRow(ctx, `
		WITH s AS (
			INSERT INTO pin_sessions (token_hash, device_id, person_id, created_at, last_seen_at, expires_at)
			VALUES ($1, $2, $3, $4, $4, $5)
			RETURNING *
		)
		SELECT `+pinSessionColumns+` FROM s JOIN people p ON p.id = s.person_id`,
		p.TokenHash, p.DeviceID, p.PersonID, at, p.ExpiresAt))
	if err != nil {
		return PinSession{}, fmt.Errorf("store: create pin session: %w", pgErr(err))
	}
	return s, nil
}

// PinSessionEndForDeviceTx ends every open PIN session on a device.
func (db *DB) PinSessionEndForDeviceTx(ctx context.Context, tx Tx, deviceID int64) error {
	_, err := tx.tx.Exec(ctx,
		`UPDATE pin_sessions SET ended_at = $2 WHERE device_id = $1 AND ended_at IS NULL`, deviceID, db.now())
	if err != nil {
		return fmt.Errorf("store: end pin sessions on device %d: %w", deviceID, pgErr(err))
	}
	return nil
}

// PinSessionEndForPerson ends every open PIN session a person has, on any
// device. Called when their PIN changes.
func (db *DB) PinSessionEndForPerson(ctx context.Context, personID int64) error {
	_, err := db.pool.Exec(ctx,
		`UPDATE pin_sessions SET ended_at = $2 WHERE person_id = $1 AND ended_at IS NULL`, personID, db.now())
	if err != nil {
		return fmt.Errorf("store: end pin sessions for person %d: %w", personID, pgErr(err))
	}
	return nil
}

// PinSessionEnd ends one PIN session. Ending one that has already ended is
// not an error.
func (db *DB) PinSessionEnd(ctx context.Context, id int64) error {
	_, err := db.pool.Exec(ctx,
		`UPDATE pin_sessions SET ended_at = $2 WHERE id = $1 AND ended_at IS NULL`, id, db.now())
	if err != nil {
		return fmt.Errorf("store: end pin session %d: %w", id, pgErr(err))
	}
	return nil
}

// PinSessionTouch records that someone was just active in a PIN session.
func (db *DB) PinSessionTouch(ctx context.Context, id int64) error {
	_, err := db.pool.Exec(ctx, `UPDATE pin_sessions SET last_seen_at = $2 WHERE id = $1`, id, db.now())
	if err != nil {
		return fmt.Errorf("store: touch pin session %d: %w", id, pgErr(err))
	}
	return nil
}

// PinThrottleLockTx returns the throttle row for a person on a device,
// creating it when there is none, and holds it locked until the transaction
// ends: two guesses at once are counted one after the other.
func (db *DB) PinThrottleLockTx(ctx context.Context, tx Tx, personID, deviceID int64) (PinThrottle, error) {
	_, err := tx.tx.Exec(ctx, `
		INSERT INTO pin_throttle (person_id, device_id, failures, updated_at)
		VALUES ($1, $2, 0, $3)
		ON CONFLICT (person_id, device_id) DO NOTHING`, personID, deviceID, db.now())
	if err != nil {
		return PinThrottle{}, fmt.Errorf("store: lock pin throttle: %w", pgErr(err))
	}
	th := PinThrottle{PersonID: personID, DeviceID: deviceID}
	err = tx.tx.QueryRow(ctx, `
		SELECT failures, locked_until FROM pin_throttle
		WHERE person_id = $1 AND device_id = $2
		FOR UPDATE`, personID, deviceID).Scan(&th.Failures, &th.LockedUntil)
	if err != nil {
		return PinThrottle{}, fmt.Errorf("store: lock pin throttle: %w", pgErr(err))
	}
	return th, nil
}

// PinThrottleSaveTx stores the count and the lock for a person on a device.
func (db *DB) PinThrottleSaveTx(ctx context.Context, tx Tx, th PinThrottle) error {
	_, err := tx.tx.Exec(ctx, `
		UPDATE pin_throttle SET failures = $3, locked_until = $4, updated_at = $5
		WHERE person_id = $1 AND device_id = $2`,
		th.PersonID, th.DeviceID, th.Failures, th.LockedUntil, db.now())
	if err != nil {
		return fmt.Errorf("store: save pin throttle: %w", pgErr(err))
	}
	return nil
}

// PinThrottleClearForPerson forgets every wrong guess at a person's PIN, on
// every device. Called when the PIN is reset.
func (db *DB) PinThrottleClearForPerson(ctx context.Context, personID int64) error {
	if _, err := db.pool.Exec(ctx, `DELETE FROM pin_throttle WHERE person_id = $1`, personID); err != nil {
		return fmt.Errorf("store: clear pin throttle for person %d: %w", personID, pgErr(err))
	}
	return nil
}
