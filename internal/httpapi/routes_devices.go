package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/push"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerDevices wires the enrolled screens and the service tokens.
func (s *Server) registerDevices(api huma.API) {
	huma.Register(api, kit.Op("list-devices", http.MethodGet, "/devices", "The enrolled screens", "Devices",
		auth.CapParent), s.listDevices)
	huma.Register(api, kit.Op("create-device", http.MethodPost, "/devices", "Add a screen", "Devices", auth.CapParent,
		kit.Status(http.StatusCreated), kit.Describe("The enroll link is shown once. It works once, for an hour."), kit.Tells("device.created", "devices")), s.createDevice)
	huma.Register(api, kit.Op("update-device", http.MethodPut, "/devices/{id}", "Change a screen", "Devices",
		auth.CapParent, kit.Tells("device.updated", "devices", "session", push.Topic)), s.updateDevice)
	huma.Register(api, kit.Op("rotate-device-token", http.MethodPost, "/devices/{id}/rotate", "Give a screen a new token",
		"Devices", auth.CapParent, kit.Describe("The old token stops working at once. The new one is shown once."), kit.Tells("device.updated", "devices", push.Topic)),
		s.rotateDeviceToken)
	huma.Register(api, kit.Op("unlock-device-pin", http.MethodPost, "/devices/{id}/pin-unlock",
		"Let a screen take PINs again", "Devices", auth.CapParent,
		kit.Describe("Forgets the screen's wrong PINs, in the last 15 minutes and the last day, so PIN sign-in works "+
			"on it at once. A screen locked this way cannot unlock itself by PIN: a parent does it from another device. "+
			"404 for a screen that is not there."),
		kit.Tells("device.updated", "devices")), s.unlockDevicePIN)
	huma.Register(api, kit.Op("revoke-device", http.MethodDelete, "/devices/{id}", "Remove a screen", "Devices",
		auth.CapParent, kit.Tells("device.revoked", "devices", "session", push.Topic)), s.revokeDevice)

	huma.Register(api, kit.Op("list-api-tokens", http.MethodGet, "/tokens", "The service tokens", "Devices",
		auth.CapParent), s.listAPITokens)
	huma.Register(api, kit.Op("create-api-token", http.MethodPost, "/tokens", "Make a service token", "Devices",
		auth.CapParent, kit.NeedsPIN(kit.EveryTime), kit.Status(http.StatusCreated), kit.Describe("The secret is shown once."), kit.Tells("token.created", "tokens")), s.createAPIToken)
	huma.Register(api, kit.Op("revoke-api-token", http.MethodDelete, "/tokens/{id}", "Revoke a service token", "Devices",
		auth.CapParent, kit.Tells(tokenRevokedEvent, "tokens")), s.revokeAPIToken)
}

func toWireDevice(d store.Device) wire.Device {
	return wire.Device{
		ID: d.ID, Name: d.Name, Kind: d.Kind, IdleSeconds: d.IdleSeconds, LayoutMode: d.LayoutMode,
		ColorScheme: d.ColorScheme, LastSeenAt: d.LastSeenAt, CreatedAt: d.CreatedAt,
	}
}

func deviceParams(in wire.DeviceInput) (store.DeviceParams, error) {
	name, err := kit.Name(in.Name)
	if err != nil {
		return store.DeviceParams{}, err
	}
	return store.DeviceParams{
		Name: name, Kind: in.Kind, IdleSeconds: in.IdleSeconds, LayoutMode: in.LayoutMode, ColorScheme: in.ColorScheme,
	}, nil
}

type devicesOutput struct {
	Body wire.DeviceList
}

func (s *Server) listDevices(ctx context.Context, _ *struct{}) (*devicesOutput, error) {
	devices, err := s.db.DeviceList(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	locks, err := s.auth.PinLocks(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := &devicesOutput{Body: wire.DeviceList{Devices: make([]wire.Device, 0, len(devices))}}
	for i := range devices {
		out.Body.Devices = append(out.Body.Devices, withPinLock(toWireDevice(devices[i]), locks))
	}
	return out, nil
}

// withPinLock says on a wire device when its screen takes PINs again, if it
// does not now. The list and every answer that carries one device use it.
func withPinLock(w wire.Device, locks map[int64]time.Time) wire.Device {
	if until, ok := locks[w.ID]; ok {
		w.PinLockedUntil = &until
	}
	return w
}

// wireDevice is one device as the wire has it, with its PIN lock filled in.
func (s *Server) wireDevice(ctx context.Context, d store.Device) (wire.Device, error) {
	locks, err := s.auth.PinLocks(ctx)
	if err != nil {
		return wire.Device{}, err
	}
	return withPinLock(toWireDevice(d), locks), nil
}

func (s *Server) unlockDevicePIN(ctx context.Context, in *kit.IDPath) (*deviceOutput, error) {
	device, err := s.auth.UnlockPIN(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	who := "A parent"
	if id := auth.From(ctx); id.PersonID != 0 {
		if person, err := s.db.PersonGet(ctx, id.PersonID); err == nil {
			who = person.Name
		}
	}
	err = kit.Record(context.WithoutCancel(ctx), s.home, kit.Entry{
		Source: kit.SourceAPI, Module: platformModule, Kind: "pin_unlocked", Subject: device.Name,
		Title: who + " unlocked PIN sign-in on " + device.Name,
	})
	if err != nil {
		kit.Log(ctx, s.log).Error("could not write a PIN unlock into the log", "error", err)
	}
	// The screen takes PINs again, so what told the parents it did not is stale.
	if err := kit.Clear(ctx, s.home, pinDayFullNotice, strconv.FormatInt(device.ID, 10)); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	w, err := s.wireDevice(ctx, device)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &deviceOutput{Body: w}, nil
}

// pinDayFullNotice is the parents' notice that a screen took a day of wrong
// PINs. Its subject is the device id.
const pinDayFullNotice = "admin.pinDayFull"

// pinDayFull writes into Admin's log that a screen took a day's worth of
// wrong PINs: which screen and how many, never a PIN or whose it might have
// been. The auth service calls it once per screen per day.
func (s *Server) pinDayFull(ctx context.Context, deviceID int64, misses int) {
	ctx = context.WithoutCancel(ctx)
	name := "A screen"
	if device, err := s.db.DeviceGet(ctx, deviceID); err == nil {
		name = device.Name
	}
	// The screen did it: whoever is signed in on it is not who typed.
	screen := auth.Principal{Kind: auth.KindDevice, DeviceID: deviceID}
	err := kit.Record(ctx, s.home, kit.Entry{
		Source: kit.SourceAPI, Module: platformModule, Kind: "pin_day_full", Subject: name, Actor: &screen,
		Title:  fmt.Sprintf("%s: %d wrong PINs in a day", name, misses),
		Detail: "PIN sign-in on this screen is locked. A parent can unlock it in Admin, Devices.",
		Code:   kit.CodeRateLimited, Refused: true,
		Facts: []kit.Fact{kit.Count("Wrong PINs", misses)},
	})
	if err != nil {
		kit.Log(ctx, s.log).Error("could not write a PIN lock into the log", "error", err)
	}
	// The notice is for parents only and never names a PIN or a person. It
	// goes when the window opens again; an unlock or removing the screen
	// takes it down sooner.
	notice := store.NoticeParams{
		Type: pinDayFullNotice, Subject: strconv.FormatInt(deviceID, 10),
		Title:  fmt.Sprintf("%s: %d wrong PINs today", name, misses),
		Detail: "PIN sign-in is locked on this screen. Unlock it in Admin, Devices.",
	}
	if locks, err := s.auth.PinLocks(ctx); err == nil {
		if until, ok := locks[deviceID]; ok {
			notice.ExpiresAt = &until
		}
	}
	if _, err := kit.Raise(ctx, s.home, notice, kit.ForParents()); err != nil {
		kit.Log(ctx, s.log).Error("could not raise a PIN lock notice", "error", err)
	}
}

type deviceInput struct {
	Body wire.DeviceInput
}

type deviceCreatedOutput struct {
	Body wire.DeviceCreated
}

func (s *Server) deviceCreated(ctx context.Context, d store.Device, code string) (*deviceCreatedOutput, error) {
	w, err := s.wireDevice(ctx, d)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &deviceCreatedOutput{Body: wire.DeviceCreated{Device: w, EnrollURL: s.auth.EnrollURL(code)}}, nil
}

func (s *Server) createDevice(ctx context.Context, in *deviceInput) (*deviceCreatedOutput, error) {
	params, err := deviceParams(in.Body)
	if err != nil {
		return nil, err
	}
	device, code, err := s.auth.DeviceAdd(ctx, params)
	if err = deviceNameTaken(err); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return s.deviceCreated(ctx, device, code)
}

type updateDeviceInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The id of the thing."`
	Body wire.DeviceInput
}

type deviceOutput struct {
	Body wire.Device
}

// deviceNameTaken gives a name another live screen has its own sentence and
// problem type, so a screen puts it under the name without reading the words.
// Any other error passes through.
func deviceNameTaken(err error) error {
	if errors.Is(err, store.ErrDeviceNameTaken) {
		return kit.RefuseAs("device_name_taken", "Another screen already has that name.")
	}
	return err
}

func (s *Server) updateDevice(ctx context.Context, in *updateDeviceInput) (*deviceOutput, error) {
	params, err := deviceParams(in.Body)
	if err != nil {
		return nil, err
	}
	device, err := s.db.DeviceUpdate(ctx, in.ID, params)
	if err = deviceNameTaken(err); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	push.Ended(ctx, &device)
	// "session" too: the device's own idle time, layout and scheme ride in it.

	w, err := s.wireDevice(ctx, device)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &deviceOutput{Body: w}, nil
}

func (s *Server) rotateDeviceToken(ctx context.Context, in *kit.IDPath) (*deviceCreatedOutput, error) {
	device, code, err := s.auth.DeviceRotate(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	push.Ended(ctx, &device)
	return s.deviceCreated(ctx, device, code)
}

func (s *Server) revokeDevice(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	device, err := s.db.DeviceRevoke(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	push.Ended(ctx, &device)
	if err := kit.Clear(ctx, s.home, pinDayFullNotice, strconv.FormatInt(in.ID, 10)); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return nil, nil
}

func toWireAPIToken(t store.APIToken) wire.ApiToken {
	return wire.ApiToken{ID: t.ID, Name: t.Name, Scope: t.Scope, LastUsedAt: t.LastUsedAt, CreatedAt: t.CreatedAt}
}

type apiTokensOutput struct {
	Body wire.ApiTokenList
}

func (s *Server) listAPITokens(ctx context.Context, _ *struct{}) (*apiTokensOutput, error) {
	tokens, err := s.db.APITokenList(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := &apiTokensOutput{Body: wire.ApiTokenList{Tokens: make([]wire.ApiToken, 0, len(tokens))}}
	for _, t := range tokens {
		out.Body.Tokens = append(out.Body.Tokens, toWireAPIToken(t))
	}
	return out, nil
}

type createAPITokenInput struct {
	Body wire.ApiTokenInput
}

type apiTokenCreatedOutput struct {
	Body wire.ApiTokenCreated
}

func (s *Server) createAPIToken(ctx context.Context, in *createAPITokenInput) (*apiTokenCreatedOutput, error) {
	name, err := kit.Name(in.Body.Name)
	if err != nil {
		return nil, err
	}
	token, secret, err := s.auth.APITokenAdd(ctx, name, in.Body.Scope)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &apiTokenCreatedOutput{Body: wire.ApiTokenCreated{Token: toWireAPIToken(token), Secret: secret}}, nil
}

// tokenRevokedEvent is what revoking a service token tells. Every copy's
// streams hear it, and one the token opened ends (see tokenRevoked).
const tokenRevokedEvent = "token.revoked"

func (s *Server) revokeAPIToken(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	if err := s.db.APITokenRevoke(ctx, in.ID); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return nil, nil
}
