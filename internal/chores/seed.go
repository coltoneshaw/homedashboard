package chores

import (
	"context"
	"errors"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/dates/repeat"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// everyOne is a rule of every one day, week or month, any day in it; empty
// is a one-off, with no rule.
func everyOne(every string) *repeat.Rule {
	if every == "" {
		return nil
	}
	return &repeat.Rule{Every: repeat.Every(every), Interval: 1}
}

// seedJobs are the family's jobs: each person's own, then three that
// are up for grabs.
func seedJobs(env *seed.Env) []job {
	own := func(who, title, every string, stars, part int) job {
		id := env.P(who)
		return job{Title: title, Rule: everyOne(every), StartsOn: seedStart(env), PersonID: &id, Stars: stars, DayPart: part}
	}
	grab := func(title, note, every string, stars int) job {
		return job{Title: title, Note: note, Rule: everyOne(every), StartsOn: seedStart(env), Stars: stars, DayPart: home.DayPartAnytime}
	}
	vacuum := own("Fi", "Vacuum the stairs", "week", 2, home.DayPartAnytime)
	vacuum.Rule.Weekdays = dates.Weekdays(1) << (4 - 1)
	sheets := own("Jo", "Change the sheets", "week", 3, home.DayPartAnytime)
	sheets.Rule.Weekdays = dates.Weekdays(1) << (5 - 1)
	friday := env.Day(4)
	once := grab("Take the old desk to the dump", "", "", 4)
	once.DueOn = &friday
	return []job{
		own("Alex", "Take out the bins", "week", 2, home.DayPartEvening),
		own("Alex", "Water the garden", "day", 1, home.DayPartMorning),
		own("Jo", "Wipe the kitchen counters", "day", 1, home.DayPartEvening),
		sheets,
		own("Fi", "Feed the dogs", "day", 1, home.DayPartMorning),
		vacuum,
		own("Fi", "Tidy the toy bins", "month", 3, home.DayPartAnytime),
		own("Wren", "Feed the dogs", "day", 1, home.DayPartEvening),
		own("Wren", "Set the table", "day", 1, home.DayPartEvening),
		own("Wren", "Sort the shoes", "week", 2, home.DayPartAnytime),
		grab("Wash the car", "Both of you can help", "week", 3),
		grab("Clear the gutters", "", "month", 5),
		grab("Weed the front bed", "", "week", 2),
		once,
	}
}

// seedTrips are Jo's two trips: one this week, Friday and Saturday, so she is
// back for the Sunday reset, with her counters handed to Alex and her sheets left, and one three weeks
// ago, so the year already has a line. Days are from the seed's Monday, so a
// trip always falls in the week the seed was run.
func seedTrips(env *seed.Env, made map[string]int64) []trip {
	jo, alex := env.P("Jo"), env.P("Alex")
	counters, sheets := made["Jo/Wipe the kitchen counters"], made["Jo/Change the sheets"]
	return []trip{
		{
			PersonID: &jo, Title: "Lake house", FirstDay: env.Day(4), LastDay: env.Day(5), CreatedByID: &jo,
			Jobs: []tripJob{{JobID: counters, StandInID: &alex}, {JobID: sheets}},
		},
		{
			PersonID: &jo, Title: "Visiting family", FirstDay: env.Day(-21), LastDay: env.Day(-19), CreatedByID: &jo,
			Jobs: []tripJob{{JobID: counters, StandInID: &alex}},
		},
	}
}

// Seed writes the sample jobs and trips for make seed.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	at := env.Clock.Now()
	jobs := seedJobs(env)
	names := map[int64]string{}
	for _, p := range []string{"Alex", "Jo", "Fi", "Wren"} {
		names[env.P(p)] = p
	}
	made := map[string]int64{}
	for i := range jobs {
		j, err := createJob(ctx, env.DB, jobs[i], at, env.Day(0))
		if err != nil {
			return fmt.Errorf("chores: seed: %w", err)
		}
		if j.PersonID != nil {
			made[names[*j.PersonID]+"/"+j.Title] = j.ID
		}
	}
	if err := seedDone(ctx, env, made); err != nil {
		return err
	}
	for _, t := range seedTrips(env, made) {
		if _, err := insertTrip(ctx, env.DB, t, at); err != nil {
			return fmt.Errorf("chores: seed: trip: %w", err)
		}
	}
	return nil
}

// seedDone is what the family got done: this week up to yesterday, a
// fuller week behind and four more weeks before it, with Alex ahead in the
// star race. Days count from the
// seed's Monday; a row for today is stamped no later than the clock.
func seedDone(ctx context.Context, env *seed.Env, made map[string]int64) error {
	all := make([]done, 0, 160)
	for _, d := range []int{-7, -6, -5, -4, -3} {
		all = append(all, done{"Alex", "Water the garden", d})
	}
	all = append(all,
		done{"Alex", "Take out the bins", -5}, done{"Alex", "Take out the bins", 0}, done{"Alex", "Water the garden", 0},
		done{"Jo", "Wipe the kitchen counters", -7}, done{"Jo", "Wipe the kitchen counters", -6}, done{"Jo", "Change the sheets", -5},
		done{"Jo", "Wipe the kitchen counters", 0},
		done{"Fi", "Feed the dogs", -7}, done{"Fi", "Feed the dogs", -6}, done{"Fi", "Feed the dogs", -5}, done{"Fi", "Vacuum the stairs", -4},
		done{"Fi", "Feed the dogs", 0},
		done{"Wren", "Feed the dogs", -7}, done{"Wren", "Set the table", -7}, done{"Wren", "Feed the dogs", -6},
		done{"Wren", "Feed the dogs", 0}, done{"Wren", "Set the table", 0},
	)
	all = append(all, seedEarlier()...)
	all = append(all, seedThisWeek(env)...)
	at := env.Clock.Now()
	for _, d := range all {
		id, ok := made[d.who+"/"+d.title]
		if !ok {
			continue
		}
		j, err := getJob(ctx, env.DB, id, env.Day(0))
		if err != nil {
			return fmt.Errorf("chores: seed: done: %w", err)
		}
		day := env.Day(d.day)
		period, occurs, err := timeOf(&j, day)
		if err != nil {
			return fmt.Errorf("chores: seed: done %s: %w", j.Title, err)
		}
		stamp := env.At(day, 18, 0)
		if stamp.After(at) {
			stamp = at
		}
		err = env.DB.InTx(ctx, func(tx store.Tx) error {
			entry, err := env.DB.StarsApplyTx(ctx, tx, store.StarEntry{
				Kind: "earn", Amount: j.Stars, PersonID: j.PersonID, Source: starSource,
				SourceRef: sourceRef(&j, period, occurs), CreatedAt: stamp,
			})
			if err != nil {
				return err
			}
			_, err = insertTick(ctx, tx, tick{
				JobID: j.ID, PeriodStart: period, OccursOn: occurs, PersonID: *j.PersonID, TickedOn: day, StarEntryID: entry.ID, Stars: j.Stars,
			}, at)
			return err
		})
		if err != nil && !errors.Is(err, store.ErrConflict) {
			return fmt.Errorf("chores: seed: done %s: %w", j.Title, err)
		}
	}
	return nil
}

// done is one job someone did, on a day counted from the seed's Monday.
type done struct {
	who, title string
	day        int
}

// seedDailies are the daily jobs, each missed every so many days.
var seedDailies = []struct {
	who, title string
	miss       int
}{
	{"Alex", "Water the garden", 6},
	{"Jo", "Wipe the kitchen counters", 5},
	{"Fi", "Feed the dogs", 9},
	{"Wren", "Feed the dogs", 4},
	{"Wren", "Set the table", 3},
}

// missed says whether the i-th daily job was missed on a day.
func missed(day, i, every int) bool { return (-day+i)%every == 0 }

// seedThisWeek is the days of the seed's week already past, after the Monday
// seedDone lists itself: nothing on a Monday. Jo's counters are done up to
// Thursday, before the trip, and the sheets are left for it.
func seedThisWeek(env *seed.Env) []done {
	var all []done
	for day := 1; env.Day(day).Before(env.Today); day++ {
		for i, d := range seedDailies {
			if d.who == "Jo" {
				if day <= 3 {
					all = append(all, done{d.who, d.title, day})
				}
			} else if !missed(day, i, d.miss) {
				all = append(all, done{d.who, d.title, day})
			}
		}
		switch day {
		case 3:
			all = append(all, done{"Fi", "Vacuum the stairs", day})
		case 5:
			all = append(all, done{"Wren", "Sort the shoes", day})
		}
	}
	return all
}

// seedEarlier is the four weeks before last: the daily jobs done most days
// with a miss now and then, so a streak has a start and a break; each weekly
// job once a week; each monthly job once. Jo's counters stop while she is
// away (days -21 to -19).
// seedStart is the day the seeded jobs start from: the first of the month
// before the earliest seeded tick, so every seeded tick has a time to be for.
func seedStart(env *seed.Env) dates.Date {
	first := env.Day(-35)
	return dates.New(first.Year, first.Month-1, 1)
}

func seedEarlier() []done {
	weekly := []struct {
		who, title string
		on         int
	}{
		{"Alex", "Take out the bins", 1},
		{"Jo", "Change the sheets", 5},
		{"Fi", "Vacuum the stairs", 3},
		{"Wren", "Sort the shoes", 6},
	}
	var all []done
	for day := -35; day <= -8; day++ {
		for i, d := range seedDailies {
			away := d.who == "Jo" && day >= -21 && day <= -19
			if away || missed(day, i, d.miss) {
				continue
			}
			all = append(all, done{d.who, d.title, day})
		}
	}
	for monday := -35; monday <= -14; monday += 7 {
		for _, w := range weekly {
			all = append(all, done{w.who, w.title, monday + w.on})
		}
	}
	return append(all, done{"Fi", "Tidy the toy bins", -30})
}
