package goals

import (
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// What a reader may do with a goal, as read-side facts a screen shows. The
// server decides again on every write; these only say what to offer.

// logPersonIDs is who may log a track as themselves, in family order: the
// track's person; a shared track's owners who had not left on the day; every
// active person for a household track. Nobody who is not active. It does not
// depend on who is asking, so a screen can match it against who is here.
func logPersonIDs(g goalRow, t trackRow, onGoal []goalPersonRow, people []store.Person, day dates.Date) []int64 {
	if t.PersonID != nil {
		if !isActive(people, *t.PersonID) {
			return []int64{}
		}
		return []int64{*t.PersonID}
	}
	out := []int64{}
	for i := range people {
		p := &people[i]
		if !p.Active {
			continue
		}
		if g.Audience == audienceHousehold || slices.ContainsFunc(onGoal, func(gp goalPersonRow) bool {
			return gp.PersonID == p.ID && gp.Role == roleOwner && (gp.LeftOn.IsZero() || gp.LeftOn.After(day))
		}) {
			out = append(out, p.ID)
		}
	}
	return out
}

// canLog reports whether the person signed in on this request may log a
// track: a parent signed in as a person, or someone the track lists. A
// screen with nobody signed in and a token log nothing by hand.
func canLog(who auth.Principal, ids []int64) bool {
	if (who.Kind != auth.KindPIN && who.Kind != auth.KindSSO) || who.PersonID == 0 {
		return false
	}
	return who.Role == auth.RoleParent || slices.Contains(ids, who.PersonID)
}

// canManage reports whether the reader may change a goal: a parent.
func canManage(who auth.Principal) bool { return who.Parent() }

// canLogByHand reports whether a goal takes an entry by hand now: it is
// open, not archived, live or unread (not ended, paused or gone), and its
// type is logged by hand (a countdown has nothing to log).
func canLogByHand(g *scoredGoal) bool {
	r, t := g.row, g.typ
	st := g.standing()
	return r.Outcome == "" && r.ArchivedAt == nil && (st == standingLive || st == standingUnread) &&
		t.Log != types.LogNone && t.Hand != types.HandNone
}

// isActive reports whether a person is in the family and active.
func isActive(people []store.Person, id int64) bool {
	return slices.ContainsFunc(people, func(p store.Person) bool { return p.ID == id && p.Active })
}
