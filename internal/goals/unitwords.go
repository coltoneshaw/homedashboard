package goals

import (
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// A goal keeps one form of its unit, the plural a parent typed ("pull-ups"),
// so the singular is made from it by a small rule, used only beside exactly
// one: "1 pull-up", never "1 pull-ups".
//
// The rule is narrow on purpose: a wrong word is worse than a plural beside
// one, so a unit it is unsure of stays exactly as typed. It works on the
// word before " of " if there is one, else the last word, and keeps its
// capitals:
//   - a word of two letters or fewer, an all-capital word ("KM"), "lbs",
//     and a word that does not end in s are left as typed;
//   - "ies", "oes", "ves", "ches", "ss", "us" and "is" endings are left as
//     typed ("berries", "potatoes", "loaves", "headaches", "bonus");
//   - "sses", "xes" and "shes" lose "es" ("glasses", "boxes", "dishes");
//   - other "ses" and "zes" endings are left as typed, since "buses" and
//     "quizzes" cannot be told from "cases" and "sizes" by ending alone;
//   - any other "es" loses only the s ("miles", "pages", "times");
//   - any other word ending in s loses the s ("pull-ups", "laps").
func singularUnit(unit string) string {
	head, tail, hasOf := strings.Cut(unit, " of ")
	i := strings.LastIndexByte(head, ' ')
	word := head[i+1:]
	lower := strings.ToLower(word)
	switch {
	case len(word) <= 2 || word == strings.ToUpper(word) || lower == "lbs" || !strings.HasSuffix(lower, "s"):
		return unit
	case hasSuffixAny(lower, "ies", "oes", "ves", "ches", "ss", "us", "is"):
		return unit
	case hasSuffixAny(lower, "sses", "xes", "shes"):
		word = word[:len(word)-2]
	case hasSuffixAny(lower, "ses", "zes"):
		return unit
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
