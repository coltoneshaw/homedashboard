package chores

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

const (
	// The topics a trip changes besides chores: the to-do list and the
	// calendar's trip entry.
	tripCalendar = "calendar"
	tripTodos    = "todos"

	excusedSentence = "That job is excused that day."
	// personGoneSentence is the kit's own for a person who is not active.
	personGoneSentence = "That person is not here any more."
	overlapSentence    = "They already have a trip in those days."
)

// duty is who has a job on a day: its owner, a stand-in a trip handed it to,
// or nobody when it is excused.
type duty struct {
	// who is the person to do it. Zero for a grab, which is nobody's until
	// somebody does it.
	who int64
	// from is the owner, when a trip handed the job to who.
	from    int64
	excused bool
}

// away is the trips that touch some days.
type away []trip

// covers says whether a trip is on a day.
func (t *trip) covers(day dates.Date) bool { return day.Between(t.FirstDay, t.LastDay) }

// isAway says whether a person is away on a day.
func (a away) isAway(person int64, day dates.Date) bool {
	for i := range a {
		if a[i].covers(day) && (a[i].PersonID == nil || *a[i].PersonID == person) {
			return true
		}
	}
	return false
}

// dutyOf says who has job j on day. A trip for the family excuses every job.
// A trip for the owner excuses or hands over the jobs it names. A job handed
// to someone who is away too is excused.
func (a away) dutyOf(j *job, day dates.Date) duty {
	var d duty
	if j.PersonID != nil {
		d.who = *j.PersonID
	}
	for i := range a {
		if a[i].covers(day) && a[i].PersonID == nil {
			d.excused = true
			return d
		}
	}
	if j.PersonID == nil {
		return d
	}
	for i := range a {
		t := &a[i]
		if !t.covers(day) || t.PersonID == nil || *t.PersonID != d.who {
			continue
		}
		k := slices.IndexFunc(t.Jobs, func(tj tripJob) bool { return tj.JobID == j.ID })
		if k < 0 {
			continue
		}
		if t.Jobs[k].StandInID == nil || a.isAway(*t.Jobs[k].StandInID, day) {
			d.excused = true
			return d
		}
		d.from, d.who = d.who, *t.Jobs[k].StandInID
	}
	return d
}

// awayIn loads the trips that touch from to to. A job handed to a stand-in who
// has left the family is excused: the one place that is decided, so the real
// day, the board and the Travel week agree.
func (s *Service) awayIn(ctx context.Context, q store.Querier, from, to dates.Date) (away, error) {
	trips, err := listTrips(ctx, q, from, to)
	if err != nil {
		return nil, fmt.Errorf("chores: %w", err)
	}
	family, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("chores: %w", err)
	}
	here := map[int64]bool{}
	for i := range family {
		here[family[i].ID] = true
	}
	for i := range trips {
		for k := range trips[i].Jobs {
			if id := trips[i].Jobs[k].StandInID; id != nil && !here[*id] {
				trips[i].Jobs[k].StandInID = nil
			}
		}
	}
	return trips, nil
}

// dutyOn says who has a job on a day, from what is stored now.
func (s *Service) dutyOn(ctx context.Context, j *job, day dates.Date) (duty, error) {
	a, err := s.awayIn(ctx, s.deps.DB, day, day)
	if err != nil {
		return duty{}, err
	}
	return a.dutyOf(j, day), nil
}

// handedFrom is the owner a trip handed a job over from, for the wire.
func (d duty) handedFrom() *int64 {
	if d.from == 0 {
		return nil
	}
	from := d.from
	return &from
}

// Travel returns who is away in a range of days. A trip for the family is one
// entry for the household (PersonID zero); a trip for a person is one for them.
func (s *Service) Travel(ctx context.Context, from, to dates.Date) ([]home.Travel, error) {
	trips, err := s.awayIn(ctx, s.deps.DB, from, to)
	if err != nil {
		return nil, err
	}
	out := make([]home.Travel, 0, len(trips))
	for i := range trips {
		t := &trips[i]
		who := int64(0)
		if t.PersonID != nil {
			who = *t.PersonID
		}
		out = append(out, home.Travel{PersonID: who, From: t.FirstDay, To: t.LastDay})
	}
	return out, nil
}

// Dates contributes each trip to the calendar as an all-day entry. Trips say
// when the house will be empty, so a service token is never told of them, and
// anyone else is told only as the parents' rule for chores.trips allows: open
// to the family and the wall until a parent says otherwise.
func (s *Service) Dates(ctx context.Context, from, to dates.Date, viewer auth.Principal) ([]home.Event, error) {
	if viewer.Kind == auth.KindService {
		return nil, nil
	}
	sight, err := kit.SeesAs(ctx, s.deps.DB, viewer)
	if err != nil {
		return nil, fmt.Errorf("chores: %w", err)
	}
	if !sight.Can(true, tripsThing, ID+".page") {
		return nil, nil
	}
	trips, err := s.awayIn(ctx, s.deps.DB, from, to)
	if err != nil {
		return nil, err
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, fmt.Errorf("chores: %w", err)
	}
	out := make([]home.Event, 0, len(trips))
	for i := range trips {
		t := &trips[i]
		title := t.Title
		if title == "" {
			title = "Away"
		}
		people := []int64{}
		if t.PersonID != nil {
			people = append(people, *t.PersonID)
		}
		label := t.FirstDay.Long()
		if t.LastDay != t.FirstDay {
			label += " to " + t.LastDay.Long()
		}
		out = append(out, home.Event{
			ID: fmt.Sprintf("trip-%d", t.ID), Title: title,
			Start: t.FirstDay.Start(local.Loc), End: t.LastDay.AddDays(1).Start(local.Loc),
			AllDay: true, Family: t.PersonID == nil, ShowInWeek: true, Display: "normal", Kind: "travel",
			PersonIDs: people, DayLabel: label, TimeLabel: "All day", StartLabel: "All day", Page: TravelPage,
		})
	}
	return out, nil
}

func (s *Service) registerTripRoutes(api huma.API) {
	huma.Register(api, kit.Op("list-chore-trips", http.MethodGet, "/chores/trips", "The chore trips",
		"Chores", auth.CapParent,
		kit.Describe("Trips that end on or after the day asked for (today when left out), earliest first.")), s.listTripsRoute)
	huma.Register(api, kit.Op("add-chore-trip", http.MethodPost, "/chores/trips", "Add a trip",
		"Chores", auth.CapParent, kit.Status(http.StatusCreated),
		kit.Describe("Excuses or hands over the traveler's jobs for the days. 409 when they already have a trip in "+
			"those days, 422 (That one is someone else's.) for a job that is not the traveler's, or for a stand-in who is the traveler."),
		kit.Tells(eventChanged, ID, tripTodos, tripCalendar, "people")), s.addTrip)
	huma.Register(api, kit.Op("change-chore-trip", http.MethodPut, "/chores/trips/{id}", "Change a trip",
		"Chores", auth.CapParent, kit.Tells(eventChanged, ID, tripTodos, tripCalendar, "people")), s.changeTrip)
	huma.Register(api, kit.Op("remove-chore-trip", http.MethodDelete, "/chores/trips/{id}", "Remove a trip",
		"Chores", auth.CapParent, kit.Status(http.StatusNoContent),
		kit.Tells(eventChanged, ID, tripTodos, tripCalendar, "people")), s.removeTrip)
}

func toWireTrip(t *trip) wire.ChoreTrip {
	jobs := make([]wire.ChoreTripJob, 0, len(t.Jobs))
	for _, j := range t.Jobs {
		jobs = append(jobs, wire.ChoreTripJob{JobID: j.JobID, StandInID: j.StandInID})
	}
	return wire.ChoreTrip{
		ID: t.ID, CreatedBy: t.CreatedByID,
		ChoreTripInput: wire.ChoreTripInput{
			PersonID: t.PersonID, Title: t.Title, FirstDay: t.FirstDay.String(), LastDay: t.LastDay.String(), Jobs: jobs,
		},
	}
}

// tripFrom checks a trip's days and jobs against the traveler's jobs and
// makes the row.
func (s *Service) tripFrom(ctx context.Context, in wire.ChoreTripInput) (trip, error) {
	first, err := kit.ParseDate("firstDay", in.FirstDay)
	if err != nil {
		return trip{}, err
	}
	last, err := kit.ParseDate("lastDay", in.LastDay)
	if err != nil {
		return trip{}, err
	}
	if last.Before(first) {
		return trip{}, kit.Invalid("The last day cannot be before the first.")
	}
	if last.Sub(first) > 60 {
		return trip{}, kit.Invalid("A trip is at most 61 days.")
	}
	t := trip{PersonID: in.PersonID, Title: in.Title, FirstDay: first, LastDay: last, Jobs: []tripJob{}}
	if in.PersonID == nil {
		if len(in.Jobs) > 0 {
			return trip{}, kit.Invalid("A trip for the family excuses every job, so it names none.")
		}
		return t, nil
	}
	own, err := s.jobs(ctx)
	if err != nil {
		return trip{}, fmt.Errorf("chores: %w", err)
	}
	active, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return trip{}, fmt.Errorf("chores: %w", err)
	}
	seen := map[int64]bool{}
	for _, tj := range in.Jobs {
		k := slices.IndexFunc(own, func(j job) bool { return j.ID == tj.JobID })
		if k < 0 || own[k].PersonID == nil || *own[k].PersonID != *in.PersonID {
			return trip{}, kit.Invalid(kit.NotYours)
		}
		if seen[tj.JobID] {
			return trip{}, kit.Invalid("Each job is named once.")
		}
		seen[tj.JobID] = true
		if tj.StandInID != nil && *tj.StandInID == *in.PersonID {
			return trip{}, kit.Invalid("The traveler cannot stand in for themselves.")
		}
		if tj.StandInID != nil && !slices.ContainsFunc(active, func(p store.Person) bool { return p.ID == *tj.StandInID }) &&
			s.personExists(ctx, *tj.StandInID) {
			return trip{}, kit.Invalid("A stand-in has to be someone who is active.")
		}
		t.Jobs = append(t.Jobs, tripJob{JobID: tj.JobID, StandInID: tj.StandInID})
	}
	return t, nil
}

// personExists says whether a person is in the household at all, active or
// not, so a stranger still fails on the foreign key.
func (s *Service) personExists(ctx context.Context, id int64) bool {
	_, err := s.deps.DB.PersonGet(ctx, id)
	return err == nil
}

// tripFault gives the store's errors the sentences a parent reads.
func tripFault(err error) error {
	err = kit.When(err, store.ErrConflict, overlapSentence)
	return kit.When(err, store.ErrReferenced, "That person is not in the family.")
}

type tripsOutput struct{ Body wire.ChoreTrips }

type tripOutput struct{ Body wire.ChoreTrip }

type tripsInput struct {
	From string `query:"from" format:"date" doc:"Trips that end on or after this day. Today when left out."`
}

func (s *Service) listTripsRoute(ctx context.Context, in *tripsInput) (*tripsOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("chores: %w", err))
	}
	from := local.Today
	if in.From != "" {
		if from, err = kit.ParseDate("from", in.From); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
	}
	trips, err := listTripsFrom(ctx, s.deps.DB, from)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("chores: %w", err))
	}
	out := wire.ChoreTrips{Trips: make([]wire.ChoreTrip, 0, len(trips))}
	for i := range trips {
		out.Trips = append(out.Trips, toWireTrip(&trips[i]))
	}
	return &tripsOutput{Body: out}, nil
}

type addTripInput struct{ Body wire.ChoreTripInput }

func (s *Service) addTrip(ctx context.Context, in *addTripInput) (*tripOutput, error) {
	t, err := s.tripFrom(ctx, in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if by, ok := kit.Actor(ctx); ok {
		t.CreatedByID = &by
	}
	var made trip
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		var err error
		made, err = insertTrip(ctx, tx, t, s.deps.Clock.Now())
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, tripFault(err))
	}
	return &tripOutput{Body: toWireTrip(&made)}, nil
}

type changeTripInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The id of the trip."`
	Body wire.ChoreTripInput
}

func (s *Service) changeTrip(ctx context.Context, in *changeTripInput) (*tripOutput, error) {
	t, err := s.tripFrom(ctx, in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var made trip
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		var err error
		made, err = updateTrip(ctx, tx, in.ID, t, s.deps.Clock.Now())
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, tripFault(err))
	}
	return &tripOutput{Body: toWireTrip(&made)}, nil
}

func (s *Service) removeTrip(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	if err := deleteTrip(ctx, s.deps.DB, in.ID); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}
