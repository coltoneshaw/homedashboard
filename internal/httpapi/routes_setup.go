package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// setupWrongCode is the one thing told for every setup code that does not
// work: wrong, lapsed, dead from guesses, none issued, and a device already
// there.
const setupWrongCode = "That code does not work. Use the newest one the server printed."

// registerSetup wires first boot: the setup code the server prints, and the
// two public routes that spend it.
func (s *Server) registerSetup(api huma.API) {
	huma.Register(api, kit.Op("check-setup-code", http.MethodPost, "/session/setup/check", "Look at a setup code",
		"Session", auth.CapPublic,
		kit.Describe("For a browser that is not enrolled. Says which form comes next, without using the code up: "+
			"`new` when nobody can sign in yet, `existing` when a parent has a PIN. The code is the one the server "+
			"printed in its log or terminal. A wrong code, a lapsed one and none issued all answer the same 404; "+
			"five wrong from one address in fifteen minutes is a 429, with Retry-After. 409 on an enrolled screen."),
		kit.Quiet("looking at a code changes nothing")),
		s.checkSetupCode)

	huma.Register(api, kit.Op("finish-setup", http.MethodPost, "/session/setup", "Set up this screen with the setup code",
		"Session", auth.CapPublic, kit.Status(http.StatusCreated),
		kit.Describe("Spends the setup code. This browser becomes a device, and a parent is signed in on it: made "+
			"from `name` and `pin` when firstParent is `new`, or the existing parent whose PIN is sent. Sets "+
			"`hd_device` and `hd_pin`. The code is checked before anything else. 404 and 429 as for a check; 401 for "+
			"a PIN that is no parent's, which counts toward the address's five; 409 for a name taken or an "+
			"enrolled screen."),
		kit.Tells("device.created", "devices")),
		s.finishSetup)
}

func (s *Server) checkSetupCode(ctx context.Context, in *struct{ Body wire.SetupCheckInput }) (*struct{ Body wire.SetupCheck }, error) {
	if auth.IdentityFrom(ctx).Device != nil {
		return nil, kit.Fail(ctx, s.log, kit.Refuse("This screen is already set up."))
	}
	mode, err := s.auth.SetupCheck(ctx, clientAddr(ctx), in.Body.SetupCode)
	if told := setupFailed(err); told != nil {
		return nil, told
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &struct{ Body wire.SetupCheck }{Body: wire.SetupCheck{FirstParent: string(mode)}}, nil
}

// setupFailed is what a setup caller is told when the code did not go
// through, or nil when the failure is not about the code.
func setupFailed(err error) error {
	if limit := limited(err); limit != nil {
		return limit
	}
	if errors.Is(err, auth.ErrSetupNotFound) {
		return kit.Missing(setupWrongCode)
	}
	return nil
}

type finishSetupOutput struct {
	SetCookie []string `header:"Set-Cookie"`
	Body      wire.Session
}

func (s *Server) finishSetup(ctx context.Context, in *struct{ Body wire.SetupInput }) (*finishSetupOutput, error) {
	if auth.IdentityFrom(ctx).Device != nil {
		return nil, kit.Fail(ctx, s.log, kit.Refuse("This screen is already set up."))
	}
	b := in.Body
	// The name is checked before the code is looked at, so a bad one spends
	// nothing and counts as no guess.
	name, err := cleanHouseholdName(b.HouseholdName)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	res, err := s.auth.SetupFinish(ctx, clientAddr(ctx), auth.SetupInput{
		Code: b.SetupCode, Name: b.Name, Color: b.Color, Timezone: b.Timezone, HouseholdName: name, PIN: b.PIN, DeviceName: b.DeviceName, DeviceKind: b.Kind,
	})
	if told := setupFailed(err); told != nil {
		return nil, told
	}
	switch {
	case errors.Is(err, auth.ErrSetupWrongPIN):
		return nil, kit.Fail(ctx, s.log, kit.Unauthorized("Wrong PIN."))
	case errors.Is(err, auth.ErrSetupName):
		return nil, kit.Fail(ctx, s.log, kit.Invalid("Name cannot be blank."))
	case errors.Is(err, auth.ErrSetupZone):
		return nil, kit.Fail(ctx, s.log, kit.Invalid(dates.ZoneSentence))
	case errors.Is(err, auth.ErrSetupColorTaken):
		return nil, kit.Fail(ctx, s.log, kit.RefuseAs("color_taken", "Someone else is already that color."))
	case errors.Is(err, auth.ErrSetupDeviceName):
		return nil, kit.Fail(ctx, s.log, kit.Invalid("The screen needs a name."))
	case errors.Is(err, auth.ErrInvalidPIN):
		return nil, kit.Fail(ctx, s.log, kit.Invalid("A PIN is 4 to 8 digits."))
	case errors.Is(err, auth.ErrPinTaken):
		return nil, kit.Fail(ctx, s.log, kit.Refuse("Someone else already has that PIN."))
	case errors.Is(err, auth.ErrSetupPersonTaken):
		return nil, kit.Fail(ctx, s.log, kit.RefuseAs("name_taken", "Someone already has that name."))
	case errors.Is(err, auth.ErrSetupDeviceTaken):
		return nil, kit.Fail(ctx, s.log, kit.RefuseAs("device_name_taken", "Another screen already has that name."))
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}

	id := auth.Identity{
		Principal: auth.Principal{
			Kind: auth.KindPIN, DeviceID: res.Device.ID, PersonID: res.Person.ID, Role: res.Person.Role,
		},
		Device:     &res.Device,
		PinSession: &res.Session,
	}
	body, err := s.toWireSession(ctx, id)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	s.recordSetup(ctx, res)
	return &finishSetupOutput{
		SetCookie: []string{s.auth.DeviceCookie(res.DeviceToken).String(), s.auth.PinCookie(res.PinToken).String()},
		Body:      body,
	}, nil
}

// recordSetup writes the setup into Admin's log: who is the first parent and
// which screen. Never the code.
func (s *Server) recordSetup(ctx context.Context, res auth.SetupResult) {
	err := kit.Record(context.WithoutCancel(ctx), s.home, kit.Entry{
		Source: kit.SourceAPI, Module: platformModule, Kind: "setup_finished", Subject: res.Device.Name,
		Title:  strings.TrimSpace(res.Person.Name) + " set up " + res.Device.Name + " with the setup code",
		Detail: "The setup code from the server's log was used.",
		Facts:  []kit.Fact{{Label: "Asked", Value: s.clock.Now().Format(time.RFC3339)}},
	})
	if err != nil {
		kit.Log(ctx, s.log).Error("could not write the setup into the log", "error", err)
	}
}
