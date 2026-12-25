package fitness

// mostPlates is the most plates a side may hold, the wire's maxItems: a
// weight that needs more is no bar anyone loads, and answers empty.
const mostPlates = 20

// plateSets are the plates a household has for each unit, in hundredths of
// the unit, heaviest first. A kilogram set goes down to 1.25, which tenths
// cannot hold.
var plateSets = map[string][]int{
	unitPound:    {4500, 3500, 2500, 1000, 500, 250},
	unitKilogram: {2500, 2000, 1500, 1000, 500, 250, 125},
}

// platesPerSide is what goes on each side of the bar for a weight, in
// hundredths of the unit, heaviest first, the way a bar is loaded: the
// heaviest plate that fits, then the next, not the fewest plates (a 60 lb
// side is 45, 10 and 5, not 35 and 25). Both weights are in tenths. It is
// empty when the weight is the bar alone, under the bar, or cannot be made
// exactly from the plate set, or needs more than mostPlates on a side: never
// a guess.
func platesPerSide(unit string, weightTenth, barTenth int) []int {
	set := plateSets[unit]
	side := (weightTenth - barTenth) * 10
	if len(set) == 0 || side <= 0 || side%2 != 0 {
		return []int{}
	}
	side /= 2
	out := []int{}
	for _, plate := range set {
		for side >= plate {
			out = append(out, plate)
			side -= plate
		}
	}
	if side != 0 || len(out) > mostPlates {
		return []int{}
	}
	return out
}
