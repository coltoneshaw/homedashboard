package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/kit"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerDevices wires the enrolled screens and the service tokens.
func (s *Server) registerDevices(api huma.API) {
	huma.Register(api, kit.Op("list-devices", http.MethodGet, "/devices", "The enrolled screens", "Devices",
		auth.CapParent), s.listDevices)
	huma.Register(api, kit.Op("create-device", http.MethodPost, "/devices", "Add a screen", "Devices", auth.CapParent,
		kit.Status(http.StatusCreated), kit.Describe("The token and the enrol link are shown once.")), s.createDevice)
	huma.Register(api, kit.Op("update-device", http.MethodPut, "/devices/{id}", "Change a screen", "Devices",
		auth.CapParent), s.updateDevice)
	huma.Register(api, kit.Op("rotate-device-token", http.MethodPost, "/devices/{id}/rotate", "Give a screen a new token",
		"Devices", auth.CapParent, kit.Describe("The old token stops working at once. The new one is shown once.")),
		s.rotateDeviceToken)
	huma.Register(api, kit.Op("revoke-device", http.MethodDelete, "/devices/{id}", "Remove a screen", "Devices",
		auth.CapParent), s.revokeDevice)

	huma.Register(api, kit.Op("list-api-tokens", http.MethodGet, "/tokens", "The service tokens", "Devices",
		auth.CapParent), s.listAPITokens)
	huma.Register(api, kit.Op("create-api-token", http.MethodPost, "/tokens", "Make a service token", "Devices",
		auth.CapParent, kit.Status(http.StatusCreated), kit.Describe("The secret is shown once.")), s.createAPIToken)
	huma.Register(api, kit.Op("revoke-api-token", http.MethodDelete, "/tokens/{id}", "Revoke a service token", "Devices",
		auth.CapParent), s.revokeAPIToken)
}

func toWireDevice(d store.Device) wire.Device {
	return wire.Device{
		ID: d.ID, Name: d.Name, Kind: d.Kind, IdleSeconds: d.IdleSeconds, LayoutMode: d.LayoutMode,
		ColorScheme: d.ColorScheme, LastSeenAt: d.LastSeenAt, CreatedAt: d.CreatedAt,
	}
}

func deviceParams(in wire.DeviceInput) (store.DeviceParams, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return store.DeviceParams{}, huma.Error422UnprocessableEntity("name cannot be blank")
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
	out := &devicesOutput{Body: wire.DeviceList{Devices: make([]wire.Device, 0, len(devices))}}
	for _, d := range devices {
		out.Body.Devices = append(out.Body.Devices, toWireDevice(d))
	}
	return out, nil
}

type deviceInput struct {
	Body wire.DeviceInput
}

type deviceCreatedOutput struct {
	Body wire.DeviceCreated
}

func (s *Server) deviceCreated(d store.Device, token string) *deviceCreatedOutput {
	return &deviceCreatedOutput{Body: wire.DeviceCreated{
		Device: toWireDevice(d), Token: token, EnrollURL: s.auth.EnrollURL(token),
	}}
}

func (s *Server) createDevice(ctx context.Context, in *deviceInput) (*deviceCreatedOutput, error) {
	params, err := deviceParams(in.Body)
	if err != nil {
		return nil, err
	}
	device, token, err := s.auth.DeviceAdd(ctx, params)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	s.publish(ctx, events.Event{Type: "device.created", Topics: []string{"devices"}})
	return s.deviceCreated(device, token), nil
}

type updateDeviceInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The id of the thing."`
	Body wire.DeviceInput
}

type deviceOutput struct {
	Body wire.Device
}

func (s *Server) updateDevice(ctx context.Context, in *updateDeviceInput) (*deviceOutput, error) {
	params, err := deviceParams(in.Body)
	if err != nil {
		return nil, err
	}
	device, err := s.db.DeviceUpdate(ctx, in.ID, params)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	// "session" too: the device's own idle time, layout and scheme ride in it.
	s.publish(ctx, events.Event{Type: "device.updated", Topics: []string{"devices", "session"}})
	return &deviceOutput{Body: toWireDevice(device)}, nil
}

func (s *Server) rotateDeviceToken(ctx context.Context, in *kit.IDPath) (*deviceCreatedOutput, error) {
	device, token, err := s.auth.DeviceRotate(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	s.publish(ctx, events.Event{Type: "device.updated", Topics: []string{"devices"}})
	return s.deviceCreated(device, token), nil
}

func (s *Server) revokeDevice(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	if err := s.db.DeviceRevoke(ctx, in.ID); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	s.publish(ctx, events.Event{Type: "device.revoked", Topics: []string{"devices", "session"}})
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
	name := strings.TrimSpace(in.Body.Name)
	if name == "" {
		return nil, huma.Error422UnprocessableEntity("name cannot be blank")
	}
	token, secret, err := s.auth.APITokenAdd(ctx, name, in.Body.Scope)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	s.publish(ctx, events.Event{Type: "token.created", Topics: []string{"tokens"}})
	return &apiTokenCreatedOutput{Body: wire.ApiTokenCreated{Token: toWireAPIToken(token), Secret: secret}}, nil
}

func (s *Server) revokeAPIToken(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	if err := s.db.APITokenRevoke(ctx, in.ID); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	s.publish(ctx, events.Event{Type: "token.revoked", Topics: []string{"tokens"}})
	return nil, nil
}
