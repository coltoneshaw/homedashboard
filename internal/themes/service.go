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
var Keys = []string{Everyday, "christmas"}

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
		kit.Describe("Every year, both days included. A run from December to January crosses the new year."), kit.Tells("theme.changed", topic)), s.setRun)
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

// Seed gives Christmas its run and leaves one theme a parent made, a copy
// of Christmas in greens with no banner. The seed command's --theme is shown
// over the dates, so screenshots match whatever day they are taken on.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	christmas := run{Theme: "christmas", FromMonth: 12, FromDay: 1, ToMonth: 1, ToDay: 1}
	if err := setRun(ctx, env.DB, christmas, env.DB.Now()); err != nil {
		return fmt.Errorf("themes: seed: %w", err)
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
// or the first whose run the day is in, or Everyday. keys are the themes
// there are; a key that is not one, left by an older build, is passed over.
func active(day dates.Date, shown string, runs []run, keys []string) string {
	if slices.Contains(keys, shown) {
		return shown
	}
	for i := range runs {
		if slices.Contains(keys, runs[i].Theme) && contains(&runs[i], day) {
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

func (s *Service) setRun(ctx context.Context, in *runInput) (*themesOutput, error) {
	if in.Key == Everyday {
		return nil, kit.Fail(ctx, s.deps.Log, home.Refused{Msg: "Everyday is what shows when nothing else does."})
	}
	if !isDay(in.Body.From) || !isDay(in.Body.To) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("that month does not have that day"))
	}
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := known(ctx, tx, in.Key); err != nil {
			return err
		}
		return setRun(ctx, tx, run{
			Theme:     in.Key,
			FromMonth: in.Body.From.Month, FromDay: in.Body.From.Day,
			ToMonth: in.Body.To.Month, ToDay: in.Body.To.Day,
		}, s.deps.Clock.Now())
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
