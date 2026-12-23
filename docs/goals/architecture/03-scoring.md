# 03. Scoring

How a goal's progress, status, streak and ask are worked out. This is the rule book; the kernel's full list of named test cases is in [../build/phase-02-kernel-and-seam.md](../build/phase-02-kernel-and-seam.md).

Status: design only. Nothing in this document exists on main except where it says so. Verified on the working tree: `internal/dates` (its package comment states that a week runs Monday to Sunday; `Date.Monday`, `MonthStart`, `MonthEnd`, `AddDays`, `Sub`, `Before`), `internal/goals/service.go` (a stub service), `kit.Settings` (`internal/kit/settings.go`) and `home.LocalNow` (`internal/home`). Everything else named here is **new**.

Related documents: the shapes, period and rhythm, tracks, entries, revisions and the tables are in [02-model.md](02-model.md); how a module's readings become entries is in [04-plugin-seam.md](04-plugin-seam.md); the tiles that draw these facts are in [05-widgets-and-boards.md](05-widgets-and-boards.md); `internal/quantity` as a platform part is S1 in [08-shared-platform.md](08-shared-platform.md).

## 1. Principles

1. **Progress is computed, never stored.** Percent, status, streak, record, last time and the ask are worked out on every read from a goal's definition and its dated rows. There is no stored period, no nightly job and no counter column. A late entry, an edited entry, a skip or a changed target therefore changes the answer with nothing to repair.
2. **A track is scored from its own rows and nothing else:** the goal's typed columns, the track's numbers, its entries that are not voided, the goal's steps, its dated revisions and its skips. Where an entry came from (a hand, a module's reading) is not an input. Nothing is read from another module at scoring time.
3. **The same inputs and the same day give the same facts** on whatever day the call is made. The kernel reads no clock, no database, no setting and no registry.
4. **Nothing is late until it is due.** A share comes due at the end of its rhythm and not a day before. The stretch that is running is shown and never held against anyone.
5. **There are exactly two status rules**, and a track follows one of them (section 5). A type never changes how a goal is scored.
6. **A miss is a miss.** For a goal that stands alone, a finished window is hit or missed, all or nothing, and the streak starts again. Catching up exists only as a per-goal switch that is off by default (section 9).
7. **The kernel returns facts and reasons, never words.** Wording and tone are the service's and the web's (section 14).

## 2. Packages

```
internal/quantity/           one value in whole thousandths (S1 in 08-shared-platform.md)
internal/goals/score/        the kernel: pure functions, no I/O
internal/goals/types/        the goal types as data: an open registry
internal/goals/              the service (07-backend-and-api.md); the only caller of the two above
```

Files of `score` (all new): `doc.go`, `definition.go`, `family.go`, `calendar.go`, `terms.go`, `facts.go`, `addsup.go`, `each.go` (sections 6.6 and 8), `standsalone.go`, `catchup.go` (section 9), `activity.go`, `total.go`, `level.go`, `steps.go`, `score.go`, `within.go`, `rollup.go`, their tests, and `imports_test.go`.

### 2.1 Import rules

Each package has an `imports_test.go` that parses its non-test files with `go/parser` and fails on any import outside its list.

| Package | May import | Must not import |
|---|---|---|
| `quantity` | `errors`, `fmt`, `log/slog`, `math/big`, `strconv`, `strings` | Anything of this module |
| `score` | `cmp`, `errors`, `fmt`, `slices`; `internal/dates`; `internal/quantity` | `time`, `context`, `os`, `net/http`, the database driver, `internal/clock`, `internal/store`, `internal/home`, `internal/kit`, `internal/wire`, `internal/goals`, `internal/goals/types` |
| `types` | `errors`, `fmt`, `regexp`, `slices`; `internal/dates`; `internal/quantity`; `internal/goals/score` | Everything `score` must not, and `internal/goals` |

Imports run one way: `goals` imports `types`, `score` and `quantity`; `types` imports `score` and `quantity`; `score` imports `quantity` and `dates`. The kernel never sees the registry: `Counting` and the unit's step are fields of `Definition` that the service fills from the goal's own columns `goals.counting` and `goals.step_milli`; the type wrote those columns when the goal was made. `internal/home` may import `quantity` (the seam's readings use it) and never `score` or `types`.

### 2.2 `internal/quantity`

| Identifier | Meaning |
|---|---|
| `type Quantity int64` | A value in thousandths. One tick is 1000; 3.2 miles is 3200. |
| `const Scale = 1000` | Thousandths in one whole unit. |
| `Whole(n int64) Quantity` | n whole units. |
| `Parse(s string) (Quantity, error)` | A decimal with at most three places. Refuses more places, an exponent, a currency sign, spaces. |
| `(q Quantity) Format(decimals int) string` | Exactly 0 to 3 places, half away from zero, no unit, no separator. |
| `(q Quantity) FloorTo(step Quantity) Quantity`, `CeilTo` | The nearest multiple of `step` not above, or not below, `q`. A step of zero or less is one thousandth. |
| `MulDiv(q Quantity, num, den int64) Quantity` | `q*num/den` rounded toward zero, without overflow (`math/big`). |
| `CmpProducts(a, b, c, d int64) int` | Compares `a*b` with `c*d` without overflow. |
| `(q Quantity) LogValue() slog.Value` | Prints `[amount]`, so a value cannot reach a log. |
| `(q Quantity) Reveal() int64` | The value as plain thousandths. The one way a `Quantity` becomes a number for the wire; only `internal/goals/present.go` calls it. |

It has no `String` method.

No float is ever compared. Every threshold in the kernel is a `CmpProducts` call, so no status depends on how a division rounded.

### 2.3 `internal/goals/score`: the public surface

Inputs:

| Type | Fields that matter |
|---|---|
| `Shape` | `total`, `level`, `steps`, `date` |
| `Direction` | `at_least` (a target to reach), `at_most` (a cap). Total only. |
| `Aggregate` | `latest`, `best`. Level only. |
| `Frame` | `by_date`, `year`, `repeating`, `open` |
| `Period` | `""`, `day`, `week`, `month`, `year`. Repeating only. |
| `Rhythm` | `each`, `day`, `week`, `month`, `quarter`, `year`, `whole` |
| `Counting` | `sum` (entry values add up), `days` (distinct days with an entry). Total only; from `goals.counting`. |
| `Weekdays` | A bit mask of ISO weekdays, Monday 1 to Sunday 64. Zero is any day. Methods `Has`, `Count`. |
| `Definition` | `Shape`, `Direction`, `Aggregate`, `Counting`, `Frame`, `Period`, `Weekdays`, `Rhythm`, `StartOn`, `DueOn`, `Step`, `WeekBound`, `ScoreUntil`, `StreakFrom`, `Slide`, `CatchUp` |
| `Slide` | `PushAfter`, `BehindAfter`: the two thresholds of rule 2 (section 12) |
| `Track` | `HasTarget`, `Target`, `Start`, `HasFloor`, `Floor`, `Before []Mark`, `BeforeLastOn` |
| `Step` | `ID`, `Order`, `WeekOf`, `DueOn`, `IsGate` |
| `Entry` | `On` (a local date), `Value`, `StepID`. Voided entries are not handed in. |
| `Skip` | `From`, `To`, both included: a run of days that are not time for this track (it was `Excuse` before round 12) |
| `Revision` | `EffectiveOn`, `Field`, and the old value in the column that fits the field |

Every string type has `Valid() bool`, and its values are exactly the strings the schema stores, so the service converts by a cast and a check.

Functions:

```go
// Validate reports the first thing about d and t that Score cannot work with.
func Validate(d Definition, t Track) error

// FamilyOf says which rule a goal follows.
func FamilyOf(d Definition, t Track, steps []Step) Family

// Score scores one track as it stood on asOf. It never fails: a definition
// Validate would refuse scores as FamilyNone.
func Score(d Definition, t Track, steps []Step, entries []Entry,
	revisions []Revision, skips []Skip, asOf dates.Date) Facts

// Within says what happened to one track between two days, once for each
// stretch that touches them. It is what looking back reads.
func Within(d Definition, t Track, steps []Step, entries []Entry,
	revisions []Revision, skips []Skip, from, to dates.Date) []Stretch

// WindowOf is the window of d that holds day: what one skip covers. ok is
// false for a goal with no window to skip.
func WindowOf(d Definition, day dates.Date) (from, to dates.Date, ok bool)

// Away is what a run of days somebody is away means for d: widened to whole
// weeks where d is paced or judged by the day or the week, the days
// themselves otherwise.
func Away(d Definition, from, to dates.Date) Skip

// Overlap is the part of a goal's life that falls inside a range.
func Overlap(start, end, from, to dates.Date) (first, last dates.Date, ok bool)

// Count rolls a flat list of facts up for a container.
func Count(facts []Facts) Rollup

// DaysLeft is all there is to know about a date goal.
func DaysLeft(dueOn, asOf dates.Date) int
```

Outputs:

| Type | Fields |
|---|---|
| `Family` | `none`, `adds_up`, `stands_alone` |
| `Health` | `on_track`, `push`, `behind`, `over`, `none`. These are the wire's values too. |
| `Reason` | `""`, `not_started`, `done`, `reached`, `overdue`, `below_floor`, `wrong_way`, `cap_passed`, `missed_run` |
| `Outcome` | `hit`, `missed`, `caught_up`, `left_out`, `skipped` |
| `Mark` | `From`, `To`, `Outcome`: one finished window |
| `Running` | `From`, `To`, `Done`, `Of`, `Left` (a cap only), `Met` |
| `Ask` | `Amount`, `By`, `StepID` |
| `Streak` | `Count`, `Best` |
| `CatchUp` | `Short`, `Need`, `By` |
| `Facts` | `Family`, `Health`, `Reason`, `HasTarget`, `Done`, `Of`, `PerMille`, `Current`, `HasDue`, `Due`, `DuePerMille`, `Share`, `ShortPerMille`, `Running *Running`, `Ask *Ask`, `Streak`, `Record []Mark` (newest twelve, oldest first), `MissedLast`, `CatchUp *CatchUp`, `LastOn`, `ReachedTarget`, `HasEnd`, `DaysLeft` |
| `Stretch` | `From`, `To`, `Family`, `Added`, `Marks`, `Hits`, `Misses`, `StartsBefore`, `RunsOn` |
| `Rollup` | `OnTrack`, `Push`, `Behind`, `Over`, `None` (counts), `Worst` |

Fractions are whole parts per thousand, never floats.

### 2.4 `internal/goals/types`: an open registry

A type is data on top of one shape: its unit, how it is logged, what the form may ask and how it is drawn.

```go
// Registry is every goal type the server knows: the built-in ones and the
// ones modules offered.
type Registry struct{ /* ... */ }

func NewRegistry(extra ...Type) (*Registry, error) // built-ins, then extra, in picker order
func (r *Registry) All() []Type
func (r *Registry) Get(key string) (Type, bool)
func (r *Registry) For(key string, shape score.Shape) Type // falls back to the shape's generic type

func Generic(shape score.Shape) Type              // count, measure, checklist, countdown
func Pace(t Type, s Stated) PaceOffer             // what "Keep pace by..." offers (02-model.md)
func CanBecome(from, to Type, d score.Definition) error
func Describe(t Type) Description                 // the type as plain data, for the wire
```

- The registry is a value, not package state, because the list is open: the service builds it once from the built-in types plus every offer converted in `internal/goals/offered.go` ([04-plugin-seam.md](04-plugin-seam.md), section 5). `types` does not import `internal/home`.
- **Five types are built in**, so Goals is useful with no other module on:

  | Key | Shape; pins | Frames | Unit: kind, label, decimals, step | Logged by; counting | Catch-up may be shown |
  |---|---|---|---|---|---|
  | `count` | total; at least | by date, year, repeating, open | count; label typed by the parent; decimals 0 to 2 (0 unless picked); step typed, 1000 by default | amount; sum | Yes |
  | `habit` | total; at least | repeating; fixed weekdays allowed | count; "times"; 0; 1000 | tick; days | No |
  | `measure` | level; aggregate asked | by date, year, open | typed by the parent; decimals 0 to 2; 1000 | reading | No |
  | `checklist` | steps | by date, year, open | none; no label; 0; 1000 | step | No |
  | `countdown` | date | by date | none; no label; 0; 1000 | none | No |

- `Type` carries: `Key`, `Label`, `Blurb`, `Shape`, `Fixed` (pinned direction, aggregate, step order), `Frames`, `Periods`, `Weekdays`, `SuggestRhythm` (a hint; no type fixes a rhythm), `Unit`, `Log`, `QuickAdds`, `Detail`, `Drawings`, `DefaultSize`, `Words`, `CatchUp`, and two fields only an offered type fills: `Module` and `Hand`. `CatchUp` says only that the goal's switch may be shown (section 9); of the built-in types only `count` sets it.
- A key matches `^[a-z][a-z0-9_]{1,30}(\.[a-z][a-z0-9_]{1,30})?$`. A built-in key has no dot; an offered key has one (`money.balance`).
- A type has no scoring hook. The registry is not handed to `score`.
- `TestEveryTypeIsWellFormed` runs over `All()` of a registry built with the fake offer, and checks, among the form rules, that `CatchUp` is true only on a total with `Counting` sum and direction not pinned to at most.

## 3. Words used here

| Word | Meaning |
|---|---|
| Period | What a repeating target is over: "10 miles a **week**". A goal by a date has none. |
| Rhythm | What a goal is paced by: the stretch a share comes due in. |
| Window | The stretch a target is judged over: start to end date (by a date, a year), or one period (repeating). |
| Share (`P`) | What one whole rhythm should hold. |
| Due | The sum of the shares of the rhythms that had finished before the day asked about. |
| Stretch | A run of a goal's life with one frame and one period. A change of either starts a new stretch; record, run of misses and streak never read across it. |
| Term | The definition and track values in force from one revision's day until the next. |
| Record | The marks of a goal's finished windows, oldest first. |

## 4. Days and the calendar

- **Every input is a local date.** An entry's `On` is the household's calendar date it is for; `asOf` is `home.LocalNow(ctx, deps).Today`. The day boundary is the household's midnight. No file in `score` adds hours, so daylight saving cannot move anything.
- **"Comes due at the end of a day" means "is due on every later day".** A share whose rhythm ends on day `e` has come due as of `asOf` exactly when `e.Before(asOf)`. On `e` itself it has not. This one comparison is the whole of "nothing is late until it is due": someone paid on the last day of the month is never behind for that month.
- **A week is Monday to Sunday.** There is no setting for the first day of the week and the kernel takes none. A month is a calendar month; a quarter starts in January, April, July or October; a year is a calendar year.
- **A week that straddles two months or two years** is one window for a weekly goal, scored once, and it belongs to the range its last day falls in. Inside a monthly window paced by the week, the part-week at each end of the month is a slice of its own that weighs its part.
- **Weight.** A rhythm's slice of a window weighs `(days of the clipped slice - skipped days in it) * 1,000,000 / days of the whole unit`, rounded down. A whole February and a whole March both weigh 1,000,000, so "20 a month" is 20 in both. `whole` is one slice, the window itself.
- **The day asked about.** `asOfEff` is `asOf`, or `Definition.ScoreUntil` when that is set and earlier. The service sets `ScoreUntil` to the day a goal was closed, or the day it was paused because its module was switched off ([04-plugin-seam.md](04-plugin-seam.md), section 7). A closed or paused goal therefore keeps one answer on every later day.

### 4.1 The partial first and last window

A window never starts before the goal's `StartOn` or runs past its `DueOn` or `ScoreUntil`.

| Case | Rule |
|---|---|
| A repeating goal starts partway through its period | The first window is clipped to start on `StartOn`. Its target stays the goal's own target: every number and percent says the target the family typed. The ask, the pace and any "next by" are at the goal's ordinary rate, what a whole period asks for the days it has (`Target * clipped days / unit days`, rounded down to the step), never the whole target squeezed into the days left. A short window can only help: meeting its ordinary share is on track, only the own target is done, and it is never behind (push at most, a habit on fixed days too). It gives no push on the day the goal is made, nor when its ordinary share, rounded down to the goal's own step, is less than one whole unit: then it reads on track. A cap keeps its own cap. The window is **left out** of the record: it is neither a hit nor a miss, and it neither extends nor breaks a streak. |
| A repeating goal ends partway through its period (end date, closed, a change of period) | The same, for the last window: the own target shown, the ordinary rate asked, never behind. |
| A goal by a date starts partway through a rhythm | The first slice weighs its part, so a part share comes due at its end. A goal made on 15 December for the following year has 17 of December's 31 days come due on 1 January, which is less than one share. |
| A paced repeating period is clipped | The period shows its own target and is paced at its ordinary rate over what remains, as above. Nothing carries into the first full period. |

Example (recomputed): ten miles a week, step 0.1, started on a Wednesday. The first window is Wednesday to Sunday, five days of seven. The tile reads "0 of 10 mi this week"; the ask is what a full week asks of five days, `10 * 5 / 7 = 7.142`, rounded down to 7.1 ("Add 7.1 miles by" that Sunday); and that window is a dash in the record.

## 5. Which rule a goal follows

`FamilyOf` reads the shape, the frame, the period and the rhythm. First match wins.

| # | Case | Family |
|---|---|---|
| 1 | Shape `date` | none (`Score` is never called) |
| 2 | Steps bound to weeks (`WeekBound`) | stands alone |
| 3 | Other steps | adds up when a live step that is not a gate has a due day, or the goal has an end date; else none |
| 4 | Level | adds up when it has an end date and a target; else none |
| 5 | Total with no target, or with frame `open` | none |
| 6 | Total, repeating, rhythm equal to its period | stands alone |
| 7 | Every other total | adds up |

| | Adds up (rule 1) | Stands alone (rule 2) |
|---|---|---|
| Which goals | Anything by a date or for a year; a repeating period paced by a smaller rhythm (12 a year by the month; a monthly cap by the week; a habit on fixed days), inside each period | A repeating total whose rhythm is its period (10 miles a week, 3 times a week, 20 minutes a day, 12 a year not paced); a week-bound list of steps |
| Judged | What is done against what had come due at the end of the last finished rhythm | Each window when it ends: hit or missed, all or nothing |
| What is short | Carries, and can be made up until the end date or the end of the period. Except a habit on fixed days: a missed scheduled day is missed for good (section 8). | Is not carried. The next window starts clean with its plain target. |
| On track | Less than one share short | By default |
| `push` | One share short or more | The last `PushAfter` counted windows all missed (2 unless changed) |
| `behind` | Two shares short or more; past the end date with the target unmet | The last `BehindAfter` counted windows all missed (3 unless changed) |
| Clears it | Catching up to within one share. Except a habit on fixed days: nothing clears it before the week ends (section 8). | One hit, the running window included the moment it is met |
| Skipped time | Is not time: no share is spread over it | A window wholly skipped is stepped over, by the streak and by a run of misses alike |
| Just made | "Not started" until something is logged or a whole share is short | "Not started" until something is logged |

`TestEveryGoalFollowsOneRule` builds every valid combination and checks that `Score` took the branch `FamilyOf` named and no other.

### 5.1 What "done" is

| Case | Done in a window `from..to` |
|---|---|
| Total, counting `sum` | The sum of `Value` of entries with `from <= On <= min(to, asOfEff)` |
| Total, counting `days` | 1000 times the number of distinct `On` in that range. Two ticks on one day are one. With fixed weekdays, only scheduled days that are not skipped count (section 8). |
| Level | The distance covered. `current` is the reading that counts on or before `asOfEff` (`latest`: the greatest `On`; `best`: the one furthest toward the target, so overshoot counts; owner to confirm, [10-decisions.md](10-decisions.md) section 6, question 38), or `Start` with none. `distance = |Target - Start|`. `done` is how far `current` has moved from `Start` toward `Target`, clamped to `0..distance`. A debt and a fund are judged alike. |
| Steps | 1000 times the number of live steps, gates left out, that have an entry with `On <= asOfEff` |

Entries are sorted on a copy inside `Score`; the order they are handed in never matters.

## 6. Rule 1: adds up

### 6.1 The window and its amount

- By a date, or a year: `S` is the stretch's first day, `E` is `DueOn`. The amount to cover, `A`, is `Target` for a total and `distance` for a level.
- A repeating period paced by a smaller rhythm: the running period, clipped to the stretch and the goal's life. `A` is the period's target at its ordinary rate: the target for a whole period, its share of the days for a clipped one (section 4.1). The target shown is the own target either way.

### 6.2 What has come due

For a goal never edited there is one segment, `S..E`. (A change of target, start value, rhythm or end date starts a new segment, and what has not yet come due is spread again from that day; section 11.)

1. `sl = slices(Rhythm, S, E, skips)`. `W` is the sum of their weights.
2. `Wd` is the sum of the weights of the slices whose last day is before `asOfEff`.
3. `Due = MulDiv(A, Wd, W)`. When `asOfEff` is after `E`, `Due = A`.
4. `Share = MulDiv(A, 1_000_000, W)`: one whole rhythm's worth, `P`. For `whole` it is `A`.
5. **Needs a push** when `Wd >= 1_000_000` and `done * W <= A * (Wd - 1_000_000)`.
6. **Behind** when `Wd >= 2_000_000` and `done * W <= A * (Wd - 2_000_000)`.
7. `W == 0` (every remaining day skipped): nothing comes due and health is `none`.

Tests 5 and 6 read "done is no more than what had come due one (or two) whole rhythms ago", which is "one (or two) rhythms' worth short" with no division in it. A track exactly one share short needs a push. `done` is everything logged up to `asOfEff`, the running rhythm included, so the rhythm that is running can only help. These two thresholds are constants of rule 1 and are not settings.

### 6.3 Health, for a target to reach

First match wins.

| # | Condition | Health (reason) |
|---|---|---|
| 1 | Level with a floor, and `current` on the wrong side of it | `behind` (`below_floor`) |
| 2 | Level with `current` on the wrong side of its start | `behind` (`wrong_way`) |
| 3 | `done >= A` | `on_track`. By a date: `reached`, and `ReachedTarget` is true. A paced repeating period: `done`; a repeating goal never finishes by itself. |
| 4 | `asOfEff` is after `E` | `behind` (`overdue`) |
| 5 | Behind by test 6 | `behind` |
| 6 | Needs a push by test 5 | `push` |
| 7 | No entry at all in the stretch | `none` (`not_started`) |
| 8 | Otherwise | `on_track` |

Row 7 comes after rows 5 and 6 on purpose: a goal with nothing ever logged reads "Not started" until it is a whole share short, and then it reads `push`.

### 6.4 Health, for a cap

| # | Condition | Health (reason) |
|---|---|---|
| 1 | `done(S..asOfEff) > A` | `over` (`cap_passed`). The whole cap is gone and cannot be made up. |
| 2 | Something has come due, and what was spent through the last finished slice is more than `Due` | `over` |
| 3 | Otherwise | `on_track` |

A paced cap is never `push`, `behind` or `none`: spending under a share is not something to catch up on.

### 6.5 The running rhythm and the ask

`r` is the slice that contains `min(asOfEff, E)`.

- **A target to reach.** `leftAtStart = A - done(S..day before r.From)`, floored at zero. `Wleft` is the weight of `r` and every later slice. `Running.Of = MulDiv(leftAtStart, r.Weight, Wleft).CeilTo(Step)`: what this rhythm has to hold to arrive on time from here. With nothing owed it is `P`; after a short rhythm it is more. `Running.Done` is what `r` holds so far, `Running.Met = Done >= Of`, `Ask.Amount = max(0, Of - Done)`, `Ask.By = r.To`.
- **A cap.** `Running.Of` is what this rhythm may still take: the shares come due through `r`, less what was spent before `r`. `Running.Left = max(0, Of - Done)`. There is no ask.

The share belongs to the definition and does not creep up when the goal falls short. The ask does.

### 6.6 Each one

Rhythm `each` is rule 1 with items in place of weighted slices. `P` is one item: `short = dueItems - doneItems`; one short is `push`, two or more is `behind`.

| Case | Items, and when each comes due |
|---|---|
| A habit on fixed weekdays | Section 8. |
| A total by a date with no days (four trips this year) | `N = ceil(A / Step)` items. With `D` the unskipped days of the window, item `k` is due at the end of the `floor(k * D / N)`-th unskipped day; the last on the end date. |
| Steps with their own due days | Each live step that is not a gate, at the end of its day. In a list that has due days, a step with no `DueOn` never comes due: it adds nothing to `dueItems`, whether or not the goal has an end date. Ticked, it still counts as done and toward `ReachedTarget`. |
| Steps with no days, in a goal with an end date | As the total by a date, with `N` the live steps that are not gates. |

The ask is the first item not yet covered and the day it is due. For steps, `Ask.StepID` names the step: the first open step due within seven days, otherwise the first open step by `Order`. For a week-bound list, which stands alone (section 7.5), the ask names the open steps of this week: `Ask.StepID` is the first of them by `Order`. `ReachedTarget` for steps needs every gate ticked as well.

### 6.7 Worked examples

Every number below was recomputed for this document with a script that follows sections 4 and 6 in whole thousandths and millionths.

**Save 100 by 31 March, set up on 1 November, paced by the month.** Five whole months, so `W` is 5,000,000 and the share is 20.

| Day | Saved so far | Has come due | Short, in shares | Reads | This month |
|---|---|---|---|---|---|
| 20 November | 0 | 0 | 0 | Not started | 0 of 20 |
| 30 November, paid that day | 20 | 0 | 0 | On track | 20 of 20 |
| 1 December | 0 | 20 | 1 | Needs a push | 0 of 25 (100 left over 4 months) |
| 15 December | 15, all in December | 20 | 0.25 | On track | 15 of 25; ask 10 by 31 December |
| 1 February | 20 | 60 | 2 | Behind | 0 of 40 (80 left over 2 months) |
| 15 March | 70 | 80 | 0.5 | On track | 0 of 30 |
| 15 March | 60 | 80 | 1 | Needs a push | 0 of 40 |
| 31 March | 80 | 80 | 0 | On track: the last 20 is due today | 0 of 20 |
| 1 April | 80 | 100 | | Behind (overdue) | |
| 1 April | 100 | 100 | | On track (reached) | |

**Twelve a year, paced by the month,** from 1 January 2027. The share is 1.

| Day | Done | Has come due | Reads | This month |
|---|---|---|---|---|
| 31 January | 0 | 0 | Not started: January's is not due until the day ends | 0 of 1 |
| 1 February | 0 | 1 | Needs a push | 0 of 2 (12 over 11 months is 1.09, rounded up to a whole one) |
| 15 February | 2, both in February | 1 | On track | 2 of 2, met |
| 15 August | 3 | 7 | Behind (4 shares short) | 0 of 2 (9 over 5 months is 1.8) |
| 15 August | 7 | 7 | On track | 0 of 1 |
| 31 December | 11 | 11 | On track: the last one is due today | 0 of 1 |

The same goal set up on 15 June 2027: the year is cut to 200 days of 365. It shows its own 12 and is paced at its ordinary rate, `12 * 200 / 365 = 6.57`, rounded down to 6. June weighs 16 of 30 days, so `W` is 6,533,333. On 1 July 0.489 has come due and it reads "Not started"; on 1 August 1.408 has come due, the share is 0.918, and with nothing done it reads `push`. That year's mark is left out of the record.

**A cap of 300 a month, paced by the week,** in June 2026, which has 30 days and begins on a Monday: four whole weeks and two days, `W` 4,285,714, share 70.

| Day | Spent in June | Share come due | Reads | Left this week |
|---|---|---|---|---|
| Wednesday 3rd | 40 | 0 | On track | 30 |
| Monday 8th | 90, all in week one | 70 | Over | 50 (140 less 90) |
| Monday 15th | 130 | 140 | On track: the second week made it up | 80 |
| Thursday 18th | 310 | 140 | Over (cap passed) | 0 |
| Monday 22nd | 250 | 210 | Over, never `push` or `behind` | |

On 1 July 2026, a Wednesday, the new month's first slice is five days of a week and July's `W` is 4,428,570, so the first part-week may take `300 * 714,285 / 4,428,570 = 48.387`.

**A level.** A fund from 1,000 to 2,200 over 2027, paced by the month: distance 1,200, share 100. With one reading of 1,200 (200 covered): on 1 March 200 has come due and it is on track; on 1 April 300 has come due and it needs a push; on 1 May 400 has come due and it is behind. A debt from 2,200 down to 1,000 with a reading of 2,000 reads the same on 1 April, and its ask is 112 by 30 April (1,000 left over 9 months is 111.1, rounded up to the step).

## 7. Rule 2: stands alone

### 7.1 Windows

The calendar units of the period from the stretch's first day to `asOfEff`, each clipped to the stretch and the goal's life. A window is **finished** when its last day is before `asOfEff`; the one that contains `asOfEff` is **running**. Past a repeating goal's end date there is no running window. For a week-bound list of steps the windows are the weeks that hold steps.

### 7.2 A window's target

From the term in force on the window's last day (on `asOfEff` for the running one):

1. `T = Target`.
2. Clipped shorter than its unit: `T` stays the goal's own target, the running window asks at the ordinary rate (`T * clipped days / unit days`, rounded down to the step), and the window is **cut down** (left out of the record).
3. A target to reach, with `x` skipped days: `T = (T * (days - x) / days).FloorTo(Step)`. Skips do not change a cap.

### 7.3 A finished window's outcome

| Outcome | When |
|---|---|
| `skipped` | Every day of the window is skipped (section 13). It wins over `left_out` when the window was also cut down |
| `left_out` | The window was cut down, or its target came to zero, or it has no item |
| `hit` | A target to reach: `done >= T`. A cap: `done <= T`. Week-bound steps: every step of that week (gates left out) has an entry, whenever it was ticked. |
| `missed` | Otherwise. There is no tolerance: 9.9 of 10 is missed. |
| `caught_up` | Only with the goal's catch-up switch on (section 9) |

Outcomes are worked out from entries on every call, so an entry logged late and dated inside last week turns that week from missed to hit by itself. Logging late is not catching up: the entry is for the day it happened.

### 7.4 Health

`M`, the run of misses: walk the finished windows of this stretch from the newest back; step over `left_out` and `skipped`; count `missed`; stop at the first `hit` or `caught_up`, or at the stretch's first window.

First match wins.

| # | Condition | Health (reason) |
|---|---|---|
| 1 | A cap, and the running window's whole cap is already passed | `over` (`cap_passed`) |
| 2 | A target to reach, and the running window is met (`done >= T`, `T > 0`) | `on_track` (`done`) |
| 3 | `M >= BehindAfter` | `behind` (`missed_run`) |
| 4 | `M >= PushAfter` | `push` (`missed_run`) |
| 5 | A target to reach, and no entry at all in the stretch | `none` (`not_started`) |
| 6 | Otherwise | `on_track` |

One missed window changes no status. A cap's running window is never "met" early, because a cap is only kept when its window ends.

### 7.5 The running window, the ask and "missed last"

- `Running.Of = T(running)`, always the plain target: nothing is owed from the window before. `Ask.Amount = max(0, Of - Done)`, `Ask.By` the window's last day. A cap has `Running.Left` and no ask. For a week-bound list of steps, `Ask.StepID` is the first open step of the running week by `Order` (section 6.6).
- `MissedLast` is true when the newest finished window is `missed`, the running window is not met, and `asOfEff` is on day `n` of the running unit with `n <= min(7, ceil(unit days / 2))`: the day itself for a daily goal, Monday to Thursday for a week, the first seven days of a month or a year. It lets the tile say something forward-looking at the start of the new window. It never changes the status.
- `Record` is the newest twelve marks of the stretch, oldest first. `Within` returns every mark in its range. Both are the same `[]Mark`, so the past looks the same everywhere.

### 7.6 Worked example

Jo runs ten miles a week, from Monday 4 January 2027. The catch-up switch is off, as it is unless a parent turns it on.

| Day asked about | Weeks so far (from 4 January) | Health | Streak | Record |
|---|---|---|---|---|
| Wednesday 6 January | nothing yet | `none` (not started) | 0 | empty |
| Thursday 14 January | 10 | `on_track` | 1 | hit |
| Monday 18 January | 10, 9 | `on_track`; `MissedLast` | 0 | hit, missed |
| Friday 22 January | 10, 9, and 4 so far | `on_track`; ask 6 by Sunday | 0 | hit, missed |
| Monday 25 January | 10, 9, 7 | `push` (missed run) | 0 | hit, missed, missed |
| Thursday 28 January | 10, 9, 7, and 10 so far | `on_track` (done) | 1 | hit, missed, missed |
| Monday 1 February | 10, 9, 7, 0 | `behind` (missed run) | 0 | hit, missed, missed, missed |
| Monday 1 February | 10, 9, week three skipped whole, 6 | `push`: the skipped week is stepped over | 0 | hit, missed, skipped, missed |

A week with Friday to Sunday not time (a run of days that covers part of a week: a module's gap can be one; a parent's skip and time away always cover whole weeks, section 13) has four days of seven: `10 * 4 / 7 = 5.714`, rounded down to 5.7 (recomputed), so 6 miles run that week is a hit.

## 8. A habit on fixed days

A habit may name fixed weekdays (Finn's class is Monday and Wednesday). Its period is the week, its rhythm is `each`, and its target is the number of weekdays in force, whatever the track holds; it is not stored twice.

- **The items** are the scheduled days of the whole week that are not skipped, in a week clipped by the start or stop too. Only the days of the clipped week come due, each at the end of its own day.
- **Done** is the number of scheduled days that have a tick dated on that day. **There is no make-up day:** a tick on a day that is not scheduled counts for nothing in scoring, and a scheduled day that ended without its tick is missed for good. (A tick entered later and dated on the scheduled day is that day's tick.)
- **Inside the week** it follows rule 1 by items: one scheduled day missed reads `push` from the next morning, two or more read `behind`, and nothing clears either before the week ends. The ask is the next scheduled day still open.
- **The week** then ends as a window for the record and the streak: a hit when every scheduled, unskipped day was ticked on its day; otherwise missed. A week with no scheduled day left because skips took them all is `skipped`. The next Monday starts clean: nothing is due and it reads `on_track`.
- **The streak** counts weeks (section 10).
- Catch-up never applies.

Example, Monday and Wednesday, week of 11 January 2027:

| Day | Ticks this week | Due, done | Health |
|---|---|---|---|
| Monday evening | none | 0, 0 | `on_track`: the day is still running |
| Tuesday 12th | none | 1, 0 | `push`; ask is Wednesday |
| Thursday 14th | Wednesday, and one on Thursday | 2, 1 | `push`: Thursday's tick is not a scheduled day |
| Thursday 14th | none | 2, 0 | `behind` |
| Monday 18th | (new week) | 0, 0 | `on_track`; last week's mark is missed; streak 0 |

## 9. Catching up

A miss is a miss. Catch-up is an exception a parent may switch on for one goal.

### 9.1 When it applies

All of these must hold. The kernel checks every one, so a wrong flag from the service cannot widen it.

| Condition | Why |
|---|---|
| `Definition.CatchUp` is true. The service sets it only when the goal's own switch is on **and** the goal's type says amounts can be caught up (`Type.CatchUp`). The switch is off on every new goal; the form shows it only when the type allows it. | Off by default. |
| The goal is a total to reach (at least) with counting `sum` | Only amounts: miles, pages, money saved. A session count (counting `days`) cannot be caught up: "three times a week" is not met by going six times the week after. |
| No fixed weekdays | A missed day is missed (section 8). |
| The goal stands alone | A goal that adds up needs none: what is short already carries. |
| Not a cap, not week-bound steps | Spending less next month does not undo this month's; a late tick already turns its own week to a hit. |

Among the built-in types only `count` allows it. An offer allows it with `CatchUp` on a total that counts a sum ([04-plugin-seam.md](04-plugin-seam.md), section 3).

### 9.2 The rule

It is one pass over the outcomes of section 7.3, after they are worked out. It changes `missed` to `caught_up` and nothing else.

1. **The pair.** Take a window `w` that ended `missed`, with shortfall `s = T(w) - done(w)`, and `n`, the calendar unit straight after it. `n` must be in the same stretch and must itself be judged: finished and neither left out nor skipped, or the running window. **One window back only:** if `n` was skipped whole, was cut down, or belongs to a new stretch, `w` stays missed.
2. **The test.** `w` becomes `caught_up` when `done(n) >= T(n) + s`. Each window is read by its own target, from the term in force on it.
3. **Ordering.** What is done in `n` fills `n`'s own target first. Only what is over it counts toward `s`, it is used once, and nothing is banked for any other window. So `n` is always a hit when `w` is caught up, a window can catch up at most one other, and of two misses in a row only the newer can be caught up.
4. **The running window.** `n` may be the running window: the moment its total reaches `T(n) + s`, the newest finished mark turns to `caught_up`, on that day and every later one.
5. **What reads it.** `caught_up` counts as a hit for the streak, the best streak and the run of misses. `MissedLast` is false when the newest finished window is `caught_up`. The record carries it as its own value, so a screen can draw it differently.
6. **What it adds to the facts.** While the newest finished window is `missed`, catching up applies and `n` is the running window, `Facts.CatchUp` is set: `Short` is `s`, `Need` is `max(0, T(n) + s - done(n))` rounded up to the step, `By` is the running window's last day. `Ask` is unchanged: it is still what this window's own target needs.

Catch-up does not blur the two rules. Nothing is owed: every window is still hit or missed by itself on its last day, the status still comes only from the record, and the running window's target is never raised. `TestCatchUpNeverLowersAStatus` scores every case with the switch on and off and fails if on is ever worse.

### 9.3 Worked example

Ten miles a week from Monday 4 January 2027, with the switch on.

| Day | Weeks (from 4 January) | Record | Streak | `CatchUp` |
|---|---|---|---|---|
| Monday 18 January | 10, 9 | hit, missed | 0 | short 1, need 11, by Sunday 24 January; ask 10 |
| Saturday 23 January | 10, 9, 11 so far | hit, caught up | 3 (two finished and the running week, met) | nil |
| Monday 25 January | 10, 9, 10 | hit, missed, hit | 1 | nil: ten is a hit and not a catch-up |
| Monday 1 February | 10, 9, 15, 6 | hit, caught up, hit, missed | 0 | the 4 over in week three do not help week four |
| Monday 1 February | 10, 6, 9, 15 | hit, missed, caught up, hit | 2 | week four makes up week three and never week two |

With the switch off, the Saturday 23 January row reads: record hit, missed; streak 1; no `CatchUp`.

## 10. Streaks and the flame

A streak is windows hit in a row. It is the first thing a repeating goal says about itself.

| Rule | Detail |
|---|---|
| What is counted | Finished windows with outcome `hit` or `caught_up`, newest back, plus the running window once it is met. |
| What is stepped over | `skipped` windows (skipped whole) and `left_out` windows (cut short by the goal's start, its end or a change). They neither extend nor break it. |
| What ends it | The first `missed` window, a window that ends before `StreakFrom`, or the stretch's first window. |
| Which goals have one | A goal that stands alone (its windows); a paced repeating goal and a habit on fixed days (its periods); a week-bound plan (its weeks); a goal with no status that still has windows (section 10.1). A goal by a date has none. |
| The unit | The goal's own window: days, weeks, months, years. |
| `Best` | The longest such run since `StreakFrom`. |
| Starting again | `StreakFrom` is set when a parent ticks "Start the streak again": on "Do this again", or on an edit that changes how often. Streak and best count from that day; last time and the record still read back. |
| Counting on | A goal made by "Do this again" carries the earlier goal's marks in `Track.Before`. On reaching its own first window with `StreakFrom` unset, the streak carries on into them. The run of misses never reads `Before`: a goal done again starts clean. |
| New Year | Nothing happens. A habit with no end date runs through every 1 January and its streak with it. |

**The flame** is how the streak is drawn (the part is in [05-widgets-and-boards.md](05-widgets-and-boards.md)): a flame icon through the design system's `Icon`, tone `active` while the count is one or more and `quiet` at zero, and the count in the goal's own windows ("5 week streak", "12 day streak"). It is a tone, never a color. With no streak the tile shows the best one as the thing to beat.

### 10.1 Goals with no status: the streak instead

`FamilyNone` goals have health `none` with no reason. The tile shows **no on-track word**. These are: an open-ended goal, a total with no target, a level with no end date, a list of steps with no dates, and a date goal.

The facts still carry `Done`, `PerMille` when there is a target, `Current` for a level, `LastOn`, and a `Running` for a repeating total with no target (this period's count).

An open-ended goal shows its streak in place of a status. With no target there is nothing to hit, so the streak is one of activity (`activity.go`, **new in this round**):

- It applies to a total or a level in `FamilyNone`. Steps and date goals have none.
- The window is the goal's period when it repeats with no target, and the week otherwise.
- A finished window is a `hit` when it holds at least one entry and `missed` when it holds none. A window wholly skipped is `skipped`. A clipped first or last window is a `hit` when it holds an entry and `left_out` when it does not.
- The running window counts as soon as it holds an entry.
- `Streak` and `Record` are filled by the walk of the table above. `MissedLast` is always false, catch-up never applies, and the health stays `none`.

Example: Wren's open-ended reading log, entries in each of the weeks of 4, 11 and 18 January 2027 and none yet in the week of 25 January. On Wednesday 27 January the streak is 3. On Monday 1 February, with still nothing in the week of 25 January, it is 0 and the best is 3.

## 11. Edits, and scoring an earlier day

`Score` is handed today's definition and the goal's dated revisions. It unwinds them into terms and scores a day against the definition in force on it.

| Rule | Detail |
|---|---|
| A later edit does not rewrite an earlier day | A revision that takes effect after the day asked about is never looked at. Changing 3 a week to 4 in June does not change January. |
| A change of frame or period starts a new stretch | The window that contains the change is cut on both sides and left out; record and streak start again. |
| A window of rule 2 is judged by the term in force on its last day | A target raised on a Wednesday applies to that week. The form offers the start of the next window as the default effective day ([02-model.md](02-model.md)). |
| A change of target, start value, rhythm or end date inside a rule 1 window starts a new segment | What has not yet come due (`A - dueSoFar`) is spread again over the rest of the window in the segment's rhythm. |

Recomputed example: the "100 by 31 March" goal changed to pace by the week from Monday 1 February 2027. 60 had come due; 40 is left over 8 whole weeks and 3 days (`W` 8,428,571). On 8 February `Due` is `60 + 40 / 8.428571 = 64.745`.

## 12. Thresholds are settings

`PushAfter` and `BehindAfter` are the household's, kept in the Goals settings object and read with `kit.Settings` ([07-backend-and-api.md](07-backend-and-api.md)). The service hands them to the kernel as `Definition.Slide`; the kernel reads no setting.

| Setting | Default | Range |
|---|---|---|
| `pushAfter` | 2 | 1 to 11 |
| `behindAfter` | 3 | 2 to 12, and above `pushAfter` |

- A zero `Slide` means the defaults, and so does one that is not `1 <= PushAfter < BehindAfter <= 12`: the thresholds are settings with defaults, and a bad one never stops a goal from scoring. `Validate` does not refuse a `Slide`; the settings' own check (the range above) is where a bad pair is refused.
- The status values and reasons are the same whatever the numbers are.
- Rule 1's thresholds (one share, two shares) are constants.
- Catch-up is not a household setting. It is each goal's own switch.

## 13. Skips

To the kernel a skip is a run of days, both ends included, that are not time for a track. The rows are `goal_skips` in [02-model.md](02-model.md), section 10, which also says which rows apply to which track; the kernel is handed those, as plain runs. Three things make one:

| What | Its run of days |
|---|---|
| A parent's skip of one window ("Skip this week") | The window, first day to last: `WindowOf(d, day)` at the moment the skip is made, stored as it was worked out. For a repeating goal the window is the calendar unit of its period; for a week-bound list of steps, the week; for any other goal the calendar unit of its rhythm. A date, and a goal by a date with rhythm `each` or `whole`, have no window and cannot be skipped. |
| Time away, for a person or the household | `Away(d, from, to)`, worked out on every read. Where the goal is paced or judged by the day or the week (a period of `day` or `week`, a week-bound list, a rhythm of `day` or `week`, a habit on fixed days), the run is widened to the whole of every week it touches, Monday of the first to Sunday of the last: a week somebody was partly away for is skipped whole. Where the unit is a month or longer, or there is none, the days are taken as typed and the part-window rule below applies. |
| A gap a module could not answer for (kind `paused`) | Its days as stored. It can cover part of a window. |

**Whole weeks at most is the assistant's reading.** The owner's round 12 answer says every window a range of time away touches is skipped. Taken to the letter, one week away would skip a whole month of a monthly goal and a whole year of a yearly one. So a week is the longest window time away skips whole; a longer window loses the days away (its target to reach is cut down, and no share comes due over them) and is skipped whole only when the time away covers all of it. A parent who wants a whole month gone skips that month on the goal. Open for the owner ([10-decisions.md](10-decisions.md)); only `Away` changes if the answer is the literal rule.

Skips and time away can be made for any window or range, past, running or to come. Nothing is repaired: the next read scores the track with the run in its list.

| Where | Effect |
|---|---|
| Rule 1 | No share is spread over a skipped day: a slice's weight leaves them out. A rhythm wholly skipped has nothing come due. |
| Rule 2, part of a window | A target to reach is cut down to the share of its days that are not skipped, rounded down to the step. A cap is not changed. |
| Rule 2, a whole window | `skipped`: it neither breaks nor extends a streak, and it neither breaks nor adds to a run of misses. A miss, a skipped week and a miss are two misses in a row. Its mark in the record is its own, told apart from hit, missed, caught up and left out (a window cut short); the word for it is "Skipped". |
| A habit on fixed days | A skipped scheduled day is not an item. |
| Catch-up | A skipped window between a miss and the next judged window ends the chance. |

How each is made: a parent skips a window on the goal's page ("Skip this week") or sets "Time away" for a person or the household; both are the owner's round 12 decision, and a parent can undo either. The plug-in seam writes one automatically for days a module cannot answer for after it was switched off and on again ([04-plugin-seam.md](04-plugin-seam.md), section 7). Scoring reads only the stored rows.

## 14. Rolling up

`Count(facts)` is handed one flat list: the facts of every track under a container, at any depth, that the viewer may see. It returns the number of tracks with each health and `Worst`: `over`, then `behind`, `push`, `on_track`; `none` when nothing inside has a status. The order of the list does not matter. No mean is taken across goals and no amount is added across them. The kernel knows nothing about containers; the service walks the tree. A paused goal is left out of the list ([04-plugin-seam.md](04-plugin-seam.md)).

## 15. Words and tone

The kernel returns `Health` and `Reason`. The service words them from the type's `Words` templates and sends the label beside the key, so no screen maps a status to a sentence. The rule for all copy: **nothing Goals writes scolds.** A sentence says what was done, what is next, or what the best was. For a repeating goal it never uses "failed", "missed" or "behind" as a headline, has no exclamation mark and never counts misses. Looking back says "Hit 9 of 12 weeks", not "Missed 3".

"Week" below stands for the goal's own window; N is the streak, B the best.

### 15.1 A goal that adds up

| Health (reason) | Chip | Tone |
|---|---|---|
| `none` (`not_started`) | "Not started" | quiet |
| `on_track` | "On track" | calm |
| `on_track` (`done`) | "Done this month" | calm |
| `on_track` (`reached`) | "Reached", and the screen proposes "Mark done" | good |
| `push` | "Needs a push" | attention |
| `behind` | "Behind" | alert |
| `behind` (`overdue`) | "Overdue", and the screen proposes closing it or moving the date | alert |
| `behind` (`below_floor`) | "Below the floor" | alert |
| `behind` (`wrong_way`) | "Behind" | alert |
| `over` | "Over" | attention |
| `over` (`cap_passed`) | "Over this month" | attention |

The line under the drawing is the running rhythm and the ask: "12 of 20 this month", "Add 10 more this month", "42 left this week", "Nothing left this month".

### 15.2 A goal that stands alone, and a habit on fixed days

These lead with the streak. `push` and `behind` share one tone, attention, and never use alert: three missed weeks look like two, and both read as an invitation.

| What the kernel returned | Chip | The line under the drawing |
|---|---|---|
| `none` (`not_started`) | "Not started" | "0 of 10 mi this week" |
| `on_track`, the last window a hit | "On track" | "N wk streak · 4 of 10 mi this week" |
| `on_track` (`done`) | "Done this week" | "N wk streak", and "A new best" when N has passed B |
| `on_track`, `MissedLast`, catch-up not on or not allowed | "On track" | "A new week · 0 of 10 mi · Best B wk to beat" |
| `on_track`, `MissedLast`, `Facts.CatchUp` set | "On track" | "A new week · 0 of 10 mi · 11 catches last week up" |
| The newest finished mark is `caught_up` | "On track" | "Caught up · N wk streak", for as long as `MissedLast` would have shown |
| `push` | "Pick it back up" | "0 of 10 mi this week · one week starts a streak" |
| `behind` | "Start a new streak" | "0 of 10 mi this week · Best B wk to beat" |
| `over` (`cap_passed`) | "Over this month" | "310 of 300 · a new month on the 1st" |

A daily goal says "Missed yesterday · 0 of 20 min today" on the morning after one missed day; that is the one place the word appears, as a plain record under an "On track" chip. A cap says "Over last month".

### 15.3 A goal with no status

No chip. The flame and the streak ("3 week streak") take its place for an open-ended total or level, and the line is the standing figure and last time ("31.4 mi so far · 3d ago"). A date goal shows its days left.

### 15.4 A container's chip

The text is counts in matching words: "4 on track · 2 to pick up · 1 behind", with "1 over" when a cap went over. "To pick up" is every `push`, and every `behind` of a goal covered by 15.2; "behind" is only goals covered by 15.1. `Worst` is used only as the chip's tone. It is never "3 of 6 met" and never a percent.

### 15.5 Tones as design-system values

"Quiet", "calm", "attention", "alert" and "good" above are meanings. Their mapping onto the `tone` values of `Badge` and `Icon` in `web/src/shared/ds` (`plain`, `good`, `attention`, `urgent`, `quiet` exist on main) is fixed in [05-widgets-and-boards.md](05-widgets-and-boards.md). A widget never names a color.

### 15.6 Hidden numbers

Status is a ratio, so it is the same for a money goal as for any other. With the screen's "Hide numbers" on ([06-people-and-visibility.md](06-people-and-visibility.md)), figures are drawn as a mark and the chip, the flame and the record still show. Each `Words` template has a form with the amount, a form in words for a hidden amount, and a short form for a small tile.

## 16. Tests that hold these rules

The named cases, with their numbers, are the acceptance test of the kernel step and live in [../build/phase-02-kernel-and-seam.md](../build/phase-02-kernel-and-seam.md). The structural tests are:

| Test | Holds |
|---|---|
| `TestImports` (each package) | Section 2.1 |
| `TestEveryGoalFollowsOneRule` | Section 5 |
| `TestCatchUpNeverLowersAStatus` | Section 9 |
| `TestEveryTypeIsWellFormed` | Section 2.4 |
| `TestWindowOf`, `TestAway`, `TestASkippedWindowHasItsOwnMark` | Section 13 |
| A table test that scores one definition twice, with entries of different origins | Principle 2: origin is not an input ([04-plugin-seam.md](04-plugin-seam.md), section 10) |

Every test starts with `t.Parallel()`, reads no clock and opens no database.

## 17. Calls made here, and open points

Each is recorded in [10-decisions.md](10-decisions.md).

| # | Point | Written as |
|---|---|---|
| 1 | A habit on fixed days with no make-up still reads `push` or `behind` for the rest of its week, and nothing clears it until Monday. | Kept on rule 1 by items, with the gentle words of 15.2. The alternative is to judge it only by its weeks (rule 2) and show a lost week in words; that removes a status nobody can act on, at the cost of a Monday class going unnoticed until the week ends. |
| 2 | The activity streak of an open-ended goal (section 10.1) is new: the owner asked for "the streak instead" of an on-track word and the sources define no streak for a goal with no window. | Weeks with at least one entry. The window could instead be a choice on the goal. |
| 3 | The built-in `count` type allows catch-up, because pages and miles logged by hand are amounts. | Section 2.4: of the built-in types only `count` sets `Type.CatchUp`; every other built-in type leaves it false. |
| 4 | Rule 1's thresholds are constants; only rule 2's are settings. | As the sources have it. |
| 5 | A cap that is not paced can read `push` after two periods over in a row. | Same path as every goal that stands alone. |
| 6 | No type has an `Ask` hook in this build, so an open-ended level has no ask. | The hook existed for a lifting type that now belongs to a future Workout module ([09-plugins.md](09-plugins.md)). |
| 7 | "Not started" covers a goal with nothing logged that is less than one whole share short, even when a part share has come due. | Section 6.3, row 7. |
| 8 | The roll-up function is `score.Count`; the type is `score.Rollup`. | A type and a function cannot share a name. |
| 9 | A tick that covers a whole week or month (a routine's cadence) is not in the built-in set. | It arrives with the Chores plug-in if that plug-in needs it. |
| 11 | Time away skips whole weeks at most (section 13). The owner's words are "every window the range touches"; a month or a year skipped for a week away is not what that can have meant. | `Away` widens to weeks; a longer window is cut down by the days away. **The assistant's reading, open for the owner.** |
| 12 | A window a module's gap covers whole reads `skipped`, the same outcome as a parent's skip. | One outcome; the goal's list of skips says which kind it was. |
| 10 | Not verified: nothing here was compiled. The worked numbers were recomputed by a script written from this document's rules, not by the kernel. | Where the code and a number disagree, the number is worked again before either is changed. |
