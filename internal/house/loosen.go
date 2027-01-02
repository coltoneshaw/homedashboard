package house

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// settable says a thing can be marked needsPin: what a person changes. A
// camera shows no change and a sensor is only read.
func settable(kind string) bool {
	switch kind {
	case kindLight, kindScene, kindSpeaker, kindLock, kindGarage, kindClimate, kindVacuum, kindSwitch:
		return true
	}
	return false
}

// guarding says a thing is one whose PIN rule protects the house itself: a
// lock, the garage, the heating, and a switch, which may run a heater.
func guarding(kind string) bool {
	return kind == kindLock || kind == kindGarage || kind == kindClimate || kind == kindSwitch
}

// askEveryTime is the rule for clearing needsPin: on a thing that guards the
// house it takes a PIN on the write itself, so a session a parent left open
// and a kid signed in cannot loosen a lock's rule. Marking a thing, and
// clearing any other, needs only the parent the route already asks for.
func askEveryTime(ctx context.Context, d device, needsPin bool) error {
	if needsPin || !guarding(d.Kind) {
		return nil
	}
	return kit.RequirePIN(ctx, kit.EveryTime)
}
