package reader_test

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The bar a reader must meet on the set of 58 at 8 threads (t770's bar.txt),
// and on a fresh set no more than one row worse than the setting it replaces.
const (
	barRight      = 53
	barWrong      = 2
	barMedian     = 3.0
	barWorst      = 8.0
	barFreshSlack = 1
)

var (
	hashLine   = regexp.MustCompile(`^(\S+) sha256 ([0-9a-f]{64})$`)
	scoredLine = regexp.MustCompile(`^(runs/\S+\.jsonl) on (sets/\S+): (\d+) right, (\d+) not understood, (\d+) wrong$`)
	timeLine   = regexp.MustCompile(`^Median (\d+\.\d+) s, worst (\d+\.\d+) s`)
	freshLine  = regexp.MustCompile(`^Fresh set: (sets/\S+), against (\d+) right for the setting it replaced$`)
)

// TestTheScoreHoldsTheReaderAsItShips is the lock: what the reader is given,
// the sets and the recorded runs are each named in score.txt by hash, and the
// recorded runs, scored again here, give what score.txt says and meet the bar.
// No model runs: a change to the instruction, the grammar or the model needs
// a new measured run, recorded in runs/ with a new score.txt.
func TestTheScoreHoldsTheReaderAsItShips(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("score.txt")
	if err != nil {
		t.Fatal(err)
	}
	named := map[string]string{}
	scored := map[string][]string{}
	var median, worst float64
	var fresh []string
	for line := range strings.SplitSeq(string(b), "\n") {
		if m := hashLine.FindStringSubmatch(line); m != nil {
			named[m[1]] = m[2]
		}
		if m := scoredLine.FindStringSubmatch(line); m != nil {
			scored[m[2]] = m[1:]
		}
		if m := timeLine.FindStringSubmatch(line); m != nil {
			median, _ = strconv.ParseFloat(m[1], 64)
			worst, _ = strconv.ParseFloat(m[2], 64)
		}
		if m := freshLine.FindStringSubmatch(line); m != nil {
			fresh = m[1:]
		}
	}

	t.Run("every file is named by its hash", func(t *testing.T) {
		t.Parallel()
		var here []string
		err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if strings.HasSuffix(path, ".go") || path == "score.txt" || path == "README.md" {
				return nil
			}
			here = append(here, filepath.ToSlash(path))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range here {
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(got)
			if want, ok := named[path]; !ok {
				t.Errorf("score.txt does not name %s: a changed reader needs a new run and score", path)
			} else if hex.EncodeToString(sum[:]) != want {
				t.Errorf("%s is not what was measured: a changed reader needs a new run and score", path)
			}
		}
		for path := range named {
			if !slices.Contains(here, path) {
				t.Errorf("score.txt names %s, which is not here", path)
			}
		}
	})

	t.Run("the recorded runs score what score.txt says", func(t *testing.T) {
		t.Parallel()
		if len(scored) == 0 {
			t.Fatal("score.txt scores no run")
		}
		for set, m := range scored {
			got, walls, err := scoreRun(filepath.Join(set, "expected.json"), m[0])
			if err != nil {
				t.Fatal(err)
			}
			want := m[2] + " right, " + m[3] + " not understood, " + m[4] + " wrong"
			if got.String() != want {
				t.Errorf("%s on %s: scored %s, score.txt says %s", m[0], set, got, want)
			}
			if set != "sets/set58" {
				continue
			}
			if got.right < barRight || got.wrong > barWrong {
				t.Errorf("set of 58: %s is under the bar of %d right and at most %d wrong", got, barRight, barWrong)
			}
			slices.Sort(walls)
			if len(walls) != 58 {
				t.Fatalf("set of 58: %d timed rows", len(walls))
			}
			med := (walls[28] + walls[29]) / 2
			top := walls[len(walls)-1]
			if med > barMedian || top > barWorst {
				t.Errorf("set of 58: median %.3f s, worst %.2f s; the bar is %.0f s and %.0f s", med, top, barMedian, barWorst)
			}
			if math.Abs(med-median) > 0.01 || math.Abs(top-worst) > 0.01 {
				t.Errorf("set of 58: median %.3f s, worst %.2f s; score.txt says %.2f and %.2f", med, top, median, worst)
			}
		}
		if _, ok := scored["sets/set58"]; !ok {
			t.Error("score.txt does not score the set of 58")
		}
	})

	t.Run("the fresh set is no more than one row worse", func(t *testing.T) {
		t.Parallel()
		if fresh == nil {
			t.Fatal("score.txt names no fresh set")
		}
		m, ok := scored[fresh[0]]
		if !ok {
			t.Fatalf("score.txt does not score the fresh set %s", fresh[0])
		}
		now, _ := strconv.Atoi(m[2])
		before, _ := strconv.Atoi(fresh[1])
		if now < before-barFreshSlack {
			t.Errorf("fresh set %s: %d right against %d before", fresh[0], now, before)
		}
	})
}
