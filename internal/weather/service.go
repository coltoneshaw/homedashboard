// Package weather is the reading in the header pill and on the weather tile.
//
// With no source it says the weather is not connected. Until a real source
// (Home Assistant) is wired, a parent or the seed can switch on a sample
// reading with the calendar module's setting weatherSource = "sample", so the
// tile runs against believable data.
package weather

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// NotConnected is the pill text when there is no reading fit to show.
const NotConnected = "Weather not connected"

// module is whose settings the weather source is kept in: weather is a part
// of the calendar module.
const module = "calendar"

// SourceSample is the weatherSource value that serves the sample reading.
const SourceSample = "sample"

type settings struct {
	WeatherSource string `json:"weatherSource"`
}

// Service is the weather feature. It is the home.WeatherSource.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Current returns the reading and whether it is fit to show as live.
func (s *Service) Current(ctx context.Context) (home.Weather, bool, error) {
	set, err := kit.Settings(ctx, s.deps.DB, module, settings{})
	if err != nil {
		return home.Weather{}, false, fmt.Errorf("weather: %w", err)
	}
	if set.WeatherSource != SourceSample {
		return home.Weather{Text: NotConnected}, false, nil
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return home.Weather{}, false, fmt.Errorf("weather: %w", err)
	}
	return sample(local), true, nil
}

// sample is the reading the design shows: cloudy, 34 with snow later.
func sample(local home.Local) home.Weather {
	today := local.Today
	at := func(h int) time.Time { return today.At(local.Loc, h, 0) }
	w := home.Weather{
		TempF: 34, HighF: 38, LowF: 27, FeelsF: 28, Sky: "cloud", Condition: "Cloudy",
		Source: "manual", Text: "Cloudy 34°", ObservedAt: local.Now,
		WindMph: 12, HumidityPct: 71, RainPct: 60,
		Hours: []home.WeatherHour{
			{At: at(9), Sky: "cloud", TempF: 35},
			{At: at(11), Sky: "cloud", TempF: 36},
			{At: at(13), Sky: "rain", TempF: 37},
			{At: at(15), Sky: "rain", TempF: 36},
			{At: at(17), Sky: "rain", TempF: 33},
		},
	}
	days := []struct {
		sky     string
		hi, low int
	}{{"cloud", 36, 28}, {"rain", 40, 33}, {"sun", 42, 30}, {"sun", 45, 31}, {"cloud", 39, 29}}
	for i, d := range days {
		w.Days = append(w.Days, home.WeatherDay{Date: today.AddDays(i + 1), Sky: d.sky, HighF: d.hi, LowF: d.low})
	}
	return w
}

// Seed switches the sample reading on for make seed.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	if err := env.DB.ModuleSettingsSet(ctx, module, []byte(`{"weatherSource":"sample"}`)); err != nil {
		return fmt.Errorf("weather: seed: %w", err)
	}
	return nil
}

// Routes are the weather endpoints.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("get-weather", http.MethodGet, "/weather",
		"The weather reading", "Weather", auth.CapWall,
		kit.Describe("Everything the weather tile shows. With no source, connected is false and the rest is empty."), kit.SameForEveryone()),
		s.get)
	huma.Register(api, kit.Op("get-sun", http.MethodGet, "/sun",
		"Sunrise and sunset today", "Weather", auth.CapWall,
		kit.Describe("For the Clock's daylight bar, from the place a parent entered in Admin. With none, configured is false and the rest is empty."), kit.SameForEveryone()),
		s.sun)
}

type sunOutput struct{ Body wire.Sun }

func (s *Service) sun(ctx context.Context, _ *struct{}) (*sunOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	st := local.Settings
	if st.Latitude == nil || st.Longitude == nil {
		return &sunOutput{}, nil
	}
	t := SunTimes(*st.Latitude, *st.Longitude, local.Today, local.Loc)
	return &sunOutput{Body: wire.Sun{Configured: true, Sunrise: t.Rise, Sunset: t.Set, Polar: t.Polar}}, nil
}

type output struct{ Body wire.Weather }

func (s *Service) get(ctx context.Context, _ *struct{}) (*output, error) {
	w, ok, err := s.Current(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := wire.Weather{Hours: []wire.WeatherHour{}, Days: []wire.WeatherDay{}}
	if !ok {
		return &output{Body: out}, nil
	}
	out.Connected, out.ObservedAt, out.TempF, out.FeelsF = true, w.ObservedAt, w.TempF, w.FeelsF
	out.Sky, out.Summary, out.HighF, out.LowF = w.Sky, w.Condition, w.HighF, w.LowF
	out.WindMph, out.HumidityPct, out.RainPct = w.WindMph, w.HumidityPct, w.RainPct
	for _, h := range w.Hours {
		out.Hours = append(out.Hours, wire.WeatherHour{At: h.At, Sky: h.Sky, TempF: h.TempF})
	}
	for _, d := range w.Days {
		out.Days = append(out.Days, wire.WeatherDay{Date: kit.Date(d.Date), Sky: d.Sky, HighF: d.HighF, LowF: d.LowF})
	}
	return &output{Body: out}, nil
}
