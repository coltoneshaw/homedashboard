package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// WorkerState is what a background job remembers between runs: when it last
// did its work, and whatever it needs to tell "already done" from "due".
type WorkerState struct {
	Name      string
	LastRunAt time.Time
	// Data is a JSON object the job owns.
	Data json.RawMessage
}

// WorkerStateGet returns a job's state, or ErrNotFound when it has never
// stored any.
func (db *DB) WorkerStateGet(ctx context.Context, name string) (WorkerState, error) {
	scan := func(row pgx.Row) (WorkerState, error) {
		ws := WorkerState{Name: name}
		err := row.Scan(&ws.LastRunAt, &ws.Data)
		return ws, err
	}
	return queryOne(ctx, db.pool, fmt.Sprintf("get worker state %q", name), scan,
		`SELECT last_run_at, data FROM worker_state WHERE name = $1`, name)
}

// WorkerStateSet stores a job's state, replacing what was there. data is
// marshalled to JSON; nil stores an empty object.
func (db *DB) WorkerStateSet(ctx context.Context, name string, lastRunAt time.Time, data any) error {
	raw := []byte(`{}`)
	if data != nil {
		var err error
		if raw, err = json.Marshal(data); err != nil {
			return fmt.Errorf("store: set worker state %q: %w", name, err)
		}
	}
	return exec(ctx, db.pool, fmt.Sprintf("set worker state %q", name), `
		INSERT INTO worker_state (name, last_run_at, data) VALUES ($1, $2, $3)
		ON CONFLICT (name) DO UPDATE SET last_run_at = EXCLUDED.last_run_at, data = EXCLUDED.data`,
		name, lastRunAt, raw)
}
