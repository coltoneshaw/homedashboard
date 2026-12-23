package goals

import (
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// A goal keeps one form of its unit, the plural a parent typed ("pull-ups"),
// so the singular is made from it by a small rule, used only beside exactly
// one: "1 pull-up", never "1 pull-ups".
//
// The rule works on the first word group before " of ", so "glasses of
// water" becomes "glass of water". On the last word of that group:
//   - a word that does not end in s is left alone ("feet", "km");
//   - "ss", "us", "is" and "ies" endings are left as typed: "bonus" and
//     "glass" are already singular, and "ies" cannot be told apart
//     ("berries" is "berry", "cookies" is "cookie");
//   - "sses", "xes", "ches" and "shes" lose "es" ("glasses", "boxes",
//     "lunches", "dishes");
//   - any other word ending in s loses the s ("books", "pull-ups", "lbs").
//
// Words of two letters or fewer are left alone.
func singularUnit(unit string) string {
	head, tail, hasOf := strings.Cut(unit, " of ")
	i := strings.LastIndexByte(head, ' ')
	word := head[i+1:]
	lower := strings.ToLower(word)
	switch {
	case len(word) <= 2 || !strings.HasSuffix(lower, "s"):
		return unit
	case hasSuffixAny(lower, "ss", "us", "is", "ies"):
		return unit
	case hasSuffixAny(lower, "sses", "xes", "ches", "shes"):
		word = word[:len(word)-2]
	default:
		word = word[:len(word)-1]
	}
	out := head[:i+1] + word
	if hasOf {
		out += " of " + tail
	}
	return out
}

// hasSuffixAny reports whether s ends with any of the suffixes.
func hasSuffixAny(s string, suffixes ...string) bool {
	for _, x := range suffixes {
		if strings.HasSuffix(s, x) {
			return true
		}
	}
	return false
}

// unitBeside is the unit as a template reads it: for each "{unit}" the form
// that agrees with the number placeholder just before it, singular beside
// exactly one. A "{unit}" with no number before it stays plural.
func unitBeside(template, unit string, nums map[string]quantity.Quantity) string {
	var b strings.Builder
	rest := template
	for {
		i := strings.Index(rest, "{unit}")
		if i < 0 {
			b.WriteString(rest)
			return b.String()
		}
		word := unit
		if q, ok := numberBefore(rest[:i], nums); ok && q == quantity.Scale {
			word = singularUnit(unit)
		}
		b.WriteString(rest[:i])
		b.WriteString(word)
		rest = rest[i+len("{unit}"):]
	}
}

// numberBefore is the value of the last number placeholder in s.
func numberBefore(s string, nums map[string]quantity.Quantity) (quantity.Quantity, bool) {
	best, at := quantity.Quantity(0), -1
	for key, q := range nums {
		if i := strings.LastIndex(s, key); i > at {
			best, at = q, i
		}
	}
	return best, at >= 0
}
