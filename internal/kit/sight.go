package kit

import (
	"context"
	"fmt"
	"slices"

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
// id answers as if it were not there (store.ErrNotFound): a viewer learns
// nothing about what they were not shown.
type Sight struct {
	all      bool
	personID int64
	rules    map[string]store.VisibilityRule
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
	s := Sight{rules: make(map[string]store.VisibilityRule, len(rules))}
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
			return s.personID != 0 && slices.Contains(rule.PersonIDs, s.personID)
		default:
			return false
		}
	}
	return open
}
