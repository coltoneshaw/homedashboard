package httpapi

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Every reader against every route: who lists, who writes, and what each
// refusal says.
func TestMadeBoardsEveryReader(t *testing.T) {
	t.Parallel()
	type reader struct {
		name   string
		client func(*testServer, *testing.T) *apitest.Client
		// lists is whether the board shows in the reader's list once it is
		// open to everyone; writes is the status of making a board.
		lists  bool
		writes int
		// sentence is what a refused make says, and renameSentence what a
		// refused rename or removal says ("" when it is let through).
		sentence, renameSentence string
	}
	const needsParent = "This needs a parent."
	readers := []reader{
		{"a parent", func(ts *testServer, t *testing.T) *apitest.Client { return ts.AsParent(t) }, true, http.StatusCreated, "", ""},
		{"a kid", func(ts *testServer, t *testing.T) *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Fi").ID) }, true, http.StatusForbidden, needsParent, needsParent},
		{"the bare wall", func(ts *testServer, t *testing.T) *apitest.Client { return ts.AsDevice(t) }, true, http.StatusForbidden, needsParent, needsParent},
		{"a read token", func(ts *testServer, t *testing.T) *apitest.Client { return ts.AsService(t, "read") }, true, http.StatusForbidden, needsParent, "This token can only read."},
		{"a write token", func(ts *testServer, t *testing.T) *apitest.Client { return ts.AsService(t, "write") }, true, http.StatusForbidden, needsParent, needsParent},
	}
	for _, tc := range readers {
		t.Run(tc.name+" makes", func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			resp := apitest.Do(t, tc.client(ts, t), http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "Garden"})
			if tc.writes == http.StatusCreated {
				apitest.WantStatus(t, resp, tc.writes)
				return
			}
			if got := apitest.WantProblem(t, resp, tc.writes); got != tc.sentence {
				t.Errorf("sentence = %q, want %q", got, tc.sentence)
			}
		})
		t.Run(tc.name+" lists, renames and removes", func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			b := apitest.Decode[wire.MadeBoard](t, apitest.Do(t, ts.AsParent(t), http.MethodPost, madeBoards,
				wire.MadeBoardInput{Name: "Garden", Everyone: true}))
			c := tc.client(ts, t)
			list := apitest.Decode[wire.MadeBoardList](t, apitest.Do(t, c, http.MethodGet, madeBoards, nil))
			if got := len(list.Boards) == 1; got != tc.lists {
				t.Errorf("lists = %v, want %v", got, tc.lists)
			}
			path := madeBoards + "/" + b.Key
			rename, remove := apitest.Do(t, c, http.MethodPut, path, wire.MadeBoardRename{Name: "Yard"}), apitest.Do(t, c, http.MethodDelete, path, nil)
			if tc.writes == http.StatusCreated {
				apitest.WantStatus(t, rename, http.StatusOK)
				apitest.WantStatus(t, remove, http.StatusNoContent)
				return
			}
			for _, resp := range []*http.Response{rename, remove} {
				if got := apitest.WantProblem(t, resp, http.StatusForbidden); got != tc.renameSentence {
					t.Errorf("sentence = %q, want %q", got, tc.renameSentence)
				}
			}
		})
	}
}

// On a locked screen a kid or the bare wall still reads, makes nothing, and
// makes a board once a parent's PIN comes with the request.
func TestMadeBoardsOnALockedScreen(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, _, fi := pinPeople(t, ts)
	wall := ts.AsDevice(t)
	apitest.WantStatus(t, apitest.Do(t, signedInOn(t, ts, wall, alex.ID), http.MethodPut, "/api/v1/session/lock",
		wire.ScreenLock{IsLocked: true}), http.StatusOK)
	kid := signedInOn(t, ts, wall, fi.ID)
	for name, c := range map[string]*apitest.Client{"the bare wall": wall, "a kid": kid} {
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, madeBoards, nil), http.StatusOK)
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: name}), http.StatusForbidden)
		apitest.WantStatus(t, apitest.Do(t, withPIN(c, alexPIN), http.MethodPost, madeBoards, wire.MadeBoardInput{Name: name}), http.StatusCreated)
	}
}

// What a name may hold: control, format and NUL characters are dropped before
// anything is counted, so a name of nothing else is empty.
func TestMadeBoardNamesAreCleaned(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, in string
		status   int
		want     string
	}{
		{"line break", "x\ny", http.StatusCreated, "xy"},
		{"NUL", "a\x00b", http.StatusCreated, "ab"},
		{"bidi override", "Gar\u202eden", http.StatusCreated, "Garden"},
		{"zero width", "Ga\u200brden", http.StatusCreated, "Garden"},
		{"line separator", "Ga\u2028rden", http.StatusCreated, "Garden"},
		{"only format characters", "\u202e\u200b", http.StatusUnprocessableEntity, "Give the board a name"},
		{"only a tab", "\t", http.StatusUnprocessableEntity, "Give the board a name"},
		{"padding counts after cleaning", "\u200b  Garden  \u200b", http.StatusCreated, "Garden"},
	}
	for _, tc := range tests {
		t.Run("make "+tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			resp := apitest.Do(t, ts.AsParent(t), http.MethodPost, madeBoards, wire.MadeBoardInput{Name: tc.in})
			if tc.status == http.StatusCreated {
				apitest.WantStatus(t, resp, tc.status)
				if got := apitest.Decode[wire.MadeBoard](t, resp).Name; got != tc.want {
					t.Errorf("name = %q, want %q", got, tc.want)
				}
				return
			}
			if got := apitest.WantProblem(t, resp, tc.status); got != tc.want {
				t.Errorf("sentence = %q, want %q", got, tc.want)
			}
		})
		t.Run("rename "+tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			parent := ts.AsParent(t)
			b := apitest.Decode[wire.MadeBoard](t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "Old"}))
			resp := apitest.Do(t, parent, http.MethodPut, madeBoards+"/"+b.Key, wire.MadeBoardRename{Name: tc.in})
			if tc.status == http.StatusCreated {
				apitest.WantStatus(t, resp, http.StatusOK)
				if got := apitest.Decode[wire.MadeBoard](t, resp).Name; got != tc.want {
					t.Errorf("name = %q, want %q", got, tc.want)
				}
				return
			}
			if got := apitest.WantProblem(t, resp, tc.status); got != tc.want {
				t.Errorf("sentence = %q, want %q", got, tc.want)
			}
		})
	}
}

// Parents making names that make one key at once ("Garden!", "Garden?") each
// get a board of their own: no 500 and no two with one key. The same name
// twice is refused (TestTwoMadeBoardsWithOneNameAtOnce).
func TestMadeBoardsRaceOnOneKey(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	const makers = 8
	keys := make(chan string, makers)
	var wg sync.WaitGroup
	for _, mark := range []string{"!", "?", ".", ",", ";", ":", "'", "+"} {
		wg.Go(func() {
			resp := apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "Garden" + mark})
			apitest.WantStatus(t, resp, http.StatusCreated)
			keys <- apitest.Decode[wire.MadeBoard](t, resp).Key
		})
	}
	wg.Wait()
	close(keys)
	seen := map[string]bool{}
	for k := range keys {
		if seen[k] {
			t.Errorf("key %q given twice", k)
		}
		seen[k] = true
	}
	if len(seen) != makers {
		t.Errorf("%d boards, want %d", len(seen), makers)
	}
}

// A rename and a removal of one board at once end as one wins and the other
// finds nothing: never a 500, and nothing of the board is left behind.
func TestMadeBoardsRaceRenameAndRemove(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	for range 6 {
		b := apitest.Decode[wire.MadeBoard](t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "Race"}))
		path := madeBoards + "/" + b.Key
		var wg sync.WaitGroup
		wg.Go(func() {
			got := apitest.Do(t, parent, http.MethodPut, path, wire.MadeBoardRename{Name: "Renamed"}).StatusCode
			if got != http.StatusOK && got != http.StatusNotFound {
				t.Errorf("rename answered %d", got)
			}
		})
		wg.Go(func() {
			got := apitest.Do(t, parent, http.MethodDelete, path, nil).StatusCode
			if got != http.StatusNoContent && got != http.StatusNotFound {
				t.Errorf("remove answered %d", got)
			}
		})
		wg.Wait()
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, path, nil), http.StatusNotFound)
	}
}

// isLocked says a person's page is locked to every reader of it, and is false
// on every other board and once the parent unlocks it.
func TestBoardIsLockedForEveryReader(t *testing.T) {
	t.Parallel()
	readers := []struct {
		name   string
		client func(*testServer, *testing.T, int64) *apitest.Client
	}{
		{"a parent", func(ts *testServer, t *testing.T, _ int64) *apitest.Client { return ts.AsParent(t) }},
		{"the page's own kid", func(ts *testServer, t *testing.T, fi int64) *apitest.Client { return ts.AsPerson(t, fi) }},
		{"a brother", func(ts *testServer, t *testing.T, _ int64) *apitest.Client {
			return ts.AsPerson(t, ts.Person(t, "Wren").ID)
		}},
		{"the bare wall", func(ts *testServer, t *testing.T, _ int64) *apitest.Client { return ts.AsDevice(t) }},
		{"a read token", func(ts *testServer, t *testing.T, _ int64) *apitest.Client { return ts.AsService(t, "read") }},
		{"a write token", func(ts *testServer, t *testing.T, _ int64) *apitest.Client { return ts.AsService(t, "write") }},
	}
	for _, tc := range readers {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			fi := ts.Person(t, "Fi")
			parent := ts.AsParent(t)
			own, other := fmt.Sprintf("me.%d", fi.ID), "today"
			c := tc.client(ts, t, fi.ID)
			locked := func(key string) bool {
				t.Helper()
				return apitest.Decode[wire.Board](t, apitest.Do(t, c, http.MethodGet, "/api/v1/boards/"+key, nil)).IsLocked
			}
			setLock := func(on bool) {
				t.Helper()
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/people/%d", fi.ID), wire.PersonInput{
					Name: fi.Name, Initial: fi.Initial, Color: fi.Color, Role: fi.Role, SortOrder: fi.SortOrder, Active: true, BoardLocked: on,
				}), http.StatusOK)
			}
			if locked(own) {
				t.Error("an unlocked page said locked")
			}
			setLock(true)
			if !locked(own) {
				t.Error("a locked page did not say so")
			}
			if locked(other) || locked("me.999999") || locked("me.x") {
				t.Error("a board that is not the locked page said locked")
			}
			setLock(false)
			if locked(own) {
				t.Error("an unlocked page said locked")
			}
		})
	}
}
