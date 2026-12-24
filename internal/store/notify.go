package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Notify sends payload to every connection listening on channel, on every
// copy of the app that shares this database. The channel is a fixed name in
// code, never a person's text. Postgres refuses a payload of 8000 bytes or
// more.
func (db *DB) Notify(ctx context.Context, channel, payload string) error {
	return Exec(ctx, db, "notify "+channel, "SELECT pg_notify($1, $2)", channel, payload)
}

// Listen opens a connection of its own, outside the pool, listens on channel
// and calls fn with each payload, in order, until ctx ends or the connection
// breaks. It calls ready once the listen is in force, so a caller can tell
// that nothing sent after that is missed. It always returns an error: ctx's
// when the caller stopped it, otherwise what broke the connection. The
// connection needs a direct session to Postgres: behind a pooler in
// transaction mode a listen is silently lost.
func (db *DB) Listen(ctx context.Context, channel string, ready func(), fn func(payload string)) error {
	cfg := db.connCfg.Copy()
	cfg.Tracer = nil
	cfg.ConnectTimeout = sessionConnectTimeout
	cfg.RuntimeParams = map[string]string{}
	for k, v := range db.connCfg.RuntimeParams {
		cfg.RuntimeParams[k] = v
	}
	cfg.RuntimeParams["application_name"] = listenerName
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		// A connect error names the address and the user: say neither.
		return fmt.Errorf("store: listen %s: %w", channel, quiet(ctx, errConnect))
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	if _, err := conn.Exec(ctx, "LISTEN "+pgx.Identifier{channel}.Sanitize()); err != nil {
		return fmt.Errorf("store: listen %s: %w", channel, quiet(ctx, errLost))
	}
	if ready != nil {
		ready()
	}
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return fmt.Errorf("store: listen %s: %w", channel, quiet(ctx, errLost))
		}
		fn(n.Payload)
	}
}

// listenerName is what the listening connection calls itself in
// pg_stat_activity.
const listenerName = "homedashboard-bus"

var (
	errConnect = errors.New("could not connect")
	errLost    = errors.New("connection lost")
)

// quiet is why a listener ended with nothing the driver said in it: the
// caller's own stop when ctx is done, otherwise the plain reason.
func quiet(ctx context.Context, plain error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return plain
}
