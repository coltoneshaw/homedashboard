// Package themes decides which wall theme is on: the default, one that runs
// by date, or one a parent is showing now.
//
// What a theme looks like is the design system's
// (web/src/shared/ds/theme/presets.ts). The server knows the themes by key
// only, and a test holds Keys to the keys there.
package themes

import (
	"context"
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
var Keys = []string{Everyday, "christmas", "valentines", "easter", "halloween", "birthday"}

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
		"Themes", auth.CapWall), s.get)
	huma.Register(api, kit.Op("show-theme", http.MethodPut, "/themes/shown", "Show a theme now, whatever the date",
		"Themes", auth.CapParent, kit.Tells("theme.changed", topic)), s.show)
	huma.Register(api, kit.Op("follow-theme-dates", http.MethodDelete, "/themes/shown", "Let the dates pick the theme again",
		"Themes", auth.CapParent, kit.Status(http.StatusNoContent), kit.Tells("theme.changed", topic)), s.follow)
	huma.Register(api, kit.Op("put-theme-run", http.MethodPut, "/themes/{key}/run", "Say when a theme runs by itself",
		"Themes", auth.CapParent,
		kit.Describe("Every year, both days included. A run from December to January crosses the new year."), kit.Tells("theme.changed", topic)), s.setRun)
	huma.Register(api, kit.Op("delete-theme-run", http.MethodDelete, "/themes/{key}/run", "Stop a theme running by itself",
		"Themes", auth.CapParent, kit.Status(http.StatusNoContent), kit.Tells("theme.changed", topic)), s.deleteRun)
}

// seeded are the runs a new household starts with: the draft dates
// (docs/plan.md, open item 6). Easter moves every year and Birthday follows
// each person's day, so neither has a fixed run; a parent shows them.
var seeded = []run{
	{Theme: "christmas", FromMonth: 12, FromDay: 1, ToMonth: 1, ToDay: 1},
	{Theme: "valentines", FromMonth: 2, FromDay: 7, ToMonth: 2, ToDay: 14},
	{Theme: "halloween", FromMonth: 10, FromDay: 24, ToMonth: 10, ToDay: 31},
}

// Seed gives the seasons their runs. The seed command's --theme is shown
// over the dates, so screenshots match whatever day they are taken on.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	for _, r := range seeded {
		if err := setRun(ctx, env.DB, r, env.DB.Now()); err != nil {
			return fmt.Errorf("themes: seed: %w", err)
		}
	}
	if !slices.Contains(Keys, env.ForceTheme) {
		return nil
	}
	if err := showTheme(ctx, env.DB, env.ForceTheme, env.DB.Now()); err != nil {
		return fmt.Errorf("themes: seed: %w", err)
	}
	return nil
}

// contains reports whether a day of the year is in a run, both ends
// included. A run whose start is after its end crosses the new year.
func contains(r *run, day dates.Date) bool {
	at := int(day.Month)*100 + day.Day
	from, to := r.FromMonth*100+r.FromDay, r.ToMonth*100+r.ToDay
	if from <= to {
		return from <= at && at <= to
	}
	return at >= from || at <= to
}

// active is the theme to draw with on a day: the one a parent is showing,
// or the first whose run the day is in, or Everyday. A key this build does
// not know, left by an older one, is passed over.
func active(day dates.Date, shown string, runs []run) string {
	if slices.Contains(Keys, shown) {
		return shown
	}
	for i := range runs {
		if slices.Contains(Keys, runs[i].Theme) && contains(&runs[i], day) {
			return runs[i].Theme
		}
	}
	return Everyday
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
	out := wire.Themes{Active: active(local.Today, shown, runs), Themes: make([]wire.Theme, 0, len(Keys))}
	if slices.Contains(Keys, shown) {
		out.Shown = shown
	}
	for _, key := range Keys {
		theme := wire.Theme{Key: key}
		for i := range runs {
			if runs[i].Theme == key {
				theme.Run = &wire.ThemeRun{
					From: wire.MonthDay{Month: runs[i].FromMonth, Day: runs[i].FromDay},
					To:   wire.MonthDay{Month: runs[i].ToMonth, Day: runs[i].ToDay},
				}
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

// known is a 404 for a theme this build cannot draw.
func known(key string) error {
	if !slices.Contains(Keys, key) {
		return fmt.Errorf("themes: %q: %w", key, store.ErrNotFound)
	}
	return nil
}

type showInput struct {
	Body wire.ThemeShownInput
}

func (s *Service) show(ctx context.Context, in *showInput) (*themesOutput, error) {
	if !slices.Contains(Keys, in.Body.Theme) {
		return nil, huma.Error422UnprocessableEntity("there is no theme called " + in.Body.Theme)
	}
	if err := showTheme(ctx, s.deps.DB, in.Body.Theme, s.deps.Clock.Now()); err != nil {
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

func (s *Service) setRun(ctx context.Context, in *runInput) (*themesOutput, error) {
	if err := known(in.Key); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if in.Key == Everyday {
		return nil, kit.Fail(ctx, s.deps.Log, home.Refused{Msg: "Everyday is what shows when nothing else does."})
	}
	if !isDay(in.Body.From) || !isDay(in.Body.To) {
		return nil, huma.Error422UnprocessableEntity("that month does not have that day")
	}
	err := setRun(ctx, s.deps.DB, run{
		Theme:     in.Key,
		FromMonth: in.Body.From.Month, FromDay: in.Body.From.Day,
		ToMonth: in.Body.To.Month, ToDay: in.Body.To.Day,
	}, s.deps.Clock.Now())
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.changed(ctx)
}

type runKey struct {
	Key string `path:"key" maxLength:"40" doc:"The theme's key."`
}

func (s *Service) deleteRun(ctx context.Context, in *runKey) (*struct{}, error) {
	if err := known(in.Key); err != nil {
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
