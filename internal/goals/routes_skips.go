package goals

import (
	"context"
	"fmt"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// reasonMax is how long a skip's reason may be, in characters.
const reasonMax = 80

// registerSkipRoutes registers "Skip this week", its Undo and the list. A
// goal the reader may not see is a 404 before a 403, so none is CapParent.
func (s *Service) registerSkipRoutes(api huma.API) {
	huma.Register(api, kit.Op("list-goal-skips", http.MethodGet, "/goal-skips",
		"A goal's skips", tag, auth.CapWall,
		kit.Describe("A parent's skips and paused gaps of a goal the reader may see, by first day. The reason "+
			"is sent only to a parent. Time away is Chores' trips and is not listed.")), s.listGoalSkips)
	huma.Register(api, kit.Op("create-goal-skip", http.MethodPost, "/goal-skips",
		"Skip a window of a goal", tag, auth.CapWall,
		kit.Describe("Skips the window of the goal that holds the day sent (a week, a month: whatever the goal "+
			"is judged by), past, today or to come, for one owner of a goal tracked one each or for everyone "+
			"on it. A skipped window is neither a hit nor a miss. Only a parent skips."),
		kit.Tells("goals.skip.added", moduleID, "todos", "people")), s.createGoalSkip)
	huma.Register(api, kit.Op("delete-goal-skip", http.MethodDelete, "/goal-skips/{id}",
		"Undo a skip", tag, auth.CapWall, kit.Status(http.StatusNoContent),
		kit.Describe("Takes a skip or a paused gap back: a miss it covered is back on the next read. Only a "+
			"parent."),
		kit.Tells("goals.skip.removed", moduleID, "todos", "people")), s.deleteGoalSkip)
}

type listSkipsInput struct {
	GoalID int64 `query:"goalId" required:"true" minimum:"1" doc:"The goal's id."`
}

type skipListOutput struct {
	Body wire.GoalSkipList
}

func (s *Service) listGoalSkips(ctx context.Context, in *listSkipsInput) (*skipListOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	g, err := s.one(ctx, v, in.GoalID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &skipListOutput{Body: wire.GoalSkipList{Skips: presentSkips(v, g)}}, nil
}

type createSkipInput struct {
	Body wire.GoalSkipInput
}

type skipOutput struct {
	Body wire.GoalSkip
}

func (s *Service) createGoalSkip(ctx context.Context, in *createSkipInput) (*skipOutput, error) {
	out, err := s.skip(ctx, in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &skipOutput{Body: out}, nil
}

// skip writes a parent's skip of the window of a goal that holds a day.
func (s *Service) skip(ctx context.Context, in wire.GoalSkipInput) (wire.GoalSkip, error) {
	v, err := s.open(ctx)
	if err != nil {
		return wire.GoalSkip{}, err
	}
	g, err := s.one(ctx, v, in.GoalID)
	if err != nil {
		return wire.GoalSkip{}, err
	}
	if !canManage(v.who) {
		return wire.GoalSkip{}, kit.NeedsParent()
	}
	if err := skipRefusal(g); err != nil {
		return wire.GoalSkip{}, err
	}
	on, err := kit.ParseDate("on", in.On)
	if err != nil {
		return wire.GoalSkip{}, err
	}
	from, to, err := skipWindow(g, on)
	if err != nil {
		return wire.GoalSkip{}, err
	}
	if in.PersonID != nil {
		if g.row.Tracking != trackingEach || g.track(in.PersonID) == nil {
			return wire.GoalSkip{}, kit.Invalid("That person is not one this goal is for.")
		}
		// Nobody skips for a person who is not active: the kit's sentence.
		if _, _, err := kit.DoneBy(ctx, s.deps.DB, *in.PersonID); err != nil {
			return wire.GoalSkip{}, err
		}
	}
	reason := cleanText(in.Reason)
	if utf8.RuneCountInString(reason) > reasonMax {
		return wire.GoalSkip{}, kit.Invalid("A reason is at most 80 characters.")
	}
	row := skipRow{GoalID: g.row.ID, PersonID: in.PersonID, FromOn: from, ToOn: to, Reason: reason}
	if actor, ok := kit.Actor(ctx); ok {
		row.CreatedByID = kit.Ptr(actor)
	}
	made, err := insertSkip(ctx, s.deps.DB, row, s.deps.Clock.Now())
	if err != nil {
		err = kit.When(err, store.ErrConflict, "That is skipped already.")
		return wire.GoalSkip{}, fmt.Errorf("goals: skip goal %d: %w", g.row.ID, err)
	}
	return presentSkip(v, made), nil
}

// canSkip reports whether the window holding today may be skipped by
// someone who may skip: what the route refuses about the goal before it
// reads the store, whoever the reader is. Who may skip is the route's own
// check, so a wall still offers it and asks a parent's PIN. A window
// already skipped is the store's to refuse.
func canSkip(v *view, g *scoredGoal) bool {
	if skipRefusal(g) != nil {
		return false
	}
	_, _, err := skipWindow(g, v.today)
	return err == nil
}

// skipRefusal is why no window of a goal may be skipped, or nil: nobody
// skips a goal nobody can tick (noCells). A paused goal and a goal put away
// may still be skipped.
func skipRefusal(g *scoredGoal) error {
	if g.row.Outcome != "" || g.row.ArchivedAt != nil {
		return kit.Refuse("This goal is closed.")
	}
	switch g.standing() {
	case standingEnded:
		return kit.Refuse("This goal has ended.")
	case standingGone:
		return kit.Refuse("What this goal counts is no longer there.")
	case standingPaused, standingUnread, standingLive:
	}
	return nil
}

// skipWindow is the window of a goal that holds a day, refused when the goal
// has none or it ends before the goal began.
func skipWindow(g *scoredGoal, on dates.Date) (from, to dates.Date, err error) {
	from, to, ok := score.WindowOf(g.def, on)
	switch {
	case !ok:
		return from, to, kit.Invalid("This goal has no week or month to skip.")
	case to.Before(g.row.StartOn):
		return from, to, kit.Invalid("That is before this goal began.")
	}
	return from, to, nil
}

type deleteSkipInput struct {
	ID int64 `path:"id" minimum:"1" doc:"The skip's id."`
}

func (s *Service) deleteGoalSkip(ctx context.Context, in *deleteSkipInput) (*struct{}, error) {
	if err := s.unskip(ctx, in.ID); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &struct{}{}, nil
}

// unskip takes a skip back. A skip of a goal the reader may not see is not
// found.
func (s *Service) unskip(ctx context.Context, id int64) error {
	v, err := s.open(ctx)
	if err != nil {
		return err
	}
	sk, err := getSkip(ctx, s.deps.DB, id)
	if err != nil {
		return fmt.Errorf("goals: skip %d: %w", id, err)
	}
	if _, err := s.one(ctx, v, sk.GoalID); err != nil {
		return err
	}
	if !canManage(v.who) {
		return kit.NeedsParent()
	}
	if err := deleteSkip(ctx, s.deps.DB, id); err != nil {
		return fmt.Errorf("goals: undo skip %d: %w", id, err)
	}
	return nil
}

// presentSkips is a goal's skips as a reader is sent them. A skip for a
// person who is not active is left out: it would name them.
func presentSkips(v *view, g *scoredGoal) []wire.GoalSkip {
	out := make([]wire.GoalSkip, 0, len(g.skips))
	for i := range g.skips {
		sk := g.skips[i]
		if sk.PersonID != nil && !isActive(v.people, *sk.PersonID) {
			continue
		}
		out = append(out, presentSkip(v, sk))
	}
	return out
}

// presentSkip is one skip on the wire: its reason to a parent only, and who
// made it only while they are active.
func presentSkip(v *view, sk skipRow) wire.GoalSkip {
	out := wire.GoalSkip{
		ID: sk.ID, GoalID: sk.GoalID, PersonID: sk.PersonID, FromOn: kit.Date(sk.FromOn), ToOn: kit.Date(sk.ToOn),
		Kind: sk.Kind, CreatedAt: sk.CreatedAt.UTC().Format(time.RFC3339),
	}
	if v.who.Parent() {
		out.Reason = sk.Reason
	}
	if sk.CreatedByID != nil && isActive(v.people, *sk.CreatedByID) {
		out.CreatedByID = sk.CreatedByID
	}
	return out
}
