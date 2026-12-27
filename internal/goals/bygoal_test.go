package goals

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A roll-up counts each open goal once: paused first, then gone, then
// unread in none, then done, then its gravest track.
func TestARollupCountsEachGoalOnce(t *testing.T) {
	t.Parallel()
	read := func(h score.Health, reached bool) reading {
		return reading{counted: true, health: h, facts: score.Facts{ReachedTarget: reached}}
	}
	cases := []struct {
		name  string
		stop  string // paused, gone or unread, when the goal is one
		away  bool
		reads []reading
		want  wire.GoalByGoal
	}{
		{
			"one behind one on track is behind", "", false,
			[]reading{read(score.OnTrack, false), read(score.Behind, false)},
			wire.GoalByGoal{Behind: 1},
		},
		{
			"over outranks behind", "", false,
			[]reading{read(score.Behind, false), read(score.Over, false)},
			wire.GoalByGoal{Over: 1},
		},
		{
			"push outranks on track", "", false,
			[]reading{read(score.OnTrack, false), read(score.Push, false)},
			wire.GoalByGoal{Push: 1},
		},
		{"on track", "", false, []reading{read(score.OnTrack, false)}, wire.GoalByGoal{OnTrack: 1}},
		{"a countdown has none", "", false, nil, wire.GoalByGoal{None: 1}},
		{"no status is none", "", false, []reading{read(score.NoHealth, false)}, wire.GoalByGoal{None: 1}},
		{
			"every number reached is done", "", false,
			[]reading{read(score.OnTrack, true), read(score.OnTrack, true)},
			wire.GoalByGoal{Done: 1},
		},
		{
			"a paused goal at target is paused, not done", "paused", false,
			[]reading{read(score.OnTrack, true)},
			wire.GoalByGoal{Paused: 1},
		},
		{
			"a goal whose pick is gone at target is gone, not done", "gone", false,
			[]reading{read(score.OnTrack, true)},
			wire.GoalByGoal{Gone: 1},
		},
		{
			"an unread goal at target is none, not done", "unread", false,
			[]reading{read(score.OnTrack, true)},
			wire.GoalByGoal{None: 1},
		},
		{
			"an unread goal behind is none", "unread", false,
			[]reading{read(score.Behind, false)},
			wire.GoalByGoal{None: 1},
		},
		{
			"a put away goal is in none", "", true,
			[]reading{read(score.Behind, false)},
			wire.GoalByGoal{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := &scoredGoal{gone: tc.stop == "gone", unread: tc.stop == "unread"}
			if tc.stop == "paused" {
				g.pause = pauseOff
			}
			if tc.away {
				g.stoppedOn = dates.New(2027, 1, 1)
				g.asOf = dates.New(2027, 2, 1)
			}
			var by wire.GoalByGoal
			open := 0
			if lifeOf(g) != lifePutAway {
				switch state := stateOf(g, tc.reads); state {
				case stateDone, stateActive:
					open++
					countByGoal(&by, g, tc.reads, state == stateDone)
				}
			}
			if by != tc.want {
				t.Errorf("%+v, want %+v", by, tc.want)
			}
			sum := by.Paused + by.Gone + by.Done + by.Over + by.Behind + by.Push + by.OnTrack + by.None
			if sum != open {
				t.Errorf("groups add up to %d, goalsOpen %d", sum, open)
			}
		})
	}
}
