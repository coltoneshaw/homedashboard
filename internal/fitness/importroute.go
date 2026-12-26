package fitness

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

type importInput struct{ Body wire.FitnessWorkoutImport }

func (s *Service) importRoutes(api huma.API) {
	huma.Register(api, kit.Op("import-fitness-workout", http.MethodPost, "/fitness/workouts/import", "File a finished workout from outside", "Fitness",
		auth.CapParent, kit.Tells(eventLogged, ID),
		kit.Describe("Files a finished workout for one person. The same sourceId again for that person answers the workout already filed and changes nothing.")), s.importWorkout)
}

func (s *Service) importWorkout(ctx context.Context, in *importInput) (*logOutput, error) {
	fail := func(err error) (*logOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	if err := s.keeper(ctx, in.Body.PersonID); err != nil {
		return fail(err)
	}
	// A repeat is looked for first: what is filed stands, whatever is sent now.
	w, err := getBySource(ctx, s.deps.DB, in.Body.PersonID, sourceHealth, in.Body.SourceID)
	if errors.Is(err, store.ErrNotFound) {
		w, err = s.fileImport(ctx, in.Body)
	}
	if err != nil {
		return fail(err)
	}
	out, err := s.detail(ctx, w)
	if err != nil {
		return fail(err)
	}
	return &logOutput{Body: out}, nil
}

// fileImport files a workout not seen before. When another request files the
// same one first, it answers that one.
func (s *Service) fileImport(ctx context.Context, in wire.FitnessWorkoutImport) (workout, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return workout{}, err
	}
	n, err := importedWorkout(in, dates.In(in.Start, local.Loc), local.Today)
	if err != nil {
		return workout{}, err
	}
	w, err := createWorkout(ctx, s.deps.DB, n, s.deps.Clock.Now())
	if errors.Is(err, errTaken) {
		return getBySource(ctx, s.deps.DB, n.PersonID, n.Source, in.SourceID)
	}
	if err != nil {
		return workout{}, fmt.Errorf("fitness: import: %w", err)
	}
	logged(ctx, w)
	return w, nil
}

// importedWorkout holds an import to the rules of a logged workout. What its
// kind does not keep is left out, not refused: a watch records a distance and
// a time for nearly everything.
func importedWorkout(in wire.FitnessWorkoutImport, day, today dates.Date) (newWorkout, error) {
	as := wire.FitnessWorkoutInput{PersonID: in.PersonID, Day: day.String(), Kind: in.Kind, Title: in.Title, Lifts: in.Lifts}
	switch in.Kind {
	case kindRun:
		as.HundredthMiles, as.Seconds = in.HundredthMiles, in.Seconds
	case kindOther:
		as.Minutes = (in.Seconds + 59) / 60
	}
	n, err := checkedWorkout(as, today, true)
	if err != nil {
		return newWorkout{}, err
	}
	if in.Kind == kindOther {
		n.Seconds = &in.Seconds
	}
	n.Source, n.SourceID = sourceHealth, &in.SourceID
	return n, nil
}
