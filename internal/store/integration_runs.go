package store

import (
	"context"
	"time"
)

// runsKeptFor is how far back the fetch log goes.
const runsKeptFor = 14 * 24 * time.Hour

// IntegrationRun is one attempt to reach an outside system.
type IntegrationRun struct {
	ID  int64
	Key string
	// AccountID is whose connection it was; nil for a system the household
	// reaches with a token, and for a connection that has since been
	// forgotten.
	AccountID *int64
	// Cause is "timer", "manual" or "check".
	Cause      string
	StartedAt  time.Time
	FinishedAt time.Time
	// Failure says why it failed, "" when it did not.
	Failure string
	// Fetched is how many things the system sent; Changed is how many rows
	// that added, changed or took away.
	Fetched, Changed int
}

const integrationRunColumns = `id, integration_key, account_id, cause, started_at, finished_at, failure, fetched, changed`

func scanIntegrationRun(row Row) (IntegrationRun, error) {
	var r IntegrationRun
	err := row.Scan(&r.ID, &r.Key, &r.AccountID, &r.Cause, &r.StartedAt, &r.FinishedAt, &r.Failure, &r.Fetched, &r.Changed)
	return r, err
}

// IntegrationRunAdd writes one attempt into the fetch log, finished now,
// and prunes what is older than the log goes back.
func (db *DB) IntegrationRunAdd(ctx context.Context, r IntegrationRun) error {
	if len(r.Failure) > 300 {
		r.Failure = r.Failure[:300]
	}
	now := db.Now()
	if err := Exec(ctx, db, "prune runs of integration "+r.Key,
		`DELETE FROM integration_runs WHERE integration_key = $1 AND started_at < $2`, r.Key, now.Add(-runsKeptFor)); err != nil {
		return err
	}
	return Exec(ctx, db, "log run of integration "+r.Key, `
		INSERT INTO integration_runs (integration_key, account_id, cause, started_at, finished_at, failure, fetched, changed)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		r.Key, r.AccountID, r.Cause, r.StartedAt, now, r.Failure, max(r.Fetched, 0), max(r.Changed, 0))
}

// IntegrationRuns returns an outside system's latest attempts, newest
// first.
func (db *DB) IntegrationRuns(ctx context.Context, key string, limit int) ([]IntegrationRun, error) {
	return QueryAll(ctx, db, "list runs of integration "+key, scanIntegrationRun, `
		SELECT `+integrationRunColumns+` FROM integration_runs
		WHERE integration_key = $1
		ORDER BY id DESC LIMIT $2`, key, limit)
}
