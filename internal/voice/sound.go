package voice

import "strings"

// A heard name that is not exactly a family name is matched to the family by
// how it sounds. Speech to text writes a short name as a near-sound: "Ren" for
// Wren, "fee" for Fi, "Joe" for Jo. The method is two small, well known parts
// and no dependency: a cut-down Metaphone key (Lawrence Philips, 1990), which
// drops vowels after the first letter and silent letters ("wr", "kn") and folds
// letters that sound the same ("ph" and "f", "c" and "k"), and the Levenshtein
// distance between two keys. Keys that are equal match; keys of three or more
// sounds also match one apart ("Alec" for Alex). A short key needs an exact
// match, so "Jo" does not match every word that starts with a J.

// sameSound are the letters written as another letter in a key.
var sameSound = map[byte]string{'d': "T", 'q': "K", 'v': "F", 'x': "KS", 'z': "S"}

// soundKey is a word's cut-down Metaphone key: what it sounds like, in capital
// letters, "0" for "th" and "X" for "sh". A word with no letters has none.
func soundKey(word string) string {
	w := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r
		}
		return -1
	}, strings.ToLower(word))
	for _, silent := range []struct{ from, to string }{
		{"wr", "r"}, {"kn", "n"}, {"gn", "n"}, {"pn", "n"}, {"ps", "s"}, {"wh", "w"}, {"x", "s"},
	} {
		if strings.HasPrefix(w, silent.from) {
			w = silent.to + w[len(silent.from):]
			break
		}
	}
	vowel := func(i int) bool { return i >= 0 && i < len(w) && strings.IndexByte("aeiouy", w[i]) >= 0 }
	next := func(i int) byte {
		if i+1 < len(w) {
			return w[i+1]
		}
		return 0
	}
	var key strings.Builder
	add := func(s string) { key.WriteString(s) }
	for i := 0; i < len(w); i++ {
		c := w[i]
		if i > 0 && c == w[i-1] && !vowel(i) {
			continue // a doubled letter is one sound
		}
		switch {
		case vowel(i):
			if i == 0 {
				add("A")
			}
		case c == 'c' && next(i) == 'h', c == 's' && next(i) == 'h':
			add("X")
			i++
		case c == 't' && next(i) == 'h':
			add("0")
			i++
		case c == 'p' && next(i) == 'h':
			add("F")
			i++
		case c == 'g' && next(i) == 'h':
			i++
		case c == 'c' || c == 'g':
			soft := strings.IndexByte("eiy", next(i)) >= 0
			switch {
			case c == 'c' && soft:
				add("S")
			case c == 'g' && soft:
				add("J")
			default:
				add("K")
			}
		case c == 'h' || c == 'w':
			if (i == 0 || !vowel(i-1)) && vowel(i+1) {
				add(strings.ToUpper(string(c)))
			}
		case c == 'b' && i == len(w)-1 && i > 0 && w[i-1] == 'm':
		default:
			if s, ok := sameSound[c]; ok {
				add(s)
			} else {
				add(strings.ToUpper(string(c)))
			}
		}
	}
	return key.String()
}

// distance is the Levenshtein distance between two keys: the fewest letters
// added, dropped or changed to make one the other.
func distance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			change := prev[j-1]
			if a[i-1] != b[j-1] {
				change++
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, change)
		}
		prev = cur
	}
	return prev[len(b)]
}

// soundsLike finds the one family member a heard word sounds like. Two who
// sound like it, or none, is no match: the word is said back, never guessed.
// family must hold only the people the reader may see.
func soundsLike(word string, family []person) (person, bool) {
	heard := soundKey(word)
	if heard == "" {
		return person{}, false
	}
	var found []person
	for _, p := range family {
		name := soundKey(p.Name)
		if name == heard || len(name) >= 3 && len(heard) >= 3 && distance(name, heard) <= 1 {
			found = append(found, p)
		}
	}
	if len(found) != 1 {
		return person{}, false
	}
	return found[0], true
}
