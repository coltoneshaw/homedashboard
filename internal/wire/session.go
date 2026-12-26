package wire

import "time"

// Session is the answer from GET /api/v1/session: who is asking, what they
// may do, and the settings the shell needs before it draws anything.
type Session struct {
	Authenticated bool `json:"authenticated"`
	// Kind is the credential that won: a PIN session beats the device it was
	// started on.
	Kind string `json:"kind" enum:"none,device,pin,sso,service" tstype:"'none' | 'device' | 'pin' | 'sso' | 'service'"`
	// DeviceID, DeviceName and DeviceKind are set for an enrolled device, with
	// or without a PIN session on top.
	DeviceID   *int64  `json:"deviceId,omitempty"`
	DeviceName *string `json:"deviceName,omitempty"`
	DeviceKind *string `json:"deviceKind,omitempty" enum:"wall,browser" tstype:"'wall' | 'browser'"`
	// PersonID and Role are set when a person is signed in (PIN or SSO).
	PersonID *int64  `json:"personId,omitempty"`
	Role     *string `json:"role,omitempty" enum:"parent,kid" tstype:"'parent' | 'kid'"`
	// IsLocked is true on a screen a parent has locked: it shows everything
	// and takes no change without a parent's PIN.
	IsLocked bool `json:"isLocked"`
	// CanAdmin is true for a parent, however they signed in, and for a
	// service token with the admin scope.
	CanAdmin bool `json:"canAdmin"`
	// Away is true while the household is away. False, whatever it is, for a
	// browser nobody has set up.
	Away bool `json:"away"`
	// PinExpiresAt is when the PIN session ends whatever happens.
	PinExpiresAt *time.Time `json:"pinExpiresAt,omitempty"`
	// ServerTime drives the client clock.
	ServerTime time.Time `json:"serverTime"`
	// ClockFrozen is true when the server runs on a fixed clock.
	ClockFrozen bool `json:"clockFrozen"`
	// Timezone is the household's IANA zone.
	Timezone string `json:"timezone"`
	// HouseholdName is what the household is called. Sent to any enrolled
	// screen or signed-in reader (empty until a parent sets it), and left out
	// altogether for a browser nobody has set up.
	HouseholdName string `json:"householdName,omitempty"`
	// OnboardingStep is where first-time setup stands: household, family,
	// screen or done. Sent to a parent's session only.
	OnboardingStep string `json:"onboardingStep,omitempty" enum:"household,family,screen,done" tstype:"'household' | 'family' | 'screen' | 'done'"`
	// OnboardingPending is true while the step is not done. A parent's
	// session only.
	OnboardingPending bool `json:"onboardingPending,omitempty"`
	// IdleSeconds is how long this device waits before going home: its own
	// value, or the household's.
	IdleSeconds int `json:"idleSeconds"`
	// PinIdleSeconds is how long a PIN session lasts without input.
	PinIdleSeconds int    `json:"pinIdleSeconds"`
	LayoutMode     string `json:"layoutMode" enum:"auto,canvas,stack" tstype:"'auto' | 'canvas' | 'stack'"`
	ColorScheme    string `json:"colorScheme" enum:"auto,light,dark" tstype:"'auto' | 'light' | 'dark'"`
	// PublicURL is the address to put in QR codes: a kiosk loaded from
	// localhost cannot use its own origin.
	PublicURL string `json:"publicUrl"`
	// Version is the build's version string.
	Version string `json:"version"`
}

// EnrollDevice is the request body for POST /api/v1/session/device.
type EnrollDevice struct {
	Token string `json:"token" minLength:"20" maxLength:"200"`
}

// StartPinSession is the request body for POST /api/v1/session/pin.
type StartPinSession struct {
	// PIN says who is there: no two people in the family share one. It is
	// what was typed: digits no PIN could be are a wrong guess like any other.
	PIN string `json:"pin" pattern:"^[0-9]{1,64}$"`
	// ParentOnly refuses a PIN that is right but not a parent's, without
	// signing anyone in. For the things on the wall only a grown-up does.
	ParentOnly bool `json:"parentOnly,omitempty"`
	// PersonID names who the PIN must belong to, for a screen that asks one
	// person for theirs. Another person's PIN, even a right one, is a wrong
	// guess and opens nothing. Left out, the PIN says who is there.
	PersonID int64 `json:"personId,omitempty" minimum:"1"`
}

// StartFaceSession is the request body for POST /api/v1/session/face.
type StartFaceSession struct {
	// PersonID is whose face was tapped.
	PersonID int64 `json:"personId" minimum:"1"`
}

// Settings is the household's settings.
type Settings struct {
	Timezone string `json:"timezone"`
	// HouseholdName is what the household is called, empty until it is set.
	HouseholdName string `json:"householdName"`
	// ResetWeekday is the ISO weekday of the weekly reset: 1 is Monday, 7 is
	// Sunday.
	ResetWeekday int `json:"resetWeekday"`
	// DinnerTime is HH:MM in the household's zone.
	DinnerTime  string `json:"dinnerTime"`
	IdleSeconds int    `json:"idleSeconds"`
	// PlaceSet says a household place has been entered. Anyone signed in may
	// read it; the Clock gets its sunrise and sunset from GET /sun.
	PlaceSet bool `json:"placeSet"`
	// Latitude and Longitude are the household's place in degrees. They are
	// sent to a parent only (for the Admin form), and are null when not set.
	Latitude  *float64 `json:"latitude" nullable:"true" tstype:"number | null"`
	Longitude *float64 `json:"longitude" nullable:"true" tstype:"number | null"`
	// PhoneQuietHours is sent to a parent only.
	PhoneQuietHours *PhoneQuietHours `json:"phoneQuietHours,omitempty"`
}

// PhoneQuietHours is the window in which phones are sent nothing but urgent
// notices. It may pass midnight: 22:00 to 06:00 is the night. Equal times are
// an empty window.
type PhoneQuietHours struct {
	// Enabled is false when there is no window; Start and End are then the
	// usual 22:00 and 06:00, whatever was sent.
	Enabled bool `json:"enabled"`
	// Start and End are times of day in the household's zone, "HH:MM".
	Start string `json:"start" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	End   string `json:"end" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
}

// SettingsInput is the request body for PUT /api/v1/settings. The bounds
// mirror the CHECKs on household_settings. The handler also refuses a
// timezone that does not load as an IANA zone. Every field is optional: a
// field left out is kept as it is, and a value sent is checked as ever. An
// empty body changes nothing.
type SettingsInput struct {
	Timezone     *string `json:"timezone,omitempty" minLength:"1" maxLength:"64"`
	ResetWeekday *int    `json:"resetWeekday,omitempty" minimum:"1" maximum:"7"`
	DinnerTime   *string `json:"dinnerTime,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	IdleSeconds  *int    `json:"idleSeconds,omitempty" minimum:"15" maximum:"3600"`
	// Latitude and Longitude are both given or both left out. Left out, the
	// stored place is kept.
	Latitude  *float64 `json:"latitude,omitempty" nullable:"true" minimum:"-90" maximum:"90" tstype:"number | null"`
	Longitude *float64 `json:"longitude,omitempty" nullable:"true" minimum:"-180" maximum:"180" tstype:"number | null"`
	// HouseholdName is what the household is called: 1 to 40 characters after
	// it is cleaned (outer spaces cut, inner runs of spaces made one), or ""
	// to clear it. Left out, it is kept.
	HouseholdName *string `json:"householdName,omitempty" maxLength:"200"`
	// OnboardingStep moves first-time setup: among household, family and
	// screen either way, and to done, which is final.
	OnboardingStep *string `json:"onboardingStep,omitempty" enum:"household,family,screen,done" tstype:"'household' | 'family' | 'screen' | 'done'"`
	// ClearPlace removes the stored place. It cannot be sent with a place.
	ClearPlace bool `json:"clearPlace,omitempty"`
	// PhoneQuietHours is sent whole. Left out, the window is kept.
	PhoneQuietHours *PhoneQuietHours `json:"phoneQuietHours,omitempty"`
}

// ScreenLock is the request body for PUT /api/v1/session/lock.
type ScreenLock struct {
	// IsLocked locks this screen, or unlocks it.
	IsLocked bool `json:"isLocked"`
}

// SetupCheckInput is the request body for POST /api/v1/session/setup/check.
type SetupCheckInput struct {
	// SetupCode is the code the server printed. Case, spaces and dashes do not
	// matter.
	SetupCode string `json:"setupCode" minLength:"12" maxLength:"16"`
}

// SetupCheck is the answer from POST /api/v1/session/setup/check: which form
// the screen shows next.
type SetupCheck struct {
	// FirstParent is new when nobody can sign in yet (the person names
	// themselves and picks a PIN), or existing when a parent has a PIN (the
	// person types it).
	FirstParent string `json:"firstParent" enum:"new,existing" tstype:"'new' | 'existing'"`
}

// SetupInput is the request body for POST /api/v1/session/setup.
type SetupInput struct {
	SetupCode string `json:"setupCode" minLength:"12" maxLength:"16"`
	// Name is the first parent's name. Sent when firstParent is new; ignored
	// otherwise.
	Name string `json:"name,omitempty" minLength:"1" maxLength:"60"`
	// Color is the new parent's color, a lower-case hex such as "#9ec9ff", the
	// same as a person's color elsewhere. Left out, the parent gets the next
	// default. Sent when firstParent is new; ignored otherwise. A color
	// someone else already has is refused.
	Color string `json:"color,omitempty" pattern:"^#[0-9a-f]{6}$"`
	// Timezone is the household's IANA zone, such as "America/Chicago". Sent
	// when firstParent is new, it is set with the first parent; left out, the
	// default stays. Ignored when a parent already exists.
	Timezone string `json:"timezone,omitempty" maxLength:"64"`
	// HouseholdName is what the household is called, cleaned as for PUT
	// /settings. Sent when firstParent is new; ignored otherwise, so a screen
	// joining a household never renames it. Over 40 characters or with no
	// letter or digit is a 422, answered before the code is looked at.
	HouseholdName string `json:"householdName,omitempty" maxLength:"200"`
	// PIN is the new parent's PIN when firstParent is new, or an existing
	// parent's PIN when it is existing. A new one is 4 to 8 digits; for an
	// existing parent any other digits are a wrong guess.
	PIN string `json:"pin" pattern:"^[0-9]{1,64}$"`
	// DeviceName is what this screen is called.
	DeviceName string `json:"deviceName" minLength:"1" maxLength:"60"`
	Kind       string `json:"kind" enum:"wall,browser" tstype:"'wall' | 'browser'"`
}
