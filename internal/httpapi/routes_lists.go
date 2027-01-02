package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// listsTopic is what every list write touches. Each write also tells the
// list's own topic and its kind's module, which depend on the list, so
// kit.Lists publishes them itself (kit.Touches).
const listsTopic = home.PlatformListModule

// registerLists is the platform's lists (docs/lists.md). Any enrolled screen
// reads what it may see; who may make, change and put away a list, and who
// may add, change, tick and remove a row, is kit.Lists' rule, and a handler
// only calls it.
func (s *Server) registerLists(api huma.API) {
	huma.Register(api, kit.Op("list-lists", http.MethodGet, "/lists", "The lists", "Lists", auth.CapWall,
		kit.Describe("The lists that are not archived and whoever asks may see (Admin, Visibility), in their order. "+
			"A list someone may not see is left out and its address answers 404.")), s.listLists)
	huma.Register(api, kit.Op("make-list", http.MethodPost, "/lists", "Make a list", "Lists", auth.CapWall,
		kit.Status(http.StatusCreated),
		kit.Describe("A parent's; anyone else is answered parent_needed. It is the platform's own kind, lists.made, and "+
			"merges same name and unit exactly when it uses amount. Not for everyone, it is seen by its person and the "+
			"parents, or the parents alone on the family's."),
		kit.Touches(listsTopic, "visibility")), s.makeList)
	huma.Register(api, kit.Op("change-list", http.MethodPatch, "/lists/{id}", "Change a list", "Lists", auth.CapWall,
		kit.Describe("A parent's; only what is sent changes. Adding a field is always fine; taking one away is a 422 "+
			"while an open row carries it. A list its module keeps is a 409 for everyone."),
		kit.Touches(listsTopic, "visibility")), s.changeList)
	huma.Register(api, kit.Op("put-away-list", http.MethodDelete, "/lists/{id}", "Put a list away", "Lists", auth.CapWall,
		kit.Status(http.StatusNoContent),
		kit.Describe("A parent's. The list and its rows are kept and it leaves every list read. A list its module keeps "+
			"is a 409 for everyone."),
		kit.Touches(listsTopic)), s.putAwayList)
	huma.Register(api, kit.Op("get-list", http.MethodGet, "/lists/{id}", "A list and its rows", "Lists", auth.CapWall,
		kit.Describe("The open rows in the order they were added, then the ticked ones, newest first.")), s.getList)
	huma.Register(api, kit.Op("add-list-item", http.MethodPost, "/lists/{id}/items", "Add a row to a list", "Lists", auth.CapWall,
		kit.Status(http.StatusCreated),
		kit.Describe("Answers 201 with the new row. On a list that merges, an open row with the same name and unit (case "+
			"and the space around them ignored) gains this amount instead, and that answers 200 with it. A field the list "+
			"does not use is a 422. 409 when the list is full."),
		kit.Touches(listsTopic)), s.addListItem)
	huma.Register(api, kit.Op("change-list-item", http.MethodPatch, "/lists/{id}/items/{itemId}", "Change a row", "Lists", auth.CapWall,
		kit.Describe("Only what is sent changes. A parent may, and so may the person who added the row while it is open; "+
			"anyone else is answered parent_needed."),
		kit.Touches(listsTopic)), s.changeListItem)
	huma.Register(api, kit.Op("tick-list-item", http.MethodPut, "/lists/{id}/items/{itemId}/done", "Tick a row off", "Lists", auth.CapWall,
		kit.Status(http.StatusNoContent),
		kit.Describe("Marks the row done, by the person signed in. Whoever may add to the list may, and on a row given to "+
			"a person, that person or a parent (docs/visibility.md, Lists). 204 when it is ticked already. 409 when the list "+
			"does not tick."),
		kit.Touches(listsTopic)), s.tickListItem)
	huma.Register(api, kit.Op("untick-list-item", http.MethodDelete, "/lists/{id}/items/{itemId}/done", "Put a row back", "Lists", auth.CapWall,
		kit.Status(http.StatusNoContent),
		kit.Describe("Makes a ticked row open again; who may is who may tick. 409 when the list is full, or when it merges and an open row has the "+
			"same name and unit. 204 when it is open already."),
		kit.Touches(listsTopic)), s.untickListItem)
	huma.Register(api, kit.Op("remove-list-item", http.MethodDelete, "/lists/{id}/items/{itemId}", "Take a row off a list", "Lists", auth.CapWall,
		kit.Status(http.StatusNoContent),
		kit.Describe("A parent may, and so may the person who added the row while it is open; anyone else is answered "+
			"parent_needed."),
		kit.Touches(listsTopic)), s.removeListItem)
	huma.Register(api, kit.Op("clear-list", http.MethodDelete, "/lists/{id}/done", "Clear a list's ticked rows", "Lists", auth.CapWall,
		kit.Describe("A parent's; anyone else is answered parent_needed. Answers how many went."),
		kit.Touches(listsTopic)), s.clearList)
}

type listID struct {
	ID int64 `path:"id" minimum:"1"`
}

type listItemID struct {
	ID     int64 `path:"id" minimum:"1"`
	ItemID int64 `path:"itemId" minimum:"1"`
}

type listsOutput struct{ Body wire.ListSummaries }

type listDetailOutput struct{ Body wire.ListDetail }

type listItemOutput struct {
	Status int `json:"-"`
	Body   wire.ListItem
}

type listsClearedOutput struct{ Body wire.ListsCleared }

func (s *Server) listLists(ctx context.Context, _ *struct{}) (*listsOutput, error) {
	views, err := kit.Lists(s.home).ByKind(ctx, "")
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := wire.ListSummaries{Lists: make([]wire.ListSummary, 0, len(views))}
	for i := range views {
		out.Lists = append(out.Lists, toWireListSummary(&views[i]))
	}
	return &listsOutput{Body: out}, nil
}

func (s *Server) getList(ctx context.Context, in *listID) (*listDetailOutput, error) {
	v, items, err := kit.Lists(s.home).Items(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	local, err := home.LocalNow(ctx, s.home)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := wire.ListDetail{ListSummary: toWireListSummary(&v), Items: make([]wire.ListItem, 0, len(items))}
	for i := range items {
		out.Items = append(out.Items, toWireListItem(ctx, local.Loc, &v.List, &items[i]))
	}
	return &listDetailOutput{Body: out}, nil
}

type listSummaryOutput struct {
	Status int `json:"-"`
	Body   wire.ListSummary
}

type makeListInput struct{ Body wire.MakeList }

func (s *Server) makeList(ctx context.Context, in *makeListInput) (*listSummaryOutput, error) {
	b := &in.Body
	m := kit.MakeList{
		Name: b.Name, Kind: home.PlatformMadeKind, WhoAdds: whoAddsFromWire(b.WhoAdds), Fields: listFieldsFromWire(b.Fields),
		Ticks: true, IsOnPlus: b.IsOnPlus, HasPage: b.HasPage,
	}
	if b.PersonID != nil {
		m.PersonID = *b.PersonID
	}
	m.Audience = kit.ListAudience(b.IsForEveryone, m.PersonID)
	lists := kit.Lists(s.home)
	made, err := lists.Make(ctx, &m)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	v, err := lists.Get(ctx, made.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &listSummaryOutput{Status: http.StatusCreated, Body: toWireListSummary(&v)}, nil
}

type changeListInput struct {
	ID   int64 `path:"id" minimum:"1"`
	Body wire.ChangeList
}

func (s *Server) changeList(ctx context.Context, in *changeListInput) (*listSummaryOutput, error) {
	b := &in.Body
	e := kit.ListEdit{
		Name: b.Name, ForEveryone: b.IsForEveryone, PersonID: b.PersonID, ClearPerson: b.ClearPerson,
		IsOnPlus: b.IsOnPlus, HasPage: b.HasPage,
	}
	if b.Fields != nil {
		e.Fields = kit.Ptr(listFieldsFromWire(b.Fields))
	}
	if b.WhoAdds != nil {
		e.WhoAdds = kit.Ptr(whoAddsFromWire(*b.WhoAdds))
	}
	v, err := kit.Lists(s.home).Edit(ctx, in.ID, &e)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &listSummaryOutput{Status: http.StatusOK, Body: toWireListSummary(&v)}, nil
}

func (s *Server) putAwayList(ctx context.Context, in *listID) (*struct{}, error) {
	if err := kit.Lists(s.home).Archive(ctx, in.ID); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return nil, nil
}

// whoAddsFromWire is the wire's who adds as the store keeps it.
func whoAddsFromWire(w string) string {
	if w == "signedIn" {
		return store.ListAddSignedIn
	}
	return w
}

// whoAddsToWire is the store's who adds as the wire sends it.
func whoAddsToWire(w string) string {
	if w == store.ListAddSignedIn {
		return "signedIn"
	}
	return w
}

// listFieldsFromWire is the wire's fields as the kit names them.
func listFieldsFromWire(in []string) []home.ListField {
	out := make([]home.ListField, 0, len(in))
	for _, f := range in {
		out = append(out, home.ListField(f))
	}
	return out
}

type addListItemInput struct {
	ID   int64 `path:"id" minimum:"1"`
	Body wire.AddListItem
}

func (s *Server) addListItem(ctx context.Context, in *addListItemInput) (*listItemOutput, error) {
	b := &in.Body
	r := kit.ListRow{
		Name: b.Name, Note: deref(b.Note), Amount: deref(b.Amount), Unit: deref(b.Unit), Label: deref(b.Label),
		PriceCents: b.PriceCents,
	}
	if b.PersonID != nil {
		r.PersonID = *b.PersonID
	}
	if b.Day != nil {
		d, err := kit.ParseDate("day", *b.Day)
		if err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
		r.Day = &d
	}
	it, merged, err := kit.Lists(s.home).Add(ctx, in.ID, &r)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	status := http.StatusCreated
	if merged {
		status = http.StatusOK
	}
	return s.listItemAnswer(ctx, in.ID, status, &it)
}

type changeListItemInput struct {
	ID     int64 `path:"id" minimum:"1"`
	ItemID int64 `path:"itemId" minimum:"1"`
	Body   wire.ChangeListItem
}

func (s *Server) changeListItem(ctx context.Context, in *changeListItemInput) (*listItemOutput, error) {
	b := &in.Body
	c := kit.ListChange{
		Name: b.Name, Note: b.Note, Amount: b.Amount, Unit: b.Unit, Label: b.Label, PersonID: b.PersonID,
		PriceCents: b.PriceCents, ClearDay: b.ClearDay, ClearPerson: b.ClearPerson, ClearPrice: b.ClearPrice,
	}
	if b.Day != nil {
		d, err := kit.ParseDate("day", *b.Day)
		if err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
		c.Day = &d
	}
	it, err := kit.Lists(s.home).Change(ctx, in.ID, in.ItemID, &c)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return s.listItemAnswer(ctx, in.ID, http.StatusOK, &it)
}

// listItemAnswer is a row just written, with what the reader may do to it.
func (s *Server) listItemAnswer(ctx context.Context, id int64, status int, it *store.ListItem) (*listItemOutput, error) {
	v, err := kit.Lists(s.home).Get(ctx, id)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	local, err := home.LocalNow(ctx, s.home)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &listItemOutput{Status: status, Body: toWireListItem(ctx, local.Loc, &v.List, it)}, nil
}

func (s *Server) tickListItem(ctx context.Context, in *listItemID) (*struct{}, error) {
	if err := kit.Lists(s.home).Tick(ctx, in.ID, in.ItemID); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return nil, nil
}

func (s *Server) untickListItem(ctx context.Context, in *listItemID) (*struct{}, error) {
	if err := kit.Lists(s.home).Untick(ctx, in.ID, in.ItemID); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return nil, nil
}

func (s *Server) removeListItem(ctx context.Context, in *listItemID) (*struct{}, error) {
	if err := kit.Lists(s.home).Remove(ctx, in.ID, in.ItemID); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return nil, nil
}

func (s *Server) clearList(ctx context.Context, in *listID) (*listsClearedOutput, error) {
	n, err := kit.Lists(s.home).Clear(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &listsClearedOutput{Body: wire.ListsCleared{Removed: n}}, nil
}

func toWireListSummary(v *kit.ListView) wire.ListSummary {
	fields := v.Fields()
	out := wire.ListSummary{
		ID: v.ID, Name: v.Name, Kind: v.Kind.Key, Fields: make([]string, 0, len(fields)),
		Ticks: v.Ticks, IsOnPlus: v.IsOnPlus, HasPage: v.HasPage, CanAdd: v.CanAdd, CanEdit: v.CanEdit, Left: v.Left,
	}
	if v.CanEdit {
		// Only for the one who may change it: a kid learns neither.
		out.WhoAdds = kit.Ptr(whoAddsToWire(v.WhoAdds))
		out.IsForEveryone = kit.Ptr(v.ForEveryone)
	}
	for _, f := range fields {
		out.Fields = append(out.Fields, string(f))
	}
	if v.PersonID != 0 {
		out.PersonID = kit.Ptr(v.PersonID)
	}
	if v.Uses(home.ListLabel) && v.Kind.LabelName != "" {
		out.LabelName = kit.Ptr(v.Kind.LabelName)
	}
	if v.Totals != nil {
		out.Totals = &wire.ListTotals{OpenCents: v.Totals.OpenCents, DoneCents: v.Totals.DoneCents}
	}
	return out
}

// toWireListItem is a row for the reader; loc is the household's zone,
// which says on what day a ticked row was done.
func toWireListItem(ctx context.Context, loc *time.Location, l *store.List, it *store.ListItem) wire.ListItem {
	out := wire.ListItem{
		ID: it.ID, Name: it.Name, Note: nonEmpty(it.Note), Unit: nonEmpty(it.Unit), Label: nonEmpty(it.Label),
		IsDone: it.TickedAt != nil, CanTick: kit.CanTick(ctx, l, it), CanRemove: kit.CanRemove(ctx, it),
	}
	if it.Milli != nil {
		out.Amount = kit.Ptr(kit.AmountText(*it.Milli))
	}
	if it.Day != nil {
		out.Day = kit.Ptr(it.Day.String())
	}
	out.PersonID = nonZero(it.PersonID)
	out.PriceCents = it.PriceCents
	out.AddedBy = nonZero(it.AddedBy)
	out.TickedBy = nonZero(it.TickedBy)
	if it.TickedAt != nil {
		out.DoneOn = kit.Ptr(dates.In(*it.TickedAt, loc).String())
	}
	return out
}

// nonEmpty is a string as a pointer, nil when it is empty.
func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// nonZero is an id as a pointer, nil when it is 0.
func nonZero(id int64) *int64 {
	if id == 0 {
		return nil
	}
	return &id
}

// deref is a string pointer as a string, "" when it is nil.
func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
