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

// Integration is one outside system the dashboard can be connected to.
type Integration struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Connected is false for everything in this build.
	Connected bool `json:"connected"`
	// Detail says what it will bring and in which phase of the plan.
	Detail string `json:"detail"`
}

// IntegrationList is the answer from GET /api/v1/integrations.
type IntegrationList struct {
	Integrations []Integration `json:"integrations"`
}
