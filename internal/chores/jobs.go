package chores

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/dates/repeat"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// ID is the module's id, and the topic its screens read again.
const ID = "chores"

const eventChanged = ID + ".changed"

// dayParts maps the wire's words to home.DayPart*.
var dayParts = []string{home.DayPartMorning: "morning", home.DayPartAnytime: "anytime", home.DayPartEvening: "evening"}

// Routes are the wall's reading and ticking, and the parents' endpoints for the jobs.
func (s *Service) Routes(api huma.API) {
	s.registerTickRoutes(api)
	s.registerTripRoutes(api)
	s.registerWeekRoutes(api)
	huma.Register(api, kit.Op("list-chore-jobs", http.MethodGet, "/chores/jobs", "The chore jobs, in order",
		"Chores", auth.CapParent), s.listJobs)
	huma.Register(api, kit.Op("add-chore-job", http.MethodPost, "/chores/jobs", "Add a chore job",
		"Chores", auth.CapParent, kit.Status(http.StatusCreated), kit.Tells(eventChanged, ID, "todos", "people")), s.addJob)
	// Registered before the {id} routes so the path is never read as an id.
	huma.Register(api, kit.Op("order-chore-jobs", http.MethodPut, "/chores/jobs/order", "Put the chore jobs in order",
		"Chores", auth.CapParent, kit.Describe("Every active job's id once, else 422."), kit.Tells(eventChanged, ID, "todos")), s.orderJobs)
	huma.Register(api, kit.Op("change-chore-job", http.MethodPut, "/chores/jobs/{id}", "Change a chore job",
		"Chores", auth.CapParent, kit.Tells(eventChanged, ID, "todos", "people")), s.changeJob)
	huma.Register(api, kit.Op("remove-chore-job", http.MethodDelete, "/chores/jobs/{id}", "Remove a chore job",
		"Chores", auth.CapParent, kit.Status(http.StatusNoContent),
		kit.Describe("Archives the job: its ticks and stars stay."), kit.Tells(eventChanged, ID, "todos", "people")), s.removeJob)
}

func toWireJob(j *job) wire.ChoreJob {
	part := "anytime"
	if j.DayPart >= 0 && j.DayPart < len(dayParts) {
		part = dayParts[j.DayPart]
	}
	var starts *string
	if j.Rule != nil {
		starts = kit.DatePtr(&j.StartsOn)
	}
	return wire.ChoreJob{
		ID: j.ID, SortOrder: j.SortOrder, RepeatLabel: labelOf(j),
		ChoreJobInput: wire.ChoreJobInput{
			Title: j.Title, Note: j.Note, Repeat: kit.WireRepeat(j.Rule), StartsOn: starts,
			Cadence: cadenceOf(j.Rule), PersonID: j.PersonID, Stars: j.Stars, DayPart: part,
			DueWeekday: dueWeekdayOf(j.Rule), DueOn: kit.DatePtr(j.DueOn),
		},
	}
}

// ruleOf is the rule a cadence stands for: every day, every week (on its
// day, or any day), every month any day; once is no rule.
func ruleOf(cadence string, dueWeekday *int) *repeat.Rule {
	switch cadence {
	case cadenceDaily:
		return &repeat.Rule{Every: repeat.Day, Interval: 1}
	case cadenceWeekly:
		r := &repeat.Rule{Every: repeat.Week, Interval: 1}
		if dueWeekday != nil {
			r.Weekdays = dates.Weekdays(1) << (*dueWeekday - 1)
		}
		return r
	case cadenceMonthly:
		return &repeat.Rule{Every: repeat.Month, Interval: 1}
	}
	return nil
}

// startOf is the first day of the block a cadence's rule starts in on day: the
// Monday, or the 1st for a month.
func startOf(r *repeat.Rule, day dates.Date) dates.Date {
	if r.Every == repeat.Month {
		return dates.New(day.Year, day.Month, 1)
	}
	return day.Monday()
}

// jobFrom checks the rules the validation tags cannot say and makes the row.
// A repeating job keeps prev's startsOn while its rule stays, else starts
// today; a cadence starts at the top of today's week or month, so it falls
// just as it did before there were rules.
func jobFrom(in wire.ChoreJobInput, today dates.Date, prev *job) (job, error) {
	if in.Repeat == nil && in.Cadence == "" {
		return job{}, kit.Invalid("Say how often it comes round.")
	}
	if in.DueWeekday != nil && in.Repeat == nil && in.Cadence != cadenceWeekly {
		return job{}, kit.Invalid("Only a weekly job has a day it is due.")
	}
	once := in.Repeat == nil && in.Cadence == cadenceOnce
	if in.DueOn != nil && !once {
		return job{}, kit.Invalid("Only a one-off job has a day it is due.")
	}
	if once && in.PersonID != nil {
		return job{}, kit.Invalid("A one-off job is up for grabs, so it has no one.")
	}
	if once && in.StartsOn != nil {
		return job{}, kit.Invalid("Only a job that repeats has a day it starts.")
	}
	j := job{
		Title: in.Title, Note: in.Note, PersonID: in.PersonID, Stars: in.Stars,
		DayPart: slices.Index(dayParts, in.DayPart),
	}
	if in.DueOn != nil {
		d, err := kit.ParseDate("dueOn", *in.DueOn)
		if err != nil {
			return job{}, err
		}
		j.DueOn = &d
	}
	if once {
		return j, nil
	}
	starts := today
	if in.Repeat == nil {
		j.Rule = ruleOf(in.Cadence, in.DueWeekday)
		starts = startOf(j.Rule, today)
	}
	if in.StartsOn != nil {
		d, err := kit.ParseDate("startsOn", *in.StartsOn)
		if err != nil {
			return job{}, err
		}
		starts = d
	}
	if in.Repeat != nil {
		r, err := kit.RepeatOf(in.Repeat, starts)
		if err != nil {
			return job{}, err
		}
		j.Rule = r
		if !agrees(in, r) {
			return job{}, kit.Invalid("The cadence says something different from how often it repeats.")
		}
	}
	if prev != nil && prev.Rule != nil && *prev.Rule == *j.Rule && in.StartsOn == nil {
		starts = prev.StartsOn
	}
	j.StartsOn = starts
	if err := j.Rule.Valid(starts); err != nil {
		return job{}, kit.Invalid(err.Error())
	}
	return j, nil
}

// agrees says whether the cadence and dueWeekday sent beside a rule, if any,
// are what a read of that rule answers, so a read sent back as it came is
// always a valid write.
func agrees(in wire.ChoreJobInput, r *repeat.Rule) bool {
	if in.Cadence != "" && in.Cadence != cadenceOf(r) {
		return false
	}
	if in.DueWeekday == nil {
		return true
	}
	due := dueWeekdayOf(r)
	return due != nil && *due == *in.DueWeekday
}

type jobsOutput struct{ Body wire.ChoreJobs }

type jobOutput struct{ Body wire.ChoreJob }

func (s *Service) wireJobs(ctx context.Context) (wire.ChoreJobs, error) {
	rows, err := s.jobs(ctx)
	if err != nil {
		return wire.ChoreJobs{}, fmt.Errorf("chores: %w", err)
	}
	out := wire.ChoreJobs{Jobs: make([]wire.ChoreJob, 0, len(rows))}
	for i := range rows {
		out.Jobs = append(out.Jobs, toWireJob(&rows[i]))
	}
	return out, nil
}

func (s *Service) listJobs(ctx context.Context, _ *struct{}) (*jobsOutput, error) {
	out, err := s.wireJobs(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &jobsOutput{Body: out}, nil
}

type addJobInput struct{ Body wire.ChoreJobInput }

func (s *Service) addJob(ctx context.Context, in *addJobInput) (*jobOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("chores: %w", err))
	}
	j, err := jobFrom(in.Body, local.Today, nil)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	made, err := createJob(ctx, s.deps.DB, j, s.deps.Clock.Now(), local.Today)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, kit.When(err, store.ErrReferenced, "That person is not in the family."))
	}
	return &jobOutput{Body: toWireJob(&made)}, nil
}

type changeJobInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The id of the thing."`
	Body wire.ChoreJobInput
}

func (s *Service) changeJob(ctx context.Context, in *changeJobInput) (*jobOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("chores: %w", err))
	}
	prev, err := getJob(ctx, s.deps.DB, in.ID, local.Today)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	j, err := jobFrom(in.Body, local.Today, &prev)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	made, err := updateJob(ctx, s.deps.DB, in.ID, j, s.deps.Clock.Now(), local.Today)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, kit.When(err, store.ErrReferenced, "That person is not in the family."))
	}
	return &jobOutput{Body: toWireJob(&made)}, nil
}

func (s *Service) removeJob(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	if err := archiveJob(ctx, s.deps.DB, in.ID, s.deps.Clock.Now()); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

type orderJobsInput struct{ Body wire.ChoreJobOrder }

func (s *Service) orderJobs(ctx context.Context, in *orderJobsInput) (*jobsOutput, error) {
	at := s.deps.Clock.Now()
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		// Only the ids are read here, so the day does not matter.
		rows, err := listJobs(ctx, tx, dates.Date{})
		if err != nil {
			return err
		}
		want := slices.Clone(in.Body.IDs)
		have := make([]int64, 0, len(rows))
		for i := range rows {
			have = append(have, rows[i].ID)
		}
		slices.Sort(want)
		slices.Sort(have)
		if !slices.Equal(want, have) {
			return kit.Invalid("Give every job once.")
		}
		for i, id := range in.Body.IDs {
			if err := setJobOrder(ctx, tx, id, i+1, at); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out, err := s.wireJobs(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &jobsOutput{Body: out}, nil
}
