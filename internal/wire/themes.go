package wire

// MonthDay is a day of every year: December 1.
type MonthDay struct {
	Month int `json:"month" minimum:"1" maximum:"12"`
	Day   int `json:"day" minimum:"1" maximum:"31"`
}

// ThemeRun is when a theme runs by itself, every year, both days included.
// The kind says which pair it carries, and it carries only that one: dates
// has from and to, easter has fromDays and toDays.
type ThemeRun struct {
	Kind     string    `json:"kind" enum:"dates,easter" tstype:"'dates' | 'easter'"`
	From     *MonthDay `json:"from,omitempty"`
	To       *MonthDay `json:"to,omitempty"`
	FromDays *int      `json:"fromDays,omitempty" minimum:"-60" maximum:"60" doc:"Days from Easter Sunday."`
	ToDays   *int      `json:"toDays,omitempty" minimum:"-60" maximum:"60" doc:"Days from Easter Sunday."`
}

// Theme is one of the looks the wall can be drawn with. A preset's look is
// the design system's, by its key; a custom theme brings its own.
type Theme struct {
	// Key names the theme: "christmas", or "custom-3" for one a parent made.
	Key string `json:"key"`
	// Run is when it shows by itself. Left out for one that shows only when
	// picked, and for Everyday, which shows when nothing else does.
	Run *ThemeRun `json:"run,omitempty"`
	// IsCustom is true for a theme a parent made by copying a preset.
	IsCustom bool `json:"isCustom"`
	// Name is a custom theme's name. Left out for a preset, which the design
	// system names.
	Name string `json:"name,omitempty"`
	// CopiedFrom is the preset a custom theme was copied from.
	CopiedFrom string `json:"copiedFrom,omitempty"`
	// Look is what a custom theme is drawn with. Left out for a preset.
	Look *ThemeLook `json:"look,omitempty"`
}

// ThemeLook is what a custom theme is drawn with, in the shape of a preset
// (web/src/shared/ds/theme/presets.ts). Every color is #rrggbb, lowercase,
// and every ten-shade color is ten of them, palest first. The server refuses
// a look whose words cannot be read.
type ThemeLook struct {
	// Ground is the page in the light scheme.
	Ground string `json:"ground" pattern:"^#[0-9a-f]{6}$" example:"#f2f0fa"`
	// Primary is dark surfaces, filled buttons and the hard shadow.
	Primary []string `json:"primary" minItems:"10" maxItems:"10"`
	// Accent is the family color.
	Accent []string `json:"accent" minItems:"10" maxItems:"10"`
	// Active is what is on or picked.
	Active []string `json:"active" minItems:"10" maxItems:"10"`
	// Banner is the header banner. Left out for a theme without one.
	Banner *ThemeBanner `json:"banner,omitempty"`
	// Decoration is what is drawn along the top.
	Decoration string `json:"decoration" enum:"none,lights" tstype:"'none' | 'lights'"`
}

// ThemeBanner is a theme's header banner: its color and its greeting.
type ThemeBanner struct {
	Fill     []string `json:"fill" minItems:"10" maxItems:"10"`
	Greeting string   `json:"greeting" minLength:"1" maxLength:"40" example:"Merry Christmas"`
}

// ThemeCopyInput is the request body for POST /api/v1/themes: a preset
// copied into a custom theme, with the look the screen copied from it,
// changed or not.
type ThemeCopyInput struct {
	CopiedFrom string    `json:"copiedFrom" minLength:"1" maxLength:"40" pattern:"^[a-z][a-z0-9-]*$" example:"christmas"`
	Name       string    `json:"name" minLength:"1" maxLength:"40" example:"Our Christmas"`
	Look       ThemeLook `json:"look"`
}

// ThemeCustomInput is the request body for PUT /api/v1/themes/{key}: a
// custom theme's name and look, whole.
type ThemeCustomInput struct {
	Name string    `json:"name" minLength:"1" maxLength:"40" example:"Our Christmas"`
	Look ThemeLook `json:"look"`
}

// Themes is the response of GET /api/v1/themes: which theme the wall is
// drawn with now, and why.
type Themes struct {
	// Active is the theme to draw with: the one a parent is showing, or the
	// one whose run today is in, or Everyday.
	Active string `json:"active"`
	// Shown is the theme a parent picked over the dates, or "" when the
	// dates decide.
	Shown string `json:"shown"`
	// Themes is every theme: the presets, Everyday first, then the custom
	// ones, oldest first.
	Themes []Theme `json:"themes"`
}

// ThemeShownInput is the request body for PUT /api/v1/themes/shown.
type ThemeShownInput struct {
	Theme string `json:"theme" minLength:"1" maxLength:"40" pattern:"^[a-z][a-z0-9-]*$"`
}
