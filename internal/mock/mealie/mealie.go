// Package mealie is a stand-in for a Mealie recipe server that anyone can
// run: the few calls internal/meals makes (who the token is, the recipe list
// by page, one recipe by slug), answered in Mealie's own shapes over made-up
// recipes. It holds no real token and nothing in it reaches the internet. Run
// it with `make mock` and point the server at it with MOCK_MEALIE_URL.
//
// It answers as Mealie does where the reader depends on it: the token is a
// bearer and anything else is a 401, so a real token sent here by mistake
// would be refused and never kept.
//
// It holds the six sample dinners the dev seed saves (internal/meals), with
// the same ids and times, and some that are made to be awkward: a recipe of
// notes with no parsed ingredients, an ingredient of quantity 0, steps that
// link their ingredients and steps that do not, times written as words, a
// recipe with more ingredients than Meals keeps, and one that a test takes
// away. Photos are not served yet: the media route answers 404.
package mealie

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/meals"
)

// Token is the only token the stand-in accepts. The app uses it in place of
// the environment's whenever it is rerouted here, so a real token is never
// sent to a stand-in.
const Token = meals.StandInToken

// Ids of the made-up recipes that are not the six dinners.
const (
	NotesID   = "6d1e0000-0000-4000-8000-000000000101"
	PancakeID = "6d1e0000-0000-4000-8000-000000000102"
	FeastID   = "6d1e0000-0000-4000-8000-000000000103"
	GoneID    = "6d1e0000-0000-4000-8000-000000000104"
	// GroupSlug is the household's group in the stand-in: not "home", so a
	// link that guessed the name is wrong.
	GroupSlug = "family-kitchen"
)

type recipe struct {
	id, slug, name, updated string
	body                    map[string]any
}

// Mock is the stand-in. A test holds one to change what Mealie has.
type Mock struct {
	mux *http.ServeMux

	mu      sync.Mutex
	recipes []recipe
	failing int
	held    []recipe
	calls   map[string]int
}

// New builds the stand-in as a handler, for cmd/mock. now is unused: nothing
// in it moves with time.
func New(_ func() time.Time) http.Handler { return NewMock() }

// NewMock builds the stand-in with its recipes.
func NewMock() *Mock {
	m := &Mock{mux: http.NewServeMux(), calls: map[string]int{}}
	for n := range meals.Dinners() {
		raw, err := meals.SampleJSON(n)
		if err != nil {
			panic(err) // the data is in the code: a failure is a bug, found by any test
		}
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			panic(err)
		}
		m.add(body)
	}
	for _, body := range edgeRecipes() {
		m.add(body)
	}
	m.mux.HandleFunc("GET /api/users/self", m.keyed(m.self))
	m.mux.HandleFunc("GET /api/recipes", m.keyed(m.list))
	m.mux.HandleFunc("GET /api/recipes/{slug}", m.keyed(m.get))
	m.mux.HandleFunc("GET /api/media/recipes/", m.keyed(func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusNotFound, map[string]string{"detail": "Not Found"})
	}))
	return m
}

// ServeHTTP serves the stand-in.
func (m *Mock) ServeHTTP(w http.ResponseWriter, r *http.Request) { m.mux.ServeHTTP(w, r) }

func (m *Mock) add(body map[string]any) {
	text := func(key string) string {
		v, _ := body[key].(string)
		return v
	}
	m.recipes = append(m.recipes, recipe{id: text("id"), slug: text("slug"), name: text("name"), updated: text("updatedAt"), body: body})
}

// Drop takes a recipe away, as deleting it in Mealie does.
func (m *Mock) Drop(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.recipes {
		if m.recipes[i].id == id {
			m.recipes = append(m.recipes[:i], m.recipes[i+1:]...)
			return
		}
	}
}

// Empty makes the stand-in list no recipes, as a Mealie does for a user who
// sees none. Restore brings them back.
func (m *Mock) Empty() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.held, m.recipes = m.recipes, nil
}

// Restore brings back what Empty held.
func (m *Mock) Restore() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.recipes, m.held = append(m.recipes, m.held...), nil
}

// Fill adds n plain recipes, as a Mealie with a great many has.
func (m *Mock) Fill(n int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range n {
		id := fmt.Sprintf("6d1e0000-0000-4000-8000-%012d", 900000+i)
		m.recipes = append(m.recipes, recipe{id: id, slug: "filler-" + strconv.Itoa(i), name: "Filler " + strconv.Itoa(i), updated: "2026-01-01T00:00:00.000000"})
	}
}

// Edit changes a recipe, as editing it in Mealie does: change sees its body,
// and the recipe's updatedAt becomes at.
func (m *Mock) Edit(id, at string, change func(body map[string]any)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.recipes {
		if m.recipes[i].id != id {
			continue
		}
		change(m.recipes[i].body)
		m.recipes[i].body["updatedAt"] = at
		m.recipes[i].updated = at
		if name, ok := m.recipes[i].body["name"].(string); ok {
			m.recipes[i].name = name
		}
		return
	}
}

// FailList makes the next n asks for the list answer 500, as a Mealie that
// fell over would.
func (m *Mock) FailList(n int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failing = n
}

// Calls is how many times a route was asked, by its path.
func (m *Mock) Calls(path string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls[path]
}

func (m *Mock) keyed(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.calls[r.URL.Path]++
		m.mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer "+Token {
			reply(w, http.StatusUnauthorized, map[string]string{"detail": "Unauthorized"})
			return
		}
		next(w, r)
	}
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (m *Mock) self(w http.ResponseWriter, _ *http.Request) {
	reply(w, http.StatusOK, map[string]any{"id": "6d1e0000-0000-4000-8000-0000000000aa", "username": "dashboard", "admin": false, "groupSlug": GroupSlug})
}

// list is Mealie's page envelope over the recipes, as Mealie shapes a row of
// it: no ingredients, the ids and the time it changed.
func (m *Mock) list(w http.ResponseWriter, r *http.Request) {
	page, per := atoi(r.URL.Query().Get("page"), 1), atoi(r.URL.Query().Get("perPage"), 50)
	if page < 1 || per < 1 || per > 1000 {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"detail": "bad paging"})
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failing > 0 {
		m.failing--
		reply(w, http.StatusInternalServerError, map[string]string{"detail": "Internal Server Error"})
		return
	}
	from := min((page-1)*per, len(m.recipes))
	to := min(from+per, len(m.recipes))
	items := make([]map[string]any, 0, to-from)
	for _, rc := range m.recipes[from:to] {
		items = append(items, map[string]any{"id": rc.id, "slug": rc.slug, "name": rc.name, "updatedAt": rc.updated})
	}
	reply(w, http.StatusOK, map[string]any{
		"page": page, "per_page": per, "total": len(m.recipes), "total_pages": (len(m.recipes) + per - 1) / per,
		"items": items,
	})
}

func (m *Mock) get(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, rc := range m.recipes {
		if rc.slug == r.PathValue("slug") {
			reply(w, http.StatusOK, rc.body)
			return
		}
	}
	reply(w, http.StatusNotFound, map[string]string{"detail": "Recipe not found"})
}

func atoi(s string, otherwise int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return otherwise
	}
	return n
}

// row builds one of Mealie's ingredient rows.
func row(ref string, quantity *float64, unit, food, note, original string) map[string]any {
	g := map[string]any{"referenceId": ref, "quantity": quantity, "unit": nil, "food": nil, "note": note, "originalText": original, "display": original, "title": nil}
	if unit != "" {
		g["unit"] = map[string]any{"name": unit}
	}
	if food != "" {
		g["food"] = map[string]any{"name": food}
	}
	return g
}

func step(text string, refs ...string) map[string]any {
	links := make([]map[string]any, 0, len(refs))
	for _, r := range refs {
		links = append(links, map[string]any{"referenceId": r})
	}
	return map[string]any{"title": "", "summary": "", "text": text, "ingredientReferences": links}
}

func edge(id, slug, name string, servings any, prep, perform string, ings, steps []map[string]any) map[string]any {
	return map[string]any{
		"id": id, "slug": slug, "name": name, "description": "", "recipeServings": servings,
		"prepTime": prep, "performTime": perform, "orgURL": nil, "updatedAt": meals.SampleUpdatedAt,
		"recipeIngredient": ings, "recipeInstructions": steps,
	}
}

// edgeRecipes are the awkward ones.
func edgeRecipes() []map[string]any {
	zero, two, half := 0.0, 2.0, 0.5
	many := make([]map[string]any, 0, meals.MaxIngredients+1)
	for i := range meals.MaxIngredients + 1 {
		many = append(many, row(fmt.Sprintf("%s-i%d", FeastID, i), nil, "", "", "", fmt.Sprintf("Ingredient number %d", i+1)))
	}
	return []map[string]any{
		edge(NotesID, "garden-soup", "Garden soup", nil, "", "",
			[]map[string]any{
				row(NotesID+"-i0", nil, "", "", "a good handful of parsley", "a good handful of parsley"),
				row(NotesID+"-i1", nil, "", "", "whatever vegetables are left", "whatever vegetables are left"),
			},
			[]map[string]any{step("Chop everything and simmer until soft.")}),
		edge(PancakeID, "weekend-pancakes", "Weekend pancakes", 4.0, "15 minutes", "1 hr 30 min",
			[]map[string]any{
				row(PancakeID+"-i0", &two, "cup", "Flour", "", "2 cups flour"),
				row(PancakeID+"-i1", &half, "tsp", "Baking powder", "", "1/2 tsp baking powder"),
				row(PancakeID+"-i2", &zero, "", "Salt", "to taste", "salt, to taste"),
			},
			[]map[string]any{
				step("Whisk the flour, baking powder and salt.", PancakeID+"-i0", PancakeID+"-i1", PancakeID+"-i2"),
				step("Cook on a hot griddle until bubbles show, then flip."),
			}),
		edge(FeastID, "weekend-feast", "Weekend feast", 12.0, "PT2H", "PT3H", many,
			[]map[string]any{step("Cook it all.")}),
		edge(GoneID, "soon-gone", "Soon gone", 2.0, "PT5M", "PT10M",
			[]map[string]any{row(GoneID+"-i0", &two, "", "Egg", "", "2 eggs")},
			[]map[string]any{step("Boil the eggs.", GoneID+"-i0")}),
	}
}
