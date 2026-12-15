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

// rawCall is SQL run without one of the four helpers in query.go.
var rawCall = regexp.MustCompile(`\b(pool|tx\.tx)\.(Query|QueryRow|Exec|SendBatch|CopyFrom)\(`)

// selectStar is a query that takes whatever columns the table has today.
var selectStar = regexp.MustCompile(`(?i)\b(SELECT|RETURNING)\s+(\w+\.)?\*`)

func TestEveryQueryGoesThroughTheHelpers(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	// The files that are the machinery itself.
	machinery := map[string]bool{"query.go": true, "store.go": true, "migrate.go": true}
	read := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") || machinery[name] {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		read++
		for i, line := range strings.Split(string(src), "\n") {
			if m := rawCall.FindString(line); m != "" {
				t.Errorf("%s:%d: %s...) runs SQL by hand; use queryOne, queryAll, execOne or exec (docs/sql.md)",
					name, i+1, m)
			}
			if selectStar.MatchString(line) {
				t.Errorf("%s:%d: name the columns (the table's ...Columns constant), never *", name, i+1)
			}
		}
	}
	if read < 10 {
		t.Fatalf("read %d files: the test is not seeing the store", read)
	}
}
