package store

import (
	"context"
	"fmt"
	"time"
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

// PinThrottle counts wrong PINs tapped on one device.
type PinThrottle struct {
	DeviceID int64
	Failures int
	// LockedUntil is set while the device takes no PIN at all.
	LockedUntil *time.Time
}

const pinSessionColumns = `s.id, s.device_id, s.person_id, s.created_at, s.last_seen_at, s.expires_at, s.ended_at,
	p.role, p.active`

func scanPinSession(row Row) (PinSession, error) {
	var s PinSession
	err := row.Scan(&s.ID, &s.DeviceID, &s.PersonID, &s.CreatedAt, &s.LastSeenAt, &s.ExpiresAt, &s.EndedAt,
		&s.PersonRole, &s.PersonActive)
	return s, err
}

// PinSessionByTokenHash returns the session holding a token, ended or not.
// Whether it is still good is the caller's rule, not the store's.
func (db *DB) PinSessionByTokenHash(ctx context.Context, tokenHash string) (PinSession, error) {
	return QueryOne(ctx, db, "get pin session", scanPinSession, `
		SELECT `+pinSessionColumns+`
		FROM pin_sessions s JOIN people p ON p.id = s.person_id
		WHERE s.token_hash = $1`, tokenHash)
}

// PinSessionCreateTx opens a PIN session.
func (db *DB) PinSessionCreateTx(ctx context.Context, tx Tx, p PinSessionParams) (PinSession, error) {
	at := db.timeOr(p.CreatedAt)
	return QueryOne(ctx, tx, "create pin session", scanPinSession, `
		WITH s AS (
			INSERT INTO pin_sessions (token_hash, device_id, person_id, created_at, last_seen_at, expires_at)
			VALUES ($1, $2, $3, $4, $4, $5)
			RETURNING id, device_id, person_id, created_at, last_seen_at, expires_at, ended_at
		)
		SELECT `+pinSessionColumns+` FROM s JOIN people p ON p.id = s.person_id`,
		p.TokenHash, p.DeviceID, p.PersonID, at, p.ExpiresAt)
}

// PinSessionEndForDeviceTx ends every open PIN session on a device.
func (db *DB) PinSessionEndForDeviceTx(ctx context.Context, tx Tx, deviceID int64) error {
	return Exec(ctx, tx, fmt.Sprintf("end pin sessions on device %d", deviceID),
		`UPDATE pin_sessions SET ended_at = $2 WHERE device_id = $1 AND ended_at IS NULL`, deviceID, db.Now())
}

// PinSessionEndForPerson ends every open PIN session a person has, on any
// device. Called when their PIN changes.
func (db *DB) PinSessionEndForPerson(ctx context.Context, personID int64) error {
	return db.pinSessionEndForPerson(ctx, db, personID)
}

// PinSessionEndForPersonTx is PinSessionEndForPerson inside a transaction.
func (db *DB) PinSessionEndForPersonTx(ctx context.Context, tx Tx, personID int64) error {
	return db.pinSessionEndForPerson(ctx, tx, personID)
}

func (db *DB) pinSessionEndForPerson(ctx context.Context, q Querier, personID int64) error {
	return Exec(ctx, q, fmt.Sprintf("end pin sessions for person %d", personID),
		`UPDATE pin_sessions SET ended_at = $2 WHERE person_id = $1 AND ended_at IS NULL`, personID, db.Now())
}

// PinSessionEnd ends one PIN session. Ending one that has already ended is
// not an error.
func (db *DB) PinSessionEnd(ctx context.Context, id int64) error {
	return Exec(ctx, db, fmt.Sprintf("end pin session %d", id),
		`UPDATE pin_sessions SET ended_at = $2 WHERE id = $1 AND ended_at IS NULL`, id, db.Now())
}

// PinSessionTouch records that someone was just active in a PIN session.
func (db *DB) PinSessionTouch(ctx context.Context, id int64) error {
	return Exec(ctx, db, fmt.Sprintf("touch pin session %d", id),
		`UPDATE pin_sessions SET last_seen_at = $2 WHERE id = $1`, id, db.Now())
}

// PinThrottleLockTx returns the throttle row for a device, creating it when
// there is none, and holds it locked until the transaction ends: two guesses
// at once are counted one after the other.
func (db *DB) PinThrottleLockTx(ctx context.Context, tx Tx, deviceID int64) (PinThrottle, error) {
	err := Exec(ctx, tx, "lock pin throttle", `
		INSERT INTO pin_throttle (device_id, failures, updated_at) VALUES ($1, 0, $2)
		ON CONFLICT (device_id) DO NOTHING`, deviceID, db.Now())
	if err != nil {
		return PinThrottle{}, err
	}
	scan := func(row Row) (PinThrottle, error) {
		th := PinThrottle{DeviceID: deviceID}
		err := row.Scan(&th.Failures, &th.LockedUntil)
		return th, err
	}
	return QueryOne(ctx, tx, "lock pin throttle", scan,
		`SELECT failures, locked_until FROM pin_throttle WHERE device_id = $1 FOR UPDATE`, deviceID)
}

// PinThrottleSaveTx stores the count and the lock for a device.
func (db *DB) PinThrottleSaveTx(ctx context.Context, tx Tx, th PinThrottle) error {
	return Exec(ctx, tx, "save pin throttle", `
		UPDATE pin_throttle SET failures = $2, locked_until = $3, updated_at = $4 WHERE device_id = $1`,
		th.DeviceID, th.Failures, th.LockedUntil, db.Now())
}

// PinThrottleClear forgets every wrong PIN on every device. Called when a
// PIN is set, which only a parent or the command line can do: it is the way
// out of a screen someone locked by guessing.
func (db *DB) PinThrottleClear(ctx context.Context) error {
	return Exec(ctx, db, "clear pin throttle", `DELETE FROM pin_throttle`)
}

// PinThrottleClearTx is PinThrottleClear inside a transaction.
func (db *DB) PinThrottleClearTx(ctx context.Context, tx Tx) error {
	return Exec(ctx, tx, "clear pin throttle", `DELETE FROM pin_throttle`)
}
