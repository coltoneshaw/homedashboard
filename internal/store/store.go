// Package store is the Postgres layer: the connection pool, the migrator and
// every query. Nothing above this package writes SQL.
package store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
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

// Note is one row of the sample notes table.
type Note struct {
	ID        int64
	Body      string
	CreatedAt time.Time
}

// ListNotes returns every note, newest first.
func (db *DB) ListNotes(ctx context.Context) ([]Note, error) {
	rows, err := db.pool.Query(ctx,
		`SELECT id, body, created_at FROM notes ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("store: list notes: %w", err)
	}
	notes, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Note])
	if err != nil {
		return nil, fmt.Errorf("store: list notes: %w", err)
	}
	return notes, nil
}

// CreateNote inserts a note and returns it as stored.
func (db *DB) CreateNote(ctx context.Context, body string) (Note, error) {
	var n Note
	err := db.pool.QueryRow(ctx,
		`INSERT INTO notes (body) VALUES ($1) RETURNING id, body, created_at`, body,
	).Scan(&n.ID, &n.Body, &n.CreatedAt)
	if err != nil {
		return Note{}, fmt.Errorf("store: create note: %w", err)
	}
	return n, nil
}

// DeleteNote removes a note. ErrNotFound when there was nothing to remove.
func (db *DB) DeleteNote(ctx context.Context, id int64) error {
	tag, err := db.pool.Exec(ctx, `DELETE FROM notes WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("store: delete note: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
