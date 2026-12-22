package goals

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The rules a write holds that span rows (02-model.md section 13.7). Written
// as keys they would need a column copying the depth, the shape or the
// tracking, so they are checked here, before any insert, by the functions
// that write. Each is called inside db.InTx by its caller and answers
// kit.Invalid with a sentence, having written nothing, when a rule would
// break. The ones that can first be broken by a move, a put-away, an entry
// or an edit are written with those (phase 5).

// maxDepth is how many levels of containers there may be.
const maxDepth = 4

// The values of the columns the rules read.
const (
	roleOwner         = "owner"
	audienceHousehold = "household"
	trackingEach      = "each"
	shapeSteps        = "steps"
	shapeDate         = "date"
)

// newContainer is what making a container takes.
type newContainer struct {
	ParentID  *int64 // nil: a top container
	Name      string
	Note      string
	StartOn   dates.Date
	EndOn     dates.Date
	SortOrder int
	// PutAwayOn stamps the container put away as it is made. Only the seed
	// and the tests set it; a parent puts a container away with the put-away
	// sheet (phase 6).
	PutAwayOn dates.Date
}

// createContainer inserts a container one level below its parent, or at the
// top. A parent that does not exist, and a fifth level, are refused.
func createContainer(ctx context.Context, q store.Querier, in newContainer, at time.Time) (containerRow, error) {
	depth := 1
	if in.ParentID != nil {
		parent, err := getContainer(ctx, q, *in.ParentID)
		if errors.Is(err, store.ErrNotFound) {
			return containerRow{}, kit.Invalid("The container to put this in does not exist.")
		}
		if err != nil {
			return containerRow{}, fmt.Errorf("goals: create container: %w", err)
		}
		depth = parent.Depth + 1
	}
	if depth > maxDepth {
		return containerRow{}, kit.Refuse(sentenceTooDeep)
	}
	made, err := insertContainer(ctx, q, containerRow{
		ParentContainerID: in.ParentID, Depth: depth, Name: in.Name, Note: in.Note,
		StartOn: in.StartOn, EndOn: in.EndOn, SortOrder: in.SortOrder, PutAwayOn: in.PutAwayOn,
	}, at)
	if err != nil {
		return containerRow{}, fmt.Errorf("goals: create container: %w", err)
	}
	return made, nil
}

// newGoal is what making a goal takes: its own row, the people it is for and
// who back it, its tracks and, for a list, its steps.
type newGoal struct {
	Goal   goalRow // its id and times are ignored
	People []newGoalPerson
	Tracks []newTrack
	Steps  []newStep
}

// newGoalPerson is one person on a new goal.
type newGoalPerson struct {
	PersonID int64
	Role     string // "owner" or "support"
	Note     string
}

// newTrack is one scored number of a new goal.
type newTrack struct {
	PersonID  *int64 // nil: the shared or household number
	Start     *quantity.Quantity
	Target    *quantity.Quantity
	Floor     *quantity.Quantity
	SortOrder int
}

// newStep is one row of a new list.
type newStep struct {
	Title     string
	SortOrder int
	WeekOf    dates.Date
	DueOn     dates.Date
	IsGate    bool
}

// madeGoal is a goal as createGoal wrote it.
type madeGoal struct {
	Goal   goalRow
	People []goalPersonRow
	Tracks []trackRow
	Steps  []stepRow
}

// createGoal inserts a goal with its people, tracks and steps, after checking
// the rules that span them: who owns it, which tracks it has, and whether it
// may have steps.
func createGoal(ctx context.Context, q store.Querier, in newGoal, at time.Time) (madeGoal, error) {
	if err := goalRules(in); err != nil {
		return madeGoal{}, err
	}
	g, err := insertGoal(ctx, q, in.Goal, at)
	if err != nil {
		return madeGoal{}, fmt.Errorf("goals: create goal: %w", err)
	}
	made := madeGoal{Goal: g}
	for _, p := range in.People {
		row, err := insertGoalPerson(ctx, q, goalPersonRow{GoalID: g.ID, PersonID: p.PersonID, Role: p.Role, Note: p.Note}, at)
		if err != nil {
			return madeGoal{}, fmt.Errorf("goals: create goal %d: %w", g.ID, err)
		}
		made.People = append(made.People, row)
	}
	for _, tr := range in.Tracks {
		row, err := insertTrack(ctx, q, trackRow{
			GoalID: g.ID, PersonID: tr.PersonID, StartMilli: tr.Start, TargetMilli: tr.Target, FloorMilli: tr.Floor,
			SortOrder: tr.SortOrder,
		}, at)
		if err != nil {
			return madeGoal{}, fmt.Errorf("goals: create goal %d: %w", g.ID, err)
		}
		made.Tracks = append(made.Tracks, row)
	}
	for _, s := range in.Steps {
		row, err := insertStep(ctx, q, stepRow{
			GoalID: g.ID, Title: s.Title, SortOrder: s.SortOrder, WeekOf: s.WeekOf, DueOn: s.DueOn, IsGate: s.IsGate,
		}, at)
		if err != nil {
			return madeGoal{}, fmt.Errorf("goals: create goal %d: %w", g.ID, err)
		}
		made.Steps = append(made.Steps, row)
	}
	return made, nil
}

// goalRules checks a new goal against the rules of 13.7 it can break: owners,
// tracking and steps. It reads nothing; everything it needs is in the input.
func goalRules(in newGoal) error {
	g := in.Goal
	owners := map[int64]bool{}
	for _, p := range in.People {
		if p.Role == roleOwner {
			owners[p.PersonID] = true
		}
	}

	// Owners.
	switch {
	case g.Audience == audienceHousehold && len(owners) > 0:
		return kit.Invalid("A goal for the household belongs to nobody in particular, so it has no owner.")
	case g.Audience != audienceHousehold && len(owners) == 0:
		return kit.Invalid("A goal for named people needs at least one of them.")
	}
	for _, tr := range in.Tracks {
		if tr.PersonID != nil && !owners[*tr.PersonID] {
			return kit.Invalid("Only someone the goal is for has a number of their own on it.")
		}
	}

	// Tracking.
	shared := 0
	mine := map[int64]bool{}
	for _, tr := range in.Tracks {
		if tr.PersonID == nil {
			shared++
		} else {
			mine[*tr.PersonID] = true
		}
	}
	switch {
	case g.Shape == shapeDate:
		if len(in.Tracks) > 0 {
			return kit.Invalid("A countdown to a day has no number to track.")
		}
	case g.Tracking == trackingEach:
		if shared > 0 || len(mine) != len(owners) || len(in.Tracks) != len(owners) {
			return kit.Invalid("A goal where each person has their own number needs exactly one number for each of them.")
		}
	default:
		if shared != 1 || len(in.Tracks) != 1 {
			return kit.Invalid("A goal with one shared number has exactly one number, and it is nobody's own.")
		}
	}

	// Steps.
	if g.Shape != shapeSteps && len(in.Steps) > 0 {
		return kit.Invalid("Only a list has steps.")
	}
	return nil
}

// The sentences the container rules answer with (phase 5, "Sentences the
// phase's refusals use").
const (
	sentencePutAway      = "That one is put away."
	sentenceTooDeep      = "Containers go four deep at most."
	sentenceIntoItself   = "A container cannot go inside itself."
	sentenceStillRunning = "Close or move what is still running in here first."
	sentenceUsed         = "This has been used. Put it away instead."
	sentenceMoreSeeing   = "Moving this shows it to everyone. Move it anyway?"
	sentenceNotOffered   = "That kind of goal is not available right now."
	sentenceCatchUp      = "Only an amount that adds up in a week or a month can be caught up."
)

// notPutAway is the Put away rule for anything made in, moved into or
// changed inside a container: it is refused while the container, or one
// above it, is put away.
func notPutAway(tree containerTree, containerID int64) error {
	if _, away := tree.PutAwayOn(containerID); away {
		return kit.Refuse(sentencePutAway)
	}
	return nil
}

// depthAfterMove is the Depth rule for a move. It answers how much deeper
// (or shallower) the container and all it holds become when it goes under
// parentID (0: to the top), and refuses a move into itself or under itself
// and one that would make anything pass maxDepth. The walk up from the new
// parent is bounded by the tree's own depth.
func depthAfterMove(tree containerTree, c containerRow, parentID int64) (delta int, err error) {
	newDepth := 1
	if parentID != 0 {
		path := tree.Path(parentID)
		for i := range path {
			if path[i].ID == c.ID {
				return 0, kit.Refuse(sentenceIntoItself)
			}
		}
		parent, ok := tree.Get(parentID)
		if !ok {
			return 0, kit.Invalid("The container to put this in does not exist.")
		}
		newDepth = parent.Depth + 1
	}
	delta = newDepth - c.Depth
	deepest := c.Depth
	for _, id := range tree.Under(c.ID) {
		if r, ok := tree.Get(id); ok {
			deepest = max(deepest, r.Depth)
		}
	}
	if deepest+delta > maxDepth {
		return 0, kit.Refuse(sentenceTooDeep)
	}
	return delta, nil
}

// putAwayRule is the Put away rule for putting a container away: nothing
// open may be inside it, at any depth.
func putAwayRule(ctx context.Context, q store.Querier, tree containerTree, id int64) error {
	if _, away := tree.PutAwayOn(id); away {
		return kit.Refuse("That one is already put away.")
	}
	open, err := countOpenGoalsUnder(ctx, q, id)
	if err != nil {
		return fmt.Errorf("goals: put away %d: %w", id, err)
	}
	if open > 0 {
		return kit.Invalid(sentenceStillRunning)
	}
	return nil
}
