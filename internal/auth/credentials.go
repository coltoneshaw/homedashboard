package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// ErrInvalidPIN is returned when a PIN is not 4 to 8 digits.
var ErrInvalidPIN = errors.New("auth: a PIN is 4 to 8 digits")

// ErrPinTaken is returned when someone else in the family already has the
// PIN. A PIN says who is there, so no two people can share one.
var ErrPinTaken = errors.New("auth: someone else already has that PIN")

// MayChangeCredentials reports whether by may set, change or clear target's
// PIN, or change their role or sign-in name. The caller has already checked
// that by is a parent at all. The owner's rule (q254, confirmed q1037): a
// parent signed in as a person may do it for anyone, the other parent
// included, so a forgotten PIN can be reset at the wall. Its cost: a parent
// who resets the other's PIN can sign in as them, so a private goal is
// private from the kids and the wall, not from a parent who resets the PIN.
// Each such change to someone else is written to Admin's log by name. A
// service token is nobody, so it may still not change a parent who has a
// PIN.
func MayChangeCredentials(by Principal, target store.Person) bool {
	if by.Role == RoleParent && by.Is(by.PersonID) {
		return true
	}
	return target.Role != RoleParent || !target.HasPin()
}

// SetPIN gives a person a new PIN, signs them out everywhere and forgets
// every wrong guess. It is ErrPinTaken when someone else has that PIN. It is
// for the host (the command line, seeding), where nobody is asking: a
// request goes through SetPINBy.
func (s *Service) SetPIN(ctx context.Context, personID int64, pin string) error {
	return s.setPIN(ctx, "", personID, pin)
}

// SetPINBy is SetPIN for a request. Every ErrPinTaken is counted against the
// asker before the PINs are looked at, with the rule of a wrong PIN: five in
// a row lock them out, and a *PinError with Refused says so. Without the
// count, "someone else has that PIN" would tell a parent which PINs are in
// use, one try at a time.
func (s *Service) SetPINBy(ctx context.Context, by Principal, personID int64, pin string) error {
	return s.setPIN(ctx, askerKey(by), personID, pin)
}

// askerKey names who is asking: the device they are on, else the person,
// else (a service token) one shared key.
func askerKey(by Principal) string {
	switch {
	case by.DeviceID != 0:
		return fmt.Sprintf("device:%d", by.DeviceID)
	case by.PersonID != 0:
		return fmt.Sprintf("person:%d", by.PersonID)
	default:
		return "other"
	}
}

func (s *Service) setPIN(ctx context.Context, asker string, personID int64, pin string) error {
	if !ValidPIN(pin) {
		return ErrInvalidPIN
	}
	refund := func(context.Context) error { return nil }
	if asker != "" {
		var err error
		if refund, err = s.countProbe(ctx, asker); err != nil {
			return err
		}
	}
	// The hashing in pinFree runs with no row locked, so one asker's tries
	// do not queue behind each other.
	if err := s.pinFree(ctx, personID, pin); err != nil {
		return err
	}
	if err := refund(ctx); err != nil {
		return err
	}
	hash, err := HashPIN(pin, s.cfg.Params)
	if err != nil {
		return err
	}
	return s.storePinHash(ctx, personID, &hash, pin)
}

// countProbe counts one try against the asker before the PIN is checked, and
// is a *PinError with Refused when they are locked out. The try is counted as
// taken; the returned function takes it back when the PIN turned out free.
// Counted tries include the ones in flight, so parallel tries cannot pass the
// limit.
func (s *Service) countProbe(ctx context.Context, asker string) (func(context.Context) error, error) {
	var pinErr *PinError
	err := s.db.InTx(ctx, func(tx store.Tx) error {
		p, err := s.db.PinProbeLockTx(ctx, tx, asker)
		if err != nil {
			return err
		}
		now := s.clk.Now()
		if p.LockedUntil != nil && p.LockedUntil.After(now) {
			pinErr = &PinError{Locked: true, Refused: true, RetryAfter: p.LockedUntil.Sub(now)}
			return nil
		}
		if now.Sub(p.UpdatedAt) > pinLockMax {
			p.Failures = 0
		}
		p.Failures++
		p.LockedUntil = nil
		if lock := lockFor(p.Failures); lock > 0 {
			until := now.Add(lock)
			p.LockedUntil = &until
		}
		return s.db.PinProbeSaveTx(ctx, tx, p)
	})
	if err != nil {
		return nil, fmt.Errorf("auth: count pin try: %w", err)
	}
	if pinErr != nil {
		return nil, pinErr
	}
	return func(ctx context.Context) error {
		err := s.db.InTx(ctx, func(tx store.Tx) error {
			p, err := s.db.PinProbeLockTx(ctx, tx, asker)
			if err != nil {
				return err
			}
			if p.Failures > 0 {
				p.Failures--
			}
			if p.Failures < pinTries {
				p.LockedUntil = nil
			}
			return s.db.PinProbeSaveTx(ctx, tx, p)
		})
		if err != nil {
			return fmt.Errorf("auth: give back pin try: %w", err)
		}
		return nil
	}, nil
}

// pinFree is ErrPinTaken when anyone but personID already has the PIN,
// active or not: someone made inactive keeps their PIN for when they are back.
func (s *Service) pinFree(ctx context.Context, personID int64, pin string) error {
	people, err := s.db.PeopleList(ctx, false)
	if err != nil {
		return fmt.Errorf("auth: check pin: %w", err)
	}
	return pinTaken(people, personID, pin)
}

// pinFreeTx is pinFree read through the transaction that holds the pins lock.
// A read on a second connection would wait on the pool while every other PIN
// change holds a connection waiting for the lock, and with a small pool
// nobody gets through.
func (s *Service) pinFreeTx(ctx context.Context, tx store.Tx, personID int64, pin string) error {
	people, err := s.db.PeopleListTx(ctx, tx)
	if err != nil {
		return fmt.Errorf("auth: check pin: %w", err)
	}
	return pinTaken(people, personID, pin)
}

func pinTaken(people []store.Person, personID int64, pin string) error {
	for i := range people {
		if people[i].ID == personID || people[i].PinHash == nil {
			continue
		}
		same, err := VerifyPIN(pin, *people[i].PinHash)
		if err != nil {
			return fmt.Errorf("auth: stored pin for person %d: %w", people[i].ID, err)
		}
		if same {
			return ErrPinTaken
		}
	}
	return nil
}

// ClearPIN removes a person's PIN and signs them out everywhere. It wraps
// store.ErrLastParent when that would leave no active parent who can sign
// in.
func (s *Service) ClearPIN(ctx context.Context, personID int64) error {
	return s.storePinHash(ctx, personID, nil, "")
}

// storePinHash saves the PIN, ends the person's sessions and forgets the
// wrong guesses in one transaction. If any step fails none of them is kept,
// so a PIN is never saved while the old sessions stay open. The throttle
// clear is inside it so a saved PIN never leaves a screen locked by guesses.
//
// Every change takes the lock that orders PIN changes, so two clears, or a
// clear beside a set, cannot take the throttle rows and sessions in different
// orders and deadlock. A new PIN (hash set, pin its plain text) is also
// checked free again under it: two PINs set at once to the same value both
// passed the check before either was saved, and a PIN then said who was
// there for two people.
func (s *Service) storePinHash(ctx context.Context, personID int64, hash *string, pin string) error {
	err := s.db.InTx(ctx, func(tx store.Tx) error {
		if err := s.db.PinSetLockTx(ctx, tx); err != nil {
			return err
		}
		if hash != nil {
			if err := s.pinFreeTx(ctx, tx, personID, pin); err != nil {
				return err
			}
		}
		// Taking a PIN away can leave no parent who can sign in; giving one
		// cannot. The rows are held before the write, so a change beside it
		// cannot leave the other parent the last one.
		var parents []store.Person
		if hash == nil {
			var err error
			if parents, err = s.db.LockParentsTx(ctx, tx, personID); err != nil {
				return err
			}
		}
		if err := s.db.PersonSetPinHashTx(ctx, tx, personID, hash); err != nil {
			return err
		}
		if err := s.db.KeepParentTx(ctx, tx, parents, s.cfg.SSOEnabled); err != nil {
			return err
		}
		// The throttle rows go before the sessions end: the lock order at the
		// top of pinsession.go has throttle rows before pin_sessions rows.
		if err := s.db.PinThrottleClearTx(ctx, tx); err != nil {
			return err
		}
		return s.db.PinSessionEndForPersonTx(ctx, tx, personID)
	})
	if err != nil {
		return fmt.Errorf("auth: store pin: %w", err)
	}
	return nil
}

// EnrollCodeLife is how long an enroll link works.
const EnrollCodeLife = time.Hour

// DeviceAdd adds a device and returns it with an enroll code, shown once. The
// device starts with a token nobody is shown, so it cannot be reached until
// the code is redeemed. Only hashes are stored.
func (s *Service) DeviceAdd(ctx context.Context, p store.DeviceParams) (store.Device, string, error) {
	hidden, err := NewDeviceToken()
	if err != nil {
		return store.Device{}, "", err
	}
	if p.LayoutMode == "" {
		p.LayoutMode = "auto"
	}
	if p.ColorScheme == "" {
		p.ColorScheme = "auto"
	}
	p.TokenHash = HashToken(hidden)
	device, err := s.db.DeviceCreate(ctx, p)
	if err != nil {
		return store.Device{}, "", fmt.Errorf("auth: add device: %w", err)
	}
	code, err := s.newEnrollCode(ctx, device.ID)
	if err != nil {
		return store.Device{}, "", err
	}
	return device, code, nil
}

func (s *Service) newEnrollCode(ctx context.Context, deviceID int64) (string, error) {
	code, err := newToken(enrollPrefix)
	if err != nil {
		return "", err
	}
	if err := s.db.DeviceEnrollCodeAdd(ctx, deviceID, HashToken(code), s.clk.Now().Add(EnrollCodeLife)); err != nil {
		return "", fmt.Errorf("auth: add enroll code: %w", err)
	}
	return code, nil
}

// DeviceRotate cuts a device off and returns a new enroll code for it. The old
// token stops working at once, along with any PIN session on the device; the
// device is reachable again when the code is redeemed.
func (s *Service) DeviceRotate(ctx context.Context, deviceID int64) (store.Device, string, error) {
	hidden, err := NewDeviceToken()
	if err != nil {
		return store.Device{}, "", err
	}
	device, err := s.db.DeviceSetTokenHash(ctx, deviceID, HashToken(hidden))
	if err != nil {
		return store.Device{}, "", fmt.Errorf("auth: rotate device token: %w", err)
	}
	code, err := s.newEnrollCode(ctx, deviceID)
	if err != nil {
		return store.Device{}, "", err
	}
	return device, code, nil
}

// EnrollDevice redeems an enroll code: the device gets a new token, returned
// here, and the code never works again. store.ErrNotFound for any code that
// is unknown, used, expired or whose device is gone. carryLock is true when
// the browser redeeming it is a locked screen: the lock goes with the screen.
func (s *Service) EnrollDevice(ctx context.Context, code string, carryLock bool) (store.Device, string, error) {
	token, err := NewDeviceToken()
	if err != nil {
		return store.Device{}, "", err
	}
	device, err := s.db.DeviceEnrollRedeem(ctx, HashToken(code), HashToken(token), carryLock)
	if err != nil {
		return store.Device{}, "", err
	}
	return device, token, nil
}

// APITokenAdd creates a service token and returns it with its secret. The
// secret is shown once; only its hash is stored.
func (s *Service) APITokenAdd(ctx context.Context, name, scope string) (store.APIToken, string, error) {
	secret, err := NewServiceToken()
	if err != nil {
		return store.APIToken{}, "", err
	}
	token, err := s.db.APITokenCreate(ctx, store.APITokenParams{Name: name, Scope: scope, TokenHash: HashToken(secret)})
	if err != nil {
		return store.APIToken{}, "", fmt.Errorf("auth: add api token: %w", err)
	}
	return token, secret, nil
}

// PersonColors are the eight colors a person can have, in the order they are
// handed out (tokens.ts personColours). A person is added with the first one
// nobody holds, and Admin can change it.
var PersonColors = []string{
	"#9ec9ff", "#ffb3d4", "#9be7b8", "#cbb8ff", "#9fe0e8", "#cfe89b", "#e3cfb4", "#b9c4d6",
}

// ErrNoFreeColor is returned when every color in PersonColors is held, so a
// new person cannot be given one.
var ErrNoFreeColor = errors.New("auth: every person color is taken")

// freeColor is the first of PersonColors that nobody in people holds. Inactive
// people count: the schema keeps their color theirs.
func freeColor(people []store.Person) (string, error) {
	held := make(map[string]bool, len(people))
	for i := range people {
		held[people[i].Color] = true
	}
	for _, color := range PersonColors {
		if !held[color] {
			return color, nil
		}
	}
	return "", ErrNoFreeColor
}

// ParentAdd creates a parent with a PIN: the first step on an empty database.
// The initial and the color get defaults to change in Admin.
func (s *Service) ParentAdd(ctx context.Context, name, pin string) (store.Person, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return store.Person{}, errors.New("auth: a parent needs a name")
	}
	if !ValidPIN(pin) {
		return store.Person{}, ErrInvalidPIN
	}
	// Checked before anyone is made, so a taken PIN does not leave a parent
	// behind with no way in.
	if err := s.pinFree(ctx, 0, pin); err != nil {
		return store.Person{}, err
	}
	// Two adds at once can pick the same free color: the loser's insert is
	// refused for the color, so it looks again. Each pass sees the winner.
	var person store.Person
	for range len(PersonColors) {
		people, err := s.db.PeopleList(ctx, false)
		if err != nil {
			return store.Person{}, fmt.Errorf("auth: add parent: %w", err)
		}
		color, err := freeColor(people)
		if err != nil {
			return store.Person{}, err
		}
		person, err = s.db.PersonCreate(ctx, newParentParams(name, len(people), color))
		if errors.Is(err, store.ErrColorTaken) {
			continue
		}
		if err != nil {
			return store.Person{}, fmt.Errorf("auth: add parent: %w", err)
		}
		break
	}
	if person.ID == 0 {
		return store.Person{}, ErrNoFreeColor
	}
	if err := s.SetPIN(ctx, person.ID, pin); err != nil {
		return store.Person{}, err
	}
	return s.db.PersonGet(ctx, person.ID)
}

// PinReset sets a new PIN for the person with this name, from the host. It
// is the way back in for a parent who forgot theirs, since nobody else may
// change it. It also clears their lockouts.
func (s *Service) PinReset(ctx context.Context, name, pin string) (store.Person, error) {
	person, err := s.db.PersonByName(ctx, strings.TrimSpace(name))
	if err != nil {
		return store.Person{}, fmt.Errorf("auth: reset pin: %w", err)
	}
	if err := s.SetPIN(ctx, person.ID, pin); err != nil {
		return store.Person{}, err
	}
	return person, nil
}

// HouseLinkTokenMake makes the Home Assistant link token and returns it with
// its secret, which is shown once; only its hash is stored. A live one is
// revoked in the same step, and replaced says so.
func (s *Service) HouseLinkTokenMake(ctx context.Context, createdBy *int64) (t store.HouseLinkToken, secret string, replaced bool, err error) {
	secret, err = NewServiceToken()
	if err != nil {
		return store.HouseLinkToken{}, "", false, err
	}
	t, replaced, err = s.db.HouseLinkTokenReplace(ctx, HashToken(secret), createdBy)
	if err != nil {
		return store.HouseLinkToken{}, "", false, fmt.Errorf("auth: make house link token: %w", err)
	}
	return t, secret, replaced, nil
}
