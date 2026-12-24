package kit

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
)

// Where the mark sits in an operation's metadata, and its name in the
// OpenAPI document.
const (
	sameKey       = "sameForEveryone"
	sameExtension = "x-same-for-everyone"
)

// SameForEveryone marks a read whose answer is the same for every reader of
// a screen: the wall with nobody on it, each child, each parent, kid lock on
// or off. The weather is; anything a visibility rule, a PIN or the reader's
// role can change is not. A screen keeps such an answer on screen when the
// person signed in changes, and drops every other answer at once.
//
// It says the answer is the same, not that it never changes: the read is
// still refetched on its topics. The headers are not changed by it: no Vary,
// no shared cache. A test reads every marked route as each kind of reader,
// with visibility rules set, and refuses one whose status or body differs.
// The mark is refused at start on anything but a GET that a wall may read,
// and on a route with a parameter that names a person. A handler that reads
// the reader in its body (kit.Actor, kit.Sees, the role) is not seen at
// start: only the test catches it, by its answer.
func SameForEveryone() func(*huma.Operation) {
	return func(o *huma.Operation) { o.Metadata[sameKey] = true }
}

// IsSameForEveryone reports whether an operation was marked SameForEveryone.
func IsSameForEveryone(o *huma.Operation) bool {
	marked, _ := o.Metadata[sameKey].(bool)
	return marked
}

// CheckSame panics when an operation is marked SameForEveryone and cannot
// be: it is not a GET, it needs more than a wall, or one of its path or
// query parameters names a person. It also names the mark in the OpenAPI
// document, which is how the screens know it. The platform calls it for
// every operation once all are registered, when their parameters are known.
func CheckSame(o *huma.Operation) {
	if !IsSameForEveryone(o) {
		return
	}
	refuse := func(why string) {
		panic(fmt.Sprintf("kit: %s is marked SameForEveryone but %s", o.OperationID, why))
	}
	if o.Method != http.MethodGet {
		refuse("is not a GET")
	}
	if need, _ := CapOf(o); need != auth.CapPublic && need != auth.CapWall {
		refuse("needs more than a wall")
	}
	for _, p := range o.Parameters {
		if p == nil || (p.In != "path" && p.In != "query") {
			continue
		}
		name := strings.ToLower(p.Name)
		if strings.Contains(name, "person") || strings.Contains(name, "people") || name == "who" ||
			name == "for" || name == "kid" || name == "child" {
			refuse("its parameter " + p.Name + " names a person")
		}
	}
	if strings.Contains(strings.ToLower(o.Path), "/me") || strings.Contains(strings.ToLower(o.Path), "person") {
		refuse("its path names a person")
	}
	if o.Extensions == nil {
		o.Extensions = map[string]any{}
	}
	o.Extensions[sameExtension] = true
}
