// Package themes decides which wall theme is on: the default, one that runs
// by date, or one a parent is showing now, and keeps the custom themes a
// parent makes by copying a preset.
//
// What a preset looks like is the design system's
// (web/src/shared/ds/theme/presets.ts). The server knows the presets by key
// only, and a test holds Keys to the keys there. A custom theme's look is
// kept here, and held legible when it is written (legible.go).
package themes

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Everyday is the theme that shows when nothing else does.
const Everyday = "everyday"

// Keys are the themes the wall can draw, Everyday first.
var Keys = []string{Everyday, "christmas", "valentines", "easter", "halloween", "thanksgiving", "newyear"}

// maxCustom is how many custom themes a household can have.
const maxCustom = 12

// topic is what an open screen refetches when the theme changes. The day
// job publishes it too, so a run begins and ends at midnight by itself.
const topic = "themes"

// Service is the themes feature.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Routes are the themes' endpoints.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("get-themes", http.MethodGet, "/themes", "Which theme the wall is drawn with",
		"Themes", auth.CapWall, kit.SameForEveryone()), s.get)
	huma.Register(api, kit.Op("show-theme", http.MethodPut, "/themes/shown", "Show a theme now, whatever the date",
		"Themes", auth.CapParent, kit.Tells("theme.changed", topic)), s.show)
	huma.Register(api, kit.Op("follow-theme-dates", http.MethodDelete, "/themes/shown", "Let the dates pick the theme again",
		"Themes", auth.CapParent, kit.Status(http.StatusNoContent), kit.Tells("theme.changed", topic)), s.follow)
	huma.Register(api, kit.Op("put-theme-run", http.MethodPut, "/themes/{key}/run", "Say when a theme runs by itself",
		"Themes", auth.CapParent,
		kit.Describe("Every year, both days included. A run of dates from December to January crosses the new year. A run by Easter is days from Easter Sunday."), kit.Tells("theme.changed", topic)), s.setRun)
	huma.Register(api, kit.Op("delete-theme-run", http.MethodDelete, "/themes/{key}/run", "Stop a theme running by itself",
		"Themes", auth.CapParent, kit.Status(http.StatusNoContent), kit.Tells("theme.changed", topic)), s.deleteRun)
	huma.Register(api, kit.Op("copy-theme", http.MethodPost, "/themes", "Copy a preset into a custom theme",
		"Themes", auth.CapParent, kit.Status(http.StatusCreated),
		kit.Describe("The look is the preset's as the screen copied it, changed or not. A look whose words cannot be read is refused, naming the pair."),
		kit.Tells("theme.changed", topic)), s.copy)
	huma.Register(api, kit.Op("put-custom-theme", http.MethodPut, "/themes/{key}", "Change a custom theme",
		"Themes", auth.CapParent, kit.Describe("The name and the look, whole."), kit.Tells("theme.changed", topic)), s.put)
	huma.Register(api, kit.Op("delete-custom-theme", http.MethodDelete, "/themes/{key}", "Delete a custom theme",
		"Themes", auth.CapParent, kit.Status(http.StatusNoContent),
		kit.Describe("Refused while it runs by date or is shown now."), kit.Tells("theme.changed", topic)), s.remove)
}

// Seed gives the holiday presets their runs and leaves one theme a parent made, a copy
// of Christmas in greens with no banner. The seed command's --theme is shown
// over the dates, so screenshots match whatever day they are taken on.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	for _, r := range seededRuns {
		if err := setRun(ctx, env.DB, r, env.DB.Now()); err != nil {
			return fmt.Errorf("themes: seed: %w", err)
		}
	}
	winter, err := checked(SeededCustom, &wire.ThemeLook{
		Ground:     "#eef6ee",
		Primary:    []string{"#eef6ee", "#d5e8d8", "#a9cfb1", "#6fa67d", "#2f6b45", "#0f3d24", "#0c331e", "#092818", "#061d11", "#03120a"},
		Accent:     []string{"#fffbe6", "#fff6cc", "#fff0a8", "#ffea90", "#ffe682", "#ffe37a", "#f5d24a", "#e0bb2e", "#b89614", "#8a6f08"},
		Active:     []string{"#e6f6f1", "#cdeae2", "#9fd6c8", "#6ec2ad", "#47b096", "#2fa487", "#229b7e", "#12866b", "#04765d", "#00664e"},
		Decoration: "none",
	})
	if err != nil {
		return fmt.Errorf("themes: seed: %w", err)
	}
	winter.CopiedFrom = "christmas"
	if _, err := addCustom(ctx, env.DB, &winter, env.At(env.Day(-9), 20, 15)); err != nil {
		return fmt.Errorf("themes: seed: %w", err)
	}
	if !slices.Contains(Keys, env.ForceTheme) {
		return nil
	}
	if err := showTheme(ctx, env.DB, env.ForceTheme, env.DB.Now()); err != nil {
		return fmt.Errorf("themes: seed: %w", err)
	}
	return nil
}

// SeededCustom is the name of the custom theme the seed leaves.
const SeededCustom = "Winter"

// seededRuns are the runs the sample home starts with.
var seededRuns = []run{
	{Theme: "christmas", Kind: byDates, FromMonth: 12, FromDay: 1, ToMonth: 1, ToDay: 1},
	{Theme: "valentines", Kind: byDates, FromMonth: 2, FromDay: 7, ToMonth: 2, ToDay: 14},
	{Theme: "easter", Kind: byEaster, FromDays: -7, ToDays: 1},
	{Theme: "halloween", Kind: byDates, FromMonth: 10, FromDay: 24, ToMonth: 10, ToDay: 31},
	{Theme: "thanksgiving", Kind: byDates, FromMonth: 11, FromDay: 20, ToMonth: 11, ToDay: 27},
	{Theme: "newyear", Kind: byDates, FromMonth: 12, FromDay: 30, ToMonth: 1, ToDay: 2},
}

// began reports whether a day is in a run, both ends included, and the day
// that run of it started. A run of dates whose start is after its end
// crosses the new year.
func began(r *run, day dates.Date) (dates.Date, bool) {
	if r.Kind == byEaster {
		sunday := easterSunday(day.Year)
		from := sunday.AddDays(r.FromDays)
		return from, day.Between(from, sunday.AddDays(r.ToDays))
	}
	at := int(day.Month)*100 + day.Day
	from, to := r.FromMonth*100+r.FromDay, r.ToMonth*100+r.ToDay
	year := day.Year
	if at < from {
		year--
	}
	in := from <= at && at <= to
	if from > to {
		in = at >= from || at <= to
	}
	return dates.New(year, time.Month(r.FromMonth), r.FromDay), in
}

// active is the theme to draw with on a day: the one a parent is showing,
// or the one whose run the day is in, or Everyday. Where runs overlap, the
// one that started last wins, so New Year's takes the end of Christmas.
// keys are the themes there are; a key that is not one, left by an older
// build, is passed over.
func active(day dates.Date, shown string, runs []run, keys []string) string {
	if slices.Contains(keys, shown) {
		return shown
	}
	theme := Everyday
	var last dates.Date
	for i := range runs {
		from, in := began(&runs[i], day)
		if !in || !slices.Contains(keys, runs[i].Theme) {
			continue
		}
		if theme == Everyday || from.After(last) {
			theme, last = runs[i].Theme, from
		}
	}
	return theme
}

type themesOutput struct {
	Body wire.Themes
}

func (s *Service) state(ctx context.Context) (*themesOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, fmt.Errorf("themes: %w", err)
	}
	shown, err := shownTheme(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("themes: %w", err)
	}
	runs, err := listRuns(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("themes: %w", err)
	}
	customs, err := listCustom(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("themes: %w", err)
	}
	keys := slices.Clone(Keys)
	for i := range customs {
		keys = append(keys, customs[i].Key)
	}
	out := wire.Themes{Active: active(local.Today, shown, runs, keys), Themes: make([]wire.Theme, 0, len(keys))}
	if slices.Contains(keys, shown) {
		out.Shown = shown
	}
	for i, key := range keys {
		theme := wire.Theme{Key: key}
		if i >= len(Keys) {
			c := &customs[i-len(Keys)]
			theme.IsCustom, theme.Name, theme.CopiedFrom, theme.Look = true, c.Name, c.CopiedFrom, lookOut(&c.Look)
		}
		for i := range runs {
			if runs[i].Theme == key {
				theme.Run = runOut(&runs[i])
			}
		}
		out.Themes = append(out.Themes, theme)
	}
	return &themesOutput{Body: out}, nil
}

// changed answers a change with what the theme now is. Every open screen is
// told to read it again by the operation's kit.Tells.
func (s *Service) changed(ctx context.Context) (*themesOutput, error) {
	out, err := s.state(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

func (s *Service) get(ctx context.Context, _ *struct{}) (*themesOutput, error) {
	out, err := s.state(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

// known is a 404 for a theme there is not: neither a preset this build can
// draw nor a custom one. A custom one is locked until q's transaction ends,
// so it cannot be deleted while a pick or a run naming it is written.
func known(ctx context.Context, q store.Querier, key string) error {
	if slices.Contains(Keys, key) {
		return nil
	}
	if err := holdCustom(ctx, q, key); err != nil {
		return fmt.Errorf("themes: %q: %w", key, err)
	}
	return nil
}

type showInput struct {
	Body wire.ThemeShownInput
}

func (s *Service) show(ctx context.Context, in *showInput) (*themesOutput, error) {
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := known(ctx, tx, in.Body.Theme); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return kit.Invalid("there is no theme called " + in.Body.Theme)
			}
			return err
		}
		return showTheme(ctx, tx, in.Body.Theme, s.deps.Clock.Now())
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.changed(ctx)
}

func (s *Service) follow(ctx context.Context, _ *struct{}) (*struct{}, error) {
	if err := showTheme(ctx, s.deps.DB, "", s.deps.Clock.Now()); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if _, err := s.changed(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}

type runInput struct {
	Key  string `path:"key" maxLength:"40" doc:"The theme's key."`
	Body wire.ThemeRun
}

// isDay reports whether a month has that day in some year: February 29 is
// one, February 30 is not.
func isDay(d wire.MonthDay) bool {
	return d.Day <= dates.New(2024, time.Month(d.Month), 1).DaysInMonth()
}

// runOut is a run as the API says it: the kind and that kind's own pair.
func runOut(r *run) *wire.ThemeRun {
	if r.Kind == byEaster {
		from, to := r.FromDays, r.ToDays
		return &wire.ThemeRun{Kind: byEaster, FromDays: &from, ToDays: &to}
	}
	return &wire.ThemeRun{
		Kind: byDates,
		From: &wire.MonthDay{Month: r.FromMonth, Day: r.FromDay},
		To:   &wire.MonthDay{Month: r.ToMonth, Day: r.ToDay},
	}
}

// runIn is a run as a parent asked for it, or the reason it is not one.
func runIn(theme string, in *wire.ThemeRun) (run, error) {
	dated, offset := in.From != nil || in.To != nil, in.FromDays != nil || in.ToDays != nil
	if in.Kind == byEaster {
		switch {
		case in.FromDays == nil || in.ToDays == nil || dated:
			return run{}, kit.Invalid("a run by Easter takes fromDays and toDays, and no dates")
		case *in.FromDays > *in.ToDays:
			return run{}, kit.Invalid("the run ends before it starts")
		}
		return run{Theme: theme, Kind: byEaster, FromDays: *in.FromDays, ToDays: *in.ToDays}, nil
	}
	switch {
	case in.From == nil || in.To == nil || offset:
		return run{}, kit.Invalid("a run of dates takes from and to, and no days from Easter")
	case !isDay(*in.From) || !isDay(*in.To):
		return run{}, kit.Invalid("that month does not have that day")
	}
	return run{
		Theme: theme, Kind: byDates,
		FromMonth: in.From.Month, FromDay: in.From.Day,
		ToMonth: in.To.Month, ToDay: in.To.Day,
	}, nil
}

func (s *Service) setRun(ctx context.Context, in *runInput) (*themesOutput, error) {
	if in.Key == Everyday {
		return nil, kit.Fail(ctx, s.deps.Log, home.Refused{Msg: "Everyday is what shows when nothing else does."})
	}
	r, err := runIn(in.Key, &in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := known(ctx, tx, in.Key); err != nil {
			return err
		}
		return setRun(ctx, tx, r, s.deps.Clock.Now())
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.changed(ctx)
}

type runKey struct {
	Key string `path:"key" maxLength:"40" doc:"The theme's key."`
}

func (s *Service) deleteRun(ctx context.Context, in *runKey) (*struct{}, error) {
	if err := known(ctx, s.deps.DB, in.Key); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if err := deleteRun(ctx, s.deps.DB, in.Key); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if _, err := s.changed(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}

// DayTopics are what an open screen reads again when the day changes
// (home.DayBound).
func (s *Service) DayTopics() []string { return []string{"themes"} }
