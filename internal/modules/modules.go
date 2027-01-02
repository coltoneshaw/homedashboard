// Package modules is the one list of the dashboard's modules on the server:
// what each is called, whether a parent may switch it off, and the services
// that are its backend.
//
// Everything else is read from the list. A service says what it brings by
// what it implements, and New finds it by type assertion:
//
//   - Router: its endpoints, served under the module and off when it is off.
//   - Jobber: its background jobs, which rest while the module is off.
//   - home.Integrator: the outside systems it uses. One that declares a
//     Sync gets its job from here too.
//   - home.GoalOfferer: the things it has that can become goals, and the
//     numbers for them.
//   - home.PushLiner: what a phone is told of each of its notices that may
//     leave the house. A type with no line never does.
//   - Seeder: its sample rows.
//   - Starter and Stopper: what it does when its module comes on and goes
//     off, at boot, at shutdown and when a parent flips the switch.
//   - events.Sink: it hears every event before the screens do.
//   - the interfaces in internal/home (TodoSource, DateContributor,
//     ChoreSource, ...): what it offers the screens that show several
//     modules at once.
//
// So a new module is one entry in New, and a new ability of an existing one
// is a method on its service. The frontend keeps the other half (pages,
// tiles, sheets) under web/src/modules; a test holds the two lists to the
// same ids.
package modules

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/calendar"
	"github.com/coltoneshaw/homedashboard/internal/chores"
	"github.com/coltoneshaw/homedashboard/internal/contacts"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/feeds"
	"github.com/coltoneshaw/homedashboard/internal/fitness"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/house"
	"github.com/coltoneshaw/homedashboard/internal/idle"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/money"
	moneyynab "github.com/coltoneshaw/homedashboard/internal/money/ynab"
	"github.com/coltoneshaw/homedashboard/internal/movies"
	"github.com/coltoneshaw/homedashboard/internal/projects"
	"github.com/coltoneshaw/homedashboard/internal/push"
	"github.com/coltoneshaw/homedashboard/internal/rewards"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/speech"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/tasks"
	"github.com/coltoneshaw/homedashboard/internal/themes"
	"github.com/coltoneshaw/homedashboard/internal/today"
	"github.com/coltoneshaw/homedashboard/internal/voice"
	"github.com/coltoneshaw/homedashboard/internal/weather"
	"github.com/coltoneshaw/homedashboard/internal/webhook"
	"github.com/coltoneshaw/homedashboard/internal/worker"
	"github.com/coltoneshaw/homedashboard/internal/year"
)

// Module is one part of the dashboard a family can have or not have.
type Module struct {
	// ID is the module's key, the same as its folder under web/src/modules.
	ID string
	// Name is what Admin calls it.
	Name string
	// About is one line on what switching it off takes away.
	About string
	// Core modules are always on: without them there is no wall to come
	// back to, or no way to switch anything back on.
	Core bool
	// StartsOff says the module is off until a parent switches it on: a
	// module nobody has switched is otherwise on. It is for a module that
	// speaks or reaches out and must not begin by surprise. A switch a parent
	// has set, either way, is the answer. A core module cannot start off.
	StartsOff bool
	// DevOnly is a module for the people building the app: GET /modules
	// lists it only when the server runs as a dev build (version "dev"), and
	// the frontend leaves it out of a release build.
	DevOnly bool
	// Pages are the module's screens, each the address the frontend answers
	// it at: a test holds the two lists equal. The first is the one its dock
	// entry opens.
	Pages []Page
	// Widgets are the kinds of tile the module brings, each by the id its
	// manifest gives it, and who may see one on a board: a test holds the
	// list equal to the manifests through docs/catalogue.json. A tile of a
	// widget no module lists is shown to the parents alone.
	Widgets []Widget
	// OpenSettings are the keys of the module's settings (GET
	// /modules/{id}/settings) that are for every reader, the wall included:
	// a parent is sent the whole object, anyone else only these. None by
	// default, so a setting is closed until it is listed here.
	OpenSettings []string
	// Services are the module's backend, in the order they seed and
	// contribute. Empty for a module that is only screens so far.
	Services []any
}

// Widget is one kind of tile, and who may see a tile of it on a board
// (docs/visibility.md, "Tiles"). GET /boards/{key} leaves out every tile
// whoever asks may not see, so a screen never draws one it would only be
// refused.
type Widget struct {
	// ID is the widget's id in its manifest: "money.used".
	ID string
	// Seen is the Path of a page, of any module: a tile of this widget is
	// shown to whoever may open that page, so the page's rule decides.
	// Empty for a widget shown to everyone who sees the board, and
	// ParentsAlone for one whose reads answer only a parent, which no rule
	// opens. A widget the frontend marks isParentsOnly has one; a test holds
	// the two equal.
	Seen string
}

// ParentsAlone is Widget.Seen for a widget only a parent is sent: one whose
// route refuses every reader who is not a parent, so tying it to a page a
// parent may open to others would send them a tile that can only fail.
const ParentsAlone = "parents"

// open lists widgets that are shown to everyone who sees their board.
func open(ids ...string) []Widget {
	out := make([]Widget, 0, len(ids))
	for _, id := range ids {
		out = append(out, Widget{ID: id})
	}
	return out
}

// seenOn lists widgets that are shown to whoever may open the page at path.
func seenOn(path string, ids ...string) []Widget {
	out := open(ids...)
	for i := range out {
		out[i].Seen = path
	}
	return out
}

// DevVersion is the version a build made without a release carries.
const DevVersion = "dev"

// Page is one screen of a module. A page of a module a parent can switch
// off is also a thing a parent can show to some of the family and not the
// rest (docs/visibility.md): someone who may not see it is not told of it,
// so it is not in their dock and its address is not a page. A core module's
// pages are everyone's, always: they are the wall, except one marked
// ParentsOrWallOnly (Admin's).
type Page struct {
	// Path is the route's path in the module's manifest: "/goals/year".
	Path string
	// Key names the page among its module's, in its thing's id:
	// "goals.page.year". Empty for the module's first page, "goals.page".
	Key string
	// Name is what a parent reads in Admin: "Our year". Left out, the
	// module's own name.
	Name string
	// Under is the Path of the page this one is reached from, "" for a
	// first page. A rule on a page covers the pages under it.
	Under string
	// Closed is who sees it when no parent has said: the parents alone.
	Closed bool
	// ParentsOrWallOnly is a page that is not sent to anyone signed in who
	// is not a parent: GET /modules sends it to a parent (signed in by PIN
	// or the proxy, or a token with the admin scope) and to an enrolled
	// screen with nobody signed in, and not to a signed-in kid, a token
	// without the admin scope, or a browser nobody enrolled (which has no
	// reads at all). The bare wall gets it because the page itself asks a
	// parent for their PIN. Unlike Closed, no parent can open it to others:
	// it is not a thing in Visibility, so it works on a core module's page,
	// as Admin's does. It is what the server lists, not the gate: the
	// module's endpoints refuse a reader who is not a parent on their own.
	ParentsOrWallOnly bool
	// KidName, when set, gives the page a child's own screen: a thing under
	// the page ("money.page.kid"), open, named this in Admin. A child signed
	// in as themselves is sent the page while the nearest rule on that
	// screen or the pages above it lets them, and with none they are.
	KidName string
}

// kidThing is the id the page's child's own screen is kept under.
func (m Module) kidThing(p Page) string { return pageThing(m.ID, p) + ".kid" }

// pageThing is the id a page's rule is kept under.
func pageThing(module string, p Page) string {
	if p.Key == "" {
		return module + ".page"
	}
	return module + ".page." + p.Key
}

// pageChain is a page as kit.Sees is asked about it: itself, then each
// page it is under, nearest first.
func (m Module) pageChain(p Page) []string {
	chain := []string{pageThing(m.ID, p)}
	// A page under itself would never end; no module is that deep.
	for range m.Pages {
		i := slices.IndexFunc(m.Pages, func(each Page) bool { return each.Path == p.Under })
		if p.Under == "" || i < 0 {
			break
		}
		p = m.Pages[i]
		chain = append(chain, pageThing(m.ID, p))
	}
	return chain
}

// PageThings lists a module's pages as things, each after the page it is
// under. A core module has none: its pages cannot be hidden.
func (m Module) PageThings() []home.Thing {
	if m.Core {
		return nil
	}
	things := make([]home.Thing, 0, len(m.Pages))
	var under func(path, parent string)
	under = func(path, parent string) {
		for _, p := range m.Pages {
			// The length is what stops a page that names itself.
			if p.Under != path || len(things) == len(m.Pages) {
				continue
			}
			name := p.Name
			if name == "" {
				name = "The " + m.Name + " page"
			}
			id := pageThing(m.ID, p)
			things = append(things, home.Thing{ID: id, Name: name, Parent: parent, Open: !p.Closed})
			under(p.Path, id)
		}
	}
	under("", "")
	for _, p := range m.Pages {
		if p.KidName != "" {
			things = append(things, home.Thing{ID: m.kidThing(p), Name: p.KidName, Parent: pageThing(m.ID, p), Open: true})
		}
	}
	return things
}

// PagesFor returns the paths of the module's pages a viewer may open, in
// the order they are declared.
func (m Module) PagesFor(sight kit.Sight) []string {
	paths := make([]string, 0, len(m.Pages))
	for _, p := range m.Pages {
		if m.opens(sight, p) || !p.ParentsOrWallOnly && m.kidMaySee(sight, p) {
			paths = append(paths, p.Path)
		}
	}
	return paths
}

// opens is whether a viewer may open a page as it is, not counting a
// child's own screen at it.
func (m Module) opens(sight kit.Sight, p Page) bool {
	if p.ParentsOrWallOnly {
		return sight.Parent() || sight.Wall()
	}
	return m.Core || sight.Can(!p.Closed, m.pageChain(p)...)
}

// kidMaySee is whether a child signed in as themselves is let open a page
// as their own screen: the nearest rule on the screen or the pages above
// it decides, and with none they are.
func (m Module) kidMaySee(sight kit.Sight, p Page) bool {
	return p.KidName != "" && sight.Child() && sight.Can(true, append([]string{m.kidThing(p)}, m.pageChain(p)...)...)
}

// Router is a service with endpoints of its own. It registers them with
// kit.Op; the server marks them as the module's.
type Router interface {
	Routes(api huma.API)
}

// Jobber is a service with background jobs.
type Jobber interface {
	Jobs() []worker.Job
}

// Seeder is a service that writes sample rows for the seed command, through
// the store only.
type Seeder interface {
	Seed(ctx context.Context, env *seed.Env) error
}

// Starter is a service with something to do when its module comes on: open
// a connection, warm a cache, begin listening. It is called at boot for a
// module that is on, and when a parent switches the module on.
type Starter interface {
	Start(ctx context.Context) error
}

// Stopper is a service with something to undo when its module goes off. It
// is called at shutdown for a module that is running, and when a parent
// switches the module off.
type Stopper interface {
	Stop(ctx context.Context) error
}

// Registry is the modules, built once over the shared dependencies.
type Registry struct {
	deps home.Deps
	list []Module
	log  *slog.Logger

	// mu guards running, and keeps one module from being started and
	// stopped at the same moment.
	mu      sync.Mutex
	running map[string]bool

	// widgets is who may see a tile of each widget, by its id. It is made
	// once, in Of, and only read after.
	widgets map[string]seenBy
}

// StandIns is what the server needs to send each integration that has a
// stand-in (internal/mock) there, read before the modules are built since
// building them already reads a rerouted address. Each is the one its
// module's Integration carries, and a test holds the two lists equal. The
// platform names no integration: it reads this.
func StandIns() []home.StandIn {
	return []home.StandIn{moneyynab.StandIn, calendar.StandIn, fitness.StandIn, idle.StandIn, movies.StandIn, meals.StandIn, house.StandIn, speech.StandIn, voice.StandIn, voice.ReadStandIn}
}

// New builds every module's services from deps and connects them: it fills
// deps.Src with what each offers the shared screens, and hangs every sink on
// the bus. deps.Src is the one pointer the services share; New makes one
// when it is nil.
func New(deps home.Deps) *Registry {
	if deps.Src == nil {
		deps.Src = &home.Sources{}
	}
	return Of(deps, []Module{
		{
			ID: "today", Name: "Today", About: "The main page of the wall.", Core: true,
			Pages:    []Page{{Path: "/today"}},
			Services: []any{today.New(deps.For("today"))},
			Widgets:  open("today.leave", "today.plan"),
		},
		{
			ID: "calendar", Name: "Calendar", About: "Everyone's day and the week ahead.",
			Pages:        []Page{{Path: "/calendar"}},
			OpenSettings: []string{"monthView"},
			Services:     []any{calendar.New(deps.For("calendar")), weather.New(deps.For("calendar"))},
			Widgets:      open("calendar.day", "calendar.week", "calendar.month", "calendar.weather", "calendar.timer"),
		},
		{
			ID: "chores", Name: "Chores", About: "Jobs, stars and what is up for grabs.",
			Pages: []Page{
				{Path: "/chores"},
				{Path: chores.TravelPage, Key: "travel", Name: "Travel", Under: "/chores", Closed: true},
			},
			Services: []any{chores.New(deps.For("chores")), rewards.New(deps.For("chores"))},
			Widgets:  append(open("chores.race", "chores.person", "chores.bank", "chores.grabs", "chores.rewards", "chores.mine", "chores.stars", "chores.week", "chores.fourWeeks"), Widget{ID: "chores.travel", Seen: ParentsAlone}),
		},
		{
			ID: "meals", Name: "Meals", About: "Dinner tonight, the week's plan and what is in stock.",
			Pages:    []Page{{Path: "/meals"}, {Path: "/stock", Key: "stock", Name: "What we have", Under: "/meals"}},
			Services: []any{meals.New(deps.For("meals"))},
			Widgets:  open("meals.tonight", "meals.week", "meals.days", "meals.groceries", "meals.stock"),
		},
		{
			ID: home.PlatformListModule, Name: "Lists", About: "The lists a parent makes, each on a tile and a page of its own.", Core: true,
			Pages:   []Page{{Path: "/lists/:id"}},
			Widgets: open("lists.list"),
		},
		{
			ID: "goals", Name: "Goals", About: "The year's goals, the Sunday reset and the family's word.",
			Pages: []Page{
				{Path: "/goals/year", Key: "year", Name: "Our year", Under: "/goals/:personId?"},
				{Path: "/goals/reset", Key: "reset", Name: "Sunday reset", Under: "/goals/:personId?"},
				{Path: "/goals/:personId?"},
			},
			Services: []any{goals.New(deps.For("goals")), year.New(deps.For("goals"))},
			Widgets:  append(seenOn("/money", "goals.money"), open("goals.year", "goals.goal", "goals.kept", "goals.mine", "goals.record", "goals.history", "goals.pace", "goals.people", "goals.steps", "goals.about", "goals.summary", "goals.note", "goals.streaks", "goals.dates", "goals.all", "goals.due", "goals.activity")...),
		},
		{
			ID: "speech", Name: "Read to me", About: "Reads a sentence aloud through the wall's speakers, in a voice that runs in the house.",
			StartsOff: true, Services: []any{speech.New(deps.For("speech"))},
		},
		{
			ID: "voice", Name: "Talk", About: "Say a sentence and it becomes the groceries and to-dos it names, added once you agree.",
			StartsOff: true, Services: []any{voice.New(deps.For("voice"))},
		},
		{
			// Before projects: a project's sample guests are its contacts.
			ID: "contacts", Name: "People", About: "The people outside the house the family keeps birthdays and anniversaries for.",
			Pages:    []Page{{Path: "/people"}, {Path: "/people/:id", Key: "person", Name: "A person", Under: "/people"}},
			Services: []any{contacts.New(deps.For("contacts"))},
		},
		{
			ID: "projects", Name: "Projects", About: "A day to get ready for, such as hosting, a move or a trip: a board and a list made together.",
			Services: []any{projects.New(deps.For("projects"))},
			Widgets:  open("projects.coming"),
		},
		{
			ID: "house", Name: "House", About: "Lights, doors and the rest of the house.",
			Pages:    []Page{{Path: "/house"}},
			Services: []any{house.New(deps.For("house"))},
			Widgets:  open("house.lights", "house.scenes", "house.speakers", "house.cameras", "house.around", "house.vacuum"),
		},
		{
			ID: "movies", Name: "Movies", About: "What to watch on family night.",
			Pages:    []Page{{Path: "/movies"}},
			Services: []any{movies.New(deps.For("movies"))},
			Widgets:  open("movies.friday", "movies.search", "movies.home", "movies.new", "movies.waiting", "movies.coming"),
		},
		{
			ID: "fitness", Name: "Fitness", About: "Each parent's training week and whether they are on pace.",
			// Open: each parent's training is a thing of its own, closed by default,
			// so a reader not shown it gets the page and the quiet tile only.
			Pages: []Page{
				{Path: "/fitness"},
				{Path: "/fitness/lift", Key: "lift", Name: "Lift", Under: "/fitness", Closed: true},
			},
			Services: []any{fitness.New(deps.For("fitness"))},
			Widgets:  open("fitness.done", "fitness.week", "fitness.log", "fitness.people", "fitness.lifts", "fitness.next", "fitness.lift"),
			// The unit every weight on a fitness screen is written in.
			OpenSettings: []string{"weightUnit"},
		},
		{
			ID: "money", Name: "Money", About: "The budget as shares, and what is waiting for a yes.",
			// The parents' own page, until one of them shows it to someone. A child
			// signed in as themselves has their own screen at it, under it: a rule
			// on the page or on that screen decides.
			Pages:    []Page{{Path: "/money", Closed: true, KidName: "A child's own Money screen"}},
			Services: []any{money.New(deps.For("money"))},
			Widgets:  append(seenOn("/money", "money.used", "money.days", "money.budget", "money.spending", "money.went", "money.savings", "money.flow", "money.year", "money.waiting", "money.accounts", "money.checkin", "money.coming", "money.linked"), open("money.kidGoal", "money.kidSpending", "money.kidStreak", "money.kidDays", "money.kidClimb", "money.kidKept", "money.kidFamily", "money.kidBuys", "money.kidLast")...),
		},
		{
			ID: "me", Name: "People", About: "Each person's own page and to-dos.", Core: true,
			Pages:    []Page{{Path: "/me/:personId"}},
			Services: []any{tasks.New(deps.For("me"))},
			Widgets:  open("me.person", "me.day", "me.next", "me.todos"),
		},
		{
			ID: "basics", Name: "Basic tiles", About: "Tiles a parent fills in: a note, a countdown, a number, progress, news headlines and stock prices.",
			Services: []any{feeds.New(deps.For("basics"))},
			Widgets:  open("basics.clock", "basics.note", "basics.countdown", "basics.number", "basics.progress", "basics.daySquares", "basics.news", "basics.stocks"),
		},
		{
			ID: "idle", Name: "Idle photos", About: "A collage of photos on the wall when nobody is touching it.",
			Services: []any{idle.New(deps.For("idle"))},
		},
		{
			ID: "design", Name: "Design system", About: "The page that shows every part the wall is built from.", DevOnly: true,
			Pages: []Page{
				{Path: "/design"},
				{Path: "/design/widgets", Key: "widgets", Name: "Widget playground", Under: "/design"},
				{Path: "/design/mockups/tile-states", Key: "tile-states", Name: "Tile states mockup", Under: "/design"},
				{Path: "/design/mockups/money-kids", Key: "money-kids", Name: "Kids' Money mockup", Under: "/design"},
				{Path: "/design/mockups/phone", Key: "phone", Name: "Phone mockup", Under: "/design"},
			},
			Widgets: open("design.about", "design.list", "design.counts", "design.who", "design.needs"),
		},
		{
			ID: "admin", Name: "Admin", About: "These pages.", Core: true,
			Pages:    []Page{{Path: "/admin/*", ParentsOrWallOnly: true}},
			Services: []any{themes.New(deps.For("admin")), webhook.New(deps.For("admin")), push.New(deps.For("admin"))},
		},
	})
}

// Of builds a registry over a list of modules whose services are already
// made. New is this with the dashboard's own list; a test hands it another.
func Of(deps home.Deps, list []Module) *Registry {
	if deps.Src == nil {
		deps.Src = &home.Sources{}
	}
	log := deps.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	r := &Registry{deps: deps, list: list, log: log, running: map[string]bool{}, widgets: map[string]seenBy{}}
	r.connect()
	if deps.Bus != nil {
		// A change a parent made through another copy reaches this copy's watchers.
		deps.Bus.AddSink(kit.RemoteWatchers(r.deps))
	}
	for m := range list {
		for _, w := range list[m].Widgets {
			by := seenBy{everyone: w.Seen == "", of: list[m]}
			for o := range list {
				owner := &list[o]
				if i := slices.IndexFunc(owner.Pages, func(p Page) bool { return p.Path == w.Seen }); i >= 0 {
					by.module, by.page = *owner, owner.Pages[i]
				}
			}
			// A widget tied to a page nobody has is shown to the parents
			// alone; a test refuses one.
			r.widgets[w.ID] = by
		}
	}
	return r
}

// seenBy is who may see a tile of one widget: everyone who sees the board,
// or whoever may open one page. A zero page with everyone false is the
// parents alone.
type seenBy struct {
	// of is the module that lists the widget; module is the one whose page
	// the widget is tied to.
	of       Module
	everyone bool
	module   Module
	page     Page
}

// ModuleOf is the module that lists a widget, and false for a widget no
// module lists.
func (r *Registry) ModuleOf(widget string) (Module, bool) {
	by, ok := r.widgets[widget]
	return by.of, ok
}

// SeesWidget says whether a viewer may see a tile of this widget on a board
// (docs/visibility.md, "Tiles"). A parent sees every tile. Anyone else sees
// a widget shown to everyone, and one tied to a page they may open; a widget
// no module lists, one that is ParentsAlone, or one tied to a page that is
// not there, is for the parents alone. It asks sight.Can, so a no counts toward Kept.
func (r *Registry) SeesWidget(sight kit.Sight, widget string) bool {
	if sight.Parent() {
		return true
	}
	by, ok := r.widgets[widget]
	switch {
	case !ok:
		return false
	case by.everyone:
		return true
	case by.page.Path == "":
		return false
	}
	return by.module.opens(sight, by.page)
}

// SeesBoard says whether a viewer may read and write the board behind a
// module's page. child is the viewer's own person id when they are a child
// signed in as themselves (sight.Child), and 0 for anyone else. The board a
// page draws is keyed by its module's id ("money"), or starts with it:
//
//   - "money": the module's first page's board, for whoever may open that
//     page as it is.
//   - "money.kid.<id>": that child's own screen at a page with a KidName.
//     A child sees only their own, while the page or their own screen is
//     open to them; anyone else who is not a parent sees it by the page's
//     own rule.
//   - any other key under the module: for whoever is sent one of its pages.
//
// A board of a core module, of no module or of a module with no pages is
// not a page's, and this says yes. A parent sees every board.
func (r *Registry) SeesBoard(sight kit.Sight, child int64, key string) bool {
	id, rest, _ := strings.Cut(key, ".")
	m, ok := r.Find(id)
	if !ok || m.Core || sight.Parent() {
		return true
	}
	i := slices.IndexFunc(m.Pages, func(p Page) bool { return p.Key == "" })
	if i < 0 {
		return true
	}
	if rest == "" {
		return m.opens(sight, m.Pages[i])
	}
	if whose, ok := strings.CutPrefix(rest, "kid."); ok {
		if k := slices.IndexFunc(m.Pages, func(p Page) bool { return p.KidName != "" }); k >= 0 {
			p := m.Pages[k]
			if child == 0 {
				return m.opens(sight, p)
			}
			return whose == strconv.FormatInt(child, 10) && (m.opens(sight, p) || m.kidMaySee(sight, p))
		}
	}
	return len(m.PagesFor(sight)) > 0
}

// OpensBoard is whether a reader may open the board at key, as GET
// /boards/{key} asks it: a made board they may see (kit.SeenMadeBoard), and
// a board behind a module's page they may open (SeesBoard). One they may
// not is store.ErrNotFound, the same as a key nothing answers. made is the
// made board's row and true when key is one. The sight is prepared with
// SightChains first; child is the child signed in as themselves, else 0.
func (r *Registry) OpensBoard(ctx context.Context, sight kit.Sight, child int64, key string) (store.MadeBoard, bool, error) {
	b, made, err := kit.SeenMadeBoard(ctx, r.deps.DB, sight, key)
	if err != nil {
		return store.MadeBoard{}, made, err
	}
	if !r.SeesBoard(sight, child, key) {
		return store.MadeBoard{}, made, store.ErrNotFound
	}
	return b, made, nil
}

// SightChains are the chains SeesWidget and SeesBoard may ask a sight
// about: each page a widget is tied to, and each module's pages and a
// child's own screen at them. A route that asks about many tiles hands them
// to kit.Sight.Prepare once first.
func (r *Registry) SightChains() [][]string {
	var chains [][]string
	for i := range r.list {
		m := &r.list[i]
		for _, p := range m.Pages {
			chains = append(chains, m.pageChain(p))
			if p.KidName != "" {
				chains = append(chains, append([]string{m.kidThing(p)}, m.pageChain(p)...))
			}
		}
	}
	return chains
}

// NoticeReader is a viewer as a reader of notices: who they are, and the
// modules that have pages and send them none of them, whose notices they are
// not sent either. A core module and one with no pages hide nothing.
func (r *Registry) NoticeReader(ctx context.Context, viewer auth.Principal) (store.NoticeReader, error) {
	reader := viewer.NoticeReader()
	if reader.Parent {
		return reader, nil
	}
	sight, err := kit.SeesAs(ctx, r.deps.DB, viewer)
	if err != nil {
		return store.NoticeReader{}, fmt.Errorf("modules: notice reader: %w", err)
	}
	if err := sight.Prepare(r.SightChains()...); err != nil {
		return store.NoticeReader{}, fmt.Errorf("modules: notice reader: %w", err)
	}
	for i := range r.list {
		m := &r.list[i]
		if !m.Core && len(m.Pages) > 0 && len(m.PagesFor(sight)) == 0 {
			reader.Hidden = append(reader.Hidden, m.ID)
		}
	}
	return reader, nil
}

// pushLineMost is the most characters a phone's line has.
const pushLineMost = 40

// badPushLine says what is wrong with a module's line for phones, or "". A
// digit or a "%" is how something about the notice would get in.
func badPushLine(module string, l home.PushLine, have []home.PushLine) string {
	name, ok := strings.CutPrefix(l.Type, module+".")
	switch {
	case !ok || name == "":
		return fmt.Sprintf("for %q, which is not its own", l.Type)
	case strings.TrimSpace(l.Line) != l.Line || l.Line == "" || utf8.RuneCountInString(l.Line) > pushLineMost:
		return fmt.Sprintf("for %s that is not 1 to %d characters", l.Type, pushLineMost)
	case strings.ContainsFunc(l.Line, func(c rune) bool { return c == '%' || unicode.IsNumber(c) || unicode.IsControl(c) }):
		return fmt.Sprintf("for %s with a digit, a %% or a control character", l.Type)
	case slices.ContainsFunc(have, func(o home.PushLine) bool { return o.Type == l.Type }):
		return fmt.Sprintf("for %s twice", l.Type)
	}
	return ""
}

// WidgetsFor lists, in module order, every widget a viewer may see a tile
// of: GET /modules sends it, so a screen builds a board it has no
// arrangement for, and the gallery, from the server's answer. It is
// SeesWidget over every widget a module lists, and nothing else, of the
// modules listed says yes to (GET /modules leaves out a dev-only module in a
// release build); nil lists every module.
func (r *Registry) WidgetsFor(sight kit.Sight, listed func(*Module) bool) []string {
	out := []string{}
	for m := range r.list {
		if listed != nil && !listed(&r.list[m]) {
			continue
		}
		for _, w := range r.list[m].Widgets {
			if r.SeesWidget(sight, w.ID) {
				out = append(out, w.ID)
			}
		}
	}
	return out
}

// connect reads what each service offers and puts it where the shared
// screens and the bus look for it.
func (r *Registry) connect() {
	src := home.Sources{TodoModule: map[string]string{}, StartsOff: map[string]bool{}, TileSeers: map[string]home.TileSeer{}, HeldSeers: map[string]home.HeldSeer{}}
	// owner is who holds each single slot. A second module offering the same
	// source would replace the first in silence, so it is found at start.
	owner := map[string]string{}
	claim := func(slot, module string) {
		if first, taken := owner[slot]; taken {
			panic(fmt.Sprintf("modules: both %s and %s offer %s: it belongs to one module", first, module, slot))
		}
		owner[slot] = module
	}
	for i := range r.list {
		m := &r.list[i]
		if m.StartsOff && !m.Core {
			src.StartsOff[m.ID] = true
		}
		g := r.gateOf(m)
		for _, svc := range m.Services {
			if v, ok := svc.(home.TodoSource); ok {
				claim("the to-do key "+strconv.Quote(v.Key()), m.ID)
				src.Todos = append(src.Todos, g.todos(v))
				if !m.Core {
					src.TodoModule[v.Key()] = m.ID
				}
			}
			if v, ok := svc.(home.DayBound); ok {
				for _, topic := range v.DayTopics() {
					if !slices.Contains(src.DayTopics, topic) {
						src.DayTopics = append(src.DayTopics, topic)
					}
				}
			}
			if v, ok := svc.(home.DateContributor); ok {
				src.Contributors = append(src.Contributors, r.paged(m, g.dates(v)))
			}
			if v, ok := svc.(home.EventSource); ok {
				claim("events", m.ID)
				src.Events = g.events(v)
			}
			if v, ok := svc.(home.DaySource); ok {
				claim("day", m.ID)
				src.Day = g.day(v)
			}
			if v, ok := svc.(home.WeatherSource); ok {
				claim("weather", m.ID)
				src.Weather = g.weather(v)
			}
			if v, ok := svc.(home.DinnerSource); ok {
				claim("dinners", m.ID)
				src.Dinners = g.dinners(v)
			}
			if v, ok := svc.(home.DinnerPlanner); ok {
				claim("dinner planner", m.ID)
				src.Planner = g.planner(v)
			}
			if v, ok := svc.(home.ChoreSource); ok {
				claim("chores", m.ID)
				src.Chores = g.chores(v)
			}
			if v, ok := svc.(home.YearSource); ok {
				claim("year", m.ID)
				src.Year = g.year(v)
			}
			if v, ok := svc.(home.GoalUser); ok {
				claim("goal uses", m.ID)
				src.GoalUser = g.goalUser(v)
			}
			if v, ok := svc.(home.GoalSeer); ok {
				claim("goal seer", m.ID)
				src.GoalSeer = g.goalSeer(v)
			}
			if v, ok := svc.(home.MoneySeer); ok {
				claim("money seer", m.ID)
				src.MoneySeer = g.moneySeer(v)
			}
			if v, ok := svc.(home.ContactSeer); ok {
				claim("contact seer", m.ID)
				src.ContactSeer = g.contactSeer(v)
			}
			if v, ok := svc.(home.GuestSeer); ok {
				claim("guest seer", m.ID)
				src.GuestSeer = g.guestSeer(v)
			}
			if v, ok := svc.(home.HeldSeer); ok {
				// One per module: the kit asks a thing's module, by its id.
				claim("the held seer of "+m.ID, m.ID)
				src.HeldSeers[m.ID] = g.heldSeer(v)
			}
			if v, ok := svc.(home.TileSeer); ok {
				// One per widget; the board asks each seer once for all its tiles.
				seer := g.tileSeer(v)
				for _, w := range v.NamingWidgets() {
					claim("tile seer "+w, m.ID)
					src.TileSeers[w] = seer
				}
			}
			if v, ok := svc.(home.QuietHours); ok {
				claim("quiet hours", m.ID)
				src.Quiet = g.quiet(v)
			}
			if v, ok := svc.(home.Visibles); ok {
				src.Visibles = append(src.Visibles, home.ModuleThings{Module: m.ID, Source: g.things(v)})
			}
			if v, ok := svc.(home.Integrator); ok {
				declared := v.Integrations()
				for i := range declared {
					declared[i].Module = m.ID
					src.Integrations = append(src.Integrations, declared[i])
				}
			}
			if v, ok := svc.(home.IntegrationWatcher); ok {
				// Not behind the module's switch: a disconnect must be heard
				// whether the module is on or not.
				src.Watchers = append(src.Watchers, home.ModuleWatcher{Module: m.ID, Watcher: v})
			}
			if v, ok := svc.(home.GoalOfferer); ok {
				offered := v.GoalOffers()
				for i := range offered {
					// A copy: the service's own list keeps no module.
					offer := offered[i]
					offer.Module = m.ID
					src.GoalOffers = append(src.GoalOffers, offer)
					// An offer is an output: one list of what modules give.
					src.Outputs = append(src.Outputs, offer.Output)
				}
			}
			if v, ok := svc.(home.Outputter); ok {
				given := v.Outputs()
				for i := range given {
					output := given[i]
					output.Module = m.ID
					src.Outputs = append(src.Outputs, output)
				}
			}
			if v, ok := svc.(home.Lister); ok {
				kinds := v.ListKinds()
				for i := range kinds {
					kind := kinds[i]
					if why := home.ValidListKind(m.ID, &kind); why != "" {
						panic(fmt.Sprintf("modules: %s has a list %s", m.ID, why))
					}
					kind.Module = m.ID
					src.ListKinds = append(src.ListKinds, kind)
				}
			}
			if v, ok := svc.(home.Sayable); ok {
				said := v.Sayings()
				for i := range said {
					saying := said[i]
					// A saying with no kind or nothing to do is a mistake in
					// the module, found at start with its module's name.
					if saying.Kind == "" || saying.Add == nil {
						panic(fmt.Sprintf("modules: %s has a saying with no kind or no Add", m.ID))
					}
					// Two modules saying one kind would leave Talk to guess
					// which adds it: a mistake in the lists, found at start.
					for j := range src.Sayings {
						if src.Sayings[j].Kind == saying.Kind {
							panic(fmt.Sprintf("modules: both %s and %s say %q: a kind of saying belongs to one module", src.Sayings[j].Module, m.ID, saying.Kind))
						}
					}
					saying.Module = m.ID
					src.Sayings = append(src.Sayings, saying)
				}
			}
			if v, ok := svc.(home.PushLiner); ok {
				for _, line := range v.PushLines() {
					if why := badPushLine(m.ID, line, src.PushLines); why != "" {
						panic(fmt.Sprintf("modules: %s has a push line %s", m.ID, why))
					}
					line.Module = m.ID
					src.PushLines = append(src.PushLines, line)
				}
			}
			if v, ok := svc.(events.Sink); ok && r.deps.Bus != nil {
				r.deps.Bus.AddSink(v)
			}
		}
	}
	// The platform list is a to-do source of its own: a row given to a
	// person is on their Today. A tick also tells the lists' topic.
	claim("the to-do key "+strconv.Quote(kit.ListTodoKey), home.PlatformListModule)
	src.Todos = append(src.Todos, kit.ListTodoSource(r.deps.For(home.PlatformListModule)))
	src.TodoModule[kit.ListTodoKey] = home.PlatformListModule
	// A key listed twice, no Reveals, money anyone may read, an integration
	// the module does not declare: refused at start.
	if err := home.ValidOutputs(src.Outputs, src.Integrations); err != nil {
		panic(fmt.Sprintf("modules: %v", err))
	}
	if err := home.ValidListKinds(src.ListKinds); err != nil {
		panic(fmt.Sprintf("modules: %v", err))
	}
	if err := home.ValidGoalOffers(src.GoalOffers); err != nil {
		panic(fmt.Sprintf("modules: %v", err))
	}
	// The list tile is the platform's own, so its seer is the kit's and no
	// module's service: a module never reads a list but through the kit.
	if slices.ContainsFunc(r.list, func(m Module) bool {
		return slices.ContainsFunc(m.Widgets, func(w Widget) bool { return w.ID == "lists.list" })
	}) {
		claim("tile seer lists.list", home.PlatformListModule)
		src.TileSeers["lists.list"] = kit.NewListTiles(r.deps.For(home.PlatformListModule))
	}
	src.ModuleOn = r.Enabled
	src.Pages = r.pagesOf
	src.NoticeReader = r.NoticeReader
	*r.deps.Src = src
}

// pagesOf is module's plain pages as things, from PageThings, the one list
// of them, for an output to name. A thing whose page asks more than the
// rule on it is left out, so an output that names it is read by a parent
// alone: a child's own screen (only a child, kidMaySee) and a
// ParentsOrWallOnly page (no rule widens it, opens). A page under one of
// them is left out too, since its chain is no longer listed. A module that
// is off, or not listed, has none.
func (r *Registry) pagesOf(ctx context.Context, module string) ([]home.Thing, error) {
	m, ok := r.Find(module)
	if !ok {
		return nil, nil
	}
	things := m.PageThings()
	if len(things) == 0 {
		return nil, nil
	}
	if off, err := (gate{r: r, module: m.ID}).off(ctx); err != nil || off {
		return nil, err
	}
	asksMore := map[string]bool{}
	for _, p := range m.Pages {
		if p.KidName != "" {
			asksMore[m.kidThing(p)] = true
		}
		if p.ParentsOrWallOnly {
			asksMore[pageThing(m.ID, p)] = true
		}
	}
	return slices.DeleteFunc(things, func(t home.Thing) bool { return asksMore[t.ID] }), nil
}

// Deps returns what the registry was built from, with Src filled in.
func (r *Registry) Deps() home.Deps { return r.deps }

// All returns every module, in dock order.
func (r *Registry) All() []Module { return r.list }

// Find returns the module with this id.
func (r *Registry) Find(id string) (Module, bool) {
	for i := range r.list {
		m := &r.list[i]
		if m.ID == id {
			return *m, true
		}
	}
	return Module{}, false
}

// Enabled says whether a module is on. A core module always is, and so is
// one nobody has switched unless it StartsOff. A module that is not in the list is not on.
func (r *Registry) Enabled(ctx context.Context, id string) (bool, error) {
	m, ok := r.Find(id)
	if !ok {
		return false, nil
	}
	if m.Core {
		return true, nil
	}
	switches, err := home.Switches(ctx, r.deps)
	if err != nil {
		return false, fmt.Errorf("modules: read switches: %w", err)
	}
	on, switched := switches[id]
	return !switched || on, nil
}

// Start brings up every module that is switched on, in list order, and says
// so in the log. A module that is off is named and left alone. It stops at
// the first module that will not start.
func (r *Registry) Start(ctx context.Context) error {
	for i := range r.list {
		m := &r.list[i]
		on, err := r.Enabled(ctx, m.ID)
		if err != nil {
			return err
		}
		if !on {
			r.log.Info("module is switched off, not starting it", "module", m.ID)
			continue
		}
		if err := r.start(ctx, *m); err != nil {
			return err
		}
	}
	return nil
}

// Stop brings down every module that is running, last started first. It
// goes on past a module that will not stop and returns the first error.
func (r *Registry) Stop(ctx context.Context) error {
	var first error
	for i := len(r.list) - 1; i >= 0; i-- {
		if err := r.stop(ctx, r.list[i]); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// Switch records that a module is on or off and starts or stops it to
// match, at once: no restart. Switching a module to what it already is
// changes nothing. The switch is written first, so a module that will not
// start is still on, and is tried again the next time the server starts.
// store.ErrNotFound when there is no such module.
func (r *Registry) Switch(ctx context.Context, id string, on bool) error {
	m, ok := r.Find(id)
	if !ok {
		return fmt.Errorf("modules: switch %q: %w", id, store.ErrNotFound)
	}
	if err := r.deps.DB.ModuleSwitch(ctx, id, on); err != nil {
		return fmt.Errorf("modules: switch %s: %w", id, err)
	}
	if on || m.Core {
		return r.start(ctx, m)
	}
	return r.stop(ctx, m)
}

// Running says whether a module has been started and not stopped.
func (r *Registry) Running(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.running[id]
}

func (r *Registry) start(ctx context.Context, m Module) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.running[m.ID] {
		return nil
	}
	r.log.Info("starting module", "module", m.ID)
	for _, svc := range m.Services {
		v, ok := svc.(Starter)
		if !ok {
			continue
		}
		if err := v.Start(ctx); err != nil {
			r.log.Error("module did not start", "module", m.ID, "service", fmt.Sprintf("%T", svc), "error", err)
			return fmt.Errorf("modules: start %s: %w", m.ID, err)
		}
	}
	r.running[m.ID] = true
	r.log.Info("module started", "module", m.ID)
	return nil
}

func (r *Registry) stop(ctx context.Context, m Module) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.running[m.ID] {
		return nil
	}
	r.log.Info("stopping module", "module", m.ID)
	var first error
	// Its services stop in the reverse of the order they started.
	for i := len(m.Services) - 1; i >= 0; i-- {
		v, ok := m.Services[i].(Stopper)
		if !ok {
			continue
		}
		if err := v.Stop(ctx); err != nil {
			r.log.Error("module service did not stop", "module", m.ID,
				"service", fmt.Sprintf("%T", m.Services[i]), "error", err)
			if first == nil {
				first = fmt.Errorf("modules: stop %s: %w", m.ID, err)
			}
		}
	}
	r.running[m.ID] = false
	r.log.Info("module stopped", "module", m.ID)
	return first
}

// Jobs collects every module's background jobs, after the platform's own.
// A module's job checks the switch each time it is due and does nothing
// while the module is off, so switching one off or back on needs no restart.
func (r *Registry) Jobs() []worker.Job {
	jobs := []worker.Job{home.DayJob(r.deps), auth.SweepJob(r.deps.DB), kit.LogPurgeJob(r.deps)}
	all := r.list
	for i := range all {
		m := &all[i]
		for _, svc := range m.Services {
			v, ok := svc.(Jobber)
			if !ok {
				continue
			}
			for _, job := range v.Jobs() {
				if !m.Core {
					job.Run = r.whileOn(m.ID, job.Run)
				}
				jobs = append(jobs, job)
			}
		}
	}
	// An integration that declares a Sync brings its own job.
	for i := range r.deps.Src.Integrations {
		integration := &r.deps.Src.Integrations[i]
		if integration.Sync == nil {
			continue
		}
		job := kit.SyncJob(r.deps, integration)
		if m, ok := r.Find(integration.Module); ok && !m.Core {
			job.Run = r.whileOn(m.ID, job.Run)
		}
		jobs = append(jobs, job)
	}
	return jobs
}

// whileOn runs a job only while its module is switched on.
func (r *Registry) whileOn(id string, run func(context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		on, err := r.Enabled(ctx, id)
		if err != nil {
			return err
		}
		if !on {
			return nil
		}
		return run(ctx)
	}
}

// SeedSteps returns every module's sample rows for the seed command, in
// list order. The order matters where one module's rows point at another's.
func (r *Registry) SeedSteps() []seed.Step {
	var steps []seed.Step
	all := r.list
	for i := range all {
		m := &all[i]
		for _, svc := range m.Services {
			if v, ok := svc.(Seeder); ok {
				steps = append(steps, seed.Step{Name: fmt.Sprintf("%s (%T)", m.ID, svc), Seed: v.Seed})
			}
		}
	}
	return steps
}
