package fitness

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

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

func (s *Service) plateRoutes(api huma.API) {
	huma.Register(api, kit.Op("get-fitness-plates", http.MethodGet, "/fitness/plates", "The plates for a weight", "Fitness", auth.CapWall,
		kit.Describe("What goes on each side of the household's bar for `tenths`, heaviest plate first, with the bar's weight and the unit from the household's settings. "+
			"The plates per side are empty for the bar alone, under the bar, and for a weight the household's plates cannot make exactly.")), s.plates)
}

type platesInput struct {
	Tenths int `query:"tenths" minimum:"0" maximum:"20000" required:"true" doc:"The weight, in tenths of the household's unit."`
}

type platesOutput struct {
	Body wire.FitnessPlates
}

func (s *Service) plates(ctx context.Context, in *platesInput) (*platesOutput, error) {
	set, err := kit.Settings(ctx, s.deps.DB, moduleID, defaults())
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	bar := set.bar()
	return &platesOutput{Body: wire.FitnessPlates{
		WeightUnit:    set.WeightUnit,
		Tenths:        in.Tenths,
		BarTenth:      bar,
		PlatesPerSide: platesPerSide(set.WeightUnit, in.Tenths, bar),
	}}, nil
}
