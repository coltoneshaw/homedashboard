package httpapi

import (
	"cmp"
	"context"
	"reflect"
	"strconv"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// A board is sent to each reader with only the tiles they may see
// (docs/visibility.md, "Tiles"). The stored arrangement is never cut: what
// a reader was not sent, their write keeps.

// notHere is the one sentence for a tile a reader may not put on a board,
// whether no module has that widget or it is one they may not see, so the
// answer tells them nothing about which.
const notHere = "a tile on this board is not one you can add"

// boardView is a stored board as one reader sees it: the tiles hides
// leaves out cut, the others where they were. A tile set to give way to a
// tile left out is sent as if that tile were never there: with no schedule
// at all, exactly as a tile that never had one, and with a showWhen that
// closes up, since a showWhen cannot be saved naming a tile that is not
// there. arranged is false when the reader is sent no tile, for every
// reader, a parent included: whether nobody saved the board, it was saved
// with no tiles, or it holds only tiles left out for them, it reads as a
// board nobody arranged and the screen draws its starting layout. So a
// board arranged to nothing and one a person put back read the same, with
// hidden tiles or without.
func boardView(b store.Board, hides func(store.BoardItem) bool) (view store.Board, arranged bool) {
	hidden := hiddenIDs(b.Items, hides)
	if len(hidden) == 0 {
		return b, len(b.Items) > 0
	}
	view = b
	view.Items = make([]store.BoardItem, 0, len(b.Items)-len(hidden))
	for _, it := range b.Items {
		if hidden[it.ID] {
			continue
		}
		if givesWayTo(it.Schedule, hidden) {
			it.Schedule = nil
		}
		it.ShowWhen = showClosedUp(it.ShowWhen, hidden)
		view.Items = append(view.Items, it)
	}
	return view, len(view.Items) > 0
}

// hiddenIDs is the ids of the tiles hides leaves out.
func hiddenIDs(items []store.BoardItem, hides func(store.BoardItem) bool) map[string]bool {
	hidden := map[string]bool{}
	for _, it := range items {
		if hides(it) {
			hidden[it.ID] = true
		}
	}
	return hidden
}

// givesWayTo says whether a schedule replaces its tile with one of ids.
func givesWayTo(s *store.Schedule, ids map[string]bool) bool {
	return s != nil && s.WhileOff == store.WhileOffReplace && ids[s.ReplaceWith]
}

// showGivesWayTo says whether a showWhen replaces its tile with one of ids.
func showGivesWayTo(w *store.ShowWhen, ids map[string]bool) bool {
	return w != nil && w.WhileOff == store.WhileOffReplace && ids[w.ReplaceWith]
}

// closedUp is a tile's schedule with its replacement taken away when that
// is one of gone: while off, the tile closes up. Any other schedule is
// returned as it is.
func closedUp(s *store.Schedule, gone map[string]bool) *store.Schedule {
	if !givesWayTo(s, gone) {
		return s
	}
	return &store.Schedule{Hours: s.Hours, WhileOff: store.WhileOffCloseUp}
}

// showClosedUp is closedUp for a showWhen.
func showClosedUp(w *store.ShowWhen, gone map[string]bool) *store.ShowWhen {
	if !showGivesWayTo(w, gone) {
		return w
	}
	c := *w
	c.WhileOff, c.ReplaceWith = store.WhileOffCloseUp, ""
	return &c
}

// renamedTo is a schedule with its replacement renamed by names, or itself
// when names does not touch it.
func renamedTo(s *store.Schedule, names map[string]string) *store.Schedule {
	if s == nil || names[s.ReplaceWith] == "" {
		return s
	}
	return &store.Schedule{Hours: s.Hours, WhileOff: s.WhileOff, ReplaceWith: names[s.ReplaceWith]}
}

// showRenamedTo is renamedTo for a showWhen.
func showRenamedTo(w *store.ShowWhen, names map[string]string) *store.ShowWhen {
	if w == nil || names[w.ReplaceWith] == "" {
		return w
	}
	c := *w
	c.ReplaceWith = names[w.ReplaceWith]
	return &c
}

// mergeHidden is the arrangement a reader's write keeps: the tiles they
// sent, exactly as they sent them and in their order, with every stored
// tile they were not sent put back at the place it had. Nothing the writer
// can see afterwards depends on what was hidden:
//
//   - A sent tile whose id is a hidden tile's keeps its id; the hidden tile
//     takes a fresh one (and a hidden tile, or a restored schedule or
//     showWhen, that gave way to it follows). Only a parent sees the hidden
//     tile, so only a parent can see the change.
//   - A sent tile that comes back as it was sent, with no schedule where
//     its stored one gave way to a hidden tile, keeps the schedule it had;
//     with the closed up showWhen it was sent where its stored one gave way
//     to a hidden tile, keeps the showWhen it had.
//   - A hidden tile that gave way to a tile the reader took off closes up
//     instead, since the store refuses a replacement that is not there.
//
// Otherwise each hidden tile comes back byte for byte. stored nil is a
// board nobody had arranged: the sent tiles alone.
func mergeHidden(stored *store.Board, sent []store.BoardItem, hides func(store.BoardItem) bool) []store.BoardItem {
	if stored == nil {
		return sent
	}
	hidden := hiddenIDs(stored.Items, hides)
	if len(hidden) == 0 {
		return sent
	}
	taken := map[string]bool{}
	for _, it := range stored.Items {
		taken[it.ID] = true
	}
	sentIDs := map[string]bool{}
	for _, it := range sent {
		taken[it.ID] = true
		sentIDs[it.ID] = true
	}
	// A hidden tile whose id the writer sent moves aside.
	renamed := map[string]string{}
	for _, it := range stored.Items {
		if hidden[it.ID] && sentIDs[it.ID] {
			fresh := freshID(it.ID, taken)
			taken[fresh] = true
			renamed[it.ID] = fresh
		}
	}
	shown := map[string]store.BoardItem{}
	for _, it := range stored.Items {
		if !hidden[it.ID] {
			shown[it.ID] = it
		}
	}
	out := make([]store.BoardItem, 0, len(sent)+len(hidden))
	for _, it := range sent {
		if was, ok := shown[it.ID]; ok {
			if it.Schedule == nil && givesWayTo(was.Schedule, hidden) {
				it.Schedule = renamedTo(was.Schedule, renamed)
			}
			if showGivesWayTo(was.ShowWhen, hidden) && reflect.DeepEqual(it.ShowWhen, showClosedUp(was.ShowWhen, hidden)) {
				it.ShowWhen = showRenamedTo(was.ShowWhen, renamed)
			}
		}
		out = append(out, it)
	}
	// What stays after the write, for a hidden tile's replacement.
	stays := map[string]bool{}
	for _, it := range out {
		stays[it.ID] = true
	}
	for id := range hidden {
		stays[cmp.Or(renamed[id], id)] = true
	}
	// Each hidden tile goes back at its stored place, in stored order, so
	// the hidden tiles keep their order among themselves.
	for at, it := range stored.Items {
		if !hidden[it.ID] {
			continue
		}
		it.ID = cmp.Or(renamed[it.ID], it.ID)
		if s := it.Schedule; s != nil {
			switch keptStandIn(s.ReplaceWith, hidden, renamed, stays) {
			case standInRenamed:
				it.Schedule = renamedTo(s, renamed)
			case standInGone:
				it.Schedule = closedUp(s, map[string]bool{s.ReplaceWith: true})
			}
		}
		if w := it.ShowWhen; w != nil {
			switch keptStandIn(w.ReplaceWith, hidden, renamed, stays) {
			case standInRenamed:
				it.ShowWhen = showRenamedTo(w, renamed)
			case standInGone:
				it.ShowWhen = showClosedUp(w, map[string]bool{w.ReplaceWith: true})
			}
		}
		at = min(at, len(out))
		out = append(out[:at], append([]store.BoardItem{it}, out[at:]...)...)
	}
	return out
}

// What becomes of the tile a hidden tile gives way to, when a write keeps
// the hidden tile.
const (
	standInKept = iota
	standInRenamed
	standInGone
)

// keptStandIn is what becomes of replaceWith, a hidden tile's stand-in:
// kept when there is none, it is another hidden tile still under its own
// id, or it stays; renamed when it moved aside; gone when the writer took
// it off.
func keptStandIn(replaceWith string, hidden map[string]bool, renamed map[string]string, stays map[string]bool) int {
	switch {
	case replaceWith == "":
		return standInKept
	case renamed[replaceWith] != "":
		return standInRenamed
	case hidden[replaceWith], stays[replaceWith]:
		return standInKept
	}
	return standInGone
}

// freshID is id with the smallest number after it that no tile has, short
// enough for a tile's id.
func freshID(id string, taken map[string]bool) string {
	const most = 120
	for n := 2; ; n++ {
		suffix := "-" + strconv.Itoa(n)
		base := id
		if len(base)+len(suffix) > most {
			base = base[:most-len(suffix)]
			// Never cut a character in two: the id must stay valid UTF-8.
			for !utf8.ValidString(base) {
				base = base[:len(base)-1]
			}
		}
		if !taken[base+suffix] {
			return base + suffix
		}
	}
}

// keptForDelete is what a "put it back to how it starts" keeps: nothing
// (the board is forgotten) when the writer was sent every tile, and
// otherwise the tiles they were not sent, alone, which read to them as no
// arrangement and to a parent as just those tiles. A board that already
// reads to a writer who is not a parent as no arrangement is
// store.ErrNotFound, as one nobody saved is, and nothing is written, so
// they cannot tell whether it holds tiles they may not see. A parent's put
// back always forgets the board.
func keptForDelete(stored store.Board, hides func(store.BoardItem) bool, parent bool) (*store.Board, error) {
	if parent {
		return nil, nil
	}
	if _, arranged := boardView(stored, hides); !arranged {
		return nil, store.ErrNotFound
	}
	hidden := hiddenIDs(stored.Items, hides)
	if len(hidden) == 0 {
		return nil, nil
	}
	gone := map[string]bool{}
	for _, it := range stored.Items {
		if !hidden[it.ID] {
			gone[it.ID] = true
		}
	}
	kept := &store.Board{Items: make([]store.BoardItem, 0, len(hidden))}
	for _, it := range stored.Items {
		if hidden[it.ID] {
			it.Schedule = closedUp(it.Schedule, gone)
			it.ShowWhen = showClosedUp(it.ShowWhen, gone)
			kept.Items = append(kept.Items, it)
		}
	}
	return kept, nil
}

// seesWidgets is the widget test for one reader's sight. A parent is sent
// every tile the sight allows, those of a module that is off too, so they
// can arrange it before it is switched on; anyone else is not sent a tile
// of a module that is off, as they are not sent its pages. switches are the
// module switches it read, nil for a parent, for the rest of the request.
func (s *Server) seesWidgets(ctx context.Context, sight kit.Sight) (sees func(widget string) bool, switches map[string]bool, err error) {
	if sight.Parent() {
		return func(widget string) bool { return s.mods.SeesWidget(sight, widget) }, nil, nil
	}
	switches, err = home.Switches(ctx, s.mods.Deps())
	if err != nil {
		return nil, nil, err
	}
	return func(widget string) bool {
		if m, ok := s.mods.ModuleOf(widget); ok && !moduleOn(m, switches) {
			return false
		}
		return s.mods.SeesWidget(sight, widget)
	}, switches, nil
}

// moduleOn is whether a module is switched on, given the switches a parent
// has set: a core module always is, and one never switched is on.
func moduleOn(m modules.Module, switches map[string]bool) bool {
	on, switched := switches[m.ID]
	return m.Core || !switched || on
}
