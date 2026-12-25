package money_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/money"
)

// What is left is shared over the days still to come, today not counted.
func TestWhatIsLeftIsSharedOverTheDaysToCome(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name         string
		spent, limit int64
		day, days    int
		want         int64
	}{
		{name: "mid month", spent: 78_700, limit: 158_000, day: 14, days: 31, want: 4_664},
		{name: "the last day is all of it", spent: 10_000, limit: 15_000, day: 31, days: 31, want: 5_000},
		{name: "overspent has nothing", spent: 20_000, limit: 15_000, day: 10, days: 30, want: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := money.PerDay(tc.spent, tc.limit, tc.day, tc.days)
			if got == nil || *got != tc.want {
				t.Fatalf("per day = %v, want %d", got, tc.want)
			}
		})
	}
	if money.PerDayNone() != nil {
		t.Fatal("a reader with no amounts is sent no per-day figure")
	}
}
