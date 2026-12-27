package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerOutputs wires what modules give for tiles to follow.
func (s *Server) registerOutputs(api huma.API) {
	huma.Register(api, kit.Op("list-outputs", http.MethodGet, "/outputs", "The numbers a tile can follow", "Outputs",
		auth.CapWall,
		kit.Describe("What this reader may pick for a tile, each with its fields' choices already cut down to what "+
			"this reader may see. An output of a module that is off is left out, and so is one whose outside system "+
			"is not connected. One only a parent may read is sent to a parent alone. A person may arrange their own "+
			"page, so this is not for parents only.")),
		s.listOutputs)
	huma.Register(api, kit.Op("read-outputs", http.MethodGet, "/outputs/read", "The numbers on a board", "Outputs",
		auth.CapWall,
		kit.Describe("One read for every followed number on a board. The ask parameter is a JSON array of OutputAsk; the answers "+
			"come back in the same order, each with how it stands. A module that is slow or fails answers failed "+
			"and the rest still answer. To anyone but a parent, an output that is off, gone or not theirs to read "+
			"is the same answer with the same sentence; a parent is told which. A malformed ask refuses the whole "+
			"read. It is a GET, so a locked wall reads it without a PIN.")),
		s.readOutputs)
	huma.Register(api, kit.Op("output-readers", http.MethodGet, "/outputs/readers", "Who may read a number", "Outputs",
		auth.CapParent,
		kit.Describe("For one OutputAsk, as GET /outputs/read takes it, who would be allowed to read it: the active "+
			"people, in the family's order, and whether a wall with nobody signed in may. It is what that read answers "+
			"each of them, by the same rule. A number only parents may read is for the parents and not the wall. "+
			"A number that is off, gone or about a person who has left is refused, as the read tells a parent.")),
		s.outputReaders)
}

type outputListOutput struct {
	Body wire.OutputList
}

func (s *Server) listOutputs(ctx context.Context, _ *struct{}) (*outputListOutput, error) {
	out, err := s.outputList(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, fmt.Errorf("httpapi: list outputs: %w", err))
	}
	return &outputListOutput{Body: out}, nil
}

func (s *Server) outputList(ctx context.Context) (wire.OutputList, error) {
	out := wire.OutputList{Outputs: []wire.Output{}}
	d := s.mods.Deps()
	live, err := home.LiveOutputs(ctx, d)
	if err != nil {
		return out, err
	}
	sight, err := kit.Sees(ctx, s.db)
	if err != nil {
		return out, err
	}
	var states map[string]string
	var people []int64
	if slices.ContainsFunc(live, func(o home.Output) bool { return len(o.Integrations) > 0 }) {
		if states, err = kit.IntegrationStates(ctx, d); err != nil {
			return out, err
		}
	}
	for i := range live {
		o := &live[i]
		if o.ParentsOnly && !sight.Parent() {
			continue
		}
		// A tile nobody could fill is a dead end, as a goal type is.
		if !anyIntegrationConnected(o.Integrations, states) {
			continue
		}
		fields, err := s.outputFields(ctx, d, sight, o)
		if err != nil {
			return out, err
		}
		w := toWireOutput(o, fields)
		if w.PersonIDs, err = s.outputPeople(ctx, d, sight, o, &people); err != nil {
			return out, err
		}
		// A number only for people, and for nobody this reader may read it
		// for, is left out as a parents-only one is.
		if len(w.PersonIDs) == 0 && !slices.Contains(o.For, home.GoalForHousehold) {
			continue
		}
		out.Outputs = append(out.Outputs, w)
	}
	return out, nil
}

// outputPeople is who of the active family this reader may read output o
// for, with nothing picked: nil for an output with only the household's
// number. The family is read once for the list, the first time it is
// needed, and each output's people are asked in one batch.
func (s *Server) outputPeople(ctx context.Context, d home.Deps, sight kit.Sight, o *home.Output, people *[]int64) ([]int64, error) {
	if !slices.Contains(o.For, home.GoalForPeople) {
		return nil, nil
	}
	if *people == nil {
		list, err := s.db.PeopleList(ctx, true)
		if err != nil {
			return nil, err
		}
		*people = make([]int64, len(list))
		for i := range list {
			(*people)[i] = list[i].ID
		}
	}
	ids, err := kit.MayReadEach(ctx, d, sight, o, home.GoalPicked{}, *people)
	if err != nil || len(ids) == 0 || !sight.Parent() {
		return ids, err
	}
	return s.withListedChains(ctx, d, o, ids)
}

// withListedChains keeps, of the people a parent may read o for, those whose
// chains of things (nothing picked) the module lists, the test a reader who is
// not a parent already goes through. A parent's sight passes any chain, so
// without it a person with no such thing would be offered. It narrows the
// list only: what GET /outputs/read answers is kit.MayRead's.
func (s *Server) withListedChains(ctx context.Context, d home.Deps, o *home.Output, ids []int64) ([]int64, error) {
	if o.Reveals == nil {
		return nil, nil
	}
	things, err := kit.ThingsOf(ctx, d, o.Module)
	if err != nil {
		return nil, err
	}
	var out []int64
	for _, id := range ids {
		chains, err := o.Reveals(ctx, home.GoalPicked{}, id)
		if err != nil {
			return nil, fmt.Errorf("httpapi: %s reveals: %w", o.Key, err)
		}
		if len(chains) > 0 && !slices.ContainsFunc(chains, func(c []string) bool { return !kit.Listed(things, c) }) {
			out = append(out, id)
		}
	}
	return out, nil
}

// anyIntegrationConnected says whether an output can be read now: its
// numbers are the module's own, or one of the systems they may come from is
// connected.
func anyIntegrationConnected(integrations []string, states map[string]string) bool {
	if len(integrations) == 0 {
		return true
	}
	return slices.ContainsFunc(integrations, func(key string) bool { return states[key] == kit.IntegrationConnected })
}

// outputFields is an output's fields with the choices this reader may pick.
// The module cuts its choices to the reader already; the platform asks again
// about each choice that names a thing, so a module's slip shows nobody what
// is hidden from them.
func (s *Server) outputFields(ctx context.Context, d home.Deps, sight kit.Sight, o *home.Output) ([]wire.OutputField, error) {
	fields := make([]wire.OutputField, 0, len(o.Fields))
	var things map[string]home.Thing
	for i := range o.Fields {
		f := &o.Fields[i]
		field := wire.OutputField{Key: f.Key, Label: f.Label, Help: f.Help, Kind: f.Kind, IsRequired: f.Required, Choices: []wire.GoalChoice{}}
		if f.Choices == nil {
			fields = append(fields, field)
			continue
		}
		choices, err := f.Choices(ctx)
		if err != nil {
			return nil, fmt.Errorf("httpapi: %s choices for %s: %w", o.Key, f.Key, err)
		}
		if things == nil && !sight.Parent() && slices.ContainsFunc(choices, func(c home.GoalChoice) bool { return c.Thing != "" }) {
			if things, err = kit.ThingsOf(ctx, d, o.Module); err != nil {
				return nil, err
			}
		}
		for _, c := range choices {
			if c.Thing != "" && !sight.Parent() {
				ok, err := seesThing(sight, things, c.Thing)
				if err != nil {
					return nil, err
				}
				if !ok {
					continue
				}
			}
			field.Choices = append(field.Choices, wire.GoalChoice{Value: c.Value, Label: c.Label, Group: c.Group, Thing: c.Thing, Tag: c.Tag})
		}
		fields = append(fields, field)
	}
	return fields, nil
}

// seesThing says whether sight may see the thing id: it must be listed, and
// its chain, walked up through each thing's parent, must pass with the open
// default of the thing itself.
func seesThing(sight kit.Sight, things map[string]home.Thing, id string) (bool, error) {
	chain := thingChain(things, id)
	if !kit.Listed(things, chain) {
		return false, nil
	}
	if err := sight.Prepare(chain); err != nil {
		return false, err
	}
	return sight.Can(things[id].Open, chain...), nil
}

// thingChain is id and then each thing it is in, nearest first. It stops at
// an id not listed, or at a loop, and Listed then refuses the chain.
func thingChain(things map[string]home.Thing, id string) []string {
	chain := []string{id}
	for t, ok := things[id]; ok && t.Parent != ""; t, ok = things[t.Parent] {
		if slices.Contains(chain, t.Parent) {
			break
		}
		chain = append(chain, t.Parent)
	}
	return chain
}

// toWireOutput is an output as the picker shows it.
func toWireOutput(o *home.Output, fields []wire.OutputField) wire.Output {
	out := wire.Output{
		Key: o.Key, Module: o.Module, Label: o.Label, Blurb: o.Blurb, Kind: o.Kind,
		For: slices.Clone(o.For), IsParentsOnly: o.ParentsOnly, Fields: fields,
		Unit: wire.GoalUnit{
			Kind: o.Unit.Kind, Label: o.Unit.Label, LabelOne: o.Unit.LabelOne, Decimals: o.Unit.Decimals, StepMilli: o.Unit.Step.Reveal(),
		},
		Shape: o.Shape, Windows: []string{}, IsByDay: home.ByDay(o),
	}
	if o.Shape == home.GoalShapeTotal {
		out.Windows = slices.Clone(home.OutputWindows)
	}
	return out
}

// outputReadLimit is how long one output's Now may take before its answer
// is failed, so one slow module does not hold the rest of the board.
const outputReadLimit = 2 * time.Second

// The sentences of an answer that has no number.
const (
	outputUnavailable = "This is not available."
	outputOff         = "Its module is switched off."
	outputGone        = "This number is not there any more."
	outputFailed      = "Could not read this. It will try again."
)

// outputAsksMax is the most bytes the ask parameter may hold: 32 asks
// with room for their picks, and no more read before it is refused.
const outputAsksMax = 16384

// outputAsksMost is the most asks one read takes.
const outputAsksMost = 32

type readOutputsInput struct {
	Ask string `query:"ask" required:"true" minLength:"2" maxLength:"16384" doc:"A JSON array of 1 to 32 OutputAsk."`
}

type readOutputsOutput struct {
	Body wire.OutputReadList
}

// outputRead is one ask on its way through the read: the output, the
// question for its Now and the window, or the answer already given.
type outputRead struct {
	o *home.Output
	// key is the key as asked, an old tile link included, and the key the
	// answer carries back.
	key    string
	ask    home.NowAsk
	window string
	byDay  bool
	// numberOnly reads the number alone, without its Months: a board's
	// showWhen tests the number and needs nothing else.
	numberOnly bool
	answer     wire.OutputAnswer
	done       bool
}

// readOutputs answers GET /outputs/read: each ask is decided first
// (prepareOutputReads), the open ones are read side by side
// (runOutputReads), and the answers come back in the order asked.
func (s *Server) readOutputs(ctx context.Context, in *readOutputsInput) (*readOutputsOutput, error) {
	asks, err := parseOutputAsks(in.Ask)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	reads, err := s.prepareOutputReads(ctx, asks)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, fmt.Errorf("httpapi: read outputs: %w", err))
	}
	s.runOutputReads(ctx, reads)
	out := wire.OutputReadList{Answers: make([]wire.OutputAnswer, 0, len(reads))}
	for i := range reads {
		out.Answers = append(out.Answers, reads[i].answer)
	}
	return &readOutputsOutput{Body: out}, nil
}

// parseOutputAsks reads the ask parameter: a JSON array of 1 to 32
// OutputAsk, no field unknown. Anything else refuses the whole read.
func parseOutputAsks(raw string) ([]wire.OutputAsk, error) {
	// huma holds maxLength already; this keeps the cap if the tag moves.
	if len(raw) > outputAsksMax {
		return nil, kit.Invalid("The asks are too long.")
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	var asks []wire.OutputAsk
	if err := dec.Decode(&asks); err != nil || dec.More() {
		return nil, kit.Invalid("The asks are not a list of output asks.")
	}
	if len(asks) == 0 || len(asks) > outputAsksMost {
		return nil, kit.Invalid(fmt.Sprintf("A read takes 1 to %d asks.", outputAsksMost))
	}
	for i := range asks {
		if err := checkOutputAsk(i, &asks[i]); err != nil {
			return nil, err
		}
	}
	return asks, nil
}

// checkOutputAsk holds one ask to what the wire allows: a key of 3 to 64
// bytes, no negative person and a window the platform knows. i counts from
// zero and is only for the sentence.
func checkOutputAsk(i int, ask *wire.OutputAsk) error {
	if len(ask.Key) < 3 || len(ask.Key) > 64 || ask.PersonID < 0 {
		return kit.Invalid(fmt.Sprintf("Ask %d is not an output ask.", i+1))
	}
	if ask.Window != "" && !slices.Contains(home.OutputWindows, ask.Window) {
		return kit.Invalid(fmt.Sprintf("Ask %d has a window that is not today, week, month or year.", i+1))
	}
	return nil
}

// prepareOutputReads decides every ask that has no number to read: off,
// gone and not this reader's; an ask this reader may read that does not
// fit its output refuses the whole read.
// It runs one ask after another, since a Sight is not shared between
// goroutines; only the Now calls run side by side.
func (s *Server) prepareOutputReads(ctx context.Context, asks []wire.OutputAsk) ([]outputRead, error) {
	d := s.mods.Deps()
	sight, err := kit.Sees(ctx, s.db)
	if err != nil {
		return nil, err
	}
	var outputs []home.Output
	if d.Src != nil {
		outputs = d.Src.Outputs
	}
	reads := make([]outputRead, len(asks))
	for i, ask := range asks {
		r := &reads[i]
		r.answer = wire.OutputAnswer{Key: ask.Key}
		o, ok := askedOutput(outputs, &ask)
		if !ok {
			r.unavailable(sight, "gone")
			continue
		}
		on, err := outputModuleOn(ctx, d, o.Module)
		if err != nil {
			return nil, err
		}
		if !on {
			r.unavailable(sight, "off")
			continue
		}
		if ask.PersonID != 0 {
			// A person who has left is still a row: gone, as one never there.
			p, err := s.db.PersonGet(ctx, ask.PersonID)
			if err != nil && !errors.Is(err, store.ErrNotFound) {
				return nil, err
			}
			if err != nil || !p.Active {
				r.unavailable(sight, "gone")
				continue
			}
		}
		picked := home.GoalPicked(ask.Picked)
		ok, err = kit.MayRead(ctx, d, sight, o, picked, ask.PersonID)
		if err != nil {
			return nil, err
		}
		if !ok {
			// Not this reader's: to a parent that cannot happen, since a
			// parent reads every output of a module that is on.
			r.unavailable(sight, "")
			continue
		}
		// Asked only of what this reader may read, so a refusal tells
		// nobody of an output they may not see.
		if err := askShapeFault(i, o, &ask); err != nil {
			return nil, err
		}
		r.o, r.key, r.window, r.byDay = o, ask.Key, ask.Window, ask.ByDay
		r.ask = home.NowAsk{Picked: picked, Person: ask.PersonID}
	}
	return reads, nil
}

// askedOutput is the output an ask names: by its key, or for a tile link
// saved before outputs ("money.category.<ref>") the output its module reads
// it as, with what it picks put in the ask. An old link carries no pick of
// its own, so one sent with a pick is not one.
func askedOutput(outputs []home.Output, ask *wire.OutputAsk) (*home.Output, bool) {
	if at := slices.IndexFunc(outputs, func(o home.Output) bool { return o.Key == ask.Key }); at >= 0 {
		return &outputs[at], true
	}
	if len(ask.Picked) > 0 {
		return nil, false
	}
	o, picked, ok := home.ResolveOldLink(outputs, ask.Key)
	if !ok {
		return nil, false
	}
	ask.Picked = map[string][]string(picked)
	return o, true
}

// askShapeFault is a 422 when an ask does not fit its output: a total
// needs a window and a level takes none, and a person's number is asked of
// an output that has people's numbers, the household's of one that has the
// household's, and by day only of a total the platform adds up, over a week
// or a month.
func askShapeFault(i int, o *home.Output, ask *wire.OutputAsk) error {
	switch {
	case o.Shape == home.GoalShapeTotal && ask.Window == "":
		return kit.Invalid(fmt.Sprintf("Ask %d is a total and needs a window.", i+1))
	case o.Shape == home.GoalShapeLevel && ask.Window != "":
		return kit.Invalid(fmt.Sprintf("Ask %d is a level and takes no window.", i+1))
	case ask.PersonID != 0 && !slices.Contains(o.For, home.GoalForPeople):
		return kit.Invalid(fmt.Sprintf("Ask %d names a person, and this number is the household's.", i+1))
	case ask.PersonID == 0 && !slices.Contains(o.For, home.GoalForHousehold):
		return kit.Invalid(fmt.Sprintf("Ask %d names nobody, and this number is a person's.", i+1))
	case ask.ByDay && !home.ByDay(o):
		return kit.Invalid(fmt.Sprintf("Ask %d asks by day, and this number has no days.", i+1))
	case ask.ByDay && ask.Window != home.WindowWeek && ask.Window != home.WindowMonth:
		return kit.Invalid(fmt.Sprintf("Ask %d asks by day, and only a week or a month is read by day.", i+1))
	}
	return nil
}

// outputModuleOn reads a module's switch; with no switch to read it is on.
func outputModuleOn(ctx context.Context, d home.Deps, module string) (bool, error) {
	if d.Src == nil || d.Src.ModuleOn == nil {
		return true, nil
	}
	on, err := d.Src.ModuleOn(ctx, module)
	if err != nil {
		return false, fmt.Errorf("httpapi: %s switch: %w", module, err)
	}
	return on, nil
}

// unavailable answers an ask with no number. A parent is told why; anyone
// else gets one sentence for off, gone and not theirs, so nothing tells
// the three apart.
func (r *outputRead) unavailable(sight kit.Sight, reason string) {
	r.done = true
	r.answer.Standing = "unavailable"
	r.answer.Detail = outputUnavailable
	if !sight.Parent() {
		return
	}
	r.answer.Reason = reason
	switch reason {
	case "off":
		r.answer.Detail = outputOff
	case "gone":
		r.answer.Detail = outputGone
	}
}

// runOutputReads reads every ask still open, side by side, each within
// outputReadLimit: Now, or for a total without one its Read added up over
// the window (home.NowOver). A call that fails, panics, runs out of time or
// answers out of shape is failed; the rest still answer.
func (s *Server) runOutputReads(ctx context.Context, reads []outputRead) {
	d := s.mods.Deps()
	var wg sync.WaitGroup
	for i := range reads {
		r := &reads[i]
		if r.done {
			continue
		}
		wg.Go(func() {
			got, err := readOne(ctx, d, r)
			if err == nil {
				err = nowShapeFault(&got.answer)
			}
			if err != nil {
				kit.Log(ctx, s.log).Warn("httpapi: an output did not answer", "output", r.o.Key, "err", err)
				r.answer.Standing = "failed"
				r.answer.Detail = outputFailed
				return
			}
			r.answer = toWireAnswer(r.o, &got)
			r.answer.Key = r.key
		})
	}
	wg.Wait()
}

// readResult is what readOne read: the answer, its days when read by day
// and its months when the output keeps months, the read is not numberOnly
// and the answer has a number (its standing is not empty).
type readResult struct {
	answer home.NowAnswer
	days   []home.DayValue
	months []home.MonthValue
	err    error
}

// readOne reads one output within outputReadLimit: its Now, or with none
// its Read added up over the window (home.NowOver, or NowOverByDay when
// byDay was asked), and its Months when the output has them, the answer is
// not empty and the read is not numberOnly. A failure, a panic or the time
// running out returns an error, even if the module does not stop.
func readOne(ctx context.Context, d home.Deps, r *outputRead) (readResult, error) {
	o, ask := r.o, r.ask
	read := func(ctx context.Context, ask home.NowAsk) readResult {
		var res readResult
		switch {
		case o.Now != nil:
			res.answer, res.err = o.Now(ctx, ask)
		case r.byDay:
			res.answer, res.days, res.err = home.NowOverByDay(ctx, d, o, ask, r.window)
		default:
			res.answer, res.err = home.NowOver(ctx, d, o, ask, r.window)
		}
		if res.err == nil && !r.numberOnly && o.Months != nil && res.answer.Standing != home.NowEmpty {
			res.months, res.err = o.Months(ctx, ask)
		}
		return res
	}
	ctx, cancel := context.WithTimeout(ctx, outputReadLimit)
	defer cancel()
	got := make(chan readResult, 1)
	go func() {
		defer func() {
			if p := recover(); p != nil {
				got <- readResult{err: fmt.Errorf("httpapi: %s now panicked: %v", o.Key, p)}
			}
		}()
		got <- read(ctx, ask)
	}()
	select {
	case res := <-got:
		if res.err != nil {
			return readResult{}, fmt.Errorf("httpapi: %s now: %w", o.Key, res.err)
		}
		return res, nil
	case <-ctx.Done():
		return readResult{}, fmt.Errorf("httpapi: %s now: %w", o.Key, ctx.Err())
	}
}

// nowShapeFault says what is wrong with an answer: a standing that is not
// ok, stale, empty or partial, or a stale number with no time.
func nowShapeFault(a *home.NowAnswer) error {
	switch a.Standing {
	case home.NowOK, home.NowStale, home.NowEmpty, home.NowPartial:
	default:
		return fmt.Errorf("httpapi: the standing %q is not ok, stale, empty or partial", a.Standing)
	}
	if a.Standing == home.NowStale && a.AsOf.IsZero() {
		return errors.New("httpapi: a stale answer has no asOf")
	}
	return nil
}

// toWireAnswer is a module's answer as the board reads it, with its words
// and status, and its days and months when it has them and a number.
func toWireAnswer(o *home.Output, got *readResult) wire.OutputAnswer {
	a, days := &got.answer, got.days
	unit := wire.GoalUnit{Kind: o.Unit.Kind, Label: o.Unit.Label, LabelOne: o.Unit.LabelOne, Decimals: o.Unit.Decimals, StepMilli: o.Unit.Step.Reveal()}
	out := wire.OutputAnswer{Key: o.Key, Standing: a.Standing, Name: a.Name, Unit: &unit, Words: a.Words}
	if a.Status != nil {
		out.Status = &wire.OutputStatus{Tone: a.Status.Tone, Words: a.Status.Words}
	}
	// Empty has no number, never a zero that looks real.
	if a.Standing != home.NowEmpty {
		value := a.Value.Reveal()
		out.ValueMilli = &value
		if days != nil {
			out.Days = make([]wire.OutputDay, 0, len(days))
			for _, day := range days {
				out.Days = append(out.Days, wire.OutputDay{On: day.On.String(), ValueMilli: day.Value.Reveal()})
			}
			out.Facts = kit.DayFacts(days, o.DayWords)
		}
		if got.months != nil {
			out.Months = make([]wire.OutputMonth, 0, len(got.months))
			for _, m := range got.months {
				out.Months = append(out.Months, wire.OutputMonth{Month: m.Month.String(), ValueMilli: m.Value.Reveal()})
			}
		}
	}
	if out.Name == "" {
		out.Name = o.Label
	}
	if !a.AsOf.IsZero() {
		asOf := a.AsOf
		out.AsOf = &asOf
	}
	return out
}

type outputReadersInput struct {
	Ask string `query:"ask" required:"true" minLength:"2" maxLength:"16384" doc:"One OutputAsk as JSON."`
}

type outputReadersOutput struct {
	Body wire.OutputReaders
}

// parseOutputAsk reads the ask parameter of GET /outputs/readers: one
// OutputAsk as JSON, held to the same size, fields and values as each ask of
// GET /outputs/read.
func parseOutputAsk(raw string) (wire.OutputAsk, error) {
	var ask wire.OutputAsk
	if len(raw) > outputAsksMax {
		return ask, kit.Invalid("The ask is too long.")
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&ask); err != nil || dec.More() {
		return ask, kit.Invalid("The ask is not an output ask.")
	}
	if err := checkOutputAsk(0, &ask); err != nil {
		return ask, err
	}
	return ask, nil
}

// outputReaders answers GET /outputs/readers: for each active person, and for
// the bare wall, what kit.MayRead says for the Sight that viewer would have
// (kit.SeesAs), so it is the read's own rule and not a copy of it.
func (s *Server) outputReaders(ctx context.Context, in *outputReadersInput) (*outputReadersOutput, error) {
	ask, err := parseOutputAsk(in.Ask)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out, err := s.outputReadersOf(ctx, &ask)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &outputReadersOutput{Body: out}, nil
}

func (s *Server) outputReadersOf(ctx context.Context, ask *wire.OutputAsk) (wire.OutputReaders, error) {
	d := s.mods.Deps()
	var outputs []home.Output
	if d.Src != nil {
		outputs = d.Src.Outputs
	}
	o, ok := askedOutput(outputs, ask)
	if !ok {
		return wire.OutputReaders{}, kit.Refuse(outputGone)
	}
	on, err := outputModuleOn(ctx, d, o.Module)
	if err != nil {
		return wire.OutputReaders{}, err
	}
	if !on {
		return wire.OutputReaders{}, kit.Refuse(outputOff)
	}
	if ask.PersonID != 0 {
		p, err := s.db.PersonGet(ctx, ask.PersonID)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return wire.OutputReaders{}, err
		}
		if err != nil || !p.Active {
			return wire.OutputReaders{}, kit.Refuse(outputGone)
		}
	}
	if err := askShapeFault(0, o, ask); err != nil {
		return wire.OutputReaders{}, err
	}
	people, err := s.db.PeopleList(ctx, true)
	if err != nil {
		return wire.OutputReaders{}, fmt.Errorf("httpapi: output readers: %w", err)
	}
	picked := home.GoalPicked(ask.Picked)
	out := wire.OutputReaders{PersonIDs: []int64{}}
	for i := range people {
		p := &people[i]
		sight, err := kit.SeesAs(ctx, s.db, kit.ReaderOf(p.ID, p.Role))
		if err != nil {
			return wire.OutputReaders{}, err
		}
		may, err := kit.MayRead(ctx, d, sight, o, picked, ask.PersonID)
		if err != nil {
			return wire.OutputReaders{}, err
		}
		if may {
			out.PersonIDs = append(out.PersonIDs, p.ID)
		}
	}
	wall, err := kit.SeesAs(ctx, s.db, kit.BareWall())
	if err != nil {
		return wire.OutputReaders{}, err
	}
	out.Wall, err = kit.MayRead(ctx, d, wall, o, picked, ask.PersonID)
	if err != nil {
		return wire.OutputReaders{}, err
	}
	return out, nil
}
