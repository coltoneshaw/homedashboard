# Phase 2. Values: quantity, the scoring kernel, the type registry, the seam's declarations

> **Historical, frozen 26 Dec 2026.** Kept as written and no longer updated. Goals was built in slices on main instead of these phases. The code and [10-decisions.md](../architecture/10-decisions.md) section 9 are the truth.

Status: a plan. Nothing here is built. The rules this phase implements are in [../architecture/03-scoring.md](../architecture/03-scoring.md) (scoring) and [../architecture/04-plugin-seam.md](../architecture/04-plugin-seam.md) (the seam). This document is about the work: who builds which file, in what order, and the named cases that prove it. How a phase, a lane and a step work is in [README.md](README.md).

Main moved from `27fb4b5` to `2a4d11b` after this plan was written. Nothing this phase reads or changes moved with it: `git diff 27fb4b5 2a4d11b` is empty for `internal/dates`, `internal/home`, `internal/example`, `internal/goals`, `internal/year`, `internal/kit`, `docs/api.md`, `docs/building-a-module.md` and `docs/testing.md`. `internal/modules/modules.go` gained `Page` and `Module.Pages` (a module's pages as things) and `modules_test.go` gained `TestThePagesMatchTheFrontend`; `connect`, `Of` and the two tests named below are as they were. `docs/modules.md` changed on other lines; lines 165 and 173 still name `MetricSource`. (The web now has a type of that name too, `MetricSource` in `web/src/shared/board/metric.ts`; it is a module's published numbers and has nothing to do with this seam.)

Round 12 renamed excuses: the kernel's input is `Skip`, a finished window every day of which is skipped has its own outcome, `Skipped`, and two small exported helpers say what one skip covers and what time away means for a goal (P2.2). P2.1 is untouched by either change.

Everything named below is **new** unless it is marked "on main". Verified on the working tree (`2a4d11b`): `internal/dates` (`Date`, `New`, `In`, `AddDays`, `AddMonths`, `Weekday`, `Monday`, `MonthStart`, `MonthEnd`, `DaysInMonth`, `Compare`, `Before`, `After`, `Sub`, `Between`), `internal/home/home.go` (`Sources`, `Deps`), `internal/home/todos.go` (`liveSources`), `internal/home/integrations.go` (`Integrator`, `Integration`), `internal/home/local.go` (`LocalNow`), `internal/modules/modules.go` (`connect`, `Of`), `internal/modules/modules_test.go` (`TestNewConnectsWhatTheServicesOffer`, `TestAServiceBringsWhatItImplements`, the fake service `pets`), `internal/example/example.go` and `example_test.go`, `internal/goals/service.go` and `internal/year/service.go` (stubs). No `imports_test.go` exists anywhere on main; the pattern is new in this phase.

## 1. Goal of the phase

Pure Go plus one web helper. When the phase ends:

| Exists | Where | Used by |
|---|---|---|
| A value in whole thousandths, and its web twin | `internal/quantity`, `web/src/lib/quantity.ts` | The kernel, the seam's readings, every later phase |
| The scoring kernel: definition and dated rows in, facts out | `internal/goals/score` | Phase 3's read API |
| An open type registry with five built-in types | `internal/goals/types` | Phase 3 (built-ins), phase 7 (offered types) |
| The Go declarations a module implements to offer goals | `internal/home/goaloffers.go`, `internal/home/offertest`, one branch in `modules.connect` | Phase 7 (Goals reads offers), phase 8 (Money) |
| One fake offer that holds the read contract | `internal/example` | Phase 7's acceptance test |

The phase adds no migration, no route and no wire type. `internal/goals/service.go` and `internal/year` are not touched. `api/openapi.json`, `web/src/lib/wire.ts`, `web/src/lib/routes.ts`, `docs/catalogue.json` and `internal/store/migrations/migrations.lock` do not change.

**Money's own server half (P8.1 to P8.3) may begin once P2.6 has merged.** A plug-in imports `internal/home` and never `internal/goals`.

### 1.1 Where this phase departs from the earlier kernel design

The kernel was designed in detail before the owner's eleventh round. These eight points override that design. Each is already the rule in 03 and 04; they are listed so a builder who has seen older material builds the right thing.

| # | Round 11 rule | Effect on the code |
|---|---|---|
| 1 | Catch-up is an input on `Definition`, **off by default**, honored only for a total to reach that is counted as a sum (an amount). Never for a session count (counting `days`), a habit on fixed days, a cap, steps, or a goal that adds up. | `Definition.CatchUp` zero value is off. The kernel checks every condition itself (P2.3). `Type.CatchUp` says only that the switch may be shown. |
| 2 | A habit on fixed weekdays has **no make-up day**. A tick on a day that is not scheduled counts for nothing; a scheduled day that ended without its tick is missed. | The fixed-day item rule in P2.2. The old case where a Thursday tick clears a missed Monday is replaced by one that proves it does not. |
| 3 | An open-ended goal has no on-track word and shows its streak. | `FamilyNone` keeps health `none`; an activity streak is filled for it (`activity.go`, P2.3). |
| 4 | Five built-in types: `count`, `habit`, `measure`, `checklist`, `countdown`. `routine`, `running`, `lifting` and `savings` are not built. | P2.4. No type has an `Ask` hook; an open-ended level has no ask. |
| 5 | The registry is a value, `types.Registry` (`NewRegistry(extra...)`, `All`, `Get`, `For`), not package functions over a fixed list. | P2.4. |
| 6 | A type key matches `^[a-z][a-z0-9_]{1,30}(\.[a-z][a-z0-9_]{1,30})?$`. A built-in key has no dot. | P2.4, and `home.ValidGoalOffer` (P2.5) for the dotted form. |
| 7 | `Type` has no `Sources`, `ExclusiveFeed`, `TickUnit`, `SkipTodo`, `Params` or `Ask`. It gains `Module`, `Hand` and `CatchUp`. | P2.4. |
| 8 | An unknown key falls back to the shape's generic type. The thresholds `PushAfter` and `BehindAfter` stay inputs with defaults 2 and 3. | `Registry.For` (P2.4); `Definition.Slide` (P2.2, read in P2.3). |

## 2. Depends on

| On | What |
|---|---|
| Phases | Nothing. Runs in tandem with phase 1 and shares no file with it. |
| [../architecture/03-scoring.md](../architecture/03-scoring.md) | The rule book. Authoritative wherever this document and it differ; a step that finds a difference follows 03 and corrects this file (README section 6.6). |
| [../architecture/04-plugin-seam.md](../architecture/04-plugin-seam.md) | Sections 3, 3.1, 3.2, 5, 10.1, 10.2: the offer, the read contract, the registry, the contract test, the fake offer. |
| [../architecture/08-shared-platform.md](../architecture/08-shared-platform.md) | Parts S1 and S2. |
| [../architecture/02-model.md](../architecture/02-model.md) | The stored words (shape, frame, period, rhythm, counting, unit kind) the kernel's string types must equal. |
| Repo docs | `CLAUDE.md`, `docs/building-a-module.md`, `docs/api.md` section 7, `docs/modules.md`, `docs/testing.md`. |

## 3. Lanes

```
                +--> P2.2 kernel I --+--> P2.3 kernel II -------+
                |                    |                          |
P2.1 quantity --+                    +--> P2.4 type registry ---+--> P2.7 exit
                |                                               |
                +--> P2.5 seam declarations --> P2.6 fake offer +
```

| Lane | Steps | Files |
|---|---|---|
| kernel | P2.2, then P2.3 and P2.4 in tandem | `internal/goals/score`, `internal/goals/types` |
| seam | P2.5, then P2.6 | `internal/home`, `internal/modules`, `internal/example`, three repo docs |

The two lanes share no file and run in tandem after P2.1. P2.3 and P2.4 share no file: P2.3 stays inside `score`, P2.4 inside `types`.

## 4. The steps

House rules that trip every step here (`CLAUDE.md`):

- Every package has a doc comment and every exported identifier has one.
- Errors are lower case, prefixed with the package, and wrap with `%w`: `fmt.Errorf("score: unwind revisions: %w", err)`.
- Every test and every subtest starts with `t.Parallel()`. No test in `quantity`, `score` or `types` reads the clock, sets an environment variable or opens a database.
- Imports are grouped stdlib, third party, this module (goimports).
- `exhaustive` is on (`.golangci.yml`, `default-signifies-exhaustive`): a switch over `Shape`, `Rhythm`, `Health` and the other string enums names every case or has a `default` that says why. No linter is switched off; a `//nolint` names its linter and its reason on that line.
- No real name and no real amount. Tests use Alex, Jo, Fi and Wren, and made-up numbers.

---

### P2.1 `internal/quantity` and `web/src/lib/quantity.ts` (shared, S1)

| Field | |
|---|---|
| Inputs | 03 section 2.2; 08 part S1 |
| Depends on | Nothing |
| Runs with | Nothing in this phase (everything waits for it); all of phase 1 |
| Owns | `internal/quantity/` (`quantity.go`, `quantity_test.go`, `imports_test.go`, `testdata/cases.json`); `web/src/lib/quantity.ts`, `web/src/lib/quantity.test.ts` |
| May append to | Nothing |
| Must not touch | `internal/money` (its `*_milli` columns stay plain `int64` until a later phase chooses otherwise); any other file in `web/src/lib` |

**Builds (Go).**

```go
// Package quantity is one value in whole thousandths: a count, a distance, a
// weight or an amount. Nothing is ever rounded by being stored and no float
// is ever compared. It imports nothing of this module.
package quantity

type Quantity int64            // one tick is 1000; 3.2 miles is 3200
const Scale = 1000
func Whole(n int64) Quantity
func Parse(s string) (Quantity, error)
func (q Quantity) Format(decimals int) string
func (q Quantity) FloorTo(step Quantity) Quantity
func (q Quantity) CeilTo(step Quantity) Quantity
func MulDiv(q Quantity, num, den int64) Quantity
func CmpProducts(a, b, c, d int64) int
func (q Quantity) LogValue() slog.Value
func (q Quantity) Reveal() int64
```

| Identifier | Behavior |
|---|---|
| `Parse` | Reads an optional leading `-`, digits, and at most three decimal places (`"3.2"`, `"82.5"`, `"-4"`, `"7"`). Refuses anything else: a fourth decimal place, an exponent, a currency sign, a thousands separator, a `+`, any space, the empty string, a value outside `int64` thousandths. The error never repeats the input: `quantity: more than three decimal places`, `quantity: not a number`. Export the two as sentinel errors (`ErrTooPrecise`, `ErrNotANumber`) so a handler can word them. |
| `Format` | Exactly `decimals` places, 0 to 3 (a value outside that range is clamped). Rounds half away from zero. No unit, no separator. `82500, 1 -> "82.5"`; `3200, 0 -> "3"`; `2500, 0 -> "3"`; `-2500, 0 -> "-3"`. A value that rounds to nothing has no minus: `-400, 0 -> "0"`. |
| `FloorTo`, `CeilTo` | The largest multiple of `step` not above `q`, and the smallest not below it. A step of zero or less is one thousandth. |
| `MulDiv` | `q*num/den` rounded toward zero, through `math/big`. An answer too large for an `int64` saturates at the largest or smallest there is. `den` must not be zero; a zero `den` panics with `quantity: division by zero`, and no caller in the kernel may pass one. |
| `CmpProducts` | Compares `a*b` with `c*d` through `math/big`: -1, 0 or 1. |
| `LogValue` | `slog.StringValue("[amount]")`, as `outside.Secret` does on main (`internal/outside/outside.go`). |
| `Reveal` | The value as plain thousandths (`Quantity(3200).Reveal()` is `3200`). It is the one way a `Quantity` becomes a number for the wire. This package only defines it; who may call it is held later: phase 3's `TestOnlyPresentReveals` allows `internal/goals/present.go` and nothing else ([phase-03-schema-and-read-api.md](phase-03-schema-and-read-api.md), part G). No step of this phase calls it outside `quantity_test.go`. The kernel does its arithmetic on `Quantity` itself and through `MulDiv` and `CmpProducts`. Because the type is a named `int64`, the compiler does not stop an `int64(q)` conversion; code that builds a wire value uses `Reveal`, never the conversion, so that the phase 3 test sees every place a value leaves. |
| No `String` method | Deliberate. Do not add one. |

Allowed imports, held by `imports_test.go`: `errors`, `fmt`, `log/slog`, `math/big`, `strconv`, `strings`. Nothing of this module.

`imports_test.go` is the pattern the two kernel packages copy: it parses every non-test `.go` file of its own directory with `go/parser` (`parser.ImportsOnly`) and fails on an import path outside an allow-list declared in the test.

**Builds (web).** `web/src/lib/quantity.ts`:

```ts
/** Thousandths as text with exactly `decimals` places (0 to 3), half away from zero. */
export function formatQuantity(milli: number, decimals: number): string;
/** Typed text as thousandths, or undefined when it is not a number with at most `decimals` places. */
export function parseQuantity(text: string, decimals: number): number | undefined;
```

Both work in integers: no `toFixed`, no division of a float. `parseQuantity` trims nothing and refuses what `Parse` refuses, and additionally refuses more places than `decimals`. Its range is the safe integers (`Number.isSafeInteger`), not `int64`, and it never returns a negative zero. The helper adds no unit and no currency sign; a module never divides by 1000 by hand after this step.

**The shared table.** `internal/quantity/testdata/cases.json` holds `format` rows (`milli`, `decimals`, `text`) and `parse` rows (`text`, `milli` or `refused: true`). The Go test and the web test both read it, so the two sides cannot drift. How the web test loads a file outside `web/` (a relative JSON import or `node:fs`) is the builder's choice; `tsconfig` on main does not set `resolveJsonModule`, and this was not tried.

**Tests.**

| Test | Proves |
|---|---|
| `TestParseAndFormat` (`quantity_parse_and_format`) | Every row of `cases.json`. Among them: `"3.2"` is 3200 and formats to `"3.2"` at one place; one tick is 1000; `"82.5"` is 82500; `"1.2345"`, `"1e3"`, `" 1"`, `"1 "`, `"1,000"` and a string with a currency sign are refused; half rounds away from zero both sides of zero. |
| `TestSteps` (`quantity_steps`) | 7142 floored to 100 is 7100; 1090 raised to 1000 is 2000; 111111 raised to 1000 is 112000; a step of 0 is one thousandth. |
| `TestMulDivDoesNotOverflow` (`quantity_muldiv_does_not_overflow`) | 1,000,000,000,000,000 x 1,000,000 / 3 is exact; `CmpProducts` agrees with `math/big` on a table of signs and sizes, including operands near `math.MaxInt64`. |
| `TestAQuantityDoesNotPrintInALog` (`quantity_does_not_print`) | A `slog` record with a `Quantity` attribute, written through a JSON handler into a buffer, holds `[amount]` and not the digits. A parse error's text does not contain its input. |
| `TestRevealIsThePlainThousandths` | `Parse("3.2")` reveals 3200, `Whole(7)` reveals 7000, a negative and zero reveal themselves; `Quantity(n).Reveal() == n` over the `milli` column of `cases.json`. A plain test of P2.1, not one of the named cases of section 4.A, so the count of 140 stands. |
| `TestImports` | The allow-list above. |
| `quantity.test.ts` | Every row of `cases.json` through `formatQuantity` and `parseQuantity`; a text with more places than `decimals` is refused. |

**Done.**

- The package and the web helper exist with the surface above and nothing else exported.
- `Reveal` is the only way out: the package exports no other function or method that returns a `Quantity`'s value as a bare number, and `Format` is the only one that returns it as text. Phase 3 builds `present.go` against this method.
- `go vet` accepts the `Format(decimals int) string` method (it is not a `fmt.Formatter`; `time.Time.Format` is the precedent).
- No file outside the "owns" list changed.
- `make check` is green.

---

### P2.2 Kernel I: the inputs, the calendar, terms and rule 1

| Field | |
|---|---|
| Inputs | 03 sections 1 to 6, 8, 11, 13; this document's section 4.A (the case list) |
| Depends on | P2.1 |
| Runs with | P2.5, P2.6 |
| Owns | `internal/goals/score/`: `doc.go`, `definition.go`, `family.go`, `calendar.go`, `terms.go`, `facts.go`, `score.go`, `addsup.go`, `each.go`, `total.go`, `level.go`, `steps.go`, `pending.go`, and the tests `score_test.go`, `addsup_test.go`, `each_test.go`, `level_test.go`, `steps_test.go`, `terms_test.go`, `calendar_test.go`, `imports_test.go` |
| May append to | Nothing |
| Must not touch | `internal/goals/service.go`, `internal/year`, `internal/dates` (see the `time` rule below), `internal/home` |

`each.go` is not in 03's file list; it holds section 6.6 and section 8 of 03 so that `addsup.go` stays the weighted rule. Add it to 03 section 2 in this step.

**Imports**, held by `imports_test.go`: `cmp`, `errors`, `fmt`, `slices`, `internal/dates`, `internal/quantity`. Refused by name: `time`, `context`, `os`, `net/http`, the database driver, `internal/clock`, `internal/store`, `internal/home`, `internal/kit`, `internal/wire`, `internal/goals`, `internal/goals/types`. A `dates.Date` carries its month as a `time.Month`; no non-test file here needs to name that type. If one seems to, the fix is a helper in `internal/dates` in its own small change, reported to the orchestrator, never a wider allow-list. Test files may import `time` for month constants and zones.

**Builds: `definition.go`.** The string types and their values are exactly the words the schema stores ([02-model.md](../architecture/02-model.md)), so the service converts by a cast and a `Valid()` check. Each type has `func (x T) Valid() bool`.

| Type | Values |
|---|---|
| `Shape` | `ShapeTotal "total"`, `ShapeLevel "level"`, `ShapeSteps "steps"`, `ShapeDate "date"` |
| `Direction` | `AtLeast "at_least"`, `AtMost "at_most"` |
| `Aggregate` | `Latest "latest"`, `Best "best"` |
| `Frame` | `FrameByDate "by_date"`, `FrameYear "year"`, `FrameRepeating "repeating"`, `FrameOpen "open"` |
| `Period` | `PeriodNone ""`, `PeriodDay "day"`, `PeriodWeek "week"`, `PeriodMonth "month"`, `PeriodYear "year"` |
| `Rhythm` | `RhythmEach "each"`, `RhythmDay "day"`, `RhythmWeek "week"`, `RhythmMonth "month"`, `RhythmQuarter "quarter"`, `RhythmYear "year"`, `RhythmWhole "whole"` |
| `Counting` | `CountSum "sum"`, `CountDays "days"` |
| `Weekdays uint8` | Bit mask of ISO weekdays, Monday 1, Tuesday 2, Wednesday 4 ... Sunday 64; zero is any day. `Has(isoWeekday int) bool`, `Count() int`. |
| `Field` | `FieldTarget "target_milli"`, `FieldStart "start_milli"`, `FieldFloor "floor_milli"`, `FieldDueOn "due_on"`, `FieldStartOn "start_on"`, `FieldFrame "frame"`, `FieldPeriod "period"`, `FieldWeekdays "weekdays"`, `FieldRhythm "rhythm"`, `FieldCatchUp "is_catch_up"` |

`type_key`, `tracking` and `container_id` revisions are history and are not handed to the kernel.

```go
// Definition is what a goal is, as it stands today: the typed columns of the
// goals row that scoring reads, and nothing formatting needs.
type Definition struct {
	Shape     Shape
	Direction Direction // total only
	Aggregate Aggregate // level only
	Counting  Counting  // total only; copied from the goal's type by the service
	Frame     Frame
	Period    Period   // repeating only
	Weekdays  Weekdays // a habit on fixed days: period week, rhythm each
	Rhythm    Rhythm
	StartOn   dates.Date
	DueOn     dates.Date // required by a date and for a year; optional when repeating; zero when open
	Step      quantity.Quantity // the unit's step; zero is treated as one thousandth
	WeekBound bool              // a list of steps that belong to weeks
	ScoreUntil dates.Date       // closed or paused on this day; zero while live
	StreakFrom dates.Date       // the day the family started the streak again; zero when never
	Slide     Slide             // rule 2's thresholds; the zero value is the defaults
	CatchUp   bool              // the goal's own switch; false unless a parent turned it on
}

// Slide is the two thresholds of rule 2.
type Slide struct {
	PushAfter   int // misses in a row that read "push"; zero means 2
	BehindAfter int // misses in a row that read "behind"; zero means 3
}

// Track is one scored number in a goal: the shared one, or one person's.
type Track struct {
	HasTarget    bool
	Target       quantity.Quantity
	Start        quantity.Quantity // level only
	HasFloor     bool
	Floor        quantity.Quantity // level only
	Before       []Mark            // the record of the goal this one repeats, oldest first
	BeforeLastOn dates.Date        // that goal's last entry
}

// Step is one row of a steps goal.
type Step struct {
	ID     int64
	Order  int
	WeekOf dates.Date // a Monday, for a week-bound plan; zero otherwise
	DueOn  dates.Date // zero when it has none
	IsGate bool       // only a parent ticks it; left out of what comes due
}

// Entry is one dated fact on a track. Voided entries are not handed in.
type Entry struct {
	On     dates.Date
	Value  quantity.Quantity // an amount, a reading, or 1000 for a tick or a step
	StepID int64             // steps only
}

// Skip is a run of days that are not time for this track, both ends included.
// The service hands in one for each stored row that applies to the track: a
// parent's skip of one window (its days as stored), time away (widened with
// Away), and a gap a module could not answer for (its days as stored).
type Skip struct{ From, To dates.Date }

// Revision is one dated edit: from EffectiveOn the field holds the new value,
// and before it the old one.
type Revision struct {
	EffectiveOn dates.Date
	Field       Field
	OldText     string            // frame, period, rhythm
	OldMilli    quantity.Quantity // target, start, floor
	OldIsEmpty  bool              // the target or floor was not set before
	OldDate     dates.Date        // due_on, start_on
	OldWeekdays Weekdays
	OldBool     bool              // catch_up
}

func Validate(d Definition, t Track) error
```

`Entry` has no origin field and must never gain one: where an entry came from is not an input ([04](../architecture/04-plugin-seam.md), section 9, line 12).

`Validate` refuses, with the first failure as its error: an unknown word in any string field; a repeating goal with no period, or a period on any other frame; a rhythm longer than the period (`score: rhythm "year" is longer than period "month"`); `RhythmWhole` with a period; `Weekdays` set on anything but a repeating week with `RhythmEach`; a date goal with a target; a by-date or year goal with no `DueOn`; `DueOn` before `StartOn`. It does not refuse a `Slide`: one that is not `1 <= PushAfter < BehindAfter <= 12` scores with the defaults (P2.3). It does not refuse `CatchUp` on a goal that cannot be caught up: the kernel ignores the flag there (P2.3).

**Builds: `calendar.go`** (all unexported).

```go
type unit struct{ From, To dates.Date }
func unitOf(r Rhythm, d dates.Date) unit       // the day; Monday to Sunday; the calendar month;
                                               // the quarter from January, April, July or October; the calendar year
func (u unit) days() int                       // both ends included
type slice struct {
	From, To dates.Date
	Weight   int64 // 1_000_000 for a whole unit with no skipped day
}
func slices(r Rhythm, from, to dates.Date, skips []Skip) []slice // oldest first
func skippedDays(from, to dates.Date, skips []Skip) int          // each day once, however many skips cover it
```

Two exported functions in the same file, both pure, are what the service asks when a parent skips a window or somebody is away ([03](../architecture/03-scoring.md), section 13). `Score` and `Within` never call them: they are handed plain runs of days.

```go
// WindowOf is the window of d that holds day: what "Skip this week" covers.
// For a repeating goal it is the calendar unit of its period; for a
// week-bound list of steps, the week; for any other goal, the calendar unit
// of its rhythm. It is not clipped to the goal's life. ok is false for a goal
// with no window to skip: a date, or a rhythm of each or whole on a goal that
// does not repeat.
func WindowOf(d Definition, day dates.Date) (from, to dates.Date, ok bool)

// Away is what a run of days somebody is away means for d. Where d is paced
// or judged by the day or the week, the run is widened to the whole of every
// week it touches (Monday of the first to Sunday of the last), so a week
// somebody was partly away for is skipped whole. Where the unit is a month or
// longer, or there is none, the days themselves are returned and the kernel's
// part-window rule applies: no share is spread over them and a target to
// reach is cut down.
func Away(d Definition, from, to dates.Date) Skip
```

"Paced or judged by the day or the week" is: `Period` is `day` or `week`; or `WeekBound`; or `Rhythm` is `day` or `week`; or the goal is a habit on fixed days (a repeating week with `RhythmEach`). `Away` reads the definition it is handed and no revision: the service hands it the goal as it stands on the day asked about. That a week or a rhythm changed by a revision is widened by today's rule is accepted and written as a risk (section 7).

`Weight = (days of the clipped slice - skipped days in it) * 1_000_000 / days of the whole unit`, rounded down. `RhythmWhole` is one slice, the window, weighing `1_000_000 * (days - skipped) / days`. `RhythmEach` uses no weights. A week is Monday to Sunday (`dates.Date.Monday()`); the kernel takes no week start. "Has come due" is one comparison everywhere: a slice whose last day is `e` has come due as of `asOf` exactly when `e.Before(asOf)`.

**Builds: `terms.go`.**

```go
type term struct {
	From dates.Date
	Def  Definition
	Trk  Track
}
// unwind returns the terms of a goal's life, oldest first. It starts from
// today's values and undoes each revision, newest first. Revisions that take
// effect on the same day make one term.
func unwind(d Definition, t Track, revisions []Revision) []term
```

| Grouping | Definition | Used by |
|---|---|---|
| Stretch | A maximal run of terms with the same `Frame` and `Period`. | `Score` scores the stretch that contains the day asked about as if the goal had started on the stretch's first day. Record, run of misses and streak never read across it. |
| Segment | Inside one rule 1 window, a maximal run of terms with the same `Target`, `Start`, `Rhythm` and `DueOn`. | Rule 1 spreads what has not yet come due again from a segment's first day. |
| Term in force | The term that holds on a given day. | Rule 2 judges a window by the term in force on its last day (P2.3). |

A revision that takes effect after the day asked about is a later term and is never looked at.

**Builds: `family.go`.** `Family` (`FamilyNone "none"`, `FamilyAddsUp "adds_up"`, `FamilyStandsAlone "stands_alone"`) and `FamilyOf(d Definition, t Track, steps []Step) Family`, first match wins, exactly the seven rows of 03 section 5. A habit on fixed days (repeating week, rhythm `each`) lands on row 7: it adds up inside its week.

**Builds: `facts.go`.** `Health` (`OnTrack "on_track"`, `Push "push"`, `Behind "behind"`, `Over "over"`, `NoHealth "none"`), `Reason` (`ReasonNone ""`, `ReasonNotStarted "not_started"`, `ReasonDone "done"`, `ReasonReached "reached"`, `ReasonOverdue "overdue"`, `ReasonBelowFloor "below_floor"`, `ReasonWrongWay "wrong_way"`, `ReasonCapPassed "cap_passed"`, `ReasonMissedRun "missed_run"`), `Outcome` (`Hit "hit"`, `Missed "missed"`, `CaughtUp "caught_up"`, `LeftOut "left_out"`, `Skipped "skipped"`), and:

`Skipped` is a finished window every day of which is covered by a skip. `LeftOut` is a window that was cut down (by the goal's start, its end or a change), had no item, or whose target came to zero. The streak, the run of misses and catch-up treat the two alike; they are two words so the record can draw a skipped window with its own mark (round 12). A window that is both cut down and wholly skipped is `Skipped`.

```go
type Mark struct {
	From, To dates.Date
	Outcome  Outcome
}
type Running struct {
	From, To dates.Date
	Done     quantity.Quantity
	Of       quantity.Quantity // this rhythm's ask in full; the allowance for a cap
	Left     quantity.Quantity // a cap only
	Met      bool
}
type Ask struct {
	Amount quantity.Quantity
	By     dates.Date
	StepID int64 // steps only
}
type Streak struct{ Count, Best int }
type CatchUp struct {
	Short quantity.Quantity
	Need  quantity.Quantity
	By    dates.Date
}
type Facts struct {
	Family        Family
	Health        Health
	Reason        Reason
	HasTarget     bool
	Done          quantity.Quantity // in the window: the sum, the distance covered, steps done
	Of            quantity.Quantity // the window's target, or the distance for a level
	PerMille      int               // Done over Of, 0 to 1000
	Current       quantity.Quantity // level only
	HasDue        bool              // adds up only
	Due           quantity.Quantity
	DuePerMille   int
	Share         quantity.Quantity
	ShortPerMille int
	Running       *Running
	Ask           *Ask
	Streak        Streak
	Record        []Mark // newest twelve, oldest first
	MissedLast    bool
	CatchUp       *CatchUp
	LastOn        dates.Date // the newest entry on or before the day; else Track.BeforeLastOn
	ReachedTarget bool
	HasEnd        bool
	DaysLeft      int // DueOn minus the day asked about; negative when past
}
func DaysLeft(dueOn, asOf dates.Date) int
```

**Builds: `score.go`, the one way in.**

```go
func Score(d Definition, t Track, steps []Step, entries []Entry,
	revisions []Revision, skips []Skip, asOf dates.Date) Facts
```

1. `Score` never fails. A definition `Validate` would refuse scores as `FamilyNone`.
2. It copies and sorts `entries` by `On`; the order handed in never matters. It mutates none of its arguments.
3. `asOfEff` is `asOf`, or `d.ScoreUntil` when that is set and earlier. Every rule uses `asOfEff`.
4. It unwinds the revisions, finds the stretch that holds `asOfEff`, and dispatches on `FamilyOf` to one of three unexported functions with one shared argument struct (the builder names it; called `in` below):

| Family | Function | File | Built in |
|---|---|---|---|
| `FamilyAddsUp` | `addsUp(in) Facts` | `addsup.go`, `each.go` | P2.2 |
| `FamilyStandsAlone` | `standsAlone(in) Facts` | `pending.go`, then `standsalone.go` | P2.3 |
| `FamilyNone` | `noStatus(in) Facts`, which calls `activity(in, *Facts)` | `score.go`; `pending.go`, then `activity.go` | P2.3 fills `activity` |

5. After `addsUp` for a paced repeating goal or a habit on fixed days, `Score` calls `periodMarks(in, *Facts)`, which fills `Record`, `Streak` and `MissedLast` from the finished periods.

6. `score.go` also holds `ShareOf`, which P2.4 calls (its declaration is in P2.4's section): one whole rhythm's worth of a target spread over a window, from the same `slices` rule 1 uses.

**The hook.** `pending.go` holds exactly three stubs and nothing else: `standsAlone` (returns `Facts{Family: FamilyStandsAlone, Health: NoHealth}` plus `Done`, `LastOn`), `periodMarks` (does nothing) and `activity` (does nothing). P2.3 deletes `pending.go` and defines the three in its own files. `score.go` is therefore not edited by P2.3.

**Builds: what "done" is** (`total.go`, `level.go`, `steps.go`): the table in 03 section 5.1. Two details 03 leaves to the code:

- Level, `Latest`: the entry with the greatest `On`; of two on one day, the last handed in. `Best`: the reading furthest toward the target, so overshoot counts (as built; owner to confirm, [10-decisions.md](../architecture/10-decisions.md) section 6, question 38).
- Level, `done`: `current - Start` when the target is above the start and `Start - current` when below, clamped to `0..distance`.

**Builds: rule 1 (`addsup.go`).** The window `S..E` and its amount `A` are 03 section 6.1; a clipped repeating period's `A` is cut down per 03 section 4.1. With edits, take the terms that overlap `S..E`; each run with the same `Target`, `Start`, `Rhythm` and `DueOn` is a segment `a..b`. Walk them oldest first, carrying `dueSoFar` (zero at `S`):

1. `R = A(of this segment) - dueSoFar`, floored at zero.
2. `sl = slices(Rhythm, a, E, skips)`: this segment's rhythm laid over the rest of the window, not just the segment. `W` is the sum of the weights.
3. A slice belongs to the segment when its `From` is on or before `b`; the last one that does is clipped to end on `b` and its weight scaled by its days. Each comes due at its own end, for `R * Weight / W`.
4. `dueSoFar` grows by `MulDiv(R, sum of those weights, W)`, and the next segment begins.

For the segment that holds `asOfEff`, with `Wd` the weights of its slices whose `To` is before `asOfEff` and `doneSeg = done(S..asOfEff) - dueSoFar at the segment's start`:

| Fact | Formula |
|---|---|
| `Due` | `dueSoFar + MulDiv(R, Wd, W)`; `A` when `asOfEff` is after `E` |
| `Share` | `MulDiv(R, 1_000_000, W)`; `R` for `RhythmWhole` |
| Needs a push | `Wd >= 1_000_000` and `CmpProducts(doneSeg, W, R, Wd - 1_000_000) <= 0` |
| Behind | `Wd >= 2_000_000` and `CmpProducts(doneSeg, W, R, Wd - 2_000_000) <= 0` |
| `ShortPerMille` | `max(0, (R*Wd - doneSeg*W) * 1000 / (R * 1_000_000))`, rounded down, through `math/big`-safe helpers; zero when `R` is zero |
| `DuePerMille` | `Due * 1000 / A` |
| `PerMille` | `done * 1000 / A`, capped at 1000 |
| `W == 0` | Nothing comes due; health `none` |

Health is 03 section 6.3 (a target to reach) and 6.4 (a cap), first match wins. For a paced repeating period row 4 of 6.3 cannot fire, and row 7 reads "no entry at all in the stretch", so the first day of a new year after an old one reads `on_track`, not "Not started". The running rhythm and the ask are 03 section 6.5, with two details:

- A target to reach: `Running.Of` is capped at `leftAtStart.CeilTo(Step)`. For a level, `Running.Done` is the distance covered since the day before `r.From`, floored at zero.
- A cap: `Running.Of = MulDiv(A, Wd + r.Weight, W) - done(S..day before r.From)`, floored at zero.

**Builds: each one (`each.go`).** 03 section 6.6, with `short = dueItems - doneItems` for the three cases without weekdays (`doneItems = done / Step` rounded down for a total; ticked steps for steps). `Ask` is the first item not yet covered: `Ask.StepID` for steps (the steps due within seven days, otherwise the first open step by `Order`), `Ask.Amount` the step or 1000, `Ask.By` the day it is due. `ReachedTarget` for steps needs every gate ticked.

**A habit on fixed days** (03 section 8) is the one case where an item is done only on its own day:

| Fact | Rule |
|---|---|
| Items | The scheduled days (`Weekdays.Has`) of the week clipped to the stretch and the goal's life, minus skipped days. `A` is 1000 times their number, whatever `Track.Target` holds. |
| An item is done | When an entry is dated on that day. A tick on a day that is not scheduled is not counted anywhere in the facts. |
| `dueItems` | Items whose day is before `asOfEff`. |
| `short` | The number of due items that are not done. It is not `dueItems - doneItems`: a tick on a later scheduled day must not offset an earlier missed one. |
| Health | `short >= 2` is `behind`; `short >= 1` is `push`; every item of the week done is `on_track` (`done`); no entry at all in the stretch is `none` (`not_started`); otherwise `on_track`. |
| `HasDue`, `Due`, `Share`, `ShortPerMille` | True; `1000 * dueItems`; 1000; `1000 * short`. |
| `Running` | The clipped week; `Of = A`; `Done` 1000 times the items done; `Met = Done >= Of`. |
| `Ask` | The first scheduled, unskipped day on or after `asOfEff` in the week with no tick: `Amount` 1000, `By` that day. Nil when none is left. |
| The week's mark | P2.3 (`periodMarks`): a hit when every item was done on its day. |

**Tests.** The named cases marked 2.2 in section 4.A, one table-driven test per group, each case a named subtest. Plus:

| Test | Proves |
|---|---|
| `TestEveryGoalFollowsOneRule` | Builds every valid combination of shape, frame, period, rhythm, weekdays and target; `FamilyOf` answers one of the three and `Facts.Family` equals it. |
| `TestScoreIsAPureFunction` | The same arguments scored twice give `reflect.DeepEqual` facts; the arguments are unchanged afterwards (entries not reordered in place); entries reversed give the same facts. |
| `TestValidate` | Each refusal above, by its sentence; `Score` on each refused definition returns `FamilyNone` and does not panic. |
| `TestCalendar` | `unitOf` for each rhythm across a month end, a leap February and 1 January; weights of a whole and a clipped slice; a skipped day counted once under two overlapping skips. |
| `TestWindowOf` | A weekly count on a Wednesday answers its Monday to Sunday; a monthly cap answers the calendar month; "100 by the end of March, 20 a month" answers the month; a week-bound list answers the week; a habit on fixed days answers the week; a date, and four trips this year with rhythm `whole`, answer `ok` false. |
| `TestAway` | Away Wednesday 2027-07-14 to Tuesday 2027-07-20: for ten miles a week, for a habit on fixed days and for a total by a date paced by the week it is Monday 07-12 to Sunday 07-25; for a monthly cap, for twelve a year paced by the month and for a rhythm of `whole` it is the seven days as given. A run inside one week is that week. |
| `TestUnwind` | Terms, stretches and segments for a goal with no revision, one, two on one day, and one after the day asked about. |
| `TestImports` | The allow-list, and each refused path by name. |

**Done.**

- Every case marked 2.2 in section 4.A is a named subtest and passes with the numbers written there.
- `pending.go` holds only the three stubs.
- `go test -cover ./internal/goals/score/` shows every line of `addsup.go` and `each.go` executed.
- No file outside the "owns" list changed.
- `make check` is green.

---

### P2.3 Kernel II: rule 2, streaks, catch-up, looking back, rolling up

| Field | |
|---|---|
| Inputs | 03 sections 7, 9, 10, 12, 13, 14; section 4.A |
| Depends on | P2.2 |
| Runs with | P2.4; P2.5 or P2.6 if still in flight |
| Owns | `internal/goals/score/`: `standsalone.go`, `catchup.go`, `activity.go`, `within.go`, `rollup.go`, and the tests `standsalone_test.go`, `catchup_test.go`, `activity_test.go`, `within_test.go`, `rollup_test.go`. It deletes `pending.go`. |
| May append to | P2.2's test files, to add expectations for `Record`, `Streak` and `MissedLast` to rows P2.2 wrote, and the rows marked 2.3 that belong to a P2.2 group |
| Must not touch | `score.go`, `addsup.go`, `each.go`, `definition.go`, `facts.go`, `calendar.go`, `terms.go` (a needed change there is reported, not made); `internal/goals/types` |

**Builds: rule 2 (`standsalone.go`).** Windows, a window's target, a finished window's outcome, the run of misses `M`, health, the running window, the ask, `MissedLast` and `Record` exactly as 03 section 7. Details 03 leaves to the code:

- A window is the calendar unit of `d.Period`, clipped: `from = max(unit.From, stretch's first day)`, `to = min(unit.To, DueOn if set, ScoreUntil if set)`.
- A window's target comes from the term in force on its `to` (on `asOfEff` for the running one).
- Week-bound steps: the windows are the weeks from the first step's `WeekOf` to the last. A week with no steps is `LeftOut`. A week is a hit when every step with that `WeekOf` (gates left out) has an entry with `On <= asOfEff`, whenever it was ticked.
- `Slide`: zero fields mean 2 and 3; an invalid `Slide` also scores with 2 and 3.
- `PerMille = Running.Done * 1000 / Running.Of`, capped. There is no `Due`; `Share` is `Running.Of`; `ShortPerMille` is zero.
- `Record` is the newest twelve marks of the stretch, oldest first.

**Builds: `periodMarks`** (in `standsalone.go`). For a paced repeating goal and a habit on fixed days, each finished period is a window for the record and the streak only: a hit or a miss as a whole against its own (cut-down) target, `LeftOut` when cut down, `Skipped` when wholly skipped. For a habit on fixed days the test is "every item done on its day" (P2.2's rule); a week with no item left because skips took every scheduled day is `Skipped`. `MissedLast` is worked out as in rule 2. It never sets `Health`.

**Builds: the streak** (03 section 10). Walk finished windows newest back: count `Hit` and `CaughtUp`, step over `LeftOut` and `Skipped`, stop at the first `Missed`, at a window that ends before `StreakFrom`, or at the stretch's first window. On reaching the goal's first window with `StreakFrom` unset, carry on into `Track.Before`, newest first, by the same rule. Add one when the running window is met. `Best` is the longest such run since `StreakFrom`. The run of misses never reads `Before`.

**Builds: catch-up (`catchup.go`).** One pass over the outcomes after they are worked out; it changes `Missed` to `CaughtUp` and nothing else. The pass runs only when **all** hold, checked here and not trusted to the caller:

| Condition | Checked as |
|---|---|
| The switch is on | `term.Def.CatchUp` for the term in force on the last day of `n`, the window that would do the catching up (on `asOfEff` when `n` is running). The switch is a dated revision, `FieldCatchUp`, so a parent who turns it on the Monday after a miss can still make that miss up. 03 section 9 does not say which day is read; add this sentence to it in this step. |
| An amount to reach | `Shape == ShapeTotal`, `Direction == AtLeast`, `Counting == CountSum` |
| No fixed days | `Weekdays == 0` |
| Stands alone | `FamilyOf` is `FamilyStandsAlone` (it is never called from `periodMarks` or `activity`) |

The rule is 03 section 9.2: one window back, `done(n) >= T(n) + s`, the next window's own target filled first, nothing banked, `n` may be the running window. `Facts.CatchUp` is set per 9.2 point 6, with `Need` rounded up to `Step`.

**Builds: the activity streak (`activity.go`).** 03 section 10.1. For a total or a level in `FamilyNone`: the window is the goal's period when it repeats with no target and the week otherwise; a finished window with an entry is a hit and without one a miss; wholly skipped is `Skipped`; a clipped first or last window is a hit with an entry and left out without; the running window counts once it holds an entry. `Streak` and `Record` are filled; `MissedLast` stays false; health stays `none`; catch-up never applies. Steps and date goals get nothing.

**Builds: looking back (`within.go`).**

```go
func Overlap(start, end, from, to dates.Date) (first, last dates.Date, ok bool)

type Stretch struct {
	From, To     dates.Date        // the stretch clipped to the range and the goal's life
	Family       Family
	Added        quantity.Quantity // total: the sum inside; level: distance covered inside; steps: done inside
	Marks        []Mark            // every window that ended inside From..To, oldest first
	Hits, Misses int               // CaughtUp counts as a hit
	StartsBefore bool
	RunsOn       bool
}
func Within(d Definition, t Track, steps []Step, entries []Entry,
	revisions []Revision, skips []Skip, from, to dates.Date) []Stretch
```

A window belongs to the range its last day falls in. `end` is zero for a goal still running.

**Builds: rolling up (`rollup.go`).**

```go
type Rollup struct {
	OnTrack, Push, Behind, Over, None int
	Worst Health // over, then behind, push, on_track; none when nothing inside has a status
}
func Count(facts []Facts) Rollup
```

**Tests.** The cases marked 2.3 in section 4.A. Plus:

| Test | Proves |
|---|---|
| `TestCatchUpOffMarksNothing` | Every case of every group, scored with `CatchUp` false, has no `CaughtUp` mark and a nil `Facts.CatchUp`. The zero `Definition` has the switch off. |
| `TestCatchUpNeverLowersAStatus` | Every case of groups A to L scored with `CatchUp` true and false: the health with it on is never worse (`over` and `behind` worst, then `push`, then `none`, then `on_track`), and the streak is never shorter. |
| `TestCatchUpOnlyForAmounts` | With `CatchUp` true, every case whose definition is not a stand-alone, at-least, sum-counted total with no weekdays gives facts `reflect.DeepEqual` to the same case with it false. |
| `TestEveryGoalFollowsOneRule` | Still passes now that `standsAlone` is real. |
| `TestASkippedWindowHasItsOwnMark` | For a weekly count, a habit on fixed days, a paced repeating goal and the activity streak: a finished window wholly covered by skips reads `Skipped`; one cut down reads `LeftOut`; one that is both reads `Skipped`; the streak and the run of misses step over each alike. |

**Done.**

- `pending.go` is gone and `git diff` on `score.go` is empty.
- Every case marked 2.3 passes; every case marked 2.2 still passes with its record expectations added.
- `go test -cover` shows every line of `standsalone.go`, `catchup.go` and `activity.go` executed.
- `make check` is green.

---

### P2.4 The type registry

| Field | |
|---|---|
| Inputs | 03 section 2.4 and 9.1; 04 section 5; [02-model.md](../architecture/02-model.md) for the unit kinds and for what changing a type keeps |
| Depends on | P2.2 (it imports `score`'s types and calls `score.ShareOf`) |
| Runs with | P2.3 |
| Owns | `internal/goals/types/`: `doc.go`, `type.go`, `registry.go`, `pace.go`, `change.go`, `describe.go`, `count.go`, `habit.go`, `measure.go`, `checklist.go`, `countdown.go`, and the tests `types_test.go`, `registry_test.go`, `pace_test.go`, `change_test.go`, `describe_test.go`, `imports_test.go` |
| May append to | Nothing. It needs one exported function from `score`, `ShareOf` (below), which P2.2 writes. If P2.2 merged without it, P2.4 reports and waits; it does not edit `score`. |
| Must not touch | `internal/home`, `internal/goals/service.go`, anything else in `score` |

**Imports**, held by `imports_test.go`: `errors`, `fmt`, `regexp`, `slices`, `internal/dates`, `internal/quantity`, `internal/goals/score`. Everything `score` must not import is refused here too, and so are `internal/goals` and `internal/home`. The conversion from a `home.GoalOffer` to a `Type` is phase 7's (`internal/goals/offered.go`), because of this rule.

**Builds: `type.go`.**

```go
// Type is one goal type: a shape plus what the form, the log control and the
// drawing need to know. A type never changes how a goal is scored.
type Type struct {
	Key   string      // stored in goals.type_key; never renamed once shipped
	Label string
	Blurb string      // one line for the picker
	Shape score.Shape

	Fixed         Fixed          // what the type pins; a nil field means the form asks
	Frames        []score.Frame  // time frames the form may offer
	Periods       []score.Period // offered when the frame repeats; empty means all four
	Weekdays      bool           // the form may ask for fixed weekdays
	SuggestRhythm score.Rhythm   // a hint only; no type fixes a rhythm

	Unit      Unit
	Counting  score.Counting // total only: sum or days
	Log       LogControl     // tick | amount | reading | step | none
	QuickAdds []quantity.Quantity
	Detail    []Param // optional fields kept in an entry's detail

	Drawings    []Drawing // allowed; the first is the default
	DefaultSize string    // a board size: "1x1", "2x1", "1x2", "2x2"
	Words       Words

	// The three an offered type fills. A built-in type leaves Module and Hand
	// empty; only count sets CatchUp.
	Module  string // the id of the module that offered it
	Hand    Hand   // "" (always by hand), HandNone, HandBeside
	CatchUp bool   // the goal's catch-up switch may be shown
}

type Fixed struct {
	Direction    *score.Direction
	Aggregate    *score.Aggregate
	StepsOrdered *bool
}
type Unit struct {
	Kind               UnitKind // none, count, distance, weight, duration, money, percent
	Label              string
	Decimals           int
	Step               quantity.Quantity
	IsLabelEditable    bool
	IsDecimalsEditable bool
	IsKindEditable     bool // measure: the parent picks the kind
}
func (u Unit) Format(q quantity.Quantity) string // q.Format(u.Decimals), a space, the label; no currency sign
type Param struct{ Key, Label, Kind string; Options []string; Default string }
type LogControl string // LogTick, LogAmount, LogReading, LogStep, LogNone
type Hand string       // HandNone "none", HandBeside "beside"
type Drawing string    // bar, ring, boxes, number, trend, days, periods, list, ladder, countdown
type Words struct{ Standing, Running, Share, Ask, Last Line }
type Line struct{ Amount, InWords, Short string } // with the amount; for a hidden amount; for a small tile
```

`UnitKind`'s values are exactly `goals.unit_kind`'s in [02-model.md](../architecture/02-model.md). A `Words` template is a string with placeholders from a fixed set: `{done}`, `{of}`, `{unit}`, `{rhythm}`, `{left}`, `{by}`, `{ago}`. In this phase they are data only; filling them is phase 3's. The copy must follow 03 section 15: nothing scolds.

Drawings each shape allows, and its generic type:

| Shape | Generic type | Drawings allowed |
|---|---|---|
| `total` | `count` | bar, ring, boxes, number, trend, days, periods |
| `level` | `measure` | bar, ring, number, trend |
| `steps` | `checklist` | list, ladder, boxes, bar |
| `date` | `countdown` | countdown |

**Builds: the five built-in types**, one file and one unexported `var` each.

| Key | Shape; pins | Frames; periods; weekdays | Unit: kind, label, decimals, step | Log; counting; quick adds | Suggests | Drawings (default first); size | `CatchUp` |
|---|---|---|---|---|---|---|---|
| `count` | total; at least | by date, year, repeating, open; all four; no | count; label editable; decimals 0 to 2, editable (0 by default); step editable (1000 by default) | amount; sum; 1000 | nothing | boxes, bar, ring, number, trend; `1x1` | true |
| `habit` | total; at least | repeating; all four; yes | count; "times"; 0; 1000 | tick; days; 1000 | nothing (`Pace` answers `each` when weekdays are picked) | days, periods, number; `2x1` | false |
| `measure` | level; aggregate asked | by date, year, open; none; no | kind and label editable; decimals 0 to 2, editable; 1000 | reading; n/a; none | nothing | number, trend, bar, ring; `1x1` | false |
| `checklist` | steps; unordered | by date, year, open; none; no | none; no label; 0; 1000 | step; n/a; none | each | list, boxes, bar; `1x2` | false |
| `countdown` | date | by date; none; no | none; no label; 0; 1000 | none; n/a; none | nothing | countdown; `1x1` | false |

**Builds: `registry.go`.**

```go
// Registry is every goal type the server knows: the built-in ones and the
// ones modules offered.
type Registry struct{ /* unexported */ }

// NewRegistry is the built-in types, then extra, in picker order. It fails
// when a key is malformed or listed twice, or a type is not well formed.
func NewRegistry(extra ...Type) (*Registry, error)
func (r *Registry) All() []Type                             // a copy
func (r *Registry) Get(key string) (Type, bool)
func (r *Registry) For(key string, shape score.Shape) Type  // its own, or the shape's generic type
func Generic(shape score.Shape) Type                        // count, measure, checklist, countdown
func WellFormed(t Type) error                               // the rules below, for one type
```

There is no package-level list a caller can read and no `init` that registers anything. `WellFormed` is what `NewRegistry` and `TestEveryTypeIsWellFormed` both call:

- The key matches `^[a-z][a-z0-9_]{1,30}(\.[a-z][a-z0-9_]{1,30})?$`. A built-in has no dot; an extra type has exactly one and `Module` equal to the part before it.
- The drawings are among those its shape allows, and there is at least one.
- The frames are ones its shape allows: a level never repeats; a date goal is only by a date.
- `Periods` and `Weekdays` are set only when it offers the repeating frame.
- `SuggestRhythm` is empty or one its frames can hold.
- `Counting` is set exactly when the shape is total; `Log` is `tick` exactly when counting is `days`.
- `Unit.Step` is positive; quick adds are positive; a money unit has zero or two decimals; `Unit.Kind` is `none` exactly for steps and date shapes.
- `CatchUp` is true only on a total with counting `sum` whose direction is not pinned to at most.
- `Hand` and `Module` are empty on a built-in.
- `Words` has every line in every form and no unknown placeholder.
- `CanBecome(t, t, d)` passes for a definition of the type's own.

**Builds: `pace.go`.**

```go
type Stated struct {
	Frame    score.Frame
	Period   score.Period
	Weekdays score.Weekdays
	StartOn  dates.Date
	DueOn    dates.Date
	Target   quantity.Quantity
	HasSteps bool
}
type PaceOption struct {
	Rhythm    score.Rhythm
	Share     quantity.Quantity // what comes due at the end of each whole rhythm; zero for "don't pace it" and each one
	IsUnpaced bool
}
type PaceOffer struct {
	Asks      bool // the goal is stated over more than a month, so the form puts the question
	Options   []PaceOption
	Suggested score.Rhythm
}
func Pace(t Type, s Stated) PaceOffer
```

`Pace`, first match wins:

1. Shape `date`: no rhythm; `Asks` false; no options.
2. `s.HasSteps` or shape `steps`: `each`; `Asks` false.
3. Frame `open`: `whole`; `Asks` false.
4. Repeating with `Weekdays` set: `each`; `Asks` false.
5. Repeating, period day, week or month: the period; `Asks` false. `t.SuggestRhythm`, when set and no longer than the period, replaces it.
6. Repeating, period year: `Asks` true. Options: week, month, quarter, and the year as "Don't pace it". `Suggested`: month when `Target / 12 >= Step`; else quarter when `Target / 4 >= Step`; else `each`, which is then added to the options.
7. By a date or a year, with `D` the days from `StartOn` to `DueOn`, both included. From length: `D <= 14` day; `D <= 42` week; `D <= 1096` month; longer, year. Then, while the suggestion's whole share is less than one step, take the next coarser: from the month to the quarter when `D > 183`, and otherwise, or from the quarter, to `each`. `Asks` is `D > 31`. Options when asked: week; month; quarter when `D > 183`; year when `D > 1096`; `each` when it is the suggestion; and `whole` as "Don't pace it".

An option's `Share` is worked out by the kernel's own slices so the form's sentence and the tile's share cannot differ. That is `score.ShareOf`, written by P2.2 in `score.go`:

```go
// ShareOf is one whole rhythm's worth of target spread over from..to in r:
// the Share Score would report on the window's first day with no skips.
func ShareOf(r Rhythm, from, to dates.Date, target quantity.Quantity) quantity.Quantity
```

**Builds: `change.go`.**

```go
// CanBecome reports whether a goal now of type from, with the definition d,
// may be changed to type to as an edit, keeping its entries. The error says
// why not, in a sentence a parent can read.
func CanBecome(from, to Type, d score.Definition) error
```

Allowed when all hold, and otherwise the change is a replacement: the same shape; the same unit kind; the same `Log` and `Counting`; `to.Frames` holds `d.Frame`, and for a repeating goal `to.Periods` holds `d.Period` and `to.Weekdays` is true when `d.Weekdays` is set; `to.Fixed` pins nothing that differs from `d`. Among the five built-in types nothing may become anything else. The rule exists for offered types: a goal of an offered total that counts a sum of a `count` unit may become `count` ("Keep logging by hand", 04 section 7), and back.

**Builds: `describe.go`.**

```go
// Description is a type as plain data: strings, whole numbers, yes or no,
// and lists of them. It holds no function and no kernel type.
type Description struct {
	Key, Label, Blurb   string
	Shape               string
	Direction           string   // "" when the form asks
	Aggregate           string   // "" when the form asks or it does not apply
	Counting            string
	Frames              []string
	Periods             []string
	AllowsWeekdays      bool
	SuggestedRhythm     string
	UnitKind            string
	UnitLabel           string
	IsUnitLabelEditable bool
	IsUnitKindEditable  bool
	Decimals            int
	IsDecimalsEditable  bool
	StepMilli           int64
	Log                 string
	QuickAddsMilli      []int64
	Detail              []ParamDescription
	Drawings            []string
	DefaultSize         string
	Module              string // "" for a built-in
	Hand                string
	IsCatchUpAllowed    bool
}
func Describe(t Type) Description
```

`Words` never leaves the server and is not in `Description`. The wire type the catalog endpoint serves is phase 3's ([07-backend-and-api.md](../architecture/07-backend-and-api.md), `list-goal-types`); `internal/wire` never imports `types`.

**Tests.** The cases marked 2.4 in section 4.A (group J). In `types` tests an offered type is a test-local `Type` literal with a dotted key (`example.waterings`: total, at least, counting days, tick, `HandBeside`, `Module: "example"`), because `types` cannot import `internal/home` or `internal/example`.

| Test | Proves |
|---|---|
| `TestEveryTypeIsWellFormed` | `WellFormed` for each of `All()` of a registry built with the test-local extra. Then, one mutation at a time, it is refused for: a `Fixed` that names a rhythm (see the next row), a key with an upper-case letter, a key with two dots, a key of one character, a built-in key with a dot, a dotted key whose first part is not `Module`, `CatchUp` on counting `days`, a drawing its shape does not allow. A dotted key that is well formed is accepted. |
| `TestNoTypeFixesARhythm` | `Fixed` has no field of type `score.Rhythm` or `*score.Rhythm` (by `reflect`), and a goal of every built-in type scores under every rhythm its frames can hold without `Validate` failing. |
| `TestRegistry` | `NewRegistry()` lists the five built-ins in picker order: count, habit, measure, checklist, countdown. `NewRegistry(extra)` lists them and then the extra. A duplicate key, among extras or against a built-in, is refused with the key in the error. `All` returns a copy: changing it does not change the registry. Two registries do not share state. |
| `TestAnUnknownKeyFallsBackToItsShape` | `For("swimming", total)` is `count`; `For("gone.offer", level)` is `measure`; `For("", steps)` is `checklist`; `For("x", date)` is `countdown`. |
| `TestScoreByType` | One goal of each built-in and of the extra, with one day and what it reads (section 4.A, `score_by_type`). |
| `TestCanBecome`, `TestPace`, `TestDescriptionIsPlainData` | Section 4.A, group J. |
| `TestImports` | The allow-list; `internal/home` and `internal/goals` refused by name. |

**Done.**

- `go doc ./internal/goals/types` shows no package-level `All`, `Get` or `For`, and no exported variable holding a list of types.
- No type key `"routine"`, `"running"`, `"lifting"` or `"savings"` exists: `git grep -nE '"(routine|running|lifting|savings)"' internal/goals/types` finds nothing.
- `git grep -n '"money"' internal/goals/types` finds only the unit kind constant.
- `make check` is green.

---

### P2.5 The seam's Go declarations (shared, S2)

| Field | |
|---|---|
| Inputs | 04 sections 2, 3, 3.1, 3.2, 10.1; 08 part S2; `internal/home/integrations.go` and `internal/home/todos.go` as the patterns |
| Depends on | P2.1 |
| Runs with | P2.2, P2.3, P2.4 |
| Owns | `internal/home/goaloffers.go`, `internal/home/goaloffers_test.go`, `internal/home/offertest/` (`offertest.go`, `offertest_test.go`); in this phase it is the only step that edits `internal/home/home.go`, `internal/modules/modules.go` and `internal/modules/modules_test.go` |
| May append to | `docs/api.md` (section 7), `docs/modules.md` (the two lines that name `MetricSource`) |
| Must not touch | `internal/goals` and everything under it; `home.GoalSource`, `home.GoalSlice` and `Sources.Goals` (the old sample contract leaves in P3.6, not here); `internal/kit`; any module's package |

**Builds: `internal/home/goaloffers.go`.** The types exactly as 04 section 3 declares them: `GoalOfferer`, `GoalOffer`, `GoalUnit`, `GoalField`, `GoalChoice`, `GoalPicked`, `GoalMatch`, `GoalAsk`, `GoalReading`, `GoalAnswer`, `GoalSourceState`. Copy the field lists and doc comments from 04; do not restate them from memory. `internal/home` imports `internal/quantity` for the first time here, and still imports nothing under `internal/goals`.

`internal/home` cannot import `score`, so the offer states its words as plain strings, with constants in `home` whose values equal the kernel's and the schema's:

| Constants | Values |
|---|---|
| `GoalShapeTotal`, `GoalShapeLevel` | `"total"`, `"level"` |
| `GoalAtLeast`, `GoalAtMost` | `"at_least"`, `"at_most"` |
| `GoalLatest`, `GoalBest` | `"latest"`, `"best"` |
| `GoalCountSum`, `GoalCountDays` | `"sum"`, `"days"` |
| `GoalFrameByDate`, `GoalFrameYear`, `GoalFrameRepeating`, `GoalFrameOpen` | `"by_date"`, `"year"`, `"repeating"`, `"open"` |
| `GoalPeriodDay`, `GoalPeriodWeek`, `GoalPeriodMonth`, `GoalPeriodYear` | `"day"`, `"week"`, `"month"`, `"year"` |
| `GoalRhythmEach` ... `GoalRhythmWhole` | the seven rhythm words |
| `GoalForHousehold`, `GoalForPeople` | `"household"`, `"people"` |
| `GoalHandNone`, `GoalHandBeside` | `"none"`, `"beside"` |
| `GoalAudienceParents` | `"parents"` |
| `GoalFieldOne`, `GoalFieldMany`, `GoalFieldSwitch` | `"one"`, `"many"`, `"switch"` |
| `GoalSourceOK`, `GoalSourcePartial`, `GoalSourceMissing` | `"ok"`, `"partial"`, `"missing"` |
| `GoalRefMax`, `GoalAskMaxDays`, `GoalAnswerMax` | 120, 400, 5000 |

That the shape, direction, aggregate, counting, frame, period and rhythm words equal `score`'s is held by a test the exit step adds (P2.7), because this step must not wait for `score`.

Functions:

```go
// ValidGoalOffer reports the first thing wrong with one offer's form.
func ValidGoalOffer(o GoalOffer) error

// ValidGoalOffers checks a whole list: each offer, that no key is listed
// twice, that each key's first part is its Module, and that an Integration
// it names is one the same module declared.
func ValidGoalOffers(offers []GoalOffer, integrations []Integration) error

// LiveGoalOffers is the offers whose module is switched on.
func LiveGoalOffers(ctx context.Context, d Deps) ([]GoalOffer, error)
```

- `ValidGoalOffer` holds the list in 04 section 3.1 that one offer can answer by itself, and its three further checks: every word in `Frames`, `Periods` and `Rhythms` is a known one; `Unit.Kind` is one of `count`, `distance`, `weight`, `duration`, `money`, `percent`; and when `Module` is empty (an offer read straight from a service, before `connect` filled it in) the "first part is `Module`" check is skipped. The cross-list rules of 3.1 (the `Integration` key, unique keys) are in `ValidGoalOffers`. This is 04 section 3.1. Errors read `home: goal offer "example.waterings": catch-up needs a total that counts a sum`.
- `LiveGoalOffers` follows `liveSources` in `internal/home/todos.go`: with `d.Src` nil or no offers it returns nil without touching the database; otherwise it reads `d.DB.ModuleSwitches(ctx)` once and keeps an offer when its module is not switched or is switched on. The error wraps as `home: read module switches: %w`. It returns a new slice.

**Builds: the connection.**

- `internal/home/home.go`: one field on `Sources`, with its doc comment: `GoalOffers []GoalOffer`: "the things modules offer as goals, each with the id of its module."
- `internal/modules/modules.go`, in `connect`, beside the `home.Integrator` branch and in the same form:

```go
if v, ok := svc.(home.GoalOfferer); ok {
	offered := v.GoalOffers()
	for i := range offered {
		offered[i].Module = m.ID
		src.GoalOffers = append(src.GoalOffers, offered[i])
	}
}
```

  Also add `home.GoalOfferer` to the list in the package comment. `connect` does not validate and does not panic on a bad offer; the tests below refuse one, and Goals refuses one when it builds its registry (phase 7).

**Builds: `internal/home/offertest`.**

```go
// Package offertest checks that a module's goal offer holds the contract
// Goals relies on. A plug-in calls Contract from its own test, over rows the
// test wrote.
package offertest

// Contract fails t unless offer is well formed and its Read holds the read
// contract over ask. ask must cover at least two days and return at least
// two readings, so the checks have something to compare.
func Contract(t *testing.T, offer home.GoalOffer, ask home.GoalAsk)
```

It uses `t.Context()` and checks, each with its own message:

1. `home.ValidGoalOffer(offer)` passes.
2. `Read(ask)` twice gives equal answers (order of readings ignored).
3. `Read` of the first half of the range and of the second half together equal `Read` of the whole (complete; no window sums; finest grain).
4. Every reading's `On` is inside `ask.From..ask.To`, and its `PersonID` is in `ask.People`.
5. `Ref`s are unique in an answer, not empty, and at most `GoalRefMax` characters.
6. For a level, at most one reading per day and person.
7. For a total with counting `days`, every value is exactly 1000.
8. `Since`, when set, answers without error and is not after `ask.To`.
9. `State.State` is one of the three words, and `State.Detail` is empty when it is `ok`.
10. The answer has no more than `GoalAnswerMax` readings.
11. Each `Fields[i].Choices`, when set, answers without error, and no choice has an empty `Value` or `Label`.

`Contract` calls `t.Helper()` and does not call `t.Parallel()`: the caller's test does.

**Builds: docs.**

- `docs/api.md` section 7: one row, `GoalOffers() []home.GoalOffer`: "things that can become goals, and the numbers for them (`docs/goals/architecture/04-plugin-seam.md`)". The `GoalSource` cell stays until P3.6.
- `docs/modules.md` lines 165 and 173: `MetricSource` becomes `GoalOfferer`, with a link to 04.

**Tests.**

| Test | Where | Proves |
|---|---|---|
| `TestAServiceBringsWhatItImplements` (extended) | `internal/modules/modules_test.go` | The fake service `pets` gains `GoalOffers()` returning one offer (`pets.walks`); after `modules.Of`, `src.GoalOffers` has it with `Module == "pets"`, and the service's own slice was not mutated (its `Module` is still empty). |
| `TestNewConnectsWhatTheServicesOffer` (extended) | same | The real list connects without error and `src.GoalOffers` is what `ValidGoalOffers` accepts. No listed module offers anything until phase 8, so this asserts no count. |
| `TestEveryOfferIsWellFormed` | same | `home.ValidGoalOffers(src.GoalOffers, src.Integrations)` passes for `modules.New`'s list, and for a list holding `internal/example` once P2.6 has merged (P2.6 adds that half). |
| `TestValidGoalOffer` | `internal/home/goaloffers_test.go` | One table: a good offer passes; each rule of 04 section 3.1 is broken once and refused with its sentence. `ValidGoalOffers` refuses a duplicate key, a key whose first part is not its module, and an `Integration` another module declared. |
| `TestLiveGoalOffers` | same, with `storetest.Open(t)` | Two modules offer; nothing switched: both. One switched off with `db.ModuleSwitch`: only the other. Switched back on: both. No offers: no query (an unreachable store is not touched). |
| `TestContractRefusesABrokenRead` | `internal/home/offertest/offertest_test.go` | A hand-written good offer passes. Each of checks 2 to 7 is broken by a small fake `Read` (a ref that changes between reads, a weekly sum, a day outside the range, a duplicate ref, two level readings on one day) and fails. The failing runs use a recording stand-in for `testing.T`; if `Contract` takes `*testing.T` this needs a small unexported interface inside `offertest`. |

**Done.**

- `go list -deps ./internal/home | grep internal/goals` prints nothing.
- `home.GoalSource`, `home.GoalSlice` and `Sources.Goals` are unchanged.
- `internal/modules/modules.go` changed only in `connect` and the package comment.
- `make check` is green.

---

### P2.6 The fake offer `example.waterings` (shared)

| Field | |
|---|---|
| Inputs | 04 sections 3.2, 10.1, 10.2; `docs/building-a-module.md`; `internal/example/example.go` |
| Depends on | P2.5 |
| Runs with | P2.2, P2.3, P2.4 |
| Owns | `internal/example/example.go`, `internal/example/offer.go`, `internal/example/example_test.go`, `internal/example/offer_test.go` |
| May append to | `docs/building-a-module.md`; `internal/modules/modules_test.go` (the example's half of `TestEveryOfferIsWellFormed`, after P2.5 has merged) |
| Must not touch | `internal/goals` and anything under it (the example must not import it; `TestAnOfferBecomesAGoal` is P7.10's); `internal/modules/modules.go` (the example stays out of the dashboard's list) |

**Builds.**

- **A list of watering days.** `Service` gains `days map[string][]dates.Date` (plant name to the local days it was watered, each day once, sorted), guarded by `mu`. `water` appends the household's local day, `home.LocalNow(ctx, s.deps)`'s `Today`, after `setWatered` succeeds; a second watering on one day adds nothing. `Start` creates the map when it is nil and adds no day (taking stock is not a watering). **`Stop` does not clear `days`:** a real module's rows survive being switched off, and phase 7's pause and resume read across a switch. `watered`, the last-watered times, still resets as on main.
- **The offer**, in `offer.go`: `func (s *Service) GoalOffers() []home.GoalOffer` returning one offer.

| Field | Value |
|---|---|
| `Key` | `ID + ".waterings"` |
| `Label`, `Blurb` | "Times a plant was watered"; one line |
| `Shape`, `Direction`, `Counting` | `GoalShapeTotal`, `GoalAtLeast`, `GoalCountDays` |
| `Unit` | kind `count`, label "times", 0 decimals, step 1000 |
| `For` | `GoalForHousehold` |
| `Frames`, `Periods`, `Rhythms` | empty (everything the shape allows) |
| `Fields` | one: key `plant`, label "Plant", kind `GoalFieldOne`, required; `Choices` lists the plants by name, sorted, `Value` and `Label` the name, no `Thing` (the example lists no `home.Thing`; the doc comment says a real module asks `kit.Sees` here) |
| `Hand`, `Match` | `GoalHandBeside`; zero (any tick that day matches, for counting days) |
| `Audience`, `AudienceLocked`, `CatchUp`, `Integration` | empty, false, false, empty |
| `Check` | `GoalSourceMissing` with "That plant is no longer here." when the picked plant is not one of the plants; `GoalSourceOK` otherwise |
| `Since`, `Suggest`, `Open`, `Drawings`, `Words` | nil |
| `Read` | below |

- **`Read`** holds the contract of 04 section 3.2: for the plant in `ask.Picked["plant"]`, one reading for each watering day inside `ask.From..ask.To`: `Ref` `"<plant>:<yyyy-mm-dd>"`, `On` the day, `Value` 1000, `PersonID` 0, no `Detail`. It answers only when `ask.People` holds the zero id. It adds nothing up, reads nothing but the service's own list, takes no viewer from `ctx`, and returns `State` as `Check` would. A range longer than `GoalAskMaxDays` is refused with `example: read waterings: range too long`. Nothing is picked: `State` missing and no readings.
- **A test hook**: `func (s *Service) Unwater(plant string, on dates.Date) bool`, exported and documented as "for tests of the seam: takes one watering back out, as a module would when a row is deleted". Phase 7's acceptance test also removes a plant; that hook is P7.10's to add.
- **`docs/building-a-module.md`**: a new subsection after "An outside system", "Offering something as a goal": the offer as the example's last "one of everything", the eight rules of the read contract in one table, `offertest.Contract`, and the two rules a plug-in keeps (never import `internal/goals`; never name a `goal_*` table). Add `GoalOffers` to the list in the package comment of `example.go`. While there, line 5 of that doc names the example's test as `internal/httpapi/example_test.go`; the file is `internal/example/example_test.go`. Correct it.

**Tests.**

| Test | Where | Proves |
|---|---|---|
| `TestTheWateringsOfferHoldsTheContract` | `offer_test.go`, with `moduletest.New(t, apitest.WithModules(...))` and a stopped clock | Waters two plants on three different days through `PUT /api/v1/plants/{name}/watered`, advancing `env.Clock` between; then `offertest.Contract(t, offer, ask)` passes over the whole range for one plant. |
| `TestTheWateringsOfferListsThePlants` | same | The `plant` field's choices are Basil, Fern and Fig in that order. |
| `TestWateringTwiceInADayIsOneReading` | same | Two waterings on one day give one reading with value 1000. |
| `TestAWateringTakenOutLeavesTheAnswer` | same | After `Unwater`, the reading with that `Ref` is gone and every other `Ref` is unchanged. |
| `TestSwitchingOffKeepsTheWaterings` | same | After `registry.Switch` off and on, `Read` answers the same readings as before. |
| `TestAPlantThatIsNotThere` | same | `Check` and `Read` answer `GoalSourceMissing` with the sentence, and no readings. |
| `TestEveryOfferIsWellFormed` (the example's half) | `internal/modules/modules_test.go` | `ValidGoalOffers` passes for a registry built with `modules.Of` over the example. |
| `TestTheExampleModuleWorksEndToEnd` | on main | Still passes unchanged. |

Each test starts with `t.Parallel()` and gets its own world from `moduletest.New(t)`; none sets an environment variable or measures real time.

**Done.**

- `go list -deps ./internal/example | grep internal/goals` prints nothing.
- `water-plant` still tells the module's own topic (`kit.Tells(eventWatered, topic)`); no new route, no wire type, `api/openapi.json` unchanged.
- `make check` is green.

---

### P2.7 Exit

| Field | |
|---|---|
| Depends on | P2.1 to P2.6, all merged into `goals/phase-02` |
| Owns | `internal/modules/seam_words_test.go`; corrections to this document, to 03 and to 04; "Build corrections" lines in [../architecture/10-decisions.md](../architecture/10-decisions.md) |
| Must not touch | Any non-test Go file. A defect found here goes back to its step as a new change. |

**Builds.** One test, `TestTheSeamsWordsAreTheKernels` in `internal/modules` (the one package that may import both sides): each `home.Goal*` shape, direction, aggregate, counting, frame, period and rhythm constant equals the string of the `score` constant of the same meaning, and `home.GoalHandNone`/`GoalHandBeside` equal `types.HandNone`/`HandBeside`.

The checks are in section 6.

## 4.A The named cases

One table-driven test per group, each case a named subtest, each starting with `t.Parallel()`. Numbers are in whole units as a person would say them; the code writes thousandths (10 is 10000). "Health" is the `Health` value and, in brackets, the `Reason`. `CatchUp` is off in every group but K. The "Step" column says which step writes the row; "2.2+" means P2.2 writes the row and P2.3 adds the record, streak and missed-last expectations.

Dates are real, so the weekdays are fixed: 4 January 2027, 1 February 2027 and 1 June 2026 are Mondays; 15 December 2026 is a Tuesday; 1 July 2026 is a Wednesday. Every number below was worked again for this document in whole thousandths and millionths, following 03; the ones marked (r) are the roundings most likely to differ in code.

### A. A hundred by the end of March, 20 a month (adds up): 11 cases

Total, at least, sum, step 1. By a date, start 2026-11-01, due 2027-03-31, target 100, rhythm month. Five whole months: `W` 5,000,000, share 20.

| Case | Step | Day | Entries | Expected |
|---|---|---|---|---|
| `nothing_due_nothing_saved` | 2.2 | 2026-11-20 | none | due 0; `none` (not_started); running 0 of 20 |
| `paid_on_the_last_day_of_the_month` | 2.2 | 2026-11-30 | 20 on 11-30 | due 0; `on_track`; running 20 of 20, met |
| `a_month_short_on_the_first` | 2.2 | 2026-12-01 | none | due 20; short 1000 per mille; `push`; running 0 of 25; due per mille 200 |
| `a_quarter_of_a_share_short` | 2.2 | 2026-12-15 | 15 on 12-10 | due 20; short 250; `on_track`; running 15 of 25; ask 10 by 12-31 |
| `two_months_short` | 2.2 | 2027-02-01 | 20 on 11-30 | due 60; short 2000; `behind`; running 0 of 40 |
| `half_a_share_short` | 2.2 | 2027-03-15 | 70 by 02-28 | due 80; short 500; `on_track`; running 0 of 30 |
| `exactly_one_share_short` | 2.2 | 2027-03-15 | 60 by 02-28 | due 80; short 1000; `push`; running 0 of 40 |
| `the_last_share_is_due_on_the_end_date` | 2.2 | 2027-03-31 | 80 by 02-28 | due 80; `on_track`; running 0 of 20; days left 0 |
| `overdue_the_day_after` | 2.2 | 2027-04-01 | 80 | due 100; `behind` (overdue); days left -1 |
| `reached` | 2.2 | 2027-04-01 | 100 | `on_track` (reached); reached target true |
| `paid_on_the_last_day_every_month_is_never_behind` | 2.2 | 12-01, 01-01, 02-01, 03-01, 03-31 | 20 on the last day of each month | `on_track` on each of the first four; (reached) on 03-31 |

### B. Ten miles a week (stands alone): 13 cases

Jo's goal. Total, at least, sum, step 0.1. Repeating, period week, rhythm week, target 10, start Monday 2027-01-04.

| Case | Step | Day | Entries by week (from 01-04) | Expected |
|---|---|---|---|---|
| `first_week_nothing_yet` | 2.3 | Wed 01-06 | none | `none` (not_started); running 0 of 10; record empty |
| `after_a_week_that_was_hit` | 2.3 | Thu 01-14 | 10 | `on_track`; streak 1; record hit |
| `nine_of_ten_is_a_miss_and_the_week_starts_clean` | 2.3 | Mon 01-18 | 10, 9 | `on_track`; record hit, missed; missed last true; streak 0; running 0 of 10; `Facts.CatchUp` nil |
| `the_words_go_after_thursday` | 2.3 | Fri 01-22 | 10, 9, 4 | `on_track`; missed last false; running 4 of 10; ask 6 by Sun 01-24 |
| `two_misses_in_a_row` | 2.3 | Mon 01-25 | 10, 9, 7 | `push` (missed_run); missed last true |
| `one_hit_clears_it_mid_week` | 2.3 | Thu 01-28 | 10, 9, 7, 10 | `on_track` (done); streak 1; missed last false |
| `three_misses_in_a_row` | 2.3 | Mon 02-01 | 10, 9, 7, 0 | `behind` (missed_run) |
| `a_skipped_week_is_stepped_over` | 2.3 | Mon 02-01 | 10, 9, week 3 skipped whole, 6 | `push`; record hit, missed, skipped, missed |
| `nine_point_nine_is_a_miss` | 2.3 | Mon 01-18 | 10, 9.9 | record hit, missed |
| `a_late_entry_turns_a_miss_into_a_hit` | 2.3 | Mon 01-18 | 10, 9, then 1 more dated Sun 01-17 | record hit, hit; streak 2; missed last false |
| `a_goal_started_on_a_wednesday` | 2.3 | Mon 01-11 | start Wed 01-06; 7.1 in the first week | first window 01-06 to 01-10, target 7.1 (10 x 5 / 7 = 7.142, down to 0.1) (r); record left out; streak 0; `on_track` |
| `a_week_partly_skipped` | 2.3 | Mon 01-18 | week 2: Fri to Sun skipped (a plain run of days handed to `Score`; a parent's skip and time away never cover part of a week, a module's gap can), 6 run | week 2's target 5.7 (10 x 4 / 7 = 5.714) (r); record hit, hit; streak 2 |
| `a_goal_that_ends_mid_week` | 2.3 | Thu 03-11 | due Wed 2027-03-10; 4.2 that week | last window 03-08 to 03-10, target 4.2 (10 x 3 / 7 = 4.285) (r); its mark is left out; `Running` and `Ask` nil |

### C. Three times a week (stands alone), and fixed days (no make-up): 13 cases

Habit: total, at least, counting days. Repeating by the week, rhythm week, target 3, start Monday 2027-01-04.

| Case | Step | Day | Ticks | Expected |
|---|---|---|---|---|
| `none_yet_this_week` | 2.3 | Wed 01-13 | week 1: three days | `on_track`; running 0 of 3; streak 1 |
| `one_on_saturday_changes_nothing` | 2.3 | Sat 01-16 | week 1 three; 01-12 | `on_track`; running 1 of 3 |
| `two_of_three_is_a_miss` | 2.3 | Mon 01-18 | week 1 three; week 2 two | `on_track`; missed last true; streak 0 |
| `done_this_week` | 2.3 | Fri 01-22 | week 1 three; week 2 two; week 3 three by Friday | `on_track` (done); streak 1 |
| `two_ticks_on_one_day_count_once` | 2.3 | Wed 01-06 | two on 01-05, one on 01-06 | running 2 of 3 |
| `two_short_weeks_in_a_row` | 2.3 | Mon 01-25 | weeks: 3, 2, 1 | `push` |

Fi's class: the same habit with `Weekdays` Monday and Wednesday and rhythm `each`. The target is read as 2 whatever the track holds. Week 1 (01-04) has both days ticked unless the row says otherwise.

| Case | Step | Day | Ticks in the week of 01-11 | Expected |
|---|---|---|---|---|
| `monday_is_not_due_while_it_runs` | 2.2 | Mon 01-11 | none | due 0; `on_track`; running 0 of 2; ask 1 by Mon 01-11 |
| `a_missed_monday_is_a_push_from_tuesday` | 2.2 | Tue 01-12 | none | due 1, done 0; `push`; ask 1 by Wed 01-13 |
| `a_thursday_tick_does_not_make_up_a_missed_monday` | 2.2 | Thu 01-14 | Wed 01-13 and Thu 01-14 | due 2, done 1; running 1 of 2; `push`; ask nil. The Thursday tick is in no fact. |
| `a_late_tick_dated_monday_is_mondays` | 2.2 | Thu 01-14 | entries dated Mon 01-11 and Wed 01-13 | due 2, done 2; `on_track` (done) |
| `neither_by_thursday_is_behind_and_monday_starts_clean` | 2.2+ | Thu 01-14, then Mon 01-18 | none | `behind` on Thursday; on Monday due 0, `on_track`, record hit, missed; missed last true; streak 0 |
| `a_skipped_scheduled_day_is_not_an_item` | 2.2+ | Thu 01-14, then Mon 01-18 | Wed 01-13 skipped; Mon 01-11 ticked | one item: due 1, done 1, running 1 of 1; `on_track` (done); on Monday record hit, hit; streak 2 |
| `a_missed_day_misses_the_week` | 2.2+ | Mon 01-18 | Wed 01-13, Thu 01-14, Fri 01-15 | record hit, missed; streak 0: three ticks, one of them scheduled |

### D. Twenty minutes a day (stands alone): 7 cases

Total, at least, sum, step 1. Repeating by the day, target 20, start 2027-01-04.

| Case | Step | Day | Minutes by day (from 01-04) | Expected |
|---|---|---|---|---|
| `today_is_never_counted` | 2.3 | 01-05 | 20, 0 | `on_track`; running 0 of 20 |
| `one_missed_day_changes_no_status` | 2.3 | 01-06 | 20, 10, 0 | `on_track`; missed last true |
| `doing_todays_drops_the_words` | 2.3 | 01-06 | 20, 10, 20 | `on_track` (done); missed last false |
| `two_missed_days` | 2.3 | 01-07 | 20, 10, 0, 0 | `push` |
| `three_missed_days` | 2.3 | 01-08 | 20, 10, 0, 5, 0 | `behind` |
| `today_done_clears_three_misses` | 2.3 | 01-08 | 20, 10, 0, 5, 20 | `on_track` (done); streak 1 |
| `never_logged` | 2.3 | 01-05, then 01-06 | none | `none` (not_started) on 01-05 after one missed day; `push` on 01-06 after two |

### E. Twelve a year, paced and not: 12 cases

Total, at least, sum, step 1. Repeating, period year, target 12, start 2027-01-01.

| Case | Step | Rhythm | Day | Done | Expected |
|---|---|---|---|---|---|
| `nothing_due_in_january` | 2.2 | month | 2027-01-20 | 0 | due 0; `none`; running 0 of 1 |
| `januarys_is_not_due_on_the_31st` | 2.2 | month | 2027-01-31 | 0 | due 0; `none` |
| `a_push_on_the_first_of_february` | 2.2 | month | 2027-02-01 | 0 | due 1; `push`; running 0 of 2 (12 over 11 months is 1.090, up to a whole one) |
| `two_in_february_catches_up` | 2.2 | month | 2027-02-15 | 2, both in February | due 1; `on_track`; running 2 of 2, met |
| `behind_in_august` | 2.2 | month | 2027-08-15 | 3 by March | due 7; short 4000; `behind`; running 0 of 2 (9 over 5 months is 1.8) |
| `on_pace_in_august` | 2.2 | month | 2027-08-15 | 7 by July | due 7; `on_track`; running 0 of 1 |
| `the_last_one_is_due_on_the_31st` | 2.2 | month | 2027-12-31 | 11 by November | due 11; `on_track`; running 0 of 1 |
| `a_missed_year_then_a_clean_start` | 2.2+ | month | 2028-01-01 | 11 in 2027 | due 0; `on_track`; running 0 of 1; record missed; missed last true |
| `not_paced_stays_quiet` | 2.3 | year | 2027-08-15 and 2027-12-30 | 3 | family stands alone; `on_track`; running 3 of 12 on both |
| `set_up_in_june` | 2.2+ | month | start 2027-06-15; 2027-07-01 and 2027-08-01 | 0 | the year is cut to 200 days of 365 and the target to 6 (6.575 down); `W` 6,533,333; on 07-01 due 0.489 (r), `none`; on 08-01 due 1.408 (r), share 0.918 (r), `push`; on 2028-01-01 that year's mark is left out |
| `four_a_year_by_the_quarter` | 2.2 | quarter | 2027-04-01 and 2027-07-01 | 0 | target 4: due 1, `push`; then due 2, `behind` |
| `a_hundred_by_march_not_paced` | 2.2 | whole | group A's dates and target: 2027-03-01 with 0, with 10; 2027-04-01 with 10 | | `none`; `on_track`; `behind` (overdue) |

### F. A cap of 300 a month (at most): 13 cases

Total, at most, sum, step 1. Repeating, period month, target 300, start 2026-05-01. June 2026 has 30 days and begins on a Monday: four whole weeks and two days, `W` 4,285,714, share 70.

Paced by the week (adds up in the month):

| Case | Step | Day | Spent in June | Expected |
|---|---|---|---|---|
| `under_the_first_weeks_share` | 2.2 | Wed 06-03 | 40 | due 0; `on_track`; running of 70, done 40, left 30 |
| `the_first_week_went_over_its_share` | 2.2 | Mon 06-08 | 90 by 06-07 | due 70; `over`; running left 50 (140 less 90) |
| `the_second_week_made_it_up` | 2.2 | Mon 06-15 | 130 by 06-14 | due 140; `on_track`; running left 80 |
| `the_whole_cap_is_passed` | 2.2 | Thu 06-18 | 130 by 06-14, 180 more by 06-17 | `over` (cap_passed); running left 0 |
| `over_a_share_is_never_a_push` | 2.2 | Mon 06-22 | 250 by 06-21 | due 210; `over`, not `push` or `behind`; running left 30 |
| `a_kept_month_then_a_clean_start` | 2.2+ | Wed 2026-07-01 | 280 in June | `on_track`; running of 48.387 (r) (300 x 714,285 / 4,428,570: five days of a week in a July of 4.42857 weeks); record hit (May), hit (June) |
| `a_month_over_then_a_clean_start` | 2.2+ | Wed 2026-07-01 | 310 in June | `on_track`; record hit, missed; missed last true |

Not paced, rhythm month (stands alone):

| Case | Step | Day | Spent | Expected |
|---|---|---|---|---|
| `under_the_cap_mid_month` | 2.3 | 2026-06-18 | 250 | `on_track`; running left 50; no ask |
| `over_the_cap_mid_month` | 2.3 | 2026-06-18 | 310 | `over` (cap_passed) |
| `one_month_over_starts_clean` | 2.3 | 2026-07-01 | June 310 | `on_track`; missed last true |
| `two_months_over_is_a_push` | 2.3 | 2026-08-01 | June 310, July 320 | `push` (missed_run) |
| `three_months_over_is_behind` | 2.3 | 2026-09-01 | June 310, July 320, August 305 | `behind` |
| `a_kept_month_clears_it` | 2.3 | 2026-09-01 | June 310, July 320, August 290 | `on_track`; streak 1 |

### G. Levels: 9 cases

A fund: level, latest, start value 1000, target 2200, by a date 2027-01-01 to 2027-12-31, rhythm month, step 1. Distance 1200, share 100.

| Case | Step | Day | Readings | Expected |
|---|---|---|---|---|
| `a_fund_on_pace` | 2.2 | 2027-03-01 | 1200 on 02-20 | done 200; due 200; `on_track` |
| `a_fund_one_share_short` | 2.2 | 2027-04-01 | 1200 | due 300; `push` |
| `a_fund_two_shares_short` | 2.2 | 2027-05-01 | 1200 | due 400; `behind` |
| `a_debt_the_same_distance_short_reads_the_same` | 2.2 | 2027-04-01 | start 2200, target 1000; reading 2000 | done 200; due 300; `push`; ask 112 by 04-30 (r) (1000 left over 9 months is 111.111, up to the step) |
| `below_the_floor_outranks_pace` | 2.2 | 2027-01-15 | floor 900; reading 800 | `behind` (below_floor) |
| `the_wrong_way_past_the_start` | 2.2 | 2027-01-15 | reading 950 | done 0; per mille 0; `behind` (wrong_way) |
| `new_year_does_not_touch_a_level` | 2.2 | 2027-12-31 and 2028-01-01 | start 2027-01-01, due 2028-06-30, target 2800, reading 2200 | per mille 666 on both days; due 1100 then 1200; `on_track` on both |
| `the_latest_reading_is_the_newest_by_date` | 2.2 | 2027-03-01 | 1300 on 02-10 handed in after 1200 on 02-20 | current 1200 |
| `a_best_level_with_no_end_has_no_status_and_no_ask` | 2.2+ | Wed 2027-01-20 | best, open ended, start value 65, target 100, start Mon 2027-01-04; readings 80 on 01-05, 82.5 on 01-12, 75 on 01-19 | family none; current 82.5; done 17.5; per mille 500; `none` with no reason; `Ask` nil; streak 3 (P2.3, activity) |

### H. Steps and each one: 6 cases

| Case | Step | Set-up | Day and done | Expected |
|---|---|---|---|---|
| `a_checklist_of_six_by_a_date` | 2.2 | six undated steps, 2027-01-01 to 2027-03-31 (90 days); one comes due at the end of 01-15, 01-30, 02-14, 03-01, 03-16, 03-31 | 01-16 none; 01-31 none; 01-31 one; 03-31 five; 04-01 five | `push`; `behind`; `push`; `on_track`; `behind` (overdue) |
| `steps_with_their_own_days` | 2.2 | three steps due 02-01, 02-10, 03-01, open frame | 02-11 none; 02-11 one | `behind`; `push` |
| `a_gate_is_left_out` | 2.2 | two steps and a gate, by 03-31 | both done, gate not | reached target false; nothing due for the gate; reached once the gate is ticked |
| `no_dates_at_all` | 2.2 | three undated steps, open | one done | `none`; ask is the first open step by order; streak 0, record empty |
| `a_plan_week_by_week` | 2.3 | two steps in each of the weeks of 01-04, 01-11, 01-18 | Mon 01-18: week 1 full, week 2 one missing. Mon 01-25: weeks 2 and 3 each one missing. Then the week 2 step ticked on Tue 01-26, asked on 01-26 | `on_track`, missed last true, streak 0; `push`; then record hit, hit, missed and `on_track` |
| `four_trips_in_a_year` | 2.2 | total, target 4, step 1, 2027-01-01 to 2027-12-31, rhythm each; one comes due at the end of 04-01, 07-01, 09-30, 12-31 | 04-02 none; 07-02 none; 07-02 one | `push`; `behind`; `push`, with the ask 1, by 07-01 |

### I. Edits, starts, ends and the calendar: 16 cases

| Case | Step | What it holds |
|---|---|---|
| `a_later_edit_does_not_rewrite_an_earlier_day` | 2.3 | Habit 3 a week (group C) changed to 4 from Mon 2027-06-07: `Score` for 2027-03-31 is identical with and without the revision |
| `a_window_is_judged_by_the_target_in_force_on_its_last_day` | 2.3 | Same goal: the week of 05-31 with 3 ticks is a hit; the week of 06-07 with 3 is a miss |
| `a_rhythm_changed_mid_window` | 2.2 | Group A's goal changed to by the week from Mon 2027-02-01: `Score` for 2027-01-15 is as before the change. On 2027-02-08 with 60 saved: 60 had come due; 40 is left over 8 weeks and 3 days (`W` 8,428,571); due 64.745 (r); short 1000 per mille; `push` |
| `a_target_raised_mid_window` | 2.2 | Group A's goal raised to 150 from 2027-01-01: 40 had come due; 110 is left over three months. On 2027-02-01 due 76.666 (r); with 40 saved `push`; with 60 saved `on_track` |
| `a_frame_changed_starts_a_new_stretch` | 2.2+ | By a date changed to repeating by the week from 2027-06-01: `Score` in July reads only entries from June on; `Within` for 2027 returns two stretches (P2.3) |
| `a_period_changed_mid_week` | 2.3 | Week changed to month from Wed 2027-06-16: the part-week 06-14 to 06-15 and the rest of June are both left out; record and streak start again in the new stretch |
| `a_closed_goal_keeps_one_answer` | 2.2 | `ScoreUntil` 2027-05-10: `Score` for 2027-09-01 equals `Score` for 2027-05-10 |
| `the_order_of_entries_does_not_matter` | 2.3 | Group B's `two_misses_in_a_row` with its entries reversed and shuffled gives identical facts |
| `the_streak_starts_again_from_a_chosen_day` | 2.3 | A habit with twelve hit weeks and `StreakFrom` Mon 2027-04-05: after the next full week hit, streak 1, best 1, record still shows the earlier hits |
| `a_repeat_counts_on_from_the_goal_before_it` | 2.3 | `Track.Before` of three hits: after the new goal's first full week hit, streak 4; with `StreakFrom` set, 1; the cut-down windows on each side of the join neither break nor extend it; the run of misses never reads `Before` |
| `a_year_goal_set_up_in_december_is_not_behind_on_new_years_day` | 2.2 | By the month, 2026-12-15 to 2027-12-31, target 12: December weighs 17 of 31 days (548,387), `W` 12,548,387; on 2027-01-01 with nothing, due 0.524 (r), less than a share, `none` |
| `a_habit_set_up_on_a_tuesday` | 2.3 | Start Tue 2026-12-15: the window 12-15 to 12-20 is left out; the first counted week begins Mon 2026-12-21 |
| `the_week_that_straddles_new_year_is_scored_once` | 2.3 | The week 2027-12-27 to 2028-01-02 is one window; `Within` for 2027 does not hold its mark and `Within` for 2028 does |
| `months_of_different_lengths_weigh_the_same` | 2.2 | By the month, 2027-01-01 to 2027-03-31, target 90: due 30 on 02-01 and 60 on 03-01. In 2028, a goal that starts on 02-15 gives February a weight of 15 of 29 days (517,241) |
| `the_day_changes_at_the_households_midnight` | 2.2 | For America/Chicago: `dates.In` of 2027-03-14T05:59Z is 03-13 and of 06:00Z is 03-14, the day the clocks change; a daily share for 03-13 has not come due at the first and has at the second; scoring 03-14 and 03-15 each count one day. The test imports `time`; the kernel does not. |
| `overlap` | 2.3 | A life 2026-03-01 to 2028-06-30 against 2027: first 2027-01-01, last 2027-12-31, starts before and runs on; a life that ended 2026-12-31 does not overlap; one still running overlaps any range that begins after its start |

### J. Rolling up, quantities and the registry: 16 cases

| Case | Step | What it holds |
|---|---|---|
| `rollup_counts_each_status_and_names_the_worst` | 2.3 | Facts of 4 on track, 1 push, 1 behind, 1 over, 2 none: those counts; worst `over`. Without the over: `behind`. The same list reversed gives the same answer |
| `rollup_of_nothing` | 2.3 | No facts, or only `none`: worst `none` |
| `quantity_parse_and_format` | 2.1 | P2.1's table |
| `quantity_steps` | 2.1 | P2.1's table |
| `quantity_muldiv_does_not_overflow` | 2.1 | P2.1's table |
| `quantity_does_not_print` | 2.1 | P2.1's table |
| `every_type_is_well_formed` | 2.4 | `WellFormed` for each of the five and the test-local extra, and each refusal of P2.4's table |
| `no_type_fixes_a_rhythm` | 2.4 | `Fixed` has no rhythm field; a goal of every built-in type scores under every rhythm its frames can hold |
| `registry_lists_built_ins_then_extras` | 2.4 | Five in picker order, then the extra; `All` is a copy |
| `registry_refuses_a_duplicate_key` | 2.4 | Among extras and against a built-in |
| `a_dotted_key_is_accepted_and_a_bad_one_refused` | 2.4 | `example.waterings` passes; `Example.waterings`, `a.b.c`, `x`, `count.extra` as a built-in, and a 32-character part are refused |
| `an_unknown_key_falls_back_to_its_shape` | 2.4 | P2.4's `For` table; a goal with an unknown key still scores and has a drawing |
| `score_by_type` | 2.4 | The table below |
| `can_become` | 2.4 | No built-in may become another, each with its sentence; the test-local offered total counting a sum of a `count` unit may become `count` and back; the days-counting extra may not become `count` (different log and counting); a goal on fixed weekdays may not become a type with `Weekdays` false |
| `pace` | 2.4 | The table below |
| `description_is_plain_data` | 2.4 | `reflect` walks `Description` and fails on a field that is not a string, an integer, a boolean, or a slice or struct of those; `Describe` of every type round-trips through `encoding/json` unchanged; an offered type's `Module`, `Hand` and `IsCatchUpAllowed` come through |

`score_by_type`:

| Type | Goal | Day | Reads |
|---|---|---|---|
| `count` | by a date 2027-01-01 to 2027-12-31, target 12, by the month, nothing logged | 2027-02-01 | due 1; `push` |
| `habit` | 3 a week from Mon 2027-01-04, three days ticked in week 1 | Thu 01-14 | `on_track`; streak 1 |
| `measure` | group G's fund, 1200 on 02-20 | 2027-03-01 | done 200; `on_track` |
| `checklist` | three undated steps, 2027-01-01 to 2027-03-31, none ticked (one due at the end of 01-30) | 2027-02-01 | `push` |
| `countdown` | due 2027-12-25 | 2027-12-15 | `FamilyOf` none; `DaysLeft` 10 |
| the extra (`example.waterings`) | the `habit` row's definition and entries | Thu 01-14 | facts `reflect.DeepEqual` to the `habit` row's: the kernel sees no difference |

`pace` (step 1 unless said):

| Stated | Suggested | Asks | Notes |
|---|---|---|---|
| 20 in ten days, by a date | day | no | share 2 |
| 10 in five weeks (35 days), by a date | week | yes | options week, month, don't pace |
| 100 in five months (group A) | month | yes | share 20 |
| 48 in four years | year | yes | the year is among the options, with week, month, quarter, don't pace |
| 3 a week | week | no | |
| 12 a year | month | yes | share 1; options week, month, quarter, don't pace |
| 4 a year | quarter | yes | 4 / 12 is under a step |
| 2 a year | each | yes | each is added to the options |
| 4 items in five months | each | yes | a month's share (0.8) is under a step and the window is under 184 days |
| a list of steps | each | no | |
| a habit with weekdays picked | each | no | |
| open ended | whole | no | |
| a test-local type with `SuggestRhythm` month, stated by the month | month | no | |
| the same type, stated by the week | week | no | a suggestion longer than the period is ignored |

### K. Catching up, and the thresholds as inputs: 17 cases

All Step 2.3. Group B's goal (ten miles a week from Monday 2027-01-04) with `CatchUp` **on**, unless a row says otherwise.

| Case | Day | Entries by week (from 01-04) | Expected |
|---|---|---|---|
| `off_is_the_default` | Sat 01-23 | 10, 9, 11; a `Definition` built without naming `CatchUp` | record hit, missed; `Facts.CatchUp` nil; streak 1 (the running week, met); `on_track` (done) |
| `with_the_switch_off_no_window_is_ever_caught_up` | every day of this table | every row of this table with `CatchUp` false | no `caught_up` mark; `Facts.CatchUp` nil |
| `a_miss_can_be_caught_up_next_week` | Mon 01-18 | 10, 9 | record hit, missed; `Facts.CatchUp` short 1, need 11, by Sun 01-24; ask 10; streak 0 |
| `ten_plus_the_one_short_catches_it_up` | Sat 01-23 | 10, 9, 11 | record hit, caught up; streak 3 (two finished and the running week, met); missed last false; `Facts.CatchUp` nil; `on_track` (done) |
| `only_the_target_is_a_hit_but_not_a_catch_up` | Mon 01-25 | 10, 9, 10 | record hit, missed, hit; streak 1 |
| `a_caught_up_week_stays_caught_up` | Mon 02-08 | 10, 9, 11, 10, 10 | record hit, caught up, hit, hit, hit; streak 5 |
| `extra_is_used_once_and_not_banked` | Mon 02-01 | 10, 9, 15, 6 | record hit, caught up, hit, missed; streak 0; `Facts.CatchUp` short 4, need 14: the 4 over in week 3 do not help week 4 |
| `only_one_window_back` | Mon 02-01 | 10, 6, 9, 15 | record hit, missed, caught up, hit; streak 2: week 4 makes up week 3 and never week 2 |
| `two_misses_then_a_catch_up_stops_the_run` | Mon 02-01 | 10, 9, 7, 13 | record hit, missed, caught up, hit; run of misses 0; `on_track` |
| `a_skipped_week_between_ends_the_chance` | Mon 02-01 | 10, 9, week 3 skipped whole, 12 | record hit, missed, skipped, hit |
| `a_target_raised_between_the_two_weeks` | Mon 01-25 | 10, 9; target 12 from Mon 01-18; 13 in week 3 | week 3 needs 12 + 1; record hit, caught up, hit |
| `the_switch_turned_on_later_reads_from_its_day` | Mon 01-25 | 10, 9, 11; `CatchUp` on from Mon 01-25 (a `FieldCatchUp` revision, old value false); then the same with it on from Mon 01-18 | record hit, missed, hit: the switch was off through week 3, the week that would have caught up. On from 01-18: record hit, caught up, hit |
| `a_cap_is_never_caught_up` | 2027-03-01 | group F's cap not paced, started 2027-01-01; 340 in January, 250 in February | record missed, hit; `Facts.CatchUp` nil in February |
| `a_session_count_is_never_caught_up` | Mon 01-25 | group C's habit (counting days), ticks on 3, 2, then 4 days | record hit, missed, hit; `Facts.CatchUp` nil on Mon 01-18 |
| `a_fixed_day_habit_is_never_caught_up` | Mon 01-25 | Fi's class; week 2 Wednesday only; week 3 Monday, Tuesday, Wednesday | record hit, missed, hit |
| `a_goal_that_adds_up_ignores_the_switch` | group A's rows | | every expected value of group A unchanged |
| `the_slide_is_an_input` | Mon 01-25 | 10, 9, 7; `CatchUp` off; `Slide{PushAfter: 3, BehindAfter: 5}` | `on_track`, where group B's `two_misses_in_a_row` reads `push`; with a week of 0 more, `push`; `Slide{}` reads as group B; `Slide{PushAfter: 3, BehindAfter: 3}` passes `Validate` and `Score` reads it with 2 and 3 (`push`, as group B) |

### L. A goal with no status: the streak instead: 7 cases

All Step 2.3. Wren's reading log: `count`, total, sum, frame open, rhythm whole, a target of 100 (an open-ended goal has no status with or without one), start Monday 2027-01-04. Entries on 01-05, 01-13 and 01-21.

| Case | Day | Set-up | Expected |
|---|---|---|---|
| `three_weeks_running` | Wed 01-27 | as above | family none; `none` with no reason; streak 3; record hit, hit, hit; missed last false |
| `an_empty_week_ends_it` | Mon 02-01 | as above | streak 0; best 3; record hit, hit, hit, missed; still `none`; missed last false |
| `the_running_week_counts_once_it_holds_an_entry` | Wed 01-27 | one more entry on 01-26 | streak 4 |
| `a_first_part_week_counts_when_it_holds_an_entry` | Wed 01-13 | start Wed 01-06; entries on 01-07 and 01-12 | record hit; streak 2 |
| `a_first_part_week_is_left_out_when_empty` | Wed 01-13 | start Wed 01-06; entry on 01-12 only | record left out; streak 1 |
| `a_skipped_week_is_stepped_over` | Mon 01-25 | entries on 01-05 and 01-21; the week of 01-11 skipped whole | record hit, skipped, hit; streak 2 |
| `a_total_with_no_target_counts_its_own_period` | 2027-03-10 | repeating by the month, no target, start 2027-01-01; entries in January and February; then 3 on 03-05 | streak 2, running done 0; then streak 3, running done 3; `none` both times |

That is 140 named cases. The structural tests beside them: `TestEveryGoalFollowsOneRule`, `TestScoreIsAPureFunction`, `TestCatchUpOffMarksNothing`, `TestCatchUpNeverLowersAStatus`, `TestCatchUpOnlyForAmounts`, `TestNoTypeFixesARhythm`, `TestWindowOf` and `TestAway` (P2.2), `TestASkippedWindowHasItsOwnMark` (P2.3: for a weekly count, a habit on fixed days, a paced repeating goal and the activity streak, a window wholly covered by skips reads `Skipped`, one cut down reads `LeftOut`, one both reads `Skipped`, and the streak and the run of misses step over each alike), and `TestImports` in each of the three packages.

## 5. Shared files in this phase

| File | Owner | Rule |
|---|---|---|
| `internal/home/home.go` | P2.5 | One field on `Sources`. Nothing else in the file. |
| `internal/modules/modules.go` | P2.5 | One branch in `connect` and one line of the package comment. No other step of the phase edits it. |
| `internal/modules/modules_test.go` | P2.5, then P2.6 appends the example's half of `TestEveryOfferIsWellFormed` | Sequential, so no conflict. |
| `internal/modules/seam_words_test.go` | P2.7 | New file. |
| `internal/goals/score/score.go` | P2.2 | Includes `ShareOf` for P2.4. P2.3 does not edit it. |
| `internal/goals/score/pending.go` | P2.2 creates, P2.3 deletes | The hook between the two kernel steps. |
| `internal/goals/score/*_test.go` written by P2.2 | P2.2, then P2.3 adds expectations | Sequential. |
| `internal/example/example.go` | P2.6 | |
| `docs/api.md`, `docs/modules.md` | P2.5 | Section 7; lines 165 and 173. Phase 1 edits other sections of `docs/api.md`; a conflict keeps both. |
| `docs/building-a-module.md` | P2.6 | One new subsection and one corrected path. |
| `docs/goals/architecture/03-scoring.md`, `04-plugin-seam.md`, `10-decisions.md` | Any step, under README section 6.6 | "Build corrections" is append-only. |
| Generated files | None | `web/src/lib/wire.ts`, `web/src/lib/routes.ts`, `api/openapi.json`, `docs/catalogue.json` and `migrations.lock` must not change in this phase. A diff in one means a step went outside its brief. |

## 6. Exit check (P2.7)

Run on `goals/phase-02` with every step merged. `make test` needs `make db-up`; the kernel packages open no database, but `internal/home`, `internal/modules` and `internal/example` tests do, and they fail rather than skip without Postgres.

| # | Check | How |
|---|---|---|
| 1 | Every named case passes | `go test -race ./internal/quantity/... ./internal/goals/... ./internal/home/... ./internal/modules/... ./internal/example/...`; the subtest names of section 4.A all appear in `go test -v` output (140, counted by a `grep -c` over the names) |
| 2 | Hand-worked numbers and code agree | For each value marked (r): 7.1, 5.7 and 4.2; 0.489, 1.408 and 0.918; 48.387; 112; 64.745; 76.666; 0.524. Where a test was changed to match the code, the number was worked again by hand first, and this document and 03 (sections 4.1, 6.7, 7.6, 11) were corrected in the same change, with a line in "Build corrections". |
| 3 | The import rules hold | `TestImports` passes in `quantity`, `score` and `types`. `go list -deps ./internal/home ./internal/example` names nothing under `internal/goals`. `go list -deps ./internal/goals/score ./internal/goals/types` names neither `internal/home` nor `internal/store`. |
| 4 | The seam's words are the kernel's | `TestTheSeamsWordsAreTheKernels` passes. |
| 5 | An offer passes its contract | `TestTheWateringsOfferHoldsTheContract` and `TestEveryOfferIsWellFormed` pass. |
| 6 | Nothing outside the phase changed | `git diff --stat main...goals/phase-02` lists only `internal/quantity/`, `internal/goals/score/`, `internal/goals/types/`, `internal/home/`, `internal/modules/`, `internal/example/`, `web/src/lib/quantity*`, and `docs/`. `internal/goals/service.go` and `internal/year/` are not in it. |
| 7 | Nothing generated changed | `git diff --quiet main...goals/phase-02 -- api/openapi.json web/src/lib/wire.ts web/src/lib/routes.ts docs/catalogue.json internal/store/migrations/` exits 0. |
| 8 | No type is named for a module | `git grep -niE '"(routine|running|lifting|savings)"|strava|ynab|budget' internal/goals/score internal/goals/types` finds nothing but `{"running", w.Running}` in `registry.go`, the name of the running window's line of `Words` in an error, not a type key. |
| 9 | The gate | `make check` is green. No `//nolint` was added; if one was, the pull request lists it with its linter and reason. |

The pull request into `main` carries the written result of each row. The owner merges it, and nobody else ever does. Phase 3 does not wait for that merge: once this exit check passes, `goals/phase-03` is cut from `goals/phase-02` and its pull request targets `goals/phase-02` ([README.md](README.md) section 6.2). P8.1 to P8.3 may start as soon as P2.6 is on the phase branch.

## 7. Risks, and what is not verified

| # | Risk or gap | What to do |
|---|---|---|
| 1 | Nothing here was compiled. The numbers in 4.A were recomputed with integer arithmetic that follows 03, not by a kernel. | Row 2 of the exit check. Re-derive before changing either side. |
| 2 | A habit on fixed days reads `push` or `behind` for the rest of its week with nothing to clear it (03 section 17, point 1). | Build as 03 says. If the owner picks the alternative (judge by weeks only), it is a change to `each.go`'s health for this one case and to seven rows of group C. |
| 3 | The activity streak (group L) is a rule made for round 11, not confirmed by the owner (03 section 17, point 2). | Build as 03 section 10.1. It lives in one file, `activity.go`. |
| 4 | `Type` has no `Params`, as 03 section 2.4 and [02-model.md](../architecture/02-model.md) say: 02 struck `goals.type_params` and 03 section 2.4 lists none. An offer's own questions are `GoalField`s. | Nothing to correct. |
| 5 | `count` sets `CatchUp`; 03 section 2.4 and 04 section 5 agree. | Build as written. |
| 6 | `ShareOf` is one exported function `types` needs from `score`. It must be in P2.2's change or P2.4 waits. | The orchestrator tells the P2.2 agent before it starts. |
| 7 | `Quantity` has no `String`, and `LogValue` covers `slog` only. `fmt.Sprintf("%d", q)` or `%v` still prints the digits; a `fmt.Formatter` cannot be added because the method name `Format` is taken. | Reviewers refuse a `Quantity` in an error or a log message. Phase 3's `TestNoAmountInALogOrAnEvent` holds it end to end. |
| 8 | How `quantity.test.ts` loads `internal/quantity/testdata/cases.json` was not tried (`resolveJsonModule` is not set on main). | If neither a JSON import nor `node:fs` passes lint, keep the table in `web/src/lib/quantity.cases.json` and have the Go test read it by relative path, as `TestTheListMatchesTheFrontend` reads the web manifests. |
| 9 | `offertest.Contract` takes `*testing.T`, which makes its own failing paths awkward to test. | An unexported interface inside `offertest` with the methods used, as P2.5 says. Do not change the exported signature: 04 section 10.1 publishes it. |
| 10 | `ValidGoalOffers` and the three extra checks in `ValidGoalOffer` are in 04 section 3.1. They are there because one offer cannot know the list of integrations and `Module` is empty before `connect`. | Build as 04 section 3.1. |
| 11 | The planner's brief named `TestNewConnectsWhatTheServicesOffer` as the test that finds a fake offering service. That test runs the real list, which has no offerer until phase 8; the fake `pets` service is in `TestAServiceBringsWhatItImplements`. | As written in P2.5. Phase 8 adds the count to the first test. |
| 12 | The example keeps its plants in memory and `Start` resets the last-watered times. The watering days must survive `Stop`, or phase 7's pause and resume would see every reading vanish. | P2.6's `TestSwitchingOffKeepsTheWaterings`. |
| 13 | Group I was split between the two kernel steps by row (the Step column), not handed whole to P2.2, because nine of its rows need rule 2 or `Within`. | Follow the Step column. |
| 14 | `Validate` does not refuse `CatchUp` on a goal that cannot be caught up; the kernel ignores it. The service (phase 5) refuses the switch from `Type.CatchUp`. | If phase 5 wants a kernel-side refusal, add it there with a case in group K. |
| 15 | The unit kinds, the stored words and `goals.is_catch_up` as a dated revision are taken from [02-model.md](../architecture/02-model.md) as it stood when this was written. | P2.2 and P2.4 read 02 first and follow it. |
| 16 | Time away is widened to whole weeks and no further (`Away`, P2.2). Round 12 says every window a range touches is skipped; read literally, one week away would skip a whole month or a whole year of a goal judged by the month or the year. This plan widens to the week and lets the kernel's part-window rule cut a longer window down. It is the assistant's reading, listed for the owner in [../architecture/10-decisions.md](../architecture/10-decisions.md). | Build as written. If the owner wants the literal rule, only `Away` and `TestAway` change. |
| 17 | `Away` and `WindowOf` read the definition as it stands and no revision. A goal whose period or rhythm was changed is widened, for days before the change, by today's rule. | Accepted. The kernel still scores each term by its own rule; only how far a run of days away reaches can differ, by at most the rest of a week. |
| 18 | A gap a module could not answer for (phase 7, kind `paused`) that covers a whole window reads `Skipped`, the same mark as a parent's skip. | Accepted: the opened goal lists every skip with its kind, which says why. |
