package goals

import (
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

// Days that are not time for a goal (02-model section 10): a parent's skip of
// one window and a paused gap, both goal_skips rows, and time away, which is
// Chores' trips read through home.ChoreSource. Goals keeps no time away of
// its own. Which of them apply to a track:
//
//	one person's track      skips for that person or everyone; their time away
//	a shared number         skips for everyone; days every owner is away
//	the household's number  skips for everyone; days every active person is away
//
// Time away counts only for days before today: a trip still to come changes
// no goal's pace or record, so no reader learns from a goal when the house
// will be empty. A trip is widened by score.Away to whole weeks for a goal
// judged by the day or the week.

// travelIn is who Chores says was away in a range of days. Nothing when
// Chores is not in the build; while it is switched off the platform does not
// call it.
func (s *Service) travelIn(ctx context.Context, from, to dates.Date) ([]home.Travel, error) {
	if s.deps.Src == nil || s.deps.Src.Chores == nil || to.Before(from) {
		return nil, nil
	}
	out, err := s.deps.Src.Chores.Travel(ctx, from, to)
	if err != nil {
		return nil, fmt.Errorf("goals: time away: %w", err)
	}
	return out, nil
}

// skipsOf hands each track of a goal the skips and time away that apply to
// it, for the kernel, and the gap of an unread source. travel runs up to yesterday.
func skipsOf(g *scoredGoal, v *view, travel []home.Travel, yesterday dates.Date) {
	for _, t := range g.tracks {
		t.kSkips, t.kAway = nil, nil
		for i := range g.skips {
			sk := &g.skips[i]
			if sk.PersonID == nil || samePerson(sk.PersonID, t.row.PersonID) {
				t.kSkips = append(t.kSkips, score.Skip{From: sk.FromOn, To: sk.ToOn})
			}
		}
		if g.gapOK {
			t.kSkips = append(t.kSkips, score.Skip{From: g.gapFrom, To: g.gapTo})
		}
		for _, run := range awayRuns(g, t, v, travel, g.row.StartOn, yesterday) {
			t.kAway = append(t.kAway, score.Away(g.def, run.From, run.To))
		}
	}
}

// awayRuns is the runs of days, from from to to, on which everyone a track
// waits on was away: its person, a shared number's owners on the goal that
// day, or every active person for the household's.
func awayRuns(g *scoredGoal, t *scoredTrack, v *view, travel []home.Travel, from, to dates.Date) []score.Skip {
	if len(travel) == 0 || to.Before(from) {
		return nil
	}
	var out []score.Skip
	for day := from; !day.After(to); day = day.AddDays(1) {
		who := waitsOn(g, t, v, day)
		if len(who) == 0 || slices.ContainsFunc(who, func(id int64) bool { return !isAwayOn(travel, id, day) }) {
			continue
		}
		if n := len(out); n > 0 && out[n-1].To == day.AddDays(-1) {
			out[n-1].To = day
			continue
		}
		out = append(out, score.Skip{From: day, To: day})
	}
	return out
}

// waitsOn is who a track waits on for a day: whose being away pauses it.
func waitsOn(g *scoredGoal, t *scoredTrack, v *view, day dates.Date) []int64 {
	switch {
	case t.row.PersonID != nil:
		return []int64{*t.row.PersonID}
	case g.row.Audience == audienceHousehold:
		var out []int64
		for i := range v.people {
			if v.people[i].Active {
				out = append(out, v.people[i].ID)
			}
		}
		return out
	}
	var out []int64
	for _, p := range g.people {
		if p.Role == roleOwner && (p.LeftOn.IsZero() || p.LeftOn.After(day)) {
			out = append(out, p.PersonID)
		}
	}
	return out
}

// isAwayOn reports whether Chores says a person was away on a day: a trip of
// their own or the household's.
func isAwayOn(travel []home.Travel, personID int64, day dates.Date) bool {
	return slices.ContainsFunc(travel, func(tr home.Travel) bool { return tr.Includes(personID, day) })
}

// allSkips is what the kernel is handed for a track: its skips and its time
// away.
func (t *scoredTrack) allSkips() []score.Skip {
	return append(slices.Clone(t.kSkips), t.kAway...)
}
