package types

import (
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/goals/score"
)

// TestPace holds what the form offers for keeping pace (step 1 throughout).
func TestPace(t *testing.T) {
	t.Parallel()
	t.Run("pace", func(t *testing.T) {
		t.Parallel()
		count, habit, checklist := Generic(score.ShapeTotal), clone(habitType), Generic(score.ShapeSteps)
		monthly := clone(countType)
		monthly.SuggestRhythm = score.RhythmMonth
		byDate := func(target, from, to string) Stated {
			return Stated{Frame: score.FrameByDate, StartOn: day(from), DueOn: day(to), Target: q(target)}
		}
		repeating := func(target string, p score.Period) Stated {
			return Stated{Frame: score.FrameRepeating, Period: p, StartOn: day("2027-01-01"), Target: q(target)}
		}
		const (
			each, daily, week, month = score.RhythmEach, score.RhythmDay, score.RhythmWeek, score.RhythmMonth
			quarter, year, whole     = score.RhythmQuarter, score.RhythmYear, score.RhythmWhole
		)
		cases := []struct {
			name      string
			typ       Type
			stated    Stated
			suggested score.Rhythm
			asks      bool
			options   []score.Rhythm // nil: not checked
			shareOf   score.Rhythm   // the option whose share is checked; "" for none
			share     string
		}{
			{"20 in ten days", count, byDate("20", "2027-01-04", "2027-01-13"), daily, false, []score.Rhythm{daily}, daily, "2"},
			{"10 in five weeks", count, byDate("10", "2027-01-04", "2027-02-07"), week, true, []score.Rhythm{week, month, whole}, week, "2"},
			{"100 in five months", count, byDate("100", "2026-11-01", "2027-03-31"), month, true, []score.Rhythm{week, month, whole}, month, "20"},
			{"48 in four years", count, byDate("48", "2027-01-01", "2030-12-31"), year, true, []score.Rhythm{week, month, quarter, year, whole}, year, "12"},
			{"3 a week", habit, repeating("3", score.PeriodWeek), week, false, []score.Rhythm{week}, week, "3"},
			{"12 a year", count, repeating("12", score.PeriodYear), month, true, []score.Rhythm{week, month, quarter, year}, month, "1"},
			{"4 a year", count, repeating("4", score.PeriodYear), quarter, true, []score.Rhythm{week, month, quarter, year}, quarter, "1"},
			{"2 a year", count, repeating("2", score.PeriodYear), each, true, []score.Rhythm{week, month, quarter, year, each}, "", ""},
			{"4 items in five months", count, byDate("4", "2026-11-01", "2027-03-31"), each, true, []score.Rhythm{week, month, each, whole}, month, "0.8"},
			{"a list of steps", checklist, Stated{Frame: score.FrameByDate, StartOn: day("2027-01-01"), DueOn: day("2027-03-31"), HasSteps: true}, each, false, []score.Rhythm{each}, "", ""},
			{"a habit with weekdays picked", habit, Stated{Frame: score.FrameRepeating, Period: score.PeriodWeek, Weekdays: 1 | 4, StartOn: day("2027-01-04"), Target: q("2")}, each, false, []score.Rhythm{each}, "", ""},
			{"open ended", count, Stated{Frame: score.FrameOpen, StartOn: day("2027-01-04"), Target: q("100")}, whole, false, []score.Rhythm{whole}, "", ""},
			{"a type that suggests the month, stated by the month", monthly, repeating("30", score.PeriodMonth), month, false, nil, "", ""},
			{"the same type, stated by the week", monthly, repeating("3", score.PeriodWeek), week, false, nil, "", ""},
		}
		for _, c := range cases {
			got := Pace(c.typ, c.stated)
			if got.Suggested != c.suggested || got.Asks != c.asks {
				t.Errorf("%s: suggests %q and asks %v, want %q and %v", c.name, got.Suggested, got.Asks, c.suggested, c.asks)
			}
			var rhythms []score.Rhythm
			for _, o := range got.Options {
				rhythms = append(rhythms, o.Rhythm)
				if c.shareOf != "" && o.Rhythm == c.shareOf && o.Share != q(c.share) {
					t.Errorf("%s: the %s share is %s, want %s", c.name, o.Rhythm, o.Share.Format(3), c.share)
				}
				if (o.IsUnpaced || o.Rhythm == each) && o.Share != 0 {
					t.Errorf("%s: %s has a share", c.name, o.Rhythm)
				}
			}
			if c.options != nil && !slices.Equal(rhythms, c.options) {
				t.Errorf("%s: options %v, want %v", c.name, rhythms, c.options)
			}
			if !slices.Contains(rhythms, got.Suggested) && c.options != nil {
				t.Errorf("%s: the suggestion %q is not among the options", c.name, got.Suggested)
			}
		}
		if got := Pace(Generic(score.ShapeDate), Stated{Frame: score.FrameByDate, StartOn: day("2027-12-01"), DueOn: day("2027-12-25")}); got.Asks || len(got.Options) != 0 || got.Suggested != "" {
			t.Errorf("a date is offered %+v", got)
		}
		year12 := Pace(count, repeating("12", score.PeriodYear))
		last := year12.Options[len(year12.Options)-1]
		if last.Rhythm != year || !last.IsUnpaced {
			t.Errorf("a goal by the year is not offered the year as unpaced: %+v", last)
		}
		if got := Pace(count, byDate("100", "2026-11-01", "2027-03-31")); !got.Options[len(got.Options)-1].IsUnpaced {
			t.Error("a goal by a date is not offered \"don't pace it\" last")
		}
	})
}
