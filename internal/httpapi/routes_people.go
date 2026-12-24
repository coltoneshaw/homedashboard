package httpapi

import (
	"context"
	"errors"
	"net/http"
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
		kit.Describe("Changing the role or the sign-in name of a parent who has a PIN is theirs alone to do (403)."),
		// dashboard: a role or a locked page changes who may arrange a board (canArrange).
		kit.Tells("person.updated", "people", "dashboard")),
		s.updatePerson)
	huma.Register(api, kit.Op("delete-person", http.MethodDelete, "/people/{id}", "Remove a person", "People",
		auth.CapParent, kit.Describe("Answers 409 when something still belongs to them; set them inactive instead."), kit.Tells("person.deleted", "people")),
		s.deletePerson)
	huma.Register(api, kit.Op("set-person-pin", http.MethodPut, "/people/{id}/pin", "Set a person's PIN", "People",
		auth.CapParent, kit.NeedsPIN(kit.EveryTime), kit.Describe("A parent who already has a PIN is the only one who may change it (403)."), kit.Tells("person.updated", "people")),
		s.setPersonPin)
	huma.Register(api, kit.Op("clear-person-pin", http.MethodDelete, "/people/{id}/pin", "Remove a person's PIN", "People",
		auth.CapParent, kit.NeedsPIN(kit.EveryTime), kit.Describe("A parent who has a PIN is the only one who may remove it (403)."), kit.Tells("person.updated", "people")),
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

// colourTaken gives the clash over a color or a name its own sentence and
// problem type, so a screen puts it under the right field without reading the
// words: a color says whose something is, so two people never share one, and a
// name is how they are told apart. Any other error passes through.
func colourTaken(err error) error {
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
		return nil, kit.Fail(ctx, s.log, colourTaken(err))
	}
	kit.Says(ctx, personPayload{PersonID: person.ID, Name: person.Name, Role: person.Role})
	return &personDetailOutput{Body: toWirePersonDetail(&person)}, nil
}

type updatePersonInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The id of the thing."`
	Body wire.PersonInput
}

// onlyThem is the 403 for touching the credentials of a parent who has a PIN.
func onlyThem(target store.Person) error {
	return kit.Forbidden("Only " + target.Name + " can change this.")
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
	var person store.Person
	err = s.db.InTx(ctx, func(tx store.Tx) error {
		current, err := s.db.PersonGetForUpdateTx(ctx, tx, in.ID)
		if err != nil {
			return err
		}
		changesIdentity := params.Role != current.Role || !sameSubject(params.SSOSubject, current.SSOSubject)
		if changesIdentity && !auth.MayChangeCredentials(auth.From(ctx), current) {
			return onlyThem(current)
		}
		person, err = s.db.PersonUpdateTx(ctx, tx, in.ID, params)
		if err != nil {
			return colourTaken(err)
		}
		if changesIdentity {
			return s.db.PinSessionEndForPersonTx(ctx, tx, person.ID)
		}
		return nil
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	kit.Says(ctx, personPayload{PersonID: person.ID, Name: person.Name, Role: person.Role})
	return &personDetailOutput{Body: toWirePersonDetail(&person)}, nil
}

func (s *Server) deletePerson(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	err := s.db.PersonDelete(ctx, in.ID)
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
	return nil, nil
}

func (s *Server) clearPersonPin(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	target, err := s.pinTarget(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	if err := s.auth.ClearPIN(ctx, target.ID); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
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
