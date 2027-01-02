// Package seed fills an empty database with the sample family, so the wall
// looks like the designs and every screen has something on it.
//
// Everything is laid out around the Monday of the current week, called W, and
// dated from the clock in Env through the explicit time fields of the store's
// params, never from the wall clock. Run under CLOCK_FIXED and the result is
// the same every time.
//
// This package is the scaffold and the platform's own rows. A module's rows
// are written by its own service (a Seed method, store methods only, no
// SQL), and Run is handed them as steps.
package seed

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// WallDeviceName is the device the seed enrolls.
const WallDeviceName = "Living room wall"

// ErrAlreadySeeded is returned when the database already has people and the
// run was not told to reset it.
var ErrAlreadySeeded = errors.New("seed: the database already has people; pass --reset to empty it and seed again")

// ErrResetUnnamed is returned when a reset does not name, exactly, the
// database it would empty. Nothing has been touched when it is returned.
var ErrResetUnnamed = errors.New("seed: --reset must name the database it empties")

// Options are the seed command's flags.
type Options struct {
	// Reset rolls every migration down and up first, emptying the database.
	// It runs only when Database is the connected database's own name.
	Reset bool
	// Database is the --database value: the name of the database a reset
	// empties. It must equal current_database() exactly.
	Database string
	// Theme is the --theme value. "everyday" forces the Everyday theme so the
	// wall matches the everyday screenshots whatever the date; empty leaves
	// the themes to run by date.
	Theme string
}

// Result is what the seed command prints.
type Result struct {
	// EnrollURL enrolls a browser as the seeded wall device.
	EnrollURL string
	// PINs are the sample PINs, by person name, in household order.
	PINs []SamplePIN
}

// SamplePIN is one seeded person's PIN. They are samples to replace in Admin.
type SamplePIN struct {
	Name, PIN string
}

// Env is what every module's Seed works from.
type Env struct {
	DB    *store.DB
	Clock clock.Clock
	// Loc is the household's timezone.
	Loc *time.Location
	// Today is the local date on the clock.
	Today dates.Date
	// W is the Monday of the week containing Today.
	W dates.Date
	// ForceTheme is the --theme value, empty when not given. The themes seed
	// honors it.
	ForceTheme string

	people map[string]int64
	// marks are rows one module's seed names for a later module's, by key
	// (Mark).
	marks map[string]int64
	// logs are the people's log entries the steps made, written in time
	// order once every step has run, so the log reads in the order things
	// happened whichever module seeded them.
	logs []store.PersonLogEntry
}

// Log keeps a person's log entry for the end of the seed. A module makes it
// with kit.SeedEntry, from the same line its write logs.
func (e *Env) Log(entry store.PersonLogEntry) { e.logs = append(e.logs, entry) }

// Mark keeps the id of a row this module seeded under key, for a module
// later in the list to link to without reading this module's tables.
func (e *Env) Mark(key string, id int64) {
	if e.marks == nil {
		e.marks = map[string]int64{}
	}
	e.marks[key] = id
}

// ContactMark is the key a sample contact's id is marked under, by name,
// for a later module's seed to link to it.
func ContactMark(name string) string { return "contact:" + name }

// Marked is the id an earlier module kept under key, and whether one did:
// none when that module's seed made nothing this time.
func (e *Env) Marked(key string) (int64, bool) {
	id, ok := e.marks[key]
	return id, ok
}

// P returns the id of a seeded person by name. It panics on a name the
// family does not have: that is a mistake in a seed file, not something to
// handle.
func (e *Env) P(name string) int64 {
	id, ok := e.people[name]
	if !ok {
		panic("seed: no person named " + name)
	}
	return id
}

// Day returns the date offset days from W: Day(0) is this Monday, Day(-7)
// last Monday, Day(5) this Saturday.
func (e *Env) Day(offset int) dates.Date { return e.W.AddDays(offset) }

// At returns a local time on a day, in the household's timezone.
func (e *Env) At(day dates.Date, hour, minute int) time.Time {
	return day.At(e.Loc, hour, minute)
}

// familyMember is one of the four sample people.
type familyMember struct {
	name, initial, color, role string
	birthday                   dates.Date
	pin                        string
}

// family is the sample household, in order. Birthdays and PINs are samples
// to replace in Admin.
var family = []familyMember{
	{"Alex", "A", "#9ec9ff", auth.RoleParent, dates.New(1990, time.January, 1), "1234"},
	{"Jo", "J", "#ffb3d4", auth.RoleParent, dates.New(1990, time.January, 1), "4321"},
	{"Fi", "F", "#9be7b8", auth.RoleKid, dates.New(2016, time.January, 1), "2580"},
	{"Wren", "W", "#cbb8ff", auth.RoleKid, dates.New(2019, time.January, 1), "1357"},
}

// Family creates the four sample people (Alex and Jo, parents; Fi
// and Wren, kids) and returns them in order. They have no PINs: a test
// that needs one sets it with tiny hash parameters, and Run sets the sample
// ones (1234, 4321, 2580 and 1357; no two alike).
func Family(ctx context.Context, db *store.DB) ([]store.Person, error) {
	people := make([]store.Person, 0, len(family))
	for i, m := range family {
		birthday := m.birthday
		p, err := db.PersonCreate(ctx, store.PersonParams{
			Name: m.name, Initial: m.initial, Color: m.color, Role: m.role,
			Birthday: &birthday, SortOrder: i + 1, Active: true,
		})
		if err != nil {
			return nil, fmt.Errorf("seed: family: %w", err)
		}
		people = append(people, p)
	}
	return people, nil
}

// Step is one module service's sample rows. modules.Registry.SeedSteps
// collects them.
type Step struct {
	// Name says whose rows they are, for the error when they fail.
	Name string
	Seed func(context.Context, *Env) error
}

// resetNamed refuses a reset unless named is, exactly, the database the pool
// is connected to. The refusal says which database that is, how many people
// it holds and the command that would empty it.
func resetNamed(ctx context.Context, db *store.DB, named string) error {
	current, err := db.DatabaseName(ctx)
	if err != nil {
		return fmt.Errorf("seed: reset: %w", err)
	}
	if named == current {
		return nil
	}
	people, err := db.PeopleCountAnySchema(ctx)
	if err != nil {
		return fmt.Errorf("seed: reset: %w", err)
	}
	said := "no name was given"
	if named != "" {
		said = fmt.Sprintf("%q was named", named)
	}
	return fmt.Errorf("%w: connected to %q, which holds %d %s, but %s. To empty it and seed again: homedashboard seed --reset --database %s",
		ErrResetUnnamed, current, people, plural(people, "person", "people"), said, current)
}

// plural picks the word for n.
func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// Run seeds the database: the platform's rows, then each step's in the order
// given. It refuses when there are already people, unless opts.Reset, and
// refuses a reset that does not name the connected database.
func Run(
	ctx context.Context, db *store.DB, clk clock.Clock, authSvc *auth.Service, log *slog.Logger, opts Options,
	steps []Step,
) (Result, error) {
	// A seed pings nobody: what its steps raise reaches the screens, never a
	// webhook, a push or a mail.
	ctx = events.Quiet(ctx)
	if opts.Reset {
		if err := resetNamed(ctx, db, opts.Database); err != nil {
			return Result{}, err
		}
		if err := db.MigrateDownTo(ctx, log, 0); err != nil {
			return Result{}, fmt.Errorf("seed: reset: %w", err)
		}
		if _, err := db.Migrate(ctx, log); err != nil {
			return Result{}, fmt.Errorf("seed: reset: %w", err)
		}
	}
	count, err := db.PeopleCount(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("seed: %w", err)
	}
	if count > 0 {
		return Result{}, ErrAlreadySeeded
	}

	env, result, err := seedFoundation(ctx, db, clk, authSvc, opts)
	if err != nil {
		return Result{}, err
	}

	for _, step := range steps {
		if err := step.Seed(ctx, env); err != nil {
			return Result{}, fmt.Errorf("seed: %s: %w", step.Name, err)
		}
	}
	slices.SortStableFunc(env.logs, func(a, b store.PersonLogEntry) int { return a.At.Compare(b.At) })
	if err := db.PersonLogAdd(ctx, env.logs); err != nil {
		return Result{}, fmt.Errorf("seed: log: %w", err)
	}
	// Alex last read the log last night, so what came since shows as new.
	// A mark already there is left as it is.
	if _, seen, err := db.PersonLogSeen(ctx, env.P("Alex")); err != nil {
		return Result{}, fmt.Errorf("seed: log seen: %w", err)
	} else if !seen {
		if _, err := db.PersonLogSeenSet(ctx, env.P("Alex"), env.At(env.Day(-1), 21, 0)); err != nil {
			return Result{}, fmt.Errorf("seed: log seen: %w", err)
		}
	}
	return result, nil
}

// Place is a point on the map.
type Place struct{ Latitude, Longitude float64 }

// SamplePlace is a made-up place for the seed, tests and screenshots: round
// numbers in the middle of America/Chicago. The household's real place is
// entered in Admin and lives only in the database.
var SamplePlace = Place{Latitude: 40, Longitude: -90}

// seedFoundation writes the rows every feature builds on: the settings, the
// family and their PINs, the wall device, the star rules and the stars
// carried over from before the sample fortnight.
func seedFoundation(ctx context.Context, db *store.DB, clk clock.Clock, authSvc *auth.Service, opts Options) (*Env, Result, error) {
	lat, lon := SamplePlace.Latitude, SamplePlace.Longitude
	settings, err := db.SettingsUpdate(ctx, store.SettingsParams{
		Timezone:     "America/Chicago",
		ResetWeekday: 7,
		DinnerTime:   dates.TimeOfDay{Hour: 18},
		IdleSeconds:  90,
		Latitude:     &lat,
		Longitude:    &lon,
		// A made-up name for the sample family.
		HouseholdName: "The Alder House",
	})
	if err != nil {
		return nil, Result{}, fmt.Errorf("seed: settings: %w", err)
	}
	// The sample household is set up already.
	_, err = db.SettingsChange(ctx, func(cur store.Settings) (store.SettingsParams, error) {
		return store.SettingsParams{
			Timezone: cur.Timezone, ResetWeekday: cur.ResetWeekday, DinnerTime: cur.DinnerTime, IdleSeconds: cur.IdleSeconds,
			Latitude: cur.Latitude, Longitude: cur.Longitude, HouseholdName: cur.HouseholdName, OnboardingStep: store.OnboardingDone,
			// SettingsChange writes what it is given: zero here would be off.
			PhoneQuiet: cur.PhoneQuiet,
		}, nil
	})
	if err != nil {
		return nil, Result{}, fmt.Errorf("seed: onboarding: %w", err)
	}
	loc := settings.Location()
	today := dates.In(clk.Now(), loc)
	env := &Env{
		DB: db, Clock: clk, Loc: loc, Today: today, W: today.Monday(),
		ForceTheme: opts.Theme, people: map[string]int64{},
	}

	people, err := Family(ctx, db)
	if err != nil {
		return nil, Result{}, err
	}
	var result Result
	for i := range people {
		p := &people[i]
		env.people[p.Name] = p.ID
		if pin := family[i].pin; pin != "" {
			if err := authSvc.SetPIN(ctx, p.ID, pin); err != nil {
				return nil, Result{}, fmt.Errorf("seed: pin for %s: %w", p.Name, err)
			}
			result.PINs = append(result.PINs, SamplePIN{Name: p.Name, PIN: pin})
		}
	}

	_, code, err := authSvc.DeviceAdd(ctx, store.DeviceParams{Name: WallDeviceName, Kind: "wall"})
	if err != nil {
		return nil, Result{}, fmt.Errorf("seed: wall device: %w", err)
	}
	result.EnrollURL = authSvc.EnrollURL(code)

	if _, err := db.StarsRulesUpdate(ctx, store.StarRules{
		StarsPerWeeklyJob: 1, StarsPerMonthlyJob: 3, SpinCost: 20,
	}); err != nil {
		return nil, Result{}, fmt.Errorf("seed: star rules: %w", err)
	}
	// The ledger's oldest entry; chores and rewards write the rest.
	err = db.InTx(ctx, func(tx store.Tx) error {
		_, err := db.StarsApplyTx(ctx, tx, store.StarEntry{
			Kind: "adjust", Amount: 8, Note: "Carried over", CreatedAt: env.At(env.Day(-14), 9, 0),
		})
		return err
	})
	if err != nil {
		return nil, Result{}, fmt.Errorf("seed: carried-over stars: %w", err)
	}
	if err := seedKitchenBoard(ctx, env); err != nil {
		return nil, Result{}, err
	}
	return env, result, nil
}
