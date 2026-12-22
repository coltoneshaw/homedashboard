package chores

import (
	"context"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// planDays is the most days one plan covers.
const planDays = 62

func (s *Service) registerPlanRoutes(api huma.API) {
	huma.Register(api, kit.Op("get-chore-plan", http.MethodGet, "/chores/plan", "The chore plan for some days",
		"Chores", auth.CapParent,
		kit.Describe("Each day from one date to another (at most 62): who is away, and each job that falls on the day with "+
			"who has it, whether a trip excused or handed it, and whether it is done. A weekly job falls on its due "+
			"weekday (Sunday with none), a monthly one on the month's last day, a one-off on its day. Defaults to this week.")),
		s.getPlan)
}

type planInput struct {
	From string `query:"from" format:"date" doc:"The first day. The Monday of this week when left out."`
	To   string `query:"to" format:"date" doc:"The last day, at most 62 days from the first. Six days after the first when left out."`
}

type planOutput struct{ Body wire.ChorePlan }

func (s *Service) getPlan(ctx context.Context, in *planInput) (*planOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("chores: %w", err))
	}
	from := local.Today.Monday()
	if in.From != "" {
		if from, err = kit.ParseDate("from", in.From); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
	}
	to := from.AddDays(6)
	if in.To != "" {
		if to, err = kit.ParseDate("to", in.To); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
	}
	if to.Before(from) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("The last day cannot be before the first."))
	}
	if to.Sub(from)+1 > planDays {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("A plan is at most 62 days."))
	}
	plan, err := s.plan(ctx, from, to)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &planOutput{Body: plan}, nil
}

// plan draws each day from one date to another.
func (s *Service) plan(ctx context.Context, from, to dates.Date) (wire.ChorePlan, error) {
	jobs, err := listJobs(ctx, s.deps.DB)
	if err != nil {
		return wire.ChorePlan{}, fmt.Errorf("chores: %w", err)
	}
	// Ticks from the start of the first week and month, so a weekly or
	// monthly job's period is in them.
	first := from.Monday()
	if m := from.MonthStart(); m.Before(first) {
		first = m
	}
	ticks, err := listTicks(ctx, s.deps.DB, 0, first, to)
	if err != nil {
		return wire.ChorePlan{}, fmt.Errorf("chores: %w", err)
	}
	trips, err := s.awayIn(ctx, s.deps.DB, from, to)
	if err != nil {
		return wire.ChorePlan{}, err
	}
	out := wire.ChorePlan{Days: make([]wire.ChorePlanDay, 0, to.Sub(from)+1)}
	for day := from; !day.After(to); day = day.AddDays(1) {
		d := wire.ChorePlanDay{Date: day.String(), Away: []wire.ChorePlanAway{}, Duties: []wire.ChoreDuty{}}
		for i := range trips {
			if trips[i].covers(day) {
				d.Away = append(d.Away, wire.ChorePlanAway{TripID: trips[i].ID, PersonID: trips[i].PersonID})
			}
		}
		for i := range jobs {
			j := &jobs[i]
			if !fallsOn(j, day) {
				continue
			}
			d.Duties = append(d.Duties, dutyFor(j, trips.dutyOf(j, day), currentTick(j, day, ticks)))
		}
		out.Days = append(out.Days, d)
	}
	return out, nil
}

// dutyFor draws one job on a day. t is the tick that makes it done, if any.
func dutyFor(j *job, d duty, t *tick) wire.ChoreDuty {
	out := wire.ChoreDuty{
		JobID: j.ID, Title: j.Title, Cadence: j.Cadence, Stars: j.Stars,
		OwnerID: j.PersonID, HandedFrom: d.handedFrom(), IsExcused: d.excused, IsDone: t != nil,
	}
	if d.trip != 0 {
		trip := d.trip
		out.TripID = &trip
	}
	switch {
	case d.excused:
	case d.who != 0:
		who := d.who
		out.PersonID = &who
	case t != nil:
		who := t.PersonID
		out.PersonID = &who
	}
	return out
}
