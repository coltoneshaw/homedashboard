package store_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// These two tests hold the store to docs/sql.md: one reads the schema the
// migrations make, the other the store's own source. A module's tables and
// queries are checked the day they land, with nothing to register.

var snakeCase = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)

func TestEveryTableFollowsTheScheme(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	tables, problems := schemeProblems(t, db)
	if tables < 10 {
		t.Fatalf("read %d tables: the test is not seeing the schema", tables)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// TestTheSchemeIsEnforced makes a table that breaks each rule and expects
// each to be named, so the test above cannot go quiet without anyone
// noticing.
func TestTheSchemeIsEnforced(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	err := db.ExecForTest(t.Context(), `
		CREATE TABLE wrongs (
			id          SERIAL PRIMARY KEY,
			label       VARCHAR(20),
			note        TEXT,
			seen        TIMESTAMP,
			happened_at DATE,
			price       NUMERIC(8, 2),
			is_done     BOOLEAN,
			extra       JSON,
			person_id   BIGINT,
			owner       BIGINT REFERENCES people (id)
		);
		CREATE TABLE keyless (name TEXT CHECK (length(name) < 9));
		CREATE INDEX quick ON wrongs (note)`)
	if err != nil {
		t.Fatal(err)
	}
	_, problems := schemeProblems(t, db)
	got := strings.Join(problems, "\n")
	for _, want := range []string{
		"wrongs.id: id is BIGINT", "wrongs.label: words are TEXT", "wrongs.note: TEXT has a CHECK",
		"wrongs.seen: an instant is TIMESTAMPTZ", "wrongs.happened_at: a column named",
		"wrongs.price: an amount is whole units", "wrongs.is_done: a yes-or-no is NOT NULL",
		"wrongs.extra: JSON is JSONB", "wrongs.person_id: a BIGINT ..._id points at a row",
		"wrongs.owner: a column that REFERENCES", "keyless: every table has a PRIMARY KEY",
		"index quick on wrongs",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("nothing said %q", want)
		}
	}
	if len(problems) != 12 {
		t.Errorf("%d problems, want 12:\n%s", len(problems), got)
	}
}

// schemeProblems reads the schema and returns how many tables it saw and
// everything in them that docs/sql.md rules out.
func schemeProblems(t *testing.T, db *store.DB) (int, []string) {
	t.Helper()
	ctx := t.Context()
	var problems []string
	say := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	const ours = `table_schema = 'public' AND table_name <> 'goose_db_version'`

	cols, err := db.RowsForTest(ctx, `
		SELECT table_name::text, column_name::text, data_type::text, is_nullable::text, is_identity::text,
			COALESCE(identity_generation, '')::text
		FROM information_schema.columns WHERE `+ours+` ORDER BY table_name, ordinal_position`)
	if err != nil {
		t.Fatal(err)
	}
	// The columns a CHECK, a primary key or a foreign key is about.
	constrained := func(kind string) map[string]bool {
		rows, err := db.RowsForTest(ctx, `
			SELECT DISTINCT c.conrelid::regclass::text || '.' || a.attname::text
			FROM pg_constraint c
			JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = ANY (c.conkey)
			WHERE c.contype = $1 AND c.connamespace = 'public'::regnamespace`, kind)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for _, r := range rows {
			out[r[0]] = true
		}
		return out
	}
	checked, primary, foreign := constrained("c"), constrained("p"), constrained("f")

	tables := map[string]bool{}
	for _, c := range cols {
		table, col, kind, nullable, identity, generation := c[0], c[1], c[2], c[3] == "YES", c[4] == "YES", c[5]
		name := table + "." + col
		tables[table] = true
		if !snakeCase.MatchString(table) || !snakeCase.MatchString(col) {
			say("%s: names are lower_snake_case", name)
		}
		isTime := strings.HasSuffix(col, "_at") || strings.HasSuffix(col, "_until")
		switch kind {
		case "timestamp with time zone":
			if !isTime {
				say("%s: an instant is named ..._at or ..._until", name)
			}
		case "timestamp without time zone", "time with time zone":
			say("%s: an instant is TIMESTAMPTZ; a time of day is TIME", name)
		case "character varying", "character":
			say("%s: words are TEXT with a CHECK on their length, never VARCHAR", name)
		case "json":
			say("%s: JSON is JSONB", name)
		case "jsonb":
			if !checked[name] {
				say("%s: JSONB has a CHECK on its size and, for an object, on jsonb_typeof", name)
			}
		case "real", "double precision", "numeric", "money":
			say("%s: an amount is whole units in an INT or BIGINT (cents, grams), never a fraction", name)
		case "boolean":
			if nullable {
				say("%s: a yes-or-no is NOT NULL; a third answer is a kind, not a NULL", name)
			}
		case "text":
			if !checked[name] && !primary[name] && !foreign[name] && !strings.HasSuffix(col, "_hash") {
				say("%s: TEXT has a CHECK (a length, a pattern or a list), so the schema refuses what the API would", name)
			}
		}
		if isTime && kind != "timestamp with time zone" {
			say("%s: a column named ..._at or ..._until is TIMESTAMPTZ", name)
		}
		if col == "id" {
			auto := kind == "bigint" && identity && generation == "ALWAYS"
			// A table of one row pins it with a SMALLINT id and CHECK (id = 1).
			if single := kind == "smallint" && checked[name]; !auto && !single {
				say("%s: id is BIGINT GENERATED ALWAYS AS IDENTITY", name)
			}
		}
		if kind == "bigint" && col != "id" && strings.HasSuffix(col, "_id") && !foreign[name] {
			say("%s: a BIGINT ..._id points at a row, so it REFERENCES it", name)
		}
		if foreign[name] && !strings.HasSuffix(col, "_id") && !strings.HasSuffix(col, "_key") {
			say("%s: a column that REFERENCES another table is named ..._id or ..._key", name)
		}
	}
	seen := len(tables)

	withKey, err := db.RowsForTest(ctx, `
		SELECT conrelid::regclass::text FROM pg_constraint
		WHERE contype = 'p' AND connamespace = 'public'::regnamespace`)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range withKey {
		delete(tables, r[0])
	}
	for table := range tables {
		say("%s: every table has a PRIMARY KEY", table)
	}

	// An index made by hand says whose it is and what it is for.
	indexes, err := db.RowsForTest(ctx, `
		SELECT i.tablename::text, i.indexname::text FROM pg_indexes i
		WHERE i.schemaname = 'public' AND i.tablename <> 'goose_db_version'
		  AND NOT EXISTS (SELECT 1 FROM pg_constraint c WHERE c.conname = i.indexname)`)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range indexes {
		table, index := r[0], r[1]
		if !strings.HasPrefix(index, table+"_") || (!strings.HasSuffix(index, "_idx") && !strings.HasSuffix(index, "_key")) {
			say("index %s on %s: name it %s_<what>_idx, or _key when it is unique", index, table, table)
		}
	}
	sort.Strings(problems)
	return seen, problems
}

// rawCall is SQL run on the pool or a transaction directly.
var rawCall = regexp.MustCompile(`\b(pool|tx\.tx)\.(Query|QueryRow|Exec|SendBatch|CopyFrom)\(`)

// selectStar is a query that takes whatever columns the table has today.
var selectStar = regexp.MustCompile(`(?i)\b(SELECT|RETURNING)\s+(\w+\.)?\*`)

// usesTheDriver is a file that could run SQL without the helpers.
var usesTheDriver = regexp.MustCompile(`"github\.com/jackc/(pgx|pgconn)|"database/sql"`)

// goSources returns every non-test Go file under internal/, by its path
// from there.
func goSources(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir("..", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel("..", path)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = string(src)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) < 60 {
		t.Fatalf("read %d files: the test is not seeing the code", len(out))
	}
	return out
}

// TestEveryQueryGoesThroughTheHelpers reads every package. SQL is run only
// by the helpers in query.go, whoever wrote it: this package for the
// platform's tables, a module for its own.
func TestEveryQueryGoesThroughTheHelpers(t *testing.T) {
	t.Parallel()
	// The only places the driver may be named: the store's machinery, the
	// tests' scratch databases.
	driver := map[string]bool{
		"store/query.go": true, "store/store.go": true, "store/migrate.go": true, "store/session.go": true, "store/notify.go": true,
		"storetest/storetest.go": true,
	}
	for name, src := range goSources(t) {
		if usesTheDriver.MatchString(src) && !driver[name] {
			t.Errorf("%s imports the database driver; run SQL with store.QueryOne, QueryAll, ExecOne or Exec (docs/sql.md)", name)
		}
		for i, line := range strings.Split(src, "\n") {
			if m := rawCall.FindString(line); m != "" && !driver[name] {
				t.Errorf("%s:%d: %s...) runs SQL by hand; use the store's helpers (docs/sql.md)", name, i+1, m)
			}
			if selectStar.MatchString(line) {
				t.Errorf("%s:%d: name the columns (the table's ...Columns constant), never *", name, i+1)
			}
		}
	}
}

// platformTables are the tables the platform owns and only the store writes
// and reads. A module asks the store (db.StarsApplyTx) and keeps what it needs
// of them in its own tables, never a JOIN.
var platformTables = regexp.MustCompile(`\b(star_ledger|star_bank|star_rules)\b`)

// listTables is SQL that reads or writes the platform's lists.
var listTables = regexp.MustCompile(`\b(FROM|JOIN|INTO|UPDATE|TABLE|USING)\s+(lists|list_items)\b|\blist_items\b`)

// Only the store touches the lists' tables: every module and every route
// reads and writes a list through kit.Lists (docs/lists.md).
func TestOnlyTheStoreTouchesLists(t *testing.T) {
	t.Parallel()
	for name, src := range goSources(t) {
		if strings.HasPrefix(name, "store/") || strings.HasPrefix(name, "storetest/") {
			continue
		}
		for i, line := range strings.Split(src, "\n") {
			if m := listTables.FindString(line); m != "" {
				t.Errorf("%s:%d: %q touches a list's table; use kit.Lists (docs/lists.md)", name, i+1, m)
			}
		}
	}
}

// A module's SQL never names a platform table (docs/sql.md section 1).
func TestAModuleNeverNamesAPlatformTable(t *testing.T) {
	t.Parallel()
	for name, src := range goSources(t) {
		if strings.HasPrefix(name, "store/") || strings.HasPrefix(name, "storetest/") || !strings.HasSuffix(name, "/queries.go") {
			continue
		}
		for i, line := range strings.Split(src, "\n") {
			if m := platformTables.FindString(line); m != "" {
				t.Errorf("%s:%d: names %s, a platform table; ask the store for it, never JOIN (docs/sql.md)", name, i+1, m)
			}
		}
	}
}
