package store

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Which phones get notices. A subscription is one device's, for the one
// person who turned it on. Its address and keys are sealed by the caller
// (outside.Runtime.Seal) and only ever read back by whoever sends to it: no
// list here carries them.

var (
	// ErrPushOtherPerson says the device's subscription is another active
	// person's.
	ErrPushOtherPerson = errors.New("store: this device's notices are another person's")
	// ErrPushOtherDevice says another live device of an active person already
	// has the address. It never says whose.
	ErrPushOtherDevice = errors.New("store: another device has this address")
)

// PushSubscription is a phone that gets notices, as a list shows it: never
// its address or its keys.
type PushSubscription struct {
	ID         int64
	DeviceID   int64
	DeviceName string
	PersonID   int64
	PersonName string
	// Service is the push service: "apple", "google" or "mozilla".
	Service string
	// VapidID names the server's key it was made with. One that is not the
	// key in use now needs turning on again.
	VapidID    string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	LastSentAt *time.Time
}

const pushSubscriptionSelect = `
	SELECT s.id, s.device_id, d.name, s.person_id, p.name, s.service, s.vapid_id, s.created_at, s.updated_at, s.last_sent_at
	FROM push_subscriptions s
	JOIN devices d ON d.id = s.device_id
	JOIN people p ON p.id = s.person_id
	WHERE d.revoked_at IS NULL AND p.active`

func scanPushSubscription(r Row) (PushSubscription, error) {
	var s PushSubscription
	err := r.Scan(&s.ID, &s.DeviceID, &s.DeviceName, &s.PersonID, &s.PersonName, &s.Service, &s.VapidID,
		&s.CreatedAt, &s.UpdatedAt, &s.LastSentAt)
	return s, err
}

// PushSubscriptions lists the phones that get notices, by person and then
// device. One whose device is revoked or whose person is not active is not
// listed: it gets nothing, and the sweep takes it.
func (db *DB) PushSubscriptions(ctx context.Context) ([]PushSubscription, error) {
	return QueryAll(ctx, db, "list push subscriptions", scanPushSubscription,
		pushSubscriptionSelect+` ORDER BY p.name, d.name, s.id`)
}

// PushSubscriptionOfDevice is the device's own, or ErrNotFound.
func (db *DB) PushSubscriptionOfDevice(ctx context.Context, deviceID int64) (PushSubscription, error) {
	return QueryOne(ctx, db, fmt.Sprintf("get push subscription of device %d", deviceID), scanPushSubscription,
		pushSubscriptionSelect+` AND s.device_id = $1`, deviceID)
}

// PushSubscriptionParams is what turning notices on writes.
type PushSubscriptionParams struct {
	DeviceID int64
	PersonID int64
	// EndpointSealed and KeysSealed are sealed for this device.
	EndpointSealed string
	KeysSealed     string
	// EndpointHash is the keyed digest of the address, to find it by.
	EndpointHash string
	Service      string
	VapidID      string
}

// PushSubscribe turns notices on for a person on a device, or replaces what
// they had there. ErrPushOtherPerson and ErrPushOtherDevice change nothing. A
// row that can get nothing (its person is not active, or its device is
// revoked) holds neither the device nor the address: it is removed and the
// new one goes in. ErrNotFound when the person is not active or the device is
// revoked.
func (db *DB) PushSubscribe(ctx context.Context, p *PushSubscriptionParams) error {
	err := db.InTx(ctx, func(tx Tx) error {
		// The person, then the device: the lock order at the top of
		// auth/pinsession.go. The insert's foreign key would otherwise wait
		// for the person while holding the device.
		if err := ExecOne(ctx, tx, fmt.Sprintf("hold person %d", p.PersonID),
			`SELECT 1 FROM people WHERE id = $1 AND active FOR SHARE`, p.PersonID); err != nil {
			return err
		}
		if err := db.DeviceLiveHoldTx(ctx, tx, p.DeviceID); err != nil {
			return err
		}
		if err := Exec(ctx, tx, "remove push subscriptions that hold nothing", `
			DELETE FROM push_subscriptions s
			USING devices d, people p
			WHERE d.id = s.device_id AND p.id = s.person_id
			  AND (s.device_id = $1 OR s.endpoint_hash = $2)
			  AND (d.revoked_at IS NOT NULL OR NOT p.active)`, p.DeviceID, p.EndpointHash); err != nil {
			return err
		}
		others, err := QueryOne(ctx, tx, "count other people's push subscriptions on the device", Value[int],
			`SELECT count(*) FROM push_subscriptions WHERE device_id = $1 AND person_id <> $2`, p.DeviceID, p.PersonID)
		if err != nil {
			return err
		}
		if others > 0 {
			return ErrPushOtherPerson
		}
		now := db.Now()
		return Exec(ctx, tx, "save push subscription", `
			INSERT INTO push_subscriptions
				(device_id, person_id, endpoint_sealed, keys_sealed, endpoint_hash, service, vapid_id, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
			ON CONFLICT (device_id) DO UPDATE
			SET endpoint_sealed = EXCLUDED.endpoint_sealed, keys_sealed = EXCLUDED.keys_sealed,
				endpoint_hash = EXCLUDED.endpoint_hash, service = EXCLUDED.service, vapid_id = EXCLUDED.vapid_id,
				updated_at = EXCLUDED.updated_at, failures = 0, first_failed_at = NULL`,
			p.DeviceID, p.PersonID, p.EndpointSealed, p.KeysSealed, p.EndpointHash, p.Service, p.VapidID, now)
	})
	// The device's own row is replaced, so the one thing left to clash with
	// is the address on another device.
	if errors.Is(err, ErrConflict) {
		return ErrPushOtherDevice
	}
	return err
}

// PushRemoved is a subscription that was taken away, for the log.
type PushRemoved struct {
	PersonID   int64
	DeviceName string
}

func scanPushRemoved(r Row) (PushRemoved, error) {
	var p PushRemoved
	err := r.Scan(&p.PersonID, &p.DeviceName)
	return p, err
}

// PushUnsubscribe removes a subscription by its id. ErrNotFound when it is
// not there.
func (db *DB) PushUnsubscribe(ctx context.Context, id int64) (PushRemoved, error) {
	return QueryOne(ctx, db, fmt.Sprintf("remove push subscription %d", id), scanPushRemoved, `
		DELETE FROM push_subscriptions s USING devices d
		WHERE d.id = s.device_id AND s.id = $1
		RETURNING s.person_id, d.name`, id)
}

// pushForgetDeviceTx removes the device's subscription, in the transaction
// that revokes it, gives it a new token or makes it a wall, and returns whose
// it was: 0 when it had none.
func (db *DB) pushForgetDeviceTx(ctx context.Context, tx Tx, deviceID int64) (int64, error) {
	personID, err := QueryOne(ctx, tx, fmt.Sprintf("remove push subscription of device %d", deviceID), Value[int64],
		`DELETE FROM push_subscriptions WHERE device_id = $1 RETURNING person_id`, deviceID)
	if errors.Is(err, ErrNotFound) {
		return 0, nil
	}
	return personID, err
}

// PushSweepGone removes every subscription whose device is revoked or whose
// person is not active, and returns how many.
func (db *DB) PushSweepGone(ctx context.Context) (int, error) {
	return ExecCount(ctx, db, "sweep push subscriptions of nobody", `
		DELETE FROM push_subscriptions s USING devices d, people p
		WHERE d.id = s.device_id AND p.id = s.person_id AND (d.revoked_at IS NOT NULL OR NOT p.active)`)
}

// PushSweepOldKey removes the subscriptions made with another key than
// vapidID and not turned on again since before, and returns how many.
func (db *DB) PushSweepOldKey(ctx context.Context, vapidID string, before time.Time) (int, error) {
	return ExecCount(ctx, db, "sweep push subscriptions of an old key",
		`DELETE FROM push_subscriptions WHERE vapid_id <> $1 AND updated_at < $2`, vapidID, before)
}

// PushSealed is a subscription's sealed values. It is for the sweep and the
// sender, never for a list.
type PushSealed struct {
	ID             int64
	DeviceID       int64
	EndpointSealed string
	KeysSealed     string
}

// PushSealedAll returns every subscription's sealed values.
func (db *DB) PushSealedAll(ctx context.Context) ([]PushSealed, error) {
	return QueryAll(ctx, db, "list sealed push subscriptions", func(r Row) (PushSealed, error) {
		var s PushSealed
		err := r.Scan(&s.ID, &s.DeviceID, &s.EndpointSealed, &s.KeysSealed)
		return s, err
	}, `SELECT id, device_id, endpoint_sealed, keys_sealed FROM push_subscriptions ORDER BY id`)
}

// PushSweepSealed removes a subscription that does not open, unless it was
// turned on again since it was read, and returns how many it removed.
func (db *DB) PushSweepSealed(ctx context.Context, s *PushSealed) (int, error) {
	return ExecCount(ctx, db, fmt.Sprintf("sweep push subscription %d that does not open", s.ID),
		`DELETE FROM push_subscriptions WHERE id = $1 AND endpoint_sealed = $2 AND keys_sealed = $3`,
		s.ID, s.EndpointSealed, s.KeysSealed)
}
