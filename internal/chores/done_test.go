package chores_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const ticksPath = "/api/v1/chores/ticks"

func (w *world) done(t *testing.T, c *apitest.Client, query string, status int) []wire.ChoreTick {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, ticksPath+query, nil)
	apitest.WantStatus(t, resp, status)
	if status != http.StatusOK {
		return nil
	}
	return apitest.Decode[wire.ChoreTicks](t, resp).Ticks
}

func tickPath(id int64) string { return ticksPath + "/" + strconv.FormatInt(id, 10) }

func TestTheDoneListIsNewestFirstAndKeepsRemovedJobs(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	dogs := w.owned(t, w.fiID, "daily", 1)
	bins := w.owned(t, w.wrenID, "weekly", 3)
	tick(t, w.parent, dogs, "2026-12-14", nil, http.StatusOK)
	w.advance(t, day)
	tick(t, w.fi, dogs, "", nil, http.StatusOK)
	tick(t, w.wren, bins, "", nil, http.StatusOK)
	removed := apitest.Do(t, w.parent, http.MethodDelete, jobsPath+"/"+strconv.FormatInt(bins, 10), nil)
	apitest.WantStatus(t, removed, http.StatusNoContent)

	got := w.done(t, w.parent, "", http.StatusOK)
	if len(got) != 3 || got[2].TickedOn != monday || got[0].TickedOn != "2026-12-15" || got[1].TickedOn != "2026-12-15" || got[0].ID < got[1].ID {
		t.Fatalf("done = %+v", got)
	}
	first := got[0]
	if first.JobID != bins || first.Title != "weekly job" || first.Cadence != "weekly" || first.PersonID != w.wrenID ||
		first.Stars != 3 || first.PeriodStart != monday || first.TickedBy == nil || *first.TickedBy != w.wrenID {
		t.Fatalf("a removed job is still listed: %+v", first)
	}
	if n := len(w.done(t, w.parent, "?from=2026-12-15&to=2026-12-15", http.StatusOK)); n != 2 {
		t.Fatalf("one day is %d ticks, want 2", n)
	}
}

func TestTheDoneListChecksItsRange(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tests := []struct {
		name   string
		client *apitest.Client
		query  string
		status int
	}{
		{"this week", w.parent, "", http.StatusOK},
		{"sixty-two days", w.parent, "?from=2026-10-01&to=2026-12-01", http.StatusOK},
		{"sixty-three days", w.parent, "?from=2026-10-01&to=2026-12-02", http.StatusUnprocessableEntity},
		{"backwards", w.parent, "?from=2026-12-02&to=2026-12-01", http.StatusUnprocessableEntity},
		{"not a date", w.parent, "?from=soon", http.StatusUnprocessableEntity},
		{"a kid", w.fi, "", http.StatusForbidden},
		{"the wall", w.env.AsDevice(t), "", http.StatusForbidden},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w.done(t, tc.client, tc.query, tc.status)
		})
	}
}

func TestAParentUndoingADoneJobTakesTheStarsBack(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.owned(t, w.fiID, "weekly", 3)
	tick(t, w.fi, id, "", nil, http.StatusOK)
	w.advance(t, 3*day) // too late for Fi to undo it himself
	tickID := w.done(t, w.parent, "?from=2026-12-14", http.StatusOK)[0].ID

	for _, c := range []*apitest.Client{w.fi, w.env.AsDevice(t)} {
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, tickPath(tickID), nil), http.StatusForbidden)
	}
	resp := apitest.Do(t, w.parent, http.MethodDelete, tickPath(tickID), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.ChoreTickResult](t, resp)
	if got.StarsAdded != -3 || got.StarBalance != 0 || got.Item.IsDone || got.Item.ID != id {
		t.Fatalf("undo = %+v", got)
	}
	if left := w.done(t, w.parent, "?from=2026-12-14", http.StatusOK); len(left) != 0 {
		t.Fatalf("still done: %+v", left)
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, tickPath(tickID), nil), http.StatusNotFound)

	ledger, err := w.env.DB.StarsLedgerList(t.Context(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(ledger) != 2 || ledger[0].Kind != "undo" || ledger[0].Amount != -3 || ledger[0].Note != "Undone by Alex" ||
		ledger[0].ReversesID == nil || *ledger[0].ReversesID != ledger[1].ID {
		t.Fatalf("ledger = %+v", ledger)
	}
	if events := w.published(); countOf(events, "chores.unticked: chores,todos,stars,people") != 1 {
		t.Fatalf("published %v", events)
	}

	logs := apitest.Do(t, w.parent, http.MethodGet, "/api/v1/logs?module=chores", nil)
	apitest.WantStatus(t, logs, http.StatusOK)
	var entry *wire.LogEntry
	for _, e := range apitest.Decode[wire.LogList](t, logs).Entries {
		if e.Caller == "chores.undo" {
			entry = &e
		}
	}
	if entry == nil || entry.Message != `Alex undid Fi's "weekly job" for Dec 14` || entry.Actor.Name != "Alex" ||
		entry.PersonID == nil || *entry.PersonID != w.fiID {
		t.Fatalf("log entry = %+v", entry)
	}
}

func TestUndoingADoneJobWhoseStarsAreSpentIsRefused(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.owned(t, w.fiID, "weekly", 3)
	tick(t, w.fi, id, "", nil, http.StatusOK)
	err := w.env.DB.InTx(t.Context(), func(tx store.Tx) error {
		_, err := w.env.DB.StarsApplyTx(t.Context(), tx, store.StarEntry{Kind: "spend", Amount: -2, Source: "reward"})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	tickID := w.done(t, w.parent, "", http.StatusOK)[0].ID

	resp := apitest.Do(t, w.parent, http.MethodDelete, tickPath(tickID), nil)
	if msg := apitest.WantProblem(t, resp, http.StatusConflict); msg != "Those stars are already spent." {
		t.Fatalf("message = %q", msg)
	}
	if len(w.done(t, w.parent, "", http.StatusOK)) != 1 || w.balance(t) != 1 {
		t.Fatalf("nothing changed: balance %d", w.balance(t))
	}
}

func TestUndoingTheTickOfARemovedJob(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.owned(t, w.fiID, "weekly", 2)
	tick(t, w.fi, id, "", nil, http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, jobsPath+"/"+strconv.FormatInt(id, 10), nil), http.StatusNoContent)
	tickID := w.done(t, w.parent, "", http.StatusOK)[0].ID

	resp := apitest.Do(t, w.parent, http.MethodDelete, tickPath(tickID), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.ChoreTickResult](t, resp); got.StarsAdded != -2 || got.StarBalance != 0 {
		t.Fatalf("undo = %+v", got)
	}
}
