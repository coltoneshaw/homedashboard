package meals

import (
	"strings"
	"unicode"
)

// plainText is a name, title or note as one line a person reads: control and
// format characters (NUL, newline, tab, bidi overrides, zero width) are
// dropped, then it is trimmed. A body's own length limit still applies.
func plainText(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == unicode.ReplacementChar {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(s)
}
