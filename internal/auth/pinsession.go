package auth

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

const (
	// pinTries is how many wrong PINs in a row a device takes before it
	// locks.
	pinTries = 5
	// pinLockBase is the first lock; each further wrong PIN doubles it.
	pinLockBase = 5 * time.Minute
	// pinLockMax is as long as a lock gets.
	pinLockMax = 60 * time.Minute
)

// PinError is a refused PIN: one that is nobody's, or a locked-out device. Message is the sentence for the screen.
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

// ErrNotParent is returned by StartPIN when only a parent would do and the
// PIN is someone else's. It does not count as a wrong PIN: it was a right one.
var ErrNotParent = errors.New("auth: that is not a parent's PIN")

// whose returns the active person a PIN belongs to. A PIN is unique in the
// family (SetPIN sees to it), so it says who is there by itself. Every
// stored PIN is checked whether or not an earlier one matched, so how long
// the answer takes says nothing about whose it was.
func (s *Service) whose(ctx context.Context, pin string) (*store.Person, error) {
	people, err := s.db.PeopleList(ctx, true)
	if err != nil {
		return nil, err
	}
	var found *store.Person
	for i := range people {
		if people[i].PinHash == nil {
			continue
		}
		right, err := VerifyPIN(pin, *people[i].PinHash)
		if err != nil {
			return nil, fmt.Errorf("auth: stored pin for person %d: %w", people[i].ID, err)
		}
		if right && found == nil {
			found = &people[i]
		}
	}
	return found, nil
}

// StartPIN finds whose PIN was tapped on a device and opens a PIN session
// for them, returning its token. Nobody says who they are first: the PIN
// does. A PIN that is nobody's counts against the device; five in a row lock
// it for every PIN. A guess takes a place before it is hashed, and places
// plus counted wrong guesses never pass the limit, so parallel guesses cannot
// slip under it; the hash itself runs with no row locked.
//
// With parentOnly a PIN that is right but not a parent's opens nothing and
// is ErrNotParent. A wrong PIN or a lock is a *PinError.
func (s *Service) StartPIN(ctx context.Context, deviceID int64, pin string, parentOnly bool) (string, store.PinSession, error) {
	return s.startPIN(ctx, deviceID, pin, parentOnly, 0)
}

// ErrNoDevice is returned by ActAsParent for an identity with no enrolled
// device under it: a PIN only counts against a device.
var ErrNoDevice = errors.New("auth: a PIN needs an enrolled device")

// ActAsParent checks a parent's PIN tapped on a device for one request, and
// returns the identity that request runs as: the parent, signed in by PIN on
// that device, with no session. It takes exactly the steps StartPIN takes
// with parentOnly (the place, the count, the lock, the match and the role
// read again under the row lock), so a wrong PIN here and a wrong PIN at
// sign-in are one count, but it opens no session and ends none: the
// device's own session, a kid's or nobody's, is there for the next request.
//
// A wrong PIN or a lock is a *PinError, a right PIN that is not a parent's
// is ErrNotParent, and an identity with no device is ErrNoDevice.
func (s *Service) ActAsParent(ctx context.Context, id Identity, pin string) (Identity, error) {
	if id.Device == nil {
		return Identity{}, fmt.Errorf("auth: act as parent: %w", ErrNoDevice)
	}
	person, err := s.matchPIN(ctx, id.Device.ID, pin, true, 0, nil)
	if err != nil {
		return Identity{}, err
	}
	return Identity{
		Principal: Principal{Kind: KindPIN, DeviceID: id.Device.ID, PersonID: person.ID, Role: person.Role},
		Device:    id.Device,
	}, nil
}

// ErrNoPIN is returned by StartPINFor when the named person has no PIN set.
// Nothing was guessed, so it does not count toward the lock.
var ErrNoPIN = errors.New("auth: that person has no PIN set")

// StartPINFor opens a PIN session for one named person, and only that person's
// PIN opens it. A PIN that is right but someone else's counts as wrong, with
// the same count, tries left and lock as StartPIN. A person with no PIN set is
// ErrNoPIN; one who is not there, or is no longer active, is store.ErrNotFound.
// A locked device answers with the lock first, whoever is named.
func (s *Service) StartPINFor(ctx context.Context, deviceID, personID int64, pin string) (string, store.PinSession, error) {
	return s.startPIN(ctx, deviceID, pin, false, personID)
}

// pinGate holds how many guesses are being hashed for each device. It lives
// in this process, which is right only while one replica runs (README,
// Containers): a second replica would multiply the limit.
// A guess
// is counted here before it is hashed, so the slow hash runs with no row
// locked and still no more guesses are in flight than the device has tries
// left.
type pinGate struct {
	mu      sync.Mutex
	pending map[int64]int
	// changed is closed, and replaced, whenever a guess finishes.
	changed chan struct{}
}

func newPinGate() *pinGate {
	return &pinGate{pending: map[int64]int{}, changed: make(chan struct{})}
}

// done ends one in-flight guess and wakes the ones waiting for room.
func (g *pinGate) done(deviceID int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.pending[deviceID]--
	if g.pending[deviceID] <= 0 {
		delete(g.pending, deviceID)
	}
	close(g.changed)
	g.changed = make(chan struct{})
}

// admit takes a place for one guess on the device. It returns the lock
// refusal when the device is locked, and a nil release with nil error when
// the device has no tries to spare right now: the caller waits for wait and
// asks again. Confirmed wrong guesses plus guesses in flight never pass
// pinTries, so parallel guesses cannot get past the limit.
func (s *Service) admit(ctx context.Context, deviceID int64) (release func(), wait <-chan struct{}, pinErr *PinError, err error) {
	g := s.gate
	g.mu.Lock()
	defer g.mu.Unlock()
	// The gate is held across this short transaction, so a guess finishing
	// (it commits first, then calls done) is seen either as pending or as
	// counted, never as neither.
	err = s.db.InTx(ctx, func(tx store.Tx) error {
		th, err := s.db.PinThrottleLockTx(ctx, tx, deviceID)
		if err != nil {
			return err
		}
		now := s.clk.Now()
		if th.LockedUntil != nil && th.LockedUntil.After(now) {
			// Locked: the PIN is not looked at and the count does not move.
			pinErr = &PinError{Locked: true, Refused: true, RetryAfter: th.LockedUntil.Sub(now)}
			return nil
		}
		// After a lock runs out the count stays at the limit, so the next
		// wrong PIN locks again at once: guesses then go one at a time.
		if g.pending[deviceID] > 0 && th.Failures+g.pending[deviceID] >= pinTries {
			wait = g.changed
			return nil
		}
		g.pending[deviceID]++
		release = func() { g.done(deviceID) }
		return nil
	})
	return release, wait, pinErr, err
}

// startPIN is StartPIN and StartPINFor: matchPIN, then a session for whoever
// matched, opened in the same transaction that records the right PIN.
func (s *Service) startPIN(ctx context.Context, deviceID int64, pin string, parentOnly bool, forPerson int64) (string, store.PinSession, error) {
	var (
		token string
		sess  store.PinSession
	)
	_, err := s.matchPIN(ctx, deviceID, pin, parentOnly, forPerson, func(tx store.Tx, person store.Person) error {
		var err error
		token, sess, err = s.openPinSessionTx(ctx, tx, deviceID, person.ID)
		return err
	})
	if err != nil {
		return "", store.PinSession{}, err
	}
	return token, sess, nil
}

// matchPIN is every step of checking a PIN tapped on a device, for sign-in
// and for a parent's PIN on one request alike; forPerson is 0 when the PIN
// says who. It returns the person whose PIN it is, as read under the row
// lock when parentOnly is set. then, when not nil, runs in the transaction
// that records the right PIN, after the role check, and its error undoes
// that record as ErrNotParent does.
//
// The throttle row is locked only for the two short steps around the hash:
// one to take a place (admit) and one to record the result. The hash, which
// is one argon2 run per person, runs between them with nothing locked, so
// sign-ins on one device do not queue behind each other's hashing.
func (s *Service) matchPIN(
	ctx context.Context, deviceID int64, pin string, parentOnly bool, forPerson int64,
	then func(tx store.Tx, person store.Person) error,
) (store.Person, error) {
	var release func()
	for {
		rel, wait, pinErr, err := s.admit(ctx, deviceID)
		if err != nil {
			return store.Person{}, fmt.Errorf("auth: check pin: %w", err)
		}
		if pinErr != nil {
			return store.Person{}, pinErr
		}
		if rel != nil {
			release = rel
			break
		}
		select {
		case <-wait:
		case <-ctx.Done():
			return store.Person{}, fmt.Errorf("auth: check pin: %w", ctx.Err())
		}
	}
	defer release()

	if forPerson != 0 {
		named, err := s.db.PersonGet(ctx, forPerson)
		if err != nil {
			return store.Person{}, fmt.Errorf("auth: check pin: %w", err)
		}
		if !named.Active {
			return store.Person{}, fmt.Errorf("auth: check pin: %w", store.ErrNotFound)
		}
		if named.PinHash == nil {
			return store.Person{}, fmt.Errorf("auth: check pin: %w", ErrNoPIN)
		}
	}

	if s.beforeHash != nil {
		s.beforeHash(deviceID)
	}
	person, err := s.whose(ctx, pin)
	if err != nil {
		return store.Person{}, fmt.Errorf("auth: check pin: %w", err)
	}
	if forPerson != 0 && person != nil && person.ID != forPerson {
		// Right, but not theirs: a guess like any other.
		person = nil
	}

	var (
		matched store.Person
		pinErr  *PinError
	)
	err = s.db.InTx(ctx, func(tx store.Tx) error {
		now := s.clk.Now()
		th, err := s.db.PinThrottleLockTx(ctx, tx, deviceID)
		if err != nil {
			return err
		}
		if person == nil {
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
		matched = *person
		if parentOnly {
			// Role and Active are read again with the row held, so a change
			// committed since the PIN was matched is seen.
			locked, err := s.db.PersonGetForUpdateTx(ctx, tx, person.ID)
			if err != nil {
				return err
			}
			if locked.Role != RoleParent || !locked.Active {
				return ErrNotParent
			}
			matched = locked
		}
		if then == nil {
			return nil
		}
		return then(tx, matched)
	})
	if err != nil {
		return store.Person{}, fmt.Errorf("auth: check pin: %w", err)
	}
	if pinErr != nil {
		return store.Person{}, pinErr
	}
	return matched, nil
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

// The refusals of StartFace. Each is a "no" the screen can say in words.
var (
	// ErrFaceGone is a person who is not active.
	ErrFaceGone = errors.New("auth: that person is not active")
	// ErrFaceNotWall is a device that is not the wall: anywhere else, being
	// someone takes their PIN.
	ErrFaceNotWall = errors.New("auth: a face alone only works on a wall")
	// ErrFaceParent is a parent, whether or not they have a PIN: there is no
	// one-tap way to be a parent.
	ErrFaceParent = errors.New("auth: a parent needs a PIN")
	// ErrFaceHasPIN is a person who has a PIN: they type it.
	ErrFaceHasPIN = errors.New("auth: that person has a PIN")
)

// StartFace opens a PIN session for the kid whose face was tapped on a
// wall, with no PIN, and returns its token. It is the same session a PIN
// opens (the same row, cookie and limits, one per device), so whatever
// reads a signed-in kid reads this one unchanged. It is only for a kid with
// no PIN at the wall; anyone else is refused with ErrFaceGone,
// ErrFaceNotWall, ErrFaceParent or ErrFaceHasPIN, checked in that order,
// and nobody that does not exist with store.ErrNotFound. A refusal ends
// nothing. There is no PIN to guess, so the PIN throttle is not touched.
func (s *Service) StartFace(ctx context.Context, deviceID, personID int64) (string, store.PinSession, error) {
	var (
		token string
		sess  store.PinSession
	)
	err := s.db.InTx(ctx, func(tx store.Tx) error {
		// Checked against the person's row held for this transaction. A role,
		// PIN or active change waits for the commit, and then ends the
		// session this opens, so no change slips between check and session.
		if err := s.faceMay(ctx, tx, deviceID, personID); err != nil {
			return err
		}
		var err error
		token, sess, err = s.openPinSessionTx(ctx, tx, deviceID, personID)
		return err
	})
	if err != nil {
		return "", store.PinSession{}, fmt.Errorf("auth: start face session: %w", err)
	}
	return token, sess, nil
}

// faceMay is nil when a tap on personID's face may sign them in on the
// device, or the refusal that says why not. It locks the person's row.
func (s *Service) faceMay(ctx context.Context, tx store.Tx, deviceID, personID int64) error {
	person, err := s.db.PersonGetForUpdateTx(ctx, tx, personID)
	if err != nil {
		return err
	}
	if !person.Active {
		return ErrFaceGone
	}
	device, err := s.db.DeviceGet(ctx, deviceID)
	if err != nil {
		return err
	}
	switch {
	case device.Kind != "wall":
		return ErrFaceNotWall
	case person.Role != RoleKid:
		// Anything but a kid is held to a PIN, a role added later included.
		return ErrFaceParent
	case person.PinHash != nil:
		return ErrFaceHasPIN
	}
	return nil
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
