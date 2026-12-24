package kit

import (
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

const readsKey = "reads"

// Reads marks a POST, PUT or the like that changes nothing: it takes its
// question in a body because the question must not sit in a URL, where an
// access log would keep it. The platform's request audit treats it as a read:
// a 2xx or a 4xx leaves no row in Admin's Logs, and a 5xx is logged as a read
// is, with the path and never the body.
//
// It says why in words and so is also Quiet: a route marked Reads that tells
// or touches a topic is refused when it is built (a write that tells is not a
// read), as is one that is a GET (it needs no mark). Use it for nothing that
// writes a row, and for nothing a parent would want to find in the log.
func Reads(why string) func(*huma.Operation) {
	return func(o *huma.Operation) {
		o.Metadata[readsKey] = why
		o.Metadata[quietKey] = why
	}
}

// IsReads reports whether an operation was marked Reads.
func IsReads(o *huma.Operation) bool {
	why, _ := o.Metadata[readsKey].(string)
	return why != ""
}

// OnlyReads reports whether a request to the operation changes nothing: a
// GET, HEAD or OPTIONS, or a route marked Reads.
func OnlyReads(o *huma.Operation) bool {
	switch o.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return IsReads(o)
}

// checkReads panics when a Reads route cannot be one. Op calls it, so a
// mistake stops the server at start and any test that builds the route.
func checkReads(o *huma.Operation) {
	why, marked := o.Metadata[readsKey].(string)
	if !marked {
		return
	}
	refuse := func(because string) {
		panic(fmt.Sprintf("kit: %s is marked Reads but %s", o.OperationID, because))
	}
	switch {
	case why == "":
		refuse("says no reason")
	case o.Method == http.MethodGet || o.Method == http.MethodHead:
		refuse("is a " + o.Method + ", which is a read already")
	}
	if _, tells := ToldBy(o); tells {
		refuse("tells or touches a topic")
	}
}
