package fitness

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// historySessions is how many sessions of one exercise the history gives.
const historySessions = 10

func (s *Service) historyRoutes(api huma.API) {
	huma.Register(api, kit.Op("get-fitness-history", http.MethodGet, "/fitness/history", "The last sessions of one exercise", "Fitness", auth.CapWall,
		kit.Describe("The last ten workouts of one person that have the exercise, newest first, each with its sets in order: reps or "+
			"seconds, weight and whether it was a warmup. The exercise matches whatever the case. 404 for a person the reader may not see.")), s.history)
}

type historyInput struct {
	PersonID int64  `query:"personId" minimum:"1" required:"true"`
	Exercise string `query:"exercise" minLength:"1" maxLength:"40" required:"true"`
}

type historyOutput struct{ Body wire.FitnessHistory }

func (s *Service) history(ctx context.Context, in *historyInput) (*historyOutput, error) {
	fail := func(err error) (*historyOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	people, _, err := s.visible(ctx)
	if err != nil {
		return fail(err)
	}
	if !canSee(people, in.PersonID) {
		return fail(fmt.Errorf("fitness: history of %d: %w", in.PersonID, store.ErrNotFound))
	}
	exercise := plainText(in.Exercise)
	found, err := listHistory(ctx, s.deps.DB, in.PersonID, exercise, historySessions)
	if err != nil {
		return fail(fmt.Errorf("fitness: history: %w", err))
	}
	return &historyOutput{Body: wire.FitnessHistory{Exercise: exercise, Sessions: found}}, nil
}

type historyRow struct {
	Workout int64
	Day     string
	Set     wire.FitnessSet
}

// listHistory reads the last `keep` workouts of a person that have the
// exercise, newest first, each with its sets of it in order, warmups too.
func listHistory(ctx context.Context, q store.Querier, personID int64, exercise string, keep int) ([]wire.FitnessHistorySession, error) {
	rows, err := store.QueryAll(ctx, q, "list fitness history", func(row store.Row) (historyRow, error) {
		var r historyRow
		var reps, seconds *int
		err := row.Scan(&r.Workout, &r.Day, &reps, &seconds, &r.Set.Tenths, &r.Set.IsWarmup)
		r.Set.Reps, r.Set.Seconds = deref(reps), deref(seconds)
		return r, err
	}, `
		SELECT workout_id, day, reps, seconds, tenths, is_warmup FROM (
			SELECT w.id AS workout_id, to_char(w.day, 'YYYY-MM-DD') AS day, s.reps, s.seconds, s.tenths, s.is_warmup, s.lift_order, s.set_no,
				DENSE_RANK() OVER (ORDER BY w.day DESC, w.id DESC) AS recency
			FROM fitness_sets s JOIN fitness_workouts w ON w.id = s.workout_id
			WHERE w.person_id = $1 AND lower(s.lift) = lower($2)
		) ranked
		WHERE recency <= $3
		ORDER BY recency, lift_order, set_no`, personID, strings.TrimSpace(exercise), keep)
	if err != nil {
		return nil, err
	}
	out := []wire.FitnessHistorySession{}
	for _, r := range rows {
		if n := len(out); n == 0 || out[n-1].WorkoutID != r.Workout {
			out = append(out, wire.FitnessHistorySession{WorkoutID: r.Workout, Day: r.Day})
		}
		out[len(out)-1].Sets = append(out[len(out)-1].Sets, r.Set)
	}
	return out, nil
}
