package kit

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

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
