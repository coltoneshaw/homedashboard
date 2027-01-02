// Package auth decides who is asking and what they may do.
//
// There are four ways to prove who you are: a device token (the wall, or a
// browser someone enrolled), a PIN session on top of a device, the sign-in
// proxy's headers, and a service token. Each request resolves to one
// Principal; handlers and domain packages ask it questions (Parent, Is) and
// never look at cookies or headers themselves.
package auth

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Kind is the credential a Principal was resolved from.
type Kind string

// The kinds of principal. A PIN session beats the device it was started on.
const (
	KindNone    Kind = "none"
	KindDevice  Kind = "device"
	KindPIN     Kind = "pin"
	KindSSO     Kind = "sso"
	KindService Kind = "service"
)

// ParentPINHeader carries a parent's PIN on one write from an enrolled
// screen, which then runs as that parent, and at a bare unlocked screen
// signs them in there (ActAsParent).
const ParentPINHeader = "X-Parent-Pin"

// The roles a person can have, and the scopes a service token can.
const (
	RoleParent = "parent"
	RoleKid    = "kid"

	ScopeRead  = "read"
	ScopeWrite = "write"
	ScopeAdmin = "admin"
	// ScopeHomeAssistant is the Home Assistant link token's
	// (docs/house-link.md section 19). It reaches only the link's routes,
	// which are CapHomeAssistant; CapWall and CapParent never admit it.
	ScopeHomeAssistant = store.ScopeHomeAssistant
)

// Cap is the capability an API operation requires.
type Cap int

// The capabilities, from least to most.
const (
	// CapPublic needs no principal at all.
	CapPublic Cap = iota + 1
	// CapWall needs any authenticated principal; a service token also needs
	// the write scope for anything but a GET.
	CapWall
	// CapParent needs a parent: a parent's PIN session, a parent signed in
	// through the proxy, or a service token with the admin scope.
	CapParent
	// CapHomeAssistant needs the Home Assistant link token and admits
	// nothing else. The platform also holds that token to a fixed list of
	// routes by method and path.
	CapHomeAssistant
)

// String names the capability for logs and the OpenAPI document.
func (c Cap) String() string {
	switch c {
	case CapPublic:
		return "public"
	case CapWall:
		return "wall"
	case CapParent:
		return "parent"
	case CapHomeAssistant:
		return "homeassistant"
	default:
		return "unknown"
	}
}

// Principal is who a request comes from.
type Principal struct {
	Kind Kind
	// DeviceID is set for a device and for a PIN session on it.
	DeviceID int64
	// PersonID is set for a PIN session and for a proxy sign-in; zero when a
	// proxy user has no linked person.
	PersonID int64
	// Role is "parent", "kid" or empty. For a proxy sign-in it is "parent"
	// when the parent group is present.
	Role string
	// Scope is a service token's: "read", "write", "admin" or
	// "homeassistant".
	Scope string
	// TokenID is a service token's row id, so a stream it opened can tell
	// when it is revoked. It is not secret.
	TokenID int64
}

// Authenticated reports whether the request proved anything about itself.
func (p Principal) Authenticated() bool { return p.Kind != "" && p.Kind != KindNone }

// Parent reports whether the principal may do what a parent may: a parent
// signed in by PIN or through the proxy, or a service token with the admin
// scope.
func (p Principal) Parent() bool {
	switch p.Kind {
	case KindPIN, KindSSO:
		return p.Role == RoleParent
	case KindService:
		return p.Scope == ScopeAdmin
	case KindNone, KindDevice:
		return false
	default:
		return false
	}
}

// CanStepUp reports whether a parent could take this reader's place at the
// screen with their PIN: an enrolled screen or a kid signed in on one. A
// token or a proxy sign-in has no screen to step in at.
func (p Principal) CanStepUp() bool { return p.Kind == KindDevice || p.Kind == KindPIN }

// Kid reports whether the principal is a child signed in as themselves, by
// PIN at the wall or through the proxy on their own phone. A wall device with
// nobody signed in is not a kid, and neither is a parent.
func (p Principal) Kid() bool {
	return (p.Kind == KindPIN || p.Kind == KindSSO) && p.Role == RoleKid
}

// Is reports whether the principal is that person, signed in by PIN or
// through the proxy. A device is nobody, and neither is a service token.
func (p Principal) Is(personID int64) bool {
	if personID == 0 || p.PersonID != personID {
		return false
	}
	return p.Kind == KindPIN || p.Kind == KindSSO
}

// Allows reports whether the principal has a capability for a request with
// the given HTTP method.
func (p Principal) Allows(need Cap, method string) bool {
	switch need {
	case CapPublic:
		return true
	case CapWall:
		if !p.Authenticated() || p.HomeAssistant() {
			return false
		}
		if p.Kind == KindService && method != "GET" && method != "HEAD" {
			return p.Scope == ScopeWrite || p.Scope == ScopeAdmin
		}
		return true
	case CapParent:
		return p.Parent()
	case CapHomeAssistant:
		return p.HomeAssistant()
	default:
		return false
	}
}

// HomeAssistant reports whether the principal is the Home Assistant link
// token.
func (p Principal) HomeAssistant() bool {
	return p.Kind == KindService && p.Scope == ScopeHomeAssistant
}

type contextKey struct{}

// With returns a context carrying the request's identity.
func With(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, contextKey{}, id)
}

// From returns the principal of the request ctx belongs to. Outside a request
// it is the zero Principal, which is nobody.
func From(ctx context.Context) Principal { return IdentityFrom(ctx).Principal }

// IdentityFrom returns everything Resolve learned about the request.
func IdentityFrom(ctx context.Context) Identity {
	id, _ := ctx.Value(contextKey{}).(Identity)
	if id.Principal.Kind == "" {
		id.Principal.Kind = KindNone
	}
	return id
}

// NoticeReader is this principal as a reader of notices: a parent, or the
// person signed in as themselves (a kid by PIN, a face or the proxy), else
// neither. The wall with nobody signed in and a token that is not an admin's
// are neither, so they read only what is for everyone. It is the same test
// kit.SeesAs uses for a child.
func (p Principal) NoticeReader() store.NoticeReader {
	r := store.NoticeReader{Parent: p.Parent()}
	if (p.Kind == KindPIN || p.Kind == KindSSO) && p.Role == RoleKid {
		r.PersonID = p.PersonID
	}
	return r
}
