package httpapi

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/kit"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerPeople wires the household's people, their PINs, and the pillars.
func (s *Server) registerPeople(api huma.API) {
	huma.Register(api, kit.Op("list-people", http.MethodGet, "/people", "The household, as every screen shows it",
		"People", auth.CapWall, kit.Describe("Active people in sort order, each with how many of today's todos they "+
			"have left.")), s.listPeople)
	huma.Register(api, kit.Op("list-people-details", http.MethodGet, "/people/details", "The household, as Admin shows it",
		"People", auth.CapParent), s.listPeopleDetails)
	huma.Register(api, kit.Op("create-person", http.MethodPost, "/people", "Add a person", "People", auth.CapParent,
		kit.Status(http.StatusCreated), kit.Tells("person.created", "people")), s.createPerson)
	huma.Register(api, kit.Op("update-person", http.MethodPut, "/people/{id}", "Change a person", "People", auth.CapParent,
		kit.Describe("Any parent signed in as a person may change anyone's role or sign-in name; an admin token may not for a parent who has a PIN (403). "+
			"Answers 409 when no active parent could sign in after it."),
		// dashboard: a role or a locked page changes who may arrange a board (canArrange).
		kit.Tells("person.updated", "people", "dashboard")),
		s.updatePerson)
	huma.Register(api, kit.Op("delete-person", http.MethodDelete, "/people/{id}", "Remove a person", "People",
		auth.CapParent, kit.Describe("Answers 409 when something still belongs to them (set them inactive instead), or when no active parent could sign in after it."), kit.Tells("person.deleted", "people")),
		s.deletePerson)
	huma.Register(api, kit.Op("set-person-pin", http.MethodPut, "/people/{id}/pin", "Set a person's PIN", "People",
		auth.CapParent, kit.NeedsPIN(kit.EveryTime), kit.Describe("Any parent signed in as a person may set anyone's PIN; an admin token may not for a parent who has one (403)."), kit.Tells("person.updated", "people")),
		s.setPersonPin)
	huma.Register(api, kit.Op("clear-person-pin", http.MethodDelete, "/people/{id}/pin", "Remove a person's PIN", "People",
		auth.CapParent, kit.NeedsPIN(kit.EveryTime), kit.Describe("Any parent signed in as a person may remove anyone's PIN; an admin token may not for a parent (403). "+
			"Answers 409 when no active parent could sign in after it."), kit.Tells("person.updated", "people")),
		s.clearPersonPin)

	huma.Register(api, kit.Op("list-pillars", http.MethodGet, "/pillars", "The pillars goals hang from", "Goals",
		auth.CapWall), s.listPillars)
}

func toWirePerson(p *store.Person, left int) wire.Person {
	return wire.Person{
		ID: p.ID, Name: p.Name, Initial: p.Initial, Color: p.Color, Role: p.Role,
		SortOrder: p.SortOrder, HasPin: p.HasPin(), LeftCount: left,
	}
}

func toWirePersonDetail(p *store.Person) wire.PersonDetail {
	return wire.PersonDetail{
		ID: p.ID, Name: p.Name, Initial: p.Initial, Color: p.Color, Role: p.Role,
		Birthday: kit.DatePtr(p.Birthday), SSOSubject: p.SSOSubject, HasPin: p.HasPin(),
		SortOrder: p.SortOrder, Active: p.Active, BoardLocked: p.BoardLocked,
	}
}

type peopleOutput struct {
	Body wire.PersonList
}

func (s *Server) listPeople(ctx context.Context, _ *struct{}) (*peopleOutput, error) {
	people, err := s.db.PeopleList(ctx, true)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	local, err := home.LocalNow(ctx, s.home)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	left, err := home.LeftCounts(ctx, s.home, local.Today, auth.From(ctx))
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := &peopleOutput{Body: wire.PersonList{People: make([]wire.Person, 0, len(people))}}
	for i := range people {
		out.Body.People = append(out.Body.People, toWirePerson(&people[i], left[people[i].ID]))
	}
	return out, nil
}

type peopleDetailsOutput struct {
	Body wire.PersonDetailList
}

func (s *Server) listPeopleDetails(ctx context.Context, _ *struct{}) (*peopleDetailsOutput, error) {
	people, err := s.db.PeopleList(ctx, false)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := &peopleDetailsOutput{Body: wire.PersonDetailList{People: make([]wire.PersonDetail, 0, len(people))}}
	for i := range people {
		out.Body.People = append(out.Body.People, toWirePersonDetail(&people[i]))
	}
	return out, nil
}

type personDetailOutput struct {
	Body wire.PersonDetail
}

// personParams turns the request body into store params: the birthday
// parsed, and a blank sign-in name stored as none (the column holds 1 to 120
// characters or NULL).
func personParams(in wire.PersonInput) (store.PersonParams, error) {
	p := store.PersonParams{
		Name:        strings.TrimSpace(in.Name),
		Initial:     strings.TrimSpace(in.Initial),
		Color:       in.Color,
		Role:        in.Role,
		SortOrder:   in.SortOrder,
		Active:      in.Active,
		BoardLocked: in.BoardLocked,
	}
	if p.Name == "" {
		return store.PersonParams{}, kit.Invalid("name cannot be blank")
	}
	if p.Initial == "" {
		return store.PersonParams{}, kit.Invalid("initial cannot be blank")
	}
	if in.Birthday != nil {
		birthday, err := kit.ParseDate("birthday", *in.Birthday)
		if err != nil {
			return store.PersonParams{}, err
		}
		p.Birthday = &birthday
	}
	if in.SSOSubject != nil {
		if subject := strings.TrimSpace(*in.SSOSubject); subject != "" {
			p.SSOSubject = &subject
		}
	}
	return p, nil
}

// personPayload is the webhook body for person.created and person.updated.
type personPayload struct {
	PersonID int64  `json:"personId"`
	Name     string `json:"name"`
	Role     string `json:"role"`
}

// colorTaken gives the clash over a color or a name its own sentence and
// problem type, so a screen puts it under the right field without reading the
// words: a color says whose something is, so two people never share one, and a
// name is how they are told apart. Any other error passes through.
func colorTaken(err error) error {
	switch {
	case errors.Is(err, store.ErrColorTaken):
		return kit.RefuseAs("color_taken", "Someone else is already that color.")
	case errors.Is(err, store.ErrPersonNameTaken):
		return kit.RefuseAs("name_taken", "Someone already has that name.")
	}
	return err
}

type createPersonInput struct {
	Body wire.PersonInput
}

func (s *Server) createPerson(ctx context.Context, in *createPersonInput) (*personDetailOutput, error) {
	params, err := personParams(in.Body)
	if err != nil {
		return nil, err
	}
	person, err := s.db.PersonCreate(ctx, params)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, colorTaken(err))
	}
	kit.Says(ctx, personPayload{PersonID: person.ID, Name: person.Name, Role: person.Role})
	return &personDetailOutput{Body: toWirePersonDetail(&person)}, nil
}

type updatePersonInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The id of the thing."`
	Body wire.PersonInput
}

// onlyThem is the 403 for a service token touching the credentials of a
// parent who has a PIN.
func onlyThem(target store.Person) error {
	return kit.Forbidden("Only " + target.Name + " can change this.")
}

// lastParent gives store.ErrLastParent its sentence; any other error passes
// through.
func lastParent(err error) error {
	if errors.Is(err, store.ErrLastParent) {
		return kit.Refuse("At least one parent has to be able to sign in.")
	}
	return err
}

// recordSignIn writes into Admin's log that someone changed another
// person's PIN, role or sign-in name: who did it, for whom and what kind of
// change (what, "changed Jo's PIN"), never a PIN, a hash or a sign-in name.
// A change to one's own is left to the request's own line, as before.
func (s *Server) recordSignIn(ctx context.Context, target store.Person, kind, what string) {
	ctx = context.WithoutCancel(ctx)
	by := auth.From(ctx)
	if by.Is(target.ID) {
		return
	}
	who := "An admin token"
	if by.PersonID != 0 {
		who = "A parent"
		if person, err := s.db.PersonGet(ctx, by.PersonID); err == nil {
			who = person.Name
		}
	}
	err := kit.Record(ctx, s.home, kit.Entry{
		Source: kit.SourceAPI, Module: platformModule, Kind: kind, Subject: target.Name,
		Title: who + " " + what,
	})
	if err != nil {
		kit.Log(ctx, s.log).Error("could not write a sign-in change into the log", "error", err, "kind", kind)
	}
}

func sameSubject(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func (s *Server) updatePerson(ctx context.Context, in *updatePersonInput) (*personDetailOutput, error) {
	params, err := personParams(in.Body)
	if err != nil {
		return nil, err
	}
	// A role or a sign-in name is a way to become someone, like a PIN. A
	// session takes its role from the person's row on every request, and
	// a face only checks the role when the session opens. So a new role or
	// sign-in name ends their PIN and face sessions, as a new PIN does. The
	// decision is made from the locked row, so a concurrent update cannot
	// leave it on stale data. Both writes commit together: if ending the
	// sessions fails, the change is not saved, and the same request can be
	// tried again.
	//
	// Every parent's row is held with theirs, so a change that leaves no
	// parent who can sign in (a role, a sign-in name, setting them inactive)
	// is refused, and two at once cannot each leave the other's the last.
	var person, before store.Person
	err = s.db.InTx(ctx, func(tx store.Tx) error {
		parents, err := s.db.LockParentsTx(ctx, tx, in.ID)
		if err != nil {
			return err
		}
		before = parents[slices.IndexFunc(parents, func(p store.Person) bool { return p.ID == in.ID })]
		changesIdentity := params.Role != before.Role || !sameSubject(params.SSOSubject, before.SSOSubject)
		if changesIdentity && !auth.MayChangeCredentials(auth.From(ctx), before) {
			return onlyThem(before)
		}
		person, err = s.db.PersonUpdateTx(ctx, tx, in.ID, params)
		if err != nil {
			return colorTaken(err)
		}
		if err := s.db.KeepParentTx(ctx, tx, parents, s.auth.ProxySignIn()); err != nil {
			return lastParent(err)
		}
		if changesIdentity {
			return s.db.PinSessionEndForPersonTx(ctx, tx, person.ID)
		}
		return nil
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if person.Role != before.Role {
		s.recordSignIn(ctx, person, "role_changed", "made "+person.Name+" a "+person.Role)
	}
	if !sameSubject(person.SSOSubject, before.SSOSubject) {
		s.recordSignIn(ctx, person, "sign_in_name_changed", "changed "+person.Name+"'s sign-in name")
	}
	kit.Says(ctx, personPayload{PersonID: person.ID, Name: person.Name, Role: person.Role})
	return &personDetailOutput{Body: toWirePersonDetail(&person)}, nil
}

func (s *Server) deletePerson(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	err := lastParent(s.db.PersonDelete(ctx, in.ID, s.auth.ProxySignIn()))
	if errors.Is(err, store.ErrReferenced) {
		return nil, kit.Fail(ctx, s.log, kit.Refuse("Something still belongs to them. Set them inactive instead."))
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return nil, nil
}

type setPersonPinInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The id of the thing."`
	Body wire.SetPin
}

// pinTarget loads the person whose PIN is about to change and applies the
// whose-PIN rule.
func (s *Server) pinTarget(ctx context.Context, id int64) (store.Person, error) {
	target, err := s.db.PersonGet(ctx, id)
	if err != nil {
		return store.Person{}, kit.Fail(ctx, s.log, err)
	}
	if !auth.MayChangeCredentials(auth.From(ctx), target) {
		return store.Person{}, onlyThem(target)
	}
	return target, nil
}

func (s *Server) setPersonPin(ctx context.Context, in *setPersonPinInput) (*struct{}, error) {
	target, err := s.pinTarget(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	if err := s.auth.SetPINBy(ctx, auth.From(ctx), target.ID, in.Body.PIN); err != nil {
		if errors.Is(err, auth.ErrInvalidPIN) {
			return nil, kit.Fail(ctx, s.log, kit.Invalid("A PIN is 4 to 8 digits."))
		}
		if errors.Is(err, auth.ErrPinTaken) {
			return nil, kit.Fail(ctx, s.log, kit.Refuse("Someone else already has that PIN. Pick another."))
		}
		if pinErr, ok := errors.AsType[*auth.PinError](err); ok {
			return nil, kit.Fail(ctx, s.log, kit.TryLaterAfter(pinErr.Message(), pinErr.RetryAfter))
		}
		return nil, kit.Fail(ctx, s.log, err)
	}
	what := "set " + target.Name + "'s PIN"
	if target.HasPin() {
		what = "changed " + target.Name + "'s PIN"
	}
	s.recordSignIn(ctx, target, "pin_set", what)
	return nil, nil
}

func (s *Server) clearPersonPin(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	target, err := s.pinTarget(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	if err := s.auth.ClearPIN(ctx, target.ID); err != nil {
		return nil, kit.Fail(ctx, s.log, lastParent(err))
	}
	s.recordSignIn(ctx, target, "pin_cleared", "removed "+target.Name+"'s PIN")
	return nil, nil
}

type pillarsOutput struct {
	Body wire.PillarList
}

func (s *Server) listPillars(ctx context.Context, _ *struct{}) (*pillarsOutput, error) {
	pillars, err := s.db.PillarList(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := &pillarsOutput{Body: wire.PillarList{Pillars: make([]wire.Pillar, 0, len(pillars))}}
	for _, p := range pillars {
		out.Body.Pillars = append(out.Body.Pillars, wire.Pillar{
			ID: p.ID, Key: p.Key, Name: p.Name, LongName: p.LongName, Description: p.Description, SortOrder: p.SortOrder,
		})
	}
	return out, nil
}
