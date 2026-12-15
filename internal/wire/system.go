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
	// required field is missing), ready (set up, not tried yet), connected
	// or failing.
	State string `json:"state" enum:"planned,needs_setup,ready,connected,failing" tstype:"'planned' | 'needs_setup' | 'ready' | 'connected' | 'failing'"`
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
}

// IntegrationInput is what a parent sets for an integration: a value for
// each field, by the field's key. A field left out goes back to its default.
type IntegrationInput struct {
	Settings map[string]string `json:"settings" maxProperties:"20"`
}

// IntegrationList is the answer from GET /api/v1/integrations.
type IntegrationList struct {
	Integrations []Integration `json:"integrations"`
}
