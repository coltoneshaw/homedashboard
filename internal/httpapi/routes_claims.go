package httpapi

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// wrongCodeSentence is the one thing a parent is told for every code that
// does not work: unknown, lapsed, already claimed and malformed alike.
const wrongCodeSentence = "That code does not work. Check the screen."

// registerClaims wires claiming a screen with a code: the screen's three
// public routes and the parent's two.
func (s *Server) registerClaims(api huma.API) {
	huma.Register(api, kit.Op("start-device-claim", http.MethodPost, "/session/claim", "Ask for a code to claim this screen",
		"Session", auth.CapPublic, kit.Status(http.StatusCreated),
		kit.Describe("For a browser that is not enrolled. Answers with a short code to show and sets the `hd_claim` "+
			"cookie, which holds the secret that makes this browser the screen the code names. Asking again replaces "+
			"the claim this browser holds. 409 on an enrolled screen; 429, with Retry-After, past two live codes "+
			"for the address or fifty in the house."),
		kit.Quiet("a code nobody has typed changes nothing a screen shows")),
		s.startDeviceClaim)

	huma.Register(api, kit.Op("get-device-claim", http.MethodGet, "/session/claim", "Where this screen's claim stands",
		"Session", auth.CapPublic,
		kit.Describe("Keyed by the `hd_claim` cookie. No cookie, an unknown secret, a lapsed claim and a finished one "+
			"all answer `gone`, with 200.")),
		s.getDeviceClaim)

	huma.Register(api, kit.Op("finish-device-claim", http.MethodPost, "/session/claim/finish", "Take the device a parent claimed",
		"Session", auth.CapPublic,
		kit.Describe("Gives the claimed device a new token, sets `hd_device` and clears `hd_claim`. Works once. Every "+
			"failure answers the same 401."),
		kit.Tells("device.enrolled", "devices")),
		s.finishDeviceClaim)

	huma.Register(api, kit.Op("check-device-claim", http.MethodPost, "/devices/claims/check", "Look at a screen's code",
		"Devices", auth.CapParent,
		kit.Describe("Shows which browser asked, when, and whether from the parent's network, without claiming it. "+
			"A wrong code is a 404 and counts against the parent: five in fifteen minutes is a 429. Needs a parent who "+
			"is a person."),
		kit.Quiet("looking at a code changes nothing")),
		s.checkDeviceClaim)

	huma.Register(api, kit.Op("claim-device", http.MethodPost, "/devices/claims", "Add a screen by its code",
		"Devices", auth.CapParent, kit.Status(http.StatusCreated),
		kit.Describe("Makes the device now; the screen takes it when it finishes. 404 and 429 as for a check, 409 for "+
			"a name another screen has. Needs a parent who is a person: a service token gets 403. Written to the log."),
		kit.Tells("device.created", "devices")),
		s.claimDevice)
}

// clientAddr is the address of the request as an IP, or the unspecified
// address when it is not one, so every such request shares one bucket.
func clientAddr(ctx context.Context) netip.Addr {
	addr, err := netip.ParseAddr(kit.ClientIP(ctx))
	if err != nil {
		return netip.IPv4Unspecified()
	}
	return addr.Unmap()
}

// limited turns a *auth.ClaimLimitError into a 429 with Retry-After.
func limited(err error) error {
	limit, ok := errors.AsType[*auth.ClaimLimitError](err)
	if !ok {
		return nil
	}
	seconds := int(math.Ceil(limit.RetryAfter.Seconds()))
	return huma.ErrorWithHeaders(huma.Error429TooManyRequests(limit.Error()),
		http.Header{"Retry-After": {strconv.Itoa(seconds)}})
}

type startDeviceClaimInput struct {
	UserAgent   string `header:"User-Agent"`
	ClaimSecret string `cookie:"hd_claim" doc:"The secret of the claim this browser already holds."`
}

type startDeviceClaimOutput struct {
	SetCookie []string `header:"Set-Cookie"`
	Body      wire.DeviceClaim
}

func (s *Server) startDeviceClaim(ctx context.Context, in *startDeviceClaimInput) (*startDeviceClaimOutput, error) {
	if auth.IdentityFrom(ctx).Device != nil {
		return nil, huma.Error409Conflict("This screen is already set up.")
	}
	claim, err := s.auth.ClaimStart(ctx, clientAddr(ctx), auth.Browser(in.UserAgent), in.ClaimSecret)
	if limit := limited(err); limit != nil {
		return nil, limit
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	left := claim.ExpiresAt.Sub(s.clock.Now())
	return &startDeviceClaimOutput{
		SetCookie: []string{s.auth.ClaimCookie(claim.Secret, left).String()},
		Body:      wire.DeviceClaim{Code: claim.Code, ExpiresAt: claim.ExpiresAt, PollSeconds: auth.ClaimPollSeconds},
	}, nil
}

type claimSecretInput struct {
	ClaimSecret string `cookie:"hd_claim" doc:"The secret of this browser's claim."`
}

type deviceClaimStateOutput struct {
	Body wire.DeviceClaimState
}

func (s *Server) getDeviceClaim(ctx context.Context, in *claimSecretInput) (*deviceClaimStateOutput, error) {
	state, expires, err := s.auth.ClaimPoll(ctx, in.ClaimSecret)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := &deviceClaimStateOutput{Body: wire.DeviceClaimState{State: string(state)}}
	if state != auth.ClaimGone {
		out.Body.ExpiresAt = &expires
	}
	return out, nil
}

func (s *Server) finishDeviceClaim(ctx context.Context, in *claimSecretInput) (*cookieOutput, error) {
	_, token, err := s.auth.ClaimFinish(ctx, in.ClaimSecret)
	if errors.Is(err, store.ErrNotFound) {
		return nil, huma.Error401Unauthorized("This code ran out. Ask for a new one.")
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &cookieOutput{SetCookie: []string{
		s.auth.DeviceCookie(token).String(), s.auth.ClearClaimCookie().String(),
	}}, nil
}

// claimant is the parent doing a claim: a person, so the log can say who.
func claimant(ctx context.Context) (int64, error) {
	p := auth.From(ctx)
	if p.PersonID == 0 {
		return 0, huma.Error403Forbidden("Adding a screen by code needs a parent signed in as themselves.")
	}
	return p.PersonID, nil
}

// claimFailed is what a parent is told when a code did not go through, or nil
// when the failure is not about the code.
func claimFailed(err error) error {
	if limit := limited(err); limit != nil {
		return limit
	}
	if errors.Is(err, auth.ErrClaimNotFound) || errors.Is(err, store.ErrNotFound) {
		return huma.Error404NotFound(wrongCodeSentence)
	}
	if errors.Is(err, auth.ErrClaimOtherNetwork) {
		return huma.Error403Forbidden("That screen is on another network. Set it up from there.")
	}
	return nil
}

type deviceClaimPreviewOutput struct {
	Body wire.DeviceClaimPreview
}

func toWireClaimPreview(p auth.ClaimPreview) wire.DeviceClaimPreview {
	return wire.DeviceClaimPreview{
		Browser: p.Browser, AskedAt: p.AskedAt, ExpiresAt: p.ExpiresAt, SameNetwork: p.SameNetwork,
	}
}

type checkDeviceClaimInput struct {
	Body wire.DeviceClaimCheckInput
}

func (s *Server) checkDeviceClaim(ctx context.Context, in *checkDeviceClaimInput) (*deviceClaimPreviewOutput, error) {
	person, err := claimant(ctx)
	if err != nil {
		return nil, err
	}
	preview, err := s.auth.ClaimCheck(ctx, person, clientAddr(ctx), in.Body.Code)
	if err != nil {
		if told := claimFailed(err); told != nil {
			return nil, told
		}
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &deviceClaimPreviewOutput{Body: toWireClaimPreview(preview)}, nil
}

type claimDeviceInput struct {
	Body wire.DeviceClaimInput
}

type claimedDeviceOutput struct {
	Body wire.Device
}

func (s *Server) claimDevice(ctx context.Context, in *claimDeviceInput) (*claimedDeviceOutput, error) {
	person, err := claimant(ctx)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Body.Name)
	if name == "" {
		return nil, huma.Error422UnprocessableEntity("name cannot be blank")
	}
	device, preview, err := s.auth.ClaimDevice(ctx, person, clientAddr(ctx), in.Body.Code,
		store.DeviceParams{Name: name, Kind: in.Body.Kind})
	if err != nil {
		if told := claimFailed(err); told != nil {
			return nil, told
		}
		return nil, kit.Fail(ctx, s.log, kit.When(err, store.ErrConflict, "Another screen already has that name."))
	}
	s.recordClaim(ctx, person, device, preview)
	return &claimedDeviceOutput{Body: toWireDevice(device)}, nil
}

// recordClaim writes the claim into Admin's log: who added which screen, and
// whether it asked from another network. Never the code.
func (s *Server) recordClaim(ctx context.Context, personID int64, device store.Device, preview auth.ClaimPreview) {
	who := "A parent"
	if person, err := s.db.PersonGet(ctx, personID); err == nil {
		who = person.Name
	}
	network := "same"
	if !preview.SameNetwork {
		network = "other"
	}
	err := kit.Record(context.WithoutCancel(ctx), s.home, kit.Entry{
		Source: kit.SourceAPI, Module: platformModule, Kind: "device_claimed", Subject: device.Name,
		Title:  who + " added " + device.Name + " by code",
		Detail: "The screen asked with " + preview.Browser + ".",
		Facts: []kit.Fact{
			{Label: "Browser", Value: preview.Browser},
			{Label: "Network", Value: network},
			{Label: "Asked", Value: preview.AskedAt.Format(time.RFC3339)},
		},
	})
	if err != nil {
		s.log.Error("could not write a claim into the log", "error", err)
	}
}
