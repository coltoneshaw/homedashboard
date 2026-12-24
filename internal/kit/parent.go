package kit

import (
	"context"
	"net/http"
	"regexp"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

// ParentNeeded is the problem type of a 403 that a parent would not get: the
// reader is refused only for not being a parent. The app reads it, asks for
// a parent's PIN and sends the change again. docs/api.md has the rule.
const ParentNeeded = "parent_needed"

// PlatformTypes is every problem type the platform itself sends, in one list.
// RefuseAs refuses each of them, so no module can forge a platform answer, and
// the platform's own code takes its types from here. A new platform type is
// added here and to the types section of docs/api.md; a test holds the two.
var PlatformTypes = []string{ParentNeeded}

// badTypeReason is why a module may not refuse with this type, or "" if it may.
func badTypeReason(t string) string {
	switch {
	case t == "":
		return "the type is empty"
	case !snakeCase.MatchString(t):
		return "the type is not lowercase snake_case"
	case slices.Contains(PlatformTypes, t):
		return "the type is the platform's own"
	}
	return ""
}

var snakeCase = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)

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

// PINAsk says what a write that needs a parent's PIN takes for one.
type PINAsk int

const (
	// SessionOrPIN takes a parent signed in on the screen by their PIN, as
	// well as a PIN on the request. It is the default.
	SessionOrPIN PINAsk = iota
	// EveryTime takes only a PIN on the request itself (or the household
	// sign-in, which has no screen to type into).
	EveryTime
)

// askOf is the one PINAsk a caller gave, or SessionOrPIN.
func askOf(ask []PINAsk) PINAsk {
	if len(ask) > 0 && ask[0] == EveryTime {
		return EveryTime
	}
	return SessionOrPIN
}

// RequirePIN is NeedsPIN for a write that needs the PIN only for some of
// what it changes, which the handler knows and the route cannot: it returns
// the NeedsParent refusal unless PINSuffices says a typed PIN stands behind
// the request. Call it where the change is decided, never earlier, and let
// its error go out through Fail.
func RequirePIN(ctx context.Context, ask ...PINAsk) error {
	if PINSuffices(askOf(ask), FreshPIN(ctx), auth.From(ctx)) {
		return nil
	}
	return NeedsParent()
}

// PINSuffices is the one rule for a write that needs a parent's PIN: a PIN
// stands behind it. That is a PIN accepted on this request (fresh); or a
// parent signed in on this screen, whose session exists only because their
// PIN was typed there and lasts only while they use it (the idle timeout);
// or a parent the household's sign-in named, which has no screen to type
// into. With EveryTime a session is not enough. A kid, a bare screen and a
// service token, whatever its scope, never suffice. The platform's gate for
// NeedsPIN and RequirePIN both ask it.
func PINSuffices(ask PINAsk, fresh bool, p auth.Principal) bool {
	switch {
	case fresh:
		return true
	case p.Kind == auth.KindSSO && p.Parent():
		return true
	case ask == EveryTime:
		return false
	}
	return p.Kind == auth.KindPIN && p.Parent()
}

// OffersParent reports whether a screen may offer this reader a button for a
// write that needs a parent's PIN (kit.NeedsPIN on a CapParent route): a
// parent the household's sign-in named, a parent signed in by PIN, or a bare
// enrolled screen where a parent can tap their PIN. A kid is not offered it,
// and neither is a service token. It never says yes for a reader the gate
// answers with a flat 403.
func OffersParent(p auth.Principal) bool {
	if PINSuffices(SessionOrPIN, false, p) {
		return true
	}
	return p.CanStepUp() && !p.Kid()
}
