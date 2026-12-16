package score

import (
	"reflect"
	"testing"
)

// milesFrom is so many miles in each week from Monday 4 January 2027, each
// logged on the week's Wednesday.
func milesFrom(miles ...string) []Entry {
	out := make([]Entry, 0, len(miles))
	for i, m := range miles {
		out = append(out, add(day("2027-01-06").AddDays(7*i).String(), m))
	}
	return out
}

func catchUpIs(short, need, by string) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.CatchUp == nil {
			t.Fatal("no catch-up")
		}
		same(t, "catch-up short", f.CatchUp.Short, q(short))
		same(t, "catch-up need", f.CatchUp.Need, q(need))
		if f.CatchUp.By != day(by) {
			t.Errorf("catch-up is by %s, want %s", f.CatchUp.By, by)
		}
	}
}

// Group K: catching up, and the thresholds as inputs.
func TestCatchingUp(t *testing.T) {
	t.Parallel()
	runCases(t, groupK())

	t.Run("off_is_the_default", func(t *testing.T) {
		t.Parallel()
		if (Definition{}).CatchUp || tenMilesAWeek().CatchUp {
			t.Fatal("a definition that does not name the switch has it on")
		}
		f := Score(tenMilesAWeek(), target("10"), nil, milesFrom("10", "9", "11"), nil, nil, day("2027-01-23"))
		for _, want := range []check{record(Hit, Missed), noCatchUp, streak(1, 1), health(OnTrack, ReasonDone)} {
			want(t, f)
		}
	})

	t.Run("with_the_switch_off_no_window_is_ever_caught_up", func(t *testing.T) {
		t.Parallel()
		for _, c := range groupK() {
			c.def.CatchUp = false
			for _, m := range c.moments {
				f := Score(c.def, c.trk, c.steps, m.entries, c.revisions, c.skips, day(m.on))
				noCaughtUpMark(t, f)
				noCatchUp(t, f)
			}
		}
		// The switch turned on by a revision is off with it undone too.
		f := Score(tenMilesAWeek(), target("10"), nil, milesFrom("10", "9", "11"), nil, nil, day("2027-01-25"))
		record(Hit, Missed, Hit)(t, f)
	})

	t.Run("a_goal_that_adds_up_ignores_the_switch", func(t *testing.T) {
		t.Parallel()
		cases := groupA()
		for i := range cases {
			cases[i].def.CatchUp = true
		}
		runCases(t, cases)
	})

	t.Run("the_slide_is_an_input", func(t *testing.T) {
		t.Parallel()
		slow := with(tenMilesAWeek(), func(d *Definition) { d.Slide = Slide{PushAfter: 3, BehindAfter: 5} })
		health(OnTrack, ReasonNone)(t, Score(slow, target("10"), nil, milesFrom("10", "9", "7"), nil, nil, day("2027-01-25")))
		health(Push, ReasonMissedRun)(t, Score(slow, target("10"), nil, milesFrom("10", "9", "7", "0"), nil, nil, day("2027-02-01")))
		plain := with(tenMilesAWeek(), func(d *Definition) { d.Slide = Slide{} })
		health(Push, ReasonMissedRun)(t, Score(plain, target("10"), nil, milesFrom("10", "9", "7"), nil, nil, day("2027-01-25")))

		// Out of order: Validate refuses it, and rule 2 reads it as 2 and 3.
		// Score itself gives a refused definition no rule (P2.2), so the
		// fallback is held on the thresholds rule 2 reads.
		bad := Slide{PushAfter: 3, BehindAfter: 3}
		if err := Validate(with(tenMilesAWeek(), func(d *Definition) { d.Slide = bad }), target("10")); err == nil {
			t.Error("a slide of 3 and 3 is valid")
		}
		if push, behind := thresholds(bad); push != 2 || behind != 3 {
			t.Errorf("a slide of 3 and 3 reads %d and %d, want 2 and 3", push, behind)
		}
	})
}

// groupK is group K's cases that are one goal scored on some days, each with
// its switch as the row has it.
func groupK() []scoreCase {
	on := with(tenMilesAWeek(), func(d *Definition) { d.CatchUp = true })
	weekThreeOff := []Skip{{From: day("2027-01-18"), To: day("2027-01-24")}}
	raised := []Revision{{EffectiveOn: day("2027-01-18"), Field: FieldTarget, OldMilli: q("10")}}
	capOn := with(monthlyCap(), func(d *Definition) { d.Rhythm, d.StartOn, d.CatchUp = RhythmMonth, day("2027-01-01"), true })
	sessionsOn := with(threeAWeek(), func(d *Definition) { d.CatchUp = true })
	classOn := with(mondayAndWednesday(), func(d *Definition) { d.CatchUp = true })
	tens := target("10")

	return []scoreCase{
		{name: "a_miss_can_be_caught_up_next_week", def: on, trk: tens, moments: at("2027-01-18", milesFrom("10", "9"),
			record(Hit, Missed), catchUpIs("1", "11", "2027-01-24"), ask("10", "2027-01-24"), streak(0, 1), missedLast(true), health(OnTrack, ReasonNone))},
		{name: "ten_plus_the_one_short_catches_it_up", def: on, trk: tens, moments: []moment{
			{on: "2027-01-23", entries: milesFrom("10", "9", "11"), want: []check{
				record(Hit, CaughtUp), streak(3, 3), missedLast(false), noCatchUp, health(OnTrack, ReasonDone),
			}},
			// Partway there the need is what is left of it.
			{on: "2027-01-20", entries: milesFrom("10", "9", "4.5"), want: []check{record(Hit, Missed), catchUpIs("1", "6.5", "2027-01-24"), ask("5.5", "2027-01-24")}},
		}},
		{name: "only_the_target_is_a_hit_but_not_a_catch_up", def: on, trk: tens, moments: at("2027-01-25", milesFrom("10", "9", "10"),
			record(Hit, Missed, Hit), streak(1, 1), noCatchUp)},
		{name: "a_caught_up_week_stays_caught_up", def: on, trk: tens, moments: at("2027-02-08", milesFrom("10", "9", "11", "10", "10"),
			record(Hit, CaughtUp, Hit, Hit, Hit), streak(5, 5))},
		{name: "extra_is_used_once_and_not_banked", def: on, trk: tens, moments: at("2027-02-01", milesFrom("10", "9", "15", "6"),
			record(Hit, CaughtUp, Hit, Missed), streak(0, 3), catchUpIs("4", "14", "2027-02-07"))},
		{name: "only_one_window_back", def: on, trk: tens, moments: at("2027-02-01", milesFrom("10", "6", "9", "15"),
			record(Hit, Missed, CaughtUp, Hit), streak(2, 2))},
		{name: "two_misses_then_a_catch_up_stops_the_run", def: on, trk: tens, moments: at("2027-02-01", milesFrom("10", "9", "7", "13"),
			record(Hit, Missed, CaughtUp, Hit), health(OnTrack, ReasonNone))},
		{name: "a_skipped_week_between_ends_the_chance", def: on, trk: tens, skips: weekThreeOff, moments: at("2027-02-01", milesFrom("10", "9", "0", "12"),
			record(Hit, Missed, Skipped, Hit), streak(1, 1))},
		{name: "a_target_raised_between_the_two_weeks", def: on, trk: target("12"), revisions: raised, moments: []moment{
			{on: "2027-01-18", entries: milesFrom("10", "9"), want: []check{catchUpIs("1", "13", "2027-01-24"), running("0", "12")}},
			{on: "2027-01-25", entries: milesFrom("10", "9", "13"), want: []check{record(Hit, CaughtUp, Hit)}},
			{on: "2027-01-25", entries: milesFrom("10", "9", "12.9"), want: []check{record(Hit, Missed, Hit)}},
		}},
		// The switch was off through week 3, the week that would have caught
		// up: it is read on that week's last day.
		{
			name: "the_switch_turned_on_later_reads_from_its_day", def: on, trk: tens,
			revisions: []Revision{{EffectiveOn: day("2027-01-25"), Field: FieldCatchUp, OldBool: false}},
			moments:   at("2027-01-25", milesFrom("10", "9", "11"), record(Hit, Missed, Hit)),
		},
		{
			name: "the switch turned on from the week that catches up", def: on, trk: tens,
			revisions: []Revision{{EffectiveOn: day("2027-01-18"), Field: FieldCatchUp, OldBool: false}},
			moments:   at("2027-01-25", milesFrom("10", "9", "11"), record(Hit, CaughtUp, Hit)),
		},
		{name: "a_cap_is_never_caught_up", def: capOn, trk: target("300"), moments: []moment{
			{on: "2027-02-02", entries: []Entry{add("2027-01-10", "340")}, want: []check{record(Missed), noCatchUp}},
			{on: "2027-03-01", entries: []Entry{add("2027-01-10", "340"), add("2027-02-10", "250")}, want: []check{record(Missed, Hit), noCatchUp}},
		}},
		{name: "a_session_count_is_never_caught_up", def: sessionsOn, trk: target("3"), moments: []moment{
			{on: "2027-01-18", entries: ticksOn("2027-01-04", "2027-01-05", "2027-01-06", "2027-01-11", "2027-01-12"), want: []check{record(Hit, Missed), noCatchUp}},
			{on: "2027-01-25", entries: ticksOn(
				"2027-01-04", "2027-01-05", "2027-01-06", "2027-01-11", "2027-01-12",
				"2027-01-18", "2027-01-19", "2027-01-20", "2027-01-21",
			), want: []check{record(Hit, Missed, Hit), noCatchUp}},
		}},
		{name: "a_fixed_day_habit_is_never_caught_up", def: classOn, trk: target("2"), moments: at("2027-01-25",
			ticksOn("2027-01-04", "2027-01-06", "2027-01-13", "2027-01-18", "2027-01-19", "2027-01-20"),
			record(Hit, Missed, Hit), noCatchUp)},
		// A week cut short by the goal's end cannot make up the one before.
		{
			name: "a cut-down week does not catch up", trk: tens,
			def:     with(on, func(d *Definition) { d.DueOn = day("2027-01-20") }),
			moments: at("2027-01-20", milesFrom("10", "9", "11"), record(Hit, Missed), noCatchUp),
		},
	}
}

// allCases is every named case that is one goal scored on some days, from
// every group.
func allCases() []scoreCase {
	var out []scoreCase
	for _, group := range [][]scoreCase{
		groupA(), groupB(), groupC(), groupD(), groupE(), groupF(), groupG(),
		groupH(), eachOneCases(), groupI(), groupK(), groupL(),
	} {
		out = append(out, group...)
	}
	return out
}

// worse orders the statuses for TestCatchUpNeverLowersAStatus: over and
// behind worst, then push, then none, then on track.
func worse(h Health) int {
	switch h {
	case Over, Behind:
		return 4
	case Push:
		return 3
	case NoHealth:
		return 2
	case OnTrack:
		return 1
	default:
		return 5
	}
}

// TestCatchUpOffMarksNothing scores every case with the switch off: no mark
// is caught up and there is nothing to catch up.
func TestCatchUpOffMarksNothing(t *testing.T) {
	t.Parallel()
	if (Definition{}).CatchUp {
		t.Fatal("the zero definition has the switch on")
	}
	for _, c := range allCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			c.def.CatchUp = false
			for _, m := range c.moments {
				f := Score(c.def, c.trk, c.steps, m.entries, c.revisions, c.skips, day(m.on))
				noCaughtUpMark(t, f)
				noCatchUp(t, f)
			}
		})
	}
}

// TestCatchUpNeverLowersAStatus scores every case with the switch on and
// off: on is never a worse status and never a shorter streak.
func TestCatchUpNeverLowersAStatus(t *testing.T) {
	t.Parallel()
	caughtUp := 0
	for _, c := range allCases() {
		for _, m := range c.moments {
			onDef, offDef := c.def, c.def
			onDef.CatchUp, offDef.CatchUp = true, false
			on := Score(onDef, c.trk, c.steps, m.entries, c.revisions, c.skips, day(m.on))
			off := Score(offDef, c.trk, c.steps, m.entries, c.revisions, c.skips, day(m.on))
			if worse(on.Health) > worse(off.Health) {
				t.Errorf("%s on %s reads %q with catch-up and %q without", c.name, m.on, on.Health, off.Health)
			}
			if on.Streak.Count < off.Streak.Count || on.Streak.Best < off.Streak.Best {
				t.Errorf("%s on %s has a streak of %+v with catch-up and %+v without", c.name, m.on, on.Streak, off.Streak)
			}
			for _, mk := range on.Record {
				if mk.Outcome == CaughtUp {
					caughtUp++
				}
			}
		}
	}
	if caughtUp == 0 {
		t.Error("no case catches anything up, so nothing was compared")
	}
}

// TestCatchUpOnlyForAmounts holds that the switch changes nothing on a goal
// that is not a stand-alone total to reach, counted as a sum, on no fixed
// days.
func TestCatchUpOnlyForAmounts(t *testing.T) {
	t.Parallel()
	compared := 0
	for _, c := range allCases() {
		if FamilyOf(c.def, c.trk, c.steps) == FamilyStandsAlone && canCatchUp(c.def) {
			continue
		}
		for _, m := range c.moments {
			onDef, offDef := c.def, c.def
			onDef.CatchUp, offDef.CatchUp = true, false
			on := Score(onDef, c.trk, c.steps, m.entries, c.revisions, c.skips, day(m.on))
			off := Score(offDef, c.trk, c.steps, m.entries, c.revisions, c.skips, day(m.on))
			if !reflect.DeepEqual(on, off) {
				t.Errorf("%s on %s reads %+v with catch-up and %+v without", c.name, m.on, on, off)
			}
			compared++
		}
	}
	if compared == 0 {
		t.Error("no case was compared")
	}
}
