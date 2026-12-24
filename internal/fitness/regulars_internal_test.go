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
