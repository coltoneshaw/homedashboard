package kit

import (
	"errors"

	"github.com/danielgtaylor/huma/v2"
)

// A request that fails validation is answered with where and why, never with
// what was sent: huma puts the value it refused in each detail, and a value
// may be a key a parent typed or a PIN. This holds for every operation, so
// none has to remember it.
func init() {
	build := huma.NewError
	huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
		return build(status, msg, withoutValues(errs)...)
	}
}

// withoutValues is errs with the value taken out of each validation detail.
func withoutValues(errs []error) []error {
	out := make([]error, 0, len(errs))
	for _, err := range errs {
		if detail, ok := errors.AsType[*huma.ErrorDetail](err); ok && detail.Value != nil {
			err = &huma.ErrorDetail{Message: detail.Message, Location: detail.Location}
		}
		out = append(out, err)
	}
	return out
}
