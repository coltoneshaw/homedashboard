package year

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// seedNotes are the notes the sample reset leaves on its first two goals.
var seedNotes = []string{
	"A good week. We kept to it on the days that were busy.",
	"Slower than we meant to be. Next week we start on Monday, not Wednesday.",
}

// Seed writes last week's reset, finished, with a note on two of the goals
// the family has. It finds them through the goals service as the first
// parent, and runs after the goals service's own seed.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	people, err := env.DB.PeopleList(ctx, true)
	if err != nil {
		return fmt.Errorf("year: seed: %w", err)
	}
	var parent auth.Principal
	for i := range people {
		if people[i].Role == auth.RoleParent {
			parent = auth.Principal{Kind: auth.KindPIN, Role: auth.RoleParent, PersonID: people[i].ID}
			break
		}
	}
	if parent.PersonID == 0 {
		return nil // no parent to have kept a reset
	}
	monday := weekOf(env.Today)
	open, err := s.goals.GoalsForReset(ctx, parent, monday)
	if err != nil {
		return fmt.Errorf("year: seed: %w", err)
	}
	at := env.At(monday.AddDays(6), 20, 0)
	err = env.DB.InTx(ctx, func(tx store.Tx) error {
		reset, err := saveReset(ctx, tx, monday, true, at)
		if err != nil {
			return err
		}
		for i := range min(len(open), len(seedNotes)) {
			g := &open[i]
			id, _, err := saveCheckin(ctx, tx, reset.ID, g.Goal.ID, seedNotes[i], at)
			if err != nil {
				return err
			}
			if err := saveSeenTracks(ctx, tx, id, g, at); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("year: seed: %w", err)
	}
	return nil
}
