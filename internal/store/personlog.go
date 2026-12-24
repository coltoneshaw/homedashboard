package store

import (
	"context"
	"errors"
	"time"
)

// PersonLogEntry is one thing that happened for a person: their log.
type PersonLogEntry struct {
	ID       int64
	PersonID int64
	At       time.Time
	// Module is whose write or notice it came from; Kind is what happened,
	// in that module's word ("done", "spent").
	Module string
	Kind   string
	// Title is the sentence the screen shows, made on the server.
	Title string
	// ActorID is who did it, nil for the wall with nobody signed in or the
	// system.
	ActorID *int64
	// Audience is AudienceEveryone, AudienceParents or AudiencePerson.
	Audience string
	// Thing is the visibility thing it is about, "" for none.
	Thing string
	// LinkModule and LinkKey name what the screen opens, "" for nothing.
	LinkModule string
	LinkKey    string
}

const personLogColumns = `id, person_id, happened_at, module, kind, title, actor_id, audience,
	COALESCE(thing, ''), COALESCE(link_module, ''), COALESCE(link_key, '')`

func scanPersonLogEntry(row Row) (PersonLogEntry, error) {
	var e PersonLogEntry
	err := row.Scan(&e.ID, &e.PersonID, &e.At, &e.Module, &e.Kind, &e.Title, &e.ActorID, &e.Audience,
		&e.Thing, &e.LinkModule, &e.LinkKey)
	return e, err
}

// PersonLogAdd writes entries, in one transaction. An entry with no At is now.
// ErrReferenced when a person does not exist.
func (db *DB) PersonLogAdd(ctx context.Context, entries []PersonLogEntry) error {
	if len(entries) == 0 {
		return nil
	}
	now := db.Now()
	return db.InTx(ctx, func(tx Tx) error {
		for i := range entries {
			e := entries[i]
			if e.At.IsZero() {
				e.At = now
			}
			if e.Audience == "" {
				e.Audience = AudienceEveryone
			}
			err := Exec(ctx, tx, "add log entry", `
				INSERT INTO person_log_entries (person_id, happened_at, module, kind, title, actor_id, audience, thing,
					link_module, link_key, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''), NULLIF($9, ''), NULLIF($10, ''), $11)`,
				e.PersonID, e.At, e.Module, e.Kind, e.Title, e.ActorID, e.Audience, e.Thing,
				e.LinkModule, e.LinkKey, now)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// PersonLogList reads up to limit of a person's entries, newest first, with an
// id below before (0 for the newest), and not older than since. Entries are
// in the order they were written: ids rise with time. Any id works as
// before, one that never was included, so a cursor tells a reader nothing.
func (db *DB) PersonLogList(ctx context.Context, personID, before int64, since time.Time, limit int) ([]PersonLogEntry, error) {
	return QueryAll(ctx, db, "list log", scanPersonLogEntry, `
		SELECT `+personLogColumns+` FROM person_log_entries
		WHERE person_id = $1 AND happened_at >= $2 AND ($3::bigint = 0 OR id < $3)
		ORDER BY id DESC
		LIMIT $4`, personID, since, before, limit)
}

// PersonLogSince reads a person's entries after an instant that someone other
// than the person did: what is new to them. Newest first, at most limit; a
// before above 0 reads only entries older than that id, to read on.
func (db *DB) PersonLogSince(ctx context.Context, personID, before int64, after time.Time, limit int) ([]PersonLogEntry, error) {
	return QueryAll(ctx, db, "list new log", scanPersonLogEntry, `
		SELECT `+personLogColumns+` FROM person_log_entries
		WHERE person_id = $1 AND happened_at > $2 AND (actor_id IS NULL OR actor_id <> $1)
		  AND ($4 = 0 OR id < $4)
		ORDER BY id DESC
		LIMIT $3`, personID, after, limit, before)
}

// PersonLogSeen says when a person last looked at their own log, and false when
// they never have.
func (db *DB) PersonLogSeen(ctx context.Context, personID int64) (time.Time, bool, error) {
	at, err := QueryOne(ctx, db, "get log seen", Value[time.Time], `
		SELECT seen_at FROM person_log_seens WHERE person_id = $1`, personID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return time.Time{}, false, nil
		}
		return time.Time{}, false, err
	}
	return at, true, nil
}

// PersonLogSeenSet moves when a person last looked at their log forward to at,
// never back, and returns where it stands. ErrReferenced when the person
// does not exist.
func (db *DB) PersonLogSeenSet(ctx context.Context, personID int64, at time.Time) (time.Time, error) {
	return QueryOne(ctx, db, "set log seen", Value[time.Time], `
		INSERT INTO person_log_seens (person_id, seen_at, updated_at) VALUES ($1, $2, $3)
		ON CONFLICT (person_id) DO UPDATE
		SET seen_at = GREATEST(person_log_seens.seen_at, EXCLUDED.seen_at), updated_at = EXCLUDED.updated_at
		RETURNING seen_at`, personID, at, db.Now())
}

// PersonLogPurge deletes up to limit entries older than before, the oldest first,
// and says how many it deleted.
func (db *DB) PersonLogPurge(ctx context.Context, before time.Time, limit int) (int, error) {
	return ExecCount(ctx, db, "purge log", `
		DELETE FROM person_log_entries WHERE id IN (
			SELECT id FROM person_log_entries WHERE happened_at < $1 ORDER BY happened_at, id LIMIT $2)`, before, limit)
}
