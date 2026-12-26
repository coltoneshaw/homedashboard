package webpush

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// ErrKey is a VAPID key that is not one. It never repeats the value.
var ErrKey = errors.New("webpush: INTEGRATION_WEBPUSH_VAPID_KEY is not a key; make one with: homedashboard push-key")

// tokenLife is how long a signed token is good for. A push service refuses
// more than a day.
const tokenLife = time.Hour

// scalarSize is the size of a P-256 private key, and of each half of a
// signature.
const scalarSize = 32

// Key is the household's VAPID key. It prints as nothing but its id.
type Key struct {
	private *ecdsa.PrivateKey
	public  []byte
}

// NewKey makes a private key and returns it the way the environment holds it.
// Only `homedashboard push-key` calls it.
func NewKey() (string, error) {
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", fmt.Errorf("webpush: new key: %w", err)
	}
	raw, err := private.Bytes()
	if err != nil {
		return "", fmt.Errorf("webpush: new key: %w", err)
	}
	return raw64.EncodeToString(raw), nil
}

// ParseKey reads the private key: 32 bytes in base64url. The public key is
// worked out from it, so the two cannot disagree.
func ParseKey(value string) (Key, error) {
	raw, err := raw64.DecodeString(value)
	if err != nil || len(raw) != scalarSize {
		return Key{}, ErrKey
	}
	private, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), raw)
	if err != nil {
		return Key{}, ErrKey
	}
	public, err := private.PublicKey.Bytes()
	if err != nil {
		return Key{}, ErrKey
	}
	return Key{private: private, public: public}, nil
}

// Public is the public key, which a browser needs to subscribe.
func (k Key) Public() string { return raw64.EncodeToString(k.public) }

// ID names the key in a row: the first 8 bytes of the public key's SHA-256,
// in hex. A subscription made with another key has another id.
func (k Key) ID() string {
	sum := sha256.Sum256(k.public)
	return hex.EncodeToString(sum[:8])
}

// String is the key's id, so a key that reaches a log or an error says nothing.
func (k Key) String() string { return "vapid key " + k.ID() }

// GoString is String, for %#v.
func (k Key) GoString() string { return k.String() }

// Authorization is the header that says who is sending: a token signed for one
// push service, good for an hour, and the public key it is checked with.
// subject is where the service can reach the operator, a mailto: or https:
// address.
func (k Key) Authorization(to Endpoint, subject string, now time.Time) (string, error) {
	if k.private == nil {
		return "", ErrKey
	}
	claims, err := json.Marshal(struct {
		Audience string `json:"aud"`
		Expires  int64  `json:"exp"`
		Subject  string `json:"sub"`
	}{to.Origin(), now.Add(tokenLife).Unix(), subject})
	if err != nil {
		return "", fmt.Errorf("webpush: sign: %w", err)
	}
	unsigned := raw64.EncodeToString([]byte(`{"typ":"JWT","alg":"ES256"}`)) + "." + raw64.EncodeToString(claims)
	sum := sha256.Sum256([]byte(unsigned))
	r, s, err := ecdsa.Sign(rand.Reader, k.private, sum[:])
	if err != nil {
		return "", fmt.Errorf("webpush: sign: %w", err)
	}
	signature := make([]byte, 2*scalarSize)
	r.FillBytes(signature[:scalarSize])
	s.FillBytes(signature[scalarSize:])
	return "vapid t=" + unsigned + "." + raw64.EncodeToString(signature) + ", k=" + k.Public(), nil
}
