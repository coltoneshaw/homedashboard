// Package store is the Postgres layer: the connection pool, the migrator and
// every query. Nothing above this package writes SQL.
package store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// connectAttempts and connectBackoff bound the wait for Postgres at startup.
// A process that exits because the database is a few seconds behind it turns
// an ordinary `compose up` into a crash loop.
const (
	connectAttempts = 30
	connectBackoff  = time.Second
)

// ErrNotFound is returned when a lookup matches no row. Callers test for it
// with errors.Is; pgx.ErrNoRows never escapes this package.
var ErrNotFound = errors.New("store: not found")

// DB is a Postgres handle. Safe for concurrent use.
type DB struct {
	pool *pgxpool.Pool
}

// Open connects, waits for the server to answer, and returns a pooled handle.
// It does not migrate; see Migrate.
func Open(ctx context.Context, dsn string, log *slog.Logger) (*DB, error) {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		// Never echo the DSN: it carries the password.
		return nil, fmt.Errorf("store: parse dsn: %w", err)
	}
	if cfg.ConnConfig.ConnectTimeout == 0 {
		cfg.ConnConfig.ConnectTimeout = 2 * connectBackoff
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("store: create pool: %w", err)
	}

	for attempt := 1; ; attempt++ {
		err = pool.Ping(ctx)
		if err == nil {
			break
		}
		if attempt == connectAttempts {
			pool.Close()
			return nil, fmt.Errorf("store: database unreachable after %d attempts: %w", attempt, err)
		}
		log.Warn("waiting for the database", "attempt", attempt, "error", err)
		select {
		case <-ctx.Done():
			pool.Close()
			return nil, fmt.Errorf("store: open: %w", ctx.Err())
		case <-time.After(connectBackoff):
		}
	}
	return &DB{pool: pool}, nil
}

// Close releases every connection.
func (db *DB) Close() { db.pool.Close() }

// Ping reports whether the database answers. The health endpoint calls it.
func (db *DB) Ping(ctx context.Context) error {
	if err := db.pool.Ping(ctx); err != nil {
		return fmt.Errorf("store: ping: %w", err)
	}
	return nil
}
