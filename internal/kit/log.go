package kit

import (
	"context"
	"log/slog"

	"github.com/coltoneshaw/homedashboard/internal/auth"
)

type requestKey struct{}

// WithRequestID returns a context that carries a request's id. The server
// gives every request one and sends it back as X-Request-Id; nothing else
// calls this.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestKey{}, id)
}

// RequestID is the id of the request ctx belongs to, or "" outside one.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestKey{}).(string)
	return id
}

// Log returns log with what is known about the request ctx belongs to: its
// id, and who is asking. A service logs through it inside a request, so its
// line can be found from the request's line and from the X-Request-Id a
// person reports:
//
//	kit.Log(ctx, s.deps.Log).Warn("the feed is stale", "age", age)
//
// Outside a request (a job, Start) it is log unchanged. Never log a PIN, a
// token, or what a person typed into a private field.
func Log(ctx context.Context, log *slog.Logger) *slog.Logger {
	if id := RequestID(ctx); id != "" {
		log = log.With("request_id", id)
	}
	p := auth.From(ctx)
	if p.Kind != auth.KindNone {
		log = log.With("principal", string(p.Kind))
	}
	if p.PersonID != 0 {
		log = log.With("person_id", p.PersonID)
	}
	if p.DeviceID != 0 {
		log = log.With("device_id", p.DeviceID)
	}
	return log
}
