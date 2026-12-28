package chores_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The test clock starts on Monday 2026-12-14.
const (
	monday = "2026-12-14"
	day    = 24 * time.Hour
)

type world struct {
	env                *apitest.Env
	parent, fi, wren   *apitest.Client
	fiID, wrenID, alex int64
	published          func() []string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	env := moduletest.New(t)
	w := &world{env: env, published: env.Published(t)}
	w.fiID, w.wrenID, w.alex = env.Person(t, "Fi").ID, env.Person(t, "Wren").ID, env.Person(t, "Alex").ID
	w.signIn(t)
	return w
}

// signIn opens the three faces again: a face signs out after a while, so
// every step the clock takes needs it.
func (w *world) signIn(t *testing.T) {
	t.Helper()
	w.parent, w.fi, w.wren = w.env.AsParent(t), w.env.AsPerson(t, w.fiID), w.env.AsPerson(t, w.wrenID)
}

// advance moves the clock and signs everyone in again.
func (w *world) advance(t *testing.T, d time.Duration) {
	t.Helper()
	w.env.Clock.Advance(d)
	w.signIn(t)
}

// job adds a job as the parent and answers its id.
func (w *world) job(t *testing.T, in wire.ChoreJobInput) int64 {
	t.Helper()
	if in.DayPart == "" {
		in.DayPart = "anytime"
	}
	resp := apitest.Do(t, w.parent, http.MethodPost, jobsPath, in)
	apitest.WantStatus(t, resp, http.StatusCreated)
	return apitest.Decode[wire.ChoreJob](t, resp).ID
}

func (w *world) owned(t *testing.T, who int64, cadence string, stars int) int64 {
	t.Helper()
	return w.job(t, wire.ChoreJobInput{Title: cadence + " job", Repeat: every(cadence), PersonID: &who, Stars: stars})
}

func (w *world) grab(t *testing.T, cadence string, stars int) int64 {
	t.Helper()
	return w.job(t, wire.ChoreJobInput{Title: cadence + " grab", Repeat: every(cadence), Stars: stars})
}

func donePath(id int64, date string) string {
	p := "/api/v1/chores/jobs/" + strconv.FormatInt(id, 10) + "/done"
	if date != "" {
		p += "?date=" + date
	}
	return p
}

// tick sends the tap and wants the status.
func tick(t *testing.T, c *apitest.Client, id int64, date string, body any, status int) wire.ChoreTickResult {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodPut, donePath(id, date), body)
	apitest.WantStatus(t, resp, status)
	if status != http.StatusOK {
		return wire.ChoreTickResult{}
	}
	return apitest.Decode[wire.ChoreTickResult](t, resp)
}

func untick(t *testing.T, c *apitest.Client, id int64, date string, status int) wire.ChoreTickResult {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodDelete, donePath(id, date), nil)
	apitest.WantStatus(t, resp, status)
	if status != http.StatusOK {
		return wire.ChoreTickResult{}
	}
	return apitest.Decode[wire.ChoreTickResult](t, resp)
}

func (w *world) board(t *testing.T, c *apitest.Client, query string) wire.ChoresBoard {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/chores"+query, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.ChoresBoard](t, resp)
}

func (w *world) balance(t *testing.T) int {
	t.Helper()
	n, err := w.env.DB.StarsBalance(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestTickingEarnsTheJobsStars(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.owned(t, w.fiID, "weekly", 3)

	got := tick(t, w.fi, id, "", nil, http.StatusOK)
	if got.StarsAdded != 3 || got.StarBalance != 3 || !got.Item.IsDone || got.Item.CreditID == nil || *got.Item.CreditID != w.fiID {
		t.Fatalf("tick = %+v", got)
	}
	if got.Item.DoneOn == nil || *got.Item.DoneOn != monday || got.Item.TickID == nil {
		t.Fatalf("item = %+v", got.Item)
	}
	if events := w.published(); countOf(events, "chores.ticked: chores,todos,stars,people") != 1 {
		t.Fatalf("published %v", events)
	}
	bank := apitest.Do(t, w.fi, http.MethodGet, "/api/v1/stars", nil)
	apitest.WantStatus(t, bank, http.StatusOK)
	if b := apitest.Decode[wire.StarBank](t, bank); b.Balance != 3 {
		t.Fatalf("bank = %+v", b)
	}
}

func TestADoubleTickEarnsOnce(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.owned(t, w.fiID, "daily", 2)

	first := tick(t, w.fi, id, "", nil, http.StatusOK)
	again := tick(t, w.fi, id, "", nil, http.StatusOK)
	if first.StarsAdded != 2 || again.StarsAdded != 0 || again.StarBalance != 2 || !again.Item.IsDone {
		t.Fatalf("first %+v, again %+v", first, again)
	}
	if *first.Item.TickID != *again.Item.TickID || w.balance(t) != 2 {
		t.Fatalf("one tick, one earn: %+v vs %+v, balance %d", first.Item, again.Item, w.balance(t))
	}
}

func TestUnTickingTakesTheStarsBack(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.owned(t, w.fiID, "weekly", 3)

	if got := untick(t, w.fi, id, "", http.StatusOK); got.StarsAdded != 0 || got.Item.IsDone {
		t.Fatalf("un-ticking what is not done changes nothing: %+v", got)
	}
	tick(t, w.fi, id, "", nil, http.StatusOK)
	got := untick(t, w.fi, id, "", http.StatusOK)
	if got.StarsAdded != -3 || got.StarBalance != 0 || got.Item.IsDone || got.Item.TickID != nil {
		t.Fatalf("un-tick = %+v", got)
	}
	if again := tick(t, w.fi, id, "", nil, http.StatusOK); again.StarsAdded != 3 {
		t.Fatalf("it can be ticked again: %+v", again)
	}
	ledger, err := w.env.DB.StarsLedgerList(t.Context(), 10)
	if err != nil {
		t.Fatal(err)
	}
	kinds := make([]string, 0, len(ledger))
	for _, e := range ledger {
		kinds = append(kinds, e.Kind)
	}
	if len(kinds) != 3 || kinds[0] != "earn" || kinds[1] != "undo" || kinds[2] != "earn" {
		t.Fatalf("the ledger keeps the history, newest first: %v", kinds)
	}
	if events := w.published(); countOf(events, "chores.unticked: chores,todos,stars,people") != 2 {
		t.Fatalf("published %v", events)
	}
}

func TestUnTickingAnotherDayIsAParentsToDo(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.owned(t, w.fiID, "weekly", 3)
	tick(t, w.fi, id, "", nil, http.StatusOK)
	w.advance(t, day)

	resp := apitest.Do(t, w.fi, http.MethodDelete, donePath(id, ""), nil)
	if msg := apitest.WantProblem(t, resp, http.StatusConflict); msg != "Only a parent can undo this now." {
		t.Fatalf("message = %q", msg)
	}
	if w.balance(t) != 3 {
		t.Fatalf("the stars stay: %d", w.balance(t))
	}
	if got := untick(t, w.parent, id, "", http.StatusOK); got.StarsAdded != -3 || w.balance(t) != 0 {
		t.Fatalf("a parent may: %+v", got)
	}
}

func TestUnTickingStarsThatAreSpentIsRefused(t *testing.T) {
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

	resp := apitest.Do(t, w.fi, http.MethodDelete, donePath(id, ""), nil)
	if msg := apitest.WantProblem(t, resp, http.StatusConflict); msg != "Those stars are already spent." {
		t.Fatalf("message = %q", msg)
	}
	if got := w.board(t, w.fi, ""); !got.People[0].Jobs[0].IsDone || w.balance(t) != 1 {
		t.Fatalf("nothing changed: %+v, balance %d", got.People, w.balance(t))
	}
}

func TestWhoMayTick(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	fisJob := w.owned(t, w.fiID, "weekly", 2)
	tests := []struct {
		name   string
		client *apitest.Client
		status int
		credit int64
	}{
		{"nobody signed in at the wall", w.env.AsDevice(t), http.StatusConflict, 0},
		{"a kid on their own job", w.fi, http.StatusOK, w.fiID},
		{"a kid on a sibling's job", w.wren, http.StatusForbidden, 0},
		{"a parent on a kid's job", w.parent, http.StatusOK, w.fiID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tick(t, tt.client, fisJob, "", nil, tt.status)
			if tt.status == http.StatusOK && *got.Item.CreditID != tt.credit {
				t.Fatalf("credit = %d, want %d", *got.Item.CreditID, tt.credit)
			}
			untick(t, w.parent, fisJob, "", http.StatusOK)
		})
	}
	resp := apitest.Do(t, w.env.AsDevice(t), http.MethodPut, donePath(fisJob, ""), nil)
	if msg := apitest.WantProblem(t, resp, http.StatusConflict); msg != "Tap your face first." {
		t.Fatalf("message = %q", msg)
	}
	if w.balance(t) != 0 {
		t.Fatalf("refused taps earn nothing: %d", w.balance(t))
	}
}

func TestOnlyTheirOwnTickCanBeUndone(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.owned(t, w.fiID, "weekly", 2)
	tick(t, w.parent, id, "", nil, http.StatusOK)
	untick(t, w.wren, id, "", http.StatusForbidden)
	untick(t, w.env.AsDevice(t), id, "", http.StatusConflict)
	untick(t, w.fi, id, "", http.StatusOK)
}

func TestGrabs(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tests := []struct {
		name   string
		client *apitest.Client
		named  *int64
		credit int64
	}{
		{"a kid grabs for themselves", w.fi, nil, w.fiID},
		{"a kid cannot name a sibling", w.fi, &w.wrenID, w.fiID},
		{"a parent names who did it", w.parent, &w.wrenID, w.wrenID},
		{"a parent who names nobody did it", w.parent, nil, w.alex},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := w.grab(t, "weekly", 2)
			var body any
			if tt.named != nil {
				body = wire.ChoreTickInput{PersonID: tt.named}
			}
			got := tick(t, tt.client, id, "", body, http.StatusOK)
			if got.StarsAdded != 2 || *got.Item.CreditID != tt.credit {
				t.Fatalf("tick = %+v, credit want %d", got, tt.credit)
			}
		})
	}
	t.Run("a stranger is refused", func(t *testing.T) {
		id := w.grab(t, "weekly", 2)
		nobody := int64(9999)
		tick(t, w.parent, id, "", wire.ChoreTickInput{PersonID: &nobody}, http.StatusNotFound)
	})
}

func TestAOneOffGrabIsDoneOnceAndGone(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	id := w.grab(t, "once", 4)
	repeating := w.grab(t, "weekly", 1)

	if b := w.board(t, w.fi, ""); len(b.Grabs) != 2 {
		t.Fatalf("both are up for grabs: %+v", b.Grabs)
	}
	first := tick(t, w.fi, id, "", nil, http.StatusOK)
	again := tick(t, w.wren, id, "", nil, http.StatusOK)
	if first.StarsAdded != 4 || again.StarsAdded != 0 || *again.Item.CreditID != w.fiID {
		t.Fatalf("done once: %+v then %+v", first, again)
	}
	if b := w.board(t, w.fi, ""); len(b.Grabs) != 2 || !b.Grabs[0].IsDone {
		t.Fatalf("it shows done on the day: %+v", b.Grabs)
	}
	w.advance(t, 8*day)
	b := w.board(t, w.fi, "")
	if len(b.Grabs) != 1 || b.Grabs[0].ID != repeating || b.Grabs[0].IsDone {
		t.Fatalf("the one-off is gone and the repeating grab is open again: %+v", b.Grabs)
	}
}

func TestTickDates(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tests := []struct {
		name   string
		client *apitest.Client
		date   string
		status int
	}{
		{"today", w.fi, monday, http.StatusOK},
		{"a kid for yesterday", w.fi, "2026-12-13", http.StatusUnprocessableEntity},
		{"a parent for yesterday", w.parent, "2026-12-13", http.StatusOK},
		{"a parent for tomorrow", w.parent, "2026-12-15", http.StatusUnprocessableEntity},
		{"not a date", w.parent, "soon", http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := w.owned(t, w.fiID, "daily", 1)
			tick(t, tt.client, id, tt.date, nil, tt.status)
		})
	}
}

// A tick for a day counts for the day, the week or the month it falls in, so
// the edges are where a second tick is new or the same.
func TestPeriodEdges(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		cadence string
		days    []string
		earned  int
	}{
		{"a daily job ticks each day", "daily", []string{"2026-12-30", "2026-12-31", "2027-01-01"}, 3},
		{"a daily job ticked twice in a day", "daily", []string{"2026-12-31", "2026-12-31"}, 1},
		{"Sunday to Monday is a new week", "weekly", []string{"2026-12-27", "2026-12-28"}, 2},
		{"Monday to Sunday is one week", "weekly", []string{"2026-12-21", "2026-12-27"}, 1},
		{"the 31st to the 1st is a new month", "monthly", []string{"2026-12-31", "2027-01-01"}, 2},
		{"the 1st to the 31st is one month", "monthly", []string{"2026-12-01", "2026-12-31"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			w.advance(t, 19*day) // 2027-01-02
			id := w.owned(t, w.fiID, tt.cadence, 1)
			earned := 0
			for _, d := range tt.days {
				earned += tick(t, w.parent, id, d, nil, http.StatusOK).StarsAdded
			}
			if earned != tt.earned || w.balance(t) != tt.earned {
				t.Fatalf("earned %d (bank %d), want %d", earned, w.balance(t), tt.earned)
			}
		})
	}
}

func TestTheBoard(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	dogs := w.owned(t, w.fiID, "daily", 1)
	bins := w.owned(t, w.fiID, "weekly", 2)
	w.owned(t, w.wrenID, "weekly", 2)
	w.owned(t, w.wrenID, "monthly", 3)
	grab := w.grab(t, "weekly", 5)

	w.advance(t, 2*day) // Wednesday 16th
	tick(t, w.parent, dogs, "2026-12-14", nil, http.StatusOK)
	tick(t, w.fi, dogs, "", nil, http.StatusOK)
	tick(t, w.fi, bins, "", nil, http.StatusOK)
	tick(t, w.wren, grab, "", nil, http.StatusOK)

	b := w.board(t, w.wren, "")
	if b.Date != "2026-12-16" || b.WeekStart != "2026-12-14" || b.WeekEnd != "2026-12-20" || b.MonthStart != "2026-12-01" {
		t.Fatalf("dates = %+v", b)
	}
	if len(b.People) != 2 || b.People[0].PersonID != w.wrenID && b.People[0].PersonID != w.fiID {
		t.Fatalf("people = %+v", b.People)
	}
	var fi, wren wire.ChorePerson
	for _, p := range b.People {
		if p.PersonID == w.fiID {
			fi = p
		} else {
			wren = p
		}
	}
	// Fi: daily job through Wednesday is 3 due, 2 done; the weekly is 1 of 1.
	if fi.DueSoFar != 4 || fi.DoneSoFar != 3 || *fi.StarsThisWeek != 1+1+2 || fi.LeftThisWeek != 0 {
		t.Fatalf("fi = %+v", fi)
	}
	// Wren: a weekly job open; the monthly job is not part of the week's count.
	if wren.DueSoFar != 1 || wren.DoneSoFar != 0 || *wren.StarsThisWeek != 5 || len(wren.Jobs) != 2 {
		t.Fatalf("wren = %+v", wren)
	}
	if b.Family.DueSoFar != 5 || b.Family.DoneSoFar != 3 || b.Family.StarsThisWeek != 9 {
		t.Fatalf("family = %+v", b.Family)
	}
	var daily wire.ChoreItem
	for _, it := range fi.Jobs {
		if it.ID == dogs {
			daily = it
		}
	}
	if len(daily.WeekDone) != 7 || !daily.WeekDone[0] || daily.WeekDone[1] || !daily.WeekDone[2] || daily.Due != "today" {
		t.Fatalf("daily = %+v", daily)
	}
	if len(b.Grabs) != 1 || !b.Grabs[0].IsDone || *b.Grabs[0].CreditID != w.wrenID {
		t.Fatalf("grabs = %+v", b.Grabs)
	}
	if len(b.Days) != 7 || b.Days[0].Date != "2026-12-14" || b.Days[6].Date != "2026-12-20" {
		t.Fatalf("days = %+v", b.Days)
	}
	if got := b.Days[0].Done; len(got) != 1 || got[0].PersonID != w.fiID || got[0].Count != 1 {
		t.Fatalf("Monday = %+v", got)
	}
	if got := b.Days[2].Done; len(got) != 2 {
		t.Fatalf("Wednesday = %+v", got)
	}
}

// Anyone may read this week and the one that just closed; others are a
// parent's.
func TestWhoMayReadWhichWeek(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.owned(t, w.fiID, "weekly", 2)
	readers := []struct {
		name   string
		client *apitest.Client
		parent bool
	}{
		{"kid", w.fi, false},
		{"wall", w.env.AsDevice(t), false},
		{"parent", w.parent, true},
	}
	weeks := []struct {
		name, query, weekStart string
		open                   bool
	}{
		{"no date", "", "2026-12-14", true},
		{"this week's Monday", "?date=2026-12-14", "2026-12-14", true},
		{"this week's Sunday", "?date=2026-12-20", "2026-12-14", true},
		{"last week's Monday", "?date=2026-12-07", "2026-12-07", true},
		{"last week's Sunday", "?date=2026-12-13", "2026-12-07", true},
		{"the Sunday before last week", "?date=2026-12-06", "2026-11-30", false},
		{"next week", "?date=2026-12-21", "2026-12-21", false},
	}
	for _, r := range readers {
		for _, week := range weeks {
			t.Run(r.name+", "+week.name, func(t *testing.T) {
				resp := apitest.Do(t, r.client, http.MethodGet, "/api/v1/chores"+week.query, nil)
				if !week.open && !r.parent {
					apitest.WantStatus(t, resp, http.StatusConflict)
					return
				}
				apitest.WantStatus(t, resp, http.StatusOK)
				if b := apitest.Decode[wire.ChoresBoard](t, resp); b.WeekStart != week.weekStart {
					t.Fatalf("week starts %s, want %s", b.WeekStart, week.weekStart)
				}
			})
		}
	}
}

func TestTheTodoListTicksThroughTheSameRule(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	mine := w.owned(t, w.fiID, "weekly", 2)
	w.grab(t, "weekly", 1)
	todos := func() wire.TodoList {
		t.Helper()
		resp := apitest.Do(t, w.fi, http.MethodGet, "/api/v1/todos?source=chore", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.TodoList](t, resp)
	}
	if got := todos(); len(got.Items) != 1 || got.Items[0].Done || got.Items[0].PersonID != w.fiID || got.Items[0].Stars != 2 {
		t.Fatalf("an open grab is nobody's yet: %+v", got.Items)
	}
	path := "/api/v1/todos/chore/" + strconv.FormatInt(mine, 10) + "/done"
	apitest.WantStatus(t, apitest.Do(t, w.wren, http.MethodPut, path, nil), http.StatusForbidden)
	resp := apitest.Do(t, w.fi, http.MethodPut, path, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if r := apitest.Decode[wire.TodoResult](t, resp); r.StarsAdded != 2 || r.StarBalance != 2 || !r.Todo.Done {
		t.Fatalf("result = %+v", r)
	}
	if got := todos(); !got.Items[0].Done {
		t.Fatalf("done: %+v", got.Items)
	}
	if want := "chores.ticked: chores,todos,stars,people"; countOf(w.published(), want) != 1 {
		t.Fatalf("a tick from the to-do list tells %v, want %q once", w.published(), want)
	}
	apitest.WantStatus(t, apitest.Do(t, w.fi, http.MethodDelete, path, nil), http.StatusOK)
	if want := "chores.unticked: chores,todos,stars,people"; countOf(w.published(), want) != 1 {
		t.Fatalf("an un-tick from the to-do list tells %v, want %q once", w.published(), want)
	}
	apitest.WantStatus(t, apitest.Do(t, w.fi, http.MethodPut, "/api/v1/todos/chore/9999/done", nil), http.StatusNotFound)
}

func TestWeekStats(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	dogs := w.owned(t, w.fiID, "daily", 1)
	w.owned(t, w.fiID, "weekly", 1)
	bins := w.owned(t, w.wrenID, "weekly", 1)
	w.owned(t, w.wrenID, "monthly", 1)
	tick(t, w.fi, dogs, "", nil, http.StatusOK)
	tick(t, w.wren, bins, "", nil, http.StatusOK)

	stats, err := w.env.Src.Chores.WeekStats(t.Context(), dates.MustParse(monday))
	if err != nil {
		t.Fatal(err)
	}
	if stats.Done != 2 || stats.Total != 9 || len(stats.PerPerson) != 2 {
		t.Fatalf("stats = %+v", stats)
	}
	for _, p := range stats.PerPerson {
		want := map[int64][2]int{w.fiID: {1, 8}, w.wrenID: {1, 1}}[p.PersonID]
		if p.Done != want[0] || p.Total != want[1] {
			t.Fatalf("person %d = %+v, want %v", p.PersonID, p, want)
		}
	}
}

// every is the rule one of the four old cadences stood for, the way tests
// write a job: every day, week (on a day when one is given) or month; once
// is no rule.
func every(cadence string, weekday ...int) *wire.Repeat {
	units := map[string]string{"daily": "day", "weekly": "week", "monthly": "month"}
	unit, ok := units[cadence]
	if !ok {
		return nil
	}
	r := &wire.Repeat{Every: unit, Interval: 1}
	for _, d := range weekday {
		r.Weekdays |= 1 << (d - 1)
	}
	return r
}
