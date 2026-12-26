package seed_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// The instant the screenshots are dated: Monday 2026-12-14, 10:05 in Chicago.
var screenshotNow = time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC)

var tiny = auth.Params{Memory: 8, Time: 1, Threads: 1, KeyLen: 16, SaltLen: 8}

type fixture struct {
	// steps are what the modules would add; a test sets them.
	steps []seed.Step
	db    *store.DB
	clk   *clock.Manual
	auth  *auth.Service
}

func newFixture(t *testing.T, at time.Time) *fixture {
	t.Helper()
	clk := clock.Fixed(at)
	db := storetest.OpenAt(t, clk)
	return &fixture{db: db, clk: clk, auth: auth.New(db, clk, nil, auth.Config{PublicURL: "http://wall.test", Params: tiny})}
}

func (f *fixture) run(t *testing.T, opts seed.Options) (seed.Result, error) {
	t.Helper()
	return seed.Run(t.Context(), f.db, f.clk, f.auth, nil, opts, f.steps)
}

// name is the connected database's own name, the one a reset must give.
func (f *fixture) name(t *testing.T) string {
	t.Helper()
	name, err := f.db.DatabaseName(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return name
}

// A reset empties only the database it names, exactly; a plain seed is as
// it was. A refused reset touches nothing.
func TestSeedResetMustNameItsDatabase(t *testing.T) {
	t.Parallel()
	exactly := func(name string) string { return name }
	for _, tc := range []struct {
		desc     string
		seeded   bool
		reset    bool
		database func(name string) string
		want     error
		words    []string
	}{
		{desc: "an empty database, plain", database: exactly},
		{desc: "a database with people, plain", seeded: true, database: exactly, want: seed.ErrAlreadySeeded},
		{
			desc: "reset without a name", seeded: true, reset: true, database: func(string) string { return "" },
			want: seed.ErrResetUnnamed, words: []string{"which holds 4 people", "no name was given", "homedashboard seed --reset --database "},
		},
		{
			desc: "reset with a wrong name", seeded: true, reset: true, database: func(string) string { return "homedashboard" },
			want: seed.ErrResetUnnamed, words: []string{"which holds 4 people", `"homedashboard" was named`},
		},
		{desc: "reset with the right name", seeded: true, reset: true, database: exactly},
		{desc: "reset with the name in capitals", seeded: true, reset: true, database: strings.ToUpper, want: seed.ErrResetUnnamed},
		{desc: "reset with the name padded", seeded: true, reset: true, database: func(n string) string { return " " + n + " " }, want: seed.ErrResetUnnamed},
		{desc: "reset with a pattern", seeded: true, reset: true, database: func(string) string { return "%" }, want: seed.ErrResetUnnamed},
		{desc: "reset with a prefix of the name", seeded: true, reset: true, database: func(n string) string { return n[:len(n)-1] }, want: seed.ErrResetUnnamed},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, screenshotNow)
			if tc.seeded {
				if _, err := f.run(t, seed.Options{}); err != nil {
					t.Fatal(err)
				}
			}
			before, _ := f.db.DeviceList(t.Context())
			name := f.name(t)
			_, err := f.run(t, seed.Options{Reset: tc.reset, Database: tc.database(name)})
			if tc.want == nil {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				if n, _ := f.db.PeopleCount(t.Context()); n != 4 {
					t.Fatalf("%d people, want 4", n)
				}
				return
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			for _, w := range append(tc.words, fmt.Sprintf("%q", name)) {
				if errors.Is(tc.want, seed.ErrResetUnnamed) && !strings.Contains(err.Error(), w) {
					t.Errorf("the refusal %q lacks %q", err, w)
				}
			}
			// Nothing was touched: the same people and the same device rows.
			after, _ := f.db.DeviceList(t.Context())
			if n, _ := f.db.PeopleCount(t.Context()); n != 4 || len(after) != len(before) || (len(after) > 0 && after[0].ID != before[0].ID) {
				t.Fatalf("a refused seed changed the database: %d people, devices %+v then %+v", n, before, after)
			}
		})
	}
}

// check asserts the database holds exactly one copy of Foundation's seed.
func (f *fixture) check(t *testing.T, result seed.Result) {
	t.Helper()
	ctx := t.Context()

	settings, err := f.db.SettingsGet(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if settings.Timezone != "America/Chicago" || settings.ResetWeekday != 7 || settings.DinnerTime.String() != "18:00" || settings.IdleSeconds != 90 {
		t.Errorf("settings: %+v", settings)
	}
	if settings.HouseholdName != "The Alder House" {
		t.Errorf("household name %q", settings.HouseholdName)
	}
	if q := settings.PhoneQuiet; q.From == nil || q.To == nil || q.From.String() != "22:00" || q.To.String() != "06:00" {
		t.Errorf("phone quiet hours %v to %v, want 22:00 to 06:00", q.From, q.To)
	}

	people, err := f.db.PeopleList(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct{ name, initial, color, role, birthday string }{
		{"Alex", "A", "#9ec9ff", "parent", "01-01"},
		{"Jo", "J", "#ffb3d4", "parent", "01-01"},
		{"Fi", "F", "#9be7b8", "kid", "01-01"},
		{"Wren", "W", "#cbb8ff", "kid", "01-01"},
	}
	if len(people) != len(want) {
		t.Fatalf("%d people, want %d", len(people), len(want))
	}
	for i, w := range want {
		p := people[i]
		if p.Name != w.name || p.Initial != w.initial || p.Color != w.color || p.Role != w.role || !p.Active ||
			p.Birthday == nil || !strings.HasSuffix(p.Birthday.String(), "-"+w.birthday) {
			t.Errorf("person %d: %+v, want %+v", i, p, w)
		}
		// Everyone has a sample PIN.
		if !p.HasPin() {
			t.Errorf("%s: has a PIN = %v", p.Name, p.HasPin())
		}
	}
	for name, pin := range map[string]string{"Alex": "1234", "Jo": "4321", "Fi": "2580", "Wren": "1357"} {
		p, _ := f.db.PersonByName(ctx, name)
		if ok, err := auth.VerifyPIN(pin, *p.PinHash); err != nil || !ok {
			t.Errorf("%s's PIN is not %s: %v", name, pin, err)
		}
	}
	if len(result.PINs) != 4 || result.PINs[0] != (seed.SamplePIN{Name: "Alex", PIN: "1234"}) || result.PINs[1] != (seed.SamplePIN{Name: "Jo", PIN: "4321"}) || result.PINs[2] != (seed.SamplePIN{Name: "Fi", PIN: "2580"}) || result.PINs[3] != (seed.SamplePIN{Name: "Wren", PIN: "1357"}) {
		t.Errorf("printed PINs: %+v", result.PINs)
	}

	// One wall device, and the printed link enrolls it.
	devices, err := f.db.DeviceList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 || devices[0].Name != "Living room wall" || devices[0].Kind != "wall" {
		t.Fatalf("devices: %+v", devices)
	}
	code, found := strings.CutPrefix(result.EnrollURL, "http://wall.test/enroll#")
	if !found {
		t.Fatalf("enroll link %q", result.EnrollURL)
	}
	if !strings.HasPrefix(code, "hde_") {
		t.Errorf("the printed link carries %q, not an enroll code", code)
	}
	if tokens, _ := f.db.APITokenList(ctx); len(tokens) != 0 {
		t.Errorf("the seed made service tokens: %+v", tokens)
	}

	rules, err := f.db.StarsRules(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if rules.StarsPerWeeklyJob != 1 || rules.StarsPerMonthlyJob != 3 || rules.SpinCost != 20 {
		t.Errorf("star rules: %+v", rules)
	}
	// The ledger's oldest entry, until chores and rewards add theirs: +8
	// carried over, dated two weeks before this Monday, on the seed's clock.
	ledger, err := f.db.StarsLedgerList(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(ledger) != 1 {
		t.Fatalf("%d ledger entries, want 1", len(ledger))
	}
	loc, _ := time.LoadLocation("America/Chicago")
	today := f.clk.Now().In(loc)
	monday := time.Date(today.Year(), today.Month(), today.Day()-(int(today.Weekday())+6)%7, 9, 0, 0, 0, loc)
	if e := ledger[0]; e.Kind != "adjust" || e.Amount != 8 || e.Note != "Carried over" || e.PersonID != nil ||
		!e.CreatedAt.Equal(monday.AddDate(0, 0, -14)) {
		t.Errorf("ledger entry: %+v, want +8 at %v", e, monday.AddDate(0, 0, -14))
	}
	if balance, _ := f.db.StarsBalance(ctx); balance != 8 {
		t.Errorf("balance %d, want 8", balance)
	}
}

func TestSeedRunsTwiceSafely(t *testing.T) {
	t.Parallel()
	f := newFixture(t, screenshotNow)

	first, err := f.run(t, seed.Options{})
	if err != nil {
		t.Fatal(err)
	}
	f.check(t, first)

	// Again without --reset: refused, and nothing is touched.
	_, err = f.run(t, seed.Options{})
	if !errors.Is(err, seed.ErrAlreadySeeded) {
		t.Fatalf("a second run: %v, want ErrAlreadySeeded", err)
	}
	if !strings.Contains(err.Error(), "--reset") {
		t.Errorf("the refusal should say how to go on: %q", err)
	}
	f.check(t, first)

	// Again with --reset: emptied and seeded afresh, not doubled. The old
	// enroll link is gone with the old device.
	second, err := f.run(t, seed.Options{Reset: true, Database: f.name(t)})
	if err != nil {
		t.Fatal(err)
	}
	f.check(t, second)
	if second.EnrollURL == first.EnrollURL {
		t.Error("a reset kept the old device token")
	}
	oldCode := strings.TrimPrefix(first.EnrollURL, "http://wall.test/enroll#")
	if _, _, err := f.auth.EnrollDevice(t.Context(), oldCode, false); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("the old enroll link still works after a reset: %v", err)
	}
	newCode := strings.TrimPrefix(second.EnrollURL, "http://wall.test/enroll#")
	if _, token, err := f.auth.EnrollDevice(t.Context(), newCode, false); err != nil || token == newCode {
		t.Errorf("the printed link does not enroll the wall: %v", err)
	}

	// And a third time, to be sure a reset leaves a database a reset can
	// take down again.
	third, err := f.run(t, seed.Options{Reset: true, Database: f.name(t), Theme: "everyday"})
	if err != nil {
		t.Fatal(err)
	}
	f.check(t, third)
}

// Any people at all stop the seed, not only its own: it must never be run
// over a real household by mistake.
func TestSeedRefusesAHouseholdThatIsNotItsOwn(t *testing.T) {
	t.Parallel()
	f := newFixture(t, screenshotNow)
	if _, err := f.auth.ParentAdd(t.Context(), "Someone real", "2468"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.run(t, seed.Options{}); !errors.Is(err, seed.ErrAlreadySeeded) {
		t.Fatalf("got %v, want ErrAlreadySeeded", err)
	}
	people, _ := f.db.PeopleList(t.Context(), false)
	if len(people) != 1 || people[0].Name != "Someone real" {
		t.Fatalf("the household was touched: %+v", people)
	}
}

// The seed is laid out around the Monday of the clock's week, wherever in the
// week the clock is, and in the household's zone.
func TestSeedIsLaidOutAroundTheClocksMonday(t *testing.T) {
	t.Parallel()
	// Saturday 2027-03-06, 20:00 in Chicago: already Sunday in UTC.
	f := newFixture(t, time.Date(2027, time.March, 7, 2, 0, 0, 0, time.UTC))
	result, err := f.run(t, seed.Options{})
	if err != nil {
		t.Fatal(err)
	}
	f.check(t, result)
	ledger, _ := f.db.StarsLedgerList(t.Context(), 1)
	loc, _ := time.LoadLocation("America/Chicago")
	// Monday of that week is 2027-03-01; fourteen days before is 02-15.
	if want := time.Date(2027, time.February, 15, 9, 0, 0, 0, loc); !ledger[0].CreatedAt.Equal(want) {
		t.Fatalf("carried-over stars dated %v, want %v", ledger[0].CreatedAt, want)
	}
}

func TestFamily(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	people, err := seed.Family(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if len(people) != 4 || people[0].Name != "Alex" || people[1].Name != "Jo" || people[2].Name != "Fi" || people[3].Name != "Wren" {
		t.Fatalf("family: %+v", people)
	}
	for i, p := range people {
		if p.HasPin() || !p.Active || p.SortOrder != i+1 || (p.Role == "parent") != (i < 2) {
			t.Errorf("%s: %+v", p.Name, p)
		}
	}
	// Once only: the names are unique.
	if _, err := seed.Family(t.Context(), db); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("a second family: %v", err)
	}
}

// Alex's log-seen mark is last night's unless one is already there: a run
// that finds a mark leaves it, and never moves it back.
func TestSeedSetsTheLogSeenMarkOnlyWhenUnset(t *testing.T) {
	t.Parallel()
	later := screenshotNow.Add(-time.Hour)
	cases := []struct {
		name string
		// mark, when set, is placed by a step before the seed reaches its own.
		mark *time.Time
		want func(seeded time.Time) time.Time
	}{
		{name: "unset: last night", want: func(seeded time.Time) time.Time { return seeded }},
		{name: "already set: kept", mark: &later, want: func(time.Time) time.Time { return later }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, screenshotNow)
			var lastNight time.Time
			f.steps = []seed.Step{{Name: "mark", Seed: func(ctx context.Context, env *seed.Env) error {
				lastNight = env.At(env.Day(-1), 21, 0)
				if tc.mark == nil {
					return nil
				}
				_, err := env.DB.PersonLogSeenSet(ctx, env.P("Alex"), *tc.mark)
				return err
			}}}
			if _, err := f.run(t, seed.Options{}); err != nil {
				t.Fatal(err)
			}
			alex, err := f.db.PersonByName(t.Context(), "Alex")
			if err != nil {
				t.Fatal(err)
			}
			got, seen, err := f.db.PersonLogSeen(t.Context(), alex.ID)
			if err != nil || !seen {
				t.Fatalf("log seen: %v, %v", seen, err)
			}
			if want := tc.want(lastNight); !got.Equal(want) {
				t.Errorf("mark %v, want %v", got, want)
			}
		})
	}
}
