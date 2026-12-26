package themes

import (
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The presets as looks, copied from presets.ts and tokens.ts: both must
// pass the server's rules, as they pass the design system's.
var (
	ink     = []string{"#f2f0fa", "#d9d6e6", "#b4b1c4", "#8a8799", "#4a4a5a", "#1d1d27", "#17171f", "#121218", "#0b0b10", "#050508"}
	sun     = []string{"#fffbe6", "#fff6cc", "#fff0a8", "#ffea90", "#ffe682", "#ffe37a", "#f5d24a", "#e0bb2e", "#b89614", "#8a6f08"}
	indigo  = []string{"#edf2ff", "#dbe4ff", "#bac8ff", "#91a7ff", "#748ffc", "#5c7cfa", "#4c6ef5", "#4263eb", "#3b5bdb", "#364fc7"}
	violet  = []string{"#f3f0ff", "#e5dbff", "#d0bfff", "#b197fc", "#9775fa", "#845ef7", "#7950f2", "#7048e8", "#6741d9", "#5f3dc4"}
	pine    = []string{"#eef6ee", "#d5e8d8", "#a9cfb1", "#6fa67d", "#2f6b45", "#0f3d24", "#0c331e", "#092818", "#061d11", "#03120a"}
	berry   = []string{"#fff0f0", "#ffd9d9", "#f5b0b0", "#e98484", "#d94f4f", "#c92a2a", "#b02323", "#931c1c", "#741515", "#540e0e"}
	spruce  = []string{"#e6f6f1", "#cdeae2", "#9fd6c8", "#6ec2ad", "#47b096", "#2fa487", "#229b7e", "#12866b", "#04765d", "#00664e"}
	coral   = []string{"#fff0ec", "#ffddd4", "#ffc6b8", "#ffad9a", "#ff9a83", "#ff8a70", "#f06f52", "#d4573b", "#a8412a", "#7a2d1b"}
	chalk   = []string{"#ffffff", "#ffffff", "#fbfaff", "#f7f6fd", "#f4f2fb", "#f2f0fa", "#e4e1f0", "#d9d6e6", "#c5c2d4", "#b4b1c4"}
	evLook  = look{Ground: ink[0], Primary: ink, Accent: sun, Active: indigo, Decoration: "none"}
	xmsLook = look{Ground: pine[0], Primary: pine, Accent: sun, Active: spruce, Banner: berry, Greeting: "Merry Christmas", Decoration: "lights"}
)

// with is a tuple with one shade changed.
func with(tuple []string, at int, shade string) []string {
	out := slices.Clone(tuple)
	out[at] = shade
	return out
}

func TestIllegible(t *testing.T) {
	t.Parallel()
	change := func(base look, edit func(*look)) look {
		base.Primary, base.Accent, base.Active = slices.Clone(base.Primary), slices.Clone(base.Accent), slices.Clone(base.Active)
		edit(&base)
		return base
	}
	for _, c := range []struct {
		name string
		look look
		want string
	}{
		{"Everyday", evLook, ""},
		{"Christmas", xmsLook, ""},
		{"Christmas without its banner", change(xmsLook, func(l *look) { l.Banner, l.Greeting = nil, "" }), ""},
		{"a page color in capitals", change(evLook, func(l *look) { l.Ground = "#F2F0FA" }), "The page color must be written #rrggbb."},
		{"a short page color", change(evLook, func(l *look) { l.Ground = "#fff" }), "The page color must be written #rrggbb."},
		{"nine shades", change(evLook, func(l *look) { l.Accent = l.Accent[:9] }), "The accent color needs ten shades."},
		{"a shade by name", change(evLook, func(l *look) { l.Active[2] = "blue" }), "Every shade of the active color must be written #rrggbb."},
		{"a banner of nine", change(xmsLook, func(l *look) { l.Banner = berry[:9] }), "The banner color needs ten shades."},
		{"a dark page", change(evLook, func(l *look) { l.Ground = "#333333" }), "The active color is too faint on the page."},
		{"a pale active", change(evLook, func(l *look) { l.Active = with(indigo, 8, "#bac8ff") }), "The active color is too faint on the page."},
		{"a dark active in the dark", change(evLook, func(l *look) { l.Active = with(indigo, 3, "#364fc7") }), "The active color is too faint on a dark card."},
		{"a gray page", change(evLook, func(l *look) { l.Ground = "#a0a0a0" }), "The active color is too faint on the page."},
		{"a pale primary", change(evLook, func(l *look) { l.Primary = with(ink, 5, "#b4b1c4") }), "White words are too faint on the primary color."},
		{"a dark accent", change(evLook, func(l *look) { l.Accent = with(sun, 5, "#4a4a5a") }), "Dark words are too faint on the accent color."},
		{"a dark palest accent", change(evLook, func(l *look) { l.Accent = with(sun, 0, "#4a4a5a") }), "Words are too faint on the palest accent shade, where a date that matters sits."},
		{"a mid-gray banner", change(xmsLook, func(l *look) { l.Banner = with(berry, 5, "#777777") }), "The greeting cannot be read on the banner color."},
		{"a person's color as active is too pale to read first", change(evLook, func(l *look) {
			l.Ground, l.Active = "#ffffff", with(indigo, 8, "#9ec9ff")
		}), "The active color is too faint on the page."},
		{"active red", change(evLook, func(l *look) { l.Active = with(indigo, 8, "#b02323") }), "The active color is too close to red."},
		{"active in the accent's hue", change(evLook, func(l *look) {
			l.Accent, l.Active = spruce, with(spruce, 3, "#6ec2ad")
		}), "The active color is too close to the accent color."},
		{"a primary the attention words drown in", change(evLook, func(l *look) { l.Primary = with(ink, 5, "#c0392b") }), "Attention words are too faint on the primary color."},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := c.look.illegible(); got != c.want {
				t.Errorf("%q, want %q", got, c.want)
			}
		})
	}
}

func TestContrastAndHue(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		got  float64
		want float64
	}{
		{"black on white", contrast("#000000", "#ffffff"), 21},
		{"white on white", contrast("#ffffff", "#ffffff"), 1},
		{"red", hue("#ff0000"), 0},
		{"yellow", hue("#ffff00"), 60},
		{"green", hue("#00ff00"), 120},
		{"blue", hue("#0000ff"), 240},
		{"red to blue", apart("#ff0000", "#0000ff"), 120},
	} {
		if c.got < c.want-0.001 || c.got > c.want+0.001 {
			t.Errorf("%s: %v, want %v", c.name, c.got, c.want)
		}
	}
	if got := over("#ffffff", "#000000", 0.2); got != "#333333" {
		t.Errorf("white over black at a fifth: %s", got)
	}
}

// The colors no theme changes are copied from the design system's tokens.
// A copy that drifts would hold a custom theme to rules the wall no longer
// draws by.
func TestTheFixedColorsMatchTheTokens(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../web/src/shared/ds/theme/tokens.ts")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	tuple := func(name string) []string {
		m := regexp.MustCompile(`export const ` + name + `: MantineColorsTuple = \[([^\]]*)\]`).FindStringSubmatch(src)
		if m == nil {
			t.Fatalf("no tuple %s in tokens.ts", name)
		}
		return regexp.MustCompile(`#[0-9a-f]{6}`).FindAllString(m[1], -1)
	}
	block := func(from, to string) string {
		a := strings.Index(src, from)
		b := strings.Index(src[a+len(from):], to)
		if a < 0 || b < 0 {
			t.Fatalf("no %q ... %q in tokens.ts", from, to)
		}
		return src[a : a+len(from)+b]
	}
	field := func(in, name string) string {
		m := regexp.MustCompile(`\n\s*` + name + `: '(#[0-9a-f]{6})'`).FindStringSubmatch(in)
		if m == nil {
			t.Fatalf("no %s in %q", name, in)
		}
		return m[1]
	}
	surfaces := block("export const surfaces = {", "} as const;")
	light, dark := block("  light: {", "  dark: {"), block("  dark: {", "  attention")
	people := regexp.MustCompile(`value: '(#[0-9a-f]{6})'`).FindAllStringSubmatch(block("export const personColours", "] as const;"), -1)
	got := make([]string, 0, len(people))
	for _, m := range people {
		got = append(got, m[1])
	}
	fill, _ := strconv.Atoi(regexp.MustCompile(`FILL_SHADE = (\d+);`).FindStringSubmatch(src)[1])
	active := regexp.MustCompile(`ACTIVE_SHADE = \{ light: (\d+), dark: (\d+) \}`).FindStringSubmatch(src)
	for _, c := range []struct {
		name      string
		ours, src any
	}{
		{"FILL_SHADE", fillShade, fill},
		{"ACTIVE_SHADE.light", strconv.Itoa(activeShadeLite), active[1]},
		{"ACTIVE_SHADE.dark", strconv.Itoa(activeShadeDark), active[2]},
		{"surfaces.light.text", lightText, field(light, "text")},
		{"surfaces.light.dimmed", lightDimmed, field(light, "dimmed")},
		{"surfaces.light.surface", lightSurface, field(light, "surface")},
		{"surfaces.dark.text", darkText, field(dark, "text")},
		{"surfaces.dark.surface", darkSurface, field(dark, "surface")},
		{"surfaces.onFill", onFill, field(surfaces, "onFill")},
		{"chalk[0]", chalkFirst, tuple("chalk")[0]},
		{"daylightNight.light", nightLight, regexp.MustCompile(`daylightNight = \{ light: '(#[0-9a-f]{6})'`).FindStringSubmatch(src)[1]},
		{"coral[8], the attention words", attentionOn, tuple("coral")[8]},
		{"coral[3], the attention words on a dark tile", attentionDim, tuple("coral")[3]},
		{"coral fill", coralFill, tuple("coral")[fillShade]},
		{"sun fill", sunFill, tuple("sun")[fillShade]},
		{"personColours", strings.Join(personColors, " "), strings.Join(got, " ")},
		{"the test's ink", strings.Join(ink, " "), strings.Join(tuple("ink"), " ")},
		{"the test's sun", strings.Join(sun, " "), strings.Join(tuple("sun"), " ")},
		{"the test's pine", strings.Join(pine, " "), strings.Join(tuple("pine"), " ")},
		{"the test's berry", strings.Join(berry, " "), strings.Join(tuple("berry"), " ")},
		{"the test's spruce", strings.Join(spruce, " "), strings.Join(tuple("spruce"), " ")},
		{"the test's coral", strings.Join(coral, " "), strings.Join(tuple("coral"), " ")},
		{"the test's chalk", strings.Join(chalk, " "), strings.Join(tuple("chalk"), " ")},
	} {
		if c.ours != c.src {
			t.Errorf("%s: the server has %v, tokens.ts %v", c.name, c.ours, c.src)
		}
	}
	// The attention words are the shades copied above.
	if !strings.Contains(surfaces, "attention: { light: coral[8], dark: coral[3], onFill: coral[9], onNight: coral[3] }") {
		t.Error("surfaces.attention changed: copy its shades again")
	}
}

// The two presets as the tests above use them, and their names, are read
// from presets.ts: a preset that changes there fails here until the copy
// follows. Its colors are named tuples from tokens.ts, or one of Mantine's
// (indigo and violet, copied above: node_modules is not read from a Go test).
func TestThePresetsMatchTheDesignSystem(t *testing.T) {
	t.Parallel()
	read := func(path string) string {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	tokens, presets := read("../../web/src/shared/ds/theme/tokens.ts"), read("../../web/src/shared/ds/theme/presets.ts")
	tuple := func(name string) []string {
		if name == "DEFAULT_THEME.colors.indigo" {
			return indigo
		}
		if name == "DEFAULT_THEME.colors.violet" {
			return violet
		}
		m := regexp.MustCompile(`export const ` + regexp.QuoteMeta(name) + `: MantineColorsTuple = \[([^\]]*)\]`).FindStringSubmatch(tokens)
		if m == nil {
			t.Fatalf("no tuple %s in tokens.ts", name)
		}
		return regexp.MustCompile(`#[0-9a-f]{6}`).FindAllString(m[1], -1)
	}
	field := func(block, pattern string) []string {
		m := regexp.MustCompile(pattern).FindStringSubmatch(block)
		if m == nil {
			return nil
		}
		return m[1:]
	}
	blocks := regexp.MustCompile(`(?s)const \w+: WallPreset = \{\n(.*?)\n\};`).FindAllStringSubmatch(presets, -1)
	got := map[string]look{}
	names := map[string]string{}
	for _, b := range blocks {
		block := b[1]
		key := field(block, `key: '([^']+)'`)[0]
		// Prettier double-quotes a name with an apostrophe in it.
		names[key] = field(block, `name: ['"](.+)['"],`)[0]
		ground := field(block, `ground: (\w+)\[(\d)\]`)
		at, _ := strconv.Atoi(ground[1])
		l := look{
			Ground:     tuple(ground[0])[at],
			Primary:    tuple(field(block, `primary: ([\w.]+),`)[0]),
			Accent:     tuple(field(block, `accent: ([\w.]+),`)[0]),
			Active:     tuple(field(block, `active: ([\w.]+),`)[0]),
			Decoration: field(block, `decoration: '([^']+)'`)[0],
		}
		if banner := field(block, `banner: \{ fill: (\w+), greeting: '([^']+)' \}`); banner != nil {
			l.Banner, l.Greeting = tuple(banner[0]), banner[1]
		}
		got[key] = l
	}
	if len(got) != len(Keys) {
		t.Fatalf("read %d presets from presets.ts, the server names %d", len(got), len(Keys))
	}
	for key, want := range map[string]look{Everyday: evLook, "christmas": xmsLook} {
		have := got[key]
		if have.Ground != want.Ground || !slices.Equal(have.Primary, want.Primary) || !slices.Equal(have.Accent, want.Accent) ||
			!slices.Equal(have.Active, want.Active) || !slices.Equal(have.Banner, want.Banner) ||
			have.Greeting != want.Greeting || have.Decoration != want.Decoration {
			t.Errorf("%s: presets.ts draws %+v, the test copies %+v", key, have, want)
		}
	}
	for key, name := range names {
		if PresetNames[key] != name {
			t.Errorf("%s: presets.ts names it %q, the server %q", key, name, PresetNames[key])
		}
	}
	if len(PresetNames) != len(names) {
		t.Errorf("the server names %d presets, presets.ts %d", len(PresetNames), len(names))
	}
}
