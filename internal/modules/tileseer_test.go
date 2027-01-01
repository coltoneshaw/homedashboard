package modules_test

import (
	"context"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
)

// seerOf is a tile seer naming the widgets it is given and hiding none.
type seerOf []string

func (s seerOf) NamingWidgets() []string { return s }
func (s seerOf) HiddenTiles(_ context.Context, tiles []home.Tile) ([]bool, error) {
	return make([]bool, len(tiles)), nil
}

// A module may bring two tile seers, each for its own widgets, and both
// are kept. Two seers for one widget, a module's against the kit's list
// seer included, are refused at start.
func TestTileSeersAreClaimedPerWidget(t *testing.T) {
	t.Parallel()
	two := modules.Of(home.Deps{}, []modules.Module{{
		ID: "pets", Name: "Pets", About: "Core.", Core: true,
		Widgets:  []modules.Widget{{ID: "pets.cat"}, {ID: "pets.dog"}},
		Services: []any{seerOf{"pets.cat"}, seerOf{"pets.dog"}},
	}}).Deps().Src.TileSeers
	for _, w := range []string{"pets.cat", "pets.dog"} {
		if got := two[w]; got == nil || got.NamingWidgets()[0] != w {
			t.Errorf("%s's seer is %v", w, got)
		}
	}
	for _, tc := range []struct {
		name string
		mods []modules.Module
	}{
		{"two modules, one widget", []modules.Module{
			{ID: "pets", Name: "Pets", About: "Core.", Core: true, Widgets: []modules.Widget{{ID: "pets.cat"}}, Services: []any{seerOf{"pets.cat"}}},
			{ID: "vets", Name: "Vets", About: "Core.", Core: true, Services: []any{seerOf{"pets.cat"}}},
		}},
		{"one module, one widget twice", []modules.Module{
			{ID: "pets", Name: "Pets", About: "Core.", Core: true, Widgets: []modules.Widget{{ID: "pets.cat"}}, Services: []any{seerOf{"pets.cat"}, seerOf{"pets.cat"}}},
		}},
		{"a module's and the kit's list seer", []modules.Module{
			{ID: "lists", Name: "Lists", About: "Core.", Core: true, Widgets: []modules.Widget{{ID: "lists.list"}}, Services: []any{seerOf{"lists.list"}}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				if msg, _ := recover().(string); !strings.Contains(msg, "tile seer") {
					t.Errorf("start-up said %q, want a refusal of the second tile seer", msg)
				}
			}()
			modules.Of(home.Deps{}, tc.mods)
		})
	}
}
