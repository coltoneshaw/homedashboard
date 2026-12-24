package house

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// askParent is the one rule for which changes take a parent's PIN: a change
// to a thing a parent marked needsPin does, and any other does not. A parent
// signed in by PIN, a PIN sent with the write or the household's own sign-in
// satisfies it; a kid, a bare screen and a service token get the
// parent_needed 403 the app answers by asking for a PIN. Every route that
// changes the house goes through here, and a test holds each of them to it.
func askParent(ctx context.Context, things ...device) error {
	for i := range things {
		if things[i].NeedsPin {
			return kit.RequirePIN(ctx)
		}
	}
	return nil
}
