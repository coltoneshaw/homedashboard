package goals

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// containerTree is every container, as a tree, for one request. It is built
// from one listContainers read: the tree is at most four levels, so it is
// walked in Go and never by a recursive query.
type containerTree struct {
	byID     map[int64]containerRow
	children map[int64][]int64 // a parent's id, or 0 for the top, to its children in order
}

// newContainerTree builds the tree from every container row. A row whose
// parent is not among the rows is treated as a top container, so a tree read
// part-way through a change still walks.
func newContainerTree(rows []containerRow) containerTree {
	t := containerTree{byID: make(map[int64]containerRow, len(rows)), children: map[int64][]int64{}}
	for i := range rows {
		t.byID[rows[i].ID] = rows[i]
	}
	for i := range rows {
		parent := t.parentOf(rows[i])
		t.children[parent] = append(t.children[parent], rows[i].ID)
	}
	for _, ids := range t.children {
		slices.SortFunc(ids, func(a, b int64) int {
			return cmp.Or(cmp.Compare(t.byID[a].SortOrder, t.byID[b].SortOrder), cmp.Compare(a, b))
		})
	}
	return t
}

// parentOf is a row's parent in the tree, or 0 for the top.
func (t containerTree) parentOf(r containerRow) int64 {
	if r.ParentContainerID == nil {
		return 0
	}
	if _, ok := t.byID[*r.ParentContainerID]; !ok {
		return 0
	}
	return *r.ParentContainerID
}

// Ordered answers every container, each followed by what is under it: the
// top containers by sort_order then id, and the same at every level.
func (t containerTree) Ordered() []containerRow {
	out := make([]containerRow, 0, len(t.byID))
	var walk func(parent int64)
	walk = func(parent int64) {
		for _, id := range t.children[parent] {
			out = append(out, t.byID[id])
			walk(id)
		}
	}
	walk(0)
	return out
}

// Get answers one container.
func (t containerTree) Get(id int64) (containerRow, bool) {
	r, ok := t.byID[id]
	return r, ok
}

// Path answers the containers from the top down to id, id itself last. It
// is empty for an id the tree does not hold.
func (t containerTree) Path(id int64) []containerRow {
	var up []containerRow
	// Each step goes one level up; the bound only stops a walk over rows a
	// broken write left pointing in a circle.
	for r, ok := t.byID[id]; ok && len(up) < len(t.byID); r, ok = t.byID[t.parentOf(r)] {
		up = append(up, r)
	}
	slices.Reverse(up)
	return up
}

// Under answers id and every container below it, at any depth, in the order
// of Ordered. It is empty for an id the tree does not hold.
func (t containerTree) Under(id int64) []int64 {
	if _, ok := t.byID[id]; !ok {
		return nil
	}
	out := []int64{id}
	var walk func(parent int64)
	walk = func(parent int64) {
		for _, child := range t.children[parent] {
			out = append(out, child)
			walk(child)
		}
	}
	walk(id)
	return out
}

// PutAwayOn answers the day id was put away: its own stamp, or else the stamp
// of the nearest container above it that has one. False when neither it nor
// any container above it is put away.
func (t containerTree) PutAwayOn(id int64) (dates.Date, bool) {
	path := t.Path(id)
	for i := len(path) - 1; i >= 0; i-- {
		if !path[i].PutAwayOn.IsZero() {
			return path[i].PutAwayOn, true
		}
	}
	return dates.Date{}, false
}

// The things Goals lists for the platform's visibility rules (home.Thing):
// one for all of Goals, one per container and one per series of goals. A
// goal's thing is keyed by its series id, so a repeat or a replacement is
// seen by whoever saw the goal before it, with nothing rewritten.
const everythingThing = "goals.everything"

// containerThing is a container's thing: "goals.container.<id>".
func containerThing(id int64) string { return "goals.container." + strconv.FormatInt(id, 10) }

// goalThing is a series' thing: "goals.goal.<seriesId>".
func goalThing(seriesID int64) string { return "goals.goal." + strconv.FormatInt(seriesID, 10) }

// thingChain is what Sight.Can is handed for a goal: the goal's series, each
// container from the goal's up to the top, then goals.everything. The
// nearest rule wins, so the goal's own comes first.
func (t containerTree) thingChain(seriesID, containerID int64) []string {
	return append([]string{goalThing(seriesID)}, t.containerChain(containerID)...)
}

// containerChain is what Sight.Can is handed for a container: the container,
// each one above it, then goals.everything.
func (t containerTree) containerChain(id int64) []string {
	path := t.Path(id)
	out := make([]string, 0, len(path)+1)
	for i := len(path) - 1; i >= 0; i-- {
		out = append(out, containerThing(path[i].ID))
	}
	return append(out, everythingThing)
}
