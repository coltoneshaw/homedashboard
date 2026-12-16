package goals

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The goal reads (07 section 5.1). Each asks kit.Sees once, through open,
// and answers for its reader: a list leaves out what the reader may not
// see and says so with one bit; one goal asked for by id that the reader
// may not see is the same 404 as one that does not exist.

// tag is the group the operations are listed under.
const tag = "Goals"

// registerReads registers the goal reads.
func (s *Service) registerReads(api huma.API) {
	huma.Register(api, kit.Op("list-goal-types", http.MethodGet, "/goal-types",
		"The types of goal there are", tag, auth.CapWall,
		kit.Describe("Every type the new-goal form offers, in the order it offers them.")), s.listGoalTypes)
	huma.Register(api, kit.Op("list-goals", http.MethodGet, "/goals",
		"Goals, scored for today", tag, auth.CapWall,
		kit.Describe("With no range, every goal live today. With from and to, every goal that is not archived "+
			"whose life touches the range. Narrowed by container (at any depth), by person (what they own) and "+
			"by state. Only what the reader may see; isMoreForParents says whether anything was left out.")),
		s.listGoals)
	huma.Register(api, kit.Op("get-goal", http.MethodGet, "/goals/{id}",
		"One goal", tag, auth.CapWall,
		kit.Describe("One goal with its tracks, steps and people, scored for today. A goal the reader may not "+
			"see is not found.")), s.getGoal)
	huma.Register(api, kit.Op("list-goal-entries", http.MethodGet, "/goals/{id}/entries",
		"One goal's entries", tag, auth.CapWall,
		kit.Describe("The entries of one goal in a range of days, newest first, removed ones included and "+
			"marked.")), s.listGoalEntries)
	huma.Register(api, kit.Op("list-all-goal-entries", http.MethodGet, "/goal-entries",
		"Entries across every goal", tag, auth.CapWall,
		kit.Describe("The entries of every goal the reader may see in a range of days, newest first, each with "+
			"its goal.")), s.listAllGoalEntries)
	huma.Register(api, kit.Op("get-goal-series", http.MethodGet, "/goal-series/{id}",
		"The newest goal of a series", tag, auth.CapWall,
		kit.Describe("The newest goal of the series that the reader may see, closed or archived ones included: "+
			"what a tile keyed by the series reads. span says how far each track's history reaches.")),
		s.getGoalSeries)
}

type goalTypesOutput struct {
	Body wire.GoalTypeList
}

func (s *Service) listGoalTypes(ctx context.Context, _ *struct{}) (*goalTypesOutput, error) {
	if _, err := s.open(ctx); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := wire.GoalTypeList{Types: []wire.GoalType{}}
	all := s.types.All()
	for i := range all {
		t := &all[i]
		out.Types = append(out.Types, describeType(*t))
	}
	return &goalTypesOutput{Body: out}, nil
}

type listGoalsInput struct {
	From        string `query:"from" doc:"The first day of a range, as YYYY-MM-DD; with to, or not at all." example:"2027-01-01"`
	To          string `query:"to" doc:"The last day of the range, included; with from, or not at all." example:"2027-12-31"`
	ContainerID int64  `query:"containerId" minimum:"1" doc:"Only goals under this container, at any depth."`
	kit.ForPerson
	State string `query:"state" enum:"active,done,closed,archived" doc:"Only goals in this state."`
}

type goalListOutput struct {
	Body wire.GoalList
}

func (s *Service) listGoals(ctx context.Context, in *listGoalsInput) (*goalListOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	f := goalFilter{containerID: in.ContainerID, personID: in.PersonID, state: in.State}
	if f.from, f.to, f.hasRange, err = goalRange(in.From, in.To); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	found, err := s.goals(ctx, v, f)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// What was left out is read before the goals are sent: a goal's path
	// asks about its containers, which is not what the request was about.
	kept := v.sight.Kept()
	out := wire.GoalList{Goals: make([]wire.Goal, 0, len(found)), IsMoreForParents: kept}
	open, done := 0, 0
	for _, g := range found {
		out.Goals = append(out.Goals, presentGoal(v, g, presentOpts{marks: marksOnAList}))
		switch stateOf(g) {
		case stateDone:
			open++
			done++
		case stateActive:
			open++
		}
	}
	out.Rollup = presentRollup(rolledOf(found), open, done)
	return &goalListOutput{Body: out}, nil
}

// goalRange reads list-goals' range: both days or neither, in order, and no
// longer than a list by date may ask for. It does not embed kit.DayRange,
// whose "no range" is today alone; here it is "live today".
func goalRange(from, to string) (first, last dates.Date, has bool, err error) {
	switch {
	case from == "" && to == "":
		return dates.Date{}, dates.Date{}, false, nil
	case from == "" || to == "":
		return dates.Date{}, dates.Date{}, false, kit.Invalid("Give both from and to, or neither.")
	}
	first, last, err = kit.DayRange{From: from, To: to}.Dates(dates.Date{})
	return first, last, err == nil, err
}

type goalInput struct {
	ID int64 `path:"id" minimum:"1" doc:"The goal's id."`
}

type goalDetailOutput struct {
	Body wire.GoalDetail
}

func (s *Service) getGoal(ctx context.Context, in *goalInput) (*goalDetailOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	g, err := s.one(ctx, v, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &goalDetailOutput{Body: presentDetail(v, g, presentOpts{marks: marksOnAGoal, span: spanPeriod})}, nil
}

type goalSeriesInput struct {
	ID   int64  `path:"id" minimum:"1" doc:"The series' id: its first goal's."`
	Span string `query:"span" enum:"period,year,all" doc:"How far each track's history reaches. Left out, the running period."`
}

func (s *Service) getGoalSeries(ctx context.Context, in *goalSeriesInput) (*goalDetailOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if _, err := s.series(ctx, v); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	id, ok := newestSeen(v, in.ID)
	if !ok {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: series %d: %w", in.ID, store.ErrNotFound))
	}
	g, err := s.one(ctx, v, id)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	o := presentOpts{marks: marksOnAGoal, span: in.Span}
	if o.span == spanAll {
		if o.earlier, err = s.earlier(ctx, v, []*scoredGoal{g}); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
	}
	return &goalDetailOutput{Body: presentDetail(v, g, o)}, nil
}

type goalEntriesInput struct {
	ID      int64 `path:"id" minimum:"1" doc:"The goal's id."`
	TrackID int64 `query:"trackId" minimum:"1" doc:"Only this track's entries."`
	kit.DayRange
}

type entryListOutput struct {
	Body wire.GoalEntryList
}

func (s *Service) listGoalEntries(ctx context.Context, in *goalEntriesInput) (*entryListOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	row, err := getGoal(ctx, s.deps.DB, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: entries of goal %d: %w", in.ID, err))
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if !v.seen(places[row.ID].SeriesID, row.ContainerID) {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: entries of goal %d: %w", in.ID, store.ErrNotFound))
	}
	from, to, err := in.Dates(v.today)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	entries, err := listEntriesInRange(ctx, s.deps.DB, []int64{row.ID}, from, to)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: entries of goal %d: %w", in.ID, err))
	}
	roles := rolesOf(v)
	out := wire.GoalEntryList{Entries: []wire.GoalEntry{}}
	for i := range entries {
		e := &entries[i]
		if in.TrackID == 0 || e.TrackID == in.TrackID {
			out.Entries = append(out.Entries, presentEntry(*e, row, roles, false))
		}
	}
	return &entryListOutput{Body: out}, nil
}

type allEntriesInput struct {
	kit.DayRange
	kit.ForPerson
}

func (s *Service) listAllGoalEntries(ctx context.Context, in *allEntriesInput) (*entryListOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	from, to, err := in.Dates(v.today)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	rows, err := listGoalsOverlapping(ctx, s.deps.DB, from, to)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: entries: %w", err))
	}
	out := wire.GoalEntryList{Entries: []wire.GoalEntry{}}
	if len(rows) == 0 {
		return &entryListOutput{Body: out}, nil
	}
	byID := make(map[int64]goalRow, len(rows))
	ids := make([]int64, 0, len(rows))
	for i := range rows {
		g := &rows[i]
		byID[g.ID] = *g
		ids = append(ids, g.ID)
	}
	entries, err := listEntriesInRange(ctx, s.deps.DB, ids, from, to)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: entries: %w", err))
	}
	if person, ok := in.Person(); ok {
		entries = slices.DeleteFunc(entries, func(e entryRow) bool { return e.PersonID == nil || *e.PersonID != person })
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// Only the goals the range and the person reach are asked about, in id
	// order, so the flag means something this request reached was left out.
	reached := map[int64]bool{}
	for i := range entries {
		e := &entries[i]
		reached[e.GoalID] = true
	}
	shown := map[int64]bool{}
	for _, id := range ids {
		if reached[id] {
			shown[id] = v.seen(places[id].SeriesID, byID[id].ContainerID)
		}
	}
	out.IsMoreForParents = v.sight.Kept()
	roles := rolesOf(v)
	for i := range entries {
		e := &entries[i]
		if shown[e.GoalID] {
			out.Entries = append(out.Entries, presentEntry(*e, byID[e.GoalID], roles, true))
		}
	}
	return &entryListOutput{Body: out}, nil
}

// rolesOf is each person's role, by id.
func rolesOf(v *view) map[int64]string {
	out := make(map[int64]string, len(v.people))
	for i := range v.people {
		p := &v.people[i]
		out[p.ID] = p.Role
	}
	return out
}
