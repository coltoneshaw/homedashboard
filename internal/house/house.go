// Package house is the House screen's server: lights by room, scenes,
// speakers, cameras, the doors, the garage and the heating, read from Home
// Assistant (https://www.home-assistant.io) and changed through it.
//
// Home Assistant is the truth. The sync copies what it says into house_devices
// so a screen reads without asking it, and a change made at the wall goes to
// Home Assistant first and reaches the copy only once it took (write.go). The
// rule for which changes ask for a parent's PIN is one function (pin.go).
// The Home Assistant address is a setting a parent types in Admin and the
// token a secret (INTEGRATION_HOME_ASSISTANT_TOKEN); neither, nor a camera's
// address, is ever sent to a screen.
package house

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// ID is the module's key and its topic.
const ID = "house"

const (
	// Key names the integration in the environment, the database and the log:
	// INTEGRATION_HOME_ASSISTANT_TOKEN is its token.
	Key = "home_assistant"
	// StandInAddress is the address the field defaults to when the server was
	// started with MOCK_HOME_ASSISTANT_URL: the app reroutes it there.
	StandInAddress = "http://home-assistant.stand-in"
	// StandInToken is the made-up token the stand-in (internal/mock/homeassistant)
	// accepts, used in place of the real one.
	StandInToken = "mock-home-assistant-token"

	// eventChanged is what a webhook hears when a change reached the house.
	eventChanged = "house.changed"
)

// StandIn is how the platform reroutes Home Assistant to its stand-in. The
// address is a parent's own, so the stand-in is the address the field
// defaults to, and the token is made up, so the real one is never sent to it.
var StandIn = home.StandIn{
	Key: Key, Name: "Home Assistant", Made: "house", Variable: "MOCK_HOME_ASSISTANT_URL",
	Secrets: map[string]string{"TOKEN": StandInToken},
	Routes:  []home.StandInRoute{{From: StandInAddress}},
}

// Service is the house module.
type Service struct {
	deps home.Deps

	mu sync.Mutex
	// reread is when a scene last made the server read the house again.
	reread time.Time
	// pictures is each camera's last picture and fetching the ones being
	// fetched now; both are in memory only.
	pictures map[string]kept
	// generation is bumped each time what is kept is dropped, so a fetch that
	// began before cannot keep its picture after.
	generation uint64
	fetching   map[string]*flight
	// fetch gets a camera's picture from Home Assistant; a test replaces it.
	fetch func(ctx context.Context, h hub, key string) (kept, error)

	// link is Home Assistant's link and what is kept of it (link.go), in
	// memory only; linkTimes are its clocks, which a test shortens.
	link      linkHolder
	linkTimes linkTimes
}

// New builds the service.
func New(deps home.Deps) *Service {
	s := &Service{
		deps: deps, pictures: map[string]kept{}, fetching: map[string]*flight{},
		link: linkHolder{coolOff: map[int64]time.Time{}}, linkTimes: defaultLinkTimes,
	}
	s.fetch = s.fetchPicture
	return s
}

// Integrations is the outside system the module reads and changes.
func (s *Service) Integrations() []home.Integration {
	field := home.Field{
		Key: "address", Label: "Home Assistant address", Required: true, Address: true,
		Help: "Where your Home Assistant answers, such as http://homeassistant.local:8123. Only you can set it: the server will call it.",
	}
	if s.deps.Outside.Rerouted(StandInAddress) {
		field.Default = StandInAddress
	}
	return []home.Integration{{
		Key:    Key,
		Name:   "Home Assistant",
		Detail: "Lights, scenes, speakers, cameras, doors, the garage and the heating.",
		Secrets: []home.Secret{{
			Name: "TOKEN", Label: "Access token", Help: "A long-lived access token, from your profile page in Home Assistant.",
		}},
		StandIn: &StandIn,
		Fields:  []home.Field{field},
		Check:   check,
		Sync:    &home.Sync{Every: syncEvery, WatchedEvery: syncWatchedEvery, Run: s.pull},
		Sample:  s.onlySample,
	}}
}

// connect is the connection to Home Assistant. A house that is not set up
// is the refusal a screen shows: nothing was sent.
func (s *Service) connect(ctx context.Context) (hub, error) {
	conn, err := kit.Connect(ctx, s.deps, Key)
	if err != nil {
		return hub{}, fmt.Errorf("house: connect: %w", err)
	}
	return newHub(conn)
}

// check asks Home Assistant something cheap, to prove the address and the
// token.
func check(ctx context.Context, conn *outside.Conn) error {
	h, err := newHub(conn)
	if err != nil {
		return err
	}
	return h.ping(ctx)
}
