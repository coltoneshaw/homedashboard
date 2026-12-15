package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// logKeptFor is how far back the log goes.
const logKeptFor = 14 * 24 * time.Hour

// LogFact is one labelled value of a log entry: "Fetched", "12".
type LogFact struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// LogStep is one thing a log entry did on the way: a call it made.
type LogStep struct {
	// Label says what: "GET api.ynab.com/v1/budgets".
	Label string `json:"label"`
	// Result is how it was answered, in a word or a number: "200".
	Result string `json:"result"`
	IsOK   bool   `json:"isOk"`
	TookMs int64  `json:"tookMs"`
	// Note is anything more that was said: the system's reason for a no.
	Note string `json:"note,omitempty"`
}

// LogEntry is one thing the dashboard did on its own.
type LogEntry struct {
	ID int64
	// Module wrote it; Kind is its word for what sort of thing it was, and
	// Subject which of them.
	Module, Kind, Subject string
	// Title says what was done; Detail how it went, in a sentence.
	Title, Detail string
	IsOK          bool
	// IsQuiet marks routine: it worked and nothing came of it.
	IsQuiet   bool
	PersonID  *int64
	StartedAt time.Time
	TookMs    int64
	Facts     []LogFact
	Steps     []LogStep
}

const logEntryColumns = `id, module, kind, subject, title, is_ok, is_quiet, detail, person_id, started_at, took_ms, facts, steps`

func scanLogEntry(row Row) (LogEntry, error) {
	var (
		e            LogEntry
		facts, steps []byte
	)
	if err := row.Scan(&e.ID, &e.Module, &e.Kind, &e.Subject, &e.Title, &e.IsOK, &e.IsQuiet, &e.Detail, &e.PersonID,
		&e.StartedAt, &e.TookMs, &facts, &steps); err != nil {
		return e, err
	}
	// What was kept is what this package wrote; one that does not read back
	// is shown without its parts rather than failing the whole log.
	if json.Unmarshal(facts, &e.Facts) != nil || e.Facts == nil {
		e.Facts = []LogFact{}
	}
	if json.Unmarshal(steps, &e.Steps) != nil || e.Steps == nil {
		e.Steps = []LogStep{}
	}
	return e, nil
}

// LogAdd writes one entry into the log and prunes what is older than the
// log goes back.
func (db *DB) LogAdd(ctx context.Context, e *LogEntry) error {
	facts, err := json.Marshal(append([]LogFact{}, e.Facts...))
	if err != nil {
		return fmt.Errorf("store: log %s.%s: %w", e.Module, e.Kind, err)
	}
	steps, err := json.Marshal(append([]LogStep{}, e.Steps...))
	if err != nil {
		return fmt.Errorf("store: log %s.%s: %w", e.Module, e.Kind, err)
	}
	if err := Exec(ctx, db, "prune the log",
		`DELETE FROM log_entries WHERE started_at < $1`, db.Now().Add(-logKeptFor)); err != nil {
		return err
	}
	return Exec(ctx, db, "log "+e.Module+"."+e.Kind, `
		INSERT INTO log_entries (module, kind, subject, title, is_ok, is_quiet, detail, person_id, started_at, took_ms, facts, steps)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		e.Module, e.Kind, e.Subject, e.Title, e.IsOK, e.IsQuiet, e.Detail, e.PersonID, e.StartedAt, max(e.TookMs, 0), facts, steps)
}

// LogFilter narrows the log. A zero field does not narrow.
type LogFilter struct {
	Module, Kind, Subject string
	// Result is "ok" or "failed".
	Result string
	// Routine lets in the entries marked quiet.
	Routine bool
	// Limit is the most entries to return.
	Limit int
}

// LogEntries returns the latest entries of the log, newest first.
func (db *DB) LogEntries(ctx context.Context, f LogFilter) ([]LogEntry, error) {
	return QueryAll(ctx, db, "list the log", scanLogEntry, `
		SELECT `+logEntryColumns+` FROM log_entries
		WHERE ($1 = '' OR module = $1)
		  AND ($2 = '' OR kind = $2)
		  AND ($3 = '' OR subject = $3)
		  AND ($4 = '' OR ($4 = 'ok') = is_ok)
		  AND ($5 OR NOT is_quiet)
		ORDER BY id DESC LIMIT $6`, f.Module, f.Kind, f.Subject, f.Result, f.Routine, f.Limit)
}
