package kit

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// ListAudience is who sees a list a parent makes or changes: everyone, or
// else its person and the parents, or the parents alone on the family's.
func ListAudience(forEveryone bool, personID int64) Audience {
	switch {
	case forEveryone:
		return Everyone()
	case personID != 0:
		return OnlyPeople(personID)
	}
	return ParentsOnly()
}

// ListEdit is a parent's change to a list. Only what is set changes.
type ListEdit struct {
	Name *string
	// Fields, when set, are all the fields its rows carry from now on.
	Fields *[]home.ListField
	// ForEveryone, when set, is who sees it (ListAudience).
	ForEveryone *bool
	WhoAdds     *string
	PersonID    *int64
	ClearPerson bool
	IsOnPlus    *bool
	HasPage     *bool
}

// Edit changes a list: a parent's, and never a list its module manages,
// whoever asks. Adding a field is always fine; taking one away is a 422
// that names it while an open row carries it. Who sees it changes only
// when ForEveryone says otherwise than now, or when the person of a list
// that is not for everyone changes: then the rule on the list is written
// again as ListAudience says, as Make writes it.
func (k ListsKit) Edit(ctx context.Context, id int64, e *ListEdit) (ListView, error) {
	v, err := k.get(ctx, id)
	if err != nil {
		return ListView{}, err
	}
	if !auth.From(ctx).Parent() {
		return ListView{}, NeedsParent()
	}
	if v.Kind.ModuleManaged {
		return ListView{}, Refuse(listModuleManaged)
	}
	c, err := edited(&v, e)
	if err != nil {
		return ListView{}, err
	}
	before, beforeErr := k.audience(ctx, &v.List)
	forEveryone := v.ForEveryone
	if e.ForEveryone != nil {
		forEveryone = *e.ForEveryone
	}
	reshow := forEveryone != v.ForEveryone || (!forEveryone && c.PersonID != v.PersonID)
	var l store.List
	err = k.d.DB.InTx(ctx, func(tx store.Tx) error {
		if err := k.lock(ctx, tx, id); err != nil {
			return err
		}
		if err := k.stillUsed(ctx, tx, &v, &c); err != nil {
			return err
		}
		l, err = store.ListUpdateTx(ctx, tx, id, &c)
		if errors.Is(err, store.ErrReferenced) {
			return Invalid("That person is not in the family.")
		}
		if err != nil {
			return fmt.Errorf("kit: change list %d: %w", id, err)
		}
		if !reshow {
			return nil
		}
		return reshowList(ctx, tx, id, ListAudience(forEveryone, c.PersonID))
	})
	if err != nil {
		return ListView{}, err
	}
	k.tell(ctx, ListChanged, &l, &v.Kind)
	if reshow {
		// Those who saw it before learn it has gone from them.
		k.tellTo(ctx, ListChanged, &l, &v.Kind, before, beforeErr)
		k.d.Bus.Publish(ctx, events.Event{Type: ListChanged, Topics: []string{"visibility"}, Parents: true})
	}
	return k.Get(ctx, id)
}

// edited is the list as the change leaves it, checked as Make checks a new
// one.
func edited(v *ListView, e *ListEdit) (store.ListChange, error) {
	c := store.ListChange{
		Name: v.Name, PersonID: v.PersonID, WhoAdds: v.WhoAdds,
		UsesNote: v.UsesNote, UsesAmount: v.UsesAmount, UsesLabel: v.UsesLabel, UsesDay: v.UsesDay, UsesPerson: v.UsesPerson,
		UsesPrice: v.UsesPrice, IsOnPlus: v.IsOnPlus, HasPage: v.HasPage,
	}
	if e.Name != nil {
		c.Name = PlainText(*e.Name)
		if n := len([]rune(c.Name)); n < 1 || n > 60 {
			return c, Invalid("The name must be 1 to 60 characters.")
		}
	}
	if e.WhoAdds != nil {
		switch *e.WhoAdds {
		case store.ListAddAnyone, store.ListAddSignedIn, store.ListAddParents:
			c.WhoAdds = *e.WhoAdds
		default:
			return c, Invalid("Who adds must be anyone, signed_in or parents.")
		}
	}
	switch {
	case e.PersonID != nil && e.ClearPerson:
		return c, Invalid("Send a person or clear the person, not both.")
	case e.PersonID != nil:
		c.PersonID = *e.PersonID
	case e.ClearPerson:
		c.PersonID = 0
	}
	if e.IsOnPlus != nil {
		c.IsOnPlus = *e.IsOnPlus
	}
	if e.HasPage != nil {
		c.HasPage = *e.HasPage
	}
	if e.Fields == nil {
		return c, nil
	}
	c.UsesNote, c.UsesAmount, c.UsesLabel, c.UsesDay, c.UsesPerson, c.UsesPrice = false, false, false, false, false, false
	for _, f := range *e.Fields {
		if !v.Kind.Allows(f) {
			return c, Invalid(fmt.Sprintf("A %s list has no %s.", strings.ToLower(v.Kind.Label), f))
		}
		switch f {
		case home.ListNote:
			c.UsesNote = true
		case home.ListAmount:
			c.UsesAmount = true
		case home.ListLabel:
			c.UsesLabel = true
		case home.ListDay:
			c.UsesDay = true
		case home.ListPerson:
			c.UsesPerson = true
		case home.ListPrice:
			c.UsesPrice = true
		}
	}
	if merges(&v.Kind, &store.List{UsesAmount: c.UsesAmount}) && c.UsesPrice {
		return c, Invalid(listMergesNoPrice)
	}
	return c, nil
}

// stillUsed is a 422 naming the first field the change takes away that an
// open row still carries.
func (k ListsKit) stillUsed(ctx context.Context, tx store.Tx, v *ListView, c *store.ListChange) error {
	after := store.List{UsesNote: c.UsesNote, UsesAmount: c.UsesAmount, UsesLabel: c.UsesLabel, UsesDay: c.UsesDay, UsesPerson: c.UsesPerson, UsesPrice: c.UsesPrice}
	var gone []home.ListField
	for _, f := range home.ListFields {
		if listUses(&v.List, f) && !listUses(&after, f) {
			gone = append(gone, f)
		}
	}
	if len(gone) == 0 {
		return nil
	}
	using, err := store.ListOpenUsing(ctx, tx, v.ID)
	if err != nil {
		return fmt.Errorf("kit: change list %d: %w", v.ID, err)
	}
	for _, f := range home.ListFields {
		if slices.Contains(gone, f) && using[string(f)] > 0 {
			return Invalid(fmt.Sprintf("An open row still has %s.", fieldWithArticle(&v.Kind, f)))
		}
	}
	return nil
}

// fieldWithArticle is a field as a sentence names it: "a day", "an amount",
// and the label by the name its kind gives it, "a store".
func fieldWithArticle(kind *home.ListKind, f home.ListField) string {
	switch {
	case f == home.ListAmount:
		return "an amount"
	case f == home.ListLabel && kind.LabelName != "":
		return "a " + strings.ToLower(kind.LabelName)
	}
	return "a " + string(f)
}

// reshowList writes the rule on a list again in tx. Show only writes a
// thing that has no rule yet, and Everyone writes none; a list's own rule is
// what the parent chose, written on the list as Make writes it, so nothing
// lists.everything says later changes it.
func reshowList(ctx context.Context, tx store.Tx, id int64, a Audience) error {
	if err := store.VisibilityForgetTx(ctx, tx, ListThing(id)); err != nil {
		return fmt.Errorf("kit: change list %d: %w", id, err)
	}
	err := store.VisibilityShowTx(ctx, tx, store.VisibilityRule{
		Thing: ListThing(id), Audience: a.audience, PersonIDs: a.people, Locked: a.locked,
	})
	if errors.Is(err, store.ErrReferenced) {
		return Invalid("That person is not in the family.")
	}
	if err != nil {
		return fmt.Errorf("kit: change list %d: %w", id, err)
	}
	AddFact(ctx, Fact{Label: "list", Value: ListThing(id) + " to " + a.String()})
	return nil
}
