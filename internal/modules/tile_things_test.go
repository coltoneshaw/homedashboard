package modules_test

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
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
	"house.vacuum":     "its number only counts the vacuums GET /house sends, which leaves out each one the reader may not see",
	"basics.note":      "its words are typed on the tile and name nothing",
	"basics.countdown": "its day and words are typed on the tile and name nothing",
	"projects.coming":  "its board key is the page the reader already opens, and GET /projects leaves out each guest the reader may not see",
	"money.accounts":   "its shown refs only filter the accounts, and GET /money/accounts leaves out each one the reader may not see",
}

// keysNamingNothing is each key a widget keeps without a field (so only its
// parse knows it) that names nothing, with the reason. Every other such key
// is taken to name a thing: a new one needs a row here or a cover.
var keysNamingNothing = map[string]string{
	"date":   "a day to read the week for, with nothing of the household in it",
	"lift":   "the name of a lift in the person's own training, read through its personId",
	"module": "a module's id, which every reader of the board knows",
}

// fieldNamesNothing is each field kind that holds a value typed or picked
// on the tile, not a thing of the household.
var fieldNamesNothing = map[string]bool{
	"text": true, "textarea": true, "number": true, "switch": true, "select": true, "date": true,
}

// namesAThing says whether a widget keeps settings that name something:
// a field that picks a list, the people, a number to follow, or an id; or
// a key only its parse knows that keysNamingNothing does not excuse.
func namesAThing(key, kind string, isField bool) bool {
	switch {
	case kind == "follow", kind == "list", kind == "people", strings.HasSuffix(key, "Id"), key == "ref":
		return true
	case isField:
		return !fieldNamesNothing[kind]
	default:
		return keysNamingNothing[key] == ""
	}
}

// namingWidget is what the test reads of a widget in docs/catalogue.json.
type namingWidget struct {
	ID       string `json:"id"`
	Settings []struct {
		Key  string `json:"key"`
		Kind string `json:"kind"`
	} `json:"settings"`
	SettingKeys []string `json:"settingKeys"`
}

// uncovered is what is wrong with how the widgets are held: each widget
// that names a thing needs exactly one of a tile seer, a follow field or a
// reason, and no seer or reason is for a widget that names nothing.
func uncovered(widgets []namingWidget, placedOnce func(string) bool, seers map[string]home.TileSeer, reasons map[string]string) []string {
	var out []string
	names := map[string]bool{}
	for _, w := range widgets {
		kinds := map[string]string{}
		follows := false
		for _, f := range w.Settings {
			kinds[f.Key] = f.Kind
			follows = follows || f.Kind == "follow"
			if !slices.Contains(w.SettingKeys, f.Key) {
				out = append(out, fmt.Sprintf("%s has a field %s that its parse does not keep", w.ID, f.Key))
			}
		}
		for _, k := range w.SettingKeys {
			kind, isField := kinds[k]
			names[w.ID] = names[w.ID] || namesAThing(k, kind, isField)
		}
		if placedOnce(w.ID) && !names[w.ID] {
			continue
		}
		names[w.ID] = true
		covered := 0
		for _, c := range []bool{seers[w.ID] != nil, follows, reasons[w.ID] != ""} {
			if c {
				covered++
			}
		}
		if covered != 1 {
			out = append(out, fmt.Sprintf("%s names a thing: it needs exactly one of a tile seer, a follow field or a reason in namesNothingHidden, and has %d", w.ID, covered))
		}
	}
	for w := range reasons {
		if !names[w] {
			out = append(out, fmt.Sprintf("namesNothingHidden lists %s, which names nothing or is no widget", w))
		}
	}
	for w := range seers {
		if !names[w] {
			out = append(out, fmt.Sprintf("%s has a tile seer but the catalogue says it names nothing", w))
		}
	}
	slices.Sort(out)
	return out
}

// TestEveryTileThatNamesAThingIsSeen holds every widget whose settings name
// something (one its module keeps a tile of for each thing, or a key, with
// a field or known only to its parse, that picks an id, a list, the people
// or a number to follow) to one of: a tile seer of its module, the board's
// check of a followed number, or a reason in namesNothingHidden. The keys
// are the catalogue's settingKeys, which are what each widget's parse keeps.
func TestEveryTileThatNamesAThingIsSeen(t *testing.T) {
	t.Parallel()
	r := modules.New(home.Deps{})
	raw, err := os.ReadFile("../../docs/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalogue struct {
		Modules []struct {
			Widgets []namingWidget `json:"widgets"`
		} `json:"modules"`
	}
	if err := json.Unmarshal(raw, &catalogue); err != nil {
		t.Fatal(err)
	}
	var widgets []namingWidget
	for _, m := range catalogue.Modules {
		widgets = append(widgets, m.Widgets...)
	}
	for _, e := range uncovered(widgets, r.PlacedOnce, r.Deps().Src.TileSeers, namesNothingHidden) {
		t.Error(e)
	}
}

// The check itself: a key only a widget's parse keeps is held like a
// field, so one that names a thing with no cover fails.
func TestAKeyOnlyParseKeepsIsHeld(t *testing.T) {
	t.Parallel()
	once := func(string) bool { return true }
	seer := map[string]home.TileSeer{"pets.cat": seerOf{"pets.cat"}}
	for _, tc := range []struct {
		name    string
		keys    []string
		seers   map[string]home.TileSeer
		reasons map[string]string
		want    int
	}{
		{"a parse-only key with no cover", []string{"shown"}, nil, nil, 1},
		{"a parse-only key with a reason", []string{"shown"}, nil, map[string]string{"pets.cat": "why"}, 0},
		{"a parse-only key that names nothing", []string{"lift"}, nil, nil, 0},
		{"an id with no cover", []string{"petId"}, nil, nil, 1},
		{"nothing named, with a reason", []string{"lift"}, nil, map[string]string{"pets.cat": "why"}, 1},
		{"nothing named, with a seer", nil, seer, nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := namingWidget{ID: "pets.cat", SettingKeys: tc.keys}
			if got := uncovered([]namingWidget{w}, once, tc.seers, tc.reasons); len(got) != tc.want {
				t.Errorf("got %q, want %d complaints", got, tc.want)
			}
		})
	}
}
