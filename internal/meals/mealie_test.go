package meals_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/mock/mealie"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	integrationPath = "/api/v1/integrations/" + meals.MealieKey
	feastTitle      = "Weekend feast"
	later           = "2026-12-10T09:00:00.000000"
)

// world is the whole server reading a stand-in Mealie.
type world struct {
	env  *apitest.Env
	mock *mealie.Mock
	url  string
}

// newWorld starts the stand-in and a server that has its token and, when
// public is not empty, the address a browser uses for it.
func newWorld(t *testing.T, token, public string) *world {
	t.Helper()
	mock := mealie.NewMock()
	srv := httptest.NewServer(mock)
	t.Cleanup(srv.Close)
	env := moduletest.New(t, apitest.WithSecrets(map[string]map[string]string{meals.MealieKey: {"API_TOKEN": token}}))
	env.People(t)
	settings := map[string]string{"address": srv.URL}
	if public != "" {
		settings["publicUrl"] = public
	}
	set := apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, integrationPath, wire.IntegrationInput{Settings: settings})
	apitest.WantStatus(t, set, http.StatusOK)
	return &world{env: env, mock: mock, url: srv.URL}
}

// sync presses Sync now as a parent and answers with the status.
func (w *world) sync(t *testing.T) int {
	t.Helper()
	return apitest.Do(t, w.env.AsParent(t), http.MethodPost, integrationPath+"/sync", nil).StatusCode
}

func (w *world) state(t *testing.T) wire.Integration {
	t.Helper()
	resp := apitest.Do(t, w.env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, i := range apitest.Decode[wire.IntegrationList](t, resp).Integrations {
		if i.Key == meals.MealieKey {
			return i
		}
	}
	t.Fatal("Mealie is not among the integrations")
	return wire.Integration{}
}

func (w *world) recipes(t *testing.T) map[string]wire.MealRecipeSummary {
	t.Helper()
	list := apitest.Decode[wire.MealRecipeList](t, apitest.Do(t, w.env.AsDevice(t), http.MethodGet, recipesPath, nil))
	out := map[string]wire.MealRecipeSummary{}
	for _, r := range list.Recipes {
		out[r.Title] = r
	}
	return out
}

// logs is every entry of the log about Mealie, as one text.
func (w *world) logs(t *testing.T) string {
	t.Helper()
	resp := apitest.Do(t, w.env.AsParent(t), http.MethodGet, "/api/v1/logs?subject="+meals.MealieKey+"&level=debug,info,warn,error&limit=200", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return bodyOf(t, resp)
}

func (w *world) detailCalls() int {
	n := 0
	for _, d := range meals.Dinners() {
		n += w.mock.Calls("/api/recipes/" + meals.DinnerSlug(&d))
	}
	return n + w.mock.Calls("/api/recipes/weekend-pancakes") + w.mock.Calls("/api/recipes/garden-soup")
}

func exec(t *testing.T, env *apitest.Env, sql string, args ...any) {
	t.Helper()
	if err := store.Exec(context.Background(), env.DB, "test setup", sql, args...); err != nil {
		t.Fatal(err)
	}
}

func TestFirstSyncFillsAndTheOverCapOneIsSkippedAndRecorded(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	apitest.WantStatus(t, apitest.Do(t, w.env.AsParent(t), http.MethodPost, integrationPath+"/sync", nil), http.StatusOK)
	got := w.recipes(t)
	for _, title := range []string{
		"Sheet pan chicken and peppers", "Spaghetti and meatballs", "Black bean tacos", "Vegetable fried rice",
		"Slow cooker chili", "Baked salmon with broccoli", "Garden soup", "Weekend pancakes", "Soon gone",
	} {
		if _, ok := got[title]; !ok {
			t.Errorf("%q did not land: %v", title, got)
		}
	}
	if _, ok := got[feastTitle]; ok || len(got) != 9 {
		t.Errorf("the recipe over the cap landed, or the rest did not: %d recipes", len(got))
	}
	if !strings.Contains(w.logs(t), "Skipped recipe "+feastTitle) {
		t.Error("the skipped recipe is not in the log by its title")
	}
	if s := w.state(t); s.State != "connected" || s.OKAt == nil {
		t.Errorf("state = %s, ok at %v", s.State, s.OKAt)
	}
}

func TestFirstSyncMapsTheAwkwardRecipes(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	w.sync(t)
	for _, tc := range []struct {
		title                      string
		prep, cook, servings       int
		ingredients, linkedSteps   int
		firstName, firstText, qty0 string
	}{
		{"Weekend pancakes", 15, 90, 4, 3, 1, "Flour", "2 cups flour", "2"},
		{"Garden soup", 0, 0, 0, 4, 0, "a good handful of parsley", "a good handful of parsley", ""},
	} {
		t.Run(tc.title, func(t *testing.T) {
			s := w.recipes(t)[tc.title]
			r := read(t, w.env, s.ID, "")
			if r.PrepMin != tc.prep || r.CookMin != tc.cook || !servesAs(r.Servings, tc.servings) || len(r.Ingredients) != tc.ingredients {
				t.Errorf("%+v", r)
			}
			linked := 0
			for _, st := range r.Steps {
				if len(st.Uses) > 0 {
					linked++
				}
			}
			if linked != tc.linkedSteps {
				t.Errorf("%d steps link ingredients, want %d", linked, tc.linkedSteps)
			}
			first := r.Ingredients[0]
			if first.Name != tc.firstName || first.Text != tc.firstText || (first.Quantity == nil) != (tc.qty0 == "") ||
				first.Quantity != nil && *first.Quantity != tc.qty0 {
				t.Errorf("first ingredient %+v", first)
			}
		})
	}
	// An ingredient of quantity 0 has no quantity and does not scale.
	r := read(t, w.env, w.recipes(t)["Weekend pancakes"].ID, "")
	if salt := r.Ingredients[2]; salt.Name != "Salt" || salt.Quantity != nil {
		t.Errorf("salt = %+v", salt)
	}
}

func TestASecondSyncWithNothingChangedMakesNoWrites(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	w.sync(t)
	fetched := w.detailCalls()
	if fetched == 0 {
		t.Fatal("the first run read no recipe")
	}
	stamp := func() string {
		s, err := store.QueryOne(t.Context(), w.env.DB, "stamp", store.Value[string],
			`SELECT coalesce(max(updated_at)::text, '') || count(*)::text FROM meal_recipes`)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	before := stamp()
	w.env.Clock.Advance(time.Hour)
	w.sync(t)
	if got := w.detailCalls(); got != fetched {
		t.Errorf("the second run read %d recipes again", got-fetched)
	}
	if stamp() != before {
		t.Error("the second run wrote")
	}
}

func TestAChangedRecipeUpdatesAndKeepsTheCookAndPrep(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	w.sync(t)
	id := w.recipes(t)["Weekend pancakes"].ID
	exec(t, w.env, `UPDATE meal_recipes SET cook_person_id = $2 WHERE id = $1`, id, w.env.Person(t, "Jo").ID)
	exec(t, w.env, `INSERT INTO meal_prep_templates (recipe_id, sort_order, text, days_before) VALUES ($1, 0, 'Make the batter', 1)`, id)

	w.mock.Edit(mealie.PancakeID, later, func(b map[string]any) {
		b["name"] = "Sunday pancakes"
		b["recipeIngredient"] = b["recipeIngredient"].([]map[string]any)[:1]
		b["recipeInstructions"] = []map[string]any{{"text": "Just fry them."}}
	})
	w.sync(t)

	got := w.recipes(t)
	if _, old := got["Weekend pancakes"]; old {
		t.Error("the old title is still there")
	}
	s := got["Sunday pancakes"]
	if s.ID != id {
		t.Fatalf("the recipe is a new row: %d, was %d", s.ID, id)
	}
	if s.CookPersonID == nil || *s.CookPersonID != w.env.Person(t, "Jo").ID {
		t.Errorf("the cook was lost: %v", s.CookPersonID)
	}
	r := read(t, w.env, id, "")
	if len(r.Ingredients) != 1 || len(r.Steps) != 1 || len(r.Prep) != 1 || r.Prep[0].Text != "Make the batter" {
		t.Errorf("recipe = %+v", r)
	}
}

func TestADeletedRecipeIsArchived(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	w.sync(t)
	id := w.recipes(t)["Soon gone"].ID
	w.mock.Drop(mealie.GoneID)
	w.sync(t)
	if _, ok := w.recipes(t)["Soon gone"]; ok {
		t.Error("still listed")
	}
	apitest.WantStatus(t, apitest.Do(t, w.env.AsDevice(t), http.MethodGet, recipePath(id), nil), http.StatusNotFound)
	if len(w.recipes(t)) != 8 {
		t.Errorf("%d recipes left, want 8", len(w.recipes(t)))
	}
}

func TestAFailedListArchivesNothing(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	w.sync(t)
	w.mock.Drop(mealie.GoneID)
	w.mock.FailList(1)
	if status := w.sync(t); status == http.StatusOK {
		t.Error("a failed run answered ok")
	}
	if _, ok := w.recipes(t)["Soon gone"]; !ok {
		t.Error("a recipe was archived by a run that did not read the list")
	}
	if s := w.state(t); s.State != "failing" || s.Failure == "" {
		t.Errorf("state = %s %q", s.State, s.Failure)
	}
	// The next clean run does what the failed one could not.
	w.sync(t)
	if _, ok := w.recipes(t)["Soon gone"]; ok {
		t.Error("the clean run did not archive it")
	}
}

func TestAWrongTokenSaysItNeedsConnectingAgain(t *testing.T) {
	t.Parallel()
	const wrong = "wrong-token-for-the-test"
	w := newWorld(t, wrong, "")
	if status := w.sync(t); status == http.StatusOK {
		t.Error("a run with a wrong token answered ok")
	}
	s := w.state(t)
	if s.State != "failing" || s.Failure != "The key was not accepted. Check it, or type it again." {
		t.Errorf("state = %s %q", s.State, s.Failure)
	}
	if len(w.recipes(t)) != 0 {
		t.Error("recipes landed")
	}
	check := apitest.Do(t, w.env.AsParent(t), http.MethodPost, integrationPath+"/check", nil)
	if check.StatusCode == http.StatusOK {
		t.Error("Check passed with a wrong token")
	}
}

func TestNoTokenIsInAnyLogOrAnswer(t *testing.T) {
	t.Parallel()
	for _, token := range []string{mealie.Token, "wrong-token-in-the-log"} {
		t.Run(token, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, token, "https://mealie.example.com")
			w.sync(t)
			apitest.Do(t, w.env.AsParent(t), http.MethodPost, integrationPath+"/check", nil)
			parent := w.env.AsParent(t)
			bodies := []string{
				w.logs(t),
				bodyOf(t, apitest.Do(t, parent, http.MethodGet, "/api/v1/integrations", nil)),
				bodyOf(t, apitest.Do(t, parent, http.MethodGet, recipesPath, nil)),
				bodyOf(t, apitest.Do(t, parent, http.MethodGet, "/api/v1/logs?level=debug,info,warn,error&limit=500", nil)),
				bodyOf(t, apitest.Do(t, parent, http.MethodGet, "/api/v1/notices", nil)),
			}
			for i, b := range bodies {
				if strings.Contains(b, token) || strings.Contains(strings.ToLower(b), "bearer ") {
					t.Errorf("body %d has the token", i)
				}
			}
		})
	}
}

func TestOnlyAParentIsSentTheLinkToMealie(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		public string
		reader func(*world, *testing.T) *apitest.Client
		want   string
	}{
		{"a parent", "https://mealie.example.com/", func(w *world, t *testing.T) *apitest.Client { return w.env.AsParent(t) }, "https://mealie.example.com/g/" + mealie.GroupSlug + "/r/garden-soup/"},
		{"a kid", "https://mealie.example.com", func(w *world, t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.env.Person(t, "Fi").ID) }, ""},
		{"a bare wall", "https://mealie.example.com", func(w *world, t *testing.T) *apitest.Client { return w.env.AsDevice(t) }, ""},
		{"a parent with no address set", "", func(w *world, t *testing.T) *apitest.Client { return w.env.AsParent(t) }, ""},
		{"a kid with no address set", "", func(w *world, t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.env.Person(t, "Fi").ID) }, ""},
		{"a parent with an address that is not one", "javascript:alert(1)", func(w *world, t *testing.T) *apitest.Client { return w.env.AsParent(t) }, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, mealie.Token, tc.public)
			w.sync(t)
			reader := tc.reader(w, t)
			list := apitest.Decode[wire.MealRecipeList](t, apitest.Do(t, reader, http.MethodGet, recipesPath, nil))
			var id int64
			for _, r := range list.Recipes {
				if r.Title == "Garden soup" {
					id = r.ID
					if r.EditURL != tc.want {
						t.Errorf("list editUrl = %q, want %q", r.EditURL, tc.want)
					}
				}
			}
			one := apitest.Decode[wire.MealRecipe](t, apitest.Do(t, reader, http.MethodGet, recipePath(id), nil))
			if one.EditURL != tc.want {
				t.Errorf("recipe editUrl = %q, want %q", one.EditURL, tc.want)
			}
		})
	}
}

func bodyOf(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// The seed saves the six dinners as the sync would, so a sync after it reads
// none of them again and keeps their cook and prep.
func TestASyncAfterTheSeedFindsTheSixDinnersCurrent(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	today := dates.Of(apitest.Now.In(time.UTC))
	senv := &seed.Env{DB: w.env.DB, Clock: w.env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
	if err := new(meals.Service).Seed(t.Context(), senv); err != nil {
		t.Fatal(err)
	}
	w.sync(t)
	for _, d := range meals.Dinners() {
		if n := w.mock.Calls("/api/recipes/" + meals.DinnerSlug(&d)); n != 0 {
			t.Errorf("%s was read again", d.Title)
		}
	}
	got := w.recipes(t)
	if len(got) != 9 {
		t.Errorf("%d recipes, want the six and three more", len(got))
	}
	if s := got["Sheet pan chicken and peppers"]; s.CookPersonID == nil {
		t.Error("the seeded cook was lost")
	}
}

func TestAnEmptyListArchivesEverythingAndTheReturnRevivesIt(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	w.sync(t)
	before := len(w.recipes(t))
	id := w.recipes(t)["Garden soup"].ID
	w.mock.Empty()
	if status := w.sync(t); status != http.StatusOK {
		t.Fatalf("an honest empty list answered %d", status)
	}
	if n := len(w.recipes(t)); n != 0 {
		t.Errorf("%d recipes left after an empty list, want 0", n)
	}
	w.mock.Restore()
	w.sync(t)
	if n := len(w.recipes(t)); n != before {
		t.Errorf("%d recipes after they returned, want %d", n, before)
	}
	apitest.WantStatus(t, apitest.Do(t, w.env.AsDevice(t), http.MethodGet, recipePath(id), nil), http.StatusOK)
}

func TestMoreRecipesThanTheCapFailsWithAReasonAndArchivesNothing(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	w.sync(t)
	before := len(w.recipes(t))
	w.mock.Drop(mealie.GoneID)
	w.mock.Fill(2000)
	if status := w.sync(t); status == http.StatusOK {
		t.Error("a list past the cap answered ok")
	}
	if n := len(w.recipes(t)); n != before {
		t.Errorf("%d recipes after a run past the cap, want %d", n, before)
	}
	if got := w.logs(t); !strings.Contains(got, "Mealie has more recipes than Meals reads") {
		t.Errorf("the log does not say why: %s", got)
	}
}

func TestASyncSaysWhatItReadAlsoWhenItIsNothing(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	w.sync(t)
	if got := w.logs(t); !strings.Contains(got, "Mealie listed 10. Added 9, changed 0, archived 0. Skipped 1.") {
		t.Errorf("first run not told: %s", got)
	}
	w.mock.Empty()
	w.sync(t)
	w.mock.Restore()
	if got := w.logs(t); !strings.Contains(got, "Mealie listed 0. Added 0, changed 0, archived 9.") {
		t.Errorf("empty run not told: %s", got)
	}
	if strings.Contains(w.logs(t), w.url) {
		t.Error("the address is in the log")
	}
}

func TestTheHintComesOnlyWhenAConnectedMealieHasNeverGivenARecipe(t *testing.T) {
	t.Parallel()
	const hint = "Connected. Mealie shows this key no recipes."
	tests := []struct {
		name string
		run  func(t *testing.T, w *world)
		want string
	}{
		{
			name: "connected by a Check only gives no hint",
			run: func(t *testing.T, w *world) {
				w.mock.Empty()
				apitest.WantStatus(t, apitest.Do(t, w.env.AsParent(t), http.MethodPost, integrationPath+"/check", nil), http.StatusOK)
			},
			want: "",
		},
		{
			name: "one good sync with zero recipes gives the hint",
			run: func(t *testing.T, w *world) {
				w.mock.Empty()
				w.sync(t)
			},
			want: hint,
		},
		{
			name: "a sync that read recipes gives none",
			run: func(t *testing.T, w *world) {
				w.sync(t)
			},
			want: "",
		},
		{
			name: "recipes read once and then none still give none",
			run: func(t *testing.T, w *world) {
				w.sync(t)
				w.mock.Empty()
				w.sync(t)
			},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, mealie.Token, "")
			tt.run(t, w)
			if h := w.state(t).SetupHint; h != tt.want {
				t.Errorf("hint %q, want %q", h, tt.want)
			}
		})
	}
}

func TestAnArchivedRecipeKeepsNoPictures(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	w.sync(t)
	id := w.recipes(t)[chickenTitle].ID
	if resp, _ := picture(t, w.env.AsDevice(t), id, ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("picture status %d", resp.StatusCode)
	}
	if count(t, w.env, "meal_recipe_images") == 0 {
		t.Fatal("no picture kept to begin with")
	}
	w.mock.Drop(meals.DinnerID(0))
	w.sync(t)
	if n := count(t, w.env, "meal_recipe_images"); n != 0 {
		t.Errorf("%d pictures kept for an archived recipe", n)
	}
}

func TestAnUnparsedLineIsReadAtSyncAndAFlatRecipeIsNotScaled(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	w.sync(t)
	id := w.recipes(t)["Garden soup"].ID
	// Garden soup does not say how many it serves, so servings asked change nothing.
	r := read(t, w.env, id, "?servings=3")
	type got struct{ name, text, qty, unit, note string }
	have := make([]got, 0, len(r.Ingredients))
	for _, g := range r.Ingredients {
		q := ""
		if g.Quantity != nil {
			q = *g.Quantity
		}
		have = append(have, got{g.Name, g.Text, q, g.Unit, g.Note})
	}
	want := []got{
		{"a good handful of parsley", "a good handful of parsley", "", "", ""},
		{"whatever vegetables are left", "whatever vegetables are left", "", "", ""},
		{"chopped carrots", "2 cups chopped carrots, peeled", "2", "cup", "peeled"},
		{"tomatoes", "1 (14 oz) can tomatoes", "1", "can", "14 oz"},
	}
	if !slices.Equal(have, want) {
		t.Errorf("ingredients = %+v, want %+v", have, want)
	}
}

func TestAKeptLineTheParserNowReadsIsFetchedOnceMore(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	w.sync(t)
	id := w.recipes(t)["Garden soup"].ID
	// As the recipe was kept before the parser: the line, nothing read.
	exec(t, w.env, `UPDATE meal_recipe_ingredients SET quantity_milli = NULL, unit = '', name = original_text, note = ''
		WHERE recipe_id = $1 AND original_text LIKE '2 cups%'`, id)
	before := w.mock.Calls("/api/recipes/garden-soup")
	w.sync(t)
	if got := w.mock.Calls("/api/recipes/garden-soup"); got != before+1 {
		t.Fatalf("garden soup fetched %d times after, %d before: want one more", got, before)
	}
	w.sync(t)
	if got := w.mock.Calls("/api/recipes/garden-soup"); got != before+1 {
		t.Errorf("a recipe with every readable line read was fetched again: %d, want %d", got, before+1)
	}
	if q := read(t, w.env, id, "").Ingredients[2].Quantity; q == nil || *q != "2" {
		t.Errorf("the carrots amount = %v, want 2", q)
	}
}

// servesAs is whether a recipe's servings are want, where 0 is not known.
func servesAs(got *int, want int) bool {
	if want == 0 {
		return got == nil
	}
	return got != nil && *got == want
}
