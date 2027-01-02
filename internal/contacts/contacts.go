// Package contacts is the People module: someone outside the house the family
// keeps dates for, a contact, with their birthdays, anniversaries and other
// days. A contact is its own type: never a person of the household, never in
// a picker, never given a task. Only parents add, change and remove one.
// Dates show to everyone, the bare wall too, on the list, the calendar and
// Today, except a contact a parent marks "Only parents see", which a reader
// who is not a parent is never sent. docs/people.md is the module's page.
package contacts

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// ID is the module's id, its topic and the start of its thing.
const ID = "contacts"

const (
	eventAdded   = ID + ".added"
	eventChanged = ID + ".changed"
	eventRemoved = ID + ".removed"

	// allThing is the whole module as one thing, open to start, which a
	// parent can keep to the parents in Admin.
	allThing = ID + ".all"

	// maxDates is the most dates one contact keeps.
	maxDates = 20
)

// Service is the module's service.
type Service struct {
	deps home.Deps
}

// New returns the module's service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

var (
	_ home.Visibles        = (*Service)(nil)
	_ home.DateContributor = (*Service)(nil)
)

// Things is the module as one thing. A contact is not a thing of its own:
// its "Only parents see" mark is its own data, read in visible.
func (s *Service) Things(context.Context) ([]home.Thing, error) {
	return []home.Thing{{ID: allThing, Name: "People", Open: true}}, nil
}

// visible is the contacts of rows a viewer may see, in order. It is the one
// place that decides: every read and the calendar's dates go through it. A
// parent sees every contact. Anyone else sees none when a parent has kept
// contacts.all to the parents, and never one marked isParentsOnly.
func (s *Service) visible(ctx context.Context, viewer auth.Principal, rows []contactRow) ([]contactRow, error) {
	if viewer.Parent() {
		return rows, nil
	}
	sight, err := kit.SeesAs(ctx, s.deps.DB, viewer)
	if err != nil {
		return nil, fmt.Errorf("contacts: who sees: %w", err)
	}
	if !sight.Can(true, allThing) {
		return nil, nil
	}
	return slices.DeleteFunc(rows, func(c contactRow) bool { return c.isParentsOnly }), nil
}

// Routes are the module's endpoints.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("list-people-contacts", http.MethodGet, "/contacts",
		"The contacts the reader may see, by their soonest date", "People", auth.CapWall,
		kit.Describe("A reader who is not a parent gets no contact marked isParentsOnly, and none at all when a "+
			"parent has kept People to the parents.")), s.list)
	huma.Register(api, kit.Op("get-people-contact", http.MethodGet, "/contacts/{id}",
		"One contact with its dates", "People", auth.CapWall,
		kit.Describe("404 when the reader may not see it. details and touch are sent to a parent signed in as a person "+
			"only, and are absent for anyone else. projects holds only the projects the reader may see.")), s.get)
	huma.Register(api, kit.Op("add-people-contact", http.MethodPost, "/contacts",
		"Add a contact", "People", auth.CapParent, kit.Status(http.StatusCreated),
		kit.Describe("Parents only. 422 for a label on a birthday or an anniversary, an other date without one, a day "+
			"the month does not have, February 29 in a year that has none, or a year after this one."),
		kit.Tells(eventAdded, ID, "calendar", "today")), s.add)
	huma.Register(api, kit.Op("change-people-contact", http.MethodPatch, "/contacts/{id}",
		"Rename a contact, change its line or who sees it", "People", auth.CapParent,
		kit.Describe("Parents only; everyWeeks and clearEveryWeeks a parent signed in as a person only (403 for a "+
			"service token). 422 for a clear flag beside its field, or relatedTo that is not an active person of "+
			"the household."),
		kit.Tells(eventChanged, ID, "calendar", "today")), s.change)
	huma.Register(api, kit.Op("set-people-contact-dates", http.MethodPut, "/contacts/{id}/dates",
		"Save a contact's whole list of dates", "People", auth.CapParent,
		kit.Describe("Parents only. The list sent replaces the one kept, in one save. 422 as for adding."),
		kit.Tells(eventChanged, ID, "calendar", "today")), s.setDates)
	huma.Register(api, kit.Op("set-people-contact-details", http.MethodPut, "/contacts/{id}/details",
		"Save a contact's whole private part", "People", auth.CapParent,
		kit.Describe("A parent signed in as a person only; a service token is refused (403). The part sent replaces "+
			"the one kept, in one save, and a field left out or empty is cleared. The values are never logged or told."),
		kit.Tells(eventChanged, ID)), s.setDetails)
	huma.Register(api, kit.Op("remove-people-contact", http.MethodDelete, "/contacts/{id}",
		"Remove a contact, its dates and its gift ideas", "People", auth.CapParent, kit.Status(http.StatusNoContent),
		kit.Describe("Parents only. The gift list goes with it, rows and all, and it is taken off every project it "+
			"was coming to."),
		kit.Tells(eventRemoved, ID, "calendar", "today", kit.ListsTopic, "projects")), s.remove)
	s.touchRoutes(api)
	s.giftRoutes(api)
}

type listOutput struct {
	Body wire.PeopleContactList
}

func (s *Service) list(ctx context.Context, _ *struct{}) (*listOutput, error) {
	rows, err := listContacts(ctx, s.deps.DB)
	if err == nil {
		rows, err = s.visible(ctx, auth.From(ctx), rows)
	}
	var local home.Local
	if err == nil {
		local, err = home.LocalNow(ctx, s.deps)
	}
	var names map[int64]string
	if err == nil {
		names, err = s.names(ctx)
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := make([]wire.PeopleContact, len(rows))
	for i := range rows {
		out[i] = contactFor(&rows[i], local.Today, names)
	}
	// By the soonest coming date, then name; a contact with no dates last.
	slices.SortStableFunc(out, func(a, b wire.PeopleContact) int {
		switch {
		case a.Next == nil && b.Next == nil:
			return 0
		case a.Next == nil:
			return 1
		case b.Next == nil:
			return -1
		}
		return cmp.Compare(a.Next.DaysAway, b.Next.DaysAway)
	})
	return &listOutput{Body: wire.PeopleContactList{Contacts: out}}, nil
}

type contactOutput struct {
	Body wire.PeopleContact
}

// seesDetails reports whether a reader is sent a contact's private part: a
// parent signed in as themselves, by PIN or through the proxy. A device, a
// kid and a service token of any scope never are.
func seesDetails(p auth.Principal) bool {
	return (p.Kind == auth.KindPIN || p.Kind == auth.KindSSO) && p.Role == auth.RoleParent
}

// names is each active household person's name, by id: the rule GET /people
// follows, which sends them to every reader. An inactive person is not
// named, so a contact related to one shows its typed line.
func (s *Service) names(ctx context.Context) (map[int64]string, error) {
	people, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("contacts: the household: %w", err)
	}
	out := make(map[int64]string, len(people))
	for i := range people {
		out[people[i].ID] = people[i].Name
	}
	return out, nil
}

// read is one contact as the caller may see it, or store.ErrNotFound when
// it is not there or they may not see it. Its private part is read only
// here, and only for a reader seesDetails allows.
func (s *Service) read(ctx context.Context, q store.Querier, id int64) (*contactOutput, error) {
	c, err := getContact(ctx, q, id)
	if err != nil {
		return nil, err
	}
	seen, err := s.visible(ctx, auth.From(ctx), []contactRow{c})
	if err != nil {
		return nil, err
	}
	if len(seen) == 0 {
		return nil, fmt.Errorf("contacts: contact %d: %w", id, store.ErrNotFound)
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, err
	}
	names, err := s.names(ctx)
	if err != nil {
		return nil, err
	}
	out := &contactOutput{Body: contactFor(&seen[0], local.Today, names)}
	if out.Body.Projects, err = s.comingTo(ctx, id); err != nil {
		return nil, err
	}
	if seesDetails(auth.From(ctx)) {
		d, err := getDetails(ctx, q, id)
		if err != nil {
			return nil, err
		}
		out.Body.Details = &wire.PeopleDetails{Phone: d.phone, Email: d.email, Address: d.address, Notes: d.notes}
		if out.Body.Touch, err = getTouch(ctx, q, id, local.Today); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *Service) get(ctx context.Context, in *kit.IDPath) (*contactOutput, error) {
	out, err := s.read(ctx, s.deps.DB, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

// contactFor is a contact on the wire, its next date counted from today,
// with names the active household people by id.
func contactFor(c *contactRow, today dates.Date, names map[int64]string) wire.PeopleContact {
	out := wire.PeopleContact{
		ID: c.id, Name: c.name, Who: c.who, IsParentsOnly: c.isParentsOnly,
		Group: c.group, AsTheir: c.asTheir, Likes: c.likes, Allergies: c.allergies, GiftListID: c.giftListID,
		Dates: make([]wire.PeopleDate, len(c.dates)),
	}
	if c.relatedTo != nil {
		if name, ok := names[*c.relatedTo]; ok {
			out.RelatedTo = c.relatedTo
			if c.asTheir != nil {
				who := firstName(name) + "'s " + *c.asTheir
				out.Who = &who
			}
		}
	}
	for i := range c.dates {
		d := &c.dates[i]
		out.Dates[i] = wire.PeopleDate{ID: d.id, Kind: d.kind, Label: d.label, Month: d.month, Day: d.day, Year: d.year}
	}
	if d, day, ok := c.soonest(today); ok {
		out.Next = &wire.PeopleNextDate{
			DateID: d.id, Kind: d.kind, Label: d.label, Date: day.String(), DaysAway: day.Sub(today),
		}
		if years, ok := d.yearsOn(day); ok {
			out.Next.Years = &years
		}
	}
	return out
}

// firstName is the first word of a household person's name.
func firstName(name string) string {
	if f := strings.Fields(name); len(f) > 0 {
		return f[0]
	}
	return name
}

// trimmed is a typed line with its spaces taken off, nil when nothing is
// left.
func trimmed(v *string) *string {
	if v == nil {
		return nil
	}
	t := strings.TrimSpace(*v)
	if t == "" {
		return nil
	}
	return &t
}

// household checks that a contact is related to an active household person.
func (s *Service) household(ctx context.Context, id *int64) error {
	if id == nil {
		return nil
	}
	p, err := s.deps.DB.PersonGet(ctx, *id)
	if errors.Is(err, store.ErrNotFound) || (err == nil && !p.Active) {
		return kit.Invalid("Pick someone in the household.")
	}
	if err != nil {
		return fmt.Errorf("contacts: the related person: %w", err)
	}
	return nil
}

// datesFrom checks the dates a parent sent and returns them as rows.
func datesFrom(in []wire.PeopleDateInput, today dates.Date) ([]dateRow, error) {
	if len(in) > maxDates {
		return nil, kit.Invalid(fmt.Sprintf("A contact keeps at most %d dates.", maxDates))
	}
	out := make([]dateRow, len(in))
	for i := range in {
		d := &in[i]
		switch {
		case d.Kind == "other" && d.Label == nil:
			return nil, kit.Invalid("Give an other date a label.")
		case d.Kind != "other" && d.Label != nil:
			return nil, kit.Invalid("Only an other date has a label.")
		case d.Day > daysIn(d.Month):
			return nil, kit.Invalid("That month does not have that day.")
		case d.Year != nil && *d.Year > today.Year:
			return nil, kit.Invalid("A date's year cannot be after this year.")
		case d.Year != nil && d.Month == 2 && d.Day == 29 && !leap(*d.Year):
			return nil, kit.Invalid("That year has no February 29.")
		}
		out[i] = dateRow{kind: d.Kind, label: d.Label, month: d.Month, day: d.Day, year: d.Year}
	}
	return out, nil
}

type addInput struct {
	Body wire.PeopleContactInput
}

func (s *Service) add(ctx context.Context, in *addInput) (*contactOutput, error) {
	out, err := s.addContact(ctx, &in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

func (s *Service) addContact(ctx context.Context, in *wire.PeopleContactInput) (*contactOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, err
	}
	rows, err := datesFrom(in.Dates, local.Today)
	if err != nil {
		return nil, err
	}
	if err := s.household(ctx, in.RelatedTo); err != nil {
		return nil, err
	}
	by, _ := kit.Actor(ctx)
	c := newContact{
		name: in.Name, who: in.Who, isParentsOnly: in.IsParentsOnly, addedBy: by, dates: rows,
		group: in.Group, relatedTo: in.RelatedTo, asTheir: trimmed(in.AsTheir),
		likes: trimmed(in.Likes), allergies: trimmed(in.Allergies),
	}
	var out *contactOutput
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		id, err := insertContact(ctx, tx, &c, s.deps.Clock.Now())
		if err != nil {
			return err
		}
		out, err = s.read(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("contacts: add: %w", err)
	}
	s.record(ctx, "add", in.Name, "Added "+in.Name)
	return out, nil
}

type changeInput struct {
	kit.IDPath
	Body wire.PeopleContactChange
}

func (s *Service) change(ctx context.Context, in *changeInput) (*contactOutput, error) {
	b := &in.Body
	for _, c := range []struct {
		clear, set bool
		name       string
	}{
		{b.ClearWho, b.Who != nil, "who"},
		{b.ClearGroup, b.Group != nil, "group"},
		{b.ClearRelatedTo, b.RelatedTo != nil, "relatedTo"},
		{b.ClearAsTheir, b.AsTheir != nil, "asTheir"},
		{b.ClearLikes, b.Likes != nil, "likes"},
		{b.ClearAllergies, b.Allergies != nil, "allergies"},
	} {
		if c.clear && c.set {
			return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("Send "+c.name+" or its clear flag, not both."))
		}
	}
	if b.EveryWeeks != nil && b.ClearEveryWeeks {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("Send everyWeeks or its clear flag, not both."))
	}
	touchesRhythm := b.EveryWeeks != nil || b.ClearEveryWeeks
	if touchesRhythm && !seesDetails(auth.From(ctx)) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Forbidden("Only a parent can change this."))
	}
	if err := s.household(ctx, b.RelatedTo); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var out *contactOutput
	var before string
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		old, err := getContact(ctx, tx, in.ID)
		if err != nil {
			return err
		}
		before = old.name
		ch := contactChange{
			name: b.Name, who: b.Who, clearWho: b.ClearWho, isParentsOnly: b.IsParentsOnly,
			group: b.Group, clearGroup: b.ClearGroup, relatedTo: b.RelatedTo, clearRelated: b.ClearRelatedTo,
			asTheir: trimmed(b.AsTheir), clearAsTheir: b.ClearAsTheir || (b.AsTheir != nil && trimmed(b.AsTheir) == nil),
			likes: trimmed(b.Likes), clearLikes: b.ClearLikes || (b.Likes != nil && trimmed(b.Likes) == nil),
			allergies:    trimmed(b.Allergies),
			clearAllergy: b.ClearAllergies || (b.Allergies != nil && trimmed(b.Allergies) == nil),
		}
		if err := updateContact(ctx, tx, in.ID, &ch, s.deps.Clock.Now()); err != nil {
			return err
		}
		if touchesRhythm {
			if err := setEveryWeeks(ctx, tx, in.ID, b.EveryWeeks, s.deps.Clock.Now()); err != nil {
				return err
			}
		}
		out, err = s.read(ctx, tx, in.ID)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("contacts: change %d: %w", in.ID, err))
	}
	title := "Changed " + out.Body.Name
	if out.Body.Name != before {
		title = "Renamed " + before + " to " + out.Body.Name
	}
	s.record(ctx, "change", out.Body.Name, title)
	return out, nil
}

type datesInput struct {
	kit.IDPath
	Body wire.PeopleDatesInput
}

func (s *Service) setDates(ctx context.Context, in *datesInput) (*contactOutput, error) {
	out, err := s.saveDates(ctx, in.ID, in.Body.Dates)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	s.record(ctx, "dates", out.Body.Name, "Saved "+out.Body.Name+"'s dates")
	return out, nil
}

func (s *Service) saveDates(ctx context.Context, id int64, in []wire.PeopleDateInput) (*contactOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, err
	}
	rows, err := datesFrom(in, local.Today)
	if err != nil {
		return nil, err
	}
	var out *contactOutput
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := replaceDates(ctx, tx, id, rows, s.deps.Clock.Now()); err != nil {
			return err
		}
		out, err = s.read(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("contacts: dates of %d: %w", id, err)
	}
	return out, nil
}

type detailsInput struct {
	kit.IDPath
	Body wire.PeopleDetailsInput
}

// setDetails saves a contact's whole private part. The values go to the
// table and back to the parent who sent them, and nowhere else: the log
// line says only that the details changed, by the contact's name, and the
// event carries no body.
func (s *Service) setDetails(ctx context.Context, in *detailsInput) (*contactOutput, error) {
	if !seesDetails(auth.From(ctx)) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Forbidden("Only a parent can change this."))
	}
	b := &in.Body
	d := detailsRow{phone: trimmed(b.Phone), email: trimmed(b.Email), address: trimmed(b.Address), notes: trimmed(b.Notes)}
	var out *contactOutput
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := saveDetails(ctx, tx, in.ID, &d, s.deps.Clock.Now()); err != nil {
			return err
		}
		var err error
		out, err = s.read(ctx, tx, in.ID)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("contacts: details of %d: %w", in.ID, err))
	}
	s.record(ctx, "details", out.Body.Name, out.Body.Name+": details changed")
	return out, nil
}

func (s *Service) remove(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	var name string
	var gifts bool
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		c, err := lockContact(ctx, tx, in.ID)
		if err != nil {
			return err
		}
		name = c.name
		if err := deleteContact(ctx, tx, in.ID); err != nil {
			return err
		}
		if c.giftListID == nil {
			return nil
		}
		gifts = true
		return kit.Lists(s.deps).RemoveTx(ctx, tx, *c.giftListID)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("contacts: remove %d: %w", in.ID, err))
	}
	title := "Removed " + name
	if gifts {
		title += " with its gift ideas"
	}
	s.record(ctx, "remove", name, title)
	return nil, nil
}

// record writes a parent's change into Admin's log, by the contact's name.
// A line that will not write is logged and not answered as a failure: the
// change is kept.
func (s *Service) record(ctx context.Context, kind, name, title string) {
	err := kit.Record(context.WithoutCancel(ctx), s.deps, kit.Entry{
		Source: kit.SourceAPI, Module: ID, Kind: kind, Subject: name, Title: title,
	})
	if err != nil {
		kit.Log(ctx, s.deps.Log).Error("contacts: could not write the log line", "error", err)
	}
}

// Dates are the dates of the contacts the viewer may see, from from to to,
// each a whole day of kind special_date on the calendar and Today.
func (s *Service) Dates(ctx context.Context, from, to dates.Date, viewer auth.Principal) ([]home.Event, error) {
	rows, err := listContacts(ctx, s.deps.DB)
	if err == nil {
		rows, err = s.visible(ctx, viewer, rows)
	}
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, fmt.Errorf("contacts: dates: %w", err)
	}
	var out []home.Event
	for i := range rows {
		c := &rows[i]
		for j := range c.dates {
			d := &c.dates[j]
			for _, day := range d.between(from, to) {
				e := home.Event{
					ID:    "contact-date-" + strconv.FormatInt(d.id, 10) + "-" + strconv.Itoa(day.Year),
					Title: titleOf(c.name, d), Start: day.Start(local.Loc), End: day.AddDays(1).Start(local.Loc),
					AllDay: true, Family: true, ShowInWeek: true, Display: "normal", Kind: "special_date",
					PersonIDs: []int64{}, DayLabel: day.Long(), Page: "/people/" + strconv.FormatInt(c.id, 10),
				}
				e.TimeLabel, e.StartLabel = dates.WhenWords(e.Start, e.End, e.AllDay)
				out = append(out, e)
			}
		}
	}
	return out, nil
}

// titleOf is what the calendar calls a contact's date: "Rose's birthday".
func titleOf(name string, d *dateRow) string {
	switch d.kind {
	case "birthday":
		return name + "'s birthday"
	case "anniversary":
		return name + "'s anniversary"
	}
	if d.label == nil {
		return name
	}
	return name + ": " + *d.label
}
