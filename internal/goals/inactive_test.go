package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// setInactive sets a person inactive, as Admin does.
func setInactive(t *testing.T, db *store.DB, id int64) {
	t.Helper()
	if err := store.Exec(t.Context(), db, "set a person inactive", `UPDATE people SET active = false WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
}

// Wren has been set inactive: no read names them on a goal, and their number
// makes no to-do.
func TestAnInactivePersonIsNotNamedOnAGoal(t *testing.T) {
	t.Parallel()
	for _, r := range []struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
	}{
		{"a parent", func(w *world, t *testing.T) *apitest.Client { return w.parent(t) }},
		{"Fi, a kid", func(w *world, t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }},
		{"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.wall(t) }},
		{"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }},
	} {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			box := goals.AContainer(t, w.db)
			shared := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.SharedBy(w.fi, w.wren))
			backed := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi), goals.SupportedBy(w.jo, w.wren))
			each := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi, w.wren))
			setInactive(t, w.db, w.wren.ID)
			c := r.client(w, t)
			gone := w.wren.ID

			for _, id := range []int64{shared.Goal.ID, backed.Goal.ID, each.Goal.ID} {
				g := read[wire.GoalDetail](t, c, fmt.Sprintf("/api/v1/goals/%d", id))
				if slices.Contains(g.OwnerIDs, gone) || slices.Contains(g.SupportIDs, gone) {
					t.Errorf("goal %d: owners %v, support %v name Wren", id, g.OwnerIDs, g.SupportIDs)
				}
				if slices.ContainsFunc(g.People, func(p wire.GoalPerson) bool { return p.PersonID == gone }) {
					t.Errorf("goal %d: people %+v name Wren", id, g.People)
				}
				for _, tr := range g.Tracks {
					if tr.PersonID != nil && *tr.PersonID == gone {
						t.Errorf("goal %d: track %d is Wren's", id, tr.TrackID)
					}
					if slices.Contains(tr.Can.LogPersonIDs, gone) {
						t.Errorf("goal %d: track %d may be logged by Wren: %v", id, tr.TrackID, tr.Can.LogPersonIDs)
					}
				}
			}
			for _, td := range goalTodos(t, c, march10.String()) {
				if td.PersonID == gone {
					t.Errorf("a to-do is Wren's: %+v", td)
				}
			}
		})
	}
}

func TestNobodyLogsForAnInactivePerson(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	box := goals.AContainer(t, w.db)
	shared := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.SharedBy(w.fi, w.wren))
	each := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi, w.wren))
	setInactive(t, w.db, w.wren.ID)
	wrens := slices.IndexFunc(each.Tracks, func(tr goals.TrackRow) bool { return tr.PersonID != nil && *tr.PersonID == w.wren.ID })
	for _, tc := range []struct {
		name   string
		goalID int64
		body   wire.GoalEntryLog
	}{
		{"on Wren's own number", each.Goal.ID, wire.GoalEntryLog{TrackID: each.Tracks[wrens].ID, ValueMilli: 1000}},
		{"on a shared number, naming Wren", shared.Goal.ID, wire.GoalEntryLog{TrackID: shared.Tracks[0].ID, ValueMilli: 1000, PersonID: &w.wren.ID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := apitest.WantProblem(t, send(t, w.parent(t), http.MethodPost, fmt.Sprintf("/api/v1/goals/%d/entries", tc.goalID), tc.body), http.StatusConflict)
			if got != "That person is not here any more." {
				t.Errorf("refused with %q", got)
			}
		})
	}
}

// makeActive sets a person inactive or active again through Admin's own
// endpoint, so the platform tells it as it does in the house.
func (w *world) makeActive(t *testing.T, p store.Person, active bool) {
	t.Helper()
	body := wire.PersonInput{Name: p.Name, Initial: p.Initial, Color: p.Color, Role: p.Role, SortOrder: p.SortOrder, Active: active}
	apitest.WantStatus(t, send(t, w.parent(t), http.MethodPut, fmt.Sprintf("/api/v1/people/%d", p.ID), body), http.StatusOK)
}

// runSources runs the goals job once.
func (w *world) runSources(t *testing.T) {
	t.Helper()
	for _, job := range w.env.Modules.Jobs() {
		if job.Name == "goals.sources" {
			if err := job.Run(t.Context()); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("no job goals.sources")
}

// leftOn answers the day a person left a goal, "" while they are on it.
func leftOn(t *testing.T, db *store.DB, goalID, personID int64) string {
	t.Helper()
	got, err := store.QueryOne(t.Context(), db, "read left_on", func(r store.Row) (string, error) {
		var s string
		return s, r.Scan(&s)
	}, `SELECT COALESCE(left_on::text, '') AS left_on FROM goal_people WHERE goal_id = $1 AND person_id = $2`, goalID, personID)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// endedOn answers the day a track was put away, "" while it is live.
func endedOn(t *testing.T, db *store.DB, trackID int64) string {
	t.Helper()
	got, err := store.QueryOne(t.Context(), db, "read ended_on", func(r store.Row) (string, error) {
		var s string
		return s, r.Scan(&s)
	}, `SELECT COALESCE(ended_on::text, '') AS ended_on FROM goal_tracks WHERE id = $1`, trackID)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// trackOf answers a person's track on a goal.
func trackOf(t *testing.T, made goals.MadeGoal, p store.Person) goals.TrackRow {
	t.Helper()
	at := slices.IndexFunc(made.Tracks, func(tr goals.TrackRow) bool { return tr.PersonID != nil && *tr.PersonID == p.ID })
	if at < 0 {
		t.Fatalf("goal %d has no track of %s", made.Goal.ID, p.Name)
	}
	return made.Tracks[at]
}

// Wren is made inactive on the 10th and the job runs again within the hour
// of its full pass, so only the event can wake it: they are
// taken off every open goal as a parent would in Edit people, their own
// number is put away that day with its entries kept, Fi is untouched, and a
// closed goal keeps them as it was.
func TestAPersonMadeInactiveIsTakenOffTheirGoals(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	box := goals.AContainer(t, w.db)
	shared := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.SharedBy(w.fi, w.wren))
	backed := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi), goals.SupportedBy(w.jo, w.wren))
	each := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi, w.wren))
	closed := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi, w.wren), goals.ClosedOn(dates.New(2027, 3, 5), "reached"))
	entry := goals.Logged(t, w.db, trackOf(t, each, w.wren), march10, *goals.Whole(1))
	w.runSources(t) // the full pass at boot, so the next run is the event's

	w.makeActive(t, w.wren, false)
	if got := leftOn(t, w.db, each.Goal.ID, w.wren.ID); got != "" {
		t.Errorf("before the job ran Wren left on %q: the sink does no work", got)
	}
	w.runSources(t)

	for _, tc := range []struct {
		name   string
		goalID int64
		person store.Person
		want   string
	}{
		{"shared: Wren", shared.Goal.ID, w.wren, "2027-03-10"},
		{"shared: Fi", shared.Goal.ID, w.fi, ""},
		{"supported: Wren", backed.Goal.ID, w.wren, "2027-03-10"},
		{"supported: Jo", backed.Goal.ID, w.jo, ""},
		{"each: Wren", each.Goal.ID, w.wren, "2027-03-10"},
		{"each: Fi", each.Goal.ID, w.fi, ""},
		{"closed: Wren", closed.Goal.ID, w.wren, ""},
	} {
		if got := leftOn(t, w.db, tc.goalID, tc.person.ID); got != tc.want {
			t.Errorf("%s: left on %q, want %q", tc.name, got, tc.want)
		}
	}
	for _, tc := range []struct {
		name  string
		track goals.TrackRow
		want  string
	}{
		{"Wren's number", trackOf(t, each, w.wren), "2027-03-10"},
		{"Fi's number", trackOf(t, each, w.fi), ""},
		{"Wren's number on the closed goal", trackOf(t, closed, w.wren), ""},
	} {
		if got := endedOn(t, w.db, tc.track.ID); got != tc.want {
			t.Errorf("%s: ended on %q, want %q", tc.name, got, tc.want)
		}
	}
	if _, err := goals.GetEntry(t.Context(), w.db, entry.ID); err != nil {
		t.Errorf("Wren's entry: %v", err)
	}
}

// Made active again, Wren is on no goal until a parent adds them back, which
// brings back the number they had with its entries.
func TestAPersonMadeActiveAgainIsOnNoGoalUntilAParentAddsThem(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	each := goals.AHabit(t, w.db, goals.ForEach(w.fi, w.wren))
	wrens := trackOf(t, each, w.wren)
	entry := goals.Logged(t, w.db, wrens, march10, *goals.Whole(1))
	w.makeActive(t, w.wren, false)
	w.runSources(t)

	w.setToday(dates.New(2027, 3, 12))
	w.makeActive(t, w.wren, true)
	w.runSources(t)
	if got := leftOn(t, w.db, each.Goal.ID, w.wren.ID); got != "2027-03-10" {
		t.Errorf("made active again, Wren left on %q, want 2027-03-10: still off", got)
	}
	path := fmt.Sprintf("/api/v1/goals/%d", each.Goal.ID)
	if g := read[wire.GoalDetail](t, w.parent(t), path); slices.Contains(g.OwnerIDs, w.wren.ID) {
		t.Errorf("owners %v name Wren before a parent adds them", g.OwnerIDs)
	}

	apitest.WantStatus(t, send(t, w.parent(t), http.MethodPatch, path, wire.GoalChange{OwnerIDs: []int64{w.fi.ID, w.wren.ID}}), http.StatusOK)
	if got := leftOn(t, w.db, each.Goal.ID, w.wren.ID); got != "" {
		t.Errorf("added back, Wren left on %q", got)
	}
	if got := endedOn(t, w.db, wrens.ID); got != "" {
		t.Errorf("added back, Wren's old number ended on %q, want it live again", got)
	}
	g := read[wire.GoalDetail](t, w.parent(t), path)
	if !slices.ContainsFunc(g.Tracks, func(tr wire.GoalTrack) bool { return tr.TrackID == wrens.ID }) {
		t.Errorf("tracks %+v miss Wren's old number %d", g.Tracks, wrens.ID)
	}
	if _, err := goals.GetEntry(t.Context(), w.db, entry.ID); err != nil {
		t.Errorf("Wren's entry: %v", err)
	}
}

// A person made active again before the job reached them stays on: the job
// asks again inside its transaction.
func TestTheJobLeavesAPersonMadeActiveAgainOn(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	box := goals.AContainer(t, w.db)
	each := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi, w.wren))
	goals.TakeOff(t, w.db, each.Goal.ID, w.wren.ID, march10)
	if got := leftOn(t, w.db, each.Goal.ID, w.wren.ID); got != "" {
		t.Errorf("an active Wren left on %q, want still on", got)
	}
	setInactive(t, w.db, w.wren.ID)
	goals.TakeOff(t, w.db, each.Goal.ID, w.wren.ID, march10)
	if got := leftOn(t, w.db, each.Goal.ID, w.wren.ID); got != "2027-03-10" {
		t.Errorf("an inactive Wren left on %q, want 2027-03-10", got)
	}
}

// When taking people off fails, the run still reads the modules an event
// marked, and the people are tried again on the next run.
func TestAFailedPeopleStepKeepsNoModuleWaiting(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	fed := g.makeFed(t, aFedGoal(box.ID, liters))
	each := goals.AHabit(t, g.db, goals.PlacedIn(box), goals.ForEach(g.fi, g.wren))
	g.run(t) // the full pass at boot

	// The database refuses any change to who is on a goal, for one run.
	for _, sql := range []string{
		`CREATE FUNCTION refuse_people() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$`,
		`CREATE TRIGGER refuse_people BEFORE UPDATE ON goal_people FOR EACH ROW EXECUTE FUNCTION refuse_people()`,
	} {
		if err := store.Exec(t.Context(), g.db, "refuse goal people", sql); err != nil {
			t.Fatal(err)
		}
	}
	g.makeActive(t, g.wren, false)
	g.plants.set(liters, reading("a", march1, 2))
	g.env.Bus.Publish(t.Context(), events.Event{Type: "plants.poured", Topics: []string{plantsID}})
	if err := g.job(t).Run(t.Context()); err == nil {
		t.Fatal("the run answered no error when taking people off failed")
	}
	if n := len(goals.AllEntries(t, g.db, fed.ID)); n != 1 {
		t.Errorf("%d entries after the run, want the module read anyway", n)
	}
	if got := leftOn(t, g.db, each.Goal.ID, g.wren.ID); got != "" {
		t.Fatalf("Wren left on %q while the change was refused", got)
	}

	if err := store.Exec(t.Context(), g.db, "allow goal people", `DROP TRIGGER refuse_people ON goal_people`); err != nil {
		t.Fatal(err)
	}
	g.run(t)
	if got := leftOn(t, g.db, each.Goal.ID, g.wren.ID); got != "2027-03-10" {
		t.Errorf("Wren left on %q after the next run, want 2027-03-10", got)
	}
}
