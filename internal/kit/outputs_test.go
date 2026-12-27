package kit_test

import (
	"context"
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// petThings are what a pets module lists; nil is a module that is off.
type petThings []home.Thing

func (p petThings) Things(context.Context) ([]home.Thing, error) { return p, nil }

var pets = petThings{
	{ID: "pets.pets", Name: "Pets", Open: true},
	{ID: "pets.pet.rex", Name: "Rex", Parent: "pets.pets", Open: true},
	{ID: "pets.pet.tom", Name: "Tom", Parent: "pets.pets", Open: false},
}

func petOutput(parentsOnly bool, chains ...[]string) *home.Output {
	return &home.Output{
		Key: "pets.walks", Module: "pets", ParentsOnly: parentsOnly,
		Reveals: func(context.Context, home.GoalPicked, int64) ([][]string, error) { return chains, nil },
	}
}

// TestMayReadSaysNoToWhatItCannotCheck holds the platform's rule for who
// reads an output: a parent always, anyone else only through the rules on
// chains of things the module lists, with each head's open default.
func TestMayReadSaysNoToWhatItCannotCheck(t *testing.T) {
	t.Parallel()
	kid := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 1, Role: auth.RoleKid}
	parent := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 2, Role: auth.RoleParent}
	rex, tom := []string{"pets.pet.rex", "pets.pets"}, []string{"pets.pet.tom", "pets.pets"}
	cases := []struct {
		name   string
		viewer auth.Principal
		listed petThings
		out    *home.Output
		want   bool
	}{
		{"an open thing, by a kid", kid, pets, petOutput(false, rex), true},
		{"an open thing, by the wall", theWall, pets, petOutput(false, rex), true},
		{"a closed thing, by a kid", kid, pets, petOutput(false, tom), false},
		{"one closed thing of two", kid, pets, petOutput(false, rex, tom), false},
		{"a closed thing, by a parent", parent, pets, petOutput(false, tom), true},
		{"for parents only, by a kid", kid, pets, petOutput(true, rex), false},
		{"no chain", kid, pets, petOutput(false), false},
		{"a thing not listed", kid, pets, petOutput(false, []string{"pets.pet.ghost", "pets.pets"}), false},
		{"a chain that skips its parent", kid, pets, petOutput(false, []string{"pets.pet.rex"}), false},
		{"a module that is off", kid, nil, petOutput(false, rex), false},
		{"no Reveals", kid, pets, &home.Output{Key: "pets.walks", Module: "pets"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			sight := sightWith(t, c.viewer)
			d := home.Deps{Src: &home.Sources{Visibles: []home.ModuleThings{{Module: "pets", Source: c.listed}}}}
			got, err := kit.MayRead(t.Context(), d, sight, c.out, home.GoalPicked{}, 0)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("may read %v, want %v", got, c.want)
			}
		})
	}
}

// TestMayReadFollowsTheRuleOnTheChain holds that a parent's rule on the
// thing decides over its open default.
func TestMayReadFollowsTheRuleOnTheChain(t *testing.T) {
	t.Parallel()
	kid := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 1, Role: auth.RoleKid}
	sight := sightWith(t, kid, store.VisibilityRule{Thing: "pets.pet.rex", Audience: store.AudienceParents})
	d := home.Deps{Src: &home.Sources{Visibles: []home.ModuleThings{{Module: "pets", Source: pets}}}}
	got, err := kit.MayRead(t.Context(), d, sight, petOutput(false, []string{"pets.pet.rex", "pets.pets"}), home.GoalPicked{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got {
		t.Error("a kid may read a thing a parent kept for parents")
	}
}

// TestMayReadAsksNothingOfAModuleThatIsOff holds that the switch is asked
// first: an off module's Reveals and things are not run, for a parent or a
// kid, and the answer is no.
func TestMayReadAsksNothingOfAModuleThatIsOff(t *testing.T) {
	t.Parallel()
	kid := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 1, Role: auth.RoleKid}
	parent := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 2, Role: auth.RoleParent}
	cases := []struct {
		name   string
		viewer auth.Principal
		on     bool
		want   bool
	}{
		{"off, by a kid", kid, false, false},
		{"off, by a parent", parent, false, false},
		{"on, by a kid", kid, true, true},
		{"on, by a parent", parent, true, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			asked := false
			out := &home.Output{
				Key: "pets.walks", Module: "pets",
				Reveals: func(context.Context, home.GoalPicked, int64) ([][]string, error) {
					asked = true
					return [][]string{{"pets.pet.rex", "pets.pets"}}, nil
				},
			}
			d := home.Deps{Src: &home.Sources{
				Visibles: []home.ModuleThings{{Module: "pets", Source: pets}},
				ModuleOn: func(_ context.Context, module string) (bool, error) { return module != "pets" || c.on, nil },
			}}
			got, err := kit.MayRead(t.Context(), d, sightWith(t, c.viewer), out, home.GoalPicked{}, 0)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("may read %v, want %v", got, c.want)
			}
			if !c.on && asked {
				t.Error("Reveals was asked of a module that is off")
			}
		})
	}
}

// petPages are the pages each module lists as things (home.Sources.Pages).
func petPages(_ context.Context, module string) ([]home.Thing, error) {
	switch module {
	case "pets":
		return []home.Thing{
			{ID: "pets.page", Name: "Pets", Open: true},
			{ID: "pets.page.vet", Name: "Vet", Parent: "pets.page", Open: false},
		}, nil
	case "vets":
		return []home.Thing{{ID: "vets.page", Name: "Vets", Open: true}}, nil
	}
	return nil, nil
}

// TestMayReadKnowsItsOwnModulesPages holds that an output may name its own
// module's pages, each with its own open default and the rule a parent set
// on it, and never another module's page.
func TestMayReadKnowsItsOwnModulesPages(t *testing.T) {
	t.Parallel()
	kid := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 1, Role: auth.RoleKid}
	parent := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 2, Role: auth.RoleParent}
	page := []string{"pets.page"}
	kept := store.VisibilityRule{Thing: "pets.page", Audience: store.AudienceParents}
	cases := []struct {
		name   string
		viewer auth.Principal
		rules  []store.VisibilityRule
		chain  []string
		want   bool
	}{
		{"its own page, by a kid", kid, nil, page, true},
		{"its own page, by the wall", theWall, nil, page, true},
		{"its own page kept for parents, by a kid", kid, []store.VisibilityRule{kept}, page, false},
		{"its own closed page, by a kid", kid, nil, []string{"pets.page.vet", "pets.page"}, false},
		{"its own closed page, by a parent", parent, nil, []string{"pets.page.vet", "pets.page"}, true},
		{"another module's page, by a kid", kid, nil, []string{"vets.page"}, false},
		{"another module's page, by the wall", theWall, nil, []string{"vets.page"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			sight := sightWith(t, c.viewer, c.rules...)
			d := home.Deps{Src: &home.Sources{Visibles: []home.ModuleThings{{Module: "pets", Source: pets}}, Pages: petPages}}
			got, err := kit.MayRead(t.Context(), d, sight, petOutput(false, c.chain), home.GoalPicked{}, 0)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("may read %v, want %v", got, c.want)
			}
		})
	}
}

// TestMayReadSaysWhichSwitchFailed holds that the three reads of the rule
// (MayRead, MayReadEach, MayReadAll) fail on a switch they cannot read with
// the same words, and wrap the cause.
func TestMayReadSaysWhichSwitchFailed(t *testing.T) {
	t.Parallel()
	cause := errors.New("boom")
	d := home.Deps{Src: &home.Sources{
		ModuleOn: func(context.Context, string) (bool, error) { return false, cause },
	}}
	o := petOutput(false, []string{"pets.pet.rex", "pets.pets"})
	sight := sightWith(t, auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 1, Role: auth.RoleKid})
	const want = "kit: pets.walks switch: boom"
	reads := map[string]func() error{
		"MayRead": func() error {
			_, err := kit.MayRead(t.Context(), d, sight, o, home.GoalPicked{}, 0)
			return err
		},
		"MayReadEach": func() error {
			_, err := kit.MayReadEach(t.Context(), d, sight, o, home.GoalPicked{}, []int64{1})
			return err
		},
		"MayReadAll": func() error {
			_, err := kit.MayReadAll(t.Context(), d, sight, []kit.ReadAsk{{Output: o}})
			return err
		},
	}
	for name, read := range reads {
		t.Run(name, func(t *testing.T) {
			err := read()
			if !errors.Is(err, cause) || err.Error() != want {
				t.Errorf("error %v, want %q wrapping the cause", err, want)
			}
		})
	}
}
