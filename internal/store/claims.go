package store

import (
	"context"
	"net/netip"
	"time"
)

// DeviceClaim is a screen waiting to be claimed with a code, or claimed and
// waiting to finish. The code and the secret are only ever hashes.
type DeviceClaim struct {
	ID int64
	// AskedFrom is the address the screen asked from; AskedWith says what
	// browser and system, never the raw User-Agent.
	AskedFrom netip.Addr
	AskedWith string
	CreatedAt time.Time
	ExpiresAt time.Time
	// ClaimedBy, ClaimedAt and DeviceID are set together when a parent has
	// claimed it.
	ClaimedBy  *int64
	ClaimedAt  *time.Time
	DeviceID   *int64
	FinishedAt *time.Time
	// PolledAt is when the screen last asked about its claim.
	PolledAt time.Time
}

// DeviceClaimParams is what asking for a code takes.
type DeviceClaimParams struct {
	CodeHash   string
	SecretHash string
	AskedFrom  netip.Addr
	AskedWith  string
	ExpiresAt  time.Time
}

// ClaimThrottle counts one parent's wrong claim codes in a window.
type ClaimThrottle struct {
	PersonID    int64
	Failures    int
	WindowStart time.Time
}

const claimColumns = `id, asked_from, asked_with, created_at, expires_at, claimed_by_id, claimed_at, device_id, finished_at, polled_at`

func scanDeviceClaim(row Row) (DeviceClaim, error) {
	var c DeviceClaim
	err := row.Scan(&c.ID, &c.AskedFrom, &c.AskedWith, &c.CreatedAt, &c.ExpiresAt, &c.ClaimedBy, &c.ClaimedAt,
		&c.DeviceID, &c.FinishedAt, &c.PolledAt)
	return c, err
}

// ClaimCaps is what DeviceClaimAddTx checks against.
type ClaimCaps struct {
	// PerAddress and House are the most live unclaimed codes one address and
	// the whole house may hold.
	PerAddress, House int
	// Quiet is how long a screen may go without asking before its code stops
	// counting and stops working. Zero turns the rule off.
	Quiet time.Duration
}

// quietCutoff is the oldest poll that still keeps a code alive.
func quietCutoff(now time.Time, quiet time.Duration) time.Time {
	if quiet <= 0 {
		return time.Time{}
	}
	return now.Add(-quiet)
}

// ClaimFull says a cap was reached and when the earliest code that counts
// against it lapses.
type ClaimFull struct {
	RetryAt time.Time
}

// claimNetwork is the SQL for the network an address counts as: itself for
// IPv4, its /64 for IPv6. This is a limit on one client, not auth.SameNetwork's
// idea of a LAN. One client with a /64
// has every address in it, so the per-address cap counts the whole.
func claimNetwork(addr string) string {
	return "network(set_masklen(" + addr + ", CASE family(" + addr + ") WHEN 6 THEN 64 ELSE 32 END))"
}

// claimLockKey is the advisory lock that makes counting codes and adding one
// a single step.
const claimLockKey = "device_claims"

// DeviceClaimAddTx makes a claim for an address, in a transaction. Under one
// advisory lock it drops the unclaimed claim the browser already held
// (replacedSecretHash, may be empty), counts the live unclaimed codes from the
// table itself, and inserts. When a cap is reached nothing is inserted and
// the result says when to try again. ErrNotFound when the code hash is already
// taken: the caller draws another.
func (db *DB) DeviceClaimAddTx(
	ctx context.Context, tx Tx, p DeviceClaimParams, replacedSecretHash string, caps ClaimCaps,
) (DeviceClaim, *ClaimFull, error) {
	now := db.Now()
	if err := Exec(ctx, tx, "lock device claims", `SELECT pg_advisory_xact_lock(hashtext($1))`, claimLockKey); err != nil {
		return DeviceClaim{}, nil, err
	}
	if replacedSecretHash != "" {
		if err := Exec(ctx, tx, "replace a device claim", `
			DELETE FROM device_claims WHERE secret_hash = $1 AND claimed_at IS NULL`, replacedSecretHash); err != nil {
			return DeviceClaim{}, nil, err
		}
	}
	type tally struct {
		n     int
		first *time.Time
	}
	count := func(what, where string, args ...any) (tally, error) {
		return QueryOne(ctx, tx, what, func(r Row) (tally, error) {
			var t tally
			err := r.Scan(&t.n, &t.first)
			return t, err
		}, `SELECT count(*), min(expires_at) FROM device_claims WHERE claimed_at IS NULL AND expires_at > $1 AND polled_at >= $2`+where,
			append([]any{now, quietCutoff(now, caps.Quiet)}, args...)...)
	}
	mine, err := count("count claims from an address", ` AND `+claimNetwork("asked_from")+` = `+claimNetwork("$3::inet"), p.AskedFrom)
	if err != nil {
		return DeviceClaim{}, nil, err
	}
	if mine.n >= caps.PerAddress {
		return DeviceClaim{}, &ClaimFull{RetryAt: *mine.first}, nil
	}
	house, err := count("count claims in the house", ``)
	if err != nil {
		return DeviceClaim{}, nil, err
	}
	if house.n >= caps.House {
		return DeviceClaim{}, &ClaimFull{RetryAt: *house.first}, nil
	}
	claim, err := QueryOne(ctx, tx, "add device claim", scanDeviceClaim, `
		INSERT INTO device_claims (code_hash, secret_hash, asked_from, asked_with, created_at, expires_at, polled_at)
		VALUES ($1, $2, $3, $4, $5, $6, $5)
		ON CONFLICT (code_hash) DO NOTHING
		RETURNING `+claimColumns,
		p.CodeHash, p.SecretHash, p.AskedFrom, p.AskedWith, now, p.ExpiresAt)
	return claim, nil, err
}

// DeviceClaimBySecretHash returns the claim a browser holds the secret of,
// lapsed or finished or not: whether it is still good is the caller's rule.
func (db *DB) DeviceClaimBySecretHash(ctx context.Context, secretHash string) (DeviceClaim, error) {
	return QueryOne(ctx, db, "get device claim by secret", scanDeviceClaim, `
		SELECT `+claimColumns+` FROM device_claims WHERE secret_hash = $1`, secretHash)
}

// DeviceClaimOpenByCodeTx returns the claim a code names when it can still be
// claimed: not lapsed, not claimed, and its screen has asked within quiet. With lock it holds the row until the
// transaction ends, so two parents claiming at once are taken one at a time.
// ErrNotFound for everything else.
func (db *DB) DeviceClaimOpenByCodeTx(ctx context.Context, tx Tx, codeHash string, quiet time.Duration, lock bool) (DeviceClaim, error) {
	now := db.Now()
	sql := `SELECT ` + claimColumns + ` FROM device_claims
		WHERE code_hash = $1 AND claimed_at IS NULL AND expires_at > $2 AND polled_at >= $3`
	if lock {
		sql += ` FOR UPDATE`
	}
	return QueryOne(ctx, tx, "get open device claim", scanDeviceClaim, sql, codeHash, now, quietCutoff(now, quiet))
}

// DeviceClaimRevive records that the screen holding the secret asked about its
// claim just now. A claim that has been quiet longer than caps.Quiet is not
// counted, so it comes back only when it fits: under one advisory lock, with
// its own slot free under the address and house caps. A *ClaimFull when it
// does not fit; ErrNotFound when the claim is claimed, lapsed or unknown.
func (db *DB) DeviceClaimRevive(ctx context.Context, tx Tx, secretHash string, caps ClaimCaps) (*ClaimFull, error) {
	now := db.Now()
	if err := Exec(ctx, tx, "lock device claims", `SELECT pg_advisory_xact_lock(hashtext($1))`, claimLockKey); err != nil {
		return nil, err
	}
	c, err := QueryOne(ctx, tx, "get device claim to revive", scanDeviceClaim, `
		SELECT `+claimColumns+` FROM device_claims
		WHERE secret_hash = $1 AND claimed_at IS NULL AND expires_at > $2`, secretHash, now)
	if err != nil {
		return nil, err
	}
	cutoff := quietCutoff(now, caps.Quiet)
	if !c.PolledAt.Before(cutoff) {
		return nil, ExecOne(ctx, tx, "touch device claim", `UPDATE device_claims SET polled_at = $2 WHERE id = $1`, c.ID, now)
	}
	type tally struct {
		n     int
		first *time.Time
	}
	count := func(what, where string, args ...any) (tally, error) {
		return QueryOne(ctx, tx, what, func(r Row) (tally, error) {
			var t tally
			err := r.Scan(&t.n, &t.first)
			return t, err
		}, `SELECT count(*), min(expires_at) FROM device_claims
			WHERE claimed_at IS NULL AND expires_at > $1 AND polled_at >= $2 AND id <> $3`+where,
			append([]any{now, cutoff, c.ID}, args...)...)
	}
	mine, err := count("count claims from an address", ` AND `+claimNetwork("asked_from")+` = `+claimNetwork("$4::inet"), c.AskedFrom)
	if err != nil {
		return nil, err
	}
	if mine.n >= caps.PerAddress {
		return &ClaimFull{RetryAt: *mine.first}, nil
	}
	house, err := count("count claims in the house", ``)
	if err != nil {
		return nil, err
	}
	if house.n >= caps.House {
		return &ClaimFull{RetryAt: *house.first}, nil
	}
	return nil, ExecOne(ctx, tx, "revive device claim", `UPDATE device_claims SET polled_at = $2 WHERE id = $1`, c.ID, now)
}

// DeviceClaimMarkTx records that a parent claimed it, for the device just
// made. It stays open at least until holdUntil, so the screen has time to
// finish. ErrNotFound if it was claimed or lapsed meanwhile.
func (db *DB) DeviceClaimMarkTx(ctx context.Context, tx Tx, claimID, personID, deviceID int64, holdUntil time.Time) error {
	now := db.Now()
	return ExecOne(ctx, tx, "mark device claim", `
		UPDATE device_claims
		SET claimed_by_id = $2, claimed_at = $3, device_id = $4, expires_at = GREATEST(expires_at, $5)
		WHERE id = $1 AND claimed_at IS NULL AND expires_at > $3`,
		claimID, personID, now, deviceID, holdUntil)
}

// DeviceClaimFinish spends a claim and gives its device a new token, ending
// any PIN session on it and notices on it, in one transaction. ErrNotFound for a secret that is
// unknown, lapsed, not yet claimed or already finished, or a device since
// removed: the caller cannot tell which. Of two finishes at once, one wins.
func (db *DB) DeviceClaimFinish(ctx context.Context, secretHash, newTokenHash string) (Device, error) {
	var d Device
	err := db.InTx(ctx, func(tx Tx) error {
		id, err := QueryOne(ctx, tx, "finish device claim", Value[int64], `
			UPDATE device_claims c SET finished_at = $2
			FROM devices d
			WHERE c.secret_hash = $1 AND c.claimed_at IS NOT NULL AND c.finished_at IS NULL AND c.expires_at > $2
			  AND d.id = c.device_id AND d.revoked_at IS NULL
			RETURNING c.device_id`, secretHash, db.Now())
		if err != nil {
			return err
		}
		d, err = QueryOne(ctx, tx, "set token on claim", scanDevice, `
			UPDATE devices SET token_hash = $2 WHERE id = $1 AND revoked_at IS NULL
			RETURNING `+deviceColumns, id, newTokenHash)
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

// ClaimThrottleLockTx returns a parent's wrong-code count, creating it when
// there is none, and holds it until the transaction ends: two guesses at once
// are counted one after the other. A window that has run out is started
// again, empty.
func (db *DB) ClaimThrottleLockTx(ctx context.Context, tx Tx, personID int64, window time.Duration) (ClaimThrottle, error) {
	now := db.Now()
	err := Exec(ctx, tx, "lock claim throttle", `
		INSERT INTO claim_throttle (person_id, failures, started_at) VALUES ($1, 0, $2)
		ON CONFLICT (person_id) DO NOTHING`, personID, now)
	if err != nil {
		return ClaimThrottle{}, err
	}
	th, err := QueryOne(ctx, tx, "lock claim throttle", func(r Row) (ClaimThrottle, error) {
		t := ClaimThrottle{PersonID: personID}
		err := r.Scan(&t.Failures, &t.WindowStart)
		return t, err
	}, `SELECT failures, started_at FROM claim_throttle WHERE person_id = $1 FOR UPDATE`, personID)
	if err != nil {
		return ClaimThrottle{}, err
	}
	if !now.Before(th.WindowStart.Add(window)) {
		th.Failures, th.WindowStart = 0, now
		if err := db.ClaimThrottleSaveTx(ctx, tx, th); err != nil {
			return ClaimThrottle{}, err
		}
	}
	return th, nil
}

// ClaimThrottleSaveTx stores a parent's count and window.
func (db *DB) ClaimThrottleSaveTx(ctx context.Context, tx Tx, th ClaimThrottle) error {
	return Exec(ctx, tx, "save claim throttle",
		`UPDATE claim_throttle SET failures = $2, started_at = $3 WHERE person_id = $1`,
		th.PersonID, th.Failures, th.WindowStart)
}

// ClaimsSweep deletes what is no longer of use: claims that lapsed more than
// an hour ago, enroll codes used or lapsed more than a day ago, and wrong-code
// counts whose window ended an hour ago. It returns how many rows went.
func (db *DB) ClaimsSweep(ctx context.Context) (int, error) {
	now := db.Now()
	total := 0
	for _, q := range []struct {
		what, sql string
		before    time.Time
	}{
		{"sweep device claims", `DELETE FROM device_claims WHERE expires_at < $1`, now.Add(-time.Hour)},
		{
			"sweep enroll codes",
			`DELETE FROM device_enroll_codes WHERE used_at < $1 OR expires_at < $1`, now.Add(-24 * time.Hour),
		},
		{"sweep claim throttle", `DELETE FROM claim_throttle WHERE started_at < $1`, now.Add(-2 * time.Hour)},
	} {
		n, err := ExecCount(ctx, db, q.what, q.sql, q.before)
		if err != nil {
			return total, err
		}
		total += n
	}
	return total, nil
}
