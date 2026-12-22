package goals

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Making a goal (07 section 5.3, create-goal) and the pace the new-goal form
// asks about (get-goal-pace). Nothing here branches on a type's key, a
// module or a unit's kind to decide who sees a goal: who sees it is the
// maker's choice, written with kit.Show in the transaction that makes it.

// firstContainerName is what the server calls the family's one container when
// a goal is made and there is none to put it in.
const firstContainerName = "Family goals"

// registerGoalWrites registers the routes that make a goal.
func (s *Service) registerGoalWrites(api huma.API) {
	huma.Register(api, kit.Op("create-goal", http.MethodPost, "/goals",
		"Make a goal", tag, auth.CapParent,
		kit.Status(http.StatusCreated),
		kit.Tells("goal.changed", "goals", "todos", "calendar"),
		kit.Describe("The goal, its people, tracks and steps in one call, live at once, in a container that is not "+
			"put away. With no container given it goes in the family's one container, which the server makes if "+
			"there is none. seenBy, when sent, is who sees it from the first moment.")), s.createGoal)
	huma.Register(api, kit.Op("get-goal-pace", http.MethodGet, "/goal-pace",
		"What keeping pace would ask", tag, auth.CapParent,
		kit.Describe("What the form's \"Keep pace by\" shows for a goal as it is being stated. It reads no table.")),
		s.getGoalPace)
}

type createGoalInput struct {
	Body wire.GoalInput
}

func (s *Service) createGoal(ctx context.Context, in *createGoalInput) (*goalDetailOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if in.Body.ContainerID != nil {
		if _, err := v.container(*in.Body.ContainerID); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
	}
	at := s.deps.Clock.Now()
	var id int64
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		containerID, err := s.containerFor(ctx, tx, v, in.Body.ContainerID, at)
		if err != nil {
			return err
		}
		made, err := s.makeGoal(ctx, tx, v, in.Body, containerID, at)
		id = made.Goal.ID
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.answerGoal(ctx, id)
}

// answerGoal reads a goal back, after its transaction has committed, as
// get-goal answers it.
func (s *Service) answerGoal(ctx context.Context, id int64) (*goalDetailOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	g, err := s.one(ctx, v, id)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	body := presentDetail(v, g, presentOpts{marks: marksOnAGoal, span: spanPeriod})
	if body.SeenBy, err = s.seenBy(ctx, v, g); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &goalDetailOutput{Body: body}, nil
}

// containerFor answers where a new goal goes: the container named, which must
// not be put away, or, with none named, the family's one: the first top
// container that is not put away, made now when there is none.
func (s *Service) containerFor(ctx context.Context, tx store.Tx, v *view, named *int64, at time.Time) (int64, error) {
	if named != nil {
		if err := notPutAway(v.tree, *named); err != nil {
			return 0, err
		}
		return *named, nil
	}
	rows, err := listContainers(ctx, tx)
	if err != nil {
		return 0, fmt.Errorf("goals: first container: %w", err)
	}
	tree := newContainerTree(rows)
	ordered := tree.Ordered()
	for i := range ordered {
		c := ordered[i]
		if tree.parentOf(c) != 0 {
			continue
		}
		if _, away := tree.PutAwayOn(c.ID); !away {
			return c.ID, nil
		}
	}
	order, err := nextContainerSortOrder(ctx, tx, nil)
	if err != nil {
		return 0, fmt.Errorf("goals: first container: %w", err)
	}
	made, err := createContainer(ctx, tx, newContainer{Name: firstContainerName, SortOrder: order}, at)
	if err != nil {
		return 0, err
	}
	return made.ID, nil
}

// makeGoal states a goal, checks it, writes it and, when sent, its first
// visibility rule, in the transaction tx is. Both create-goal and
// create-goal-container make a goal through it.
func (s *Service) makeGoal(ctx context.Context, tx store.Tx, v *view, in wire.GoalInput, containerID int64, at time.Time) (madeGoal, error) {
	stated, err := s.stateGoal(v, in, containerID, false)
	if err != nil {
		return madeGoal{}, err
	}
	made, err := createGoal(ctx, tx, stated, at)
	if err != nil {
		if errors.Is(err, store.ErrReferenced) {
			return madeGoal{}, kit.Invalid("Pick people who are in the family.")
		}
		return madeGoal{}, err
	}
	if in.SeenBy != nil {
		if err := showFirst(ctx, tx, goalThing(made.Goal.ID), in.SeenBy); err != nil {
			return madeGoal{}, err
		}
	}
	return made, nil
}

// showFirst writes a new thing's first visibility rule, with the sentence a
// person who is not in the family is refused with.
func showFirst(ctx context.Context, tx store.Tx, thing string, by *wire.GoalSeenBy) error {
	err := kit.Show(ctx, tx, thing, by.Audience, by.PersonIDs)
	if errors.Is(err, store.ErrReferenced) {
		return kit.Invalid("Pick people who are in the family.")
	}
	return err
}

// parseDay reads an optional day the schema already shaped as a date.
func parseDay(s *string, what string) (dates.Date, error) {
	if s == nil || *s == "" {
		return dates.Date{}, nil
	}
	d, err := dates.Parse(*s)
	if err != nil {
		return dates.Date{}, kit.Invalid("Use a day for " + what + ".")
	}
	return d, nil
}

// stateGoal turns what a parent stated into the rows that make the goal, and
// refuses what cannot be one: the type, its frame and period and weekdays,
// its unit, who it is for and the numbers of each, its steps, and catch-up.
// It reads nothing and writes nothing. changing is true when the goal already
// exists, so its steps may name the ones to keep.
func (s *Service) stateGoal(v *view, in wire.GoalInput, containerID int64, changing bool) (newGoal, error) {
	typ, ok := s.types.Get(in.TypeKey)
	if !ok {
		return newGoal{}, kit.Refuse(sentenceNotOffered)
	}
	row := goalRow{
		ContainerID: containerID, Title: strings.TrimSpace(in.Title), ShortTitle: strings.TrimSpace(in.ShortTitle),
		Why: strings.TrimSpace(in.Why), TypeKey: typ.Key, Shape: string(typ.Shape),
		Frame: in.Frame, Period: in.Period, Weekdays: in.Weekdays, Audience: in.Audience, Tracking: in.Tracking,
	}
	if row.Title == "" {
		return newGoal{}, kit.Invalid("Give the goal a name.")
	}
	if v.who.PersonID != 0 {
		row.CreatedByID = kit.Ptr(v.who.PersonID)
	}
	stateWords(&row, typ, in)
	if err := stateUnit(&row, typ, in.Unit); err != nil {
		return newGoal{}, err
	}
	if err := stateDays(&row, typ, in, v.today); err != nil {
		return newGoal{}, err
	}
	people, owners, err := statePeople(v, in)
	if err != nil {
		return newGoal{}, err
	}
	if typ.Shape == score.ShapeDate {
		row.Tracking = trackingShared
	}
	if row.Audience == audienceHousehold && row.Tracking == trackingEach {
		return newGoal{}, kit.Invalid("A goal for the household has one number, and it is nobody's own.")
	}
	tracks, err := stateTracks(row, typ, in, owners)
	if err != nil {
		return newGoal{}, err
	}
	steps, err := stateSteps(typ, in.Steps, changing)
	if err != nil {
		return newGoal{}, err
	}
	if err := s.stateCatchUp(&row, typ, in); err != nil {
		return newGoal{}, err
	}
	out := newGoal{Goal: row, People: people, Tracks: tracks, Steps: steps}
	if err := goalRules(out); err != nil {
		return newGoal{}, err
	}
	if err := validDefinition(v, out, typ); err != nil {
		return newGoal{}, err
	}
	return out, nil
}

const trackingShared = "shared"

// stateWords fills what the type pins and what it leaves to the parent: how a
// total is counted and which way it is read, how a level is read, and whether
// a list is ordered.
func stateWords(row *goalRow, typ types.Type, in wire.GoalInput) {
	switch typ.Shape {
	case score.ShapeTotal:
		row.Counting = string(typ.Counting)
		row.Direction = string(score.AtLeast)
		if typ.Fixed.Direction != nil {
			row.Direction = string(*typ.Fixed.Direction)
		}
	case score.ShapeLevel:
		row.Aggregate = string(score.Latest)
		switch {
		case typ.Fixed.Aggregate != nil:
			row.Aggregate = string(*typ.Fixed.Aggregate)
		case in.Aggregate != "":
			row.Aggregate = in.Aggregate
		}
	case score.ShapeSteps:
		row.StepsOrdered = in.IsStepsOrdered
		if typ.Fixed.StepsOrdered != nil {
			row.StepsOrdered = *typ.Fixed.StepsOrdered
		}
	case score.ShapeDate:
	}
}

// stateUnit fills the goal's unit: the type's own, with the parts the type
// leaves to the parent taken from what was sent and the rest ignored.
func stateUnit(row *goalRow, typ types.Type, sent *wire.GoalUnit) error {
	u := typ.Unit
	row.UnitKind, row.UnitLabel, row.Decimals, row.StepMilli = string(u.Kind), u.Label, u.Decimals, u.Step
	if sent == nil {
		return nil
	}
	if u.IsKindEditable {
		kind := types.UnitKind(sent.Kind)
		if !kind.Valid() || kind == types.UnitNone {
			return kit.Invalid("Pick what this is measured in.")
		}
		row.UnitKind = string(kind)
	}
	if u.IsLabelEditable {
		row.UnitLabel = strings.TrimSpace(sent.Label)
		if len([]rune(row.UnitLabel)) > 24 {
			return kit.Invalid("A unit's name is 24 characters at most.")
		}
	}
	if u.IsDecimalsEditable {
		if sent.Decimals < 0 || sent.Decimals > 3 {
			return kit.Invalid("A goal shows 0 to 3 decimal places.")
		}
		row.Decimals = sent.Decimals
		if sent.StepMilli > 0 {
			place := int64(1)
			for range 3 - sent.Decimals {
				place *= 10
			}
			if sent.StepMilli%place != 0 {
				return kit.Invalid("The smallest change cannot be finer than the decimal places shown.")
			}
			row.StepMilli = quantity.Quantity(sent.StepMilli)
		}
	}
	return nil
}

// stateDays fills the goal's frame, days, period, weekdays and rhythm, and
// refuses the ones its type does not offer or the schema would.
func stateDays(row *goalRow, typ types.Type, in wire.GoalInput, today dates.Date) error {
	var err error
	if row.StartOn, err = parseDay(&in.StartOn, "the start"); err != nil {
		return err
	}
	if in.StartOn == "" {
		row.StartOn = today
	}
	if row.DueOn, err = parseDay(in.DueOn, "the end"); err != nil {
		return err
	}
	frame := score.Frame(in.Frame)
	if !slices.Contains(typ.Frames, frame) {
		return kit.Invalid("That kind of goal is not offered over that time frame.")
	}
	period := score.Period(in.Period)
	switch {
	case frame == score.FrameRepeating && period == score.PeriodNone:
		return kit.Invalid("Say how often this repeats.")
	case frame != score.FrameRepeating && period != score.PeriodNone:
		return kit.Invalid("Only a goal that repeats has a period.")
	case frame == score.FrameRepeating && len(typ.Periods) > 0 && !slices.Contains(typ.Periods, period):
		return kit.Invalid("That kind of goal does not repeat over that period.")
	case in.Weekdays != 0 && !typ.Weekdays:
		return kit.Invalid("That kind of goal does not keep to set days of the week.")
	case in.Weekdays != 0 && period != score.PeriodWeek:
		return kit.Invalid("Fixed days belong to a goal that repeats each week.")
	}
	switch {
	case frame == score.FrameOpen && !row.DueOn.IsZero():
		return kit.Invalid("A goal with no end date has no due day.")
	case frame == score.FrameYear && (row.DueOn.IsZero() || row.DueOn.Month != time.December || row.DueOn.Day != 31):
		return kit.Invalid("A goal for a year ends on 31 December.")
	case (frame == score.FrameByDate) && row.DueOn.IsZero():
		return kit.Invalid("Give the day this is due.")
	case !row.DueOn.IsZero() && row.DueOn.Before(row.StartOn):
		return kit.Invalid("The end is before the start.")
	}
	switch {
	case typ.Shape == score.ShapeDate:
		row.Rhythm = ""
	case in.Rhythm != "":
		row.Rhythm = in.Rhythm
	default:
		offer := types.Pace(typ, types.Stated{
			Frame: frame, Period: period, Weekdays: score.Weekdays(in.Weekdays), //nolint:gosec // G115: bounded by the wire's maximum of 127
			StartOn: row.StartOn, DueOn: row.DueOn, HasSteps: typ.Shape == score.ShapeSteps,
		})
		row.Rhythm = string(offer.Suggested)
		if row.Rhythm == "" {
			row.Rhythm = string(restingRhythm(frame, period))
		}
	}
	return nil
}

// restingRhythm is the rhythm of a goal whose form asked for none and whose
// type has no suggestion: a repeating goal is paced by its period and any
// other by its whole.
func restingRhythm(frame score.Frame, period score.Period) score.Rhythm {
	if frame == score.FrameRepeating {
		return score.Rhythm(period)
	}
	return score.RhythmWhole
}

// statePeople reads who a goal is for: the people, who must be in the family,
// each once. It answers the rows and the owners' ids in the order sent.
func statePeople(v *view, in wire.GoalInput) ([]newGoalPerson, []int64, error) {
	var (
		rows   []newGoalPerson
		owners []int64
		seen   = map[int64]bool{}
	)
	for _, p := range in.People {
		if seen[p.PersonID] {
			return nil, nil, kit.Invalid("Each person goes on a goal once.")
		}
		seen[p.PersonID] = true
		if !slices.ContainsFunc(v.people, func(m store.Person) bool { return m.ID == p.PersonID && m.Active }) {
			return nil, nil, kit.Invalid("Pick people who are in the family.")
		}
		rows = append(rows, newGoalPerson{PersonID: p.PersonID, Role: p.Role, Note: strings.TrimSpace(p.Note)})
		if p.Role == roleOwner {
			owners = append(owners, p.PersonID)
		}
	}
	return rows, owners, nil
}

// stateTracks makes a goal's tracks from its owners and the numbers sent for
// them, following the ownership table of 02 section 6: none for a date goal,
// one with no person for a shared or household goal, one for each owner for
// an each goal.
func stateTracks(row goalRow, typ types.Type, in wire.GoalInput, owners []int64) ([]newTrack, error) {
	if typ.Shape == score.ShapeDate {
		if len(in.Targets) > 0 {
			return nil, kit.Invalid("A countdown to a day has no number to track.")
		}
		return nil, nil
	}
	targets := map[int64]wire.GoalTargetInput{}
	var shared *wire.GoalTargetInput
	for i := range in.Targets {
		t := in.Targets[i]
		switch {
		case t.PersonID == nil && shared != nil:
			return nil, kit.Invalid("A goal with one shared number has one set of numbers.")
		case t.PersonID == nil:
			shared = &in.Targets[i]
		default:
			if _, again := targets[*t.PersonID]; again {
				return nil, kit.Invalid("Each person has one set of numbers.")
			}
			targets[*t.PersonID] = t
		}
	}
	if row.Tracking == trackingEach && row.Audience != audienceHousehold {
		if shared != nil {
			return nil, kit.Invalid("A goal where each person has their own number takes numbers for each person.")
		}
		out := make([]newTrack, 0, len(owners))
		for i, id := range owners {
			t, err := trackFrom(typ, targets[id], kit.Ptr(id), i+1)
			if err != nil {
				return nil, err
			}
			delete(targets, id)
			out = append(out, t)
		}
		if len(targets) > 0 {
			return nil, kit.Invalid("Only someone the goal is for has a number of their own on it.")
		}
		return out, nil
	}
	if len(targets) > 0 {
		return nil, kit.Invalid("A goal with one shared number has no numbers for single people.")
	}
	var sent wire.GoalTargetInput
	if shared != nil {
		sent = *shared
	}
	t, err := trackFrom(typ, sent, nil, 1)
	if err != nil {
		return nil, err
	}
	return []newTrack{t}, nil
}

// trackFrom is one track's numbers. A reading's start and floor are a
// measure's alone.
func trackFrom(typ types.Type, in wire.GoalTargetInput, person *int64, order int) (newTrack, error) {
	t := newTrack{PersonID: person, SortOrder: order}
	if (in.StartMilli != nil || in.FloorMilli != nil) && typ.Shape != score.ShapeLevel {
		return newTrack{}, kit.Invalid("Only a reading has a starting point or a floor.")
	}
	if in.TargetMilli != nil && typ.Shape == score.ShapeSteps {
		return newTrack{}, kit.Invalid("A list is done when its steps are, so it has no number to reach.")
	}
	if in.TargetMilli != nil {
		t.Target = kit.Ptr(quantity.Quantity(*in.TargetMilli))
		if *in.TargetMilli <= 0 && typ.Shape == score.ShapeTotal {
			return newTrack{}, kit.Invalid("The amount to reach has to be more than nothing.")
		}
	}
	if in.StartMilli != nil {
		t.Start = kit.Ptr(quantity.Quantity(*in.StartMilli))
	}
	if in.FloorMilli != nil {
		t.Floor = kit.Ptr(quantity.Quantity(*in.FloorMilli))
	}
	if t.Start != nil && t.Target != nil && *t.Start == *t.Target {
		return newTrack{}, kit.Invalid("The starting point and the target cannot be the same.")
	}
	return t, nil
}

// stateSteps reads a list's steps. Only a list has them; the rule that says so
// for the rows is goalRules', and is asked of the type here so the words say
// which.
func stateSteps(typ types.Type, in []wire.GoalStepInput, mayKeep bool) ([]newStep, error) {
	if len(in) > 0 && typ.Shape != score.ShapeSteps {
		return nil, kit.Invalid("Only a list has steps.")
	}
	out := make([]newStep, 0, len(in))
	for i := range in {
		st := &in[i]
		if st.ID != nil && !mayKeep {
			return nil, kit.Invalid("A new goal has new steps.")
		}
		title := strings.TrimSpace(st.Title)
		if title == "" {
			return nil, kit.Invalid("Give each step a name.")
		}
		weekOf, err := parseDay(st.WeekOf, "the step's week")
		if err != nil {
			return nil, err
		}
		if !weekOf.IsZero() && weekOf.Weekday() != 1 {
			return nil, kit.Invalid("A step's week starts on a Monday.")
		}
		dueOn, err := parseDay(st.DueOn, "the step's due day")
		if err != nil {
			return nil, err
		}
		out = append(out, newStep{Title: title, SortOrder: i + 1, WeekOf: weekOf, DueOn: dueOn, IsGate: st.IsGate})
	}
	return out, nil
}

// stateCatchUp turns the catch-up switch on only for a goal that can use it:
// its type allows the switch and the goal as stated is a summed amount to
// reach, over a week or a month, with no fixed days.
func (s *Service) stateCatchUp(row *goalRow, typ types.Type, in wire.GoalInput) error {
	if !in.IsCatchUp {
		return nil
	}
	if !canCatchUp(typ, *row) {
		return kit.Invalid(sentenceCatchUp)
	}
	row.IsCatchUp = true
	return nil
}

// canCatchUp reports whether a goal as stated may have the catch-up switch.
func canCatchUp(typ types.Type, g goalRow) bool {
	return typ.CatchUp && g.Shape == string(score.ShapeTotal) && g.Counting == string(score.CountSum) &&
		g.Direction == string(score.AtLeast) && g.Frame == string(score.FrameRepeating) && g.Weekdays == 0 &&
		(g.Period == string(score.PeriodWeek) || g.Period == string(score.PeriodMonth))
}

// validDefinition hands the stated goal to the kernel's own check: what
// Score cannot work with is refused here, in the kernel's words.
func validDefinition(v *view, in newGoal, typ types.Type) error {
	d, err := definitionOf(in.Goal, nil, typ, v)
	if err != nil {
		return kit.Invalid("That is not a goal Goals can score.")
	}
	check := func(t score.Track) error {
		if err := score.Validate(d, t); err != nil {
			return kit.Invalid(strings.TrimPrefix(err.Error(), "score: "))
		}
		return nil
	}
	if len(in.Tracks) == 0 {
		// A date goal has no track and no rhythm, and the kernel scores none:
		// its days were checked as it was stated.
		return nil
	}
	for _, tr := range in.Tracks {
		if err := check(trackOf(trackRow{TargetMilli: tr.Target, StartMilli: tr.Start, FloorMilli: tr.Floor})); err != nil {
			return err
		}
	}
	return nil
}

type goalPaceInput struct {
	TypeKey  string `query:"typeKey" required:"true" pattern:"^[a-z][a-z0-9_]{1,30}(\\.[a-z][a-z0-9_]{1,30})?$" doc:"The type being stated."`
	Frame    string `query:"frame" required:"true" enum:"by_date,year,repeating,open" doc:"Its time frame."`
	Period   string `query:"period" enum:"day,week,month,year" doc:"How often it repeats, for a repeating goal."`
	StartOn  string `query:"startOn" format:"date" doc:"The day it starts; left out, today."`
	DueOn    string `query:"dueOn" format:"date" doc:"The day it is due."`
	TargetMl int64  `query:"targetMilli" doc:"The amount to reach, in thousandths."`
}

type goalPaceOutput struct {
	Body wire.GoalPaceOffer
}

func (s *Service) getGoalPace(ctx context.Context, in *goalPaceInput) (*goalPaceOutput, error) {
	typ, ok := s.types.Get(in.TypeKey)
	if !ok {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: pace for type: %w", store.ErrNotFound))
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	start, err := parseDay(optional(in.StartOn), "the start")
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if start.IsZero() {
		start = local.Today
	}
	due, err := parseDay(optional(in.DueOn), "the end")
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	stated := types.Stated{
		Frame: score.Frame(in.Frame), Period: score.Period(in.Period), StartOn: start, DueOn: due,
		Target: quantity.Quantity(in.TargetMl), HasSteps: typ.Shape == score.ShapeSteps,
	}
	offer := types.Pace(typ, stated)
	out := wire.GoalPaceOffer{IsAsked: offer.Asks, Rhythms: []wire.GoalPaceChoice{}}
	g := goalRow{
		Shape: string(typ.Shape), Counting: string(typ.Counting), Direction: string(score.AtLeast),
		Frame: in.Frame, Period: in.Period,
	}
	out.CanCatchUp = canCatchUp(typ, g)
	if offer.Asks {
		for _, o := range offer.Options {
			if o.IsUnpaced {
				continue
			}
			out.Rhythms = append(out.Rhythms, wire.GoalPaceChoice{
				Rhythm: string(o.Rhythm), ShareMilli: int64(o.Share), Sentence: paceSentence(typ, o),
			})
		}
		out.Chosen = string(offer.Suggested)
	}
	return &goalPaceOutput{Body: out}, nil
}

// optional is a query value as the optional day parseDay reads.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// paceSentence is what one rhythm would ask, in the type's words: "2 books
// each month".
func paceSentence(typ types.Type, o types.PaceOption) string {
	share := typ.Unit.Format(o.Share)
	return share + " each " + string(o.Rhythm)
}
