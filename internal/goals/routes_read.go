package goals

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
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
		kit.Describe("Every type the new-goal form offers, in the order it offers them: the built-in types, then "+
			"each type a module offers while that module is on, with what a parent picks for it. A type whose goals "+
			"only parents may see is listed for a parent alone.")), s.listGoalTypes)
	huma.Register(api, kit.Op("list-goals", http.MethodGet, "/goals",
		"Goals, scored for today", tag, auth.CapWall,
		kit.Describe("With no range, every goal live today. With from and to, every goal that is not archived "+
			"whose life touches the range. Narrowed by container (at any depth), by person (what they own) and "+
			"by state, and by the module whose number a goal follows. Only what the reader may see; isMoreForParents says whether anything was left out.")),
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
	huma.Register(api, kit.Op("list-goal-series", http.MethodGet, "/goal-series",
		"The newest goal of each of several series", tag, auth.CapWall,
		kit.Describe("What get-goal-series answers for each series asked for, in one read, in the order asked. "+
			"A series that does not exist and one the reader may not see are both left out, alike. "+
			"isMoreForParents is the bit list-goals has: something in Goals was left out for this reader, "+
			"whatever was asked for.")),
		s.listGoalSeries)
}

type goalTypesOutput struct {
	Body wire.GoalTypeList
}

// listGoalTypes answers for its reader: an offered type is listed only while
// its module is on, and one whose goals only parents may see only to a parent.
func (s *Service) listGoalTypes(ctx context.Context, _ *struct{}) (*goalTypesOutput, error) {
	registry, err := s.registry()
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	live, err := home.LiveGoalOffers(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: list goal types: %w", err))
	}
	out := wire.GoalTypeList{Types: []wire.GoalType{}}
	all := registry.All()
	for i := range all {
		t := &all[i]
		if t.Module == "" {
			out.Types = append(out.Types, describeType(*t))
		}
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: list goal types: %w", err))
	}
	// A type whose numbers come from an outside system is offered only while
	// that is connected: a goal nobody could finish is a dead end. Goals that
	// already follow one are not touched; they say so when it is not.
	states, err := s.integrationStates(ctx, live)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: list goal types: %w", err))
	}
	for i := range live {
		if live[i].Goal == home.OutputGoalLocked && !sight.Parent() {
			continue
		}
		if !anyConnected(live[i].Integrations, states) {
			continue
		}
		if t, ok := registry.Get(live[i].Key); ok {
			out.Types = append(out.Types, describeOffered(t, live[i]))
		}
	}
	return &goalTypesOutput{Body: out}, nil
}

// integrationStates is where each outside system the offers read from
// stands, read once; nothing is read when no offer has one.
func (s *Service) integrationStates(ctx context.Context, offers []home.GoalOffer) (map[string]string, error) {
	if !slices.ContainsFunc(offers, func(o home.GoalOffer) bool { return len(o.Integrations) > 0 }) {
		return nil, nil
	}
	return kit.IntegrationStates(ctx, s.deps)
}

// anyConnected says whether an offer can be read now: its numbers are the
// module's own, or one of the systems they may come from is connected.
func anyConnected(integrations []string, states map[string]string) bool {
	if len(integrations) == 0 {
		return true
	}
	return slices.ContainsFunc(integrations, func(key string) bool { return states[key] == kit.IntegrationConnected })
}

type listGoalsInput struct {
	From        string `query:"from" doc:"The first day of a range, as YYYY-MM-DD; with to, or not at all." example:"2027-01-01"`
	To          string `query:"to" doc:"The last day of the range, included; with from, or not at all." example:"2027-12-31"`
	ContainerID int64  `query:"containerId" minimum:"1" doc:"Only goals under this container, at any depth."`
	kit.ForPerson
	State  string `query:"state" enum:"active,done,closed,archived" doc:"Only goals in this state."`
	Module string `query:"module" maxLength:"31" pattern:"^[a-z][a-z0-9]*$" doc:"Only goals that follow a number this module keeps."`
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
	if in.Module != "" {
		fed, err := goalsWithSourceOf(ctx, s.deps.DB, in.Module)
		if err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: list goals: %w", err))
		}
		found = slices.DeleteFunc(found, func(g *scoredGoal) bool { return !slices.Contains(fed, g.row.ID) })
	}
	// What was left out is read before the goals are sent: a goal's path
	// asks about its containers, which is not what the request was about.
	kept := v.sight.Kept()
	out := wire.GoalList{Goals: make([]wire.Goal, 0, len(found)), IsMoreForParents: kept}
	for _, g := range found {
		out.Goals = append(out.Goals, presentGoal(v, g, presentOpts{marks: marksOnAList}))
	}
	out.Rollup = rollupOf(found)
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
	found, err := s.newestOf(ctx, v, []int64{in.ID}, in.Span)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if len(found) == 0 {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: series %d: %w", in.ID, store.ErrNotFound))
	}
	return &goalDetailOutput{Body: found[0]}, nil
}

// newestOf is the newest goal of each series asked for that the reader may
// see, as get-goal-series answers it, in the order asked. A series that does
// not exist and one the reader may not see are alike: both are left out.
// The statements it sends do not depend on how many series are asked for.
func (s *Service) newestOf(ctx context.Context, v *view, seriesIDs []int64, span string) ([]wire.GoalDetail, error) {
	if _, err := s.series(ctx, v); err != nil {
		return nil, err
	}
	var picked []int64
	for _, id := range seriesIDs {
		if newest, ok := newestSeen(v, id); ok {
			picked = append(picked, newest)
		}
	}
	rows, err := listGoalsByIDs(ctx, s.deps.DB, picked)
	if err != nil {
		return nil, fmt.Errorf("goals: series: %w", err)
	}
	loaded, err := s.load(ctx, v, rows, v.today)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]*scoredGoal, len(loaded))
	for _, g := range loaded {
		byID[g.row.ID] = g
	}
	o := presentOpts{marks: marksOnAGoal, span: span}
	if o.span == spanAll {
		if o.earlier, err = s.earlier(ctx, v, loaded); err != nil {
			return nil, err
		}
	}
	out := make([]wire.GoalDetail, 0, len(picked))
	for _, id := range picked {
		// A goal deleted since the links were read is left out like any other.
		if g, ok := byID[id]; ok {
			out = append(out, presentDetail(v, g, o))
		}
	}
	return out, nil
}

type goalSeriesListInput struct {
	IDs  []int64 `query:"ids" required:"true" minItems:"1" maxItems:"50" uniqueItems:"true" minimum:"1" doc:"The series' ids (each its first goal's), comma separated: 1 to 50, none twice."`
	Span string  `query:"span" enum:"period,year,all" doc:"How far each track's history reaches. Left out, the running period."`
}

type goalSeriesListOutput struct {
	Body wire.GoalSeriesList
}

func (s *Service) listGoalSeries(ctx context.Context, in *goalSeriesListInput) (*goalSeriesListOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// Sight is asked about every goal first, as list-goals does, so the bit
	// below is the same one and never depends on which series were asked for.
	if err := s.askSight(ctx, v); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	found, err := s.newestOf(ctx, v, in.IDs, in.Span)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &goalSeriesListOutput{Body: wire.GoalSeriesList{Goals: found, IsMoreForParents: v.sight.Kept()}}, nil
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
	read, err := s.read(ctx, v, []goalRow{row})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	reader := readerOf(v)
	reader.dupes = possibleDuplicates(entries)
	out := wire.GoalEntryList{Entries: []wire.GoalEntry{}}
	for i := range entries {
		e := &entries[i]
		if in.TrackID == 0 || e.TrackID == in.TrackID {
			got := presentEntry(*e, row, reader, false)
			got.CanVoid = len(read) == 1 && canVoidEntry(ctx, v, read[0], *e)
			out.Entries = append(out.Entries, got)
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
	person, _ := in.Person()
	out, err := s.entriesAcross(ctx, v, rows, from, to, person, nil)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &entryListOutput{Body: out}, nil
}

// entriesAcross is the entries of some goals in a range that this reader
// may see, newest first, each with its goal; personID, when not zero,
// narrows them to that person's. The flag is worked out as list-goals does
// (askSight): Sight is asked about every goal the route could ever return,
// before the range and person filters, and inScope says which those are
// (nil: every goal). Archived goals are left out whatever inScope is. So it never changes with the reader's own filters.
func (s *Service) entriesAcross(ctx context.Context, v *view, rows []goalRow, from, to dates.Date, personID int64, inScope func(goalRow) bool) (wire.GoalEntryList, error) {
	out := wire.GoalEntryList{Entries: []wire.GoalEntry{}}
	// The entry routes never return an archived goal, so Sight is not asked
	// about one: a hidden archived goal must not say there is more.
	live := func(g goalRow) bool { return g.ArchivedAt == nil && (inScope == nil || inScope(g)) }
	if err := s.askSightAbout(ctx, v, live); err != nil {
		return out, err
	}
	out.IsMoreForParents = v.sight.Kept()
	if len(rows) == 0 {
		return out, nil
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
		return out, fmt.Errorf("goals: entries: %w", err)
	}
	if personID != 0 {
		entries = slices.DeleteFunc(entries, func(e entryRow) bool { return e.PersonID == nil || *e.PersonID != personID })
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return out, err
	}
	reached := map[int64]bool{}
	for i := range entries {
		reached[entries[i].GoalID] = true
	}
	shown := map[int64]bool{}
	for _, id := range ids {
		if reached[id] {
			shown[id] = v.seen(places[id].SeriesID, byID[id].ContainerID)
		}
	}
	// What canVoid weighs (the numbers, the people, the steps) is read once
	// for the goals shown.
	seen := make([]goalRow, 0, len(shown))
	for _, id := range ids {
		if shown[id] {
			seen = append(seen, byID[id])
		}
	}
	read, err := s.read(ctx, v, seen)
	if err != nil {
		return out, err
	}
	defs := make(map[int64]*scoredGoal, len(read))
	for _, g := range read {
		defs[g.row.ID] = g
	}
	reader := readerOf(v)
	reader.dupes = possibleDuplicates(entries)
	for i := range entries {
		e := &entries[i]
		if shown[e.GoalID] {
			got := presentEntry(*e, byID[e.GoalID], reader, true)
			got.CanVoid = canVoidEntry(ctx, v, defs[e.GoalID], *e)
			out.Entries = append(out.Entries, got)
		}
	}
	return out, nil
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

// The container reads (P3.4; 07 section 5.1). A container the reader may
// not see is in no list and its name in no path; one inside it that a rule
// shows to the reader is listed as a top container, its path starting below
// the hidden one.

// The values of list-goal-containers' state.
const (
	containersPutAway = "put_away"
	containersAll     = "all"
)

// registerContainerReads registers the container reads.
func (s *Service) registerContainerReads(api huma.API) {
	huma.Register(api, kit.Op("list-goal-containers", http.MethodGet, "/goal-containers",
		"The containers goals are kept in", tag, auth.CapWall,
		kit.Describe("The tree as one flat list, each container after the one it is in, each with how the goals "+
			"under it stand, in counts. Without state, the containers that are not put away.")), s.listGoalContainers)
	huma.Register(api, kit.Op("get-goal-container", http.MethodGet, "/goal-containers/{id}",
		"One container", tag, auth.CapWall,
		kit.Describe("One container, the containers and goals directly in it, and how each stands. A container "+
			"the reader may not see is not found.")), s.getGoalContainer)
	huma.Register(api, kit.Op("list-goal-container-entries", http.MethodGet, "/goal-containers/{id}/entries",
		"Entries under a container", tag, auth.CapWall,
		kit.Describe("The entries of every goal under a container, at any depth, in a range of days, newest "+
			"first, each with its goal.")), s.listGoalContainerEntries)
}

type containersInput struct {
	State string `query:"state" enum:"live,put_away,all" doc:"Which containers: those not put away (the default), those put away, or all."`
}

type containerListOutput struct {
	Body wire.GoalContainerList
}

func (s *Service) listGoalContainers(ctx context.Context, in *containersInput) (*containerListOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := wire.GoalContainerList{Containers: []wire.GoalContainer{}}
	ordered := v.tree.Ordered()
	if len(ordered) == 0 {
		return &containerListOutput{Body: out}, nil
	}
	h, err := s.holdings(ctx, v)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	for i := range ordered {
		c := &ordered[i]
		// Asked before the state filter, so whether there is more for the
		// parents does not follow the filter.
		if !v.sight.Can(true, v.tree.containerChain(c.ID)...) {
			continue
		}
		_, away := v.tree.PutAwayOn(c.ID)
		switch {
		case in.State == containersAll:
		case in.State == containersPutAway && !away, in.State != containersPutAway && away:
			continue
		}
		out.Containers = append(out.Containers, presentContainer(v, *c, h.rollup(c.ID)))
	}
	out.IsMoreForParents = v.sight.Kept()
	return &containerListOutput{Body: out}, nil
}

type containerInput struct {
	ID int64 `path:"id" minimum:"1" doc:"The container's id."`
}

type containerDetailOutput struct {
	Body wire.GoalContainerDetail
}

func (s *Service) getGoalContainer(ctx context.Context, in *containerInput) (*containerDetailOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	c, err := v.container(in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	h, err := s.holdings(ctx, v)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := wire.GoalContainerDetail{
		GoalContainer: presentContainer(v, c, h.rollup(c.ID)),
		Containers:    []wire.GoalContainer{}, Goals: []wire.Goal{},
	}
	ordered := v.tree.Ordered()
	for i := range ordered {
		child := &ordered[i]
		if v.tree.parentOf(*child) == c.ID && v.sight.Can(true, v.tree.containerChain(child.ID)...) {
			out.Containers = append(out.Containers, presentContainer(v, *child, h.rollup(child.ID)))
		}
	}
	for _, g := range h.goals {
		if g.row.ContainerID == c.ID {
			out.Goals = append(out.Goals, presentGoal(v, g, presentOpts{marks: marksOnAList}))
		}
	}
	return &containerDetailOutput{Body: out}, nil
}

type containerEntriesInput struct {
	ID int64 `path:"id" minimum:"1" doc:"The container's id."`
	kit.DayRange
}

func (s *Service) listGoalContainerEntries(ctx context.Context, in *containerEntriesInput) (*entryListOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	c, err := v.container(in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	from, to, err := in.Dates(v.today)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	rows, err := listGoalsOverlapping(ctx, s.deps.DB, from, to)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: entries under container %d: %w", c.ID, err))
	}
	under := v.tree.Under(c.ID)
	rows = slices.DeleteFunc(rows, func(g goalRow) bool { return !slices.Contains(under, g.ContainerID) })
	out, err := s.entriesAcross(ctx, v, rows, from, to, 0, func(g goalRow) bool { return slices.Contains(under, g.ContainerID) })
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &entryListOutput{Body: out}, nil
}

// container answers one container this reader may see. One that does not
// exist and one the reader may not see answer alike: store.ErrNotFound.
func (v *view) container(id int64) (containerRow, error) {
	c, ok := v.tree.Get(id)
	if !ok || !v.sight.Can(true, v.tree.containerChain(id)...) {
		return containerRow{}, fmt.Errorf("goals: container %d: %w", id, store.ErrNotFound)
	}
	return c, nil
}

// presentContainer is one container on the wire. Its path starts below the
// nearest container the reader may not see, and its parent is left out
// when that is the one above it, so it reads as a top container. Its depth
// is as the reader sees it, the length of its path, so a hidden container
// above it is not given away.
func presentContainer(v *view, c containerRow, rollup wire.GoalRollup) wire.GoalContainer {
	path := v.pathTo(c.ID)
	out := wire.GoalContainer{
		ID: c.ID, Depth: len(path), Name: c.Name, Note: c.Note, Question: c.Question, NoteByID: c.NoteByID, NoteOn: optDate(c.NoteOn),
		SortOrder: c.SortOrder,
		StartOn:   optDate(c.StartOn), EndOn: optDate(c.EndOn), PutAwayOn: optDate(c.PutAwayOn),
		Path: path, Rollup: rollup,
	}
	if len(path) >= 2 {
		out.ParentID = kit.Ptr(path[len(path)-2].ID)
	}
	_, out.IsPutAway = v.tree.PutAwayOn(c.ID)
	return out
}
