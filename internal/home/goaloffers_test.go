package home_test

import (
	"context"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// walks is a well-formed offer: "Times the dog was walked", counted by day.
func walks() home.GoalOffer {
	return home.GoalOffer{
		Output: home.Output{
			Key: "pets.walks", Label: "Times the dog was walked", Blurb: "A walk a day counts once.",
			Kind: home.OutputNumber,
			For:  []string{home.GoalForHousehold, home.GoalForPeople},
			Fields: []home.GoalField{
				{Key: "pet", Label: "Pet", Kind: home.GoalFieldOne, Required: true, Choices: noChoices},
				{Key: "long", Label: "Long walks only", Kind: home.GoalFieldSwitch},
			},
			Reveals: petsThing,
			Goal:    home.OutputGoalYes,
			Number: home.Number{
				Shape: home.GoalShapeTotal, Counting: home.GoalCountDays,
				Unit: home.GoalUnit{Kind: "count", Label: "times", LabelOne: "time", Step: quantity.Whole(1)},
				Read: func(context.Context, home.GoalAsk) (home.GoalAnswer, error) {
					return home.GoalAnswer{State: home.GoalSourceState{State: home.GoalSourceOK}}, nil
				},
			},
		},
		Direction: home.GoalAtLeast,
		Hand:      home.GoalHandBeside,
		Match:     home.GoalMatch{Percent: 20},
	}
}

func petsThing(context.Context, home.GoalPicked, int64) ([][]string, error) {
	return [][]string{{"pets.pets"}}, nil
}

func noChoices(context.Context) ([]home.GoalChoice, error) { return nil, nil }

// A good offer passes, and each rule of the seam is broken once and refused
// with its sentence.
func TestValidGoalOffer(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		change func(*home.GoalOffer)
		// want is the whole error; "" for an offer that passes.
		want string
	}{
		{name: "a good offer", change: func(*home.GoalOffer) {}},
		{name: "a good offer with its module", change: func(o *home.GoalOffer) { o.Module = "pets" }},
		{name: "an amount that may be caught up", change: func(o *home.GoalOffer) {
			o.Counting, o.CatchUp = home.GoalCountSum, true
		}},
		{name: "a cap the module alone keeps", change: func(o *home.GoalOffer) {
			o.Direction, o.Counting = home.GoalAtMost, home.GoalCountSum
			o.Hand, o.Match = home.GoalHandNone, home.GoalMatch{}
			o.Unit = home.GoalUnit{Kind: "money", Label: "$", Decimals: 2, Step: 10}
			o.ParentsOnly, o.Goal = true, home.OutputGoalLocked
		}},
		{name: "a goal only parents see", change: func(o *home.GoalOffer) { o.Goal = home.OutputGoalLocked }},
		{name: "a number only parents read", change: func(o *home.GoalOffer) { o.ParentsOnly = true }},
		{name: "a level", change: func(o *home.GoalOffer) {
			o.Shape, o.Direction, o.Counting, o.Aggregate = home.GoalShapeLevel, "", "", home.GoalBest
		}},
		{name: "a total that leaves its words to the shape", change: func(o *home.GoalOffer) {
			o.Direction, o.Counting = "", ""
		}},
		{name: "a number that only exists month by month", change: func(o *home.GoalOffer) {
			o.Frames = []string{home.GoalFrameByDate, home.GoalFrameYear, home.GoalFrameRepeating, home.GoalFrameOpen}
			o.Periods = []string{home.GoalPeriodMonth, home.GoalPeriodYear}
			o.Rhythms = []string{home.GoalRhythmMonth, home.GoalRhythmQuarter, home.GoalRhythmYear, home.GoalRhythmWhole}
		}},

		{
			name: "a key with no module", change: func(o *home.GoalOffer) { o.Key = "walks" },
			want: `home: output "walks": the key must read "<module id>.<name>" in lower-case words`,
		},
		{
			name: "a key in capitals", change: func(o *home.GoalOffer) { o.Key = "pets.Walks" },
			want: `home: output "pets.Walks": the key must read "<module id>.<name>" in lower-case words`,
		},
		{
			name: "an output of goals that makes a goal (yes)", change: func(o *home.GoalOffer) { o.Key, o.Module, o.Goal = "goals.done", "goals", home.OutputGoalYes },
			want: `home: output "goals.done": an output of goals may not make a goal: its Goal must be no`,
		},
		{
			name: "an output of goals that makes a goal (locked)", change: func(o *home.GoalOffer) { o.Key, o.Module, o.Goal = "goals.done", "goals", home.OutputGoalLocked },
			want: `home: output "goals.done": an output of goals may not make a goal: its Goal must be no`,
		},
		{
			name: "a key of three parts", change: func(o *home.GoalOffer) { o.Key = "pets.dog.walks" },
			want: `home: output "pets.dog.walks": the key must read "<module id>.<name>" in lower-case words`,
		},
		{
			name: "another module's key", change: func(o *home.GoalOffer) { o.Module = "chores" },
			want: `home: output "pets.walks": the key must start with its module's id, "chores"`,
		},
		{
			name: "a shape Goals does not take", change: func(o *home.GoalOffer) { o.Shape = "steps" },
			want: `home: output "pets.walks": the shape "steps" is not total or level`,
		},
		{
			name: "no shape", change: func(o *home.GoalOffer) { o.Shape = "" },
			want: `home: output "pets.walks": the shape "" is not total or level`,
		},
		{
			name: "a direction that is no word", change: func(o *home.GoalOffer) { o.Direction = "up" },
			want: `home: goal offer "pets.walks": the direction "up" is not at_least or at_most`,
		},
		{
			name: "a counting that is no word", change: func(o *home.GoalOffer) { o.Counting = "weeks" },
			want: `home: output "pets.walks": the counting "weeks" is not sum or days`,
		},
		{
			name: "an aggregate on a total", change: func(o *home.GoalOffer) { o.Aggregate = home.GoalLatest },
			want: `home: output "pets.walks": an aggregate is for a level, not a total`,
		},
		{name: "a direction on a level", change: func(o *home.GoalOffer) {
			o.Shape, o.Counting, o.Aggregate = home.GoalShapeLevel, "", home.GoalLatest
		}, want: `home: goal offer "pets.walks": a direction is for a total, not a level`},
		{name: "a counting on a level", change: func(o *home.GoalOffer) {
			o.Shape, o.Direction, o.Aggregate = home.GoalShapeLevel, "", home.GoalLatest
		}, want: `home: output "pets.walks": a counting is for a total, not a level`},
		{name: "an aggregate that is no word", change: func(o *home.GoalOffer) {
			o.Shape, o.Direction, o.Counting, o.Aggregate = home.GoalShapeLevel, "", "", "mean"
		}, want: `home: output "pets.walks": the aggregate "mean" is not latest or best`},
		{
			name: "a unit kind that is not one", change: func(o *home.GoalOffer) { o.Unit.Kind = "treats" },
			want: `home: output "pets.walks": the unit kind "treats" is not one of count, distance, weight, duration, money, percent`,
		},
		{
			name: "a count with no word for one", change: func(o *home.GoalOffer) { o.Unit.LabelOne = "" },
			want: `home: output "pets.walks": a count needs the word for one, as in job and jobs`,
		},
		{
			name: "a step of nothing", change: func(o *home.GoalOffer) { o.Unit.Step = 0 },
			want: `home: output "pets.walks": the unit's step must be more than nothing`,
		},
		{name: "money to one decimal", change: func(o *home.GoalOffer) {
			o.Unit = home.GoalUnit{Kind: "money", Label: "$", Decimals: 1, Step: 100}
		}, want: `home: output "pets.walks": money has no decimals or two`},
		{
			name: "a frame that is no word", change: func(o *home.GoalOffer) { o.Frames = []string{home.GoalFrameOpen, "season"} },
			want: `home: goal offer "pets.walks": the frame "season" is not a known one`,
		},
		{
			name: "a period that is no word", change: func(o *home.GoalOffer) { o.Periods = []string{"quarter"} },
			want: `home: goal offer "pets.walks": the period "quarter" is not a known one`,
		},
		{
			name: "a rhythm that is no word", change: func(o *home.GoalOffer) { o.Rhythms = []string{"fortnight"} },
			want: `home: goal offer "pets.walks": the rhythm "fortnight" is not a known one`,
		},
		{
			name: "nobody's numbers", change: func(o *home.GoalOffer) { o.For = nil },
			want: `home: output "pets.walks": it must say whose numbers it has`,
		},
		{
			name: "somebody unknown's numbers", change: func(o *home.GoalOffer) { o.For = []string{"pets"} },
			want: `home: output "pets.walks": the word for whose it is "pets" is not a known one`,
		},
		{
			name: "a kind that is not a number", change: func(o *home.GoalOffer) { o.Kind = "list" },
			want: `home: output "pets.walks": the kind "list" is not number`,
		},
		{
			name: "nothing it reveals", change: func(o *home.GoalOffer) { o.Reveals = nil },
			want: `home: output "pets.walks": it has no Reveals`,
		},
		{
			name: "no word for goals", change: func(o *home.GoalOffer) { o.Goal = "" },
			want: `home: output "pets.walks": the goal "" is not no, yes or locked`,
		},
		{
			name: "a goal word that is no word", change: func(o *home.GoalOffer) { o.Goal = "parents" },
			want: `home: output "pets.walks": the goal "parents" is not no, yes or locked`,
		},
		{
			name: "an offer no goal can be made from", change: func(o *home.GoalOffer) { o.Goal = home.OutputGoalNo },
			want: `home: goal offer "pets.walks": an offer's output must say a goal can be made from it`,
		},
		{
			name: "money anyone may read", change: func(o *home.GoalOffer) {
				o.Unit = home.GoalUnit{Kind: "money", Label: "$", Decimals: 2, Step: 10}
				o.Goal = home.OutputGoalLocked
			},
			want: `home: output "pets.walks": an amount of money must be for parents only`,
		},
		{
			name: "money in a goal anyone may see", change: func(o *home.GoalOffer) {
				o.Unit = home.GoalUnit{Kind: "money", Label: "$", Decimals: 2, Step: 10}
				o.ParentsOnly = true
			},
			want: `home: output "pets.walks": an amount of money must lock a goal made from it to parents`,
		},
		{
			name: "nothing to read it with", change: func(o *home.GoalOffer) { o.Read = nil },
			want: `home: goal offer "pets.walks": it has no Read`,
		},
		{
			name: "catch-up on counted days", change: func(o *home.GoalOffer) { o.CatchUp = true },
			want: `home: goal offer "pets.walks": catch-up needs a total that counts a sum`,
		},
		{name: "catch-up on a level", change: func(o *home.GoalOffer) {
			o.Shape, o.Direction, o.Counting, o.Aggregate = home.GoalShapeLevel, "", "", home.GoalLatest
			o.CatchUp = true
		}, want: `home: goal offer "pets.walks": catch-up needs a total that counts a sum`},
		{
			name: "no word for hand entries", change: func(o *home.GoalOffer) { o.Hand, o.Match = "", home.GoalMatch{} },
			want: `home: goal offer "pets.walks": the hand mode "" is not none or beside`,
		},
		{
			name: "a match with no hand entries", change: func(o *home.GoalOffer) { o.Hand = home.GoalHandNone },
			want: `home: goal offer "pets.walks": a match is only for hand entries beside the module's`,
		},
		{
			name: "a field with no key", change: func(o *home.GoalOffer) { o.Fields[1].Key = "" },
			want: `home: output "pets.walks": a field has no key`,
		},
		{
			name: "a field listed twice", change: func(o *home.GoalOffer) { o.Fields[1].Key = "pet" },
			want: `home: output "pets.walks": the field "pet" is listed twice`,
		},
		{
			name: "a field of no kind", change: func(o *home.GoalOffer) { o.Fields[0].Kind = "text" },
			want: `home: output "pets.walks": the field "pet" has the kind "text", which is not one, many or switch`,
		},
		{name: "a list with nothing to pick from", change: func(o *home.GoalOffer) {
			o.Fields[0].Kind, o.Fields[0].Choices = home.GoalFieldMany, nil
		}, want: `home: output "pets.walks": the field "pet" has no Choices`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			offer := walks()
			c.change(&offer)
			err := home.ValidGoalOffer(offer)
			switch {
			case c.want == "" && err != nil:
				t.Errorf("a good offer was refused: %v", err)
			case c.want != "" && (err == nil || err.Error() != c.want):
				t.Errorf("got %v, want %s", err, c.want)
			}
		})
	}

	t.Run("a list", func(t *testing.T) {
		t.Parallel()
		offer := func(key, module string, integrations ...string) home.Output {
			o := walks().Output
			o.Key, o.Module, o.Integrations = key, module, integrations
			return o
		}
		integrations := []home.Integration{
			{Key: "kennel", Module: "pets"},
			{Key: "bank", Module: "money"},
			{Key: "clinic", Module: "pets"},
		}
		lists := []struct {
			name   string
			offers []home.Output
			want   string
		}{
			{name: "nothing given"},
			{name: "two modules, one with its own integration", offers: []home.Output{
				offer("pets.walks", "pets", "kennel"), offer("pets.miles", "pets"), offer("money.balance", "money", "bank"),
			}},
			{name: "an output that may come from either of two", offers: []home.Output{
				offer("pets.walks", "pets", "kennel", "clinic"),
			}},
			{name: "an offer that is not well formed", offers: []home.Output{
				offer("pets.walks", "pets"), offer("Pets", "pets"),
			}, want: `home: output "Pets": the key must read "<module id>.<name>" in lower-case words`},
			{name: "a key listed twice", offers: []home.Output{
				offer("pets.walks", "pets"), offer("pets.walks", "pets"),
			}, want: `home: output "pets.walks": the key is listed twice`},
			{name: "a key that starts with another module's id", offers: []home.Output{
				offer("money.walks", "pets"),
			}, want: `home: output "money.walks": the key must start with its module's id, "pets"`},
			{name: "an offer no module was given", offers: []home.Output{
				offer("pets.walks", ""),
			}, want: `home: output "pets.walks": the key must start with its module's id, ""`},
			{name: "an integration another module declared", offers: []home.Output{
				offer("pets.walks", "pets", "kennel", "bank"),
			}, want: `home: output "pets.walks": the integration "bank" is not one its module declares`},
			{name: "an integration nobody declared", offers: []home.Output{
				offer("pets.walks", "pets", "vet"),
			}, want: `home: output "pets.walks": the integration "vet" is not one its module declares`},
		}
		for _, c := range lists {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				err := home.ValidOutputs(c.offers, integrations)
				switch {
				case c.want == "" && err != nil:
					t.Errorf("a good list was refused: %v", err)
				case c.want != "" && (err == nil || err.Error() != c.want):
					t.Errorf("got %v, want %s", err, c.want)
				}
			})
		}
	})
}

// A switched-off module's offers are left out, and come back with it.
func TestLiveGoalOffers(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	// With nothing offered there is nothing to ask the store: these have no
	// store, and a query would not come back.
	for name, d := range map[string]home.Deps{
		"no sources": {},
		"no offers":  {Src: &home.Sources{}},
	} {
		if live, err := home.LiveGoalOffers(ctx, d); err != nil || live != nil {
			t.Errorf("%s: %v, %v", name, live, err)
		}
	}

	db := storetest.Open(t)
	walked, saved := walks(), walks()
	walked.Key, walked.Module = "chores.walks", "chores"
	saved.Key, saved.Module = "money.saved", "money"
	src := &home.Sources{GoalOffers: []home.GoalOffer{walked, saved}}
	d := home.Deps{DB: db, Src: src}
	keys := func() []string {
		t.Helper()
		live, err := home.LiveGoalOffers(ctx, d)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, 0, len(live))
		for i := range live {
			out = append(out, live[i].Key)
		}
		return out
	}
	flip := func(module string, on bool) {
		t.Helper()
		if err := db.ModuleSwitch(ctx, module, on); err != nil {
			t.Fatal(err)
		}
	}

	if got := keys(); !slices.Equal(got, []string{"chores.walks", "money.saved"}) {
		t.Errorf("with nothing switched: %v", got)
	}
	flip("chores", false)
	if got := keys(); !slices.Equal(got, []string{"money.saved"}) {
		t.Errorf("with chores off: %v", got)
	}
	flip("chores", true)
	if got := keys(); !slices.Equal(got, []string{"chores.walks", "money.saved"}) {
		t.Errorf("with chores back on: %v", got)
	}

	// What it answers is the caller's: changing it changes no module's offer.
	live, err := home.LiveGoalOffers(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	live[0].Label = "Changed"
	if src.GoalOffers[0].Label != "Times the dog was walked" {
		t.Error("the answer is the sources' own list")
	}
}
