package kit_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

func as(t *testing.T, p auth.Principal) context.Context {
	t.Helper()
	return auth.With(t.Context(), auth.Identity{Principal: p})
}

func TestWhoMayActForWhom(t *testing.T) {
	t.Parallel()
	callers := map[string]auth.Principal{
		"the wall":       {Kind: auth.KindDevice, DeviceID: 1},
		"a parent":       {Kind: auth.KindPIN, PersonID: 1, Role: auth.RoleParent},
		"a parent (sso)": {Kind: auth.KindSSO, PersonID: 2, Role: auth.RoleParent},
		"fi":             {Kind: auth.KindPIN, PersonID: fi, Role: auth.RoleKid},
		"a write token":  {Kind: auth.KindService, Scope: auth.ScopeWrite},
	}
	// Whose thing, then who may change it.
	want := map[string]map[int64]bool{
		"the wall":       {fi: true, wren: true, 0: true},
		"a parent":       {fi: true, wren: true, 0: true},
		"a parent (sso)": {fi: true, wren: true, 0: true},
		"fi":             {fi: true, wren: false, 0: true},
		"a write token":  {fi: true, wren: true, 0: true},
	}
	for name, caller := range callers {
		for person, may := range want[name] {
			err := kit.ActFor(as(t, caller), person)
			if may && err != nil || !may && !errors.Is(err, home.ErrForbidden) {
				t.Errorf("%s acting for person %d: %v, want allowed %v", name, person, err, may)
			}
		}
	}
}

func TestOnlyTheOwnerSeesWhatIsPrivate(t *testing.T) {
	t.Parallel()
	const alex, jo = 1, 2
	for name, tc := range map[string]struct {
		caller auth.Principal
		may    bool
	}{
		"the owner":        {auth.Principal{Kind: auth.KindPIN, PersonID: alex, Role: auth.RoleParent}, true},
		"the other parent": {auth.Principal{Kind: auth.KindPIN, PersonID: jo, Role: auth.RoleParent}, false},
		"the wall":         {auth.Principal{Kind: auth.KindDevice, DeviceID: 1}, false},
		"an admin token":   {auth.Principal{Kind: auth.KindService, Scope: auth.ScopeAdmin}, false},
		"nobody":           {auth.Principal{}, false},
	} {
		err := kit.OnlyOwner(as(t, tc.caller), alex)
		if tc.may != (err == nil) || !tc.may && !errors.Is(err, home.ErrForbidden) {
			t.Errorf("%s: %v, want allowed %v", name, err, tc.may)
		}
		if kit.IsOwner(as(t, tc.caller), alex) != tc.may {
			t.Errorf("%s: IsOwner disagrees with OnlyOwner", name)
		}
	}
}

func TestActorIsWhoeverSignedIn(t *testing.T) {
	t.Parallel()
	if id, ok := kit.Actor(as(t, auth.Principal{Kind: auth.KindPIN, PersonID: 3, Role: auth.RoleKid})); !ok || id != 3 {
		t.Errorf("a kid signed in: %d, %v", id, ok)
	}
	for name, caller := range map[string]auth.Principal{
		"the wall": {Kind: auth.KindDevice, DeviceID: 1}, "a token": {Kind: auth.KindService, Scope: auth.ScopeAdmin},
		"a proxy user with no person": {Kind: auth.KindSSO, Role: auth.RoleParent},
	} {
		if id, ok := kit.Actor(as(t, caller)); ok || id != 0 {
			t.Errorf("%s is an actor: %d", name, id)
		}
	}
}

// people is a fake kit.PeopleReader: who exists, and how often it was asked.
type people struct {
	byID  map[int64]store.Person
	asked int
}

func (p *people) PersonGet(_ context.Context, id int64) (store.Person, error) {
	p.asked++
	person, ok := p.byID[id]
	if !ok {
		return store.Person{}, fmt.Errorf("store: get person %d: %w", id, store.ErrNotFound)
	}
	return person, nil
}

// The made-up family: Alex and Jo are parents, Fi and Wren kids; Sam has
// left. Nobody has id 99.
const alex, jo, fi, wren, sam, nobody = 1, 2, 3, 4, 5, 99

func family() *people {
	return &people{byID: map[int64]store.Person{
		alex: {ID: alex, Role: auth.RoleParent, Active: true},
		jo:   {ID: jo, Role: auth.RoleParent, Active: true},
		fi:   {ID: fi, Role: auth.RoleKid, Active: true},
		wren: {ID: wren, Role: auth.RoleKid, Active: true},
		sam:  {ID: sam, Role: auth.RoleKid, Active: false},
	}}
}

var _ kit.PeopleReader = (*store.DB)(nil)

// refusedWith says whether err is a home.Refused with exactly that sentence.
func refusedWith(err error, sentence string) bool {
	var refused home.Refused
	return errors.As(err, &refused) && refused.Msg == sentence
}

func TestDoneByIsTheKidWhoeverIsNamed(t *testing.T) {
	t.Parallel()
	for name, kid := range map[string]auth.Principal{
		"fi by pin": {Kind: auth.KindPIN, DeviceID: 1, PersonID: fi, Role: auth.RoleKid},
		"fi by sso": {Kind: auth.KindSSO, PersonID: fi, Role: auth.RoleKid},
	} {
		for _, named := range []int64{0, fi, wren, alex, sam, nobody} {
			fam := family()
			doneBy, enteredBy, err := kit.DoneBy(as(t, kid), fam, named)
			if err != nil || doneBy != fi || enteredBy != fi {
				t.Errorf("%s naming %d: %d, %d, %v; want fi, fi", name, named, doneBy, enteredBy, err)
			}
			if fam.asked != 0 {
				t.Errorf("%s naming %d: people were read %d times", name, named, fam.asked)
			}
		}
	}
}

func TestDoneByAParentNamesAnyone(t *testing.T) {
	t.Parallel()
	for name, parent := range map[string]auth.Principal{
		"alex by pin": {Kind: auth.KindPIN, DeviceID: 1, PersonID: alex, Role: auth.RoleParent},
		"alex by sso": {Kind: auth.KindSSO, PersonID: alex, Role: auth.RoleParent},
	} {
		ctx := as(t, parent)

		fam := family()
		if doneBy, enteredBy, err := kit.DoneBy(ctx, fam, 0); err != nil || doneBy != alex || enteredBy != alex {
			t.Errorf("%s naming nobody: %d, %d, %v; want alex, alex", name, doneBy, enteredBy, err)
		}
		if fam.asked != 0 {
			t.Errorf("%s naming nobody: people were read", name)
		}

		for _, named := range []int64{alex, jo, fi, wren} {
			doneBy, enteredBy, err := kit.DoneBy(ctx, family(), named)
			if err != nil || doneBy != named || enteredBy != alex {
				t.Errorf("%s naming %d: %d, %d, %v; want %d, alex", name, named, doneBy, enteredBy, err, named)
			}
		}

		if _, _, err := kit.DoneBy(ctx, family(), sam); !refusedWith(err, "That person is not here any more.") {
			t.Errorf("%s naming someone who left: %v", name, err)
		}
		_, _, err := kit.DoneBy(ctx, family(), nobody)
		if !errors.Is(err, store.ErrNotFound) {
			t.Errorf("%s naming nobody's id: %v, want store.ErrNotFound", name, err)
		}
		var refused home.Refused
		if errors.As(err, &refused) || errors.Is(err, home.ErrForbidden) {
			t.Errorf("%s naming nobody's id: %v is a refusal, want only not found", name, err)
		}
	}
}

func TestDoneByRefusesABareScreen(t *testing.T) {
	t.Parallel()
	for name, caller := range map[string]auth.Principal{
		"the wall":          {Kind: auth.KindDevice, DeviceID: 1},
		"nobody":            {},
		"no kind":           {Kind: auth.KindNone},
		"a pin with no one": {Kind: auth.KindPIN, DeviceID: 1, Role: auth.RoleParent},
	} {
		for _, named := range []int64{0, fi, alex, nobody} {
			fam := family()
			doneBy, enteredBy, err := kit.DoneBy(as(t, caller), fam, named)
			if !refusedWith(err, "Tap your face first.") || doneBy != 0 || enteredBy != 0 {
				t.Errorf("%s naming %d: %d, %d, %v; want refused", name, named, doneBy, enteredBy, err)
			}
			if fam.asked != 0 {
				t.Errorf("%s naming %d: people were read", name, named)
			}
		}
	}
}

func TestDoneByRefusesAToken(t *testing.T) {
	t.Parallel()
	for _, scope := range []string{auth.ScopeRead, auth.ScopeWrite, auth.ScopeAdmin} {
		token := auth.Principal{Kind: auth.KindService, Scope: scope}
		for _, named := range []int64{0, fi, alex} {
			fam := family()
			doneBy, enteredBy, err := kit.DoneBy(as(t, token), fam, named)
			if !errors.Is(err, home.ErrForbidden) || doneBy != 0 || enteredBy != 0 {
				t.Errorf("a %s token naming %d: %d, %d, %v; want home.ErrForbidden", scope, named, doneBy, enteredBy, err)
			}
			if fam.asked != 0 {
				t.Errorf("a %s token naming %d: people were read", scope, named)
			}
		}
	}
}

func TestDoneByRefusesASignInLinkedToNoPerson(t *testing.T) {
	t.Parallel()
	for _, role := range []string{auth.RoleParent, auth.RoleKid} {
		unlinked := auth.Principal{Kind: auth.KindSSO, Role: role}
		for _, named := range []int64{0, fi, alex, sam, nobody} {
			fam := family()
			doneBy, enteredBy, err := kit.DoneBy(as(t, unlinked), fam, named)
			if !refusedWith(err, "Link this sign-in to a person in Admin to log.") || doneBy != 0 || enteredBy != 0 {
				t.Errorf("an unlinked %s sign-in naming %d: %d, %d, %v; want refused", role, named, doneBy, enteredBy, err)
			}
			if fam.asked != 0 {
				t.Errorf("an unlinked %s sign-in naming %d: people were read", role, named)
			}
		}
	}
}

func TestActivePerson(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		id       int64
		wantID   int64
		notFound bool
	}{
		{"an active person", fi, fi, false},
		{"a person who has left", sam, 0, true},
		{"nobody", nobody, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := kit.ActivePerson(t.Context(), family(), tc.id)
			if errors.Is(err, store.ErrNotFound) != tc.notFound || (err != nil) != tc.notFound {
				t.Fatalf("error = %v, want not found %v", err, tc.notFound)
			}
			if got.ID != tc.wantID {
				t.Errorf("person %d, want %d", got.ID, tc.wantID)
			}
		})
	}
}
