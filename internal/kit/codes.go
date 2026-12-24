package kit

import (
	"context"
	"errors"
	"net/http"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The codes of the log: why something did not work, in one word. Every
// entry that is a warning or an error carries exactly one, and Admin and a
// log collector filter on it. The list is fixed; docs/api.md has it.
const (
	// CodeInvalid is a request that was not well formed.
	CodeInvalid = "invalid"
	// CodeUnauthenticated is a request that did not prove who it was.
	CodeUnauthenticated = "unauthenticated"
	// CodeForbidden is someone doing what they may not.
	CodeForbidden = "forbidden"
	// CodeNotFound is a thing that is not there.
	CodeNotFound = "not_found"
	// CodeConflict is a no that is about the state of things: a name that
	// is taken, a module saying it cannot.
	CodeConflict = "conflict"
	// CodeLocked is a change tried from a locked screen.
	CodeLocked = "locked"
	// CodeRateLimited is too many tries.
	CodeRateLimited = "rate_limited"
	// CodeNotConfigured is an outside system that is not set up.
	CodeNotConfigured = "not_configured"
	// CodeUpstreamRefused is an outside system that said no.
	CodeUpstreamRefused = "upstream_refused"
	// CodeUpstreamRevoked is a permission an outside system no longer
	// honors.
	CodeUpstreamRevoked = "upstream_revoked"
	// CodeUpstreamUnreachable is an outside system that did not answer as
	// it should.
	CodeUpstreamUnreachable = "upstream_unreachable"
	// CodeTimedOut is something that ran out of time.
	CodeTimedOut = "timed_out"
	// CodeInternal is anything else: a fault of the dashboard's own.
	CodeInternal = "internal"
)

// Codes is every code of the log, in the order a list shows them.
func Codes() []string {
	return []string{
		CodeInvalid, CodeUnauthenticated, CodeForbidden, CodeNotFound, CodeConflict, CodeLocked, CodeRateLimited,
		CodeNotConfigured, CodeUpstreamRefused, CodeUpstreamRevoked, CodeUpstreamUnreachable, CodeTimedOut, CodeInternal,
	}
}

// CodeOf is the code an error is logged under.
func CodeOf(err error) string {
	var refused home.Refused
	switch {
	case errors.Is(err, outside.ErrRevoked):
		return CodeUpstreamRevoked
	case errors.Is(err, outside.ErrRefused):
		return CodeUpstreamRefused
	case errors.Is(err, outside.ErrNotConfigured):
		return CodeNotConfigured
	case errors.Is(err, outside.ErrUnreachable):
		return CodeUpstreamUnreachable
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return CodeTimedOut
	case errors.Is(err, store.ErrNotFound):
		return CodeNotFound
	case errors.Is(err, home.ErrForbidden):
		return CodeForbidden
	case errors.Is(err, store.ErrInvalid):
		return CodeInvalid
	case errors.As(err, &refused), errors.Is(err, store.ErrConflict), errors.Is(err, store.ErrReferenced):
		return CodeConflict
	default:
		return CodeInternal
	}
}

// CodeOfStatus is the code a request that was answered with an HTTP status
// is logged under, "" for one that worked.
func CodeOfStatus(status int) string {
	switch {
	case status < http.StatusBadRequest:
		return ""
	case status == http.StatusUnauthorized:
		return CodeUnauthenticated
	case status == http.StatusForbidden:
		return CodeForbidden
	case status == http.StatusNotFound:
		return CodeNotFound
	case status == http.StatusConflict:
		return CodeConflict
	case status == http.StatusLocked:
		return CodeLocked
	case status == http.StatusTooManyRequests:
		return CodeRateLimited
	case status == http.StatusServiceUnavailable:
		return CodeUpstreamUnreachable
	case status == http.StatusGatewayTimeout, status == http.StatusRequestTimeout:
		return CodeTimedOut
	case status < http.StatusInternalServerError:
		return CodeInvalid
	default:
		return CodeInternal
	}
}
