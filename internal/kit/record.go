package kit

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// logTopic is what a screen showing the log listens to.
const logTopic = "logs"

// Where a log entry came from.
const (
	// SourceAPI is a request.
	SourceAPI = "api"
	// SourceSync is a read of an outside system.
	SourceSync = "sync"
	// SourceService is a module's own work: a job, a clean-up.
	SourceService = "service"
)

// Entry is one thing the dashboard did, for the log: a change made through
// the API, a read of an outside system, a job that sent something. It is
// what a module hands kit.Record. Who did it, from where and under which
// request are taken from the context, so nothing here names them.
type Entry struct {
	// Module is the id of the module it belongs to.
	Module string
	// Kind is the caller inside the module, lower-case: "sync", "reminder".
	// Subject is which thing it was about, when there are several.
	Kind, Subject string
	// Title says what was done, as a parent would: "Read Google Calendar".
	Title string
	// Err is why it failed, nil when it worked. Its message is kept for the
	// parents with any query cut from it, so it must never be built from a
	// secret.
	Err error
	// Code names why it did not work, from the kit's list (CodeInvalid and
	// the rest). Left empty, it is CodeOf(Err).
	Code string
	// Refused makes a failure a warning: it was told no, and nothing is
	// broken.
	Refused bool
	// Detail says how it went in a sentence fit for anyone.
	Detail string
	// Quiet marks routine: it worked and nothing came of it. It is logged
	// at debug, which Admin leaves out until asked. A failure is never
	// quiet.
	Quiet bool
	// PersonID is whose thing it was about, 0 for the household's.
	PersonID int64
	// Started is when it began; it is taken to have ended now.
	Started time.Time
	// Facts are the few numbers or words worth keeping with it, in order.
	Facts []Fact
	// Changes are what it changed, thing by thing: a sync's report.
	Changes []home.Change
	// Calls are the calls it made to an outside system, from kit.Traced.
	Calls *outside.Trace
	// Source is SourceService unless set.
	Source string
	// Actor is who did it, when the context does not already say: the
	// server sets it for a request that was refused before anyone was
	// known.
	Actor *auth.Principal
}

// maxChanges is the most changes kept with one entry; the rest are counted.
const maxChanges = 150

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

// Caller names what wrote a log entry: the module and the caller inside it,
// "calendar.sync".
func Caller(module, kind string) string {
	return module + "." + kind
}

// queries finds the query of an address in an error's message. A query is
// where a key travels, so it is never kept.
var queries = regexp.MustCompile(`\?[^\s"']+`)

// Record writes one entry into the log. It is the one way anything on the
// server says "this is what was done": the server records every change made
// through the API with it, the platform every read of an outside system,
// and a module its own work.
//
// Every entry has a level, a code when it did not work, the module and the
// caller inside it, who did it (the person, device or token of the request
// in ctx, or the system outside one), the address it came from and the
// request's id. The same line goes to the server's own log.
//
// It never holds a secret: a call is its method, host and path, and a query
// is cut from an error's message.
func Record(ctx context.Context, d home.Deps, e Entry) error {
	now := d.Clock.Now()
	if e.Started.IsZero() {
		e.Started = now
	}
	row := store.LogEntry{
		Level: store.LogInfo, Source: e.Source, Module: e.Module, Kind: e.Kind, Subject: strings.TrimSpace(e.Subject),
		Title: outside.Clip(strings.TrimSpace(e.Title), 160), Detail: outside.Clip(strings.TrimSpace(e.Detail), 300),
		StartedAt: e.Started, TookMs: now.Sub(e.Started).Milliseconds(),
		IP: ClientIP(ctx), RequestID: RequestID(ctx),
	}
	if row.Source == "" {
		row.Source = SourceService
	}
	switch {
	case e.Err != nil || e.Code != "":
		row.Level, row.Code = store.LogError, e.Code
		if e.Refused {
			row.Level = store.LogWarn
		}
		if row.Code == "" {
			row.Code = CodeOf(e.Err)
		}
		if e.Err != nil {
			row.Error = outside.Clip(queries.ReplaceAllString(e.Err.Error(), "?..."), 600)
		}
	case e.Quiet:
		row.Level = store.LogDebug
	}
	if e.PersonID != 0 {
		row.PersonID = &e.PersonID
	}
	who := auth.From(ctx)
	if e.Actor != nil {
		who = *e.Actor
	}
	row.Actor = actorOf(who, row.RequestID != "")
	if who.PersonID != 0 {
		row.ActorPersonID = &who.PersonID
	}
	if who.DeviceID != 0 {
		row.ActorDeviceID = &who.DeviceID
	}
	for _, fact := range e.Facts {
		row.Facts = append(row.Facts, store.LogFact{Label: outside.Clip(fact.Label, 40), Value: outside.Clip(fact.Value, 200)})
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
	for n, change := range e.Changes {
		if n == maxChanges {
			row.Changes = append(row.Changes, store.LogChange{Did: "more", Name: strconv.Itoa(len(e.Changes)-n) + " more"})
			break
		}
		row.Changes = append(row.Changes, store.LogChange{
			Did: change.Did, What: outside.Clip(change.What, 40), Name: outside.Clip(change.Name, 120), In: outside.Clip(change.In, 80),
			How: outside.Clip(change.How, 80),
		})
	}
	if err := d.DB.LogAdd(ctx, &row); err != nil {
		return fmt.Errorf("kit: record %s: %w", Caller(e.Module, e.Kind), err)
	}
	// The same line goes to the server's own log, where a collector reads
	// it. A request already has its line there.
	if d.Log != nil && row.Source != SourceAPI {
		attrs := []any{
			"caller", Caller(row.Module, row.Kind), "source", row.Source, "subject", row.Subject, "actor", row.Actor,
			"duration_ms", row.TookMs, "calls", len(made) + dropped,
		}
		if row.RequestID != "" {
			attrs = append(attrs, "request_id", row.RequestID)
		}
		if row.Code != "" {
			attrs = append(attrs, "code", row.Code, "error", row.Error)
		}
		d.Log.Log(ctx, slogLevels[row.Level], row.Title, attrs...)
	}
	// A request tells the screens what it changed itself; its line in the
	// log is not news to them.
	if row.Level != store.LogDebug && row.Source != SourceAPI {
		d.Bus.Publish(ctx, events.Event{Type: "log.recorded", Topics: []string{logTopic}})
	}
	return nil
}

var slogLevels = map[string]slog.Level{
	store.LogDebug: slog.LevelDebug, store.LogInfo: slog.LevelInfo, store.LogWarn: slog.LevelWarn, store.LogError: slog.LevelError,
}

// actorOf names who did something: the kind of principal a request came
// from, or the system when there was no request.
func actorOf(p auth.Principal, inRequest bool) string {
	switch p.Kind {
	case auth.KindPIN, auth.KindSSO:
		return "person"
	case auth.KindDevice:
		return "device"
	case auth.KindService:
		return "token"
	case auth.KindNone:
	}
	if inRequest {
		return "anonymous"
	}
	return "system"
}
