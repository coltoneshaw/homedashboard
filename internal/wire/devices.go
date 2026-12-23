package wire

import "time"

// Device is an enrolled screen: the wall, or a browser someone carries.
type Device struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind" enum:"wall,browser" tstype:"'wall' | 'browser'"`
	// IdleSeconds is absent when the device uses the household value.
	IdleSeconds *int       `json:"idleSeconds,omitempty"`
	LayoutMode  string     `json:"layoutMode" enum:"auto,canvas,stack" tstype:"'auto' | 'canvas' | 'stack'"`
	ColorScheme string     `json:"colorScheme" enum:"auto,light,dark" tstype:"'auto' | 'light' | 'dark'"`
	LastSeenAt  *time.Time `json:"lastSeenAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	// PinLockedUntil is when the screen takes a PIN again, absent while it
	// does: too many wrong PINs in 15 minutes or in a day. A parent can open
	// it early with POST /devices/{id}/pin-unlock.
	PinLockedUntil *time.Time `json:"pinLockedUntil,omitempty"`
}

// DeviceList is the answer from GET /api/v1/devices.
type DeviceList struct {
	Devices []Device `json:"devices"`
}

// DeviceInput is the request body for creating and updating a device. The
// bounds mirror the CHECKs on devices.
type DeviceInput struct {
	Name        string `json:"name" minLength:"1" maxLength:"60"`
	Kind        string `json:"kind" enum:"wall,browser" tstype:"'wall' | 'browser'"`
	IdleSeconds *int   `json:"idleSeconds,omitempty" minimum:"15" maximum:"3600"`
	LayoutMode  string `json:"layoutMode" enum:"auto,canvas,stack" tstype:"'auto' | 'canvas' | 'stack'"`
	ColorScheme string `json:"colorScheme" enum:"auto,light,dark" tstype:"'auto' | 'light' | 'dark'"`
}

// DeviceCreated is the answer when a device is created or its token rotated.
type DeviceCreated struct {
	Device Device `json:"device"`
	// EnrollURL is the address to open on the device, also drawn as a QR code.
	// It carries a single-use code that lapses after an hour, never the
	// device's own token. Shown once.
	EnrollURL string `json:"enrollUrl"`
}

// ApiToken is a service token for another system, such as Home Assistant.
//
//nolint:revive // var-naming: the JSON contract and wire.ts call it ApiToken
type ApiToken struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Scope      string     `json:"scope" enum:"read,write,admin" tstype:"'read' | 'write' | 'admin'"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
}

// ApiTokenList is the answer from GET /api/v1/tokens.
//
//nolint:revive // var-naming: the JSON contract and wire.ts call it ApiTokenList
type ApiTokenList struct {
	Tokens []ApiToken `json:"tokens"`
}

// ApiTokenInput is the request body for POST /api/v1/tokens.
//
//nolint:revive // var-naming: the JSON contract and wire.ts call it ApiTokenInput
type ApiTokenInput struct {
	Name  string `json:"name" minLength:"1" maxLength:"60"`
	Scope string `json:"scope" enum:"read,write,admin" tstype:"'read' | 'write' | 'admin'"`
}

// ApiTokenCreated is the answer from POST /api/v1/tokens.
//
//nolint:revive // var-naming: the JSON contract and wire.ts call it ApiTokenCreated
type ApiTokenCreated struct {
	Token ApiToken `json:"token"`
	// Secret is shown once; only its hash is stored.
	Secret string `json:"secret"`
}
