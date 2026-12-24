package kit

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Whose something is, and who is asking. kit.Op has already decided whether
// the caller may use the endpoint at all (the wall, or a parent); these
// decide the next question, which every module with people in it meets: may
// this caller touch this person's thing. One answer, here, so a kid's page
// behaves the same in every module.
//
// The rule:
//
//   - A parent may act for anyone.
//   - The wall with nobody signed in may act for anyone: it is the family's
//     shared screen, and ticking your brother's job at it is a matter for
//     the family, not the server. Kid lock is what closes that (423), and it
//     is the platform's.
//   - A kid who has signed in is at their own page: they act for themselves
//     only.
//   - A service token acts for anyone its scope lets it reach.
//
// Something private is narrower, and is OnlyOwner.
//
// When a write is somebody's act (a logged run, a tick that earns stars), it
// asks DoneBy instead, which is stricter: somebody has to be signed in to be
// written down, a kid is always themselves, and a parent may name anyone,
// with the parent kept as who entered it. ActFor remains the question for
// changing a person's thing; a module that asks DoneBy may still ask ActFor
// or its own rule after it.

// Actor returns the person who is signed in on this request, and false for
// the wall with nobody signed in or a service token. It is who to write
// down as having done something ("ticked by Fi"); it is never whose the
// thing is.
func Actor(ctx context.Context) (personID int64, ok bool) {
	p := auth.From(ctx)
	if (p.Kind == auth.KindPIN || p.Kind == auth.KindSSO) && p.PersonID != 0 {
		return p.PersonID, true
	}
	return 0, false
}

// ActFor says whether this request may change something that is personID's:
// tick their job, spend their stars, edit their list. Nil, or
// home.ErrForbidden, which kit.Fail answers as 403:
//
//	if err := kit.ActFor(ctx, chore.PersonID); err != nil {
//		return nil, kit.Fail(ctx, s.deps.Log, err)
//	}
//
// Something that is nobody's (personID 0: the whole family's) is anyone's.
func ActFor(ctx context.Context, personID int64) error {
	p := auth.From(ctx)
	if personID == 0 || p.Kind != auth.KindPIN && p.Kind != auth.KindSSO || p.Role != auth.RoleKid {
		return nil
	}
	if p.PersonID == personID {
		return nil
	}
	return home.ErrForbidden
}

// NotYours is the house's sentence for something that belongs to another
// person: a to-do, a job or a get-ahead step. It names no one.
const NotYours = "That one is someone else's."

// The sentences DoneBy refuses with: the kit's own, so every module that
// asks it answers the same way and none words them again.
const (
	tapYourFace  = "Tap your face first."
	linkSignIn   = "Link this sign-in to a person in Admin to log."
	personIsGone = "That person is not here any more."
)

// PeopleReader is what DoneBy asks about a named person. *store.DB is one.
type PeopleReader interface {
	PersonGet(ctx context.Context, id int64) (store.Person, error)
}

// ActivePerson reads one person and treats a person who is switched off as
// gone: store.ErrNotFound (wrapped) when there is no such person or they are
// not active, the person otherwise. Any other error is the database's. The
// caller words its own refusal for ErrNotFound:
//
//	person, err := kit.ActivePerson(ctx, s.deps.DB, id)
//	if errors.Is(err, store.ErrNotFound) {
//		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("That is not someone in the family."))
//	}
func ActivePerson(ctx context.Context, people PeopleReader, id int64) (store.Person, error) {
	person, err := people.PersonGet(ctx, id)
	if err != nil {
		return store.Person{}, fmt.Errorf("kit: read person %d: %w", id, err)
	}
	if !person.Active {
		return store.Person{}, fmt.Errorf("kit: person %d is not active: %w", id, store.ErrNotFound)
	}
	return person, nil
}

// DoneBy answers who to write down for something personID is said to have
// done: who did it, and who entered it. personID is a field of the write
// that needs it; 0 names nobody. The answers, checked in this order:
//
//   - A service token: home.ErrForbidden (403). There is no person to write
//     down.
//   - A screen with nobody signed in, or nobody at all: refused with "Tap
//     your face first."
//   - A proxy sign-in linked to no person, parent or kid: refused with "Link
//     this sign-in to a person in Admin to log."
//   - A signed-in kid: the kid and the kid, whoever is named.
//   - A signed-in parent: themselves for 0; otherwise the named person, with
//     the parent as who entered it. A person who is not active is refused,
//     and nobody's id is store.ErrNotFound (404).
//
// Only the parent's case reads people. A parent may name the other parent:
// that a parent is never the other parent without their PIN is the shell's
// rule about acting, not this one.
//
//	doneBy, enteredBy, err := kit.DoneBy(ctx, s.deps.DB, in.Body.PersonID)
//	if err != nil {
//		return nil, kit.Fail(ctx, s.deps.Log, err)
//	}
func DoneBy(ctx context.Context, people PeopleReader, personID int64) (doneBy, enteredBy int64, err error) {
	p := auth.From(ctx)
	switch {
	case p.Kind == auth.KindService:
		return 0, 0, home.ErrForbidden
	case p.Kind == auth.KindSSO && p.PersonID == 0:
		return 0, 0, Refuse(linkSignIn)
	case p.Kind != auth.KindPIN && p.Kind != auth.KindSSO || p.PersonID == 0:
		// A device, nobody, or anything else that names no one signed in.
		return 0, 0, Refuse(tapYourFace)
	case p.Role != auth.RoleParent:
		// A kid, and anyone whose role is not a parent's, is themselves.
		return p.PersonID, p.PersonID, nil
	case personID == 0:
		return p.PersonID, p.PersonID, nil
	}
	person, err := people.PersonGet(ctx, personID)
	if err != nil {
		return 0, 0, fmt.Errorf("kit: who did it: %w", err)
	}
	if !person.Active {
		return 0, 0, Refuse(personIsGone)
	}
	return person.ID, p.PersonID, nil
}

// OnlyOwner says whether this request may see or change something private
// to ownerID: a goal a parent keeps to themselves. Only its owner, signed
// in as themselves, may: not the other parent, not the wall, not a token.
// Nil, or home.ErrForbidden. A list leaves such a row out rather than
// failing; IsOwner is the same question as a yes or no.
func OnlyOwner(ctx context.Context, ownerID int64) error {
	if IsOwner(ctx, ownerID) {
		return nil
	}
	return home.ErrForbidden
}

// IsOwner reports whether the person signed in on this request is ownerID.
func IsOwner(ctx context.Context, ownerID int64) bool {
	return auth.From(ctx).Is(ownerID)
}
