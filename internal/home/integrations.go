package home

import (
	"context"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// Integration is one outside system, declared by the module that uses it:
// what it is, what it needs, and how to tell whether it is answering. A
// service lists its own by implementing Integrator; Admin shows every one
// with its state, and kit.Connect and kit.Sync reach it.
type Integration struct {
	// Key names it everywhere: in the environment, in the database, in the
	// URL. Lower-case words joined by underscores: "home_assistant".
	Key string
	// Name is what Admin calls it.
	Name string
	// Detail says what it brings to the wall, in a sentence.
	Detail string
	// Secrets are the secrets it needs. Each is read from the environment as
	// INTEGRATION_<KEY>_<NAME> ("TOKEN" for home_assistant is
	// INTEGRATION_HOME_ASSISTANT_TOKEN) or, when the environment does not
	// have it, from what a parent typed in Admin, which the platform keeps
	// sealed. A module only ever reads it through its Conn.
	Secrets []Secret
	// Fields are what a parent sets for it in Admin and what is kept in the
	// database: an address, the name of a calendar. Never a secret.
	Fields []Field
	// Check asks the system something cheap and returns an error when it
	// does not answer as it should. Admin runs it when a parent asks, and
	// kit.Sync records how each run went. Nil for a system that cannot be
	// asked.
	Check func(ctx context.Context, conn *outside.Conn) error
	// Refusals says what a 401 or a 403 from this system means, by status:
	// WrongKey or MissingPermission. A status it does not list is WrongKey.
	// Immich says 403 for a key that lacks a permission, so it lists
	// {403: MissingPermission}; Seerr and Mealie use the default.
	Refusals map[int]string
	// OAuth is set for a system each parent gives their own permission to,
	// from Admin: where they are sent and what is asked for. It needs the
	// secrets CLIENT_ID and CLIENT_SECRET. The work and the check then run
	// once for each person who has connected, as them.
	OAuth *outside.OAuth
	// Sync is how it is read on a timer. The platform makes the job, the
	// "Sync now" button, the log and the notice from it; nil for a
	// system that is only reached when someone asks.
	Sync *Sync
	// InHouse says the system runs inside the household and what is sent
	// to it must not leave: calls skip any proxy, follow no redirect and
	// dial only a loopback or private address.
	InHouse bool
	// PublicOnly says the address called is one somebody else chose, so a
	// call may reach only the public internet: it skips any proxy, follows
	// no redirect and never dials an address inside the household.
	PublicOnly bool
	// Holds is what it has brought in so far, for Admin to list beside it.
	// Nil when there is nothing to list.
	Holds *Holdings
	// Sample says whether the module holds only the rows a seed wrote for
	// it, none from this system. While the connection is off and it says so,
	// the wall shows those rows and marks them as sample. Nil for a module
	// that has none.
	Sample func(ctx context.Context) (bool, error)
	// Hint is one fixed sentence for a parent about what is not set yet,
	// given the settings as kept and the connection's state (the kit's
	// Integration states, such as "connected"). It makes no outside call, reads no
	// secret and must not build its words from a setting's value. "" for
	// nothing to say. Nil for an integration with none.
	Hint func(ctx context.Context, settings map[string]string, state string) string
	// StandIn says how the platform reroutes it to a stand-in with made-up
	// data (cmd/mock), for development. Nil for a system that has none.
	StandIn *StandIn
	// Module is the id of the module that declared it. The registry fills
	// it in.
	Module string
}

// NeedsChoice is what a Sync or a Check returns when the system answered and
// a parent has to choose something before it can be read: not a failure. The
// platform keeps it as a state (nothing is logged as an error or raised, no
// failure is counted) and Admin shows Message at Field.
type NeedsChoice struct { //nolint:errname // named for what it says: a state, not a failure; kit.NeedsChoice builds it
	// Field is the key of the setting to choose.
	Field string
	// Message is the sentence for the parent: "Pick which budget to use."
	Message string
}

// Error is the sentence.
func (n NeedsChoice) Error() string { return n.Message }

// What a refusal from a system means.
const (
	// WrongKey is a key or token the system does not accept.
	WrongKey = "wrong_key"
	// MissingPermission is a key the system knows that may not do this.
	MissingPermission = "missing_permission"
)

// StandIn is what the platform needs to send an integration to a stand-in:
// the variable that turns it on, the made-up secrets that are used in place
// of the real ones, and the addresses that are rerouted. A module declares
// it beside its Integration; the platform reads it from the module list and
// names no integration itself. The stand-ins themselves (internal/mock) take
// their secrets from here, so the server binary never links them.
type StandIn struct {
	// Key is the integration it stands in for.
	Key string
	// Name is what the log calls it, and Made what the stand-in holds:
	// "YNAB" and "data".
	Name, Made string
	// Variable is the environment variable that turns it on and holds its
	// address: "MOCK_YNAB_URL".
	Variable string
	// Secrets are the made-up secrets, by name ("CLIENT_ID"), used in place
	// of INTEGRATION_<KEY>_<NAME>. A real secret is never sent to a stand-in.
	Secrets map[string]string
	// Routes are the addresses the app calls that go to the stand-in.
	Routes []StandInRoute
	// Browser are the addresses a person's browser is sent to that go to
	// MOCK_PUBLIC_URL when it is set. Empty when the browser is never sent
	// to the system.
	Browser []string
}

// StandInRoute sends the calls whose address starts with From to the
// stand-in's address followed by Path.
type StandInRoute struct {
	From, Path string
}

// Holdings is what an integration has brought in, read from the module's
// own tables and never from the outside system.
type Holdings struct {
	// Label names them: "Calendars".
	Label string
	// List returns each of them.
	List func(ctx context.Context) ([]Held, error)
	// Open returns what is inside one, by its ID: a calendar's events. Nil
	// when there is nothing to look into. store.ErrNotFound for an ID it
	// does not have.
	Open func(ctx context.Context, id string) ([]Held, error)
}

// Held is one thing an integration has brought in: a calendar, or an event
// inside one.
type Held struct {
	// ID is what Open is asked for it by.
	ID string
	// Name is what it is called: "Family".
	Name string
	// Detail is how much of it is kept, or when it is: "88 events".
	Detail string
	// SyncedAt is when it was last read; nil when it has not been.
	SyncedAt *time.Time
}

// Sync is the work that keeps a module's rows in step with an outside
// system, and how often it runs.
type Sync struct {
	// Every is how long between runs when nobody is looking.
	Every time.Duration
	// WatchedEvery is how long between runs while someone is looking at
	// what it brings (kit.Watching). Zero means the same as Every.
	WatchedEvery time.Duration
	// RetryAfter is how soon after a failed run it is tried again. The
	// wait doubles with each failure in a row, up to the usual pace, which
	// a run that answers goes straight back to. Zero means a failure waits
	// like any other run.
	RetryAfter time.Duration
	// Run pulls from the system into the module's own tables and says how
	// much it read and how much of that was new. It is safe to call again.
	Run func(ctx context.Context, conn *outside.Conn) (SyncReport, error)
}

// SyncReport is what one run brought, for the log.
type SyncReport struct {
	// Fetched is how many things the system sent.
	Fetched int
	// Changed is how many of the module's rows that added, changed or took
	// away. When it is not zero the module's open screens read again.
	Changed int
	// Summary says what the run found, in a sentence for the log, when
	// there is more to say than the two counts: "3 of 11 calendars shown."
	Summary string
	// Changes are what it added, changed and removed, thing by thing, for
	// the log: home.Added("event", "Soccer practice", "Family"). Never an
	// amount of money, and never the words of something kept private.
	Changes []Change
	// Account names whose account the connection turned out to be, as the
	// system knows it: an email address. Admin shows it beside the person.
	Account string
}

// What a sync did to one thing.
const (
	DidAdded   = "added"
	DidChanged = "changed"
	DidRemoved = "removed"
)

// Change is one thing a sync changed.
type Change struct {
	// Did is DidAdded, DidChanged or DidRemoved.
	Did string
	// What is the kind of thing, in a word: "event".
	What string
	// Name is which one; In is what it belongs to, when that helps: the
	// calendar an event is on.
	Name, In string
	// How says what about it changed, in a word or two, when a module can
	// tell: "renamed", "spent". Never the values themselves.
	How string
}

// Added is a Change for something new.
func Added(what, name, in string) Change {
	return Change{Did: DidAdded, What: what, Name: name, In: in}
}

// Altered is a Change for something that was there and is different now.
func Altered(what, name, in string) Change {
	return Change{Did: DidChanged, What: what, Name: name, In: in}
}

// Removed is a Change for something that is gone.
func Removed(what, name, in string) Change {
	return Change{Did: DidRemoved, What: what, Name: name, In: in}
}

// Secret is one secret an integration needs.
type Secret struct {
	// Name is how the environment and Conn.Secret know it: upper-case
	// words joined by underscores, "API_KEY".
	Name string
	// Label is what Admin calls it: "API key".
	Label string
	// Help says where to get it or what it needs, in one plain line, when
	// there is something to say: "Permissions to tick: album.read,
	// asset.read, asset.view."
	Help string
	// EnvOnly means only the environment may hold it: a typed value is
	// refused before anything is sealed or written, a kept row is never
	// used, and Admin shows no more than whether it is set.
	EnvOnly bool
}

// SecretNames is the names of an integration's secrets, in order.
func (i *Integration) SecretNames() []string {
	names := make([]string, 0, len(i.Secrets))
	for _, s := range i.Secrets {
		names = append(names, s.Name)
	}
	return names
}

// Field is one thing a parent sets for an integration.
type Field struct {
	// Key names it in what is kept and in Conn.Setting.
	Key string
	// Label is what Admin asks for.
	Label string
	// Help says what to type, in a sentence.
	Help string
	// Default is what it is until a parent sets it.
	Default string
	// Required means the integration is not set up until it has a value.
	Required bool
	// Address marks the field that says where its secrets are sent. When a
	// parent changes it, the platform forgets the secrets typed in Admin, so
	// a key never follows a changed address to another server. A field
	// keyed "address" counts as one even when it is not marked.
	Address bool
	// Link marks a field that is a link address: a web address a parent
	// copies or opens, rather than one the server calls. Admin reads it
	// from isLink on the wire, never from the field's key.
	Link bool
	// Choices makes it a choice from a list the system itself gives: which
	// budget, which calendar. Admin asks for the list when a parent opens
	// the settings, so it needs the integration connected first. Nil for a
	// field that is typed.
	Choices func(ctx context.Context, conn *outside.Conn) ([]Choice, error)
	// Named says what a value is when it is an id the system gave: its name
	// and a count of what is in it, from what is kept (it asks nothing of
	// the system). ok is false when nothing kept matches. It is given the
	// value as set, which may be empty.
	Named func(ctx context.Context, value string) (name string, count int, ok bool)
	// Valid says whether a value a parent is about to save can be used, asked
	// before it is stored with the connection as it is kept now. It returns a
	// Refused with a sentence for what is wrong with the value, which is a
	// 422 and leaves the stored setting as it was; any other error means the
	// system could not be asked. It is not asked for an empty value (clearing
	// is always allowed) or for one that did not change. Nil for a field
	// that takes whatever is typed.
	Valid func(ctx context.Context, conn *outside.Conn, value string) error
	// Resync makes the platform run the integration's Sync once, right after
	// a save that changed this field, for a setting that decides what the
	// sync reads. Without a Sync it does nothing.
	Resync bool
}

// Choice is one thing a Field can be set to.
type Choice struct {
	// Value is what is kept; Label is what a parent reads.
	Value, Label string
}

// Integrator is a service that uses outside systems.
type Integrator interface {
	Integrations() []Integration
}

// IntegrationWatcher is a service that must know when a parent changes the
// outside system its module declares: a setting, a key, a connection made or
// taken away. The platform calls it after the change is kept, whether or not
// the module is switched on, so a module can drop what it holds of the old
// connection. It is told the key and nothing else: no setting, no secret.
// A watcher that fails or panics is logged and changes nothing.
type IntegrationWatcher interface {
	IntegrationChanged(ctx context.Context, key string)
}

// ModuleWatcher is a watcher with the id of its module, which the registry
// fills. The platform calls only the watchers of the module that declared the
// integration that changed.
type ModuleWatcher struct {
	Module  string
	Watcher IntegrationWatcher
}

// Planned is one outside system the plan names and no module has built yet.
type Planned struct {
	Key, Name string
	// Detail says what it will bring and which phase of the plan it belongs
	// to.
	Detail string
}

// PlannedIntegrations is the outside systems the plan names, the same for
// every viewer. Each is shown as planned until a module declares an
// Integration with its key, which then takes its place.
func PlannedIntegrations() []Planned {
	return []Planned{
		{
			Key: "home_assistant", Name: "Home Assistant",
			Detail: "Weather, sensors and controls. Phase 3: calendar and house signals, then Phase 6: home and speakers.",
		},
		{
			Key: "google_calendar", Name: "Google Calendar",
			Detail: "Both parents' calendars, flights included. Phase 3: calendar and house signals.",
		},
		{
			Key: "gmail", Name: "Gmail",
			Detail: "School and activity emails turned into dates. Phase 9: voice and AI.",
		},
		{
			Key: "ynab", Name: "YNAB",
			Detail: "The budget, read for Money. Bars without amounts. Phase 7: money.",
		},
		{
			Key: "actual", Name: "Actual Budget",
			Detail: "The budget once it has moved from YNAB, read the same way. Phase 7: money.",
		},
		{
			Key: "immich", Name: "Immich",
			Detail: "A photo collage when the wall is idle. Phase 3: calendar and house signals.",
		},
		{
			Key: "plex", Name: "Plex",
			Detail: "Which films are in the library, and which are for the kids. Phase 4: movies.",
		},
		{
			Key: "voice", Name: "Voice",
			Detail: "Talk to the wall, and a local voice for Read to me. Phase 9: voice and AI.",
		},
		{
			Key: "authentik", Name: "Authentik",
			Detail: "Sign in on a phone or laptop without enrolling it. Phase 2: onto the cluster.",
		},
	}
}
