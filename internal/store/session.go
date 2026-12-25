package store

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

// lockClass is the first of the two integers of every advisory lock the app
// takes by name (the second is a hash of the name), so these locks sit in a
// space of their own: none of them can be the single-key locks the store
// takes inside a transaction (pg_advisory_xact_lock(hashtext(...))), and
// none can be another program's. Never change it while a copy runs.
const lockClass int32 = 0x68644c4b // "hdLK"

// LockName names an advisory lock. Every name the app locks is a constant
// here, in this one list, so two locks cannot be the same by accident; a new
// one is added to the list.
type LockName string

// The locks. A name that carries something (one per integration) is a
// function that builds it, beside these.
const (
	// LockJobsLeader is held, for as long as its session lives, by the one
	// copy of the server that runs the timer jobs (internal/leader).
	LockJobsLeader LockName = "jobs-leader"
)

// LockPinGuess is the lock a device's PIN guess holds from the moment it is
// admitted until its result is recorded, in every copy of the server, so one
// guess per device is in flight in the whole household (internal/auth).
func LockPinGuess(deviceID int64) LockName {
	return LockName("pin-guess:" + strconv.FormatInt(deviceID, 10))
}

// LockSync is the lock one integration's runs take: one run of a sync or a
// check at a time, across every copy of the server.
func LockSync(integration string) LockName { return "sync:" + LockName(integration) }

// LockMovieAnswer is the turn of one film's yes or no in Movies, held on a
// connection of its own: one call to Seerr per film at a time, on any copy.
func LockMovieAnswer(film int64) LockName {
	return LockName("movies-answer:" + strconv.FormatInt(film, 10))
}

// tryLockSQL takes a lock without waiting. A name is hashed by Postgres
// (hashtext), so the same name is the same lock for every copy. Nothing
// gives one back by name: a lock goes with its connection (Session.Close).
const tryLockSQL = `SELECT pg_try_advisory_lock($1::int4, hashtext($2))`

// sessionConnectTimeout bounds the connect, so a database that does not answer
// does not hold the caller.
const sessionConnectTimeout = 5 * time.Second

// Session is one connection to the database held outside the pool, for what
// belongs to a connection and not to a statement: a session-level advisory
// lock goes away when its connection does, which is exactly "the process
// died". Not safe for concurrent use.
type Session struct {
	conn *pgx.Conn
}

// Session connects to the same database as the pool, as application, which
// shows in pg_stat_activity so an operator can tell the connection apart.
// The caller closes it. The address (it holds the password) is never in an
// error.
func (db *DB) Session(ctx context.Context, application string) (*Session, error) {
	cfg := db.connCfg.Copy()
	cfg.Tracer = nil
	cfg.ConnectTimeout = sessionConnectTimeout
	cfg.RuntimeParams = map[string]string{}
	for k, v := range db.connCfg.RuntimeParams {
		cfg.RuntimeParams[k] = v
	}
	cfg.RuntimeParams["application_name"] = application
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("store: open session %s: %w", application, pgErr(ctx, err))
	}
	return &Session{conn: conn}, nil
}

// TryLock takes the named lock for this session without waiting, and reports
// whether it got it. The lock is held until Close, or until the
// connection ends for any reason.
func (s *Session) TryLock(ctx context.Context, name LockName) (bool, error) {
	var got bool
	if err := s.conn.QueryRow(ctx, tryLockSQL, lockClass, string(name)).Scan(&got); err != nil {
		return false, fmt.Errorf("store: lock %s: %w", name, pgErr(ctx, err))
	}
	return got, nil
}

// Ping reports whether the connection still answers. A session lost to a
// restart, a kill or a network fault fails here.
func (s *Session) Ping(ctx context.Context) error {
	var one int
	if err := s.conn.QueryRow(ctx, `SELECT 1`).Scan(&one); err != nil {
		return fmt.Errorf("store: session ping: %w", pgErr(ctx, err))
	}
	return nil
}

// Close ends the connection, and with it every lock it held.
// ctx's values are kept and its cancel is not: a copy that is shutting down
// still closes cleanly, which is what frees the lock at once.
func (s *Session) Close(ctx context.Context) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sessionConnectTimeout)
	defer cancel()
	_ = s.conn.Close(ctx)
}

// HoldTimeout is how long Hold may take to open its connection and ask.
const HoldTimeout = 5 * time.Second

// Hold takes the named lock for as long as the caller wants it and returns
// the way to give it back. held is false, with nothing to release, when
// another holder has it. The lock lives on a connection opened for it
// outside the pool, so a run that holds one for minutes cannot starve the
// pool, and release closes that connection: whatever happens to the
// caller (a panic with release deferred, an error, a lost unlock), the lock
// never goes back to anyone else's hands still held. At most one connection
// is open per name held at once; syncs take one per integration, a handful.
//
// Opening the connection and asking for the lock together may take
// HoldTimeout; a slow database is an error, never a wait.
func (db *DB) Hold(ctx context.Context, name LockName) (release func(ctx context.Context), held bool, err error) {
	openCtx, cancel := context.WithTimeout(ctx, HoldTimeout)
	defer cancel()
	s, err := db.Session(openCtx, "homedashboard-lock")
	if err != nil {
		return nil, false, err
	}
	got, err := s.TryLock(openCtx, name)
	if err != nil || !got {
		s.Close(ctx)
		return nil, false, err
	}
	return s.Close, true, nil
}
