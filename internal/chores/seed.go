package chores

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/seed"
)

// seedJobs are the sample family's jobs: each person's own, then three that
// are up for grabs.
func seedJobs(env *seed.Env) []job {
	own := func(who, title, cadence string, stars, part int) job {
		id := env.P(who)
		return job{Title: title, Cadence: cadence, PersonID: &id, Stars: stars, DayPart: part}
	}
	grab := func(title, note, cadence string, stars int) job {
		return job{Title: title, Note: note, Cadence: cadence, Stars: stars, DayPart: home.DayPartAnytime}
	}
	thursday := 4
	vacuum := own("Fi", "Vacuum the stairs", "weekly", 2, home.DayPartAnytime)
	vacuum.DueWeekday = &thursday
	friday := env.Day(4)
	once := grab("Take the old desk to the dump", "", "once", 4)
	once.DueOn = &friday
	return []job{
		own("Alex", "Take out the bins", "weekly", 2, home.DayPartEvening),
		own("Alex", "Water the garden", "daily", 1, home.DayPartMorning),
		own("Jo", "Wipe the kitchen counters", "daily", 1, home.DayPartEvening),
		own("Jo", "Change the sheets", "weekly", 3, home.DayPartAnytime),
		own("Fi", "Feed the dogs", "daily", 1, home.DayPartMorning),
		vacuum,
		own("Fi", "Tidy the toy bins", "monthly", 3, home.DayPartAnytime),
		own("Wren", "Feed the dogs", "daily", 1, home.DayPartEvening),
		own("Wren", "Set the table", "daily", 1, home.DayPartEvening),
		own("Wren", "Sort the shoes", "weekly", 2, home.DayPartAnytime),
		grab("Wash the car", "Both of you can help", "weekly", 3),
		grab("Clear the gutters", "", "monthly", 5),
		grab("Weed the front bed", "", "weekly", 2),
		once,
	}
}

// Seed writes the sample jobs for make seed.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	at := env.Clock.Now()
	jobs := seedJobs(env)
	for i := range jobs {
		if _, err := createJob(ctx, env.DB, jobs[i], at); err != nil {
			return fmt.Errorf("chores: seed: %w", err)
		}
	}
	return nil
}
