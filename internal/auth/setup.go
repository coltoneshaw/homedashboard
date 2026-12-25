package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// The setup code rules. A household with no screen has no way in except the
// host's own log or terminal, so the server prints a code there. It is kept in
// memory only, as a hash, and is never written to a log, an error or a
// response.
const (
	// SetupCodeLife is how long a printed code works. A fresh one is printed
	// when it lapses, while there is still no device.
	SetupCodeLife = time.Hour
	// SetupAddressTries wrong codes (or PINs) an address may send in
	// SetupAddressWindow.
	SetupAddressTries  = 5
	SetupAddressWindow = 15 * time.Minute
	// SetupCodeTries wrong codes, from anywhere, kill the live code.
	SetupCodeTries = 20
	// SetupPINTries wrong PINs for an existing parent, from anywhere, kill the
	// live code. A wrong PIN after a right code is a sharper signal than a
	// blind code guess, so the cap is small. There is no screen yet, so there
	// is no per-screen PIN throttle to count against: the code is the throttle.
	SetupPINTries = 5
	// SetupEvery is how often the server looks again at whether to print a
	// code.
	SetupEvery = time.Minute

	setupCodeLen = 12
	// setupAddressMax bounds the address table; the oldest window goes first.
	setupAddressMax = 4096
)

// SetupJobName is the setup check's name in logs.
const SetupJobName = "auth.setup"

// SetupMode says which form the screen shows after a right code.
type SetupMode string

// The two ways a first parent comes to be.
const (
	// SetupNewParent: nobody can sign in yet, so the person names themselves
	// and picks a PIN.
	SetupNewParent SetupMode = "new"
	// SetupExistingParent: a parent with a PIN exists (made on the host, or
	// every screen was removed), so the person types that parent's PIN.
	SetupExistingParent SetupMode = "existing"
)

// Why a setup did not go through.
var (
	// ErrSetupNotFound is every wrong code alike: unknown, lapsed, dead from
	// guesses, none issued, and a device already there.
	ErrSetupNotFound = errors.New("auth: that setup code does not work")
	// ErrSetupWrongPIN is a PIN that is no parent's, when the household has
	// one already.
	ErrSetupWrongPIN = errors.New("auth: wrong PIN")
	// ErrSetupName is a first parent with no name.
	ErrSetupName = errors.New("auth: a parent needs a name")
	// ErrSetupColorTaken is a first parent's color someone already has.
	ErrSetupColorTaken = errors.New("auth: someone already has that color")
	// ErrSetupZone is a timezone that is not an IANA zone name.
	ErrSetupZone = errors.New("auth: that is not a timezone")
	// ErrSetupDeviceName is a screen with no name.
	ErrSetupDeviceName = errors.New("auth: a screen needs a name")
	// ErrSetupPersonTaken and ErrSetupDeviceTaken are a name someone or some
	// screen already has.
	ErrSetupPersonTaken = errors.New("auth: someone already has that name")
	// ErrSetupDeviceTaken is a screen name another screen has.
	ErrSetupDeviceTaken = errors.New("auth: another screen already has that name")
)

// setupState is the one live setup code and the guess counts. Everything in
// it is guarded by mu.
type setupState struct {
	mu sync.Mutex
	// hash is the SHA-256 of the live code. Zero when none was issued.
	hash    [sha256.Size]byte
	issued  bool
	expires time.Time
	// dead is a code that took SetupCodeTries wrong guesses: it stays dead
	// until it lapses and a fresh one is issued.
	dead  bool
	wrong int
	// wrongPINs counts PINs tried against the live code, reserved before the
	// PIN is looked at so that guesses made at once cannot all slip under the
	// cap.
	wrongPINs int
	// dummy is compared against when there is no live code, so how long an
	// answer takes does not say whether one exists.
	dummy [sha256.Size]byte
	addrs map[netip.Addr]*addrWindow
}

type addrWindow struct {
	failures int
	start    time.Time
}

func newSetupState() *setupState {
	st := &setupState{addrs: map[netip.Addr]*addrWindow{}}
	// A failure here would leave a zero dummy, which no typed code hashes to.
	_, _ = rand.Read(st.dummy[:])
	return st
}

// setupKey is what an address counts as: itself for IPv4, its /64 for IPv6,
// since one client with a /64 has every address in it.
func setupKey(a netip.Addr) netip.Addr {
	a = a.Unmap()
	if a.Is6() {
		if p, err := a.Prefix(64); err == nil {
			return p.Addr()
		}
	}
	return a
}

func (st *setupState) live(now time.Time) bool {
	return st.issued && !st.dead && now.Before(st.expires)
}

// forget drops the code and its count.
func (st *setupState) forget() {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.issued, st.dead, st.wrong, st.wrongPINs = false, false, 0, 0
	st.hash = [sha256.Size]byte{}
}

// issue makes a new code when there is none still waiting. A code that is
// live, or dead from guesses but not yet lapsed, is left alone. The plain
// code is returned to the caller to print and is held nowhere.
func (st *setupState) issue(now time.Time) (code string, until time.Time, ok bool, err error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.issued && now.Before(st.expires) {
		return "", time.Time{}, false, nil
	}
	raw, err := newCode(setupCodeLen)
	if err != nil {
		return "", time.Time{}, false, err
	}
	st.hash = sha256.Sum256([]byte(raw))
	st.issued, st.dead, st.wrong, st.wrongPINs = true, false, 0, 0
	st.expires = now.Add(SetupCodeLife)
	return raw, st.expires, true, nil
}

// try checks a typed code for an address. A *ClaimLimitError when the address
// has used up its wrong guesses. A wrong code is counted against the address
// and, when there is a live code, against the code, which dies at
// SetupCodeTries. It does not spend a right one.
func (st *setupState) try(now time.Time, addr netip.Addr, typed string) (bool, *ClaimLimitError) {
	st.mu.Lock()
	defer st.mu.Unlock()
	key := setupKey(addr)
	if w := st.window(now, key); w != nil && w.failures >= SetupAddressTries {
		return false, &ClaimLimitError{RetryAfter: max(w.start.Add(SetupAddressWindow).Sub(now), time.Second)}
	}
	want := st.dummy
	if st.live(now) {
		want = st.hash
	}
	got := sha256.Sum256([]byte(NormalizeClaimCode(typed)))
	right := subtle.ConstantTimeCompare(got[:], want[:]) == 1 && st.live(now)
	if !right {
		st.count(now, key, true)
	}
	return right, nil
}

// fail counts one more wrong try for an address, with no bearing on the code.
func (st *setupState) fail(now time.Time, addr netip.Addr) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.count(now, setupKey(addr), false)
}

// reservePIN counts a PIN try before the PIN is looked at, against the
// address and the live code. False when the code is not live or this try is
// past the cap: the code is then dead. refundPIN gives the try back when the
// PIN turns out right; failPIN settles a wrong one.
func (st *setupState) reservePIN(now time.Time, addr netip.Addr) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	key := setupKey(addr)
	if !st.live(now) {
		st.count(now, key, false)
		return false
	}
	st.wrongPINs++
	st.count(now, key, false)
	if st.wrongPINs > SetupPINTries {
		st.dead = true
		return false
	}
	return true
}

// refundPIN takes back a reserved try whose PIN was right.
func (st *setupState) refundPIN(now time.Time, addr netip.Addr) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.wrongPINs = max(st.wrongPINs-1, 0)
	if w := st.window(now, setupKey(addr)); w != nil {
		w.failures = max(w.failures-1, 0)
	}
}

// failPIN settles a reserved try as wrong: the code dies at SetupPINTries.
func (st *setupState) failPIN() {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.wrongPINs >= SetupPINTries {
		st.dead = true
	}
}

// spend ends the live code: it worked once.
func (st *setupState) spend() {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.hash = [sha256.Size]byte{}
	st.issued, st.dead, st.wrong, st.wrongPINs = false, false, 0, 0
}

// window returns the address's current window, nil when it has none or it ran
// out.
func (st *setupState) window(now time.Time, key netip.Addr) *addrWindow {
	w := st.addrs[key]
	if w == nil || !now.Before(w.start.Add(SetupAddressWindow)) {
		return nil
	}
	return w
}

// count records a wrong try. onCode is whether it was a wrong code, which
// also counts against the live code.
func (st *setupState) count(now time.Time, key netip.Addr, onCode bool) {
	w := st.window(now, key)
	if w == nil {
		if len(st.addrs) >= setupAddressMax {
			st.makeRoom(now)
		}
		w = &addrWindow{start: now}
		st.addrs[key] = w
	}
	w.failures++
	if onCode && st.issued && !st.dead && now.Before(st.expires) {
		st.wrong++
		if st.wrong >= SetupCodeTries {
			st.dead = true
		}
	}
}

// makeRoom drops windows that ran out and, if the table is still full, the
// oldest one.
func (st *setupState) makeRoom(now time.Time) {
	var oldest netip.Addr
	var oldestStart time.Time
	for k, w := range st.addrs {
		if !now.Before(w.start.Add(SetupAddressWindow)) {
			delete(st.addrs, k)
			continue
		}
		if oldestStart.IsZero() || w.start.Before(oldestStart) {
			oldest, oldestStart = k, w.start
		}
	}
	if len(st.addrs) >= setupAddressMax {
		delete(st.addrs, oldest)
	}
}

// SetupTick is what runs at start and then every SetupEvery. With no live
// device it makes a setup code, when none is waiting, and writes one line to
// out; with a device it forgets any code it held. The line is not logged: out
// is the process's stderr, so in a container it is the boot log and on a host
// it is the terminal, and no log handler, request log or error carries it.
func (s *Service) SetupTick(ctx context.Context, out io.Writer) error {
	n, err := s.db.DevicesLive(ctx)
	if err != nil {
		return fmt.Errorf("auth: setup check: %w", err)
	}
	if n > 0 {
		s.setup.forget()
		return nil
	}
	code, until, ok, err := s.setup.issue(s.clk.Now())
	if err != nil || !ok {
		return err
	}
	loc := time.UTC
	if settings, err := s.db.SettingsGet(ctx); err == nil {
		loc = settings.Location()
	}
	where := "Open the dashboard in a browser"
	if u := s.PublicURL(); u != "" {
		where = "Open " + u
	}
	if _, err := fmt.Fprintf(out, "Setup code: %s. Works once, until %s. %s and choose \"First time?\".\n",
		FormatSetupCode(code), dates.ClockTime(until.In(loc)), where); err != nil {
		return fmt.Errorf("auth: print setup code: %w", err)
	}
	return nil
}

// SetupJob runs SetupTick on a timer. Run once at start, it is the boot
// print.
func SetupJob(s *Service, out io.Writer) worker.Job {
	return worker.Job{
		Name:  SetupJobName,
		Every: SetupEvery,
		Run:   func(ctx context.Context) error { return s.SetupTick(ctx, out) },
	}
}

// FormatSetupCode shows a code as three groups of four: K7QM-3XPD-HR4T.
func FormatSetupCode(code string) string { return code[:4] + "-" + code[4:8] + "-" + code[8:] }

// SetupCheck says which form a right code opens, without spending it. A wrong
// code is ErrSetupNotFound, whatever way it is wrong, and a *ClaimLimitError
// once the address has sent too many.
func (s *Service) SetupCheck(ctx context.Context, addr netip.Addr, code string) (SetupMode, error) {
	if err := s.setupGate(ctx, addr, code); err != nil {
		return "", err
	}
	var has bool
	err := s.db.InTx(ctx, func(tx store.Tx) error {
		var err error
		has, err = s.db.ParentWithPinTx(ctx, tx)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("auth: setup check: %w", err)
	}
	if has {
		return SetupExistingParent, nil
	}
	return SetupNewParent, nil
}

// setupGate is the check every setup route starts with: the address has tries
// left, the code is right, and still no device exists.
func (s *Service) setupGate(ctx context.Context, addr netip.Addr, code string) error {
	now := s.clk.Now()
	ok, limit := s.setup.try(now, addr, code)
	if limit != nil {
		return limit
	}
	if !ok {
		return ErrSetupNotFound
	}
	n, err := s.db.DevicesLive(ctx)
	if err != nil {
		return fmt.Errorf("auth: setup check: %w", err)
	}
	if n > 0 {
		s.setup.forget()
		s.setup.fail(now, addr)
		return ErrSetupNotFound
	}
	return nil
}

// SetupInput is what finishing setup takes.
type SetupInput struct {
	Code string
	// Name is the first parent's name, used only when no parent has a PIN.
	Name string
	// Color is the new parent's color; empty takes the next default. Used only
	// when no parent has a PIN.
	Color string
	// Timezone is the household's zone; empty keeps the default. Used only
	// when no parent has a PIN.
	Timezone string
	// HouseholdName is the household's name, already cleaned by the caller;
	// empty leaves it unset. Used only when no parent has a PIN.
	HouseholdName string
	// PIN is the new parent's PIN, or an existing parent's.
	PIN string
	// DeviceName and DeviceKind describe this browser.
	DeviceName, DeviceKind string
}

// SetupResult is the screen and parent that setup made or found.
type SetupResult struct {
	Device store.Device
	Person store.Person
	// DeviceToken and PinToken go in cookies and nowhere else.
	DeviceToken, PinToken string
	Session               store.PinSession
}

// SetupFinish spends the code: this browser becomes a device and a parent
// signs in on it. With no parent that has a PIN, the first one is made from
// Name and PIN; otherwise PIN must be a parent's. The code is checked before
// anything else. Everything is one transaction under the device lock, which
// re-checks that no device exists, so of two redeems at once one wins, and a
// code printed before a device was added is refused after.
func (s *Service) SetupFinish(ctx context.Context, addr netip.Addr, in SetupInput) (SetupResult, error) {
	if err := s.setupGate(ctx, addr, in.Code); err != nil {
		return SetupResult{}, err
	}
	if strings.TrimSpace(in.DeviceName) == "" {
		return SetupResult{}, ErrSetupDeviceName
	}
	mode, err := s.SetupModeNow(ctx)
	if err != nil {
		return SetupResult{}, err
	}

	var (
		existing *store.Person
		hash     string
	)
	switch mode {
	case SetupExistingParent:
		now := s.clk.Now()
		if !s.setup.reservePIN(now, addr) {
			return SetupResult{}, ErrSetupNotFound
		}
		if s.beforeHash != nil {
			s.beforeHash(0)
		}
		whose, err := s.whose(ctx, in.PIN)
		if err != nil {
			return SetupResult{}, fmt.Errorf("auth: setup: %w", err)
		}
		if whose == nil || whose.Role != RoleParent {
			// The mode was read after the gate looked for a screen. A setup
			// that finished in between made the parent whose existence put
			// this redeem in this mode: its PIN is then no one's here, and
			// the answer is the one every late redeem gets, not a wrong PIN.
			n, err := s.db.DevicesLive(ctx)
			if err != nil {
				return SetupResult{}, fmt.Errorf("auth: setup check: %w", err)
			}
			if n > 0 {
				s.setup.forget()
				s.setup.fail(s.clk.Now(), addr)
				return SetupResult{}, ErrSetupNotFound
			}
			s.setup.failPIN()
			return SetupResult{}, ErrSetupWrongPIN
		}
		s.setup.refundPIN(now, addr)
		existing = whose
	default:
		if strings.TrimSpace(in.Name) == "" {
			return SetupResult{}, ErrSetupName
		}
		if in.Timezone != "" && !dates.ValidZone(in.Timezone) {
			return SetupResult{}, ErrSetupZone
		}
		if !ValidPIN(in.PIN) {
			return SetupResult{}, ErrInvalidPIN
		}
		if s.beforeHash != nil {
			s.beforeHash(0)
		}
		// Whether a screen is there comes before whether the PIN is taken, so
		// the order of the answers says nothing about the PIN: a redeem beaten
		// to the screen is a 404 whatever it typed.
		if n, err := s.db.DevicesLive(ctx); err != nil {
			return SetupResult{}, fmt.Errorf("auth: setup check: %w", err)
		} else if n > 0 {
			s.setup.forget()
			s.setup.fail(s.clk.Now(), addr)
			return SetupResult{}, ErrSetupNotFound
		}
		if err := s.pinFree(ctx, 0, in.PIN); err != nil {
			return SetupResult{}, err
		}
		if hash, err = HashPIN(in.PIN, s.cfg.Params); err != nil {
			return SetupResult{}, err
		}
	}

	deviceToken, err := NewDeviceToken()
	if err != nil {
		return SetupResult{}, err
	}
	count, err := s.db.PeopleCount(ctx)
	if err != nil {
		return SetupResult{}, fmt.Errorf("auth: setup: %w", err)
	}

	var (
		out  SetupResult
		gone bool
	)
	err = s.db.InTx(ctx, func(tx store.Tx) error {
		if err := s.db.DeviceLockTx(ctx, tx); err != nil {
			return err
		}
		n, err := s.db.DevicesLiveTx(ctx, tx)
		if err != nil {
			return err
		}
		has, err := s.db.ParentWithPinTx(ctx, tx)
		if err != nil {
			return err
		}
		if n > 0 || has != (mode == SetupExistingParent) {
			gone = true
			return nil
		}
		if mode == SetupNewParent {
			// The PIN was checked free before the hash ran; check again with
			// the lock that orders PIN changes held, and only once the screen
			// and the mode are known to be as they were (gone is answered
			// first).
			if err := s.db.PinSetLockTx(ctx, tx); err != nil {
				return err
			}
			if err := s.pinFreeTx(ctx, tx, 0, in.PIN); err != nil {
				return err
			}
		}
		person, ok, err := s.setupParentTx(ctx, tx, existing, in.Name, in.Color, hash, count)
		if err != nil {
			return err
		}
		if !ok {
			gone = true
			return nil
		}
		out.Person = person
		if existing == nil && in.Timezone != "" {
			if err := s.db.SettingsSetTimezoneTx(ctx, tx, in.Timezone); err != nil {
				return err
			}
		}
		if existing == nil {
			step := store.OnboardingHousehold
			if in.HouseholdName != "" {
				step = store.OnboardingFamily
			}
			if err := s.db.SettingsSetupTx(ctx, tx, in.HouseholdName, step); err != nil {
				return err
			}
		}
		out.Device, err = s.db.DeviceCreateTx(ctx, tx, store.DeviceParams{
			Name: strings.TrimSpace(in.DeviceName), Kind: in.DeviceKind, LayoutMode: "auto", ColorScheme: "auto",
			TokenHash: HashToken(deviceToken),
		})
		if errors.Is(err, store.ErrConflict) {
			return ErrSetupDeviceTaken
		}
		if err != nil {
			return err
		}
		out.PinToken, out.Session, err = s.openPinSessionTx(ctx, tx, out.Device.ID, person.ID, person.Role)
		return err
	})
	if gone {
		s.setup.forget()
		s.setup.fail(s.clk.Now(), addr)
		return SetupResult{}, ErrSetupNotFound
	}
	if err != nil {
		if errors.Is(err, ErrSetupDeviceTaken) || errors.Is(err, ErrSetupPersonTaken) {
			return SetupResult{}, err
		}
		return SetupResult{}, fmt.Errorf("auth: setup: %w", err)
	}
	s.setup.spend()
	out.DeviceToken = deviceToken
	return out, nil
}

// SetupModeNow is whether a parent who can sign in exists.
func (s *Service) SetupModeNow(ctx context.Context) (SetupMode, error) {
	var has bool
	err := s.db.InTx(ctx, func(tx store.Tx) error {
		var err error
		has, err = s.db.ParentWithPinTx(ctx, tx)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("auth: setup: %w", err)
	}
	if has {
		return SetupExistingParent, nil
	}
	return SetupNewParent, nil
}

// setupParentTx is the parent setup signs in: the existing one, read again
// with the row held (false when they stopped being a parent with a PIN since
// the PIN was matched), or a new one.
func (s *Service) setupParentTx(
	ctx context.Context, tx store.Tx, existing *store.Person, name, color, pinHash string, count int,
) (store.Person, bool, error) {
	if existing != nil {
		p, err := s.db.PersonGetForUpdateTx(ctx, tx, existing.ID)
		if err != nil {
			return store.Person{}, false, err
		}
		return p, p.Active && p.Role == RoleParent && p.PinHash != nil, nil
	}
	params := newParentParams(name, count)
	if color != "" {
		params.Color = color
	}
	p, err := s.db.PersonCreateTx(ctx, tx, params)
	if errors.Is(err, store.ErrColorTaken) {
		return store.Person{}, false, ErrSetupColorTaken
	}
	if errors.Is(err, store.ErrConflict) {
		return store.Person{}, false, ErrSetupPersonTaken
	}
	if err != nil {
		return store.Person{}, false, err
	}
	if err := s.db.PersonSetPinHashTx(ctx, tx, p.ID, &pinHash); err != nil {
		return store.Person{}, false, err
	}
	p.PinHash = &pinHash
	return p, true, nil
}

// newParentParams is a parent with the defaults the host command gives: the
// initial and the color are changed in Admin.
func newParentParams(name string, count int) store.PersonParams {
	name = strings.TrimSpace(name)
	first, _ := utf8.DecodeRuneInString(name)
	return store.PersonParams{
		Name:      name,
		Initial:   string(unicode.ToUpper(first)),
		Color:     defaultColors[count%len(defaultColors)],
		Role:      RoleParent,
		SortOrder: count,
		Active:    true,
	}
}
