package wire

// MonthDay is a day of every year: December 1.
type MonthDay struct {
	Month int `json:"month" minimum:"1" maximum:"12"`
	Day   int `json:"day" minimum:"1" maximum:"31"`
}

// ThemeRun is the stretch of every year a theme shows by itself, both days
// included. From after To crosses the new year.
type ThemeRun struct {
	From MonthDay `json:"from"`
	To   MonthDay `json:"to"`
}

// Theme is one of the looks the wall can be drawn with. What it looks like
// is the design system's; the server keeps only when it runs.
type Theme struct {
	// Key names the theme: "christmas".
	Key string `json:"key"`
	// Run is when it shows by itself. Left out for one that shows only when
	// picked, and for Everyday, which shows when nothing else does.
	Run *ThemeRun `json:"run,omitempty"`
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
	// Themes is every theme, Everyday first.
	Themes []Theme `json:"themes"`
}

// ThemeShownInput is the request body for PUT /api/v1/themes/shown.
type ThemeShownInput struct {
	Theme string `json:"theme" minLength:"1" maxLength:"40" pattern:"^[a-z][a-z0-9-]*$"`
}
