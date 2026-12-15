package kit

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

// Whose something is, and who is asking. kit.Op has already decided whether
// the caller may use the endpoint at all (the wall, or a parent); these
// decide the next question, which every module with people in it meets: may
// this caller touch this person's thing. One answer, here, so a kid's page
// behaves the same in every module.
//
// The rule:
//
//   - A parent may act for anyone.
//   - The wall with nobody signed in may act for anyone: it is the family's
//     shared screen, and ticking your brother's job at it is a matter for
//     the family, not the server. Kid lock is what closes that (423), and it
//     is the platform's.
//   - A kid who has signed in is at their own page: they act for themselves
//     only.
//   - A service token acts for anyone its scope lets it reach.
//
// Something private is narrower, and is OnlyOwner.

// Actor returns the person who is signed in on this request, and false for
// the wall with nobody signed in or a service token. It is who to write
// down as having done something ("ticked by Philip"); it is never whose the
// thing is.
func Actor(ctx context.Context) (personID int64, ok bool) {
	p := auth.From(ctx)
	if (p.Kind == auth.KindPIN || p.Kind == auth.KindSSO) && p.PersonID != 0 {
		return p.PersonID, true
	}
	return 0, false
}

// ActFor says whether this request may change something that is personID's:
// tick their job, spend their stars, edit their list. Nil, or
// home.ErrForbidden, which kit.Fail answers as 403:
//
//	if err := kit.ActFor(ctx, chore.PersonID); err != nil {
//		return nil, kit.Fail(ctx, s.deps.Log, err)
//	}
//
// Something that is nobody's (personID 0: the whole family's) is anyone's.
func ActFor(ctx context.Context, personID int64) error {
	p := auth.From(ctx)
	if personID == 0 || p.Kind != auth.KindPIN && p.Kind != auth.KindSSO || p.Role != auth.RoleKid {
		return nil
	}
	if p.PersonID == personID {
		return nil
	}
	return home.ErrForbidden
}

// OnlyOwner says whether this request may see or change something private
// to ownerID: a goal a parent keeps to themselves. Only its owner, signed
// in as themselves, may: not the other parent, not the wall, not a token.
// Nil, or home.ErrForbidden. A list leaves such a row out rather than
// failing; IsOwner is the same question as a yes or no.
func OnlyOwner(ctx context.Context, ownerID int64) error {
	if IsOwner(ctx, ownerID) {
		return nil
	}
	return home.ErrForbidden
}

// IsOwner reports whether the person signed in on this request is ownerID.
func IsOwner(ctx context.Context, ownerID int64) bool {
	return auth.From(ctx).Is(ownerID)
}
