package wire

import "time"

// DeviceClaim is the answer from POST /api/v1/session/claim: the code a
// screen shows. Its secret is a cookie, never in a body.
type DeviceClaim struct {
	// Code is shown as two groups of four: K7QM-3XPD.
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expiresAt"`
	// PollSeconds is how often the waiting screen asks GET /session/claim.
	PollSeconds int `json:"pollSeconds"`
}

// DeviceClaimState is the answer from GET /api/v1/session/claim.
type DeviceClaimState struct {
	// State is waiting for a parent, claimed and ready to finish, or gone: no
	// claim, a lapsed one and a finished one all look alike.
	State string `json:"state" enum:"waiting,claimed,gone" tstype:"'waiting' | 'claimed' | 'gone'"`
	// ExpiresAt is absent when the claim is gone.
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

// DeviceClaimCheckInput is the request body for POST /api/v1/devices/claims/check.
type DeviceClaimCheckInput struct {
	// Code is what the parent typed; case, spaces and dashes do not matter.
	Code string `json:"code" minLength:"8" maxLength:"11"`
}

// DeviceClaimPreview is what a parent sees of a screen before claiming it.
type DeviceClaimPreview struct {
	// Browser is what the screen asked with: "Chrome on Android".
	Browser   string    `json:"browser"`
	AskedAt   time.Time `json:"askedAt"`
	ExpiresAt time.Time `json:"expiresAt"`
	// SameNetwork is false when the screen asked from another network than the
	// parent's. The address itself is never sent.
	SameNetwork bool `json:"sameNetwork"`
}

// DeviceClaimInput is the request body for POST /api/v1/devices/claims.
type DeviceClaimInput struct {
	Code string `json:"code" minLength:"8" maxLength:"11"`
	Name string `json:"name" minLength:"1" maxLength:"60"`
	Kind string `json:"kind" enum:"wall,browser" tstype:"'wall' | 'browser'"`
}
