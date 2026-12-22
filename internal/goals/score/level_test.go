package score

import "testing"

// fund is group G's goal: a level read by its latest reading, through 2027,
// paced by the month.
func fund() Definition {
	return Definition{
		Shape: ShapeLevel, Aggregate: Latest, Step: q("1"),
		Frame: FrameByDate, Rhythm: RhythmMonth,
		StartOn: day("2027-01-01"), DueOn: day("2027-12-31"),
	}
}

// Group G: levels. A fund from 1,000 to 2,200: distance 1,200, share 100.
func TestLevels(t *testing.T) {
	t.Parallel()
	runCases(t, groupG())
	runCases(t, levelEdges())
}

// best is a lift read by its best, open ended, from Monday 4 January 2027.
func best() Definition {
	return Definition{
		Shape: ShapeLevel, Aggregate: Best, Step: q("0.5"),
		Frame: FrameOpen, Rhythm: RhythmWhole, StartOn: day("2027-01-04"),
	}
}

// lifts is three readings of the best lift, one in each of three weeks.
func lifts() []Entry {
	return []Entry{add("2027-01-05", "80"), add("2027-01-12", "82.5"), add("2027-01-19", "75")}
}

// groupG is group G's cases.
func groupG() []scoreCase {
	up := Track{HasTarget: true, Start: q("1000"), Target: q("2200")}
	down := Track{HasTarget: true, Start: q("2200"), Target: q("1000")}
	floored := up
	floored.HasFloor, floored.Floor = true, q("900")
	long := fund()
	long.DueOn = day("2028-06-30")

	cases := []scoreCase{
		{name: "a_fund_on_pace", trk: up, moments: at("2027-03-01", []Entry{add("2027-02-20", "1200")},
			family(FamilyAddsUp), current("1200"), done("200"), of("1200"), due("200"), share("100"), health(OnTrack, ReasonNone), perMilleIs(166))},
		{name: "a_fund_one_share_short", trk: up, moments: at("2027-04-01", []Entry{add("2027-02-20", "1200")},
			due("300"), short(1000), health(Push, ReasonNone))},
		{name: "a_fund_two_shares_short", trk: up, moments: at("2027-05-01", []Entry{add("2027-02-20", "1200")},
			due("400"), short(2000), health(Behind, ReasonNone))},
		// 1,000 left over 9 months is 111.111, up to the step.
		{name: "a_debt_the_same_distance_short_reads_the_same", trk: down, moments: at("2027-04-01", []Entry{add("2027-02-20", "2000")},
			current("2000"), done("200"), due("300"), health(Push, ReasonNone), running("0", "112"), ask("112", "2027-04-30"))},
		{name: "below_the_floor_outranks_pace", trk: floored, moments: at("2027-01-15", []Entry{add("2027-01-10", "800")},
			health(Behind, ReasonBelowFloor), done("0"))},
		{name: "the_wrong_way_past_the_start", trk: up, moments: at("2027-01-15", []Entry{add("2027-01-10", "950")},
			done("0"), perMilleIs(0), health(Behind, ReasonWrongWay), current("950"))},
		// Distance 1,800 over 18 months; 1,200 covered is 666 per mille.
		{name: "new_year_does_not_touch_a_level", def: long, trk: Track{HasTarget: true, Start: q("1000"), Target: q("2800")}, moments: []moment{
			{on: "2027-12-31", entries: []Entry{add("2027-11-20", "2200")}, want: []check{perMilleIs(666), due("1100"), health(OnTrack, ReasonNone)}},
			{on: "2028-01-01", entries: []Entry{add("2027-11-20", "2200")}, want: []check{perMilleIs(666), due("1200"), health(OnTrack, ReasonNone)}},
		}},
		{name: "the_latest_reading_is_the_newest_by_date", trk: up, moments: at("2027-03-01",
			[]Entry{add("2027-02-20", "1200"), add("2027-02-10", "1300")}, current("1200"), done("200"), lastOn("2027-02-20"))},
		{
			name: "a_best_level_with_no_end_has_no_status_and_no_ask", def: best(), trk: Track{HasTarget: true, Start: q("65"), Target: q("100")},
			moments: at("2027-01-20", lifts(),
				family(FamilyNone), current("82.5"), done("17.5"), of("35"), perMilleIs(500), health(NoHealth, ReasonNone), noAsk, noRunning, reached(false),
				streak(3, 3), record(Hit, Hit), missedLast(false), noCatchUp),
		},
	}
	for i := range cases {
		if cases[i].def == (Definition{}) {
			cases[i].def = fund()
		}
	}
	return cases
}

// levelEdges is what group G's named cases do not reach.
func levelEdges() []scoreCase {
	up := Track{HasTarget: true, Start: q("1000"), Target: q("2200")}
	down := Track{HasTarget: true, Start: q("2200"), Target: q("1000")}
	best := best()
	return []scoreCase{
		{
			name: "of two readings on one day the last handed in counts", def: fund(), trk: up,
			moments: at("2027-03-01", []Entry{add("2027-02-20", "1200"), add("2027-02-20", "1250")}, current("1250")),
		},
		{name: "with no reading it stands at its start", def: fund(), trk: up, moments: []moment{
			{on: "2027-01-20", want: []check{current("1000"), done("0"), health(NoHealth, ReasonNotStarted)}},
			{on: "2027-02-01", want: []check{due("100"), health(Push, ReasonNone)}},
		}},
		{
			name: "a debt above its floor line is below its floor", def: fund(),
			trk:     Track{HasTarget: true, Start: q("2200"), Target: q("1000"), HasFloor: true, Floor: q("2500")},
			moments: at("2027-01-15", []Entry{add("2027-01-10", "2600")}, health(Behind, ReasonBelowFloor)),
		},
		{
			name: "a debt that grew went the wrong way", def: fund(), trk: down,
			moments: at("2027-01-15", []Entry{add("2027-01-10", "2300")}, health(Behind, ReasonWrongWay), done("0")),
		},
		{name: "past the target is the whole distance and no more", def: fund(), trk: up, moments: []moment{
			{on: "2027-06-01", entries: []Entry{add("2027-05-20", "2500")}, want: []check{done("1200"), perMilleIs(1000), health(OnTrack, ReasonReached), reached(true)}},
			// A reading after the end date is still where the level stands.
			{on: "2028-02-01", entries: []Entry{add("2027-05-20", "1500"), add("2028-01-20", "2200")}, want: []check{current("2200"), health(OnTrack, ReasonReached)}},
			{on: "2028-02-01", entries: []Entry{add("2027-05-20", "1500")}, want: []check{due("1200"), health(Behind, ReasonOverdue)}},
		}},
		// The month's ask is what it must hold from where it stood when the
		// month began: 1,000 left over ten months.
		{
			name: "the running month reads from where it began", def: fund(), trk: up,
			moments: at("2027-03-20", []Entry{add("2027-02-20", "1200"), add("2027-03-10", "1260")},
				running("60", "100"), ask("40", "2027-03-31"), met(false)),
		},
		{
			name: "the best of a debt is its lowest reading", def: with(fund(), func(d *Definition) { d.Aggregate = Best }), trk: down,
			moments: at("2027-03-01", []Entry{add("2027-01-10", "2100"), add("2027-02-10", "1900"), add("2027-02-20", "2000")}, current("1900"), done("300")),
		},
		{
			name: "the best reading may be under the start", def: best, trk: Track{HasTarget: true, Start: q("65"), Target: q("100")},
			moments: at("2027-01-20", []Entry{add("2027-01-05", "60"), add("2027-01-06", "62")}, current("62"), done("0"), perMilleIs(0)),
		},
		{
			name: "an open level that got there", def: best, trk: Track{HasTarget: true, Start: q("65"), Target: q("100")},
			moments: at("2027-01-20", []Entry{add("2027-01-05", "100")}, reached(true), health(NoHealth, ReasonNone)),
		},
		{
			name: "a level with no target is only where it stands", def: best, trk: Track{Start: q("65")},
			moments: at("2027-01-20", lifts(), family(FamilyNone), current("82.5"), done("0"), of("0"), perMilleIs(0), reached(false)),
		},
	}
}
