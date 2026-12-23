// Package kit is what every module's backend is built from: how an operation
// is declared (who may call it, whose it is), and the one mapping from an
// error to an HTTP answer. The platform's own endpoints use exactly the same
// parts, so a module's API cannot drift from the rest.
//
// Storing goes through internal/store, wire types live in internal/wire,
// and a change other screens should see is published on the bus in
// home.Deps. docs/api.md is the scheme.
package kit

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
)

// Where an operation's facts sit in its metadata, and the name of the module
// in the OpenAPI document.
const (
	capKey          = "cap"
	lockedKey       = "evenLocked"
	moduleKey       = "module"
	moduleExtension = "x-module"
)

// CapOf returns the capability an operation needs. It is false for one that
// was not built by Op, which the server refuses to serve.
func CapOf(o *huma.Operation) (auth.Cap, bool) {
	need, ok := o.Metadata[capKey].(auth.Cap)
	return need, ok
}

// ModuleOf returns the id of the module an operation belongs to, "" for the
// platform's own, and whether anyone has said.
func ModuleOf(o *huma.Operation) (string, bool) {
	id, ok := o.Metadata[moduleKey].(string)
	return id, ok
}

// SetModule says whose an operation is. The platform's are "". A module's
// are named in the OpenAPI document as x-module.
func SetModule(o *huma.Operation, id string) {
	if o.Metadata == nil {
		o.Metadata = map[string]any{}
	}
	o.Metadata[moduleKey] = id
	if id == "" {
		return
	}
	if o.Extensions == nil {
		o.Extensions = map[string]any{}
	}
	o.Extensions[moduleExtension] = id
}

// The names of the security schemes in the OpenAPI document.
const (
	schemeDevice  = "device"
	schemeSSO     = "sso"
	schemeService = "serviceToken"
	// schemeParentPIN is named in the document but asked by no operation: it
	// is not a way in by itself, only beside an enrolled screen's device
	// token, and only on a write.
	schemeParentPIN = "parentPin"
)

// Op builds an operation. It is the only way to build one, so none can be
// registered without saying who may call it:
//
//	huma.Register(api, kit.Op("list-people", http.MethodGet, "/people", "The household", "People", auth.CapWall),
//		s.listPeople)
//
// Options adjust the result; Status(http.StatusCreated) is the common one.
func Op(id, method, path, summary, tag string, need auth.Cap, opts ...func(*huma.Operation)) huma.Operation {
	o := huma.Operation{
		OperationID: id,
		Method:      method,
		Path:        path,
		Summary:     summary,
		Tags:        []string{tag},
		Metadata:    map[string]any{capKey: need},
	}
	if need != auth.CapPublic {
		// Any one of these is enough. What each may do once in is the
		// capability's business, written in the description below.
		o.Security = []map[string][]string{{schemeDevice: {}}, {schemeSSO: {}}, {schemeService: {}}}
	}
	switch need {
	case auth.CapPublic:
		o.Description = "Open to anyone."
	case auth.CapWall:
		o.Description = "Needs an enrolled device, a signed-in person or a service token."
		if method != http.MethodGet {
			o.Description += " A service token needs the write scope."
		}
	case auth.CapParent:
		o.Description = "Needs a parent: a parent's PIN, a parent signed in through the proxy, " +
			"or a service token with the admin scope."
	}
	for _, opt := range opts {
		opt(&o)
	}
	return o
}

// EvenLocked marks a write that a locked screen still takes from anyone:
// signing in with a PIN and signing out again. Every other write on a locked
// screen needs a parent, which is the whole of kid lock, so this is for the
// way in and nothing else.
func EvenLocked() func(*huma.Operation) {
	return func(o *huma.Operation) { o.Metadata[lockedKey] = true }
}

// WorksLocked reports whether an operation was marked EvenLocked.
func WorksLocked(o *huma.Operation) bool {
	marked, _ := o.Metadata[lockedKey].(bool)
	return marked
}

// Status sets the status of a successful answer, such as 201 for a create.
func Status(code int) func(*huma.Operation) {
	return func(o *huma.Operation) { o.DefaultStatus = code }
}

// OwnedBy says an operation belongs to a module other than the one that
// registers it, such as a route the platform registers for one module. A
// module that is switched off does not answer its operations.
func OwnedBy(module string) func(*huma.Operation) {
	return func(o *huma.Operation) { SetModule(o, module) }
}

// Describe adds a paragraph to the operation's description.
func Describe(text string) func(*huma.Operation) {
	return func(o *huma.Operation) {
		if o.Description != "" {
			o.Description += "\n\n"
		}
		o.Description += text
	}
}

// SecuritySchemes are the ways in, as the OpenAPI document names them.
func SecuritySchemes() map[string]*huma.SecurityScheme {
	return map[string]*huma.SecurityScheme{
		schemeDevice: {
			Type: "apiKey", In: "cookie", Name: auth.DeviceCookieName,
			Description: "The device token of an enrolled screen, with the hd_pin cookie beside it once someone has " +
				"entered a PIN.",
		},
		schemeSSO: {
			Type: "apiKey", In: "header", Name: "X-authentik-username",
			Description: "Set by the sign-in proxy, and honored only from it.",
		},
		schemeService: {
			Type: "http", Scheme: "bearer",
			Description: "A service token made in Admin, Devices.",
		},
		schemeParentPIN: {
			Type: "apiKey", In: "header", Name: auth.ParentPINHeader,
			Description: "A parent's PIN, sent with one write from an enrolled screen beside its device token. That " +
				"request alone runs as the parent, with no session opened or ended; a wrong PIN counts toward the " +
				"screen's lock as at sign-in. Refused with 400 on a read and on operations open to anyone or that " +
				"work while locked. Never logged.",
		},
	}
}

// pinKey marks an operation that takes a parent's PIN on the write itself.
const pinKey = "needsPIN"

// NeedsPIN marks a write that a parent's session alone is not enough for:
// at an enrolled screen the request must carry a parent's PIN in
// X-Parent-Pin, which is checked as on any write (a wrong one counts toward
// the screen's lock), even when a parent is already signed in there. Without
// it the answer is the parent_needed 403, which the app answers by asking
// for a PIN and sending the write again. A parent signed in through the
// household's own sign-in (the proxy, which names the person on every
// request and leaves no screen to count guesses on) may make it without a
// PIN. A service token never may. Use it with auth.CapParent, for what must
// not be done by whoever finds a screen a parent left signed in: setting a
// key for an outside system.
func NeedsPIN() func(*huma.Operation) {
	return func(o *huma.Operation) { o.Metadata[pinKey] = true }
}

// TakesPIN reports whether an operation was marked NeedsPIN.
func TakesPIN(o *huma.Operation) bool {
	marked, _ := o.Metadata[pinKey].(bool)
	return marked
}

type freshPINKey struct{}

// WithFreshPIN marks a request whose X-Parent-Pin was checked and opened as
// a parent's. Only the server's authentication calls it.
func WithFreshPIN(ctx context.Context) context.Context {
	return context.WithValue(ctx, freshPINKey{}, true)
}

// FreshPIN reports whether this request carried a parent's PIN that the
// server accepted.
func FreshPIN(ctx context.Context) bool {
	fresh, _ := ctx.Value(freshPINKey{}).(bool)
	return fresh
}
