package store

import (
	"context"
	"fmt"
	"time"
)

// Device is an enrolled screen. Revoking is soft, and every method here sees
// live devices only: a revoked one is as good as gone.
type Device struct {
	ID   int64
	Name string
	// Kind is "wall" or "browser".
	Kind string
	// IdleSeconds is nil when the device uses the household value.
	IdleSeconds *int
	LayoutMode  string
	ColorScheme string
	LastSeenAt  *time.Time
	// LockedAt is when a parent locked the screen, or nil when it is not
	// locked. A locked screen takes no change without a parent.
	LockedAt  *time.Time
	CreatedAt time.Time
	// NoticesEndedFor is the person whose notices on this device the change
	// just made ended, 0 for nobody. Only a change that ends them sets it
	// (DeviceUpdate, DeviceSetTokenHash, DeviceEnrollRedeem,
	// DeviceClaimFinish, DeviceRevoke); it is not a column.
	NoticesEndedFor int64
}

// DeviceParams is what creating or updating a device takes.
type DeviceParams struct {
	Name        string
	Kind        string
	IdleSeconds *int
	LayoutMode  string
	ColorScheme string
	// TokenHash is the SHA-256 of the device token. Used on create only; a
	// token changes through DeviceSetTokenHash.
	TokenHash string
	// CreatedAt back-dates a seeded row; zero means the store clock's now.
	CreatedAt time.Time
}

const deviceColumns = `id, name, kind, idle_seconds, layout_mode, color_scheme, last_seen_at, locked_at, created_at`

func scanDevice(row Row) (Device, error) {
	var d Device
	err := row.Scan(&d.ID, &d.Name, &d.Kind, &d.IdleSeconds, &d.LayoutMode, &d.ColorScheme, &d.LastSeenAt, &d.LockedAt,
		&d.CreatedAt)
	return d, err
}

// DeviceList returns the live devices by name.
func (db *DB) DeviceList(ctx context.Context) ([]Device, error) {
	return QueryAll(ctx, db, "list devices", scanDevice, `
		SELECT `+deviceColumns+` FROM devices WHERE revoked_at IS NULL ORDER BY name, id`)
}

// DeviceGet returns one live device.
func (db *DB) DeviceGet(ctx context.Context, id int64) (Device, error) {
	return QueryOne(ctx, db, fmt.Sprintf("get device %d", id), scanDevice, `
		SELECT `+deviceColumns+` FROM devices WHERE id = $1 AND revoked_at IS NULL`, id)
}

// DeviceByTokenHash returns the live device holding a token.
func (db *DB) DeviceByTokenHash(ctx context.Context, tokenHash string) (Device, error) {
	return QueryOne(ctx, db, "get device by token", scanDevice, `
		SELECT `+deviceColumns+` FROM devices WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash)
}

// DeviceCreate enrolls a device. ErrConflict when a live device has the name.
// It takes the device lock, so it is ordered against a first-boot setup.
func (db *DB) DeviceCreate(ctx context.Context, p DeviceParams) (Device, error) {
	var d Device
	err := db.InTx(ctx, func(tx Tx) error {
		var err error
		d, err = db.DeviceCreateTx(ctx, tx, p)
		return err
	})
	return d, err
}

// deviceLockKey is the advisory lock every device creation takes, so that
// "no device exists" cannot change between a first-boot setup's check and its
// insert.
const deviceLockKey = "devices"

// DeviceLockTx takes the lock that orders device creation, until the
// transaction ends.
func (db *DB) DeviceLockTx(ctx context.Context, tx Tx) error {
	return Exec(ctx, tx, "lock devices", `SELECT pg_advisory_xact_lock(hashtext($1))`, deviceLockKey)
}

// DeviceCreateTx is DeviceCreate inside a transaction.
func (db *DB) DeviceCreateTx(ctx context.Context, tx Tx, p DeviceParams) (Device, error) {
	if err := db.DeviceLockTx(ctx, tx); err != nil {
		return Device{}, err
	}
	return QueryOne(ctx, tx, "create device", scanDevice, `
		INSERT INTO devices (name, kind, token_hash, idle_seconds, layout_mode, color_scheme, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING `+deviceColumns,
		p.Name, p.Kind, p.TokenHash, p.IdleSeconds, p.LayoutMode, p.ColorScheme, db.timeOr(p.CreatedAt))
}

// DevicesLive counts the devices that are not revoked: the screens that
// are enrolled, or whose link has not been opened yet.
func (db *DB) DevicesLive(ctx context.Context) (int, error) {
	return QueryOne(ctx, db, "count live devices", Value[int],
		`SELECT count(*) FROM devices WHERE revoked_at IS NULL`)
}

// DevicesLiveTx is DevicesLive inside a transaction.
func (db *DB) DevicesLiveTx(ctx context.Context, tx Tx) (int, error) {
	return QueryOne(ctx, tx, "count live devices", Value[int],
		`SELECT count(*) FROM devices WHERE revoked_at IS NULL`)
}

// DeviceUpdate replaces a live device's details, leaving its token alone. One
// that becomes a wall is nobody's phone any more, so notices on it end.
func (db *DB) DeviceUpdate(ctx context.Context, id int64, p DeviceParams) (Device, error) {
	var d Device
	err := db.InTx(ctx, func(tx Tx) error {
		var err error
		d, err = QueryOne(ctx, tx, fmt.Sprintf("update device %d", id), scanDevice, `
			UPDATE devices
			SET name = $2, kind = $3, idle_seconds = $4, layout_mode = $5, color_scheme = $6
			WHERE id = $1 AND revoked_at IS NULL
			RETURNING `+deviceColumns,
			id, p.Name, p.Kind, p.IdleSeconds, p.LayoutMode, p.ColorScheme)
		if err != nil || d.Kind != "wall" {
			return err
		}
		d.NoticesEndedFor, err = db.pushForgetDeviceTx(ctx, tx, id)
		return err
	})
	return d, err
}

// DeviceSetTokenHash gives a live device a new token and ends any PIN session
// on it and notices on it: whoever holds the old token is signed out of
// everything, and the browser that takes the new one may be someone else's.
func (db *DB) DeviceSetTokenHash(ctx context.Context, id int64, tokenHash string) (Device, error) {
	var d Device
	err := db.InTx(ctx, func(tx Tx) error {
		var err error
		d, err = QueryOne(ctx, tx, fmt.Sprintf("rotate token for device %d", id), scanDevice, `
			UPDATE devices SET token_hash = $2
			WHERE id = $1 AND revoked_at IS NULL
			RETURNING `+deviceColumns, id, tokenHash)
		if err != nil {
			return err
		}
		if d.NoticesEndedFor, err = db.pushForgetDeviceTx(ctx, tx, id); err != nil {
			return err
		}
		return db.PinSessionEndForDeviceTx(ctx, tx, id)
	})
	return d, err
}

// DeviceLiveHoldTx holds a device's row until the transaction ends and says
// it is there: store.ErrNotFound when the id is unknown or the device is
// revoked, so a caller can refuse before it writes anything about it. The
// lock is FOR NO KEY UPDATE, not FOR UPDATE: it still waits for a revoke
// (an UPDATE), but it does not conflict with the FOR KEY SHARE that a write
// to pin_misses or pin_sessions takes through its foreign key. With FOR
// UPDATE, an unlock holding the row and waiting for the throttle row could
// deadlock with a wrong PIN holding the throttle row and waiting on the row.
// A caller that also needs the throttle row takes it first (the lock order at
// the top of auth/pinsession.go), so it never waits for that row while
// holding this one; the FOR NO KEY UPDATE still lets a wrong PIN's key share
// through for the rest of the transaction.
func (db *DB) DeviceLiveHoldTx(ctx context.Context, tx Tx, id int64) error {
	return ExecOne(ctx, tx, fmt.Sprintf("hold device %d", id),
		`SELECT 1 FROM devices WHERE id = $1 AND revoked_at IS NULL FOR NO KEY UPDATE`, id)
}

// DeviceSignInStateTx holds a device's row, under the same lock
// DeviceSetLocked takes, until the transaction ends and says whether the
// screen is kid locked now and whether a PIN session is live on it: not
// ended, not past its cap, seen since idleSince, and its person active. A
// sign-in decides from this, so a lock or a sign-in that lands between a
// request's read and its commit is seen. store.ErrNotFound when the device
// is unknown or revoked.
func (db *DB) DeviceSignInStateTx(ctx context.Context, tx Tx, id int64, now, idleSince time.Time) (locked, signedIn bool, err error) {
	type state struct{ locked, signedIn bool }
	st, err := QueryOne(ctx, tx, fmt.Sprintf("read sign-in state of device %d", id),
		func(r Row) (state, error) {
			var v state
			err := r.Scan(&v.locked, &v.signedIn)
			return v, err
		}, `
		SELECT d.locked_at IS NOT NULL,
			EXISTS (
				SELECT 1 FROM pin_sessions s JOIN people p ON p.id = s.person_id
				WHERE s.device_id = d.id AND s.ended_at IS NULL AND s.expires_at > $2
					AND s.last_seen_at > $3 AND p.active)
		FROM devices d WHERE d.id = $1 AND d.revoked_at IS NULL
		FOR UPDATE OF d`, id, now, idleSince)
	return st.locked, st.signedIn, err
}

// DeviceRevoke retires a device, ends any PIN session on it and stops notices
// on it. Its name is free for a new device at once.
func (db *DB) DeviceRevoke(ctx context.Context, id int64) (Device, error) {
	var d Device
	err := db.InTx(ctx, func(tx Tx) error {
		var err error
		d, err = QueryOne(ctx, tx, fmt.Sprintf("revoke device %d", id), scanDevice, `
			UPDATE devices SET revoked_at = $2 WHERE id = $1 AND revoked_at IS NULL
			RETURNING `+deviceColumns, id, db.Now())
		if err != nil {
			return err
		}
		if d.NoticesEndedFor, err = db.pushForgetDeviceTx(ctx, tx, id); err != nil {
			return err
		}
		return db.PinSessionEndForDeviceTx(ctx, tx, id)
	})
	return d, err
}

// DeviceSetLocked locks a screen or unlocks it, and returns it as it now is.
// Locking one that is locked keeps when it was first locked. Locking it ends
// any PIN session on it: whoever locks a screen leaves it to the kids.
func (db *DB) DeviceSetLocked(ctx context.Context, id int64, locked bool) (Device, error) {
	var at *time.Time
	if locked {
		now := db.Now()
		at = &now
	}
	var d Device
	err := db.InTx(ctx, func(tx Tx) error {
		var err error
		d, err = QueryOne(ctx, tx, fmt.Sprintf("lock device %d", id), scanDevice, `
			UPDATE devices SET locked_at = CASE WHEN $2::timestamptz IS NULL THEN NULL ELSE COALESCE(locked_at, $2) END
			WHERE id = $1 AND revoked_at IS NULL
			RETURNING `+deviceColumns, id, at)
		if err != nil || !locked {
			return err
		}
		return db.PinSessionEndForDeviceTx(ctx, tx, id)
	})
	return d, err
}

// DeviceTouch records that a device was just seen.
func (db *DB) DeviceTouch(ctx context.Context, id int64) error {
	return Exec(ctx, db, fmt.Sprintf("touch device %d", id),
		`UPDATE devices SET last_seen_at = $2 WHERE id = $1`, id, db.Now())
}

// DeviceEnrollCodeAdd stores the hash of a new enroll code for a live device.
// Codes it had before stop working: the newest link is the only one.
func (db *DB) DeviceEnrollCodeAdd(ctx context.Context, deviceID int64, codeHash string, expiresAt time.Time) error {
	return db.InTx(ctx, func(tx Tx) error {
		now := db.Now()
		if err := ExecOne(ctx, tx, fmt.Sprintf("find device %d", deviceID),
			`SELECT 1 FROM devices WHERE id = $1 AND revoked_at IS NULL FOR UPDATE`, deviceID); err != nil {
			return err
		}
		if err := Exec(ctx, tx, "retire old enroll codes",
			`UPDATE device_enroll_codes SET used_at = $2 WHERE device_id = $1 AND used_at IS NULL`, deviceID, now); err != nil {
			return err
		}
		return Exec(ctx, tx, "add enroll code",
			`INSERT INTO device_enroll_codes (device_id, code_hash, expires_at, created_at) VALUES ($1, $2, $3, $4)`,
			deviceID, codeHash, expiresAt, now)
	})
}

// DeviceEnrollRedeem uses up an enroll code and gives its device a new token,
// ending any PIN session on it and notices on it, all in one transaction. With carryLock the
// device ends up locked, keeping when it was first locked: a locked screen
// that redeems a link for another device does not shed its lock. ErrNotFound when the
// code is unknown, used, expired or its device is revoked: the caller cannot
// tell which. Of two redeems of one code at once, exactly one succeeds.
func (db *DB) DeviceEnrollRedeem(ctx context.Context, codeHash, newTokenHash string, carryLock bool) (Device, error) {
	var d Device
	err := db.InTx(ctx, func(tx Tx) error {
		now := db.Now()
		id, err := QueryOne(ctx, tx, "redeem enroll code", func(r Row) (int64, error) {
			var id int64
			err := r.Scan(&id)
			return id, err
		}, `
			UPDATE device_enroll_codes c SET used_at = $2
			FROM devices d
			WHERE c.code_hash = $1 AND c.used_at IS NULL AND c.expires_at > $2
			  AND d.id = c.device_id AND d.revoked_at IS NULL
			RETURNING c.device_id`, codeHash, now)
		if err != nil {
			return err
		}
		d, err = QueryOne(ctx, tx, "set token on enroll", scanDevice, `
			UPDATE devices SET token_hash = $2,
				locked_at = CASE WHEN $3 THEN COALESCE(locked_at, $4) ELSE locked_at END
			WHERE id = $1 AND revoked_at IS NULL
			RETURNING `+deviceColumns, id, newTokenHash, carryLock, now)
		if err != nil {
			return err
		}
		if d.NoticesEndedFor, err = db.pushForgetDeviceTx(ctx, tx, id); err != nil {
			return err
		}
		return db.PinSessionEndForDeviceTx(ctx, tx, id)
	})
	return d, err
}
