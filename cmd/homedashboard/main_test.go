package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/webpush"
)

// What push-key prints is a key the server takes, on one line, and a new one
// each time.
func TestPushKeyPrintsAKeyTheServerTakes(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for range 3 {
		var out bytes.Buffer
		if err := pushKey(&out); err != nil {
			t.Fatal(err)
		}
		line, isLine := strings.CutSuffix(out.String(), "\n")
		if !isLine || strings.ContainsAny(line, " \n") {
			t.Fatal("push-key prints more than the key")
		}
		if _, err := webpush.ParseKey(line); err != nil {
			t.Fatalf("the printed key does not parse: %v", err)
		}
		if seen[line] {
			t.Fatal("push-key printed the same key twice")
		}
		seen[line] = true
	}
}
