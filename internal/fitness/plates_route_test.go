package fitness_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestPlatesForAWeight reads the plates per side from the household's unit
// and bar.
func TestPlatesForAWeight(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		settings map[string]any
		tenths   string
		status   int
		unit     string
		bar      int
		plates   []int
	}{
		{name: "pounds on the default bar", tenths: "2250", status: http.StatusOK, unit: "lb", bar: 450, plates: []int{4500, 4500}},
		{name: "the bar alone", tenths: "450", status: http.StatusOK, unit: "lb", bar: 450, plates: []int{}},
		{name: "under the bar", tenths: "200", status: http.StatusOK, unit: "lb", bar: 450, plates: []int{}},
		{name: "a weight the plates cannot make", tenths: "460", status: http.StatusOK, unit: "lb", bar: 450, plates: []int{}},
		{
			name: "kilograms on the household's own bar", settings: map[string]any{"weightUnit": "kg", "barTenth": 150},
			tenths: "625", status: http.StatusOK, unit: "kg", bar: 150, plates: []int{2000, 250, 125},
		},
		{name: "no weight", tenths: "", status: http.StatusUnprocessableEntity},
		{name: "a negative weight", tenths: "-10", status: http.StatusUnprocessableEntity},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			parent := env.AsParent(t)
			if tc.settings != nil {
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/fitness/settings", map[string]any{"settings": tc.settings}), http.StatusOK)
			}
			resp := apitest.Do(t, parent, http.MethodGet, base+"/plates?tenths="+tc.tenths, nil)
			apitest.WantStatus(t, resp, tc.status)
			if tc.status != http.StatusOK {
				return
			}
			got := apitest.Decode[wire.FitnessPlates](t, resp)
			if got.WeightUnit != tc.unit || got.BarTenth != tc.bar || !slices.Equal(got.PlatesPerSide, tc.plates) {
				t.Errorf("unit %q bar %d plates %v, want %q %d %v", got.WeightUnit, got.BarTenth, got.PlatesPerSide, tc.unit, tc.bar, tc.plates)
			}
		})
	}
}
