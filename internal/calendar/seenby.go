package calendar

import (
	"context"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// seenBy is who may see an event, from the rules on the calendars of the
// copies the reader was given (sources): the widest of them, since each
// copy's readers see the event. Everyone is wider than people, and people
// wider than the parents alone; the people of several copies are all
// named. Only people in the family now are named, in the family's order,
// and a rule that names nobody who is left reads as the parents. A locked
// rule decides as kit.Resolve says, so a calendar locked to the parents
// reads as parents.
func (s *Service) seenBy(ctx context.Context, sources []home.EventFeed) (wire.CalendarSeenBy, error) {
	held, err := s.deps.DB.VisibilityList(ctx)
	if err != nil {
		return wire.CalendarSeenBy{}, err
	}
	rules := make(map[string]store.VisibilityRule, len(held))
	for _, r := range held {
		rules[r.Thing] = r
	}
	widest := store.AudienceParents
	var named []int64
	for _, f := range sources {
		e := kit.Resolve(rules, true, feedThing(f.FeedID), feedsThing)
		switch e.Audience {
		case store.AudienceEveryone:
			widest = store.AudienceEveryone
		case store.AudiencePeople:
			if widest == store.AudienceParents {
				widest = store.AudiencePeople
			}
			named = append(named, e.PersonIDs...)
		}
	}
	out := wire.CalendarSeenBy{Audience: widest, PersonIDs: []int64{}}
	if widest != store.AudiencePeople {
		return out, nil
	}
	people, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return wire.CalendarSeenBy{}, err
	}
	for i := range people {
		if slices.Contains(named, people[i].ID) {
			out.PersonIDs = append(out.PersonIDs, people[i].ID)
		}
	}
	if len(out.PersonIDs) == 0 {
		out.Audience = store.AudienceParents
	}
	return out, nil
}
