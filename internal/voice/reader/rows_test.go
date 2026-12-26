package reader_test

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestTheScorerAgreesWithScorePyRowByRow holds the Go scorer to score.py on
// every row of the recorded runs, both settings, not only on the tallies.
// scorer/verdicts.json is what score.py said for each row. A failure names
// the run and the row id only, never a row's words.
func TestTheScorerAgreesWithScorePyRowByRow(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(filepath.Join("scorer", "verdicts.json"))
	if err != nil {
		t.Fatal(err)
	}
	var recorded map[string]struct {
		Set      string            `json:"set"`
		Verdicts map[string]string `json:"verdicts"`
	}
	if err := json.Unmarshal(b, &recorded); err != nil {
		t.Fatal(err)
	}
	want := []string{"runs/holdout3.jsonl", "runs/set58.jsonl", "scorer/S-58.jsonl", "scorer/S-holdout3.jsonl"}
	if got := slices.Sorted(maps.Keys(recorded)); !slices.Equal(got, want) {
		t.Fatalf("verdicts.json covers %v, want %v", got, want)
	}
	names := map[string]verdict{"RIGHT": right, "NU": notUnderstood, "WRONG": wrong}
	for _, runPath := range want {
		rec := recorded[runPath]
		t.Run(runPath, func(t *testing.T) {
			t.Parallel()
			got, _, err := scoreRows(filepath.Join(rec.Set, "expected.json"), runPath)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(rec.Verdicts) {
				t.Fatalf("%d rows scored, score.py scored %d", len(got), len(rec.Verdicts))
			}
			for id, name := range rec.Verdicts {
				w, ok := names[name]
				if !ok {
					t.Fatalf("row %s: unknown verdict %q", id, name)
				}
				g, ok := got[id]
				switch {
				case !ok:
					t.Errorf("row %s: not scored, score.py said %s", id, name)
				case g != w:
					t.Errorf("row %s: scored %d, score.py said %s", id, g, name)
				}
			}
		})
	}
}
