package kit

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

// ParentNeeded is the problem type of a 403 that a parent would not get: the
// reader is refused only for not being a parent. The app reads it, asks for
// a parent's PIN and sends the change again. docs/api.md has the rule.
const ParentNeeded = "parent_needed"

// NeedsParentSentence is what a person at the screen reads for it.
const NeedsParentSentence = "This needs a parent."

// NeedsParent is the one way to say no for want of a parent. A module returns
// it where it checks for a parent by hand, never home.ErrForbidden or its own
// 403. It takes no reader: Fail sends the type only when a parent could step
// in at the reader's screen (auth's CanStepUp, the capability check's own
// test), and a plain 403 with the same sentence to a proxy sign-in or a token.
func NeedsParent() error { return home.ErrNeedsParent }

// ParentNeededError is the 403 problem document that carries ParentNeeded.
func ParentNeededError() *huma.ErrorModel {
	e, ok := huma.NewError(http.StatusForbidden, NeedsParentSentence).(*huma.ErrorModel)
	if !ok {
		e = &huma.ErrorModel{Status: http.StatusForbidden, Detail: NeedsParentSentence}
	}
	e.Type = ParentNeeded
	return e
}

// WriteParentNeeded answers a request in front of its handler with the
// ParentNeeded 403.
func WriteParentNeeded(api huma.API, ctx huma.Context) error {
	e := ParentNeededError()
	ctx.SetStatus(e.Status)
	ctx.SetHeader("Content-Type", "application/problem+json")
	return api.Marshal(ctx.BodyWriter(), "application/json", e)
}

// RequirePIN is NeedsPIN for a write that needs the PIN only for some of
// what it changes, which the handler knows and the route cannot: it returns
// the NeedsParent refusal unless this request carried a parent's PIN that
// was accepted, or a parent signed in through the household's sign-in made
// it (which has no screen to put a PIN into). Call it where the change is
// decided, never earlier, and let its error go out through Fail.
func RequirePIN(ctx context.Context) error {
	if PINSuffices(FreshPIN(ctx), auth.From(ctx)) {
		return nil
	}
	return NeedsParent()
}

// PINSuffices is the one rule for a write that needs a parent's PIN: it is
// met by a PIN accepted on this request (fresh), or by a parent the
// household's sign-in named, which has no screen to put a PIN into. The
// platform's gate for kit.NeedsPIN and RequirePIN both ask it.
func PINSuffices(fresh bool, p auth.Principal) bool {
	return fresh || (p.Kind == auth.KindSSO && p.Parent())
}

// OffersParent reports whether a screen may offer this reader a button for a
// write that needs a parent's PIN (kit.NeedsPIN on a CapParent route): a
// parent the household's sign-in named, a parent signed in by PIN, or a bare
// enrolled screen where a parent can tap their PIN. A kid is not offered it,
// and neither is a service token. It never says yes for a reader the gate
// answers with a flat 403.
func OffersParent(p auth.Principal) bool {
	if PINSuffices(false, p) {
		return true
	}
	return p.CanStepUp() && !p.Kid()
}
