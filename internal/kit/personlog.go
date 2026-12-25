package kit

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// LogTopic is what an open screen refetches when a person's log changes, and
// LogAdded the event that says an entry was written.
const (
	LogTopic = "log"
	LogAdded = "log.added"
)

// LogLine is one entry a write adds to a person's log: what happened for
// them. docs/api.md, "A person's log", is the scheme.
type LogLine struct {
	// PersonID is whose log it goes in: who the write was about.
	PersonID int64
	// Kind is what happened, one word in the module's own terms: "done",
	// "given", "spent".
	Kind string
	// Title is the sentence the screen shows: plain, in American spelling,
	// with nothing in it the thing's own screen does not already show.
	Title string
	// Thing is the home.Thing the entry is about, "" when it is about
	// nothing a parent can hide. A reader who may not see the thing is not
	// sent the entry, by the same rule as the thing.
	Thing string
	// Private makes the entry the person's own: only they and the parents
	// are sent it, whatever Thing says. For what a parent sees and a sibling
	// does not, such as what the person bought.
	Private bool
	// Link is what the screen opens, nil for nothing.
	Link *LogLink
}

// LogLink names the thing an entry opens: its module and its id there.
type LogLink struct {
	Module string
	Key    string
}

// logLines is what one write has said it logs, kept until it succeeds.
type logLines struct {
	mu      sync.Mutex
	module  string
	entries []store.PersonLogEntry
}

type logLinesKey struct{}

// WithLogLines returns a context whose handler can call Logs, and a function
// that hands over what it logged. Only the platform calls it, around a
// write, and stores what it hands over once the write has succeeded.
func WithLogLines(ctx context.Context, module string) (with context.Context, lines func() []store.PersonLogEntry) {
	l := &logLines{module: module}
	return context.WithValue(ctx, logLinesKey{}, l), func() []store.PersonLogEntry {
		l.mu.Lock()
		defer l.mu.Unlock()
		return l.entries
	}
}

// AddSaid runs a saying's own Add (home.Sayable) for Talk and nobody else: a
// source test fails on a call from any package but internal/voice. It exists
// so what Add logs is the saying's module's, named by the registry on the
// Saying and never by a caller, and so those lines are the write's only if the
// Add succeeds. The lines go in a copy, and are merged into the write's own
// lines when Add returns without an error; an Add that logged and then failed
// leaves no entry, though the write itself (Talk's confirm) answers 200 with a
// result for each item. It is not a way for a module to act as another one:
// the ErrNotYours guard of Show and Forget reads the module from the same
// value, which is why nothing else may swap it.
func AddSaid(ctx context.Context, say home.Saying, fields map[string]string) (summary string, err error) {
	parent, ok := ctx.Value(logLinesKey{}).(*logLines)
	if !ok {
		return say.Add(ctx, fields)
	}
	own := &logLines{module: say.Module}
	summary, err = say.Add(context.WithValue(ctx, logLinesKey{}, own), fields)
	if err != nil {
		return "", err
	}
	own.mu.Lock()
	lines := own.entries
	own.mu.Unlock()
	parent.mu.Lock()
	defer parent.mu.Unlock()
	parent.entries = append(parent.entries, lines...)
	return summary, nil
}

// Logs adds an entry to a person's log for this write. The platform writes
// it when the write answers without an error, and not otherwise, so a
// refused or failed write logs nothing. Who did it is whoever is signed in
// (Actor). A handler or anything it calls says it once per person:
//
//	kit.Logs(ctx, kit.LogLine{PersonID: credit, Kind: "done", Title: "Did Feed the cat"})
//
// Outside a write, and for nobody (PersonID 0), it does nothing. A read
// never logs.
func Logs(ctx context.Context, line LogLine) {
	l, ok := ctx.Value(logLinesKey{}).(*logLines)
	if !ok || line.PersonID == 0 {
		return
	}
	e := entryOf(line, l.module)
	if id, ok := Actor(ctx); ok {
		e.ActorID = &id
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, e)
}

// titleLimit is the most a title may be, as the schema holds it.
const titleLimit = 200

func entryOf(line LogLine, module string) store.PersonLogEntry {
	title := strings.TrimSpace(line.Title)
	if r := []rune(title); len(r) > titleLimit {
		title = string(r[:titleLimit-1]) + "…"
	}
	e := store.PersonLogEntry{
		PersonID: line.PersonID, Module: module, Kind: line.Kind, Title: title,
		Audience: store.AudienceEveryone, Thing: line.Thing,
	}
	if line.Private {
		e.Audience = store.AudiencePerson
	}
	if line.Link != nil {
		e.LinkModule, e.LinkKey = line.Link.Module, line.Link.Key
	}
	return e
}

// WriteLog stores what a write logged. It is the platform's, called once the
// write has succeeded; the caller tells the log topic.
func WriteLog(ctx context.Context, d home.Deps, entries []store.PersonLogEntry) error {
	if len(entries) == 0 {
		return nil
	}
	if err := d.DB.PersonLogAdd(ctx, entries); err != nil {
		return fmt.Errorf("kit: write log: %w", err)
	}
	return nil
}

// noticeKind is the kind of entry a notice about a person makes.
const noticeKind = "notice"

// logNotice writes a new notice about a person into their log and tells
// the log topic. A notice for parents is an entry for parents, told only to
// parents. A log that cannot be written is said in the server's log and does
// not take the notice down.
func logNotice(ctx context.Context, d home.Deps, n *store.Notice) {
	logNoticeAs(ctx, d, n, noticeKind, n.Title)
}

// noticeClearedKind is the kind of entry a notice about a person makes when
// it is taken down.
const noticeClearedKind = "cleared"

// logCleared writes each notice about a person that was taken down into their
// log, for the notice's audience, as logNotice does for a new one.
func logCleared(ctx context.Context, d home.Deps, cleared []store.Notice) {
	for i := range cleared {
		logNoticeAs(ctx, d, &cleared[i], noticeClearedKind, "Cleared: "+cleared[i].Title)
	}
}

func logNoticeAs(ctx context.Context, d home.Deps, n *store.Notice, kind, title string) {
	if n.PersonID == nil {
		return
	}
	module, _, _ := strings.Cut(n.Type, ".")
	e := entryOf(LogLine{PersonID: *n.PersonID, Kind: kind, Title: title}, module)
	// A person's log has two audiences: a notice for named people is written
	// for parents, never wider than the notice.
	e.Audience = store.AudienceEveryone
	if n.Audience != store.AudienceEveryone {
		e.Audience = store.AudienceParents
	}
	if id, ok := Actor(ctx); ok {
		e.ActorID = &id
	}
	if err := WriteLog(ctx, d, []store.PersonLogEntry{e}); err != nil {
		if d.Log != nil {
			d.Log.Error("could not write a notice into a person's log", "type", n.Type, "error", err)
		}
		return
	}
	d.Bus.Publish(ctx, events.Event{Type: LogAdded, Topics: []string{LogTopic}, Parents: n.Audience != store.AudienceEveryone})
}

// LogKeep is how long a person's log keeps an entry: 30 days, the owner's
// choice. It is a constant until the household settings carry it.
const LogKeep = 30 * 24 * time.Hour

// LogPurgeEvery is how often old log entries are cleared, and logPurgeLimit
// the most one run deletes; what is left goes on the next.
const (
	LogPurgeEvery = 24 * time.Hour
	logPurgeLimit = 5000
)

// LogPurgeJob deletes log entries older than LogKeep, at most logPurgeLimit
// a run. It says what it did only when it deleted something.
func LogPurgeJob(d home.Deps) worker.Job {
	return worker.Job{Name: "log.purge", Every: LogPurgeEvery, Run: func(ctx context.Context) error {
		started := d.DB.Now()
		n, err := d.DB.PersonLogPurge(ctx, started.Add(-LogKeep), logPurgeLimit)
		if err != nil {
			return fmt.Errorf("kit: purge log: %w", err)
		}
		if n == 0 {
			return nil
		}
		return Record(ctx, d, Entry{
			Module: "platform", Kind: "log_purge", Started: started,
			Title: "Cleared old log entries", Detail: "Removed what people's logs kept for more than 30 days.",
			Facts: []Fact{Count("Entries", n)},
		})
	}}
}

// SeedEntry is the entry a write would have logged, made at a past time:
// for a module's sample rows, which are written without a request. actorID
// 0 is nobody signed in.
func SeedEntry(module string, at time.Time, actorID int64, line LogLine) store.PersonLogEntry {
	e := entryOf(line, module)
	e.At = at
	if actorID != 0 {
		e.ActorID = &actorID
	}
	return e
}
