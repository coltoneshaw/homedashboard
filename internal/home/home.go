// Package home is the seam between features.
//
// The screens that show several features at once (the shared to-do list,
// Today, a personal dashboard, the Sunday reset, Our year) never import a
// feature package. They read through the interfaces declared here, and each
// feature's Service implements the ones that are its to answer. Until a
// feature lands its stub returns nothing, so every package builds and tests
// alone and the screens simply fill in as features arrive.
//
// It also holds what uses only those interfaces and Foundation's tables: the
// to-do aggregator, the left counts, the star bank's lights and the list of
// integrations.
package home

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Deps is what every feature service is built from.
type Deps struct {
	DB    *store.DB
	Clock clock.Clock
	Bus   *events.Bus
	Log   *slog.Logger
	// Src is one shared pointer: modules.New fills it in after building
	// every service, so a service may hold it from the start and read the
	// others through it once the server is serving.
	Src *Sources
	// PublicURL is the address people reach the app at.
	PublicURL string
	// Version is the build version: the webhook User-Agent, the live stream's
	// hello.
	Version string
	// Secrets are the tokens for outside systems, read from the environment
	// at start. A module reaches one through kit.Connect, never from here.
	Secrets outside.Secrets
	// Outside is what the process holds for outside systems between calls:
	// one, shared by every module. The kit reads it; a module does not.
	Outside *outside.Runtime
}

// For returns the dependencies as one module is given them: the same
// database, clock and bus, and a logger that names the module on every
// line. modules.New builds each service from it.
func (d Deps) For(module string) Deps {
	if d.Log != nil {
		d.Log = d.Log.With("module", module)
	}
	return d
}

// ErrForbidden means the viewer may not see or change this. Handlers answer
// 403.
var ErrForbidden = errors.New("home: forbidden")

// Refused is a domain "no" with a sentence for the person at the screen.
// Handlers answer 409 with Msg.
type Refused struct{ Msg, Type string } //nolint:errname // the build contract fixes the name: every feature returns home.Refused

// Error is the sentence.
func (r Refused) Error() string { return r.Msg }

// Sources is every module as the shared screens see it. modules.New fills
// it from what each module's services implement.
type Sources struct {
	// Integrations are the outside systems the modules declared, each with
	// the id of its module.
	Integrations []Integration
	// Watchers are the services that want to hear when an integration of
	// their module changes, each with the id of its module. They are not
	// behind the module's switch.
	Watchers []ModuleWatcher
	// ModuleOn says whether a module is switched on. modules.New sets it to
	// the registry's own answer, for the kit, which cannot import modules.
	ModuleOn func(ctx context.Context, module string) (bool, error)
	// Pages are a module's plain pages as things (modules.Module.PageThings),
	// so an output's Reveals may name its own module's page. A child's own
	// screen and a page for parents or the wall are left out: their page
	// asks more than the rule on the thing. modules.New sets it, for the
	// kit; a module that is off lists none.
	Pages func(ctx context.Context, module string) ([]Thing, error)
	// NoticeReader is a viewer as a reader of notices, with the modules they
	// may open no page of. modules.New sets it, for NoticeReaderFor.
	NoticeReader func(ctx context.Context, viewer auth.Principal) (store.NoticeReader, error)
	// PushLines are what a phone is told of each type of notice that goes to
	// phones, each with the id of its module.
	PushLines []PushLine
	// GoalOffers are the things modules offer as goals, each with the id of
	// its module.
	GoalOffers []GoalOffer
	// Outputs are what modules give other screens to read, each with the id
	// of its module: every goal offer's output, and those that are not offers.
	Outputs []Output
	// Sayings are the things Talk may add from a typed sentence, each with
	// the id of its module.
	Sayings []Saying
	// ListKinds are the kinds of list modules offer, each with the id of its
	// module. The platform's own (PlatformListKinds) are not in it.
	ListKinds []ListKind
	// Visibles are the services with things a parent can show or hide, each
	// with the id of its module.
	Visibles []ModuleThings
	// Todos are the to-do sources: chores, tasks, meals, goals.
	Todos []TodoSource
	// TodoModule says which module a to-do source belongs to, by the
	// source's key, for the modules a parent can switch off. It names the
	// topics a tick touches; the switch itself is read by the gate
	// internal/modules puts on every source.
	TodoModule map[string]string
	// DayTopics are the topics the services that implement DayBound named,
	// each once, in module order. The midnight refresh tells them all.
	DayTopics []string
	// Events is the calendar.
	Events EventSource
	// Day is the calendar read for one day, with whether anything was kept
	// back from the reader. Nil when no module offers it.
	Day DaySource
	// Contributors add dates to the calendar from other features, in this
	// order: chores (travel), goals (plans and look-forward dates), year
	// (protected dates).
	Contributors []DateContributor
	Weather      WeatherSource
	Dinners      DinnerSource
	// Planner plans a dinner another feature asks for: nil when no module
	// offers it.
	Planner DinnerPlanner
	Chores  ChoreSource
	Year    YearSource
	// GoalUser answers which goals use a module or a thing; nil when no
	// module offers it.
	GoalUser GoalUser
	// GoalSeer answers which goals the reader may see; nil when no module
	// offers it.
	GoalSeer GoalSeer
	// MoneySeer answers which budget categories the reader may see; nil
	// when no module offers it.
	MoneySeer MoneySeer
	// ContactSeer answers which contacts the reader may see; nil when no
	// module offers it.
	ContactSeer ContactSeer
	// GuestSeer answers which projects a contact is coming to; nil when no
	// module offers it.
	GuestSeer GuestSeer
	// HeldSeers answer whether the reader sees the thing a list is held
	// under, by the holding module's id (HeldSeer).
	HeldSeers map[string]HeldSeer
	// TileSeers answer which tiles name a thing the reader may not see,
	// one for each widget whose settings name one (TileSeer).
	TileSeers map[string]TileSeer
	// Quiet says whether the wall is in its quiet hours: nil when no module
	// offers it.
	Quiet QuietHours
	// StartsOff are the modules that are off until a parent switches them
	// on (modules.Module.StartsOff), by id.
	StartsOff map[string]bool
}

// Switches is every module's switch as a parent has set it, with a module
// that StartsOff and has never been switched read as off. A module not in the
// map has never been switched and is on. Read it where the plain rows would
// be, so the two rules are one.
func Switches(ctx context.Context, d Deps) (map[string]bool, error) {
	if read, ok := ctx.Value(switchesKey{}).(map[string]bool); ok {
		return maps.Clone(read), nil
	}
	switches, err := d.DB.ModuleSwitches(ctx)
	if err != nil {
		return nil, fmt.Errorf("home: read module switches: %w", err)
	}
	if d.Src != nil {
		for id := range d.Src.StartsOff {
			if _, set := switches[id]; !set {
				switches[id] = false
			}
		}
	}
	return switches, nil
}

// switchesKey holds, in a request's context, the switches it has read.
type switchesKey struct{}

// WithSwitches is ctx carrying switches, the answer of Switches read earlier
// in the same request, so that what runs under it reads them no more. It is
// for one request alone: never keep the context past it. With nil switches
// it is ctx as it is.
func WithSwitches(ctx context.Context, switches map[string]bool) context.Context {
	if switches == nil {
		return ctx
	}
	return context.WithValue(ctx, switchesKey{}, maps.Clone(switches))
}

// The values of Todo.Due.
const (
	// DueLate was due on an earlier day and is still open. It counts towards
	// the "left" number, like DueToday.
	DueLate = "late"
	// DueToday counts towards today's "left" number.
	DueToday = "today"
	// DueLater is for later this week.
	DueLater = "later"
	// DueMonth is a monthly job that is not pressing yet.
	DueMonth = "month"
)

// The values of Todo.DayPart, in the order a person's list shows them.
const (
	DayPartMorning = iota
	DayPartAnytime
	DayPartEvening
)

// TodoQuery asks a source for the todos of one local date.
type TodoQuery struct {
	Date dates.Date
	// PersonID narrows to one person; zero means everyone.
	PersonID int64
	// Viewer is who is asking; a source leaves out what they may not see.
	Viewer auth.Principal
}

// Todo is one thing for one person to do, whichever feature it comes from.
type Todo struct {
	// Source is the source's Key; with ID it names the todo.
	Source, ID, Title string
	PersonID          int64
	// HelperIDs are the people who help, such as a team's lead.
	HelperIDs []int64
	Done      bool
	// Due is DueLate, DueToday, DueLater or DueMonth.
	Due string
	// Stars is what ticking it earns.
	Stars int
	Note  string
	// DueOn is the day it is due, where the source has one; nil when it has
	// none (a monthly chore, a weekly chore with no weekday, a goal's tick).
	DueOn *dates.Date
	// GivenBy is the person who gave it to PersonID, where the source records
	// one and it was not the person themselves; zero otherwise.
	GivenBy int64
	// DoneAt and DoneBy are when a done to-do was ticked and by whom, where
	// the source records them; nil and zero otherwise.
	DoneAt *time.Time
	DoneBy int64
	// DayPart is DayPartMorning, DayPartAnytime or DayPartEvening.
	DayPart int
	// Order is the source's own order within a person and day part.
	Order int
}

// TodoChange is the answer to ticking or un-ticking a todo.
type TodoChange struct {
	Todo Todo
	// StarsAdded is negative when an un-tick took stars back.
	StarsAdded int
}

// TodoSource is a feature that has things for people to do.
type TodoSource interface {
	// Key is "chore", "task", "mealPrep" or "goal".
	Key() string
	// Todos lists the source's todos for a date, done ones included.
	Todos(ctx context.Context, q TodoQuery) ([]Todo, error)
	// SetDone ticks or un-ticks one todo and publishes the source's own
	// event. An unknown id is store.ErrNotFound; a rule that says no is a
	// Refused. forID is the person the tick is for when a parent ticks on
	// another person's page, and zero when nobody is named: the source
	// credits them (stars, goal entry) and records the signed-in person as
	// who tapped. The route has already refused a forID the reader may not
	// name; the source refuses one that is not on the todo.
	SetDone(ctx context.Context, id string, on dates.Date, done bool, by auth.Principal, forID int64) (TodoChange, error)
}

// Event is one thing on the calendar, already expanded from any repeat.
type Event struct {
	ID string
	// EntryID is the stored entry it came from; zero for a contributed date.
	EntryID                            int64
	Title                              string
	Start, End                         time.Time
	AllDay, Family, Masked, ShowInWeek bool
	// Health is true for an event of a calendar a parent marked as health: its
	// words are already left out. Location is where it is, empty when the
	// words were left out.
	Health   bool
	Location string
	// Editable is true for a stored entry that may be changed or removed;
	// Repeating for one occurrence of something that repeats.
	Editable, Repeating bool
	PersonIDs           []int64
	// Display is "normal" or "background".
	Display string
	// Kind is "event", "travel", "special_date", "goal" or "project".
	Kind      string
	DayLabel  string
	TimeLabel string
	// StartLabel is when it starts, in words: the first half of TimeLabel,
	// or "All day".
	StartLabel string
	// Sources are the calendars the event is on, by person then feed. Empty
	// for a date another feature contributes.
	Sources []EventFeed
	// Page is where a tap on a contributed date opens, as the web routes it:
	// a page its module lists ("/chores/travel") or the page of a board the
	// module holds (kit.BoardsKit.Page). Empty for a stored entry. The
	// platform keeps it only for a reader who may open that page; anything
	// else it leaves out (modules, pagedDates).
	Page string
}

// EventFeed is one calendar an event is on. Name is "Busy" for a calendar
// that shows only its times.
type EventFeed struct {
	// EntryID is the stored entry this copy came from. Server only, never on the wire.
	EntryID  int64
	FeedID   int64
	Name     string
	PersonID int64
}

// EventSource is the calendar: stored entries expanded, masked for the
// viewer, merged with every contributor and sorted by start.
type EventSource interface {
	Events(ctx context.Context, from, to dates.Date, viewer auth.Principal) ([]Event, error)
}

// DaySource is the calendar for one day, for a screen that must say when
// something was left out for the reader (kit.Sight's Kept).
type DaySource interface {
	// DayEvents is what Events gives for the one day, and kept is true when
	// a calendar the reader may not see was left out of it. The events are
	// the ones that overlap the day, so one that began yesterday or ends
	// tomorrow is in.
	DayEvents(ctx context.Context, on dates.Date, viewer auth.Principal) (events []Event, kept bool, err error)
}

// DateContributor is a feature that puts dates on the calendar without
// storing calendar entries: a trip, a goal's planned night, a protected date.
type DateContributor interface {
	Dates(ctx context.Context, from, to dates.Date, viewer auth.Principal) ([]Event, error)
}

// Weather is the current reading.
type Weather struct {
	TempF, HighF int
	Condition    string
	// Source is "manual" or "home_assistant".
	Source string
	// Text is the finished pill text, or "Weather not connected".
	Text       string
	ObservedAt time.Time

	// The richer reading the weather tile shows. Zero when the source has
	// only the pill's fields.
	FeelsF      int
	Sky         string // "sun", "cloud" or "rain"
	LowF        int
	WindMph     int
	HumidityPct int
	RainPct     int
	Hours       []WeatherHour
	Days        []WeatherDay
}

// WeatherHour is one step of today's forecast.
type WeatherHour struct {
	At    time.Time
	Sky   string
	TempF int
}

// WeatherDay is one day after today in the forecast.
type WeatherDay struct {
	Date        dates.Date
	Sky         string
	HighF, LowF int
}

// WeatherSource is where the weather comes from.
type WeatherSource interface {
	// Current returns the reading and whether it is fit to show as live.
	Current(ctx context.Context) (w Weather, connected bool, err error)
}

// Dinner is one day's dinner as the week strip and Today show it.
type Dinner struct {
	Date dates.Date
	// MealID is zero when nothing is planned.
	MealID                  int64
	Title, ShortTitle, Note string
	ServeTime               dates.TimeOfDay
	DurationMin             int
	// RecipeID is zero when the dinner has no recipe.
	RecipeID int64
	// CookPersonID is who cooks it, zero when nobody is named.
	CookPersonID int64
	TagText      string
	TagAttention bool
	Planned      bool
}

// GetAhead is the one prep step worth doing today for a later meal.
type GetAhead struct {
	PrepStepID              int64
	Heading, Text, ForLabel string
}

// DinnerSource is the meal plan.
type DinnerSource interface {
	// Dinners returns one Dinner per day in the range, with Planned false
	// where there is none.
	Dinners(ctx context.Context, from, to dates.Date) ([]Dinner, error)
	// GetAhead returns nil when there is nothing to get ahead on.
	GetAhead(ctx context.Context, on dates.Date) (*GetAhead, error)
	// PlannedNights counts the dinners planned in the week starting monday.
	PlannedNights(ctx context.Context, monday dates.Date) (planned, total int, err error)
}

// NightPlan is what DinnerPlanner did with a night.
type NightPlan string

const (
	// NightPlanned is a night that had no dinner and now has one.
	NightPlanned NightPlan = "planned"
	// NightKept is a night that already had a dinner, left as it was.
	NightKept NightPlan = "kept"
	// NightOff is the meal plan's module switched off: nothing was written.
	NightOff NightPlan = "off"
	// NightOutOfReach is a day the meal plan does not plan (too far ahead or
	// back): nothing was written.
	NightOutOfReach NightPlan = "out_of_reach"
)

// DinnerPlanner is the meal plan taking a night another feature asks for,
// such as a project's dinner: a night in the meal plan's own words, its
// recipe picked later. It takes nothing that names the asker: the meal plan
// is the whole family's, and who sees the asker can change later. The link
// from the asker to its night stays with the asker.
type DinnerPlanner interface {
	// PlanNightTx plans a dinner on the date inside tx, so the
	// caller's transaction keeps it or drops it with its own writes. A night
	// that already has a dinner is never replaced. by is who planned it,
	// zero for nobody. The caller has checked that by may plan a dinner.
	PlanNightTx(ctx context.Context, tx store.Tx, on dates.Date, by int64) (NightPlan, error)
}

// PersonCount is one person's share of a week's jobs.
type PersonCount struct {
	PersonID    int64
	Done, Total int
}

// ChoreWeekStats is a week of weekly jobs, counted.
type ChoreWeekStats struct {
	Done, Total int
	PerPerson   []PersonCount
	// BestStreak is a finished sentence, or empty when nobody has one.
	BestStreak string
}

// Pairing is one chore team for a week. KidPersonID is zero when the team
// has no kid that week.
type Pairing struct {
	TeamName                  string
	LeadPersonID, KidPersonID int64
}

// Travel is somebody away from one day to another, inclusive. PersonID is zero
// for a trip for the whole household: it is one entry, never one for each
// person, so a household goal can pause for it alone. Includes asks whether it
// covers a person on a day.
type Travel struct {
	PersonID int64
	From, To dates.Date
}

// Includes says whether the trip has person away on day: a household trip has
// everyone away.
func (t Travel) Includes(person int64, day dates.Date) bool {
	return (t.PersonID == 0 || t.PersonID == person) && day.Between(t.From, t.To)
}

// ChoreSource is the chores feature.
type ChoreSource interface {
	WeekStats(ctx context.Context, monday dates.Date) (ChoreWeekStats, error)
	Pairings(ctx context.Context, monday dates.Date) (pairs []Pairing, swapped bool, err error)
	Travel(ctx context.Context, from, to dates.Date) ([]Travel, error)
}

// QuietHours is the wall's quiet hours for sounds: the window in which it
// makes none. A module that makes a sound on request reads it so it keeps the
// household's rule and holds no copy of it.
type QuietHours interface {
	// QuietNow is true while quiet hours are on and it is inside them, by the
	// household's clock. It is false when they are off.
	QuietNow(ctx context.Context) (bool, error)
}

// YearSource is the Our year feature.
type YearSource interface {
	// Current returns the current plan's year and word; ok is false when
	// there is no current plan.
	Current(ctx context.Context) (year int, word string, ok bool, err error)
}

// ErrNeedsParent is ErrForbidden for something a parent could do: the
// reader is refused only for not being one. Fail answers 403 with the
// problem type kit.ParentNeeded, so the app can ask for a parent's PIN and
// send the change again. It is never returned to a parent.
var ErrNeedsParent = fmt.Errorf("%w: needs a parent", ErrForbidden)
