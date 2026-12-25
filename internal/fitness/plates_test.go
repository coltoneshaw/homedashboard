package fitness

import (
	"slices"
	"testing"
)

func TestPlatesPerSide(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		unit   string
		weight int
		bar    int
		want   []int
	}{
		{name: "exactly the bar", unit: unitPound, weight: 450, bar: 450, want: []int{}},
		{name: "under the bar", unit: unitPound, weight: 300, bar: 450, want: []int{}},
		{name: "pounds, heaviest first", unit: unitPound, weight: 2900, bar: 450, want: []int{4500, 4500, 2500, 500, 250}},
		// 35 + 25 is two plates; heaviest first gives three, the way a bar is loaded.
		{name: "a 60 lb side loads 45, 10 and 5", unit: unitPound, weight: 1650, bar: 450, want: []int{4500, 1000, 500}},
		{name: "pounds, two plates", unit: unitPound, weight: 1850, bar: 450, want: []int{4500, 2500}},
		{name: "pounds, two of the heaviest", unit: unitPound, weight: 2250, bar: 450, want: []int{4500, 4500}},
		{name: "an odd weight the plates cannot make", unit: unitPound, weight: 1010, bar: 450, want: []int{}},
		{name: "a side the smallest plate cannot make", unit: unitPound, weight: 470, bar: 450, want: []int{}},
		{name: "kilograms down to 1.25", unit: unitKilogram, weight: 625, bar: 200, want: []int{2000, 125}},
		{name: "kilograms, a full side", unit: unitKilogram, weight: 1400, bar: 200, want: []int{2500, 2500, 1000}},
		{name: "kilograms the plates cannot make", unit: unitKilogram, weight: 211, bar: 200, want: []int{}},
		{name: "twenty plates a side is the most", unit: unitPound, weight: 18450, bar: 450, want: slices.Repeat([]int{4500}, 20)},
		{name: "more than twenty plates a side is empty", unit: unitPound, weight: 30000, bar: 450, want: []int{}},
		{name: "a unit with no plate set", unit: "stone", weight: 1000, bar: 450, want: []int{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := platesPerSide(tc.unit, tc.weight, tc.bar); !slices.Equal(got, tc.want) {
				t.Errorf("platesPerSide(%s, %d, %d) = %v, want %v", tc.unit, tc.weight, tc.bar, got, tc.want)
			}
		})
	}
}

func TestSettingsValid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   Settings
		unit string
		bar  int
	}{
		{name: "the defaults weigh a 45 lb bar", in: defaults(), unit: unitPound, bar: 450},
		{name: "kilograms weigh a 20 kg bar", in: Settings{WeightUnit: unitKilogram}, unit: unitKilogram, bar: 200},
		{name: "a unit nobody knows is pounds", in: Settings{WeightUnit: "stone"}, unit: unitPound, bar: 450},
		{name: "the household's own bar", in: Settings{WeightUnit: unitKilogram, BarTenth: 150}, unit: unitKilogram, bar: 150},
		{name: "a bar too light comes up to the least", in: Settings{BarTenth: 10}, unit: unitPound, bar: leastBarTenth},
		{name: "a bar too heavy comes down to the most", in: Settings{BarTenth: 9000}, unit: unitPound, bar: mostBarTenth},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := tc.in.Valid()
			if got.WeightUnit != tc.unit || got.bar() != tc.bar {
				t.Errorf("%+v.Valid() = unit %q bar %d, want %q %d", tc.in, got.WeightUnit, got.bar(), tc.unit, tc.bar)
			}
		})
	}
}
