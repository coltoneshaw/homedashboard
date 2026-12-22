package weather_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/weather"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestTheSeamReadsTheWeatherService(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	if env.Src.Weather == nil {
		t.Fatal("home.WeatherSource is not filled in")
	}
	if _, ok := env.Src.Weather.(*weather.Service); !ok {
		t.Fatalf("the one weather seam is %T, not the weather service", env.Src.Weather)
	}
}

func TestWithNoSourceTheAPISaysNotConnected(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/weather", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.Weather](t, resp)
	if got.Connected || len(got.Hours) != 0 || len(got.Days) != 0 {
		t.Fatalf("expected an empty, not connected reading, got %+v", got)
	}
	w, ok, err := env.Src.Weather.Current(t.Context())
	if err != nil || ok || w.Text != weather.NotConnected {
		t.Fatalf("pill: %+v %v %v", w, ok, err)
	}
}

func TestTheSeededReadingFillsTheTile(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	if err := env.DB.ModuleSettingsSet(t.Context(), "calendar", []byte(`{"weatherSource":"sample"}`)); err != nil {
		t.Fatal(err)
	}
	resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/weather", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.Weather](t, resp)
	if !got.Connected || got.Summary != "Cloudy" || got.TempF != 34 || got.HighF != 38 || got.LowF != 27 {
		t.Fatalf("reading: %+v", got)
	}
	if len(got.Hours) != 5 || len(got.Days) != 5 || got.Days[0].Date <= "" {
		t.Fatalf("forecast: %d hours, %d days", len(got.Hours), len(got.Days))
	}
	if !got.Hours[0].At.Before(got.Hours[1].At) {
		t.Fatalf("hours are not soonest first: %+v", got.Hours)
	}
}

func TestSunTimesAcrossADSTChange(t *testing.T) {
	t.Parallel()
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	lat, lon := seed.SamplePlace.Latitude, seed.SamplePlace.Longitude
	// The clocks went forward on 2026-03-08: the day before is CST, the day
	// after is CDT, and sunrise jumps by about an hour on the wall.
	before := weather.SunTimes(lat, lon, dates.MustParse("2026-03-07"), loc)
	after := weather.SunTimes(lat, lon, dates.MustParse("2026-03-09"), loc)
	near := func(got time.Time, h, m int) {
		t.Helper()
		want := time.Date(got.Year(), got.Month(), got.Day(), h, m, 0, 0, loc)
		if d := got.Sub(want); d < -4*time.Minute || d > 4*time.Minute {
			t.Errorf("got %s, want about %02d:%02d", got.Format("2006-01-02 15:04 MST"), h, m)
		}
	}
	near(before.Rise, 6, 24)
	near(before.Set, 17, 58)
	near(after.Rise, 7, 21)
	near(after.Set, 19, 0)
	if _, off := after.Rise.Zone(); off != -5*3600 {
		t.Errorf("after the change the zone offset is %d", off)
	}
	if p := weather.SunTimes(80, 0, dates.MustParse("2026-06-21"), time.UTC).Polar; p != "day" {
		t.Errorf("midsummer at 80N: %q", p)
	}
}

func TestSunIsNotConfiguredUntilAParentEntersAPlace(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/sun", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.Sun](t, resp); got.Configured || !got.Sunrise.IsZero() {
		t.Fatalf("expected an empty, not configured answer, got %+v", got)
	}
}

func TestSunServesTodayForTheStoredPlace(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	st, err := env.DB.SettingsGet(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	lat, lon := seed.SamplePlace.Latitude, seed.SamplePlace.Longitude
	if _, err := env.DB.SettingsUpdate(t.Context(), store.SettingsParams{
		Timezone: st.Timezone, ResetWeekday: st.ResetWeekday, DinnerTime: st.DinnerTime,
		IdleSeconds: st.IdleSeconds, Latitude: &lat, Longitude: &lon,
	}); err != nil {
		t.Fatal(err)
	}
	resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/sun", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.Sun](t, resp)
	if !got.Configured || got.Polar != "" || !got.Sunrise.Before(got.Sunset) {
		t.Fatalf("expected sunrise before sunset, got %+v", got)
	}
}
