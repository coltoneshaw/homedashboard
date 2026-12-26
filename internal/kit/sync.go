package kit

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// Why an outside system was tried.
const (
	// CauseTimer is the job, when it was due.
	CauseTimer = "timer"
	// CauseManual is a parent pressing "Sync now", or the platform syncing
	// because something a sync depends on just changed.
	CauseManual = "manual"
	// CauseCheck is a parent pressing "Check now".
	CauseCheck = "check"
)

// The kinds of log entry reading an outside system writes.
const (
	kindSync  = "sync"
	kindCheck = "check"
)

const (
	// syncTick is how often a sync job looks at whether it is due.
	syncTick = time.Minute
	// watchedFor is how long one look keeps a sync at its faster pace.
	watchedFor = 5 * time.Minute
)

// Sync runs an integration's declared sync now and keeps its state in step.
// It is what the job, "Sync now" and anything that just changed what a sync
// reads all call.
//
// The work runs once for a system the household reaches with a token, and
// once as each person for a system they authorize. Each run is written to
// the log. A failure puts one notice up for the parents, however many
// times it repeats, and the next clean run takes it down. When a run changed
// the module's rows, the module's open screens are told to read again.
//
// The error is outside.ErrNotConfigured when it is not set up (nothing was
// tried; Admin already says what it needs), or the first failure, wrapped,
// for the caller's log line.
func Sync(ctx context.Context, d home.Deps, key, cause string) error {
	integration, ok := IntegrationOf(d, key)
	if !ok || integration.Sync == nil {
		return fmt.Errorf("kit: sync %s: nothing declares a sync for it: %w", key, outside.ErrNotConfigured)
	}
	return attempt(ctx, d, &integration, cause, integration.Sync.Run)
}

// Check asks an outside system whether it is answering, with the Check its
// integration declared, and records the answer as Sync does.
func Check(ctx context.Context, d home.Deps, key string) error {
	integration, ok := IntegrationOf(d, key)
	if !ok || integration.Check == nil {
		return fmt.Errorf("kit: check %s: it cannot be asked: %w", key, outside.ErrNotConfigured)
	}
	return attempt(ctx, d, &integration, CauseCheck, func(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
		return home.SyncReport{}, integration.Check(ctx, conn)
	})
}

// Watching says someone is looking at what an integration brings, so its
// sync keeps the faster pace it declared (Sync.WatchedEvery) for the next
// few minutes. A module calls it from the read its own screen makes.
func Watching(d home.Deps, key string) {
	d.Outside.Watch(key, d.Clock.Now())
}

// SyncEvery is how long an integration's sync waits between runs just now:
// its faster pace while someone is watching, its usual one otherwise.
func SyncEvery(d home.Deps, i *home.Integration) time.Duration {
	if i.Sync.WatchedEvery > 0 && d.Outside.Watched(i.Key, d.Clock.Now().Add(-watchedFor)) {
		return i.Sync.WatchedEvery
	}
	return i.Sync.Every
}

// syncWait is how long a sync waits after its last run: its pace, or
// sooner while it is failing and declares a RetryAfter.
func syncWait(d home.Deps, i *home.Integration, failures int) time.Duration {
	pace := SyncEvery(d, i)
	wait := i.Sync.RetryAfter
	if wait <= 0 || failures <= 0 {
		return pace
	}
	for n := 1; n < failures && wait < pace; n++ {
		wait *= 2
	}
	return min(wait, pace)
}

// SyncJob is the background job for an integration that declares a Sync.
// The registry makes one for each; a module does not. It wakes every minute,
// or every RetryAfter when that is shorter, and runs the sync when it is due:
// never tried, or last tried longer ago than syncWait. When it was last tried
// and how often it has failed are kept in the database, so a restart does not
// sync everything again.
func SyncJob(d home.Deps, i *home.Integration) worker.Job {
	key := i.Key
	tick := min(syncTick, i.Sync.Every)
	if i.Sync.RetryAfter > 0 {
		tick = min(tick, i.Sync.RetryAfter)
	}
	return worker.Job{Name: key + ".sync", Every: tick, Run: func(ctx context.Context) error {
		integration, ok := IntegrationOf(d, key)
		if !ok || integration.Sync == nil {
			return nil
		}
		kept, err := d.DB.Integration(ctx, key)
		if err != nil {
			return fmt.Errorf("kit: sync %s: %w", key, err)
		}
		if kept.CheckedAt != nil && d.Clock.Now().Sub(*kept.CheckedAt) < syncWait(d, &integration, kept.Failures) {
			return nil
		}
		if err := Sync(ctx, d, key, CauseTimer); !errors.Is(err, outside.ErrNotConfigured) {
			return err
		}
		return nil
	}}
}

// lockMissesBeforeNotice is how many runs in a row may be skipped for want
// of a connection before the parents are told.
const lockMissesBeforeNotice = 3

// lockMissed logs a run skipped because its lock could not be taken, and
// after lockMissesBeforeNotice in a row puts a notice up for the parents, so
// a copy that cannot start syncs is never silent. It returns nil: the next
// run asks again.
func lockMissed(ctx context.Context, d home.Deps, integration *home.Integration, why error) error {
	key := integration.Key
	n := d.Outside.LockMissed(key)
	Log(ctx, d.Log).Warn("kit: a run was skipped, its lock could not be taken", "integration", key, "error", why, "in a row", n)
	if n != lockMissesBeforeNotice {
		return nil
	}
	if _, err := Raise(ctx, d, store.NoticeParams{
		Type: integrationNotice, Subject: key,
		Title:  integration.Name + " is not being read",
		Detail: "The server could not start a sync: the database refused a connection. Syncs wait until it is let through.",
	}, ForParents()); err != nil {
		Log(ctx, d.Log).Warn("kit: could not raise the notice for a skipped sync", "integration", key, "error", err)
	}
	return nil
}

// lockAnswered ends a run of misses: the database answered, whoever holds
// the lock. It takes down the notice the misses put up.
func lockAnswered(ctx context.Context, d home.Deps, key string) {
	if d.Outside.LockAnswered(key) < lockMissesBeforeNotice {
		return
	}
	if err := Clear(ctx, d, integrationNotice, key); err != nil {
		Log(ctx, d.Log).Warn("kit: could not take down the notice for a skipped sync", "integration", key, "error", err)
	}
}

// attempt runs one piece of work against an outside system, as everyone who
// can reach it, and records how it went.
func attempt(
	ctx context.Context, d home.Deps, integration *home.Integration, cause string,
	work func(ctx context.Context, conn *outside.Conn) (home.SyncReport, error),
) error {
	key := integration.Key
	conns, err := connections(ctx, d, key)
	if err != nil {
		return err
	}
	if !d.Outside.Begin(key) {
		// A run already has it; its answer will do for this one too.
		return nil
	}
	defer d.Outside.End(key)
	// Across copies of the server: one run of this system at a time, whoever
	// asked. The in-process guard above is the cheap front of it.
	release, held, err := d.DB.Hold(ctx, store.LockSync(key))
	if err != nil {
		// A slow or unreachable database skips this run, and says why: the
		// next one asks again. It never waits, and it is not the outside
		// system failing: nothing is recorded against it.
		return lockMissed(ctx, d, integration, err)
	}
	lockAnswered(ctx, d, key)
	if !held {
		return nil
	}
	defer release(ctx)

	var (
		first   error
		needs   *home.NeedsChoice
		changed int
	)
	for _, conn := range conns {
		started := d.Clock.Now()
		traced, calls := Traced(ctx)
		report, runErr := work(traced, conn)
		if runErr != nil && ctx.Err() != nil && errors.Is(runErr, context.Canceled) {
			// Whoever asked has gone, or the server is stopping: the system
			// was never heard, so it is neither failing nor recovered.
			// Nothing is recorded and no notice is raised.
			return fmt.Errorf("kit: sync %s: %w", key, runErr)
		}
		changed += report.Changed
		if choice, ok := errors.AsType[home.NeedsChoice](runErr); ok {
			// It answered and waits for a parent: a state, not a failure.
			if needs == nil {
				needs = &choice
			}
			report.Summary, runErr = choice.Message, nil
		}
		if runErr != nil && first == nil {
			first = runErr
		}
		if conn.AccountID != 0 {
			if err := d.DB.IntegrationAccountChecked(ctx, conn.AccountID, failureSentence(integration, runErr), report.Account); err != nil {
				return fmt.Errorf("kit: sync %s: %w", key, err)
			}
		}
		entry := Entry{
			Source: SourceSync, Module: integration.Module, Kind: kindSync, Subject: key, Title: "Read " + integration.Name,
			Err: runErr, Detail: failureSentence(integration, runErr), Quiet: report.Changed == 0,
			PersonID: conn.PersonID, Started: started, Calls: calls, Changes: report.Changes,
			Facts: []Fact{{"why", cause}, Count("fetched", report.Fetched), Count("changed", report.Changed)},
		}
		if cause == CauseCheck {
			entry.Kind, entry.Title, entry.Facts = kindCheck, "Checked "+integration.Name, entry.Facts[:1]
			// Someone asked: the answer is worth seeing either way.
			entry.Quiet = false
		}
		if runErr == nil {
			entry.Detail = report.Summary
		}
		if err := Record(ctx, d, entry); err != nil {
			return fmt.Errorf("kit: sync %s: %w", key, err)
		}
	}
	kind, missing := FailureOf(integration, first)
	var turned bool
	if first == nil && needs != nil {
		turned, err = d.DB.IntegrationNeeds(ctx, key, needs.Field, needs.Message)
	} else {
		turned, err = d.DB.IntegrationChecked(ctx, key, failureSentence(integration, first), kind, missing)
	}
	if err != nil {
		return fmt.Errorf("kit: sync %s: %w", key, err)
	}
	if turned {
		d.Bus.Publish(ctx, events.Event{Type: "integration.changed", Topics: []string{integrationsTopic}})
	}
	if changed > 0 && integration.Module != "" {
		d.Bus.Publish(ctx, events.Event{Type: "integration.synced", Topics: []string{integration.Module}})
	}
	if first == nil {
		return Clear(ctx, d, integrationNotice, key)
	}
	if _, err := Raise(ctx, d, store.NoticeParams{
		Type: integrationNotice, Subject: key,
		Title: integration.Name + " is not answering", Detail: failureSentence(integration, first),
	}, ForParents()); err != nil {
		return err
	}
	return fmt.Errorf("kit: sync %s: %w", key, first)
}
