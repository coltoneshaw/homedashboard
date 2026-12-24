package themes

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The custom themes: a preset a parent copied and changed. Each one is
// checked whole on every write: its shape, then that every word on it can
// be read.

// lookIn reads a look from the wire, its greeting trimmed. Colors are
// taken as sent: one that is not #rrggbb is refused, not guessed at.
func lookIn(l *wire.ThemeLook) look {
	out := look{
		Ground: l.Ground, Primary: l.Primary, Accent: l.Accent, Active: l.Active, Decoration: l.Decoration,
	}
	if l.Banner != nil {
		out.Banner, out.Greeting = l.Banner.Fill, strings.TrimSpace(l.Banner.Greeting)
	}
	return out
}

// lookOut writes a look for the wire.
func lookOut(l *look) *wire.ThemeLook {
	out := &wire.ThemeLook{
		Ground: l.Ground, Primary: l.Primary, Accent: l.Accent, Active: l.Active, Decoration: l.Decoration,
	}
	if l.Banner != nil {
		out.Banner = &wire.ThemeBanner{Fill: l.Banner, Greeting: l.Greeting}
	}
	return out
}

// checked is a custom theme ready to store, or a 422 saying what is wrong.
func checked(name string, l *wire.ThemeLook) (custom, error) {
	clean, err := kit.Name(name)
	if err != nil {
		return custom{}, err
	}
	c := custom{Name: clean, Look: lookIn(l)}
	if c.Look.Banner != nil && c.Look.Greeting == "" {
		return custom{}, kit.Invalid("The banner needs a greeting.")
	}
	if why := c.Look.illegible(); why != "" {
		return custom{}, kit.Invalid(why)
	}
	return c, nil
}

// sameName is the sentence for a name another custom theme has.
const sameName = "There is already a theme with that name."

type copyInput struct {
	Body wire.ThemeCopyInput
}

func (s *Service) copy(ctx context.Context, in *copyInput) (*themesOutput, error) {
	if !slices.Contains(Keys, in.Body.CopiedFrom) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("there is no preset called "+in.Body.CopiedFrom))
	}
	c, err := checked(in.Body.Name, &in.Body.Look)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	c.CopiedFrom = in.Body.CopiedFrom
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		// One copy at a time, so two at once cannot pass the cap together.
		if err := store.Exec(ctx, tx, "lock custom themes", `LOCK TABLE theme_custom IN SHARE ROW EXCLUSIVE MODE`); err != nil {
			return err
		}
		n, err := countCustom(ctx, tx)
		if err != nil {
			return err
		}
		if n >= maxCustom {
			return kit.Refuse(fmt.Sprintf("There are already %d custom themes. Delete one first.", maxCustom))
		}
		_, err = addCustom(ctx, tx, &c, s.deps.Clock.Now())
		return kit.When(err, store.ErrConflict, sameName)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.changed(ctx)
}

type customKey struct {
	Key string `path:"key" maxLength:"40" doc:"The custom theme's key." example:"custom-3"`
}

// putInput declares its own key: huma reads path parameters from the
// input's own fields.
type putInput struct {
	Key  string `path:"key" maxLength:"40" doc:"The custom theme's key." example:"custom-3"`
	Body wire.ThemeCustomInput
}

func (s *Service) put(ctx context.Context, in *putInput) (*themesOutput, error) {
	c, err := checked(in.Body.Name, &in.Body.Look)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	c.Key = in.Key
	_, err = putCustom(ctx, s.deps.DB, &c, s.deps.Clock.Now())
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, kit.When(err, store.ErrConflict, sameName))
	}
	return s.changed(ctx)
}

func (s *Service) remove(ctx context.Context, in *customKey) (*struct{}, error) {
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		shown, err := shownTheme(ctx, tx)
		if err != nil {
			return err
		}
		if shown == in.Key {
			return kit.Refuse("That theme is shown now. Let the dates pick the theme first.")
		}
		runs, err := listRuns(ctx, tx)
		if err != nil {
			return err
		}
		for i := range runs {
			if runs[i].Theme == in.Key {
				return kit.Refuse("That theme runs by date. Stop its run first.")
			}
		}
		return deleteCustom(ctx, tx, in.Key)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if _, err := s.changed(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
