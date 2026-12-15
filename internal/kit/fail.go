package kit

import (
	"context"
	"errors"
	"log/slog"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Fail is the one mapping from an error to an HTTP answer. A handler that
// wants a different sentence checks the error first and returns its own huma
// error; everything else goes through here, so a 500 never carries its cause.
func Fail(ctx context.Context, log *slog.Logger, err error) error {
	var refused home.Refused
	var status huma.StatusError
	switch {
	case errors.As(err, &refused):
		return huma.Error409Conflict(refused.Msg)
	case errors.As(err, &status):
		// Already an HTTP answer, from a helper such as parseDate.
		return err
	case errors.Is(err, home.ErrForbidden):
		return huma.Error403Forbidden("You cannot see or change this.")
	case errors.Is(err, store.ErrNotFound):
		return huma.Error404NotFound("Not found")
	case errors.Is(err, store.ErrConflict):
		return huma.Error409Conflict("That name is already taken")
	case errors.Is(err, store.ErrReferenced):
		return huma.Error409Conflict("Still in use")
	case errors.Is(err, store.ErrInsufficientStars):
		return huma.Error409Conflict("Not enough stars yet")
	}
	p := auth.From(ctx)
	log.Error("request failed", "error", err, "principal", string(p.Kind))
	return huma.Error500InternalServerError("internal error")
}
