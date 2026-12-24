package meals_test

import (
	"net/http"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const stockPath = "/api/v1/meals/stock"

func stockCountPath(id int64) string { return stockPath + "/" + strconv.FormatInt(id, 10) + "/count" }

func stockList(t *testing.T, c *apitest.Client) []wire.MealStockItem {
	t.Helper()
	return apitest.Decode[wire.MealStockList](t, apitest.Do(t, c, http.MethodGet, stockPath, nil)).Items
}

func TestStockStartsEmptyAndIsForEnrolledScreens(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	if got := stockList(t, env.AsDevice(t)); got == nil || len(got) != 0 {
		t.Fatalf("stock = %v, want an empty list", got)
	}
	apitest.WantStatus(t, apitest.Do(t, env.Anonymous(), http.MethodGet, stockPath, nil), http.StatusUnauthorized)
	apitest.WantStatus(t, apitest.Do(t, env.Anonymous(), http.MethodPost, stockPath, wire.AddMealStock{Name: "Soup"}), http.StatusUnauthorized)
}

func TestAddingStock(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	kid := env.AsPerson(t, env.Person(t, "Fi").ID)
	cases := []struct {
		name   string
		client *apitest.Client
		body   wire.AddMealStock
		status int
		want   *wire.MealStockItem
	}{
		{"defaults", wall, wire.AddMealStock{Name: "  Soup "}, http.StatusCreated, &wire.MealStockItem{Name: "Soup", Place: "Freezer", Count: 1}},
		{
			"all fields", kid,
			wire.AddMealStock{Name: "Lasagna", Place: "Fridge", Count: 3, IsMeal: true},
			http.StatusCreated,
			&wire.MealStockItem{Name: "Lasagna", Place: "Fridge", Count: 3, IsMeal: true},
		},
		{
			"same name adds, keeps place and flag", wall,
			wire.AddMealStock{Name: " lasagna", Place: "Pantry", Count: 2},
			http.StatusOK,
			&wire.MealStockItem{Name: "Lasagna", Place: "Fridge", Count: 5, IsMeal: true},
		},
		{
			"the count stops at 999", wall,
			wire.AddMealStock{Name: "Lasagna", Count: 999},
			http.StatusOK,
			&wire.MealStockItem{Name: "Lasagna", Place: "Fridge", Count: 999, IsMeal: true},
		},
		{"blank name", wall, wire.AddMealStock{Name: "   "}, http.StatusUnprocessableEntity, nil},
		{"empty name", wall, wire.AddMealStock{}, http.StatusUnprocessableEntity, nil},
		{"name too long", wall, wire.AddMealStock{Name: string(make([]byte, 81))}, http.StatusUnprocessableEntity, nil},
		{"unknown place", wall, wire.AddMealStock{Name: "Beans", Place: "Garage"}, http.StatusUnprocessableEntity, nil},
		{"count over 999", wall, wire.AddMealStock{Name: "Beans", Count: 1000}, http.StatusUnprocessableEntity, nil},
		{"negative count", wall, wire.AddMealStock{Name: "Beans", Count: -1}, http.StatusUnprocessableEntity, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := apitest.Do(t, c.client, http.MethodPost, stockPath, c.body)
			apitest.WantStatus(t, resp, c.status)
			if c.want == nil {
				return
			}
			got := apitest.Decode[wire.MealStockItem](t, resp)
			got.ID = 0
			if got != *c.want {
				t.Errorf("answer = %+v, want %+v", got, *c.want)
			}
		})
	}
	if got := stockList(t, wall); len(got) != 2 || got[0].Name != "Lasagna" || got[1].Name != "Soup" {
		t.Errorf("stock = %+v, want Lasagna then Soup", got)
	}
}

func addedStock(t *testing.T, c *apitest.Client, name string, count int) wire.MealStockItem {
	t.Helper()
	return apitest.Decode[wire.MealStockItem](t, apitest.Do(t, c, http.MethodPost, stockPath, wire.AddMealStock{Name: name, Count: count}))
}

func TestCountingStock(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	cases := []struct {
		name   string
		start  int
		by     int
		status int
		count  int
		left   int // rows left after
	}{
		{"use one", 3, -1, http.StatusOK, 2, 1},
		{"add two", 3, 2, http.StatusOK, 5, 1},
		{"the count stops at 999", 998, 5, http.StatusOK, 999, 1},
		{"to zero deletes the row", 1, -1, http.StatusOK, 0, 0},
		{"below zero deletes the row", 2, -5, http.StatusOK, 0, 0},
		{"by 0 is refused", 2, 0, http.StatusUnprocessableEntity, 0, 1},
		{"by over 999 is refused", 2, 1000, http.StatusUnprocessableEntity, 0, 1},
		{"by under -999 is refused", 2, -1000, http.StatusUnprocessableEntity, 0, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := store.Exec(t.Context(), env.DB, "clear", `DELETE FROM meal_stock`); err != nil {
				t.Fatal(err)
			}
			item := addedStock(t, wall, "Soup", c.start)
			resp := apitest.Do(t, wall, http.MethodPut, stockCountPath(item.ID), wire.CountMealStock{By: c.by})
			apitest.WantStatus(t, resp, c.status)
			if c.status == http.StatusOK {
				got := apitest.Decode[wire.MealStockItem](t, resp)
				if got.ID != item.ID || got.Name != "Soup" || got.Count != c.count {
					t.Errorf("answer = %+v, want Soup with count %d", got, c.count)
				}
			}
			if got := stockList(t, wall); len(got) != c.left {
				t.Errorf("stock = %+v, want %d row(s)", got, c.left)
			}
		})
	}
}

func TestCountingAnUnknownRowIsNotFound(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	item := addedStock(t, wall, "Soup", 1)
	apitest.Do(t, wall, http.MethodPut, stockCountPath(item.ID), wire.CountMealStock{By: -1})
	for _, id := range []int64{item.ID, 99999} {
		apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, stockCountPath(id), wire.CountMealStock{By: -1}), http.StatusNotFound)
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, stockPath+"/0/count", wire.CountMealStock{By: 1}), http.StatusUnprocessableEntity)
}

// Two taps of "use one" on the last one leave no row and no negative: the
// first answers with count 0, the other is a clean 404.
func TestTwoUseOneTapsOnTheLastOne(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	item := addedStock(t, wall, "Soup", 1)
	statuses := raceStock(t, 8, func() int {
		resp := apitest.Do(t, wall, http.MethodPut, stockCountPath(item.ID), wire.CountMealStock{By: -1})
		defer resp.Body.Close()
		return resp.StatusCode
	})
	ok, gone := 0, 0
	for _, s := range statuses {
		switch s {
		case http.StatusOK:
			ok++
		case http.StatusNotFound:
			gone++
		default:
			t.Errorf("status = %d, want 200 or 404", s)
		}
	}
	if ok != 1 || gone != len(statuses)-1 {
		t.Errorf("%d took it and %d found nothing, want 1 and %d", ok, gone, len(statuses)-1)
	}
	if got := stockList(t, wall); len(got) != 0 {
		t.Errorf("stock = %+v, want none", got)
	}
}

func TestUseOneTapsOnAManyTakeExactlyThatMany(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	item := addedStock(t, wall, "Soup", 10)
	raceStock(t, 6, func() int {
		resp := apitest.Do(t, wall, http.MethodPut, stockCountPath(item.ID), wire.CountMealStock{By: -1})
		defer resp.Body.Close()
		return resp.StatusCode
	})
	if got := stockList(t, wall); len(got) != 1 || got[0].Count != 4 {
		t.Errorf("stock = %+v, want Soup at 4", got)
	}
}

func TestParallelAddsOfOneNameAreOneRowWithTheSum(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	statuses := raceStock(t, 12, func() int {
		resp := apitest.Do(t, wall, http.MethodPost, stockPath, wire.AddMealStock{Name: "Soup", Count: 2})
		defer resp.Body.Close()
		return resp.StatusCode
	})
	created := 0
	for _, s := range statuses {
		switch s {
		case http.StatusCreated:
			created++
		case http.StatusOK:
		default:
			t.Errorf("status = %d, want 200 or 201", s)
		}
	}
	if created != 1 {
		t.Errorf("%d adds created the row, want 1", created)
	}
	if got := stockList(t, wall); len(got) != 1 || got[0].Count != 24 {
		t.Errorf("stock = %+v, want one Soup at 24", got)
	}
}

// raceStock runs call n times at once, held at a gate until every one is
// ready, and returns the statuses.
func raceStock(t *testing.T, n int, call func() int) []int {
	t.Helper()
	gate := make(chan struct{})
	var wg, ready sync.WaitGroup
	var mu sync.Mutex
	var statuses []int
	for range n {
		wg.Add(1)
		ready.Add(1)
		go func() {
			defer wg.Done()
			ready.Done()
			<-gate
			s := call()
			mu.Lock()
			statuses = append(statuses, s)
			mu.Unlock()
		}()
	}
	ready.Wait()
	close(gate)
	wg.Wait()
	return statuses
}

func TestStockWritesTellMeals(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	published := env.Published(t)
	item := addedStock(t, wall, "Soup", 2)
	apitest.Do(t, wall, http.MethodPut, stockCountPath(item.ID), wire.CountMealStock{By: -1})
	want := []string{"meals.stock.added: meals", "meals.stock.counted: meals"}
	if got := published(); !slices.Equal(got, want) {
		t.Errorf("published %v, want %v", got, want)
	}
}
