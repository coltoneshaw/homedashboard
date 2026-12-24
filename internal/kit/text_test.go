package kit_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/kit"
)

func TestPlainText(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, in, want string }{
		{"plain", "Pasta night", "Pasta night"},
		{"inner space stays", "a  b", "a  b"},
		{"ends trimmed", "  \t Milk \n", "Milk"},
		{"NUL", "a\x00b", "ab"},
		{"newline and tab", "a\nb\tc\rd", "abcd"},
		{"other control", "a\u0085b\u007fc", "abc"},
		{"bidi override", "a\u202eb\u202cc", "abc"},
		{"bidi isolate and mark", "a\u2066b\u2069\u200fc", "abc"},
		{"zero width joiner", "a\u200db", "ab"},
		{"zero width space", "a\u200bb", "ab"},
		{"byte order mark", "\ufeffa", "a"},
		{"line separator", "a\u2028b", "ab"},
		{"paragraph separator", "a\u2029b", "ab"},
		{"replacement character", "a\ufffdb", "ab"},
		{"invalid UTF-8", "a\xffb\xc3", "ab"},
		{"only hidden", "\u200b\n\u202e", ""},
		{"accents and emoji stay", "Café 🍝", "Café 🍝"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := kit.PlainText(tc.in); got != tc.want {
				t.Errorf("PlainText(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestPlainTextMax(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, in string
		n        int
		want     string
	}{
		{"short", "abc", 5, "abc"},
		{"clipped by runes", "éééé", 2, "éé"},
		{"cut leaves no space", "ab cd", 3, "ab"},
		{"cleaned before clipped", "a\u200bb\u200bc", 2, "ab"},
		{"exact", "abc", 3, "abc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := kit.PlainTextMax(tc.in, tc.n); got != tc.want {
				t.Errorf("PlainTextMax(%q, %d) = %q, want %q", tc.in, tc.n, got, tc.want)
			}
		})
	}
}
