package meals_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Free text a person types is cleaned before it is kept: a NUL, a control
// character and a bidi override are dropped, and a name that is nothing after
// that is refused with the route's own sentence.
func TestFreeTextNamesAreCleaned(t *testing.T) {
	t.Parallel()
	dirty := []struct {
		name, in, kept string
	}{
		{"a NUL", "Mi\x00lk", "Milk"},
		{"a control character", "Mi\x07lk\n", "Milk"},
		{"a bidi override", "\u202eMilk\u202c", "Milk"},
		{"only a NUL", "\x00", ""},
		{"only control characters", "\x07\t\n", ""},
		{"only a bidi override", "\u202e", ""},
		{"a line separator and a replacement character", "Mi\u2028l\ufffdk", "Milk"},
	}
	routes := []struct {
		name     string
		sentence string
		send     func(t *testing.T, env *apitest.Env, text string) (*http.Response, func(*http.Response) string)
	}{
		{"a grocery item's name", "The name must be 1 to 120 characters.", func(t *testing.T, env *apitest.Env, text string) (*http.Response, func(*http.Response) string) {
			resp := apitest.Do(t, env.AsDevice(t), http.MethodPost, groceriesPath+"/items", wire.AddListItem{Name: text})
			return resp, func(r *http.Response) string { return apitest.Decode[wire.ListItem](t, r).Name }
		}},
		{"a grocery item's note", "", func(t *testing.T, env *apitest.Env, text string) (*http.Response, func(*http.Response) string) {
			resp := apitest.Do(t, env.AsDevice(t), http.MethodPost, groceriesPath+"/items", wire.AddListItem{Name: "Milk", Note: str(text)})
			return resp, func(r *http.Response) string { return val(apitest.Decode[wire.ListItem](t, r).Note) }
		}},
		{"a stock name", "Give it a name.", func(t *testing.T, env *apitest.Env, text string) (*http.Response, func(*http.Response) string) {
			resp := apitest.Do(t, env.AsDevice(t), http.MethodPost, stockPath, wire.AddMealStock{Name: text})
			return resp, func(r *http.Response) string { return apitest.Decode[wire.MealStockItem](t, r).Name }
		}},
		{"a plan day's title", "Give a recipe or a title.", func(t *testing.T, env *apitest.Env, text string) (*http.Response, func(*http.Response) string) {
			day := todayOf(t, env)
			resp := putDay(t, env.AsParent(t), day, wire.SetMealPlanDay{Title: str(text)})
			return resp, func(*http.Response) string { return readDays(t, env.AsDevice(t), day, day)[0].Title }
		}},
		{"a plan day's note", "", func(t *testing.T, env *apitest.Env, text string) (*http.Response, func(*http.Response) string) {
			day := todayOf(t, env)
			resp := putDay(t, env.AsParent(t), day, wire.SetMealPlanDay{Title: str("Soup"), Note: str(text)})
			return resp, func(*http.Response) string { return readDays(t, env.AsDevice(t), day, day)[0].Note }
		}},
	}
	for _, r := range routes {
		for _, d := range dirty {
			t.Run(r.name+", "+d.name, func(t *testing.T) {
				t.Parallel()
				env := moduletest.New(t)
				resp, read := r.send(t, env, d.in)
				if d.kept == "" && r.sentence != "" {
					if got := apitest.WantProblem(t, resp, http.StatusUnprocessableEntity); got != r.sentence {
						t.Errorf("sentence = %q, want %q", got, r.sentence)
					}
					return
				}
				if resp.StatusCode >= 300 {
					t.Fatalf("status %d, want a clean save", resp.StatusCode)
				}
				if got := read(resp); got != d.kept {
					t.Errorf("kept %q, want %q", got, d.kept)
				}
			})
		}
	}
}
