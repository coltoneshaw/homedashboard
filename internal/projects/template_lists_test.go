package projects_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// listTilesAt is where each list tile of a template points, by its size.
func listTilesAt(d wire.ProjectTemplateDetail) map[string]int {
	out := map[string]int{}
	for _, tile := range d.Tiles {
		if tile.Widget == "lists.list" && tile.ListAt != nil {
			out[tile.Size] = *tile.ListAt
		}
	}
	return out
}

// A template's list tiles follow their lists: reordered, a tile moves with
// its list; dropped, its tile goes and never lands on another list.
func TestTemplateListTilesFollowTheirLists(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "hosting", "Party", "2027-03-10", true)
	shop := w.addList(t, p.ID, "Shop")
	games := w.addList(t, p.ID, "Games")
	w.arrange(t, p)
	board := get[wire.Board](t, w.parent, "/api/v1/boards/"+p.BoardKey)
	items := board.Items
	for _, tile := range []struct {
		size string
		list int64
	}{{"3x2", shop.ListID}, {"4x2", games.ListID}} {
		settings, err := json.Marshal(map[string]any{"listId": tile.list})
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, wire.BoardItem{ID: "lists." + tile.size, Widget: "lists.list", Size: tile.size, Settings: settings})
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, "/api/v1/boards/"+p.BoardKey, wire.BoardInput{Items: items}), http.StatusOK)

	saved := w.save(t, p, "Party again")
	d := get[wire.ProjectTemplateDetail](t, w.parent, templatePath(saved.ID))
	if want := map[string]int{"2x2": 0, "3x2": 1, "4x2": 2}; !maps.Equal(listTilesAt(d), want) {
		t.Fatalf("saved tiles at %v, want %v", listTilesAt(d), want)
	}
	tasks, shopID, gamesID := d.Lists[0].ID, d.Lists[1].ID, d.Lists[2].ID
	none := []wire.ProjectTemplateRowNew{}
	steps := []struct {
		name  string
		lists []wire.ProjectTemplateListNew
		want  map[string]int
		names []string
	}{
		{"reordered", []wire.ProjectTemplateListNew{
			{ID: &tasks, Rows: none}, {ID: &gamesID, Name: new("Games"), Rows: none}, {ID: &shopID, Name: new("Shop"), Rows: none},
		}, map[string]int{"2x2": 0, "3x2": 2, "4x2": 1}, []string{"", "Games", "Shop"}},
		{"shop dropped", []wire.ProjectTemplateListNew{
			{Rows: none}, {Name: new("Drinks"), Rows: none}, {ID: &gamesID, Name: new("Games"), Rows: none},
		}, map[string]int{"2x2": 0, "4x2": 2}, []string{"", "Drinks", "Games"}},
		{"games renamed", []wire.ProjectTemplateListNew{
			{Rows: none}, {ID: &gamesID, Name: new("Board games"), Rows: none},
		}, map[string]int{"2x2": 0, "4x2": 1}, []string{"", "Board games"}},
	}
	for _, s := range steps {
		resp := apitest.Do(t, w.parent, http.MethodPut, templatePath(saved.ID)+"/lists", wire.ProjectTemplateLists{Lists: s.lists})
		apitest.WantStatus(t, resp, http.StatusOK)
		for _, got := range []wire.ProjectTemplateDetail{
			apitest.Decode[wire.ProjectTemplateDetail](t, resp),
			get[wire.ProjectTemplateDetail](t, w.parent, templatePath(saved.ID)),
		} {
			if !maps.Equal(listTilesAt(got), s.want) {
				t.Errorf("%s: tiles at %v, want %v", s.name, listTilesAt(got), s.want)
			}
			names := make([]string, len(got.Lists))
			for i, l := range got.Lists {
				if l.Name != nil {
					names[i] = *l.Name
				}
			}
			if strings.Join(names, "|") != strings.Join(s.names, "|") || got.Template.Lists != len(s.names) {
				t.Errorf("%s: lists %q (%d), want %q", s.name, names, got.Template.Lists, s.names)
			}
		}
	}
}

// A PUT of a template's lists is refused when the lists break a rule.
func TestTemplateListsAreChecked(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	other := w.save(t, w.make(t, "trip", "Away", "2027-03-10", true), "Other trip")
	saved := w.save(t, w.make(t, "trip", "Away", "2027-03-10", true), "Our trip")
	d := get[wire.ProjectTemplateDetail](t, w.parent, templatePath(saved.ID))
	theirs := get[wire.ProjectTemplateDetail](t, w.parent, templatePath(other.ID)).Lists[1].ID
	packing := d.Lists[1].ID
	none := []wire.ProjectTemplateRowNew{}
	tasks := wire.ProjectTemplateListNew{Rows: none}
	named := func(name string) wire.ProjectTemplateListNew {
		return wire.ProjectTemplateListNew{Name: new(name), Rows: none}
	}
	forty1 := make([]wire.ProjectTemplateRowNew, 41)
	for i := range forty1 {
		forty1[i] = wire.ProjectTemplateRowNew{Name: "Row", Who: "anyone"}
	}
	cases := []struct {
		name  string
		lists []wire.ProjectTemplateListNew
	}{
		{"no lists", []wire.ProjectTemplateListNew{}},
		{"seven lists", []wire.ProjectTemplateListNew{tasks, named("a"), named("b"), named("c"), named("d"), named("e"), named("f")}},
		{"a named tasks list", []wire.ProjectTemplateListNew{named("Tasks")}},
		{"a tasks list with a price", []wire.ProjectTemplateListNew{{UsesPrice: true, Rows: none}}},
		{"an extra list with no name", []wire.ProjectTemplateListNew{tasks, {Rows: none}}},
		{"an extra list with a blank name", []wire.ProjectTemplateListNew{tasks, named("  ")}},
		{"two lists of one name", []wire.ProjectTemplateListNew{tasks, named("Shop"), named("Shop ")}},
		{"a parent's row on an extra list", []wire.ProjectTemplateListNew{tasks, {Name: new("Shop"), Rows: []wire.ProjectTemplateRowNew{{Name: "Wine", Who: "parent"}}}}},
		{"a blank row", []wire.ProjectTemplateListNew{{Rows: []wire.ProjectTemplateRowNew{{Name: " ", Who: "anyone"}}}}},
		{"41 rows", []wire.ProjectTemplateListNew{{Rows: forty1}}},
		{"an extra list first", []wire.ProjectTemplateListNew{{ID: &packing, Rows: none}}},
		{"another template's list", []wire.ProjectTemplateListNew{tasks, {ID: &theirs, Name: new("Packing"), Rows: none}}},
		{"one list twice", []wire.ProjectTemplateListNew{tasks, {ID: &packing, Name: new("A"), Rows: none}, {ID: &packing, Name: new("B"), Rows: none}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, templatePath(saved.ID)+"/lists",
				wire.ProjectTemplateLists{Lists: c.lists}), http.StatusUnprocessableEntity)
		})
	}
}

// A project made from the built-in trip gets its Packing list after the
// tasks list, with rows on the trip's days and handed to nobody, though the
// trip has people.
func TestMakingATripPacks(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	d := get[wire.ProjectTemplateDetail](t, w.parent, templatePath(w.templates["trip"].ID))
	if len(d.Lists) != 2 || d.Lists[1].Name == nil || *d.Lists[1].Name != "Packing" || d.Template.Lists != 2 {
		t.Fatalf("the trip's lists %+v", d.Lists)
	}
	day := "2027-03-10"
	p := w.make(t, "trip", "Away", day, false, w.kidID, w.parentID)
	if want := []string{"Away", "Packing"}; strings.Join(listNames(p), "|") != strings.Join(want, "|") {
		t.Fatalf("lists %q, want %q", listNames(p), want)
	}
	want := map[string]int{"Clothes": 2, "Chargers": 1, "Snacks": 1, "Toothbrushes": 0}
	packing := get[wire.ListDetail](t, w.parent, listPath(p.Lists[1].ListID))
	if len(packing.Items) != len(want) {
		t.Fatalf("packing %+v", packing.Items)
	}
	for _, it := range packing.Items {
		before, ok := want[it.Name]
		if !ok || it.PersonID != nil || it.Day == nil || *it.Day != dates.MustParse(day).AddDays(-before).String() {
			t.Errorf("row %+v", it)
		}
	}
}
