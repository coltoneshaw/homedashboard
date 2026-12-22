package year

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The reset's tag, and what saving it tells the screens.
const (
	tag        = "Goals"
	topic      = "goals"
	eventSaved = "goal.reset.saved"
)

// Routes are the reset's two endpoints (07-backend-and-api.md section 5.5).
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("get-goal-reset", http.MethodGet, "/goal-resets/{monday}",
		"The weekly reset: last week's goals, the notes and the next asks", tag, auth.CapWall,
		kit.Describe("A plain read: nothing starts a reset and no row is written. The path value is any day; the "+
			"answer is for the latest Monday-to-Sunday week that ends on or before it, and its monday says which."),
	), s.getReset)
	huma.Register(api, kit.Op("put-goal-reset", http.MethodPut, "/goal-resets/{monday}",
		"Save the weekly reset", tag, auth.CapWall,
		kit.Tells(eventSaved, topic),
		kit.Describe("The whole reset: one note per goal and whether it is finished. The path value must be a "+
			"Monday, not after this week's. Someone must have tapped their face. A note for a goal the caller "+
			"may not see is left as it was. Finishing takes the notice down. Ticks made at the reset are "+
			"ordinary create-goal-entry calls with via reset."),
	), s.putReset)
}

type getResetInput struct {
	Monday string `path:"monday" format:"date" doc:"Any day; the reset is for the week that ended on or before it."`
}

type resetOutput struct {
	Body wire.GoalReset
}

func (s *Service) getReset(ctx context.Context, in *getResetInput) (*resetOutput, error) {
	day, err := kit.ParseDate("monday", in.Monday)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out, err := s.answer(ctx, weekOf(day))
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &resetOutput{Body: out}, nil
}

type putResetInput struct {
	Monday string `path:"monday" format:"date" doc:"The Monday of the week the reset is for."`
	Body   wire.GoalResetInput
}

func (s *Service) putReset(ctx context.Context, in *putResetInput) (*resetOutput, error) {
	monday, err := kit.ParseDate("monday", in.Monday)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if monday.Weekday() != 1 {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("A reset is for a week, so give the Monday it starts on."))
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("year: save reset: %w", err))
	}
	if monday.After(local.Today.Monday()) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("That week has not started."))
	}
	if _, ok := kit.Actor(ctx); !ok {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse("Tap your face first."))
	}
	open, err := s.goals.GoalsForReset(ctx, auth.From(ctx), monday)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	byGoal := make(map[int64]*goals.ResetGoal, len(open))
	for i := range open {
		byGoal[open[i].Goal.ID] = &open[i]
	}
	now := s.deps.Clock.Now()
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		reset, err := saveReset(ctx, tx, monday, in.Body.IsFinished, now)
		if err != nil {
			return err
		}
		for _, c := range in.Body.Checkins {
			g, ok := byGoal[c.GoalID]
			if !ok {
				continue // not one the caller may see: left as it was
			}
			id, isNew, err := saveCheckin(ctx, tx, reset.ID, c.GoalID, c.Note, now)
			if err != nil {
				return err
			}
			if !isNew {
				continue
			}
			if err := saveSeenTracks(ctx, tx, id, g, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("year: save reset: %w", err))
	}
	if in.Body.IsFinished {
		if err := kit.Clear(ctx, s.deps, noticeReset, monday.String()); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
	}
	out, err := s.answer(ctx, monday)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &resetOutput{Body: out}, nil
}

// answer is the reset of a week as the caller reads it: every open goal they
// may see, each with its saved note, and whether the reset was finished.
func (s *Service) answer(ctx context.Context, monday dates.Date) (wire.GoalReset, error) {
	open, err := s.goals.GoalsForReset(ctx, auth.From(ctx), monday)
	if err != nil {
		return wire.GoalReset{}, err
	}
	out := wire.GoalReset{Monday: kit.Date(monday), Rows: make([]wire.GoalResetRow, 0, len(open))}
	var notes map[int64]string
	switch reset, err := getReset(ctx, s.deps.DB, monday); {
	case err == nil:
		out.IsFinished = reset.FinishedAt != nil
		if notes, err = notesOf(ctx, s.deps.DB, reset.ID); err != nil {
			return wire.GoalReset{}, fmt.Errorf("year: reset: %w", err)
		}
	case !errors.Is(err, store.ErrNotFound):
		return wire.GoalReset{}, fmt.Errorf("year: reset: %w", err)
	}
	for i := range open {
		g := &open[i]
		row := wire.GoalResetRow{Goal: g.Goal, Tracks: make([]wire.GoalResetTrack, 0, len(g.Tracks)), Note: notes[g.Goal.ID]}
		for _, t := range g.Tracks {
			row.Tracks = append(row.Tracks, wire.GoalResetTrack{
				TrackID: t.TrackID, Health: t.Health, HealthLabel: t.HealthLabel, Week: t.Week, NextAsk: t.NextAsk,
			})
		}
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}
