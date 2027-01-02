package wire

// HouseLight is one light, as Home Assistant last said it.
type HouseLight struct {
	// ID is Home Assistant's name for it, such as light.kitchen_ceiling.
	ID   string `json:"id" minLength:"3" maxLength:"120"`
	Name string `json:"name"`
	// Room is the room's name; a light Home Assistant has put in no area is
	// in "Other". RoomID is its address in PUT /house/rooms/{id}/lights.
	Room   string `json:"room"`
	RoomID string `json:"roomId"`
	IsOn   bool   `json:"isOn"`
	// NeedsPin says changing it takes a parent's PIN. A parent chooses.
	NeedsPin bool `json:"needsPin"`
	// IsUnreachable says Home Assistant cannot reach it just now; what else
	// it says is its last known or nothing.
	IsUnreachable bool `json:"isUnreachable,omitempty"`
}

// HouseScene is one tap that sets the house. The server cannot know what a
// Home Assistant scene does, so it carries only whether running it takes a
// parent's PIN, which a parent chooses and which starts on.
type HouseScene struct {
	ID       string `json:"id" minLength:"3" maxLength:"120"`
	Name     string `json:"name"`
	NeedsPin bool   `json:"needsPin"`
}

// HouseSpeaker is a speaker and what is on it. Track and artist are left
// out when nothing is loaded.
type HouseSpeaker struct {
	ID        string `json:"id" minLength:"3" maxLength:"120"`
	Name      string `json:"name"`
	Room      string `json:"room"`
	IsPlaying bool   `json:"isPlaying"`
	Track     string `json:"track,omitempty"`
	Artist    string `json:"artist,omitempty"`
	Volume    int    `json:"volume" minimum:"0" maximum:"100"`
	NeedsPin  bool   `json:"needsPin"`
	// IsUnreachable says Home Assistant cannot reach it just now; what else
	// it says is its last known or nothing.
	IsUnreachable bool `json:"isUnreachable,omitempty"`
}

// HouseSwitch is a switch or a helper toggle from Home Assistant: on or off.
type HouseSwitch struct {
	ID   string `json:"id" minLength:"3" maxLength:"120"`
	Name string `json:"name"`
	// Room and RoomID are its area's; left out when Home Assistant has put
	// it in none.
	Room   string `json:"room,omitempty"`
	RoomID string `json:"roomId,omitempty"`
	IsOn   bool   `json:"isOn"`
	// NeedsPin says changing it takes a parent's PIN. It starts on; a
	// parent clears it per switch.
	NeedsPin bool `json:"needsPin"`
	// IsUnreachable says Home Assistant cannot reach it just now; what else
	// it says is its last known or nothing.
	IsUnreachable bool `json:"isUnreachable,omitempty"`
}

// HouseSensor is a sensor, read and never changed here. A reading has Value
// and Unit; a yes or no sensor has IsOn (open, moving, wet, smoke).
type HouseSensor struct {
	ID   string `json:"id" minLength:"3" maxLength:"120"`
	Name string `json:"name"`
	// Room and RoomID are its area's; left out when Home Assistant has put
	// it in none.
	Room   string `json:"room,omitempty"`
	RoomID string `json:"roomId,omitempty"`
	// What is what it measures. Other is kept so a later kind does not
	// break a screen; the server sends none today.
	What string `json:"what" enum:"temperature,humidity,battery,power,light_level,air,door,window,motion,leak,smoke,other" tstype:"'temperature' | 'humidity' | 'battery' | 'power' | 'light_level' | 'air' | 'door' | 'window' | 'motion' | 'leak' | 'smoke' | 'other'"`
	// Value is a number as text with at most one decimal, such as "21.5".
	Value string `json:"value,omitempty" maxLength:"16"`
	// Unit is as Home Assistant says it, such as "°F" or "%".
	Unit string `json:"unit,omitempty" maxLength:"16"`
	// IsOn is a yes or no sensor's answer, left out for a reading.
	IsOn *bool `json:"isOn,omitempty"`
	// IsUnreachable says Home Assistant cannot reach it just now; what else
	// it says is its last known or nothing.
	IsUnreachable bool `json:"isUnreachable,omitempty"`
}

// HouseCamera is a camera. The list carries no picture and no address: the
// picture is GET /house/cameras/{id}/snapshot, which the server fetches.
type HouseCamera struct {
	ID   string `json:"id" minLength:"3" maxLength:"120"`
	Name string `json:"name"`
}

// HouseVacuum is a robot vacuum. State is what Home Assistant last said:
// idle is neither docked nor working.
type HouseVacuum struct {
	ID    string `json:"id" minLength:"3" maxLength:"120"`
	Name  string `json:"name"`
	State string `json:"state" enum:"docked,cleaning,paused,returning,idle,error,unreachable" tstype:"'docked' | 'cleaning' | 'paused' | 'returning' | 'idle' | 'error' | 'unreachable'"`
	// BatteryPercent is left out when Home Assistant gives none.
	BatteryPercent *int `json:"batteryPercent,omitempty" minimum:"0" maximum:"100"`
	NeedsPin       bool `json:"needsPin"`
	// Rooms is what it offers to clean: the areas a parent ticked, by name.
	// Left out when it cannot clean rooms or none is ticked.
	Rooms []HouseVacuumRoom `json:"rooms,omitempty"`
	// CleaningRooms is the names of the rooms last asked of it, while it
	// cleans or is paused. It is what was asked, not what it did.
	CleaningRooms []string `json:"cleaningRooms,omitempty"`
	// HasMap says a parent picked a camera as its map and Home Assistant
	// has that camera now: GET /house/vacuums/{id}/map serves it.
	HasMap bool `json:"hasMap"`
}

// HouseVacuumRoom is an area of the house a vacuum offers to clean.
type HouseVacuumRoom struct {
	ID   string `json:"id" minLength:"1" maxLength:"120"`
	Name string `json:"name"`
}

// HouseVacuumRun starts a vacuum, pauses it or sends it home.
type HouseVacuumRun struct {
	Action string `json:"action" enum:"start,pause,home" tstype:"'start' | 'pause' | 'home'"`
}

// HouseVacuumClean sends a vacuum to clean some of its rooms.
type HouseVacuumClean struct {
	RoomIDs []string `json:"roomIds" minItems:"1" maxItems:"50" uniqueItems:"true" doc:"Each an id from the vacuum's rooms."`
}

// HouseVacuumRooms is every area of the house, with whether a vacuum offers
// to clean it, for Admin.
type HouseVacuumRooms struct {
	// CanCleanRooms says the vacuum tells Home Assistant it cleans areas.
	CanCleanRooms bool                    `json:"canCleanRooms"`
	Rooms         []HouseVacuumRoomChoice `json:"rooms"`
	// Cameras is every camera of the house a parent may pick as the
	// vacuum's map: those no other vacuum has, its own pick among them.
	Cameras []HouseVacuumMapChoice `json:"cameras"`
}

// HouseVacuumMapChoice is a camera and whether it is the vacuum's map.
type HouseVacuumMapChoice struct {
	ID    string `json:"id" minLength:"3" maxLength:"120"`
	Name  string `json:"name"`
	IsMap bool   `json:"isMap"`
}

// HouseVacuumMapInput is the camera a parent picks as a vacuum's map.
type HouseVacuumMapInput struct {
	CameraID string `json:"cameraId" minLength:"3" maxLength:"120"`
}

// HouseVacuumRoomChoice is one area and whether the vacuum cleans it.
type HouseVacuumRoomChoice struct {
	ID        string `json:"id" minLength:"1" maxLength:"120"`
	Name      string `json:"name"`
	IsCleaned bool   `json:"isCleaned"`
}

// HouseVacuumRoomsInput is the areas a vacuum offers to clean: every one
// Home Assistant names now that is not listed stops being offered.
type HouseVacuumRoomsInput struct {
	RoomIDs []string `json:"roomIds" maxItems:"50" uniqueItems:"true" doc:"Ids of areas from GET, none to offer no rooms."`
}

// HouseDoor is a door lock.
type HouseDoor struct {
	ID       string `json:"id" minLength:"3" maxLength:"120"`
	Name     string `json:"name"`
	IsLocked bool   `json:"isLocked"`
	NeedsPin bool   `json:"needsPin"`
	// IsUnreachable says Home Assistant cannot reach it just now; what else
	// it says is its last known or nothing.
	IsUnreachable bool `json:"isUnreachable,omitempty"`
}

// HouseGarage is the garage door.
type HouseGarage struct {
	ID       string `json:"id" minLength:"3" maxLength:"120"`
	IsOpen   bool   `json:"isOpen"`
	NeedsPin bool   `json:"needsPin"`
	// IsUnreachable says Home Assistant cannot reach it just now; what else
	// it says is its last known or nothing.
	IsUnreachable bool `json:"isUnreachable,omitempty"`
}

// HouseThermostat is the heating: what it is inside and where it is set.
type HouseThermostat struct {
	ID       string `json:"id" minLength:"3" maxLength:"120"`
	Current  int    `json:"current" doc:"Degrees inside right now."`
	Target   int    `json:"target" doc:"Degrees the heating is set to."`
	Min      int    `json:"min" doc:"The lowest it may be set to."`
	Max      int    `json:"max" doc:"The highest it may be set to."`
	NeedsPin bool   `json:"needsPin"`
	// IsUnreachable says Home Assistant cannot reach it just now; what else
	// it says is its last known or nothing.
	IsUnreachable bool `json:"isUnreachable,omitempty"`
}

// HouseLaundry is the washer and the dryer, read and never changed here.
type HouseLaundry struct {
	// IsWasherWaiting says a wash is done and waits to be emptied.
	IsWasherWaiting bool `json:"isWasherWaiting"`
	IsDryerRunning  bool `json:"isDryerRunning"`
	// MinutesLeft is how long the dryer has to go; left out when it is not
	// running or does not say.
	MinutesLeft *int `json:"minutesLeft,omitempty"`
}

// HouseBins says whether the bins are at the curb.
type HouseBins struct {
	AreOut bool `json:"areOut"`
}

// HouseSignals is what a family checks on the way out or up to bed.
type HouseSignals struct {
	Doors []HouseDoor `json:"doors"`
	// Garage is left out when the house has none.
	Garage *HouseGarage `json:"garage,omitempty"`
	// Thermostat is left out when the house has none.
	Thermostat *HouseThermostat `json:"thermostat,omitempty"`
	// LightsLeftOn is how many lights are on.
	LightsLeftOn int `json:"lightsLeftOn"`
}

// House is the house as the screens draw it, from what Home Assistant last
// said, less any part a parent has not shown to the reader (lights, scenes,
// speakers, cameras, signals, vacuums, switches or sensors, or the whole). IsConnected is whether Home Assistant
// is connected now, not whether devices are kept: when it is false the lists are
// what an earlier read kept, and empty before the first. That is an answer, not a refusal.
type House struct {
	IsConnected bool           `json:"isConnected"`
	Lights      []HouseLight   `json:"lights"`
	Scenes      []HouseScene   `json:"scenes"`
	Speakers    []HouseSpeaker `json:"speakers"`
	Cameras     []HouseCamera  `json:"cameras"`
	Signals     HouseSignals   `json:"signals"`
	// Vacuums is empty when there is none, or when the reader may not see
	// them.
	Vacuums []HouseVacuum `json:"vacuums"`
	// Switches and Sensors are each empty when there is none, or when the
	// reader may not see them.
	Switches []HouseSwitch `json:"switches"`
	Sensors  []HouseSensor `json:"sensors"`
	// Laundry and Bins are read from Home Assistant's sensors and never
	// changed here.
	// Each is left out when the house has no such sensor, or when the reader
	// may not see the signals.
	Laundry *HouseLaundry `json:"laundry,omitempty"`
	Bins    *HouseBins    `json:"bins,omitempty"`
	// IsMoreForParents says a part of the house was left out because a
	// parent has not shown it to this reader.
	IsMoreForParents bool `json:"isMoreForParents"`
}

// HouseOnOff turns a light, a switch, or every light in a room, on or off.
type HouseOnOff struct {
	IsOn bool `json:"isOn"`
}

// HouseSpeakerInput changes a speaker. Send what changes: play or pause, the
// volume, or both.
type HouseSpeakerInput struct {
	IsPlaying *bool `json:"isPlaying,omitempty"`
	Volume    *int  `json:"volume,omitempty" minimum:"0" maximum:"100"`
}

// HouseLockInput locks or unlocks a door.
type HouseLockInput struct {
	IsLocked bool `json:"isLocked"`
}

// HouseGarageInput opens or closes the garage.
type HouseGarageInput struct {
	IsOpen bool `json:"isOpen"`
}

// HouseThermostatInput sets the heating.
type HouseThermostatInput struct {
	Target int `json:"target" minimum:"-50" maximum:"150" doc:"Degrees, within the range the thermostat says (min and max)."`
}

// HouseThingInput says whether changing a thing asks for a parent's PIN.
type HouseThingInput struct {
	NeedsPin bool `json:"needsPin"`
}

// HouseThing is one thing a parent can choose the PIN for, as Admin lists it.
type HouseThing struct {
	ID   string `json:"id" minLength:"3" maxLength:"120"`
	Name string `json:"name"`
	// Kind is what it is.
	Kind string `json:"kind" enum:"light,scene,speaker,lock,garage,climate,vacuum,switch" tstype:"'light' | 'scene' | 'speaker' | 'lock' | 'garage' | 'climate' | 'vacuum' | 'switch'"`
	// Room is the room's name, for a light or a speaker that has one.
	Room     string `json:"room,omitempty"`
	NeedsPin bool   `json:"needsPin"`
	// IsGone says Home Assistant no longer has it. Its choice is kept, and
	// is back when it returns; it is not on any screen and cannot be changed.
	IsGone bool `json:"isGone"`
}

// HouseThingList is every thing a parent can choose the PIN for.
type HouseThingList struct {
	Things []HouseThing `json:"things"`
}
