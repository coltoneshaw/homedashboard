package httpapi

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
)

// capKey is where an operation's required capability sits in its metadata.
// The middleware reads it on every request.
const capKey = "cap"

// The names of the security schemes in the OpenAPI document.
const (
	schemeDevice  = "device"
	schemeSSO     = "sso"
	schemeService = "serviceToken"
)

// op builds an operation. It is the only way to build one, so none can be
// registered without saying who may call it:
//
//	huma.Register(api, op("list-people", http.MethodGet, "/people", "The household", "People", auth.CapWall),
//		s.listPeople)
//
// Options adjust the result; status(http.StatusCreated) is the common one.
func op(id, method, path, summary, tag string, need auth.Cap, opts ...func(*huma.Operation)) huma.Operation {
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

// status sets the status of a successful answer, such as 201 for a create.
func status(code int) func(*huma.Operation) {
	return func(o *huma.Operation) { o.DefaultStatus = code }
}

// ownedBy says an operation belongs to a module other than its area's: the
// quick-log on a goal is registered with the to-dos and is the goals
// module's. A module that is switched off does not answer its operations.
func ownedBy(module string) func(*huma.Operation) {
	return func(o *huma.Operation) {
		o.Metadata[moduleKey] = module
		if o.Extensions == nil {
			o.Extensions = map[string]any{}
		}
		o.Extensions[moduleExtension] = module
	}
}

// describe adds a paragraph to the operation's description.
func describe(text string) func(*huma.Operation) {
	return func(o *huma.Operation) {
		if o.Description != "" {
			o.Description += "\n\n"
		}
		o.Description += text
	}
}

func securitySchemes() map[string]*huma.SecurityScheme {
	return map[string]*huma.SecurityScheme{
		schemeDevice: {
			Type: "apiKey", In: "cookie", Name: auth.DeviceCookieName,
			Description: "The device token of an enrolled screen, with the hd_pin cookie beside it once someone has " +
				"entered a PIN.",
		},
		schemeSSO: {
			Type: "apiKey", In: "header", Name: "X-authentik-username",
			Description: "Set by the sign-in proxy, and honoured only from it.",
		},
		schemeService: {
			Type: "http", Scheme: "bearer",
			Description: "A service token made in Admin, Devices.",
		},
	}
}
