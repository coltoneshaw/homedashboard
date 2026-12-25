package kit

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Refuse is a "no" from the state of the house, with a sentence for the
// person at the screen: "You already spun this week." Fail answers 409 with
// it.
func Refuse(sentence string) error { return home.Refused{Msg: sentence} }

// RefuseAs is Refuse with a problem type, for a refusal a screen must tell
// from another 409 of the same route without reading the sentence. The type is
// a short lowercase snake_case code the module owns and docs/api.md lists. Fail
// answers 409 with it as the body's `type`.
//
// A type is a fixed string in code, so a bad one is a bug and fails loudly: an
// empty type, one that is not lowercase snake_case, or one the platform sends
// itself (PlatformTypes) never reaches a client. Fail answers a plain 500 and
// logs at ERROR with the caller named. A test walks every RefuseAs in the tree.
// Fail checks the type of every home.Refused the same way, so one built by
// hand with a bad type is the same 500, logged at ERROR without a caller.
func RefuseAs(problemType, sentence string) error {
	if why := badTypeReason(problemType); why != "" {
		return badTypeError{Type: problemType, Why: why, Caller: callerOf(2)}
	}
	return home.Refused{Msg: sentence, Type: problemType}
}

// badTypeError is what RefuseAs returns for a type it refuses. Fail turns it
// into a 500; the type never goes to a client.
type badTypeError struct{ Type, Why, Caller string }

// Error says what was wrong and where.
func (b badTypeError) Error() string {
	return "kit: RefuseAs(" + strconv.Quote(b.Type) + ") at " + b.Caller + ": " + b.Why
}

// callerOf is "file:line" of the code skip frames above its caller.
func callerOf(skip int) string {
	_, file, line, ok := runtime.Caller(skip)
	if !ok {
		return "unknown"
	}
	return filepath.Base(file) + ":" + strconv.Itoa(line)
}

// Invalid is a "no" to the request itself, for a rule the validation tags
// cannot express: "The same tile is on the board twice." Fail answers 422
// with it.
func Invalid(sentence string) error { return huma.Error422UnprocessableEntity(sentence) }

// When gives one of the store's errors a sentence of the module's own. The
// store only knows that a unique constraint refused; the module knows what
// that means:
//
//	chore, err := s.deps.DB.ChoreCreate(ctx, p)
//	err = kit.When(err, store.ErrConflict, "There is already a job with that name.")
//
// Any other error, and nil, pass through untouched.
func When(err, target error, sentence string) error {
	if err != nil && errors.Is(err, target) {
		return home.Refused{Msg: sentence}
	}
	return err
}

// Fail is the one mapping from an error to an HTTP answer, and the last
// line of every handler that can fail:
//
//	return nil, kit.Fail(ctx, s.deps.Log, err)
//
// A module returns its own errors (Refuse, Invalid, When, home.ErrForbidden),
// the store's, or what a call to an outside system failed with (502), and
// never writes a status code. Anything Fail does not
// know is a 500 that says "internal error" and nothing else: the cause goes
// to the log with the request's id, and never to the client.
func Fail(ctx context.Context, log *slog.Logger, err error) error {
	if audit := AuditOf(ctx); audit != nil {
		// The log keeps what really happened, whatever the client is told.
		audit.Err = err
		// The log keeps why a service was down, not only the sentence.
		var down unavailableError
		if errors.As(err, &down) && down.cause != nil {
			audit.Err = down.cause
		}
	}
	return answerOf(ctx, log, err)
}

// SentenceOf is the sentence the person is told when a write fails with err:
// what Fail would answer, for a caller that must put several results in one
// answer and cannot fail the request (Talk's confirm). It is Fail's own
// mapping, so no rule is worded twice, and it touches no audit record: the
// request itself did not fail. An error that Fail would turn into a 500 is
// "That did not work." and is not logged here: the caller says what it must,
// and never the error, which may carry words a person typed.
func SentenceOf(ctx context.Context, err error) string {
	var status huma.StatusError
	if errors.As(answerOf(ctx, slog.New(slog.DiscardHandler), err), &status) && status.GetStatus() < http.StatusInternalServerError {
		return status.Error()
	}
	return "That did not work."
}

// answerOf is the HTTP answer for an error, as Fail gives it.
func answerOf(ctx context.Context, log *slog.Logger, err error) error {
	var refused home.Refused
	var bad badTypeError
	var status huma.StatusError
	var down unavailableError
	switch {
	case errors.As(err, &down):
		// The client is told the sentence only; Fail keeps why in the log.
		return down.answer
	case errors.As(err, &bad):
		Log(ctx, log).Error("a module refused with a type it may not use",
			"type", bad.Type, "reason", bad.Why, "caller", bad.Caller)
		return huma.Error500InternalServerError("internal error")
	case errors.As(err, &refused):
		if refused.Type != "" {
			// RefuseAs checks its type, but a home.Refused built by hand
			// does not pass through it. Every refusal passes here.
			if why := badTypeReason(refused.Type); why != "" {
				Log(ctx, log).Error("a refusal carries a type it may not use",
					"type", refused.Type, "reason", why)
				return huma.Error500InternalServerError("internal error")
			}
		}
		return refusedError(refused)
	case errors.As(err, &status):
		// Already an HTTP answer, from a helper such as ParseDate.
		return err
	case errors.Is(err, home.ErrNeedsParent):
		// The marker is for a reader a parent could step in for. A proxy
		// sign-in or a token has no screen to put a PIN into: the same
		// refusal, without the type.
		if auth.From(ctx).CanStepUp() {
			return ParentNeededError()
		}
		return huma.Error403Forbidden(NeedsParentSentence)
	case errors.Is(err, home.ErrForbidden):
		return huma.Error403Forbidden("You cannot see or change this.")
	case errors.Is(err, store.ErrNotFound):
		return huma.Error404NotFound("Not found")
	case errors.Is(err, store.ErrConflict):
		return huma.Error409Conflict("That name is already taken")
	case errors.Is(err, store.ErrReferenced):
		return huma.Error409Conflict("Still in use")
	case errors.Is(err, store.ErrInvalid):
		return huma.Error422UnprocessableEntity("That value is not allowed.")
	case errors.Is(err, store.ErrInsufficientStars):
		return huma.Error409Conflict("Not enough stars yet")
	case errors.Is(err, outside.ErrNotConfigured):
		return huma.Error409Conflict("It is not set up yet. Set it up under Admin, Integrations.")
	case errors.Is(err, outside.ErrRevoked):
		// An outside system said no or said nothing: 502, in a sentence
		// that names no host and carries nothing it sent.
		return huma.Error502BadGateway("It needs connecting again, under Admin, Integrations.")
	case errors.Is(err, outside.ErrRefused):
		return huma.Error502BadGateway("The outside service refused. Check its connection under Admin, Integrations.")
	case errors.Is(err, outside.ErrUnreachable):
		return huma.Error502BadGateway("The outside service did not answer. Try again in a moment.")
	}
	if ClientLeft(ctx, err) {
		// The reader went away mid-read: nothing broke.
		Log(ctx, log).Debug("request canceled by its client", "error", err)
		return huma.Error500InternalServerError("internal error")
	}
	Log(ctx, log).Error("request failed", "error", err)
	return huma.Error500InternalServerError("internal error")
}

// TryLater is a "not now": the reader asked too often and a moment's wait
// will do, with a sentence for the person at the screen. Fail answers 429
// with it.
func TryLater(sentence string) error { return huma.Error429TooManyRequests(sentence) }

// TryLaterAs is TryLaterAfter with a problem type, for a screen that must tell
// this 429 from another of the same route without reading the sentence. The
// type is fixed lowercase snake_case in code and is held to the rules of
// RefuseAs: a bad one answers a plain 500 logged at ERROR with the caller
// named. Fail answers 429 with the type and Retry-After.
func TryLaterAs(problemType, sentence string, wait time.Duration) error {
	if why := badTypeReason(problemType); why != "" {
		return badTypeError{Type: problemType, Why: why, Caller: callerOf(2)}
	}
	return huma.ErrorWithHeaders(typed(huma.Error429TooManyRequests(sentence), problemType),
		http.Header{"Retry-After": {strconv.Itoa(int(math.Ceil(wait.Seconds())))}})
}

// InvalidAs is Invalid with a problem type, for a screen that must tell this
// 422 from another of the same route without reading the sentence. The type
// is held to the rules of RefuseAs. Fail answers 422 with the type.
func InvalidAs(problemType, sentence string) error {
	return typedAs(problemType, huma.Error422UnprocessableEntity(sentence))
}

// TooLargeAs is a "that is too much" with a problem type: the request was
// read and is longer than the route takes. The type is held to the rules of
// RefuseAs. Fail answers 413 with the type.
func TooLargeAs(problemType, sentence string) error {
	return typedAs(problemType, huma.Error413RequestEntityTooLarge(sentence))
}

// MissingAs is Missing with a problem type, for a screen that must tell this
// 404 from another of the same route without reading the sentence. The type
// is held to the rules of RefuseAs. Fail answers 404 with the type.
func MissingAs(problemType, sentence string) error {
	return typedAs(problemType, huma.Error404NotFound(sentence))
}

// BadMediaAs is a "that is not something this route reads" with a problem
// type: the body is not in the one format the route takes. The type is held
// to the rules of RefuseAs. Fail answers 415 with the type.
func BadMediaAs(problemType, sentence string) error {
	return typedAs(problemType, huma.Error415UnsupportedMediaType(sentence))
}

// typedAs checks a problem type and puts it on err, or answers the bad type's
// plain 500 naming the caller of the helper that called it.
func typedAs(problemType string, err error) error {
	if why := badTypeReason(problemType); why != "" {
		return badTypeError{Type: problemType, Why: why, Caller: callerOf(3)}
	}
	return typed(err, problemType)
}

// Unavailable is a "not working right now": something the route needs is
// down, with a sentence for the person at the screen that names no host and
// quotes nothing the outside system said. The type is as in TryLaterAs. cause
// is why, and goes to the log (the request's row carries it and its code,
// `upstream_unreachable` for a service that did not answer); it is never sent
// to the client. Fail answers 503 with the sentence.
func Unavailable(problemType, sentence string, cause error) error {
	if why := badTypeReason(problemType); why != "" {
		return badTypeError{Type: problemType, Why: why, Caller: callerOf(2)}
	}
	return unavailableError{answer: typed(huma.Error503ServiceUnavailable(sentence), problemType), cause: cause}
}

// unavailableError is Unavailable's: the answer for the client and the cause
// for the log.
type unavailableError struct {
	answer error
	cause  error
}

// Error is the cause, for a log; the client is sent answer.
func (u unavailableError) Error() string {
	if u.cause == nil {
		return u.answer.Error()
	}
	return "kit: unavailable: " + u.cause.Error()
}

// Unwrap is the cause, so a log reads its code from it.
func (u unavailableError) Unwrap() error { return u.cause }

// typed puts a problem type on a huma error.
func typed(err error, problemType string) error {
	if model, ok := errors.AsType[*huma.ErrorModel](err); ok {
		model.Type = problemType
	}
	return err
}

// refusedError is the 409 for a refusal, carrying its problem type if it has one.
func refusedError(r home.Refused) error {
	e, ok := huma.Error409Conflict(r.Msg).(*huma.ErrorModel)
	if ok && r.Type != "" {
		e.Type = r.Type
	}
	if !ok {
		return huma.Error409Conflict(r.Msg)
	}
	return e
}

// Unauthorized is a "no" because the caller has not shown who they are, or
// what they showed is wrong: a code that ran out, a wrong PIN. Fail answers
// 401 with the sentence.
func Unauthorized(sentence string) error { return huma.Error401Unauthorized(sentence) }

// Forbidden is a "no" to who is asking, with a sentence for the person at the
// screen: "Only Sam can change this." Fail answers 403 with it.
func Forbidden(sentence string) error { return huma.Error403Forbidden(sentence) }

// Missing is a "no" because the thing asked about is not there, with a
// sentence of the module's own. Fail answers 404 with it.
func Missing(sentence string) error { return huma.Error404NotFound(sentence) }

// TryLaterAfter is TryLater that also says how long to wait, in whole
// seconds rounded up, in the Retry-After header.
func TryLaterAfter(sentence string, wait time.Duration) error {
	seconds := int(math.Ceil(wait.Seconds()))
	return huma.ErrorWithHeaders(huma.Error429TooManyRequests(sentence),
		http.Header{"Retry-After": {strconv.Itoa(seconds)}})
}
