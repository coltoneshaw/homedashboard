package auth

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Lock order. A transaction that takes more than one of these takes them in
// this order and never the other way round:
//
//	-2. the device's guess lock (holdGuess, store.LockPinGuess), a session
//	    advisory lock on a connection of its own, taken only by a PIN guess
//	    (matchPIN) before any pool transaction or row, and given back after
//	    the guess is recorded. Nothing takes it while holding a lower step.
//	-1. the devices advisory lock (DeviceLockTx), taken first and only by
//	    setup and by creating a device. Nothing that holds a lower step waits
//	    for it.
//	0.  the PIN advisory lock (PinSetLockTx), taken only by setting or
//	    clearing a PIN or the setup that adds a parent. Nothing else takes
//	    it, so nothing waits for it while holding 1 to 4.
//	1.  the person row (PersonGetForUpdateTx, or an UPDATE of people), or
//	    the rows of every parent and one more, in id order (LockParentsTx), and
//	    after it the household_settings row, for the few that take it (setup,
//	    away mode, and removing the person who turned away on),
//	2.  the device's throttle row (PinThrottleLockTx),
//	3.  the device row (DeviceSignInStateTx, DeviceLiveHoldTx, or an UPDATE of
//	    devices),
//	4.  pin_sessions rows (an end or an insert).
//
// A PIN attempt (matchPIN) takes 1 then 2, and on a right PIN StartPIN and
// StartPINFor then take 3 (screenLive), then 4 as they open the session. The
// pad (ActAsParent) takes 1 then 2, then 3, then 4. UnlockPIN takes 2 then 3.
// Setting a PIN takes 0, 1, then 2 through the throttle clear, then 4 as it
// ends the person's sessions; clearing one takes the same, 0 included, so
// two clears, or a clear beside a set, meet at 0 and never on the throttle
// rows in different orders. Setup takes -1, then 0 (for a new parent), then
// 1, then 3 as it adds the device, then 4. Face sign-in takes 1, then the
// device only through the key share of a pin_sessions insert. Sign-out, lock
// on and off, revoke, rotate and enroll take 3 then 4 and no person or
// throttle row. Away mode (store.AwaySet) takes 1, a key share of the person
// and then the settings row, then 3 for the walls in id order, then 4. A
// role change takes 1 then 4. Nothing takes 3 or 4 and then
// waits for 1 or 2. TestUnlockRacingThePadMakesNoError holds UnlockPIN to it
// and TestPinChangeRacingSignInsMakesNoError holds the PIN change.

const (
	// pinTries is how many "that PIN is taken" answers in a row an asker
	// takes before setting a PIN locks them out (countProbe).
	pinTries = 5
	// pinLockBase is the probe's first lock; each further try doubles it.
	pinLockBase = 5 * time.Minute
	// pinLockMax is as long as a probe lock gets.
	pinLockMax = 60 * time.Minute
)

// The windows a device's wrong PINs are counted in. A device takes a PIN
// only while both have room. Only time empties them: a parent's right PIN
// also empties the short one, and a parent's unlock or a PIN being set
// empties both. A kid's right PIN empties nothing, so knowing one PIN buys
// no guesses at another.
const (
	// PinShortTries wrong PINs inside PinShortWindow lock the device until
	// the oldest of them is that old: the lock for typos.
	PinShortTries  = 5
	PinShortWindow = 15 * time.Minute
	// PinDayTries wrong PINs inside PinDayWindow lock it until the oldest of
	// them is a day old: the cap on slow guessing.
	PinDayTries  = 20
	PinDayWindow = 24 * time.Hour
)

// pinRoom is what a device's misses leave room for at one moment.
type pinRoom struct {
	// left is how many more wrong PINs fit in both windows.
	left int
	// opens is when a full device next has room; zero when left > 0.
	opens time.Time
	// day is true when the long window is full.
	day bool
	// today is how many misses are in the long window.
	today int
}

// roomAt works out the room at now from a device's misses and the last miss
// before a parent's right PIN. A miss at m counts in a window w while now is
// before m+w, which is when it stops counting.
func roomAt(now time.Time, misses []store.PinMiss, clearedThrough *int64) pinRoom {
	daySince := now.Add(-PinDayWindow)
	shortSince := now.Add(-PinShortWindow)
	var day, short []time.Time
	for _, m := range misses {
		if !m.At.After(daySince) {
			continue
		}
		day = append(day, m.At)
		if m.At.After(shortSince) && (clearedThrough == nil || m.ID > *clearedThrough) {
			short = append(short, m.At)
		}
	}
	slices.SortFunc(day, time.Time.Compare)
	slices.SortFunc(short, time.Time.Compare)
	r := pinRoom{left: max(min(PinShortTries-len(short), PinDayTries-len(day)), 0), today: len(day)}
	if len(day) >= PinDayTries {
		r.day = true
		r.opens = day[len(day)-PinDayTries].Add(PinDayWindow)
	}
	if len(short) >= PinShortTries {
		if o := short[len(short)-PinShortTries].Add(PinShortWindow); o.After(r.opens) {
			r.opens = o
		}
	}
	return r
}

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
	// Until is when a locked device takes a PIN again, in the household's
	// zone, and Today is the household's date now. Both are zero for a lock
	// that is not a device's (setting a PIN).
	Until time.Time
	Today dates.Date
	// Day is true when the long window is what is full: then a parent can
	// unlock the screen from another device.
	Day bool
}

// Error is the sentence for the screen.
func (e *PinError) Error() string { return e.Message() }

// Message is the sentence for the screen: "Wrong PIN. 3 tries left.", "Too
// many wrong PINs. Try again after 6:40 PM." or, for a lock with no clock
// time, "Too many tries. Try again in 5 minutes."
func (e *PinError) Message() string {
	if e.Locked && !e.Until.IsZero() {
		when := dates.ClockTime(e.Until)
		if day := dates.Of(e.Until); day != e.Today {
			when += " on " + day.Sentence(e.Today)
		}
		if e.Day {
			return "Too many wrong PINs on this screen. Try again after " + when + ", or unlock it from Admin on another device."
		}
		return "Too many wrong PINs. Try again after " + when + "."
	}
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

// lockedError is the answer for a device with no room at now: refused when
// the PIN was not looked at, else the wrong PIN that filled a window. The
// time it opens is read in the household's zone and rounded up to the
// minute, so "after 6:40 PM" is never early.
func (s *Service) lockedError(ctx context.Context, now time.Time, r pinRoom, refused bool) (*PinError, error) {
	settings, err := s.db.SettingsGet(ctx)
	if err != nil {
		return nil, err
	}
	loc := settings.Location()
	until := r.opens.In(loc)
	if rounded := until.Truncate(time.Minute); !rounded.Equal(until) {
		until = rounded.Add(time.Minute)
	}
	return &PinError{
		Locked: true, Refused: refused, RetryAfter: r.opens.Sub(now),
		Until: until, Today: dates.In(now, loc), Day: r.day,
	}, nil
}

// lockFor is how long an asker is locked after its failures-th "that PIN is
// taken" in a row: 5 minutes at the fifth, doubling with each one after, up
// to an hour.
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
// does. A PIN that is nobody's counts against the device, and the device
// takes no PIN at all while PinShortTries of them fall in PinShortWindow or
// PinDayTries in PinDayWindow. A guess takes the device's guess lock before it
// is looked at, in whatever copy of the server it lands on, so one guess per
// device is in flight in the household and parallel guesses cannot slip under
// the room left; the hash itself runs with no row locked.
//
// With parentOnly a PIN that is right but not a parent's opens nothing and
// is ErrNotParent. A wrong PIN or a lock is a *PinError.
func (s *Service) StartPIN(ctx context.Context, deviceID int64, pin string, parentOnly bool) (string, store.PinSession, error) {
	return s.startPIN(ctx, deviceID, pin, parentOnly, 0)
}

// ErrNoDevice is returned by ActAsParent for an identity with no enrolled
// device under it: a PIN only counts against a device.
var ErrNoDevice = errors.New("auth: a PIN needs an enrolled device")

// ErrGuessBusy is returned by StartPIN, StartPINFor and ActAsParent when the
// screen's guess lock could not be taken (no connection for it, or the
// database did not answer). Nothing was looked at or counted, and nothing
// opened: a person is told to try again in a moment.
var ErrGuessBusy = errors.New("auth: the PIN check is busy")

// ErrScreenGone is returned by StartPIN, StartPINFor and ActAsParent when the
// screen was removed after the request's own read. The route answers it as it
// answers a screen it does not know: 401, this screen is not set up.
var ErrScreenGone = errors.New("auth: this screen is not set up")

// screenLive holds the device's row for the rest of the transaction and says
// ErrScreenGone when the screen is removed, so no session row is written for
// a screen revoked since the route read it.
func (s *Service) screenLive(ctx context.Context, tx store.Tx, deviceID int64) error {
	err := s.db.DeviceLiveHoldTx(ctx, tx, deviceID)
	if errors.Is(err, store.ErrNotFound) {
		return ErrScreenGone
	}
	return err
}

// ActAsParent checks a parent's PIN tapped on a device's pad with a write,
// and returns the identity that write runs as. It takes exactly the steps
// StartPIN takes with parentOnly (the place, the count, the lock, the match
// and the role read again under the row lock), so a wrong PIN here and a
// wrong PIN at sign-in are one count.
//
// At a screen nobody is signed in on, and that is not kid locked, it signs
// the parent in there, as StartPIN does, in the transaction that records
// the right PIN: the identity is their new session and token is its token,
// for the answer's cookie. With a kid or another parent signed in, or on a
// locked screen, it opens no session and ends none: the write runs as the
// parent and the screen is who it was for the next request; token is "".
//
// A wrong PIN or a lock is a *PinError, a right PIN that is not a parent's
// is ErrNotParent, and an identity with no device is ErrNoDevice.
func (s *Service) ActAsParent(ctx context.Context, id Identity, pin string) (parent Identity, token string, err error) {
	if id.Device == nil {
		return Identity{}, "", fmt.Errorf("auth: act as parent: %w", ErrNoDevice)
	}
	// The request's own read says whether to try; the transaction that
	// records the PIN decides, under the lock DeviceSetLocked takes, so a
	// lock or a sign-in that landed since leaves the PIN covering this write
	// and makes no session.
	try := id.Principal.Kind == KindDevice && id.Device.LockedAt == nil
	signIn := false
	var sess store.PinSession
	person, err := s.matchPIN(ctx, id.Device.ID, pin, true, 0, func(tx store.Tx, person store.Person) error {
		signIn = false
		if !try {
			return s.screenLive(ctx, tx, id.Device.ID)
		}
		now := s.clk.Now()
		locked, live, err := s.db.DeviceSignInStateTx(ctx, tx, id.Device.ID, now, now.Add(-s.cfg.PinIdleTimeout))
		if errors.Is(err, store.ErrNotFound) {
			return ErrScreenGone
		}
		if err != nil || locked || live {
			return err
		}
		signIn = true
		token, sess, err = s.openPinSessionTx(ctx, tx, id.Device.ID, person.ID, person.Role)
		return err
	})
	if err != nil {
		return Identity{}, "", err
	}
	parent = Identity{
		Principal: Principal{Kind: KindPIN, DeviceID: id.Device.ID, PersonID: person.ID, Role: person.Role},
		Device:    id.Device,
		beneath:   id.SignedInAt(),
	}
	if signIn {
		parent.PinSession = &sess
	}
	return parent, token, nil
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

// pinGate holds the one guess in flight on each device in this copy, so that
// the guesses of one copy queue here, in memory, and only the one at the head
// asks the database for the cross-copy lock (holdGuess). Without it a burst
// would open one connection per guess.
type pinGate struct {
	mu    sync.Mutex
	slots map[int64]*gateSlot
}

// gateSlot is one device's place: a channel of one, and how many callers
// hold or wait for it.
type gateSlot struct {
	free chan struct{}
	refs int
}

func newPinGate() *pinGate { return &pinGate{slots: map[int64]*gateSlot{}} }

// enter waits for the device's place in this copy, or for ctx to end.
func (g *pinGate) enter(ctx context.Context, deviceID int64) error {
	g.mu.Lock()
	slot := g.slots[deviceID]
	if slot == nil {
		slot = &gateSlot{free: make(chan struct{}, 1)}
		g.slots[deviceID] = slot
	}
	slot.refs++
	g.mu.Unlock()
	select {
	case slot.free <- struct{}{}:
		return nil
	case <-ctx.Done():
		g.drop(deviceID, slot)
		return ctx.Err()
	}
}

// leave gives the place back.
func (g *pinGate) leave(deviceID int64) {
	g.mu.Lock()
	slot := g.slots[deviceID]
	g.mu.Unlock()
	<-slot.free
	g.drop(deviceID, slot)
}

func (g *pinGate) drop(deviceID int64, slot *gateSlot) {
	g.mu.Lock()
	defer g.mu.Unlock()
	slot.refs--
	if slot.refs == 0 {
		delete(g.slots, deviceID)
	}
}

// The lock's key is a 32 bit hash of "pin-guess:<device id>" inside the app's
// own lock class (store.lockClass). Two screens whose names hash alike share
// a lock, and all that costs is that their guesses queue behind each other;
// the odds are about one in four billion for a pair. A screen whose name
// hashed like another lock's name, the job leader's, would wait while that
// lock is held: the same odds, per screen, and the wait ends with the
// caller's request.
//
// pinLockPoll is how long a copy waits before it asks again for a device's
// guess lock another copy holds.
const pinLockPoll = 20 * time.Millisecond

// holdGuess takes the device's place for one guess: first in this copy, then
// the database's session lock for the device (store.LockPinGuess), which
// holds across copies and goes away with its connection, so a copy that dies
// mid-guess frees it. It returns what ends the hold. Across the whole of
// matchPIN at most one guess per device is in flight in the household: the
// counted wrong guesses plus the one in flight never pass the room left, with
// no copy's memory in it.
func (s *Service) holdGuess(ctx context.Context, deviceID int64) (release func(), err error) {
	if err := s.gate.enter(ctx, deviceID); err != nil {
		return nil, err
	}
	if s.guessLockFails != nil {
		if err := s.guessLockFails(); err != nil {
			s.gate.leave(deviceID)
			return nil, busy(ctx, err)
		}
	}
	sess, err := s.db.Session(ctx, "homedashboard pin guess")
	if err != nil {
		s.gate.leave(deviceID)
		return nil, busy(ctx, err)
	}
	for {
		got, err := sess.TryLock(ctx, store.LockPinGuess(deviceID))
		if err != nil {
			sess.Close(ctx)
			s.gate.leave(deviceID)
			return nil, busy(ctx, err)
		}
		if got {
			break
		}
		select {
		case <-time.After(pinLockPoll):
		case <-ctx.Done():
			sess.Close(ctx)
			s.gate.leave(deviceID)
			return nil, ctx.Err()
		}
	}
	return func() {
		sess.Close(ctx)
		s.gate.leave(deviceID)
	}, nil
}

// busy is ErrGuessBusy around why the lock could not be taken, unless the
// caller itself went away: then it is the caller's own cancel, which is no
// one's refusal.
func busy(ctx context.Context, why error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return fmt.Errorf("%w: %w", ErrGuessBusy, why)
}

// admit refuses a guess when the device has no room left, with the lock
// refusal; nil otherwise. The caller holds the device's guess lock
// (holdGuess), so nothing else is guessing on the device while this reads.
func (s *Service) admit(ctx context.Context, deviceID int64) (*PinError, error) {
	var (
		room pinRoom
		now  time.Time
	)
	err := s.db.InTx(ctx, func(tx store.Tx) error {
		now = s.clk.Now()
		th, err := s.db.PinThrottleLockTx(ctx, tx, deviceID, now.Add(-PinDayWindow))
		if err != nil {
			return err
		}
		room = roomAt(now, th.Misses, th.ClearedThrough)
		return nil
	})
	if err != nil || room.left > 0 {
		return nil, err
	}
	// Locked: the PIN is not looked at and nothing moves.
	return s.lockedError(ctx, now, room, true)
}

// startPIN is StartPIN and StartPINFor: matchPIN, then a session for whoever
// matched, opened in the same transaction that records the right PIN.
func (s *Service) startPIN(ctx context.Context, deviceID int64, pin string, parentOnly bool, forPerson int64) (string, store.PinSession, error) {
	var (
		token string
		sess  store.PinSession
	)
	_, err := s.matchPIN(ctx, deviceID, pin, parentOnly, forPerson, func(tx store.Tx, person store.Person) error {
		// The screen is checked again here, with its row held: one revoked
		// since the route read it gets no session row.
		if err := s.screenLive(ctx, tx, deviceID); err != nil {
			return err
		}
		var err error
		token, sess, err = s.openPinSessionTx(ctx, tx, deviceID, person.ID, person.Role)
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
// The device's guess lock (holdGuess, a session advisory lock that is no
// part of the order above: it is taken before any row and nothing takes it
// while holding one) is held from the room check to the record, so guesses
// on one device queue, in this copy and across copies. The throttle row is
// locked only for the two short steps around the hash: one to read the room
// (admit) and one to record the result; the hash, which is one argon2 run
// per person, runs between them with no row locked, and guesses on other
// devices do not wait for it.
func (s *Service) matchPIN(
	ctx context.Context, deviceID int64, pin string, parentOnly bool, forPerson int64,
	then func(tx store.Tx, person store.Person) error,
) (store.Person, error) {
	release, err := s.holdGuess(ctx, deviceID)
	if err != nil {
		return store.Person{}, fmt.Errorf("auth: check pin: %w", err)
	}
	defer release()
	refused, err := s.admit(ctx, deviceID)
	if err != nil {
		return store.Person{}, fmt.Errorf("auth: check pin: %w", err)
	}
	if refused != nil {
		return store.Person{}, refused
	}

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
	if s.afterHash != nil {
		s.afterHash(deviceID)
	}

	var (
		matched store.Person
		pinErr  *PinError
		locked  bool
		room    pinRoom
		now     time.Time
		tell    bool
	)
	err = s.db.InTx(ctx, func(tx store.Tx) error {
		now = s.clk.Now()
		// The person is read again with their row held, before the throttle
		// row (the order a PIN change takes them in), so a change committed
		// since the PIN was matched is seen. Someone made inactive, or whose
		// PIN changed, in between is a wrong PIN like any other: the same
		// answer and the same count, so the race tells nothing and is no
		// free try.
		who := person
		if who != nil {
			held, err := s.db.PersonGetForUpdateTx(ctx, tx, who.ID)
			switch {
			case errors.Is(err, store.ErrNotFound):
				held = store.Person{}
			case err != nil:
				return err
			}
			if !held.Active || held.PinHash == nil || who.PinHash == nil || *held.PinHash != *who.PinHash {
				who = nil
			} else {
				who = &held
			}
		}
		th, err := s.db.PinThrottleLockTx(ctx, tx, deviceID, now.Add(-PinDayWindow))
		if err != nil {
			return err
		}
		if who == nil {
			miss, err := s.db.PinMissAddTx(ctx, tx, deviceID, now, now.Add(-PinDayWindow))
			if err != nil {
				return err
			}
			room = roomAt(now, append(th.Misses, miss), th.ClearedThrough)
			if room.left > 0 {
				pinErr = &PinError{TriesLeft: room.left}
				return nil
			}
			locked = true
			if !room.day || (th.DayToldAt != nil && th.DayToldAt.After(now.Add(-PinDayWindow))) {
				return nil
			}
			// This wrong PIN filled the long window, and the parents have
			// not been told inside it: tell them once.
			tell = true
			th.DayToldAt = &now
			return s.db.PinThrottleSaveTx(ctx, tx, th)
		}

		matched = *who
		if parentOnly && matched.Role != RoleParent {
			return ErrNotParent
		}
		// A parent's right PIN empties the short window, so a parent's own
		// typos do not hold them up. Anyone else's leaves every miss where
		// it is: knowing one PIN buys no guesses at another. The row is
		// written either way, so how long this takes does not say which.
		if matched.Role == RoleParent && len(th.Misses) > 0 {
			last := th.Misses[len(th.Misses)-1].ID
			th.ClearedThrough = &last
		}
		if err := s.db.PinThrottleSaveTx(ctx, tx, th); err != nil {
			return err
		}
		if then == nil {
			return nil
		}
		return then(tx, matched)
	})
	if err != nil {
		return store.Person{}, fmt.Errorf("auth: check pin: %w", err)
	}
	if locked {
		if tell && s.onDayFull != nil {
			s.onDayFull(ctx, deviceID, room.today)
		}
		lockErr, err := s.lockedError(ctx, now, room, false)
		if err != nil {
			return store.Person{}, fmt.Errorf("auth: check pin: %w", err)
		}
		return store.Person{}, lockErr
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
		person, err := s.db.PersonGetForUpdateTx(ctx, tx, personID)
		if err != nil {
			return err
		}
		token, sess, err = s.openPinSessionTx(ctx, tx, deviceID, personID, person.Role)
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
		token, sess, err = s.openPinSessionTx(ctx, tx, deviceID, personID, RoleKid)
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

// openPinSessionTx opens a session for a person with that role, which sets
// how long it may last at most (MaxAgeFor).
func (s *Service) openPinSessionTx(ctx context.Context, tx store.Tx, deviceID, personID int64, role string) (string, store.PinSession, error) {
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
		ExpiresAt: now.Add(s.MaxAgeFor(role)),
	})
	if err != nil {
		return "", store.PinSession{}, err
	}
	return token, sess, nil
}

// OnPinDayFull sets what is called, after the commit, when a wrong PIN fills
// a device's long window and the parents have not been told inside it: once
// per device per window, with how many wrong PINs the window holds. It is
// never told the PIN or whose it might have been. Set it before serving.
func (s *Service) OnPinDayFull(fn func(ctx context.Context, deviceID int64, misses int)) {
	s.onDayFull = fn
}

// UnlockPIN forgets every wrong PIN on a device, in both windows, so it
// takes a PIN again at once, and forgets that the parents were told, so the
// next time it fills they are told again. Only a parent may ask; the route
// sees to that. A device that is not there is store.ErrNotFound.
func (s *Service) UnlockPIN(ctx context.Context, deviceID int64) (store.Device, error) {
	// An unknown screen is refused first, with nothing written. Then the
	// locks, in the order every PIN path takes them (see the lock order at
	// the top of this file): the throttle row, then the device row, which is
	// held to refuse a screen revoked since, before the writes. Then the read
	// for the answer.
	if _, err := s.db.DeviceGet(ctx, deviceID); err != nil {
		return store.Device{}, fmt.Errorf("auth: unlock pin: %w", err)
	}
	err := s.db.InTx(ctx, func(tx store.Tx) error {
		if _, err := s.db.PinThrottleLockTx(ctx, tx, deviceID, s.clk.Now()); err != nil {
			return err
		}
		if err := s.db.DeviceLiveHoldTx(ctx, tx, deviceID); err != nil {
			return err
		}
		return s.db.PinMissesClearDeviceTx(ctx, tx, deviceID)
	})
	if err != nil {
		return store.Device{}, fmt.Errorf("auth: unlock pin: %w", err)
	}
	device, err := s.db.DeviceGet(ctx, deviceID)
	if err != nil {
		return store.Device{}, fmt.Errorf("auth: unlock pin: %w", err)
	}
	return device, nil
}

// PinLocks returns, for each device that takes no PIN right now, when it
// will again.
func (s *Service) PinLocks(ctx context.Context) (map[int64]time.Time, error) {
	now := s.clk.Now()
	misses, cleared, err := s.db.PinMissesSince(ctx, now.Add(-PinDayWindow))
	if err != nil {
		return nil, fmt.Errorf("auth: pin locks: %w", err)
	}
	byDevice := map[int64][]store.PinMiss{}
	for _, m := range misses {
		byDevice[m.DeviceID] = append(byDevice[m.DeviceID], m)
	}
	out := map[int64]time.Time{}
	for id, list := range byDevice {
		var through *int64
		if c, ok := cleared[id]; ok {
			through = &c
		}
		if r := roomAt(now, list, through); r.left == 0 {
			out[id] = r.opens
		}
	}
	return out, nil
}

// EndPinSession ends a PIN session, whoever asks.
func (s *Service) EndPinSession(ctx context.Context, sessionID int64) error {
	if err := s.db.PinSessionEnd(ctx, sessionID); err != nil {
		return fmt.Errorf("auth: end pin session: %w", err)
	}
	return nil
}
