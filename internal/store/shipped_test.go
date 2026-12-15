package store_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// lockFile lists every migration with the hash of its content. A migration
// that has run on someone's database must never change, or their schema and
// a fresh one silently differ; this is what notices.
const lockFile = "migrations/migrations.lock"

// TestShippedMigrationsNeverChange holds every migration to the content it
// was recorded with. `make migrations-lock` records a new one; it never
// rewrites a line that is already there.
func TestShippedMigrationsNeverChange(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	raw, err := os.ReadFile(lockFile)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	locked := map[string]string{}
	var order []string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if name, sum, ok := strings.Cut(line, "  "); ok {
			locked[name] = sum
			order = append(order, name)
		}
	}

	update := os.Getenv("UPDATE_MIGRATIONS_LOCK") != ""
	seen := map[string]bool{}
	for i, path := range files {
		name := filepath.Base(path)
		seen[name] = true
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(body)
		sum := hex.EncodeToString(hash[:])
		want, known := locked[name]
		switch {
		case known && want != sum:
			t.Errorf("%s has changed since it was recorded. A migration that has shipped is never edited: "+
				"put the change in a new migration. If this one has not left your machine, delete its line from %s "+
				"and run `make migrations-lock`.", name, lockFile)
		case !known && update:
			locked[name] = sum
			order = append(order, name)
		case !known:
			t.Errorf("%s is not recorded: run `make migrations-lock` and commit %s", name, lockFile)
		}
		// Numbered in order with no gap and no number used twice, so two
		// branches that each add "the next one" are caught when they meet.
		if prefix := name[:5]; prefix != strings.Repeat("0", 5-len(itoa(i+1)))+itoa(i+1) {
			t.Errorf("%s: migration %d is numbered %s; numbers run 00001, 00002, ... with none skipped or repeated",
				name, i+1, prefix)
		}
	}
	for name := range locked {
		if !seen[name] {
			t.Errorf("%s is recorded in %s and is gone. A shipped migration is never deleted.", name, lockFile)
		}
	}
	if update && !t.Failed() {
		sort.Strings(order)
		var out strings.Builder
		for _, name := range order {
			out.WriteString(name + "  " + locked[name] + "\n")
		}
		if err := os.WriteFile(lockFile, []byte(out.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}
