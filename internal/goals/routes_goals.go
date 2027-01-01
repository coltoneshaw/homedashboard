package goals

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerGoalWrites registers making a goal, changing or closing one, and
// ticking a step.
func (s *Service) registerGoalWrites(api huma.API) {
	huma.Register(api, kit.Op("create-goal", http.MethodPost, "/goals",
		"Make a goal", tag, auth.CapParent,
		kit.Describe("Makes a goal of a type from GET /goal-types, with who it is for, its numbers and, for a "+
			"list, its steps. Only a parent makes a goal."),
		kit.Tells("goals.goal.created", moduleID, "todos", "people")), s.createGoalRoute)
	huma.Register(api, kit.Op("change-goal", http.MethodPatch, "/goals/{id}",
		"Change or close a goal", tag, auth.CapWall, // not CapParent: a goal the reader may not see is a 404 before a 403
		kit.Describe("Changes what is sent and leaves the rest. ownerIds and supportIds, when sent, are the "+
			"whole list for that role. State closed with an outcome closes the goal "+
			"today; state active opens a closed one again. Only a parent changes a goal."),
		kit.Tells("goals.goal.changed", moduleID, "todos", "people")), s.changeGoalRoute)
	huma.Register(api, kit.Op("delete-goal", http.MethodDelete, "/goals/{id}",
		"Delete a goal made by mistake", tag, auth.CapWall, kit.Status(http.StatusNoContent),
		kit.Describe("Removes a goal with its numbers, steps and people. A goal with any entry, voided or not, "+
			"cannot be deleted (409): close it instead. Who may is the same as for changing a goal, and a goal "+
			"the reader may not see is a 404."),
		kit.Tells("goals.goal.deleted", moduleID, "todos", "people")), s.deleteGoalRoute)
	huma.Register(api, kit.Op("set-goal-step", http.MethodPut, "/goals/{id}/steps/{stepId}",
		"Tick a step or put it back", tag, auth.CapWall,
		kit.Describe("Ticking logs the step for today; putting it back voids the tick. Who may is the same as "+
			"for logging an entry."),
		kit.Tells("goals.step.set", moduleID, "todos", "people")), s.setGoalStepRoute)
}

type createGoalInput struct {
	Body wire.GoalNew
}

type changeGoalInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The goal's id."`
	Body wire.GoalChange
}

type setStepInput struct {
	ID     int64 `path:"id" minimum:"1" doc:"The goal's id."`
	StepID int64 `path:"stepId" minimum:"1" doc:"The step's id."`
	Body   wire.GoalStepSet
}

func (s *Service) createGoalRoute(ctx context.Context, in *createGoalInput) (*goalDetailOutput, error) {
	out, err := s.createGoal(ctx, in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &goalDetailOutput{Body: out}, nil
}

func (s *Service) changeGoalRoute(ctx context.Context, in *changeGoalInput) (*goalDetailOutput, error) {
	out, err := s.changeGoal(ctx, in.ID, in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &goalDetailOutput{Body: out}, nil
}

func (s *Service) deleteGoalRoute(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	if err := s.deleteGoal(ctx, in.ID); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

func (s *Service) setGoalStepRoute(ctx context.Context, in *setStepInput) (*goalDetailOutput, error) {
	out, err := s.setStep(ctx, in.ID, in.StepID, in.Body.IsDone)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &goalDetailOutput{Body: out}, nil
}

// detailOf reads a goal afresh and presents it with everything about it.
func (s *Service) detailOf(ctx context.Context, id int64) (wire.GoalDetail, error) {
	v, err := s.open(ctx)
	if err != nil {
		return wire.GoalDetail{}, err
	}
	g, err := s.one(ctx, v, id)
	if err != nil {
		return wire.GoalDetail{}, err
	}
	return presentDetail(v, g, presentOpts{marks: marksOnAGoal, span: spanPeriod}), nil
}

func (s *Service) createGoal(ctx context.Context, in wire.GoalNew) (wire.GoalDetail, error) {
	v, err := s.open(ctx)
	if err != nil {
		return wire.GoalDetail{}, err
	}
	registry, err := s.registry()
	if err != nil {
		return wire.GoalDetail{}, err
	}
	typ, ok := registry.Get(in.TypeKey)
	if !ok {
		return wire.GoalDetail{}, kit.Invalid("There is no goal of that type.")
	}
	var src *sourceRow
	var offer home.GoalOffer
	if typ.Module != "" {
		if offer, src, err = s.newSourceOf(ctx, in); err != nil {
			return wire.GoalDetail{}, err
		}
	} else if len(in.Picked) > 0 {
		return wire.GoalDetail{}, kit.Invalid("Only a goal that follows another screen takes a pick.")
	}
	made, err := newGoalOf(v, typ, in)
	if err != nil {
		return wire.GoalDetail{}, err
	}
	if actor, ok := kit.Actor(ctx); ok {
		made.Goal.CreatedByID = &actor // a token with no person records nobody
	}
	var row madeGoal
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := s.refuseAway(ctx, tx, v, made.Goal.ContainerID); err != nil {
			return err
		}
		if row, err = createGoal(ctx, tx, made, s.deps.Clock.Now()); err != nil {
			return err
		}
		if offer.Goal == home.OutputGoalLocked {
			// Only parents may see this goal: its rule is written in the same
			// transaction as the goal, so it is never there for a moment without it.
			chain := v.tree.thingChain(row.Goal.SeriesID, row.Goal.ContainerID)
			if err := kit.Show(ctx, tx, kit.LockedToParents(), true, chain...); err != nil {
				return err
			}
		}
		if src == nil {
			return nil
		}
		src.GoalID, src.ReadsFrom = row.Goal.ID, row.Goal.StartOn
		*src, err = insertSource(ctx, tx, *src, s.deps.Clock.Now())
		return err
	})
	if err != nil {
		err = kit.When(err, store.ErrReferenced, "That person or container is not there.")
		return wire.GoalDetail{}, fmt.Errorf("goals: make goal: %w", err)
	}
	s.logMade(ctx, &row)
	if src != nil {
		// The goal is made whatever the module answers; the job reads it again.
		if _, err := s.readSource(ctx, src.ID, offer, false); err != nil {
			kit.Log(ctx, s.deps.Log).Warn("goals: first read of a new goal's source", "goal", row.Goal.ID, "err", err)
			s.dirty.mark(src.Module)
		}
	}
	return s.detailOf(ctx, row.Goal.ID)
}

// newSourceOf checks a new goal of an offered type against its offer, and
// answers the offer and the source to bind to the goal: the module is on,
// the goal is one the offer's numbers can be, the pick fits its fields, and
// the module says the pick can be read.
func (s *Service) newSourceOf(ctx context.Context, in wire.GoalNew) (home.GoalOffer, *sourceRow, error) {
	offer, live, err := s.liveOffer(ctx, in.TypeKey)
	switch {
	case err != nil:
		return offer, nil, err
	case !live:
		return offer, nil, kit.Refuse("Switch that module on to make this goal.")
	}
	whose := map[string]string{audienceHousehold: home.GoalForHousehold, "people": home.GoalForPeople}[in.Audience]
	if !slices.Contains(offer.For, whose) {
		return offer, nil, kit.Invalid("That goal type does not keep a number for that.")
	}
	if len(offer.Rhythms) > 0 && in.Rhythm != "" && !slices.Contains(offer.Rhythms, in.Rhythm) {
		return offer, nil, kit.Invalid("That goal type is not paced that way.")
	}
	raw, err := s.checkedPick(ctx, offer, in.Picked)
	if err != nil {
		return offer, nil, err
	}
	return offer, &sourceRow{OfferKey: offer.Key, Module: offer.Module, Picked: raw}, nil
}

// checkedPick checks a pick against its offer and answers it as it is kept:
// it fits the offer's fields, and the module says it can be read.
func (s *Service) checkedPick(ctx context.Context, offer home.GoalOffer, in wire.GoalPicked) (json.RawMessage, error) {
	picked, err := checkPick(ctx, offer, in)
	if err != nil {
		return nil, err
	}
	said, err := s.askAboutPick(ctx, offer, picked)
	if err != nil {
		return nil, err
	}
	if said.state == home.GoalSourceMissing {
		return nil, kit.Invalid(orWord(said.detail, "That cannot be read now."))
	}
	raw, err := json.Marshal(picked)
	if err != nil {
		return nil, fmt.Errorf("goals: keep a pick: %w", err)
	}
	return raw, nil
}

// followWrite is a change to how a goal follows another module: a new pick,
// or entries by hand beside the module's.
type followWrite struct {
	offer home.GoalOffer
	pick  json.RawMessage // empty when the pick stays
	hand  bool
}

// followOf checks the follower's two writes before anything is kept. A pick
// is held to what a new goal is: its module on, a parent-only offer not yet
// open to a rule, and a pick the offer and the module accept.
func (s *Service) followOf(ctx context.Context, g *scoredGoal, in wire.GoalChange) (followWrite, error) {
	var out followWrite
	if len(in.Picked) == 0 && in.Hand == nil {
		return out, nil
	}
	if g.source == nil {
		if len(in.Picked) > 0 {
			return out, kit.Invalid("Only a goal that follows another screen can change its pick.")
		}
		return out, kit.Invalid("Only a goal that follows another screen can take entries by hand.")
	}
	if g.row.Outcome != "" {
		return out, kit.Refuse("This goal is closed.")
	}
	if in.Hand != nil {
		out.hand = g.source.Hand != home.GoalHandBeside
	}
	if len(in.Picked) == 0 {
		return out, nil
	}
	offer, live, err := s.liveOffer(ctx, g.source.OfferKey)
	switch {
	case err != nil:
		return out, err
	case !live:
		return out, kit.Refuse("Switch that module on to change this goal.")
	}
	// A goal of a parents-only offer keeps the rule it was made with; only a
	// parent changes a goal at all, so a re-pick needs nothing more.
	out.offer = offer
	out.pick, err = s.checkedPick(ctx, offer, in.Picked)
	return out, err
}

// newGoalOf turns a request into the goal to write, or says what is wrong
// with it. The type decides the shape, what is counted and the unit.
func newGoalOf(v *view, typ types.Type, in wire.GoalNew) (newGoal, error) {
	if _, ok := v.tree.Get(in.ContainerID); !ok {
		return newGoal{}, kit.Invalid("The container to put this in does not exist.")
	}
	if in.IsUnderPlus && !oneTap(typ) {
		return newGoal{}, errNotOneTap()
	}
	d := types.Describe(typ)
	if !slices.Contains(d.Frames, in.Frame) {
		return newGoal{}, kit.Invalid("That kind of goal is not offered over that time frame.")
	}
	start, err := kit.ParseDate("startOn", in.StartOn)
	if err != nil {
		return newGoal{}, err
	}
	g := goalRow{
		ContainerID: in.ContainerID, Title: in.Title, ShortTitle: in.ShortTitle, LogLabel: strings.TrimSpace(in.LogLabel), IsUnderPlus: in.IsUnderPlus, Why: in.Why, TypeKey: typ.Key,
		Shape: string(typ.Shape), Counting: string(typ.Counting), UnitKind: string(typ.Unit.Kind),
		UnitLabel: typ.Unit.Label, Decimals: typ.Unit.Decimals, StepMilli: typ.Unit.Step,
		Frame: in.Frame, StartOn: start, Rhythm: in.Rhythm, Period: in.Period, Weekdays: in.Weekdays,
		Audience: in.Audience, Tracking: in.Tracking,
	}
	if err := fitUnit(&g, typ, in); err != nil {
		return newGoal{}, err
	}
	if g.Shape == "total" {
		g.Direction = "at_least"
	}
	if g.Shape == "level" {
		g.Aggregate = "latest"
	}
	if f := typ.Fixed; f.Direction != nil {
		g.Direction = string(*f.Direction)
	}
	if f := typ.Fixed; f.Aggregate != nil {
		g.Aggregate = string(*f.Aggregate)
	}
	if f := typ.Fixed; f.StepsOrdered != nil {
		g.StepsOrdered = *f.StepsOrdered
	}
	if err := fitFrame(&g, in, d); err != nil {
		return newGoal{}, err
	}
	if err := fitRhythm(&g, typ); err != nil {
		return newGoal{}, err
	}
	if g.Weekdays != 0 && (!typ.Weekdays || g.Period != "week" || g.Rhythm != "each") {
		return newGoal{}, kit.Invalid("Days of the week go with a goal that repeats each week and counts each time.")
	}
	out := newGoal{Goal: g}
	if err := fitPeople(v, &out, in); err != nil {
		return newGoal{}, err
	}
	if err := fitTracks(&out, in); err != nil {
		return newGoal{}, err
	}
	if err := fitSteps(&out, in); err != nil {
		return newGoal{}, err
	}
	return out, nil
}

// fitUnit takes the unit the type lets a parent choose.
func fitUnit(g *goalRow, typ types.Type, in wire.GoalNew) error {
	if in.UnitKind != "" {
		if !typ.Unit.IsKindEditable {
			return kit.Invalid("That kind of goal measures one thing.")
		}
		g.UnitKind = in.UnitKind
	}
	if in.UnitLabel != "" {
		if !typ.Unit.IsLabelEditable {
			return kit.Invalid("That kind of goal has a fixed unit.")
		}
		g.UnitLabel = in.UnitLabel
	}
	if in.Decimals != nil {
		if !typ.Unit.IsDecimalsEditable {
			return kit.Invalid("That kind of goal shows a fixed number of places.")
		}
		g.Decimals = *in.Decimals
		g.StepMilli = quantity.Scale
		for range g.Decimals {
			g.StepMilli /= 10
		}
	}
	return nil
}

// fitFrame sets the end day and the period the frame asks for.
func fitFrame(g *goalRow, in wire.GoalNew, d types.Description) error {
	if in.DueOn != "" {
		due, err := kit.ParseDate("dueOn", in.DueOn)
		if err != nil {
			return err
		}
		g.DueOn = due
	}
	switch g.Frame {
	case "year":
		if g.DueOn.IsZero() {
			g.DueOn = dates.New(g.StartOn.Year, 12, 31)
		}
		if g.DueOn.Month != 12 || g.DueOn.Day != 31 || g.DueOn.Year != g.StartOn.Year {
			return kit.Invalid("A goal for a year ends on 31 December of the year it starts.")
		}
	case "by_date":
		if g.DueOn.IsZero() {
			return kit.Invalid("Say the day it is due.")
		}
	default:
		if !g.DueOn.IsZero() {
			return kit.Invalid("A goal with no end day is not given one.")
		}
	}
	if !g.DueOn.IsZero() && g.DueOn.Before(g.StartOn) {
		return kit.Invalid("It cannot be due before it starts.")
	}
	if g.Frame == "repeating" && g.Period == "" {
		return kit.Invalid("A repeating goal needs a period.")
	}
	if g.Frame != "repeating" && g.Period != "" {
		return kit.Invalid("Only a repeating goal has a period.")
	}
	if g.Period != "" && !slices.Contains(d.Periods, g.Period) {
		return kit.Invalid("That kind of goal does not repeat over that period.")
	}
	return nil
}

// fitRhythm chooses and checks how a goal is paced: a date has none.
func fitRhythm(g *goalRow, typ types.Type) error {
	if g.Shape == shapeDate {
		if g.Rhythm != "" {
			return kit.Invalid("A countdown to a day is not paced.")
		}
		return nil
	}
	if g.Rhythm == "" {
		g.Rhythm = string(typ.SuggestRhythm)
	}
	if g.Rhythm == "" {
		return kit.Invalid("Choose how often it counts.")
	}
	if !rhythmFits(g.Rhythm, g.Frame, g.Period) {
		return kit.Invalid("That pace does not fit the goal's time frame.")
	}
	return nil
}

// rhythmOrder places the rhythms that have a calendar unit, shortest first.
var rhythmOrder = []string{"day", "week", "month", "quarter", "year"}

// rhythmFits reports whether a goal over a frame and period may be paced by
// the rhythm: an open one by each or whole, a repeating one by nothing
// longer than its period and never whole.
func rhythmFits(rhythm, frame, period string) bool {
	switch frame {
	case "open":
		return rhythm == "each" || rhythm == "whole"
	case "repeating":
		if rhythm == "each" {
			return true
		}
		i := slices.Index(rhythmOrder, rhythm)
		return i >= 0 && i <= slices.Index(rhythmOrder, period)
	default:
		return slices.Contains(rhythmOrder, rhythm) || rhythm == "each" || rhythm == "whole"
	}
}

// fitPeople lists who a goal is for and who backs it, all of them people
// the household has.
func fitPeople(v *view, out *newGoal, in wire.GoalNew) error {
	known := func(id int64) bool {
		return slices.ContainsFunc(v.people, func(p store.Person) bool { return p.ID == id && p.Active })
	}
	seen := map[int64]bool{}
	add := func(ids []int64, role string) error {
		for _, id := range ids {
			switch {
			case !known(id):
				return kit.Invalid("That person is not in the household.")
			case seen[id]:
				return kit.Invalid("A person is on a goal once.")
			}
			seen[id] = true
			out.People = append(out.People, newGoalPerson{PersonID: id, Role: role})
		}
		return nil
	}
	if err := add(in.OwnerIDs, roleOwner); err != nil {
		return err
	}
	return add(in.SupportIDs, "support")
}

// fitTracks makes the goal's numbers: one for each owner, or one shared.
// The rules that span them are createGoal's.
func fitTracks(out *newGoal, in wire.GoalNew) error {
	g := &out.Goal
	if g.Shape == shapeDate {
		return nil
	}
	if g.Shape == "total" || g.Shape == "level" {
		if in.TargetMilli == nil {
			return kit.Invalid("Give it a target.")
		}
		if in.StartMilli != nil && *in.StartMilli == *in.TargetMilli {
			return kit.Invalid("The start and the target are the same.")
		}
	}
	number := func() newTrack {
		return newTrack{Start: milli(in.StartMilli), Target: milli(in.TargetMilli), Floor: milli(in.FloorMilli)}
	}
	if g.Tracking != trackingEach {
		out.Tracks = append(out.Tracks, number())
		return nil
	}
	for i, p := range out.People {
		if p.Role != roleOwner {
			continue
		}
		tr := number()
		tr.PersonID, tr.SortOrder = &out.People[i].PersonID, len(out.Tracks)
		out.Tracks = append(out.Tracks, tr)
	}
	return nil
}

// milli is an amount from the wire, or nil.
func milli(n *int64) *quantity.Quantity {
	if n == nil {
		return nil
	}
	q := quantity.Quantity(*n)
	return &q
}

// fitSteps puts a list's steps in the order given.
func fitSteps(out *newGoal, in wire.GoalNew) error {
	switch {
	case out.Goal.Shape != shapeSteps && len(in.Steps) > 0:
		return kit.Invalid("Only a list has steps.")
	case out.Goal.Shape == shapeSteps && len(in.Steps) == 0:
		return kit.Invalid("A list needs at least one step.")
	}
	for i, st := range in.Steps {
		row := newStep{Title: st.Title, SortOrder: i + 1, IsGate: st.IsGate}
		var err error
		if st.WeekOf != "" {
			if row.WeekOf, err = kit.ParseDate("weekOf", st.WeekOf); err != nil {
				return err
			}
			if row.WeekOf.Weekday() != 1 {
				return kit.Invalid("A week starts on a Monday.")
			}
		}
		if st.DueOn != "" {
			if row.DueOn, err = kit.ParseDate("dueOn", st.DueOn); err != nil {
				return err
			}
		}
		out.Steps = append(out.Steps, row)
	}
	return nil
}

// refuseAway holds the container and every one above it against a put away,
// and refuses when any is put away now.
func (s *Service) refuseAway(ctx context.Context, tx store.Tx, v *view, containerID int64) error {
	path := v.tree.Path(containerID)
	ids := make([]int64, len(path))
	for i := range path {
		ids[i] = path[i].ID
	}
	away, err := lockContainerRead(ctx, tx, ids)
	if err != nil {
		return err
	}
	if away {
		return kit.Refuse("That container is put away. Bring it back first.")
	}
	return nil
}

func (s *Service) changeGoal(ctx context.Context, id int64, in wire.GoalChange) (wire.GoalDetail, error) {
	v, err := s.open(ctx)
	if err != nil {
		return wire.GoalDetail{}, err
	}
	g, err := s.one(ctx, v, id)
	if err != nil {
		return wire.GoalDetail{}, err
	}
	if !canManage(v.who) {
		return wire.GoalDetail{}, kit.NeedsParent()
	}
	if in.ToHand {
		return s.switchToHand(ctx, v, g, in)
	}
	if _, err := changeTargets(g.row.Shape, liveTracksOf(g), in); err != nil {
		return wire.GoalDetail{}, err
	}
	follow, err := s.followOf(ctx, g, in)
	if err != nil {
		return wire.GoalDetail{}, err
	}
	// What a change replaces is judged from the start of the next window, and
	// who changed it is kept.
	effective := takesEffectOn(g.def, v.today)
	actor, hasActor := kit.Actor(ctx)
	var by *int64
	if hasActor {
		by = &actor
	}
	// The row is read again inside the transaction and held, so two parents
	// saving at once each change what the other left, and every column is
	// written back from what is there now.
	var moved bool    // the goal's series moves to another container
	var reopened bool // a closed goal is opened again
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := lockSeries(ctx, tx, g.row.SeriesID); err != nil {
			return err
		}
		row, err := lockGoal(ctx, tx, id)
		if err != nil {
			return err
		}
		// The numbers are read here, with the goal held, so what a revision keeps
		// is what was there when this change took it and not what another
		// parent had just replaced.
		held, err := listTracks(ctx, tx, []int64{id})
		if err != nil {
			return err
		}
		held = slices.DeleteFunc(held, func(t trackRow) bool { return !t.EndedOn.IsZero() })
		tracks, err := changeTargets(row.Shape, held, in)
		if err != nil {
			return err
		}
		changeWords(&row, in)
		if row.IsUnderPlus && !oneTap(g.typ) {
			return errNotOneTap()
		}
		now := s.deps.Clock.Now()
		if in.ContainerID != nil {
			if _, ok := v.tree.Get(*in.ContainerID); !ok {
				return kit.Invalid("The container to put this in does not exist.")
			}
			// Against the locked row, so two moves at once each record.
			moved = row.ContainerID != *in.ContainerID
			row.ContainerID = *in.ContainerID
		}
		was := row.Rhythm
		if err := changePace(&row, in); err != nil {
			return err
		}
		closedOn, pausedOn := row.ClosedOn, row.PausedOn
		if err := changeLife(&row, in, v.today, by); err != nil {
			return err
		}
		if !pausedOn.IsZero() && row.PausedOn.IsZero() {
			if err := endPause(ctx, tx, g, pausedOn, v.today, v.loc, now); err != nil {
				return err
			}
		}
		reopened = !closedOn.IsZero() && row.ClosedOn.IsZero()
		if reopened && g.source != nil {
			if err := reopenSource(ctx, tx, g.source.ID, closedOn, v.loc, now); err != nil {
				return err
			}
		}
		if err := changeStreak(&row, in, was, v.today); err != nil {
			return err
		}
		// A goal is not moved into a put away container, and an open one is
		// not brought back inside one.
		if in.ContainerID != nil || (in.State != nil && row.Outcome == "") {
			if err := s.refuseAway(ctx, tx, v, row.ContainerID); err != nil {
				return err
			}
		}
		if moved {
			// The series moves whole: its goals follow its row.
			if err := moveSeries(ctx, tx, row.SeriesID, row.ContainerID); err != nil {
				return err
			}
		}
		if _, err := updateGoal(ctx, tx, row, now); err != nil {
			return err
		}
		if err := changePeople(ctx, tx, row, in, v, now); err != nil {
			return err
		}
		for i := range tracks {
			if err := updateTrackTargets(ctx, tx, tracks[i], now); err != nil {
				return err
			}
		}
		if err := reviseTargets(ctx, tx, id, held, tracks, effective, by, now); err != nil {
			return err
		}
		if in.Rhythm != nil && *in.Rhythm != was {
			if err := reviseRhythm(ctx, tx, id, was, effective, by, now); err != nil {
				return err
			}
		}
		if follow.hand {
			if err := setSourceHand(ctx, tx, g.source.ID, now); err != nil {
				return err
			}
		}
		if len(follow.pick) > 0 {
			return setSourcePick(ctx, tx, g.source.ID, follow.pick, v.today, now)
		}
		return nil
	})
	if err != nil {
		return wire.GoalDetail{}, fmt.Errorf("goals: change goal %d: %w", id, err)
	}
	if reopened && g.source != nil && len(follow.pick) == 0 {
		s.readOpenedAgain(ctx, id, *g.source)
	}
	if len(follow.pick) > 0 {
		// Read at once, as a new goal is, so a pick that was gone answers ok
		// or partial now; the job reads it again if the module does not.
		if _, err := s.readSource(ctx, g.source.ID, follow.offer, false); err != nil {
			kit.Log(ctx, s.deps.Log).Warn("goals: first read of a new pick", "goal", id, "err", err)
			s.dirty.mark(g.source.Module)
		}
	}
	if moved {
		if err := kit.Record(ctx, s.deps, kit.Entry{
			Module: moduleID, Kind: "move", Subject: g.row.Title,
			Title: fmt.Sprintf("Moved the series of %q to another container", g.row.Title),
		}); err != nil {
			kit.Log(ctx, s.deps.Log).Warn("goals: record move", "goal", id, "err", err)
		}
	}
	return s.detailOf(ctx, id)
}

// changeStreak settles what a change that alters how often says of the
// streak (decision M1): isStreakKept false starts it again from today, true
// keeps it. It is asked only when how often changes; on any other change it is
// refused. Left out, it changes nothing.
func changeStreak(row *goalRow, in wire.GoalChange, was string, today dates.Date) error {
	if in.IsStreakKept == nil {
		return nil
	}
	if in.Rhythm == nil || *in.Rhythm == was {
		return kit.Invalid("The streak is kept or started again only when how often changes.")
	}
	if *in.IsStreakKept {
		row.StreakFromOn = dates.Date{}
	} else {
		row.StreakFromOn = today
	}
	return nil
}

// deleteGoal removes a goal that has no entry and that no other goal
// continues, and says so in the log.
func (s *Service) deleteGoal(ctx context.Context, id int64) error {
	v, err := s.open(ctx)
	if err != nil {
		return err
	}
	g, err := s.one(ctx, v, id)
	if err != nil {
		return err
	}
	if !canManage(v.who) {
		return kit.NeedsParent()
	}
	if slices.ContainsFunc(v.links, func(l goalLink) bool { return l.ContinuesGoalID != nil && *l.ContinuesGoalID == id }) {
		return kit.Refuse("Another goal continues this one.")
	}
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := lockSeries(ctx, tx, g.row.SeriesID); err != nil {
			return err
		}
		if _, err := lockGoal(ctx, tx, id); err != nil {
			return err
		}
		return deleteGoal(ctx, tx, id)
	})
	if err != nil {
		err = kit.When(err, store.ErrReferenced, "This goal has entries. Close it instead.")
		return fmt.Errorf("goals: delete goal %d: %w", id, err)
	}
	if err := kit.Record(ctx, s.deps, kit.Entry{
		Module: moduleID, Kind: "delete", Subject: g.row.Title, Title: fmt.Sprintf("Deleted the goal %q", g.row.Title),
	}); err != nil {
		kit.Log(ctx, s.deps.Log).Warn("goals: record delete", "goal", id, "err", err)
	}
	return nil
}

// changeWords takes the words sent.
func changeWords(row *goalRow, in wire.GoalChange) {
	if in.Title != nil {
		row.Title = *in.Title
	}
	if in.ShortTitle != nil {
		row.ShortTitle = *in.ShortTitle
	}
	if in.LogLabel != nil {
		row.LogLabel = strings.TrimSpace(*in.LogLabel)
	}
	if in.IsUnderPlus != nil {
		row.IsUnderPlus = *in.IsUnderPlus
	}
	if in.Why != nil {
		row.Why = *in.Why
	}
}

// changePace takes a new rhythm and end day, checked against the goal's
// frame as a new goal's are.
func changePace(row *goalRow, in wire.GoalChange) error {
	if in.Rhythm != nil {
		if row.Shape == shapeDate {
			return kit.Invalid("A countdown to a day is not paced.")
		}
		if !rhythmFits(*in.Rhythm, row.Frame, row.Period) {
			return kit.Invalid("That pace does not fit the goal's time frame.")
		}
		row.Rhythm = *in.Rhythm
	}
	if in.DueOn != nil {
		due, err := kit.ParseDate("dueOn", *in.DueOn)
		if err != nil {
			return err
		}
		switch {
		case row.Frame == "open" || row.Frame == "repeating":
			return kit.Invalid("A goal with no end day is not given one.")
		case row.Frame == "year" && (due.Month != 12 || due.Day != 31 || due.Year != row.StartOn.Year):
			return kit.Invalid("A goal for a year ends on 31 December of the year it starts.")
		case due.Before(row.StartOn):
			return kit.Invalid("It cannot be due before it starts.")
		}
		row.DueOn = due
	}
	return nil
}

// changeLife closes a goal, opens a closed one again, or pauses and
// resumes an open one. Closing ends a parent's pause; by is who pauses.
func changeLife(row *goalRow, in wire.GoalChange, today dates.Date, by *int64) error {
	closed, paused := row.Outcome != "", !row.PausedOn.IsZero()
	switch {
	case in.State == nil && in.Outcome != nil:
		return kit.Invalid("An outcome goes with closing the goal.")
	case in.State != nil && *in.State == "closed":
		if in.Outcome == nil {
			return kit.Invalid("Say how it ended.")
		}
		if closed {
			return kit.Refuse("This goal is closed already.")
		}
		row.ClosedOn, row.Outcome = today, *in.Outcome
		row.PausedOn, row.PausedByID = dates.Date{}, nil
	case in.State != nil && in.Outcome != nil:
		return kit.Invalid("An open goal has no outcome.")
	case in.State != nil && *in.State == "paused":
		if closed {
			return kit.Refuse("This goal is closed.")
		}
		if row.ArchivedAt != nil {
			return kit.Refuse("This goal is archived.")
		}
		if paused {
			return kit.Refuse("This goal is paused already.")
		}
		row.PausedOn, row.PausedByID = today, by
	case in.State != nil && paused:
		row.PausedOn, row.PausedByID = dates.Date{}, nil
	case in.State != nil:
		if !closed {
			return kit.Refuse("This goal is neither paused nor closed.")
		}
		if row.Outcome == "replaced" {
			return kit.Refuse("A goal that was replaced stays closed.")
		}
		row.ClosedOn, row.Outcome = dates.Date{}, ""
	case closed:
		return kit.Refuse("This goal is closed.")
	}
	return nil
}

// changeTargets answers the goal's live numbers with the new target and
// floor, or nothing when none was sent. A measure's way is its start against
// its target, so a new target may not cross the start.
func changeTargets(shape string, rows []trackRow, in wire.GoalChange) ([]trackRow, error) {
	if in.TargetMilli == nil && in.FloorMilli == nil {
		return nil, nil
	}
	if shape != "total" && shape != "level" {
		return nil, kit.Invalid("This goal has no target to change.")
	}
	var out []trackRow
	for i := range rows {
		tr := rows[i]
		if in.TargetMilli != nil {
			if shape == "level" && turnsAround(tr, *in.TargetMilli) {
				return nil, kit.Invalid("That would turn the goal around. Close it and add a new one.")
			}
			tr.TargetMilli = milli(in.TargetMilli)
		}
		if in.FloorMilli != nil {
			tr.FloorMilli = milli(in.FloorMilli)
		}
		if tr.StartMilli != nil && tr.TargetMilli != nil && *tr.StartMilli == *tr.TargetMilli {
			return nil, kit.Invalid("The start and the target are the same.")
		}
		out = append(out, tr)
	}
	return out, nil
}

// turnsAround reports whether a new target is on the other side of a
// level's start from its target now. A level with no target yet has no way.
func turnsAround(tr trackRow, to int64) bool {
	if tr.TargetMilli == nil {
		return false
	}
	var start quantity.Quantity
	if tr.StartMilli != nil {
		start = *tr.StartMilli
	}
	isRising := *tr.TargetMilli >= start
	return quantity.Quantity(to) != start && (quantity.Quantity(to) > start) != isRising
}

func (s *Service) setStep(ctx context.Context, goalID, stepID int64, done bool) (wire.GoalDetail, error) {
	v, err := s.open(ctx)
	if err != nil {
		return wire.GoalDetail{}, err
	}
	g, err := s.one(ctx, v, goalID)
	if err != nil {
		return wire.GoalDetail{}, err
	}
	if !slices.ContainsFunc(g.steps, func(st stepRow) bool { return st.ID == stepID }) {
		return wire.GoalDetail{}, fmt.Errorf("goals: step %d: %w", stepID, store.ErrNotFound)
	}
	if g.row.Shape != shapeSteps || len(g.tracks) == 0 {
		return wire.GoalDetail{}, kit.Invalid("Only a list has steps.")
	}
	// A tick goes on the number of the person who ticks it. A parent who is
	// not an owner of an each-tracked list has none, so it goes on the first
	// owner's number.
	track := g.tracks[0].row
	if i := slices.IndexFunc(g.tracks, func(t *scoredTrack) bool {
		return t.row.PersonID != nil && *t.row.PersonID == v.who.PersonID
	}); i >= 0 {
		track = g.tracks[i].row
	}
	if !canLog(v.who, logPersonIDs(g.row, track, g.people, v.people, v.today)) {
		return wire.GoalDetail{}, home.ErrForbidden
	}
	ticked := int64(0)
	for _, t := range g.tracks {
		for i := range t.entries {
			if e := &t.entries[i]; e.StepID != nil && *e.StepID == stepID {
				ticked = e.ID
			}
		}
	}
	switch {
	case done && ticked == 0:
		_, err = s.logEntry(ctx, goalID, wire.GoalEntryLog{TrackID: track.ID, ValueMilli: tickMilli, StepID: &stepID}, originHand)
	case !done && ticked != 0:
		_, err = s.void(ctx, ticked)
	}
	if err != nil {
		return wire.GoalDetail{}, err
	}
	return s.detailOf(ctx, goalID)
}

// logMade puts a new goal in the log of each person it is for, unless they
// made it themselves: being given a goal is news to them, as a to-do is.
func (s *Service) logMade(ctx context.Context, made *madeGoal) {
	actor, _ := kit.Actor(ctx)
	for i := range made.People {
		if made.People[i].PersonID == actor {
			continue
		}
		kit.Logs(ctx, madeLine(made.Goal.ID, made.Goal.SeriesID, made.Goal.Title, made.People[i].PersonID))
	}
}
