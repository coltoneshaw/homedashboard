package feeds

import "testing"

func TestRound(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		v      float64
		places int
		want   float64
	}{
		{"a half goes up", 0.5, 0, 1},
		{"a negative half goes away from zero", -0.5, 0, -1},
		{"two places", 2.8571, 2, 2.86},
		{"negative two places", -2.8571, 2, -2.86},
		{"one place", 1.25, 1, 1.3},
		{"a large value", 1e15 + 0.4, 0, 1e15},
		{"beyond what an int holds", 1e19, 2, 1e19},
		{"zero", 0, 2, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := round(tc.v, tc.places); got != tc.want {
				t.Errorf("round(%v, %d) = %v, want %v", tc.v, tc.places, got, tc.want)
			}
		})
	}
}
