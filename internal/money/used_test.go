package money_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/money"
)

// How much of a limit is used is worked out from what there was to spend this
// month, carried over or not, and only a limit with money left is under 100.
func TestHowMuchOfALimitIsUsed(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name           string
		spent, balance int64
		want           int
		ok             bool
	}{
		{name: "nothing spent, money left", spent: 0, balance: 50_000, want: 0, ok: true},
		{name: "half spent", spent: 50_000, balance: 50_000, want: 50, ok: true},
		{name: "carried over: little set aside this month, a lot from before", spent: 30_000, balance: 270_000, want: 10, ok: true},
		{name: "a crumb left is not used up", spent: 999_999, balance: 1, want: 99, ok: true},
		{name: "exactly used up", spent: 80_000, balance: 0, want: 100, ok: true},
		{name: "a crumb over is over", spent: 1_000_000, balance: -1, want: 101, ok: true},
		{name: "a third over", spent: 263_000, balance: -63_000, want: 132, ok: true},
		{name: "over from before, nothing spent this month", spent: 0, balance: -5_000, want: 999, ok: true},
		{name: "a refund is not less than nothing used", spent: -20_000, balance: 60_000, want: 0, ok: true},
		{name: "nothing to spend and nothing spent", spent: 0, balance: 0, ok: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, ok := money.Used(tc.spent, tc.balance)
			if got != tc.want || ok != tc.ok {
				t.Errorf("Used(%d, %d) = %d, %v; want %d, %v", tc.spent, tc.balance, got, ok, tc.want, tc.ok)
			}
		})
	}
}
