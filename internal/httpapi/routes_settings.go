package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode"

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
		Timezone:      st.Timezone,
		HouseholdName: st.HouseholdName,
		ResetWeekday:  st.ResetWeekday,
		DinnerTime:    st.DinnerTime.String(),
		IdleSeconds:   st.IdleSeconds,
		PlaceSet:      st.Latitude != nil && st.Longitude != nil,
	}
	if withPlace {
		w.Latitude, w.Longitude = st.Latitude, st.Longitude
		w.PhoneQuietHours = toWirePhoneQuiet(st.PhoneQuiet)
	}
	return w
}

// toWirePhoneQuiet is the phones' window, with the usual night to start from
// when there is none.
func toWirePhoneQuiet(q store.PushQuiet) *wire.PhoneQuietHours {
	if q.From == nil || q.To == nil {
		return &wire.PhoneQuietHours{Start: "22:00", End: "06:00"}
	}
	return &wire.PhoneQuietHours{Enabled: true, Start: q.From.String(), End: q.To.String()}
}

// phoneQuiet is the window a parent sent.
func phoneQuiet(in *wire.PhoneQuietHours) (store.PushQuiet, error) {
	from, err := dates.ParseTimeOfDay(in.Start)
	if err != nil {
		return store.PushQuiet{}, kit.Invalid("start must be a time, as HH:MM")
	}
	to, err := dates.ParseTimeOfDay(in.End)
	if err != nil {
		return store.PushQuiet{}, kit.Invalid("end must be a time, as HH:MM")
	}
	if !in.Enabled {
		return store.PushQuiet{}, nil
	}
	return store.PushQuiet{From: &from, To: &to}, nil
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
		return nil, kit.Fail(ctx, s.log, kit.Invalid(dates.ZoneSentence))
	}
	if (in.Body.Latitude == nil) != (in.Body.Longitude == nil) {
		return nil, kit.Fail(ctx, s.log, kit.Invalid("latitude and longitude are both given or both left empty"))
	}
	if in.Body.ClearPlace && in.Body.Latitude != nil {
		return nil, kit.Fail(ctx, s.log, kit.Invalid("clearPlace cannot be sent with a latitude and longitude"))
	}
	var name *string
	if in.Body.HouseholdName != nil {
		cleaned, err := cleanHouseholdName(*in.Body.HouseholdName)
		if err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
		name = &cleaned
	}
	var renamed bool
	st, err := s.db.SettingsChange(ctx, func(cur store.Settings) (store.SettingsParams, error) {
		// A field left out is kept as it is.
		p := store.SettingsParams{
			Timezone:     cur.Timezone,
			ResetWeekday: cur.ResetWeekday,
			DinnerTime:   cur.DinnerTime,
			IdleSeconds:  cur.IdleSeconds,
			Latitude:     cur.Latitude,
			Longitude:    cur.Longitude,

			HouseholdName:  cur.HouseholdName,
			OnboardingStep: cur.OnboardingStep,
			PhoneQuiet:     cur.PhoneQuiet,
		}
		if in.Body.PhoneQuietHours != nil {
			quiet, err := phoneQuiet(in.Body.PhoneQuietHours)
			if err != nil {
				return store.SettingsParams{}, err
			}
			p.PhoneQuiet = quiet
		}
		if in.Body.OnboardingStep != nil {
			next := *in.Body.OnboardingStep
			if cur.OnboardingStep == store.OnboardingDone && next != store.OnboardingDone {
				return store.SettingsParams{}, kit.RefuseAs("onboarding_done", "Setup is finished and stays finished.")
			}
			p.OnboardingStep = next
		}
		if name != nil {
			p.HouseholdName = *name
			renamed = *name != cur.HouseholdName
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
				return store.SettingsParams{}, kit.Invalid("dinnerTime must be a time, as HH:MM")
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
	if renamed {
		s.recordHouseholdName(ctx, st.HouseholdName)
	}
	return &settingsOutput{Body: toWireSettings(st, true)}, nil
}

// householdNameMax is the longest household name, in characters.
const householdNameMax = 40

// cleanHouseholdName is a name as a person reads it: one line, outer spaces
// cut, runs of spaces made one. A tab or a line break is a space; hidden marks
// are dropped, and the spaces are squeezed again after, so a lone hidden mark
// between two spaces leaves one. Nothing (or only spaces) clears the name. A
// name with no letter or digit in it, such as "---", is refused, and so is
// one longer than 40 characters after cleaning.
func cleanHouseholdName(raw string) (string, error) {
	name := strings.Join(strings.Fields(kit.PlainText(strings.Join(strings.Fields(raw), " "))), " ")
	if name == "" {
		return "", nil
	}
	if !strings.ContainsFunc(name, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
		return "", householdNameInvalid("The household name needs a letter or a number.", name)
	}
	if len([]rune(name)) > householdNameMax {
		return "", householdNameInvalid("The household name is 40 characters at most.", name)
	}
	return name, nil
}

// householdNameInvalid is the 422 for a household name, with the field named
// (errors[].location is body.householdName) so a screen can mark the field
// without reading the sentence. The same answer from every route that takes
// the name.
func householdNameInvalid(sentence, value string) error {
	return huma.Error422UnprocessableEntity(sentence, &huma.ErrorDetail{
		Message: sentence, Location: "body.householdName", Value: value,
	})
}

// recordHouseholdName writes one line into Admin's log when the name changed.
func (s *Server) recordHouseholdName(ctx context.Context, name string) {
	title := "Household name set to " + name
	if name == "" {
		title = "Household name cleared"
	}
	err := kit.Record(context.WithoutCancel(ctx), s.home, kit.Entry{
		Source: kit.SourceAPI, Module: platformModule, Kind: "household_name", Title: title,
	})
	if err != nil {
		kit.Log(ctx, s.log).Error("could not write the household name into the log", "error", err)
	}
}

// settingsTopics are what a change to the place or the zone tells: the
// settings and the session, the weather's key (sun times), and every topic
// that depends on what day it is.
func (s *Server) settingsTopics() []string {
	return append([]string{"settings", "session", "basics"}, s.mods.Deps().Src.DayTopics...)
}
