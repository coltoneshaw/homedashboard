package goals

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

func TestStreakLabelIsTheWholePhrase(t *testing.T) {
	t.Parallel()
	repeating := func(p score.Period) score.Definition {
		return score.Definition{Frame: score.FrameRepeating, Period: p}
	}
	for _, tc := range []struct {
		name string
		n    int
		def  score.Definition
		want string
	}{
		{"weeks", 5, repeating(score.PeriodWeek), "5 week streak"},
		{"one week", 1, repeating(score.PeriodWeek), "1 week streak"},
		{"days", 3, repeating(score.PeriodDay), "3 day streak"},
		{"months", 2, repeating(score.PeriodMonth), "2 month streak"},
		{"one year", 1, repeating(score.PeriodYear), "1 year streak"},
		{"not repeating counts weeks", 4, score.Definition{}, "4 week streak"},
		{"none yet", 0, repeating(score.PeriodWeek), "0 week streak"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := streakLabel(tc.n, tc.def); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBesideReadsTheTargetOrTheUnit(t *testing.T) {
	t.Parallel()
	w := wording{unit: "pull-ups"}
	for _, tc := range []struct {
		name        string
		current, of quantity.Quantity
		hasTarget   bool
		headingDown bool
		want        string
	}{
		{"a total with a target", *whole(4), *whole(5), true, false, "of 5 pull-ups"},
		{"a total with no target", *whole(4), 0, false, false, "pull-ups"},
		{"a total of one", *whole(1), *whole(1), true, false, "of 1 pull-up"},
		{"a level heading down", *whole(14), *whole(10), true, true, "heading to 10 pull-ups"},
		{"a level with no target", *whole(14), 0, false, false, "pull-ups"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := w.beside(tc.current, tc.of, tc.hasTarget, tc.headingDown); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// Money's sign goes before each number and never trails the line; cents show
// only when there are some.
func TestMoneyIsWrittenWithItsSignBeforeTheNumber(t *testing.T) {
	t.Parallel()
	w := wording{unit: "$", decimals: 2, isMoney: true}
	cents := quantity.Quantity(186_500)
	for _, tc := range []struct {
		name     string
		template string
		done, of quantity.Quantity
		want     string
	}{
		{"where it stands", "{done} of {of} {unit}", *whole(186), *whole(300), "$186 of $300"},
		{"with cents", "{done} of {of} {unit}", cents, *whole(300), "$186.50 of $300"},
		{"heading down", "{done} {unit}, heading to {of}", *whole(500), *whole(200), "$500, heading to $200"},
		{"what each rhythm holds", "{of} {unit} a {rhythm}", 0, *whole(50), "$50 a week"},
		{"the short form", "{done}/{of}", *whole(186), *whole(300), "$186/$300"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			values := map[string]string{"{done}": w.amount(tc.done), "{of}": w.amount(tc.of), "{rhythm}": "week"}
			nums := map[string]quantity.Quantity{"{done}": tc.done, "{of}": tc.of}
			if got := w.say(tc.template, values, nums); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBesideReadsMoneyWithItsSignBeforeTheTarget(t *testing.T) {
	t.Parallel()
	w := wording{unit: "$", decimals: 2, isMoney: true}
	for _, tc := range []struct {
		name        string
		current, of quantity.Quantity
		hasTarget   bool
		headingDown bool
		want        string
	}{
		{"a total with a target", *whole(186), *whole(300), true, false, "of $300"},
		{"a level heading down", *whole(500), *whole(200), true, true, "heading to $200"},
		{"a total with no target says nothing beside it", *whole(186), 0, false, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := w.beside(tc.current, tc.of, tc.hasTarget, tc.headingDown); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// A money goal's log says each amount to a parent and to nobody else (owner,
// q449); no other goal says one.
func TestAnEntryOfAMoneyGoalSaysItsAmountToAParentOnly(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		kind   string
		label  string
		parent bool
		want   string
	}{
		{"a parent reads a money goal", "money", "$", true, "$62"},
		{"a reader who is not a parent gets none", "money", "$", false, ""},
		{"a goal that is not money has none", "distance", "mi", true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := goalRow{UnitKind: tc.kind, UnitLabel: tc.label, Decimals: 2}
			e := entryRow{ValueMilli: *whole(62), Origin: "hand"}
			got := presentEntry(e, g, entryReader{parent: tc.parent}, false).Amount
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// A whole value shows no decimals and any other shows the unit's, for every
// unit; each side of "X of Y" is written on its own.
func TestAnAmountShowsDecimalsOnlyWhenTheValueHasThem(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		w           wording
		done, of    quantity.Quantity
		want, words string
	}{
		{"whole", wording{unit: "miles", decimals: 2}, *whole(20), *whole(40), "20", "20 of 40 miles"},
		{"fractional", wording{unit: "miles", decimals: 2}, 20_500, *whole(40), "20.5", "20.5 of 40 miles"},
		{"a quarter", wording{unit: "miles", decimals: 2}, 20_250, *whole(40), "20.25", "20.25 of 40 miles"},
		{"a tenth", wording{unit: "miles", decimals: 2}, 20_100, *whole(40), "20.1", "20.1 of 40 miles"},
		{"a hundredth that rounds away", wording{unit: "miles", decimals: 2}, 20_004, *whole(40), "20", "20 of 40 miles"},
		{"both fractional", wording{unit: "miles", decimals: 1}, 20_500, 40_500, "20.5", "20.5 of 40.5 miles"},
		{"zero", wording{unit: "miles", decimals: 2}, 0, *whole(40), "0", "0 of 40 miles"},
		{"one", wording{unit: "miles", decimals: 2}, *whole(1), *whole(40), "1", "1 of 40 miles"},
		{"the unit agrees with one", wording{unit: "miles", decimals: 2}, *whole(40), *whole(1), "40", "40 of 1 mile"},
		{"the unit agrees with one and a half", wording{unit: "miles", decimals: 2}, *whole(40), 1_500, "40", "40 of 1.5 miles"},
		{"one and a half", wording{unit: "miles", decimals: 1}, 1_500, *whole(40), "1.5", "1.5 of 40 miles"},
		{"a large number", wording{unit: "steps", decimals: 0}, *whole(1_234_567), *whole(2_000_000), "1234567", "1234567 of 2000000 steps"},
		{"money whole", wording{unit: "$", decimals: 2, isMoney: true}, *whole(186), *whole(300), "186", "$186 of $300"},
		{"money with cents", wording{unit: "$", decimals: 2, isMoney: true}, 186_500, *whole(300), "186.50", "$186.50 of $300"},
		{"a unit with no decimals", wording{unit: "reps", decimals: 0}, 20_500, *whole(40), "21", "21 of 40 reps"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.w.amount(tc.done); got != tc.want {
				t.Errorf("amount: got %q, want %q", got, tc.want)
			}
			values := map[string]string{"{done}": tc.w.amount(tc.done), "{of}": tc.w.amount(tc.of)}
			nums := map[string]quantity.Quantity{"{done}": tc.done, "{of}": tc.of}
			if got := tc.w.say("{done} of {of} {unit}", values, nums); got != tc.words {
				t.Errorf("words: got %q, want %q", got, tc.words)
			}
		})
	}
}
