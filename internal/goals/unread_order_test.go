package goals

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
)

// An open goal's track reads its first state in this order: ownerless
// ("Ended" and the day the last owner left), paused, gone, unread, then its
// own health. An unread track says the day
// of its last read, or that it was never read, and is counted in no pace.
func TestAnUnreadTrackSaysWhenItWasLastRead(t *testing.T) {
	t.Parallel()
	mar10 := dates.New(2027, 3, 10)
	cases := []struct {
		name                          string
		ownerless, paused, gone, read bool
		heldOn                        dates.Date // the day a parent paused it
		leftOn                        dates.Date // the day the last owner left
		since                         dates.Date
		health                        score.Health
		label                         string
		counted                       bool
	}{
		{name: "read is its own health", read: true, health: score.Behind, counted: true},
		{name: "unread since a day", since: mar10, health: score.NoHealth, label: "Not read since Mar 10"},
		{name: "never read", health: score.NoHealth, label: "Not read yet"},
		{name: "gone over unread", gone: true, since: mar10, health: score.NoHealth, label: "No longer there"},
		{name: "a parent's pause says its day", heldOn: mar10, read: true, health: score.NoHealth, label: "Paused since Mar 10"},
		{name: "a parent's pause wins over a module off", heldOn: mar10, paused: true, health: score.NoHealth, label: "Paused since Mar 10"},
		{name: "paused over gone", paused: true, gone: true, health: score.NoHealth, label: "Paused"},
		{name: "ownerless over paused", ownerless: true, paused: true, gone: true, leftOn: mar10, health: score.NoHealth, label: "Ended Mar 10"},
		{name: "ended says its day", ownerless: true, read: true, leftOn: mar10, health: score.NoHealth, label: "Ended Mar 10"},
		{name: "ended over unread", ownerless: true, since: mar10, leftOn: dates.New(2027, 3, 12), health: score.NoHealth, label: "Ended Mar 12"},
		{name: "ended while not yet taken off", ownerless: true, read: true, health: score.NoHealth, label: "Ended"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := &scoredGoal{
				ownerless: tc.ownerless, gone: tc.gone,
				unread: !tc.read, unreadSince: tc.since,
			}
			if tc.paused {
				g.pause = pauseOff
			}
			g.row.PausedOn, g.held = tc.heldOn, !tc.heldOn.IsZero()
			if !tc.leftOn.IsZero() {
				g.people = []goalPersonRow{{Role: roleOwner, LeftOn: tc.leftOn}}
			}
			tr := &scoredTrack{kernel: score.Facts{Health: score.Behind}}
			r := readTrack(g, tr, false)
			if r.health != tc.health || r.counted != tc.counted || r.facts.Health != tc.health {
				t.Errorf("health %s counted %v facts %s, want %s %v", r.health, r.counted, r.facts.Health, tc.health, tc.counted)
			}
			if tc.label != "" && (r.label != tc.label || r.tone != toneQuiet) {
				t.Errorf("chip %q %s, want %q quiet", r.label, r.tone, tc.label)
			}
		})
	}
}
