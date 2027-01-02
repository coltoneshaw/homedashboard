package apitest

import "testing"

func TestHoldsAmount(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		text  string
		milli int64
		want  bool
	}{
		{`time=2026-12-23T03:51:08.450012345Z`, 4500, false},
		{`time=2026-12-23T03:51:08.845001234Z`, 4500, false},
		{`{"duration":24500000}`, 4500, false},
		{`id=ab4500cd`, 4500, false},
		{`{"amount":4500}`, 4500, true},
		{`spent $4.50 on bread`, 4500, true},
		{`spent 4.5 on bread`, 4500, true},
		{`spent 93.21`, 93210, true},
		{`spent 193.21`, 93210, false},
		{`93210`, 93210, true},
		{`ran for 2500 ms`, 2500000, false},
	} {
		if got := HoldsAmount(tc.text, tc.milli); got != tc.want {
			t.Errorf("HoldsAmount(%q, %d) = %v, want %v", tc.text, tc.milli, got, tc.want)
		}
	}
}

func TestHoldsValue(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, text string
		want       bool
	}{
		{"alone", `9876`, true},
		{"quoted", `"9876"`, true},
		{"after equals", `amount=9876 ok`, true},
		{"inside hex", `id=a1b9876c`, false},
		{"inside a longer number", `took 19876000ns`, false},
		{"other number", `id=1234`, false},
	} {
		if got := HoldsValue(tc.text, "9876"); got != tc.want {
			t.Errorf("%s: HoldsValue(%q) = %v, want %v", tc.name, tc.text, got, tc.want)
		}
	}
}

func TestHoldsStoredAmount(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, text string
		want       bool
	}{
		{"milliunits", `{"spent":987650}`, true},
		{"cents", `spent_cents=98765`, true},
		{"decimal", `spent 987.65 on it`, true},
		{"inside hex", `request_id=a987650b`, false},
		{"inside a longer number", `duration=1987650123`, false},
		{"nanoseconds", `time=2027-01-02T00:48:28.987650123Z`, false},
	} {
		got := HoldsAmount(tc.text, 987650) || HoldsValue(tc.text, "98765")
		if got != tc.want {
			t.Errorf("%s: %q = %v, want %v", tc.name, tc.text, got, tc.want)
		}
	}
}
