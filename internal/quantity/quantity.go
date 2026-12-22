// Package quantity is one value in whole thousandths: a count, a distance, a
// weight or an amount. Nothing is ever rounded by being stored and no float
// is ever compared. It imports nothing of this module.
package quantity

import (
	"errors"
	"log/slog"
	"math/big"
	"strconv"
	"strings"
)

// Quantity is a value in thousandths. One tick is 1000; 3.2 miles is 3200.
//
// It has no String method, on purpose: a value is written as text only by
// Format, and leaves as a number only by Reveal.
type Quantity int64

// Scale is the thousandths in one whole unit.
const Scale = 1000

// places is how many decimal places a Quantity holds.
const places = 3

// redacted is what a Quantity prints as in a log.
const redacted = "[amount]"

// The two ways Parse says no. Neither repeats what was typed, so a refused
// amount cannot reach a log or a response through its error.
var (
	// ErrTooPrecise is a number with more than three decimal places.
	ErrTooPrecise = errors.New("quantity: more than three decimal places")
	// ErrNotANumber is anything else Parse refuses, a number too large to
	// hold in thousandths among them.
	ErrNotANumber = errors.New("quantity: not a number")
)

// Whole is n whole units.
func Whole(n int64) Quantity { return Quantity(n) * Scale }

// Parse reads an optional leading minus, digits, and at most three decimal
// places: "3.2", "82.5", "-4", "7". It refuses everything else: a fourth
// decimal place (ErrTooPrecise), and an exponent, a currency sign, a
// thousands separator, a plus, any space, the empty string or a value outside
// int64 thousandths (ErrNotANumber).
func Parse(s string) (Quantity, error) {
	unsigned := strings.TrimPrefix(s, "-")
	whole, fraction, hasPoint := strings.Cut(unsigned, ".")
	if !isDigits(whole) || (hasPoint && !isDigits(fraction)) {
		return 0, ErrNotANumber
	}
	if len(fraction) > places {
		return 0, ErrTooPrecise
	}
	// The digits with the point taken out and the places filled are the
	// thousandths, so no arithmetic can round or overflow unnoticed.
	digits := whole + fraction + strings.Repeat("0", places-len(fraction))
	if unsigned != s {
		digits = "-" + digits
	}
	milli, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		// Only the range is left to fail, and the driver's error would
		// repeat the input.
		return 0, ErrNotANumber
	}
	return Quantity(milli), nil
}

// isDigits reports whether s is one or more of the ten ASCII digits.
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// Format is the value with exactly decimals places, 0 to 3 (a value outside
// that range is clamped), rounded half away from zero. It adds no unit and
// no separator, and a value that rounds to nothing has no minus.
func (q Quantity) Format(decimals int) string {
	decimals = min(max(decimals, 0), places)
	// The size as a uint64, so the smallest int64 has one too.
	size := uint64(q) //nolint:gosec // G115: the two's complement is wanted; it is negated below
	if q < 0 {
		size = -size
	}
	drop := uint64(1) // what one unit of the last place kept is, in thousandths
	for range places - decimals {
		drop *= 10
	}
	kept, rest := size/drop, size%drop
	if rest*2 >= drop {
		kept++
	}
	keep := uint64(Scale) / drop // 10 to the power of decimals
	text := strconv.FormatUint(kept/keep, 10)
	if decimals > 0 {
		fraction := strconv.FormatUint(kept%keep, 10)
		text += "." + strings.Repeat("0", decimals-len(fraction)) + fraction
	}
	if q < 0 && kept != 0 {
		text = "-" + text
	}
	return text
}

// FloorTo is the largest multiple of step not above q. A step of zero or less
// is one thousandth. The answer must itself fit in an int64.
func (q Quantity) FloorTo(step Quantity) Quantity {
	if step <= 0 {
		step = 1
	}
	over := q % step
	if over < 0 {
		over += step
	}
	return q - over
}

// CeilTo is the smallest multiple of step not below q. A step of zero or less
// is one thousandth. The answer must itself fit in an int64.
func (q Quantity) CeilTo(step Quantity) Quantity {
	floor := q.FloorTo(step)
	if floor == q {
		return q
	}
	return floor + max(step, 1)
}

// MulDiv is q*num/den rounded toward zero. The product is taken in math/big,
// so it cannot overflow on the way; an answer too large for an int64 is the
// largest or smallest there is. den must not be zero: MulDiv panics on one.
func MulDiv(q Quantity, num, den int64) Quantity {
	if den == 0 {
		panic("quantity: division by zero")
	}
	answer := new(big.Int).Mul(big.NewInt(int64(q)), big.NewInt(num))
	answer.Quo(answer, big.NewInt(den)) // Quo truncates toward zero
	if !answer.IsInt64() {
		if answer.Sign() < 0 {
			return Quantity(-1 << 63)
		}
		return Quantity(1<<63 - 1)
	}
	return Quantity(answer.Int64())
}

// CmpProducts compares a*b with c*d without overflow: -1 when a*b is the
// smaller, 0 when they are equal, 1 when it is the larger.
func CmpProducts(a, b, c, d int64) int {
	left := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	right := new(big.Int).Mul(big.NewInt(c), big.NewInt(d))
	return left.Cmp(right)
}

// LogValue never shows the value, so an amount cannot reach a log.
func (Quantity) LogValue() slog.Value { return slog.StringValue(redacted) }

// Reveal is the value as plain thousandths. It is the one way a Quantity
// becomes a number for the wire.
func (q Quantity) Reveal() int64 { return int64(q) }
