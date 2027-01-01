package projects_test

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/projects"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The hand-out, row by row: the same picks always give the same answer.
// People 1 and 2 are parents, 3 and 4 kids, 5 no longer active; 1 makes
// the project.
func TestTheHandOut(t *testing.T) {
	t.Parallel()
	const a, p = "anyone", "parent"
	cases := []struct {
		name     string
		whos     []string
		picked   []int64
		everyone bool
		want     []int64
	}{
		{"nobody picked", []string{a, p, a}, nil, true, []int64{0, 0, 0}},
		{"anyone rows go round in the order picked", []string{a, a, a, a, a}, []int64{3, 2, 4}, true, []int64{3, 2, 4, 3, 2}},
		{"parent rows go round the parents picked", []string{p, a, p, p}, []int64{3, 2, 1}, true, []int64{2, 3, 1, 2}},
		{"no parent picked: the maker", []string{p, a, p}, []int64{3, 4}, true, []int64{1, 3, 1}},
		{"a parents-only project passes over a kid", []string{a, a, p}, []int64{3, 2}, false, []int64{2, 2, 2}},
		{"only kids on a parents-only project", []string{a, p}, []int64{3, 4}, false, []int64{0, 1}},
		{"picked twice counts once", []string{a, a, a}, []int64{3, 3, 4}, true, []int64{3, 4, 3}},
		{"someone gone is passed over", []string{a, a}, []int64{5, 4}, true, []int64{4, 4}},
		{"someone not in the family is passed over", []string{a, p}, []int64{9}, true, []int64{0, 1}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			for range 3 {
				got := projects.HandOut(c.whos, c.picked, []int64{1, 2}, []int64{3, 4}, []int64{5}, c.everyone, 1)
				if !slices.Equal(got, c.want) {
					t.Fatalf("hand-out %v, want %v", got, c.want)
				}
			}
		})
	}
}

func handedTo(t *testing.T, w *world, p wire.Project) map[string]int64 {
	t.Helper()
	out := map[string]int64{}
	for _, it := range get[wire.ListDetail](t, w.parent, listPath(p.Lists[0].ListID)).Items {
		if it.PersonID != nil {
			out[it.Name] = *it.PersonID
		} else {
			out[it.Name] = 0
		}
	}
	return out
}

// Making a project hands its rows out: shopping and cooking to a parent,
// the rest round the helpers. Each row reaches its person's Today through
// the list, and a kid who is not a helper, or cannot see the project, has
// none of them.
func TestAProjectsRowsAreHandedOut(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	wren := w.ts.Person(t, "Wren").ID
	day := "2027-02-06"
	family := w.make(t, "hosting", "Game night", day, true, w.kidID, w.parentID)
	secret := w.make(t, "hosting", "Surprise", day, false, w.kidID)
	wantFamily := map[string]int64{
		"Pick a menu": w.parentID, "Ask about allergies": w.parentID, "Shop for food": w.parentID,
		"Clean the living room": w.kidID, "Set the table": w.parentID,
	}
	if got := handedTo(t, w, family); !maps.Equal(got, wantFamily) {
		t.Errorf("family project %v, want %v", got, wantFamily)
	}
	wantSecret := map[string]int64{
		"Pick a menu": w.parentID, "Ask about allergies": w.parentID, "Shop for food": w.parentID,
		"Clean the living room": 0, "Set the table": 0,
	}
	if got := handedTo(t, w, secret); !maps.Equal(got, wantSecret) {
		t.Errorf("parents-only project %v, want %v", got, wantSecret)
	}
	// What each reader's Today carries from the two lists: the rows given
	// to them, and nothing at all of a list they may not see.
	readers := []struct {
		name   string
		client *apitest.Client
		person int64
		mine   []string
		sees   []int64
	}{
		{"the parent", w.parent, w.parentID, []string{
			"Ask about allergies", "Ask about allergies", "Pick a menu", "Pick a menu",
			"Set the table", "Shop for food", "Shop for food",
		}, []int64{family.Lists[0].ListID, secret.Lists[0].ListID}},
		{"the kid helper", w.kid, w.kidID, []string{"Clean the living room"}, []int64{family.Lists[0].ListID}},
		{"the other kid", w.ts.AsPerson(t, wren), wren, []string{}, []int64{family.Lists[0].ListID}},
		{"the bare wall", w.wall, 0, []string{}, []int64{family.Lists[0].ListID}},
	}
	for _, rd := range readers {
		t.Run(rd.name, func(t *testing.T) {
			t.Parallel()
			mine := []string{}
			lists := map[int64]bool{}
			for _, td := range listTodos(t, rd.client) {
				list, _, _ := strings.Cut(td.ID, "-")
				id, err := strconv.ParseInt(list, 10, 64)
				if err != nil {
					t.Fatalf("todo id %q", td.ID)
				}
				lists[id] = true
				if rd.person != 0 && td.PersonID == rd.person {
					mine = append(mine, td.Title)
				}
			}
			slices.Sort(mine)
			if !slices.Equal(mine, rd.mine) {
				t.Errorf("rows given to them %v, want %v", mine, rd.mine)
			}
			for _, id := range []int64{family.Lists[0].ListID, secret.Lists[0].ListID} {
				if lists[id] != slices.Contains(rd.sees, id) {
					t.Errorf("list %d on Today: %v, want %v", id, lists[id], slices.Contains(rd.sees, id))
				}
			}
		})
	}
}

// listTodos is the list rows on a reader's Today.
func listTodos(t *testing.T, c *apitest.Client) []wire.Todo {
	t.Helper()
	var out []wire.Todo
	for _, td := range get[wire.TodoList](t, c, "/api/v1/todos").Items {
		if td.Source == "list" {
			out = append(out, td)
		}
	}
	return out
}

// A template's note lines, left out when it has none.
func TestATemplatesNotes(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	want := map[string][]string{
		"hosting": {"Ask about food allergies", "Spare blankets", "Bedtime"},
		"moving":  {"Label every box", "Keep the tools out"},
		"trip":    {"Check the weather", "Leave a key with someone"},
	}
	for key, lines := range want {
		if got := w.templates[key].Notes; !slices.Equal(got, lines) {
			t.Errorf("%s notes %v, want %v", key, got, lines)
		}
	}
}

// The schema holds a template's notes and a row's who, whatever writes them.
func TestTheSchemaHoldsNotesAndWho(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.templates["hosting"].ID
	long := strings.Repeat("x", 81)
	for _, c := range []struct {
		name string
		sql  string
		arg  any
		ok   bool
	}{
		{"six lines of 80", `UPDATE project_templates SET notes = $2 WHERE id = $1`, []string{strings.Repeat("x", 80), "b", "c", "d", "e", "f"}, true},
		{"no lines", `UPDATE project_templates SET notes = $2 WHERE id = $1`, []string{}, true},
		{"seven lines", `UPDATE project_templates SET notes = $2 WHERE id = $1`, []string{"a", "b", "c", "d", "e", "f", "g"}, false},
		{"a line of 81", `UPDATE project_templates SET notes = $2 WHERE id = $1`, []string{long}, false},
		{"an empty line", `UPDATE project_templates SET notes = $2 WHERE id = $1`, []string{"a", ""}, false},
		{"a null line", `UPDATE project_templates SET notes = ARRAY['a', NULL] WHERE id = $1 AND $2::text IS NULL`, nil, false},
		{"no notes at all", `UPDATE project_templates SET notes = NULL WHERE id = $1 AND $2::text IS NULL`, nil, false},
		{"who is parent", `UPDATE project_template_rows SET who = $2 WHERE template_id = $1`, "parent", true},
		{"who is someone else", `UPDATE project_template_rows SET who = $2 WHERE template_id = $1`, "kid", false},
		{"who is empty", `UPDATE project_template_rows SET who = $2 WHERE template_id = $1`, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := store.Exec(t.Context(), w.ts.DB, c.name, c.sql, id, c.arg)
			if (err == nil) != c.ok {
				t.Fatalf("err = %v, want ok %v", err, c.ok)
			}
			// Refused by the schema's own rule, not by a mistake in the test.
			if err != nil && !strings.Contains(err.Error(), "_check") && !strings.Contains(err.Error(), "null value") {
				t.Fatalf("refused for another reason: %v", err)
			}
		})
	}
}
