package chores

import (
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

type boardInput struct {
	Date string `query:"date" format:"date" doc:"Any day of the week to show. Today when left out; anyone may ask for this week or last week, only a parent for another."`
}

type boardOutput struct{ Body wire.ChoresBoard }

// thisOrLastWeek says whether date is in today's week or the one that just
// closed, which the whole family may read.
func thisOrLastWeek(date, today dates.Date) bool {
	monday := date.Monday()
	return monday == today.Monday() || monday == today.Monday().AddDays(-7)
}

func (s *Service) getBoard(ctx context.Context, in *boardInput) (*boardOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("chores: %w", err))
	}
	date := local.Today
	if in.Date != "" {
		if date, err = kit.ParseDate("date", in.Date); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
		if !auth.From(ctx).Parent() && !thisOrLastWeek(date, local.Today) {
			return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse("Only a parent can look at another week."))
		}
	}
	board, err := s.board(ctx, date)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &boardOutput{Body: board}, nil
}

// board draws the week that holds date.
func (s *Service) board(ctx context.Context, date dates.Date) (wire.ChoresBoard, error) {
	monday := date.Monday()
	sunday := monday.AddDays(6)
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return wire.ChoresBoard{}, fmt.Errorf("chores: %w", err)
	}
	jobs, err := listJobs(ctx, s.deps.DB)
	if err != nil {
		return wire.ChoresBoard{}, fmt.Errorf("chores: %w", err)
	}
	from, to := window(date)
	ticks, err := listTicks(ctx, s.deps.DB, 0, from, to)
	if err != nil {
		return wire.ChoresBoard{}, fmt.Errorf("chores: %w", err)
	}
	family, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return wire.ChoresBoard{}, fmt.Errorf("chores: %w", err)
	}
	trips, err := s.awayIn(ctx, s.deps.DB, monday, sunday)
	if err != nil {
		return wire.ChoresBoard{}, err
	}

	defaultStars, err := s.defaultStars(ctx)
	if err != nil {
		return wire.ChoresBoard{}, err
	}
	out := wire.ChoresBoard{
		DefaultStars: defaultStars,
		Date:         date.String(), WeekStart: monday.String(), WeekEnd: sunday.String(), MonthStart: date.MonthStart().String(),
		People: []wire.ChorePerson{}, Grabs: []wire.ChoreItem{}, Days: make([]wire.ChoreDay, 0, 7),
	}
	byPerson := map[int64]*wire.ChorePerson{}
	for i := range jobs {
		j := &jobs[i]
		t := currentTick(j, date, ticks)
		if !shows(j, t, monday, sunday) {
			continue
		}
		d := trips.dutyOf(j, date)
		if d.excused {
			continue
		}
		item := itemFor(j, date, ticksOf(ticks, j.ID))
		item.HandedFrom = d.handedFrom()
		item.CanUntick = canUntick(ctx, t, local.Today)
		if j.PersonID == nil {
			out.Grabs = append(out.Grabs, item)
			continue
		}
		p := byPerson[d.who]
		if p == nil {
			p = &wire.ChorePerson{PersonID: d.who, Jobs: []wire.ChoreItem{}}
			byPerson[d.who] = p
		}
		p.Jobs = append(p.Jobs, item)
		if !item.IsDone && (item.Due == home.DueToday || item.Due == home.DueLate) {
			p.LeftToday++
		}
		if !item.IsDone && (item.Cadence != "monthly" || item.Due != home.DueMonth) {
			p.LeftThisWeek++
			p.LeftStars += item.Stars
		}
	}

	counts := weekCounts(jobs, ticks, trips, monday, date)
	perDay := map[dates.Date]map[int64]int{}
	for i := range ticks {
		t := &ticks[i]
		if !t.TickedOn.Between(monday, sunday) {
			continue
		}
		if perDay[t.TickedOn] == nil {
			perDay[t.TickedOn] = map[int64]int{}
		}
		perDay[t.TickedOn][t.PersonID]++
	}
	race, err := s.race(ctx, monday, family)
	if err != nil {
		return wire.ChoresBoard{}, err
	}
	out.IsMoreForParents = race.kept
	for i := range family {
		id := family[i].ID
		if p := byPerson[id]; p != nil {
			if c := counts[id]; c != nil {
				p.DoneSoFar, p.DueSoFar = c.done, c.due
				out.Family.DoneSoFar += c.done
				out.Family.DueSoFar += c.due
			}
			p.CanTick = canTick(ctx, id)
			out.People = append(out.People, *p)
		}
	}
	race.apply(&out)
	for i := range 7 {
		day := monday.AddDays(i)
		d := wire.ChoreDay{Date: day.String(), Done: []wire.ChoreDayDone{}}
		for k := range family {
			if n := perDay[day][family[k].ID]; n > 0 {
				d.Done = append(d.Done, wire.ChoreDayDone{PersonID: family[k].ID, Count: n})
			}
		}
		out.Days = append(out.Days, d)
	}
	return out, nil
}

// defaultStars is what a new weekly job is worth by the star rules: the value
// a job form starts from. A job's own stars are always sent with it; the rules
// are a parent's to read, so the wall learns this one number here.
func (s *Service) defaultStars(ctx context.Context) (int, error) {
	rules, err := s.deps.DB.StarsRules(ctx)
	if err != nil {
		return 0, fmt.Errorf("chores: %w", err)
	}
	return rules.StarsPerWeeklyJob, nil
}

// Key names the to-do source.
func (s *Service) Key() string { return "chore" }

// Todos lists the jobs for a date: each person's own, open and done, and the
// grabs that somebody has done. A grab nobody has done is nobody's to do.
func (s *Service) Todos(ctx context.Context, q home.TodoQuery) ([]home.Todo, error) {
	jobs, err := listJobs(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("chores: %w", err)
	}
	from, to := window(q.Date)
	ticks, err := listTicks(ctx, s.deps.DB, 0, from, to)
	if err != nil {
		return nil, fmt.Errorf("chores: %w", err)
	}
	trips, err := s.awayIn(ctx, s.deps.DB, q.Date, q.Date)
	if err != nil {
		return nil, err
	}
	var out []home.Todo
	for i := range jobs {
		j := &jobs[i]
		t := currentTick(j, q.Date, ticks)
		d := trips.dutyOf(j, q.Date)
		if d.excused || !shows(j, t, q.Date, q.Date) || j.PersonID == nil && t == nil {
			continue
		}
		item := itemFor(j, q.Date, ticksOf(ticks, j.ID))
		item.HandedFrom = d.handedFrom()
		out = append(out, toTodo(j, &item, d.who))
	}
	return out, nil
}

// WeekStats counts the daily and weekly jobs of the week starting monday:
// each daily job once a day, each weekly job once.
func (s *Service) WeekStats(ctx context.Context, monday dates.Date) (home.ChoreWeekStats, error) {
	jobs, err := listJobs(ctx, s.deps.DB)
	if err != nil {
		return home.ChoreWeekStats{}, fmt.Errorf("chores: %w", err)
	}
	from, to := window(monday)
	ticks, err := listTicks(ctx, s.deps.DB, 0, from, to)
	if err != nil {
		return home.ChoreWeekStats{}, fmt.Errorf("chores: %w", err)
	}
	trips, err := s.awayIn(ctx, s.deps.DB, monday, monday.AddDays(6))
	if err != nil {
		return home.ChoreWeekStats{}, err
	}
	var out home.ChoreWeekStats
	counts := weekCounts(jobs, ticks, trips, monday, monday.AddDays(6))
	ids := make([]int64, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		c := counts[id]
		out.Done += c.done
		out.Total += c.due
		out.PerPerson = append(out.PerPerson, home.PersonCount{PersonID: id, Done: c.done, Total: c.due})
	}
	return out, nil
}
