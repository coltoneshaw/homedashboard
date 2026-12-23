package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("05_notices", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		_, _, err := db.NoticeRaise(ctx, store.NoticeParams{
			Type: "house.garage", Kind: "standing", Level: "attention", Title: "The garage is open", Count: 1,
		})
		if err != nil {
			t.Errorf("raise notice: %v", err)
		}
	})
}

func TestNotices(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	person, err := db.PersonCreate(ctx, store.PersonParams{
		Name: "Fi", Initial: "F", Color: "#9be7b8", Role: "kid", SortOrder: 1, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	garage := store.NoticeParams{
		Type: "house.garage", Kind: "standing", Level: "attention", Title: "The garage is open", Count: 1,
	}
	first, isNew, err := db.NoticeRaise(ctx, garage)
	if err != nil || !isNew {
		t.Fatalf("raise: %+v new=%v err=%v", first, isNew, err)
	}
	// Raising it again changes the one that is up.
	garage.Level, garage.Detail = "urgent", "Open for 40 minutes"
	again, isNew, err := db.NoticeRaise(ctx, garage)
	if err != nil || isNew || again.ID != first.ID || again.Level != "urgent" || again.Detail != "Open for 40 minutes" {
		t.Fatalf("raise again: %+v new=%v err=%v", again, isNew, err)
	}

	// The same type for a person is its own notice, and so is another subject.
	jobs := store.NoticeParams{
		Type: "chores.left", Kind: "standing", Level: "attention", PersonID: &person.ID, Title: "3 jobs left", Count: 3,
	}
	mine, isNew, err := db.NoticeRaise(ctx, jobs)
	if err != nil || !isNew || mine.PersonID == nil || *mine.PersonID != person.ID || mine.Count != 3 {
		t.Fatalf("raise for a person: %+v new=%v err=%v", mine, isNew, err)
	}
	bell := store.NoticeParams{
		Type: "house.doorbell", Subject: "front", Kind: "event", Level: "attention", Title: "Someone is at the door", Count: 1,
	}
	if _, isNew, err = db.NoticeRaise(ctx, bell); err != nil || !isNew {
		t.Fatalf("raise an event: new=%v err=%v", isNew, err)
	}

	list, err := db.NoticeList(ctx, false)
	if err != nil || len(list) != 3 || list[0].Type != "house.garage" {
		t.Fatalf("list, urgent first: %+v err=%v", list, err)
	}

	// Nobody by that id.
	nobody := int64(999)
	jobs.PersonID = &nobody
	if _, _, err := db.NoticeRaise(ctx, jobs); !errors.Is(err, store.ErrReferenced) {
		t.Fatalf("for someone who is not there: %v, want ErrReferenced", err)
	}
	// A level the wall has no look for.
	bad := garage
	bad.Level = "panic"
	if _, _, err := db.NoticeRaise(ctx, bad); err == nil {
		t.Fatal("an unknown level should be refused by the schema")
	}

	// One that has expired is not listed, and raising it again starts a new one.
	past := time.Now().Add(-time.Minute)
	if err := db.ExecForTest(ctx, `UPDATE notices SET created_at = $1, expires_at = $2 WHERE type = 'house.doorbell'`,
		past.Add(-time.Hour), past); err != nil {
		t.Fatal(err)
	}
	if list, err = db.NoticeList(ctx, false); err != nil || len(list) != 2 {
		t.Fatalf("after one expired: %+v err=%v", list, err)
	}
	if rung, isNew, err := db.NoticeRaise(ctx, bell); err != nil || !isNew || rung.ExpiresAt != nil {
		t.Fatalf("ringing again after it expired: %+v new=%v err=%v", rung, isNew, err)
	}

	// Clearing, by id and by what it is about.
	if _, err := db.NoticeClear(ctx, mine.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.NoticeClear(ctx, mine.ID, false); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("clearing twice: %v, want ErrNotFound", err)
	}
	if n, err := db.NoticeClearSubject(ctx, "house.garage", "", false); err != nil || n.Everyone != 1 {
		t.Fatalf("clear by subject: %d, %v", n, err)
	}
	if n, err := db.NoticeClearSubject(ctx, "house.garage", "", false); err != nil || n.Everyone != 0 {
		t.Fatalf("clear by subject again: %d, %v", n, err)
	}
	if list, err = db.NoticeList(ctx, false); err != nil || len(list) != 1 || list[0].Type != "house.doorbell" {
		t.Fatalf("at the end: %+v err=%v", list, err)
	}
	// Up again after being cleared is a new notice.
	if back, isNew, err := db.NoticeRaise(ctx, garage); err != nil || !isNew || back.ID == first.ID {
		t.Fatalf("raise after clearing: %+v new=%v err=%v", back, isNew, err)
	}
}
