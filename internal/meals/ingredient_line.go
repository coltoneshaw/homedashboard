package meals

import (
	"math/big"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// line is an ingredient line read into its parts.
type line struct {
	Quantity quantity.Quantity
	Unit     string
	Name     string
	Note     string
}

// units maps what a recipe may write for a unit to the name the tables keep
// (the short form the stand-in Mealie and the seed use). Only words that
// cannot be taken for something else are here: a bare "t" or "c" is left out
// because it could be a teaspoon or a tablespoon.
var units = map[string]string{
	"cup": "cup", "cups": "cup",
	"tbsp": "tbsp", "tbsps": "tbsp", "tbs": "tbsp", "tablespoon": "tbsp", "tablespoons": "tbsp",
	"tsp": "tsp", "tsps": "tsp", "teaspoon": "tsp", "teaspoons": "tsp",
	"g": "g", "gram": "g", "grams": "g", "gr": "g",
	"kg": "kg", "kgs": "kg", "kilogram": "kg", "kilograms": "kg",
	"ml": "ml", "milliliter": "ml", "milliliters": "ml", "millilitre": "ml", "millilitres": "ml",
	"l": "l", "liter": "l", "liters": "l", "litre": "l", "litres": "l",
	"oz": "oz", "ounce": "oz", "ounces": "oz",
	"lb": "lb", "lbs": "lb", "pound": "lb", "pounds": "lb",
	"pt": "pint", "pint": "pint", "pints": "pint",
	"qt": "quart", "quart": "quart", "quarts": "quart",
	"gal": "gallon", "gallon": "gallon", "gallons": "gallon",
	"pinch": "pinch", "pinches": "pinch",
	"dash": "dash", "dashes": "dash",
	"clove": "clove", "cloves": "clove",
	"can": "can", "cans": "can",
	"package": "package", "packages": "package", "pkg": "package", "pkgs": "package",
	"bunch": "bunch", "bunches": "bunch",
	"slice": "slice", "slices": "slice",
	"stick": "stick", "sticks": "stick",
	"sprig": "sprig", "sprigs": "sprig",
	"head": "head", "heads": "head",
}

// unicodeFractions are the single-character fractions.
var unicodeFractions = map[rune][2]int64{
	'¼': {1, 4}, '½': {1, 2}, '¾': {3, 4},
	'⅓': {1, 3}, '⅔': {2, 3}, '⅕': {1, 5}, '⅖': {2, 5}, '⅗': {3, 5}, '⅘': {4, 5},
	'⅙': {1, 6}, '⅚': {5, 6}, '⅛': {1, 8}, '⅜': {3, 8}, '⅝': {5, 8}, '⅞': {7, 8},
}

// barred are words that start a name when the line says more than one
// amount ("1 cup plus 2 tbsp", "1 tsp each of ..."); such a line is not read.
var barred = map[string]bool{
	"plus": true, "each": true, "more": true, "minus": true, "to": true, "and": true, "or": true, "total": true,
	// Sizes, times and counts are not a name: "3 inch piece ginger", "2 hours".
	"in": true, "inch": true, "inches": true, "cm": true, "mm": true,
	"degree": true, "degrees": true, "deg": true,
	"minute": true, "minutes": true, "min": true, "mins": true,
	"hour": true, "hours": true, "hr": true, "hrs": true,
	"x": true, "by": true, "×": true,
}

// numberNames are things whose name starts with a number. Without a unit, a
// line that starts with one is left as written ("7 up" is not 7 of "up").
var numberNames = []string{"7 up", "7up", "5 spice", "00 flour", "3 musketeers", "100 grand", "57 sauce", "1000 island", "v8"}

// numberName says whether the line starts with one of numberNames.
func numberName(s string) bool {
	l := strings.ToLower(s)
	for _, n := range numberNames {
		if rest, ok := strings.CutPrefix(l, n); ok {
			if c, _ := utf8.DecodeRuneInString(rest); rest == "" || !unicode.IsLetter(c) {
				return true
			}
		}
	}
	return false
}

// unicodeFractionChars lists every single-character fraction the parser reads.
func unicodeFractionChars() string {
	var b strings.Builder
	for c := range unicodeFractions {
		b.WriteRune(c)
	}
	return b.String()
}

// maybeUnit are letters a recipe may use for a unit (c, T, t) that could mean
// more than one; a line that starts its name with one is not read.
var maybeUnit = map[string]bool{"c": true, "t": true, "tb": true, "ts": true, "cs": true}

// parseLine reads quantity, unit, name and note out of one ingredient line
// that Mealie never parsed. It answers false whenever it is not sure, and
// the caller then keeps the line exactly as written: a wrong amount in a
// recipe is worse than an unscaled line.
//
//   - the line starts with an amount: 2, 1.5, 1/2, 1 1/2, ½, 1½; a range (2-3,
//     2 to 3) is not read;
//   - then a bracket (14 oz) may follow, then a unit from a closed list;
//   - the rest is the name, up to a comma; what follows the comma, and any
//     bracket, is the note;
//   - no name, a digit or a barred word in the name, an unbalanced bracket,
//     a quantity of 0 or past the limit: not read.
func parseLine(text string) (line, bool) {
	s := strings.TrimSpace(text)
	if s == "" {
		return line{}, false
	}
	low, rest, ok := readAmount(s)
	if !ok {
		return line{}, false
	}
	var notes []string
	if _, _, isRange := readRange(rest); isRange {
		return line{}, false
	}
	// The amount ends at a space, a bracket or an attached unit ("250g").
	attached := false
	if rest != "" {
		c, _ := utf8.DecodeRuneInString(rest)
		if !unicode.IsSpace(c) && c != '(' && !unicode.IsLetter(c) {
			return line{}, false
		}
		attached = unicode.IsLetter(c)
	}
	rest = strings.TrimSpace(rest)
	rest, brackets, ok := takeBrackets(rest)
	if !ok {
		return line{}, false
	}
	notes = append(notes, brackets...)

	unit, rest := readUnit(rest)
	if attached && unit == "" {
		return line{}, false
	}
	rest = strings.TrimSpace(rest)
	if w, after, found := strings.Cut(rest, " "); found && strings.EqualFold(w, "of") && unit != "" {
		rest = strings.TrimSpace(after)
	}
	name, after, hasNote := strings.Cut(rest, ",")
	name = strings.TrimSpace(name)
	if hasNote {
		if a := strings.TrimSpace(after); a != "" {
			notes = append(notes, a)
		}
	}
	if name == "" || len([]rune(name)) > 80 || strings.IndexFunc(name, unicode.IsDigit) >= 0 || strings.ContainsAny(name, "+"+unicodeFractionChars()) {
		return line{}, false
	}
	first, _, _ := strings.Cut(strings.ToLower(name), " ")
	// A dot ends an abbreviation ("c.", "in."): it follows the same rule as
	// the bare word, so "c." and "T." are left as written like "c" and "T".
	first = strings.TrimSuffix(first, ".")
	if unit == "" && numberName(s) {
		return line{}, false
	}
	if _, isUnit := units[strings.ToLower(name)]; isUnit || barred[first] || maybeUnit[first] {
		return line{}, false
	}
	n := low.milli()
	if n <= 0 || n > maxQuantity {
		return line{}, false
	}
	return line{Quantity: quantity.Quantity(n), Unit: unit, Name: name, Note: strings.Join(notes, ", ")}, true
}

// frac is an exact amount, so a third is not rounded until it is stored.
type frac struct{ r *big.Rat }

func (f frac) cmp(o frac) int { return f.r.Cmp(o.r) }

// milli is the amount in thousandths, rounded to the nearest, halves up.
func (f frac) milli() int64 {
	x := new(big.Rat).Mul(f.r, big.NewRat(quantity.Scale, 1))
	num, den := x.Num(), x.Denom()
	twice := new(big.Int).Mul(num, big.NewInt(2))
	twice.Add(twice, den)
	twice.Div(twice, new(big.Int).Mul(den, big.NewInt(2)))
	if !twice.IsInt64() {
		return 0
	}
	return twice.Int64()
}

// readAmount reads a leading amount: "1 1/2", "1/2", "1.5", "2", "½", "1½".
func readAmount(s string) (frac, string, bool) {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 {
		if c, size := utf8.DecodeRuneInString(s); unicodeFractions[c][1] != 0 {
			f := unicodeFractions[c]
			return frac{big.NewRat(f[0], f[1])}, s[size:], true
		}
		return frac{}, "", false
	}
	if i > 9 {
		return frac{}, "", false
	}
	whole := s[:i]
	rest := s[i:]
	switch {
	case strings.HasPrefix(rest, "/"):
		den, after := digits(rest[1:])
		if den == "" || den == "0" || len(den) > 4 {
			return frac{}, "", false
		}
		r, ok := new(big.Rat).SetString(whole + "/" + den)
		return frac{r}, after, ok
	case strings.HasPrefix(rest, ".") && len(rest) > 1 && rest[1] >= '0' && rest[1] <= '9':
		d, after := digits(rest[1:])
		if len(d) > 3 {
			return frac{}, "", false
		}
		r, ok := new(big.Rat).SetString(whole + "." + d)
		return frac{r}, after, ok
	}
	n, ok := new(big.Rat).SetString(whole)
	if !ok {
		return frac{}, "", false
	}
	// A mixed number: "1 1/2", "1 ½", "1½".
	tail := strings.TrimLeft(rest, " ")
	if c, size := utf8.DecodeRuneInString(tail); unicodeFractions[c][1] != 0 && (tail == rest || len(rest)-len(tail) == 1) {
		f := unicodeFractions[c]
		return frac{n.Add(n, big.NewRat(f[0], f[1]))}, tail[size:], true
	}
	if len(rest)-len(tail) == 1 {
		num, after := digits(tail)
		if num != "" && strings.HasPrefix(after, "/") {
			den, after2 := digits(after[1:])
			if den != "" && den != "0" && len(num) <= 4 && len(den) <= 4 {
				if fr, ok := new(big.Rat).SetString(num + "/" + den); ok {
					return frac{n.Add(n, fr)}, after2, true
				}
			}
		}
	}
	return frac{n}, rest, true
}

// readRange reads "-3", " - 3", "–3" or " to 3" after an amount: the rest of
// the line and the high end. It is false when there is no range.
func readRange(s string) (string, frac, bool) {
	t := strings.TrimLeft(s, " ")
	switch {
	case strings.HasPrefix(t, "-"), strings.HasPrefix(t, "–"), strings.HasPrefix(t, "—"):
		_, size := utf8.DecodeRuneInString(t)
		t = t[size:]
	case strings.HasPrefix(t, "to "):
		t = t[3:]
	default:
		return s, frac{}, false
	}
	high, rest, ok := readAmount(strings.TrimLeft(t, " "))
	if !ok {
		return s, frac{}, false
	}
	return rest, high, true
}

// digits splits the leading digits off s.
func digits(s string) (run, rest string) {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return s[:i], s[i:]
}

// takeBrackets removes every (...) group from s and returns what was inside
// them. It is false for a bracket that does not close or is nested.
func takeBrackets(s string) (plain string, inside []string, ok bool) {
	var out strings.Builder
	var notes []string
	for {
		open := strings.IndexByte(s, '(')
		closeAt := strings.IndexByte(s, ')')
		if open < 0 {
			if closeAt >= 0 {
				return "", nil, false
			}
			out.WriteString(s)
			return strings.Join(strings.Fields(out.String()), " "), notes, true
		}
		end := strings.IndexByte(s[open:], ')')
		if end < 0 || strings.IndexByte(s[open+1:open+end], '(') >= 0 || closeAt < open {
			return "", nil, false
		}
		out.WriteString(s[:open])
		out.WriteByte(' ')
		if inner := strings.TrimSpace(s[open+1 : open+end]); inner != "" {
			notes = append(notes, inner)
		}
		s = s[open+end+1:]
	}
}

// readUnit reads a unit from the front of s: a word from the closed list, or
// "fl oz". An attached unit ("250g") is read too. It answers the unit the
// tables keep and the rest of the line.
func readUnit(s string) (unit, rest string) {
	word, rest, _ := strings.Cut(s, " ")
	w := strings.ToLower(strings.TrimSuffix(word, "."))
	if w == "fl" || w == "fl." {
		if next, after, _ := strings.Cut(strings.TrimSpace(rest), " "); strings.EqualFold(strings.TrimSuffix(next, "."), "oz") {
			return "fl oz", after
		}
	}
	if u, ok := units[w]; ok {
		return u, rest
	}
	return "", s
}
