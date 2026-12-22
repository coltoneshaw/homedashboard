package goals

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/home/offertest"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// A feedWorld is a database, a service reading it and a fake offer, with the
// clock stopped on the last day of the fixtures' January.
type feedWorld struct {
	t    *testing.T
	db   *store.DB
	svc  *Service
	fake *offertest.Fake
	fam  family
}

// offerWith is a made-up offer that counts what a goal of the shape needs.
func offerWith(shape, counting, hand string, match home.GoalMatch) home.GoalOffer {
	o := home.GoalOffer{
		Key: "example.waterings", Module: "example", Label: "Waterings", Shape: shape,
		Unit: home.GoalUnit{Kind: "count", Label: "times", Step: quantity.Whole(1)},
		For:  []string{home.GoalForPeople}, Hand: hand, Match: match,
	}
	if shape == home.GoalShapeTotal {
		o.Direction, o.Counting = home.GoalAtLeast, counting
	} else {
		o.Aggregate = home.GoalLatest
	}
	return o
}

func newFeedWorld(t *testing.T, offer home.GoalOffer) *feedWorld {
	t.Helper()
	clk := clock.Fixed(time.Date(2027, time.January, 31, 18, 0, 0, 0, time.UTC))
	db := storetest.OpenAt(t, clk)
	return &feedWorld{
		t: t, db: db, svc: New(home.Deps{DB: db, Clock: clk}), fake: offertest.NewFake(offer), fam: aFamily(t, db),
	}
}

func (w *feedWorld) offer() home.GoalOffer { return w.fake.GoalOffers()[0] }

// source binds the fake's offer to a goal, reading from the fixture day.
func (w *feedWorld) source(g goalRow) sourceRow { return aSourceOn(w.t, w.db, g) }

func (w *feedWorld) read(src sourceRow) readCounts {
	w.t.Helper()
	counts, err := w.svc.readSource(w.t.Context(), src.ID, w.offer())
	if err != nil {
		w.t.Fatalf("read: %v", err)
	}
	return counts
}

// entries is every entry of the goal, voided ones too, oldest day first.
func (w *feedWorld) entries(g goalRow) []entryRow {
	w.t.Helper()
	rows, err := listEntriesInRange(w.t.Context(), w.db, []int64{g.ID}, dates.New(2000, 1, 1), dates.New(2100, 1, 1))
	if err != nil {
		w.t.Fatal(err)
	}
	slicesReverse(rows)
	return rows
}

func slicesReverse(rows []entryRow) {
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
}

func (w *feedWorld) live(g goalRow, origin string) []entryRow {
	var out []entryRow
	for _, e := range w.entries(g) {
		if e.VoidedAt == nil && e.Origin == origin {
			out = append(out, e)
		}
	}
	return out
}

func (w *feedWorld) edits(e entryRow) []string {
	rows, err := listEntryEdits(w.t.Context(), w.db, e.ID)
	if err != nil {
		w.t.Fatal(err)
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.ChangedByID != nil {
			w.t.Errorf("edit %s names someone", r.Action)
		}
		out = append(out, r.Action)
	}
	return out
}

func (w *feedWorld) state(src sourceRow) sourceRow {
	got, err := sourceLock(w.t.Context(), w.db, src.ID)
	if err != nil {
		w.t.Fatal(err)
	}
	return got
}

func jan(n int) dates.Date { return dates.New(2027, 1, n) }

func reading(ref string, on dates.Date, person int64, value quantity.Quantity) home.GoalReading {
	return home.GoalReading{Ref: ref, On: on, PersonID: person, Value: value}
}

func want(t *testing.T, what string, got, want any) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func TestCopyWritesEachReadingOnce(t *testing.T) {
	t.Parallel()
	w := newFeedWorld(t, offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandNone, home.GoalMatch{}))
	g := aCount(t, w.db, forEach(w.fam.finn, w.fam.wren))
	src := w.source(g.Goal)
	w.fake.Set(home.GoalReading{Ref: "a", On: jan(5), PersonID: w.fam.finn.ID, Value: 2500, Detail: map[string]string{"minutes": "20"}})
	w.fake.Set(reading("b", jan(6), w.fam.wren.ID, 1000))

	counts := w.read(src)
	want(t, "counts", counts, readCounts{Written: 2})
	fed := w.live(g.Goal, "source")
	if len(fed) != 2 {
		t.Fatalf("entries: %d", len(fed))
	}
	for _, e := range fed {
		if e.RecordedByID != nil || e.SourceID == nil || *e.SourceID != src.ID || e.PersonID == nil {
			t.Errorf("a fed entry: %+v", e)
		}
		track := g.Tracks[0]
		if *e.PersonID == w.fam.wren.ID {
			track = g.Tracks[1]
		}
		want(t, "track", e.TrackID, track.ID)
	}
	want(t, "ref and value", fmt.Sprint(fed[0].SourceRef, fed[0].ValueMilli.Reveal(), string(fed[0].Detail)), `a2500{"minutes": "20"}`)
	got := w.state(src)
	if got.LastReadAt == nil || got.State != home.GoalSourceOK {
		t.Errorf("state: %+v", got)
	}
}

func TestCopyTwiceWritesNothing(t *testing.T) {
	t.Parallel()
	w := newFeedWorld(t, offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandBeside, home.GoalMatch{}))
	g := aCount(t, w.db, forEach(w.fam.finn))
	src := w.source(g.Goal)
	w.fake.Set(reading("a", jan(5), w.fam.finn.ID, 1000))
	w.fake.Set(reading("b", jan(6), w.fam.finn.ID, 2000))
	w.read(src)
	before := w.entries(g.Goal)
	w.svc.deps.Clock.(*clock.Manual).Advance(time.Hour)
	want(t, "counts", w.read(src), readCounts{})
	after := w.entries(g.Goal)
	want(t, "entries", len(after), len(before))
	for i := range before {
		if !before[i].UpdatedAt.Equal(after[i].UpdatedAt) {
			t.Errorf("entry %d changed its updated_at", before[i].ID)
		}
	}
}

func TestAChangedReadingUpdatesInPlace(t *testing.T) {
	t.Parallel()
	w := newFeedWorld(t, offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandNone, home.GoalMatch{}))
	g := aCount(t, w.db, forEach(w.fam.finn))
	src := w.source(g.Goal)
	w.fake.Set(reading("a", jan(5), w.fam.finn.ID, 1000))
	w.read(src)
	w.fake.Set(reading("a", jan(7), w.fam.finn.ID, 3000))
	want(t, "counts", w.read(src), readCounts{Changed: 1})
	fed := w.live(g.Goal, "source")
	if len(fed) != 1 || fed[0].OnDate != jan(7) || fed[0].ValueMilli != 3000 {
		t.Fatalf("entries: %+v", fed)
	}
	want(t, "edit rows", len(w.edits(fed[0])), 0)
	want(t, "all entries", len(w.entries(g.Goal)), 1)
}

func TestAReadingThatMovesToAnotherPerson(t *testing.T) {
	t.Parallel()
	w := newFeedWorld(t, offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandNone, home.GoalMatch{}))
	g := aCount(t, w.db, forEach(w.fam.finn, w.fam.wren))
	src := w.source(g.Goal)
	w.fake.Set(reading("a", jan(5), w.fam.finn.ID, 1000))
	w.read(src)
	w.fake.Set(reading("a", jan(5), w.fam.wren.ID, 1000))
	w.fake.Remove("a")
	w.fake.Set(reading("a", jan(5), w.fam.wren.ID, 1000))
	want(t, "counts", w.read(src), readCounts{Written: 1, Voided: 1})
	fed := w.live(g.Goal, "source")
	if len(fed) != 1 || fed[0].TrackID != g.Tracks[1].ID {
		t.Fatalf("live: %+v", fed)
	}
	want(t, "all", len(w.entries(g.Goal)), 2)
}

func TestAVanishedReadingIsVoidedOnlyFromSince(t *testing.T) {
	t.Parallel()
	w := newFeedWorld(t, offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandNone, home.GoalMatch{}))
	g := aCount(t, w.db, forEach(w.fam.finn))
	src := w.source(g.Goal)
	w.fake.Set(reading("old", jan(5), w.fam.finn.ID, 1000))
	w.fake.Set(reading("new", jan(20), w.fam.finn.ID, 1000))
	w.read(src)
	w.fake.Since(jan(15))
	w.fake.Remove("old")
	w.fake.Remove("new")
	want(t, "counts", w.read(src), readCounts{Voided: 1})
	fed := w.live(g.Goal, "source")
	if len(fed) != 1 || fed[0].SourceRef != "old" {
		t.Fatalf("live: %+v", fed)
	}
}

func TestBackfillStopsAtSince(t *testing.T) {
	t.Parallel()
	w := newFeedWorld(t, offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandNone, home.GoalMatch{}))
	g := aCount(t, w.db, forEach(w.fam.finn))
	src := w.source(g.Goal) // reads from 4 January
	w.fake.Since(jan(10))
	w.fake.Set(reading("early", jan(6), w.fam.finn.ID, 1000))
	w.fake.Set(reading("late", jan(12), w.fam.finn.ID, 1000))
	// The fake answers what it holds in any range; Goals must not ask below since.
	got, _ := w.offer().Read(t.Context(), home.GoalAsk{People: []int64{w.fam.finn.ID}, From: jan(1), To: jan(31)})
	want(t, "fake holds", len(got.Readings), 2)
	want(t, "counts", w.read(src), readCounts{Written: 1})
	// Move reads_from back, and since too: the earlier days come.
	w.fake.Since(jan(1))
	if err := sourceSetReadsFrom(t.Context(), w.db, src.ID, jan(1), w.db.Now()); err != nil {
		t.Fatal(err)
	}
	want(t, "counts after moving back", w.read(src), readCounts{Written: 1})
	want(t, "live", len(w.live(g.Goal, "source")), 2)
}

func TestALongRangeIsAskedInParts(t *testing.T) {
	t.Parallel()
	var asked [][2]dates.Date
	o := offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandNone, home.GoalMatch{})
	w := newFeedWorld(t, o)
	g := aCount(t, w.db, forEach(w.fam.finn))
	src := w.source(g.Goal)
	if err := sourceSetReadsFrom(t.Context(), w.db, src.ID, jan(31).AddDays(-899), w.db.Now()); err != nil {
		t.Fatal(err)
	}
	offer := w.offer()
	inner := offer.Read
	var mu sync.Mutex
	offer.Read = func(ctx context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
		mu.Lock()
		asked = append(asked, [2]dates.Date{ask.From, ask.To})
		mu.Unlock()
		return inner(ctx, ask)
	}
	if _, err := w.svc.readSource(t.Context(), src.ID, offer); err != nil {
		t.Fatal(err)
	}
	want(t, "asks", len(asked), 3)
	for i, a := range asked {
		if days := a[1].Sub(a[0]) + 1; days > 400 || (i > 0 && a[0] != asked[i-1][1].AddDays(1)) {
			t.Errorf("ask %d is %s to %s", i, a[0], a[1])
		}
	}
	want(t, "first", asked[0][0], jan(31).AddDays(-899))
	want(t, "last", asked[2][1], jan(31))
}

func TestABadAnswerWritesNothing(t *testing.T) {
	t.Parallel()
	finn := int64(0)
	many := func(n int) []home.GoalReading {
		out := make([]home.GoalReading, n)
		for i := range out {
			out[i] = reading(fmt.Sprint("r", i), jan(5), finn, 1000)
		}
		return out
	}
	long := make([]byte, 121)
	for i := range long {
		long[i] = 'x'
	}
	cases := []struct {
		name     string
		fail     error
		readings []home.GoalReading
		state    string
	}{
		{name: "an error", fail: errors.New("boom")},
		{name: "5,001 readings", readings: many(5001)},
		{name: "a day outside the range", readings: []home.GoalReading{reading("a", jan(1), finn, 1000)}},
		{name: "a day after the range", readings: []home.GoalReading{reading("a", jan(31).AddDays(1), finn, 1000)}},
		{name: "a person not asked for", readings: []home.GoalReading{reading("a", jan(5), 999999, 1000)}},
		{name: "a repeated ref", readings: []home.GoalReading{reading("a", jan(5), finn, 1000), reading("a", jan(6), finn, 1000)}},
		{name: "an empty ref", readings: []home.GoalReading{reading("", jan(5), finn, 1000)}},
		{name: "a 121-character ref", readings: []home.GoalReading{reading(string(long), jan(5), finn, 1000)}},
		{name: "an unknown state", readings: []home.GoalReading{reading("a", jan(5), finn, 1000)}, state: "fine"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newFeedWorld(t, offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandNone, home.GoalMatch{}))
			g := aCount(t, w.db, forEach(w.fam.finn))
			src := w.source(g.Goal)
			offer := w.offer()
			inner := offer.Read
			offer.Read = func(ctx context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
				if c.fail != nil {
					return home.GoalAnswer{}, c.fail
				}
				ans, _ := inner(ctx, ask)
				ans.Readings = append([]home.GoalReading(nil), c.readings...)
				for i := range ans.Readings {
					if ans.Readings[i].PersonID == 0 {
						ans.Readings[i].PersonID = w.fam.finn.ID
					}
				}
				if c.state != "" {
					ans.State.State = c.state
				}
				return ans, nil
			}
			_, err := w.svc.readSource(t.Context(), src.ID, offer)
			if err == nil {
				t.Fatal("the answer was taken")
			}
			if len(w.entries(g.Goal)) != 0 {
				t.Error("entries were written")
			}
			if got := w.state(src); got.LastReadAt != nil || got.State != home.GoalSourceOK {
				t.Errorf("state changed: %+v", got)
			}
		})
	}
}

func TestATwoReadingLevelOnOneDayIsRefused(t *testing.T) {
	t.Parallel()
	w := newFeedWorld(t, offerWith(home.GoalShapeLevel, "", home.GoalHandNone, home.GoalMatch{}))
	g := aMeasure(t, w.db, forEach(w.fam.finn))
	src := w.source(g.Goal)
	w.fake.Set(reading("a", jan(5), w.fam.finn.ID, 80000))
	w.fake.Set(reading("b", jan(5), w.fam.finn.ID, 79000))
	if _, err := w.svc.readSource(t.Context(), src.ID, w.offer()); err == nil {
		t.Fatal("two level readings on one day were taken")
	}
	want(t, "entries", len(w.entries(g.Goal)), 0)
}

func TestAReadingForSomeoneNotOnTheGoalIsSkipped(t *testing.T) {
	t.Parallel()
	// Goals asks only for the people of the goal's live tracks, so an answer
	// that holds anyone else is refused whole, and nobody's entry lands on a
	// track that is not theirs.
	w := newFeedWorld(t, offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandNone, home.GoalMatch{}))
	g := aCount(t, w.db, forEach(w.fam.finn))
	src := w.source(g.Goal)
	w.fake.Set(reading("a", jan(5), w.fam.finn.ID, 1000))
	offer := w.offer()
	inner := offer.Read
	offer.Read = func(ctx context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
		ans, err := inner(ctx, ask)
		ans.Readings = append(ans.Readings, reading("b", jan(5), w.fam.wren.ID, 1000))
		return ans, err
	}
	if _, err := w.svc.readSource(t.Context(), src.ID, offer); err == nil {
		t.Fatal("an answer for someone not asked for was taken")
	}
	want(t, "entries", len(w.entries(g.Goal)), 0)
}

func TestAFedEntrySupersedesTheClosestHandEntry(t *testing.T) {
	t.Parallel()
	const k = quantity.Scale
	cases := []struct {
		name  string
		days  bool // a habit that counts days, not a count that adds up
		hand  string
		match home.GoalMatch
		hands []quantity.Quantity // logged by hand, earliest first
		fed   quantity.Quantity
		take  int // the hand entry that is superseded; -1 for none
	}{
		{name: "within one step", hands: []quantity.Quantity{3 * k}, fed: 3800, take: 0},
		{name: "within ten percent", hands: []quantity.Quantity{21800}, fed: 20 * k, take: 0},
		{name: "outside both", hands: []quantity.Quantity{5 * k}, fed: 3 * k, take: -1},
		{name: "two candidates, the closer wins", hands: []quantity.Quantity{3500, 3100}, fed: 3 * k, take: 1},
		{name: "a tie goes to the earlier", hands: []quantity.Quantity{2500, 3500}, fed: 3 * k, take: 0},
		{name: "the offer's own Within", match: home.GoalMatch{Within: 5 * k}, hands: []quantity.Quantity{7 * k}, fed: 3 * k, take: 0},
		{name: "the offer's own Percent", match: home.GoalMatch{Percent: 50}, hands: []quantity.Quantity{4 * k}, fed: 3 * k, take: 0},
		{name: "the offer's own match is the limit", match: home.GoalMatch{Within: 1}, hands: []quantity.Quantity{3500}, fed: 3 * k, take: -1},
		{name: "a days goal takes any tick", days: true, hands: []quantity.Quantity{9 * k, k}, fed: 4 * k, take: 0},
		{name: "none beside", hand: home.GoalHandNone, hands: []quantity.Quantity{3 * k}, fed: 3 * k, take: -1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			hand := cmp.Or(c.hand, home.GoalHandBeside)
			offer := offerWith(home.GoalShapeTotal, home.GoalCountSum, hand, c.match)
			if c.days {
				offer.Counting = home.GoalCountDays
			}
			w := newFeedWorld(t, offer)
			build := aCount
			if c.days {
				build = aHabit
			}
			g := build(t, w.db, forEach(w.fam.finn))
			var hands []entryRow
			for _, v := range c.hands {
				hands = append(hands, logged(t, w.db, g.Tracks[0], jan(5), v))
			}
			src := w.source(g.Goal)
			w.fake.Set(reading("a", jan(5), w.fam.finn.ID, c.fed))
			counts := w.read(src)

			wantCounts := readCounts{Written: 1}
			if c.take >= 0 {
				wantCounts.Superseded = 1
			}
			want(t, "counts", counts, wantCounts)
			fed := w.live(g.Goal, "source")
			for i, h := range hands {
				got, err := store.QueryOne(t.Context(), w.db, "entry", scanEntry,
					`SELECT `+entryColumns+` FROM goal_entries WHERE id = $1`, h.ID)
				if err != nil {
					t.Fatal(err)
				}
				if i == c.take {
					if got.VoidedAt == nil || got.SupersededByID == nil || *got.SupersededByID != fed[0].ID {
						t.Errorf("hand entry %d was not superseded by the fed one: %+v", i, got)
					}
					want(t, "history", w.edits(got), []string{"supersede"})
				} else if got.VoidedAt != nil || got.SupersededByID != nil {
					t.Errorf("hand entry %d was voided: %+v", i, got)
				}
			}
		})
	}
}

func TestSupersedeIsOneToOne(t *testing.T) {
	t.Parallel()
	t.Run("two fed and one hand", func(t *testing.T) {
		t.Parallel()
		w := newFeedWorld(t, offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandBeside, home.GoalMatch{}))
		g := aCount(t, w.db, forEach(w.fam.finn))
		hand := logged(t, w.db, g.Tracks[0], jan(5), 3000)
		src := w.source(g.Goal)
		w.fake.Set(reading("a", jan(5), w.fam.finn.ID, 3000))
		w.fake.Set(reading("b", jan(5), w.fam.finn.ID, 3000))
		want(t, "counts", w.read(src), readCounts{Written: 2, Superseded: 1})
		want(t, "history", len(w.edits(hand)), 1)
		want(t, "live", len(w.live(g.Goal, "hand")), 0)
	})
	t.Run("one fed and two hand", func(t *testing.T) {
		t.Parallel()
		w := newFeedWorld(t, offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandBeside, home.GoalMatch{}))
		g := aCount(t, w.db, forEach(w.fam.finn))
		logged(t, w.db, g.Tracks[0], jan(5), 3000)
		logged(t, w.db, g.Tracks[0], jan(5), 3000)
		src := w.source(g.Goal)
		w.fake.Set(reading("a", jan(5), w.fam.finn.ID, 3000))
		want(t, "counts", w.read(src), readCounts{Written: 1, Superseded: 1})
		want(t, "live hand", len(w.live(g.Goal, "hand")), 1)
	})
}

func TestSupersedeHappensOnlyOnInsert(t *testing.T) {
	t.Parallel()
	w := newFeedWorld(t, offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandBeside, home.GoalMatch{}))
	g := aCount(t, w.db, forEach(w.fam.finn))
	src := w.source(g.Goal)
	w.fake.Set(reading("a", jan(5), w.fam.finn.ID, 3000))
	w.read(src)
	hand := logged(t, w.db, g.Tracks[0], jan(5), 3000)
	want(t, "counts", w.read(src), readCounts{})
	live := w.live(g.Goal, "hand")
	if len(live) != 1 || live[0].ID != hand.ID {
		t.Fatalf("the hand entry was voided: %+v", live)
	}
	flagged := possibleDuplicates(w.entries(g.Goal))
	want(t, "flagged", flagged, map[int64]bool{hand.ID: true})
}

func TestPossibleDuplicatesNeedsALiveFedEntryOnTheSameTrackAndDay(t *testing.T) {
	t.Parallel()
	gone := time.Now()
	src := int64(1)
	entries := []entryRow{
		{ID: 1, TrackID: 1, OnDate: jan(5), Origin: "hand"},
		{ID: 2, TrackID: 1, OnDate: jan(5), Origin: "source", SourceID: &src},
		{ID: 3, TrackID: 1, OnDate: jan(6), Origin: "hand"},
		{ID: 4, TrackID: 2, OnDate: jan(5), Origin: "todo"},
		{ID: 5, TrackID: 1, OnDate: jan(5), Origin: "hand", VoidedAt: &gone},
		{ID: 6, TrackID: 2, OnDate: jan(7), Origin: "reset"},
		{ID: 7, TrackID: 2, OnDate: jan(7), Origin: "source", VoidedAt: &gone},
	}
	want(t, "flagged", possibleDuplicates(entries), map[int64]bool{1: true})
}

func TestAVanishedFedEntryRestoresItsHandEntry(t *testing.T) {
	t.Parallel()
	w := newFeedWorld(t, offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandBeside, home.GoalMatch{}))
	g := aCount(t, w.db, forEach(w.fam.finn))
	hand := logged(t, w.db, g.Tracks[0], jan(5), 3000)
	src := w.source(g.Goal)
	w.fake.Set(reading("a", jan(5), w.fam.finn.ID, 3000))
	w.read(src)
	want(t, "live hand while fed", len(w.live(g.Goal, "hand")), 0)

	w.fake.Remove("a")
	want(t, "counts", w.read(src), readCounts{Voided: 1, Restored: 1})
	live := w.live(g.Goal, "hand")
	if len(live) != 1 || live[0].ID != hand.ID || live[0].SupersededByID != nil {
		t.Fatalf("the hand entry did not come back: %+v", live)
	}
	want(t, "history", w.edits(hand), []string{"supersede", "restore"})
	want(t, "live fed", len(w.live(g.Goal, "source")), 0)
}

func TestADaysGoalStoresATick(t *testing.T) {
	t.Parallel()
	offer := offerWith(home.GoalShapeTotal, home.GoalCountDays, home.GoalHandNone, home.GoalMatch{})
	w := newFeedWorld(t, offer)
	g := aHabit(t, w.db, forEach(w.fam.finn))
	src := w.source(g.Goal)
	w.fake.Set(reading("a", jan(5), w.fam.finn.ID, 7500))
	w.fake.Set(reading("b", jan(5), w.fam.finn.ID, 250))
	w.read(src)
	// Two fed readings on one day are two live entries; the kernel counts the day once.
	fed := w.live(g.Goal, "source")
	want(t, "entries", len(fed), 2)
	for _, e := range fed {
		want(t, "value", e.ValueMilli, quantity.Whole(1))
	}
	want(t, "again", w.read(src), readCounts{})
}

func TestTwoReadsAtOnce(t *testing.T) {
	t.Parallel()
	w := newFeedWorld(t, offerWith(home.GoalShapeTotal, home.GoalCountSum, home.GoalHandNone, home.GoalMatch{}))
	g := aCount(t, w.db, forEach(w.fam.finn))
	src := w.source(g.Goal)
	for i := range 20 {
		w.fake.Set(reading(fmt.Sprint("r", i), jan(5+i%10), w.fam.finn.ID, 1000))
	}
	var wg sync.WaitGroup
	results := make([]readCounts, 2)
	errs := make([]error, 2)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], errs[i] = w.svc.readSource(t.Context(), src.ID, w.offer())
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("read %d: %v", i, err)
		}
	}
	want(t, "written in all", results[0].Written+results[1].Written, 20)
	want(t, "entries", len(w.live(g.Goal, "source")), 20)
}
