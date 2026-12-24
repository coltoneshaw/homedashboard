package httpapi

import (
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A made board's name is the household's: a second board with the same name,
// apart from case and padding, is refused with the name the parent typed,
// cleaned, on create and on rename. Renaming a board to its own name is fine.
func TestAMadeBoardsNameIsUnique(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "Kitchen"}), http.StatusCreated)
	other := apitest.Decode[wire.MadeBoard](t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "Garage"}))

	for _, tc := range []struct{ name, typed, sentence string }{
		{"the same name", "Kitchen", "There is already a board called Kitchen."},
		{"another case", "kITCHEN", "There is already a board called kITCHEN."},
		{"padded", "   Kitchen  ", "There is already a board called Kitchen."},
	} {
		// Not parallel: the rows share one server and the check after them
		// must see every refusal done.
		t.Run("create: "+tc.name, func(t *testing.T) {
			got := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: tc.typed}), http.StatusConflict)
			if got != tc.sentence {
				t.Errorf("the sentence is %q, want %q", got, tc.sentence)
			}
		})
		t.Run("rename: "+tc.name, func(t *testing.T) {
			got := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPut, madeBoards+"/"+other.Key, wire.MadeBoardRename{Name: tc.typed}), http.StatusConflict)
			if got != tc.sentence {
				t.Errorf("the sentence is %q, want %q", got, tc.sentence)
			}
		})
	}
	// Nothing was made or renamed by the refusals.
	list := apitest.Decode[wire.MadeBoardList](t, apitest.Do(t, parent, http.MethodGet, madeBoards, nil)).Boards
	if len(list) != 2 || list[1].Name != "Garage" {
		t.Errorf("the boards are %+v", list)
	}

	// Its own name, in any case or padding, is allowed.
	for _, own := range []string{"Garage", "garage", "  GARAGE "} {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, madeBoards+"/"+other.Key, wire.MadeBoardRename{Name: own}), http.StatusOK)
	}
	// A name that is free after a rename is taken again by another board.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, madeBoards+"/"+other.Key, wire.MadeBoardRename{Name: "Shed"}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "Garage"}), http.StatusCreated)
	apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "shed"}), http.StatusConflict)
}

// Two makers of one name at once: one board is made, the other is told the
// name is taken, and nobody gets a 500.
func TestTwoMadeBoardsWithOneNameAtOnce(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	const makers = 6
	status := make([]int, makers)
	var wg sync.WaitGroup
	for i := range makers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: []string{"Den", "den", " DEN"}[i%3]})
			status[i] = resp.StatusCode
			_ = resp.Body.Close()
		}()
	}
	wg.Wait()
	made, taken := 0, 0
	for _, s := range status {
		switch s {
		case http.StatusCreated:
			made++
		case http.StatusConflict:
			taken++
		default:
			t.Errorf("a maker was answered %d", s)
		}
	}
	if made != 1 || taken != makers-1 {
		t.Errorf("%d made and %d refused, want 1 and %d: %v", made, taken, makers-1, status)
	}
}

// Names that differ but make one key take the keys garden, garden-2 and on
// to garden-99; the next one is told so, in words that do not say its name is
// taken, because it is not.
func TestTooManyMadeBoardsOfOneKeyAreToldSo(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	// Seven marks, each "!" or "?", make 128 names that are all the key garden.
	marks := func(n int) string {
		var b strings.Builder
		for bit := range 7 {
			b.WriteByte("!?"[n>>bit&1])
		}
		return "Garden" + b.String()
	}
	for n := range 99 {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: marks(n)}), http.StatusCreated)
	}
	got := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: marks(99)}), http.StatusConflict)
	if want := "Too many boards have a name like that. Pick a different name."; got != want {
		t.Errorf("the sentence is %q, want %q", got, want)
	}
}
