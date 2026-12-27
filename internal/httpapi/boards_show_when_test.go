package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// showWorld is a server with the read outputs, chores switched off and
// Wren gone from the family, and Fi, a kid, on her own page.
type showWorld struct {
	ts     *testServer
	parent *apitest.Client
	kid    *apitest.Client
	kidID  int64
	wrenID int64
	key    string
}

func newShowWorld(t *testing.T) showWorld {
	t.Helper()
	ts := newTestServer(t)
	withReadOutputs(ts)
	parent := ts.AsParent(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/chores", wire.ModuleInput{IsEnabled: false}), http.StatusOK)
	wren := ts.Person(t, "Wren")
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/people/%d", wren.ID),
		wire.PersonInput{Name: wren.Name, Initial: wren.Initial, Color: wren.Color, Role: wren.Role, Active: false}),
		http.StatusOK)
	fi := ts.Person(t, "Fi")
	return showWorld{ts: ts, parent: parent, kid: ts.AsPerson(t, fi.ID), kidID: fi.ID, wrenID: wren.ID, key: fmt.Sprintf("me.%d", fi.ID)}
}

// ask is an ask of key for the kid over a week, with which picked.
func (w showWorld) ask(key, which string) wire.OutputAsk {
	return wire.OutputAsk{Key: key, Picked: wire.GoalPicked{"which": {which}}, PersonID: w.kidID, Window: home.WindowWeek}
}

// note is a note tile shown while ask is over zero.
func note(id string, ask wire.OutputAsk) wire.BoardItem {
	it := tile(id, "basics.note")
	it.ShowWhen = &wire.ShowWhen{Ask: ask, Test: store.ShowAny, WhileOff: store.WhileOffCloseUp}
	return it
}

// put sends a board and gives back the status and the body's bytes.
func put(t *testing.T, c *apitest.Client, key string, items ...wire.BoardItem) (int, []byte) {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: items})
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, b
}

// getBytes reads a board as c and gives back its bytes with savedAt left
// out, which the clock alone sets.
func getBytes(t *testing.T, c *apitest.Client, key string) []byte {
	t.Helper()
	b := readBoard(t, c, key)
	b.SavedAt = ""
	out, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Every way a kid may not read a number is refused with the same status
// and the same bytes as a tile they cannot add, so a refusal tells them
// nothing of which it was. A number they may read saves.
func TestAShowWhenAKidMayNotReadIsRefusedTheSameWay(t *testing.T) {
	t.Parallel()
	w := newShowWorld(t)
	_, want := put(t, w.kid, w.key, tile("money.used", "money.used"))
	gone := w.ask("movies.now", "ok")
	gone.PersonID = w.wrenID
	stranger := w.ask("movies.now", "ok")
	stranger.PersonID = 999999
	household := w.ask("movies.now", "ok")
	household.PersonID = 0
	for _, tc := range []struct {
		name string
		ask  wire.OutputAsk
		ok   bool
	}{
		{"no such output", w.ask("zz.gone", "ok"), false},
		{"its module is off", w.ask("chores.now", "ok"), false},
		{"for parents only", w.ask("movies.money", "ok"), false},
		{"not theirs to read", w.ask("movies.now", "hidden"), false},
		{"a person who is gone", gone, false},
		{"no such person", stranger, false},
		{"one they may read", w.ask("movies.now", "ok"), true},
		{"the household's, which they may read", household, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, got := put(t, w.kid, w.key, note("n", tc.ask))
			if tc.ok {
				if status != http.StatusOK {
					t.Fatalf("status %d, want 200: %s", status, got)
				}
				return
			}
			if status != http.StatusUnprocessableEntity || !bytes.Equal(got, want) {
				t.Errorf("got %d %s, want 422 %s", status, got, want)
			}
		})
	}
}

// Once a kid may read the number, what else is wrong is said plainly, to
// them as to a parent, never as the sentence for a tile they cannot add. A
// parent is told plainly what is wrong with the number itself.
func TestAShowWhenIsHeldToItsNumber(t *testing.T) {
	t.Parallel()
	w := newShowWorld(t)
	gone := w.ask("movies.now", "ok")
	gone.PersonID = w.wrenID
	byDay := w.ask("movies.added", "ok")
	byDay.ByDay = true
	level := w.ask("movies.level", "ok")
	noWindow := w.ask("movies.added", "ok")
	noWindow.Window = ""
	type with func(*wire.ShowWhen)
	ask := func(a wire.OutputAsk) with { return func(s *wire.ShowWhen) { s.Ask = a } }
	for _, tc := range []struct {
		name   string
		who    string
		change with
		// want is in the sentence; empty means it saves.
		want string
	}{
		{"a parent, no such output", "parent", ask(w.ask("zz.gone", "ok")), "no module offers"},
		{"a parent, its module is off", "parent", ask(w.ask("chores.now", "ok")), "module that is off"},
		{"a parent, a person who is gone", "parent", ask(gone), "not in the family"},
		{"a parent, for parents only", "parent", ask(w.ask("movies.money", "ok")), ""},
		{"by day", "kid", ask(byDay), "cannot ask by day"},
		{"a level over a window", "kid", ask(level), "window"},
		{"a total with no window", "kid", ask(noWindow), "window"},
		{"attention from a number with no status", "kid", func(s *wire.ShowWhen) { s.Test = store.ShowAttention }, "gives no status"},
		{"over with no line", "kid", func(s *wire.ShowWhen) { s.Test = store.ShowOver }, "does not say which"},
		{"any with a line", "kid", func(s *wire.ShowWhen) { v := int64(1000); s.ValueMilli = &v }, "takes no value"},
		{"over a line", "kid", func(s *wire.ShowWhen) { v := int64(1000); s.Test, s.ValueMilli = store.ShowOver, &v }, ""},
		{"replaced by a tile not there", "kid", func(s *wire.ShowWhen) { s.WhileOff, s.ReplaceWith = store.WhileOffReplace, "nope" }, "not on this board"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, key := w.kid, w.key
			if tc.who == "parent" {
				c, key = w.parent, "home"
			}
			it := note("n", w.ask("movies.now", "ok"))
			tc.change(it.ShowWhen)
			status, got := put(t, c, key, it)
			if tc.want == "" {
				if status != http.StatusOK {
					t.Fatalf("status %d, want 200: %s", status, got)
				}
				return
			}
			if status < 400 || status >= 500 || !strings.Contains(string(got), tc.want) || strings.Contains(string(got), notHere) {
				t.Errorf("got %d %s, want a refusal saying %q", status, got, tc.want)
			}
		})
	}
}

// A board holds at most 16 tiles that show by a number.
func TestABoardHoldsSoManyShowWhenTiles(t *testing.T) {
	t.Parallel()
	w := newShowWorld(t)
	items := make([]wire.BoardItem, 0, maxShowWhenTiles+1)
	for i := range maxShowWhenTiles + 1 {
		items = append(items, note(fmt.Sprintf("n%d", i), w.ask("movies.now", "ok")))
	}
	if status, got := put(t, w.kid, w.key, items[:maxShowWhenTiles]...); status != http.StatusOK {
		t.Fatalf("16 tiles: %d %s", status, got)
	}
	status, got := put(t, w.kid, w.key, items...)
	if status != http.StatusUnprocessableEntity || !strings.Contains(string(got), "at most 16") {
		t.Errorf("17 tiles: %d %s", status, got)
	}
}

// A tile that shows by a number a kid may not read is left out of what
// they are sent, byte for byte as if it were not on the board. Their save
// keeps it as it was, and so does their delete.
func TestAShowWhenAKidMayNotReadIsLeftOut(t *testing.T) {
	t.Parallel()
	w := newShowWorld(t)
	stays := tile("a", "basics.note")
	secret := note("secret", w.ask("movies.now", "hidden"))
	gone := note("gone", w.ask("chores.now", "ok"))
	// The tile in its place while the secret one is off closes up for the
	// kid rather than name a tile they were not sent.
	standIn := note("b", w.ask("movies.now", "ok"))
	standIn.ShowWhen.WhileOff, standIn.ShowWhen.ReplaceWith = store.WhileOffReplace, "secret"

	closedUp := standIn
	sw := *standIn.ShowWhen
	sw.WhileOff, sw.ReplaceWith = store.WhileOffCloseUp, ""
	closedUp.ShowWhen = &sw
	if status, got := put(t, w.parent, w.key, stays, closedUp); status != http.StatusOK {
		t.Fatalf("parent's save closed up: %d %s", status, got)
	}
	without := getBytes(t, w.kid, w.key)

	// The parent saves while chores is on; then it is switched off.
	chores := func(on bool) {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, "/api/v1/modules/chores", wire.ModuleInput{IsEnabled: on}), http.StatusOK)
	}
	chores(true)
	if status, got := put(t, w.parent, w.key, stays, secret, gone, standIn); status != http.StatusOK {
		t.Fatalf("parent's save: %d %s", status, got)
	}
	chores(false)
	// A parent may still save the board as it is.
	if status, got := put(t, w.parent, w.key, stays, secret, gone, standIn); status != http.StatusOK {
		t.Fatalf("parent's save with chores off: %d %s", status, got)
	}
	whole := getBytes(t, w.parent, w.key)
	if got := getBytes(t, w.kid, w.key); !bytes.Equal(got, without) {
		t.Fatalf("the kid is sent\n%s\nwant\n%s", got, without)
	}

	// The kid saves back what they were sent: the board is as it was.
	sent := readBoard(t, w.kid, w.key)
	if status, got := put(t, w.kid, w.key, sent.Items...); status != http.StatusOK {
		t.Fatalf("kid's save: %d %s", status, got)
	}
	if got := getBytes(t, w.parent, w.key); !bytes.Equal(got, whole) {
		t.Errorf("after the kid's save the parent reads\n%s\nwant\n%s", got, whole)
	}

	// The kid empties the board: what they were not sent stays.
	apitest.WantStatus(t, apitest.Do(t, w.kid, http.MethodDelete, "/api/v1/boards/"+w.key, nil), http.StatusNoContent)
	if got := boardIDs(readBoard(t, w.parent, w.key)); !equalIDs(got, []string{"secret", "gone"}) {
		t.Errorf("after the kid's delete the parent reads %v", got)
	}
}

func equalIDs(got, want []string) bool {
	return strings.Join(got, ",") == strings.Join(want, ",")
}

// A showWhen tile is sent to a kid exactly when GET /outputs/read would
// read its number for them, right after each change a parent makes: a
// thing hidden and opened again, the module switched off and on, the
// person it names set inactive. No answer from before a change is kept.
func TestAShowWhenIsSentExactlyWhenItsNumberIsRead(t *testing.T) {
	t.Parallel()
	w := newShowWorld(t)
	pip, err := w.ts.DB.PersonCreate(t.Context(), store.PersonParams{Name: "Pip", Initial: "P", Color: "#0c8599", Role: "kid", SortOrder: 9, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	own := note("own", w.ask("movies.now", "ok"))
	theirs := note("theirs", w.ask("movies.now", "ok"))
	theirs.ShowWhen.Ask.PersonID = pip.ID
	if status, got := put(t, w.parent, w.key, own, theirs); status != http.StatusOK {
		t.Fatalf("parent's save: %d %s", status, got)
	}
	do := func(method, path string, body any) func() {
		return func() { apitest.WantStatus(t, apitest.Do(t, w.parent, method, path, body), http.StatusOK) }
	}
	steps := []struct {
		name   string
		change func()
		want   []string
	}{
		{"as saved", func() {}, []string{"own", "theirs"}},
		{"the thing hidden", do(http.MethodPut, "/api/v1/visibility/zz.open", wire.VisibilityInput{Audience: "parents"}), nil},
		{"the thing opened", do(http.MethodPut, "/api/v1/visibility/zz.open", wire.VisibilityInput{Audience: "everyone"}), []string{"own", "theirs"}},
		{"the module off", do(http.MethodPut, "/api/v1/modules/movies", wire.ModuleInput{IsEnabled: false}), nil},
		{"the module on", do(http.MethodPut, "/api/v1/modules/movies", wire.ModuleInput{IsEnabled: true}), []string{"own", "theirs"}},
		{"the person inactive", do(http.MethodPut, fmt.Sprintf("/api/v1/people/%d", pip.ID),
			wire.PersonInput{Name: pip.Name, Initial: pip.Initial, Color: pip.Color, Role: pip.Role, Active: false}), []string{"own"}},
	}
	for _, step := range steps {
		step.change()
		sent := boardIDs(readBoard(t, w.kid, w.key))
		if !equalIDs(sent, step.want) {
			t.Errorf("%s: the kid is sent %v, want %v", step.name, sent, step.want)
		}
		reads := apitest.Decode[wire.OutputReadList](t, apitest.Do(t, w.kid, http.MethodGet, readAsks(t, own.ShowWhen.Ask, theirs.ShowWhen.Ask), nil))
		var read []string
		for i, id := range []string{"own", "theirs"} {
			if reads.Answers[i].Standing != "unavailable" {
				read = append(read, id)
			}
		}
		if !equalIDs(sent, read) {
			t.Errorf("%s: the kid is sent %v but may read %v", step.name, sent, read)
		}
	}
}
