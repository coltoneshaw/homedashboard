package score

import "testing"

// checklist is a list of steps by a date, counted each one.
func checklist(start, due string) Definition {
	return Definition{Shape: ShapeSteps, Frame: FrameByDate, Rhythm: RhythmEach, StartOn: day(start), DueOn: day(due)}
}

// undatedSteps is n steps with no day, in order, with ids from 1.
func undatedSteps(n int) []Step {
	out := make([]Step, 0, n)
	for i := 1; i <= n; i++ {
		out = append(out, Step{ID: int64(i), Order: i})
	}
	return out
}

// firstDone is the first n steps ticked, a day apart from 2 January 2027.
func firstDone(n int) []Entry {
	out := make([]Entry, 0, n)
	for i := 1; i <= n; i++ {
		out = append(out, stepDone(day("2027-01-01").AddDays(i).String(), int64(i)))
	}
	return out
}

// Group H: steps and each one. The four trips are in TestEachOne.
func TestStepsAndEachOne(t *testing.T) {
	t.Parallel()
	runCases(t, groupH())
}

// planByWeek is two steps in each of the weeks of 4, 11 and 18 January 2027.
func planByWeek() []Step {
	weeks := []string{"2027-01-04", "2027-01-11", "2027-01-18"}
	out := make([]Step, 0, 2*len(weeks))
	for i, wk := range weeks {
		for j := range 2 {
			id := int64(2*i + j + 1)
			out = append(out, Step{ID: id, Order: int(id), WeekOf: day(wk)})
		}
	}
	return out
}

// groupH is group H's cases, but for the four trips.
func groupH() []scoreCase {
	open := Definition{Shape: ShapeSteps, Frame: FrameOpen, Rhythm: RhythmEach, StartOn: day("2027-01-01")}
	withDays := []Step{
		{ID: 1, Order: 1, DueOn: day("2027-02-01")},
		{ID: 2, Order: 2, DueOn: day("2027-02-10")},
		{ID: 3, Order: 3, DueOn: day("2027-03-01")},
	}
	gated := []Step{{ID: 1, Order: 1}, {ID: 2, Order: 2}, {ID: 9, Order: 3, IsGate: true}}
	shuffled := []Step{{ID: 10, Order: 3}, {ID: 11, Order: 1}, {ID: 12, Order: 2}}
	plan := Definition{Shape: ShapeSteps, Frame: FrameOpen, Rhythm: RhythmEach, WeekBound: true, StartOn: day("2027-01-04")}

	cases := []scoreCase{
		// Six undated steps over 90 days: one comes due at the end of 15 and
		// 30 January, 14 February, 1, 16 and 31 March.
		{name: "a_checklist_of_six_by_a_date", def: checklist("2027-01-01", "2027-03-31"), steps: undatedSteps(6), moments: []moment{
			{on: "2027-01-15", want: []check{family(FamilyAddsUp), due("0"), of("6"), health(NoHealth, ReasonNotStarted), askStep(1, "2027-01-15")}},
			{on: "2027-01-16", want: []check{due("1"), short(1000), health(Push, ReasonNone), askStep(1, "2027-01-16")}},
			{on: "2027-01-31", want: []check{due("2"), health(Behind, ReasonNone)}},
			{on: "2027-01-31", entries: firstDone(1), want: []check{due("2"), done("1"), health(Push, ReasonNone), askStep(2, "2027-01-31"), share("1")}},
			{on: "2027-02-15", entries: firstDone(3), want: []check{due("3"), health(OnTrack, ReasonNone), askStep(4, "2027-03-01")}},
			{on: "2027-03-02", entries: firstDone(3), want: []check{due("4"), health(Push, ReasonNone)}},
			{on: "2027-03-17", entries: firstDone(3), want: []check{due("5"), health(Behind, ReasonNone)}},
			{on: "2027-03-31", entries: firstDone(5), want: []check{due("5"), perMilleIs(833), health(OnTrack, ReasonNone), askStep(6, "2027-03-31")}},
			{on: "2027-04-01", entries: firstDone(5), want: []check{due("6"), health(Behind, ReasonOverdue), reached(false)}},
			{on: "2027-04-01", entries: firstDone(6), want: []check{health(OnTrack, ReasonReached), reached(true), noAsk}},
		}},
		{name: "steps_with_their_own_days", def: open, steps: withDays, moments: []moment{
			{on: "2027-02-01", want: []check{family(FamilyAddsUp), due("0"), health(NoHealth, ReasonNotStarted), askStep(1, "2027-02-01")}},
			{on: "2027-02-11", want: []check{due("2"), short(2000), health(Behind, ReasonNone), askStep(1, "2027-02-01")}},
			{on: "2027-02-11", entries: []Entry{stepDone("2027-02-05", 1)}, want: []check{due("2"), done("1"), health(Push, ReasonNone), askStep(2, "2027-02-10")}},
			// Ticked out of order, the next ask is the one due soonest.
			{on: "2027-02-25", entries: []Entry{stepDone("2027-02-05", 1), stepDone("2027-02-20", 3)}, want: []check{due("2"), health(OnTrack, ReasonNone), askStep(2, "2027-02-10")}},
			{on: "2027-06-01", entries: []Entry{stepDone("2027-02-05", 1)}, want: []check{due("3"), health(Behind, ReasonNone)}},
		}},
		// In a list that has due days a step with none never comes due, and
		// ticked it still counts.
		{
			name: "an undated step among dated ones never comes due", def: open,
			steps: append([]Step{{ID: 7, Order: 0}}, withDays...), moments: []moment{
				{on: "2027-06-01", want: []check{due("3"), of("4"), health(Behind, ReasonNone)}},
				{on: "2027-01-10", want: []check{askStep(7, "")}},
				{on: "2027-01-28", want: []check{askStep(1, "2027-02-01")}},
				{on: "2027-02-11", entries: []Entry{stepDone("2027-02-05", 7)}, want: []check{due("2"), done("1"), health(Push, ReasonNone)}},
			},
		},
		// Two steps and a gate by 31 March. Nothing comes due for the gate,
		// and the goal is reached only once the gate is ticked too.
		{name: "a_gate_is_left_out", def: checklist("2027-01-01", "2027-03-31"), steps: gated, moments: []moment{
			{on: "2027-02-20", entries: firstDone(2), want: []check{done("2"), of("2"), due("1"), perMilleIs(1000), health(OnTrack, ReasonNone), reached(false), noAsk}},
			{on: "2027-04-01", entries: firstDone(2), want: []check{due("2"), of("2"), reached(false), health(Behind, ReasonOverdue)}},
			{on: "2027-02-20", entries: append(firstDone(2), stepDone("2027-02-19", 9)), want: []check{done("2"), of("2"), health(OnTrack, ReasonReached), reached(true)}},
			{on: "2027-02-20", entries: []Entry{stepDone("2027-02-19", 9)}, want: []check{done("0"), due("1"), health(Push, ReasonNone), reached(false), askStep(1, "2027-02-20")}},
		}},
		{name: "no_dates_at_all", def: open, steps: shuffled, moments: []moment{
			{on: "2027-02-01", entries: []Entry{stepDone("2027-01-20", 11)}, want: []check{
				family(FamilyNone), health(NoHealth, ReasonNone), done("1"), of("3"), perMilleIs(333),
				askStep(12, ""), noStreak, reached(false), noRunning, lastOn("2027-01-20"),
			}},
			{on: "2027-02-01", want: []check{family(FamilyNone), health(NoHealth, ReasonNone), askStep(11, "")}},
			{on: "2027-02-01", entries: []Entry{stepDone("2027-01-20", 11), stepDone("2027-01-21", 10), stepDone("2027-01-22", 12)}, want: []check{
				health(NoHealth, ReasonNone), reached(true), perMilleIs(1000), noAsk,
			}},
		}},
		// Two steps in one place in the list are in the order they were made.
		{
			name: "of two steps in one place the older is first", def: open,
			steps:   []Step{{ID: 5, Order: 1}, {ID: 4, Order: 1}},
			moments: at("2027-02-01", nil, askStep(4, "")),
		},
		{name: "an empty list is not reached", def: checklist("2027-01-01", "2027-03-31"), moments: []moment{
			{on: "2027-02-01", want: []check{of("0"), due("0"), reached(false), health(NoHealth, ReasonNotStarted), noAsk}},
			{on: "2027-04-01", want: []check{reached(false), health(Behind, ReasonOverdue)}},
		}},
		// A plan bound to weeks stands alone: each week is hit when all its
		// steps are ticked, whenever that was.
		{name: "a_plan_week_by_week", def: plan, steps: planByWeek(), moments: []moment{
			{on: "2027-01-18", entries: planTicks(1, 2, 3), want: []check{
				family(FamilyStandsAlone), health(OnTrack, ReasonNone), record(Hit, Missed), missedLast(true), streak(0, 1),
				running("0", "2"), askStep(5, "2027-01-24"), noCatchUp,
			}},
			{on: "2027-01-25", entries: planTicks(1, 2, 3, 5), want: []check{
				health(Push, ReasonMissedRun), record(Hit, Missed, Missed), noRunning, noAsk, missedLast(false),
			}},
			{on: "2027-01-26", entries: append(planTicks(1, 2, 3, 5), stepDone("2027-01-26", 4)), want: []check{
				health(OnTrack, ReasonNone), record(Hit, Hit, Missed), streak(0, 2), reached(false),
			}},
			{on: "2027-01-20", entries: planTicks(1, 2, 3, 4, 5, 6), want: []check{
				health(OnTrack, ReasonDone), record(Hit, Hit), streak(3, 3), met(true), noAsk, reached(true),
			}},
			{on: "2027-01-03", want: []check{health(NoHealth, ReasonNotStarted), noRunning, noStreak}},
		}},
	}
	return cases
}

// planTicks is the plan's steps ticked, each on the Monday of its week.
func planTicks(ids ...int64) []Entry {
	out := make([]Entry, 0, len(ids))
	for _, id := range ids {
		out = append(out, stepDone(planByWeek()[id-1].WeekOf.String(), id))
	}
	return out
}
