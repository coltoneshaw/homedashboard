// Package houselink is the Home Assistant link's messages as Go types: every
// message both ways, a strict decoder and the rules each message is held to
// (docs/house-link.md, recorded in docs/house-link/v1.json). It holds no
// route, no websocket and no hub, and it reads no database: a frame goes in,
// a checked message or a RefusalError with its close code comes out.
package houselink

import (
	"fmt"
)

// Protocol is the version of the link this package speaks.
const Protocol = 1

// The read limits of section 12. The wall sets one before it reads each
// frame, so an oversized frame is never held whole.
const (
	// FrameBytes is the read limit for every frame by default.
	FrameBytes = 64 << 10
	// SnapshotBytes is the read limit for the first frame after welcome,
	// which must be the snapshot.
	SnapshotBytes = 1 << 20
	// PictureBytes is the most picture an answer may carry, once decoded.
	PictureBytes = 2 << 20
	// PictureFrameBytes is the read limit for the next frame while a
	// picture command waits: PictureBytes as base64 (2796204 bytes) and
	// 4 KiB for the answer around it.
	PictureFrameBytes = (PictureBytes+2)/3*4 + 4<<10
)

// The other limits of section 12 that welcome sends.
const (
	// MaxThings is the most things a snapshot holds, and the wall knows at once.
	MaxThings = 500
	// MaxAreas is the most areas a snapshot or an areas message holds.
	MaxAreas = 200
	// StatesPerSecond is the steady rate of state messages.
	StatesPerSecond = 20
	// StatesBurst is the most state messages in a burst.
	StatesBurst = 100
	// MaxNesting is the deepest a message may nest objects and arrays.
	MaxNesting = 6
	// DeadlineSeconds is how long the wall waits on a command's answer.
	DeadlineSeconds = 10
	// HeartbeatSeconds is how often the wall pings the link.
	HeartbeatSeconds = 30
)

// Limits is welcome's limits: what the integration must keep to.
type Limits struct {
	FrameBytes        int `json:"frameBytes"`
	SnapshotBytes     int `json:"snapshotBytes"`
	PictureBytes      int `json:"pictureBytes"`
	PictureFrameBytes int `json:"pictureFrameBytes"`
	Things            int `json:"things"`
	Areas             int `json:"areas"`
	StatesPerSecond   int `json:"statesPerSecond"`
	StatesBurst       int `json:"statesBurst"`
}

// CurrentLimits is the limits this wall sends in welcome.
func CurrentLimits() Limits {
	return Limits{
		FrameBytes:        FrameBytes,
		SnapshotBytes:     SnapshotBytes,
		PictureBytes:      PictureBytes,
		PictureFrameBytes: PictureFrameBytes,
		Things:            MaxThings,
		Areas:             MaxAreas,
		StatesPerSecond:   StatesPerSecond,
		StatesBurst:       StatesBurst,
	}
}

// CloseCode is a websocket close code of section 14.
type CloseCode int

// The close codes of section 14.
const (
	// CloseNormal is a normal close: the wall is stopping or House is off.
	CloseNormal CloseCode = 1000
	// CloseRevoked says the token was revoked.
	CloseRevoked CloseCode = 4001
	// CloseVersion says the two share no version.
	CloseVersion CloseCode = 4002
	// CloseAlreadyLinked says another link is open.
	CloseAlreadyLinked CloseCode = 4003
	// CloseTooBig says a frame, a picture, the things or the areas were too big.
	CloseTooBig CloseCode = 4004
	// CloseTooFast says the states came too fast.
	CloseTooFast CloseCode = 4005
	// CloseNotProtocol says the message was not the protocol.
	CloseNotProtocol CloseCode = 4006
)

// The error codes the wall sends before a 4xxx close, one for each code.
const (
	ErrorRevoked       = "revoked"
	ErrorVersion       = "version"
	ErrorAlreadyLinked = "already_linked"
	ErrorTooBig        = "too_big"
	ErrorTooFast       = "too_fast"
	ErrorNotProtocol   = "not_protocol"
)

// errorCodes maps each error code to its close code.
var errorCodes = map[string]CloseCode{
	ErrorRevoked:       CloseRevoked,
	ErrorVersion:       CloseVersion,
	ErrorAlreadyLinked: CloseAlreadyLinked,
	ErrorTooBig:        CloseTooBig,
	ErrorTooFast:       CloseTooFast,
	ErrorNotProtocol:   CloseNotProtocol,
}

// ErrorCodeFor is the error code the wall sends before closing with c, and
// false for a code that has none.
func ErrorCodeFor(c CloseCode) (string, bool) {
	for word, code := range errorCodes {
		if code == c {
			return word, true
		}
	}
	return "", false
}

// RefusalError is a message the link does not take, and the close code it ends
// the link with. Reason is a plain sentence for the error message: it never
// names a thing, an area or anything else of the household's.
type RefusalError struct {
	Close  CloseCode
	Reason string
}

// Error says why, with the close code.
func (r *RefusalError) Error() string {
	return fmt.Sprintf("houselink: %d: %s", r.Close, r.Reason)
}

// notProtocol is a 4006 refusal.
func notProtocol(reason string) *RefusalError {
	return &RefusalError{Close: CloseNotProtocol, Reason: reason}
}

// tooBig is a 4004 refusal.
func tooBig(reason string) *RefusalError {
	return &RefusalError{Close: CloseTooBig, Reason: reason}
}

// Direction is which way a message goes.
type Direction string

// The two directions.
const (
	// Up is from the integration to the wall.
	Up Direction = "up"
	// Down is from the wall to the integration.
	Down Direction = "down"
)
