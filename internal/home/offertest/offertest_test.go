package offertest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// recorder stands in for testing.T and keeps what the checks said.
type recorder struct {
	t    *testing.T
	said []string
}

func (r *recorder) Helper() {}

func (r *recorder) Context() context.Context { return r.t.Context() }

func (r *recorder) Errorf(format string, args ...any) {
	r.said = append(r.said, fmt.Sprintf(format, args...))
}

type read = func(context.Context, home.GoalAsk) (home.GoalAnswer, error)

func day(n int) dates.Date { return dates.New(2027, 3, n) }

// The ten days asked for start on a Monday, so the halfway point is inside
// the first week.
func tenDays() home.GoalAsk {
	return home.GoalAsk{People: []int64{0}, From: day(1), To: day(10)}
}

// walked is three walks, each a counted day.
func walked() []home.GoalReading {
	facts := make([]home.GoalReading, 0, 3)
	for _, n := range []int{2, 6, 9} {
		facts = append(facts, home.GoalReading{Ref: "day:" + day(n).String(), On: day(n), Value: quantity.Whole(1)})
	}
	return facts
}

// from answers the facts that are in the range and are the people's asked for.
func from(facts []home.GoalReading) read {
	return func(_ context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
		out := home.GoalAnswer{State: home.GoalSourceState{State: home.GoalSourceOK}}
		for i := range facts {
			if facts[i].On.Between(ask.From, ask.To) && slices.Contains(ask.People, facts[i].PersonID) {
				out.Readings = append(out.Readings, facts[i])
			}
		}
		return out, nil
	}
}

// with answers as from does, then lets change alter the answer.
func with(facts []home.GoalReading, change func(ask home.GoalAsk, got *home.GoalAnswer)) read {
	return func(ctx context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
		got, err := from(facts)(ctx, ask)
		change(ask, &got)
		return got, err
	}
}

// walks is a well-formed offer of counted days: "Times the dog was walked".
func walks(r read) home.GoalOffer {
	return home.GoalOffer{
		Output: home.Output{
			Key: "pets.walks", Label: "Times the dog was walked", Kind: home.OutputNumber,
			For: []string{home.GoalForHousehold},
			Fields: []home.GoalField{{
				Key: "pet", Label: "Pet", Kind: home.GoalFieldOne,
				Choices: func(context.Context) ([]home.GoalChoice, error) {
					return []home.GoalChoice{{Value: "biscuit", Label: "Biscuit"}}, nil
				},
			}},
			Reveals: func(context.Context, home.GoalPicked, int64) ([][]string, error) {
				return [][]string{{"pets.pets"}}, nil
			},
			Goal: home.OutputGoalYes,
			Number: home.Number{
				Shape: home.GoalShapeTotal, Counting: home.GoalCountDays,
				Unit: home.GoalUnit{Kind: "count", Label: "times", LabelOne: "time", Step: quantity.Whole(1)},
				Read: r,
			},
		},
		Direction: home.GoalAtLeast, Hand: home.GoalHandBeside,
	}
}

// miles is a well-formed offer of amounts that add up.
func miles(r read) home.GoalOffer {
	o := walks(r)
	o.Key, o.Label, o.Counting = "pets.miles", "Miles walked", home.GoalCountSum
	o.Unit = home.GoalUnit{Kind: "distance", Label: "mi", Decimals: 1, Step: 100}
	return o
}

// weight is a well-formed offer of a level.
func weight(r read) home.GoalOffer {
	o := walks(r)
	o.Key, o.Label = "pets.weight", "What the dog weighs"
	o.Shape, o.Direction, o.Counting, o.Aggregate = home.GoalShapeLevel, "", "", home.GoalLatest
	o.Unit = home.GoalUnit{Kind: "weight", Label: "lb", Decimals: 1, Step: 100}
	return o
}

// amounts is the three walks with a different amount each.
func amounts() []home.GoalReading {
	facts := walked()
	for i := range facts {
		facts[i].Value = quantity.Whole(int64(i + 2))
	}
	return facts
}

// byWeek is the read a module must not write: one reading a week, the sum
// of the days of that week that were asked for.
func byWeek(ctx context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
	got, err := from(amounts())(ctx, ask)
	weeks := map[dates.Date]int{}
	var out []home.GoalReading
	for i := range got.Readings {
		r := &got.Readings[i]
		monday := r.On.Monday()
		at, seen := weeks[monday]
		if !seen {
			at = len(out)
			weeks[monday] = at
			out = append(out, home.GoalReading{Ref: "week:" + monday.String(), On: r.On})
		}
		out[at].Value += r.Value
	}
	got.Readings = out
	return got, err
}

// Each check is broken once by a small fake Read, and a recording stand-in
// for testing.T hears what Contract says of it.
func TestContractRefusesABrokenRead(t *testing.T) {
	t.Parallel()
	boom := errors.New("the kennel is shut")
	cases := []struct {
		name string
		// want is part of what the checks must say; "" when they must say nothing.
		want  string
		ask   func(*home.GoalAsk)
		offer func() home.GoalOffer
	}{
		{name: "counted days", offer: func() home.GoalOffer { return walks(from(walked())) }},
		{name: "amounts that add up", offer: func() home.GoalOffer { return miles(from(amounts())) }},
		{name: "a level", offer: func() home.GoalOffer { return weight(from(amounts())) }},
		{name: "a level with a limit on how far back", offer: func() home.GoalOffer {
			o := weight(from(amounts()))
			o.Since = func(context.Context, home.GoalPicked) (dates.Date, error) { return day(10), nil }
			return o
		}},
		{name: "each person's own", ask: func(ask *home.GoalAsk) { ask.People = []int64{4, 7} }, offer: func() home.GoalOffer {
			facts := walked()
			facts[0].PersonID, facts[1].PersonID, facts[2].PersonID = 4, 7, 4
			// Somebody else's, which nobody asked for and the read leaves out.
			facts = append(facts, home.GoalReading{Ref: "other", On: day(3), Value: quantity.Whole(1), PersonID: 9})
			return walks(from(facts))
		}},

		{name: "an offer that is not well formed", want: "not well formed", offer: func() home.GoalOffer {
			o := walks(from(walked()))
			o.Hand = ""
			return o
		}},
		{name: "one day asked for", want: "at least two days", ask: func(ask *home.GoalAsk) { ask.To = ask.From }, offer: func() home.GoalOffer {
			return walks(from(walked()))
		}},
		{name: "one reading", want: "need at least two", offer: func() home.GoalOffer { return walks(from(walked()[:1])) }},
		{name: "a read that fails", want: "the kennel is shut", offer: func() home.GoalOffer {
			return walks(func(context.Context, home.GoalAsk) (home.GoalAnswer, error) { return home.GoalAnswer{}, boom })
		}},

		// Check 2.
		{name: "a ref that changes between reads", want: "two reads of 2027-03-01 to 2027-03-10 are not equal", offer: func() home.GoalOffer {
			reads := 0
			return walks(with(walked(), func(_ home.GoalAsk, got *home.GoalAnswer) {
				reads++
				for i := range got.Readings {
					got.Readings[i].Ref += fmt.Sprintf("#%d", reads)
				}
			}))
		}},
		{name: "a value that changes between reads", want: "has two values", offer: func() home.GoalOffer {
			reads := 0
			return miles(with(amounts(), func(_ home.GoalAsk, got *home.GoalAnswer) {
				reads++
				if reads == 2 {
					got.Readings[0].Value++
				}
			}))
		}},
		// Check 3.
		{name: "a weekly sum", want: "are not together the read of the whole", offer: func() home.GoalOffer { return miles(byWeek) }},
		{name: "a fact left out of a shorter read", want: "are not together the read of the whole: one has the ref day:2027-03-02", offer: func() home.GoalOffer {
			return walks(with(walked(), func(ask home.GoalAsk, got *home.GoalAnswer) {
				if ask.To != day(10) || ask.From != day(1) {
					got.Readings = nil
				}
			}))
		}},
		// Check 4.
		{name: "a day outside the range", want: `"late" is on 2027-03-11, outside 2027-03-01 to 2027-03-10`, offer: func() home.GoalOffer {
			return walks(with(walked(), func(ask home.GoalAsk, got *home.GoalAnswer) {
				if ask.To == day(10) {
					got.Readings = append(got.Readings, home.GoalReading{Ref: "late", On: day(11), Value: quantity.Whole(1)})
				}
			}))
		}},
		{name: "a person who was not asked for", want: "for person 7, who was not asked for", offer: func() home.GoalOffer {
			return walks(with(walked(), func(_ home.GoalAsk, got *home.GoalAnswer) {
				for i := range got.Readings {
					got.Readings[i].PersonID = 7
				}
			}))
		}},
		// Check 5.
		{name: "a duplicate ref", want: `the ref "walk" is in one answer twice`, offer: func() home.GoalOffer {
			facts := walked()
			facts[0].Ref, facts[1].Ref = "walk", "walk"
			return walks(from(facts))
		}},
		{name: "a reading with no ref", want: "a reading on 2027-03-02 has no ref", offer: func() home.GoalOffer {
			facts := walked()
			facts[0].Ref = ""
			return walks(from(facts))
		}},
		{name: "a ref that is too long", want: "longer than 120 characters", offer: func() home.GoalOffer {
			facts := walked()
			facts[0].Ref = strings.Repeat("r", home.GoalRefMax+1)
			return walks(from(facts))
		}},
		// Check 6.
		{name: "two level readings on one day", want: "a level has two readings on 2027-03-06", offer: func() home.GoalOffer {
			facts := append(amounts(), home.GoalReading{Ref: "evening", On: day(6), Value: quantity.Whole(9)})
			return weight(from(facts))
		}},
		// Check 7.
		{name: "a counted day worth two", want: "counts a day and its value is not exactly one", offer: func() home.GoalOffer {
			return walks(from(amounts()))
		}},
		// Check 8.
		{name: "a limit after the range", want: "Since is 2027-03-11, after the last day asked for", offer: func() home.GoalOffer {
			o := walks(from(walked()))
			o.Since = func(context.Context, home.GoalPicked) (dates.Date, error) { return day(11), nil }
			return o
		}},
		{name: "a limit that cannot be read", want: "Since: the kennel is shut", offer: func() home.GoalOffer {
			o := walks(from(walked()))
			o.Since = func(context.Context, home.GoalPicked) (dates.Date, error) { return dates.Date{}, boom }
			return o
		}},
		// Check 9.
		{name: "a state that is no word", want: `the state "fine" is not ok, partial or missing`, offer: func() home.GoalOffer {
			return walks(with(walked(), func(_ home.GoalAsk, got *home.GoalAnswer) { got.State.State = "fine" }))
		}},
		{name: "ok with something to say", want: "the state is ok and still has a detail", offer: func() home.GoalOffer {
			return walks(with(walked(), func(_ home.GoalAsk, got *home.GoalAnswer) { got.State.Detail = "1 of 2 pets has gone." }))
		}},
		// Check 10.
		{name: "too many readings", want: "answered 5001 readings, more than 5000", offer: func() home.GoalOffer {
			facts := make([]home.GoalReading, 0, home.GoalAnswerMax+1)
			for i := range home.GoalAnswerMax + 1 {
				facts = append(facts, home.GoalReading{Ref: fmt.Sprintf("lap:%d", i), On: day(2), Value: quantity.Whole(1)})
			}
			return miles(from(facts))
		}},
		// Check 11.
		{name: "choices that cannot be listed", want: `the choices of the field "pet": the kennel is shut`, offer: func() home.GoalOffer {
			o := walks(from(walked()))
			o.Fields[0].Choices = func(context.Context) ([]home.GoalChoice, error) { return nil, boom }
			return o
		}},
		{name: "a choice with no label", want: `a choice of the field "pet" has no value or no label`, offer: func() home.GoalOffer {
			o := walks(from(walked()))
			o.Fields[0].Choices = func(context.Context) ([]home.GoalChoice, error) {
				return []home.GoalChoice{{Value: "biscuit"}}, nil
			}
			return o
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			ask := tenDays()
			if c.ask != nil {
				c.ask(&ask)
			}
			heard := &recorder{t: t}
			contract(heard, c.offer(), ask)
			said := strings.Join(heard.said, "\n")
			switch {
			case c.want == "" && said != "":
				t.Errorf("a good offer was refused:\n%s", said)
			case c.want != "" && !strings.Contains(said, c.want):
				t.Errorf("want %q, the checks said:\n%s", c.want, said)
			}
		})
	}
}

// The exported form is the same checks against the real testing.T.
func TestContractPassesAGoodOffer(t *testing.T) {
	t.Parallel()
	Contract(t, walks(from(walked())), tenDays())
}
