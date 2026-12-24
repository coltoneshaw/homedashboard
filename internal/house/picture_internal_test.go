package house

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

const front = "camera.front_door"

// A fetch that panics fails its own reader as a bare error, lets a reader
// that was waiting for it go with another, and leaves nothing in flight: the
// next reader makes a fetch of its own.
func TestAFetchThatPanicsFailsItsReaderAndLetsTheWaitersGo(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := New(zeroDeps())
		release := make(chan struct{})
		calls := 0
		s.fetch = func(context.Context, hub, string) (kept, error) {
			calls++
			if calls == 1 {
				<-release
				panic("the camera blew up")
			}
			return kept{at: s.deps.Clock.Now(), data: []byte("ok"), kind: "image/jpeg"}, nil
		}
		type answer struct {
			p   kept
			err error
		}
		first, second := make(chan answer, 1), make(chan answer, 1)
		go func() { p, err := s.pictureOf(t.Context(), hub{}, front); first <- answer{p, err} }()
		synctest.Wait()
		// The second reader comes while the first one's fetch is running.
		go func() { p, err := s.pictureOf(t.Context(), hub{}, front); second <- answer{p, err} }()
		synctest.Wait()
		close(release)
		synctest.Wait()

		if got := <-first; !errors.Is(got.err, errFetchPanicked) || len(got.p.data) != 0 {
			t.Errorf("the reader whose fetch panicked got %+v", got)
		}
		if got := <-second; !errors.Is(got.err, errFetchLost) || len(got.p.data) != 0 {
			t.Errorf("the reader waiting for it got %+v", got)
		}
		if calls != 1 {
			t.Errorf("%d fetches for two readers at once, want 1", calls)
		}
		s.mu.Lock()
		left, kept := len(s.fetching), len(s.pictures)
		s.mu.Unlock()
		if left != 0 || kept != 0 {
			t.Errorf("%d in flight and %d kept after a panic", left, kept)
		}
		if p, err := s.pictureOf(t.Context(), hub{}, front); err != nil || string(p.data) != "ok" {
			t.Errorf("the next reader got %+v, %v", p, err)
		}
	})
}

// A fetch that was running when the connection was taken away does not keep
// its picture.
func TestAFetchRunningWhenTheConnectionGoesKeepsNothing(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := New(zeroDeps())
		release := make(chan struct{})
		s.fetch = func(context.Context, hub, string) (kept, error) {
			<-release
			return kept{at: s.deps.Clock.Now(), data: []byte("old"), kind: "image/jpeg"}, nil
		}
		done := make(chan error, 1)
		go func() { _, err := s.pictureOf(t.Context(), hub{}, front); done <- err }()
		synctest.Wait()
		s.forgetPictures(nil)
		close(release)
		synctest.Wait()
		if err := <-done; !errors.Is(err, errPictureStale) {
			t.Fatalf("the reader was given %v, want the old house refused", err)
		}
		s.mu.Lock()
		kept := len(s.pictures)
		s.mu.Unlock()
		if kept != 0 {
			t.Errorf("%d pictures kept after the connection went", kept)
		}
	})
}

// What is kept is used only while it is fresh and at the address it came
// from, and is dropped otherwise when it is read.
func TestAKeptPictureIsUsedOnlyWhileItIsFreshAndFromTheSameHouse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		age      time.Duration
		root     string
		asked    string
		wantKept bool // served from memory
	}{
		{"just taken", 0, "http://a", "http://a", true},
		{"nine seconds old", 9 * time.Second, "http://a", "http://a", true},
		{"ten seconds old", 10 * time.Second, "http://a", "http://a", false},
		{"a minute old", time.Minute, "http://a", "http://a", false},
		{"from another address", 0, "http://a", "http://b", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := New(zeroDeps())
			fetched := 0
			s.fetch = func(context.Context, hub, string) (kept, error) {
				fetched++
				return kept{}, errors.New("no")
			}
			s.pictures[front] = kept{at: s.deps.Clock.Now().Add(-tc.age), data: []byte("old"), kind: "image/jpeg", root: tc.root}
			p, err := s.pictureOf(t.Context(), hub{root: tc.asked}, front)
			if tc.wantKept {
				if err != nil || string(p.data) != "old" || fetched != 0 {
					t.Errorf("served %+v, %v after %d fetches", p, err, fetched)
				}
				return
			}
			if err == nil || fetched != 1 {
				t.Errorf("an old picture was served: %+v, %v, %d fetches", p, err, fetched)
			}
			s.mu.Lock()
			left := len(s.pictures)
			s.mu.Unlock()
			if left != 0 {
				t.Errorf("%d pictures kept that should have been dropped", left)
			}
		})
	}
}

// A change to Home Assistant leaves nothing in memory; a change to anything
// else leaves the pictures alone.
func TestAChangeToHomeAssistantLeavesNothingKept(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		key      string
		wantKept int
	}{
		{"home assistant", Key, 0},
		{"another system", "ynab", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := New(zeroDeps())
			s.pictures[front] = kept{at: s.deps.Clock.Now(), data: []byte("a")}
			s.pictures["camera.driveway"] = kept{at: s.deps.Clock.Now(), data: []byte("b")}
			s.IntegrationChanged(t.Context(), tc.key)
			if len(s.pictures) != tc.wantKept {
				t.Errorf("%d pictures kept after a change to %s, want %d", len(s.pictures), tc.name, tc.wantKept)
			}
		})
	}
}

// A fetch that began before the house was changed is of the old house: the
// reader who made it, one who joined it, and nobody after is given its
// picture, and it is not kept. A reader who comes after the change makes a
// fetch of its own and is given that one.
func TestAFetchBegunBeforeAChangeIsGivenToNobody(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := New(zeroDeps())
		release := make(chan struct{})
		calls := 0
		s.fetch = func(context.Context, hub, string) (kept, error) {
			calls++
			if calls == 1 {
				<-release
				return kept{at: s.deps.Clock.Now(), data: []byte("old house"), kind: "image/jpeg"}, nil
			}
			return kept{at: s.deps.Clock.Now(), data: []byte("new house"), kind: "image/jpeg"}, nil
		}
		type answer struct {
			p   kept
			err error
		}
		ask := func() chan answer {
			c := make(chan answer, 1)
			go func() { p, err := s.pictureOf(t.Context(), hub{}, front); c <- answer{p, err} }()
			return c
		}
		maker, joiner := ask(), (chan answer)(nil)
		synctest.Wait()
		joiner = ask()
		synctest.Wait()
		// The house is changed while the old fetch is still running.
		s.IntegrationChanged(t.Context(), Key)
		after := ask()
		synctest.Wait()
		close(release)
		synctest.Wait()

		for name, c := range map[string]chan answer{"the reader who made the fetch": maker, "the reader who joined it": joiner} {
			if got := <-c; !errors.Is(got.err, errPictureStale) || len(got.p.data) != 0 {
				t.Errorf("%s got %+v, want the old house refused", name, got)
			}
		}
		if got := <-after; got.err != nil || string(got.p.data) != "new house" {
			t.Errorf("the reader after the change got %+v, want its own fetch", got)
		}
		if calls != 2 {
			t.Errorf("%d fetches, want 2: one of the old house, one of the new", calls)
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if p := s.pictures[front]; string(p.data) != "new house" || len(s.fetching) != 0 {
			t.Errorf("kept %q with %d in flight; only the new house's picture may be kept", p.data, len(s.fetching))
		}
	})
}

// A reader joins a fetch only when it asks the same address: one that comes
// with a new address makes a fetch of its own and is not given the old
// address's picture.
func TestAReaderJoinsOnlyAFetchOfTheSameAddress(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := New(zeroDeps())
		release := make(chan struct{})
		s.fetch = func(_ context.Context, h hub, _ string) (kept, error) {
			if h.root == "http://old" {
				<-release
			}
			return kept{at: s.deps.Clock.Now(), data: []byte(h.root), kind: "image/jpeg", root: h.root}, nil
		}
		type answer struct {
			p   kept
			err error
		}
		ask := func(root string) chan answer {
			c := make(chan answer, 1)
			go func() { p, err := s.pictureOf(t.Context(), hub{root: root}, front); c <- answer{p, err} }()
			return c
		}
		old := ask("http://old")
		synctest.Wait()
		sameAsOld, other := ask("http://old"), ask("http://new")
		synctest.Wait()
		// The new address is answered while the old fetch still runs.
		if got := <-other; got.err != nil || string(got.p.data) != "http://new" {
			t.Errorf("a reader of the new address got %+v, want its own fetch", got)
		}
		close(release)
		synctest.Wait()
		for name, c := range map[string]chan answer{"the first reader": old, "one who joined it": sameAsOld} {
			if got := <-c; got.err != nil || string(got.p.data) != "http://old" {
				t.Errorf("%s got %+v, want the old address's picture", name, got)
			}
		}
	})
}

// A house that changes twice while a picture is fetched is a plain refusal
// the screen can try again, not a failure.
func TestASecondChangeInARowIsARefusalNotAFailure(t *testing.T) {
	t.Parallel()
	s := New(zeroDeps())
	s.fetch = func(context.Context, hub, string) (kept, error) {
		s.forgetPictures(nil) // the house is changed again while it is fetched
		return kept{at: s.deps.Clock.Now(), data: []byte("old")}, nil
	}
	_, err := s.servePicture(t.Context(), front, func(context.Context) (hub, error) { return hub{}, nil })
	var refused home.Refused
	if !errors.As(err, &refused) || refused.Msg != changedNow {
		t.Errorf("got %v, want the refusal %q", err, changedNow)
	}
	// One change is asked again and answered.
	changed := 0
	s.fetch = func(context.Context, hub, string) (kept, error) {
		if changed++; changed == 1 {
			s.forgetPictures(nil)
		}
		return kept{at: s.deps.Clock.Now(), data: []byte("ok"), kind: "image/jpeg"}, nil
	}
	if p, err := s.servePicture(t.Context(), front, func(context.Context) (hub, error) { return hub{}, nil }); err != nil || string(p.data) != "ok" {
		t.Errorf("after one change got %+v, %v", p, err)
	}
}
