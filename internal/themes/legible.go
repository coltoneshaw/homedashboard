package themes

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
)

// A custom theme is held legible when it is written, by the same rules the
// design system's test holds every preset to
// (web/src/shared/ds/theme/presets.test.ts). The colors a theme cannot
// change are copied here from web/src/shared/ds/theme/tokens.ts, and a test
// holds each copy to the file.

// readable is the contrast WCAG asks of body text. The wall is read from
// across a room, so nothing a theme can change may fall under it.
const readable = 4.5

// apartDegrees is how far round the color wheel two colors must be to say
// different things.
const apartDegrees = 60

// The shades of a ten-shade color that things are drawn with: the fill,
// and what is on in each scheme (tokens.ts FILL_SHADE and ACTIVE_SHADE).
const (
	fillShade       = 5
	activeShadeLite = 8
	activeShadeDark = 3
)

// The colors no theme changes, from tokens.ts.
const (
	lightText    = "#1d1d27" // surfaces.light.text
	lightDimmed  = "#4a4a5a" // surfaces.light.dimmed
	lightSurface = "#ffffff" // surfaces.light.surface
	darkText     = "#f2f0fa" // surfaces.dark.text
	darkSurface  = "#23222c" // surfaces.dark.surface
	onFill       = "#1d1d27" // surfaces.onFill
	chalkFirst   = "#ffffff" // chalk[0]
	nightLight   = "#d6d3e6" // daylightNight.light
	attentionOn  = "#a8412a" // surfaces.attention.light, coral[8]
	attentionDim = "#ffad9a" // surfaces.attention.onNight, coral[3]
	redFill      = "#ff6b6b" // Mantine's red[FILL_SHADE]
	coralFill    = "#ff8a70" // coral[FILL_SHADE]
	sunFill      = "#ffe37a" // sun[FILL_SHADE]
)

// personColors are the colors a person can have (tokens.ts personColours).
// What is on is never one of them.
var personColors = []string{
	"#9ec9ff", "#ffb3d4", "#9be7b8", "#cbb8ff", "#9fe0e8", "#cfe89b", "#e3cfb4", "#b9c4d6",
}

// hexColor is a color as the wall writes one.
var hexColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// look is what a custom theme draws with, in the shape of a preset.
type look struct {
	Ground     string
	Primary    []string
	Accent     []string
	Active     []string
	Banner     []string // nil for a theme with no banner
	Greeting   string
	Decoration string
}

func channel(hex string, at int) float64 {
	v, _ := strconv.ParseUint(hex[at:at+2], 16, 8)
	return float64(v)
}

// luminance is the relative luminance of a #rrggbb color, as WCAG defines it.
func luminance(hex string) float64 {
	lin := func(at int) float64 {
		v := channel(hex, at) / 255
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(1) + 0.7152*lin(3) + 0.0722*lin(5)
}

// contrast is the WCAG contrast ratio of two colors, 1 to 21.
func contrast(one, other string) float64 {
	a, b := luminance(one), luminance(other)
	return (math.Max(a, b) + 0.05) / (math.Min(a, b) + 0.05)
}

// hue is where a color sits on the color wheel, 0 to 360.
func hue(hex string) float64 {
	r, g, b := channel(hex, 1)/255, channel(hex, 3)/255, channel(hex, 5)/255
	most := math.Max(r, math.Max(g, b))
	spread := most - math.Min(r, math.Min(g, b))
	switch {
	case spread == 0:
		return 0
	case most == r:
		return math.Mod(60*((g-b)/spread)+360, 360)
	case most == g:
		return 60*((b-r)/spread) + 120
	default:
		return 60*((r-g)/spread) + 240
	}
}

// apart is how far apart two colors are round the wheel, 0 to 180.
func apart(one, other string) float64 {
	between := math.Abs(hue(one) - hue(other))
	return math.Min(between, 360-between)
}

// over lays one color over another at a strength from 0 to 1.
func over(top, under string, strength float64) string {
	out := "#"
	for _, at := range []int{1, 3, 5} {
		out += fmt.Sprintf("%02x", int(math.Round(channel(top, at)*strength+channel(under, at)*(1-strength))))
	}
	return out
}

// shape says what is wrong with the form of a look's colors, or "".
func (l *look) shape() string {
	if !hexColor.MatchString(l.Ground) {
		return "The page color must be written #rrggbb."
	}
	for _, c := range []struct {
		name   string
		shades []string
	}{
		{"primary", l.Primary}, {"accent", l.Accent}, {"active", l.Active}, {"banner", l.Banner},
	} {
		if c.shades == nil && c.name == "banner" {
			continue
		}
		if len(c.shades) != 10 {
			return "The " + c.name + " color needs ten shades."
		}
		for _, shade := range c.shades {
			if !hexColor.MatchString(shade) {
				return "Every shade of the " + c.name + " color must be written #rrggbb."
			}
		}
	}
	return ""
}

// illegible names the first pair of colors in a look that cannot be read,
// as a sentence for the parent, or "" when the look is legible. The look's
// shape is checked first.
func (l *look) illegible() string {
	if why := l.shape(); why != "" {
		return why
	}
	on, onDark := l.Active[activeShadeLite], l.Active[activeShadeDark]
	primary, accent := l.Primary[fillShade], l.Accent[fillShade]
	banner := primary
	if l.Banner != nil {
		banner = l.Banner[fillShade]
	}
	pairs := []struct {
		say  string
		text string
		on   string
	}{
		{"The active color is too faint on the page.", on, l.Ground},
		{"The active color is too faint on a card.", on, lightSurface},
		{"The active color is too faint on a dark card.", onDark, darkSurface},
		{"Words are too faint on the page color.", lightText, l.Ground},
		{"Quiet words are too faint on the page color.", lightDimmed, l.Ground},
		{"White words are too faint on the primary color.", chalkFirst, primary},
		{"Dark words are too faint on the accent color.", onFill, accent},
		{"Words are too faint on the palest accent shade, where a date that matters sits.", lightText, l.Accent[0]},
		{"Words are too faint on a date that matters in the dark scheme.", darkText, over(l.Accent[6], darkSurface, 0.2)},
		{"Attention words are too faint on the page color.", attentionOn, l.Ground},
		{"Attention words are too faint on the primary color.", attentionDim, primary},
	}
	for _, p := range pairs {
		if contrast(p.text, p.on) < readable {
			return p.say
		}
	}
	if math.Max(contrast(chalkFirst, banner), contrast(onFill, banner)) < readable {
		return "The greeting cannot be read on the banner color."
	}
	if slices.Contains(personColors, on) {
		return "The active color is a person's color."
	}
	for _, shade := range []string{on, onDark} {
		for _, taken := range []struct{ say, color string }{
			{"red", redFill}, {"coral", coralFill}, {"yellow", sunFill}, {"the accent color", accent},
		} {
			if apart(shade, taken.color) <= apartDegrees {
				return "The active color is too close to " + taken.say + "."
			}
		}
	}
	if primary == nightLight {
		return "The primary color is the same as the night on the daylight bar."
	}
	return ""
}
