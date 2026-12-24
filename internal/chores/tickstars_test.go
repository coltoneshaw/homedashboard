package chores_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// ledger is the star ledger, newest first.
func (w *world) ledger(t *testing.T) []wire.StarEntry {
	t.Helper()
	resp := apitest.Do(t, w.parent, http.MethodGet, "/api/v1/stars/ledger?limit=200", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.StarLedger](t, resp).Entries
}

// allTicks is every tick in the done list, whatever the day.
func (w *world) allTicks(t *testing.T) []wire.ChoreTick {
	t.Helper()
	return w.done(t, w.parent, "?from=2026-11-01&to=2026-12-31", http.StatusOK)
}

// choreStars is the stars a person holds from chores in the ledger: earns and
// the undos that take them back.
func choreStars(entries []wire.StarEntry) map[int64]int {
	out := map[int64]int{}
	for i := range entries {
		e := &entries[i]
		if e.Source == "chore" && e.PersonID != nil {
			out[*e.PersonID] += e.Amount
		}
	}
	return out
}

// theyAgree holds the one rule between the two tables: each person's stars on
// their ticks equal what the ledger holds for them from chores, so a tick and
// its entry can never differ.
func (w *world) theyAgree(t *testing.T) {
	t.Helper()
	onTicks := map[int64]int{}
	for _, tk := range w.allTicks(t) {
		onTicks[tk.PersonID] += tk.Stars
	}
	inLedger := choreStars(w.ledger(t))
	for id, n := range inLedger {
		if onTicks[id] != n {
			t.Fatalf("person %d: ticks hold %d stars, the ledger %d", id, onTicks[id], n)
		}
	}
	for id, n := range onTicks {
		if inLedger[id] != n {
			t.Fatalf("person %d: ticks hold %d stars, the ledger %d", id, n, inLedger[id])
		}
	}
}

// A tick writes its stars and its earn entry together, and an un-tick takes
// both away together: a refusal leaves neither.
func TestATickAndItsLedgerEntryAreWrittenTogether(t *testing.T) {
	t.Parallel()
	for _, stars := range []int{1, 3, 10} {
		t.Run(strconv.Itoa(stars)+" stars", func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			job := w.owned(t, w.fiID, "weekly", stars)
			before := w.balance(t)

			// Refused: a sibling may not tick it. Neither table moves.
			tick(t, w.wren, job, "", nil, http.StatusForbidden)
			if n := len(w.allTicks(t)); n != 0 || len(w.ledger(t)) != 0 {
				t.Fatalf("a refused tick left %d ticks and %d entries", n, len(w.ledger(t)))
			}

			tick(t, w.parent, job, "", nil, http.StatusOK)
			ticks, entries := w.allTicks(t), w.ledger(t)
			if len(ticks) != 1 || len(entries) != 1 {
				t.Fatalf("%d ticks and %d entries, want one each", len(ticks), len(entries))
			}
			if e := entries[0]; e.Kind != "earn" || e.Amount != stars || ticks[0].Stars != stars || e.PersonID == nil || *e.PersonID != ticks[0].PersonID {
				t.Fatalf("tick %+v and entry %+v differ", ticks[0], e)
			}
			if got := w.balance(t); got != before+stars {
				t.Fatalf("balance = %d, want %d", got, before+stars)
			}
			w.theyAgree(t)

			untick(t, w.parent, job, "", http.StatusOK)
			if n := len(w.allTicks(t)); n != 0 {
				t.Fatalf("%d ticks after the un-tick", n)
			}
			entries = w.ledger(t)
			if len(entries) != 2 || entries[0].Kind != "undo" || entries[0].Amount != -stars ||
				entries[0].ReversesID == nil || *entries[0].ReversesID != entries[1].ID {
				t.Fatalf("ledger after the un-tick = %+v", entries)
			}
			if got := w.balance(t); got != before {
				t.Fatalf("balance = %d, want %d", got, before)
			}
			w.theyAgree(t)

			// Ticked again after an un-tick: a new earn entry and a new tick.
			tick(t, w.parent, job, "", nil, http.StatusOK)
			if n := len(w.allTicks(t)); n != 1 || len(w.ledger(t)) != 3 {
				t.Fatalf("%d ticks and %d entries after ticking again, want 1 and 3", n, len(w.ledger(t)))
			}
			w.theyAgree(t)
		})
	}
}

// request sends one call from a goroutine, which may not Fatal: the status
// comes back and the test judges it.
func request(t *testing.T, w *world, c *apitest.Client, method, path string, hc *http.Client) (int, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, w.env.URL+path, strings.NewReader("{}"))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	c.Sign(req)
	resp, err := hc.Do(req)
	if err != nil {
		return 0, err
	}
	return resp.StatusCode, resp.Body.Close()
}

// Ticks and un-ticks of the same jobs at once never answer a 500, never leave
// two ticks of one job and period, and leave the ticks and the ledger in
// agreement to the star.
func TestTicksAndUnticksRacingKeepTheLedgerAndTheTicksEqual(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	jobs := []int64{w.owned(t, w.fiID, "weekly", 2), w.owned(t, w.fiID, "daily", 3), w.owned(t, w.wrenID, "weekly", 10)}
	const rounds = 8
	type call struct {
		method string
		path   string
	}
	calls := make([]call, 0, 2*len(jobs)*rounds)
	for range rounds {
		for _, j := range jobs {
			calls = append(calls, call{http.MethodPut, donePath(j, monday)}, call{http.MethodDelete, donePath(j, monday)})
		}
	}
	statuses := make([]int, len(calls))
	errs := make([]error, len(calls))
	start := make(chan struct{})
	hc := &http.Client{Transport: &http.Transport{}}
	t.Cleanup(hc.CloseIdleConnections)
	var wg sync.WaitGroup
	for i := range calls {
		wg.Go(func() {
			<-start
			statuses[i], errs[i] = request(t, w, w.parent, calls[i].method, calls[i].path, hc)
		})
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
		if statuses[i] != http.StatusOK && statuses[i] != http.StatusConflict {
			t.Fatalf("%s %s answered %d", calls[i].method, calls[i].path, statuses[i])
		}
	}
	seen := map[int64]bool{}
	for _, tk := range w.allTicks(t) {
		if seen[tk.JobID] {
			t.Fatalf("job %d has two ticks", tk.JobID)
		}
		seen[tk.JobID] = true
	}
	w.theyAgree(t)
	total := 0
	for _, n := range choreStars(w.ledger(t)) {
		total += n
	}
	if got := w.balance(t); got != total {
		t.Fatalf("balance = %d, the chore entries add to %d", got, total)
	}
}

// Many taps at once on one job earn its stars once.
func TestManyTicksAtOnceEarnOnce(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	job := w.owned(t, w.fiID, "weekly", 3)
	const racers = 10
	statuses := make([]int, racers)
	errs := make([]error, racers)
	start := make(chan struct{})
	hc := &http.Client{Transport: &http.Transport{}}
	t.Cleanup(hc.CloseIdleConnections)
	var wg sync.WaitGroup
	for i := range racers {
		wg.Go(func() {
			<-start
			statuses[i], errs[i] = request(t, w, w.parent, http.MethodPut, donePath(job, monday), hc)
		})
	}
	close(start)
	wg.Wait()
	for i := range racers {
		if errs[i] != nil || statuses[i] != http.StatusOK {
			t.Fatalf("tap %d: %d, %v", i, statuses[i], errs[i])
		}
	}
	if n := len(w.allTicks(t)); n != 1 {
		t.Fatalf("%d ticks, want 1", n)
	}
	if entries := w.ledger(t); len(entries) != 1 || entries[0].Amount != 3 {
		t.Fatalf("ledger = %+v, want one earn of 3", entries)
	}
	w.theyAgree(t)
}

// everything is what a reader sees of the stars: the board, the done list, the
// ledger and the balance.
func (w *world) everything(t *testing.T) string {
	t.Helper()
	view := map[string]any{
		"board": w.board(t, w.parent, ""), "lastWeek": w.board(t, w.parent, "?date=2026-12-07"),
		"ticks": w.allTicks(t), "ledger": w.ledger(t), "balance": w.balance(t),
	}
	out, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// Migrating the stars column off and on again, with every kind of entry in the
// ledger, changes nothing a reader sees: the board, places, the ledger and the
// balance are the same to the star.
func TestTheStarsColumnMigratesWithoutChangingWhatIsRead(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	fi, wren := w.owned(t, w.fiID, "weekly", 3), w.owned(t, w.wrenID, "weekly", 10)
	daily, gone := w.owned(t, w.fiID, "daily", 1), w.owned(t, w.wrenID, "weekly", 2)
	grab := w.grab(t, "weekly", 5)
	for _, c := range []struct {
		job  int64
		date string
	}{{fi, "2026-12-08"}, {wren, "2026-12-08"}, {daily, "2026-12-14"}, {gone, "2026-12-14"}, {fi, "2026-12-14"}} {
		tick(t, w.parent, c.job, c.date, nil, http.StatusOK)
	}
	tick(t, w.parent, grab, "2026-12-14", &wire.ChoreTickInput{PersonID: &w.wrenID}, http.StatusOK)
	// Taken back and ticked again: two earn entries, one tick.
	untick(t, w.parent, wren, "2026-12-08", http.StatusOK)
	tick(t, w.parent, wren, "2026-12-08", nil, http.StatusOK)
	// A tick whose job is gone.
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, jobsPath+"/"+strconv.FormatInt(gone, 10), nil), http.StatusNoContent)
	// The bank's other movements: adjust both ways, a buy, a spin, a refund.
	adjust := func(n int) {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, "/api/v1/stars/adjust", wire.StarAdjust{Amount: n, Note: "Test"}), http.StatusCreated)
	}
	adjust(40)
	adjust(-7)
	reward := apitest.Decode[wire.Reward](t, apitest.Do(t, w.parent, http.MethodPost, "/api/v1/rewards",
		wire.RewardInput{Title: "Film night", Cost: 6, IsOnWheel: true}))
	buy := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, w.parent, http.MethodPost, "/api/v1/rewards/"+strconv.FormatInt(reward.ID, 10)+"/buy", wire.RewardChoice{}))
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, "/api/v1/rewards/spin", wire.RewardChoice{}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, "/api/v1/rewards/redemptions/"+strconv.FormatInt(buy.Redemption.ID, 10)+"/refund", nil), http.StatusOK)

	kinds := map[string]bool{}
	for _, e := range w.ledger(t) {
		kinds[e.Kind] = true
	}
	for _, k := range []string{"earn", "undo", "spend", "spin", "refund", "adjust"} {
		if !kinds[k] {
			t.Fatalf("the ledger has no %s entry; the test would prove less than it says", k)
		}
	}
	w.theyAgree(t)
	before := w.everything(t)

	status, err := w.env.DB.MigrationStatus(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var this, previous int64
	for _, m := range status {
		if strings.Contains(m.Name, "chore_tick_stars") {
			this = m.Version
		}
	}
	for _, m := range status {
		if m.Version < this && m.Version > previous {
			previous = m.Version
		}
	}
	if this == 0 || previous == 0 {
		t.Fatalf("the stars migration was not found in %+v", status)
	}
	if err := w.env.DB.MigrateDownTo(t.Context(), nil, previous); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Migrate(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	if after := w.everything(t); after != before {
		t.Fatalf("what is read changed across the migration:\nbefore %s\nafter  %s", before, after)
	}
	w.theyAgree(t)
}

// A job whose owner has left the family earns nobody stars: a parent's tick is
// refused with the kit's sentence and writes neither a tick nor an entry.
func TestAnInactiveOwnersJobCannotBeTicked(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		client func(w *world) *apitest.Client
		status int
		want   string
	}{
		{"a parent", func(w *world) *apitest.Client { return w.parent }, http.StatusConflict, "That person is not here any more."},
		{"the wall asks for a face first", func(w *world) *apitest.Client { return w.env.AsDevice(t) }, http.StatusConflict, "Tap your face first."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			job := w.owned(t, w.fiID, "weekly", 3)
			w.deactivate(t, w.fiID)
			resp := apitest.Do(t, tc.client(w), http.MethodPut, donePath(job, monday), nil)
			if msg := apitest.WantProblem(t, resp, tc.status); msg != tc.want {
				t.Fatalf("sentence = %q, want %q", msg, tc.want)
			}
			if n := len(w.allTicks(t)); n != 0 || len(w.ledger(t)) != 0 {
				t.Fatalf("%d ticks and %d entries were written", n, len(w.ledger(t)))
			}
		})
	}
}
