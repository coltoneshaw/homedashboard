package rewards

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/seed"
)

// seedRewards are the sample shop: five rewards, three of them on the wheel.
var seedRewards = []reward{
	{Title: "Pick the movie", Detail: "Friday family movie night", Cost: 10, IsOnWheel: true},
	{Title: "Ice cream trip", Detail: "Anywhere you like", Cost: 25, IsOnWheel: true},
	{Title: "Stay up 30 minutes late", Cost: 15, IsOnWheel: true},
	{Title: "Choose dinner", Detail: "Your pick, any night", Cost: 20},
	{Title: "A day out", Detail: "Park, pool or the zoo", Cost: 100},
}

// Seed writes the sample rewards for make seed.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	at := env.Clock.Now()
	for _, r := range seedRewards {
		if _, err := createReward(ctx, env.DB, r, at); err != nil {
			return fmt.Errorf("rewards: seed: %w", err)
		}
	}
	return nil
}
