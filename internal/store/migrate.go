package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// Migrations are embedded SQL files applied by goose: NNNNN_name.sql carrying
// `-- +goose Up` and `-- +goose Down`. Every migration has a working Down;
// TestMigrationsRollAllTheWayDown proves it with rows in the tables.

//go:embed migrations/*.sql
var migrationFS embed.FS

// MigrationsHash names the embedded migrations by their content: it changes
// when any file is added or edited. The tests' template database is kept
// under it, so a stale one is never cloned.
func MigrationsHash() string {
	h := sha256.New()
	entries, _ := fs.ReadDir(migrationFS, "migrations")
	for _, e := range entries {
		b, _ := fs.ReadFile(migrationFS, "migrations/"+e.Name())
		_, _ = h.Write([]byte(e.Name()))
		_, _ = h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// migrationTimeout bounds a run, including time spent blocked on the session
// lock behind another migrator.
const migrationTimeout = 5 * time.Minute

// MigrationState is one migration and whether it has been applied.
type MigrationState struct {
	Version int64
	Name    string
	Applied bool
}

// withProvider runs fn against a goose provider bound to the embedded
// migrations. The Postgres session lock means two migrators (a deploy
// overlapping a `make migrate`) serialize instead of racing, and the lock dies
// with the connection if a migrator is killed.
func (db *DB) withProvider(
	ctx context.Context,
	log *slog.Logger,
	fn func(context.Context, *goose.Provider) error,
) error {
	sdb := stdlib.OpenDBFromPool(db.pool)
	defer func() { _ = sdb.Close() }()

	p, err := newProvider(sdb, log)
	if err != nil {
		return err
	}
	defer func() { _ = p.Close() }()

	ctx, cancel := context.WithTimeout(ctx, migrationTimeout)
	defer cancel()
	return fn(ctx, p)
}

func newProvider(sdb *sql.DB, log *slog.Logger) (*goose.Provider, error) {
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return nil, fmt.Errorf("store: migration locker: %w", err)
	}
	// goose reads the root of the fs it is handed; given migrationFS whole it
	// finds nothing and says "no migrations found".
	fsys, err := fs.Sub(migrationFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("store: embedded migrations: %w", err)
	}
	opts := []goose.ProviderOption{goose.WithSessionLocker(locker), goose.WithVerbose(false)}
	if log != nil {
		opts = append(opts, goose.WithSlog(log.With("component", "goose")))
	}
	p, err := goose.NewProvider(goose.DialectPostgres, sdb, fsys, opts...)
	if err != nil {
		return nil, fmt.Errorf("store: migration provider: %w", err)
	}
	return p, nil
}

// logResults reports each migration that ran with its duration, including the
// ones that succeeded ahead of a failure: those say what state the database
// was left in.
func logResults(log *slog.Logger, results []*goose.MigrationResult) {
	if log == nil {
		return
	}
	for _, r := range results {
		attrs := []any{
			"version", r.Source.Version,
			"migration", r.Source.Path,
			"direction", r.Direction,
			"duration", r.Duration.Round(time.Millisecond),
		}
		if r.Error != nil {
			log.Error("migration failed", append(attrs, "error", r.Error)...)
			continue
		}
		log.Info("migration applied", attrs...)
	}
}

// Migrate applies every pending migration and returns how many ran. Safe to
// re-run and safe to run concurrently.
func (db *DB) Migrate(ctx context.Context, log *slog.Logger) (int, error) {
	var applied int
	err := db.withProvider(ctx, log, func(ctx context.Context, p *goose.Provider) error {
		results, err := p.Up(ctx)
		logResults(log, results)
		applied = len(results)
		if err != nil {
			return fmt.Errorf("store: migrate up: %w", err)
		}
		return nil
	})
	return applied, err
}

// MigrateDown rolls back exactly one migration. A down migration destroys data
// by definition, so "undo the last one" and "unwind everything" are separate
// calls that cannot be reached by the same keystroke.
func (db *DB) MigrateDown(ctx context.Context, log *slog.Logger) error {
	return db.withProvider(ctx, log, func(ctx context.Context, p *goose.Provider) error {
		result, err := p.Down(ctx)
		if result != nil {
			logResults(log, []*goose.MigrationResult{result})
		}
		if err != nil {
			return fmt.Errorf("store: migrate down: %w", err)
		}
		return nil
	})
}

// MigrateDownTo unwinds to a specific version. Pass 0 to empty the schema.
func (db *DB) MigrateDownTo(ctx context.Context, log *slog.Logger, version int64) error {
	return db.withProvider(ctx, log, func(ctx context.Context, p *goose.Provider) error {
		results, err := p.DownTo(ctx, version)
		logResults(log, results)
		if err != nil {
			return fmt.Errorf("store: migrate down to %d: %w", version, err)
		}
		return nil
	})
}

// MigrationStatus lists every embedded migration and whether it is applied.
func (db *DB) MigrationStatus(ctx context.Context) ([]MigrationState, error) {
	var out []MigrationState
	err := db.withProvider(ctx, nil, func(ctx context.Context, p *goose.Provider) error {
		statuses, err := p.Status(ctx)
		if err != nil {
			return fmt.Errorf("store: migration status: %w", err)
		}
		out = make([]MigrationState, 0, len(statuses))
		for _, s := range statuses {
			out = append(out, MigrationState{
				Version: s.Source.Version,
				Name:    s.Source.Path,
				Applied: s.State == goose.StateApplied,
			})
		}
		return nil
	})
	return out, err
}

// HasPending reports whether any migration has not been applied. The server
// checks it at startup so a stale schema fails by name rather than in whatever
// query first touches a missing column.
func (db *DB) HasPending(ctx context.Context) (bool, error) {
	var pending bool
	err := db.withProvider(ctx, nil, func(ctx context.Context, p *goose.Provider) error {
		var err error
		pending, err = p.HasPending(ctx)
		if err != nil {
			return fmt.Errorf("store: check pending migrations: %w", err)
		}
		return nil
	})
	return pending, err
}

// SchemaAtBuild reports whether the database is at exactly this binary's
// newest migration. The background jobs ask it before each run, because the
// schema can move under a running server (seed with --reset unwinds it and
// builds it again) and a job must not read a column that is not there yet.
// It is one small query: the jobs ask it on every tick.
func (db *DB) SchemaAtBuild(ctx context.Context) (bool, error) {
	known, err := buildVersion()
	if err != nil {
		return false, err
	}
	applied, err := QueryOne(ctx, db, "read schema version", Value[int64],
		`SELECT coalesce(max(version_id), 0) AS version FROM goose_db_version WHERE is_applied`)
	if err != nil {
		return false, err
	}
	return applied == known, nil
}

// buildVersion is the newest migration this binary carries.
var buildVersion = sync.OnceValues(func() (int64, error) {
	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return 0, fmt.Errorf("store: embedded migrations: %w", err)
	}
	var newest int64
	for _, e := range entries {
		v, ok := migrationVersion(e.Name())
		if ok {
			newest = max(newest, v)
		}
	}
	if newest == 0 {
		return 0, errors.New("store: no embedded migrations")
	}
	return newest, nil
})

// migrationVersion reads the number in front of a migration's file name.
func migrationVersion(name string) (int64, bool) {
	num, _, found := strings.Cut(name, "_")
	if !found || !strings.HasSuffix(name, ".sql") {
		return 0, false
	}
	v, err := strconv.ParseInt(num, 10, 64)
	return v, err == nil
}

// ErrSchemaAhead is what CheckSchemaNotAhead returns, wrapped in a
// *SchemaAheadError, when the database has migrations this binary lacks.
var ErrSchemaAhead = errors.New("store: the database schema is newer than this build")

// SchemaAheadError says which versions are in play. It matches ErrSchemaAhead.
type SchemaAheadError struct {
	// Database is the newest migration the database has applied.
	Database int64
	// Binary is the newest migration this binary carries.
	Binary int64
}

func (e *SchemaAheadError) Error() string {
	return fmt.Sprintf("store: the database schema is at version %d but this build only knows up to %d: "+
		"run the newer image, or migrate down to %d with its homedashboard-migrate down first",
		e.Database, e.Binary, e.Binary)
}

// Is makes errors.Is(err, ErrSchemaAhead) hold.
func (e *SchemaAheadError) Is(target error) bool { return target == ErrSchemaAhead }

// CheckSchemaNotAhead returns a *SchemaAheadError when the database has applied
// a migration newer than any this binary carries, as after a rollback to an
// older image. Such a binary would run on a schema it does not understand.
// An older or equal schema is not its business: HasPending covers that.
func (db *DB) CheckSchemaNotAhead(ctx context.Context) error {
	return db.withProvider(ctx, nil, func(ctx context.Context, p *goose.Provider) error {
		applied, err := p.GetDBVersion(ctx)
		if err != nil {
			return fmt.Errorf("store: read schema version: %w", err)
		}
		var known int64
		for _, s := range p.ListSources() {
			known = max(known, s.Version)
		}
		if applied > known {
			return &SchemaAheadError{Database: applied, Binary: known}
		}
		return nil
	})
}
