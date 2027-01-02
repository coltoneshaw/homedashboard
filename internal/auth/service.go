package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync/atomic"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The cookies a browser carries.
const (
	// DeviceCookieName holds the device token.
	DeviceCookieName = "hd_device"
	// PinCookieName holds the PIN session token, alongside the device token.
	PinCookieName = "hd_pin"
)

// ParentPinMaxAge is how long a parent's PIN session lasts at most, however
// busy they are; anyone else's takes Config.PinMaxAge. Idle, the same for
// everyone (Config.PinIdleTimeout), is what ends a session left alone.
const ParentPinMaxAge = 2 * time.Hour

const (
	// deviceCookieAge is how long an enrolled browser stays enrolled without
	// being opened. Browsers cap a cookie's life at 400 days; GET /session
	// refreshes it.
	deviceCookieAge = 400 * 24 * time.Hour
	// touchEvery bounds how often a request moves a last-seen time: often
	// enough for the idle rule, rarely enough that polling is not a write
	// per request.
	touchEvery = 30 * time.Second
)

// Config is how the server is told to authenticate.
type Config struct {
	// CookieSecure marks cookies Secure; set it when the app is served over
	// HTTPS.
	CookieSecure bool
	// PublicURL is the address people reach the app at, used in enroll links.
	PublicURL string

	// SSOEnabled turns on the sign-in proxy's headers. They are honored only
	// from TrustedProxies and only with the proxy secret: the wall and the
	// phones come through the same proxy, so the address alone proves
	// nothing.
	SSOEnabled      bool
	TrustedProxies  []netip.Prefix
	SSOProxySecret  string
	SSOSecretHeader string
	SSOUserHeader   string
	SSOGroupsHeader string
	SSOParentGroup  string

	// PinIdleTimeout ends a PIN session nobody has touched.
	PinIdleTimeout time.Duration
	// PinMaxAge ends a kid's PIN session whatever happens. A parent's is
	// ParentPinMaxAge.
	PinMaxAge time.Duration

	// Params are the argon2id settings for new PINs. Tests use tiny ones.
	Params Params
}

// Service resolves requests to principals and manages the credentials behind
// them.
type Service struct {
	db  *store.DB
	clk clock.Clock
	log *slog.Logger
	cfg Config
	// setupTicked is whether this copy has run the setup tick yet.
	setupTicked atomic.Bool
	// forwardIgnored is set the first time a peer outside TrustedProxies
	// sends X-Forwarded-For, so that is said once in the log, not per request.
	forwardIgnored atomic.Bool
	// gate queues PIN guesses per device in this copy (holdGuess).
	gate *pinGate

	// beforeHash is a test seam: when set, startPIN calls it with the device
	// just before it hashes a guess (SetupFinish calls it with 0). Nil in the product; only export_test.go
	// sets it.
	beforeHash func(deviceID int64)
	// afterScreenCheck is a test seam: SetupFinish's new-parent path calls it
	// between its look for a screen and its look at the PIN. Nil in the product.
	afterScreenCheck func()
	// guessLockFails is a test seam: when set and it returns an error, the
	// PIN guess lock cannot be taken. Nil in the product.
	guessLockFails func() error
	// afterHash is the seam on the other side: called with the device once
	// the PIN has been matched, before the result is recorded. Tests only.
	afterHash func(deviceID int64)
	// onDayFull is told when a device fills its long window (OnPinDayFull).
	onDayFull func(ctx context.Context, deviceID int64, misses int)
}

// New builds a Service. Zero values in cfg get the defaults.
func New(db *store.DB, clk clock.Clock, log *slog.Logger, cfg Config) *Service {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	if cfg.PinIdleTimeout <= 0 {
		cfg.PinIdleTimeout = 5 * time.Minute
	}
	if cfg.PinMaxAge <= 0 {
		cfg.PinMaxAge = 30 * time.Minute
	}
	if cfg.Params == (Params{}) {
		cfg.Params = DefaultParams
	}
	return &Service{db: db, clk: clk, log: log, cfg: cfg, gate: newPinGate()}
}

// PinIdleTimeout is how long a PIN session lasts without input.
func (s *Service) PinIdleTimeout() time.Duration { return s.cfg.PinIdleTimeout }

// MaxAgeFor is how long a PIN session of someone with that role lasts at
// most: ParentPinMaxAge for a parent, the configured time for anyone else.
func (s *Service) MaxAgeFor(role string) time.Duration {
	if role == RoleParent {
		return ParentPinMaxAge
	}
	return s.cfg.PinMaxAge
}

// PublicURL is the address people reach the app at, without a trailing slash.
func (s *Service) PublicURL() string { return strings.TrimRight(s.cfg.PublicURL, "/") }

// EnrollURL is the link that enrolls a browser as a device. The enroll code
// rides in the fragment, which browsers never send to a server or write to its
// logs. It works once, for an hour (EnrollCodeLife).
func (s *Service) EnrollURL(code string) string { return s.PublicURL() + "/enroll#" + code }

// Identity is a principal and the rows it was resolved from.
type Identity struct {
	Principal Principal
	// Device is set for a device and for a PIN session on it, and for a
	// proxy sign-in on an enrolled screen: the proxy says who, and the
	// screen's lock and away mode still hold.
	Device *store.Device
	// PinSession is set for a PIN session.
	PinSession *store.PinSession
	// beneath is who was signed in at the screen when a parent's PIN covered
	// this one write without signing them in (ActAsParent).
	beneath int64
}

// SignedInAt is whose PIN session is open on the screen, and 0 when nobody's
// is. It is not always the principal: a parent's PIN typed for one write
// makes the write the parent's and leaves the screen whose it was. A write
// that belongs to the person holding the screen asks this.
func (i Identity) SignedInAt() int64 {
	if i.PinSession != nil {
		return i.PinSession.PersonID
	}
	return i.beneath
}

// Request is the part of an HTTP request that says who is asking.
type Request struct {
	// Authorization is the Authorization header.
	Authorization string
	// RemoteAddr is the peer's address, as host:port.
	RemoteAddr string
	// Header reads a request header by name.
	Header func(name string) string
	// DeviceToken and PinToken are the values of the two cookies.
	DeviceToken string
	PinToken    string
	// Active says the request proves someone is there: any write, or a read
	// the browser marked as following a tap or a key. Only such a request
	// keeps a PIN session alive; polling does not.
	Active bool
}

// ErrBadToken is returned when a bearer token is not a live service token. It
// is a 401 and never falls through to another credential.
var ErrBadToken = errors.New("auth: bad bearer token")

// Resolve works out who a request comes from. The order is: bearer token,
// then the sign-in proxy's headers, then the device cookie with a PIN session
// on top when there is a good one. A proxy sign-in on an enrolled screen keeps
// the proxy's person and role and carries the screen's Device, so the
// screen's kid lock and away mode apply to it; its PIN session is not read.
// Nobody at all is not an error: the answer is a principal of KindNone.
func (s *Service) Resolve(ctx context.Context, r Request) (Identity, error) {
	if token, ok := bearer(r.Authorization); ok {
		return s.resolveService(ctx, token)
	}
	device, err := s.deviceByCookie(ctx, r.DeviceToken)
	if err != nil {
		return Identity{}, err
	}
	id, ok, err := s.resolveSSO(ctx, r)
	if err != nil {
		return Identity{}, err
	}
	if ok {
		id.Device = device
		return id, nil
	}
	if device == nil {
		return Identity{Principal: Principal{Kind: KindNone}}, nil
	}
	return s.resolveDevice(ctx, r, *device)
}

// deviceByCookie is the enrolled device the cookie names, marked seen, and
// nil for no cookie or one that names no device.
func (s *Service) deviceByCookie(ctx context.Context, token string) (*store.Device, error) {
	if token == "" {
		return nil, nil
	}
	device, err := s.db.DeviceByTokenHash(ctx, HashToken(token))
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: resolve device: %w", err)
	}
	if s.stale(device.LastSeenAt) {
		if err := s.db.DeviceTouch(ctx, device.ID); err != nil {
			s.warnUnlessLeft(ctx, "auth: could not record a device was seen", err)
		}
	}
	return &device, nil
}

func bearer(header string) (string, bool) {
	const prefix = "bearer "
	if len(header) < len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", false
	}
	return strings.TrimSpace(header[len(prefix):]), true
}

func (s *Service) resolveService(ctx context.Context, token string) (Identity, error) {
	t, err := s.db.APITokenByHash(ctx, HashToken(token))
	if errors.Is(err, store.ErrNotFound) {
		return Identity{}, ErrBadToken
	}
	if err != nil {
		return Identity{}, fmt.Errorf("auth: resolve service token: %w", err)
	}
	if s.stale(t.LastUsedAt) {
		if err := s.db.APITokenTouch(ctx, t.ID); err != nil {
			s.warnUnlessLeft(ctx, "auth: could not record a token's use", err)
		}
	}
	return Identity{Principal: Principal{Kind: KindService, Scope: t.Scope, TokenID: t.ID}}, nil
}

// resolveSSO honors the proxy's headers only when all three hold: SSO is on,
// the peer is a trusted proxy, and the request carries the proxy secret. The
// proxy adds that secret only on the route that has passed forward-auth.
func (s *Service) resolveSSO(ctx context.Context, r Request) (Identity, bool, error) {
	if !s.cfg.SSOEnabled || r.Header == nil || !s.trusted(r.RemoteAddr) {
		return Identity{}, false, nil
	}
	secret := r.Header(s.cfg.SSOSecretHeader)
	if s.cfg.SSOProxySecret == "" ||
		subtle.ConstantTimeCompare([]byte(secret), []byte(s.cfg.SSOProxySecret)) != 1 {
		return Identity{}, false, nil
	}
	user := strings.TrimSpace(r.Header(s.cfg.SSOUserHeader))
	if user == "" {
		return Identity{}, false, nil
	}

	p := Principal{Kind: KindSSO, Role: RoleKid}
	person, err := s.db.PersonBySSOSubject(ctx, user)
	switch {
	case errors.Is(err, store.ErrNotFound):
		// Signed in, but nobody in the household is linked to that name.
	case err != nil:
		return Identity{}, false, fmt.Errorf("auth: resolve sso user: %w", err)
	default:
		p.PersonID = person.ID
		p.Role = person.Role
	}
	for group := range strings.SplitSeq(r.Header(s.cfg.SSOGroupsHeader), "|") {
		if s.cfg.SSOParentGroup != "" && strings.TrimSpace(group) == s.cfg.SSOParentGroup {
			p.Role = RoleParent
		}
	}
	return Identity{Principal: p}, true, nil
}

// ClientIP is the address a request came from: the peer's, or, behind a
// trusted proxy, the one it is forwarding for. A proxy appends the address it
// saw to X-Forwarded-For, and everything before that is whatever the client
// wrote, so the list is read from the right and the first address that is not
// a trusted proxy is the client. An entry may carry a port. Every X-Forwarded-For line counts, joined in
// order, because a proxy may add a line of its own instead of appending. A list of nothing but proxies is the
// leftmost of them; one with an entry that is not an address is the peer's.
func (s *Service) ClientIP(remoteAddr string, header func(name string) []string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	if header == nil {
		return host
	}
	if !s.trusted(remoteAddr) {
		if len(header("X-Forwarded-For")) > 0 && s.forwardIgnored.CompareAndSwap(false, true) {
			// No values: the line says a proxy may be half set up (the https
			// profile on without AUTH_TRUSTED_PROXIES), never who sent what.
			s.log.Warn("auth: X-Forwarded-For came from a peer outside AUTH_TRUSTED_PROXIES and is ignored; said once")
		}
		return host
	}
	entries := strings.Split(strings.Join(header("X-Forwarded-For"), ","), ",")
	var leftmost string
	for i := len(entries) - 1; i >= 0; i-- {
		addr, ok := forwardedAddr(entries[i])
		if !ok {
			return host
		}
		addr = addr.Unmap()
		leftmost = addr.String()
		if !s.trustedAddr(addr) {
			return leftmost
		}
	}
	if leftmost == "" {
		return host
	}
	return leftmost
}

// forwardedAddr reads one X-Forwarded-For entry: an address, optionally with
// a port ("198.51.100.1:5000", "[2001:db8::1]:5000") or in brackets alone.
func forwardedAddr(entry string) (netip.Addr, bool) {
	entry = strings.TrimSpace(entry)
	if ap, err := netip.ParseAddrPort(entry); err == nil {
		return ap.Addr(), true
	}
	if strings.HasPrefix(entry, "[") && strings.HasSuffix(entry, "]") {
		entry = entry[1 : len(entry)-1]
	}
	addr, err := netip.ParseAddr(entry)
	return addr, err == nil
}

func (s *Service) trusted(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	return s.trustedAddr(addr.Unmap())
}

func (s *Service) trustedAddr(addr netip.Addr) bool {
	for _, prefix := range s.cfg.TrustedProxies {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// Standing is who an open connection is now. A token or a proxy sign-in is
// who it was when the connection opened, even on an enrolled screen: the
// proxy says who, not the screen's PIN session. A screen is whoever is
// signed in on it at this moment, so a parent who signs out, idles out or is
// replaced by a kid stops being a parent here, and one who signs in starts.
// It reads and never touches a session, so asking keeps nobody signed in.
func (s *Service) Standing(ctx context.Context, opened Identity) (Principal, error) {
	if opened.Device == nil || (opened.Principal.Kind != KindDevice && opened.Principal.Kind != KindPIN) {
		return opened.Principal, nil
	}
	device, err := s.db.DeviceGet(ctx, opened.Device.ID)
	if errors.Is(err, store.ErrNotFound) {
		return Principal{Kind: KindNone}, nil
	}
	if err != nil {
		return Principal{}, fmt.Errorf("auth: standing device: %w", err)
	}
	now := Principal{Kind: KindDevice, DeviceID: device.ID}
	sess, err := s.db.PinSessionLatestForDevice(ctx, device.ID)
	if errors.Is(err, store.ErrNotFound) {
		return now, nil
	}
	if err != nil {
		return Principal{}, fmt.Errorf("auth: standing pin session: %w", err)
	}
	if !s.pinSessionGood(sess, device.ID, s.clk.Now()) {
		return now, nil
	}
	return Principal{Kind: KindPIN, DeviceID: device.ID, PersonID: sess.PersonID, Role: sess.PersonRole}, nil
}

func (s *Service) resolveDevice(ctx context.Context, r Request, device store.Device) (Identity, error) {
	id := Identity{Principal: Principal{Kind: KindDevice, DeviceID: device.ID}, Device: &device}

	if r.PinToken == "" {
		return id, nil
	}
	sess, err := s.db.PinSessionByTokenHash(ctx, HashToken(r.PinToken))
	if errors.Is(err, store.ErrNotFound) {
		return id, nil
	}
	if err != nil {
		return Identity{}, fmt.Errorf("auth: resolve pin session: %w", err)
	}
	now := s.clk.Now()
	if !s.pinSessionGood(sess, device.ID, now) {
		return id, nil
	}
	if r.Active && now.Sub(sess.LastSeenAt) >= touchEvery {
		if err := s.db.PinSessionTouch(ctx, sess.ID); err != nil {
			s.warnUnlessLeft(ctx, "auth: could not keep a pin session alive", err)
		} else {
			sess.LastSeenAt = now
		}
	}
	id.Principal = Principal{Kind: KindPIN, DeviceID: device.ID, PersonID: sess.PersonID, Role: sess.PersonRole}
	id.PinSession = &sess
	return id, nil
}

// pinSessionGood is the whole rule for a PIN session: on the device it was
// started on, not ended, not past its absolute expiry, touched within the
// idle timeout, and for a person who is still active.
func (s *Service) pinSessionGood(sess store.PinSession, deviceID int64, now time.Time) bool {
	return sess.DeviceID == deviceID &&
		sess.EndedAt == nil &&
		now.Before(sess.ExpiresAt) &&
		now.Sub(sess.LastSeenAt) < s.cfg.PinIdleTimeout &&
		sess.PersonActive
}

func (s *Service) stale(last *time.Time) bool {
	return last == nil || s.clk.Now().Sub(*last) >= touchEvery
}

// DeviceCookie is the cookie that carries a device token.
//
// Secure follows COOKIE_SECURE rather than being always on: the kiosk reaches
// the app over plain HTTP on the home network, where a Secure cookie would
// never be sent back.
//
// The name has no __Host- prefix, and must not get one without a plan for the
// move from http to https: a browser sends this cookie to the same host name
// over either, so an enrolled screen stays enrolled across the switch, and a
// new name would leave every screen to enroll again.
func (s *Service) DeviceCookie(token string) *http.Cookie {
	return &http.Cookie{ //nolint:gosec // G124: Secure is COOKIE_SECURE, see above; HttpOnly and SameSite are set
		Name:     DeviceCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(deviceCookieAge.Seconds()),
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	}
}

// PinCookie is the cookie that carries a PIN session token. It has no
// lifetime of its own: it goes when the browser closes, and the server ends
// the session long before that.
func (s *Service) PinCookie(token string) *http.Cookie {
	return &http.Cookie{ //nolint:gosec // G124: Secure is COOKIE_SECURE, as for DeviceCookie; HttpOnly and SameSite are set
		Name:     PinCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteStrictMode,
	}
}

// ClearPinCookie is the cookie that removes a PIN session from the browser.
func (s *Service) ClearPinCookie() *http.Cookie {
	c := s.PinCookie("") //nolint:gosec // G124: the attributes are PinCookie's
	c.MaxAge = -1
	return c
}

// warnUnlessLeft logs a bookkeeping write that failed, unless it failed
// because the request it belongs to was canceled: a reader who navigated
// away is no fault, and the write is only a convenience.
func (s *Service) warnUnlessLeft(ctx context.Context, msg string, err error) {
	if errors.Is(ctx.Err(), context.Canceled) && errors.Is(err, context.Canceled) {
		return
	}
	s.log.Warn(msg, "error", err)
}

// ProxySignIn reports whether proxy sign-in is on, so a sign-in name is a way
// in. The last-parent guard (store.KeepParentTx) counts a sign-in name only
// then.
func (s *Service) ProxySignIn() bool { return s.cfg.SSOEnabled }
