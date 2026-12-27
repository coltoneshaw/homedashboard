package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A tile with a showWhen reads a number another module offers. Whoever is
// sent the tile, and whoever saves it, must be able to read that number
// (kit.MayRead); a tile whose number a reader may not read is left out for
// them exactly as a tile of a widget they may not see (docs/visibility.md,
// "Tiles").

// The caps on what one write may send: tiles with a showWhen, and the
// distinct numbers they read, so a board is neither a bulk probe nor a slow
// read.
const (
	maxShowWhenTiles = 16
	maxShowWhenAsks  = 32
	// maxShowWhen is the most JSON one showWhen may keep. The schema holds
	// twice that, as stored, so this sentence is what a writer meets.
	maxShowWhen = 1024
)

// askKey is one ask as a key: the same number asked twice is one key.
func askKey(a store.ShowAsk) string {
	// A struct of strings, numbers and a map of string lists always encodes.
	b, _ := json.Marshal(a)
	return string(b)
}

// showReads is which numbers one reader may read, of the asks it was made
// for. A parent is held to nothing here: a parent is sent every tile whose
// widget they may see, the number of a module that is off or of a person
// who is gone included.
type showReads struct {
	parent bool
	may    map[string]bool
}

// hides is the one test of which tiles a reader is not sent and a write by
// them keeps: read, write and put back all use it. A tile is hidden when
// its widget is one sees refuses, or when it shows by a number the reader
// may not read. An ask the reads were not made for is hidden, so a tile
// nobody asked about is never sent.
func (r showReads) hides(sees func(widget string) bool) func(store.BoardItem) bool {
	return func(it store.BoardItem) bool {
		if !sees(it.Widget) {
			return true
		}
		if it.ShowWhen == nil || r.parent {
			return false
		}
		return !r.may[askKey(it.ShowWhen.Ask)]
	}
}

// showReadsFor reads, in one batch, which of the asks of the tiles in each
// list the reader may read: the output is there and its module on, the
// person named is in the family, and kit.MayRead passes. It reads the
// people once, only for the asks it may otherwise read, and every module's
// things once, however many tiles there are, and nothing at all for a
// parent or a board with no showWhen. switches are the module switches the
// request has already read (seesWidgets), so the may-read check takes every
// module's switch from those and does not read them again.
func (s *Server) showReadsFor(ctx context.Context, sight kit.Sight, switches map[string]bool, lists ...[]store.BoardItem) (showReads, error) {
	r := showReads{parent: sight.Parent(), may: map[string]bool{}}
	if r.parent {
		return r, nil
	}
	var asks []store.ShowAsk
	for _, items := range lists {
		for _, it := range items {
			if it.ShowWhen == nil {
				continue
			}
			k := askKey(it.ShowWhen.Ask)
			if _, ok := r.may[k]; !ok {
				r.may[k] = false
				asks = append(asks, it.ShowWhen.Ask)
			}
		}
	}
	if len(asks) == 0 {
		return r, nil
	}
	var reads []kit.ReadAsk
	var kept []store.ShowAsk
	for _, a := range asks {
		o := s.outputOf(a.Key)
		if o == nil {
			continue
		}
		reads = append(reads, kit.ReadAsk{Output: o, Picked: home.GoalPicked(a.Picked), Person: a.PersonID})
		kept = append(kept, a)
	}
	if len(reads) == 0 {
		return r, nil
	}
	may, err := kit.MayReadAll(home.WithSwitches(ctx, switches), s.mods.Deps(), sight, reads)
	if err != nil {
		return r, err
	}
	// The people are read only for the asks the reader may otherwise read:
	// a tile they may not read costs no read of the family.
	var allowed []store.ShowAsk
	for i, a := range kept {
		if may[i] {
			allowed = append(allowed, a)
		}
	}
	active, err := s.activePeople(ctx, allowed)
	if err != nil {
		return r, err
	}
	for i, a := range kept {
		r.may[askKey(a)] = may[i] && (a.PersonID == 0 || active[a.PersonID])
	}
	return r, nil
}

// activePeople is which of the people the asks name are in the family, in
// one read, and none when no ask names a person.
func (s *Server) activePeople(ctx context.Context, asks []store.ShowAsk) (map[int64]bool, error) {
	active := map[int64]bool{}
	if !slices.ContainsFunc(asks, func(a store.ShowAsk) bool { return a.PersonID != 0 }) {
		return active, nil
	}
	people, err := s.db.PeopleList(ctx, true)
	if err != nil {
		return nil, err
	}
	for i := range people {
		active[people[i].ID] = true
	}
	return active, nil
}

// outputOf is the output a key names, or nil when no module offers it.
func (s *Server) outputOf(key string) *home.Output {
	d := s.mods.Deps()
	if d.Src == nil {
		return nil
	}
	at := slices.IndexFunc(d.Src.Outputs, func(o home.Output) bool { return o.Key == key })
	if at < 0 {
		return nil
	}
	return &d.Src.Outputs[at]
}

// showWhenCaps refuses a write whose showWhen is too long, or that sends
// more tiles with one, or more distinct numbers, than a board holds. It
// counts only what the writer sent, so it says nothing of a tile they were
// not sent, and nothing of any output.
func showWhenCaps(items []store.BoardItem) error {
	tiles := 0
	asks := map[string]bool{}
	for _, it := range items {
		if it.ShowWhen == nil {
			continue
		}
		if b, _ := json.Marshal(it.ShowWhen); len(b) > maxShowWhen {
			return kit.Invalid("the showWhen of " + it.ID + " is too long")
		}
		tiles++
		asks[askKey(it.ShowWhen.Ask)] = true
	}
	if tiles > maxShowWhenTiles {
		return kit.Invalid(fmt.Sprintf("a board holds at most %d tiles that show by a number", maxShowWhenTiles))
	}
	if len(asks) > maxShowWhenAsks {
		return kit.Invalid(fmt.Sprintf("a board reads at most %d numbers", maxShowWhenAsks))
	}
	return nil
}

// checkShowWhen holds each showWhen a writer sent to section 3 of the
// design, in its order. For anyone but a parent, the number must be one
// they may read, and every refusal until that holds is notHere, the one
// sentence for a tile they cannot add: no such output, a module that is
// off, a number for parents only, one not theirs to read and a person who
// is gone read the same. Only then is the ask held to its output, with a
// sentence that says what is wrong. A parent is told what is wrong with
// everything, and may send back unchanged a showWhen whose number is gone
// or off, so a board that holds one can still be saved.
func (s *Server) checkShowWhen(ctx context.Context, reads showReads, stored *store.Board, items []store.BoardItem, byDay map[string]bool) error {
	var active map[int64]bool
	if reads.parent {
		var asks []store.ShowAsk
		for _, it := range items {
			if it.ShowWhen != nil {
				asks = append(asks, it.ShowWhen.Ask)
			}
		}
		var err error
		if active, err = s.activePeople(ctx, asks); err != nil {
			return err
		}
	}
	kept := map[string]store.ShowAsk{}
	if stored != nil {
		for _, it := range stored.Items {
			if it.ShowWhen != nil {
				kept[it.ID] = it.ShowWhen.Ask
			}
		}
	}
	d := s.mods.Deps()
	for _, it := range items {
		w := it.ShowWhen
		if w == nil {
			continue
		}
		o := s.outputOf(w.Ask.Key)
		if !reads.parent {
			if !reads.may[askKey(w.Ask)] {
				return kit.Invalid(notHere)
			}
		} else {
			was, ok := kept[it.ID]
			unchanged := ok && reflect.DeepEqual(was, w.Ask)
			if err := parentShowFault(ctx, d, it.ID, o, w.Ask, active, unchanged); err != nil {
				return err
			}
		}
		if byDay[it.ID] {
			return kit.Invalid("the showWhen of " + it.ID + " cannot ask by day")
		}
		if o == nil {
			// A parent's unchanged showWhen of a number no module offers.
			continue
		}
		if err := showShapeFault(it.ID, o, w); err != nil {
			return err
		}
	}
	return nil
}

// parentShowFault is what a parent is told of a number they cannot set a
// tile by: none, a module that is off, a person who is gone. A showWhen
// sent back unchanged is let through, since it was set when it held.
func parentShowFault(ctx context.Context, d home.Deps, id string, o *home.Output, a store.ShowAsk, active map[int64]bool, unchanged bool) error {
	if unchanged {
		return nil
	}
	if o == nil {
		return kit.Invalid("the showWhen of " + id + " reads a number no module offers")
	}
	on, err := outputModuleOn(ctx, d, o.Module)
	if err != nil {
		return err
	}
	if !on {
		return kit.Invalid("the showWhen of " + id + " reads a number of a module that is off")
	}
	if a.PersonID != 0 && !active[a.PersonID] {
		return kit.Invalid("the showWhen of " + id + " names a person who is not in the family")
	}
	return nil
}

// showShapeFault is a refusal when a showWhen does not fit its output, as
// askShapeFault is for a read: a total needs a window and a level takes
// none, a person's number is asked of an output that has people's numbers
// and the household's of one that has the household's, and attention only
// of a number that gives a status. A showWhen never asks by day.
func showShapeFault(id string, o *home.Output, w *store.ShowWhen) error {
	in := "the showWhen of " + id
	switch {
	case o.Shape == home.GoalShapeTotal && w.Ask.Window == "":
		return kit.Invalid(in + " is a total and needs a window")
	case o.Shape == home.GoalShapeLevel && w.Ask.Window != "":
		return kit.Invalid(in + " is a level and takes no window")
	case w.Ask.PersonID != 0 && !slices.Contains(o.For, home.GoalForPeople):
		return kit.Invalid(in + " names a person, and this number is the household's")
	case w.Ask.PersonID == 0 && !slices.Contains(o.For, home.GoalForHousehold):
		return kit.Invalid(in + " names nobody, and this number is a person's")
	case w.Test == store.ShowAttention && !o.GivesStatus:
		return kit.Invalid(in + " waits for attention, and this number gives no status")
	}
	return nil
}

// toWireShowWhen is a kept showWhen as the wire sends it.
func toWireShowWhen(w *store.ShowWhen) *wire.ShowWhen {
	if w == nil {
		return nil
	}
	return &wire.ShowWhen{
		Ask: wire.OutputAsk{
			Key: w.Ask.Key, Picked: wire.GoalPicked(w.Ask.Picked), PersonID: w.Ask.PersonID, Window: w.Ask.Window,
		},
		Test: w.Test, ValueMilli: w.ValueMilli, WhileOff: w.WhileOff, ReplaceWith: w.ReplaceWith,
	}
}

// fromWireShowWhen is a sent showWhen as the store keeps it. byDay is not
// kept: checkShowWhen refuses one that asks it.
func fromWireShowWhen(w *wire.ShowWhen) *store.ShowWhen {
	if w == nil {
		return nil
	}
	var picked map[string][]string
	if len(w.Ask.Picked) > 0 {
		picked = w.Ask.Picked
	}
	return &store.ShowWhen{
		Ask:  store.ShowAsk{Key: w.Ask.Key, Picked: picked, PersonID: w.Ask.PersonID, Window: w.Ask.Window},
		Test: w.Test, ValueMilli: w.ValueMilli, WhileOff: w.WhileOff, ReplaceWith: w.ReplaceWith,
	}
}
