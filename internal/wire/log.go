package wire

import "time"

// LogEntry is one thing the dashboard did on its own: a read of an outside
// system, a job that sent something.
type LogEntry struct {
	ID int64 `json:"id"`
	// Module wrote it, and ModuleName is what a parent knows the module as.
	Module     string `json:"module"`
	ModuleName string `json:"moduleName"`
	// Kind is the module's word for what sort of thing it was, and Subject
	// which of them: an integration's key.
	Kind    string `json:"kind"`
	Subject string `json:"subject"`
	// Title says what was done.
	Title string `json:"title"`
	IsOK  bool   `json:"isOk"`
	// IsQuiet marks routine: it worked and nothing came of it.
	IsQuiet bool `json:"isQuiet"`
	// Detail says how it went, in a sentence; "" when there is no more to
	// say than the facts.
	Detail string `json:"detail"`
	// PersonID is whose it was, when it was one person's.
	PersonID  *int64    `json:"personId,omitempty"`
	StartedAt time.Time `json:"startedAt"`
	// TookMs is how long it took, in milliseconds.
	TookMs int64 `json:"tookMs"`
	// Facts are the few values worth reading at a glance, in order.
	Facts []LogFact `json:"facts"`
	// Steps are what it did on the way, in order: the calls it made.
	Steps []LogStep `json:"steps"`
}

// LogFact is one labelled value of a log entry.
type LogFact struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// LogStep is one thing a log entry did on the way.
type LogStep struct {
	// Label says what: a call's method, host and path. Never a query.
	Label string `json:"label"`
	// Result is how it was answered, in a word or a number.
	Result string `json:"result"`
	IsOK   bool   `json:"isOk"`
	TookMs int64  `json:"tookMs"`
	// Note is the outside system's own reason, when it said no.
	Note string `json:"note"`
}

// LogList is the answer from GET /api/v1/logs.
type LogList struct {
	Entries []LogEntry `json:"entries"`
	// HasMore says there are older ones than these: ask with a higher limit.
	HasMore bool `json:"hasMore"`
}
