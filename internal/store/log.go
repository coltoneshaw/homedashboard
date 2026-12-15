package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// logKeptFor is how far back the log goes.
const logKeptFor = 14 * 24 * time.Hour

// The levels of the log, least first.
const (
	LogDebug = "debug"
	LogInfo  = "info"
	LogWarn  = "warn"
	LogError = "error"
)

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

// LogChange is one thing a log entry changed: the event it added.
type LogChange struct {
	// Did is "added", "changed" or "removed"; "more" for the line that
	// says how many were left out.
	Did string `json:"did"`
	// What is the kind of thing, in a word: "event".
	What string `json:"what"`
	// Name is which one; In is what it belongs to, when that helps.
	Name string `json:"name"`
	In   string `json:"in,omitempty"`
	// How says what about it changed, when that was known.
	How string `json:"how,omitempty"`
}

// LogEntry is one thing the dashboard did: a change made through the API, a
// read of an outside system, a module's own work.
type LogEntry struct {
	ID int64
	// Level is debug (it worked and nothing came of it), info, warn (it was
	// refused) or error (it failed).
	Level string
	// Code is why it did not work, in one word from a fixed list. "" when
	// it did.
	Code string
	// Source is "api", "sync" or "service".
	Source string
	// Module wrote it; Kind is the caller inside the module: an operation's
	// id, "sync". Subject is which thing it was about, when there are
	// several.
	Module, Kind, Subject string
	// Title says what was done; Detail how it went, in a sentence; Error is
	// the error as it was.
	Title, Detail, Error string
	// PersonID is whose thing it was about.
	PersonID *int64
	// Actor is who did it: "system", "person", "device", "token" or
	// "anonymous", with which person and which device when it had them.
	Actor         string
	ActorPersonID *int64
	ActorDeviceID *int64
	// IP is where the request came from, "" outside one.
	IP string
	// RequestID ties it to the request's line in the server's own log.
	RequestID string
	StartedAt time.Time
	TookMs    int64
	Facts     []LogFact
	Steps     []LogStep
	// Changes are what it changed, thing by thing.
	Changes []LogChange
}

// IsOK reports whether it worked.
func (e *LogEntry) IsOK() bool { return e.Level == LogDebug || e.Level == LogInfo }

const logEntryColumns = `id, level, code, source, module, kind, subject, title, detail, error, person_id,
	actor, actor_person_id, actor_device_id, ip, request_id, started_at, took_ms, facts, steps, changes`

func scanLogEntry(row Row) (LogEntry, error) {
	var (
		e                     LogEntry
		facts, steps, changes []byte
	)
	if err := row.Scan(&e.ID, &e.Level, &e.Code, &e.Source, &e.Module, &e.Kind, &e.Subject, &e.Title, &e.Detail, &e.Error,
		&e.PersonID, &e.Actor, &e.ActorPersonID, &e.ActorDeviceID, &e.IP, &e.RequestID, &e.StartedAt, &e.TookMs,
		&facts, &steps, &changes); err != nil {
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
	if json.Unmarshal(changes, &e.Changes) != nil || e.Changes == nil {
		e.Changes = []LogChange{}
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
	changes, err := json.Marshal(append([]LogChange{}, e.Changes...))
	if err != nil {
		return fmt.Errorf("store: log %s.%s: %w", e.Module, e.Kind, err)
	}
	if err := Exec(ctx, db, "prune the log",
		`DELETE FROM log_entries WHERE started_at < $1`, db.Now().Add(-logKeptFor)); err != nil {
		return err
	}
	return Exec(ctx, db, "log "+e.Module+"."+e.Kind, `
		INSERT INTO log_entries
			(level, code, source, module, kind, subject, title, detail, error, person_id,
			 actor, actor_person_id, actor_device_id, ip, request_id, started_at, took_ms, facts, steps, changes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)`,
		e.Level, e.Code, e.Source, e.Module, e.Kind, e.Subject, e.Title, e.Detail, e.Error, e.PersonID,
		e.Actor, e.ActorPersonID, e.ActorDeviceID, e.IP, e.RequestID, e.StartedAt, max(e.TookMs, 0), facts, steps, changes)
}

// LogFilter narrows the log. A zero field does not narrow.
type LogFilter struct {
	Module, Kind, Subject, Source string
	// Levels are the levels let in. Left empty it is everything but
	// debug: the routine is left out until asked for.
	Levels []string
	// Code is one reason for not working.
	Code string
	// Search is words to find in what an entry says.
	Search string
	// Limit is the most entries to return.
	Limit int
}

// LogEntries returns the latest entries of the log, newest first.
func (db *DB) LogEntries(ctx context.Context, f LogFilter) ([]LogEntry, error) {
	levels := f.Levels
	if len(levels) == 0 {
		levels = []string{LogInfo, LogWarn, LogError}
	}
	// The words are matched as they are: % and _ find themselves.
	search := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(f.Search))
	return QueryAll(ctx, db, "list the log", scanLogEntry, `
		SELECT `+logEntryColumns+` FROM log_entries
		WHERE ($1 = '' OR module = $1)
		  AND ($2 = '' OR kind = $2)
		  AND ($3 = '' OR subject = $3)
		  AND ($4 = '' OR source = $4)
		  AND level = ANY($5)
		  AND ($6 = '' OR code = $6)
		  AND ($7 = '' OR title ILIKE '%' || $7 || '%' OR detail ILIKE '%' || $7 || '%' OR error ILIKE '%' || $7 || '%'
		       OR subject ILIKE '%' || $7 || '%' OR kind ILIKE '%' || $7 || '%' OR ip ILIKE '%' || $7 || '%'
		       OR request_id = $7)
		ORDER BY id DESC LIMIT $8`, f.Module, f.Kind, f.Subject, f.Source, levels, f.Code, search, f.Limit)
}
