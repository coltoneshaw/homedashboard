package wire

import "time"

// WeatherHour is one step of the day's forecast on the weather tile.
type WeatherHour struct {
	// At is the hour the step is for, in the household's timezone.
	At time.Time `json:"at"`
	// Sky is the icon to draw.
	Sky string `json:"sky" enum:"sun,cloud,rain" tstype:"'sun' | 'cloud' | 'rain'"`
	// TempF is the temperature in degrees Fahrenheit.
	TempF int `json:"tempF"`
}

// WeatherDay is one day after today in the forecast.
type WeatherDay struct {
	// Date is the day, YYYY-MM-DD.
	Date string `json:"date" format:"date"`
	Sky  string `json:"sky" enum:"sun,cloud,rain" tstype:"'sun' | 'cloud' | 'rain'"`
	// HighF and LowF are in degrees Fahrenheit.
	HighF int `json:"highF"`
	LowF  int `json:"lowF"`
}

// Weather is the answer from GET /api/v1/weather: everything the weather
// tile shows at its largest size. Temperatures are Fahrenheit; the tile
// converts for a household that reads Celsius.
type Weather struct {
	// Connected is false when there is no source: every other field is then
	// empty and the tile says it is not connected yet.
	Connected bool `json:"connected"`
	// ObservedAt is when the reading was taken.
	ObservedAt time.Time `json:"observedAt"`
	TempF      int       `json:"tempF"`
	FeelsF     int       `json:"feelsF"`
	// Sky is the icon to draw and Summary the word for it ("Cloudy").
	Sky     string `json:"sky" enum:"sun,cloud,rain" tstype:"'sun' | 'cloud' | 'rain'"`
	Summary string `json:"summary"`
	// HighF and LowF are today's.
	HighF       int `json:"highF"`
	LowF        int `json:"lowF"`
	WindMph     int `json:"windMph" minimum:"0"`
	HumidityPct int `json:"humidityPct" minimum:"0" maximum:"100"`
	// RainPct is the chance of rain today.
	RainPct int `json:"rainPct" minimum:"0" maximum:"100"`
	// Hours are the next steps of today, soonest first.
	Hours []WeatherHour `json:"hours"`
	// Days are the days after today, soonest first.
	Days []WeatherDay `json:"days"`
}

// Sun is the answer from GET /api/v1/sun: sunrise and sunset today for the
// household's place, for the Clock's daylight bar.
type Sun struct {
	// Configured is false until a parent enters the household's place in
	// Admin: every other field is then empty and the bar is not drawn.
	Configured bool `json:"configured"`
	// Sunrise and Sunset are today's, in the household's zone. They are zero
	// when Polar is set.
	Sunrise time.Time `json:"sunrise"`
	Sunset  time.Time `json:"sunset"`
	// Polar is left out on an ordinary day, "day" when the sun does not set and
	// "night" when it does not rise.
	Polar string `json:"polar,omitempty" enum:"day,night" tstype:"'day' | 'night'"`
}
