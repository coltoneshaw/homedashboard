package goals

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The fixtures and thing ids, for the tests of package goals_test: those go
// through a real server, and a server imports this package, so they cannot
// be in it.

// The row types the fixtures make and answer, for the tests.
type (
	ContainerRow = containerRow
	NewContainer = newContainer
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
	AContainer  = aContainer
	Named       = named
	Inside      = inside
	SortedAt    = sortedAt
	PutAwayOn   = putAwayOn
	ACount      = aCount
	AHabit      = aHabit
	AMeasure    = aMeasure
	AChecklist  = aChecklist
	ACountdown  = aCountdown
	PlacedIn    = placedIn
	ForEach     = forEach
	SharedBy    = sharedBy
	SupportedBy = supportedBy
	Target      = target
	StartsAt    = startsAt
	With        = with
	StartingOn  = startingOn
	ClosedOn    = closedOn
	Logged      = logged
	GetGoal     = getGoal
	VoidEntry   = voidEntry
	EnteredBy   = enteredBy
	DoneBy      = doneBy
	Ticking     = ticking
	VoidedAt    = voidedAt
	Whole       = whole
)

// The things a rule is kept under, for the tests.
var (
	ContainerThing = containerThing
	GoalThing      = goalThing
)

// EverythingThing is all of Goals as a thing, for the tests.
const EverythingThing = everythingThing

// TheFamily makes the four people the fixtures put on goals: Alex and Jo,
// the parents, then Finn and Wren, the kids.
func TheFamily(t *testing.T, db *store.DB) (alex, jo, finn, wren store.Person) {
	t.Helper()
	f := aFamily(t, db)
	return f.alex, f.jo, f.finn, f.wren
}

// FixtureDay is the Monday the fixtures' goals start from, for the tests.
var FixtureDay = fixtureDay

// The change tables' writes, for the tests that read them back through a
// server.
var (
	CreateRevision  = createRevision
	CreateSkip      = createSkip
	CreateAway      = createAway
	CreateEntryEdit = createEntryEdit
)

// The row types of the change tables, for the same tests.
type (
	RevisionRow  = revisionRow
	SkipRow      = skipRow
	EntryEditRow = entryEditRow
)

// What a tracking change did to the rows, read back by its tests.
var (
	ListTracks      = listTracks
	ListLiveEntries = listLiveEntries
	ListRevisions   = listRevisions
	ListEntryEdits  = listEntryEdits
	CountEntries    = countEntries
)

// StreakFromOn is the day a goal's streak counts from, as the row holds it.
func StreakFromOn(t *testing.T, db *store.DB, id int64) string {
	t.Helper()
	g, err := getGoal(t.Context(), db, id)
	if err != nil {
		t.Fatal(err)
	}
	if g.StreakFromOn.IsZero() {
		return ""
	}
	return g.StreakFromOn.String()
}
