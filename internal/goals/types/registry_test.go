package types

import (
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/goals/score"
)

// keys is the keys of the types, in order.
func keys(all []Type) []string {
	out := make([]string, 0, len(all))
	for _, t := range all {
		out = append(out, t.Key)
	}
	return out
}

// TestRegistry holds the registry's order, its refusals, and that what it
// hands out is a copy.
func TestRegistry(t *testing.T) {
	t.Parallel()
	t.Run("registry_lists_built_ins_then_extras", func(t *testing.T) {
		t.Parallel()
		bare, err := NewRegistry()
		if err != nil {
			t.Fatal(err)
		}
		builtIn := []string{"count", "habit", "measure", "checklist", "countdown"}
		if got := keys(bare.All()); !slices.Equal(got, builtIn) {
			t.Errorf("NewRegistry() lists %v, want %v", got, builtIn)
		}
		extra := waterings()
		r, err := NewRegistry(extra, pages())
		if err != nil {
			t.Fatal(err)
		}
		if got, want := keys(r.All()), append(slices.Clone(builtIn), "example.waterings", "example.pages"); !slices.Equal(got, want) {
			t.Errorf("NewRegistry(extra) lists %v, want %v", got, want)
		}

		all := r.All()
		all[0].Key, all[0].Frames[0] = "changed", score.FrameOpen
		*all[0].Fixed.Direction = score.AtMost
		extra.Frames[0], extra.Label = score.FrameOpen, "changed"
		again, ok := r.Get("count")
		switch {
		case !ok:
			t.Fatal("count is gone after changing what All returned")
		case again.Frames[0] != score.FrameByDate || *again.Fixed.Direction != score.AtLeast:
			t.Error("changing what All returned changed the registry")
		}
		if w, _ := r.Get("example.waterings"); w.Label == "changed" || w.Frames[0] == score.FrameOpen {
			t.Error("changing the extra after NewRegistry changed the registry")
		}
		if g := Generic(score.ShapeTotal); *g.Fixed.Direction != score.AtLeast {
			t.Error("changing a registry's type changed the built-in")
		}
		if len(bare.All()) != 5 {
			t.Error("two registries share their list")
		}
		if _, ok := bare.Get("example.waterings"); ok {
			t.Error("a registry built without the extra holds it")
		}
	})
	t.Run("registry_refuses_a_duplicate_key", func(t *testing.T) {
		t.Parallel()
		if _, err := NewRegistry(waterings(), waterings()); err == nil || !strings.Contains(err.Error(), `"example.waterings"`) {
			t.Errorf("a key listed twice among the extras: %v", err)
		}
		habit := waterings()
		habit.Key, habit.Module, habit.Hand = "habit", "", ""
		if _, err := NewRegistry(habit); err == nil || !strings.Contains(err.Error(), `"habit"`) {
			t.Errorf("an extra with a built-in's key: %v", err)
		}
		undotted := waterings()
		undotted.Key, undotted.Module, undotted.Hand = "plants", "", ""
		if _, err := NewRegistry(undotted); err == nil || !strings.Contains(err.Error(), `"plants"`) {
			t.Errorf("an extra with no dot: %v", err)
		}
		bad := waterings()
		bad.CatchUp = true
		if _, err := NewRegistry(bad); err == nil {
			t.Error("an extra that is not well formed is accepted")
		}
	})
}

// TestAnUnknownKeyFallsBackToItsShape holds For: a type whose key is gone is
// drawn and logged as its shape's generic type, and still scores.
func TestAnUnknownKeyFallsBackToItsShape(t *testing.T) {
	t.Parallel()
	t.Run("an_unknown_key_falls_back_to_its_shape", func(t *testing.T) {
		t.Parallel()
		r := registry(t)
		cases := []struct {
			key   string
			shape score.Shape
			want  string
		}{
			{"swimming", score.ShapeTotal, "count"},
			{"gone.offer", score.ShapeLevel, "measure"},
			{"", score.ShapeSteps, "checklist"},
			{"x", score.ShapeDate, "countdown"},
			{"example.waterings", score.ShapeTotal, "example.waterings"},
			{"habit", score.ShapeTotal, "habit"},
			{"habit", score.ShapeLevel, "measure"},
		}
		for _, c := range cases {
			got := r.For(c.key, c.shape)
			if got.Key != c.want {
				t.Errorf("For(%q, %s) is %q, want %q", c.key, c.shape, got.Key, c.want)
			}
			if len(got.Drawings) == 0 {
				t.Errorf("For(%q, %s) has no drawing", c.key, c.shape)
			}
		}
		typ := r.For("swimming", score.ShapeTotal)
		d := ownDefinition(typ)
		d.Frame, d.Rhythm, d.StartOn, d.DueOn = score.FrameByDate, score.RhythmMonth, day("2027-01-01"), day("2027-12-31")
		f := score.Score(d, score.Track{HasTarget: true, Target: q("12")}, nil, nil, nil, nil, day("2027-02-01"))
		if f.Family != score.FamilyAddsUp || f.Health != score.Push {
			t.Errorf("a goal of an unknown key reads %s and %s, want adds up and push", f.Family, f.Health)
		}
	})
}
