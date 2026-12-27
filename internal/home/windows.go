package home

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// The windows a total can be added up over, in the household's time.
const (
	WindowToday = "today"
	// WindowWeek starts on Monday.
	WindowWeek  = "week"
	WindowMonth = "month"
	WindowYear  = "year"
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
// a window of the household's time. A total that counts days counts each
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
	return nowOver(ctx, o, ask, window, local.Today, local.Now)
}

func nowOver(ctx context.Context, o *Output, ask NowAsk, window string, today dates.Date, at time.Time) (NowAnswer, error) {
	if o.Shape != GoalShapeTotal || o.Read == nil {
		return NowAnswer{}, fmt.Errorf("home: %s: only a total with a Read is added up over a window", o.Key)
	}
	from, to, err := WindowDays(today, window)
	if err != nil {
		return NowAnswer{}, err
	}
	if to.Sub(from) >= GoalAskMaxDays {
		return NowAnswer{}, fmt.Errorf("home: %s: the window is longer than %d days", o.Key, GoalAskMaxDays)
	}
	got, err := o.Read(ctx, GoalAsk{Picked: ask.Picked, People: []int64{ask.Person}, From: from, To: to})
	if err != nil {
		return NowAnswer{}, fmt.Errorf("home: %s: read over %s: %w", o.Key, window, err)
	}
	if len(got.Readings) > GoalAnswerMax {
		return NowAnswer{}, fmt.Errorf("home: %s: %d readings over %s, more than %d", o.Key, len(got.Readings), window, GoalAnswerMax)
	}
	out := NowAnswer{Name: o.Label, Standing: NowOK, AsOf: at}
	var sum quantity.Quantity
	days := map[dates.Date]bool{}
	for i := range got.Readings {
		r := &got.Readings[i]
		if r.On.Before(from) || r.On.After(to) {
			continue
		}
		sum += r.Value
		days[r.On] = true
	}
	if o.Counting == GoalCountDays {
		sum = quantity.Whole(int64(len(days)))
	}
	switch {
	case got.State.State == GoalSourceMissing || len(days) == 0:
		out.Standing = NowEmpty
	case got.State.State == GoalSourcePartial:
		out.Standing, out.Value = NowPartial, sum
	default:
		out.Value = sum
	}
	return out, nil
}
