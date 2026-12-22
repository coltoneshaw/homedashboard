package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// The prefixes say what a token is when one turns up in a log or a config
// file, and let a secret scanner recognize it.
const (
	devicePrefix  = "hdd_"
	servicePrefix = "hds_"
	enrolPrefix   = "hde_"
)

// NewDeviceToken returns a new device token: "hdd_" and 32 random bytes.
func NewDeviceToken() (string, error) { return newToken(devicePrefix) }

// NewServiceToken returns a new service token: "hds_" and 32 random bytes.
func NewServiceToken() (string, error) { return newToken(servicePrefix) }

// NewPinToken returns a new PIN session token: 32 random bytes.
func NewPinToken() (string, error) { return newToken("") }

func newToken(prefix string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("auth: new token: %w", err)
	}
	return prefix + base64.RawURLEncoding.EncodeToString(b), nil
}

// HashToken is what the database stores for a token: its SHA-256 in hex. The
// tokens are 256 random bits, so a fast hash is enough, and a lookup by hash
// needs no constant-time compare.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// IsTokenText reports whether s is made only of the characters a token holds
// (letters, digits, "_" and "-"). A string with anything else cannot be a
// token, and is refused like a wrong one.
func IsTokenText(s string) bool {
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
		default:
			return false
		}
	}
	return s != ""
}
