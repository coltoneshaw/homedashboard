package kit

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The entries in this file are for a module's seed or start, which run with
// no request and nobody signed in, so the kit cannot read the module from a
// write as the request entries do: the module names itself. Each refuses a
// context that belongs to a request (the server gives every request an id)
// or carries anyone signed in, so no route can reach one, and none
// publishes. A module never calls the store's board or rule writers itself
// (TestNoModuleCallsThePlatformsWriters).

// atStart refuses a context that belongs to a request or carries anyone.
func atStart(ctx context.Context, what string) error {
	if RequestID(ctx) != "" || auth.From(ctx).Authenticated() {
		return errors.New("kit: " + what + " is not for a request")
	}
	return nil
}

// MakeAtStartTx is MakeTx for module's seed or start: a new empty board
// module holds, and who sees it, inside tx. Nobody made it.
func (k BoardsKit) MakeAtStartTx(ctx context.Context, tx store.Tx, module string, m *MakeBoard) (store.MadeBoard, error) {
	if err := atStart(ctx, "BoardsKit.MakeAtStartTx"); err != nil {
		return store.MadeBoard{}, err
	}
	if !boardKey.MatchString(module) {
		return store.MadeBoard{}, fmt.Errorf("kit: make board at start: bad module %q", module)
	}
	return makeBoard(ctx, tx, module, 0, m)
}

// MakeAtStartTx is MakeTx for a module's seed or start: a list of the
// module's own kind inside tx, beside the module's rows. Like MakeAtStart
// it skips the parent and the write's module, which there are none of.
func (k ListsKit) MakeAtStartTx(ctx context.Context, tx store.Tx, m *MakeList) (store.List, error) {
	if err := atStart(ctx, "ListsKit.MakeAtStartTx"); err != nil {
		return store.List{}, err
	}
	row, kind, a, err := k.prepare(ctx, m)
	if err != nil {
		return store.List{}, err
	}
	return k.makeIn(ctx, tx, &row, &kind, a, m.Rows)
}

// TickAtStartTx is for a module's seed that lays out a past: it ticks the
// open row named name on list id, made by MakeAtStartTx in the same tx, as
// got at at by person by. A row not there is store.ErrNotFound.
func (k ListsKit) TickAtStartTx(ctx context.Context, tx store.Tx, id int64, name string, at time.Time, by int64) error {
	if err := atStart(ctx, "ListsKit.TickAtStartTx"); err != nil {
		return err
	}
	items, err := store.ListItemsAsAdded(ctx, tx, id)
	if err != nil {
		return fmt.Errorf("kit: tick at start: %w", err)
	}
	for i := range items {
		if items[i].Name == name && items[i].TickedAt == nil {
			if err := store.ListItemTick(ctx, tx, id, items[i].ID, at, by); err != nil {
				return fmt.Errorf("kit: tick at start: %w", err)
			}
			return nil
		}
	}
	return fmt.Errorf("kit: tick at start: no open row %q: %w", name, store.ErrNotFound)
}

// ShowAtStart is Show for module's seed or start: it writes who sees thing,
// module's own ("goals.container.3" for goals), inside tx beside the
// thing's row. As Show it only narrows a thing being made: Everyone writes
// nothing, and a thing that already has a rule is refused
// (store.ErrConflict), so it never replaces a parent's rule. It does not
// check OnlyPeople against what the thing is in; a seed names whom it
// means.
func ShowAtStart(ctx context.Context, tx store.Tx, module string, a Audience, thing string) error {
	if err := atStart(ctx, "ShowAtStart"); err != nil {
		return err
	}
	if module == "" || !strings.HasPrefix(thing, module+".") || len(thing) == len(module)+1 {
		return fmt.Errorf("kit: show at start %q: not a thing of %q: %w", thing, module, ErrNotYours)
	}
	switch {
	case a.audience == store.AudienceEveryone && !a.rule:
		return nil
	case a.audience == "":
		return fmt.Errorf("kit: show at start %q: no audience", thing)
	}
	err := store.VisibilityShowTx(ctx, tx, store.VisibilityRule{
		Thing: thing, Audience: a.audience, PersonIDs: a.people, Locked: a.locked,
	})
	if err != nil {
		return fmt.Errorf("kit: show at start %q: %w", thing, err)
	}
	return nil
}
