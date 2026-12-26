package webpush

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"
)

func decode(t *testing.T, s string) []byte {
	t.Helper()
	b, err := raw64.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The example of RFC 8291, section 5: its keys and salt give its body.
func TestSealMakesTheBodyOfTheRFC(t *testing.T) {
	t.Parallel()
	const want = "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	to, err := ParsePhoneKeys(
		"BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4",
		"BTBZMqHH6r4Tts7J_aSIgg")
	if err != nil {
		t.Fatal(err)
	}
	sender, err := ecdh.P256().NewPrivateKey(decode(t, "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if err != nil {
		t.Fatal(err)
	}
	record := append([]byte("When I grow up, I want to be a watermelon"), lastRecord)
	body, err := seal(to, sender, decode(t, "DGv6ra1nlYgDCS1FRnbzlw"), record)
	if err != nil {
		t.Fatal(err)
	}
	if got := raw64.EncodeToString(body); got != want {
		t.Errorf("body =\n%s\nwant\n%s", got, want)
	}
}

// phone is a browser's side of a subscription.
type phone struct {
	private *ecdh.PrivateKey
	auth    []byte
	keys    PhoneKeys
}

func newPhone(t *testing.T) phone {
	t.Helper()
	private, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p := phone{private: private, auth: make([]byte, authSize)}
	if _, err := rand.Read(p.auth); err != nil {
		t.Fatal(err)
	}
	p.keys, err = ParsePhoneKeys(raw64.EncodeToString(private.PublicKey().Bytes()), raw64.EncodeToString(p.auth))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// open reads a push as a browser does, from the RFC and not from seal.
func (p phone) open(body []byte) ([]byte, error) {
	salt, size, idLen := body[:16], binary.BigEndian.Uint32(body[16:20]), int(body[20])
	from, sealed := body[21:21+idLen], body[21+idLen:]
	if int(size) < len(sealed) {
		return nil, fmt.Errorf("a record of %d bytes is over the size %d", len(sealed), size)
	}
	sender, err := ecdh.P256().NewPublicKey(from)
	if err != nil {
		return nil, err
	}
	shared, err := p.private.ECDH(sender)
	if err != nil {
		return nil, err
	}
	info := append([]byte("WebPush: info\x00"), p.private.PublicKey().Bytes()...)
	secret, err := hkdf.Key(sha256.New, shared, p.auth, string(append(info, from...)), 32)
	if err != nil {
		return nil, err
	}
	key, err := hkdf.Key(sha256.New, secret, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, secret, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	record, err := gcm.Open(nil, nonce, sealed, nil)
	if err != nil {
		return nil, err
	}
	record = bytes.TrimRight(record, "\x00")
	if len(record) == 0 || record[len(record)-1] != 2 {
		return nil, errors.New("the record does not end as the last one")
	}
	return record[:len(record)-1], nil
}

// Every push is the same size whatever it holds, no two are alike, and only
// the phone it is for reads it.
func TestEncryptHidesThePayloadAndItsSize(t *testing.T) {
	t.Parallel()
	to, other := newPhone(t), newPhone(t)
	size := 0
	for _, payload := range []string{"", "a", strings.Repeat("b", PayloadSize-1)} {
		first, err := Encrypt(to.keys, []byte(payload))
		if err != nil {
			t.Fatal(err)
		}
		second, err := Encrypt(to.keys, []byte(payload))
		if err != nil {
			t.Fatal(err)
		}
		if size == 0 {
			size = len(first)
		}
		if len(first) != size || len(second) != size {
			t.Errorf("a payload of %d bytes makes %d and %d, want %d", len(payload), len(first), len(second), size)
		}
		if bytes.Equal(first[:16], second[:16]) || bytes.Equal(first[21:86], second[21:86]) {
			t.Error("two pushes share a salt or a sender's key")
		}
		got, err := to.open(first)
		if err != nil || string(got) != payload {
			t.Errorf("the phone reads %q, %v, want %q", got, err, payload)
		}
		if _, err := other.open(first); err == nil {
			t.Error("another phone reads it")
		}
	}
	if _, err := Encrypt(to.keys, make([]byte, PayloadSize)); err == nil {
		t.Error("a payload with no room for its end was taken")
	}
	if _, err := Encrypt(PhoneKeys{}, nil); !errors.Is(err, ErrPhoneKeys) {
		t.Errorf("Encrypt to no phone = %v, want ErrPhoneKeys", err)
	}
}

func TestParsePhoneKeysRefuses(t *testing.T) {
	t.Parallel()
	const point = "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"
	const auth = "BTBZMqHH6r4Tts7J_aSIgg"
	offCurve := decode(t, point)
	offCurve[64] ^= 1
	for _, tc := range []struct{ name, p256dh, auth string }{
		{"nothing", "", ""},
		{"no secret", point, ""},
		{"a short secret", point, "BTBZMqHH6r4Tts7J"},
		{"a secret that is not base64url", point, "BTBZMqHH6r4Tts7J+aSIgg"},
		{"a padded secret", point, auth + "=="},
		{"a short point", point[:40], auth},
		{"a point off the curve", raw64.EncodeToString(offCurve), auth},
		{"the point at infinity", "AA", auth},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := ParsePhoneKeys(tc.p256dh, tc.auth)
			if err != ErrPhoneKeys { //nolint:errorlint // exactly the fixed sentence, with nothing of the keys wrapped round it
				t.Errorf("ParsePhoneKeys = %v, want exactly ErrPhoneKeys", err)
			}
		})
	}
}

func TestPayloadHoldsATokenAndNothingElse(t *testing.T) {
	t.Parallel()
	token, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 22 || len(decode(t, token)) != 16 {
		t.Fatalf("a token is %d characters, want 16 bytes in 22", len(token))
	}
	if other, err := NewToken(); err != nil || token == other {
		t.Errorf("a second token is %q (%v), want a fresh one", other, err)
	}
	payload, err := Payload(token)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(payload), `{"v":1,"d":"`+token+`"}`; got != want {
		t.Errorf("Payload = %s, want %s", got, want)
	}
}

func testKey(t *testing.T) (string, Key) {
	t.Helper()
	value, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	key, err := ParseKey(value)
	if err != nil {
		t.Fatal(err)
	}
	return value, key
}

// The header is one a push service checks with the public key alone: signed
// for its own origin, for an hour, and with nothing of the phone in it.
func TestAuthorizationIsSignedForOnePushService(t *testing.T) {
	t.Parallel()
	_, key := testKey(t)
	to, err := ParseEndpoint("https://web.push.apple.com/secret-part")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2027, 1, 3, 9, 0, 0, 0, time.UTC)
	header, err := key.Authorization(to, "https://dash.example.test", now)
	if err != nil {
		t.Fatal(err)
	}
	token, public, found := strings.Cut(strings.TrimPrefix(header, "vapid t="), ", k=")
	if !found || public != key.Public() {
		t.Fatalf("the header does not end with the public key")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("the token has %d parts, want 3", len(parts))
	}
	if got := string(decode(t, parts[0])); got != `{"typ":"JWT","alg":"ES256"}` {
		t.Errorf("head = %s", got)
	}
	var claims map[string]any
	if err := json.Unmarshal(decode(t, parts[1]), &claims); err != nil {
		t.Fatal(err)
	}
	if len(claims) != 3 || claims["aud"] != "https://web.push.apple.com" ||
		claims["sub"] != "https://dash.example.test" || claims["exp"] != float64(now.Add(time.Hour).Unix()) {
		t.Errorf("claims = %v", claims)
	}
	point, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), decode(t, public))
	if err != nil {
		t.Fatal(err)
	}
	signature := decode(t, parts[2])
	if len(signature) != 64 {
		t.Fatalf("the signature is %d bytes, want 64", len(signature))
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(point, sum[:], new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])) {
		t.Error("the signature does not verify")
	}
}

func TestAKeyPrintsAsItsID(t *testing.T) {
	t.Parallel()
	value, key := testKey(t)
	if len(key.ID()) != 16 {
		t.Errorf("ID = %q, want 16 characters", key.ID())
	}
	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		if got := fmt.Sprintf(format, key); got != "vapid key "+key.ID() || strings.Contains(got, value) {
			t.Errorf("%s prints %q", format, got)
		}
	}
}

func TestParseKeyRefusesWithoutRepeatingIt(t *testing.T) {
	t.Parallel()
	value, _ := testKey(t)
	for _, tc := range []struct{ name, value string }{
		{"nothing", ""},
		{"a short key", value[:20]},
		{"a padded key", value + "="},
		{"words", "not-a-key-at-all"},
		{"zero", raw64.EncodeToString(make([]byte, 32))},
		{"over the curve's order", raw64.EncodeToString(bytes.Repeat([]byte{0xff}, 32))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := ParseKey(tc.value)
			if err != ErrKey { //nolint:errorlint // exactly the fixed sentence, with nothing of the key wrapped round it
				t.Errorf("ParseKey = %v, want exactly ErrKey", err)
			}
		})
	}
	if _, err := (Key{}).Authorization(Endpoint{}, "", time.Now()); !errors.Is(err, ErrKey) {
		t.Errorf("signing with no key = %v, want ErrKey", err)
	}
}

func TestParseEndpointTakesTheKnownPushServices(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, raw, url string
		service        Service
	}{
		{"google", "https://fcm.googleapis.com/fcm/send/ab:C-d_e", "https://fcm.googleapis.com/fcm/send/ab:C-d_e", ServiceGoogle},
		{"mozilla", "https://updates.push.services.mozilla.com/wpush/v2/ab", "https://updates.push.services.mozilla.com/wpush/v2/ab", ServiceMozilla},
		{"apple", "https://web.push.apple.com/Qab", "https://web.push.apple.com/Qab", ServiceApple},
		{"under apple's name", "https://eu.push.apple.com/Qab", "https://eu.push.apple.com/Qab", ServiceApple},
		{"capitals and the usual port", "https://FCM.googleapis.com:443/x", "https://fcm.googleapis.com/x", ServiceGoogle},
		{"an escaped path", "https://web.push.apple.com/a%2Fb", "https://web.push.apple.com/a%2Fb", ServiceApple},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseEndpoint(tc.raw)
			if err != nil {
				t.Fatal(err)
			}
			if got.URL() != tc.url || got.Service() != tc.service {
				t.Errorf("= %s at %s, want %s at %s", got.URL(), got.Service(), tc.url, tc.service)
			}
			if printed := fmt.Sprintf("%v %+v %#v", got, got, got); strings.Contains(printed, "https") {
				t.Errorf("it prints as %q", printed)
			}
		})
	}
}

func TestParseEndpointRefusesEverythingElse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, raw string }{
		{"nothing", ""},
		{"no scheme", "fcm.googleapis.com/x"},
		{"plain http", "http://fcm.googleapis.com/x"},
		{"another host", "https://push.example.test/x"},
		{"the wall itself", "https://localhost/x"},
		{"a name that ends like one", "https://evilpush.apple.com/x"},
		{"a name that starts like one", "https://fcm.googleapis.com.example.test/x"},
		{"the bare name apple's are under", "https://push.apple.com/x"},
		{"under a name that has none", "https://a.fcm.googleapis.com/x"},
		{"windows, whose token is in a query", "https://wns2-by3p.notify.windows.com/w/?token=ab"},
		{"windows without its query", "https://wns2-by3p.notify.windows.com/w/ab"},
		{"a trailing dot", "https://fcm.googleapis.com./x"},
		{"an empty label", "https://a..push.apple.com/x"},
		{"a punycode label", "https://xn--e1a.push.apple.com/x"},
		{"a host outside ASCII", "https://\u0430.push.apple.com/x"},
		{"an escaped host", "https://%61.push.apple.com/x"},
		{"a query", "https://fcm.googleapis.com/x?a=b"},
		{"an empty query", "https://fcm.googleapis.com/x?"},
		{"a fragment", "https://fcm.googleapis.com/x#a"},
		{"another port", "https://fcm.googleapis.com:8443/x"},
		{"an empty port", "https://fcm.googleapis.com:/x"},
		{"a user", "https://a:b@fcm.googleapis.com/x"},
		{"a host as the user", "https://fcm.googleapis.com@10.0.0.1/x"},
		{"an address", "https://10.0.0.1/x"},
		{"an IPv6 address", "https://[::1]/x"},
		{"a backslash", `https://10.0.0.1\@fcm.googleapis.com/x`},
		{"a space first", " https://fcm.googleapis.com/x"},
		{"a line break", "https://fcm.googleapis.com/x\r\nHost: a"},
		{"no path", "https://fcm.googleapis.com"},
		{"only a slash", "https://fcm.googleapis.com/"},
		{"too long", "https://fcm.googleapis.com/" + strings.Repeat("a", 1024)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := ParseEndpoint(tc.raw)
			if err != ErrEndpoint { //nolint:errorlint // exactly the fixed sentence, with nothing of the address wrapped round it
				t.Errorf("ParseEndpoint = %v, want exactly ErrEndpoint", err)
			}
		})
	}
}
