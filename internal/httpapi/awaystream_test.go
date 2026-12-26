package httpapi

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// proxied is a wall whose browser is also signed in at the household's proxy.
func (w *awayWorld) proxied() *apitest.Client {
	return w.wall.With("X-HD-Proxy-Secret", "0123456789abcdef0123456789abcdef").
		With("X-authentik-username", "nobody-linked").With("X-authentik-groups", "family|dashboard-parents")
}

// listen opens c's stream on ts and reads its hello.
func listen(t *testing.T, c *apitest.Client, url string) <-chan liveMessage {
	t.Helper()
	messages := stream(t, c, url)
	if hello := next(t, messages); hello.event != "hello" {
		t.Fatalf("first message %+v", hello)
	}
	return messages
}

// untilItEnds is every change a stream sends before it ends.
func untilItEnds(t *testing.T, messages <-chan liveMessage) []wire.LiveChange {
	t.Helper()
	var all []wire.LiveChange
	timeout := time.After(10 * time.Second)
	for {
		select {
		case msg, open := <-messages:
			if !open {
				return all
			}
			if msg.event == "ping" {
				continue
			}
			var c wire.LiveChange
			if err := json.Unmarshal([]byte(msg.data), &c); msg.event != "change" || err != nil {
				t.Fatalf("message %+v: %v", msg, err)
			}
			all = append(all, c)
		case <-timeout:
			t.Fatalf("the stream did not end, after %+v", all)
		}
	}
}

func sameChanges(a, b []wire.LiveChange) bool {
	return slices.EqualFunc(a, b, func(x, y wire.LiveChange) bool {
		return x.Type == y.Type && slices.Equal(x.Topics, y.Topics)
	})
}

var (
	awayTold   = wire.LiveChange{Type: "away.changed", Topics: []string{"session"}}
	noticeTold = wire.LiveChange{Type: "notice.changed", Topics: []string{"notices"}}
)

// TestTurningAwayOnEndsAWallsStream: a wall hears the household until away is
// turned on, then that it was, and then its stream ends, however the wall is
// signed in. A phone's goes on.
func TestTurningAwayOnEndsAWallsStream(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		as   func(*testing.T, *awayWorld) *apitest.Client
		ends bool
	}{
		{"a bare wall", func(_ *testing.T, w *awayWorld) *apitest.Client { return w.wall }, true},
		{"a wall with a parent signed in", func(t *testing.T, w *awayWorld) *apitest.Client {
			signedInOn(t, w.ts, w.wall, w.alex.ID)
			return w.wall
		}, true},
		{"a wall signed in at the proxy", func(_ *testing.T, w *awayWorld) *apitest.Client { return w.proxied() }, true},
		{"a locked wall", func(t *testing.T, w *awayWorld) *apitest.Client {
			w.lock(t, w.wall)
			return w.wall
		}, true},
		{"a phone", func(_ *testing.T, w *awayWorld) *apitest.Client { return w.phone }, false},
		{"a parent's own browser", func(_ *testing.T, w *awayWorld) *apitest.Client { return w.household() }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newAwayWorld(t)
			messages := listen(t, tc.as(t, w), w.ts.URL)
			chore := events.Event{Type: "chore.completed", Topics: []string{"todos"}}

			w.ts.Bus.Publish(t.Context(), chore)
			if msg := next(t, messages); !contains(msg.data, "chore.completed") {
				t.Fatalf("while home it heard %+v", msg)
			}
			apitest.WantStatus(t, putAway(t, w.household(), true), http.StatusOK)
			w.ts.Bus.Publish(t.Context(), chore)

			if tc.ends {
				if got := untilItEnds(t, messages); !sameChanges(got, []wire.LiveChange{awayTold}) {
					t.Errorf("it heard %+v", got)
				}
				return
			}
			for {
				if msg := next(t, messages); contains(msg.data, "chore.completed") {
					return
				}
			}
		})
	}
}

// TestWhatAnAwayWallHears is each event on a stream that was open before away
// began, as a parent's, and that missed being told: only an urgent notice for
// everyone crosses, and it says nothing else.
func TestWhatAnAwayWallHears(t *testing.T) {
	t.Parallel()
	notice := func(level string, opts ...kit.RaiseOption) func(*testing.T, *awayWorld, *testServer) {
		return func(t *testing.T, w *awayWorld, on *testServer) {
			t.Helper()
			p := store.NoticeParams{Type: noticeType, Subject: noticeSubject, Kind: "event", Level: level, Title: "Water leak"}
			if _, err := kit.Raise(t.Context(), on.Server.home, p, opts...); err != nil {
				t.Fatal(err)
			}
			if err := kit.Clear(t.Context(), on.Server.home, noticeType, noticeSubject); err != nil {
				t.Fatal(err)
			}
		}
	}
	event := func(e events.Event) func(*testing.T, *awayWorld, *testServer) {
		return func(t *testing.T, _ *awayWorld, on *testServer) {
			t.Helper()
			on.Bus.Publish(t.Context(), e)
		}
	}
	both := []wire.LiveChange{noticeTold, noticeTold}
	cases := []struct {
		name string
		do   func(*testing.T, *awayWorld, *testServer)
		want []wire.LiveChange
	}{
		{"an urgent notice for everyone, up and down", notice("urgent"), both},
		{"a notice that is not urgent", notice("attention"), nil},
		{"an urgent notice for parents", notice("urgent", kit.ForParents()), nil},
		{"an urgent notice for a person", func(t *testing.T, w *awayWorld, on *testServer) {
			notice("urgent", kit.For(w.alex.ID))(t, w, on)
		}, nil},
		{"an urgent one for everyone cleared with a parents' one", func(t *testing.T, w *awayWorld, on *testServer) {
			p := store.NoticeParams{Type: noticeType, Subject: noticeSubject, Kind: "event", Level: "attention", Title: "For parents"}
			if _, err := kit.Raise(t.Context(), on.Server.home, p, kit.ForParents()); err != nil {
				t.Fatal(err)
			}
			notice("urgent")(t, w, on)
		}, both},
		{"a module's event", event(events.Event{Type: "chore.completed", Topics: []string{"todos"}}), nil},
		{"an event for parents, marked urgent", event(events.Event{Type: "x", Topics: []string{"x"}, Parents: true, Urgent: true}), nil},
		{"an event for nobody named, marked urgent", event(events.Event{Type: "x", Topics: []string{"x"}, People: []int64{}, Urgent: true}), nil},
	}
	for _, tc := range cases {
		for _, copied := range []bool{false, true} {
			name := tc.name
			if copied {
				name += ", on another copy"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				w := newAwayWorld(t)
				url := w.ts.URL
				if copied {
					url = w.ts.Twin(t).URL
				}
				signedInOn(t, w.ts, w.wall, w.alex.ID)
				messages := listen(t, w.wall, url)
				w.set(t, true, w.jo.ID)
				tc.do(t, w, w.ts)
				w.ts.Bus.Publish(t.Context(), events.Event{Type: awayEvent, Topics: []string{"session"}})
				if got, want := untilItEnds(t, messages), append(slices.Clone(tc.want), awayTold); !sameChanges(got, want) {
					t.Errorf("it heard %+v, want %+v", got, want)
				}
			})
		}
	}
}

// TestTurningAwayOffIsHeard: a wall that is away hears that it ended, and the
// household after.
func TestTurningAwayOffIsHeard(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	w.set(t, true, w.jo.ID)
	messages := listen(t, w.wall, w.ts.URL)
	apitest.WantStatus(t, putAway(t, withPIN(w.wall, alexPIN), false), http.StatusOK)
	if msg := next(t, messages); !contains(msg.data, awayEvent) {
		t.Fatalf("it heard %+v", msg)
	}
	w.ts.Bus.Publish(t.Context(), events.Event{Type: "chore.completed", Topics: []string{"todos"}})
	if msg := next(t, messages); !contains(msg.data, "chore.completed") {
		t.Fatalf("after, it heard %+v", msg)
	}
}

// TestAWallsStreamEndsWhenItCannotTell: a wall hears nothing when whether it
// is away cannot be read. A phone never asks.
func TestAWallsStreamEndsWhenItCannotTell(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	wall, phone := listen(t, w.wall, w.ts.URL), listen(t, w.phone, w.ts.URL)
	if err := store.Exec(t.Context(), w.ts.DB, "break", `ALTER TABLE household_settings RENAME COLUMN away_at TO gone`); err != nil {
		t.Fatal(err)
	}
	w.ts.Bus.Publish(t.Context(), events.Event{Type: "chore.completed", Topics: []string{"todos"}})
	if got := untilItEnds(t, wall); len(got) != 0 {
		t.Errorf("the wall heard %+v", got)
	}
	if msg := next(t, phone); !contains(msg.data, "chore.completed") {
		t.Errorf("the phone heard %+v", msg)
	}
}
