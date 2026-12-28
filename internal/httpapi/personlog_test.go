package httpapi

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// readLog reads one page of a person's log as a client.
func readLog(t *testing.T, c *apitest.Client, personID int64, query string) wire.PersonLog {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/log?personId=%d%s", personID, query), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.PersonLog](t, resp)
}

// readAll reads a person's whole log page by page.
func readAll(t *testing.T, c *apitest.Client, personID int64, limit int) []wire.PersonLogEntry {
	t.Helper()
	var out []wire.PersonLogEntry
	before := int64(0)
	for range 100 {
		page := readLog(t, c, personID, fmt.Sprintf("&limit=%d&before=%d", limit, before))
		out = append(out, page.Entries...)
		if !page.More {
			return out
		}
		if len(page.Entries) == 0 {
			t.Fatal("more with an empty page")
		}
		before = page.Entries[len(page.Entries)-1].ID
	}
	t.Fatal("the log did not end")
	return nil
}

func titles(entries []wire.PersonLogEntry) []string {
	out := make([]string, 0, len(entries))
	for i := range entries {
		out = append(out, entries[i].Title)
	}
	return out
}

// addLog writes entries straight into the table, oldest first, each a
// minute after the one before, ending an hour before now.
func addLog(t *testing.T, ts *testServer, entries ...store.PersonLogEntry) {
	t.Helper()
	start := testNow.Add(-time.Hour - time.Duration(len(entries))*time.Minute)
	for i := range entries {
		if entries[i].At.IsZero() {
			entries[i].At = start.Add(time.Duration(i) * time.Minute)
		}
		if entries[i].Module == "" {
			entries[i].Module = "chores"
		}
		if entries[i].Kind == "" {
			entries[i].Kind = "done"
		}
	}
	if err := ts.DB.PersonLogAdd(t.Context(), entries); err != nil {
		t.Fatal(err)
	}
}

func rule(t *testing.T, ts *testServer, thing, audience string, people ...int64) {
	t.Helper()
	if err := ts.DB.VisibilityPut(t.Context(), store.VisibilityRule{Thing: thing, Audience: audience, PersonIDs: people}); err != nil {
		t.Fatal(err)
	}
}

// Every kind of reader against every person's log: an entry about a thing
// the reader may not see is not sent, by the thing's own rule and the rules
// above it, and one for parents goes to parents only. A thing no module
// lists is a parent's alone.
func TestPersonLogSendsEachReaderWhatTheyMaySee(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, jo, fi, wren := ts.Person(t, "Alex").ID, ts.Person(t, "Jo").ID, ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	// Fi's to-dos are Fi's and the parents'; everyone's to-dos are the
	// parents' unless a person's own rule says otherwise, so Wren's are
	// the parents' by inheritance; Fi in the race is the parents'.
	rule(t, ts, fmt.Sprintf("me.tasks.%d", fi), store.AudiencePeople, fi)
	rule(t, ts, "me.tasks", store.AudienceParents)
	rule(t, ts, fmt.Sprintf("me.tasks.%d", alex), store.AudienceEveryone)
	rule(t, ts, fmt.Sprintf("chores.race.%d", fi), store.AudienceParents)
	for _, who := range []int64{fi, wren, alex} {
		addLog(t, ts,
			store.PersonLogEntry{PersonID: who, Title: "open"},
			store.PersonLogEntry{PersonID: who, Title: "fi's to-dos", Thing: fmt.Sprintf("me.tasks.%d", fi)},
			store.PersonLogEntry{PersonID: who, Title: "wren's to-dos", Thing: fmt.Sprintf("me.tasks.%d", wren)},
			store.PersonLogEntry{PersonID: who, Title: "alex's to-dos", Thing: fmt.Sprintf("me.tasks.%d", alex)},
			store.PersonLogEntry{PersonID: who, Title: "fi in the race", Thing: fmt.Sprintf("chores.race.%d", fi)},
			store.PersonLogEntry{PersonID: who, Title: "wren in the race", Thing: fmt.Sprintf("chores.race.%d", wren)},
			store.PersonLogEntry{PersonID: who, Title: "a notice for parents", Audience: store.AudienceParents},
			store.PersonLogEntry{PersonID: who, Title: "a goal nobody lists", Thing: "goals.goal.999999"},
		)
	}
	everything := []string{
		"a goal nobody lists", "a notice for parents", "wren in the race", "fi in the race",
		"alex's to-dos", "wren's to-dos", "fi's to-dos", "open",
	}
	family := []string{"wren in the race", "alex's to-dos", "open"}
	readers := []struct {
		name string
		as   func() *apitest.Client
		want []string
	}{
		{"a parent", func() *apitest.Client { return ts.AsParent(t) }, everything},
		{"the other parent", func() *apitest.Client { return ts.AsPerson(t, jo) }, everything},
		{"an admin token", func() *apitest.Client { return ts.AsService(t, "admin") }, everything},
		{"Fi", func() *apitest.Client { return ts.AsPerson(t, fi) }, []string{"wren in the race", "alex's to-dos", "fi's to-dos", "open"}},
		{"Wren", func() *apitest.Client { return ts.AsPerson(t, wren) }, family},
		{"the wall with nobody signed in", func() *apitest.Client { return ts.AsDevice(t) }, family},
		{"a token that only reads", func() *apitest.Client { return ts.AsService(t, "read") }, family},
	}
	for _, r := range readers {
		c := r.as()
		for _, who := range []int64{fi, wren, alex} {
			t.Run(fmt.Sprintf("%s reads %d", r.name, who), func(t *testing.T) {
				got := titles(readAll(t, c, who, 100))
				if !slices.Equal(got, r.want) {
					t.Errorf("got %q, want %q", got, r.want)
				}
			})
		}
	}
}

// The seeded family's logs follow the things they are about: an entry that
// links a goal is sent to a reader exactly when GET /goals/{id} answers
// them, what any reader is sent a parent is sent too, and the seeded
// parents-only goal is in a parent's log and nobody else's.
func TestPersonLogFollowsTheSeededThings(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	ts.Seeded(t)
	parent := ts.AsParent(t)
	readers := map[string]*apitest.Client{"the wall": ts.AsDevice(t), "a token that only reads": ts.AsService(t, "read")}
	for _, p := range ts.People(t) {
		readers[p.Name] = ts.AsPerson(t, p.ID)
	}
	hiddenSomewhere := false
	for _, owner := range ts.People(t) {
		all := readAll(t, parent, owner.ID, 100)
		byID := map[int64]bool{}
		for i := range all {
			byID[all[i].ID] = true
		}
		for name, c := range readers {
			got := map[int64]bool{}
			for _, e := range readAll(t, c, owner.ID, 7) {
				if !byID[e.ID] {
					t.Errorf("%s was sent %q from %s's log, which a parent was not", name, e.Title, owner.Name)
				}
				got[e.ID] = true
			}
			for i := range all {
				e := &all[i]
				if e.Link == nil || e.Link.Module != "goals" {
					continue
				}
				resp := apitest.Do(t, c, http.MethodGet, "/api/v1/goals/"+e.Link.ID, nil)
				sees := resp.StatusCode == http.StatusOK
				_ = resp.Body.Close()
				if sees != got[e.ID] {
					t.Errorf("%s: %q in %s's log sent %v, the goal answers %d", name, e.Title, owner.Name, got[e.ID], resp.StatusCode)
				}
				if !sees {
					hiddenSomewhere = true
				}
			}
		}
	}
	if !hiddenSomewhere {
		t.Fatal("the seed logged nothing about a goal some reader may not see; the test proves nothing")
	}
}

// Paging fills each page with entries the reader may see, reads on past the
// rest, and says more only when another one they may see is left. Any id
// works as before, one they may not see or one that never was, and answers
// alike.
func TestPersonLogPagesOverWhatIsHidden(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi, wren := ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	hidden := fmt.Sprintf("chores.race.%d", fi)
	rule(t, ts, hidden, store.AudienceParents)
	var entries []store.PersonLogEntry
	for i := range 9 {
		entries = append(entries, store.PersonLogEntry{PersonID: fi, Title: fmt.Sprintf("hidden %d", i), Thing: hidden})
		if i%3 == 0 {
			entries = append(entries, store.PersonLogEntry{PersonID: fi, Title: fmt.Sprintf("open %d", i)})
		}
	}
	addLog(t, ts, entries...)
	wrenC := ts.AsPerson(t, wren)

	first := readLog(t, wrenC, fi, "&limit=2")
	if got := titles(first.Entries); !slices.Equal(got, []string{"open 6", "open 3"}) || !first.More {
		t.Fatalf("first page %q more %v", got, first.More)
	}
	last := readLog(t, wrenC, fi, fmt.Sprintf("&limit=2&before=%d", first.Entries[1].ID))
	if got := titles(last.Entries); !slices.Equal(got, []string{"open 0"}) || last.More {
		t.Fatalf("last page %q more %v: the hidden entries after it must not say more", got, last.More)
	}
	// Exactly two open ones left after "open 6": more is false at the end
	// even with hidden ones beyond.
	exact := readLog(t, wrenC, fi, fmt.Sprintf("&limit=2&before=%d", first.Entries[0].ID))
	if got := titles(exact.Entries); !slices.Equal(got, []string{"open 3", "open 0"}) || exact.More {
		t.Fatalf("exact page %q more %v", got, exact.More)
	}

	all := readAll(t, ts.AsParent(t), fi, 100)
	idOf := map[string]int64{}
	for i := range all {
		idOf[all[i].Title] = all[i].ID
	}
	// "hidden 4" sits between "open 6" and "open 3": as a cursor it answers
	// what the nearest open one above it would.
	cases := []struct {
		name   string
		before int64
		want   []string
	}{
		{"an id that never was", idOf["open 6"] + 100000, []string{"open 6", "open 3", "open 0"}},
		{"an id the reader may not see", idOf["hidden 4"], []string{"open 3", "open 0"}},
		{"the id of an open one", idOf["open 6"], []string{"open 3", "open 0"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			page := readLog(t, wrenC, fi, fmt.Sprintf("&before=%d", c.before))
			if got := titles(page.Entries); !slices.Equal(got, c.want) || page.More {
				t.Errorf("got %q more %v, want %q", got, page.More, c.want)
			}
		})
	}
}

// The new mark is the owner's: hasNew and seenAt go to the person reading
// their own log and nobody else, only they move it, and what they did
// themselves is never new to them.
func TestPersonLogNewIsTheOwnersAlone(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, fi, wren := ts.Person(t, "Alex").ID, ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	addLog(t, ts,
		store.PersonLogEntry{PersonID: fi, Title: "Fi ticked it herself", ActorID: &fi},
	)
	fiC := ts.AsPerson(t, fi)
	if page := readLog(t, fiC, fi, ""); page.HasNew || page.SeenAt != nil {
		t.Fatalf("their own act is new to them: %+v", page)
	}
	addLog(t, ts, store.PersonLogEntry{PersonID: fi, Title: "Alex gave Fi a to-do", ActorID: &alex})

	others := map[string]*apitest.Client{
		"a parent": ts.AsParent(t), "a sibling": ts.AsPerson(t, wren), "the wall": ts.AsDevice(t),
	}
	for name, c := range others {
		if page := readLog(t, c, fi, ""); page.HasNew || page.SeenAt != nil {
			t.Errorf("%s was told of Fi's mark: %+v", name, page)
		}
	}
	if page := readLog(t, fiC, fi, ""); !page.HasNew {
		t.Fatal("Fi is not told of a new entry")
	}

	upTo := testNow.Add(-time.Minute)
	refused := []struct {
		name string
		as   *apitest.Client
		want int
	}{
		{"a parent", ts.AsParent(t), http.StatusForbidden},
		{"a parent with a PIN on the write", ts.AsParentWithPIN(t), http.StatusForbidden},
		{"a sibling", ts.AsPerson(t, wren), http.StatusForbidden},
		{"the wall", ts.AsDevice(t), http.StatusForbidden},
		{"an admin token", ts.AsService(t, "admin"), http.StatusForbidden},
	}
	for _, r := range refused {
		resp := apitest.Do(t, r.as, http.MethodPut, "/api/v1/log/seen", wire.PersonLogSeenInput{PersonID: fi, UpTo: upTo})
		apitest.WantStatus(t, resp, r.want)
	}
	if page := readLog(t, fiC, fi, ""); !page.HasNew {
		t.Fatal("someone else moved Fi's mark")
	}

	published := ts.Published(t)
	resp := apitest.Do(t, fiC, http.MethodPut, "/api/v1/log/seen", wire.PersonLogSeenInput{PersonID: fi, UpTo: upTo})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := published(); !slices.Contains(got, "log.seen: log") {
		t.Errorf("told %q, want log.seen on the log topic", got)
	}
	page := readLog(t, fiC, fi, "")
	if page.HasNew || page.SeenAt == nil || !page.SeenAt.Equal(upTo) {
		t.Fatalf("after seeing: %+v", page)
	}
	// It never moves back, nor past now.
	apitest.WantStatus(t, apitest.Do(t, fiC, http.MethodPut, "/api/v1/log/seen",
		wire.PersonLogSeenInput{PersonID: fi, UpTo: upTo.Add(-time.Hour)}), http.StatusOK)
	seen := apitest.Decode[wire.PersonLogSeen](t, apitest.Do(t, fiC, http.MethodPut, "/api/v1/log/seen",
		wire.PersonLogSeenInput{PersonID: fi, UpTo: testNow.Add(time.Hour)}))
	if !seen.SeenAt.Equal(testNow) {
		t.Errorf("seen at %v, want now %v", seen.SeenAt, testNow)
	}
}

// A write that succeeds logs what it says, with who did it when that was
// someone else; a write that is refused logs nothing; a notice raised about
// a person goes in their log.
func TestAWriteLogsOnlyWhenItSucceeds(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, fi, wren := ts.Person(t, "Alex").ID, ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	cases := []struct {
		name   string
		as     *apitest.Client
		path   string
		body   any
		status int
		want   []string
		byID   *int64
	}{
		{
			"a parent gives Fi a to-do", ts.AsParent(t), "/api/v1/tasks",
			wire.TaskInput{Title: "Pack the library book", PersonID: fi, Due: kit.Ptr("2026-12-16")},
			http.StatusCreated,
			[]string{"Given: Pack the library book, due Wed, Dec 16"},
			&alex,
		},
		{
			"Wren may not give Fi one", ts.AsPerson(t, wren), "/api/v1/tasks",
			wire.TaskInput{Title: "Not yours", PersonID: fi},
			http.StatusForbidden, nil, nil,
		},
		{
			"Fi adds her own", ts.AsPerson(t, fi), "/api/v1/tasks",
			wire.TaskInput{Title: "Find the red pen", PersonID: fi},
			http.StatusCreated,
			[]string{"Added: Find the red pen"},
			nil,
		},
		{
			"a notice about Fi", ts.AsParent(t), "/api/v1/notices",
			wire.NoticeInput{Type: "basics.test", Kind: "standing", Level: "attention", PersonID: &fi, Title: "Library book is due"},
			http.StatusOK,
			[]string{"Library book is due"},
			&alex,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before := readAll(t, ts.AsParent(t), fi, 100)
			resp := apitest.Do(t, c.as, http.MethodPost, c.path, c.body)
			apitest.WantStatus(t, resp, c.status)
			after := readAll(t, ts.AsParent(t), fi, 100)
			added := titles(after[:len(after)-len(before)])
			if !slices.Equal(added, c.want) {
				t.Fatalf("logged %q, want %q", added, c.want)
			}
			if len(c.want) > 0 {
				got := after[0].ByID
				if (got == nil) != (c.byID == nil) || got != nil && *got != *c.byID {
					t.Errorf("by %v, want %v", got, c.byID)
				}
			}
		})
	}
}

// The purge deletes what is older than the kept days, at most so many a run,
// and keeps the rest.
func TestPersonLogPurge(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi := ts.Person(t, "Fi").ID
	day := 24 * time.Hour
	addLog(t, ts,
		store.PersonLogEntry{PersonID: fi, Title: "older", At: testNow.Add(-40 * day)},
		store.PersonLogEntry{PersonID: fi, Title: "old", At: testNow.Add(-31 * day)},
		store.PersonLogEntry{PersonID: fi, Title: "kept", At: testNow.Add(-29 * day)},
	)
	n, err := ts.DB.PersonLogPurge(t.Context(), testNow.Add(-kit.LogKeep), 1)
	if err != nil || n != 1 {
		t.Fatalf("a bounded run deleted %d, %v", n, err)
	}
	if err := kit.LogPurgeJob(ts.Server.home).Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := titles(readAll(t, ts.AsParent(t), fi, 100)); !slices.Equal(got, []string{"kept"}) {
		t.Errorf("after the purge %q", got)
	}
}

// A tick, a buy and an un-tick each log for the person whose stars moved; a
// buy the bank cannot cover logs nothing.
func TestStarsLogForThePerson(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi, wren := ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	parent, fiC := ts.AsParent(t), ts.AsPerson(t, fi)
	resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/chores/jobs",
		wire.ChoreJobInput{Title: "Feed the cat", Repeat: &wire.Repeat{Every: "day", Interval: 1}, PersonID: &fi, Stars: 3, DayPart: "anytime"})
	apitest.WantStatus(t, resp, http.StatusCreated)
	job := apitest.Decode[wire.ChoreJob](t, resp)
	cheap := apitest.Decode[wire.Reward](t, apitest.Do(t, parent, http.MethodPost, "/api/v1/rewards", wire.RewardInput{Title: "Ice cream", Cost: 2}))
	dear := apitest.Decode[wire.Reward](t, apitest.Do(t, parent, http.MethodPost, "/api/v1/rewards", wire.RewardInput{Title: "A bike", Cost: 400}))

	steps := []struct {
		method, path string
		status       int
		logged       string
	}{
		{http.MethodPut, fmt.Sprintf("/api/v1/chores/jobs/%d/done", job.ID), http.StatusOK, "Done: Feed the cat (+3 stars)"},
		{http.MethodPost, fmt.Sprintf("/api/v1/rewards/%d/buy", dear.ID), http.StatusConflict, ""},
		{http.MethodPost, fmt.Sprintf("/api/v1/rewards/%d/buy", cheap.ID), http.StatusOK, "Got: Ice cream (-2 stars)"},
	}
	var want []string
	for _, s := range steps {
		apitest.WantStatus(t, apitest.Do(t, fiC, s.method, s.path, nil), s.status)
		if s.logged != "" {
			want = append([]string{s.logged}, want...)
		}
		if got := titles(readAll(t, parent, fi, 100)); !slices.Equal(got, want) {
			t.Fatalf("after %s %s: %q, want %q", s.method, s.path, got, want)
		}
		// The family sees who got what, as GET /rewards tells it.
		for name, c := range map[string]*apitest.Client{
			"Fi": fiC, "a parent": parent,
			"Wren": ts.AsPerson(t, wren), "the wall": ts.AsDevice(t), "a read token": ts.AsService(t, "read"),
		} {
			if got := titles(readAll(t, c, fi, 100)); !slices.Equal(got, want) {
				t.Fatalf("%s after %s %s: %q, want %q", name, s.method, s.path, got, want)
			}
		}
	}
}

// A private entry (what a person bought) goes to the person and the parents,
// not to a sibling, the bare wall or a token that only reads.
func TestPersonLogPrivateEntriesAreTheirOwn(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	jo, fi, wren := ts.Person(t, "Jo").ID, ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	addLog(t, ts,
		store.PersonLogEntry{PersonID: fi, Title: "open"},
		store.PersonLogEntry{PersonID: fi, Title: "bought", Audience: store.AudiencePerson},
	)
	readers := []struct {
		name string
		as   func() *apitest.Client
		want []string
	}{
		{"a parent", func() *apitest.Client { return ts.AsParent(t) }, []string{"bought", "open"}},
		{"the other parent", func() *apitest.Client { return ts.AsPerson(t, jo) }, []string{"bought", "open"}},
		{"Fi", func() *apitest.Client { return ts.AsPerson(t, fi) }, []string{"bought", "open"}},
		{"Wren", func() *apitest.Client { return ts.AsPerson(t, wren) }, []string{"open"}},
		{"the wall", func() *apitest.Client { return ts.AsDevice(t) }, []string{"open"}},
		{"a read token", func() *apitest.Client { return ts.AsService(t, "read") }, []string{"open"}},
	}
	for _, r := range readers {
		t.Run(r.name, func(t *testing.T) {
			if got := titles(readAll(t, r.as(), fi, 100)); !slices.Equal(got, r.want) {
				t.Errorf("got %q, want %q", got, r.want)
			}
		})
	}
}

// A tick about a person a parent hid from the race is cut as the race is: it
// is in a parent's log and in nobody else's, the person's own included, as
// GET /chores leaves their totals out for them too. Shown, everyone has it.
func TestChoreTicksFollowTheRace(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi, wren := ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	parent := ts.AsParent(t)
	resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/chores/jobs",
		wire.ChoreJobInput{Title: "Feed the cat", Repeat: &wire.Repeat{Every: "day", Interval: 1}, PersonID: &fi, Stars: 3, DayPart: "anytime"})
	apitest.WantStatus(t, resp, http.StatusCreated)
	job := apitest.Decode[wire.ChoreJob](t, resp)
	apitest.WantStatus(t, apitest.Do(t, ts.AsPerson(t, fi), http.MethodPut, fmt.Sprintf("/api/v1/chores/jobs/%d/done", job.ID), nil), http.StatusOK)
	const tick = "Done: Feed the cat (+3 stars)"
	readers := []struct {
		name string
		as   func() *apitest.Client
	}{
		{"a parent", func() *apitest.Client { return parent }},
		{"Fi", func() *apitest.Client { return ts.AsPerson(t, fi) }},
		{"Wren", func() *apitest.Client { return ts.AsPerson(t, wren) }},
		{"the wall", func() *apitest.Client { return ts.AsDevice(t) }},
		{"a read token", func() *apitest.Client { return ts.AsService(t, "read") }},
	}
	for _, hidden := range []bool{false, true} {
		if hidden {
			rule(t, ts, fmt.Sprintf("chores.race.%d", fi), store.AudienceParents)
		}
		for _, r := range readers {
			t.Run(fmt.Sprintf("hidden %v, %s", hidden, r.name), func(t *testing.T) {
				has := slices.Contains(titles(readAll(t, r.as(), fi, 100)), tick)
				if want := !hidden || r.name == "a parent"; has != want {
					t.Errorf("has the tick %v, want %v", has, want)
				}
			})
		}
	}
}

// isNew marks exactly the entries that make hasNew true, for the person
// reading their own log and nobody else, on every page; and hasNew finds a
// visible new entry however many hidden ones lie between it and the newest.
func TestPersonLogIsNewAgreesWithHasNew(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, fi, wren := ts.Person(t, "Alex").ID, ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	entries := make([]store.PersonLogEntry, 0, 254)
	entries = append(entries, []store.PersonLogEntry{
		{PersonID: fi, Title: "old news", ActorID: &alex, At: testNow.Add(-48 * time.Hour)},
		{PersonID: fi, Title: "new from Alex", ActorID: &alex},
		{PersonID: fi, Title: "new from the server"},
		{PersonID: fi, Title: "Fi did it", ActorID: &fi},
	}...)
	for range 250 {
		entries = append(entries, store.PersonLogEntry{PersonID: fi, Title: "for parents", ActorID: &alex, Audience: store.AudienceParents})
	}
	addLog(t, ts, entries...)
	fiC := ts.AsPerson(t, fi)
	apitest.WantStatus(t, apitest.Do(t, fiC, http.MethodPut, "/api/v1/log/seen",
		wire.PersonLogSeenInput{PersonID: fi, UpTo: testNow.Add(-24 * time.Hour)}), http.StatusOK)

	want := map[string]bool{"old news": false, "new from Alex": true, "new from the server": true, "Fi did it": false}
	for name, c := range map[string]*apitest.Client{
		"the owner": fiC, "a parent": ts.AsParent(t), "a sibling": ts.AsPerson(t, wren), "the wall": ts.AsDevice(t),
	} {
		limits := []int{100}
		if name == "the owner" {
			limits = []int{1, 2, 100}
		}
		for _, limit := range limits {
			got := map[string]bool{}
			for _, e := range readAll(t, c, fi, limit) {
				got[e.Title] = e.IsNew
			}
			for title, isNew := range want {
				isNew = isNew && name == "the owner"
				if has, listed := got[title]; listed && has != isNew {
					t.Errorf("%s, limit %d: %q isNew %v, want %v", name, limit, title, has, isNew)
				}
			}
			if name == "the owner" && got["for parents"] {
				t.Errorf("limit %d: an entry hidden from the owner is new", limit)
			}
		}
	}
	// The owner is sent no parents' entries, 250 of them newer than the
	// visible ones, and hasNew still finds the visible new one.
	if page := readLog(t, fiC, fi, "&limit=1"); !page.HasNew || page.Entries[0].IsNew {
		t.Errorf("hasNew %v, first %+v: want hasNew with the newest entry (Fi's own) not new", page.HasNew, page.Entries)
	}
	// Once the newest visible entry is seen, nothing is new anywhere.
	apitest.WantStatus(t, apitest.Do(t, fiC, http.MethodPut, "/api/v1/log/seen",
		wire.PersonLogSeenInput{PersonID: fi, UpTo: testNow}), http.StatusOK)
	page := readLog(t, fiC, fi, "")
	if page.HasNew {
		t.Error("hasNew after seeing it all")
	}
	for _, e := range page.Entries {
		if e.IsNew {
			t.Errorf("%q is new after seeing it all", e.Title)
		}
	}
}

// PUT /log/seen is the owner's own act, so the screen never asks for a PIN
// for it: every refusal is a flat 403 and never parent_needed, and a locked
// screen is the platform's 423.
func TestSeeingTheLogNeverAsksForAPIN(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi, wren := ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	locked := func(personID int64) *apitest.Client {
		c := ts.AsPerson(t, personID)
		if _, err := ts.DB.DeviceSetLocked(t.Context(), c.DeviceID, true); err != nil {
			t.Fatal(err)
		}
		return c
	}
	for _, tc := range []struct {
		name   string
		client *apitest.Client
		status int
		typ    string
	}{
		{"Fi on her own log", ts.AsPerson(t, fi), http.StatusOK, ""},
		{"Fi on a locked screen", locked(fi), http.StatusLocked, ""},
		{"a parent signed in by PIN on a locked screen", locked(ts.Person(t, "Alex").ID), http.StatusLocked, ""},
		{"a sibling", ts.AsPerson(t, wren), http.StatusForbidden, ""},
		{"a parent", ts.AsParent(t), http.StatusForbidden, ""},
		{"a parent with a PIN on the write", ts.AsParentWithPIN(t), http.StatusForbidden, ""},
		{"the bare wall", ts.AsDevice(t), http.StatusForbidden, ""},
		{"a read token", ts.AsService(t, "read"), http.StatusForbidden, ""},
		{"an admin token", ts.AsService(t, "admin"), http.StatusForbidden, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, tc.client, http.MethodPut, "/api/v1/log/seen",
				wire.PersonLogSeenInput{PersonID: fi, UpTo: testNow.Add(-time.Minute)})
			if resp.StatusCode != tc.status {
				t.Fatalf("status %d, want %d", resp.StatusCode, tc.status)
			}
			if tc.status == http.StatusOK {
				return
			}
			problem := apitest.Decode[struct {
				Type string `json:"type"`
			}](t, resp)
			if problem.Type == kit.ParentNeeded || problem.Type != tc.typ {
				t.Errorf("type %q, want %q", problem.Type, tc.typ)
			}
		})
	}
}

// A person who is not here any more has no log for anyone but a parent: for
// everyone else the answer is the one for a person who never was, so 200
// against 404 tells nobody they exist.
func TestAnInactivePersonsLogIsAParentsAlone(t *testing.T) {
	t.Parallel()
	ts := startTestServer(t, []apitest.Option{apitest.WithHousehold()})
	pip := ts.AsHouseholdKid(t)
	fi, wren := ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	addLog(t, ts, store.PersonLogEntry{PersonID: wren, Title: "open"})
	if err := store.Exec(t.Context(), ts.DB, "set inactive", `UPDATE people SET active = false WHERE id = $1`, wren); err != nil {
		t.Fatal(err)
	}
	const never = 999999
	for _, c := range []struct {
		name string
		as   func() *apitest.Client
		// seen is whether the inactive person's log is sent.
		seen bool
	}{
		{"a parent", func() *apitest.Client { return ts.AsParent(t) }, true},
		{"the other parent", func() *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Jo").ID) }, true},
		{"an admin token", func() *apitest.Client { return ts.AsService(t, "admin") }, true},
		{"Fi, a sibling", func() *apitest.Client { return ts.AsPerson(t, fi) }, false},
		{"a kid by the household sign-in", func() *apitest.Client { return pip }, false},
		{"the bare wall", func() *apitest.Client { return ts.AsDevice(t) }, false},
		{"a kid locked wall", func() *apitest.Client { return ts.AsLockedWall(t) }, false},
		{"a token that only reads", func() *apitest.Client { return ts.AsService(t, "read") }, false},
		{"a token that writes", func() *apitest.Client { return ts.AsService(t, "write") }, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			client := c.as()
			resp := apitest.Do(t, client, http.MethodGet, fmt.Sprintf("/api/v1/log?personId=%d", wren), nil)
			if c.seen {
				apitest.WantStatus(t, resp, http.StatusOK)
			} else {
				apitest.WantStatus(t, resp, http.StatusNotFound)
			}
			// The answer for an id nobody has.
			gone := apitest.Do(t, client, http.MethodGet, fmt.Sprintf("/api/v1/log?personId=%d", never), nil)
			apitest.WantStatus(t, gone, http.StatusNotFound)
		})
	}
}

// A to-do taken off the list and a notice taken down are in the person's log,
// for the audience each was for; a removal that is refused logs nothing.
func TestRemovingAToDoAndClearingANoticeAreLogged(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, fi, wren := ts.Person(t, "Alex").ID, ts.Person(t, "Fi").ID, ts.Person(t, "Wren").ID
	parent := ts.AsParent(t)
	logged := func(c *apitest.Client) []string { return titles(readAll(t, c, fi, 100)) }

	resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/tasks", wire.TaskInput{Title: "Pack the library book", PersonID: fi})
	apitest.WantStatus(t, resp, http.StatusCreated)
	task := apitest.Decode[wire.Task](t, resp)
	before := logged(parent)

	// Wren may not remove Fi's to-do: nothing changes, nothing is logged.
	apitest.WantStatus(t, apitest.Do(t, ts.AsPerson(t, wren), http.MethodDelete, fmt.Sprintf("/api/v1/tasks/%d", task.ID), nil), http.StatusForbidden)
	if got := logged(parent); !slices.Equal(got, before) {
		t.Fatalf("a refused removal logged %q", got)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, fmt.Sprintf("/api/v1/tasks/%d", task.ID), nil), http.StatusNoContent)
	got := readAll(t, parent, fi, 100)
	if got[0].Title != "Removed: Pack the library book" || got[0].ByID == nil || *got[0].ByID != alex || got[0].Link != nil {
		t.Fatalf("the removal reads %+v", got[0])
	}
	if titles := logged(ts.AsPerson(t, fi)); titles[0] != "Removed: Pack the library book" {
		t.Fatalf("Fi reads %q", titles)
	}

	// A notice about Fi for everyone is cleared; one for parents only is a
	// parents' entry, and Wren is sent neither.
	for _, tc := range []struct {
		name    string
		forWho  []kit.RaiseOption
		subject string
		title   string
		wrenSee bool
	}{
		{"for everyone", nil, "a", "Library book is due", true},
		{"for parents", []kit.RaiseOption{kit.ForParents()}, "b", "Conference notes", false},
	} {
		n, err := kit.Raise(t.Context(), ts.Server.home, store.NoticeParams{
			Type: "basics.test", Subject: tc.subject, PersonID: &fi, Title: tc.title,
		}, tc.forWho...)
		if err != nil {
			t.Fatal(err)
		}
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, fmt.Sprintf("/api/v1/notices/%d", n.ID), nil), http.StatusNoContent)
		want := "Cleared: " + tc.title
		if titles := logged(parent); titles[0] != want {
			t.Errorf("%s: a parent reads %q first, want %q", tc.name, titles[0], want)
		}
		if seen := slices.Contains(logged(ts.AsPerson(t, wren)), want); seen != tc.wrenSee {
			t.Errorf("%s: Wren sees it: %v, want %v", tc.name, seen, tc.wrenSee)
		}
	}
}
