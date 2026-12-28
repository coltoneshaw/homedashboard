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

	list, err := db.NoticeList(ctx, store.NoticeReader{})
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
	if list, err = db.NoticeList(ctx, store.NoticeReader{}); err != nil || len(list) != 2 {
		t.Fatalf("after one expired: %+v err=%v", list, err)
	}
	if rung, isNew, err := db.NoticeRaise(ctx, bell); err != nil || !isNew || rung.ExpiresAt != nil {
		t.Fatalf("ringing again after it expired: %+v new=%v err=%v", rung, isNew, err)
	}

	// Clearing, by id and by what it is about.
	if _, err := db.NoticeClear(ctx, mine.ID, store.NoticeReader{}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.NoticeClear(ctx, mine.ID, store.NoticeReader{}); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("clearing twice: %v, want ErrNotFound", err)
	}
	if n, err := db.NoticeClearSubject(ctx, "house.garage", "", store.NoticeReader{}); err != nil || len(n) != 1 {
		t.Fatalf("clear by subject: %d, %v", len(n), err)
	}
	if n, err := db.NoticeClearSubject(ctx, "house.garage", "", store.NoticeReader{}); err != nil || len(n) != 0 {
		t.Fatalf("clear by subject again: %d, %v", len(n), err)
	}
	if list, err = db.NoticeList(ctx, store.NoticeReader{}); err != nil || len(list) != 1 || list[0].Type != "house.doorbell" {
		t.Fatalf("at the end: %+v err=%v", list, err)
	}
	// Up again after being cleared is a new notice.
	if back, isNew, err := db.NoticeRaise(ctx, garage); err != nil || !isNew || back.ID == first.ID {
		t.Fatalf("raise after clearing: %+v new=%v err=%v", back, isNew, err)
	}
}

func init() {
	registerRoundTrip("93_notice_people", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		person, err := db.PersonCreate(ctx, store.PersonParams{
			Name: "Noa", Initial: "N", Color: "#845ef7", Role: "kid", SortOrder: 93, Active: true,
		})
		if err != nil {
			t.Fatalf("person for a people notice: %v", err)
		}
		if _, _, err := db.NoticeRaise(ctx, store.NoticeParams{
			Type: "calendar.leave", Subject: "event-1-1", Kind: "event", Level: "urgent", Title: "Time to leave", Count: 1,
			Audience: store.AudiencePeople, People: []int64{person.ID},
		}); err != nil {
			t.Fatalf("raise a people notice: %v", err)
		}
	})
}

// Every reader is a row: who the store lets read a notice of each audience.
func TestNoticeReaderSees(t *testing.T) {
	t.Parallel()
	named := []int64{4, 9}
	for _, tc := range []struct {
		name     string
		reader   store.NoticeReader
		audience string
		people   []int64
		want     bool
	}{
		{"wall reads everyone", store.NoticeReader{}, store.AudienceEveryone, nil, true},
		{"wall reads parents", store.NoticeReader{}, store.AudienceParents, nil, false},
		{"wall reads people", store.NoticeReader{}, store.AudiencePeople, named, false},
		{"parent reads parents", store.ParentReader, store.AudienceParents, nil, true},
		{"parent reads people", store.ParentReader, store.AudiencePeople, named, true},
		{"parent reads people naming nobody", store.ParentReader, store.AudiencePeople, nil, true},
		{"named kid reads people", store.NoticeReader{PersonID: 9}, store.AudiencePeople, named, true},
		{"named kid reads parents", store.NoticeReader{PersonID: 9}, store.AudienceParents, nil, false},
		{"sibling reads people", store.NoticeReader{PersonID: 5}, store.AudiencePeople, named, false},
		{"nobody named is nobody's but a parent's", store.NoticeReader{PersonID: 5}, store.AudiencePeople, nil, false},
		{"no person never matches", store.NoticeReader{}, store.AudiencePeople, []int64{0}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.reader.SeesAudience(tc.audience, tc.people); got != tc.want {
				t.Fatalf("sees = %v, want %v", got, tc.want)
			}
		})
	}
}

// A person who goes takes their name off a notice; one left naming nobody is
// taken down in the same transaction.
func TestPeopleNoticeGoesWithItsPeople(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	ids := make([]int64, 0, 2)
	for i, name := range []string{"Ana", "Bo"} {
		p, err := db.PersonCreate(ctx, store.PersonParams{
			Name: name, Initial: name[:1], Color: []string{"#845ef7", "#0c8599"}[i], Role: "kid", SortOrder: i + 1, Active: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, p.ID)
	}
	params := store.NoticeParams{
		Type: "calendar.leave", Subject: "e", Kind: "event", Level: "attention", Title: "Go", Count: 1, Audience: store.AudiencePeople, People: ids,
	}
	n, isNew, err := db.NoticeRaise(ctx, params)
	if err != nil || !isNew {
		t.Fatalf("raise: %v new=%v", err, isNew)
	}
	if err := db.PersonDelete(ctx, ids[0], false); err != nil {
		t.Fatal(err)
	}
	list, err := db.NoticeList(ctx, store.ParentReader)
	if err != nil || len(list) != 1 || list[0].ID != n.ID || len(list[0].People) != 1 || list[0].People[0] != ids[1] {
		t.Fatalf("after one goes: %+v err=%v", list, err)
	}
	if err := db.PersonDelete(ctx, ids[1], false); err != nil {
		t.Fatal(err)
	}
	if list, err = db.NoticeList(ctx, store.ParentReader); err != nil || len(list) != 0 {
		t.Fatalf("after both go a notice for nobody is still up: %+v err=%v", list, err)
	}
}

func TestRaisePeopleNeedsPeople(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	other := int64(2)
	for name, p := range map[string]store.NoticeParams{
		"about someone not named":  {Audience: store.AudiencePeople, People: []int64{1}, PersonID: &other},
		"people with nobody":       {Audience: store.AudiencePeople},
		"people on everyone":       {Audience: store.AudienceEveryone, People: []int64{1}},
		"people on parents":        {Audience: store.AudienceParents, People: []int64{1}},
		"people with a zero id":    {Audience: store.AudiencePeople, People: []int64{0}},
		"people with a missing id": {Audience: store.AudiencePeople, People: []int64{987654}},
	} {
		p.Type, p.Subject, p.Kind, p.Level, p.Title, p.Count = "calendar.leave", "e", "event", "attention", "x", 1
		if _, _, err := db.NoticeRaise(t.Context(), p); err == nil {
			t.Errorf("%s: raised", name)
		}
	}
}

// A person's dismissal stands while the source keeps raising the same notice,
// and ends when the source clears it or it would have expired. Each case runs
// its steps on its own notice type.
func TestNoticeDismissal(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)

	type step struct {
		do   string // raise, dismiss, dismissID, clear or expire
		p    func(*store.NoticeParams)
		want string // a raise: new, same or held; a take-down: how many came down
	}
	raise := func(want string) step { return step{do: "raise", want: want} }
	with := func(want string, p func(*store.NoticeParams)) step { return step{do: "raise", p: p, want: want} }
	cases := []struct {
		name  string
		steps []step
	}{
		{"undismissed stays one row", []step{raise("new"), raise("same"), raise("same")}},
		{"dismissed stays down", []step{raise("new"), {do: "dismiss", want: "1"}, raise("held"), raise("held")}},
		{"dismissed by id stays down", []step{raise("new"), {do: "dismissID"}, raise("held")}},
		{"the source clear ends it", []step{raise("new"), {do: "dismiss", want: "1"}, {do: "clear", want: "0"}, raise("new"), raise("same")}},
		{"comes back", []step{raise("new"), {do: "dismiss", want: "1"}, with("new", func(p *store.NoticeParams) { p.ComesBack = true })}},
		{"another subject is its own", []step{raise("new"), {do: "dismiss", want: "1"}, with("new", func(p *store.NoticeParams) { p.Subject = "back" })}},
		{"another audience is its own", []step{raise("new"), {do: "dismiss", want: "1"}, with("new", func(p *store.NoticeParams) { p.Audience = store.AudienceParents })}},
		{"the expiry ends it", []step{
			with("new", func(p *store.NoticeParams) { at := time.Now().Add(time.Hour); p.ExpiresAt = &at }),
			{do: "dismiss", want: "1"},
			raise("held"),
			{do: "expire"},
			raise("new"),
		}},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			typ := "house.case" + string(rune('a'+i))
			var last store.Notice
			for n, s := range tc.steps {
				p := store.NoticeParams{Type: typ, Kind: "standing", Level: "attention", Title: "The garage is open", Count: 1}
				if s.p != nil {
					s.p(&p)
				}
				switch s.do {
				case "raise":
					got, isNew, err := db.NoticeRaise(ctx, p)
					switch {
					case s.want == "held" && !errors.Is(err, store.ErrDismissed):
						t.Fatalf("step %d: %+v new=%v err=%v, want held", n, got, isNew, err)
					case s.want == "held":
					case err != nil || isNew != (s.want == "new") || (s.want == "same" && got.ID != last.ID):
						t.Fatalf("step %d: %+v new=%v err=%v, want %s", n, got, isNew, err, s.want)
					default:
						last = got
					}
				case "dismiss", "clear":
					take := db.NoticeDismissSubject
					if s.do == "clear" {
						take = db.NoticeClearSubject
					}
					got, err := take(ctx, typ, "", store.ParentReader)
					if err != nil || len(got) != int(s.want[0]-'0') {
						t.Fatalf("step %d %s: %d err=%v, want %s", n, s.do, len(got), err, s.want)
					}
				case "dismissID":
					if _, err := db.NoticeClear(ctx, last.ID, store.ParentReader); err != nil {
						t.Fatalf("step %d: %v", n, err)
					}
				case "expire":
					past := time.Now().Add(-time.Minute)
					if err := db.ExecForTest(ctx, `UPDATE notices SET created_at = $1, expires_at = $2 WHERE type = $3`,
						past.Add(-time.Hour), past, typ); err != nil {
						t.Fatal(err)
					}
				}
			}
		})
	}
}
