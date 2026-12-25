package fitness

// moduleID is the module's own id: the name its settings are kept under.
const moduleID = "fitness"

// The units a household weighs in.
const (
	unitPound    = "lb"
	unitKilogram = "kg"
)

// The bar's weight, in tenths of the household's unit.
const (
	leastBarTenth    = 50  // 5: a training bar
	mostBarTenth     = 600 // 60: no bar is heavier
	poundBarTenth    = 450 // 45 lb
	kilogramBarTenth = 200 // 20 kg
)

// Settings is what a parent can change about Fitness in Admin. Any screen may
// read it, so nothing private is kept here.
type Settings struct {
	// WeightUnit is the unit every kept weight is in. Changing it converts
	// nothing: the numbers kept stay as they are and are read in the new unit.
	WeightUnit string `json:"weightUnit" enum:"lb,kg"`
	// BarTenth is what the household's bar weighs, in tenths of WeightUnit.
	// Zero is the usual bar for the unit: 45 lb or 20 kg.
	BarTenth int `json:"barTenth" minimum:"0" maximum:"600"`
}

func defaults() Settings { return Settings{WeightUnit: unitPound} }

// Valid puts each value back in range. A module reads its settings on every
// request, so a bad value is corrected here and never fails one.
func (s Settings) Valid() Settings {
	if s.WeightUnit != unitKilogram {
		s.WeightUnit = unitPound
	}
	if s.BarTenth != 0 {
		s.BarTenth = min(max(s.BarTenth, leastBarTenth), mostBarTenth)
	}
	return s
}

// bar is the bar's weight in tenths of the unit: the setting, else the usual
// bar for the unit.
func (s Settings) bar() int {
	switch {
	case s.BarTenth != 0:
		return s.BarTenth
	case s.WeightUnit == unitKilogram:
		return kilogramBarTenth
	default:
		return poundBarTenth
	}
}
