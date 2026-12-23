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
	// wall is an enrolled screen with nobody signed in.
	wall bool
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
	s.wall = viewer.Kind == auth.KindDevice
	for _, r := range rules {
		s.rules[r.Thing] = r
	}
	return s, nil
}

// Parent reports whether the viewer is a parent: signed in by PIN or the
// proxy, or a token with the admin scope. The wall with nobody signed in is
// not. It is the one reader test, auth.Principal.Parent, for what is not a
// thing a parent can open to others.
func (s Sight) Parent() bool { return s.all }

// Wall reports whether the viewer is an enrolled screen with nobody signed
// in. A parent is not the wall, and neither is a kid or a token.
func (s Sight) Wall() bool { return s.wall }

// Child reports whether the viewer is a child signed in as themselves.
func (s Sight) Child() bool { return s.personID != 0 }

// Can says whether the viewer may see a thing. chain is its id and then the
// id of each thing it is in, nearest first; open is the thing's own
// home.Thing.Open. The nearest rule decides, and with none, open does.
func (s Sight) Can(open bool, chain ...string) bool {
	if s.all {
		return true
	}
	return s.answer(Resolve(s.rules, open, chain...).Allows(s.personID))
}

// Names says whether the nearest rule on the chain gives the thing to people
// and names this viewer: it was given to them, as against being for everyone.
// It is false for a parent, who is not named by being allowed, and it does
// not count as a refusal (Kept).
func (s Sight) Names(chain ...string) bool {
	if s.all || s.personID == 0 {
		return false
	}
	for _, id := range chain {
		if rule, ok := s.rules[id]; ok {
			return rule.Audience == store.AudiencePeople && slices.Contains(rule.PersonIDs, s.personID)
		}
	}
	return false
}

// ForEveryone says whether the nearest rule on the chain gives the thing to
// everyone. It is false with no rule, whatever the thing's own Open says, and
// does not count as a refusal (Kept).
func (s Sight) ForEveryone(chain ...string) bool {
	if s.all {
		return false
	}
	for _, id := range chain {
		if rule, ok := s.rules[id]; ok {
			return rule.Audience == store.AudienceEveryone
		}
	}
	return false
}

// Kept says whether this viewer has been refused anything so far: true once
// any Can has answered no. It is always false for a parent. It says nothing
// about what was kept back or how much. Kept is as wide as what was asked:
// a list read asks Can about everything the route could return, whatever
// the reader's own range or person filters, then reads Kept, so it means
// "something this route could have returned was left out for this viewer".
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

// Effective is who a thing is for once every rule above it has been read:
// the one answer Sight.Can applies and GET /visibility lists, so the two
// cannot disagree.
type Effective struct {
	// Audience is one of the store.Audience constants.
	Audience string
	// PersonIDs are who is named, for store.AudiencePeople.
	PersonIDs []int64
	// From is the id of the thing whose rule decided; empty when no rule on
	// the chain did and the thing's own open did.
	From string
}

// Resolve reads who a thing is for. chain is the thing's id and then the id
// of each thing it is in, nearest first. The nearest rule on the chain
// decides; with none, open does: everyone when true, the parents when false.
func Resolve(rules map[string]store.VisibilityRule, open bool, chain ...string) Effective {
	for _, id := range chain {
		if r, ok := rules[id]; ok {
			return Effective{Audience: r.Audience, PersonIDs: r.PersonIDs, From: id}
		}
	}
	if open {
		return Effective{Audience: store.AudienceEveryone}
	}
	return Effective{Audience: store.AudienceParents}
}

// Allows says whether a viewer may see what this is for. personID is the
// child signed in as themselves, or 0. A parent is never asked: they see
// everything.
func (e Effective) Allows(personID int64) bool {
	switch e.Audience {
	case store.AudienceEveryone:
		return true
	case store.AudiencePeople:
		return personID != 0 && slices.Contains(e.PersonIDs, personID)
	default:
		return false
	}
}
