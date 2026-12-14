package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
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
	ws := WorkerState{Name: name}
	err := db.pool.QueryRow(ctx, `SELECT last_run_at, data FROM worker_state WHERE name = $1`, name).
		Scan(&ws.LastRunAt, &ws.Data)
	if err != nil {
		return WorkerState{}, fmt.Errorf("store: get worker state %q: %w", name, pgErr(err))
	}
	return ws, nil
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
	_, err := db.pool.Exec(ctx, `
		INSERT INTO worker_state (name, last_run_at, data) VALUES ($1, $2, $3)
		ON CONFLICT (name) DO UPDATE SET last_run_at = EXCLUDED.last_run_at, data = EXCLUDED.data`,
		name, lastRunAt, raw)
	if err != nil {
		return fmt.Errorf("store: set worker state %q: %w", name, pgErr(err))
	}
	return nil
}
