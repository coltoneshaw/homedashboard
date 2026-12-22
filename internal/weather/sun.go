package weather

import (
	"math"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// Sun is the sunrise and sunset on one local day, in the zone asked for.
// Polar is "" on an ordinary day, "day" when the sun does not set and
// "night" when it does not rise; the times are then zero.
type Sun struct {
	Rise, Set time.Time
	Polar     string
}

// SunTimes computes sunrise and sunset for a place and a local day, with no
// outside service (NOAA's solar calendar equations, good to about a minute).
// Latitude is north-positive and longitude east-positive, in degrees. The
// day is taken in loc, so a day with a clock change still gives the right
// wall-clock times.
func SunTimes(lat, lon float64, day dates.Date, loc *time.Location) Sun {
	noon := day.At(loc, 12, 0)
	// Julian century at local noon, in UTC.
	jd := float64(noon.UTC().Unix())/86400 + 2440587.5
	t := (jd - 2451545.0) / 36525
	rad := math.Pi / 180

	l0 := math.Mod(280.46646+t*(36000.76983+0.0003032*t), 360)
	m := 357.52911 + t*(35999.05029-0.0001537*t)
	e := 0.016708634 - t*(0.000042037+0.0000001267*t)
	c := math.Sin(m*rad)*(1.914602-t*(0.004817+0.000014*t)) +
		math.Sin(2*m*rad)*(0.019993-0.000101*t) + math.Sin(3*m*rad)*0.000289
	trueLong := l0 + c
	omega := 125.04 - 1934.136*t
	app := trueLong - 0.00569 - 0.00478*math.Sin(omega*rad)
	eps0 := 23 + (26+(21.448-t*(46.815+t*(0.00059-t*0.001813)))/60)/60
	eps := eps0 + 0.00256*math.Cos(omega*rad)
	decl := math.Asin(math.Sin(eps*rad) * math.Sin(app*rad))
	y := math.Tan(eps*rad/2) * math.Tan(eps*rad/2)
	eqTime := 4 / rad * (y*math.Sin(2*l0*rad) - 2*e*math.Sin(m*rad) +
		4*e*y*math.Sin(m*rad)*math.Cos(2*l0*rad) - 0.5*y*y*math.Sin(4*l0*rad) -
		1.25*e*e*math.Sin(2*m*rad))

	cosH := (math.Cos(90.833*rad) - math.Sin(lat*rad)*math.Sin(decl)) / (math.Cos(lat*rad) * math.Cos(decl))
	if cosH < -1 {
		return Sun{Polar: "day"}
	}
	if cosH > 1 {
		return Sun{Polar: "night"}
	}
	h := math.Acos(cosH) / rad
	// Minutes after midnight UTC of the UTC date of local noon.
	midnight := time.Date(noon.UTC().Year(), noon.UTC().Month(), noon.UTC().Day(), 0, 0, 0, 0, time.UTC)
	at := func(minutes float64) time.Time {
		return midnight.Add(time.Duration(minutes * float64(time.Minute))).In(loc)
	}
	return Sun{Rise: at(720 - 4*(lon+h) - eqTime), Set: at(720 - 4*(lon-h) - eqTime)}
}
