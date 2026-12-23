package chores_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func todoDonePath(id int64) string {
	return "/api/v1/todos/chore/" + strconv.FormatInt(id, 10) + "/done"
}

// TestTickingTheTodoForSomeone holds the to-do tick to the rule of PUT
// /chores/jobs/{id}/done: a parent may name who a grab is for and is kept as
// who tapped; everyone else is themselves, and naming anyone else is refused.
func TestTickingTheTodoForSomeone(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ghost := int64(9999)
	tests := []struct {
		name string
		// kind is the job to tick: "grab", "fis" (Fi's own) or "wrens".
		kind   string
		client func() *apitest.Client
		named  *int64
		status int
		credit int64 // who got the stars
		tapped int64 // who is recorded as tapping
	}{
		{"a parent ticks a grab for Wren", "grab", func() *apitest.Client { return w.parent }, &w.wrenID, http.StatusOK, w.wrenID, w.alex},
		{"a parent ticks a grab and names nobody", "grab", func() *apitest.Client { return w.parent }, nil, http.StatusOK, w.alex, w.alex},
		{"a parent names someone who is not there", "grab", func() *apitest.Client { return w.parent }, &ghost, http.StatusNotFound, 0, 0},
		{"a parent ticks Fi's job with no one named", "fis", func() *apitest.Client { return w.parent }, nil, http.StatusOK, w.fiID, w.alex},
		{"a parent ticks Fi's job naming Fi", "fis", func() *apitest.Client { return w.parent }, &w.fiID, http.StatusOK, w.fiID, w.alex},
		{"a parent ticks Fi's job naming Wren", "fis", func() *apitest.Client { return w.parent }, &w.wrenID, http.StatusUnprocessableEntity, 0, 0},
		{"a kid ticks a grab with no one named", "grab", func() *apitest.Client { return w.fi }, nil, http.StatusOK, w.fiID, w.fiID},
		{"a kid names themselves", "grab", func() *apitest.Client { return w.fi }, &w.fiID, http.StatusOK, w.fiID, w.fiID},
		{"a kid names a sibling", "grab", func() *apitest.Client { return w.fi }, &w.wrenID, http.StatusForbidden, 0, 0},
		{"a kid names a sibling on their own job", "fis", func() *apitest.Client { return w.fi }, &w.wrenID, http.StatusForbidden, 0, 0},
		{"the wall names someone", "grab", func() *apitest.Client { return w.env.AsDevice(t) }, &w.wrenID, http.StatusForbidden, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := w.balance(t)
			var id int64
			if tt.kind == "grab" {
				id = w.grab(t, "weekly", 3)
			} else {
				id = w.owned(t, w.fiID, "weekly", 3)
			}
			var body any
			if tt.named != nil {
				body = wire.TodoTickInput{PersonID: tt.named}
			}
			resp := apitest.Do(t, tt.client(), http.MethodPut, todoDonePath(id), body)
			apitest.WantStatus(t, resp, tt.status)
			ticks := w.done(t, w.parent, "", http.StatusOK)
			if tt.status != http.StatusOK {
				if len(ticks) != 0 && ticks[0].JobID == id {
					t.Fatalf("a refused tick wrote %+v", ticks[0])
				}
				if w.balance(t) != before {
					t.Fatalf("a refused tick moved the stars: %d to %d", before, w.balance(t))
				}
				return
			}
			got := apitest.Decode[wire.TodoResult](t, resp)
			if got.StarsAdded != 3 || got.Todo.PersonID != tt.credit {
				t.Fatalf("result = %+v, want 3 stars for %d", got, tt.credit)
			}
			if len(ticks) == 0 || ticks[0].JobID != id || ticks[0].PersonID != tt.credit || ticks[0].TickedBy == nil || *ticks[0].TickedBy != tt.tapped {
				t.Fatalf("done jobs = %+v, want job %d for %d tapped by %d", ticks, id, tt.credit, tt.tapped)
			}
			ledger, err := w.env.DB.StarsLedgerList(t.Context(), 1)
			if err != nil {
				t.Fatal(err)
			}
			if len(ledger) != 1 || ledger[0].Kind != "earn" || ledger[0].PersonID == nil || *ledger[0].PersonID != tt.credit {
				t.Fatalf("ledger = %+v, want an earn for %d", ledger, tt.credit)
			}
			// The un-tick mirrors it: the stars come back, the row goes.
			apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, todoDonePath(id), nil), http.StatusOK)
			if w.balance(t) != before {
				t.Fatalf("un-ticking left the balance at %d, want %d", w.balance(t), before)
			}
			if after := w.done(t, w.parent, "", http.StatusOK); len(after) != 0 && after[0].JobID == id {
				t.Fatalf("un-ticking left %+v", after[0])
			}
		})
	}
}

// TestTickingATodoLowersWhatThePeopleListSays holds the whole path: the tick
// tells the people topic, and GET /people then shows one less left.
func TestTickingATodoLowersWhatThePeopleListSays(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.owned(t, w.fiID, "daily", 1)
	left := func() int {
		resp := apitest.Do(t, w.parent, http.MethodGet, "/api/v1/people", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		for _, p := range apitest.Decode[wire.PersonList](t, resp).People {
			if p.ID == w.fiID {
				return p.LeftCount
			}
		}
		t.Fatal("Fi is not in the people list")
		return 0
	}
	before := left()
	w.published()
	apitest.WantStatus(t, apitest.Do(t, w.fi, http.MethodPut, todoDonePath(id), nil), http.StatusOK)
	if got := left(); got != before-1 {
		t.Fatalf("left after the tick: %d, want %d", got, before-1)
	}
	if events := w.published(); countOf(events, "chores.ticked: chores,todos,stars,people") != 1 {
		t.Fatalf("the tick told %v, want the people topic", events)
	}
}
