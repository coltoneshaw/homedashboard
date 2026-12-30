package meals_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func grocerySaying(t *testing.T, env *apitest.Env) home.Saying {
	t.Helper()
	for _, s := range env.Src.Sayings {
		if s.Kind == "grocery" {
			return s
		}
	}
	t.Fatal("no grocery saying registered")
	return home.Saying{}
}

func TestTheGrocerySayingTellsWhatTheEndpointTells(t *testing.T) {
	t.Parallel()
	s := grocerySaying(t, moduletest.New(t))
	if s.Module != "meals" || s.Event != "meals.grocery.added" {
		t.Fatalf("saying %+v: want module meals, event meals.grocery.added", s)
	}
	want := map[string]bool{"meals": true, "lists": true, "today": true}
	for _, topic := range s.Topics {
		delete(want, topic)
	}
	if len(want) != 0 {
		t.Fatalf("topics %v miss %v", s.Topics, want)
	}
}

// TestSayingAnswersAsTheEndpointDoes holds Add to the add endpoint, row for
// row: the same status for the same body, the same words when it refuses.
func TestSayingAnswersAsTheEndpointDoes(t *testing.T) {
	t.Parallel()
	long := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = 'a'
		}
		return string(b)
	}
	qty := func(s string) *string { return &s }
	tests := []struct {
		name   string
		fields map[string]string
		body   wire.AddMealGrocery
		status int
	}{
		{"a name alone", map[string]string{"name": "Milk"}, wire.AddMealGrocery{Name: "Milk"}, http.StatusCreated},
		{
			"every field",
			map[string]string{"name": "Chicken thighs", "quantity": "1.5", "unit": "lb", "store": "Butcher", "note": "Bone in"},
			wire.AddMealGrocery{Name: "Chicken thighs", Quantity: qty("1.5"), Unit: "lb", Store: "Butcher", Note: "Bone in"},
			http.StatusCreated,
		},
		{"no name", map[string]string{"name": "  "}, wire.AddMealGrocery{Name: "  "}, http.StatusUnprocessableEntity},
		{"a bad amount", map[string]string{"name": "Eggs", "quantity": "lots"}, wire.AddMealGrocery{Name: "Eggs", Quantity: qty("lots")}, http.StatusUnprocessableEntity},
		{"a zero amount", map[string]string{"name": "Eggs", "quantity": "0"}, wire.AddMealGrocery{Name: "Eggs", Quantity: qty("0")}, http.StatusUnprocessableEntity},
		{"a name too long", map[string]string{"name": long(81)}, wire.AddMealGrocery{Name: long(81)}, http.StatusUnprocessableEntity},
		{"a note too long", map[string]string{"name": "Eggs", "note": long(201)}, wire.AddMealGrocery{Name: "Eggs", Note: long(201)}, http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			s := grocerySaying(t, env)
			ctx := auth.With(context.Background(), auth.Identity{Principal: auth.Principal{Kind: auth.KindDevice}})
			_, err := s.Add(ctx, tt.fields)
			got := http.StatusCreated
			var he huma.StatusError
			if err != nil {
				// Talk answers the person as the endpoint does: through kit.Fail.
				err = kit.Fail(ctx, slog.New(slog.DiscardHandler), err)
			}
			if errors.As(err, &he) {
				got = he.GetStatus()
			} else if err != nil {
				t.Fatalf("Add: %v", err)
			}
			// The endpoint on a list of its own: the same add twice would merge.
			endpoint := addGrocery(t, moduletest.New(t).AsDevice(t), tt.body).StatusCode
			if got != endpoint || got != tt.status {
				t.Fatalf("Add answered %d, the endpoint %d, want %d", got, endpoint, tt.status)
			}
		})
	}
}

func TestSayingAddsMergesAndSaysWhatItAdded(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	fi := env.Person(t, "Fi")
	s := grocerySaying(t, env)
	ctx := auth.With(context.Background(), auth.Identity{
		Principal: auth.Principal{Kind: auth.KindPIN, PersonID: fi.ID, Role: auth.RoleKid},
	})
	summary, err := s.Add(ctx, map[string]string{"name": " Chicken thighs ", "quantity": "1.5", "unit": "lb"})
	if err != nil {
		t.Fatal(err)
	}
	if summary != "1.5 lb Chicken thighs" {
		t.Fatalf("summary %q", summary)
	}
	// The same thing again gains its amount: one item, the sum.
	summary, err = s.Add(ctx, map[string]string{"name": "chicken thighs", "quantity": "0.5", "unit": "LB"})
	if err != nil {
		t.Fatal(err)
	}
	if summary != "2 lb Chicken thighs" {
		t.Fatalf("merged summary %q", summary)
	}
	items := groceryList(t, env.AsDevice(t))
	if len(items) != 1 || items[0].AddedBy == nil || *items[0].AddedBy != fi.ID {
		t.Fatalf("list %+v: want one item added by Fi", items)
	}
}

func TestSayingRefusesWhenTheListIsFull(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	if err := store.Exec(t.Context(), env.DB, "fill", `
		INSERT INTO list_items (list_id, name, merges, created_at) SELECT (SELECT id FROM lists WHERE kind = 'meals.groceries'), 'Item ' || n, true, now() FROM generate_series(1, 200) n`); err != nil {
		t.Fatal(err)
	}
	s := grocerySaying(t, env)
	ctx := auth.With(context.Background(), auth.Identity{Principal: auth.Principal{Kind: auth.KindDevice}})
	_, err := s.Add(ctx, map[string]string{"name": "The 201st"})
	err = kit.Fail(ctx, slog.New(slog.DiscardHandler), err)
	var he huma.StatusError
	if !errors.As(err, &he) || he.GetStatus() != http.StatusConflict || he.Error() != "The list is full." {
		t.Fatalf("err %v: want 409 The list is full.", err)
	}
}
