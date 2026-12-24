package kit

import (
	"context"
	"errors"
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

type clientIPKey struct{}

// WithClientIP returns a context that carries the address a request came
// from. The server sets it for every request; nothing else calls this.
func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, clientIPKey{}, ip)
}

// ClientIP is the address the request ctx belongs to came from, or ""
// outside one.
func ClientIP(ctx context.Context) string {
	ip, _ := ctx.Value(clientIPKey{}).(string)
	return ip
}

// Audit is what a request leaves behind for the log as it is served: who it
// turned out to be from, and the error a handler failed with.
type Audit struct {
	// Who is the principal, once the request has been authenticated.
	Who auth.Principal
	// Err is what the handler gave kit.Fail, or what the server failed with
	// before a handler ran.
	Err error
	// Read is set by the server when the request only reads.
	Read bool
	// ParentPIN is set when Who was proven by a parent's PIN sent with this
	// request alone, not by a session.
	ParentPIN bool

	facts facts
}

// ClientLeft says a failure is a reader going away: the request is a read,
// its context is canceled and the failure is that cancel. A real error that
// lands just before the reader leaves is not it, and neither is a write.
func ClientLeft(ctx context.Context, err error) bool {
	audit := AuditOf(ctx)
	return audit != nil && audit.Read &&
		errors.Is(ctx.Err(), context.Canceled) && errors.Is(err, context.Canceled)
}

type auditKey struct{}

// WithAudit returns a context that collects a request's Audit, and the
// Audit. The server calls it once per request.
func WithAudit(ctx context.Context) (context.Context, *Audit) {
	a := &Audit{}
	return context.WithValue(ctx, auditKey{}, a), a
}

// AuditOf is the Audit of the request ctx belongs to, nil outside one.
func AuditOf(ctx context.Context) *Audit {
	a, _ := ctx.Value(auditKey{}).(*Audit)
	return a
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
