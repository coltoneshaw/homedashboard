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
// the parents, then Finn and Wren, the kids.
func TheFamily(t *testing.T, db *store.DB) (alex, jo, finn, wren store.Person) {
	t.Helper()
	f := aFamily(t, db)
	return f.alex, f.jo, f.finn, f.wren
}

// FixtureDay is the Monday the fixtures' goals start from, for the tests.
var FixtureDay = fixtureDay

// LiveEntries reads the live entries of tracks, for the tests that check who
// an entry was recorded by.
var LiveEntries = listLiveEntries
