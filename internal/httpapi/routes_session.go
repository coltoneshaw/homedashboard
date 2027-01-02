package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/push"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerSession wires who-am-I, device enrollment and the PIN session.
func (s *Server) registerSession(api huma.API) {
	huma.Register(api, kit.Op("get-session", http.MethodGet, "/session", "Who is asking, and what the shell needs to draw",
		"Session", auth.CapPublic,
		kit.Describe("Also renews the device cookie, so an enrolled screen that is opened now and then stays enrolled. "+
			"A wall while the household is away is sent only `authenticated`, `kind`, `deviceId`, `deviceKind`, `isLocked`, "+
			"`canAdmin`, `away`, `serverTime`, `timezone`, `idleSeconds`, `pinIdleSeconds`, `layoutMode`, `colorScheme` and `version`.")),
		s.getSession)

	huma.Register(api, kit.Op("enroll-device", http.MethodPost, "/session/device", "Enroll this browser as a device",
		"Session", auth.CapPublic, kit.EvenLocked(),
		kit.Describe("Redeems the code from an enroll link, which works once and for an hour, and sets the `hd_device` cookie to a new token of its own. A used, expired or unknown code all answer the same 401. It works on a locked screen too: opening a new link is how a screen is replaced."), kit.Tells("device.enrolled", push.Topic)),
		s.enrollDevice)

	huma.Register(api, kit.Op("start-pin-session", http.MethodPost, "/session/pin", "Sign in with a PIN",
		"Session", auth.CapWall, kit.EvenLocked(),
		kit.Describe("Nobody says who they are first: no two people share a PIN, so the PIN says it. Only on an "+
			"enrolled device: a PIN never works without a device token. Sets the `hd_pin` cookie. With `personId`, "+
			"only that person's PIN opens it: anyone else's is wrong, and 409 says that person has no PIN. Answers 401 for "+
			"a PIN that is nobody's, 403 for a right one that is not a parent's when `parentOnly` is set, and "+
			"429, with Retry-After, while the device is locked out: 5 wrong in 15 minutes or 20 in a day."), kit.Quiet("who a screen is changes nothing another screen shows")),
		s.startPinSession)

	huma.Register(api, kit.Op("start-face-session", http.MethodPost, "/session/face", "Sign in the person whose face was tapped",
		"Session", auth.CapWall, kit.EvenLocked(),
		kit.Describe("For a kid with no PIN, at the wall: the same session a PIN opens, with no PIN. Sets the `hd_pin` "+
			"cookie. Only on an enrolled screen (403 otherwise). Answers 409, with a sentence, for a person who is not "+
			"active, a screen that is not the wall, a parent, and anyone who has a PIN: each of them types a PIN."),
		kit.Quiet("who a screen is changes nothing another screen shows")),
		s.startFaceSession)

	huma.Register(api, kit.Op("end-pin-session", http.MethodDelete, "/session/pin", "Sign the person out", "Session",
		auth.CapWall, kit.EvenLocked(), kit.Describe("Clears the `hd_pin` cookie. The device stays enrolled."), kit.Quiet("who a screen is changes nothing another screen shows")),
		s.endPinSession)

	huma.Register(api, kit.Op("put-screen-lock", http.MethodPut, "/session/lock", "Lock this screen, or unlock it",
		"Session", auth.CapParent,
		kit.Describe("Kid lock. A locked screen shows everything, and answers 423 to any change that does not "+
			"come from a parent. It is kept against the device, so it survives a reload, and it never ends by itself."), kit.Tells("screen.lock.changed", "session")),
		s.putScreenLock)
}

type sessionOutput struct {
	SetCookie []string `header:"Set-Cookie"`
	Body      wire.Session
}

type cookieOutput struct {
	SetCookie []string `header:"Set-Cookie"`
}

type getSessionInput struct {
	DeviceToken string `cookie:"hd_device" doc:"The device token, when this browser is enrolled."`
}

func (s *Server) getSession(ctx context.Context, in *getSessionInput) (*sessionOutput, error) {
	id := auth.IdentityFrom(ctx)
	body, err := s.toWireSession(ctx, id)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := &sessionOutput{Body: body}
	if id.Device != nil && in.DeviceToken != "" {
		// A browser caps a cookie's life; asking who you are starts it again.
		out.SetCookie = []string{s.auth.DeviceCookie(in.DeviceToken).String()}
	}
	return out, nil
}

// toWireSession describes an identity to the browser, with the household and
// device settings the shell needs before it draws anything.
func (s *Server) toWireSession(ctx context.Context, id auth.Identity) (wire.Session, error) {
	if !id.Principal.Authenticated() {
		// A browser nobody has set up learns nothing about the household:
		// not its zone, its address, how many screens it has.
		return wire.Session{
			Kind: string(auth.KindNone), ServerTime: s.clock.Now(), LayoutMode: "auto", ColorScheme: "auto",
			Version: s.version,
		}, nil
	}
	local, err := home.LocalNow(ctx, s.home)
	if err != nil {
		return wire.Session{}, err
	}
	p := id.Principal
	out := wire.Session{
		Authenticated:  p.Authenticated(),
		Kind:           string(p.Kind),
		CanAdmin:       p.Parent(),
		Away:           local.Settings.AwaySince != nil,
		ServerTime:     s.clock.Now(),
		ClockFrozen:    clock.IsFixed(s.clock),
		Timezone:       local.Settings.Timezone,
		HouseholdName:  local.Settings.HouseholdName,
		IdleSeconds:    local.Settings.IdleSeconds,
		PinIdleSeconds: int(s.auth.PinIdleTimeout().Seconds()),
		LayoutMode:     "auto",
		ColorScheme:    "auto",
		PublicURL:      s.auth.PublicURL(),
		Version:        s.version,
	}
	if d := id.Device; d != nil {
		out.DeviceID = kit.Ptr(d.ID)
		out.DeviceName = kit.Ptr(d.Name)
		out.DeviceKind = kit.Ptr(d.Kind)
		out.IsLocked = d.LockedAt != nil
		out.LayoutMode = d.LayoutMode
		out.ColorScheme = d.ColorScheme
		if d.IdleSeconds != nil {
			out.IdleSeconds = *d.IdleSeconds
		}
	}
	if p.Parent() {
		out.OnboardingStep = local.Settings.OnboardingStep
		out.OnboardingPending = local.Settings.OnboardingStep != store.OnboardingDone
	}
	if p.PersonID != 0 {
		out.PersonID = kit.Ptr(p.PersonID)
	}
	if p.Role != "" {
		out.Role = kit.Ptr(p.Role)
	}
	if id.PinSession != nil {
		out.PinExpiresAt = kit.Ptr(id.PinSession.ExpiresAt)
	}
	return out, nil
}

// enrollRefused is the one answer to a link that cannot be used.
const enrollRefused = "That link does not work any more. Ask a parent for a new one."

type enrollDeviceInput struct {
	Body wire.EnrollDevice
}

func (s *Server) enrollDevice(ctx context.Context, in *enrollDeviceInput) (*cookieOutput, error) {
	// Anything outside the token alphabet is refused as a wrong token is:
	// the same answer, so it tells nothing.
	if !auth.IsTokenText(in.Body.Token) {
		return nil, kit.Fail(ctx, s.log, kit.Unauthorized(enrollRefused))
	}
	// A locked screen keeps its lock when it takes a link for another device.
	id := auth.IdentityFrom(ctx)
	carryLock := id.Device != nil && id.Device.LockedAt != nil
	device, token, err := s.auth.EnrollDevice(ctx, in.Body.Token, carryLock)
	if errors.Is(err, store.ErrNotFound) {
		return nil, kit.Fail(ctx, s.log, kit.Unauthorized(enrollRefused))
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	push.Ended(ctx, &device)
	return &cookieOutput{SetCookie: []string{s.auth.DeviceCookie(token).String()}}, nil
}

type startPinSessionInput struct {
	Body wire.StartPinSession
}

func (s *Server) startPinSession(ctx context.Context, in *startPinSessionInput) (*sessionOutput, error) {
	id := auth.IdentityFrom(ctx)
	if id.Device == nil || id.Principal.Kind == auth.KindSSO {
		// Signed in through the proxy, or a service token: the proxy says
		// who, even on an enrolled screen, so a PIN session has no place.
		return nil, kit.Fail(ctx, s.log, kit.Forbidden("A PIN only works on an enrolled screen."))
	}

	var (
		token string
		sess  store.PinSession
		err   error
	)
	if in.Body.PersonID != 0 {
		token, sess, err = s.auth.StartPINFor(ctx, id.Device.ID, in.Body.PersonID, in.Body.PIN)
	} else {
		token, sess, err = s.auth.StartPIN(ctx, id.Device.ID, in.Body.PIN, in.Body.ParentOnly)
	}
	if errors.Is(err, auth.ErrGuessBusy) {
		kit.Log(ctx, s.log).Warn("a PIN guess could not take its lock", "error", err)
		return nil, kit.Fail(ctx, s.log, kit.TryLaterAfter(guessBusy, time.Second))
	}
	if errors.Is(err, auth.ErrScreenGone) {
		return nil, kit.Fail(ctx, s.log, kit.Unauthorized(screenGone))
	}
	if errors.Is(err, auth.ErrNoPIN) {
		return nil, kit.Fail(ctx, s.log, kit.Refuse("That person has no PIN yet. A parent can set one in Admin."))
	}
	if errors.Is(err, store.ErrNotFound) {
		return nil, kit.Fail(ctx, s.log, kit.Missing("That person is not here."))
	}
	if refusal := pinRefusalError(err); refusal != nil {
		return nil, refusal
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}

	return s.signedIn(ctx, id, token, sess)
}

// signedIn answers a session just opened on the caller's device: the
// cookie that carries it, and who the screen now is.
func (s *Server) signedIn(ctx context.Context, id auth.Identity, token string, sess store.PinSession) (*sessionOutput, error) {
	signedIn := auth.Identity{
		Principal: auth.Principal{
			Kind: auth.KindPIN, DeviceID: id.Device.ID, PersonID: sess.PersonID, Role: sess.PersonRole,
		},
		Device:     id.Device,
		PinSession: &sess,
	}
	body, err := s.toWireSession(ctx, signedIn)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &sessionOutput{SetCookie: []string{s.auth.PinCookie(token).String()}, Body: body}, nil
}

type startFaceSessionInput struct {
	Body wire.StartFaceSession
}

func (s *Server) startFaceSession(ctx context.Context, in *startFaceSessionInput) (*sessionOutput, error) {
	id := auth.IdentityFrom(ctx)
	if id.Device == nil || id.Principal.Kind == auth.KindSSO {
		// Signed in through the proxy, or a service token: the proxy says
		// who, even on an enrolled screen.
		return nil, kit.Fail(ctx, s.log, kit.Forbidden("A face only works on an enrolled screen."))
	}

	token, sess, err := s.auth.StartFace(ctx, id.Device.ID, in.Body.PersonID)
	err = kit.When(err, auth.ErrFaceGone, "That person is not here any more.")
	err = kit.When(err, auth.ErrFaceNotWall, "On this screen you need a PIN.")
	err = kit.When(err, auth.ErrFaceParent, "A parent needs a PIN.")
	err = kit.When(err, auth.ErrFaceHasPIN, "Type your PIN.")
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return s.signedIn(ctx, id, token, sess)
}

func (s *Server) endPinSession(ctx context.Context, _ *struct{}) (*cookieOutput, error) {
	if sess := auth.IdentityFrom(ctx).PinSession; sess != nil {
		if err := s.auth.EndPinSession(ctx, sess.ID); err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
	}
	// Cleared even when there was no session: the cookie may be a stale one.
	return &cookieOutput{SetCookie: []string{s.auth.ClearPinCookie().String()}}, nil
}

type screenLockInput struct {
	Body wire.ScreenLock
}

type lockedSessionOutput struct {
	Body wire.Session
}

func (s *Server) putScreenLock(ctx context.Context, in *screenLockInput) (*lockedSessionOutput, error) {
	id := auth.IdentityFrom(ctx)
	if id.Device == nil || id.Principal.Kind == auth.KindSSO {
		// A parent through the proxy, or a service token: only a parent
		// signed in on the screen itself locks it.
		return nil, kit.Fail(ctx, s.log, home.Refused{Msg: "Only an enrolled screen can be locked."})
	}
	device, err := s.db.DeviceSetLocked(ctx, id.Device.ID, in.Body.IsLocked)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	id.Device = &device
	body, err := s.toWireSession(ctx, id)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	// Another tab on the same screen asks who it is again.

	return &lockedSessionOutput{Body: body}, nil
}
