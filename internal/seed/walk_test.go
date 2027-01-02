package seed_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/calendar"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	moneyynab "github.com/coltoneshaw/homedashboard/internal/money/ynab"
	"github.com/coltoneshaw/homedashboard/internal/movies"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// pick fills one path parameter: from a query that picks one seeded row, or
// a fixed value for a key the code names.
type pick struct {
	query string
	fixed string
}

// row picks the first seeded row a query finds, as text.
func row(query string) pick { return pick{query: query} }

// fixed is a key the code names, not a row.
func fixed(value string) pick { return pick{fixed: value} }

// ids fill every path parameter of every GET route, by the route's path and
// the parameter's name. A route with a parameter not here fails the walk:
// add a row for it.
var ids = map[string]map[string]pick{
	"/boards/{key}":                            {"key": row(`SELECT key FROM boards ORDER BY key LIMIT 1`)},
	"/calendar/events/{id}":                    {"id": row(`SELECT id::text FROM calendar_events ORDER BY id LIMIT 1`)},
	"/contacts/{id}":                           {"id": row(`SELECT id::text FROM contacts ORDER BY id LIMIT 1`)},
	"/fitness/workouts/{id}":                   {"id": row(`SELECT id::text FROM fitness_workouts ORDER BY id LIMIT 1`)},
	"/goal-containers/{id}":                    {"id": row(`SELECT id::text FROM goal_containers ORDER BY id LIMIT 1`)},
	"/goal-containers/{id}/entries":            {"id": row(`SELECT id::text FROM goal_containers ORDER BY id LIMIT 1`)},
	"/goal-series/{id}":                        {"id": row(`SELECT id::text FROM goal_series ORDER BY id LIMIT 1`)},
	"/goal-types/{key}/fields/{field}/choices": {"key": fixed("money.balance"), "field": fixed("account")},
	"/goals/{id}":                              {"id": row(`SELECT id::text FROM goals ORDER BY id LIMIT 1`)},
	"/goals/{id}/entries":                      {"id": row(`SELECT id::text FROM goals ORDER BY id LIMIT 1`)},
	"/house/cameras/{id}/snapshot":             {"id": row(`SELECT entity_key FROM house_devices WHERE kind = 'camera' ORDER BY entity_key LIMIT 1`)},
	"/house/vacuums/{id}/rooms":                {"id": row(`SELECT entity_key FROM house_devices WHERE kind = 'vacuum' ORDER BY entity_key LIMIT 1`)},
	"/house/vacuums/{id}/map":                  {"id": row(`SELECT entity_key FROM house_devices WHERE kind = 'vacuum' ORDER BY entity_key LIMIT 1`)},
	"/idle/photos/{id}/image":                  {"id": row(`SELECT asset_id FROM idle_immich_photos ORDER BY asset_id LIMIT 1`)},
	"/integrations/immich/albums/{id}/preview": {"id": row(`SELECT album_id FROM idle_immich_albums ORDER BY id LIMIT 1`)},
	"/integrations/immich/albums/{id}/preview/photos/{photoId}/image": {
		"id":      row(`SELECT album_id FROM idle_immich_albums ORDER BY id LIMIT 1`),
		"photoId": row(`SELECT asset_id FROM idle_immich_photos ORDER BY asset_id LIMIT 1`),
	},
	"/integrations/{key}/authorize/callback":     {"key": fixed(calendar.Google)},
	"/integrations/{key}/fields/{field}/choices": {"key": fixed(movies.SeerrKey), "field": fixed("request_user_id")},
	"/integrations/{key}/holds/{id}":             {"key": fixed(moneyynab.Key), "id": fixed("months")},
	"/lists/{id}":                                {"id": row(`SELECT id::text FROM lists ORDER BY id LIMIT 1`)},
	"/meals/recipes/{id}":                        {"id": row(`SELECT id::text FROM meal_recipes ORDER BY id LIMIT 1`)},
	"/meals/recipes/{id}/image":                  {"id": row(`SELECT id::text FROM meal_recipes ORDER BY id LIMIT 1`)},
	"/modules/{id}/settings":                     {"id": fixed("money")},
	"/modules/{id}/uses":                         {"id": fixed("money")},
	"/visibility/{thing}/uses":                   {"thing": fixed("money.page")},
	"/projects/templates/{id}":                   {"id": row(`SELECT id::text FROM project_templates ORDER BY id LIMIT 1`)},
	"/movies/films/{id}":                         {"id": row(`SELECT tmdb_key::text FROM movie_films ORDER BY tmdb_key LIMIT 1`)},
	"/movies/films/{id}/poster":                  {"id": row(`SELECT tmdb_key::text FROM movie_films ORDER BY tmdb_key LIMIT 1`)},
	"/money/categories/{ref}":                    {"ref": row(`SELECT outside_ref FROM money_categories WHERE NOT hidden ORDER BY month DESC, sort_order, id LIMIT 1`)},
}

// queries fill the query parameters of a GET route, by the route's path and
// the parameter's name. A required one not here fails the walk; an optional
// one here is sent too, so the route reads the seeded rows.
var queries = map[string]map[string]pick{
	"/fitness/coming":    {"personId": lifter},
	"/fitness/exercises": {"personId": lifter},
	"/fitness/history":   {"personId": lifter, "exercise": row(`SELECT lift FROM fitness_sets ORDER BY workout_id, lift_order LIMIT 1`)},
	"/fitness/next":      {"personId": lifter, "kind": fixed("lift")},
	"/fitness/plates":    {"tenths": fixed("1350")},
	"/goal-series":       {"ids": row(`SELECT string_agg(id::text, ',') FROM (SELECT id FROM goal_series ORDER BY id LIMIT 5) s`)},
	"/goal-skips":        {"goalId": row(`SELECT goal_id::text FROM goal_skips ORDER BY id LIMIT 1`)},
	"/log":               {"personId": kid},
	"/meals/plan":        {"from": row(`SELECT min(on_date)::text FROM meal_plan`), "to": row(`SELECT (min(on_date) + 13)::text FROM meal_plan`)},
	"/money/kid":         {"personId": kid},
	// A level with a pick, and the two fitness totals added up (miles over the
	// month, as the walk's day is a Monday morning, and workouts over the week)
	// for the person who runs most.
	"/outputs/read": {"ask": row(`SELECT json_build_array(
		(SELECT json_build_object('key', 'money.balance', 'picked', json_build_object('account', json_build_array(outside_ref)))
			FROM money_accounts WHERE NOT closed ORDER BY name, id LIMIT 1),
		json_build_object('key', 'fitness.miles', 'personId', w.person_id, 'window', 'month'),
		json_build_object('key', 'fitness.workouts', 'personId', w.person_id, 'window', 'week'))::text
		FROM (SELECT person_id FROM fitness_workouts WHERE kind = 'run'
			GROUP BY person_id ORDER BY count(*) DESC, person_id LIMIT 1) w`)},
	// Who may read a number: one ask, the household's money in and out.
	"/outputs/readers": {"ask": fixed(`{"key":"money.flow"}`)},
	"/today/day":       {"personId": kid},
}

// rows names the list routes a seeded household fills, by the array in the
// answer that holds the rows. A parent's answer must be a 200 with at least
// one: an empty list here means the seed or the read lost its rows. Lists
// tied to the hour (notices, today) are left out.
var rows = map[string]string{
	"/boards/{key}":                 "items",
	"/calendar/events":              "events",
	"/calendar/feeds":               "feeds",
	"/chores/jobs":                  "jobs",
	"/chores/ticks":                 "ticks",
	"/devices":                      "devices",
	"/fitness/history":              "sessions",
	"/fitness/regulars":             "regulars",
	"/fitness/strength":             "lifts",
	"/fitness/workouts":             "workouts",
	"/goal-containers":              "containers",
	"/goal-containers/{id}/entries": "entries",
	"/goal-entries":                 "entries",
	"/goal-series":                  "goals",
	"/goal-skips":                   "skips",
	"/goal-types":                   "types",
	"/goals":                        "goals",
	"/house/things":                 "things",
	"/idle/photos":                  "photos",
	"/integrations":                 "integrations",
	"/log":                          "entries",
	"/logs":                         "entries",
	"/made-boards":                  "boards",
	"/meals/plan":                   "days",
	"/meals/recipes":                "recipes",
	"/meals/recipes/{id}":           "ingredients",
	"/meals/stock":                  "items",
	"/modules":                      "modules",
	"/money/accounts":               "accounts",
	"/money/budget":                 "categories",
	"/money/categories":             "categories",
	"/money/coming":                 "items",
	"/movies/films":                 "films",
	"/people":                       "people",
	"/pillars":                      "pillars",
	"/rewards":                      "rewards",
	"/rewards/redemptions":          "redemptions",
	"/stars/ledger":                 "entries",
	"/tasks":                        "items",
	"/themes":                       "themes",
	"/todos":                        "items",
	"/visibility":                   "things",
}

// lifter is the person with the most seeded workouts; kid is the first kid.
var (
	lifter = row(`SELECT person_id::text FROM fitness_workouts GROUP BY person_id ORDER BY count(*) DESC, person_id LIMIT 1`)
	kid    = row(`SELECT id::text FROM people WHERE role = 'kid' ORDER BY sort_order, id LIMIT 1`)
)

var param = regexp.MustCompile(`\{([A-Za-z]+)\}`)

// TestEveryReadAnswersOverTheSeed walks every GET route the server
// documents, over the seeded household with every integration connected to
// its stand-in and every job run once, as a parent and as a kid. No answer
// may be a 5xx: a kid may be refused, never failed. The stand-ins are
// guarded, so a read that writes to an outside system fails here too.
func TestEveryReadAnswersOverTheSeed(t *testing.T) {
	t.Parallel()
	o := &outward{t: t}
	env := moduletest.New(t, o.connected()...)
	env.Seeded(t)
	for _, job := range env.Modules.Jobs() {
		// A job may fail against a stand-in; the reads after it are tested.
		if err := job.Run(t.Context()); err != nil {
			t.Logf("%s: %v", job.Name, err)
		}
	}

	parent := env.AsParent(t)
	resp := apitest.Do(t, parent, http.MethodGet, "/api/v1/openapi.json", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	doc := apitest.Decode[struct {
		Paths map[string]map[string]operation `json:"paths"`
	}](t, resp)

	for path := range rows {
		if _, ok := doc.Paths[path]["get"]; !ok {
			t.Errorf("rows names %s, which is not a GET route", path)
		}
	}
	var paths []string
	for path, ops := range doc.Paths {
		if op, ok := ops["get"]; ok {
			paths = append(paths, path)
			for _, p := range op.Parameters {
				if p.In == "query" && p.Required {
					if _, ok := queries[path][p.Name]; !ok {
						t.Errorf("GET %s: no pick for the required query %q: add one to queries", path, p.Name)
					}
				}
			}
		}
	}
	sort.Strings(paths)
	if len(paths) < 50 {
		t.Fatalf("the document has %d GET routes: the walk is not looking at the server", len(paths))
	}

	readers := []struct {
		name   string
		client *apitest.Client
	}{
		{"a parent", parent},
		{"a kid", env.AsPerson(t, env.Person(t, "Fi").ID)},
	}
	for _, path := range paths {
		at, ok := fill(t, env.DB, path)
		if !ok {
			continue
		}
		if field, ok := rows[path]; ok {
			if status, n := count(t, env.URL+"/api/v1"+at, parent, field); status != http.StatusOK || n == 0 {
				t.Errorf("GET %s as a parent: %d with %d %s, want 200 with at least one", at, status, n, field)
			}
		}
		for _, r := range readers {
			if status := get(t, env.URL+"/api/v1"+at, r.client); status >= http.StatusInternalServerError {
				t.Errorf("GET %s as %s: %d", at, r.name, status)
			}
		}
	}
}

// operation is the part of a route in the document the walk reads.
type operation struct {
	Parameters []struct {
		Name     string `json:"name"`
		In       string `json:"in"`
		Required bool   `json:"required"`
	} `json:"parameters"`
}

// fill puts a seeded value in each of path's parameters. It fails the test
// and says false when a parameter has no pick, or its query finds no row.
func fill(t *testing.T, db *store.DB, path string) (string, bool) {
	t.Helper()
	at := path
	for _, m := range param.FindAllStringSubmatch(path, -1) {
		p, ok := ids[path][m[1]]
		if !ok {
			t.Errorf("GET %s: no pick for {%s}: add one to ids", path, m[1])
			return "", false
		}
		value, ok := p.value(t, db, path, m[1])
		if !ok {
			return "", false
		}
		at = strings.Replace(at, m[0], url.PathEscape(value), 1)
	}
	q := url.Values{}
	for name, p := range queries[path] {
		value, ok := p.value(t, db, path, name)
		if !ok {
			return "", false
		}
		q.Set(name, value)
	}
	if len(q) > 0 {
		at += "?" + q.Encode()
	}
	return at, true
}

// value is the pick's text: its fixed value, or the row its query finds.
func (p pick) value(t *testing.T, db *store.DB, path, name string) (string, bool) {
	t.Helper()
	if p.query == "" {
		return p.fixed, true
	}
	v, err := store.QueryOne(t.Context(), db, "pick a seeded row", store.Value[string], p.query)
	if err != nil {
		t.Errorf("GET %s: %s: %v", path, name, err)
		return "", false
	}
	return v, true
}

// noFollow answers a redirect itself rather than following it: a callback
// sends the browser on to the wall's own address, which a test cannot reach.
var noFollow = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// get asks for address as the client and says the status. It returns at the
// headers and closes the body at once, so a stream such as /events is
// opened and let go.
func get(t *testing.T, address string, c *apitest.Client) int {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	c.Sign(req)
	resp, err := noFollow.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", address, err)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("GET %s: close: %v", address, err)
	}
	return resp.StatusCode
}

// count asks for address as the client and says the status and how many
// rows the answer's field holds.
func count(t *testing.T, address string, c *apitest.Client, field string) (int, int) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	c.Sign(req)
	resp, err := noFollow.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", address, err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("GET %s: close: %v", address, err)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, 0
	}
	var body map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Errorf("GET %s: decode: %v", address, err)
		return resp.StatusCode, 0
	}
	var list []json.RawMessage
	if raw, ok := body[field]; ok {
		if err := json.Unmarshal(raw, &list); err != nil {
			t.Errorf("GET %s: %s is not a list: %v", address, field, err)
		}
	}
	return resp.StatusCode, len(list)
}
