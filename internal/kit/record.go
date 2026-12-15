package kit

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// logTopic is what an open Logs screen refetches when something is
// recorded.
const logTopic = "logs"

// Entry is one thing the dashboard did on its own, for Admin's Logs: a
// sync, a job that sent something, a clean-up. It is what a module hands
// kit.Record.
type Entry struct {
	// Module is the id of the module it belongs to.
	Module string
	// Kind is the module's word for what sort of thing it was, lower-case:
	// "sync", "reminder". Subject is which of them, when there are several.
	Kind, Subject string
	// Title says what was done, as a parent would: "Read Google Calendar".
	Title string
	// Err is why it failed, nil when it worked. Only Detail reaches a
	// screen; the error stays in the server's log.
	Err error
	// Detail says how it went in a sentence. Left empty, a failure says so
	// plainly.
	Detail string
	// Quiet marks routine: it worked and nothing came of it. Admin leaves
	// those out until asked. A failure is never quiet.
	Quiet bool
	// PersonID is whose it was, 0 for the household's.
	PersonID int64
	// Started is when it began; it is taken to have ended now.
	Started time.Time
	// Facts are the few numbers or words worth reading at a glance, in
	// order.
	Facts []Fact
	// Calls are the calls it made to an outside system, from kit.Traced.
	Calls *outside.Trace
}

// Fact is one labelled value of an entry: {"Fetched", "12"}.
type Fact struct {
	Label, Value string
}

// Count is a fact that is a number.
func Count(label string, n int) Fact {
	return Fact{Label: label, Value: strconv.Itoa(n)}
}

// Traced returns a context under which every call made to an outside system
// is collected, to hand to Record as an entry's Calls.
func Traced(ctx context.Context) (context.Context, *outside.Trace) {
	return outside.Traced(ctx)
}

// Record writes one entry into the log Admin shows. It is the one way
// anything on the server says "this is what I did"; the platform's reading
// of outside systems goes through it like any module.
//
// It never holds a secret: a call is recorded as its method, host and path,
// with no query, header or body.
func Record(ctx context.Context, d home.Deps, e Entry) error {
	now := d.Clock.Now()
	if e.Started.IsZero() {
		e.Started = now
	}
	row := store.LogEntry{
		Module: e.Module, Kind: e.Kind, Subject: strings.TrimSpace(e.Subject),
		Title: outside.Clip(strings.TrimSpace(e.Title), 160), Detail: outside.Clip(strings.TrimSpace(e.Detail), 300),
		IsOK: e.Err == nil, IsQuiet: e.Quiet && e.Err == nil,
		StartedAt: e.Started, TookMs: now.Sub(e.Started).Milliseconds(),
	}
	if e.Err != nil && row.Detail == "" {
		row.Detail = "It failed. The server's log says why."
	}
	if e.PersonID != 0 {
		row.PersonID = &e.PersonID
	}
	for _, fact := range e.Facts {
		row.Facts = append(row.Facts, store.LogFact{Label: outside.Clip(fact.Label, 40), Value: outside.Clip(fact.Value, 120)})
	}
	made, dropped := e.Calls.Made()
	for _, call := range made {
		step := store.LogStep{
			Label:  outside.Clip(call.Method+" "+call.Host+call.Path, 300),
			Result: strconv.Itoa(call.Status), IsOK: call.Status >= 200 && call.Status <= 299,
			TookMs: call.Took.Milliseconds(), Note: call.Note,
		}
		if call.Status == 0 {
			step.Result = "no answer"
		}
		row.Steps = append(row.Steps, step)
	}
	if dropped > 0 {
		row.Steps = append(row.Steps, store.LogStep{Label: "and " + strconv.Itoa(dropped) + " more calls", IsOK: true})
	}
	if err := d.DB.LogAdd(ctx, &row); err != nil {
		return fmt.Errorf("kit: record %s.%s: %w", e.Module, e.Kind, err)
	}
	if !row.IsQuiet {
		d.Bus.Publish(ctx, events.Event{Type: "log.recorded", Topics: []string{logTopic}})
	}
	return nil
}
