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
	ListArchived      = "lists.archived"
	listsEverything   = "lists.everything"
	maxListAmount     = 1_000_000 * quantity.Scale
	listFullSentence  = "The list is full."
	listAlreadyOnList = "That is already on the list."
)

// ListsModule is the topic every list write tells and the module the
// Visibility page files lists under.
const ListsModule = home.PlatformListModule

// ListThing is the thing a list is kept under in Visibility.
func ListThing(id int64) string { return "lists." + strconv.FormatInt(id, 10) }

// ListTopic is the topic a list's own writes tell, beside lists.
func ListTopic(id int64) string { return ListThing(id) }

// ListsEverything is the thing every list is in.
func ListsEverything() string { return listsEverything }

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
	// Left is how many open rows it has.
	Left int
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
}

// Make keeps a new list and who sees it in one transaction: a parent's. A
// bad name, kind, field or person is a 422.
func (k ListsKit) Make(ctx context.Context, m *MakeList) (store.List, error) {
	if !auth.From(ctx).Parent() {
		return store.List{}, NeedsParent()
	}
	return k.make(ctx, m)
}

// MakeAtStart is Make for a module that keeps a list of its own, called from
// its seed or its start and never from a handler: it refuses a context that
// belongs to a request (the server gives every request an id) or carries
// anyone signed in, so no route can reach it.
func (k ListsKit) MakeAtStart(ctx context.Context, m *MakeList) (store.List, error) {
	if RequestID(ctx) != "" || auth.From(ctx).Authenticated() {
		return store.List{}, errors.New("kit: MakeAtStart is not for a request")
	}
	return k.make(ctx, m)
}

func (k ListsKit) make(ctx context.Context, m *MakeList) (store.List, error) {
	name := PlainText(m.Name)
	if n := len([]rune(name)); n < 1 || n > 60 {
		return store.List{}, Invalid("The name must be 1 to 60 characters.")
	}
	kind, ok, err := k.kind(ctx, m.Kind)
	if err != nil {
		return store.List{}, err
	}
	if !ok {
		return store.List{}, Invalid("There is no such kind of list.")
	}
	switch m.WhoAdds {
	case store.ListAddAnyone, store.ListAddSignedIn, store.ListAddParents:
	default:
		return store.List{}, Invalid("Who adds must be anyone, signed_in or parents.")
	}
	if m.Ticks && !kind.Ticks {
		return store.List{}, Invalid("This kind of list does not tick.")
	}
	row := store.List{Name: name, Kind: kind.Key, PersonID: m.PersonID, WhoAdds: m.WhoAdds, Ticks: m.Ticks, IsOnPlus: m.IsOnPlus, HasPage: m.HasPage, SortOrder: m.SortOrder}
	for _, f := range m.Fields {
		if !kind.Allows(f) {
			return store.List{}, Invalid(fmt.Sprintf("A %s list has no %s.", strings.ToLower(kind.Label), f))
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
		}
	}
	if by, ok := Actor(ctx); ok {
		row.MadeBy = by
	}
	a := m.Audience
	if a.audience == "" {
		a = ParentsOnly()
	}
	var made store.List
	err = k.d.DB.InTx(ctx, func(tx store.Tx) error {
		made, err = store.ListCreateTx(ctx, tx, &row)
		if err != nil {
			return err
		}
		// A list is closed as made, as a made board is, and the rule on it
		// is what the parent chose: written on the new thing itself, so
		// nothing lists.everything says later changes who sees it.
		err = store.VisibilityShowTx(ctx, tx, store.VisibilityRule{
			Thing: ListThing(made.ID), Audience: a.audience, PersonIDs: a.people, Locked: a.locked,
		})
		if errors.Is(err, store.ErrReferenced) {
			return Invalid("One of those people is not in the family.")
		}
		return err
	})
	if errors.Is(err, store.ErrReferenced) {
		return store.List{}, Invalid("That person is not in the family.")
	}
	if err != nil {
		return store.List{}, fmt.Errorf("kit: make list: %w", err)
	}
	AddFact(ctx, Fact{Label: "list", Value: ListThing(made.ID) + " to " + a.String()})
	k.d.Bus.Publish(ctx, events.Event{Type: ListMade, Topics: []string{home.PlatformListModule, "visibility"}, Parents: true})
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
func (k ListsKit) view(ctx context.Context, sight Sight, l *store.List, left int) (ListView, error) {
	if l.ArchivedAt != nil || !sight.Can(false, listChain(l.ID)...) {
		return ListView{}, errNoList
	}
	kind, ok, err := k.kind(ctx, l.Kind)
	if err != nil {
		return ListView{}, err
	}
	if !ok {
		return ListView{}, errNoList
	}
	return ListView{List: *l, Kind: kind, CanAdd: mayAdd(ctx, l) == nil, Left: left}, nil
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
	return k.view(ctx, sight, &l, left)
}

// Get is one list as the reader sees it: store.ErrNotFound when it is not
// there, archived, of a kind that is off or not theirs to see.
func (k ListsKit) Get(ctx context.Context, id int64) (ListView, error) { return k.get(ctx, id) }

// ByKind is the lists of a kind, or of every kind (""), the reader may see,
// in their order. Archived lists are never in it.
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
	out := make([]ListView, 0, len(all))
	for i := range all {
		v, err := k.view(ctx, sight, &all[i], counts[all[i].ID])
		if errors.Is(err, store.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// Items is a list and its rows: open ones in the order they were added,
// then those ticked within the kind's TidyAfterDays, newest first.
func (k ListsKit) Items(ctx context.Context, id int64) (ListView, []store.ListItem, error) {
	v, err := k.get(ctx, id)
	if err != nil {
		return ListView{}, nil, err
	}
	var since time.Time
	if v.Kind.TidyAfterDays > 0 {
		since = k.d.DB.Now().AddDate(0, 0, -v.Kind.TidyAfterDays)
	}
	items, err := store.ListItems(ctx, k.d.DB, id, since)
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
// bare wall ticks only where it may add, and a kid never ticks another
// kid's row. The one place the rule lives; the owner's answer q1125.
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
	// Ref is the kind's own pointer, such as a recipe's id. The platform
	// keeps it and never reads it.
	Ref string
}

// cleaned checks a row against the list, as sentences a person can act on.
func cleaned(l *store.List, r *ListRow) (store.ListItem, error) {
	it := store.ListItem{
		ListID: l.ID, Name: PlainText(r.Name), Note: PlainText(r.Note), Unit: PlainText(r.Unit),
		Label: PlainText(r.Label), Day: r.Day, PersonID: r.PersonID, Ref: strings.TrimSpace(r.Ref),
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
	v, err := k.get(ctx, id)
	if err != nil {
		return store.ListItem{}, false, err
	}
	if err := mayAdd(ctx, &v.List); err != nil {
		return store.ListItem{}, false, err
	}
	it, err := cleaned(&v.List, r)
	if err != nil {
		return store.ListItem{}, false, err
	}
	if err := ActFor(ctx, it.PersonID); err != nil {
		return store.ListItem{}, false, err
	}
	it.Merges = v.Kind.Merges
	if by, ok := Actor(ctx); ok {
		it.AddedBy = by
	}
	var (
		out    store.ListItem
		merged bool
	)
	err = k.d.DB.InTx(ctx, func(tx store.Tx) error {
		if err := k.lock(ctx, tx, id); err != nil {
			return err
		}
		if err := k.tidy(ctx, tx, &v.Kind, id); err != nil {
			return err
		}
		if it.Merges {
			row, err := store.ListItemMerge(ctx, tx, id, it.Name, it.Unit, it.Milli)
			if err == nil {
				out, merged = row, true
				return nil
			}
			if !errors.Is(err, store.ErrNotFound) {
				return err
			}
		}
		if err := k.room(ctx, tx, &v.Kind, id); err != nil {
			return err
		}
		out, err = store.ListItemInsert(ctx, tx, &it, tx.Now())
		return err
	})
	if err != nil {
		return store.ListItem{}, false, k.sentence(err)
	}
	k.tell(ctx, ListItemAdded, &v.List, v.Kind.Module)
	return out, merged, nil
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
	// ClearDay and ClearPerson empty the day and the person.
	ClearDay, ClearPerson bool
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
	r := ListRow{Name: old.Name, Note: old.Note, Unit: old.Unit, Label: old.Label, Day: old.Day, PersonID: old.PersonID}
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
	k.tell(ctx, ListItemChanged, &v.List, v.Kind.Module)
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
	k.tell(ctx, ListItemTicked, &v.List, v.Kind.Module)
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
	k.tell(ctx, ListItemUnticked, &v.List, v.Kind.Module)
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
	k.tell(ctx, ListItemRemoved, &v.List, v.Kind.Module)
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
	k.tell(ctx, ListCleared, &v.List, v.Kind.Module)
	return n, nil
}

// Archive retires a list: it and its rows are kept and nobody reads them.
// A parent's.
func (k ListsKit) Archive(ctx context.Context, id int64) error {
	if !auth.From(ctx).Parent() {
		return NeedsParent()
	}
	l, err := store.ListGet(ctx, k.d.DB, id)
	if err != nil {
		return fmt.Errorf("kit: archive list %d: %w", id, err)
	}
	if err := store.ListArchive(ctx, k.d.DB, id, k.d.DB.Now()); err != nil {
		return fmt.Errorf("kit: archive list %d: %w", id, err)
	}
	k.d.Bus.Publish(ctx, events.Event{Type: ListArchived, Topics: k.topics(&l, ""), Parents: true})
	return nil
}

// topics are the topics a list's write tells: lists, its own, and the
// module of its kind.
func (k ListsKit) topics(l *store.List, module string) []string {
	out := []string{home.PlatformListModule, ListTopic(l.ID)}
	if module != "" {
		out = append(out, module)
	}
	return out
}

// tell publishes a write to the readers who may see the list: the stream
// carries its topic to nobody else, so a hidden list's id never reaches a
// screen.
func (k ListsKit) tell(ctx context.Context, event string, l *store.List, module string) {
	e := events.Event{Type: event, Topics: k.topics(l, module)}
	chain := listChain(l.ID)
	held, err := store.VisibilityRulesOf(ctx, k.d.DB, chain)
	if err != nil {
		// Unread, it goes to the parents alone: never wider than the list.
		Log(ctx, k.d.Log).Warn("kit: list audience", "list", l.ID, "err", err)
		e.Parents = true
		k.d.Bus.Publish(ctx, e)
		return
	}
	rules := make(map[string]store.VisibilityRule, len(held))
	for _, r := range held {
		rules[r.Thing] = r
	}
	switch who := Resolve(rules, false, chain...); who.Audience {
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
// and under it each list that is not archived, closed as made.
func (k ListsKit) Things(ctx context.Context) ([]home.Thing, error) {
	all, err := store.ListsOpen(ctx, k.d.DB, "")
	if err != nil {
		return nil, fmt.Errorf("kit: list things: %w", err)
	}
	out := make([]home.Thing, 0, len(all)+1)
	out = append(out, home.Thing{ID: ListsEverything(), Name: "Lists"})
	for i := range all {
		out = append(out, home.Thing{ID: ListThing(all[i].ID), Name: all[i].Name, Parent: ListsEverything()})
	}
	return out, nil
}
