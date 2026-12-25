package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// A parent's PIN sent with one write, in the X-Parent-Pin header, makes that
// request the parent's on an enrolled screen. At a bare unlocked screen it
// also signs them in there; with someone signed in, or on a locked screen,
// no session opens or ends. docs/api.md, "A parent's PIN on the pad", is the
// rule; this file is all of it but the check itself, which is
// auth.Service.ActAsParent.

// parentPIN is the header's value, taken off the request before anything
// can see the request. It never prints: a log line, an error or a %v of it
// says only that a PIN was sent.
type parentPIN struct {
	pin string
	// lines is how many X-Parent-Pin lines the request carried.
	lines int
}

// screenGone is what a removed screen is told, here and where the request's
// own read finds the screen not set up.
const screenGone = "This screen is not set up."

// guessBusy is what a person is told when a guess could not take its lock.
const guessBusy = "Try again in a moment."

const redacted = "[parent PIN]"

// String hides the PIN.
func (parentPIN) String() string { return redacted }

// GoString hides the PIN from %#v.
func (parentPIN) GoString() string { return redacted }

// Format hides the PIN from every verb.
func (parentPIN) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(redacted)) }

// LogValue hides the PIN from slog.
func (parentPIN) LogValue() slog.Value { return slog.StringValue(redacted) }

type parentPINKey struct{}

// parentPINFrom is the PIN taken off this request, if it carried one.
func parentPINFrom(ctx context.Context) (parentPIN, bool) {
	p, ok := ctx.Value(parentPINKey{}).(parentPIN)
	return p, ok
}

// takeParentPIN is the outermost layer of the server: it lifts X-Parent-Pin
// off the request and keeps it in the context, so the request logger, the
// audit, a handler and anything they call never see it in the headers. Only
// the request itself is read: no query, cookie or body carries it.
func takeParentPIN(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lines := r.Header.Values(auth.ParentPINHeader)
		if len(lines) == 0 {
			next.ServeHTTP(w, r)
			return
		}
		pin := parentPIN{pin: lines[0], lines: len(lines)}
		r = r.WithContext(context.WithValue(r.Context(), parentPINKey{}, pin))
		r.Header.Del(auth.ParentPINHeader)
		next.ServeHTTP(w, r)
	})
}

// parentPINNotTaken is the sentence for a PIN sent where none is read, or
// "" when this request may carry one. It is decided before anyone is known
// and before the PIN is looked at, so none of these is a guess.
func parentPINNotTaken(pin parentPIN, write bool, need auth.Cap, op *huma.Operation) string {
	switch {
	case !write:
		// A PIN never rides on a read, which a page may repeat on its own.
		return "A parent PIN only goes with a change."
	case need == auth.CapPublic || kit.WorksLocked(op):
		// Enrolling, signing in and out, setup and claiming a screen take
		// their own credentials and count their own guesses.
		return "This does not take a parent PIN."
	case pin.lines != 1:
		return "Send one parent PIN."
	case !auth.ValidPIN(pin.pin):
		return "A PIN is 4 to 8 digits."
	}
	return ""
}

// pinRefusal is how a PIN that opened nothing is answered, the same at
// sign-in and on a write: 429 with the seconds to wait while the screen is
// locked out, 401 for a wrong PIN, 403 for a right one that is not a
// parent's. ok is false for any other error.
func pinRefusal(err error) (status int, detail string, retryAfter int, ok bool) {
	if errors.Is(err, auth.ErrNotParent) {
		return http.StatusForbidden, "That is not a parent's PIN.", 0, true
	}
	pinErr, isPin := errors.AsType[*auth.PinError](err)
	if !isPin {
		return 0, "", 0, false
	}
	if pinErr.Refused {
		return http.StatusTooManyRequests, pinErr.Message(), int(math.Ceil(pinErr.RetryAfter.Seconds())), true
	}
	return http.StatusUnauthorized, pinErr.Message(), 0, true
}

// pinRefusalError is pinRefusal as the error a handler returns, or nil when
// err is not a refused PIN.
func pinRefusalError(err error) error {
	status, detail, retryAfter, ok := pinRefusal(err)
	if !ok {
		return nil
	}
	refusal := huma.NewError(status, detail)
	if retryAfter > 0 {
		return huma.ErrorWithHeaders(refusal, http.Header{"Retry-After": {strconv.Itoa(retryAfter)}})
	}
	return refusal
}

// SignedInEvent is what the pad tells when it signs a parent in at a bare
// screen: only "read the session again", on the session topic, with no
// body, so it names nobody to the screens that hear it.
const SignedInEvent = "session.signed_in"

// asParent checks a parent's PIN sent with a write and returns the identity
// the request runs as. A screen that is not enrolled has no device to count
// a guess against, so there the header is as if it were not sent. At a bare
// unlocked screen a right PIN signs the parent in (auth.ActAsParent): the
// answer carries the session's cookie, whatever the write then answers, and
// SignedInEvent goes out at once, since the session is made. ok is false
// when the answer has been written.
func (s *Server) asParent(api huma.API, ctx huma.Context, id auth.Identity) (auth.Identity, bool) {
	pin, carried := parentPINFrom(ctx.Context())
	if !carried || id.Device == nil {
		return id, true
	}
	parent, token, err := s.auth.ActAsParent(ctx.Context(), id, pin.pin)
	if err == nil {
		if audit := kit.AuditOf(ctx.Context()); audit != nil {
			audit.ParentPIN = true
		}
		if token != "" {
			ctx.AppendHeader("Set-Cookie", s.auth.PinCookie(token).String())
			s.bus.Publish(ctx.Context(), events.Event{Type: SignedInEvent, Topics: []string{"session"}})
		}
		return parent, true
	}
	if errors.Is(err, auth.ErrGuessBusy) {
		kit.Log(ctx.Context(), s.log).Warn("a parent PIN guess could not take its lock", "error", err)
		ctx.SetHeader("Retry-After", "1")
		_ = huma.WriteErr(api, ctx, http.StatusTooManyRequests, guessBusy)
		return auth.Identity{}, false
	}
	if errors.Is(err, auth.ErrScreenGone) {
		_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, screenGone)
		return auth.Identity{}, false
	}
	if status, detail, retryAfter, ok := pinRefusal(err); ok {
		if retryAfter > 0 {
			ctx.SetHeader("Retry-After", strconv.Itoa(retryAfter))
		}
		_ = huma.WriteErr(api, ctx, status, detail)
		return auth.Identity{}, false
	}
	if audit := kit.AuditOf(ctx.Context()); audit != nil {
		audit.Err = err
	}
	if kit.ClientLeft(ctx.Context(), err) {
		kit.Log(ctx.Context(), s.log).Debug("parent PIN check canceled by its client", "error", err)
	} else {
		kit.Log(ctx.Context(), s.log).Error("could not check a parent PIN", "error", err)
	}
	_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "internal error")
	return auth.Identity{}, false
}
