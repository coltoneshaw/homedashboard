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

func (s *Service) registerWeekRoutes(api huma.API) {
	huma.Register(api, kit.Op("get-chore-trips-week", http.MethodGet, "/chores/trips/week", "A week of who does what after trips",
		"Chores", auth.CapParent,
		kit.Describe("Each day of a Monday to Sunday week: who is away and each job that falls on the day with who does it. "+
			"A weekly job falls on its due weekday (Sunday with none), a monthly one on the month's last day, a one-off on "+
			"its day. A day that is not a Monday is snapped to its Monday. Extra is what each stand-in picks up.")),
		s.getWeek)
}

type weekInput struct {
	From string `query:"from" format:"date" doc:"Any day of the week. This week when left out; the answer's weekStart is its Monday."`
}

type weekOutput struct{ Body wire.ChoreTripWeek }

func (s *Service) getWeek(ctx context.Context, in *weekInput) (*weekOutput, error) {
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
	week, err := s.tripWeek(ctx, from.Monday())
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &weekOutput{Body: week}, nil
}

// tripWeek draws the seven days from monday. Who does a job is away.dutyOf,
// the same answer the day's own chores give. A job whose owner has left the
// family is left out.
func (s *Service) tripWeek(ctx context.Context, monday dates.Date) (wire.ChoreTripWeek, error) {
	jobs, err := listJobs(ctx, s.deps.DB)
	if err != nil {
		return wire.ChoreTripWeek{}, fmt.Errorf("chores: %w", err)
	}
	family, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return wire.ChoreTripWeek{}, fmt.Errorf("chores: %w", err)
	}
	trips, err := s.awayIn(ctx, s.deps.DB, monday, monday.AddDays(6))
	if err != nil {
		return wire.ChoreTripWeek{}, err
	}
	out := wire.ChoreTripWeek{WeekStart: monday.String(), Days: make([]wire.ChoreTripDay, 0, 7), Extra: []wire.ChoreExtra{}}
	extra := map[int64]*wire.ChoreExtra{}
	for i := range 7 {
		day := monday.AddDays(i)
		d := wire.ChoreTripDay{Day: day.String(), Away: []int64{}, Jobs: []wire.ChoreWeekJob{}}
		for k := range family {
			if trips.isAway(family[k].ID, day) {
				d.Away = append(d.Away, family[k].ID)
			}
		}
		for k := range jobs {
			j := &jobs[k]
			if !fallsOn(j, day) || j.PersonID != nil && !isHere(family, *j.PersonID) {
				continue
			}
			duty := trips.dutyOf(j, day)
			item := wire.ChoreWeekJob{
				JobID: j.ID, Title: j.Title, OwnerID: j.PersonID,
				IsExcused: duty.excused, IsHandedOver: !duty.excused && duty.from != 0,
			}
			if !duty.excused && duty.who != 0 {
				who := duty.who
				item.DoerID = &who
			}
			if item.IsHandedOver {
				e := extra[duty.who]
				if e == nil {
					e = &wire.ChoreExtra{PersonID: duty.who}
					extra[duty.who] = e
				}
				e.Jobs++
				e.Stars += j.Stars
			}
			d.Jobs = append(d.Jobs, item)
		}
		out.Days = append(out.Days, d)
	}
	for k := range family {
		if e := extra[family[k].ID]; e != nil {
			out.Extra = append(out.Extra, *e)
		}
	}
	return out, nil
}

// isHere says whether a person is in the active family.
func isHere(family []store.Person, id int64) bool {
	return slices.ContainsFunc(family, func(p store.Person) bool { return p.ID == id })
}
