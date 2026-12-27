package goals_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The plants module stays on but its reads fail after a good one on the
// 10th. Two hours on, the goal says unread and keeps the time of its last
// good read; its track has no status and says the day it was last read. The
// days not read are a gap, not misses: when a read works again it stores
// that gap, and the goal is due as it was while unread.
func TestAnUnreadGoalScoresTheDaysNotReadAsAGap(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		at   time.Time // when the goal is read while its reads fail
	}{
		{name: "three hours on", at: time.Date(2027, 3, 10, 21, 0, 0, 0, time.UTC)},
		{name: "the next day", at: time.Date(2027, 3, 11, 18, 0, 0, 0, time.UTC)},
		{name: "three days on", at: time.Date(2027, 3, 13, 18, 0, 0, 0, time.UTC)},
		{name: "weeks on", at: time.Date(2027, 4, 5, 18, 0, 0, 0, time.UTC)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(liters, reading("a", march1, 2))
			body := aFedGoal(box.ID, liters)
			body.Rhythm = "week"
			made := g.makeFed(t, body)
			path := fmt.Sprintf("/api/v1/goals/%d", made.ID)

			g.env.Clock.Set(time.Date(2027, 3, 10, 19, 0, 0, 0, time.UTC))
			if got := read[wire.GoalDetail](t, g.parent(t), path).Source; got == nil || got.State != "ok" {
				t.Fatalf("an hour after a good read the source is %+v, want ok", got)
			}

			g.env.Clock.Set(tc.at)
			g.plants.fail(errDown)
			g.run(t)
			unread := read[wire.GoalDetail](t, g.parent(t), path)
			if unread.Source == nil || unread.Source.State != "unread" || unread.Source.LastReadAt == nil {
				t.Fatalf("source = %+v, want unread with its last read", unread.Source)
			}
			if got := unread.Tracks[0]; got.Health != "none" || got.HealthLabel != "Not read since Mar 10" || got.Tone != "quiet" {
				t.Errorf("unread track chip %s %q %s, want none, Not read since Mar 10, quiet", got.Health, got.HealthLabel, got.Tone)
			}

			g.run(t)
			back := read[wire.GoalDetail](t, g.parent(t), path)
			if back.Source == nil || back.Source.State != "ok" {
				t.Fatalf("source after a good read = %+v", back.Source)
			}
			a, b := unread.Tracks[0], back.Tracks[0]
			if deref(a.DueFraction) != deref(b.DueFraction) {
				t.Errorf("due %v while unread, %v read again", deref(a.DueFraction), deref(b.DueFraction))
			}
			if b.Health == "none" {
				t.Errorf("read again the track still has no status: %+v", b)
			}
		})
	}
}

// A source whose reads have failed from the start is unread too, with no
// last read, and every day from the goal's first is a gap.
func TestASourceNeverReadIsUnreadFromTheGoalsFirstDay(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march1)
	box := goals.AContainer(t, g.db)
	g.plants.fail(errDown)
	body := aFedGoal(box.ID, liters)
	body.Rhythm = "week"
	made := g.makeFed(t, body)
	path := fmt.Sprintf("/api/v1/goals/%d", made.ID)
	start := read[wire.GoalDetail](t, g.parent(t), path).Tracks[0]

	g.setToday(dates.New(2027, 3, 8))
	got := read[wire.GoalDetail](t, g.parent(t), path)
	if got.Source == nil || got.Source.State != "unread" || got.Source.LastReadAt != nil {
		t.Fatalf("source = %+v, want unread and never read", got.Source)
	}
	if tr := got.Tracks[0]; tr.HealthLabel != "Not read yet" || tr.Health != "none" {
		t.Errorf("chip %s %q, want none, Not read yet", tr.Health, tr.HealthLabel)
	}
	if deref(got.Tracks[0].DueFraction) != deref(start.DueFraction) {
		t.Errorf("due %v, want %v as on the day it starts", deref(got.Tracks[0].DueFraction), deref(start.DueFraction))
	}
}
