package kit

import (
	"errors"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// What sort of failure an attempt at an outside system ended in, as Admin
// tells them apart.
const (
	// FailureWrongKey is a key or token the system did not accept, or a
	// connection that has to be made again.
	FailureWrongKey = home.WrongKey
	// FailureMissingPermission is a key the system knows that may not do
	// what was asked.
	FailureMissingPermission = home.MissingPermission
	// FailureUnreachable is everything else: no answer, or one that is not
	// what was asked for.
	FailureUnreachable = "unreachable"
)

// FailureOf says what sort of failure err is for an integration, and the
// name of the permission it lacks when the system named one. An integration
// says which refusals are a missing permission (home.Integration.Refusals);
// by default a 401 and a 403 are both a wrong key. kind is "" for nil.
func FailureOf(i *home.Integration, err error) (kind, missing string) {
	var refused home.Refused
	switch {
	case err == nil:
		return "", ""
	case errors.As(err, &refused):
		return FailureUnreachable, ""
	case errors.Is(err, outside.ErrRefused):
		status, permission, _ := outside.RefusalOf(err)
		if i.Refusals[status] == home.MissingPermission {
			return FailureMissingPermission, permission
		}
		return FailureWrongKey, ""
	case errors.Is(err, outside.ErrRevoked):
		return FailureWrongKey, ""
	default:
		return FailureUnreachable, ""
	}
}

// failureSentence says why reaching an outside system failed, for a parent.
// It is one of a few fixed sentences: the error itself may name an address
// or quote an answer, and stays in the log. The one name it may carry is a
// permission's, which outside has already cut down to what one looks like.
func failureSentence(i *home.Integration, err error) string {
	var refused home.Refused
	if errors.As(err, &refused) {
		// The module said what is wrong in a sentence of its own.
		return refused.Msg
	}
	kind, missing := FailureOf(i, err)
	switch {
	case err == nil:
		return ""
	case kind == FailureWrongKey && (i.OAuth != nil || (errors.Is(err, outside.ErrRevoked) && !errors.Is(err, outside.ErrRefused))):
		return "It needs connecting again."
	case kind == FailureWrongKey:
		return "The key was not accepted. Check it, or type it again."
	case kind == FailureMissingPermission && missing != "":
		return "The key works, but it is missing the permission " + missing + "."
	case kind == FailureMissingPermission:
		return "The key works, but it is missing a permission."
	case errors.Is(err, outside.ErrUnreachable):
		return "It did not answer."
	default:
		return "The last attempt failed. The server's log says why."
	}
}

// NeedsChoice is what a Sync or a Check returns when the system answered and
// a parent has to choose something before it can be read: field is the
// setting's key, message the sentence for the parent ("Pick which budget to
// use."). The platform treats it as a state, not a failure: no error or
// warning in the log, no failure counted, no notice, no failure kind. Admin
// shows it, and the next run reads normally once the setting is saved.
func NeedsChoice(field, message string) error {
	return home.NeedsChoice{Field: field, Message: message}
}
