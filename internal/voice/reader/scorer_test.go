package reader_test

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The scorer is score.py from the measuring run (t770), line for line.
// A verdict is right, not understood or wrong, best first.
type verdict int

const (
	right verdict = iota
	notUnderstood
	wrong
)

// tally is how many rows of a set came out each way.
type tally struct{ right, notUnderstood, wrong int }

func (t tally) String() string {
	return fmt.Sprintf("%d right, %d not understood, %d wrong", t.right, t.notUnderstood, t.wrong)
}

var (
	numberWords = map[string]float64{"a": 1, "one": 1, "two": 2, "three": 3, "four": 4, "couple": 2, "dozen": 12}
	unitWords   = map[string]string{"pound": "lb", "pounds": "lb", "lbs": "lb", "lb": "lb", "gallons": "gallon", "bags": "bag"}
	stopWords   = map[string]bool{"the": true, "a": true, "an": true, "to": true, "of": true, "and": true, "some": true, "her": true, "his": true, "my": true}
	people      = map[string]string{"alex": "P1", "jo": "P2", "fi": "P3", "wren": "P4"}
	letters     = regexp.MustCompile(`[a-z]+`)
)

func stem(w string) string {
	switch {
	case strings.HasSuffix(w, "oes"):
		return w[:len(w)-2]
	case strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss"):
		return w[:len(w)-1]
	}
	return w
}

func words(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range letters.FindAllString(strings.ToLower(s), -1) {
		if !stopWords[w] {
			out[stem(w)] = true
		}
	}
	return out
}

func within(key, of map[string]bool) bool {
	for w := range key {
		if !of[w] {
			return false
		}
	}
	return true
}

// item is one proposed item, kept as raw fields so the key count and the
// lengths are what the reader sent.
type item map[string]json.RawMessage

func (it item) text(k string) string {
	raw, ok := it[k]
	if !ok || string(raw) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return string(raw)
}

// number is score.py's num(): nil for none, else the quantity as a number.
func (it item) number(k string) *float64 {
	raw, ok := it[k]
	if !ok || string(raw) == "null" || string(raw) == `""` {
		return nil
	}
	var f float64
	if json.Unmarshal(raw, &f) == nil {
		return &f
	}
	s := it.text(k)
	if f, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
		return &f
	}
	if f, ok := numberWords[strings.ToLower(s)]; ok {
		return &f
	}
	return nil
}

// proposal is what the reader answered for one row.
type proposal struct {
	Items []item `json:"items"`
}

// want is one expected item: ["g", name, qty?, unit?] or ["t", title, person].
type want []json.RawMessage

func (w want) str(i int) string {
	var s string
	_ = json.Unmarshal(w[i], &s)
	return s
}

func matches(got item, w want) bool {
	kind := "todo"
	if w.str(0) == "g" {
		kind = "grocery"
	}
	if got.text("kind") != kind {
		return false
	}
	key := words(w.str(1))
	if kind == "grocery" {
		if !within(key, words(got.text("name"))) {
			return false
		}
		if len(w) > 2 {
			var qty float64
			if err := json.Unmarshal(w[2], &qty); err != nil {
				return false
			}
			if n := got.number("quantity"); n == nil || *n != qty {
				return false
			}
			if len(w) > 3 {
				u := strings.ToLower(got.text("unit"))
				if m, ok := unitWords[u]; ok {
					u = m
				} else {
					u = stem(u)
				}
				wu := w.str(3)
				if m, ok := unitWords[wu]; ok {
					wu = m
				}
				if u != wu {
					return false
				}
			}
		}
		return true
	}
	person := strings.ToLower(w.str(2))
	alias := person
	if p, ok := people[person]; ok {
		alias = strings.ToLower(p)
	}
	got2 := strings.ToLower(got.text("person"))
	return within(key, words(got.text("title"))) && (got2 == person || got2 == alias)
}

// serverOK is what the server itself would refuse before a person sees it.
func serverOK(p proposal) bool {
	if len(p.Items) > 12 {
		return false
	}
	limits := map[string]int{"name": 80, "unit": 20, "title": 120}
	for _, it := range p.Items {
		kind := it.text("kind")
		if kind != "grocery" && kind != "todo" || len(it) > 8 {
			return false
		}
		for k, n := range limits {
			if utf8.RuneCountInString(it.text(k)) > n {
				return false
			}
		}
		switch kind {
		case "grocery":
			if it.text("name") == "" {
				return false
			}
		case "todo":
			if it.text("title") == "" {
				return false
			}
			switch it.text("person") {
			case "speaker", "P1", "P2", "P3", "P4":
			default:
				return false
			}
		}
	}
	return true
}

// alternatives reads one expected answer: "R" or a list of alternatives, each
// "R" or a list of wants. A nil alternative is a refusal.
func alternatives(raw json.RawMessage) ([][]want, error) {
	var r string
	if json.Unmarshal(raw, &r) == nil {
		if r != "R" {
			return nil, fmt.Errorf("expected %q is not R", r)
		}
		return [][]want{nil}, nil
	}
	var list []json.RawMessage
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("expected answer: %w", err)
	}
	out := make([][]want, 0, len(list))
	for _, a := range list {
		if json.Unmarshal(a, &r) == nil && r == "R" {
			out = append(out, nil)
			continue
		}
		var ws []want
		if err := json.Unmarshal(a, &ws); err != nil {
			return nil, fmt.Errorf("alternative: %w", err)
		}
		if len(ws) == 0 {
			return nil, fmt.Errorf("alternative with no items")
		}
		out = append(out, ws)
	}
	return out, nil
}

func score(alts [][]want, p *proposal) verdict {
	if p == nil {
		return notUnderstood
	}
	if !serverOK(*p) {
		return wrong
	}
	best := wrong
	for _, alt := range alts {
		r := wrong
		if alt == nil {
			if len(p.Items) == 0 {
				r = right
			}
		} else {
			left := append([]item(nil), p.Items...)
			hit := 0
			for _, w := range alt {
				for i, g := range left {
					if matches(g, w) {
						left = append(left[:i], left[i+1:]...)
						hit++
						break
					}
				}
			}
			switch {
			case len(left) > 0:
				r = wrong
			case hit == len(alt):
				r = right
			default:
				r = notUnderstood
			}
		}
		best = min(best, r)
	}
	return best
}

// run is one recorded answer: the row, how long it took and what came back.
type run struct {
	ID       string          `json:"id"`
	Wall     float64         `json:"wall"`
	Proposal json.RawMessage `json:"proposal"`
}

// scoreRun scores a recorded run against a set's expected answers, every row
// of the set, as score.py does: a row with no answer is not understood.
func scoreRun(expectedPath, runPath string) (tally, []float64, error) {
	var t tally
	rows, walls, err := scoreRows(expectedPath, runPath)
	if err != nil {
		return t, nil, err
	}
	for _, v := range rows {
		switch v {
		case right:
			t.right++
		case notUnderstood:
			t.notUnderstood++
		case wrong:
			t.wrong++
		}
	}
	return t, walls, nil
}

// scoreRows is each row's verdict, by row id, and every answer's time.
func scoreRows(expectedPath, runPath string) (map[string]verdict, []float64, error) {
	b, err := os.ReadFile(expectedPath)
	if err != nil {
		return nil, nil, fmt.Errorf("reader: %w", err)
	}
	var expected map[string]json.RawMessage
	if err := json.Unmarshal(b, &expected); err != nil {
		return nil, nil, fmt.Errorf("reader: %s: %w", expectedPath, err)
	}
	b, err = os.ReadFile(runPath)
	if err != nil {
		return nil, nil, fmt.Errorf("reader: %w", err)
	}
	runs := map[string]run{}
	var walls []float64
	for line := range strings.SplitSeq(strings.TrimSpace(string(b)), "\n") {
		var r run
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return nil, nil, fmt.Errorf("reader: %s: %w", runPath, err)
		}
		runs[r.ID] = r
		walls = append(walls, r.Wall)
	}
	rows := make(map[string]verdict, len(expected))
	for id, raw := range expected {
		alts, err := alternatives(raw)
		if err != nil {
			return nil, nil, fmt.Errorf("reader: %s row %s: %w", expectedPath, id, err)
		}
		var p *proposal
		if r, ok := runs[id]; ok && len(r.Proposal) > 0 && string(r.Proposal) != "null" {
			p = &proposal{}
			if err := json.Unmarshal(r.Proposal, p); err != nil {
				return nil, nil, fmt.Errorf("reader: %s row %s: %w", runPath, id, err)
			}
		}
		rows[id] = score(alts, p)
	}
	return rows, walls, nil
}
