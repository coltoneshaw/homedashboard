package httpapi

import (
	"context"
	"errors"
	"fmt"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// awayEvent is what PUT /away tells when away mode is turned on or off.
const awayEvent = "away.changed"

// streamInput is what the event stream reads of its request: the device
// cookie, whoever the request came as. A wall whose browser is also signed in
// at the household's proxy is that person to the rest of the server, and is
// still a wall.
type streamInput struct {
	device string
}

// Resolve reads the device cookie.
func (in *streamInput) Resolve(ctx huma.Context) []error {
	if c, err := huma.ReadCookie(ctx, auth.DeviceCookieName); err == nil {
		in.device = c.Value
	}
	return nil
}

// onAWall is whether a stream opened with this device cookie is a wall's.
func (s *Server) onAWall(ctx context.Context, cookie string) (bool, error) {
	if cookie == "" {
		return false, nil
	}
	device, err := s.db.DeviceByTokenHash(ctx, auth.HashToken(cookie))
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("httpapi: stream device: %w", err)
	}
	return device.Kind == "wall", nil
}

// wallHears is what a wall's stream does with an event. While nobody is away
// that is what any stream does. While away it sends only that away changed and
// that an urgent notice for everyone did, under one name each, so nothing says
// what the family is doing; who opened the stream does not matter.
//
// last ends the stream after the event: away was turned on, and the browser's
// next connection is made as a wall that is away. The state is read for every
// event, since what this copy remembers may be stale after a missed message.
func (s *Server) wallHears(ctx context.Context, opened auth.Identity, e *events.Event) (change *wire.LiveChange, last bool, err error) {
	away, err := s.db.AwayGet(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("httpapi: stream away: %w", err)
	}
	switch {
	case !away.On():
		return s.hears(ctx, opened, e), false, nil
	case e.Parents || e.People != nil:
		return nil, false, nil
	case e.Type == awayEvent:
		return &wire.LiveChange{Type: awayEvent, Topics: []string{"session"}}, true, nil
	case e.Urgent:
		return &wire.LiveChange{Type: "notice.changed", Topics: []string{"notices"}}, false, nil
	}
	return nil, false, nil
}
