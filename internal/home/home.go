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
	"log/slog"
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
type Refused struct{ Msg string } //nolint:errname // the build contract fixes the name: every feature returns home.Refused

// Error is the sentence.
func (r Refused) Error() string { return r.Msg }

// Sources is every module as the shared screens see it. modules.New fills
// it from what each module's services implement.
type Sources struct {
	// Integrations are the outside systems the modules declared, each with
	// the id of its module.
	Integrations []Integration
	// GoalOffers are the things modules offer as goals, each with the id of
	// its module.
	GoalOffers []GoalOffer
	// Visibles are the services with things a parent can show or hide, each
	// with the id of its module.
	Visibles []ModuleThings
	// Todos are the to-do sources: chores, tasks, meals, goals.
	Todos []TodoSource
	// TodoModule says which module a to-do source belongs to, by the
	// source's key, for the modules a parent can switch off. Switched off,
	// the module's to-dos leave everyone's list. A source that is not here
	// is always listed.
	TodoModule map[string]string
	// Events is the calendar.
	Events EventSource
	// Contributors add dates to the calendar from other features, in this
	// order: chores (travel), goals (plans and look-forward dates), year
	// (protected dates).
	Contributors []DateContributor
	Weather      WeatherSource
	Dinners      DinnerSource
	Goals        GoalSource
	Chores       ChoreSource
	Year         YearSource
}

// The values of Todo.Due.
const (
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
	// Due is DueToday, DueLater or DueMonth.
	Due string
	// Cadence is "weekly" or "monthly" for a chore, empty otherwise.
	Cadence string
	// Stars is what ticking it earns.
	Stars int
	Note  string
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
	// Refused.
	SetDone(ctx context.Context, id string, on dates.Date, done bool, by auth.Principal) (TodoChange, error)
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
	// Kind is "event", "travel", "special_date" or "goal".
	Kind      string
	DayLabel  string
	TimeLabel string
	// Sources are the calendars the event is on, by person then feed. Empty
	// for a date another feature contributes.
	Sources []EventFeed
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
	RecipeID     int64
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

// GoalStatus is how a goal is going: a tone ("ok", "push", "over") and a few
// words.
type GoalStatus struct{ Tone, Label string }

// VizCell is one box, day, month or rung of a goal drawing.
type VizCell struct {
	Label string
	// State is one of done, planned, open, yes, no, now, soon, current,
	// upcoming.
	State string
	// Height is 0 to 100, for ladders only.
	Height int
}

// GoalViz is the drawing of a goal's progress, already worked out.
type GoalViz struct {
	// Type is one of boxes, days, months, ladder, countdown, text.
	Type          string
	Total, Filled int
	Cells         []VizCell
	Value, Unit   string
	Text          string
}

// GoalSlice is one person's share of one goal, as their dashboard and Today
// show it. It mirrors wire.GoalSlice.
type GoalSlice struct {
	GoalID, PersonID int64
	// Kind is one of the six goal kinds; KindLabel says it in words.
	Kind, KindLabel   string
	Title, ShortTitle string
	Caption           string
	Segments, Filled  int
	Footer            string
	// ActionLabel is the quick-log button's text; empty when the goal has no
	// quick action.
	ActionLabel string
	Viz         GoalViz
}

// PillarGoals is one pillar's goals as Our year shows them.
type PillarGoals struct {
	PillarID int64
	// Count is the goals the viewer can see plus HiddenParentCount.
	Count, HiddenParentCount int
	Chips                    []GoalChip
}

// GoalChip is one goal on a pillar card.
type GoalChip struct {
	GoalID     int64
	ShortTitle string
	OwnerIDs   []int64
	Family     bool
}

// GoalCheckin is one goal's row on the Sunday reset: a summary and one pill,
// the action when ActionLabel is set and the status otherwise.
type GoalCheckin struct {
	GoalID                int64
	Title, Summary        string
	Status                *GoalStatus
	ActionLabel, ActionTo string
}

// GoalSource is the goals feature.
type GoalSource interface {
	// Slices returns every slice the viewer may see, in display order, one
	// per goal and owner.
	Slices(ctx context.Context, viewer auth.Principal) ([]GoalSlice, error)
	ByPillar(ctx context.Context, viewer auth.Principal) ([]PillarGoals, error)
	Checkins(ctx context.Context, closingMonday dates.Date, viewer auth.Principal) ([]GoalCheckin, error)
	// QuickLog adds one, today, to a goal whose slice has an action label,
	// and returns the new slice. It answers a Refused when the goal has no
	// quick action and ErrForbidden when the viewer may not see it.
	QuickLog(ctx context.Context, goalID int64, viewer auth.Principal) (GoalSlice, error)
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

// Travel is a person away from one day to another, inclusive.
type Travel struct {
	PersonID int64
	From, To dates.Date
}

// ChoreSource is the chores feature.
type ChoreSource interface {
	WeekStats(ctx context.Context, monday dates.Date) (ChoreWeekStats, error)
	Pairings(ctx context.Context, monday dates.Date) (pairs []Pairing, swapped bool, err error)
	Travel(ctx context.Context, from, to dates.Date) ([]Travel, error)
}

// YearSource is the Our year feature.
type YearSource interface {
	// Current returns the current plan's year and word; ok is false when
	// there is no current plan.
	Current(ctx context.Context) (year int, word string, ok bool, err error)
}
