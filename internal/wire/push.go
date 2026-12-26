package wire

import "time"

// Push is the response of GET and PUT /api/v1/push...: whether phones can get
// notices, and whether this one does.
type Push struct {
	// Enabled is false when the server is not set up to send to phones.
	Enabled bool `json:"enabled"`
	// PublicKey is what a browser subscribes with (applicationServerKey),
	// base64url. It is not a secret. Absent when not enabled.
	PublicKey string `json:"publicKey,omitempty"`
	// ThisPhone is the device that asked.
	ThisPhone PushThisPhone `json:"thisPhone"`
}

// PushThisPhone is where the asking device stands.
type PushThisPhone struct {
	// Subscribed is true when notices are on here for the person signed in,
	// or for anyone when nobody is.
	Subscribed bool `json:"subscribed"`
}

// PushSubscribe is the request body for PUT /api/v1/push/subscription: what
// the browser's PushSubscription.toJSON() gives, without expirationTime.
type PushSubscribe struct {
	Endpoint string   `json:"endpoint" minLength:"1" maxLength:"1024"`
	Keys     PushKeys `json:"keys"`
}

// PushKeys are the browser's keys for one subscription, base64url.
type PushKeys struct {
	P256dh string `json:"p256dh" minLength:"1" maxLength:"128"`
	Auth   string `json:"auth" minLength:"1" maxLength:"64"`
}

// PushPhone is a phone that gets notices, as Admin lists it. Its address at
// the push service is never sent.
type PushPhone struct {
	ID       int64  `json:"id"`
	PersonID int64  `json:"personId"`
	Person   string `json:"person"`
	DeviceID int64  `json:"deviceId"`
	Device   string `json:"device"`
	Service  string `json:"service" enum:"apple,google,mozilla" tstype:"'apple' | 'google' | 'mozilla'"`
	// NeedsTurningOnAgain is true when the server's key changed since: the
	// phone gets nothing until its person turns notices on again.
	NeedsTurningOnAgain bool       `json:"needsTurningOnAgain"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`
	LastSentAt          *time.Time `json:"lastSentAt,omitempty"`
}

// PushPhones is the response of GET /api/v1/push/subscriptions.
type PushPhones struct {
	Enabled bool `json:"enabled"`
	// Missing says what the server needs before phones can get notices, one
	// fixed sentence each. Empty when enabled.
	Missing []string    `json:"missing"`
	Phones  []PushPhone `json:"phones"`
}

// PushFetch is the request body for POST /api/v1/push/deliveries: what a push
// carried.
type PushFetch struct {
	Token string `json:"token" minLength:"1" maxLength:"64"`
}

// PushLine is what a phone shows for a push: one of a few fixed sentences,
// which never says who, what or when.
type PushLine struct {
	Line string `json:"line"`
}
