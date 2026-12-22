package goals

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The sentences a tracking change answers with.
const (
	sentenceUnowned       = "Some entries belong to nobody on this goal. Say where they go."
	sentenceUnownedUnused = "Only a shared number turning into one each has entries that belong to nobody."
	sentenceGiveTo        = "Say who they go to, and pick someone this goal is for."
	sentenceGiveNobody    = "Name someone only when the entries are given to them."
	sentenceDaysTarget    = "Say how many days the shared number should reach."
	sentenceOwnersApart   = "Change who this goal is for first, then how its numbers are kept."
)

const (
	unownedGive  = "give"
	unownedLeave = "leave"
)

// refuseUnowned is the half of the tracking change that reads nothing and
// writes nothing: the two fields about entries that belong to nobody are
// read only on a change of tracking from shared to each, so on any other
// request a value there is refused, and a retry of the same request is the
// one that does nothing.
func refuseUnowned(in wire.GoalInput) error {
	if in.UnownedEntries != "" {
		return kit.Invalid(sentenceUnownedUnused)
	}
	if in.UnownedToPersonID != nil {
		return kit.Invalid(sentenceGiveNobody)
	}
	return nil
}

// changeTracking turns a goal's one shared number into one each, or back. It
// is called by update-goal inside its transaction, after the reason is
// checked and before anything else is written, and update-goal then skips its
// own syncing of tracks, which is this function's to do. in is the input as
// it was sent; now is the goal as it states itself.
//
// It re-reads the goal's whole life, because a number cannot be shared for
// half a window: the day a change takes effect is not read. No entry is
// deleted or voided and none gets an edit row; the tracking revision is the
// record. A moved entry that would stand beside another on the same day (or
// step) of a goal of ticks stays where it was, on a track that is put away,
// kept and not counted.
func (s *Service) changeTracking(ctx context.Context, tx store.Tx, v *view, row goalRow, now newGoal, in wire.GoalInput, _ dates.Date) error {
	st, err := s.readStored(ctx, tx, row)
	if err != nil {
		return err
	}
	owners := currentOwners(st.people)
	wanted := make([]int64, 0, len(now.People))
	for _, p := range now.People {
		if p.Role == roleOwner {
			wanted = append(wanted, p.PersonID)
		}
	}
	if !sameIDs(owners, wanted) {
		return kit.Invalid(sentenceOwnersApart)
	}
	at := s.deps.Clock.Now()
	ended := v.today
	if row.Tracking == trackingShared {
		return s.sharedToEach(ctx, tx, st, now, in, owners, ended, at)
	}
	if err := refuseUnowned(in); err != nil {
		return err
	}
	return s.eachToShared(ctx, tx, st, now, ended, at)
}

// sharedToEach gives every current owner a track of their own and moves each
// live entry to the track of the person it is for.
func (s *Service) sharedToEach(ctx context.Context, tx store.Tx, st stored, now newGoal, in wire.GoalInput, owners []int64, ended dates.Date, at time.Time) error {
	g := st.row
	switch in.UnownedEntries {
	case "", unownedLeave:
		if in.UnownedToPersonID != nil {
			return kit.Invalid(sentenceGiveNobody)
		}
	case unownedGive:
		if in.UnownedToPersonID == nil || !slices.Contains(owners, *in.UnownedToPersonID) {
			return kit.Invalid(sentenceGiveTo)
		}
	}
	shared, ok := liveTrack(st.tracks, nil)
	if !ok {
		return fmt.Errorf("goals: change tracking of goal %d: no shared track", g.ID)
	}
	unowned, err := countUnownedEntries(ctx, tx, shared.ID, owners)
	if err != nil {
		return fmt.Errorf("goals: change tracking of goal %d: %w", g.ID, err)
	}
	if unowned > 0 && in.UnownedEntries == "" {
		return kit.Invalid(fmt.Sprintf("%s (%d)", sentenceUnowned, unowned))
	}

	mine := map[int64]trackRow{}
	for _, want := range now.Tracks {
		t, err := openTrack(ctx, tx, st.tracks, g.ID, want, at)
		if err != nil {
			return err
		}
		mine[*want.PersonID] = t
	}
	entries, err := listLiveEntries(ctx, tx, []int64{shared.ID})
	if err != nil {
		return fmt.Errorf("goals: change tracking of goal %d: %w", g.ID, err)
	}
	slices.SortFunc(entries, byAge)
	mover := newMover(tx, g, at)
	for i := range entries {
		e := &entries[i]
		to, owned := trackFor(mine, e.PersonID)
		switch {
		case owned:
		case in.UnownedEntries == unownedGive:
			to = mine[*in.UnownedToPersonID]
		default:
			continue // left on the shared track, which is put away below
		}
		if err := mover.move(ctx, e, to, to.PersonID); err != nil {
			return err
		}
	}
	if _, err := endTrack(ctx, tx, shared.ID, ended, at); err != nil {
		return fmt.Errorf("goals: change tracking of goal %d: %w", g.ID, err)
	}
	return nil
}

// eachToShared makes one shared track, or reopens the one put away, moves
// every live entry onto it keeping its person, and puts the tracks of the
// people away.
func (s *Service) eachToShared(ctx context.Context, tx store.Tx, st stored, now newGoal, ended dates.Date, at time.Time) error {
	g := st.row
	var live []trackRow
	for i := range st.tracks {
		if t := st.tracks[i]; t.PersonID != nil && t.EndedOn.IsZero() {
			live = append(live, t)
		}
	}
	want := now.Tracks[0]
	if want.Target == nil && g.Shape == string(score.ShapeTotal) {
		if g.Counting == string(score.CountDays) {
			return kit.Invalid(sentenceDaysTarget)
		}
		want.Target = sumOfTargets(live)
	}
	to, err := openTrack(ctx, tx, st.tracks, g.ID, want, at)
	if err != nil {
		return err
	}
	var entries []entryRow
	for i := range live {
		es, err := listLiveEntries(ctx, tx, []int64{live[i].ID})
		if err != nil {
			return fmt.Errorf("goals: change tracking of goal %d: %w", g.ID, err)
		}
		entries = append(entries, es...)
	}
	slices.SortFunc(entries, byAge)
	mover := newMover(tx, g, at)
	for i := range entries {
		if err := mover.move(ctx, &entries[i], to, nil); err != nil {
			return err
		}
	}
	for i := range live {
		if _, err := endTrack(ctx, tx, live[i].ID, ended, at); err != nil {
			return fmt.Errorf("goals: change tracking of goal %d: %w", g.ID, err)
		}
	}
	return nil
}

// openTrack gives the goal a live track for the person want names (none: the
// shared one) with the numbers want holds: the track put away is reopened if
// there is one, so the goal never has two for one person.
func openTrack(ctx context.Context, tx store.Tx, have []trackRow, goalID int64, want newTrack, at time.Time) (trackRow, error) {
	for i := range have {
		t := have[i]
		if !samePerson(t.PersonID, want.PersonID) {
			continue
		}
		t.TargetMilli, t.StartMilli, t.FloorMilli, t.SortOrder = want.Target, want.Start, want.Floor, want.SortOrder
		if _, err := updateTrack(ctx, tx, t, at); err != nil {
			return trackRow{}, fmt.Errorf("goals: change tracking of goal %d: %w", goalID, err)
		}
		t, err := reopenTrack(ctx, tx, t.ID, at)
		if err != nil {
			return trackRow{}, fmt.Errorf("goals: change tracking of goal %d: %w", goalID, err)
		}
		return t, nil
	}
	t, err := insertTrack(ctx, tx, trackRow{
		GoalID: goalID, PersonID: want.PersonID, StartMilli: want.Start, TargetMilli: want.Target,
		FloorMilli: want.Floor, SortOrder: want.SortOrder,
	}, at)
	if err != nil {
		return trackRow{}, fmt.Errorf("goals: change tracking of goal %d: %w", goalID, err)
	}
	return t, nil
}

// mover moves entries onto tracks, holding that a goal of ticks has one live
// tick for a day (counting days) or for a step (a list) on a track.
type mover struct {
	tx    store.Tx
	g     goalRow
	at    time.Time
	taken map[int64]map[string]bool // track id -> the days or steps already ticked
}

func newMover(tx store.Tx, g goalRow, at time.Time) *mover {
	return &mover{tx: tx, g: g, at: at, taken: map[int64]map[string]bool{}}
}

// tickKey is what two entries of a goal of ticks would share, or "" for a
// goal whose entries add up and so never stand in each other's way.
func (m *mover) tickKey(e *entryRow) string {
	switch {
	case m.g.Shape == string(score.ShapeSteps) && e.StepID != nil:
		return fmt.Sprintf("step:%d", *e.StepID)
	case m.g.Shape == string(score.ShapeTotal) && m.g.Counting == string(score.CountDays):
		return "day:" + e.OnDate.String()
	}
	return ""
}

// move puts an entry on a track, as that track's person when it has one and
// as the entry's own otherwise (person nil). An entry that would double a tick
// the track already has stays where it is.
func (m *mover) move(ctx context.Context, e *entryRow, to trackRow, person *int64) error {
	if key := m.tickKey(e); key != "" {
		seen, ok := m.taken[to.ID]
		if !ok {
			seen = map[string]bool{}
			here, err := listLiveEntries(ctx, m.tx, []int64{to.ID})
			if err != nil {
				return fmt.Errorf("goals: change tracking of goal %d: %w", m.g.ID, err)
			}
			for i := range here {
				seen[m.tickKey(&here[i])] = true
			}
			m.taken[to.ID] = seen
		}
		if seen[key] {
			return nil
		}
		seen[key] = true
	}
	if _, err := moveEntryToTrack(ctx, m.tx, e.ID, to.ID, person, m.at); err != nil {
		return fmt.Errorf("goals: change tracking of goal %d: %w", m.g.ID, err)
	}
	return nil
}

// byAge puts the entry made first first, the lower id deciding a tie.
func byAge(a, b entryRow) int {
	if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
		return c
	}
	switch {
	case a.ID < b.ID:
		return -1
	case a.ID > b.ID:
		return 1
	}
	return 0
}

func trackFor(mine map[int64]trackRow, person *int64) (trackRow, bool) {
	if person == nil {
		return trackRow{}, false
	}
	t, ok := mine[*person]
	return t, ok
}

func liveTrack(tracks []trackRow, person *int64) (trackRow, bool) {
	for i := range tracks {
		if tracks[i].EndedOn.IsZero() && samePerson(tracks[i].PersonID, person) {
			return tracks[i], true
		}
	}
	return trackRow{}, false
}

// currentOwners are the people on the goal as owners who have not left.
func currentOwners(people []goalPersonRow) []int64 {
	var out []int64
	for _, p := range people {
		if p.Role == roleOwner && p.LeftOn.IsZero() {
			out = append(out, p.PersonID)
		}
	}
	return out
}

func sameIDs(a, b []int64) bool {
	a, b = slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b))
	return slices.Equal(a, b)
}

// sumOfTargets is what the people's own targets come to, or nothing when none
// of them had one.
func sumOfTargets(tracks []trackRow) *quantity.Quantity {
	var sum quantity.Quantity
	found := false
	for i := range tracks {
		if tracks[i].TargetMilli != nil {
			sum += *tracks[i].TargetMilli
			found = true
		}
	}
	if !found {
		return nil
	}
	return &sum
}
