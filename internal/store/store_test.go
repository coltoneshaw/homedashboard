package store_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// asksPostgresForTheTime matches the ways SQL can read the database's clock.
var asksPostgresForTheTime = regexp.MustCompile(
	`(?i)\b(now\s*\(|current_date\b|current_timestamp\b|current_time\b|clock_timestamp\s*\(|` +
		`statement_timestamp\s*\(|transaction_timestamp\s*\(|localtimestamp\b|localtime\b|timeofday\s*\()`)

// runsSQL is a file outside the store that uses its helpers.
var runsSQL = regexp.MustCompile(`\bstore\.(QueryOne|QueryAll|ExecOne|Exec|ExecCount)\(`)

// TestNoSQLAsksPostgresForTheTime reads every string literal in the store's
// Go files. The store binds its clock's time into every write and every
// comparison with the present; one query that asked Postgres instead would
// disagree with a fixed clock (a PIN session failing its CHECK, a webhook
// that is never due), and would only show up on the day a test ran at the
// wrong moment. It reads a module's queries too, wherever they live.
func TestNoSQLAsksPostgresForTheTime(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	// And every file elsewhere that runs SQL of its own: a module's queries.
	for name, src := range goSources(t) {
		if runsSQL.MatchString(src) {
			files = append(files, filepath.Join("..", name))
		}
	}
	fset := token.NewFileSet()
	literals := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			text, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Errorf("%s: unreadable string literal: %v", fset.Position(lit.Pos()), err)
				return true
			}
			literals++
			if m := asksPostgresForTheTime.FindString(text); m != "" {
				t.Errorf("%s: SQL asks Postgres for the time (%q); bind the clock's time as a parameter instead",
					fset.Position(lit.Pos()), m)
			}
			return true
		})
	}
	if literals < 20 {
		t.Fatalf("read only %d string literals; the test is looking in the wrong directory", literals)
	}
}

// The scan must actually catch what it is there to catch.
func TestTheTimeScanRecognisesEachForm(t *testing.T) {
	t.Parallel()
	for _, sql := range []string{
		`UPDATE t SET updated_at = now()`,
		`SELECT NOW ()`,
		`WHERE due_on <= CURRENT_DATE`,
		`VALUES (current_timestamp)`,
		`SELECT clock_timestamp()`,
		`SELECT localtimestamp`,
	} {
		if !asksPostgresForTheTime.MatchString(sql) {
			t.Errorf("not caught: %s", sql)
		}
	}
	for _, sql := range []string{
		`UPDATE t SET updated_at = $1`,
		`SELECT known_at, snow() FROM t`,
		`WHERE current_date_label = $1`,
	} {
		if asksPostgresForTheTime.MatchString(sql) {
			t.Errorf("caught by mistake: %s", sql)
		}
	}
}

// A store opened on a fixed clock stamps its rows from that clock, however
// far it is from the database's own.
func TestWritesAreStampedFromTheStoreClock(t *testing.T) {
	t.Parallel()
	lastYear := time.Date(2025, time.December, 14, 16, 5, 0, 0, time.UTC)
	clk := clock.Fixed(lastYear)
	db := storetest.OpenAt(t, clk)
	ctx := t.Context()

	person, err := db.PersonCreate(ctx, store.PersonParams{Name: "Ada", Initial: "A", Color: "#112233", Role: "kid", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	if !person.CreatedAt.Equal(lastYear) || !person.UpdatedAt.Equal(lastYear) {
		t.Fatalf("created %v, updated %v; want the store clock's %v", person.CreatedAt, person.UpdatedAt, lastYear)
	}

	clk.Advance(time.Hour)
	person, err = db.PersonUpdate(ctx, person.ID, store.PersonParams{Name: "Ada", Initial: "A", Color: "#112233", Role: "kid", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	if !person.CreatedAt.Equal(lastYear) || !person.UpdatedAt.Equal(lastYear.Add(time.Hour)) {
		t.Fatalf("after an update: created %v, updated %v", person.CreatedAt, person.UpdatedAt)
	}

	// A params struct's own time wins, which is how seeds back-date.
	earlier := lastYear.AddDate(0, -1, 0)
	backdated, err := db.PersonCreate(ctx, store.PersonParams{
		Name: "Bea", Initial: "B", Color: "#445566", Role: "kid", Active: true, CreatedAt: earlier,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !backdated.CreatedAt.Equal(earlier) {
		t.Fatalf("back-dated row created at %v, want %v", backdated.CreatedAt, earlier)
	}
}

func TestInTxCommitsOrRollsBack(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	boom := errors.New("boom")

	err := db.InTx(ctx, func(tx store.Tx) error {
		if _, err := db.StarsApplyTx(ctx, tx, store.StarEntry{Kind: "adjust", Amount: 5}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("InTx returned %v, want the function's error", err)
	}
	if n, _ := db.StarsBalance(ctx); n != 0 {
		t.Fatalf("balance %d after a failed transaction, want 0", n)
	}
	if entries, _ := db.StarsLedgerList(ctx, 10); len(entries) != 0 {
		t.Fatalf("%d ledger entries after a failed transaction", len(entries))
	}

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("the panic should reach the caller")
			}
		}()
		_ = db.InTx(ctx, func(tx store.Tx) error {
			_, _ = db.StarsApplyTx(ctx, tx, store.StarEntry{Kind: "adjust", Amount: 5})
			panic("mid-transaction")
		})
	}()
	if n, _ := db.StarsBalance(ctx); n != 0 {
		t.Fatalf("balance %d after a panic in a transaction, want 0", n)
	}

	err = db.InTx(ctx, func(tx store.Tx) error {
		_, err := db.StarsApplyTx(ctx, tx, store.StarEntry{Kind: "adjust", Amount: 5})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := db.StarsBalance(ctx); n != 5 {
		t.Fatalf("balance %d after a committed transaction, want 5", n)
	}
}

func TestPing(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	if err := db.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
}
