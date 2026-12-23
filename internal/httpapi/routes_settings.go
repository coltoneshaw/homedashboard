package httpapi

import (
	"context"
	"errors"
	"net/http"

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
		auth.CapParent, kit.Tells("settings.updated", s.settingsTopics()...)), s.updateSettings)
}

type settingsOutput struct {
	Body wire.Settings
}

// toWireSettings leaves the coordinates out unless the caller is a parent:
// the household's exact place is not for every signed-in screen.
func toWireSettings(st store.Settings, withPlace bool) wire.Settings {
	w := wire.Settings{
		Timezone:     st.Timezone,
		ResetWeekday: st.ResetWeekday,
		DinnerTime:   st.DinnerTime.String(),
		IdleSeconds:  st.IdleSeconds,
		PlaceSet:     st.Latitude != nil && st.Longitude != nil,
	}
	if withPlace {
		w.Latitude, w.Longitude = st.Latitude, st.Longitude
	}
	return w
}

func (s *Server) getSettings(ctx context.Context, _ *struct{}) (*settingsOutput, error) {
	st, err := s.db.SettingsGet(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &settingsOutput{Body: toWireSettings(st, auth.From(ctx).Parent())}, nil
}

type updateSettingsInput struct {
	Body wire.SettingsInput
}

func (s *Server) updateSettings(ctx context.Context, in *updateSettingsInput) (*settingsOutput, error) {
	if in.Body.Timezone != nil && !dates.ValidZone(*in.Body.Timezone) {
		return nil, huma.Error422UnprocessableEntity(dates.ZoneSentence)
	}
	if (in.Body.Latitude == nil) != (in.Body.Longitude == nil) {
		return nil, huma.Error422UnprocessableEntity("latitude and longitude are both given or both left empty")
	}
	if in.Body.ClearPlace && in.Body.Latitude != nil {
		return nil, huma.Error422UnprocessableEntity("clearPlace cannot be sent with a latitude and longitude")
	}
	st, err := s.db.SettingsChange(ctx, func(cur store.Settings) (store.SettingsParams, error) {
		// A field left out is kept as it is.
		p := store.SettingsParams{
			Timezone:     cur.Timezone,
			ResetWeekday: cur.ResetWeekday,
			DinnerTime:   cur.DinnerTime,
			IdleSeconds:  cur.IdleSeconds,
			Latitude:     cur.Latitude,
			Longitude:    cur.Longitude,
		}
		if in.Body.Timezone != nil {
			p.Timezone = *in.Body.Timezone
		}
		if in.Body.ResetWeekday != nil {
			p.ResetWeekday = *in.Body.ResetWeekday
		}
		if in.Body.DinnerTime != nil {
			dinner, err := dates.ParseTimeOfDay(*in.Body.DinnerTime)
			if err != nil {
				return store.SettingsParams{}, huma.Error422UnprocessableEntity("dinnerTime must be a time, as HH:MM")
			}
			p.DinnerTime = dinner
		}
		if in.Body.IdleSeconds != nil {
			p.IdleSeconds = *in.Body.IdleSeconds
		}
		switch {
		case in.Body.ClearPlace:
			p.Latitude, p.Longitude = nil, nil
		case in.Body.Latitude != nil:
			p.Latitude, p.Longitude = in.Body.Latitude, in.Body.Longitude
		}
		return p, nil
	})
	if err != nil {
		var he huma.StatusError
		if errors.As(err, &he) {
			return nil, err
		}
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &settingsOutput{Body: toWireSettings(st, true)}, nil
}

// settingsTopics are what a change to the place or the zone tells: the
// settings and the session, the weather's key (sun times), and every topic
// that depends on what day it is.
func (s *Server) settingsTopics() []string {
	return append([]string{"settings", "session", "basics"}, s.mods.Deps().Src.DayTopics...)
}
