package store

import (
	"context"
	"errors"
	"time"
)

// This file is the setup code's rows (docs/sql.md): the one live code and the
// wrong guesses an address has made. Every time is the caller's, so two copies
// of the server count against the same rows; a few seconds of difference
// between their clocks moves a window's end by those seconds and nothing else.

// SetupCodeIssue keeps a new code's hash as the one live code. It does so only
// when no code is waiting (none, or the one there has lapsed), or always when
// force is set. False when it left a waiting code alone: a code that is live,
// or dead from guesses and not yet lapsed, is not replaced.
func (db *DB) SetupCodeIssue(ctx context.Context, hash []byte, now, until time.Time, force bool) (bool, error) {
	_, err := QueryOne(ctx, db, "issue setup code", Value[bool], `
		INSERT INTO setup_codes (id, code_hash, issued_at, expires_at, dead, wrong, wrong_pins)
		VALUES (1, $1, $2, $3, FALSE, 0, 0)
		ON CONFLICT (id) DO UPDATE
		SET code_hash = EXCLUDED.code_hash, issued_at = EXCLUDED.issued_at, expires_at = EXCLUDED.expires_at,
		    dead = FALSE, wrong = 0, wrong_pins = 0
		WHERE $4 OR setup_codes.expires_at <= $2
		RETURNING TRUE`, hash, now, until, force)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// SetupCodeGuess is one typed code against the live code, decided in one
// statement so guesses from any copy are counted in order: a wrong one adds to
// the code's count and kills it at tries, and whether this one was right comes
// back from the same statement. False when the code is not live (none, lapsed
// or dead): every way of being wrong looks alike.
func (db *DB) SetupCodeGuess(ctx context.Context, hash []byte, now time.Time, tries int) (bool, error) {
	right, err := QueryOne(ctx, db, "count setup guess", Value[bool], `
		UPDATE setup_codes
		SET wrong = wrong + CASE WHEN code_hash = $1 THEN 0 ELSE 1 END,
		    dead = CASE WHEN code_hash = $1 THEN FALSE ELSE wrong + 1 >= $3 END
		WHERE NOT dead AND expires_at > $2
		RETURNING code_hash = $1`, hash, now, tries)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	return right, nil
}

// SetupPINReserve counts a PIN tried against the live code before the PIN is
// looked at, so tries made at once on any copy cannot all slip under the cap:
// past limit the code is dead. It returns the hash of the code it counted
// against, which SetupPINRefund and SetupPINFail take so that a settlement
// never lands on a code that replaced it. False when the code is not live or
// this try is past the cap.
func (db *DB) SetupPINReserve(ctx context.Context, now time.Time, limit int) (code []byte, ok bool, err error) {
	type reserved struct {
		hash []byte
		ok   bool
	}
	r, err := QueryOne(ctx, db, "reserve setup PIN try", func(row Row) (reserved, error) {
		var r reserved
		err := row.Scan(&r.hash, &r.ok)
		return r, err
	}, `
		UPDATE setup_codes
		SET wrong_pins = wrong_pins + 1, dead = wrong_pins + 1 > $2
		WHERE NOT dead AND expires_at > $1
		RETURNING code_hash, NOT dead`, now, limit)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return r.hash, r.ok, nil
}

// SetupPINRefund takes back a reserved try whose PIN was right, from the code
// it was reserved against: a code that has been replaced since is left alone.
func (db *DB) SetupPINRefund(ctx context.Context, hash []byte) error {
	return Exec(ctx, db, "refund setup PIN try",
		`UPDATE setup_codes SET wrong_pins = GREATEST(wrong_pins - 1, 0) WHERE code_hash = $1`, hash)
}

// SetupPINFail settles a reserved try as wrong: the code dies once the tries
// have reached limit. Like the refund, it touches only the code it was
// reserved against.
func (db *DB) SetupPINFail(ctx context.Context, hash []byte, limit int) error {
	return Exec(ctx, db, "settle setup PIN try",
		`UPDATE setup_codes SET dead = TRUE WHERE code_hash = $1 AND wrong_pins >= $2`, hash, limit)
}

// SetupAddressMiss counts one more wrong try for an address and returns how
// many it has in its window and when the window began. A window that began at
// or before since has run out, and this try starts a new one.
func (db *DB) SetupAddressMiss(ctx context.Context, address string, now, since time.Time) (int, time.Time, error) {
	type window struct {
		failures int
		start    time.Time
	}
	w, err := QueryOne(ctx, db, "count setup miss", func(r Row) (window, error) {
		var w window
		err := r.Scan(&w.failures, &w.start)
		return w, err
	}, `
		INSERT INTO setup_misses (address, failures, began_at)
		VALUES ($1, 1, $2)
		ON CONFLICT (address) DO UPDATE
		SET failures = CASE WHEN setup_misses.began_at <= $3 THEN 1 ELSE setup_misses.failures + 1 END,
		    began_at = CASE WHEN setup_misses.began_at <= $3 THEN $2 ELSE setup_misses.began_at END
		RETURNING failures, began_at`, address, now, since)
	return w.failures, w.start, err
}

// SetupAddressRefund gives back one try to an address whose code was right.
func (db *DB) SetupAddressRefund(ctx context.Context, address string, since time.Time) error {
	return Exec(ctx, db, "refund setup miss", `
		UPDATE setup_misses SET failures = GREATEST(failures - 1, 0)
		WHERE address = $1 AND began_at > $2`, address, since)
}

// SetupCodeForget drops the live code, with the wrong guesses it counted.
func (db *DB) SetupCodeForget(ctx context.Context) error {
	return Exec(ctx, db, "forget setup code", `DELETE FROM setup_codes`)
}

// SetupSpendTx ends setup in the transaction that made the first screen: the
// code goes, and with it every address's count.
func (db *DB) SetupSpendTx(ctx context.Context, tx Tx) error {
	if err := Exec(ctx, tx, "spend setup code", `DELETE FROM setup_codes`); err != nil {
		return err
	}
	return Exec(ctx, tx, "forget setup misses", `DELETE FROM setup_misses`)
}

// SetupSweep drops the addresses whose window has run out (it began at or
// before since) and keeps no more than keep of the rest, the newest.
func (db *DB) SetupSweep(ctx context.Context, since time.Time, keep int) error {
	if err := Exec(ctx, db, "sweep setup misses",
		`DELETE FROM setup_misses WHERE began_at <= $1`, since); err != nil {
		return err
	}
	return Exec(ctx, db, "trim setup misses", `
		DELETE FROM setup_misses WHERE address IN (
			SELECT address FROM setup_misses ORDER BY began_at DESC OFFSET $1)`, keep)
}
