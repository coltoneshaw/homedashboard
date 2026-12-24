package kit

import (
	"context"
	"fmt"
	"slices"
	"sync"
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
	// rules is shared by every copy of the Sight (it is passed by value).
	// It is nil for a parent, who is never refused.
	rules *sightRules
	// kept is set once any Can answers no. It is a pointer so that every
	// copy of the Sight records into the same one, and atomic because one
	// request may ask from more than one goroutine. It is nil for a parent.
	kept *atomic.Bool
}

// sightRules are the rules a Sight answers by. They are read once when the
// Sight is made, and again for a thing the Sight finds no rule on, the first
// time it is asked about it: a module reads its rows after kit.Sees, so a
// thing made since (kit.Show) and its rule, which commit together, are both
// there by the time Can is asked about the row. Asking again is what keeps
// such a thing from being shown, for a moment, by the rule above it.
type sightRules struct {
	mu     sync.Mutex
	byID   map[string]store.VisibilityRule
	asked  map[string]bool
	reread func(chain []string) ([]store.VisibilityRule, error)
	// reads counts the times the rules were read again, for the tests.
	reads int
}

// resolve answers who a thing is for, first reading its chain's rules again
// when the thing has none and has not been asked about. A failed read
// answers no: the parents only.
func (r *sightRules) resolve(open bool, chain []string) Effective {
	if r == nil {
		return Resolve(nil, open, chain...)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(chain) > 0 && r.reread != nil {
		head := chain[0]
		if _, ok := r.byID[head]; !ok && !r.asked[head] {
			if err := r.readAgain([]string{head}, chain); err != nil {
				return Effective{Audience: store.AudienceParents}
			}
		}
	}
	return Resolve(r.byID, open, chain...)
}

// readAgain reads the rules on ids in one query, puts them in place of what
// was held for those ids, and marks heads asked. The caller holds mu.
func (r *sightRules) readAgain(heads, ids []string) error {
	r.reads++
	fresh, err := r.reread(ids)
	if err != nil {
		return err
	}
	for _, id := range ids {
		delete(r.byID, id)
	}
	for _, rule := range fresh {
		r.byID[rule.Thing] = rule
	}
	for _, h := range heads {
		r.asked[h] = true
	}
	return nil
}

// prepare reads, in one query, the rules on every chain whose head has no
// rule and has not been asked about.
func (r *sightRules) prepare(chains [][]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	var heads, ids []string
	seen := map[string]bool{}
	for _, chain := range chains {
		if len(chain) == 0 {
			continue
		}
		head := chain[0]
		if _, ok := r.byID[head]; ok || r.asked[head] || seen[head] {
			continue
		}
		heads = append(heads, head)
		for _, id := range chain {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	if len(heads) == 0 {
		return nil
	}
	return r.readAgain(heads, ids)
}

// nearest is the rule that decides the chain, as last read (deciding).
func (r *sightRules) nearest(chain []string) (store.VisibilityRule, bool) {
	if r == nil {
		return store.VisibilityRule{}, false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return deciding(r.byID, chain)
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
	byID := make(map[string]store.VisibilityRule, len(rules))
	for _, r := range rules {
		byID[r.Thing] = r
	}
	s := Sight{
		rules: &sightRules{
			byID: byID, asked: map[string]bool{},
			reread: func(chain []string) ([]store.VisibilityRule, error) {
				return store.VisibilityRulesOf(ctx, db, chain)
			},
		},
		kept: new(atomic.Bool),
	}
	if (viewer.Kind == auth.KindPIN || viewer.Kind == auth.KindSSO) && viewer.Role == auth.RoleKid {
		s.personID = viewer.PersonID
	}
	s.wall = viewer.Kind == auth.KindDevice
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
// home.Thing.Open. The nearest rule decides, and with none, open does; a
// locked rule anywhere on the chain wins over nearer ones (Resolve).
func (s Sight) Can(open bool, chain ...string) bool {
	if s.all {
		return true
	}
	return s.answer(s.rules.resolve(open, chain).Allows(s.personID))
}

// Prepare reads the rules for a whole list at once, so the Can that follows
// for each of its rows reads nothing more. chains are the chains Can will be
// asked about, one per row. Call it after the rows are read and before the
// first Can about them: the rule on a thing made while the list was read
// commits with its row, so it is there when Prepare reads.
//
//	rows, err := listGoals(ctx, db)
//	...
//	chains := make([][]string, len(rows))
//	for i, g := range rows {
//		chains[i] = goalChain(g)
//	}
//	if err := sight.Prepare(chains...); err != nil {
//		return nil, err
//	}
//	// then sight.Can(true, goalChain(g)...) for each row, as before
//
// Without it every answer is the same; Can then reads once for each row
// that has no rule of its own. It does nothing for a parent.
func (s Sight) Prepare(chains ...[]string) error {
	if s.all || s.rules == nil || s.rules.reread == nil {
		return nil
	}
	if err := s.rules.prepare(chains); err != nil {
		return fmt.Errorf("kit: prepare sight: %w", err)
	}
	return nil
}

// Names says whether the rule that decides the chain (the nearest, or a
// locked one above it, as in Resolve) gives the thing to people and names
// this viewer: it was given to them, as against being for everyone.
// It is false for a parent, who is not named by being allowed, and it does
// not count as a refusal (Kept).
func (s Sight) Names(chain ...string) bool {
	if s.all || s.personID == 0 {
		return false
	}
	rule, ok := s.rules.nearest(chain)
	return ok && rule.Audience == store.AudiencePeople && slices.Contains(rule.PersonIDs, s.personID)
}

// ForEveryone says whether the rule that decides the chain (the nearest, or
// a locked one above it, as in Resolve) gives the thing to everyone. It is false with no rule, whatever the thing's own Open says, and
// does not count as a refusal (Kept).
func (s Sight) ForEveryone(chain ...string) bool {
	if s.all {
		return false
	}
	rule, ok := s.rules.nearest(chain)
	return ok && rule.Audience == store.AudienceEveryone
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
// A locked rule (kit.LockedToParents) anywhere on the chain wins over every
// rule nearer the thing: what is under a locked thing is the parents' alone,
// whatever was set on it before or after, so a lock is never undone by a
// nearer rule.
func Resolve(rules map[string]store.VisibilityRule, open bool, chain ...string) Effective {
	if r, ok := deciding(rules, chain); ok {
		return Effective{Audience: r.Audience, PersonIDs: r.PersonIDs, From: r.Thing}
	}
	if open {
		return Effective{Audience: store.AudienceEveryone}
	}
	return Effective{Audience: store.AudienceParents}
}

// deciding is the rule that decides a chain: the locked rule nearest the
// root, if any is locked, and the nearest rule if none is.
func deciding(rules map[string]store.VisibilityRule, chain []string) (store.VisibilityRule, bool) {
	var nearest store.VisibilityRule
	found := false
	for i := len(chain) - 1; i >= 0; i-- {
		r, ok := rules[chain[i]]
		if !ok {
			continue
		}
		if r.Locked {
			r.Thing = chain[i]
			return r, true
		}
		nearest, found = r, true
		nearest.Thing = chain[i]
	}
	return nearest, found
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
