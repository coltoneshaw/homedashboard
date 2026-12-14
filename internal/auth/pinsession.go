package auth

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

const (
	// pinTries is how many wrong PINs a person gets on a device before it
	// locks.
	pinTries = 5
	// pinLockBase is the first lock; each further wrong PIN doubles it.
	pinLockBase = 5 * time.Minute
	// pinLockMax is as long as a lock gets.
	pinLockMax = 60 * time.Minute
)

// PinError is a refused PIN: a wrong one, or a locked-out pair of person and
// device. Message is the sentence for the screen.
type PinError struct {
	// Locked is true when the PIN was not even looked at, or when this try
	// caused the lock.
	Locked bool
	// RetryAfter is how long the lock has left.
	RetryAfter time.Duration
	// TriesLeft is how many more wrong PINs fit before a lock.
	TriesLeft int
	// Refused is true when the request found the pair already locked, which
	// is a 429; a wrong PIN, even the one that causes the lock, is a 401.
	Refused bool
}

// Error is the sentence for the screen.
func (e *PinError) Error() string { return e.Message() }

// Message is the sentence for the screen: "Wrong PIN. 3 tries left." or "Too
// many tries. Try again in 5 minutes."
func (e *PinError) Message() string {
	if e.Locked {
		minutes := int(math.Ceil(e.RetryAfter.Minutes()))
		if minutes <= 1 {
			return "Too many tries. Try again in 1 minute."
		}
		return fmt.Sprintf("Too many tries. Try again in %d minutes.", minutes)
	}
	if e.TriesLeft == 1 {
		return "Wrong PIN. 1 try left."
	}
	return fmt.Sprintf("Wrong PIN. %d tries left.", e.TriesLeft)
}

// lockFor is how long the pair is locked after its failures-th wrong PIN in a
// row: 5 minutes at the fifth, doubling with each one after, up to an hour.
func lockFor(failures int) time.Duration {
	if failures < pinTries {
		return 0
	}
	d := pinLockBase
	for range failures - pinTries {
		d *= 2
		if d >= pinLockMax {
			return pinLockMax
		}
	}
	return d
}

// StartPIN checks a PIN for a person on a device and, when it is right, opens
// a PIN session and returns its token. A wrong PIN, or a person with no PIN,
// counts against the pair; five in a row lock it. The count, the lock and the
// check happen in one transaction, so two guesses at once cannot both slip
// under the limit.
//
// It returns store.ErrNotFound for an unknown person and a *PinError for a
// wrong PIN or a lock.
func (s *Service) StartPIN(ctx context.Context, deviceID, personID int64, pin string) (string, store.PinSession, error) {
	person, err := s.db.PersonGet(ctx, personID)
	if err != nil {
		return "", store.PinSession{}, fmt.Errorf("auth: start pin session: %w", err)
	}

	var (
		token  string
		sess   store.PinSession
		pinErr *PinError
	)
	err = s.db.InTx(ctx, func(tx store.Tx) error {
		now := s.clk.Now()
		th, err := s.db.PinThrottleLockTx(ctx, tx, personID, deviceID)
		if err != nil {
			return err
		}
		if th.LockedUntil != nil && th.LockedUntil.After(now) {
			// Locked: the PIN is not looked at and the count does not move.
			pinErr = &PinError{Locked: true, Refused: true, RetryAfter: th.LockedUntil.Sub(now)}
			return nil
		}

		right := false
		if person.Active && person.PinHash != nil {
			right, err = VerifyPIN(pin, *person.PinHash)
			if err != nil {
				return fmt.Errorf("auth: stored pin for person %d: %w", personID, err)
			}
		}
		if !right {
			th.Failures++
			th.LockedUntil = nil
			pinErr = &PinError{TriesLeft: pinTries - th.Failures}
			if lock := lockFor(th.Failures); lock > 0 {
				until := now.Add(lock)
				th.LockedUntil = &until
				pinErr = &PinError{Locked: true, RetryAfter: lock}
			}
			return s.db.PinThrottleSaveTx(ctx, tx, th)
		}

		th.Failures, th.LockedUntil = 0, nil
		if err := s.db.PinThrottleSaveTx(ctx, tx, th); err != nil {
			return err
		}
		token, sess, err = s.openPinSessionTx(ctx, tx, deviceID, personID)
		return err
	})
	if err != nil {
		return "", store.PinSession{}, fmt.Errorf("auth: start pin session: %w", err)
	}
	if pinErr != nil {
		return "", store.PinSession{}, pinErr
	}
	return token, sess, nil
}

// OpenPinSession opens a PIN session for a person on a device without asking
// for the PIN, ending any session already open there. StartPIN is the way in
// for a request; this is for tests and tools that need a signed-in person.
func (s *Service) OpenPinSession(ctx context.Context, deviceID, personID int64) (string, store.PinSession, error) {
	var (
		token string
		sess  store.PinSession
	)
	err := s.db.InTx(ctx, func(tx store.Tx) error {
		var err error
		token, sess, err = s.openPinSessionTx(ctx, tx, deviceID, personID)
		return err
	})
	if err != nil {
		return "", store.PinSession{}, fmt.Errorf("auth: open pin session: %w", err)
	}
	return token, sess, nil
}

func (s *Service) openPinSessionTx(ctx context.Context, tx store.Tx, deviceID, personID int64) (string, store.PinSession, error) {
	// One person at a time on a device.
	if err := s.db.PinSessionEndForDeviceTx(ctx, tx, deviceID); err != nil {
		return "", store.PinSession{}, err
	}
	token, err := NewPinToken()
	if err != nil {
		return "", store.PinSession{}, err
	}
	now := s.clk.Now()
	sess, err := s.db.PinSessionCreateTx(ctx, tx, store.PinSessionParams{
		TokenHash: HashToken(token),
		DeviceID:  deviceID,
		PersonID:  personID,
		CreatedAt: now,
		ExpiresAt: now.Add(s.cfg.PinMaxAge),
	})
	if err != nil {
		return "", store.PinSession{}, err
	}
	return token, sess, nil
}

// EndPinSession ends a PIN session, whoever asks.
func (s *Service) EndPinSession(ctx context.Context, sessionID int64) error {
	if err := s.db.PinSessionEnd(ctx, sessionID); err != nil {
		return fmt.Errorf("auth: end pin session: %w", err)
	}
	return nil
}
