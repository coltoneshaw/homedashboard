package outside

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// SealKeyEnv is the environment variable that holds the key lasting
// permissions are sealed with before they are kept: 32 random bytes in
// base64, as `openssl rand -base64 32` writes them.
const SealKeyEnv = "INTEGRATIONS_SEAL_KEY"

// ErrSealKey means the seal key is not 32 bytes of base64.
var ErrSealKey = errors.New("outside: " + SealKeyEnv + " must be 32 bytes in base64")

// Runtime is what the process holds for outside systems between one call and
// the next: the client, the key lasting permissions are sealed with, each
// person's access token while it lasts, which systems someone is looking at,
// and which are being synced this moment. There is one, shared by every
// module through home.Deps. A nil Runtime works and holds nothing.
type Runtime struct {
	client *Client
	seal   cipher.AEAD
	// digest is what the keys of Digest are made from: worked out of the seal
	// key, which is not kept. It is nil without one.
	digest []byte
	// browser holds the addresses a browser is sent to where they differ
	// from the ones the app calls (RerouteBrowser). It has no lock: it is
	// written only while the app is assembled, before anything serves, and
	// only read after.
	browser map[string]string

	mu      sync.Mutex
	access  map[int64]held
	watched map[string]time.Time
	busy    map[string]bool
	missed  map[string]int
	locks   map[int64]*sync.Mutex
	rotated map[int64]rotation
}

type held struct {
	token Secret
	until time.Time
}

// Option adjusts a Runtime as it is built. Its only maker is for tests.
type Option func(*Runtime)

// ShortTimeout holds calls to d instead of the usual limit, so a test of a
// system that never answers does not wait ten seconds. It takes the test's
// own t so that only a test can ask for it.
func ShortTimeout(t testing.TB, d time.Duration) Option {
	t.Helper()
	return func(r *Runtime) { r.client.http.Timeout = d }
}

// NewRuntime builds the runtime. version names the build to the systems it
// calls. sealKey is the value of SealKeyEnv, and may be "": then nothing can
// be sealed, and an integration that needs it says so in Admin.
//
// An option is only ever one a test makes (ShortTimeout): the server passes
// none, so no module and no setting can change the client's limits.
func NewRuntime(version, sealKey string, opts ...Option) (*Runtime, error) {
	r := &Runtime{
		client: NewClient(version),
		access: map[int64]held{}, watched: map[string]time.Time{}, busy: map[string]bool{}, missed: map[string]int{},
		locks: map[int64]*sync.Mutex{}, rotated: map[int64]rotation{},
	}
	for _, opt := range opts {
		opt(r)
	}
	if sealKey == "" {
		return r, nil
	}
	raw, err := base64.StdEncoding.DecodeString(sealKey)
	if err != nil || len(raw) != 32 {
		return nil, ErrSealKey
	}
	block, err := aes.NewCipher(raw)
	if err != nil {
		return nil, ErrSealKey
	}
	if r.seal, err = cipher.NewGCM(block); err != nil {
		return nil, ErrSealKey
	}
	if r.digest, err = hkdf.Extract(sha256.New, raw, []byte("homedashboard digest")); err != nil {
		return nil, ErrSealKey
	}
	return r, nil
}

// Reroute sends every call whose address starts with from to another server,
// and the address a person's browser is sent to for sign-in (see Routed). It
// is for tests, which stand a server of their own in for a system, and for a
// server started with MOCK_YNAB_URL, which the app reroutes at start to a
// stand-in (internal/mock, from the modules' home.StandIn) so it can be run with no account. Nothing else
// calls it.
func (r *Runtime) Reroute(from, to string) {
	if r.client.routes == nil {
		r.client.routes = map[string]string{}
	}
	r.client.routes[from] = to
}

// RerouteBrowser gives the browser a different address from the one the app
// calls: Routed answers with to for an address starting with from, where
// Reroute alone would send the browser to the app's own, in-network address.
// It is for a stand-in the browser reaches by another name (MOCK_PUBLIC_URL).
// Calls the app makes are not affected.
func (r *Runtime) RerouteBrowser(from, to string) {
	if r.browser == nil {
		r.browser = map[string]string{}
	}
	r.browser[from] = to
}

// Routed is where an address really leads: its own, unless Reroute has sent
// the start of it elsewhere. A browser is sent to the result, so it has to be
// an address the browser can reach.
func (r *Runtime) Routed(address string) string {
	if r == nil {
		return address
	}
	for from, to := range r.browser {
		if rest, ok := strings.CutPrefix(address, from); ok {
			return to + rest
		}
	}
	return r.client.routed(address)
}

// Rerouted reports whether Reroute has sent an address somewhere else.
func (r *Runtime) Rerouted(address string) bool {
	return r != nil && r.client.routed(address) != address
}

// Client is the one HTTP client.
func (r *Runtime) Client() *Client {
	if r == nil {
		return NewClient("dev")
	}
	return r.client
}

// CanSeal reports whether the server was started with a seal key.
func (r *Runtime) CanSeal() bool { return r != nil && r.seal != nil }

// Seal encrypts a secret so it can be kept in the database. whose binds it
// to its owner (an integration and a person), so a sealed value copied to
// another row does not open.
func (r *Runtime) Seal(whose string, secret Secret) (string, error) {
	if !r.CanSeal() {
		return "", fmt.Errorf("outside: seal: no %s: %w", SealKeyEnv, ErrNotConfigured)
	}
	nonce := make([]byte, r.seal.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("outside: seal: %w", err)
	}
	return base64.StdEncoding.EncodeToString(r.seal.Seal(nonce, nonce, []byte(secret.Reveal()), []byte(whose))), nil
}

// Digest is a keyed hash of value, 43 characters of base64url: the same value
// gives the same digest, and nobody without the seal key can work one out or
// check a guess. Each use has a key of its own, named by purpose, so digests
// made for two purposes cannot be matched to each other.
func (r *Runtime) Digest(purpose, value string) (string, error) {
	if !r.CanSeal() {
		return "", fmt.Errorf("outside: digest: no %s: %w", SealKeyEnv, ErrNotConfigured)
	}
	key, err := hkdf.Expand(sha256.New, r.digest, purpose, sha256.Size)
	if err != nil {
		return "", fmt.Errorf("outside: digest: %w", err)
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

// Open decrypts what Seal made. ErrRevoked when it does not open: the key
// changed, or the value is not whose it says. Either way the person has to
// connect again.
func (r *Runtime) Open(whose, sealed string) (Secret, error) {
	if !r.CanSeal() {
		return Secret{}, fmt.Errorf("outside: open: no %s: %w", SealKeyEnv, ErrNotConfigured)
	}
	raw, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil || len(raw) < r.seal.NonceSize() {
		return Secret{}, fmt.Errorf("outside: open: not a sealed value: %w", ErrRevoked)
	}
	plain, err := r.seal.Open(nil, raw[:r.seal.NonceSize()], raw[r.seal.NonceSize():], []byte(whose))
	if err != nil {
		return Secret{}, fmt.Errorf("outside: open: it does not open with this key: %w", ErrRevoked)
	}
	return NewSecret(string(plain)), nil
}

// Access returns an account's access token while it lasts.
func (r *Runtime) Access(account int64, now time.Time) (Secret, bool) {
	if r == nil {
		return Secret{}, false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	got, ok := r.access[account]
	return got.token, ok && now.Before(got.until)
}

// HoldAccess keeps an account's access token until it runs out. It is held
// in memory only: a restart asks for a new one.
func (r *Runtime) HoldAccess(account int64, token Secret, until time.Time) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.access[account] = held{token: token, until: until}
}

// DropAccess forgets an account's access token.
func (r *Runtime) DropAccess(account int64) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.access, account)
}

// Watch notes that someone is looking at what an integration brings.
func (r *Runtime) Watch(key string, at time.Time) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.watched[key] = at
}

// Watched reports whether someone has looked since a time.
func (r *Runtime) Watched(key string, since time.Time) bool {
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	at, ok := r.watched[key]
	return ok && !at.Before(since)
}

// Begin takes an integration for one run, and reports false when a run
// already has it. End gives it back.
func (r *Runtime) Begin(key string) bool {
	if r == nil {
		return true
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.busy[key] {
		return false
	}
	r.busy[key] = true
	return true
}

// End gives back what Begin took.
func (r *Runtime) End(key string) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.busy, key)
}

// LockMissed counts one more run of an integration that could not start
// because the database refused it a connection for its lock, and returns how
// many have missed in a row. Another copy holding the lock is not a miss.
func (r *Runtime) LockMissed(key string) int {
	if r == nil {
		return 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.missed[key]++
	return r.missed[key]
}

// LockAnswered ends the count: the database answered, whoever holds the
// lock. It returns how many runs had missed in a row.
func (r *Runtime) LockAnswered(key string) int {
	if r == nil {
		return 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	n := r.missed[key]
	delete(r.missed, key)
	return n
}

// LockAccount takes one account's refresh lock and returns the way to give
// it back. A refresh token that is used once must be traded by one caller at
// a time, and its replacement saved before the next caller reads it.
func (r *Runtime) LockAccount(account int64) (unlock func()) {
	if r == nil {
		return func() {}
	}
	r.mu.Lock()
	l, ok := r.locks[account]
	if !ok {
		l = &sync.Mutex{}
		r.locks[account] = l
	}
	r.mu.Unlock()
	l.Lock()
	return l.Unlock
}

type rotation struct{ replaces, sealed string }

// HoldRotated keeps a sealed replacement refresh token that could not be
// saved, with the sealed value in the database it replaces, so the next
// refresh uses it and tries the save again.
func (r *Runtime) HoldRotated(account int64, replaces, sealed string) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rotated[account] = rotation{replaces: replaces, sealed: sealed}
}

// Rotated returns the sealed replacement held for an account, only while
// the database still has the value it replaces. Anything else wrote the row
// since (a reconnect), so the held one is stale and is dropped.
func (r *Runtime) Rotated(account int64, current string) (string, bool) {
	if r == nil {
		return "", false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	held, ok := r.rotated[account]
	if ok && held.replaces != current {
		delete(r.rotated, account)
		return "", false
	}
	return held.sealed, ok
}

// DropRotated forgets the held replacement once it is saved.
func (r *Runtime) DropRotated(account int64) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.rotated, account)
}
