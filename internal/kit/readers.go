package kit

import "github.com/coltoneshaw/homedashboard/internal/auth"

// ReaderOf is the principal a person signed in by PIN would be, for SeesAs:
// what GET /outputs/readers asks of a person who is not the one asking. A
// parent is a parent, anyone else a kid.
func ReaderOf(personID int64, role string) auth.Principal {
	if role != auth.RoleParent {
		role = auth.RoleKid
	}
	return auth.Principal{Kind: auth.KindPIN, PersonID: personID, Role: role}
}

// BareWall is the principal of an enrolled screen with nobody signed in.
func BareWall() auth.Principal { return auth.Principal{Kind: auth.KindDevice} }
