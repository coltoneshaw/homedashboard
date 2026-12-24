package kit

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// PlainText is a name, title or note as one line a person reads. It drops
// control characters (Cc: NUL, newline, tab), format characters (Cf: bidi
// overrides and marks, zero width joiners and spaces), line and paragraph
// separators (Zl, Zp) and the replacement character U+FFFD. Bytes that are
// not valid UTF-8 are dropped, not turned into U+FFFD. Then the ends are
// trimmed of space.
//
// It is the widest of the six sets it replaced, so no caller got narrower:
// meals' plainText dropped Cc, Cf and U+FFFD; meals' cleanText, movies'
// plainText and the made boards' cleanBoardName dropped Cc and Cf; idle's
// cleanName dropped Cc, Cf, Zl and Zp; and the secrets' hiddenRune (Cc and
// Cf) is a check that refuses a key rather than cleaning a name, so it stays
// where it is.
func PlainText(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == utf8.RuneError || unicode.IsControl(r) ||
			unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			return -1
		}
		return r
	}, s))
}

// PlainTextMax is PlainText, then at most n characters (runes), then trimmed
// again, so a cut never leaves a space at the end.
func PlainTextMax(s string, n int) string {
	s = PlainText(s)
	if r := []rune(s); len(r) > n {
		s = strings.TrimSpace(string(r[:n]))
	}
	return s
}
