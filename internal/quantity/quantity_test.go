package quantity

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"math/big"
	"os"
	"strings"
	"testing"
)

// table is testdata/cases.json: the rows the web helper's test reads too
// (web/src/lib/quantity.test.ts), so the two sides cannot drift.
type table struct {
	Format []struct {
		Milli    int64  `json:"milli"`
		Decimals int    `json:"decimals"`
		Text     string `json:"text"`
	} `json:"format"`
	Parse []struct {
		Text    string `json:"text"`
		Milli   *int64 `json:"milli"`
		Refused bool   `json:"refused"`
	} `json:"parse"`
}

// cases reads the shared table, and refuses one that proves nothing.
func cases(t *testing.T) table {
	t.Helper()
	raw, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows table
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows.Format) == 0 || len(rows.Parse) == 0 {
		t.Fatal("testdata/cases.json has no rows")
	}
	for _, row := range rows.Parse {
		if row.Refused == (row.Milli != nil) {
			t.Fatalf("parse row %q must have a milli or be refused, not both", row.Text)
		}
	}
	return rows
}

func TestParseAndFormat(t *testing.T) {
	t.Parallel()
	t.Run("quantity_parse_and_format", func(t *testing.T) {
		t.Parallel()
		rows := cases(t)
		for _, row := range rows.Format {
			if got := Quantity(row.Milli).Format(row.Decimals); got != row.Text {
				t.Errorf("Quantity(%d).Format(%d) = %q, want %q", row.Milli, row.Decimals, got, row.Text)
			}
		}
		for _, row := range rows.Parse {
			got, err := Parse(row.Text)
			switch {
			case row.Refused && err == nil:
				t.Errorf("Parse(%q) = %d, want it refused", row.Text, got.Reveal())
			case row.Refused && !errors.Is(err, ErrNotANumber) && !errors.Is(err, ErrTooPrecise):
				t.Errorf("Parse(%q) failed with %v, want one of the two sentinels", row.Text, err)
			case !row.Refused && err != nil:
				t.Errorf("Parse(%q) failed: %v", row.Text, err)
			case !row.Refused && got.Reveal() != *row.Milli:
				t.Errorf("Parse(%q) = %d, want %d", row.Text, got.Reveal(), *row.Milli)
			}
		}

		// The rows the spec names, held here as well so that an edit to the
		// table cannot quietly drop one.
		if q, err := Parse("3.2"); err != nil || q != 3200 || q.Format(1) != "3.2" {
			t.Errorf(`"3.2" should be 3200 and format back at one place: %d, %v`, q.Reveal(), err)
		}
		if Whole(1) != 1000 || Scale != 1000 {
			t.Error("one tick is 1000")
		}
		if q, err := Parse("82.5"); err != nil || q != 82500 {
			t.Errorf(`"82.5" should be 82500: %d, %v`, q.Reveal(), err)
		}
		for _, bad := range []string{"1.2345", "1e3", " 1", "1 ", "1,000", "$5", "+1", ""} {
			if _, err := Parse(bad); err == nil {
				t.Errorf("Parse(%q) should fail", bad)
			}
		}
		if Quantity(2500).Format(0) != "3" || Quantity(-2500).Format(0) != "-3" {
			t.Error("half rounds away from zero on both sides of zero")
		}

		// Which sentinel: only digits with a fourth place are too precise.
		if _, err := Parse("1.2345"); !errors.Is(err, ErrTooPrecise) {
			t.Errorf(`Parse("1.2345") = %v, want ErrTooPrecise`, err)
		}
		for _, bad := range []string{"1.234x", "$1.2345", "1e3", "", "9223372036854775.808"} {
			if _, err := Parse(bad); !errors.Is(err, ErrNotANumber) {
				t.Errorf("Parse(%q) = %v, want ErrNotANumber", bad, err)
			}
		}

		// The ends of int64 thousandths, which a JavaScript number cannot
		// hold and the shared table therefore leaves out.
		ends := []struct {
			text  string
			milli int64
		}{
			{"9223372036854775.807", math.MaxInt64},
			{"-9223372036854775.808", math.MinInt64},
		}
		for _, end := range ends {
			q, err := Parse(end.text)
			if err != nil || q.Reveal() != end.milli {
				t.Errorf("Parse(%q) = %d, %v", end.text, q.Reveal(), err)
			}
			if got := Quantity(end.milli).Format(3); got != end.text {
				t.Errorf("Quantity(%d).Format(3) = %q, want %q", end.milli, got, end.text)
			}
		}
		if got := Quantity(math.MinInt64).Format(0); got != "-9223372036854776" {
			t.Errorf("the smallest value at no places = %q", got)
		}
	})
}

func TestSteps(t *testing.T) {
	t.Parallel()
	t.Run("quantity_steps", func(t *testing.T) {
		t.Parallel()
		rows := []struct {
			q, step, floor, ceil Quantity
		}{
			{7142, 100, 7100, 7200},
			{1090, 1000, 1000, 2000},
			{111111, 1000, 111000, 112000},
			{2000, 1000, 2000, 2000}, // already a multiple
			{0, 1000, 0, 0},
			{7142, 0, 7142, 7142}, // a step of zero is one thousandth
			{7142, -5, 7142, 7142},
			{-7142, 0, -7142, -7142},
			{-7142, 100, -7200, -7100}, // below zero, floor is still downward
			{-1000, 1000, -1000, -1000},
			{1, 1000, 0, 1000},
			{-1, 1000, -1000, 0},
		}
		for _, row := range rows {
			if got := row.q.FloorTo(row.step); got != row.floor {
				t.Errorf("%d floored to %d = %d, want %d", row.q.Reveal(), row.step.Reveal(), got.Reveal(), row.floor.Reveal())
			}
			if got := row.q.CeilTo(row.step); got != row.ceil {
				t.Errorf("%d raised to %d = %d, want %d", row.q.Reveal(), row.step.Reveal(), got.Reveal(), row.ceil.Reveal())
			}
		}
	})
}

func TestMulDivDoesNotOverflow(t *testing.T) {
	t.Parallel()
	t.Run("quantity_muldiv_does_not_overflow", func(t *testing.T) {
		t.Parallel()
		// 10^15 x 10^6 is 10^21, far past an int64; over 3000 it is back
		// inside one, and the third of a thousandth left over is dropped.
		if got := MulDiv(1_000_000_000_000_000, 1_000_000, 3000); got != 333_333_333_333_333_333 {
			t.Errorf("10^15 x 10^6 / 3000 = %d", got.Reveal())
		}
		if got := MulDiv(1_000_000_000_000_000, 1_000_000, 1_000_000); got != 1_000_000_000_000_000 {
			t.Errorf("10^15 x 10^6 / 10^6 = %d", got.Reveal())
		}
		// Over 3 alone the answer is 3.3 x 10^20, which no int64 holds.
		if got := MulDiv(1_000_000_000_000_000, 1_000_000, 3); got != math.MaxInt64 {
			t.Errorf("10^15 x 10^6 / 3 = %d, want the largest there is", got.Reveal())
		}
		rows := []struct {
			q        Quantity
			num, den int64
			want     Quantity
		}{
			{7, 1, 2, 3}, // toward zero, not down
			{-7, 1, 2, -3},
			{7, -1, 2, -3},
			{7, 1, -2, -3},
			{-7, -1, -2, -3},
			{20000, 3, 12, 5000},
			{0, math.MaxInt64, 1, 0},
			{math.MaxInt64, math.MaxInt64, math.MaxInt64, math.MaxInt64},
			{math.MinInt64, math.MaxInt64, math.MaxInt64, math.MinInt64},
			{math.MaxInt64, 1000, 1000, math.MaxInt64},
			// An answer that cannot be held is the nearest end, never a wrapped one.
			{math.MaxInt64, 2, 1, math.MaxInt64},
			{math.MaxInt64, -2, 1, math.MinInt64},
			{math.MinInt64, -1, 1, math.MaxInt64},
		}
		for _, row := range rows {
			if got := MulDiv(row.q, row.num, row.den); got != row.want {
				t.Errorf("MulDiv(%d, %d, %d) = %d, want %d", row.q.Reveal(), row.num, row.den, got.Reveal(), row.want.Reveal())
			}
		}

		sizes := []int64{
			0, 1, -1, 2, -2, 3, 7, -7, 1000, -1000, 3_037_000_499, 3_037_000_500, -3_037_000_500,
			math.MaxInt32, math.MinInt32, math.MaxInt64 - 1, math.MaxInt64, math.MinInt64 + 1, math.MinInt64,
		}
		for _, a := range sizes {
			for _, b := range sizes {
				for _, c := range sizes {
					for _, d := range sizes {
						left := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
						right := new(big.Int).Mul(big.NewInt(c), big.NewInt(d))
						if got, want := CmpProducts(a, b, c, d), left.Cmp(right); got != want {
							t.Fatalf("CmpProducts(%d, %d, %d, %d) = %d, want %d", a, b, c, d, got, want)
						}
					}
				}
			}
		}
		// Products that wrap to the same int64 are still told apart.
		if CmpProducts(math.MaxInt64, 2, math.MaxInt64, 3) != -1 ||
			CmpProducts(math.MaxInt64, math.MaxInt64, math.MaxInt64, math.MaxInt64-1) != 1 ||
			CmpProducts(math.MinInt64, math.MinInt64, math.MaxInt64, math.MaxInt64) != 1 ||
			CmpProducts(math.MinInt64, 2, 2, math.MinInt64) != 0 {
			t.Error("CmpProducts is wrong near the ends of int64")
		}
	})

	t.Run("a zero divisor panics and says so", func(t *testing.T) {
		t.Parallel()
		defer func() {
			if got := recover(); got != "quantity: division by zero" {
				t.Errorf("recovered %v", got)
			}
		}()
		MulDiv(1000, 1, 0)
	})
}

func TestAQuantityDoesNotPrintInALog(t *testing.T) {
	t.Parallel()
	t.Run("quantity_does_not_print", func(t *testing.T) {
		t.Parallel()
		var out bytes.Buffer
		log := slog.New(slog.NewJSONHandler(&out, nil))
		amount := Quantity(4815162342)
		log.Info("saved", "amount", amount, slog.Group("goal", slog.Any("target", amount)))
		if !strings.Contains(out.String(), `"amount":"[amount]"`) || !strings.Contains(out.String(), `"target":"[amount]"`) {
			t.Errorf("the record should hold [amount]: %s", out.String())
		}
		if strings.Contains(out.String(), "4815162342") || strings.Contains(out.String(), "4815162") {
			t.Errorf("the record holds the digits: %s", out.String())
		}

		for _, typed := range []string{"48151.62342", "4815162342x", "$4815162342", "48151623424815162342999"} {
			_, err := Parse(typed)
			if err == nil {
				t.Fatalf("Parse(%q) should fail", typed)
			}
			if strings.Contains(err.Error(), typed) || strings.Contains(err.Error(), "4815") {
				t.Errorf("the error repeats what was typed: %v", err)
			}
		}
		if ErrTooPrecise.Error() != "quantity: more than three decimal places" || ErrNotANumber.Error() != "quantity: not a number" {
			t.Error("the two sentinels changed their words")
		}
	})
}

func TestRevealIsThePlainThousandths(t *testing.T) {
	t.Parallel()
	q, err := Parse("3.2")
	if err != nil || q.Reveal() != 3200 {
		t.Errorf(`Parse("3.2") reveals %d, %v`, q.Reveal(), err)
	}
	if got := Whole(7).Reveal(); got != 7000 {
		t.Errorf("Whole(7) reveals %d", got)
	}
	if Quantity(-4500).Reveal() != -4500 || Quantity(0).Reveal() != 0 {
		t.Error("a negative and zero reveal themselves")
	}
	for _, row := range cases(t).Format {
		if got := Quantity(row.Milli).Reveal(); got != row.Milli {
			t.Errorf("Quantity(%d).Reveal() = %d", row.Milli, got)
		}
	}
	for _, row := range cases(t).Parse {
		if row.Milli != nil && Quantity(*row.Milli).Reveal() != *row.Milli {
			t.Errorf("Quantity(%d).Reveal() is something else", *row.Milli)
		}
	}
}
