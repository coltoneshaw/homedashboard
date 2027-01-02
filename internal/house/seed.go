package house

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Seed writes the sample house for make seed: the rooms, scenes, speakers,
// cameras, doors, the garage, the heating, the vacuums and the areas, and
// the rooms the robot vacuum cleans and its map, as a sync would write them. A
// house Home Assistant has already told is left alone, and the first real
// sync takes these rows away before it writes its own.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	err := env.DB.InTx(ctx, func(tx store.Tx) error {
		held, err := store.QueryOne(ctx, tx, "count the house rows", store.Value[int], `SELECT count(*) FROM house_devices`)
		if err != nil || held > 0 {
			return err
		}
		rows := sampleDevices(env.Clock.Now())
		for i := range rows {
			if err := insertSample(ctx, tx, &rows[i]); err != nil {
				return err
			}
		}
		areas := sampleAreas(env.Clock.Now())
		for i := range areas {
			if err := insertSampleArea(ctx, tx, &areas[i]); err != nil {
				return err
			}
		}
		if err := setTicks(ctx, tx, sampleVacuum, sampleTicks); err != nil {
			return err
		}
		mapCamera := SampleMapCamera
		_, err = setMap(ctx, tx, sampleVacuum, &mapCamera, env.Clock.Now())
		return err
	})
	if err != nil {
		return fmt.Errorf("house: seed: %w", err)
	}
	return nil
}
