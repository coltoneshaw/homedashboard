package goals

import (
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// Two owners ticking one shared number on one day each write an entry. The
// later one is taken back, and the person on record as taking it back is
// the one who ticked it, not whoever happened to be signed in.
func TestKeepFirstTickVoidsTheLaterTickAsItsOwnPerson(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	f := aFamily(t, db)
	g := aHabit(t, db, sharedBy(f.finn, f.wren))
	track := g.Tracks[0]
	first := logged(t, db, track, fixtureDay, quantity.Whole(1), doneBy(f.finn), enteredBy(f.finn), withOrigin(originTodo))
	later := logged(t, db, track, fixtureDay, quantity.Whole(1), doneBy(f.wren), enteredBy(f.wren), withOrigin(originTodo))

	s := &Service{deps: home.Deps{DB: db, Clock: clock.Fixed(time.Date(2027, time.March, 10, 18, 0, 0, 0, time.UTC))}, types: registry(t)}
	ctx := auth.With(t.Context(), auth.Identity{Principal: auth.Principal{Kind: auth.KindPIN, PersonID: f.alex.ID, Role: auth.RoleParent}})
	if err := s.keepFirstTick(ctx, track.ID, fixtureDay); err != nil {
		t.Fatal(err)
	}

	kept, err := getEntry(t.Context(), db, first.ID)
	if err != nil || kept.VoidedAt != nil || kept.VoidedByID != nil {
		t.Errorf("the first tick is %+v (%v), want it left live", kept, err)
	}
	dropped, err := getEntry(t.Context(), db, later.ID)
	if err != nil || dropped.VoidedAt == nil {
		t.Fatalf("the later tick is %+v (%v), want it voided", dropped, err)
	}
	if dropped.VoidedByID == nil || *dropped.VoidedByID != f.wren.ID || *dropped.VoidedByID != *dropped.RecordedByID {
		t.Errorf("voided by %v, want its own recorded by %d", dropped.VoidedByID, f.wren.ID)
	}
}
