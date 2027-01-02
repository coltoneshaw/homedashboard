package contacts

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A contact's gift ideas are a platform list held under the contact
// (contacts.<id>), made on the first idea. Whoever may see the contact reads
// it at /lists/{id}; only parents add, tick, untick, remove or rename, through
// the platform's list routes (WhoAdds parents, and no row is given to
// anyone). It stays with its contact: never in GET /lists, a list tile, a
// picker or Today. Removing the contact removes it.

// GiftsKind is the kind of a contact's gift list.
const GiftsKind = ID + ".gifts"

// giftListName is what a contact's gift list is called.
const giftListName = "Gift ideas"

// giftsCap is the most ideas one contact keeps.
const giftsCap = 100

var (
	_ home.Lister   = (*Service)(nil)
	_ home.HeldSeer = (*Service)(nil)
)

// ListKinds is the gift list.
func (s *Service) ListKinds() []home.ListKind {
	return []home.ListKind{{
		Key: GiftsKind, Module: ID, Label: "Gift ideas",
		Cap: giftsCap, Ticks: true, ModuleManaged: true, StaysHeld: true,
	}}
}

// SeenHeld is the contacts asked that the reader in ctx may see, by the one
// rule in visible. A contact that is gone is not seen.
func (s *Service) SeenHeld(ctx context.Context, unders []string) ([]string, error) {
	ids := make([]int64, 0, len(unders))
	for _, u := range unders {
		if id, ok := heldContact(u); ok {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := contactsAmong(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("contacts: held lists: %w", err)
	}
	seen, err := s.visible(ctx, auth.From(ctx), rows)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(seen))
	for i := range seen {
		out = append(out, contactThing(seen[i].id))
	}
	return out, nil
}

// HeldForParents is always true: a change to gift ideas is told to the
// parents alone, who are the only ones who make one. Anyone else who may
// see the list reads it fresh when they open it.
func (s *Service) HeldForParents(context.Context, string) (bool, error) { return true, nil }

// contactThing is the thing a contact's gift list is held under.
func contactThing(id int64) string { return ID + "." + strconv.FormatInt(id, 10) }

// heldContact is the contact a thing names.
func heldContact(under string) (int64, bool) {
	rest, ok := strings.CutPrefix(under, ID+".")
	if !ok {
		return 0, false
	}
	id, err := strconv.ParseInt(rest, 10, 64)
	return id, err == nil && id > 0
}

func (s *Service) giftRoutes(api huma.API) {
	huma.Register(api, kit.Op("add-people-contact-gift", http.MethodPost, "/contacts/{id}/gifts",
		"Add a gift idea for a contact", "People", auth.CapParent, kit.Status(http.StatusCreated),
		kit.Describe("Parents only. Makes the contact's gift list on the first idea and answers the contact with "+
			"giftListId. Every other change to the ideas is through the list's own routes."),
		kit.Tells(eventChanged, ID, kit.ListsTopic)), s.addGift)
}

type giftInput struct {
	ID   int64 `path:"id" minimum:"1"`
	Body wire.PeopleGiftInput
}

func (s *Service) addGift(ctx context.Context, in *giftInput) (*contactOutput, error) {
	listID, made, err := s.giftList(ctx, in.ID, in.Body.Name)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("contacts: gift for %d: %w", in.ID, err))
	}
	if !made {
		if _, _, err := kit.Lists(s.deps).Add(ctx, listID, &kit.ListRow{Name: in.Body.Name}); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("contacts: gift for %d: %w", in.ID, err))
		}
	}
	out, err := s.read(ctx, s.deps.DB, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

// giftList is the contact's gift list, made with name as its first row when
// there is none yet, and whether it was made now.
func (s *Service) giftList(ctx context.Context, id int64, name string) (listID int64, made bool, err error) {
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		c, err := lockContact(ctx, tx, id)
		if err != nil {
			return err
		}
		if c.giftListID != nil {
			listID = *c.giftListID
			return nil
		}
		l, err := kit.Lists(s.deps).MakeTx(ctx, tx, &kit.MakeList{
			Name: giftListName, Kind: GiftsKind, Under: contactThing(id), WhoAdds: store.ListAddParents, Ticks: true,
			Rows: []kit.ListRow{{Name: name}},
		})
		if err != nil {
			return err
		}
		listID, made = l.ID, true
		return setGiftList(ctx, tx, id, l.ID)
	})
	return listID, made, err
}
