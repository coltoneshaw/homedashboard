package score

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// level is where a level stood on one day.
type level struct {
	current  quantity.Quantity // the reading that counts, or the start with none
	distance quantity.Quantity // from the start to the target; zero with no target
	done     quantity.Quantity // how far current has moved toward the target, 0 to distance
	isRising bool              // the target is at or above the start
}

// levelOn reads a level on a day. Latest is the reading with the greatest
// date, and of two on one day the last handed in. Best is the reading
// furthest toward the target: the highest for a fund, the lowest for a debt.
// The entries are in date order.
func levelOn(t Track, agg Aggregate, entries []Entry, day dates.Date) level {
	lv := level{current: t.Start, isRising: !t.HasTarget || t.Target >= t.Start}
	found := false
	for _, e := range entries {
		if e.On.After(day) {
			break
		}
		better := e.Value > lv.current
		if !lv.isRising {
			better = e.Value < lv.current
		}
		if !found || agg != Best || better {
			lv.current = e.Value
		}
		found = true
	}
	if !t.HasTarget {
		return lv
	}
	covered := lv.current - t.Start
	lv.distance = t.Target - t.Start
	if !lv.isRising {
		covered, lv.distance = -covered, -lv.distance
	}
	lv.done = min(max(covered, 0), lv.distance)
	return lv
}

// isWrongWay reports whether the level is on the far side of its start from
// its target.
func (lv level) isWrongWay(t Track) bool { return lv.isPast(t.Start) }

// isBelowFloor reports whether the level is on the wrong side of its floor.
func (lv level) isBelowFloor(t Track) bool { return t.HasFloor && lv.isPast(t.Floor) }

// isPast reports whether current is further from the target than the mark.
func (lv level) isPast(mark quantity.Quantity) bool {
	if lv.isRising {
		return lv.current < mark
	}
	return lv.current > mark
}
