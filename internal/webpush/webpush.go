// Package webpush makes a Web Push message: the household's VAPID key and the
// token it signs (RFC 8292), the encryption to one phone's keys (RFC 8291) and
// the short list of push services a message may be sent to. It sends nothing
// and stores nothing. Nothing in it puts a key, a push address or a token in
// an error.
package webpush

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
)

const (
	// IntegrationKey is the integration the VAPID key belongs to.
	IntegrationKey = "webpush"
	// SecretVAPIDKey is the name of its one secret, which is
	// INTEGRATION_WEBPUSH_VAPID_KEY in the environment.
	SecretVAPIDKey = "VAPID_KEY"

	// PayloadSize is the size every message is padded to before it is
	// encrypted, so its length says nothing.
	PayloadSize = 512

	tokenSize = 16
)

// raw64 is how every value in Web Push is written: base64url with no padding.
var raw64 = base64.RawURLEncoding.Strict()

// NewToken makes the random token of one delivery, 22 characters. The server
// keeps only its hash.
func NewToken() (string, error) {
	raw := make([]byte, tokenSize)
	if _, err := io.ReadFull(rand.Reader, raw); err != nil {
		return "", fmt.Errorf("webpush: new token: %w", err)
	}
	return raw64.EncodeToString(raw), nil
}

// Payload is what a push says: a version and the delivery's token, and nothing
// about the notice.
func Payload(token string) ([]byte, error) {
	body, err := json.Marshal(struct {
		Version  int    `json:"v"`
		Delivery string `json:"d"`
	}{1, token})
	if err != nil {
		return nil, fmt.Errorf("webpush: payload: %w", err)
	}
	return body, nil
}
