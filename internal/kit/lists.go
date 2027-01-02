package kit

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The events a list's writes tell, on the topic lists, the list's own
// topic (ListTopic) and the module of its kind.
const (
	ListItemAdded     = "lists.item.added"
	ListItemChanged   = "lists.item.changed"
	ListItemTicked    = "lists.item.ticked"
	ListItemUnticked  = "lists.item.unticked"
	ListItemRemoved   = "lists.item.removed"
	ListCleared       = "lists.cleared"
	ListMade          = "lists.made"
	ListChanged       = "lists.changed"
	ListPutAway       = "lists.put_away"
	listsEverything   = "lists.everything"
	maxListAmount     = 1_000_000 * quantity.Scale
	listFullSentence  = "The list is full."
	listAlreadyOnList = "That is already on the list."
	listModuleManaged = "This list is kept by its module."
	listOneOpen       = "There is one open list of this kind already."
	listMergesNoPrice = "A list that adds up amounts has no price."
)

// MaxListPriceCents is the highest price a list row may carry, in whole
// cents: 999,999.99. The schema holds the same.
const MaxListPriceCents = 99_999_999

// ListsModule is the topic every list write tells and the module the
// Visibility page files lists under.
const ListsModule = home.PlatformListModule

// ListThing is the thing a list is kept under in Visibility.
func ListThing(id int64) string { return "lists." + strconv.FormatInt(id, 10) }

// ListTopic is the topic a list's own writes tell, beside lists.
func ListTopic(id int64) string { return ListThing(id) }

// ListsEverything is the thing every list is in.
func ListsEverything() string { return listsEverything }

// listSight is listChain, or the thing's chain, open, for a list under one
// (UnderChain): the one place a list's chain is chosen.
func listSight(l *store.List, kind *home.ListKind) (open bool, chain []string) {
	if l.Under != "" {
		return true, UnderChain(l.Under)
	}
	return kind.Open, listChain(l.ID)
}

// listChain is what Sight.Can is asked about a list: closed, in
// lists.everything, as a made board is closed at the top of its module.
func listChain(id int64) []string { return []string{ListThing(id), listsEverything} }

// ListsKit is the one way any module, and the platform's routes, read and
// write a list (docs/lists.md). Every rule of who may is in it, so a module
// asks it and writes none of its own. Get one with Lists.
type ListsKit struct{ d home.Deps }

// Lists is the kit over the platform's lists.
func Lists(d home.Deps) ListsKit { return ListsKit{d: d} }

// ListView is a list as one reader sees it.
type ListView struct {
	store.List
	// Kind is the list's kind.
	Kind home.ListKind
	// CanAdd says whether the reader may add a row.
	CanAdd bool
	// CanEdit says whether the reader may change it or put it away: a
	// parent, and never on a list its module manages.
	CanEdit bool
	// ForEveryone says the rule that decides who sees it gives it to
	// everyone. It is read only when CanEdit, and false otherwise.
	ForEveryone bool
	// Left is how many open rows it has.
	Left int
	// Totals is what its rows cost, only for a list that uses price, and
	// only from Get, Items and ByKind.
	Totals *store.ListTotals
}

// Fields are the fields the list's rows carry, in the order a screen shows
// them.
func (v *ListView) Fields() []home.ListField { return listFields(&v.List) }

// Uses says whether the list's rows carry a field.
func (v *ListView) Uses(f home.ListField) bool { return listUses(&v.List, f) }

func listFields(l *store.List) []home.ListField {
	out := make([]home.ListField, 0, len(home.ListFields))
	for _, f := range home.ListFields {
		if listUses(l, f) {
			out = append(out, f)
		}
	}
	return out
}

func listUses(l *store.List, f home.ListField) bool {
	switch f {
	case home.ListNote:
		return l.UsesNote
	case home.ListAmount:
		return l.UsesAmount
	case home.ListLabel:
		return l.UsesLabel
	case home.ListDay:
		return l.UsesDay
	case home.ListPerson:
		return l.UsesPerson
	case home.ListPrice:
		return l.UsesPrice
	}
	return false
}

// MakeList is a new list.
type MakeList struct {
	Name string
	// Kind is a kind's key: one of the platform's or one a module that is
	// on declared.
	Kind string
	// PersonID is whose list it is, 0 for the family's.
	PersonID int64
	// WhoAdds is store.ListAddAnyone, ListAddSignedIn or ListAddParents.
	WhoAdds string
	// Fields are the fields its rows carry, each one its kind allows.
	Fields []home.ListField
	// Ticks says its rows are ticked off; only when the kind ticks.
	Ticks bool
	// IsOnPlus says the dock's plus offers to add to it.
	IsOnPlus bool
	// HasPage says it has a page of its own in the dock.
	HasPage   bool
	SortOrder int
	// Audience is who sees it. The zero value is the parents alone.
	Audience Audience
	// Rows are its first rows, added in the same transaction as the list,
	// each as Add would: the same checks, merge and cap.
	Rows []ListRow
	// Under is a thing of the kind's module the list sits under
	// ("projects.7"), only for a ModuleManaged kind: who sees the list is
	// then who sees that thing (UnderChain), Audience is unused, and the list
	// has no rule of its own and no entry in Visibility.
	Under string
}

// Make keeps a new list and who sees it in one transaction: a parent's. A
// bad name, kind, field or person is a 422.
func (k ListsKit) Make(ctx context.Context, m *MakeList) (store.List, error) {
	if !auth.From(ctx).Parent() {
		return store.List{}, NeedsParent()
	}
	return k.make(ctx, m, true)
}

// MakeAtStart is Make for a module that keeps a list of its own, called from
// its seed or its start and never from a handler: it refuses a context that
// belongs to a request (the server gives every request an id) or carries
// anyone signed in, so no route can reach it.
func (k ListsKit) MakeAtStart(ctx context.Context, m *MakeList) (store.List, error) {
	if err := atStart(ctx, "MakeAtStart"); err != nil {
		return store.List{}, err
	}
	return k.make(ctx, m, false)
}

// make makes the list and tells the parents. In a request (own) a
// ModuleManaged kind is its module's alone, as in MakeTx.
func (k ListsKit) make(ctx context.Context, m *MakeList, own bool) (store.List, error) {
	row, kind, a, err := k.prepare(ctx, m)
	if err != nil {
		return store.List{}, err
	}
	if own {
		if err := ownKind(ctx, "make list", &kind); err != nil {
			return store.List{}, err
		}
	}
	var made store.List
	err = k.d.DB.InTx(ctx, func(tx store.Tx) error {
		made, err = k.makeIn(ctx, tx, &row, &kind, a, m.Rows)
		return err
	})
	if err != nil {
		return store.List{}, err
	}
	k.tell(ctx, ListMade, &made, &kind)
	k.d.Bus.Publish(ctx, events.Event{Type: ListMade, Topics: []string{"visibility"}, Parents: true})
	return made, nil
}

// MakeTx is Make inside the calling module's own transaction, so a module
// keeps a list beside a row of its own (a project and its list) or neither.
// It is a parent's. A list of a kind that is ModuleManaged is made only in a
// write of the kind's own module, which the platform stamps on the request
// (as Show reads it) and no argument names: from another module, the
// platform's /lists routes or outside a write it is ErrNotYours. It
// publishes nothing: what the write tells is its operation's Tells, with
// ListsTopic beside the module's own topic.
func (k ListsKit) MakeTx(ctx context.Context, tx store.Tx, m *MakeList) (store.List, error) {
	if !auth.From(ctx).Parent() {
		return store.List{}, NeedsParent()
	}
	row, kind, a, err := k.prepare(ctx, m)
	if err != nil {
		return store.List{}, err
	}
	if err := ownKind(ctx, "make list", &kind); err != nil {
		return store.List{}, err
	}
	return k.makeIn(ctx, tx, &row, &kind, a, m.Rows)
}

// prepare checks a new list and gives its row, its kind and who sees it.
func (k ListsKit) prepare(ctx context.Context, m *MakeList) (store.List, home.ListKind, Audience, error) {
	name := PlainText(m.Name)
	if n := len([]rune(name)); n < 1 || n > 60 {
		return store.List{}, home.ListKind{}, Audience{}, Invalid("The name must be 1 to 60 characters.")
	}
	kind, ok, err := k.kind(ctx, m.Kind)
	if err != nil {
		return store.List{}, home.ListKind{}, Audience{}, err
	}
	if !ok {
		return store.List{}, home.ListKind{}, Audience{}, Invalid("There is no such kind of list.")
	}
	switch m.WhoAdds {
	case store.ListAddAnyone, store.ListAddSignedIn, store.ListAddParents:
	default:
		return store.List{}, home.ListKind{}, Audience{}, Invalid("Who adds must be anyone, signed_in or parents.")
	}
	if m.Ticks && !kind.Ticks {
		return store.List{}, home.ListKind{}, Audience{}, Invalid("This kind of list does not tick.")
	}
	if m.Under != "" && !kind.ModuleManaged {
		return store.List{}, home.ListKind{}, Audience{}, fmt.Errorf("kit: make list %s: under a thing: %w", kind.Key, ErrNotYours)
	}
	if err := underOwn("make list", m.Under, kind.Module); err != nil {
		return store.List{}, home.ListKind{}, Audience{}, err
	}
	row := store.List{Name: name, Kind: kind.Key, PersonID: m.PersonID, WhoAdds: m.WhoAdds, Ticks: m.Ticks, IsOnPlus: m.IsOnPlus, HasPage: m.HasPage, SortOrder: m.SortOrder, IsSingle: kind.Single, Under: m.Under}
	for _, f := range m.Fields {
		if !kind.Allows(f) {
			return store.List{}, home.ListKind{}, Audience{}, Invalid(fmt.Sprintf("A %s list has no %s.", strings.ToLower(kind.Label), f))
		}
		switch f {
		case home.ListNote:
			row.UsesNote = true
		case home.ListAmount:
			row.UsesAmount = true
		case home.ListLabel:
			row.UsesLabel = true
		case home.ListDay:
			row.UsesDay = true
		case home.ListPerson:
			row.UsesPerson = true
		case home.ListPrice:
			row.UsesPrice = true
		}
	}
	if merges(&kind, &row) && row.UsesPrice {
		return store.List{}, home.ListKind{}, Audience{}, Invalid(listMergesNoPrice)
	}
	if by, ok := Actor(ctx); ok {
		row.MadeBy = by
	}
	a := m.Audience
	if a.audience == "" {
		a = ParentsOnly()
	}
	return row, kind, a, nil
}

// makeIn keeps a checked list, the rule on it and its first rows in tx.
func (k ListsKit) makeIn(ctx context.Context, tx store.Tx, row *store.List, kind *home.ListKind, a Audience, rows []ListRow) (store.List, error) {
	made, err := store.ListCreateTx(ctx, tx, row)
	if errors.Is(err, store.ErrReferenced) {
		return store.List{}, Invalid("That person is not in the family.")
	}
	if errors.Is(err, store.ErrConflict) {
		return store.List{}, Refuse(listOneOpen)
	}
	if err != nil {
		return store.List{}, fmt.Errorf("kit: make list: %w", err)
	}
	// A list is closed as made, as a made board is, and the rule on it is
	// what the parent chose: written on the new thing itself, so nothing
	// lists.everything says later changes who sees it. A list under a thing
	// has none: the thing's chain decides.
	if made.Under == "" {
		err = store.VisibilityShowTx(ctx, tx, store.VisibilityRule{
			Thing: ListThing(made.ID), Audience: a.audience, PersonIDs: a.people, Locked: a.locked,
		})
	}
	if errors.Is(err, store.ErrReferenced) {
		return store.List{}, Invalid("One of those people is not in the family.")
	}
	if err != nil {
		return store.List{}, fmt.Errorf("kit: make list: %w", err)
	}
	for i := range rows {
		it, err := cleaned(&made, &rows[i])
		if err != nil {
			return store.List{}, err
		}
		if err := ActFor(ctx, it.PersonID); err != nil {
			return store.List{}, err
		}
		it.Merges = merges(kind, &made)
		if by, ok := Actor(ctx); ok {
			it.AddedBy = by
		}
		if _, err := k.put(ctx, tx, kind, &it); err != nil {
			return store.List{}, k.sentence(err)
		}
	}
	AddFact(ctx, Fact{Label: "list", Value: ListThing(made.ID) + " to " + a.String()})
	return made, nil
}

// kind is a kind by key, when it is the platform's or its module is on.
func (k ListsKit) kind(ctx context.Context, key string) (home.ListKind, bool, error) {
	for i := range home.PlatformListKinds {
		if home.PlatformListKinds[i].Key == key {
			return home.PlatformListKinds[i], true, nil
		}
	}
	if k.d.Src == nil {
		return home.ListKind{}, false, nil
	}
	for i := range k.d.Src.ListKinds {
		kind := k.d.Src.ListKinds[i]
		if kind.Key != key {
			continue
		}
		if k.d.Src.ModuleOn == nil {
			return kind, true, nil
		}
		on, err := k.d.Src.ModuleOn(ctx, kind.Module)
		if err != nil {
			return home.ListKind{}, false, fmt.Errorf("kit: %s switch: %w", kind.Key, err)
		}
		if !on {
			return home.ListKind{}, false, nil
		}
		return kind, true, nil
	}
	return home.ListKind{}, false, nil
}

// errNoList is a list that is not there for the reader: missing, archived,
// of a kind that is off, or one they may not see. All answer alike.
var errNoList = fmt.Errorf("kit: list: %w", store.ErrNotFound)

// view is a list as the reader sees it, or errNoList.
func (k ListsKit) view(ctx context.Context, sight Sight, held map[string]bool, l *store.List, left int) (ListView, error) {
	if l.ArchivedAt != nil {
		return ListView{}, errNoList
	}
	kind, ok, err := k.kind(ctx, l.Kind)
	if err != nil {
		return ListView{}, err
	}
	if !ok {
		return ListView{}, errNoList
	}
	if !listSees(sight, l, &kind, held) {
		return ListView{}, errNoList
	}
	return ListView{List: *l, Kind: kind, CanAdd: mayAdd(ctx, l) == nil, CanEdit: auth.From(ctx).Parent() && !kind.ModuleManaged, Left: left}, nil
}

// get reads one list for the reader.
func (k ListsKit) get(ctx context.Context, id int64) (ListView, error) {
	l, err := store.ListGet(ctx, k.d.DB, id)
	if errors.Is(err, store.ErrNotFound) {
		return ListView{}, errNoList
	}
	if err != nil {
		return ListView{}, fmt.Errorf("kit: list %d: %w", id, err)
	}
	sight, err := Sees(ctx, k.d.DB)
	if err != nil {
		return ListView{}, err
	}
	left, err := store.ListOpenCount(ctx, k.d.DB, id)
	if err != nil {
		return ListView{}, fmt.Errorf("kit: list %d: %w", id, err)
	}
	v, err := k.view(ctx, sight, k.heldSeen(ctx, []store.List{l}), &l, left)
	if err != nil || !v.CanEdit {
		return v, err
	}
	views := []ListView{v}
	if err := k.readForEveryone(ctx, views); err != nil {
		return ListView{}, err
	}
	return views[0], nil
}

// Get is one list as the reader sees it: store.ErrNotFound when it is not
// there, archived, of a kind that is off or not theirs to see.
func (k ListsKit) Get(ctx context.Context, id int64) (ListView, error) {
	v, err := k.get(ctx, id)
	if err != nil {
		return ListView{}, err
	}
	views := []ListView{v}
	if err := k.totals(ctx, views); err != nil {
		return ListView{}, err
	}
	return views[0], nil
}

// totals fills Totals on the views of lists that use price, in one query,
// over the rows each shows: the open ones and those ticked within its kind's
// TidyAfterDays.
func (k ListsKit) totals(ctx context.Context, views []ListView) error {
	ids := make([]int64, 0, len(views))
	since := make([]time.Time, 0, len(views))
	for i := range views {
		if views[i].UsesPrice {
			ids = append(ids, views[i].ID)
			since = append(since, k.shownSince(&views[i].Kind))
		}
	}
	if len(ids) == 0 {
		return nil
	}
	got, err := store.ListsTotals(ctx, k.d.DB, ids, since)
	if err != nil {
		return fmt.Errorf("kit: list totals: %w", err)
	}
	for i := range views {
		if views[i].UsesPrice {
			t := got[views[i].ID]
			views[i].Totals = &t
		}
	}
	return nil
}

// shownSince is when the oldest ticked row a list of the kind shows was
// ticked: the zero time when the kind keeps them until a parent clears them.
func (k ListsKit) shownSince(kind *home.ListKind) time.Time {
	if kind.TidyAfterDays == 0 {
		return time.Time{}
	}
	return k.d.DB.Now().AddDate(0, 0, -kind.TidyAfterDays)
}

// ByKind is the lists of a kind, or of every kind (""), the reader may see,
// in their order. Archived lists are never in it, nor a list of a kind that
// stays held (home.ListKind.StaysHeld).
func (k ListsKit) ByKind(ctx context.Context, kind string) ([]ListView, error) {
	all, err := store.ListsOpen(ctx, k.d.DB, kind)
	if err != nil {
		return nil, fmt.Errorf("kit: lists: %w", err)
	}
	counts, err := store.ListsOpenCounts(ctx, k.d.DB)
	if err != nil {
		return nil, fmt.Errorf("kit: lists: %w", err)
	}
	sight, err := Sees(ctx, k.d.DB)
	if err != nil {
		return nil, err
	}
	held := k.heldSeen(ctx, all)
	out := make([]ListView, 0, len(all))
	for i := range all {
		v, err := k.view(ctx, sight, held, &all[i], counts[all[i].ID])
		if errors.Is(err, store.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if v.Kind.StaysHeld {
			continue
		}
		out = append(out, v)
	}
	if auth.From(ctx).Parent() {
		if err := k.readForEveryone(ctx, out); err != nil {
			return nil, err
		}
	}
	if err := k.totals(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// readForEveryone fills ForEveryone on the views a parent may edit, from
// one read of the rules.
func (k ListsKit) readForEveryone(ctx context.Context, views []ListView) error {
	things := make([]string, 0, 1+2*len(views))
	things = append(things, listsEverything)
	for i := range views {
		_, chain := listSight(&views[i].List, &views[i].Kind)
		things = append(things, chain...)
	}
	held, err := store.VisibilityRulesOf(ctx, k.d.DB, things)
	if err != nil {
		return fmt.Errorf("kit: lists audience: %w", err)
	}
	rules := rulesByThing(held)
	for i := range views {
		if views[i].CanEdit {
			open, chain := listSight(&views[i].List, &views[i].Kind)
			views[i].ForEveryone = Resolve(rules, open, chain...).Audience == store.AudienceEveryone
		}
	}
	return nil
}

// rulesByThing is rules keyed by their thing, as Resolve reads them.
func rulesByThing(held []store.VisibilityRule) map[string]store.VisibilityRule {
	rules := make(map[string]store.VisibilityRule, len(held))
	for _, r := range held {
		rules[r.Thing] = r
	}
	return rules
}

// merges says whether a new row of the list merges: its kind allows it and
// the list uses amount.
func merges(kind *home.ListKind, l *store.List) bool { return kind.Merges && l.UsesAmount }

// Items is a list and its rows: open ones in the order they were added,
// then those ticked within the kind's TidyAfterDays, newest first.
func (k ListsKit) Items(ctx context.Context, id int64) (ListView, []store.ListItem, error) {
	v, err := k.Get(ctx, id)
	if err != nil {
		return ListView{}, nil, err
	}
	items, err := store.ListItems(ctx, k.d.DB, id, k.shownSince(&v.Kind))
	if err != nil {
		return ListView{}, nil, fmt.Errorf("kit: list %d items: %w", id, err)
	}
	return v, items, nil
}

// CanTick says whether the reader may tick or untick a row of a list that
// ticks (mayTick).
func CanTick(ctx context.Context, l *store.List, it *store.ListItem) bool {
	return l.Ticks && mayTick(ctx, l, it) == nil
}

// CanRemove says whether the reader may change or remove a row: a parent,
// or the one who added it while it is open.
func CanRemove(ctx context.Context, it *store.ListItem) bool {
	if auth.From(ctx).Parent() {
		return true
	}
	by, ok := Actor(ctx)
	return ok && it.AddedBy != 0 && by == it.AddedBy && it.TickedAt == nil
}

// mayAdd is nil when the reader may add to the list.
func mayAdd(ctx context.Context, l *store.List) error {
	switch l.WhoAdds {
	case store.ListAddParents:
		if !auth.From(ctx).Parent() {
			return NeedsParent()
		}
	case store.ListAddSignedIn:
		if _, ok := Actor(ctx); !ok {
			return Refuse(tapYourFace)
		}
	}
	return ActFor(ctx, l.PersonID)
}

// mayTick is nil when the reader may tick or untick the row: whoever may add
// to the list, and on a row given to someone, that person or a parent. So a
// bare wall ticks only where it may add, and a kid may tick a sibling's row
// on a list they may add to, on the list and from Today; a list only parents
// add to holds each kid to their own. The one place the rule lives, for the
// list and for Today alike: the owner's answers q1125 and q1141.
func mayTick(ctx context.Context, l *store.List, it *store.ListItem) error {
	err := mayAdd(ctx, l)
	if err == nil || it.PersonID == 0 {
		return err
	}
	if _, ok := Actor(ctx); !ok {
		return err
	}
	if ActFor(ctx, it.PersonID) == nil {
		return nil
	}
	return err
}

// ListRow is what a row says, for Add and Change. Fields the list does not
// use must be empty.
type ListRow struct {
	Name, Note string
	// Amount is a number with up to three decimals: "1.5".
	Amount, Unit, Label string
	Day                 *dates.Date
	PersonID            int64
	// PriceCents is a price in whole cents, nil for none.
	PriceCents *int64
	// Ref is the kind's own pointer, such as a recipe's id. The platform
	// keeps it and never reads it.
	Ref string
}

// cleaned checks a row against the list, as sentences a person can act on.
func cleaned(l *store.List, r *ListRow) (store.ListItem, error) {
	it := store.ListItem{
		ListID: l.ID, Name: PlainText(r.Name), Note: PlainText(r.Note), Unit: PlainText(r.Unit),
		Label: PlainText(r.Label), Day: r.Day, PersonID: r.PersonID, PriceCents: r.PriceCents,
		Ref: strings.TrimSpace(r.Ref),
	}
	amount := strings.TrimSpace(r.Amount)
	unused := []struct {
		field home.ListField
		set   bool
	}{
		{home.ListNote, it.Note != ""},
		{home.ListAmount, amount != "" || it.Unit != ""},
		{home.ListLabel, it.Label != ""},
		{home.ListDay, it.Day != nil},
		{home.ListPerson, it.PersonID != 0},
		{home.ListPrice, it.PriceCents != nil},
	}
	for _, u := range unused {
		if u.set && !listUses(l, u.field) {
			return it, Invalid(fmt.Sprintf("This list has no %s.", u.field))
		}
	}
	switch {
	case len([]rune(it.Name)) < 1 || len([]rune(it.Name)) > 120:
		return it, Invalid("The name must be 1 to 120 characters.")
	case len([]rune(it.Note)) > 200:
		return it, Invalid("The note must be at most 200 characters.")
	case len([]rune(it.Unit)) > 20:
		return it, Invalid("The unit must be at most 20 characters.")
	case len([]rune(it.Label)) > 40:
		return it, Invalid("The label must be at most 40 characters.")
	case len(it.Ref) > 80:
		return it, Invalid("The ref must be at most 80 characters.")
	case it.PriceCents != nil && (*it.PriceCents < 0 || *it.PriceCents > MaxListPriceCents):
		return it, Invalid("The price must be 0 to 999,999.99.")
	}
	if amount != "" {
		q, err := quantity.Parse(amount)
		if err != nil || q <= 0 || q > maxListAmount {
			return it, Invalid("The amount must be a number above 0 with at most three decimal places.")
		}
		it.Milli = Ptr(q.Reveal())
	}
	return it, nil
}

// Add puts a row on a list and says whether it merged into an open one. On
// a kind that merges, a row of a name and unit already open adds its
// amount to that row; otherwise it is a new row, refused when the list is
// at its kind's cap. Old ticked rows are tidied first.
func (k ListsKit) Add(ctx context.Context, id int64, r *ListRow) (store.ListItem, bool, error) {
	put, err := k.AddAll(ctx, id, []ListRow{*r})
	if err != nil {
		return store.ListItem{}, false, err
	}
	return put[0].Item, put[0].Merged, nil
}

// Put is one row AddAll put on a list: the row as it is now, and whether it
// merged into one already open.
type Put struct {
	Item   store.ListItem
	Merged bool
}

// AddAll puts rows on a list in one go, each as Add would, in their order:
// all of them or, on the first that is refused, none. A row that merges
// into one an earlier row made answers that row again. It tells once.
func (k ListsKit) AddAll(ctx context.Context, id int64, rows []ListRow) ([]Put, error) {
	v, err := k.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := mayAdd(ctx, &v.List); err != nil {
		return nil, err
	}
	items := make([]store.ListItem, 0, len(rows))
	for i := range rows {
		it, err := cleaned(&v.List, &rows[i])
		if err != nil {
			return nil, err
		}
		if err := ActFor(ctx, it.PersonID); err != nil {
			return nil, err
		}
		it.Merges = merges(&v.Kind, &v.List)
		if by, ok := Actor(ctx); ok {
			it.AddedBy = by
		}
		items = append(items, it)
	}
	if len(items) == 0 {
		return []Put{}, nil
	}
	out := make([]Put, 0, len(items))
	err = k.d.DB.InTx(ctx, func(tx store.Tx) error {
		if err := k.lock(ctx, tx, id); err != nil {
			return err
		}
		if err := k.tidy(ctx, tx, &v.Kind, id); err != nil {
			return err
		}
		for i := range items {
			p, err := k.put(ctx, tx, &v.Kind, &items[i])
			if err != nil {
				return err
			}
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		return nil, k.sentence(err)
	}
	k.tell(ctx, ListItemAdded, &v.List, &v.Kind)
	return out, nil
}

// put merges a row into the open one of its name and unit, or inserts it
// when there is room. The list's row is locked already.
func (k ListsKit) put(ctx context.Context, tx store.Tx, kind *home.ListKind, it *store.ListItem) (Put, error) {
	if it.Merges {
		row, err := store.ListItemMerge(ctx, tx, it.ListID, it.Name, it.Unit, it.Milli)
		if err == nil {
			return Put{Item: row, Merged: true}, nil
		}
		if !errors.Is(err, store.ErrNotFound) {
			return Put{}, err
		}
	}
	if err := k.room(ctx, tx, kind, it.ListID); err != nil {
		return Put{}, err
	}
	row, err := store.ListItemInsert(ctx, tx, it, tx.Now())
	return Put{Item: row}, err
}

// lock holds the list's row for the transaction, and is errNoList when it
// was archived meanwhile.
func (k ListsKit) lock(ctx context.Context, tx store.Tx, id int64) error {
	l, err := store.ListLockTx(ctx, tx, id)
	if errors.Is(err, store.ErrNotFound) || err == nil && l.ArchivedAt != nil {
		return errNoList
	}
	return err
}

// tidy drops the list's rows ticked longer ago than its kind keeps them.
func (k ListsKit) tidy(ctx context.Context, tx store.Tx, kind *home.ListKind, id int64) error {
	if kind.TidyAfterDays == 0 {
		return nil
	}
	return store.ListTidy(ctx, tx, id, tx.Now().AddDate(0, 0, -kind.TidyAfterDays))
}

// room is a 409 when the list has as many open rows as its kind holds.
func (k ListsKit) room(ctx context.Context, tx store.Tx, kind *home.ListKind, id int64) error {
	n, err := store.ListOpenCount(ctx, tx, id)
	if err != nil {
		return err
	}
	if n >= kind.Cap {
		return Refuse(listFullSentence)
	}
	return nil
}

// sentence gives the store's conflict the list's own words.
func (k ListsKit) sentence(err error) error {
	if errors.Is(err, store.ErrConflict) {
		return Refuse(listAlreadyOnList)
	}
	if errors.Is(err, store.ErrReferenced) {
		return Invalid("That person is not in the family.")
	}
	return err
}

// ListChange is what Change changes: only what is set.
type ListChange struct {
	Name, Note, Amount, Unit, Label *string
	Day                             *dates.Date
	PersonID                        *int64
	PriceCents                      *int64
	// ClearDay, ClearPerson and ClearPrice empty the day, the person and
	// the price.
	ClearDay, ClearPerson, ClearPrice bool
}

// Change changes a row: a parent may, or the one who added it while it is
// open; anyone else is told to ask a parent.
func (k ListsKit) Change(ctx context.Context, id, itemID int64, c *ListChange) (store.ListItem, error) {
	v, err := k.get(ctx, id)
	if err != nil {
		return store.ListItem{}, err
	}
	old, err := store.ListItemGet(ctx, k.d.DB, id, itemID)
	if err != nil {
		return store.ListItem{}, fmt.Errorf("kit: list item %d: %w", itemID, err)
	}
	if !CanRemove(ctx, &old) {
		return store.ListItem{}, NeedsParent()
	}
	r := ListRow{Name: old.Name, Note: old.Note, Unit: old.Unit, Label: old.Label, Day: old.Day, PersonID: old.PersonID, PriceCents: old.PriceCents}
	if old.Milli != nil {
		r.Amount = AmountText(*old.Milli)
	}
	set := func(dst *string, src *string) {
		if src != nil {
			*dst = *src
		}
	}
	set(&r.Name, c.Name)
	set(&r.Note, c.Note)
	set(&r.Amount, c.Amount)
	set(&r.Unit, c.Unit)
	set(&r.Label, c.Label)
	if c.Day != nil {
		r.Day = c.Day
	}
	if c.ClearDay {
		r.Day = nil
	}
	if c.PersonID != nil {
		r.PersonID = *c.PersonID
	}
	if c.ClearPerson {
		r.PersonID = 0
	}
	if c.PriceCents != nil {
		r.PriceCents = c.PriceCents
	}
	if c.ClearPrice {
		r.PriceCents = nil
	}
	it, err := cleaned(&v.List, &r)
	if err != nil {
		return store.ListItem{}, err
	}
	if it.PersonID != old.PersonID {
		if err := ActFor(ctx, it.PersonID); err != nil {
			return store.ListItem{}, err
		}
	}
	it.ID = itemID
	var out store.ListItem
	err = k.d.DB.InTx(ctx, func(tx store.Tx) error {
		if err := k.lock(ctx, tx, id); err != nil {
			return err
		}
		out, err = store.ListItemUpdate(ctx, tx, &it)
		return err
	})
	if err != nil {
		return store.ListItem{}, k.sentence(err)
	}
	k.tell(ctx, ListItemChanged, &v.List, &v.Kind)
	return out, nil
}

// Tick marks a row got. Ticking one ticked already changes nothing and is
// no error. A list that does not tick is a 409.
func (k ListsKit) Tick(ctx context.Context, id, itemID int64) error {
	v, err := k.ticking(ctx, id, itemID)
	if err != nil {
		return err
	}
	by, _ := Actor(ctx)
	if err := store.ListItemTick(ctx, k.d.DB, id, itemID, k.d.DB.Now(), by); err != nil {
		return fmt.Errorf("kit: tick list item %d: %w", itemID, err)
	}
	k.tell(ctx, ListItemTicked, &v.List, &v.Kind)
	return nil
}

// Untick makes a ticked row open again: a 409 when the list is full, or on
// a kind that merges when the same row is open.
func (k ListsKit) Untick(ctx context.Context, id, itemID int64) error {
	v, err := k.ticking(ctx, id, itemID)
	if err != nil {
		return err
	}
	err = k.d.DB.InTx(ctx, func(tx store.Tx) error {
		if err := k.lock(ctx, tx, id); err != nil {
			return err
		}
		it, err := store.ListItemGet(ctx, tx, id, itemID)
		if err != nil {
			return err
		}
		if it.TickedAt == nil {
			return nil
		}
		if err := k.room(ctx, tx, &v.Kind, id); err != nil {
			return err
		}
		return store.ListItemUntick(ctx, tx, id, itemID)
	})
	if err != nil {
		return k.sentence(err)
	}
	k.tell(ctx, ListItemUnticked, &v.List, &v.Kind)
	return nil
}

// ticking is the list when the reader may tick or untick the row.
func (k ListsKit) ticking(ctx context.Context, id, itemID int64) (ListView, error) {
	v, err := k.get(ctx, id)
	if err != nil {
		return v, err
	}
	if !v.Ticks {
		return v, Refuse("This list does not tick.")
	}
	it, err := store.ListItemGet(ctx, k.d.DB, id, itemID)
	if err != nil {
		return v, fmt.Errorf("kit: list item %d: %w", itemID, err)
	}
	return v, mayTick(ctx, &v.List, &it)
}

// Remove takes a row off: a parent may, or the one who added it while it is
// open; anyone else is told to ask a parent.
func (k ListsKit) Remove(ctx context.Context, id, itemID int64) error {
	v, err := k.get(ctx, id)
	if err != nil {
		return err
	}
	it, err := store.ListItemGet(ctx, k.d.DB, id, itemID)
	if err != nil {
		return fmt.Errorf("kit: list item %d: %w", itemID, err)
	}
	if !CanRemove(ctx, &it) {
		return NeedsParent()
	}
	if err := store.ListItemDelete(ctx, k.d.DB, id, itemID); err != nil {
		return fmt.Errorf("kit: remove list item %d: %w", itemID, err)
	}
	k.tell(ctx, ListItemRemoved, &v.List, &v.Kind)
	return nil
}

// Clear removes every ticked row of a list and says how many: a parent's.
func (k ListsKit) Clear(ctx context.Context, id int64) (int, error) {
	v, err := k.get(ctx, id)
	if err != nil {
		return 0, err
	}
	if !auth.From(ctx).Parent() {
		return 0, NeedsParent()
	}
	n, err := store.ListClearTicked(ctx, k.d.DB, id)
	if err != nil {
		return 0, fmt.Errorf("kit: clear list %d: %w", id, err)
	}
	k.tell(ctx, ListCleared, &v.List, &v.Kind)
	return n, nil
}

// Archive puts a list away: it and its rows are kept, nobody reads them,
// and it leaves every list read. A parent's, and never a list its module
// manages, whoever asks. A list the parent cannot find, put away already
// included, is a 404.
func (k ListsKit) Archive(ctx context.Context, id int64) error {
	v, err := k.get(ctx, id)
	if err != nil {
		return err
	}
	if !auth.From(ctx).Parent() {
		return NeedsParent()
	}
	if v.Kind.ModuleManaged {
		return Refuse(listModuleManaged)
	}
	// Who is told is read before it goes, while the rule still decides.
	who, whoErr := k.audience(ctx, &v.List)
	if err := store.ListArchive(ctx, k.d.DB, id, k.d.DB.Now()); err != nil {
		return fmt.Errorf("kit: archive list %d: %w", id, err)
	}
	k.tellTo(ctx, ListPutAway, &v.List, &v.Kind, who, whoErr)
	return nil
}

// ArchiveTx puts a list away inside the calling module's own transaction,
// beside a change of its own (a project marked over). BringBackTx brings it
// back. Both are a parent's, checked here so no handler can skip it.
//
// Why these are reachable from a request when MakeAtStart is not: a module
// acts on its own list in answer to a parent, inside that parent's write, so
// a request is the very place they belong. What keeps them the owning
// module's is not the absence of a request but the module the platform
// stamps on the write (as Show reads it): a list whose kind is
// ModuleManaged is put away or brought back only in a write of the module
// that declared the kind, and the platform's own /lists routes, which write
// as "lists", never qualify. A list of any other kind is refused here too:
// it is a parent's to put away from /lists. A kid, a bare wall and a token
// are refused before any of that.
//
// They publish nothing: the write's operation tells, with ListsTopic.
func (k ListsKit) ArchiveTx(ctx context.Context, tx store.Tx, id int64) error {
	return k.setAway(ctx, tx, id, true)
}

// BringBackTx brings back a list ArchiveTx put away, under the same rules.
func (k ListsKit) BringBackTx(ctx context.Context, tx store.Tx, id int64) error {
	return k.setAway(ctx, tx, id, false)
}

// RenameTx renames a list of a kind the request's module manages, inside
// the module's own transaction, but only while its name is still from: a
// project renamed takes its list's name with it, and a list that was named
// on its own keeps its name. It says whether the list was renamed. The name
// is checked as a new list's is (1 to 60 characters, trimmed). It is a
// parent's, and only the write of the module that declared the kind reaches
// it, the same rule as ArchiveTx. It publishes nothing: the write's
// operation tells, with ListsTopic.
func (k ListsKit) RenameTx(ctx context.Context, tx store.Tx, id int64, from, to string) (bool, error) {
	if !auth.From(ctx).Parent() {
		return false, NeedsParent()
	}
	if _, err := k.heldTx(ctx, tx, id, "rename list"); err != nil {
		return false, err
	}
	name := PlainTextMax(to, 60)
	if name == "" {
		return false, Invalid("The name must be 1 to 60 characters.")
	}
	ok, err := store.ListRenameTx(ctx, tx, id, from, name)
	if err != nil {
		return false, fmt.Errorf("kit: list %d: %w", id, err)
	}
	return ok, nil
}

// heldTx locks a list of a kind the request's module manages, for a
// module's own write: errNoList when it is not there or its kind is off,
// ErrNotYours when its kind is not managed or not this module's.
func (k ListsKit) heldTx(ctx context.Context, tx store.Tx, id int64, what string) (store.List, error) {
	l, err := store.ListLockTx(ctx, tx, id)
	if errors.Is(err, store.ErrNotFound) {
		return store.List{}, errNoList
	}
	if err != nil {
		return store.List{}, fmt.Errorf("kit: list %d: %w", id, err)
	}
	kind, ok, err := k.kind(ctx, l.Kind)
	if err != nil {
		return store.List{}, err
	}
	if !ok {
		return store.List{}, errNoList
	}
	if !kind.ModuleManaged {
		return store.List{}, fmt.Errorf("kit: %s %d: kind %s is not module managed: %w", what, id, kind.Key, ErrNotYours)
	}
	if err := ownKind(ctx, what, &kind); err != nil {
		return store.List{}, err
	}
	return l, nil
}

// RemoveTx deletes a list and its rows for good, inside the calling
// module's own transaction. It is the one place a list is ever deleted, for
// a module whose thing goes and must leave nothing of itself behind (a
// contact removed takes its gift ideas). It is a parent's, only the write of
// the module that declared the kind reaches it (the rule of ArchiveTx), and
// only for a list held under that module's own thing. No route deletes a
// list. It publishes nothing: the write's operation tells, with ListsTopic.
func (k ListsKit) RemoveTx(ctx context.Context, tx store.Tx, id int64) error {
	if !auth.From(ctx).Parent() {
		return NeedsParent()
	}
	l, err := k.heldTx(ctx, tx, id, "remove list")
	if err != nil {
		return err
	}
	module, _, _ := strings.Cut(l.Under, ".")
	if w, ok := ctx.Value(logLinesKey{}).(*logLines); !ok || l.Under == "" || module != w.module {
		return fmt.Errorf("kit: remove list %d: not held under the module's own thing: %w", id, ErrNotYours)
	}
	if err := store.ListDeleteTx(ctx, tx, id); err != nil {
		return fmt.Errorf("kit: remove list %d: %w", id, err)
	}
	return nil
}

// ShiftDaysTx moves every open row that has a day, on a list of a kind the
// request's module manages, by days inside the module's own transaction,
// and says how many moved: a project whose day moves takes its rows with
// it. Ticked rows and rows with no day stay. It is a parent's, and only the
// write of the module that declared the kind reaches it, the same rule as
// ArchiveTx; the platform's /lists routes never qualify. A list put away is
// moved too: it comes back as it was left, on the new day. It publishes
// nothing: the write's operation tells, with ListsTopic.
func (k ListsKit) ShiftDaysTx(ctx context.Context, tx store.Tx, id int64, days int) (int, error) {
	if !auth.From(ctx).Parent() {
		return 0, NeedsParent()
	}
	if _, err := k.heldTx(ctx, tx, id, "move list days"); err != nil {
		return 0, err
	}
	if days == 0 {
		return 0, nil
	}
	n, err := store.ListItemsShiftOpenDays(ctx, tx, id, days)
	if err != nil {
		return 0, fmt.Errorf("kit: list %d: %w", id, err)
	}
	return n, nil
}

// HeldTx is a list of a kind the request's module manages (ModuleManaged)
// and every row of it, open or ticked, put away or not, in the order they
// were added. Only that module's own write reads them, the same rule as
// ArchiveTx; the module has asked who sees the list's thing before.
func (k ListsKit) HeldTx(ctx context.Context, tx store.Tx, id int64) (store.List, []store.ListItem, error) {
	if !auth.From(ctx).Parent() {
		return store.List{}, nil, NeedsParent()
	}
	l, err := store.ListGet(ctx, tx, id)
	if errors.Is(err, store.ErrNotFound) {
		return store.List{}, nil, errNoList
	}
	if err != nil {
		return store.List{}, nil, fmt.Errorf("kit: list %d: %w", id, err)
	}
	kind, ok, err := k.kind(ctx, l.Kind)
	if err != nil {
		return store.List{}, nil, err
	}
	if !ok {
		return store.List{}, nil, errNoList
	}
	if !kind.ModuleManaged {
		return store.List{}, nil, fmt.Errorf("kit: read list %d rows: kind %s is not module managed: %w", id, kind.Key, ErrNotYours)
	}
	if err := ownKind(ctx, "read list rows", &kind); err != nil {
		return store.List{}, nil, err
	}
	items, err := store.ListItemsAsAdded(ctx, tx, id)
	if err != nil {
		return store.List{}, nil, fmt.Errorf("kit: list %d rows: %w", id, err)
	}
	return l, items, nil
}

func (k ListsKit) setAway(ctx context.Context, tx store.Tx, id int64, away bool) error {
	if !auth.From(ctx).Parent() {
		return NeedsParent()
	}
	l, err := store.ListLockTx(ctx, tx, id)
	if errors.Is(err, store.ErrNotFound) {
		return errNoList
	}
	if err != nil {
		return fmt.Errorf("kit: list %d: %w", id, err)
	}
	kind, ok, err := k.kind(ctx, l.Kind)
	if err != nil {
		return err
	}
	if !ok {
		return errNoList
	}
	if err := ownKind(ctx, "put away list", &kind); err != nil {
		return err
	}
	if !kind.ModuleManaged {
		return fmt.Errorf("kit: put away list %d: kind %s is not module managed: %w", id, kind.Key, ErrNotYours)
	}
	if away {
		err = store.ListArchive(ctx, tx, id, tx.Now())
	} else {
		err = store.ListRestore(ctx, tx, id)
	}
	if errors.Is(err, store.ErrConflict) {
		return Refuse(listOneOpen)
	}
	if err != nil {
		return fmt.Errorf("kit: list %d: %w", id, err)
	}
	return nil
}

// ownKind is ErrNotYours unless this is a write of the module that declared
// the kind, when the kind is ModuleManaged. The module is the one the
// platform stamped on the write, never one a caller names.
func ownKind(ctx context.Context, what string, kind *home.ListKind) error {
	if !kind.ModuleManaged {
		return nil
	}
	l, ok := ctx.Value(logLinesKey{}).(*logLines)
	if !ok {
		return fmt.Errorf("kit: %s %s: outside a write: %w", what, kind.Key, ErrNotYours)
	}
	if l.module != kind.Module {
		return fmt.Errorf("kit: %s %s: a write of %q: %w", what, kind.Key, l.module, ErrNotYours)
	}
	return nil
}

// ListsTopic is the topic every list write tells, whoever made it: a module
// whose write makes, changes or puts away a list puts it in its operation's
// Tells beside its own topic.
const ListsTopic = home.PlatformListModule

// topics are the topics a list's write tells: lists, its own, the module
// of its kind and the kind's own Topics.
func (k ListsKit) topics(l *store.List, kind *home.ListKind) []string {
	out := []string{home.PlatformListModule, ListTopic(l.ID)}
	if kind.Module != "" {
		out = append(out, kind.Module)
	}
	if l.UsesPerson && l.Ticks {
		out = append(out, "todos") // its rows given to someone are on Today
	}
	return append(out, kind.Topics...)
}

// tell publishes a write to the readers who may see the list: the stream
// carries its topic to nobody else, so a hidden list's id never reaches a
// screen.
func (k ListsKit) tell(ctx context.Context, event string, l *store.List, kind *home.ListKind) {
	who, err := k.audience(ctx, l)
	k.tellTo(ctx, event, l, kind, who, err)
}

// audience is who may see the list now.
func (k ListsKit) audience(ctx context.Context, l *store.List) (Effective, error) {
	kind, _, err := k.kind(ctx, l.Kind)
	if err != nil {
		return Effective{}, err
	}
	open, chain := listSight(l, &kind)
	held, err := store.VisibilityRulesOf(ctx, k.d.DB, chain)
	if err != nil {
		return Effective{}, fmt.Errorf("kit: list %d audience: %w", l.ID, err)
	}
	who := Resolve(rulesByThing(held), open, chain...)
	if k.heldForParents(ctx, l) {
		who = Effective{Audience: store.AudienceParents}
	}
	return who, nil
}

// tellTo publishes a write to who, as audience read it. When it could not
// be read the write goes to the parents alone: never wider than the list.
func (k ListsKit) tellTo(ctx context.Context, event string, l *store.List, kind *home.ListKind, who Effective, err error) {
	e := events.Event{Type: event, Topics: k.topics(l, kind)}
	if err != nil {
		Log(ctx, k.d.Log).Warn("kit: list audience", "list", l.ID, "err", err)
		e.Parents = true
		k.d.Bus.Publish(ctx, e)
		return
	}
	switch who.Audience {
	case store.AudienceEveryone:
	case store.AudiencePeople:
		e.People = append([]int64{}, who.PersonIDs...)
	default:
		e.Parents = true
	}
	k.d.Bus.Publish(ctx, e)
}

// AmountText is an amount in thousandths as a screen shows it: "1.5", "2".
func AmountText(milli int64) string {
	text := quantity.Quantity(milli).Text(3)
	if strings.Contains(text, ".") {
		text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
	}
	return text
}

// Things are the lists a parent can show to some of the family: lists.everything
// and under it each list that is not archived, closed as made. A list under
// a thing is not one: it follows the thing.
func (k ListsKit) Things(ctx context.Context) ([]home.Thing, error) {
	all, err := store.ListsOpen(ctx, k.d.DB, "")
	if err != nil {
		return nil, fmt.Errorf("kit: list things: %w", err)
	}
	out := make([]home.Thing, 0, len(all)+1)
	out = append(out, home.Thing{ID: ListsEverything(), Name: "Lists"})
	for i := range all {
		if all[i].Under != "" {
			continue
		}
		kind, _, err := k.kind(ctx, all[i].Kind)
		if err != nil {
			return nil, err
		}
		out = append(out, home.Thing{ID: ListThing(all[i].ID), Name: all[i].Name, Parent: ListsEverything(), Open: kind.Open})
	}
	return out, nil
}

// ListTiles answers, for the Lists module, which list tiles name a list
// the reader may not see (home.TileSeer). Get one with NewListTiles.
type ListTiles struct{ k ListsKit }

// NewListTiles is the list tiles' seer over the platform's lists.
func NewListTiles(d home.Deps) ListTiles { return ListTiles{k: Lists(d)} }

var _ home.TileSeer = ListTiles{}

// NamingWidgets is the list tile, which names its list by id.
func (ListTiles) NamingWidgets() []string { return []string{"lists.list"} }

// HiddenTiles hides a list tile whose list the reader may not open: gone,
// archived, of a kind that is off or stays held, or hidden from them. It reads the lists
// in one query.
func (t ListTiles) HiddenTiles(ctx context.Context, tiles []home.Tile) ([]bool, error) {
	return home.HiddenByID(ctx, tiles, "listId", t.k.seen)
}

// seen is which of ids name a list the reader may open, by the rules view
// keeps.
func (k ListsKit) seen(ctx context.Context, ids []int64) ([]int64, error) {
	sight, err := Sees(ctx, k.d.DB)
	if err != nil {
		return nil, fmt.Errorf("kit: seen lists: %w", err)
	}
	lists, err := store.ListsGet(ctx, k.d.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("kit: seen lists: %w", err)
	}
	held := k.heldSeen(ctx, lists)
	var out []int64
	for i := range lists {
		l := &lists[i]
		if l.ArchivedAt != nil {
			continue
		}
		kind, ok, err := k.kind(ctx, l.Kind)
		if err != nil {
			return nil, fmt.Errorf("kit: seen lists: %w", err)
		}
		if ok && !kind.StaysHeld && listSees(sight, l, &kind, held) {
			out = append(out, l.ID)
		}
	}
	return out, nil
}
