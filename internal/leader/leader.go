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
//   - A job ignores its context. A canceled job is asked to stop, not made to:
//     the leader waits StopTimeout (30 s) for the jobs to return, then logs
//     that one did not and goes on without it, so one stuck job costs a
//     leftover goroutine and a possible overlap with its own next run, never
//     a copy that cannot stop or take its place back.
//
// So nothing may depend on "only one copy runs this". Whatever must not
// happen twice has a guard of its own, in Postgres: a conditional write, a
// unique key, a row lock or a lock by name (store.LockName). docs/building-a-
// module.md lists every job and what makes a second run harmless or what
// guards it.
//
// The lock needs a DIRECT session to Postgres. Through a pooler in
// transaction mode (PgBouncer's default) a session lock stays on whatever
// server connection the statement happened to use, after this copy is gone,
// and a later try from another copy that lands on the same one is told yes
// again: two copies would both lead, and nothing here would notice.
// DATABASE_URL must reach Postgres itself or a pooler in session mode (with
// CloudNativePG, the -rw service, not the pooler's).
//
// With one copy the leader is the only way jobs run, so when it cannot open
// its connection (a connection limit, a pooler, a rule on the application
// name) the household would be silently without syncs. After FailAfter tries
// in a row it says so through OnChange (Trouble); the app writes it into
// Admin's log and raises a notice for the parents, and clears it once the
// copy leads.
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
	// DefaultStopTimeout is how long the leader waits for canceled jobs to
	// return before it goes on without them.
	DefaultStopTimeout = 30 * time.Second
	// DefaultFailAfter is how many tries in a row may fail before the copy
	// says its jobs are not running.
	DefaultFailAfter = 3
)

// State is what a copy says about itself.
type State int

// The states OnChange is told.
const (
	// Leading: this copy holds the lock and runs the jobs.
	Leading State = iota + 1
	// Standby: another copy holds the lock (the database answered no).
	Standby
	// Lost: this copy led, and lost its connection. Its jobs are stopped
	// and it is trying again; with one copy there is no one else.
	Lost
	// Trouble: this copy could not open its connection or ask for the lock
	// FailAfter times in a row, and has never or no longer led. The error is
	// the last one.
	Trouble
)

// Options are how a copy takes part. The zero value is production's.
type Options struct {
	// Name is the connection's application_name. Two copies in one test
	// give theirs different ones.
	Name string
	// TryEvery, PingEvery, PingTimeout and StopTimeout are the times above;
	// a test sets them to milliseconds.
	TryEvery, PingEvery, PingTimeout, StopTimeout time.Duration
	// FailAfter is how many tries in a row may fail before Trouble is said.
	FailAfter int
	// OnChange is told each time the state changes, starting with the first
	// answer. The error is set only with Trouble.
	OnChange func(ctx context.Context, state State, err error)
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
	if o.StopTimeout <= 0 {
		o.StopTimeout = DefaultStopTimeout
	}
	if o.FailAfter <= 0 {
		o.FailAfter = DefaultFailAfter
	}
	if o.Log == nil {
		o.Log = slog.New(slog.DiscardHandler)
	}
}

// opener opens the leader's connection; db.Session in production.
type opener func(ctx context.Context, application string) (*store.Session, error)

// Run keeps this copy's place in line and runs jobs while it holds the
// lock. It blocks until ctx is done and the jobs have returned (or have
// been given StopTimeout to).
func Run(ctx context.Context, db *store.DB, jobs []worker.Job, opt Options) {
	run(ctx, db.Session, jobs, opt)
}

func run(ctx context.Context, open opener, jobs []worker.Job, opt Options) {
	opt.fill()
	r := runner{open: open, jobs: jobs, opt: opt}
	for ctx.Err() == nil {
		if session, held := r.take(ctx); held {
			r.lead(ctx, session)
		}
		if ctx.Err() != nil {
			return
		}
		sleep(ctx, opt.TryEvery)
	}
}

type runner struct {
	open opener
	jobs []worker.Job
	opt  Options

	state State // zero until the first answer
	fails int   // tries in a row that got no answer
}

// said tells OnChange when the state is not what it last was.
func (r *runner) said(ctx context.Context, state State, err error) {
	if r.state == state {
		return
	}
	r.state = state
	switch state {
	case Leading:
		r.opt.Log.Info("leader: this copy runs the jobs")
	case Standby:
		r.opt.Log.Info("leader: standby, another copy holds the lock")
	case Lost:
		r.opt.Log.Warn("leader: lost the connection, the jobs are stopped; trying again")
	case Trouble:
		r.opt.Log.Error("leader: the jobs are not running, no connection for the lock", "error", err)
	}
	if r.opt.OnChange != nil {
		r.opt.OnChange(ctx, state, err)
	}
}

// failed counts a try that got no answer from the database, and says
// Trouble once there have been FailAfter in a row.
func (r *runner) failed(ctx context.Context, what string, err error) {
	if ctx.Err() != nil {
		return
	}
	r.fails++
	r.opt.Log.Warn("leader: "+what, "error", err, "tries", r.fails)
	if r.fails >= r.opt.FailAfter {
		r.said(ctx, Trouble, err)
	}
}

// take opens the session and asks for the lock. held is false when another
// copy has it, or when the database cannot be reached.
func (r *runner) take(ctx context.Context) (session *store.Session, held bool) {
	session, err := r.open(ctx, r.opt.Name)
	if err != nil {
		r.failed(ctx, "could not open a session", err)
		return nil, false
	}
	got, err := session.TryLock(ctx, store.LockJobsLeader)
	if err != nil {
		session.Close(ctx)
		r.failed(ctx, "could not ask for the lock", err)
		return nil, false
	}
	r.fails = 0
	if !got {
		session.Close(ctx)
		r.said(ctx, Standby, nil)
		return nil, false
	}
	return session, true
}

// lead runs the jobs while the session answers, and returns when it stops
// answering or ctx is done, with the jobs stopped (or given up on after
// StopTimeout) and the session closed.
func (r *runner) lead(ctx context.Context, session *store.Session) {
	defer session.Close(ctx)
	r.said(ctx, Leading, nil)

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
			// No job to run: the place is still ours to keep.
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
		select {
		case <-done:
		case <-time.After(r.opt.StopTimeout):
			r.opt.Log.Error("leader: a job ignored its context and did not stop; going on without it", "waited", r.opt.StopTimeout)
		}
	}
	if ctx.Err() == nil {
		r.said(ctx, Lost, nil)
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
