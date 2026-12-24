package httpapi

import (
	"reflect"
	"strconv"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// A board is sent to each reader with only the tiles they may see
// (docs/visibility.md, "Tiles"). The stored arrangement is never cut: what
// a reader was not sent, their write keeps.

// notHere is the one sentence for a tile a reader may not put on a board,
// whether no module has that widget or it is one they may not see, so the
// answer tells them nothing about which.
const notHere = "a tile on this board is not one you can add"

// boardView is a stored board as one reader sees it: the tiles of widgets
// they may not see left out, the others where they were, and a tile set to
// give way to a tile left out closing up instead. arranged is false when
// every stored tile was left out: the reader is then sent no arrangement
// and draws the board's starting layout, which is how a board a person put
// back, keeping a parent's tiles they could not see, reads to them.
func boardView(b store.Board, sees func(widget string) bool) (view store.Board, arranged bool) {
	hidden := hiddenIDs(b.Items, sees)
	if len(hidden) == 0 {
		return b, true
	}
	view = b
	view.Items = make([]store.BoardItem, 0, len(b.Items)-len(hidden))
	for _, it := range b.Items {
		if hidden[it.ID] {
			continue
		}
		it.Schedule = closedUp(it.Schedule, hidden)
		view.Items = append(view.Items, it)
	}
	return view, len(view.Items) > 0
}

// hiddenIDs is the ids of the tiles whose widget the reader may not see.
func hiddenIDs(items []store.BoardItem, sees func(widget string) bool) map[string]bool {
	hidden := map[string]bool{}
	for _, it := range items {
		if !sees(it.Widget) {
			hidden[it.ID] = true
		}
	}
	return hidden
}

// closedUp is a tile's schedule with its replacement taken away when that
// is one of gone: while off, the tile closes up. Any other schedule is
// returned as it is.
func closedUp(s *store.Schedule, gone map[string]bool) *store.Schedule {
	if s == nil || s.WhileOff != store.WhileOffReplace || !gone[s.ReplaceWith] {
		return s
	}
	return &store.Schedule{Hours: s.Hours, WhileOff: store.WhileOffCloseUp}
}

// mergeHidden is the arrangement a reader's write keeps: the tiles they
// sent, in their order, with every stored tile they were not sent put back
// at the place it had, byte for byte. Three things keep a write from
// telling a reader anything or losing a parent's work:
//
//   - A sent tile whose id is a hidden tile's is given a fresh id (and any
//     sent tile that gives way to it follows), never refused.
//   - A sent tile that comes back with the schedule it was sent keeps the
//     schedule it had, so one that gives way to a hidden tile still does.
//   - A hidden tile that gave way to a tile the reader took off closes up
//     instead, since the store refuses a replacement that is not there.
//
// stored nil is a board nobody had arranged: the sent tiles alone.
func mergeHidden(stored *store.Board, sent []store.BoardItem, sees func(widget string) bool) []store.BoardItem {
	if stored == nil {
		return sent
	}
	hidden := hiddenIDs(stored.Items, sees)
	if len(hidden) == 0 {
		return sent
	}
	shown := map[string]store.BoardItem{}
	for _, it := range stored.Items {
		if !hidden[it.ID] {
			shown[it.ID] = it
		}
	}
	taken := map[string]bool{}
	for _, it := range stored.Items {
		taken[it.ID] = true
	}
	for _, it := range sent {
		taken[it.ID] = true
	}
	renamed := map[string]string{}
	out := make([]store.BoardItem, 0, len(sent)+len(hidden))
	for _, it := range sent {
		if hidden[it.ID] {
			fresh := freshID(it.ID, taken)
			taken[fresh] = true
			renamed[it.ID] = fresh
			it.ID = fresh
		}
		out = append(out, it)
	}
	for i := range out {
		it := &out[i]
		if was, ok := shown[it.ID]; ok && reflect.DeepEqual(it.Schedule, closedUp(was.Schedule, hidden)) {
			it.Schedule = was.Schedule
			continue
		}
		if s := it.Schedule; s != nil && renamed[s.ReplaceWith] != "" {
			it.Schedule = &store.Schedule{Hours: s.Hours, WhileOff: s.WhileOff, ReplaceWith: renamed[s.ReplaceWith]}
		}
	}
	// What stays after the write, for a hidden tile's replacement.
	stays := map[string]bool{}
	for _, it := range out {
		stays[it.ID] = true
	}
	for id := range hidden {
		stays[id] = true
	}
	gone := map[string]bool{}
	for _, it := range stored.Items {
		if it.Schedule != nil && it.Schedule.ReplaceWith != "" && !stays[it.Schedule.ReplaceWith] {
			gone[it.Schedule.ReplaceWith] = true
		}
	}
	// Each hidden tile goes back at its stored place, in stored order, so
	// the hidden tiles keep their order among themselves.
	for at, it := range stored.Items {
		if !hidden[it.ID] {
			continue
		}
		it.Schedule = closedUp(it.Schedule, gone)
		at = min(at, len(out))
		out = append(out[:at], append([]store.BoardItem{it}, out[at:]...)...)
	}
	return out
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
		}
		if !taken[base+suffix] {
			return base + suffix
		}
	}
}

// keptForDelete is what a reader's "put it back to how it starts" keeps:
// nothing (the board is forgotten) when they were sent every tile, and
// otherwise the tiles they were not sent, alone, which reads to them as no
// arrangement and to a parent as just those tiles.
func keptForDelete(stored store.Board, sees func(widget string) bool) *store.Board {
	hidden := hiddenIDs(stored.Items, sees)
	if len(hidden) == 0 {
		return nil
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
			kept.Items = append(kept.Items, it)
		}
	}
	return kept
}

// seesWidgets is the widget test for one reader's sight.
func (s *Server) seesWidgets(sight kit.Sight) func(widget string) bool {
	return func(widget string) bool { return s.mods.SeesWidget(sight, widget) }
}
