package house

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// What a parent can show to some of the family: the whole house, and each part
// of it. A rule on the house covers every part that has none of its own.
const (
	thingAll      = ID + ".all"
	thingLights   = ID + ".lights"
	thingScenes   = ID + ".scenes"
	thingSpeakers = ID + ".speakers"
	thingCameras  = ID + ".cameras"
	thingSignals  = ID + ".signals"
	thingVacuum   = ID + ".vacuum"
	thingSwitches = ID + ".switches"
	thingSensors  = ID + ".sensors"
)

// Things lists the house and its parts for Admin's Visibility page. The
// platform keeps the rules; every read and change here asks kit.Sees.
func (s *Service) Things(context.Context) ([]home.Thing, error) {
	return []home.Thing{
		{ID: thingAll, Name: "House", Open: true},
		{ID: thingLights, Name: "Lights", Parent: thingAll, Open: true},
		{ID: thingScenes, Name: "Scenes", Parent: thingAll, Open: true},
		{ID: thingSpeakers, Name: "Speakers", Parent: thingAll, Open: true},
		{ID: thingCameras, Name: "Cameras", Parent: thingAll, Open: true},
		{ID: thingSignals, Name: "Doors, garage, heat, laundry and bins", Parent: thingAll, Open: true},
		{ID: thingVacuum, Name: "Vacuum", Parent: thingAll, Open: true},
		{ID: thingSwitches, Name: "Switches", Parent: thingAll, Open: true},
		{ID: thingSensors, Name: "Sensors", Parent: thingAll, Open: true},
	}, nil
}

// partOf is the thing a device is in.
func partOf(kind string) string {
	switch kind {
	case kindLight:
		return thingLights
	case kindScene:
		return thingScenes
	case kindSpeaker:
		return thingSpeakers
	case kindCamera:
		return thingCameras
	case kindVacuum:
		return thingVacuum
	case kindSwitch:
		return thingSwitches
	case kindSensor:
		return thingSensors
	}
	return thingSignals
}
