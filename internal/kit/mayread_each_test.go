package kit_test

import (
	"context"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// countedThings is a module's things that counts how often it is read.
type countedThings struct {
	list  petThings
	reads *atomic.Int32
}

func (c countedThings) Things(ctx context.Context) ([]home.Thing, error) {
	c.reads.Add(1)
	return c.list.Things(ctx)
}

// TestMayReadEachIsMayReadForEachPerson holds MayReadEach to MayRead asked
// person by person, in the order given, and holds that it reads the switch
// and the things once however many people are asked.
func TestMayReadEachIsMayReadForEachPerson(t *testing.T) {
	t.Parallel()
	kid := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 1, Role: auth.RoleKid}
	parent := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: 2, Role: auth.RoleParent}
	// Each person's read is about a different thing: 1 an open pet, 2 a
	// closed one, 3 nothing, 4 a pet not listed, 5 both pets.
	byPerson := map[int64][][]string{
		1: {{"pets.pet.rex", "pets.pets"}},
		2: {{"pets.pet.tom", "pets.pets"}},
		4: {{"pets.pet.ghost", "pets.pets"}},
		5: {{"pets.pet.rex", "pets.pets"}, {"pets.pet.tom", "pets.pets"}},
	}
	perPerson := func(parentsOnly bool) *home.Output {
		return &home.Output{
			Key: "pets.walks", Module: "pets", ParentsOnly: parentsOnly,
			Reveals: func(_ context.Context, _ home.GoalPicked, person int64) ([][]string, error) {
				return byPerson[person], nil
			},
		}
	}
	people := []int64{5, 4, 3, 2, 1}
	cases := []struct {
		name   string
		viewer auth.Principal
		on     bool
		out    *home.Output
		want   []int64
	}{
		{"a kid", kid, true, perPerson(false), []int64{1}},
		{"the wall", theWall, true, perPerson(false), []int64{1}},
		{"a parent", parent, true, perPerson(false), people},
		{"for parents only, by a kid", kid, true, perPerson(true), nil},
		{"for parents only, by a parent", parent, true, perPerson(true), people},
		{"no Reveals", kid, true, &home.Output{Key: "pets.walks", Module: "pets"}, nil},
		{"a module that is off, by a kid", kid, false, perPerson(false), nil},
		{"a module that is off, by a parent", parent, false, perPerson(false), nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var switches, reads atomic.Int32
			d := home.Deps{Src: &home.Sources{
				Visibles: []home.ModuleThings{{Module: "pets", Source: countedThings{pets, &reads}}},
				ModuleOn: func(context.Context, string) (bool, error) { switches.Add(1); return c.on, nil },
			}}
			sight := sightWith(t, c.viewer)
			got, err := kit.MayReadEach(t.Context(), d, sight, c.out, home.GoalPicked{}, people)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("may read for %v, want %v", got, c.want)
			}
			if n := switches.Load(); n != 1 {
				t.Errorf("the switch was read %d times, want once", n)
			}
			if n := reads.Load(); n > 1 {
				t.Errorf("the things were read %d times, want at most once", n)
			}
			var one []int64
			for _, person := range people {
				ok, err := kit.MayRead(t.Context(), d, sight, c.out, home.GoalPicked{}, person)
				if err != nil {
					t.Fatal(err)
				}
				if ok {
					one = append(one, person)
				}
			}
			if !slices.Equal(got, one) {
				t.Errorf("MayReadEach says %v, MayRead says %v", got, one)
			}
		})
	}
}

// TestMayReadEachOfNobodyReadsNothing holds that no people asks nothing.
func TestMayReadEachOfNobodyReadsNothing(t *testing.T) {
	t.Parallel()
	d := home.Deps{Src: &home.Sources{
		ModuleOn: func(context.Context, string) (bool, error) {
			t.Error("the switch was read for nobody")
			return true, nil
		},
	}}
	got, err := kit.MayReadEach(t.Context(), d, sightWith(t, theWall), petOutput(false), home.GoalPicked{}, nil)
	if err != nil || got != nil {
		t.Errorf("got %v, %v", got, err)
	}
}
