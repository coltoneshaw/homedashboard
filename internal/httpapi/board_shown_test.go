package httpapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// withShownOutput adds movies.shown, a number whose answer is its pick,
// and gives back how many times its Now was called.
func withShownOutput(ts *testServer) *atomic.Int64 {
	calls := &atomic.Int64{}
	o := fakeOutput("shown")
	o.Key, o.Module, o.GivesStatus = "movies.shown", "movies", true
	o.For = []string{home.GoalForPeople, home.GoalForHousehold}
	o.Reveals = func(_ context.Context, picked home.GoalPicked, _ int64) ([][]string, error) {
		if slices.Contains(picked["which"], "hidden") {
			return [][]string{{"zz.closed"}}, nil
		}
		return [][]string{{"zz.open"}}, nil
	}
	asOf := time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC)
	o.Now = func(ctx context.Context, ask home.NowAsk) (home.NowAnswer, error) {
		calls.Add(1)
		a := home.NowAnswer{Value: quantity.Whole(4), Standing: home.NowOK, AsOf: asOf, Status: &home.NowStatus{Tone: home.NowToneQuiet, Words: "Fine"}}
		switch ask.Picked["which"][0] {
		case "zero":
			a.Value = 0
		case "partial":
			a.Standing = home.NowPartial
		case "empty":
			a.Standing, a.Value = home.NowEmpty, 0
		case "stale":
			a.Standing = home.NowStale
		case "attention":
			a.Status.Tone = home.NowToneAttention
		case "alert":
			a.Status.Tone = home.NowToneAlert
		case "boom":
			return home.NowAnswer{}, errors.New("the module broke")
		case "late":
			// What a read cut off by its own limit gives, without waiting it out.
			return home.NowAnswer{}, fmt.Errorf("the module: %w", context.DeadlineExceeded)
		case "slow":
			<-ctx.Done()
			return home.NowAnswer{}, ctx.Err()
		}
		return a, nil
	}
	// A shown read is the number alone: were Months read, every clear
	// answer here would be failed.
	o.Months = func(context.Context, home.NowAsk) ([]home.MonthValue, error) {
		return nil, errors.New("a shown read reads no months")
	}
	src := ts.Server.home.Src
	src.Outputs = append(src.Outputs, o)
	return calls
}

// shownTile is a note shown by movies.shown for the kid, picked which,
// put to test against line.
func (w showWorld) shownTile(id, which, test string, line *int64) wire.BoardItem {
	it := note(id, w.ask("movies.shown", which))
	it.ShowWhen.Test, it.ShowWhen.ValueMilli = test, line
	return it
}

// shownOf is each sent tile's shown, by id.
func shownOf(b wire.Board) map[string]wire.ShownState {
	out := map[string]wire.ShownState{}
	for _, it := range b.Items {
		if it.Shown != nil {
			out[it.ID] = *it.Shown
		}
	}
	return out
}

func milli(n int64) *int64 { return &n }

// Every row of the standing table, read as a parent, the kid the number is
// about, another kid and the wall: the same state for all four, and the
// reason only to the parent. Only a clear no hides.
func TestShownFollowsTheStandingTable(t *testing.T) {
	t.Parallel()
	w := newShowWorld(t)
	withShownOutput(w.ts)
	rows := []struct {
		id, which, test string
		line            *int64
		state, reason   string
	}{
		{"any-four", "ok", store.ShowAny, nil, "shown", ""},
		{"any-zero", "zero", store.ShowAny, nil, "hidden", ""},
		{"any-partial", "partial", store.ShowAny, nil, "shown", ""},
		{"any-empty", "empty", store.ShowAny, nil, "hidden", ""},
		{"any-stale", "stale", store.ShowAny, nil, "unknown", ""},
		{"over-yes", "ok", store.ShowOver, milli(3999), "shown", ""},
		{"over-at", "ok", store.ShowOver, milli(4000), "hidden", ""},
		{"over-empty", "empty", store.ShowOver, milli(0), "unknown", ""},
		{"under-yes", "ok", store.ShowUnder, milli(4001), "shown", ""},
		{"under-no", "partial", store.ShowUnder, milli(4000), "hidden", ""},
		{"under-stale", "stale", store.ShowUnder, milli(9000), "unknown", ""},
		{"attention-attention", "attention", store.ShowAttention, nil, "shown", ""},
		{"attention-alert", "alert", store.ShowAttention, nil, "shown", ""},
		{"attention-quiet", "ok", store.ShowAttention, nil, "hidden", ""},
		{"attention-empty", "empty", store.ShowAttention, nil, "unknown", ""},
		{"any-failed", "boom", store.ShowAny, nil, "unknown", "failed"},
	}
	items := make([]wire.BoardItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, w.shownTile(r.id, r.which, r.test, r.line))
	}
	if status, body := put(t, w.parent, "today", items...); status != http.StatusOK {
		t.Fatalf("put %d: %s", status, body)
	}
	pip, err := w.ts.DB.PersonCreate(t.Context(), store.PersonParams{Name: "Pip", Initial: "P", Color: "#0c8599", Role: "kid", SortOrder: 9, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	readers := []struct {
		name string
		c    *apitest.Client
	}{
		{"parent", w.parent}, {"kid", w.kid}, {"other kid", w.ts.AsPerson(t, pip.ID)}, {"wall", w.ts.AsDevice(t)},
	}
	for _, who := range readers {
		got := shownOf(readBoard(t, who.c, "today"))
		for _, r := range rows {
			want := wire.ShownState{State: r.state}
			if who.name == "parent" {
				want.Reason = r.reason
			}
			if got[r.id] != want {
				t.Errorf("%s reads %s as %+v, want %+v", who.name, r.id, got[r.id], want)
			}
		}
	}
}

// A tile with no showWhen is sent no shown, and the answer a save gives
// back has it too.
func TestShownIsOnlyOnAShowWhen(t *testing.T) {
	t.Parallel()
	w := newShowWorld(t)
	withShownOutput(w.ts)
	status, body := put(t, w.parent, "today", tile("plain", "basics.note"), w.shownTile("by", "ok", store.ShowAny, nil))
	if status != http.StatusOK {
		t.Fatalf("put %d: %s", status, body)
	}
	got := shownOf(readBoard(t, w.parent, "today"))
	if _, ok := got["plain"]; ok || got["by"].State != "shown" || len(got) != 1 {
		t.Errorf("shown %+v, want only by, shown", got)
	}
	if !bytes.Contains(body, []byte(`"shown":{"state":"shown"}`)) {
		t.Errorf("the save's answer has no shown: %s", body)
	}
}

// To a parent, a number whose module is off or whose person has left is
// unknown, with why. A kid is not sent those tiles at all.
func TestShownTellsAParentWhyItCannotRead(t *testing.T) {
	t.Parallel()
	w := newShowWorld(t)
	withShownOutput(w.ts)
	wren := w.ts.Person(t, "Wren")
	setWren := func(active bool) {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, fmt.Sprintf("/api/v1/people/%d", wren.ID),
			wire.PersonInput{Name: wren.Name, Initial: wren.Initial, Color: wren.Color, Role: wren.Role, Active: active}),
			http.StatusOK)
	}
	setChores := func(on bool) {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, "/api/v1/modules/chores", wire.ModuleInput{IsEnabled: on}), http.StatusOK)
	}
	setWren(true)
	setChores(true)
	left := w.shownTile("left", "ok", store.ShowAny, nil)
	left.ShowWhen.Ask.PersonID = wren.ID
	off := note("off", w.ask("chores.now", "ok"))
	if status, body := put(t, w.parent, "today", left, off, w.shownTile("fine", "ok", store.ShowAny, nil)); status != http.StatusOK {
		t.Fatalf("put %d: %s", status, body)
	}
	setWren(false)
	setChores(false)
	got := shownOf(readBoard(t, w.parent, "today"))
	want := map[string]wire.ShownState{
		"left": {State: "unknown", Reason: "gone"},
		"off":  {State: "unknown", Reason: "off"},
		"fine": {State: "shown"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("a parent reads %+v, want %+v", got, want)
	}
	if got := shownOf(readBoard(t, w.kid, "today")); !reflect.DeepEqual(got, map[string]wire.ShownState{"fine": {State: "shown"}}) {
		t.Errorf("the kid reads %+v, want only fine", got)
	}
}

// For a reader who may not read a number, nothing calls its module: the
// tile is left out before any read.
func TestShownReadsNothingForAReaderWhoMayNot(t *testing.T) {
	t.Parallel()
	w := newShowWorld(t)
	calls := withShownOutput(w.ts)
	if status, body := put(t, w.parent, "today", w.shownTile("closed", "hidden", store.ShowAny, nil)); status != http.StatusOK {
		t.Fatalf("put %d: %s", status, body)
	}
	before, started, boards := calls.Load(), w.ts.Server.shown.reads.Load(), w.ts.Server.shown.boards.Load()
	if b := readBoard(t, w.kid, "today"); len(b.Items) != 0 {
		t.Fatalf("the kid was sent %+v", b.Items)
	}
	if n := calls.Load() - before; n != 0 {
		t.Errorf("Now was called %d times for a kid who may not read it, want none", n)
	}
	if n := w.ts.Server.shown.reads.Load() - started; n != 0 {
		t.Errorf("%d reads were started, want none", n)
	}
	if n := w.ts.Server.shown.boards.Load() - boards; n != 0 {
		t.Errorf("the household's day was read %d times for a kid sent no tile to answer, want none", n)
	}
}

// A read is kept for every reader until it is shownKeep old or its module
// says something changed; then the next board reads again.
func TestShownIsKeptUntilItsModuleChanges(t *testing.T) {
	t.Parallel()
	w := newShowWorld(t)
	calls := withShownOutput(w.ts)
	if status, body := put(t, w.parent, "today", w.shownTile("a", "ok", store.ShowAny, nil)); status != http.StatusOK {
		t.Fatalf("put %d: %s", status, body)
	}
	read := func() int64 {
		t.Helper()
		before := calls.Load()
		if got := shownOf(readBoard(t, w.kid, "today")); got["a"].State != "shown" {
			t.Fatalf("a is %+v", got["a"])
		}
		return calls.Load() - before
	}
	read()
	if n := read(); n != 0 {
		t.Errorf("a fresh answer was read again %d times", n)
	}
	w.ts.Server.bus.Publish(t.Context(), events.Event{Type: "movies.changed", Topics: []string{"chores"}})
	if n := read(); n != 0 {
		t.Errorf("another module's event dropped the answer: %d reads", n)
	}
	w.ts.Server.bus.Publish(t.Context(), events.Event{Type: "movies.changed", Topics: []string{"movies"}})
	if n := read(); n != 1 {
		t.Errorf("after its module's event: %d reads, want 1", n)
	}
	w.ts.Clock.Advance(shownKeep + time.Second)
	if n := read(); n != 1 {
		t.Errorf("after shownKeep: %d reads, want 1", n)
	}
}

// A board waits shownWithin for its reads together, then answers what is
// not back as unknown, slow, the reason to a parent only.
func TestShownDoesNotWaitPastItsLimit(t *testing.T) {
	t.Parallel()
	w := newShowWorld(t)
	withShownOutput(w.ts)
	if status, body := put(t, w.parent, "today", w.shownTile("slow", "slow", store.ShowAny, nil), w.shownTile("quick", "ok", store.ShowAny, nil)); status != http.StatusOK {
		t.Fatalf("put %d: %s", status, body)
	}
	for _, tc := range []struct {
		name   string
		c      *apitest.Client
		reason string
	}{{"parent", w.parent, "slow"}, {"kid", w.kid, ""}} {
		start := time.Now()
		got := shownOf(readBoard(t, tc.c, "today"))
		took := time.Since(start)
		if got["slow"] != (wire.ShownState{State: "unknown", Reason: tc.reason}) || got["quick"].State != "shown" {
			t.Errorf("%s reads %+v", tc.name, got)
		}
		if took > outputReadLimit {
			t.Errorf("%s waited %v, more than the read's own limit", tc.name, took)
		}
	}
}

// A read its own limit cut off is slow, not failed, to the parent who reads it
// after the board's wait: whichever limit ends a read, it ran out of time. The
// fake gives the deadline at once, so no real time is measured.
func TestARunOutReadIsSlow(t *testing.T) {
	t.Parallel()
	w := newShowWorld(t)
	withShownOutput(w.ts)
	if status, body := put(t, w.parent, "today", w.shownTile("late", "late", store.ShowAny, nil), w.shownTile("boom", "boom", store.ShowAny, nil)); status != http.StatusOK {
		t.Fatalf("put %d: %s", status, body)
	}
	for _, tc := range []struct {
		name       string
		c          *apitest.Client
		late, boom string
	}{{"parent", w.parent, "slow", "failed"}, {"kid", w.kid, "", ""}} {
		got := shownOf(readBoard(t, tc.c, "today"))
		if got["late"] != (wire.ShownState{State: "unknown", Reason: tc.late}) || got["boom"] != (wire.ShownState{State: "unknown", Reason: tc.boom}) {
			t.Errorf("%s reads %+v", tc.name, got)
		}
	}
}

// Readers who ask at once share one read.
func TestShownReadsOnceForReadersAtOnce(t *testing.T) {
	t.Parallel()
	c := newShownCache(clock.Fixed(time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC)))
	release := make(chan struct{})
	var calls atomic.Int64
	read := func(context.Context) shownAnswer {
		calls.Add(1)
		<-release
		return shownAnswer{state: shownYes}
	}
	k := shownKey{module: "movies", ask: "a"}
	var wg sync.WaitGroup
	got := make([]*shownEntry, 8)
	for i := range got {
		wg.Go(func() { got[i] = c.entry(k, read) })
	}
	wg.Wait()
	close(release)
	for _, e := range got {
		<-e.done
		if e != got[0] || e.answer.state != shownYes {
			t.Fatalf("readers got different reads")
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("%d reads, want 1", n)
	}
}

// What is kept cannot be a number, a name or a status: the kept types hold
// only the state, the reason, when it goes stale and the signal it is done.
func TestShownKeepsNoValue(t *testing.T) {
	t.Parallel()
	allowed := map[reflect.Type]bool{
		reflect.TypeFor[shownState](): true, reflect.TypeFor[shownReason](): true,
		reflect.TypeFor[shownAnswer](): true, reflect.TypeFor[time.Time](): true, reflect.TypeFor[chan struct{}](): true,
	}
	for _, typ := range []reflect.Type{reflect.TypeFor[shownEntry](), reflect.TypeFor[shownAnswer]()} {
		for n := range typ.NumField() {
			f := typ.Field(n)
			if !allowed[f.Type] {
				t.Errorf("%s.%s is a %s: what is kept holds no value", typ.Name(), f.Name, f.Type)
			}
		}
	}
	for _, typ := range []reflect.Type{reflect.TypeFor[shownState](), reflect.TypeFor[shownReason]()} {
		if typ.Kind() != reflect.Uint8 {
			t.Errorf("%s is a %s, want a small enum", typ.Name(), typ.Kind())
		}
	}
}

// TestShownAnswerAsSent holds every state and reason of an answer as a
// parent and as anyone else is sent it: the reason to a parent only, and only
// with an unknown state.
func TestShownAnswerAsSent(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		answer shownAnswer
		parent wire.ShownState
		other  wire.ShownState
	}{
		{"yes", shownAnswer{state: shownYes}, wire.ShownState{State: "shown"}, wire.ShownState{State: "shown"}},
		{"no", shownAnswer{state: shownNo}, wire.ShownState{State: "hidden"}, wire.ShownState{State: "hidden"}},
		{"unknown, no reason", shownAnswer{state: shownUnknown}, wire.ShownState{State: "unknown"}, wire.ShownState{State: "unknown"}},
		{"off", shownAnswer{state: shownUnknown, reason: reasonOff}, wire.ShownState{State: "unknown", Reason: "off"}, wire.ShownState{State: "unknown"}},
		{"gone", shownAnswer{state: shownUnknown, reason: reasonGone}, wire.ShownState{State: "unknown", Reason: "gone"}, wire.ShownState{State: "unknown"}},
		{"slow", shownAnswer{state: shownUnknown, reason: reasonSlow}, wire.ShownState{State: "unknown", Reason: "slow"}, wire.ShownState{State: "unknown"}},
		{"failed", shownAnswer{state: shownUnknown, reason: reasonFailed}, wire.ShownState{State: "unknown", Reason: "failed"}, wire.ShownState{State: "unknown"}},
		{"a reason on a clear answer", shownAnswer{state: shownYes, reason: reasonFailed}, wire.ShownState{State: "shown"}, wire.ShownState{State: "shown"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := *c.answer.toWire(true); got != c.parent {
				t.Errorf("to a parent %+v, want %+v", got, c.parent)
			}
			if got := *c.answer.toWire(false); got != c.other {
				t.Errorf("to another %+v, want %+v", got, c.other)
			}
		})
	}
}
