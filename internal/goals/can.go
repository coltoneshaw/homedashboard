package goals

import (
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// What a reader may do with a goal, as read-side facts a screen shows. The
// server decides again on every write; these only say what to offer.

// logPersonIDs is who may log a track as themselves, in family order: the
// track's person; a shared track's owners who had not left on the day; every
// active person for a household track. It does not depend on who is asking,
// so a screen can match it against who is here.
func logPersonIDs(g goalRow, t trackRow, onGoal []goalPersonRow, people []store.Person, day dates.Date) []int64 {
	if t.PersonID != nil {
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
// track: someone the track lists, or a parent, who may also name the person
// whose own track it is. A screen with nobody signed in and a token log
// nothing by hand.
func canLog(who auth.Principal, t trackRow, ids []int64) bool {
	if (who.Kind != auth.KindPIN && who.Kind != auth.KindSSO) || who.PersonID == 0 {
		return false
	}
	return slices.Contains(ids, who.PersonID) || who.Role == auth.RoleParent && t.PersonID != nil
}

// canChange reports whether the person signed in on this request may edit or
// remove a hand entry: a parent, the person it is for, or whoever entered it.
// An entry that is not a hand, to-do or reset entry is nobody's to change.
// mayChangeEntry is this with the answer a write gives.
func canChange(who auth.Principal, e entryRow) bool {
	if (who.Kind != auth.KindPIN && who.Kind != auth.KindSSO) || who.PersonID == 0 || !isHandOrigin(e.Origin) {
		return false
	}
	return who.Role == auth.RoleParent || e.PersonID != nil && *e.PersonID == who.PersonID ||
		e.RecordedByID != nil && *e.RecordedByID == who.PersonID
}

// isHandOrigin reports whether an entry was made by a person here, as
// opposed to one a module fed in.
func isHandOrigin(origin string) bool {
	return origin == "hand" || origin == "todo" || origin == "reset"
}

// canManage reports whether the reader may change a goal: a parent.
func canManage(who auth.Principal) bool { return who.Parent() }

// canLogByHand reports whether a goal takes an entry by hand now: it is open
// and not archived, and its type is logged by hand (a countdown has nothing
// to log).
func canLogByHand(g goalRow, t types.Type) bool {
	return g.Outcome == "" && g.ArchivedAt == nil && t.Log != types.LogNone && t.Hand != types.HandNone
}

// The sentences the entry rules refuse with.
const (
	theyLogThisThemselves = "They log this one themselves."
	putAwayGoal           = "This goal is put away. Bring it back to log on it."
	beforeTheStart        = "That day is before this goal started."
	notYetDay             = "That day has not come yet."
	tooManyDecimals       = "Use no more decimal places than this goal shows."
	removeAndLogAgain     = "Remove it and log it again."
	sayWhoseNumber        = "Say whose number this is."
	nothingToLog          = "There is nothing to log on this goal."
	pickAStep             = "Pick a step on this list."
	noStepsHere           = "This goal has no steps to tick."
	dayAlreadyHasOne      = "That day already has one."
	alreadyRemoved        = "That one was removed."
	detailTooLarge        = "Keep the details short."
)

// isClosed reports whether a goal is put away: closed with an outcome, or
// archived. Nothing is logged on one, and nothing about its entries changes,
// until a parent brings it back.
func isClosed(g goalRow) bool { return g.Outcome != "" || g.ArchivedAt != nil }

// mayLog answers who an entry on this track is for and who entered it, or
// why the caller may not log it. The goal has been found for the caller
// already (404), which is check 1 of 07 section 6.3. It reads nothing about
// PINs: kid lock answers before a handler runs.
func (s *Service) mayLog(ctx context.Context, g goalRow, t trackRow, step *stepRow, personID int64) (doneBy, enteredBy int64, err error) {
	// 2. Somebody is signed in, and who they name is real.
	doneBy, enteredBy, err = kit.DoneBy(ctx, s.deps.DB, personID)
	if err != nil {
		return 0, 0, err
	}
	// 3. A kid is themselves.
	if actErr := kit.ActFor(ctx, doneBy); actErr != nil {
		return 0, 0, actErr
	}
	// 4. The doer may hold this number.
	if t.PersonID != nil {
		if doneBy != *t.PersonID {
			return 0, 0, home.ErrForbidden
		}
	} else {
		if doneBy != enteredBy {
			person, perr := s.deps.DB.PersonGet(ctx, doneBy)
			if perr != nil {
				return 0, 0, fmt.Errorf("goals: who is logging: %w", perr)
			}
			if person.Role == auth.RoleParent {
				return 0, 0, kit.Refuse(theyLogThisThemselves)
			}
		}
		if g.Audience != audienceHousehold {
			owns, oerr := s.owns(ctx, g, doneBy)
			if oerr != nil {
				return 0, 0, oerr
			}
			if !owns {
				return 0, 0, home.ErrForbidden
			}
		}
	}
	// 5. A gate is a parent's to tick, whoever it is ticked for.
	if step != nil && step.IsGate && auth.From(ctx).Role != auth.RoleParent {
		return 0, 0, home.ErrForbidden
	}
	// 6. The type takes hand entries.
	if ty := s.types.For(g.TypeKey, score.Shape(g.Shape)); ty.Log == types.LogNone || ty.Hand == types.HandNone {
		return 0, 0, home.ErrForbidden
	}
	return doneBy, enteredBy, nil
}

// owns reports whether a person is an owner of the goal today.
func (s *Service) owns(ctx context.Context, g goalRow, personID int64) (bool, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return false, fmt.Errorf("goals: owners: %w", err)
	}
	people, err := listGoalPeople(ctx, s.deps.DB, []int64{g.ID})
	if err != nil {
		return false, fmt.Errorf("goals: owners: %w", err)
	}
	return slices.ContainsFunc(people, func(gp goalPersonRow) bool {
		return gp.PersonID == personID && gp.Role == roleOwner && (gp.LeftOn.IsZero() || gp.LeftOn.After(local.Today))
	}), nil
}

// mayChangeEntry answers who is changing a hand entry, or why they may not:
// the person signed in, as the one the entry's record names. personID is who
// a parent says the change is for, and is read as mayLog reads it.
func (s *Service) mayChangeEntry(ctx context.Context, e entryRow, personID int64) (changedBy int64, err error) {
	doer, changedBy, err := kit.DoneBy(ctx, s.deps.DB, personID)
	if err != nil {
		return 0, err
	}
	if !isHandOrigin(e.Origin) {
		return 0, kit.Refuse("This one was not logged by hand.")
	}
	who := auth.From(ctx)
	allowed := who.Role == auth.RoleParent || e.PersonID != nil && *e.PersonID == doer ||
		e.RecordedByID != nil && *e.RecordedByID == changedBy
	if !allowed {
		return 0, home.ErrForbidden
	}
	return changedBy, nil
}
