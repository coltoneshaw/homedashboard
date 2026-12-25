package voice

import (
	"strings"
	"testing"
)

var sample = []person{{ID: 1, Name: "Alex"}, {ID: 2, Name: "Jo"}, {ID: 3, Name: "Fi"}, {ID: 4, Name: "Wren"}}

func TestSoundKey(t *testing.T) {
	t.Parallel()
	tests := []struct{ word, want string }{
		{"Wren", "RN"},
		{"Ren", "RN"},
		{"Fi", "F"},
		{"fee", "F"},
		{"Jo", "J"},
		{"Joe", "J"},
		{"Alex", "ALKS"},
		{"Alec", "ALK"},
		{"coffee", "KF"},
		{"Gus", "KS"},
		{"", ""},
		{"42", ""},
	}
	for _, tc := range tests {
		if got := soundKey(tc.word); got != tc.want {
			t.Errorf("soundKey(%q) = %q, want %q", tc.word, got, tc.want)
		}
	}
}

func TestSoundsLike(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, heard string
		family      []person
		want        string
	}{
		{"Ren is Wren", "Ren", sample, "Wren"},
		{"fee is Fi", "fee", sample, "Fi"},
		{"Joe is Jo", "Joe", sample, "Jo"},
		{"Alec is Alex", "Alec", sample, "Alex"},
		{"an exact name still matches", "Wren", sample, "Wren"},
		{"nobody sounds like Gus", "Gus", sample, ""},
		{"two who sound alike are unclear", "fee", append([]person{{ID: 5, Name: "Fay"}}, sample...), ""},
		{"someone the reader may not see is never matched", "Sam", sample, ""},
		{"an empty family matches nobody", "Ren", nil, ""},
		{"no letters matches nobody", "42", sample, ""},
		{"a short key needs an exact key", "Jen", sample, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p, ok := soundsLike(tc.heard, tc.family)
			if got := map[bool]string{true: p.Name}[ok]; got != tc.want {
				t.Errorf("soundsLike(%q) = %q, want %q", tc.heard, got, tc.want)
			}
		})
	}
}

func TestParseGuessesANameBySound(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, say string
		want      string // summary of the one item, "" for unclear
		kind      string
		heard     string // "" when the item is sure
	}{
		{"remind Ren is a guess for Wren", "remind Ren to feed the dog", "Feed the dog for Wren", kindTodo, "Ren"},
		{"Joe has to is a guess for Jo", "Joe has to call grandma", "Call grandma for Jo", kindTodo, "Joe"},
		{"fee needs to is a guess for Fi", "fee needs to tidy up", "Tidy up for Fi", kindTodo, "fee"},
		{"an exact name is sure", "remind Wren to feed the dog", "Feed the dog for Wren", kindTodo, ""},
		{"coffee stays a grocery", "we need coffee", "", kindGrocery, ""},
		{"coffee on the list stays a grocery", "add coffee to the grocery list", "", kindGrocery, ""},
		{"a stranger stays unclear", "remind Gus to feed the dog", "", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			items, unclear := parse(tc.say, 1, sample)
			if tc.kind == "" {
				if len(items) != 0 || len(unclear) != 1 {
					t.Fatalf("items %v unclear %q, want unclear only", items, unclear)
				}
				return
			}
			if len(items) != 1 || items[0].Kind != tc.kind {
				t.Fatalf("items %v unclear %q, want one %s", items, unclear, tc.kind)
			}
			it := items[0]
			if tc.want != "" && it.Summary != tc.want {
				t.Errorf("summary %q, want %q", it.Summary, tc.want)
			}
			if tc.heard != "" && strings.Contains(it.Fields["title"], tc.heard) {
				t.Errorf("title %q carries the heard name %q", it.Fields["title"], tc.heard)
			}
			switch {
			case tc.heard == "" && (it.IsGuess && tc.kind == kindTodo || it.Guessed != nil):
				t.Errorf("guess %v %+v, want sure", it.IsGuess, it.Guessed)
			case tc.heard != "" && (!it.IsGuess || it.Guessed == nil || it.Guessed.Heard != tc.heard):
				t.Errorf("guess %v %+v, want heard %q", it.IsGuess, it.Guessed, tc.heard)
			}
		})
	}
}
