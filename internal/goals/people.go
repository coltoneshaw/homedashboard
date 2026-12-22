package goals

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// changePeople applies the owners and supporters of a change, when it sends
// either. A list sent is the whole list for its role; one not sent stays.
// Someone taken off keeps their row with the day they left, so the entries
// they logged keep their person. On a goal tracked for each owner, an owner
// who leaves has their number put away from that day (its entries stay) and
// one who joins gets a number, brought back if they had one before, else a
// new one with the target and floor the goal's live numbers have now.
// The caller is a parent: only a parent changes a goal, so a kid cannot hand
// a goal to a sibling or take one.
func changePeople(ctx context.Context, tx store.Tx, g goalRow, in wire.GoalChange, v *view, at time.Time) error {
	if in.OwnerIDs == nil && in.SupportIDs == nil {
		return nil
	}
	rows, err := listGoalPeople(ctx, tx, []int64{g.ID})
	if err != nil {
		return fmt.Errorf("goals: change people: %w", err)
	}
	roles := map[int64]string{} // who is on the goal now
	for _, r := range rows {
		if r.LeftOn.IsZero() {
			roles[r.PersonID] = r.Role
		}
	}
	want := maps.Clone(roles)
	for _, set := range []struct {
		ids  []int64
		role string
	}{{in.OwnerIDs, roleOwner}, {in.SupportIDs, roleSupport}} {
		if set.ids == nil {
			continue
		}
		for id, r := range want {
			if r == set.role {
				delete(want, id)
			}
		}
	}
	for _, set := range []struct {
		ids  []int64
		role string
	}{{in.OwnerIDs, roleOwner}, {in.SupportIDs, roleSupport}} {
		for _, id := range set.ids {
			switch {
			case roles[id] == "" && !slices.ContainsFunc(v.people, func(p store.Person) bool { return p.ID == id && p.Active }):
				return kit.Invalid("That person is not in the household.")
			case want[id] != "":
				return kit.Invalid("A person is on a goal once.")
			}
			want[id] = set.role
		}
	}
	owners := 0
	for _, r := range want {
		if r == roleOwner {
			owners++
		}
	}
	switch {
	case g.Audience == audienceHousehold && owners > 0:
		return kit.Invalid("A goal for the household belongs to nobody in particular, so it has no owner.")
	case g.Audience != audienceHousehold && owners == 0:
		return kit.Invalid("A goal for named people needs at least one of them.")
	}

	today := v.today
	tracks, err := listTracks(ctx, tx, []int64{g.ID})
	if err != nil {
		return fmt.Errorf("goals: change people: %w", err)
	}
	each := g.Tracking == trackingEach
	onFile := map[int64]goalPersonRow{}
	for _, r := range rows {
		onFile[r.PersonID] = r
	}
	// In person order, so the writes are the same every time.
	ids := make([]int64, 0, len(want)+len(roles))
	for id := range want {
		ids = append(ids, id)
	}
	for id := range roles {
		if _, ok := want[id]; !ok {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	for _, id := range ids {
		role, on := want[id]
		before, wasOn := roles[id]
		if on && wasOn && role == before {
			continue
		}
		switch {
		case !on: // taken off
			if err := setGoalPerson(ctx, tx, g.ID, id, before, today, at); err != nil {
				return fmt.Errorf("goals: change people: %w", err)
			}
		case onFile[id].GoalID == 0:
			if _, err := insertGoalPerson(ctx, tx, goalPersonRow{GoalID: g.ID, PersonID: id, Role: role}, at); err != nil {
				return fmt.Errorf("goals: change people: %w", err)
			}
		default: // back on, or a new role
			if err := setGoalPerson(ctx, tx, g.ID, id, role, dates.Date{}, at); err != nil {
				return fmt.Errorf("goals: change people: %w", err)
			}
		}
		if !each {
			continue
		}
		if err := changeTrackFor(ctx, tx, g.ID, id, on && role == roleOwner, tracks, today, at); err != nil {
			return err
		}
	}
	return nil
}

// changeTrackFor puts a person's number away (owns false) or gives them one.
func changeTrackFor(ctx context.Context, tx store.Tx, goalID, personID int64, owns bool, tracks []trackRow, today dates.Date, at time.Time) error {
	mine := slices.IndexFunc(tracks, func(t trackRow) bool { return t.PersonID != nil && *t.PersonID == personID })
	switch {
	case !owns && mine >= 0 && tracks[mine].EndedOn.IsZero():
		return wrapPeople(setTrackEnded(ctx, tx, tracks[mine].ID, today, at))
	case !owns || (mine >= 0 && tracks[mine].EndedOn.IsZero()):
		return nil
	case mine >= 0:
		return wrapPeople(setTrackEnded(ctx, tx, tracks[mine].ID, dates.Date{}, at))
	}
	// A new number is made like the goal's others: the first live one is the
	// pattern, else the last one it had.
	pattern, next := trackRow{}, 0
	for i := range tracks {
		next = max(next, tracks[i].SortOrder+1)
		if pattern.ID == 0 || (!pattern.EndedOn.IsZero() && tracks[i].EndedOn.IsZero()) {
			pattern = tracks[i]
		}
	}
	_, err := insertTrack(ctx, tx, trackRow{
		GoalID: goalID, PersonID: &personID, StartMilli: pattern.StartMilli, TargetMilli: pattern.TargetMilli,
		FloorMilli: pattern.FloorMilli, SortOrder: next,
	}, at)
	return wrapPeople(err)
}

func wrapPeople(err error) error {
	if err != nil {
		return fmt.Errorf("goals: change people: %w", err)
	}
	return nil
}
