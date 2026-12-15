package wire

import "time"

// LogEntry is one thing the dashboard did, as the log keeps it: a change
// made through the API, a read of an outside system, a module's own work.
// It is the same record on the screen and in the export.
type LogEntry struct {
	ID   int64     `json:"id"`
	Time time.Time `json:"time"`
	// Level is debug for what worked and changed nothing, info for what
	// worked, warn for what was refused and error for what failed.
	Level string `json:"level" enum:"debug,info,warn,error" tstype:"'debug' | 'info' | 'warn' | 'error'"`
	// Message says what was done.
	Message string `json:"message"`
	// Code is why it did not work, in one word from a fixed list
	// (docs/api.md): forbidden, upstream_unreachable. "" when it worked.
	Code string `json:"code"`
	// Error is the error as it was, "" when it worked.
	Error string `json:"error"`
	// Detail says how it went, in a sentence; "" when there is no more to
	// say.
	Detail string `json:"detail"`
	// Source is api for a request, sync for a read of an outside system and
	// service for a module's own work.
	Source string `json:"source" enum:"api,sync,service" tstype:"'api' | 'sync' | 'service'"`
	// Module wrote it, and ModuleName is what a parent knows the module as.
	Module     string `json:"module"`
	ModuleName string `json:"moduleName"`
	// Kind is the caller inside the module: an operation's id, "sync".
	// Caller is the two together, "calendar.sync"; the platform's own are
	// the kind alone, "update-settings".
	Kind   string `json:"kind"`
	Caller string `json:"caller"`
	// Method, Path and Status are the request's, for an entry whose source
	// is api: "POST", "/api/v1/settings", 403. "" and 0 for anything else.
	Method string `json:"method"`
	Path   string `json:"path"`
	Status int    `json:"status"`
	// Subject is which thing it was about: an integration's key.
	Subject string `json:"subject"`
	// Actor is who did it.
	Actor LogActor `json:"actor"`
	// PersonID is whose thing it was about, when it was one person's.
	PersonID *int64 `json:"personId,omitempty"`
	// IP is the address the request came from, "" outside one.
	IP string `json:"ip"`
	// RequestID is the X-Request-Id of the request it was part of.
	RequestID string `json:"requestId"`
	// DurationMs is how long it took, in milliseconds.
	DurationMs int64 `json:"durationMs"`
	// Fields are the few values kept with it: what a read fetched, the
	// operation a request was.
	Fields map[string]string `json:"fields"`
	// Calls are the calls it made to an outside system, in order.
	Calls []LogCall `json:"calls"`
	// Changes are what a read of an outside system changed, thing by
	// thing. Empty for anything else.
	Changes []LogChange `json:"changes"`
}

// LogChange is one thing a log entry changed.
type LogChange struct {
	// Did is added, changed or removed; more for the last line of a long
	// list, whose name says how many were left out.
	Did string `json:"did" enum:"added,changed,removed,more" tstype:"'added' | 'changed' | 'removed' | 'more'"`
	// What is the kind of thing, in a word: "event".
	What string `json:"what"`
	// Name is which one, and In what it belongs to: the calendar.
	Name string `json:"name"`
	In   string `json:"in"`
	// How says what about it changed, in a word or two: "renamed". ""
	// when that is not known.
	How string `json:"how"`
}

// LogActor is who did something in the log.
type LogActor struct {
	// Kind is system for the dashboard on its own, person for someone
	// signed in, device for a screen nobody is signed in on, token for a
	// service token and anonymous for a request that proved nothing.
	Kind string `json:"kind" enum:"system,person,device,token,anonymous" tstype:"'system' | 'person' | 'device' | 'token' | 'anonymous'"`
	// Name is the person's or the screen's, "" when there is none.
	Name     string `json:"name"`
	PersonID *int64 `json:"personId,omitempty"`
	DeviceID *int64 `json:"deviceId,omitempty"`
}

// LogCall is one call a log entry made to an outside system.
type LogCall struct {
	// Request is its method, host and path. Never a query.
	Request string `json:"request"`
	// Status is how it was answered: a status code, or "no answer".
	Status     string `json:"status"`
	IsOK       bool   `json:"isOk"`
	DurationMs int64  `json:"durationMs"`
	// Note is the outside system's own reason, when it said no.
	Note string `json:"note"`
}

// LogList is the answer from GET /api/v1/logs.
type LogList struct {
	Entries []LogEntry `json:"entries"`
	// HasMore says there are older ones than these: ask with a higher limit.
	HasMore bool `json:"hasMore"`
	// Codes is every code an entry can carry, for a filter.
	Codes []string `json:"codes"`
}
