// Package store is the Postgres layer: the connection pool, the migrator and
// every query. Nothing above this package writes SQL.
package store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/coltoneshaw/homedashboard/internal/clock"
)

// connectAttempts and connectBackoff bound the wait for Postgres at startup.
// A process that exits because the database is a few seconds behind it turns
// an ordinary `compose up` into a crash loop.
const (
	connectAttempts = 30
	connectBackoff  = time.Second
)

// The errors a caller may test for with errors.Is. Every store method returns
// its errors through pgErr, so these are the whole vocabulary: no pgx
// error and no Postgres code escapes this package.
var (
	// ErrNotFound is returned when a lookup, update or delete matches no row.
	ErrNotFound = errors.New("store: not found")
	// ErrConflict is returned when a unique constraint refuses a write, such
	// as a second person with the same name.
	ErrConflict = errors.New("store: conflict")
	// ErrNameTaken is ErrConflict for a made board whose name another made
	// board has, compared without case: errors.Is(err, ErrConflict) holds too,
	// and a caller that retries a taken key stops on this one.
	ErrNameTaken = fmt.Errorf("%w: name taken", ErrConflict)
	// ErrReferenced is returned when a foreign key refuses a write: deleting
	// a row something still points at, or pointing at a row that is not there.
	ErrReferenced = errors.New("store: still referenced")
	// ErrInsufficientStars is returned when a ledger entry would take the star
	// bank below zero. The CHECK on star_bank is what refuses it.
	ErrInsufficientStars = errors.New("store: not enough stars")
	// ErrInvalid is returned when a CHECK in the schema refuses a value the
	// service should have caught first. A NOT NULL is not one: reaching it
	// means the server left a column out, so it is an opaque error.
	ErrInvalid = errors.New("store: invalid value")
	// ErrColorTaken is returned when a person is given a color another person
	// has. It is also an ErrConflict.
	ErrColorTaken = errors.New("store: color taken")
	// ErrPersonNameTaken is returned when a person is given a name another
	// person has. It is also an ErrConflict.
	ErrPersonNameTaken = errors.New("store: person name taken")
	// ErrDeviceNameTaken is returned when a screen is given a name another
	// live screen has. It is also an ErrConflict.
	ErrDeviceNameTaken = errors.New("store: screen name taken")
	// ErrLocked is returned when a parent would open, or put back to its
	// default, a thing whose rule its module locked to the parents
	// (kit.Show). It is also an ErrConflict.
	ErrLocked = errors.New("store: visibility rule locked")
)

// starBankCheck is the name Postgres gives the CHECK on star_bank.balance.
const starBankCheck = "star_bank_balance_check"

// peopleColorKey is the name Postgres gives the UNIQUE on people.color.
const peopleColorKey = "people_color_key"

// peopleNameKey is the name Postgres gives the UNIQUE on people.name.
const peopleNameKey = "people_name_key"

// devicesNameKey is the unique index on the name of a screen not revoked.
const devicesNameKey = "devices_name_live_key"

// pgErr maps pgx.ErrNoRows and the Postgres constraint codes to the errors
// above. Any other Postgres error, a NOT NULL included, becomes an opaque one
// that carries its SQLSTATE, constraint, table, column and the server's
// message (never bound values or the SQL), so a bad query is findable in the
// log and no driver type leaves the package. A data exception (class 22,
// such as invalid input syntax) has no message: the server quotes the
// offending value in it. Errors that are not
// Postgres's (a canceled context) pass through.
//
// When the caller's own ctx is done, the result wraps the context's error
// whatever the driver called it (Postgres answers a statement it was told
// to stop with SQLSTATE 57014, which is no context error), so a caller can
// tell "the reader left" from a fault. A statement canceled by the server
// while ctx is live gets no such wrap and stays an error. Callers wrap the
// result:
//
//	return fmt.Errorf("store: create person: %w", pgErr(ctx, err))
func pgErr(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	mapped := mapPgErr(err)
	cause := ctx.Err()
	if cause == nil || errors.Is(mapped, cause) || errors.Is(mapped, ErrNotFound) {
		return mapped
	}
	// Postgres's own answers are faults or sentinels in their own right,
	// except the one it gives a statement it was told to stop. Anything else
	// (a closed connection, the pool's refusal) is the cancel's doing.
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code != "57014" {
		return mapped
	}
	return fmt.Errorf("%w: %w", cause, mapped)
}

// mapPgErr is pgErr without the context.
func mapPgErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pg.Code {
		case "23505": // unique_violation
			if pg.ConstraintName == peopleColorKey {
				return fmt.Errorf("%w: %w (%s)", ErrColorTaken, ErrConflict, pg.ConstraintName)
			}
			if pg.ConstraintName == peopleNameKey {
				return fmt.Errorf("%w: %w (%s)", ErrPersonNameTaken, ErrConflict, pg.ConstraintName)
			}
			if pg.ConstraintName == devicesNameKey {
				return fmt.Errorf("%w: %w (%s)", ErrDeviceNameTaken, ErrConflict, pg.ConstraintName)
			}
			return fmt.Errorf("%w (%s)", ErrConflict, pg.ConstraintName)
		case "23P01": // exclusion_violation: two rows that may not overlap
			return fmt.Errorf("%w (%s)", ErrConflict, pg.ConstraintName)
		case "23503", "23001": // foreign_key_violation, restrict_violation
			return fmt.Errorf("%w (%s)", ErrReferenced, pg.ConstraintName)
		case "23514": // check_violation
			if pg.ConstraintName == starBankCheck {
				return ErrInsufficientStars
			}
			return fmt.Errorf("%w (%s)", ErrInvalid, pg.ConstraintName)
		}
		// Includes 23502, not_null_violation: a missing column is our bug.
		if strings.HasPrefix(pg.Code, "22") {
			return fmt.Errorf("store: database error (SQLSTATE %s, constraint %q, table %q, column %q)",
				pg.Code, pg.ConstraintName, pg.TableName, pg.ColumnName)
		}
		return fmt.Errorf("store: database error (SQLSTATE %s, constraint %q, table %q, column %q): %s",
			pg.Code, pg.ConstraintName, pg.TableName, pg.ColumnName, pg.Message)
	}
	return err
}

// DB is a Postgres handle. Safe for concurrent use.
type DB struct {
	pool *pgxpool.Pool
	clk  clock.Clock
	sent *statementCount
	// connCfg is how to reach the same server again, for a Session. It holds the
	// password: it is never logged, printed or put in an error.
	connCfg *pgx.ConnConfig
}

// timeOr is t, or the store clock's now when t is zero. Insert params carry
// an explicit time so seeds can back-date; everything else leaves it zero.
func (db *DB) timeOr(t time.Time) time.Time {
	if t.IsZero() {
		return db.Now()
	}
	return t
}

// Tx is a transaction in progress. Store methods whose name ends in Tx take
// one, so a caller can put several writes (a completion and its star, a spend
// and its redemption) in one commit with InTx.
type Tx struct {
	tx  pgx.Tx
	clk clock.Clock
}

// Now is the instant a write inside the transaction binds: the same clock as
// DB.Now.
func (tx Tx) Now() time.Time { return tx.clk.Now() }

// InTx runs fn in a transaction: committed when fn returns nil, rolled back
// when it returns an error or panics.
func (db *DB) InTx(ctx context.Context, fn func(tx Tx) error) error {
	if mayOnlyRead(ctx) {
		return fmt.Errorf("store: begin: %w", ErrReadOnly)
	}
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("store: begin: %w", pgErr(ctx, err))
	}
	// A rollback after a commit is a no-op, so this covers the error and
	// panic paths without tracking which one happened. The caller's context
	// may be the reason fn failed, and a rollback needs a live one.
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	if err := fn(Tx{tx: tx, clk: db.clk}); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("store: commit: %w", pgErr(ctx, err))
	}
	return nil
}

// Open connects, waits for the server to answer, and returns a pooled handle
// that stamps its writes from clk. It does not migrate; see Migrate.
func Open(ctx context.Context, dsn string, log *slog.Logger, clk clock.Clock) (*DB, error) {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	if clk == nil {
		clk = clock.System()
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		// Never echo the DSN: it carries the password.
		return nil, fmt.Errorf("store: parse dsn: %w", err)
	}
	if cfg.ConnConfig.ConnectTimeout == 0 {
		cfg.ConnConfig.ConnectTimeout = 2 * connectBackoff
	}
	sent := &statementCount{}
	cfg.ConnConfig.Tracer = sent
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
	return &DB{pool: pool, clk: clk, sent: sent, connCfg: cfg.ConnConfig.Copy()}, nil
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

// statementCount counts the statements sent through a pool, as pgx's query
// tracer.
type statementCount struct{ n atomic.Int64 }

// TraceQueryStart counts one statement.
func (c *statementCount) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	c.n.Add(1)
	return ctx
}

// TraceQueryEnd does nothing.
func (c *statementCount) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// Statements is how many statements this handle has sent so far. A test
// reads it before and after a request to hold the cost of a read to a number
// that does not grow with what it is asked about.
func (db *DB) Statements() int64 { return db.sent.n.Load() }
