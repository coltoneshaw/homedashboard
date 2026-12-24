package store

import (
	"context"
	"encoding/json"
	"errors"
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
	scan := func(row Row) (WorkerState, error) {
		ws := WorkerState{Name: name}
		err := row.Scan(&ws.LastRunAt, &ws.Data)
		return ws, err
	}
	return QueryOne(ctx, db, fmt.Sprintf("get worker state %q", name), scan,
		`SELECT last_run_at, data FROM worker_state WHERE name = $1`, name)
}

// WorkerStateSet stores a job's state, replacing what was there. data is
// marshaled to JSON; nil stores an empty object.
func (db *DB) WorkerStateSet(ctx context.Context, name string, lastRunAt time.Time, data any) error {
	raw := []byte(`{}`)
	if data != nil {
		var err error
		if raw, err = json.Marshal(data); err != nil {
			return fmt.Errorf("store: set worker state %q: %w", name, err)
		}
	}
	return Exec(ctx, db, fmt.Sprintf("set worker state %q", name), `
		INSERT INTO worker_state (name, last_run_at, data) VALUES ($1, $2, $3)
		ON CONFLICT (name) DO UPDATE SET last_run_at = EXCLUDED.last_run_at, data = EXCLUDED.data`,
		name, lastRunAt, raw)
}

// WorkerStateAdvance sets one text field of a job's state to value, unless
// it already is value, in one statement, so two copies of the server doing
// it at once agree on which of them changed it. changed says this call did;
// first says that the job had no state before (this call made it).
func (db *DB) WorkerStateAdvance(ctx context.Context, name string, lastRunAt time.Time, field, value string) (changed, first bool, err error) {
	inserted, err := QueryOne(ctx, db, fmt.Sprintf("advance worker state %q", name), Value[bool], `
		INSERT INTO worker_state (name, last_run_at, data) VALUES ($1, $2, jsonb_build_object($3::text, $4::text))
		ON CONFLICT (name) DO UPDATE SET last_run_at = EXCLUDED.last_run_at, data = EXCLUDED.data
		WHERE worker_state.data ->> $3::text IS DISTINCT FROM $4::text
		RETURNING (xmax = 0)`, name, lastRunAt, field, value)
	if errors.Is(err, ErrNotFound) {
		return false, false, nil // it was already so: another run has done it
	}
	if err != nil {
		return false, false, err
	}
	return true, inserted, nil
}
