package modules_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
)

// namesNothingHidden is each widget whose settings name something but that
// needs no tile seer, with the reason. A new widget that names a thing needs
// a home.TileSeer of its module or a row here.
var namesNothingHidden = map[string]string{
	"chores.person":    "a person's jobs are open to the family: chores.race.<id> hides only stars in the race",
	"me.person":        "the people are open to the family, and the person's own board gates who opens it",
	"calendar.day":     "its people only filter the family's calendar, which the calendar's own feeds gate",
	"basics.note":      "its words are typed on the tile and name nothing",
	"basics.countdown": "its day and words are typed on the tile and name nothing",
}

// TestEveryTileThatNamesAThingIsSeen holds every widget whose settings name
// something (one its module keeps a tile of for each thing, or a setting
// that picks an id, a list, the people or a number to follow) to one of: a
// tile seer of its module, the board's check of a followed number, or a
// reason in namesNothingHidden.
func TestEveryTileThatNamesAThingIsSeen(t *testing.T) {
	t.Parallel()
	r := modules.New(home.Deps{})
	seers := r.Deps().Src.TileSeers
	raw, err := os.ReadFile("../../docs/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalogue struct {
		Modules []struct {
			Widgets []struct {
				ID       string `json:"id"`
				Settings []struct {
					Key  string `json:"key"`
					Kind string `json:"kind"`
				} `json:"settings"`
			} `json:"widgets"`
		} `json:"modules"`
	}
	if err := json.Unmarshal(raw, &catalogue); err != nil {
		t.Fatal(err)
	}
	follows := map[string]bool{}
	names := map[string]bool{}
	for _, m := range catalogue.Modules {
		for _, w := range m.Widgets {
			if !r.PlacedOnce(w.ID) {
				names[w.ID] = true
			}
			for _, f := range w.Settings {
				switch {
				case f.Kind == "follow":
					follows[w.ID] = true
					names[w.ID] = true
				case f.Kind == "list", f.Kind == "people", strings.HasSuffix(f.Key, "Id"), f.Key == "ref":
					names[w.ID] = true
				}
			}
		}
	}
	for w := range names {
		t.Run(w, func(t *testing.T) {
			t.Parallel()
			covered := 0
			if seers[w] != nil {
				covered++
			}
			if follows[w] {
				covered++
			}
			if namesNothingHidden[w] != "" {
				covered++
			}
			if covered != 1 {
				t.Errorf("%s names a thing: it needs exactly one of a tile seer, a follow field or a reason in namesNothingHidden, and has %d", w, covered)
			}
		})
	}
	for w := range namesNothingHidden {
		if !names[w] {
			t.Errorf("namesNothingHidden lists %s, which names nothing or is no widget", w)
		}
	}
	for w := range seers {
		if !names[w] {
			t.Errorf("%s has a tile seer but the catalogue says it names nothing", w)
		}
	}
}
