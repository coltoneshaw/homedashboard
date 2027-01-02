package store

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// Who may add to a list (List.WhoAdds).
const (
	// ListAddAnyone is any enrolled screen, a bare wall included.
	ListAddAnyone = "anyone"
	// ListAddSignedIn is someone signed in.
	ListAddSignedIn = "signed_in"
	// ListAddParents is a parent.
	ListAddParents = "parents"
)

// List is one row of lists: the platform's list, read and written only
// through kit.Lists.
type List struct {
	ID   int64
	Name string
	// Kind is the key of the kind it was made as (home.ListKind).
	Kind string
	// PersonID is whose list it is, 0 for the family's.
	PersonID int64
	WhoAdds  string
	// Which of the fields a row may carry the list uses.
	UsesNote, UsesAmount, UsesLabel, UsesDay, UsesPerson, UsesPrice bool
	Ticks                                                           bool
	// IsOnPlus says the dock's plus offers to add to it.
	IsOnPlus bool
	// HasPage says it has a page of its own in the dock.
	HasPage   bool
	SortOrder int
	// IsSingle says it is the one open list of its kind (home.ListKind
	// Single): the schema refuses a second.
	IsSingle   bool
	MadeBy     int64 // 0 when nobody is recorded
	ArchivedAt *time.Time
	CreatedAt  time.Time
	// Under is the thing of its kind's module it sits under ("projects.7"),
	// "" for none: who sees the list is who sees that thing, and the list has
	// no rule of its own.
	Under string
}

const listCols = `id, name, kind, person_id, who_adds, uses_note, uses_amount, uses_label, uses_day, uses_person, uses_price, ticks, is_on_plus, has_page, sort_order, is_single, made_by_id, archived_at, created_at, under_thing`

func scanList(row Row) (List, error) {
	var l List
	var person, by *int64
	var under *string
	err := row.Scan(&l.ID, &l.Name, &l.Kind, &person, &l.WhoAdds, &l.UsesNote, &l.UsesAmount, &l.UsesLabel, &l.UsesDay,
		&l.UsesPerson, &l.UsesPrice, &l.Ticks, &l.IsOnPlus, &l.HasPage, &l.SortOrder, &l.IsSingle, &by, &l.ArchivedAt, &l.CreatedAt, &under)
	l.PersonID, l.MadeBy = deref(person), deref(by)
	if under != nil {
		l.Under = *under
	}
	return l, err
}

// deref is a nullable id as 0 when it is NULL.
func deref(id *int64) int64 {
	if id == nil {
		return 0
	}
	return *id
}

// orNull is an id as NULL when it is 0.
func orNull(id int64) *int64 {
	if id == 0 {
		return nil
	}
	return &id
}

// ListCreateTx keeps a new list inside a transaction the caller holds, so
// its visibility rule commits with it. ErrReferenced when its person or its
// maker is not there.
func ListCreateTx(ctx context.Context, tx Tx, l *List) (List, error) {
	return QueryOne(ctx, tx, "create list", scanList, `
		INSERT INTO lists (name, kind, person_id, who_adds, uses_note, uses_amount, uses_label, uses_day, uses_person, uses_price,
		                   ticks, is_on_plus, has_page, sort_order, is_single, made_by_id, created_at, under_thing)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, NULLIF($18, ''))
		RETURNING `+listCols,
		l.Name, l.Kind, orNull(l.PersonID), l.WhoAdds, l.UsesNote, l.UsesAmount, l.UsesLabel, l.UsesDay, l.UsesPerson, l.UsesPrice, l.Ticks,
		l.IsOnPlus, l.HasPage, l.SortOrder, l.IsSingle, orNull(l.MadeBy), tx.Now(), l.Under)
}

// ListPutUnderTx sets the thing a list that sits under nothing yet sits
// under, for a module's seed, which makes its list before the thing; the
// caller forgets the list's own rule in the same tx. ErrNotFound when the
// list is not there or already sits under something.
func ListPutUnderTx(ctx context.Context, tx Tx, id int64, under string) error {
	return ExecOne(ctx, tx, fmt.Sprintf("put list %d under", id), `
		UPDATE lists SET under_thing = $2 WHERE id = $1 AND under_thing IS NULL`, id, under)
}

// ListGet returns one list, archived or not. ErrNotFound when there is none.
func ListGet(ctx context.Context, q Querier, id int64) (List, error) {
	return QueryOne(ctx, q, fmt.Sprintf("get list %d", id), scanList, `SELECT `+listCols+` FROM lists WHERE id = $1`, id)
}

// ListsGet reads the lists with these ids, in one query, in no set order.
// An id with no list is left out.
func ListsGet(ctx context.Context, q Querier, ids []int64) ([]List, error) {
	return QueryAll(ctx, q, "get lists", scanList, `SELECT `+listCols+` FROM lists WHERE id = ANY($1)`, ids)
}

// ListLockTx reads a list and holds its row until the transaction ends, so
// writes to its rows that count or merge take turns. ErrNotFound when there
// is none.
func ListLockTx(ctx context.Context, tx Tx, id int64) (List, error) {
	return QueryOne(ctx, tx, fmt.Sprintf("lock list %d", id), scanList, `SELECT `+listCols+` FROM lists WHERE id = $1 FOR UPDATE`, id)
}

// ListsOpen returns the lists that are not archived, of one kind or of every
// kind (""), in their order.
func ListsOpen(ctx context.Context, q Querier, kind string) ([]List, error) {
	return QueryAll(ctx, q, "list lists", scanList, `
		SELECT `+listCols+` FROM lists
		WHERE archived_at IS NULL AND ($1 = '' OR kind = $1)
		ORDER BY sort_order, id`, kind)
}

// ListArchive retires a list: it is kept with its rows and read by nobody.
// Archiving one already archived keeps its time. ErrNotFound when there is
// none.
func ListArchive(ctx context.Context, q Querier, id int64, at time.Time) error {
	return ExecOne(ctx, q, fmt.Sprintf("archive list %d", id),
		`UPDATE lists SET archived_at = COALESCE(archived_at, $2) WHERE id = $1`, id, at)
}

// ListDeleteTx removes a list for good, its rows with it (they cascade).
// Only kit.ListsKit.RemoveTx calls it. ErrNotFound when there is none.
func ListDeleteTx(ctx context.Context, tx Tx, id int64) error {
	return ExecOne(ctx, tx, fmt.Sprintf("delete list %d", id), `DELETE FROM lists WHERE id = $1`, id)
}

// ListRestore brings back an archived list. Bringing back one that is not
// archived changes nothing. ErrNotFound when there is none; ErrConflict when
// its kind allows one open list and another is open.
func ListRestore(ctx context.Context, q Querier, id int64) error {
	return ExecOne(ctx, q, fmt.Sprintf("restore list %d", id),
		`UPDATE lists SET archived_at = NULL WHERE id = $1`, id)
}

// ListChange is what ListUpdate writes: the whole of what a parent may
// change on a list.
type ListChange struct {
	Name                                                            string
	PersonID                                                        int64
	WhoAdds                                                         string
	UsesNote, UsesAmount, UsesLabel, UsesDay, UsesPerson, UsesPrice bool
	IsOnPlus, HasPage                                               bool
}

// ListUpdateTx writes a list's name, person, adders, fields and places in
// the dock, and answers it. ErrNotFound when there is none; ErrReferenced
// when its person is not there.
func ListUpdateTx(ctx context.Context, tx Tx, id int64, c *ListChange) (List, error) {
	return QueryOne(ctx, tx, fmt.Sprintf("update list %d", id), scanList, `
		UPDATE lists SET name = $2, person_id = $3, who_adds = $4, uses_note = $5, uses_amount = $6, uses_label = $7,
		                 uses_day = $8, uses_person = $9, is_on_plus = $10, has_page = $11, uses_price = $12
		WHERE id = $1
		RETURNING `+listCols,
		id, c.Name, orNull(c.PersonID), c.WhoAdds, c.UsesNote, c.UsesAmount, c.UsesLabel, c.UsesDay, c.UsesPerson,
		c.IsOnPlus, c.HasPage, c.UsesPrice)
}

// ListRenameTx renames a list when its name is still from, and says
// whether it did. ErrNotFound when there is no such list.
func ListRenameTx(ctx context.Context, tx Tx, id int64, from, to string) (bool, error) {
	n, err := ExecCount(ctx, tx, fmt.Sprintf("rename list %d", id),
		`UPDATE lists SET name = $3 WHERE id = $1 AND name = $2`, id, from, to)
	return n == 1, err
}

// ListOpenUsing is how many open rows of a list carry each field, by the
// field's name: note, amount (an amount or a unit), label, day, person,
// price.
func ListOpenUsing(ctx context.Context, q Querier, listID int64) (map[string]int, error) {
	type using struct{ note, amount, label, day, person, price int }
	u, err := QueryOne(ctx, q, fmt.Sprintf("count fields of list %d", listID), func(r Row) (using, error) {
		var u using
		return u, r.Scan(&u.note, &u.amount, &u.label, &u.day, &u.person, &u.price)
	}, `
		SELECT count(*) FILTER (WHERE note <> '')::int,
		       count(*) FILTER (WHERE quantity_milli IS NOT NULL OR unit <> '')::int,
		       count(*) FILTER (WHERE label <> '')::int,
		       count(*) FILTER (WHERE day IS NOT NULL)::int,
		       count(*) FILTER (WHERE person_id IS NOT NULL)::int,
		       count(*) FILTER (WHERE price_cents IS NOT NULL)::int
		FROM list_items WHERE list_id = $1 AND ticked_at IS NULL`, listID)
	if err != nil {
		return nil, err
	}
	return map[string]int{"note": u.note, "amount": u.amount, "label": u.label, "day": u.day, "person": u.person, "price": u.price}, nil
}

// ListsOpenCounts is how many open rows each list has, by list id. A list
// with none is not in the map.
func ListsOpenCounts(ctx context.Context, q Querier) (map[int64]int, error) {
	type count struct {
		list int64
		n    int
	}
	rows, err := QueryAll(ctx, q, "count open list items", func(r Row) (count, error) {
		var c count
		return c, r.Scan(&c.list, &c.n)
	}, `SELECT list_id, count(*)::int FROM list_items WHERE ticked_at IS NULL GROUP BY list_id ORDER BY list_id`)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]int, len(rows))
	for _, c := range rows {
		out[c.list] = c.n
	}
	return out, nil
}

// ListTotals is what a list's rows cost, in whole cents: the open rows and
// the ticked ones. A row with no price counts 0.
type ListTotals struct{ OpenCents, DoneCents int64 }

// ListsTotals is what the rows of each list in ids cost, by list id, as the
// list shows its rows: every open one, and those ticked after the list's
// own time in since (the zero time for all). A list with no rows counts 0.
func ListsTotals(ctx context.Context, q Querier, ids []int64, since []time.Time) (map[int64]ListTotals, error) {
	if len(ids) != len(since) {
		return nil, fmt.Errorf("store: total lists: %d ids and %d times", len(ids), len(since))
	}
	type total struct {
		list int64
		t    ListTotals
	}
	rows, err := QueryAll(ctx, q, "total lists", func(r Row) (total, error) {
		var t total
		return t, r.Scan(&t.list, &t.t.OpenCents, &t.t.DoneCents)
	}, `
		SELECT w.list_id,
		       COALESCE(sum(i.price_cents) FILTER (WHERE i.ticked_at IS NULL), 0)::bigint,
		       COALESCE(sum(i.price_cents) FILTER (WHERE i.ticked_at > w.since), 0)::bigint
		FROM unnest($1::bigint[], $2::timestamptz[]) AS w (list_id, since)
		LEFT JOIN list_items i ON i.list_id = w.list_id
		GROUP BY w.list_id ORDER BY w.list_id`, ids, since)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]ListTotals, len(rows))
	for _, t := range rows {
		out[t.list] = t.t
	}
	return out, nil
}

// ListItem is one row of list_items.
type ListItem struct {
	ID     int64
	ListID int64
	Name   string
	Note   string
	// Milli is the amount in thousandths, nil when there is none.
	Milli *int64
	Unit  string
	Label string
	Day   *dates.Date
	// PersonID is who the row is given to, 0 for nobody.
	PersonID int64
	// PriceCents is its price in whole cents, nil when it has none.
	PriceCents *int64
	// Ref is the kind's own pointer, such as a recipe. The platform never
	// reads it.
	Ref    string
	Merges bool
	// AddedBy and TickedBy are 0 for nobody, and for a person no longer
	// active, so one made inactive is never named.
	AddedBy   int64
	TickedAt  *time.Time
	TickedBy  int64
	CreatedAt time.Time
}

// activeListPerson reads a person column only while that person is active.
func activeListPerson(column string) string {
	return `(SELECT pe.id FROM people pe WHERE pe.id = list_items.` + column + ` AND pe.active) AS ` + column
}

var listItemCols = `id, list_id, name, note, quantity_milli, unit, label, day, person_id, price_cents, ref, merges, ` +
	activeListPerson("added_by_id") + `, ticked_at, ` + activeListPerson("ticked_by_id") + `, created_at`

func scanListItem(row Row) (ListItem, error) {
	var it ListItem
	var person, added, ticked *int64
	err := row.Scan(&it.ID, &it.ListID, &it.Name, &it.Note, &it.Milli, &it.Unit, &it.Label, &it.Day, &person, &it.PriceCents, &it.Ref,
		&it.Merges, &added, &it.TickedAt, &ticked, &it.CreatedAt)
	it.PersonID, it.AddedBy, it.TickedBy = deref(person), deref(added), deref(ticked)
	return it, err
}

// ListNamesOfKinds is the name of each list among ids whose kind is one of
// kinds, by id, in one query. An id of another kind, or not there, is left
// out.
func ListNamesOfKinds(ctx context.Context, q Querier, kinds []string, ids []int64) (map[int64]string, error) {
	out := make(map[int64]string, len(ids))
	if len(ids) == 0 || len(kinds) == 0 {
		return out, nil
	}
	type named struct {
		id   int64
		name string
	}
	rows, err := QueryAll(ctx, q, "list names", func(row Row) (named, error) {
		var n named
		err := row.Scan(&n.id, &n.name)
		return n, err
	}, `SELECT id, name FROM lists WHERE id = ANY($1) AND kind = ANY($2)`, ids, kinds)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.id] = r.name
	}
	return out, nil
}

// ListItems returns a list's open rows in the order they were added, then
// its ticked ones newest first, leaving out those ticked at or before
// since (the zero time keeps every one).
func ListItems(ctx context.Context, q Querier, listID int64, since time.Time) ([]ListItem, error) {
	return QueryAll(ctx, q, "list items", scanListItem, `
		SELECT `+listItemCols+` FROM list_items
		WHERE list_id = $1 AND (ticked_at IS NULL OR ticked_at > $2)
		ORDER BY (ticked_at IS NOT NULL), ticked_at DESC NULLS FIRST, created_at, id`, listID, since)
}

// ListItemsAsAdded returns every row of one list, open or ticked, in the
// order they were added.
func ListItemsAsAdded(ctx context.Context, q Querier, listID int64) ([]ListItem, error) {
	return QueryAll(ctx, q, "list items as added", scanListItem, `
		SELECT `+listItemCols+` FROM list_items WHERE list_id = $1 ORDER BY created_at, id`, listID)
}

// ListItemGet returns one row of one list. ErrNotFound when the list has no
// such row.
func ListItemGet(ctx context.Context, q Querier, listID, itemID int64) (ListItem, error) {
	return QueryOne(ctx, q, fmt.Sprintf("get list item %d", itemID), scanListItem,
		`SELECT `+listItemCols+` FROM list_items WHERE list_id = $1 AND id = $2`, listID, itemID)
}

// ListTodoItems returns the rows given to a person on the open lists that
// tick: every open one, and those ticked in [from, to). personID narrows to
// one person; zero means everyone. In the order they were added.
func ListTodoItems(ctx context.Context, q Querier, personID int64, from, to time.Time) ([]ListItem, error) {
	return QueryAll(ctx, q, "list todo items", scanListItem, `
		SELECT `+listItemCols+` FROM list_items
		WHERE person_id IS NOT NULL AND ($1 = 0 OR person_id = $1)
		  AND (ticked_at IS NULL OR (ticked_at >= $2 AND ticked_at < $3))
		  AND list_id IN (SELECT id FROM lists WHERE archived_at IS NULL AND ticks)
		ORDER BY created_at, id`, personID, from, to)
}

// ListOpenCount is how many open rows a list has.
func ListOpenCount(ctx context.Context, q Querier, listID int64) (int, error) {
	return QueryOne(ctx, q, "count open list items", Value[int],
		`SELECT count(*)::int FROM list_items WHERE list_id = $1 AND ticked_at IS NULL`, listID)
}

// ListItemMerge adds an amount to the open merging row of the same name and
// unit (case and the space around them ignored). With two amounts it is
// their sum, capped at the most a row holds; with one, that one, the row's
// own first. Its note, label, day and person stay. ErrNotFound when there is
// no such row.
func ListItemMerge(ctx context.Context, q Querier, listID int64, name, unit string, milli *int64) (ListItem, error) {
	return QueryOne(ctx, q, "merge list item", scanListItem, `
		UPDATE list_items
		SET quantity_milli = CASE WHEN quantity_milli IS NOT NULL AND $4::bigint IS NOT NULL
		                          THEN LEAST(quantity_milli + $4::bigint, 1000000000) ELSE COALESCE(quantity_milli, $4::bigint) END
		WHERE list_id = $1 AND merges AND ticked_at IS NULL
		  AND lower(btrim(name)) = lower(btrim($2)) AND lower(btrim(unit)) = lower(btrim($3))
		RETURNING `+listItemCols, listID, name, unit, milli)
}

// ListItemInsert adds a row. ErrConflict when it merges and an open row has
// its name and unit; ErrReferenced when its list or person is not there.
func ListItemInsert(ctx context.Context, q Querier, it *ListItem, at time.Time) (ListItem, error) {
	return QueryOne(ctx, q, "insert list item", scanListItem, `
		INSERT INTO list_items (list_id, name, note, quantity_milli, unit, label, day, person_id, ref, merges, added_by_id, created_at,
		                        price_cents)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING `+listItemCols,
		it.ListID, it.Name, it.Note, it.Milli, it.Unit, it.Label, it.Day, orNull(it.PersonID), it.Ref, it.Merges, orNull(it.AddedBy), at,
		it.PriceCents)
}

// ListItemUpdate writes a row's name, note, amount, unit, label, day,
// person and price as given. ErrNotFound when the list has no such row; ErrConflict
// when it merges, is open and another open row has its name and unit now.
func ListItemUpdate(ctx context.Context, q Querier, it *ListItem) (ListItem, error) {
	return QueryOne(ctx, q, fmt.Sprintf("update list item %d", it.ID), scanListItem, `
		UPDATE list_items SET name = $3, note = $4, quantity_milli = $5, unit = $6, label = $7, day = $8, person_id = $9,
		                      price_cents = $10
		WHERE list_id = $1 AND id = $2
		RETURNING `+listItemCols,
		it.ListID, it.ID, it.Name, it.Note, it.Milli, it.Unit, it.Label, it.Day, orNull(it.PersonID), it.PriceCents)
}

// ListItemTick marks a row got. A row ticked already keeps who ticked it and
// when. ErrNotFound when the list has no such row.
func ListItemTick(ctx context.Context, q Querier, listID, itemID int64, at time.Time, by int64) error {
	return ExecOne(ctx, q, fmt.Sprintf("tick list item %d", itemID), `
		UPDATE list_items SET ticked_at = COALESCE(ticked_at, $3),
		       ticked_by_id = CASE WHEN ticked_at IS NULL THEN $4 ELSE ticked_by_id END
		WHERE list_id = $1 AND id = $2`, listID, itemID, at, orNull(by))
}

// ListItemUntick makes a row open again. ErrNotFound when the list has no
// such row; ErrConflict when it merges and an open row has its name and unit.
func ListItemUntick(ctx context.Context, q Querier, listID, itemID int64) error {
	return ExecOne(ctx, q, fmt.Sprintf("untick list item %d", itemID),
		`UPDATE list_items SET ticked_at = NULL, ticked_by_id = NULL WHERE list_id = $1 AND id = $2`, listID, itemID)
}

// ListItemDelete removes a row. ErrNotFound when the list has no such row.
func ListItemDelete(ctx context.Context, q Querier, listID, itemID int64) error {
	return ExecOne(ctx, q, fmt.Sprintf("delete list item %d", itemID),
		`DELETE FROM list_items WHERE list_id = $1 AND id = $2`, listID, itemID)
}

// ListItemsShiftOpenDays moves every open row of a list that has a day by
// days, and says how many moved. Ticked rows and rows with no day stay.
func ListItemsShiftOpenDays(ctx context.Context, tx Tx, listID int64, days int) (int, error) {
	return ExecCount(ctx, tx, fmt.Sprintf("shift list %d open days", listID), `
		UPDATE list_items SET day = day + $2::int
		WHERE list_id = $1 AND ticked_at IS NULL AND day IS NOT NULL`, listID, days)
}

// ListClearTicked removes every ticked row of a list and says how many.
func ListClearTicked(ctx context.Context, q Querier, listID int64) (int, error) {
	return ExecCount(ctx, q, "clear ticked list items",
		`DELETE FROM list_items WHERE list_id = $1 AND ticked_at IS NOT NULL`, listID)
}

// ListTidy removes a list's rows ticked at or before a time.
func ListTidy(ctx context.Context, q Querier, listID int64, before time.Time) error {
	return Exec(ctx, q, "tidy list items",
		`DELETE FROM list_items WHERE list_id = $1 AND ticked_at IS NOT NULL AND ticked_at <= $2`, listID, before)
}
