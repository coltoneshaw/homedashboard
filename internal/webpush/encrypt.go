package webpush

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// ErrPhoneKeys is a phone's keys that are not a P-256 point and a 16 byte
// secret. It never repeats them.
var ErrPhoneKeys = errors.New("webpush: the phone's keys are not valid")

const (
	saltSize = 16
	// publicKeySize is an uncompressed P-256 point, which is what goes out.
	publicKeySize = 65
	authSize      = 16
	aesKeySize    = 16
	// recordSize is what the message says its records are at most. It has one,
	// and it is shorter.
	recordSize = 4096
	// lastRecord ends the text of the last record. Zeros after it are padding.
	lastRecord = 2
)

// PhoneKeys are what a browser gives with a subscription, to encrypt to it.
type PhoneKeys struct {
	public *ecdh.PublicKey
	auth   []byte
}

// ParsePhoneKeys reads a subscription's p256dh and auth, both base64url.
func ParsePhoneKeys(p256dh, auth string) (PhoneKeys, error) {
	point, err := raw64.DecodeString(p256dh)
	if err != nil {
		return PhoneKeys{}, ErrPhoneKeys
	}
	public, err := ecdh.P256().NewPublicKey(point)
	if err != nil {
		return PhoneKeys{}, ErrPhoneKeys
	}
	secret, err := raw64.DecodeString(auth)
	if err != nil || len(secret) != authSize {
		return PhoneKeys{}, ErrPhoneKeys
	}
	return PhoneKeys{public: public, auth: secret}, nil
}

// Encrypt makes the body of a push: the payload padded to PayloadSize and
// encrypted so that only the phone can read it (RFC 8291). The salt and the
// sender's key are new each time.
func Encrypt(to PhoneKeys, payload []byte) ([]byte, error) {
	if len(payload) >= PayloadSize {
		return nil, fmt.Errorf("webpush: encrypt: the payload is over %d bytes", PayloadSize-1)
	}
	sender, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("webpush: encrypt: %w", err)
	}
	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("webpush: encrypt: %w", err)
	}
	record := make([]byte, PayloadSize)
	copy(record, payload)
	record[len(payload)] = lastRecord
	return seal(to, sender, salt, record)
}

// seal encrypts one record with a given sender's key and salt: the part of
// RFC 8291 that its own example checks.
func seal(to PhoneKeys, sender *ecdh.PrivateKey, salt, record []byte) ([]byte, error) {
	if to.public == nil {
		return nil, ErrPhoneKeys
	}
	shared, err := sender.ECDH(to.public)
	if err != nil {
		return nil, ErrPhoneKeys
	}
	from := sender.PublicKey().Bytes()
	info := "WebPush: info\x00" + string(to.public.Bytes()) + string(from)
	secret, err := hkdf.Key(sha256.New, shared, to.auth, info, sha256.Size)
	if err != nil {
		return nil, fmt.Errorf("webpush: encrypt: %w", err)
	}
	key, err := hkdf.Key(sha256.New, secret, salt, "Content-Encoding: aes128gcm\x00", aesKeySize)
	if err != nil {
		return nil, fmt.Errorf("webpush: encrypt: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("webpush: encrypt: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("webpush: encrypt: %w", err)
	}
	nonce, err := hkdf.Key(sha256.New, secret, salt, "Content-Encoding: nonce\x00", gcm.NonceSize())
	if err != nil {
		return nil, fmt.Errorf("webpush: encrypt: %w", err)
	}
	body := append([]byte{}, salt...)
	body = binary.BigEndian.AppendUint32(body, recordSize)
	body = append(body, publicKeySize)
	body = append(body, from...)
	return gcm.Seal(body, nonce, record, nil), nil
}
