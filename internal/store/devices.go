package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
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

func scanDevice(row pgx.Row) (Device, error) {
	var d Device
	err := row.Scan(&d.ID, &d.Name, &d.Kind, &d.IdleSeconds, &d.LayoutMode, &d.ColorScheme, &d.LastSeenAt, &d.LockedAt,
		&d.CreatedAt)
	return d, err
}

// DeviceList returns the live devices by name.
func (db *DB) DeviceList(ctx context.Context) ([]Device, error) {
	return queryAll(ctx, db.pool, "list devices", scanDevice, `
		SELECT `+deviceColumns+` FROM devices WHERE revoked_at IS NULL ORDER BY name, id`)
}

// DeviceGet returns one live device.
func (db *DB) DeviceGet(ctx context.Context, id int64) (Device, error) {
	return queryOne(ctx, db.pool, fmt.Sprintf("get device %d", id), scanDevice, `
		SELECT `+deviceColumns+` FROM devices WHERE id = $1 AND revoked_at IS NULL`, id)
}

// DeviceByTokenHash returns the live device holding a token.
func (db *DB) DeviceByTokenHash(ctx context.Context, tokenHash string) (Device, error) {
	return queryOne(ctx, db.pool, "get device by token", scanDevice, `
		SELECT `+deviceColumns+` FROM devices WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash)
}

// DeviceCreate enrols a device. ErrConflict when a live device has the name.
func (db *DB) DeviceCreate(ctx context.Context, p DeviceParams) (Device, error) {
	return queryOne(ctx, db.pool, "create device", scanDevice, `
		INSERT INTO devices (name, kind, token_hash, idle_seconds, layout_mode, color_scheme, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING `+deviceColumns,
		p.Name, p.Kind, p.TokenHash, p.IdleSeconds, p.LayoutMode, p.ColorScheme, db.timeOr(p.CreatedAt))
}

// DeviceUpdate replaces a live device's details, leaving its token alone.
func (db *DB) DeviceUpdate(ctx context.Context, id int64, p DeviceParams) (Device, error) {
	return queryOne(ctx, db.pool, fmt.Sprintf("update device %d", id), scanDevice, `
		UPDATE devices
		SET name = $2, kind = $3, idle_seconds = $4, layout_mode = $5, color_scheme = $6
		WHERE id = $1 AND revoked_at IS NULL
		RETURNING `+deviceColumns,
		id, p.Name, p.Kind, p.IdleSeconds, p.LayoutMode, p.ColorScheme)
}

// DeviceSetTokenHash gives a live device a new token and ends any PIN session
// on it: whoever holds the old token is signed out of everything.
func (db *DB) DeviceSetTokenHash(ctx context.Context, id int64, tokenHash string) (Device, error) {
	var d Device
	err := db.InTx(ctx, func(tx Tx) error {
		var err error
		d, err = queryOne(ctx, tx.tx, fmt.Sprintf("rotate token for device %d", id), scanDevice, `
			UPDATE devices SET token_hash = $2
			WHERE id = $1 AND revoked_at IS NULL
			RETURNING `+deviceColumns, id, tokenHash)
		if err != nil {
			return err
		}
		return db.PinSessionEndForDeviceTx(ctx, tx, id)
	})
	return d, err
}

// DeviceRevoke retires a device and ends any PIN session on it. Its name is
// free for a new device at once.
func (db *DB) DeviceRevoke(ctx context.Context, id int64) error {
	return db.InTx(ctx, func(tx Tx) error {
		err := execOne(ctx, tx.tx, fmt.Sprintf("revoke device %d", id),
			`UPDATE devices SET revoked_at = $2 WHERE id = $1 AND revoked_at IS NULL`, id, db.now())
		if err != nil {
			return err
		}
		return db.PinSessionEndForDeviceTx(ctx, tx, id)
	})
}

// DeviceSetLocked locks a screen or unlocks it, and returns it as it now is.
// Locking one that is locked keeps when it was first locked.
func (db *DB) DeviceSetLocked(ctx context.Context, id int64, locked bool) (Device, error) {
	var at *time.Time
	if locked {
		now := db.now()
		at = &now
	}
	return queryOne(ctx, db.pool, fmt.Sprintf("lock device %d", id), scanDevice, `
		UPDATE devices SET locked_at = CASE WHEN $2::timestamptz IS NULL THEN NULL ELSE COALESCE(locked_at, $2) END
		WHERE id = $1 AND revoked_at IS NULL
		RETURNING `+deviceColumns, id, at)
}

// DeviceTouch records that a device was just seen.
func (db *DB) DeviceTouch(ctx context.Context, id int64) error {
	return exec(ctx, db.pool, fmt.Sprintf("touch device %d", id),
		`UPDATE devices SET last_seen_at = $2 WHERE id = $1`, id, db.now())
}
