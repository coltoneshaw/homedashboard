package kit

import (
	"context"
	"fmt"
	"slices"
	"sync/atomic"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Sight is what one viewer may see of the things the modules keep
// (home.Thing), by the rules the parents set. It is read once for a request
// and asked as often as the request needs:
//
//	sight, err := kit.Sees(ctx, s.deps.DB)
//	...
//	if sight.Can(true, feedThing(f.ID), feedsThing) { ... }
//
// The rule:
//
//   - A parent, signed in or through a token with the admin scope, sees
//     everything.
//   - A kid who has signed in sees what is for everyone and what names them.
//   - The wall with nobody signed in, and any other token, sees only what is
//     for everyone: it is the screen the whole family, and a visitor, reads.
//
// A list leaves out what the viewer may not see, and one thing asked for by
// id answers as if it were not there (store.ErrNotFound). What a viewer may
// be told is one thing, Kept: that something was left out for the parents,
// with no count and no names.
type Sight struct {
	all      bool
	personID int64
	rules    map[string]store.VisibilityRule
	// kept is set once any Can answers no. It is a pointer so that every
	// copy of the Sight (it is passed by value) records into the same one,
	// and atomic because one request may ask from more than one goroutine.
	// It is nil for a parent, who is never refused.
	kept *atomic.Bool
}

// Sees reads what the caller of this request may see.
func Sees(ctx context.Context, db *store.DB) (Sight, error) {
	return SeesAs(ctx, db, auth.From(ctx))
}

// SeesAs reads what a viewer may see: for a source that is handed its
// viewer and not the request (home.EventSource).
func SeesAs(ctx context.Context, db *store.DB, viewer auth.Principal) (Sight, error) {
	if viewer.Parent() {
		return Sight{all: true}, nil
	}
	rules, err := db.VisibilityList(ctx)
	if err != nil {
		return Sight{}, fmt.Errorf("kit: sees: %w", err)
	}
	s := Sight{rules: make(map[string]store.VisibilityRule, len(rules)), kept: new(atomic.Bool)}
	if (viewer.Kind == auth.KindPIN || viewer.Kind == auth.KindSSO) && viewer.Role == auth.RoleKid {
		s.personID = viewer.PersonID
	}
	for _, r := range rules {
		s.rules[r.Thing] = r
	}
	return s, nil
}

// Can says whether the viewer may see a thing. chain is its id and then the
// id of each thing it is in, nearest first; open is the thing's own
// home.Thing.Open. The nearest rule decides, and with none, open does.
func (s Sight) Can(open bool, chain ...string) bool {
	if s.all {
		return true
	}
	for _, id := range chain {
		rule, ok := s.rules[id]
		if !ok {
			continue
		}
		switch rule.Audience {
		case store.AudienceEveryone:
			return true
		case store.AudiencePeople:
			return s.answer(s.personID != 0 && slices.Contains(rule.PersonIDs, s.personID))
		default:
			return s.answer(false)
		}
	}
	return s.answer(open)
}

// Kept says whether this viewer has been refused anything so far: true once
// any Can has answered no. It is always false for a parent. It says nothing
// about what was kept back or how much. A list read asks Can only about what
// the request is about, then reads Kept, so it means "something this
// request asked for was left out".
func (s Sight) Kept() bool {
	return s.kept != nil && s.kept.Load()
}

// answer answers may, and records it when it is a no.
func (s Sight) answer(may bool) bool {
	if !may && s.kept != nil {
		s.kept.Store(true)
	}
	return may
}

// Show writes a new thing's first rule inside the transaction that makes the
// thing, so no reader sees it between the create and the rule. It writes and
// never reads. Changing a rule afterwards is Admin's.
//
// audience is store.AudienceEveryone, AudiencePeople or AudienceParents;
// anything else is Invalid, and so is AudiencePeople naming nobody. A thing
// that already has a rule is store.ErrConflict and the rule is left as it was:
// Show only ever writes a first rule. A person
// who does not exist is store.ErrReferenced: the caller gives it a sentence
// with When.
func Show(ctx context.Context, tx store.Tx, thing, audience string, personIDs []int64) error {
	switch audience {
	case store.AudienceEveryone, store.AudienceParents:
		personIDs = nil
	case store.AudiencePeople:
		if len(personIDs) == 0 {
			return fmt.Errorf("kit: show: %w", Invalid("Pick who can see this."))
		}
	default:
		return fmt.Errorf("kit: show: %w", Invalid("Pick who can see this."))
	}
	err := store.VisibilityAddTx(ctx, tx, store.VisibilityRule{Thing: thing, Audience: audience, PersonIDs: personIDs})
	if err != nil {
		return fmt.Errorf("kit: show: %w", err)
	}
	return nil
}
