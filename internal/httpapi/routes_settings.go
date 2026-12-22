package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerSettings wires the household settings.
func (s *Server) registerSettings(api huma.API) {
	huma.Register(api, kit.Op("get-settings", http.MethodGet, "/settings", "The household settings", "Settings",
		auth.CapWall), s.getSettings)
	huma.Register(api, kit.Op("update-settings", http.MethodPut, "/settings", "Change the household settings", "Settings",
		auth.CapParent, kit.Tells("settings.updated", "settings", "session")), s.updateSettings)
}

type settingsOutput struct {
	Body wire.Settings
}

func toWireSettings(st store.Settings) wire.Settings {
	return wire.Settings{
		Timezone:     st.Timezone,
		ResetWeekday: st.ResetWeekday,
		DinnerTime:   st.DinnerTime.String(),
		IdleSeconds:  st.IdleSeconds,
		Latitude:     st.Latitude,
		Longitude:    st.Longitude,
	}
}

func (s *Server) getSettings(ctx context.Context, _ *struct{}) (*settingsOutput, error) {
	st, err := s.db.SettingsGet(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &settingsOutput{Body: toWireSettings(st)}, nil
}

type updateSettingsInput struct {
	Body wire.SettingsInput
}

func (s *Server) updateSettings(ctx context.Context, in *updateSettingsInput) (*settingsOutput, error) {
	// "Local" loads, and means whatever zone the server's host is in: not a
	// household setting. Everything else must be in the zone database.
	if _, err := time.LoadLocation(in.Body.Timezone); err != nil || in.Body.Timezone == "Local" {
		return nil, huma.Error422UnprocessableEntity(
			"timezone must be an IANA zone name, such as America/Chicago")
	}
	if (in.Body.Latitude == nil) != (in.Body.Longitude == nil) {
		return nil, huma.Error422UnprocessableEntity("latitude and longitude are both given or both left empty")
	}
	dinner, err := dates.ParseTimeOfDay(in.Body.DinnerTime)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("dinnerTime must be a time, as HH:MM")
	}
	st, err := s.db.SettingsUpdate(ctx, store.SettingsParams{
		Timezone:     in.Body.Timezone,
		ResetWeekday: in.Body.ResetWeekday,
		DinnerTime:   dinner,
		IdleSeconds:  in.Body.IdleSeconds,
		Latitude:     in.Body.Latitude,
		Longitude:    in.Body.Longitude,
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &settingsOutput{Body: toWireSettings(st)}, nil
}
