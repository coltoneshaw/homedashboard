package goals

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The fixtures and thing ids, for the tests of package goals_test: those go
// through a real server, and a server imports this package, so they cannot
// be in it.

// The row types the fixtures make and answer, for the tests.
type (
	ContainerRow = containerRow
	MadeGoal     = madeGoal
	GoalRow      = goalRow
	TrackRow     = trackRow
	StepRow      = stepRow
	EntryRow     = entryRow
	NewStep      = newStep
	GoalOpt      = goalOpt
	ContainerOpt = containerOpt
	EntryOpt     = entryOpt
)

// The fixture builders and their options (fixtures_test.go), for the tests.
var (
	AContainer   = aContainer
	Named        = named
	Inside       = inside
	SortedAt     = sortedAt
	PutAwayOn    = putAwayOn
	ACount       = aCount
	AHabit       = aHabit
	AMeasure     = aMeasure
	AChecklist   = aChecklist
	ACountdown   = aCountdown
	PlacedIn     = placedIn
	ForEach      = forEach
	SharedBy     = sharedBy
	SupportedBy  = supportedBy
	Target       = target
	StartsAt     = startsAt
	WithoutStart = withoutStart
	With         = with
	StartingOn   = startingOn
	ClosedOn     = closedOn
	Logged       = logged
	EnteredBy    = enteredBy
	DoneBy       = doneBy
	Ticking      = ticking
	VoidedAt     = voidedAt
	GetEntry     = getEntry
	VoidEntry    = voidEntry
	Whole        = whole
)

// GetGoal reads a stored goal row, for the tests.
var GetGoal = getGoal

// The things a rule is kept under, for the tests.
var (
	ContainerThing = containerThing
	GoalThing      = goalThing
)

// EverythingThing is all of Goals as a thing, for the tests.
const EverythingThing = everythingThing

// TheFamily makes the four people the fixtures put on goals: Alex and Jo,
// the parents, then Fi and Wren, the kids.
func TheFamily(t *testing.T, db *store.DB) (alex, jo, fi, wren store.Person) {
	t.Helper()
	f := aFamily(t, db)
	return f.alex, f.jo, f.fi, f.wren
}

// FixtureDay is the Monday the fixtures' goals start from, for the tests.
var FixtureDay = fixtureDay

// LiveEntries reads the live entries of tracks, for the tests that check who
// an entry was recorded by.
var LiveEntries = listLiveEntries

// ReadCounts is what one read of a source did, for the tests.
type ReadCounts = readCounts

// ReadSource reads one source through a service, as a request or the job
// does, for the tests.
func ReadSource(ctx context.Context, s *Service, sourceID int64, offer home.GoalOffer) (ReadCounts, error) {
	return s.readSource(ctx, sourceID, offer, false)
}

// LiveSourceOf is the id of a goal's live source, for the tests.
func LiveSourceOf(t *testing.T, db *store.DB, goalID int64) int64 {
	t.Helper()
	rows, err := listLiveSources(t.Context(), db, []int64{goalID})
	if err != nil || len(rows) != 1 {
		t.Fatalf("goal %d's live source: %v, %d rows", goalID, err, len(rows))
	}
	return rows[0].ID
}

// AllEntries reads every entry of a goal, voided ones too, oldest first,
// for the tests.
func AllEntries(t *testing.T, db *store.DB, goalID int64) []EntryRow {
	t.Helper()
	rows, err := store.QueryAll(t.Context(), db, "list every goal entry", scanEntry,
		`SELECT `+entryColumns+` FROM goal_entries WHERE goal_id = $1 ORDER BY id`, goalID)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// RevisionRow is a goal_revisions row, for the tests of package goals_test.
type RevisionRow = revisionRow

// RevisionsOf is the revisions kept for a goal, oldest first.
func RevisionsOf(t *testing.T, db *store.DB, goalID int64) []RevisionRow {
	t.Helper()
	rows, err := listRevisions(t.Context(), db, []int64{goalID})
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// TakeOff takes a person off a goal as the job does, in its own
// transaction, for the tests.
func TakeOff(t *testing.T, db *store.DB, goalID, personID int64, today dates.Date) {
	t.Helper()
	err := db.InTx(t.Context(), func(tx store.Tx) error {
		return takeOff(t.Context(), db, tx, goalID, personID, today, db.Now())
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Retire points a goal's live source at an offer of a module, as if the
// code that offered it were gone, for the tests.
func Retire(t *testing.T, db *store.DB, goalID int64, module, offerKey string) {
	t.Helper()
	err := store.ExecOne(t.Context(), db, "retire a goal source", `
		UPDATE goal_sources SET module = $2, offer_key = $3 WHERE goal_id = $1 AND ended_on IS NULL`,
		goalID, module, offerKey)
	if err != nil {
		t.Fatal(err)
	}
}

// Archive marks a goal made by mistake, for the tests: no route does.
func Archive(t *testing.T, db *store.DB, goalID int64) {
	t.Helper()
	err := store.ExecOne(t.Context(), db, "archive a goal", `
		UPDATE goals SET archived_at = now() WHERE id = $1`, goalID)
	if err != nil {
		t.Fatal(err)
	}
}
