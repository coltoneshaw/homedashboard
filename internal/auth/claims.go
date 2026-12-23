package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The claim rules. A screen that is not enrolled asks for a code; a parent
// types it; the screen finishes with the secret only it holds.
const (
	// ClaimCodeLife is how long a code waits to be claimed.
	ClaimCodeLife = 10 * time.Minute
	// ClaimFinishLife is the least a claimed screen has left to finish.
	ClaimFinishLife = 2 * time.Minute
	// ClaimPollSeconds is how often a waiting screen asks.
	ClaimPollSeconds = 3
	// ClaimQuiet is how long a waiting screen may go without asking about its
	// claim (it asks every ClaimPollSeconds) before its code stops counting
	// toward the caps and stops working. A browser that closed frees its slot.
	ClaimQuiet = 90 * time.Second
	// ClaimsPerAddress and ClaimsInHouse cap the live unclaimed codes: six
	// screens behind one router, fifty in the house.
	ClaimsPerAddress = 6
	ClaimsInHouse    = 50
	// ClaimTries wrong codes a parent may type in ClaimWindow.
	ClaimTries  = 5
	ClaimWindow = 15 * time.Minute

	claimCodeLen    = 8
	claimDrawTries  = 3
	claimSecretPref = "hdc_"
	// codeAlphabet is 30 signs: no 0, O, 1, I, L or U, which are mixed up
	// when read off a screen.
	codeAlphabet = "23456789ABCDEFGHJKMNPQRSTVWXYZ"
)

// ClaimCookieName holds the secret of a claim.
const ClaimCookieName = "hd_claim"

// ClaimCookiePath is the only path the secret is sent to.
const ClaimCookiePath = "/api/v1/session/claim"

// Why a claim did not go through. ErrClaimNotFound is every wrong code alike:
// unknown, lapsed, already claimed and malformed.
var (
	// ErrClaimNotFound is a code that does not work.
	ErrClaimNotFound = errors.New("auth: that claim code does not work")
)

// ClaimLimitError is a refusal that says when to try again: too many codes asked
// for, or too many wrong ones typed.
type ClaimLimitError struct {
	RetryAfter time.Duration
	// Asking is true for too many codes asked for, false for a parent's wrong
	// codes.
	Asking bool
}

// Error is the sentence for the screen.
func (e *ClaimLimitError) Error() string {
	if e.Asking {
		return "Too many codes. Try again in a few minutes."
	}
	return "Too many wrong codes. Try again in a few minutes."
}

// NormalizeClaimCode is what was typed, without spaces and dashes, upper
// case.
func NormalizeClaimCode(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if r != ' ' && r != '-' && r != '\t' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// FormatClaimCode shows a code as two groups of four: K7QM-3XPD.
func FormatClaimCode(code string) string { return code[:4] + "-" + code[4:] }

// newClaimCode draws a code with no bias: bytes past the last whole multiple
// of the alphabet are thrown away.
func newClaimCode() (string, error) { return newCode(claimCodeLen) }

// newCode draws n signs of the alphabet with no bias.
func newCode(n int) (string, error) {
	const limit = 256 - 256%len(codeAlphabet)
	out := make([]byte, 0, n)
	buf := make([]byte, 16)
	for len(out) < n {
		if _, err := rand.Read(buf); err != nil {
			return "", fmt.Errorf("auth: new claim code: %w", err)
		}
		for _, b := range buf {
			if int(b) < limit && len(out) < n {
				out = append(out, codeAlphabet[int(b)%len(codeAlphabet)])
			}
		}
	}
	return string(out), nil
}

// Claim is what a screen is given when it asks for a code.
type Claim struct {
	// Code is shown once, formatted for reading. Secret goes in the cookie
	// and nowhere else.
	Code, Secret string
	ExpiresAt    time.Time
}

// ClaimStart gives a browser with no device a code and a secret. The
// unclaimed claim it already held (secret) is replaced, so a reload does not
// use up its address's allowance. A *ClaimLimitError when the address or the house
// holds too many live codes.
func (s *Service) ClaimStart(ctx context.Context, address netip.Addr, askedWith, heldSecret string) (Claim, error) {
	secret, err := newToken(claimSecretPref)
	if err != nil {
		return Claim{}, err
	}
	held := ""
	if heldSecret != "" {
		held = HashToken(heldSecret)
	}
	for range claimDrawTries {
		code, err := newClaimCode()
		if err != nil {
			return Claim{}, err
		}
		var (
			row  store.DeviceClaim
			full *store.ClaimFull
		)
		err = s.db.InTx(ctx, func(tx store.Tx) error {
			var err error
			row, full, err = s.db.DeviceClaimAddTx(ctx, tx, store.DeviceClaimParams{
				CodeHash: HashToken(code), SecretHash: HashToken(secret), AskedFrom: address, AskedWith: askedWith,
				ExpiresAt: s.clk.Now().Add(ClaimCodeLife),
			}, held, store.ClaimCaps{PerAddress: ClaimsPerAddress, House: ClaimsInHouse, Quiet: ClaimQuiet})
			return err
		})
		if errors.Is(err, store.ErrNotFound) {
			continue // the code collided with a stored one: draw again
		}
		if err != nil {
			return Claim{}, fmt.Errorf("auth: start claim: %w", err)
		}
		if full != nil {
			return Claim{}, &ClaimLimitError{RetryAfter: max(full.RetryAt.Sub(s.clk.Now()), time.Second), Asking: true}
		}
		return Claim{Code: FormatClaimCode(code), Secret: secret, ExpiresAt: row.ExpiresAt}, nil
	}
	return Claim{}, errors.New("auth: start claim: no free code after several draws")
}

// ClaimState is where a screen's claim stands.
type ClaimState string

// The states a poll can answer. Gone is every way of not being there.
const (
	ClaimWaiting ClaimState = "waiting"
	ClaimClaimed ClaimState = "claimed"
	ClaimGone    ClaimState = "gone"
)

// ClaimPoll says where the claim the secret holds stands, and until when. A
// secret that is empty, unknown, lapsed or finished is ClaimGone.
func (s *Service) ClaimPoll(ctx context.Context, secret string) (ClaimState, time.Time, error) {
	if secret == "" {
		return ClaimGone, time.Time{}, nil
	}
	c, err := s.db.DeviceClaimBySecretHash(ctx, HashToken(secret))
	if errors.Is(err, store.ErrNotFound) {
		return ClaimGone, time.Time{}, nil
	}
	if err != nil {
		return "", time.Time{}, fmt.Errorf("auth: poll claim: %w", err)
	}
	if c.FinishedAt != nil || !s.clk.Now().Before(c.ExpiresAt) {
		return ClaimGone, time.Time{}, nil
	}
	if c.ClaimedAt != nil {
		return ClaimClaimed, c.ExpiresAt, nil
	}
	// A screen that asks again keeps its code, the same one, even after it went
	// quiet (a phone that slept): it takes its own slot back when the address
	// and the house have room, and is otherwise gone, as a new ask would be
	// refused.
	var full *store.ClaimFull
	err = s.db.InTx(ctx, func(tx store.Tx) error {
		var err error
		full, err = s.db.DeviceClaimRevive(ctx, tx, HashToken(secret), store.ClaimCaps{
			PerAddress: ClaimsPerAddress, House: ClaimsInHouse, Quiet: ClaimQuiet,
		})
		return err
	})
	if errors.Is(err, store.ErrNotFound) || full != nil {
		return ClaimGone, time.Time{}, nil
	}
	if err != nil {
		return "", time.Time{}, fmt.Errorf("auth: poll claim: %w", err)
	}
	return ClaimWaiting, c.ExpiresAt, nil
}

// ClaimFinish gives the claimed device a new token, returned here, and spends
// the claim. store.ErrNotFound for every failure alike.
func (s *Service) ClaimFinish(ctx context.Context, secret string) (store.Device, string, error) {
	if secret == "" {
		return store.Device{}, "", fmt.Errorf("auth: finish claim: %w", store.ErrNotFound)
	}
	token, err := NewDeviceToken()
	if err != nil {
		return store.Device{}, "", err
	}
	d, err := s.db.DeviceClaimFinish(ctx, HashToken(secret), HashToken(token))
	if err != nil {
		return store.Device{}, "", err
	}
	return d, token, nil
}

// ClaimPreview is what a parent sees of a screen before claiming it.
type ClaimPreview struct {
	Browser   string
	AskedAt   time.Time
	ExpiresAt time.Time
	// SameNetwork is true when the screen asked from the parent's network.
	SameNetwork bool
}

// ClaimCheck shows what a code names, without spending it. A wrong code
// counts against the parent; ErrClaimNotFound for every kind, a *ClaimLimitError
// once there have been too many.
func (s *Service) ClaimCheck(ctx context.Context, parentID int64, from netip.Addr, code string) (ClaimPreview, error) {
	var out ClaimPreview
	err := s.claimAttempt(ctx, parentID, code, false, func(tx store.Tx, c store.DeviceClaim) error {
		out = ClaimPreview{
			Browser: c.AskedWith, AskedAt: c.CreatedAt, ExpiresAt: c.ExpiresAt, SameNetwork: SameNetwork(c.AskedFrom, from),
		}
		return nil
	})
	return out, err
}

// ClaimDevice makes the device for a code and marks the claim claimed, in one
// transaction. The device has a token nobody holds until the screen finishes.
// Of two parents typing one code, one gets the device and the other
// ErrClaimNotFound. A name another screen has is store.ErrConflict.
func (s *Service) ClaimDevice(ctx context.Context, parentID int64, from netip.Addr, code string, p store.DeviceParams) (store.Device, ClaimPreview, error) {
	hidden, err := NewDeviceToken()
	if err != nil {
		return store.Device{}, ClaimPreview{}, err
	}
	if p.LayoutMode == "" {
		p.LayoutMode = "auto"
	}
	if p.ColorScheme == "" {
		p.ColorScheme = "auto"
	}
	p.TokenHash = HashToken(hidden)
	var (
		device  store.Device
		preview ClaimPreview
	)
	err = s.claimAttempt(ctx, parentID, code, true, func(tx store.Tx, c store.DeviceClaim) error {
		preview = ClaimPreview{
			Browser: c.AskedWith, AskedAt: c.CreatedAt, ExpiresAt: c.ExpiresAt, SameNetwork: SameNetwork(c.AskedFrom, from),
		}
		var err error
		device, err = s.db.DeviceCreateTx(ctx, tx, p)
		if err != nil {
			return err
		}
		return s.db.DeviceClaimMarkTx(ctx, tx, c.ID, parentID, device.ID, s.clk.Now().Add(ClaimFinishLife))
	})
	return device, preview, err
}

// claimAttempt is the one way a parent's code is looked up. In one
// transaction it holds the parent's count of wrong codes, refuses when it is
// full, looks the code up (locking its row when it will be used), and either
// counts a wrong code, which is kept even though the answer is an error, or
// clears the count and runs use. A failure inside use rolls it all back.
func (s *Service) claimAttempt(
	ctx context.Context, parentID int64, code string, lock bool, use func(tx store.Tx, c store.DeviceClaim) error,
) error {
	var limit *ClaimLimitError
	wrong := false
	err := s.db.InTx(ctx, func(tx store.Tx) error {
		th, err := s.db.ClaimThrottleLockTx(ctx, tx, parentID, ClaimWindow)
		if err != nil {
			return err
		}
		if th.Failures >= ClaimTries {
			limit = &ClaimLimitError{RetryAfter: max(th.WindowStart.Add(ClaimWindow).Sub(s.clk.Now()), time.Second)}
			return nil
		}
		c, err := s.db.DeviceClaimOpenByCodeTx(ctx, tx, HashToken(NormalizeClaimCode(code)), ClaimQuiet, lock)
		if errors.Is(err, store.ErrNotFound) {
			wrong = true
			th.Failures++
			return s.db.ClaimThrottleSaveTx(ctx, tx, th)
		}
		if err != nil {
			return err
		}
		if err := use(tx, c); err != nil {
			return err
		}
		th.Failures = 0
		return s.db.ClaimThrottleSaveTx(ctx, tx, th)
	})
	switch {
	case err != nil:
		return fmt.Errorf("auth: claim: %w", err)
	case limit != nil:
		return limit
	case wrong:
		return ErrClaimNotFound
	}
	return nil
}

// lanBlocks are the private IPv4 ranges (RFC 1918). Two addresses in the
// same one are on the same LAN as far as a claim can tell: behind a proxy or
// a router with several subnets, a laptop and a phone are rarely in one /24.
var lanBlocks = []netip.Prefix{
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.168.0.0/16"),
}

// SameNetwork reports whether two addresses are on one network. IPv4: the
// same /24, or both inside the same private block (10/8, 172.16/12,
// 192.168/16). IPv6: the same /64. Never across the two families, and never
// for an address that is not valid.
func SameNetwork(a, b netip.Addr) bool {
	a, b = a.Unmap(), b.Unmap()
	if !a.IsValid() || !b.IsValid() || a.Is4() != b.Is4() {
		return false
	}
	bits := 64
	if a.Is4() {
		for _, block := range lanBlocks {
			if block.Contains(a) && block.Contains(b) {
				return true
			}
		}
		bits = 24
	}
	pa, errA := a.Prefix(bits)
	pb, errB := b.Prefix(bits)
	return errA == nil && errB == nil && pa == pb
}

// ClaimCookie is the cookie that carries a claim's secret. It goes only to
// the claim routes, never to script, and never across sites.
func (s *Service) ClaimCookie(secret string, left time.Duration) *http.Cookie {
	return &http.Cookie{ //nolint:gosec // G124: Secure is COOKIE_SECURE, as for DeviceCookie; HttpOnly and SameSite are set
		Name:     ClaimCookieName,
		Value:    secret,
		Path:     ClaimCookiePath,
		MaxAge:   max(int(left.Seconds()), 1),
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteStrictMode,
	}
}

// ClearClaimCookie removes the secret from the browser.
func (s *Service) ClearClaimCookie() *http.Cookie {
	c := s.ClaimCookie("", time.Second) //nolint:gosec // G124: the attributes are ClaimCookie's
	c.MaxAge = -1
	return c
}
