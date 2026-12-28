package chores

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	eventTicked   = ID + ".ticked"
	eventUnticked = ID + ".unticked"

	// starSource is what the ledger says the stars are for.
	starSource = "chore"

	spentSentence = "Those stars are already spent."
	laterSentence = "Only a parent can undo this now."
)

// registerTickRoutes wires the wall's reads and writes.
func (s *Service) registerTickRoutes(api huma.API) {
	s.registerDoneRoutes(api)
	huma.Register(api, kit.Op("get-chores", http.MethodGet, "/chores", "The jobs for a week", "Chores", auth.CapWall,
		kit.Describe("Each person's jobs, what is up for grabs and the week so far. Anyone may ask for last week; only a parent for any other week.")),
		s.getBoard)
	huma.Register(api, kit.Op("tick-chore", http.MethodPut, "/chores/jobs/{id}/done", "Tick a job", "Chores", auth.CapWall,
		kit.Describe("Somebody has to be signed in. A kid ticks their own jobs and grabs for themselves; a parent may tick any "+
			"job and name who did a grab. Ticking a job that is done answers it as it is."),
		kit.Tells(eventTicked, ID, "todos", "stars", "people")), s.tickJobRoute)
	huma.Register(api, kit.Op("untick-chore", http.MethodDelete, "/chores/jobs/{id}/done", "Un-tick a job", "Chores", auth.CapWall,
		kit.Describe("The same day, by the person who got the stars or a parent. Answers 409 when the stars are spent."),
		kit.Tells(eventUnticked, ID, "todos", "stars", "people")), s.untickJobRoute)
}

// change is what a tick or an un-tick did.
type change struct {
	item  wire.ChoreItem
	added int
}

// itemOn draws one job for date from what is stored now.
func (s *Service) itemOn(ctx context.Context, j *job, date dates.Date) (wire.ChoreItem, error) {
	from, to := window(date)
	ticks, err := listTicks(ctx, s.deps.DB, j.ID, from, to)
	if err != nil {
		return wire.ChoreItem{}, fmt.Errorf("chores: %w", err)
	}
	item := itemFor(j, date, ticks)
	d, err := s.dutyOn(ctx, j, date)
	if err != nil {
		return wire.ChoreItem{}, err
	}
	item.HandedFrom = d.handedFrom()
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return wire.ChoreItem{}, fmt.Errorf("chores: %w", err)
	}
	item.CanUntick = canUntick(ctx, currentTick(j, date, ticks), local.Today)
	return item, nil
}

// findTick is the tick that makes a job done on date, nil when it is not.
func (s *Service) findTick(ctx context.Context, q store.Querier, j *job, date dates.Date) (*tick, error) {
	from, to := window(date)
	ticks, err := listTicks(ctx, q, j.ID, from, to)
	if err != nil {
		return nil, fmt.Errorf("chores: %w", err)
	}
	t := currentTick(j, date, ticks)
	if t == nil {
		return nil, nil
	}
	found := *t
	return &found, nil
}

// asIs answers a tick or an un-tick that has nothing to change.
func (s *Service) asIs(ctx context.Context, j *job, date dates.Date) (change, error) {
	item, err := s.itemOn(ctx, j, date)
	return change{item: item}, err
}

// tickJob marks a job done for date's period and earns its stars for whoever
// gets them. A job that is done already is answered as it is.
func (s *Service) tickJob(ctx context.Context, id int64, date dates.Date, named int64) (change, error) {
	j, err := getJob(ctx, s.deps.DB, id)
	if err != nil {
		return change{}, fmt.Errorf("chores: %w", err)
	}
	if j.PersonID != nil {
		named = 0
	}
	doneBy, enteredBy, err := kit.DoneBy(ctx, s.deps.DB, named)
	if err != nil {
		return change{}, err
	}
	d, err := s.dutyOn(ctx, &j, date)
	if err != nil {
		return change{}, err
	}
	if d.excused {
		return change{}, kit.Refuse(excusedSentence)
	}
	credit := doneBy
	if j.PersonID != nil {
		// The stars go to whoever has the job that day: its owner, or the
		// stand-in a trip handed it to. Only they or a parent may tick it.
		credit = d.who
		if err := kit.ActFor(ctx, credit); err != nil {
			return change{}, err
		}
		who, err := s.deps.DB.PersonGet(ctx, credit)
		if err != nil {
			return change{}, fmt.Errorf("chores: tick job %d: %w", j.ID, err)
		}
		if !who.Active {
			return change{}, kit.Refuse(personGoneSentence)
		}
	}
	period, occurs, err := timeOf(&j, date)
	if err != nil {
		return change{}, err
	}
	if t, err := s.findTick(ctx, s.deps.DB, &j, date); err != nil || t != nil {
		if err != nil {
			return change{}, err
		}
		return s.asIs(ctx, &j, date)
	}
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		entry, err := s.deps.DB.StarsApplyTx(ctx, tx, store.StarEntry{
			Kind: "earn", Amount: j.Stars, PersonID: &credit, Source: starSource,
			SourceRef: sourceRef(&j, period, occurs),
		})
		if err != nil {
			return err
		}
		_, err = insertTick(ctx, tx, tick{
			JobID: j.ID, PeriodStart: period, OccursOn: occurs, PersonID: credit, TickedByID: &enteredBy, TickedOn: date, StarEntryID: entry.ID, Stars: j.Stars,
		}, s.deps.Clock.Now())
		return err
	})
	switch {
	case errors.Is(err, store.ErrConflict):
		// Two taps at once: the other one made the tick.
		return s.asIs(ctx, &j, date)
	case err != nil:
		return change{}, fmt.Errorf("chores: tick job %d: %w", j.ID, err)
	}
	kit.Logs(ctx, jobLine(&j, credit, "done", j.Stars))
	item, err := s.itemOn(ctx, &j, date)
	return change{item: item, added: j.Stars}, err
}

// untickJob takes a tick back and the stars it earned. A job that is not done
// is answered as it is.
func (s *Service) untickJob(ctx context.Context, id int64, date dates.Date) (change, error) {
	j, err := getJob(ctx, s.deps.DB, id)
	if err != nil {
		return change{}, fmt.Errorf("chores: %w", err)
	}
	if _, _, err := kit.DoneBy(ctx, s.deps.DB, 0); err != nil {
		return change{}, err
	}
	t, err := s.findTick(ctx, s.deps.DB, &j, date)
	if err != nil {
		return change{}, err
	}
	if t == nil {
		return s.asIs(ctx, &j, date)
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return change{}, fmt.Errorf("chores: %w", err)
	}
	if err := mayUntick(ctx, t, local.Today); err != nil {
		return change{}, err
	}
	return s.giveBack(ctx, &j, t, date, "")
}

// giveBack deletes a tick and takes the stars it earned back out of the bank,
// in one transaction. A tick that is gone already is answered as it is; stars
// that are spent answer 409.
//
// The bank is taken first, as a tick takes it: two transactions that took the
// bank and the tick row in opposite orders could wait on each other, and the
// database would end one of them with a deadlock. A second un-tick of the same
// tick meets the entry's reverses_id (ErrConflict) or the missing row
// (ErrNotFound); either way the first one took it back, and this one leaves
// nothing behind.
func (s *Service) giveBack(ctx context.Context, j *job, t *tick, date dates.Date, note string) (change, error) {
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if _, err := s.deps.DB.StarsApplyTx(ctx, tx, store.StarEntry{
			Kind: "undo", Amount: -t.Stars, PersonID: &t.PersonID, Source: starSource,
			SourceRef: sourceRef(j, t.PeriodStart, t.OccursOn), ReversesID: &t.StarEntryID, Note: note,
		}); err != nil {
			return err
		}
		return deleteTick(ctx, tx, t.ID)
	})
	if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrConflict) {
		// Someone else took the tick back first.
		return s.asIs(ctx, j, date)
	}
	if err = kit.When(err, store.ErrInsufficientStars, spentSentence); err != nil {
		return change{}, fmt.Errorf("chores: untick job %d: %w", j.ID, err)
	}
	kit.Logs(ctx, jobLine(j, t.PersonID, "undone", -t.Stars))
	item, err := s.itemOn(ctx, j, date)
	return change{item: item, added: -t.Stars}, err
}

// jobLine is what a tick or an un-tick says in the person's log. A job and
// its stars are the family's, but a person's totals are the race's to hide,
// so the entry is about that person's place in it, cut as the race is.
func jobLine(j *job, personID int64, kind string, stars int) kit.LogLine {
	title := "Done: " + j.Title
	if kind == "undone" {
		title = "Taken back: " + j.Title
	}
	if stars != 0 {
		title += fmt.Sprintf(" (%+d %s)", stars, starWord(stars))
	}
	return kit.LogLine{
		PersonID: personID, Kind: kind, Title: title, Thing: personRaceThing(personID),
		Link: &kit.LogLink{Module: ID, Key: strconv.FormatInt(j.ID, 10)},
	}
}

// starWord is star or stars for a count.
func starWord(n int) string {
	if n == 1 || n == -1 {
		return "star"
	}
	return "stars"
}

// tickDate reads the date a tick is for, and what today is.
func (s *Service) tickDate(ctx context.Context, requested string) (dates.Date, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return dates.Date{}, fmt.Errorf("chores: %w", err)
	}
	return kit.TickDate(requested, local.Today, auth.From(ctx))
}

type tickInput struct {
	ID   int64                `path:"id" minimum:"1" doc:"The id of the job."`
	Date string               `query:"date" format:"date" doc:"The day to tick for. Today unless a parent asks otherwise."`
	Body *wire.ChoreTickInput `required:"false"`
}

type untickInput struct {
	ID   int64  `path:"id" minimum:"1" doc:"The id of the job."`
	Date string `query:"date" format:"date" doc:"The day to un-tick for. Today unless a parent asks otherwise."`
}

type tickOutput struct{ Body wire.ChoreTickResult }

func (s *Service) result(ctx context.Context, c change) (*tickOutput, error) {
	balance, err := s.deps.DB.StarsBalance(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("chores: %w", err))
	}
	return &tickOutput{Body: wire.ChoreTickResult{Item: c.item, StarsAdded: c.added, StarBalance: balance}}, nil
}

func (s *Service) tickJobRoute(ctx context.Context, in *tickInput) (*tickOutput, error) {
	date, err := s.tickDate(ctx, in.Date)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var named int64
	if in.Body != nil && in.Body.PersonID != nil {
		named = *in.Body.PersonID
	}
	c, err := s.tickJob(ctx, in.ID, date, named)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.result(ctx, c)
}

func (s *Service) untickJobRoute(ctx context.Context, in *untickInput) (*tickOutput, error) {
	date, err := s.tickDate(ctx, in.Date)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	c, err := s.untickJob(ctx, in.ID, date)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.result(ctx, c)
}

// SetDone ticks or un-ticks a chore for the to-do list: the same tick as the
// route's, so Today and the person pages share it. A parent doing a grab here
// is the one who did it.
func (s *Service) SetDone(ctx context.Context, id string, on dates.Date, done bool, _ auth.Principal, forID int64) (home.TodoChange, error) {
	jobID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || jobID < 1 {
		return home.TodoChange{}, fmt.Errorf("chores: todo %q: %w", id, store.ErrNotFound)
	}
	var c change
	if done {
		if err := s.refuseOtherThanOwner(ctx, jobID, on, forID); err != nil {
			return home.TodoChange{}, err
		}
		c, err = s.tickJob(ctx, jobID, on, forID)
	} else {
		c, err = s.untickJob(ctx, jobID, on)
	}
	if err != nil {
		return home.TodoChange{}, err
	}
	j, err := getJob(ctx, s.deps.DB, jobID)
	if err != nil {
		return home.TodoChange{}, fmt.Errorf("chores: %w", err)
	}
	d, err := s.dutyOn(ctx, &j, on)
	if err != nil {
		return home.TodoChange{}, err
	}
	// The to-do route tells nobody for a source, so the source does, as the
	// chores routes do.
	event := eventTicked
	if !done {
		event = eventUnticked
	}
	s.deps.Bus.Publish(ctx, events.Event{Type: event, Topics: []string{ID, "todos", "stars", "people"}})
	return home.TodoChange{Todo: toTodo(&j, &c.item, d.who), StarsAdded: c.added}, nil
}

// refuseOtherThanOwner refuses a person named for a job that belongs to one
// person when it is not the one who has it that day. A grab takes anyone:
// tickJob asks kit.DoneBy who they are.
func (s *Service) refuseOtherThanOwner(ctx context.Context, jobID int64, on dates.Date, forID int64) error {
	if forID == 0 {
		return nil
	}
	j, err := getJob(ctx, s.deps.DB, jobID)
	if err != nil {
		return fmt.Errorf("chores: %w", err)
	}
	if j.PersonID == nil {
		return nil
	}
	d, err := s.dutyOn(ctx, &j, on)
	if err != nil {
		return err
	}
	if d.who != forID {
		return kit.Invalid(kit.NotYours)
	}
	return nil
}

// toTodo is a job as the to-do list shows it.
func toTodo(j *job, item *wire.ChoreItem, owner int64) home.Todo {
	who := owner
	if who == 0 && item.CreditID != nil {
		who = *item.CreditID
	}
	t := home.Todo{
		Source: "chore", ID: strconv.FormatInt(j.ID, 10), Title: j.Title, PersonID: who, Done: item.IsDone,
		Due: item.Due, Cadence: cadenceOf(j.Rule), Stars: j.Stars, Note: j.Note, DayPart: j.DayPart, Order: j.SortOrder,
	}
	// A job with no day (monthly, or weekly with no weekday) leaves DueOn out.
	// A job records no one who gave it, so GivenBy stays empty.
	if item.DueOn != nil {
		if on, err := dates.Parse(*item.DueOn); err == nil {
			t.DueOn = &on
		}
	}
	return t
}

// canTick says whether the reader of this request could tick a job whose
// stars go to credit. It is the tick route's own rule asked as a yes or no,
// so the board's canTick and the route agree:
//
//   - a service token, and a proxy sign-in linked to nobody, are written down
//     as nobody (kit.DoneBy refuses them);
//   - a screen with nobody signed in may: the tick then asks which of you;
//   - otherwise kit.ActFor decides: a parent anyone's, a kid their own.
//
// Kid lock is not an input. A locked screen answers 423 to a change before
// the handler runs and the app then asks for a parent's PIN; a row on a locked
// screen is still one this reader may tick once a parent has said so.
func canTick(ctx context.Context, credit int64) bool {
	if writtenAsNobody(auth.From(ctx)) {
		return false
	}
	return kit.ActFor(ctx, credit) == nil
}

// writtenAsNobody is a service token or a proxy sign-in linked to no person:
// nothing they do can be written down as somebody's (kit.DoneBy refuses them).
func writtenAsNobody(p auth.Principal) bool {
	return p.Kind == auth.KindService || p.Kind == auth.KindSSO && p.PersonID == 0
}

// mayUntick is the rule for taking a tick back, for the route and for the
// board's canUntick: only the person the stars went to, or a parent, and only
// on the day it was ticked unless a parent does it. nil, or the refusal.
func mayUntick(ctx context.Context, t *tick, today dates.Date) error {
	if err := kit.ActFor(ctx, t.PersonID); err != nil {
		return err
	}
	if t.TickedOn != today && !auth.From(ctx).Parent() {
		return kit.Refuse(laterSentence)
	}
	return nil
}

// canUntick says whether this reader may take back tick t (nil, a job not
// done, is never). A screen with nobody signed in is told yes: the un-tick asks
// which of you first, and may still refuse after it.
func canUntick(ctx context.Context, t *tick, today dates.Date) bool {
	switch {
	case t == nil, writtenAsNobody(auth.From(ctx)):
		return false
	}
	if _, signedIn := kit.Actor(ctx); !signedIn {
		return true
	}
	return mayUntick(ctx, t, today) == nil
}

// notUpSentence refuses a tick on a day the job's rule has no time for.
const notUpSentence = "This job is not up then."

// timeOf is the block and the time a tick on date is for: a one-off's is the
// day it is done.
func timeOf(j *job, date dates.Date) (period, occurs dates.Date, err error) {
	if j.Rule == nil {
		return date, date, nil
	}
	occurs, ok := occurrence(j, date)
	if !ok {
		return dates.Date{}, dates.Date{}, kit.Refuse(notUpSentence)
	}
	return periodStart(j, date), occurs, nil
}

// sourceRef names a tick's stars in the ledger: the job and its block, or
// the time itself for a job that comes round more than once a block.
func sourceRef(j *job, period, occurs dates.Date) string {
	if manyABlock(j.Rule) {
		return fmt.Sprintf("%d-%s", j.ID, occurs)
	}
	return fmt.Sprintf("%d-%s", j.ID, period)
}
