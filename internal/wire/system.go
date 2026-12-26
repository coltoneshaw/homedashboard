package wire

import "time"

// Health is the answer from GET /api/v1/health.
type Health struct {
	// Status is "ok" when every dependency answered.
	Status string `json:"status" enum:"ok,degraded" tstype:"'ok' | 'degraded'"`
	// Version is the build's version string.
	Version string `json:"version"`
	// Database is "ok" or the reason it is not.
	Database string `json:"database"`
}

// LiveHello is the first message on the event stream. A page that loaded with
// a different version reloads itself, which is how a kiosk picks up a deploy.
type LiveHello struct {
	Version string `json:"version"`
}

// LiveChange says something changed. It carries no payload, so nothing private
// crosses the stream: each client refetches with its own permissions.
type LiveChange struct {
	// Type is the event type, such as "chore.completed".
	Type string `json:"type"`
	// Topics are the query-key roots to invalidate.
	Topics []string `json:"topics"`
}

// LivePing keeps the event stream open through proxies. A separate type from
// the other two on purpose: huma names a stream's events by Go type.
type LivePing struct {
	At time.Time `json:"at"`
}

// Integration is one outside system the dashboard can be connected to, and
// how that is going. It never carries a secret: tokens are given to the
// server in its environment.
type Integration struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Detail says what it brings to the wall.
	Detail string `json:"detail"`
	// Module is the id of the module that uses it, "" while it is planned.
	Module string `json:"module"`
	// State is planned (no module has built it), needs_setup (a secret or a
	// required field is missing), needs_connecting (set up, and no parent
	// has given it their permission), ready (set up, not tried yet),
	// connected, failing, or needs_choice (it answered and waits for a
	// parent to choose something: see Needs; not a failure).
	State string `json:"state" enum:"planned,needs_setup,needs_connecting,ready,connected,failing,needs_choice" tstype:"'planned' | 'needs_setup' | 'needs_connecting' | 'ready' | 'connected' | 'failing' | 'needs_choice'"`
	// MissingEnv names the environment variables the server was not started
	// with. The names say what to set, never what it is.
	MissingEnv []string `json:"missingEnv"`
	// Fields are what a parent sets for it, with what is set now.
	Fields []IntegrationField `json:"fields"`
	// CanCheck is true when Admin can ask it whether it is answering.
	CanCheck bool `json:"canCheck"`
	// CheckedAt is when it was last tried.
	CheckedAt *time.Time `json:"checkedAt,omitempty"`
	// OKAt is when it last answered.
	OKAt *time.Time `json:"okAt,omitempty"`
	// Failure says why the last try failed, "" when it did not.
	Failure string `json:"failure"`
	// Failures is how many tries in a row have failed.
	Failures int `json:"failures"`
	// CanSync is true when it is read on a timer, and so can be read now.
	CanSync bool `json:"canSync"`
	// NextSyncAt is when the timer will next read it, when it is set up.
	NextSyncAt *time.Time `json:"nextSyncAt,omitempty"`
	// IsPerPerson is true when each parent connects it for themselves.
	IsPerPerson bool `json:"isPerPerson"`
	// IsShared means one connection serves the household: connecting
	// another replaces it.
	IsShared bool `json:"isShared"`
	// HoldsLabel names what it has brought in: "Calendars". "" when it
	// lists nothing.
	HoldsLabel string `json:"holdsLabel"`
	// Holds is each of them. CanOpenHolds is true when one can be looked
	// into, with GET /integrations/{key}/holds/{id}.
	Holds        []IntegrationHeld `json:"holds"`
	CanOpenHolds bool              `json:"canOpenHolds"`
	// Accounts are the people who have connected it, when it is per person.
	Accounts []IntegrationAccount `json:"accounts"`
	// Secrets are the secrets it needs and where each stands. Never a value.
	Secrets []IntegrationSecret `json:"secrets"`
	// FailureKind is what sort of failure the last try ended in while it
	// is failing: wrong_key (the key was not accepted, or it has to be
	// connected again), missing_permission (the key works and may not do
	// this; FailureMissing names the permission when the system said) or
	// unreachable. "" while it is not failing.
	FailureKind    string `json:"failureKind,omitempty" enum:"wrong_key,missing_permission,unreachable" tstype:"'wrong_key' | 'missing_permission' | 'unreachable'"`
	FailureMissing string `json:"failureMissing"`
	// Needs says what a parent must choose before it can be read, while
	// State is needs_choice. Left out otherwise.
	Needs *IntegrationNeeds `json:"needs,omitempty"`
	// SetupHint is a fixed sentence from the module about what is not set
	// yet, drawn as sent. Left out when there is nothing to say.
	SetupHint string `json:"setupHint,omitempty"`
	// OAuth is what a parent needs to connect an account, for a system
	// each parent connects for themselves. Left out for any other.
	OAuth *IntegrationOAuth `json:"oauth,omitempty"`
	// CanTypeSecrets is whether a parent may type its keys here at all: it
	// declares one that may be typed and the server can seal it. Each key's own canType says
	// whether that one may be typed now (the environment may hold it).
	CanTypeSecrets bool `json:"canTypeSecrets"`
	// CannotTypeSecretsBecause says why not when it declares keys that may be typed
	// and the server has no seal key.
	CannotTypeSecretsBecause string `json:"cannotTypeSecretsBecause,omitempty" enum:"no_seal_key" tstype:"'no_seal_key'"`
	// SecretsCleared names the keys typed in Admin that a change of its
	// address just forgot, so a parent can be asked to type them again. Only
	// the answer to that change carries it.
	SecretsCleared []string `json:"secretsCleared,omitempty"`
}

// IntegrationNeeds is a choice a connected system waits for.
type IntegrationNeeds struct {
	// Field is the key of the setting to choose, one of the integration's
	// fields. Choices come from GET /integrations/{key}/fields/{field}/choices
	// and the choice is saved with PUT /integrations/{key}.
	Field string `json:"field"`
	// Message is the sentence for the parent.
	Message string `json:"message"`
}

// IntegrationOAuth is what Admin shows to help connect an account.
type IntegrationOAuth struct {
	// RedirectURL is the address to register at the other system as the
	// place it sends a person back to: exactly what the connecting link
	// sends. Left out only when the server has no PUBLIC_URL to build it
	// from.
	RedirectURL string `json:"redirectUrl,omitempty"`
	// CanConnect is whether connecting can work now.
	CanConnect bool `json:"canConnect"`
	// CannotConnectBecause is the first thing in the way when it cannot:
	// no_seal_key (the server has no INTEGRATIONS_SEAL_KEY), no_public_url,
	// public_url_not_https (the system takes only https), or missing_client
	// (the client id or secret is neither in the environment nor typed).
	CannotConnectBecause string `json:"cannotConnectBecause,omitempty" enum:"no_seal_key,no_public_url,public_url_not_https,missing_client" tstype:"'no_seal_key' | 'no_public_url' | 'public_url_not_https' | 'missing_client'"`
}

// IntegrationTest is the answer to one test of the connection.
type IntegrationTest struct {
	// State is connected, not_set_up (a key or setting is still missing:
	// nothing was sent), wrong_key, missing_permission, unreachable, or
	// needs_choice (it answered and waits for a parent to choose something:
	// see Needs; not a failure).
	State string `json:"state" enum:"connected,not_set_up,wrong_key,missing_permission,unreachable,needs_choice" tstype:"'connected' | 'not_set_up' | 'wrong_key' | 'missing_permission' | 'unreachable' | 'needs_choice'"`
	// Needs is what to choose, with State needs_choice.
	Needs *IntegrationNeeds `json:"needs,omitempty"`
	// Missing names the permission that is lacking, when the system said.
	Missing string `json:"missing,omitempty"`
	// At is when it was tried.
	At time.Time `json:"at"`
}

// IntegrationSecret is one secret an outside system needs, as Admin shows
// it. No route ever returns the value itself.
type IntegrationSecret struct {
	// Name is how the environment knows it: "API_KEY", read from
	// INTEGRATION_<KEY>_API_KEY. A typed one is set at
	// PUT /integrations/{key}/secrets/{name}.
	Name string `json:"name"`
	// Label is what a person calls it: "API key".
	Label string `json:"label"`
	// Help says where to get it or what it needs, in one line, when the
	// integration says.
	Help string `json:"help,omitempty"`
	// IsSet is whether a call can use it now.
	IsSet bool `json:"isSet"`
	// Source is where it comes from: the environment (which wins), typed in
	// Admin and kept sealed, or none.
	Source string `json:"source" enum:"environment,typed,none" tstype:"'environment' | 'typed' | 'none'"`
	// SetAt and SetBy are when and by whom a typed one was given.
	SetAt *time.Time `json:"setAt,omitempty"`
	SetBy *int64     `json:"setBy,omitempty"`
	// CanType is whether a parent may type it here now.
	CanType bool `json:"canType"`
	// CannotTypeBecause says why not, only when CanType is false: the
	// environment holds it, the server has no seal key, or it may be set
	// nowhere but the environment.
	CannotTypeBecause string `json:"cannotTypeBecause,omitempty" enum:"environment,no_seal_key,environment_only" tstype:"'environment' | 'no_seal_key' | 'environment_only'"`
	// Failure is set when a typed one no longer opens (the seal key
	// changed): it has to be typed again.
	Failure string `json:"failure,omitempty"`
}

// IntegrationSecretInput is a secret a parent types for an outside system.
// It is sealed and kept, and never sent back.
type IntegrationSecretInput struct {
	Value string `json:"value" minLength:"1" maxLength:"4096" doc:"The key or token. Never logged or returned."`
}

// IntegrationAccount is one person's own connection to an outside system.
// It never carries what they authorized it with.
type IntegrationAccount struct {
	PersonID int64 `json:"personId"`
	// State is ready (connected, not tried yet), connected or failing.
	State        string     `json:"state" enum:"ready,connected,failing" tstype:"'ready' | 'connected' | 'failing'"`
	AuthorizedAt time.Time  `json:"authorizedAt"`
	CheckedAt    *time.Time `json:"checkedAt,omitempty"`
	OKAt         *time.Time `json:"okAt,omitempty"`
	// Failure says why the last try as this person failed, "" when it did
	// not.
	Failure string `json:"failure"`
	// Label is which account it is, as the outside system names it: an
	// email address. "" until it has been read once.
	Label string `json:"label"`
}

// IntegrationHeld is one thing an integration has brought in.
type IntegrationHeld struct {
	ID string `json:"id"`
	// Name is what it is called: "Family".
	Name string `json:"name"`
	// Detail is how much of it is kept, or when it is.
	Detail string `json:"detail"`
	// SyncedAt is when it was last read. Left out when it has not been.
	SyncedAt *time.Time `json:"syncedAt,omitempty"`
}

// IntegrationHeldList is what is inside one thing an integration has
// brought in: the answer from GET /api/v1/integrations/{key}/holds/{id}.
type IntegrationHeldList struct {
	Items []IntegrationHeld `json:"items"`
}

// IntegrationAuthorizeInput says whose account is being connected.
type IntegrationAuthorizeInput struct {
	// PersonID is the profile the account will belong to. Left out, it is
	// the parent who is asking.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
}

// IntegrationChoice is one thing a choice field can be set to.
type IntegrationChoice struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// IntegrationChoiceList is the answer from
// GET /api/v1/integrations/{key}/fields/{field}/choices.
type IntegrationChoiceList struct {
	Choices []IntegrationChoice `json:"choices"`
}

// IntegrationAuthorize is where to send a parent so they can give an
// outside system's permission to the dashboard.
type IntegrationAuthorize struct {
	URL string `json:"url"`
}

// IntegrationField is one thing a parent sets for an integration.
type IntegrationField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	// Help says what to type.
	Help string `json:"help"`
	// Value is what it is now: what a parent set, or its default.
	Value string `json:"value"`
	// IsRequired means the integration is not set up without it.
	IsRequired bool `json:"isRequired"`
	// IsLink is true when Value is a link address a parent copies or opens.
	// Always sent.
	IsLink bool `json:"isLink"`
	// IsAddress is true when Value says where the integration's keys are
	// sent. Changing it clears the keys typed in Admin and asks for the PIN.
	// Always sent.
	IsAddress bool `json:"isAddress"`
	// IsPickedAlone is true for a choice that is checked against the system
	// with what is kept now, so it is refused in the same save as a new
	// address or a key. Save it on its own. Always sent.
	IsPickedAlone bool `json:"isPickedAlone"`
	// Kind is text for something typed, or choice for one of a list the
	// outside system gives, asked for when the settings are opened.
	Kind string `json:"kind" enum:"text,choice" tstype:"'text' | 'choice'"`
	// ValueName and ValueCount say what Value stands for when it is an id the
	// system gave: an album's name and how many photos it has. Absent for a
	// field that has no such thing, or that is not set.
	ValueName  string `json:"valueName,omitempty"`
	ValueCount *int   `json:"valueCount,omitempty"`
}

// IntegrationInput is what a parent sets for an integration: a value for
// each field, by the field's key. A field left out goes back to its default.
type IntegrationInput struct {
	Settings map[string]string `json:"settings" maxProperties:"20"`
	// Secrets are keys typed with the settings, by the secret's name
	// (API_KEY), kept sealed and never sent back. A name left out is
	// untouched. Each value is 1 to 4096 characters without control or
	// hidden ones; the handler checks it and never echoes it.
	Secrets map[string]string `json:"secrets,omitempty" maxProperties:"20" doc:"Keys typed with the settings, by name. Write-only: never logged or returned."`
}

// ConnectionState is one outside system's key, name and state, and nothing else: no
// settings, no account, no failure text. It is what the wall reads, for any
// reader, to leave out the widgets of a connection that is off.
type ConnectionState struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	State string `json:"state" enum:"planned,needs_setup,needs_connecting,ready,connected,failing,needs_choice" tstype:"'planned' | 'needs_setup' | 'needs_connecting' | 'ready' | 'connected' | 'failing' | 'needs_choice'"`
	// Sample is set while the connection is off and its module holds seeded
	// rows: the module shows them until its service is connected.
	Sample bool `json:"sample"`
}

// ConnectionStateList is the answer from GET /api/v1/integrations/states.
type ConnectionStateList struct {
	States []ConnectionState `json:"states"`
}

// IntegrationList is the answer from GET /api/v1/integrations.
type IntegrationList struct {
	Integrations []Integration `json:"integrations"`
}
