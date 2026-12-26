package store_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("118_plus_actions", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `INSERT INTO plus_actions (action_id, position, is_on) VALUES ('me.todo', 0, TRUE)`)
	})
}

func TestPlusActionsAreReplacedWhole(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	steps := []struct {
		name string
		set  []store.PlusAction
	}{
		{"first list", []store.PlusAction{{ID: "me.todo", IsOn: true}, {ID: "meals.grocery"}}},
		{"reordered and shorter", []store.PlusAction{{ID: "meals.grocery", IsOn: true}}},
		{"emptied", nil},
	}
	for _, step := range steps {
		if err := db.PlusActionsSet(t.Context(), step.set); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		got, err := db.PlusActions(t.Context())
		if err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if !slices.Equal(got, step.set) {
			t.Errorf("%s: got %v, want %v", step.name, got, step.set)
		}
	}
}

func TestTheSchemaRefusesABadPlusAction(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		set  []store.PlusAction
	}{
		{"no dot", []store.PlusAction{{ID: "todo"}}},
		{"too long", []store.PlusAction{{ID: "me." + strings.Repeat("a", 30) + strings.Repeat("b", 32)}}},
		{"twice", []store.PlusAction{{ID: "me.todo"}, {ID: "me.todo"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db := storetest.Open(t)
			err := db.PlusActionsSet(t.Context(), tc.set)
			if err == nil || errors.Is(err, store.ErrNotFound) {
				t.Fatalf("err = %v, want a refusal", err)
			}
		})
	}
}

// Two parents saving at once: each answer is one whole list, never a mix.
func TestPlusActionsSetAtOnce(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	lists := [][]store.PlusAction{
		{{ID: "me.todo", IsOn: true}, {ID: "meals.grocery", IsOn: true}},
		{{ID: "meals.grocery"}, {ID: "me.todo"}},
	}
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() {
			if err := db.PlusActionsSet(t.Context(), lists[i%2]); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	got, err := db.PlusActions(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, lists[0]) && !slices.Equal(got, lists[1]) {
		t.Errorf("got a mix: %v", got)
	}
}
