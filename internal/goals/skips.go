package goals

import (
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
)

// skipsFor is the only place the kernel's list of days that are not time for
// a track is made (02-model.md section 10). The rows come from goal_skips:
// skips are the goal's own (kinds "skip" and "paused", read with listSkips),
// away is time away (read with listAway). owners are the goal's current
// owners, who matter only to a shared track.
//
//   - One person's track: the goal's rows for that person or for everyone, as
//     stored; that person's time away and the household's.
//   - The one shared track of a goal with named people: the goal's rows that
//     name nobody; the household's time away; and the days every owner is away.
//   - The household's track: the goal's rows that name nobody and the
//     household's time away. One person being away does not pause it.
//
// Each run of time away goes through score.Away, which widens it to whole
// weeks for a goal judged by the day or the week and leaves it as the days
// themselves for a month or longer.
func skipsFor(g goalRow, t trackRow, owners []int64, d score.Definition, skips, away []skipRow) []score.Skip {
	return append(ownSkipsFor(g, t, skips), awayFor(g, t, owners, d, away)...)
}

// ownSkipsFor is the goal's own skips and pauses for a track, as stored.
func ownSkipsFor(g goalRow, t trackRow, skips []skipRow) []score.Skip {
	var out []score.Skip
	for i := range skips {
		s := skips[i]
		if s.GoalID == nil || *s.GoalID != g.ID || s.Kind == "away" {
			continue
		}
		if s.PersonID == nil || (t.PersonID != nil && *s.PersonID == *t.PersonID) {
			out = append(out, score.Skip{From: s.FromOn, To: s.ToOn})
		}
	}
	return out
}

// awayFor is the time away that counts for a track, each run widened by
// score.Away: skipsFor without the goal's own skips.
func awayFor(g goalRow, t trackRow, owners []int64, d score.Definition, away []skipRow) []score.Skip {
	var runs []score.Skip
	for i := range away {
		a := away[i]
		if a.Kind != "away" || a.GoalID != nil {
			continue
		}
		if a.PersonID == nil || (t.PersonID != nil && *a.PersonID == *t.PersonID) {
			runs = append(runs, score.Skip{From: a.FromOn, To: a.ToOn})
		}
	}
	if t.PersonID == nil && g.Audience != audienceHousehold {
		runs = append(runs, everyoneAway(owners, away)...)
	}
	out := make([]score.Skip, 0, len(runs))
	for _, r := range runs {
		out = append(out, score.Away(d, r.From, r.To))
	}
	return out
}

// everyoneAway is the days on which every one of the owners is away: the
// intersection of each owner's runs of time away. Nobody named, nobody away.
func everyoneAway(owners []int64, away []skipRow) []score.Skip {
	if len(owners) == 0 {
		return nil
	}
	var common []score.Skip
	for n, id := range owners {
		var mine []score.Skip
		for i := range away {
			if a := away[i]; a.Kind == "away" && a.GoalID == nil && a.PersonID != nil && *a.PersonID == id {
				mine = append(mine, score.Skip{From: a.FromOn, To: a.ToOn})
			}
		}
		if n == 0 {
			common = mine
		} else {
			common = intersect(common, mine)
		}
		if len(common) == 0 {
			return nil
		}
	}
	return common
}

// intersect is the days two lists of runs share, as runs.
func intersect(a, b []score.Skip) []score.Skip {
	var out []score.Skip
	for _, x := range a {
		for _, y := range b {
			from, to := x.From, x.To
			if y.From.After(from) {
				from = y.From
			}
			if y.To.Before(to) {
				to = y.To
			}
			if !to.Before(from) {
				out = append(out, score.Skip{From: from, To: to})
			}
		}
	}
	slices.SortFunc(out, func(p, q score.Skip) int { return p.From.Compare(q.From) })
	return out
}

// ownersOn is the ids of a goal's owners who had not left by the day.
func ownersOn(people []goalPersonRow, day dates.Date) []int64 {
	var out []int64
	for _, p := range people {
		if p.Role == roleOwner && (p.LeftOn.IsZero() || p.LeftOn.After(day)) {
			out = append(out, p.PersonID)
		}
	}
	return out
}

// revisionsFor is the kernel's list of a track's dated edits: the goal's own
// fields and the changes of this track's numbers, in the order they were
// written. type_key, tracking and container_id are history the kernel does
// not read and are left out; so is a row whose field it does not know.
func revisionsFor(t trackRow, rows []revisionRow) []score.Revision {
	var out []score.Revision
	for i := range rows {
		r := rows[i]
		if r.GoalID != t.GoalID || (r.TrackID != nil && *r.TrackID != t.ID) {
			continue
		}
		f := score.Field(r.Field)
		if !f.Valid() {
			continue
		}
		k := score.Revision{
			EffectiveOn: r.EffectiveOn, Field: f, OldText: r.OldText, OldDate: r.OldDate,
			OldWeekdays: score.Weekdays(r.OldMask), //nolint:gosec // G115: the schema holds a mask of 1 to 127
			OldBool:     r.OldText == "on",
		}
		if r.OldMilli != nil {
			k.OldMilli = *r.OldMilli
		} else {
			k.OldIsEmpty = f == score.FieldTarget || f == score.FieldFloor
		}
		out = append(out, k)
	}
	return out
}
