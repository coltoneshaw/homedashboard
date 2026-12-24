// Package example is a module's backend written out in full, as the pattern
// to copy: house plants that want watering. It is not in the dashboard's
// list of modules, so it is never served; its test lists it and drives it
// through a real server, which is what keeps it true.
//
// It shows one of everything a service can bring (docs/building-a-module.md
// walks through it):
//
//   - Routes: its endpoints, built with kit.Op and failing through kit.Fail.
//   - Jobs: a check that runs by itself and raises a notice.
//   - Start and Stop: what it holds while its module is on.
//   - Seed: what make seed writes for it.
//   - its settings, read with kit.Settings over defaults.
//   - telling the screens something changed, with kit.Tells on the write.
//   - an outside system: declared as an Integration with the Sync that
//     reads it.
//   - GoalOffers: something that can become a goal, and the numbers for it
//     (offer.go).
//   - Things: what a parent can show to some of the family, read with
//     kit.Sees (things.go), and a list's rules read at once with
//     Sight.Prepare (list).
//   - a TodoSource: what the plants add to the one to-do list (things.go).
//   - Entry: the module's line in the list, with its Page.
//
// And on the routes: kit.ActFor before changing a plant that is someone's,
// kit.Logs for the person's log, kit.NeedsPIN on a write only a parent's
// PIN may make, kit.Quiet on a write that tells nobody, and kit.Show for who
// a plant is for when it is added.
//
// Two things it does differently from a real module, so that the example
// adds nothing to the app. Its plants are held in memory, where a real
// module keeps rows in a table of its own through internal/store. And its
// request and response bodies are declared here, where a real module's are
// in internal/wire so the frontend gets them as types.
package example

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// ID is the module's key: its folder under web/src/modules, the first part
// of its notice types, and the name its settings are kept under.
const ID = "example"

// What the module says. A notice type is "module.name" and is what a tile
// lists in its `notices` to carry the count. A topic is what an open screen
// refetches; an event type is what a webhook subscribes to.
const (
	noticeThirsty = ID + ".thirsty"
	topic         = ID
	eventWatered  = ID + ".watered"
	eventAdopted  = ID + ".adopted"
	eventAdded    = ID + ".added"
)

// Almanac is the key of the outside system the module reads a tip from. Its
// token is the environment's INTEGRATION_EXAMPLE_ALMANAC_TOKEN.
const Almanac = "example_almanac"

// Settings is what a parent can set for the module. The zero value is never
// used: defaults fills every field, and Valid has the last word.
type Settings struct {
	// DryAfterDays is how long a plant goes before it wants water.
	DryAfterDays int `json:"dryAfterDays"`
}

func defaults() Settings { return Settings{DryAfterDays: 3} }

// Valid returns the settings with anything out of range put back in it. A
// module reads its settings on every run, so a bad value is corrected here
// and never fails a request.
func (s Settings) Valid() Settings {
	if s.DryAfterDays < 1 || s.DryAfterDays > 60 {
		s.DryAfterDays = defaults().DryAfterDays
	}
	return s
}

// Plant is one plant on the wire.
type Plant struct {
	Name      string    `json:"name" doc:"What the family calls it."`
	WateredAt time.Time `json:"wateredAt" doc:"When it last had water."`
	IsDry     bool      `json:"isDry" doc:"True when it has gone longer than the family's setting."`
	OwnerID   int64     `json:"ownerId" doc:"Who looks after it; 0 when it is the whole family's."`
}

// PlantList is the answer to a list. A list is always an object with the
// rows under a plural name, so it can grow a field without breaking anyone.
type PlantList struct {
	Plants []Plant `json:"plants"`
	// Tip is the almanac's advice for the season, "" until it has been read.
	Tip string `json:"tip"`
	// IsKept is true when a plant was left out because the reader may not
	// see it (kit.Sees). It says nothing of which or how many.
	IsKept bool `json:"isKept"`
}

// Entry is the module's line in the list of modules, which is all it takes
// to be served. Its Page is the screen the frontend answers at /plants: a
// parent can show it to some of the family and not the rest, under the id
// "example.page" (docs/visibility.md). The dashboard's own list does not
// have it.
func Entry(deps home.Deps) modules.Module {
	return modules.Module{
		ID: ID, Name: "Plants", About: "Which plants want water.",
		Pages:    []modules.Page{{Path: "/plants", Name: "Plants"}},
		Services: []any{New(deps)},
	}
}

// Service is the example module's backend. It is built from the shared
// dependencies and holds nothing of another module's.
type Service struct {
	deps home.Deps

	// mu guards watered, which is nil while the module is off, days and tip.
	mu      sync.Mutex
	watered map[string]time.Time
	// owners is who looks after each plant; 0, or no entry, is the family.
	owners map[string]int64
	// days is the local days each plant was watered on, each day once and in
	// order: what the module offers as a goal (offer.go). It is kept while
	// the module is off, as a real module's rows are.
	days map[string][]dates.Date
	tip  string
}

// New builds the service. It does nothing else: whatever needs the module
// to be on waits for Start.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Start is called when the module comes on: at boot, and when a parent
// switches it on. Here it takes stock of the plants; a real module might
// open a connection or warm a cache.
func (s *Service) Start(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.deps.Clock.Now()
	s.watered = map[string]time.Time{"Fern": now, "Basil": now, "Fig": now}
	s.owners = map[string]int64{}
	// Taking stock is not a watering: no day is added, and none is lost.
	if s.days == nil {
		s.days = map[string][]dates.Date{}
	}
	return nil
}

// Stop is called when the module goes off, and at shutdown. It lets go of
// what Start took. It leaves its notices alone: the wall already keeps
// quiet about a module that is off, and they are still true when it is back.
// It keeps the days the plants were watered on too: what a module has
// recorded outlives its switch, and a goal reads across one.
func (s *Service) Stop(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.watered, s.owners = nil, nil
	return nil
}

// Seed writes the module's sample state for make seed, through the store
// only. Here that is a setting; a real module also writes its rows.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	if err := env.DB.ModuleSettingsSet(ctx, ID, []byte(`{"dryAfterDays":2}`)); err != nil {
		return fmt.Errorf("example: seed: %w", err)
	}
	return nil
}

// Jobs are what the module does without being asked. The registry rests
// them while the module is off, so a job never checks the switch itself.
func (s *Service) Jobs() []worker.Job {
	return []worker.Job{
		{Name: ID + ".check", Every: time.Hour, Run: s.Check},
		// The job that reads the almanac is not here: an integration that
		// declares a Sync gets its job from the platform.
	}
}

// Integrations are the outside systems the module uses. Declaring one puts
// it in Admin with its state, says which secrets it needs from the
// environment and which fields a parent fills in, and makes it reachable
// with kit.Connect. Its Sync is the work that reads it on a timer: the
// platform makes the job from it, does nothing until the integration is set
// up, writes each run to the log for Admin, and raises one notice
// while it is failing. The module never reads the environment or builds an
// HTTP client.
func (s *Service) Integrations() []home.Integration {
	return []home.Integration{{
		Key:     Almanac,
		Name:    "Almanac",
		Detail:  "A tip for the season, shown over the plants.",
		Secrets: []home.Secret{{Name: "TOKEN", Label: "Token"}},
		Fields: []home.Field{
			{
				Key: "url", Label: "Address", Help: "Where the almanac answers, such as https://almanac.example.", Required: true,
				Address: true,
			},
		},
		Check: func(ctx context.Context, conn *outside.Conn) error {
			_, err := s.readAlmanac(ctx, conn)
			return err
		},
		Sync: &home.Sync{Every: 6 * time.Hour, Run: s.readAlmanac},
	}}
}

// IntegrationChanged is called after a parent changes the almanac in Admin:
// its address, a key typed or cleared. What the module kept from the old
// connection is dropped here, and nothing else is: it is told the key only,
// reads the new settings through kit.Connect when it next needs them, must
// not block, and returns when its context is done. A real module drops a
// session, a token it traded or a picture; here it is the tip the old
// address gave. It is not called for what the platform's own sync does, a
// refreshed token or a check that failed.
func (s *Service) IntegrationChanged(_ context.Context, key string) {
	if key != Almanac {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tip = ""
}

// readAlmanac asks the almanac for its tip and keeps it. It is both the
// sync and the check: the cheapest thing that proves the system answers.
func (s *Service) readAlmanac(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
	var answer struct {
		Tip string `json:"tip"`
	}
	err := conn.JSON(ctx, outside.Call{URL: conn.Setting("url") + "/tip", Bearer: conn.Secret("TOKEN")}, &answer)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("example: read almanac: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	report := home.SyncReport{Fetched: 1}
	if s.tip != answer.Tip {
		report.Changed = 1
	}
	s.tip = answer.Tip
	return report, nil
}

// Check raises a notice for every plant that has gone dry. Raising the same
// notice again changes it in place, so the job keeps no record of what it
// has already said.
//
// It ends by saying what it did with kit.Record, which is how anything a
// module does on its own gets into Admin's Logs: what it was, how it went,
// and a fact or two worth reading. A run that found nothing is marked quiet,
// so the log is not a page of "nothing happened".
func (s *Service) Check(ctx context.Context) error {
	started := s.deps.Clock.Now()
	plants, err := s.plants(ctx)
	if err != nil {
		return err
	}
	dry := 0
	for _, p := range plants {
		if !p.IsDry {
			continue
		}
		dry++
		_, err := kit.Raise(ctx, s.deps, store.NoticeParams{
			Type:    noticeThirsty,
			Subject: p.Name,
			Title:   p.Name + " needs water",
			Detail:  "Last watered " + p.WateredAt.Weekday().String() + ".",
		})
		if err != nil {
			return fmt.Errorf("example: check: %w", err)
		}
	}
	return kit.Record(ctx, s.deps, kit.Entry{
		Module: ID, Kind: "check", Title: "Looked over the plants", Started: started, Quiet: dry == 0,
		Facts: []kit.Fact{kit.Count("plants", len(plants)), kit.Count("dry", dry)},
	})
}

// Routes are the module's endpoints. The server serves them under the
// module, so they answer 404 while it is off and carry its name in the
// OpenAPI document; nothing here says "example".
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("list-plants", http.MethodGet, "/plants", "The plants and which want water",
		"Plants", auth.CapWall), s.list)
	huma.Register(api, kit.Op("water-plant", http.MethodPut, "/plants/{name}/watered", "Say a plant was watered",
		"Plants", auth.CapWall, kit.Describe("Anyone at the wall may: watering is a child's job too."), kit.Tells(eventWatered, topic)), s.water)
	huma.Register(api, kit.Op("mist-plant", http.MethodPut, "/plants/{name}/misted", "Say a plant was misted",
		"Plants", auth.CapWall, kit.Quiet("misting is not a watering and no screen shows it")), s.mist)
	huma.Register(api, kit.Op("set-plant-owner", http.MethodPut, "/plants/{name}/owner", "Say who looks after a plant",
		"Plants", auth.CapParent, kit.NeedsPIN(), kit.Tells(eventAdopted, topic)), s.setOwner)
	// A question that takes a body so the words are not in a URL, and changes
	// nothing: kit.Reads, which leaves no row in the request log.
	huma.Register(api, kit.Op("find-plants", http.MethodPost, "/plants/find", "Find plants by their name",
		"Plants", auth.CapWall, kit.Reads("finding a plant changes nothing and the words asked for are not kept")), s.find)
	huma.Register(api, kit.Op("add-plant", http.MethodPost, "/plants", "Add a plant",
		"Plants", auth.CapWall, kit.Status(http.StatusCreated), kit.Tells(eventAdded, topic)), s.add)
}

type listOutput struct {
	Body PlantList
}

func (s *Service) list(ctx context.Context, _ *struct{}) (*listOutput, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	all, err := s.plants(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// The rules for the whole list are read at once, after the rows
	// (Prepare); each Can below then reads nothing.
	chains := make([][]string, len(all))
	for i, p := range all {
		chains[i] = []string{plantThing(p.Name), plantsThing}
	}
	if err := sight.Prepare(chains...); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// A list leaves out what the reader may not see, then says only that
	// something was left out.
	shown := slices.DeleteFunc(all, func(p Plant) bool { return !sight.Can(true, plantThing(p.Name), plantsThing) })
	s.mu.Lock()
	tip := s.tip
	s.mu.Unlock()
	return &listOutput{Body: PlantList{Plants: shown, Tip: tip, IsKept: sight.Kept()}}, nil
}

type waterInput struct {
	Name string `path:"name" minLength:"1" maxLength:"40" doc:"The plant's name."`
}

type plantOutput struct {
	Body Plant
}

func (s *Service) water(ctx context.Context, in *waterInput) (*plantOutput, error) {
	// A plant the reader may not see is not there to them: a 404.
	owner, err := s.seen(ctx, in.Name)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// A kid waters their own plants and the family's, not a sibling's.
	if err := kit.ActFor(ctx, owner); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// The day a watering counts for is the household's, not the server's.
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("example: water plant: %w", err))
	}
	now := s.deps.Clock.Now()
	if err := s.setWatered(in.Name, now, dates.In(now, local.Loc)); err != nil {
		// A wrapped store.ErrNotFound is a 404 through kit.Fail; nothing
		// here writes a status code.
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// What was true is no longer: take the notice down.
	if err := kit.Clear(ctx, s.deps, noticeThirsty, in.Name); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// What happened for a person goes in their log, once the write has
	// answered. A plant that is the family's is nobody's and logs nothing.
	kit.Logs(ctx, kit.LogLine{PersonID: owner, Kind: "watered", Title: "Watered " + in.Name, Thing: plantThing(in.Name)})
	// Nothing here tells the screens: the operation's kit.Tells does, once
	// this has answered. Giving the event a body offers it to webhooks too.
	kit.Says(ctx, Plant{Name: in.Name, WateredAt: now})
	return &plantOutput{Body: Plant{Name: in.Name, WateredAt: now, OwnerID: owner}}, nil
}

type mistOutput struct{}

// mist changes nothing anyone sees, so its operation is kit.Quiet.
func (s *Service) mist(ctx context.Context, in *waterInput) (*mistOutput, error) {
	if _, err := s.seen(ctx, in.Name); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &mistOutput{}, nil
}

type findInput struct {
	Body struct {
		Text string `json:"text" minLength:"1" maxLength:"40" doc:"Part of a plant's name."`
	}
}

type findOutput struct {
	Body struct {
		Names []string `json:"names" nullable:"false" doc:"The plants whose name has the text in it, that the reader may see."`
	}
}

// find is a POST that only reads: it answers the plants the reader may see
// whose name holds the text.
func (s *Service) find(ctx context.Context, in *findInput) (*findOutput, error) {
	all, err := s.plants(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := &findOutput{}
	out.Body.Names = []string{}
	for _, p := range all {
		if !strings.Contains(strings.ToLower(p.Name), strings.ToLower(in.Body.Text)) {
			continue
		}
		if _, err := s.seen(ctx, p.Name); err == nil {
			out.Body.Names = append(out.Body.Names, p.Name)
		}
	}
	return out, nil
}

type ownerInput struct {
	Name string `path:"name" minLength:"1" maxLength:"40" doc:"The plant's name."`
	Body struct {
		OwnerID int64 `json:"ownerId" minimum:"0" doc:"The person who looks after it; 0 for the whole family."`
	}
}

// setOwner is for a parent with their PIN behind it (kit.NeedsPIN).
func (s *Service) setOwner(ctx context.Context, in *ownerInput) (*plantOutput, error) {
	if _, err := s.seen(ctx, in.Name); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if id := in.Body.OwnerID; id != 0 {
		if _, err := s.deps.DB.PersonGet(ctx, id); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, kit.When(err, store.ErrNotFound, "There is no one with that id."))
		}
	}
	s.mu.Lock()
	s.owners[in.Name] = in.Body.OwnerID
	at := s.watered[in.Name]
	s.mu.Unlock()
	return &plantOutput{Body: Plant{Name: in.Name, WateredAt: at, OwnerID: in.Body.OwnerID}}, nil
}

type addInput struct {
	Body struct {
		Name string `json:"name" minLength:"1" maxLength:"40" pattern:"^[A-Za-z][A-Za-z0-9-]*$" doc:"What the family calls it."`
		// IsParentsOnly keeps the plant for the parents from the moment it
		// is there, until a parent opens it in Admin.
		IsParentsOnly bool `json:"isParentsOnly" doc:"True to keep it for the parents."`
	}
}

// add adds a plant, and says who it is for as it is made (kit.Show): inside
// the transaction that writes the thing, so it is never there for a moment
// for more people than asked. Anyone at the wall may add one, a child too:
// keeping something for the parents as it is made shows nobody anything.
func (s *Service) add(ctx context.Context, in *addInput) (*plantOutput, error) {
	name := in.Body.Name
	s.mu.Lock()
	_, taken := s.watered[name]
	s.mu.Unlock()
	if taken {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse("There is already a plant with that name."))
	}
	who := kit.Everyone()
	if in.Body.IsParentsOnly {
		who = kit.ParentsOnly()
	}
	// A real module inserts its row and calls kit.Show in the one
	// transaction, so both commit or neither does. The example's plants are
	// in memory, so the plant is added once the rule has committed.
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		return kit.Show(ctx, tx, who, true, plantThing(name), plantsThing)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("example: add plant: %w", err))
	}
	now := s.deps.Clock.Now()
	s.mu.Lock()
	s.watered[name] = now
	s.mu.Unlock()
	return &plantOutput{Body: Plant{Name: name, WateredAt: now}}, nil
}

// seen is who looks after a plant the reader may see. A plant that is not
// there and one the reader may not see answer alike: store.ErrNotFound.
func (s *Service) seen(ctx context.Context, name string) (int64, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return 0, fmt.Errorf("example: plant %q: %w", name, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.watered[name]; !ok || !sight.Can(true, plantThing(name), plantsThing) {
		return 0, fmt.Errorf("example: plant %q: %w", name, store.ErrNotFound)
	}
	return s.owners[name], nil
}

// setWatered records a watering at a time, on the household's day. A second
// watering on one day is still one day.
func (s *Service) setWatered(name string, at time.Time, on dates.Date) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.watered[name]; !ok {
		return fmt.Errorf("example: plant %q: %w", name, store.ErrNotFound)
	}
	s.watered[name] = at
	if i, found := slices.BinarySearchFunc(s.days[name], on, dates.Date.Compare); !found {
		s.days[name] = slices.Insert(s.days[name], i, on)
	}
	return nil
}

// names returns the plants' names in order. The caller holds mu.
func (s *Service) names() []string {
	names := make([]string, 0, len(s.watered))
	for name := range s.watered {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// plants returns every plant with whether it is dry by the family's setting.
func (s *Service) plants(ctx context.Context) ([]Plant, error) {
	set, err := kit.Settings(ctx, s.deps.DB, ID, defaults())
	if err != nil {
		return nil, fmt.Errorf("example: plants: %w", err)
	}
	dryBefore := s.deps.Clock.Now().AddDate(0, 0, -set.DryAfterDays)
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Plant, 0, len(s.watered))
	for _, name := range s.names() {
		at := s.watered[name]
		out = append(out, Plant{Name: name, WateredAt: at, IsDry: !at.After(dryBefore), OwnerID: s.owners[name]})
	}
	return out, nil
}
