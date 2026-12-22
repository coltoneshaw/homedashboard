package year_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

type body = map[string]any

// firstReset is the family's first Sunday reset; the week it is about starts
// on Monday 28 December.
var (
	firstReset  = dates.New(2027, 1, 3)
	resetMonday = dates.New(2026, 12, 28)
)

// world is a server on a Sunday with the made-up family: Alex and Jo are the
// parents, Finn and Wren the kids.
type world struct {
	env                  *apitest.Env
	alex, jo, finn, wren store.Person
}

var colors = []string{"#4c6ef5", "#e8590c", "#2f9e44", "#ae3ec9"}

func newWorld(t *testing.T, today dates.Date) *world {
	t.Helper()
	env := moduletest.New(t)
	w := &world{env: env}
	person := func(name, role string, order int) store.Person {
		p, err := env.DB.PersonCreate(t.Context(), store.PersonParams{
			Name: name, Initial: name[:1], Color: colors[order-1], Role: role, SortOrder: order, Active: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	w.alex, w.jo = person("Alex", "parent", 1), person("Jo", "parent", 2)
	w.finn, w.wren = person("Finn", "kid", 3), person("Wren", "kid", 4)
	w.setToday(today)
	return w
}

// setToday moves the clock to the middle of a day.
func (w *world) setToday(day dates.Date) {
	w.env.Clock.Set(time.Date(day.Year, day.Month, day.Day, 18, 0, 0, 0, time.UTC))
}

func (w *world) parent(t *testing.T) *apitest.Client { t.Helper(); return w.env.AsPerson(t, w.alex.ID) }

func send[T any](t *testing.T, c *apitest.Client, method, path string, in any, status int) T {
	t.Helper()
	resp := apitest.Do(t, c, method, path, in)
	apitest.WantStatus(t, resp, status)
	return apitest.Decode[T](t, resp)
}

func problem(t *testing.T, c *apitest.Client, method, path string, in any, status int) string {
	t.Helper()
	return apitest.WantProblem(t, apitest.Do(t, c, method, path, in), status)
}

// aGoal makes a weekly count of 3 for the household, or for the people named
// with a number each.
func (w *world) aGoal(t *testing.T, title string, owners ...store.Person) wire.GoalDetail {
	t.Helper()
	g := body{
		"title": title, "typeKey": "count", "frame": "repeating", "period": "week", "startOn": "2026-12-14",
		"audience": "household", "tracking": "shared",
		"unit":    body{"kind": "count", "label": "books", "decimals": 0, "stepMilli": 1000},
		"targets": []body{{"targetMilli": 3000}},
	}
	if len(owners) > 0 {
		people, targets := make([]body, 0, len(owners)), make([]body, 0, len(owners))
		for _, o := range owners {
			people = append(people, body{"personId": o.ID, "role": "owner"})
			targets = append(targets, body{"personId": o.ID, "targetMilli": 3000})
		}
		g["audience"], g["tracking"], g["people"], g["targets"] = "people", "each", people, targets
	}
	return send[wire.GoalDetail](t, w.parent(t), http.MethodPost, "/api/v1/goals", g, http.StatusCreated)
}

func resetPath(day dates.Date) string { return "/api/v1/goal-resets/" + day.String() }

func titlesOf(r wire.GoalReset) []string {
	out := make([]string, len(r.Rows))
	for i := range r.Rows {
		out[i] = r.Rows[i].Goal.Title
	}
	return out
}

func (w *world) count(t *testing.T, table string) int {
	t.Helper()
	n, err := store.QueryOne(t.Context(), w.env.DB, "count "+table, func(row store.Row) (int, error) {
		var n int
		err := row.Scan(&n)
		return n, err
	}, "SELECT count(*) FROM "+table)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestResetNotesSurviveAReload(t *testing.T) {
	t.Parallel()
	w := newWorld(t, firstReset)
	read := w.aGoal(t, "Read together")
	walk := w.aGoal(t, "Walk the dog")
	alex := w.parent(t)

	save := func(notes ...wire.GoalResetCheckin) wire.GoalReset {
		return send[wire.GoalReset](t, alex, http.MethodPut, resetPath(resetMonday),
			wire.GoalResetInput{Checkins: notes}, http.StatusOK)
	}
	noteOf := func(r wire.GoalReset, title string) string {
		for _, row := range r.Rows {
			if row.Goal.Title == title {
				return row.Note
			}
		}
		t.Fatalf("no row for %q in %v", title, titlesOf(r))
		return ""
	}
	seenRows := func() string {
		rows, err := store.QueryAll(t.Context(), w.env.DB, "track rows", func(row store.Row) (string, error) {
			var a, b int64
			var h string
			var p int
			var at time.Time
			err := row.Scan(&a, &b, &h, &p, &at)
			return fmt.Sprint(a, b, h, p, at.UnixNano()), err
		}, `SELECT checkin_id, track_id, health_seen, coalesce(percent_seen, -1), created_at
			FROM goal_checkin_tracks ORDER BY checkin_id, track_id`)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(rows, ";")
	}

	first := save(
		wire.GoalResetCheckin{GoalID: read.ID, Note: "Two books and a chapter"},
		wire.GoalResetCheckin{GoalID: walk.ID, Note: "Rained twice"},
	)
	if first.Monday != resetMonday.String() {
		t.Errorf("the reset is for %s, want %s", first.Monday, resetMonday)
	}
	got := send[wire.GoalReset](t, alex, http.MethodGet, resetPath(firstReset), nil, http.StatusOK)
	if noteOf(got, "Read together") != "Two books and a chapter" || noteOf(got, "Walk the dog") != "Rained twice" {
		t.Fatalf("after a reload the notes read %q and %q", noteOf(got, "Read together"), noteOf(got, "Walk the dog"))
	}
	seen := seenRows()
	if n := w.count(t, "goal_checkin_tracks"); n != 2 {
		t.Fatalf("%d track rows after the first save, want 2", n)
	}

	// The week moves on, and one note is changed.
	w.env.Clock.Advance(time.Minute)
	again := save(wire.GoalResetCheckin{GoalID: read.ID, Note: "Three books in the end"})
	if noteOf(again, "Read together") != "Three books in the end" || noteOf(again, "Walk the dog") != "Rained twice" {
		t.Errorf("after the second save the notes read %q and %q", noteOf(again, "Read together"), noteOf(again, "Walk the dog"))
	}
	if after := seenRows(); after != seen {
		t.Errorf("what the tracks showed changed with the second save:\n%s\n%s", seen, after)
	}
	if n := w.count(t, "goal_resets"); n != 1 {
		t.Errorf("%d resets, want 1", n)
	}
}

func TestResetIsAPlainRead(t *testing.T) {
	t.Parallel()
	w := newWorld(t, firstReset)
	w.aGoal(t, "Read together")
	got := send[wire.GoalReset](t, w.parent(t), http.MethodGet, resetPath(firstReset), nil, http.StatusOK)
	if len(got.Rows) != 1 || got.IsFinished || got.Rows[0].Note != "" {
		t.Errorf("an unsaved reset reads %+v, want one row, no note, not finished", got)
	}
	if len(got.Rows[0].Tracks) != 1 || got.Rows[0].Tracks[0].Week == "" {
		t.Errorf("the row's tracks are %+v, want one with the week in words", got.Rows[0].Tracks)
	}
	for _, table := range []string{"goal_resets", "goal_checkins", "goal_checkin_tracks"} {
		if n := w.count(t, table); n != 0 {
			t.Errorf("a read wrote %d rows to %s", n, table)
		}
	}
	// Any day of the week after answers the week that ended on or before it.
	for day, want := range map[string]string{
		"2027-01-03": "2026-12-28", "2027-01-02": "2026-12-21", "2027-01-04": "2026-12-28", "2027-01-09": "2026-12-28",
		"2027-01-10": "2027-01-04",
	} {
		w.setToday(dates.MustParse("2027-01-12"))
		r := send[wire.GoalReset](t, w.parent(t), http.MethodGet, "/api/v1/goal-resets/"+day, nil, http.StatusOK)
		if r.Monday != want {
			t.Errorf("%s answers the week of %s, want %s", day, r.Monday, want)
		}
	}
}

func TestABareScreenCannotSaveAReset(t *testing.T) {
	t.Parallel()
	w := newWorld(t, firstReset)
	w.aGoal(t, "Read together")
	in := wire.GoalResetInput{Checkins: []wire.GoalResetCheckin{}}
	for name, c := range map[string]*apitest.Client{
		"a bare screen": w.env.AsDevice(t), "a token": w.env.AsService(t, "admin"),
	} {
		if got := problem(t, c, http.MethodPut, resetPath(resetMonday), in, http.StatusConflict); got != "Tap your face first." {
			t.Errorf("%s was told %q", name, got)
		}
	}
	if n := w.count(t, "goal_resets"); n != 0 {
		t.Errorf("%d resets after refusals", n)
	}
	alex := w.parent(t)
	problem(t, alex, http.MethodPut, resetPath(resetMonday.AddDays(2)), in, http.StatusUnprocessableEntity)
	problem(t, alex, http.MethodPut, resetPath(resetMonday.AddDays(14)), in, http.StatusUnprocessableEntity)
}

func TestResetShowsWhatItsReaderMaySee(t *testing.T) {
	t.Parallel()
	w := newWorld(t, firstReset)
	w.aGoal(t, "Read together")
	secret := w.aGoal(t, "Surprise for Wren")
	if err := w.env.DB.VisibilityPut(t.Context(), store.VisibilityRule{
		Thing: fmt.Sprintf("goals.goal.%d", secret.SeriesID), Audience: store.AudienceParents,
	}); err != nil {
		t.Fatal(err)
	}

	parent := send[wire.GoalReset](t, w.parent(t), http.MethodGet, resetPath(firstReset), nil, http.StatusOK)
	if len(parent.Rows) != 2 {
		t.Fatalf("a parent reads %v, want both goals", titlesOf(parent))
	}
	finn := w.env.AsPerson(t, w.finn.ID)
	kid := send[wire.GoalReset](t, finn, http.MethodGet, resetPath(firstReset), nil, http.StatusOK)
	if got := titlesOf(kid); len(got) != 1 || got[0] != "Read together" {
		t.Fatalf("Finn reads %v, want only Read together", got)
	}

	// A note for a goal he may not see changes nothing and is not an error.
	send[wire.GoalReset](t, finn, http.MethodPut, resetPath(resetMonday), wire.GoalResetInput{
		Checkins: []wire.GoalResetCheckin{{GoalID: secret.ID, Note: "Peeked"}},
	}, http.StatusOK)
	if n := w.count(t, "goal_checkins"); n != 0 {
		t.Errorf("a note for a goal Finn may not see wrote %d check-ins", n)
	}
	after := send[wire.GoalReset](t, w.parent(t), http.MethodGet, resetPath(firstReset), nil, http.StatusOK)
	for _, row := range after.Rows {
		if row.Note != "" {
			t.Errorf("%s has the note %q", row.Goal.Title, row.Note)
		}
	}
}

func TestATickAtTheResetIsEnteredByTheParent(t *testing.T) {
	t.Parallel()
	w := newWorld(t, firstReset)
	g := w.aGoal(t, "Wren reads", w.wren)
	e := send[wire.GoalEntry](t, w.parent(t), http.MethodPost, fmt.Sprintf("/api/v1/goals/%d/entries", g.ID), wire.GoalEntryInput{
		ValueMilli: 1000, On: new("2027-01-02"), PersonID: new(w.wren.ID), Via: "reset",
	}, http.StatusOK)
	if e.Origin != "reset" {
		t.Errorf("origin %q, want reset", e.Origin)
	}
	var person, by int64
	var origin string
	_, err := store.QueryOne(t.Context(), w.env.DB, "entry", func(row store.Row) (int, error) {
		return 0, row.Scan(&person, &by, &origin)
	}, `SELECT person_id, recorded_by_id, origin FROM goal_entries WHERE id = $1`, e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if person != w.wren.ID || by != w.alex.ID || origin != "reset" {
		t.Errorf("person %d, recorded by %d, origin %q; want Wren %d, Alex %d, reset", person, by, origin, w.wren.ID, w.alex.ID)
	}
}

// runJob runs the reset's job once.
func runJob(t *testing.T, env *apitest.Env) {
	t.Helper()
	for _, job := range env.Modules.Jobs() {
		if job.Name == "goals.reset" {
			if err := job.Run(t.Context()); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("goals.reset is not among the registry's jobs")
}

func resetNotices(t *testing.T, w *world) []wire.Notice {
	t.Helper()
	var out []wire.Notice
	for _, n := range send[wire.NoticeList](t, w.env.AsDevice(t), http.MethodGet, "/api/v1/notices", nil, http.StatusOK).Notices {
		if n.Type == "goals.reset" {
			out = append(out, n)
		}
	}
	return out
}

func resetLogs(t *testing.T, w *world) []wire.LogEntry {
	t.Helper()
	var out []wire.LogEntry
	list := send[wire.LogList](t, w.parent(t), http.MethodGet,
		"/api/v1/logs?module=goals&level=debug,info,warn,error&limit=100", nil, http.StatusOK)
	for _, e := range list.Entries {
		if strings.Contains(e.Message, "weekly reset") {
			out = append(out, e)
		}
	}
	return out
}

func TestTheResetJobRaisesAndClearsItsNotice(t *testing.T) {
	t.Parallel()
	const sentinel = "Quokka marmalade under the stairs"
	w := newWorld(t, firstReset)
	w.aGoal(t, sentinel)
	set := func(weekday int) {
		t.Helper()
		cur := send[wire.Settings](t, w.parent(t), http.MethodGet, "/api/v1/settings", nil, http.StatusOK)
		in := wire.SettingsInput{Timezone: cur.Timezone, ResetWeekday: weekday, DinnerTime: cur.DinnerTime, IdleSeconds: cur.IdleSeconds}
		apitest.WantStatus(t, apitest.Do(t, w.parent(t), http.MethodPut, "/api/v1/settings", in), http.StatusOK)
	}
	set(7)

	// A weekday that is not the reset's: silent.
	w.setToday(firstReset.AddDays(-1))
	runJob(t, w.env)
	if len(resetNotices(t, w)) != 0 || len(resetLogs(t, w)) != 0 {
		t.Fatal("the job spoke on a day that is not the reset's")
	}

	// On the day: one notice and one log entry however often it runs.
	w.setToday(firstReset)
	for range 3 {
		runJob(t, w.env)
	}
	notices := resetNotices(t, w)
	if len(notices) != 1 || notices[0].Subject != resetMonday.String() || notices[0].Title != "The weekly reset is today" {
		t.Fatalf("notices %+v, want one for %s", notices, resetMonday)
	}
	logs := resetLogs(t, w)
	if len(logs) != 1 {
		t.Fatalf("%d log entries, want 1", len(logs))
	}
	everything, _ := json.Marshal([]any{logs, notices})
	if strings.Contains(string(everything), sentinel) {
		t.Error("a goal's title is in the notice or the log")
	}

	// Finishing takes the notice down; the job notes it and says nothing.
	send[wire.GoalReset](t, w.parent(t), http.MethodPut, resetPath(resetMonday), wire.GoalResetInput{IsFinished: true}, http.StatusOK)
	if len(resetNotices(t, w)) != 0 {
		t.Fatal("finishing left the notice up")
	}
	runJob(t, w.env)
	runJob(t, w.env)
	if len(resetNotices(t, w)) != 0 || len(resetLogs(t, w)) != 1 {
		t.Errorf("the job spoke after the reset was finished: %d notices, %d entries", len(resetNotices(t, w)), len(resetLogs(t, w)))
	}
}

func TestTheResetJobClearsWhenTheDayIsOver(t *testing.T) {
	t.Parallel()
	w := newWorld(t, firstReset)
	w.setToday(firstReset)
	runJob(t, w.env)
	if len(resetNotices(t, w)) != 1 {
		t.Fatal("no notice on the reset's day")
	}
	// Still the same day, later: nothing changes.
	w.env.Clock.Advance(4 * time.Hour)
	runJob(t, w.env)
	if len(resetNotices(t, w)) != 1 || len(resetLogs(t, w)) != 1 {
		t.Fatal("a later run on the same day changed something")
	}
	// The first run after local midnight clears it and records once.
	w.setToday(firstReset.AddDays(1))
	runJob(t, w.env)
	runJob(t, w.env)
	if len(resetNotices(t, w)) != 0 {
		t.Error("the notice outlived the day")
	}
	if logs := resetLogs(t, w); len(logs) != 2 {
		t.Errorf("%d entries, want 2 (raised, cleared)", len(logs))
	}
}

func TestWithGoalsOffTheResetRests(t *testing.T) {
	t.Parallel()
	w := newWorld(t, firstReset)
	apitest.WantStatus(t, apitest.Do(t, w.parent(t), http.MethodPut, "/api/v1/modules/goals",
		map[string]bool{"isEnabled": false}), http.StatusOK)
	runJob(t, w.env) // the registry rests it: a run does nothing
	if len(resetNotices(t, w)) != 0 {
		t.Error("a notice with Goals off")
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent(t), http.MethodGet, resetPath(firstReset), nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, w.parent(t), http.MethodPut, resetPath(resetMonday), wire.GoalResetInput{}), http.StatusNotFound)
}

func TestStreaksAreTheSameWhetherOrNotTheResetWasRun(t *testing.T) {
	t.Parallel()
	list := func(withResets bool) string {
		w := newWorld(t, dates.New(2027, 1, 10))
		g := w.aGoal(t, "Read together")
		for i := range 4 {
			monday := dates.New(2026, 12, 14).AddDays(7 * i)
			for d := range 3 {
				send[wire.GoalEntry](t, w.parent(t), http.MethodPost, fmt.Sprintf("/api/v1/goals/%d/entries", g.ID), wire.GoalEntryInput{
					ValueMilli: 1000, On: new(monday.AddDays(d).String()),
				}, http.StatusOK)
			}
			if withResets && i < 3 {
				send[wire.GoalReset](t, w.parent(t), http.MethodPut, resetPath(monday), wire.GoalResetInput{
					Checkins: []wire.GoalResetCheckin{{GoalID: g.ID, Note: "Week " + fmt.Sprint(i)}}, IsFinished: true,
				}, http.StatusOK)
			}
		}
		got := send[wire.GoalList](t, w.parent(t), http.MethodGet, "/api/v1/goals", nil, http.StatusOK)
		out, _ := json.Marshal(got.Goals[0].Tracks)
		return strings.ReplaceAll(string(out), fmt.Sprint(g.ID), "ID")
	}
	with, without := list(true), list(false)
	if with != without {
		t.Errorf("tracks differ with the resets run:\n%s\n%s", with, without)
	}
}

func TestCurrentNamesTheContainerThatHoldsToday(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 6, 15))
	alex := w.parent(t)
	year := func(name, from, to string) wire.GoalContainer {
		return send[wire.GoalContainer](t, alex, http.MethodPost, "/api/v1/goal-containers",
			body{"name": name, "startOn": from, "endOn": to}, http.StatusCreated)
	}
	current := func() (string, bool) {
		m, _ := w.env.Modules.Find("goals")
		for _, svc := range m.Services {
			if y, ok := svc.(interface {
				Current(context.Context) (int, string, bool, error)
			}); ok {
				n, word, found, err := y.Current(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				if found && n != 2027 {
					t.Errorf("the year is %d, want 2027", n)
				}
				return word, found
			}
		}
		t.Fatal("no service answers Current")
		return "", false
	}
	if word, ok := current(); ok {
		t.Fatalf("with no container Current answered %q", word)
	}
	year("Last year", "2026-01-01", "2026-12-31")
	if word, ok := current(); ok {
		t.Fatalf("with only last year's, Current answered %q", word)
	}
	mine := year("Our 2027", "2027-01-01", "2027-12-31")
	year("Also 2027", "2027-01-01", "2027-12-31")
	if word, ok := current(); !ok || word != "Our 2027" {
		t.Fatalf("Current answered %q, %v; want Our 2027", word, ok)
	}
	send[wire.GoalContainer](t, alex, http.MethodPut, fmt.Sprintf("/api/v1/goal-containers/%d/put-away", mine.ID), wire.GoalContainerPutAwayInput{Goals: []wire.GoalPutAwayChoice{}}, http.StatusOK)
	if word, ok := current(); !ok || word != "Also 2027" {
		t.Fatalf("with the first put away Current answered %q, %v; want Also 2027", word, ok)
	}
}

func TestTheSeedLeavesLastWeeksFinishedReset(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Clock.Set(time.Date(2026, 12, 16, 18, 0, 0, 0, time.UTC))
	_, err := seed.Run(t.Context(), env.DB, env.Clock, env.Auth, slog.New(slog.DiscardHandler), seed.Options{}, env.Modules.SeedSteps())
	if err != nil {
		t.Fatal(err)
	}
	w := &world{env: env}
	if n := w.count(t, "goal_resets WHERE finished_at IS NOT NULL AND week_monday = '2026-12-07'"); n != 1 {
		t.Errorf("%d finished resets for last week, want 1", n)
	}
	if n := w.count(t, "goal_checkins WHERE note <> ''"); n != 2 {
		t.Errorf("%d check-in notes, want 2", n)
	}
	if n := w.count(t, "goal_checkin_tracks"); n < 2 {
		t.Errorf("%d track rows, want at least 2", n)
	}
}

// TestYearHoldsNoGoalSQL reads the package's own source: the only tables it
// names are its three, and it never reads a goal's table.
func TestYearHoldsNoGoalSQL(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	table := regexp.MustCompile(`(?i)\b(?:FROM|JOIN|INTO|UPDATE)\s+([a-z_]+)`)
	mine := map[string]bool{"goal_resets": true, "goal_checkins": true, "goal_checkin_tracks": true}
	read := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		read++
		for _, m := range table.FindAllStringSubmatch(string(src), -1) {
			// Prose in a comment reads "from the goals"; a table has an underscore.
			if strings.Contains(m[1], "_") && !mine[m[1]] {
				t.Errorf("%s names the table %q, which is not one of year's three", name, m[1])
			}
		}
		for _, banned := range []string{"goals ", "goal_tracks", "goal_entries", "goal_containers", "goal_people", "goal_steps"} {
			if strings.Contains(string(src), "FROM "+banned) || strings.Contains(string(src), "JOIN "+banned) {
				t.Errorf("%s reads %q", name, banned)
			}
		}
	}
	if read < 5 {
		t.Fatalf("read %d files: the test is not seeing the package", read)
	}
}
