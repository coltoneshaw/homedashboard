// Package leader makes one copy of the server run the timer jobs when more
// than one copy shares a database.
//
// Every copy serves requests. The jobs (syncs, the day job, purges, the
// sweep, leave alerts, goals' sources, the setup check) run on one copy: the
// one that holds the advisory lock store.LockJobsLeader on a connection of
// its own, outside the pool. A copy that does not hold it is on standby: it
// tries again every TryEvery. The lock belongs to the connection, so it goes
// when the copy dies, and the next copy takes it within one try.
//
// THE LEADER IS AN ECONOMY, NOT A SAFETY. Two copies can run jobs at the
// same moment, for a few seconds, in these cases:
//
//   - The leader's session dies (the database restarted, a network fault, an
//     operator killed it). Postgres frees the lock at once and a standby takes
//     it on its next try, but the old leader finds out only at its next ping.
//     That is up to PingEvery plus PingTimeout (8 s by default), and a run
//     already started is not taken back: its context is canceled, and it
//     stops where it next asks the database or the network for anything.
//   - A job ignores its context for a while.
//
// So nothing may depend on "only one copy runs this". Whatever must not
// happen twice has a guard of its own, in Postgres: a conditional write, a
// unique key, a row lock or a lock by name (store.LockName). docs/building-a-
// module.md lists every job and what makes a second run harmless or what
// guards it.
package leader

import (
	"context"
	"log/slog"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// Defaults for Options.
const (
	// DefaultName is the application_name of the leader's connection, which
	// shows in pg_stat_activity.
	DefaultName = "homedashboard-leader"
	// DefaultTryEvery is how often a standby asks for the lock.
	DefaultTryEvery = 10 * time.Second
	// DefaultPingEvery is how often the leader checks its connection.
	DefaultPingEvery = 5 * time.Second
	// DefaultPingTimeout is how long a ping may take before the leader gives
	// up its place.
	DefaultPingTimeout = 3 * time.Second
)

// Options are how a copy takes part. The zero value is production's.
type Options struct {
	// Name is the connection's application_name. Two copies in one test
	// give theirs different ones.
	Name string
	// TryEvery, PingEvery and PingTimeout are the times above; a test sets
	// them to milliseconds.
	TryEvery, PingEvery, PingTimeout time.Duration
	// OnChange is told each time this copy becomes the leader (true) or stops
	// being it (false), starting with the first answer the database gives.
	// It is not called while the database cannot be reached and no answer
	// has been had.
	OnChange func(ctx context.Context, leading bool)
	// Log is where the copy says what it is doing; nil discards.
	Log *slog.Logger
}

func (o *Options) fill() {
	if o.Name == "" {
		o.Name = DefaultName
	}
	if o.TryEvery <= 0 {
		o.TryEvery = DefaultTryEvery
	}
	if o.PingEvery <= 0 {
		o.PingEvery = DefaultPingEvery
	}
	if o.PingTimeout <= 0 {
		o.PingTimeout = DefaultPingTimeout
	}
	if o.Log == nil {
		o.Log = slog.New(slog.DiscardHandler)
	}
}

// Run keeps this copy's place in line and runs jobs while it holds the
// lock. It blocks until ctx is done and the jobs have returned.
func Run(ctx context.Context, db *store.DB, jobs []worker.Job, opt Options) {
	opt.fill()
	r := runner{db: db, jobs: jobs, opt: opt}
	for ctx.Err() == nil {
		session, held := r.take(ctx)
		if held {
			r.lead(ctx, session)
		}
		if ctx.Err() != nil {
			return
		}
		sleep(ctx, opt.TryEvery)
	}
}

type runner struct {
	db   *store.DB
	jobs []worker.Job
	opt  Options

	known   bool // an answer has been had
	leading bool
}

// said tells OnChange when the state is not what it last was.
func (r *runner) said(ctx context.Context, leading bool) {
	if r.known && r.leading == leading {
		return
	}
	r.known, r.leading = true, leading
	if leading {
		r.opt.Log.Info("leader: this copy runs the jobs")
	} else {
		r.opt.Log.Info("leader: standby, another copy runs the jobs")
	}
	if r.opt.OnChange != nil {
		r.opt.OnChange(ctx, leading)
	}
}

// take opens the session and asks for the lock. held is false when another
// copy has it, or when the database cannot be reached.
func (r *runner) take(ctx context.Context) (session *store.Session, held bool) {
	session, err := r.db.Session(ctx, r.opt.Name)
	if err != nil {
		if ctx.Err() == nil {
			r.opt.Log.Warn("leader: could not open a session", "error", err)
		}
		return nil, false
	}
	got, err := session.TryLock(ctx, store.LockJobsLeader)
	if err != nil || !got {
		session.Close(ctx)
		if err != nil && ctx.Err() == nil {
			r.opt.Log.Warn("leader: could not ask for the lock", "error", err)
			return nil, false
		}
		if err == nil {
			r.said(ctx, false)
		}
		return nil, false
	}
	return session, true
}

// lead runs the jobs while the session answers, and returns when it stops
// answering or ctx is done, with the jobs stopped and the session closed.
func (r *runner) lead(ctx context.Context, session *store.Session) {
	defer session.Close(ctx)
	r.said(ctx, true)

	jobCtx, stop := context.WithCancel(ctx)
	defer stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		worker.Run(jobCtx, r.jobs, r.opt.Log)
	}()

	tick := time.NewTicker(r.opt.PingEvery)
	defer tick.Stop()
	for lost := false; !lost; {
		select {
		case <-ctx.Done():
			lost = true
		case <-done:
			// No job to run: nothing to hold the place for, but the place is
			// still ours to keep.
			done = nil
		case <-tick.C:
			pingCtx, cancel := context.WithTimeout(ctx, r.opt.PingTimeout)
			err := session.Ping(pingCtx)
			cancel()
			if err != nil && ctx.Err() == nil {
				r.opt.Log.Warn("leader: lost the session, stopping the jobs", "error", err)
				lost = true
			}
		}
	}
	stop()
	if done != nil {
		<-done
	}
	if ctx.Err() == nil {
		r.said(ctx, false)
	}
}

// sleep waits for d or for ctx.
func sleep(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}
