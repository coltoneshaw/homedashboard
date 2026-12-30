package kit

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Audience is who a module asks for a thing it is making to be shown to
// (Show). Build one with ParentsOnly, LockedToParents, OnlyPeople or
// Everyone, or at start EveryoneRule.
type Audience struct {
	audience string
	people   []int64
	locked   bool
	rule     bool // an everyone rule ShowAtStart writes as a row
}

// ParentsOnly is a thing for the parents alone, until a parent opens it in
// Admin.
func ParentsOnly() Audience { return Audience{audience: store.AudienceParents} }

// LockedToParents is a thing for the parents alone for good, and everything
// in it: no parent can open it, or anything in it, to anyone else in Admin
// (a 409), and a rule on something in it never reaches past it (Resolve).
// For what must never reach a child, such as a goal kept in real money.
func LockedToParents() Audience { return Audience{audience: store.AudienceParents, locked: true} }

// OnlyPeople is a thing for the parents and the children named. Each must be
// in the family now, and able to see what the thing is in.
func OnlyPeople(personIDs ...int64) Audience {
	return Audience{audience: store.AudiencePeople, people: personIDs}
}

// Everyone is a thing for whoever may see what it is in: Show writes no
// rule, so the thing inherits. It is there so a module can hand Show what a
// form chose without a branch of its own.
func Everyone() Audience { return Audience{audience: store.AudienceEveryone} }

// EveryoneRule is an everyone rule written as a row, for a seed's thing that
// sits under a narrower rule and that the whole family should see. Only
// ShowAtStart writes it, on its own module's thing with no rule yet; a
// locked rule above still wins (Resolve). Show treats it as Everyone.
func EveryoneRule() Audience { return Audience{audience: store.AudienceEveryone, rule: true} }

// String says the audience for the log: "parents (locked)", "people 3, 4".
func (a Audience) String() string {
	switch {
	case a.locked:
		return a.audience + " (locked)"
	case a.audience == store.AudiencePeople:
		ids := make([]string, len(a.people))
		for i, id := range a.people {
			ids[i] = strconv.FormatInt(id, 10)
		}
		return a.audience + " " + strings.Join(ids, ", ")
	}
	return a.audience
}

// ErrNotYours is what Show and Forget fail with when a module names a thing
// that is not its own, or calls either outside a write. It is a mistake in
// the module and answers a 500 that names nothing.
var ErrNotYours = errors.New("kit: not this module's thing")

// Show says who a thing the module is making is for, inside the module's
// own transaction, beside the thing's row:
//
//	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
//		row, err = createGoal(ctx, tx, made, now)
//		if err != nil {
//			return err
//		}
//		return kit.Show(ctx, tx, kit.LockedToParents(), true, goalThing(row.ID), containerThing(row.ContainerID))
//	})
//
// open and chain are what the module asks Sight.Can about the thing: chain
// is its id and then the id of each thing it is in, nearest first. The rule
// commits or rolls back with the row, so the thing is never there for a
// moment with a wider audience than asked, and a failed create leaves no
// rule.
//
// It only narrows, and only at creation:
//
//   - The thing must be the module's own: its id starts with the id of the
//     module whose write this is, which the platform knows and the module
//     does not say. Another module's thing, or a call outside a write, is
//     ErrNotYours.
//   - A thing that already has a rule is refused (store.ErrConflict): Show
//     never replaces a parent's rule. After it, the thing's rule is a
//     parent's to change in Admin, like any other.
//   - OnlyPeople names people in the family now who may already see what
//     the thing is in; anyone else is a 422 ("One of those people is not
//     in the family.", "Those people cannot see where this goes."). Who
//     may see what it is in is worked out from open and chain as given:
//     they must be what the module's own reads ask Sight.Can.
//   - Under a locked thing everything is the parents', so only
//     ParentsOnly and LockedToParents are let through there.
//   - Everyone writes nothing: the thing inherits.
//
// Why the chain may be read before the transaction. A module reads it from
// its own tree, outside the transaction, so a container it names may have been
// opened, moved or locked by a parent since. That cannot widen what Show
// writes: the rule goes on the thing itself, which is nearer than anything in
// the chain, and a lock above it still wins at read time (Resolve), so a thing
// made ParentsOnly or LockedToParents is never shown by a rule on what it is
// in, before, after or while it is made. The chain is used for two checks
// only: that the thing has no rule yet (read here, in the transaction), and,
// for OnlyPeople, that the people named can see where the thing goes. That
// second check can be stale by a parent's concurrent change, no more than a
// parent closing a container after the thing is made would be: a module that
// offers OnlyPeople and cares reads its chain inside the transaction.
// TestShowHoldsWhenWhatItIsInIsOpenedMeanwhile holds the first part.
//
// Whoever the operation lets make the thing may ask, a child included:
// narrowing a thing as it is made shows nobody anything. What Show wrote is
// a fact on the write's own line in the log, which says whether it worked.
func Show(ctx context.Context, tx store.Tx, a Audience, open bool, chain ...string) error {
	thing, err := ownThing(ctx, "show", chain...)
	if err != nil {
		return err
	}
	if a.audience == store.AudienceEveryone {
		return nil
	}
	if a.audience == "" {
		return fmt.Errorf("kit: show %q: no audience", thing)
	}
	held, err := store.VisibilityRulesOf(ctx, tx, chain)
	if err != nil {
		return fmt.Errorf("kit: show %q: %w", thing, err)
	}
	rules := make(map[string]store.VisibilityRule, len(held))
	for _, r := range held {
		rules[r.Thing] = r
	}
	if _, ok := rules[thing]; ok {
		return fmt.Errorf("kit: show %q: it already has a rule: %w", thing, store.ErrConflict)
	}
	if a.audience == store.AudiencePeople {
		inherited := Resolve(rules, open, chain...)
		for _, id := range a.people {
			if !inherited.Allows(id) {
				return Invalid("Those people cannot see where this goes.")
			}
		}
	}
	err = store.VisibilityShowTx(ctx, tx, store.VisibilityRule{
		Thing: thing, Audience: a.audience, PersonIDs: a.people, Locked: a.locked,
	})
	if errors.Is(err, store.ErrReferenced) {
		return Invalid("One of those people is not in the family.")
	}
	if err != nil {
		return fmt.Errorf("kit: show %q: %w", thing, err)
	}
	if audit := AuditOf(ctx); audit != nil {
		audit.addFact(Fact{Label: "shown", Value: thing + " to " + a.String()})
	}
	return nil
}

// Forget drops the rule on a thing the module is removing, locked or not,
// inside the transaction that deletes its row, so a rule never outlives its
// thing. It is the module's own thing, as for Show; no rule is fine.
func Forget(ctx context.Context, tx store.Tx, thing string) error {
	if _, err := ownThing(ctx, "forget", thing); err != nil {
		return err
	}
	if err := store.VisibilityForgetTx(ctx, tx, thing); err != nil {
		return fmt.Errorf("kit: forget %q: %w", thing, err)
	}
	return nil
}

// ownThing is the thing at the head of chain when it belongs to the module
// whose write ctx is.
func ownThing(ctx context.Context, what string, chain ...string) (string, error) {
	if len(chain) == 0 {
		return "", fmt.Errorf("kit: %s: no thing: %w", what, ErrNotYours)
	}
	thing := chain[0]
	l, ok := ctx.Value(logLinesKey{}).(*logLines)
	if !ok {
		return "", fmt.Errorf("kit: %s %q: outside a write: %w", what, thing, ErrNotYours)
	}
	if !strings.HasPrefix(thing, l.module+".") {
		return "", fmt.Errorf("kit: %s %q: a write of %q: %w", what, thing, l.module, ErrNotYours)
	}
	return thing, nil
}

// facts is what a request's handler added to its line in the log.
type facts struct {
	mu   sync.Mutex
	list []Fact
}

// AddFact adds what a handler knows and the route does not, such as which
// way a switch went, to the request's line in the log. Outside a request it
// does nothing.
func AddFact(ctx context.Context, f Fact) {
	if audit := AuditOf(ctx); audit != nil {
		audit.addFact(f)
	}
}

// addFact keeps a fact for the request's line in the log.
func (a *Audit) addFact(f Fact) {
	a.facts.mu.Lock()
	defer a.facts.mu.Unlock()
	a.facts.list = append(a.facts.list, f)
}

// Facts are what the request's handler added for its line in the log, such
// as the audience kit.Show gave a thing.
func (a *Audit) Facts() []Fact {
	a.facts.mu.Lock()
	defer a.facts.mu.Unlock()
	return append([]Fact(nil), a.facts.list...)
}
