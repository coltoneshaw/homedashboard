package httpapi

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// homeAssistantRoute is one operation the Home Assistant link token may call,
// by its exact method and path.
type homeAssistantRoute struct{ method, path string }

// homeAssistantRoutes is everything the Home Assistant link token reaches
// (docs/house-link.md section 19): the link and the facts a parent ticked.
// Every other operation answers it 403, a new one included. Adding one hands
// it to whatever holds the token, outside the house: it needs a security
// review.
var homeAssistantRoutes = []homeAssistantRoute{
	{method: http.MethodGet, path: "/house/link"},
	{method: http.MethodGet, path: "/house/link/facts"},
}

// notForHomeAssistant is the one refusal of every other operation to the link
// token.
const notForHomeAssistant = "This is not for a Home Assistant token."

// homeAssistantAllows reports whether the link token may call an operation.
func homeAssistantAllows(op *huma.Operation) bool {
	if op == nil {
		return false
	}
	for _, r := range homeAssistantRoutes {
		if r.method == op.Method && r.path == op.Path {
			return true
		}
	}
	return false
}
