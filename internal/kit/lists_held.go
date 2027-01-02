package kit

import (
	"context"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// A list held under a module's thing (MakeList.Under) is seen when the
// rules on its chain say yes and the holding module says yes
// (home.HeldSeer), asked live with the reader in ctx. The holder only
// narrows: it is asked about a list the chain already shows, and an answer
// it gives about a thing not asked is ignored. It fails closed: no holder,
// an error or a thing that is gone is not seen. listSees is the one test;
// view (every read and write), seen (tiles) and Today's rows use it.

// heldSeen is which of the lists' unders the reader in ctx may see, asking
// each holding module once for all of its own. An error is logged and its
// things are not seen, so one holder failing hides only its lists.
func (k ListsKit) heldSeen(ctx context.Context, lists []store.List) map[string]bool {
	byModule := map[string][]string{}
	asked := map[string]bool{}
	for i := range lists {
		under := lists[i].Under
		if under == "" || asked[under] {
			continue
		}
		asked[under] = true
		module, _, _ := strings.Cut(under, ".")
		byModule[module] = append(byModule[module], under)
	}
	seen := map[string]bool{}
	for module, unders := range byModule {
		seer := k.heldSeer(module)
		if seer == nil {
			continue
		}
		got, err := seer.SeenHeld(ctx, unders)
		if err != nil {
			Log(ctx, k.d.Log).Warn("kit: held lists", "module", module, "err", err)
			continue
		}
		for _, u := range got {
			if asked[u] {
				seen[u] = true
			}
		}
	}
	return seen
}

// heldSeer is the module's seer, or nil.
func (k ListsKit) heldSeer(module string) home.HeldSeer {
	if k.d.Src == nil {
		return nil
	}
	return k.d.Src.HeldSeers[module]
}

// listSees says whether the reader sees the list: its chain, and for a
// held list its holder's answer in held (heldSeen).
func listSees(sight Sight, l *store.List, kind *home.ListKind, held map[string]bool) bool {
	open, chain := listSight(l, kind)
	if !sight.Can(open, chain...) {
		return false
	}
	return l.Under == "" || held[l.Under]
}

// heldForParents says a write to a held list is told to the parents
// alone: the holder says so, is missing or cannot answer.
func (k ListsKit) heldForParents(ctx context.Context, l *store.List) bool {
	if l.Under == "" {
		return false
	}
	module, _, _ := strings.Cut(l.Under, ".")
	seer := k.heldSeer(module)
	if seer == nil {
		return true
	}
	parents, err := seer.HeldForParents(ctx, l.Under)
	if err != nil {
		Log(ctx, k.d.Log).Warn("kit: held list audience", "list", l.ID, "err", err)
		return true
	}
	return parents
}
