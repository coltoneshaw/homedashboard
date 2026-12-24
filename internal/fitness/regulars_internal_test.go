package fitness

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// A workout that names a regular workout taken away between the check and
// the write is refused by the foreign key, and the answer is the agreed
// sentence, never a 500.
func TestAWorkoutNamingARegularThatIsGone(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db := storetest.Open(t)
	person, err := db.PersonCreate(ctx, store.PersonParams{Name: "Alex", Initial: "A", Color: "#9ec9ff", Role: auth.RoleParent, SortOrder: 1, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	miles, secs := 300, 2700
	gone := int64(424242)
	n := newWorkout{PersonID: person.ID, Day: dates.MustParse("2026-12-13"), Kind: kindRun, HundredthMiles: &miles, Seconds: &secs, Source: sourceHand, RegularID: &gone}

	_, err = createWorkout(ctx, db, n, time.Now())
	if !errors.Is(err, store.ErrReferenced) {
		t.Fatalf("logging one that names a regular that is not there: %v", err)
	}
	if got := regularGone(n, err); got == nil || !strings.Contains(got.Error(), sentenceRegularNotYou) {
		t.Errorf("answered %v", got)
	}

	made, err := createWorkout(ctx, db, newWorkout{PersonID: person.ID, Day: n.Day, Kind: kindRun, HundredthMiles: &miles, Seconds: &secs, Source: sourceHand}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	_, err = replaceWorkout(ctx, db, made.ID, n, func(workout) error { return nil })
	if !errors.Is(err, store.ErrReferenced) {
		t.Fatalf("editing one to name a regular that is not there: %v", err)
	}
	if got := regularGone(n, err); got == nil || !strings.Contains(got.Error(), sentenceRegularNotYou) {
		t.Errorf("answered %v", got)
	}
	// Without a regular named, the same error is not turned into the sentence.
	plain := n
	plain.RegularID = nil
	if got := regularGone(plain, store.ErrReferenced); !errors.Is(got, store.ErrReferenced) {
		t.Errorf("an error with no regular named became %v", got)
	}
}

// The lift history read is bounded in the query: the last few sessions of each
// exercise, of the people asked for only, and of days before one when asked.
func TestTheLiftHistoryIsBoundedInTheQuery(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db := storetest.Open(t)
	colors := []string{"#9ec9ff", "#ffb3a7"}
	mk := func(name string, order int) store.Person {
		p, err := db.PersonCreate(ctx, store.PersonParams{Name: name, Initial: name[:1], Color: colors[order-1], Role: auth.RoleParent, SortOrder: order, Active: true})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	alex, jo := mk("Alex", 1), mk("Jo", 2)
	start := dates.MustParse("2026-12-01")
	for _, who := range []int64{alex.ID, jo.ID} {
		for i := range 8 {
			n := newWorkout{
				PersonID: who, Day: start.AddDays(i), Kind: kindLift, Source: sourceHand,
				Lifts: []lift{{Name: "Squat", Sets: []set{{Reps: 5, TenthLb: 2000 + i*50}}}, {Name: "Curl", Sets: []set{{Reps: 10, TenthLb: 300}}}},
			}
			if _, err := createWorkout(ctx, db, n, time.Now()); err != nil {
				t.Fatal(err)
			}
		}
	}
	got, err := listLiftSessions(ctx, db, []int64{alex.ID}, nil, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || len(got[alex.ID]) != 2 {
		t.Fatalf("only Alex's, two exercises: %v", got)
	}
	squat := got[alex.ID]["squat"]
	if len(squat) != 3 || squat[0].Day.String() != "2026-12-06" || squat[2].Day.String() != "2026-12-08" || topWeight(squat[2].Sets) != 2350 {
		t.Errorf("the last three squat sessions, oldest first: %+v", squat)
	}
	day := dates.MustParse("2026-12-05")
	got, err = listLiftSessions(ctx, db, []int64{alex.ID, jo.ID}, &day, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, who := range []int64{alex.ID, jo.ID} {
		if last := lastSession(got[who]["squat"]); last == nil || last.Day.String() != "2026-12-04" || len(got[who]["squat"]) != 1 {
			t.Errorf("person %d before the 5th: %+v", who, got[who]["squat"])
		}
	}
	if got, err := listLiftSessions(ctx, db, nil, nil, 5); err != nil || len(got) != 0 {
		t.Errorf("nobody asked for read %v, %v", got, err)
	}
}
