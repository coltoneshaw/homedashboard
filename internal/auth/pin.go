package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Params are the argon2id settings a PIN is hashed with. They are written
// into each hash, so changing them here affects new PINs only and old ones
// still verify.
type Params struct {
	// Memory is in KiB.
	Memory  uint32
	Time    uint32
	Threads uint8
	KeyLen  uint32
	SaltLen int
}

// DefaultParams is the OWASP-recommended argon2id setting: 19 MiB, two
// passes, one thread. A PIN of 4 to 8 digits is weak whatever it is hashed
// with; the lockout and the device requirement carry the security, and the
// hash keeps a copied database from giving the PINs away at a glance.
var DefaultParams = Params{Memory: 19456, Time: 2, Threads: 1, KeyLen: 32, SaltLen: 16}

// maxTypedPIN is the most digits taken as a guess. Argon2 reads a password
// this long in the same one block as a short one, so the work is the same.
const maxTypedPIN = 64

// ValidPIN reports whether pin can be set as someone's PIN: 4 to 8 digits.
func ValidPIN(pin string) bool {
	return len(pin) >= 4 && len(pin) <= 8 && TypedPIN(pin)
}

// TypedPIN reports whether pin is digits, so a guess to be checked. It does
// not ask whether anyone could have that PIN: a guess too short or too long to
// be one is counted, hashed and answered like any other wrong PIN.
func TypedPIN(pin string) bool {
	if pin == "" || len(pin) > maxTypedPIN {
		return false
	}
	for _, c := range pin {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// HashPIN returns the PHC string for a PIN:
//
//	$argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>
func HashPIN(pin string, p Params) (string, error) {
	salt := make([]byte, p.SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("auth: salt: %w", err)
	}
	key := argon2.IDKey([]byte(pin), salt, p.Time, p.Memory, p.Threads, p.KeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.Memory, p.Time, p.Threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

var errBadHash = errors.New("auth: not an argon2id hash")

// VerifyPIN reports whether pin matches a hash made by HashPIN. The settings
// are read from the hash, not from DefaultParams.
func VerifyPIN(pin, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, errBadHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errBadHash
	}
	var memory, passes uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &passes, &threads); err != nil {
		return false, errBadHash
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, errBadHash
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 || len(want) > 1024 {
		return false, errBadHash
	}
	got := argon2.IDKey([]byte(pin), salt, passes, memory, threads, uint32(len(want))) //nolint:gosec // G115: bounded to 1024 just above
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
