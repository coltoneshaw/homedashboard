package home

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// WindowDays is the first and last day of a window that holds today. A week
// runs Monday to Sunday and may cross a month; a window is never longer than
// a year, inside GoalAskMaxDays.
func WindowDays(today dates.Date, window string) (from, to dates.Date, err error) {
	switch window {
	case WindowToday:
		return today, today, nil
	case WindowWeek:
		from = today.Monday()
		return from, from.AddDays(6), nil
	case WindowMonth:
		from = today.MonthStart()
		return from, from.AddMonths(1).AddDays(-1), nil
	case WindowYear:
		from = dates.New(today.Year, time.January, 1)
		return from, dates.New(today.Year, time.December, 31), nil
	}
	return dates.Date{}, dates.Date{}, fmt.Errorf("home: window %q is not today, week, month or year", window)
}

// NowOver answers a total that has no Now: it adds up the output's Read over
// a window of the household's time, so far: from the window's first day to
// today, and a reading dated after today is not counted. A total that counts days counts each
// distinct day once. With no readings the standing is NowEmpty and the value
// nothing, never a zero that looks real; if some of what was picked has
// gone it is NowPartial, and if all of it has, NowEmpty.
//
// Nothing about the viewer is in here: who may read is asked before it is
// called (kit.MayRead).
func NowOver(ctx context.Context, d Deps, o *Output, ask NowAsk, window string) (NowAnswer, error) {
	local, err := LocalNow(ctx, d)
	if err != nil {
		return NowAnswer{}, err
	}
	answer, _, err := nowOver(ctx, o, ask, window, local.Today, local.Now)
	return answer, err
}

// DayValue is one day of a window and what it adds to the total: the day's
// sum, or for a total that counts days one for a day with any reading.
type DayValue struct {
	On    dates.Date
	Value quantity.Quantity
}

// ByDay says whether an output can be read day by day: a total the platform
// adds up from its Read, so its days and its total come from one read.
func ByDay(o *Output) bool {
	return o.Shape == GoalShapeTotal && o.Read != nil && o.Now == nil
}

// NowOverByDay is NowOver with the window day by day as well: every day from
// its first to today, oldest first, a day with nothing at zero. The days
// add up to the answer's value, which is NowOver's for the same ask. Days
// are nil when the standing is empty.
func NowOverByDay(ctx context.Context, d Deps, o *Output, ask NowAsk, window string) (NowAnswer, []DayValue, error) {
	local, err := LocalNow(ctx, d)
	if err != nil {
		return NowAnswer{}, nil, err
	}
	return nowOver(ctx, o, ask, window, local.Today, local.Now)
}

func nowOver(ctx context.Context, o *Output, ask NowAsk, window string, today dates.Date, at time.Time) (NowAnswer, []DayValue, error) {
	if o.Shape != GoalShapeTotal || o.Read == nil {
		return NowAnswer{}, nil, fmt.Errorf("home: %s: only a total with a Read is added up over a window", o.Key)
	}
	from, to, err := WindowDays(today, window)
	if err != nil {
		return NowAnswer{}, nil, err
	}
	// A tile's total is so far: it sits beside day squares that end today,
	// so a reading dated ahead, such as a scheduled spend, waits for its day.
	// A goal counts its whole period and does not come through here.
	if to.After(today) {
		to = today
	}
	if to.Sub(from) >= GoalAskMaxDays {
		return NowAnswer{}, nil, fmt.Errorf("home: %s: the window is longer than %d days", o.Key, GoalAskMaxDays)
	}
	got, err := o.Read(ctx, GoalAsk{Picked: ask.Picked, People: []int64{ask.Person}, From: from, To: to})
	if err != nil {
		return NowAnswer{}, nil, fmt.Errorf("home: %s: read over %s: %w", o.Key, window, err)
	}
	if len(got.Readings) > GoalAnswerMax {
		return NowAnswer{}, nil, fmt.Errorf("home: %s: %d readings over %s, more than %d", o.Key, len(got.Readings), window, GoalAnswerMax)
	}
	out := NowAnswer{Name: o.Label, Standing: NowOK, AsOf: at}
	byDay := make([]DayValue, to.Sub(from)+1)
	for i := range byDay {
		byDay[i].On = from.AddDays(i)
	}
	var sum quantity.Quantity
	days := map[dates.Date]bool{}
	for i := range got.Readings {
		r := &got.Readings[i]
		if r.On.Before(from) || r.On.After(to) {
			continue
		}
		sum += r.Value
		days[r.On] = true
		day := &byDay[r.On.Sub(from)]
		if o.Counting == GoalCountDays {
			day.Value = quantity.Whole(1)
		} else {
			day.Value += r.Value
		}
	}
	if o.Counting == GoalCountDays {
		sum = quantity.Whole(int64(len(days)))
	}
	switch {
	case got.State.State == GoalSourceMissing || len(days) == 0:
		out.Standing = NowEmpty
		byDay = nil
	case got.State.State == GoalSourcePartial:
		out.Standing, out.Value = NowPartial, sum
	default:
		out.Value = sum
	}
	return out, byDay, nil
}
