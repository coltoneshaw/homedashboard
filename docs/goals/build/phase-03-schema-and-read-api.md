# Phase 3. Schema and the read API

> **Historical, frozen 26 Dec 2026.** Kept as written and no longer updated. Goals was built in slices on main instead of these phases. The code and [10-decisions.md](../architecture/10-decisions.md) section 9 are the truth.

Status: a plan. Nothing here is built. This document is about the work: which step writes which file, what each must do, and how it is proved. The design is in [../architecture/](../architecture/) and is linked, not repeated. Where this document and an architecture doc disagree about a column, an endpoint or a wire field, the architecture doc wins and the step corrects this document ([README.md](README.md), section 6.6).

Verified on the working tree (`27fb4b5`) while writing, and again at `2a4d11b` for what main changed in between: every existing file, function and test this document names without the word **new**. Everything marked **new** does not exist yet. What moved on main and matters here: migrations end at `00028`, so this phase's is `00029_goals.sql`; `kit.Sees` has two more callers (`internal/httpapi/routes_modules.go`, which hands its `Sight` by value to `Module.PagesFor` in `internal/modules/modules.go`, and `internal/money/read.go`); the goals entry in `internal/modules/modules.go` now carries `Pages`, which this phase does not touch. Round 12 renamed excuses to skips and gave a skipped window its own mark outcome, `skipped`; this phase reads no skip (the table is phase 5's) but its wire enum has the value from the start.

## 1. Goal of the phase

The first Goals tables, the goals service's reads answered for each reader, and a development seed, with the five hand-logged types only (`count`, `habit`, `measure`, `checklist`, `countdown`).

When the phase ends:

| Exists | Where |
|---|---|
| `00029_goals.sql`: `goal_containers`, `goals`, `goal_people`, `goal_tracks`, `goal_steps`, `goal_entries`, with a Down that runs with rows | `internal/store/migrations/` |
| Every query for those six tables, the container tree, and the create-time rules | `internal/goals/queries.go`, `tree.go`, `rules.go` (all **new**) |
| `sight.Kept()`: whether a reader was refused anything | `internal/kit/sight.go` |
| Nine read operations under `/api/v1`, each answered per reader | `internal/goals/routes_read.go` (**new**) |
| Every read wire type of the phase, in `wire.ts`, `routes.ts`, `openapi.json` and `wireFixtures.ts` | `internal/wire/goals*.go` (**new**) |
| Goals' containers and goals listed as `home.Thing`s | `internal/goals/things.go` (**new**) |
| The Goals settings object with the two thresholds | `internal/goals/settings.go` (**new**) |
| A seed that exercises every screen phase 4 will draw | `internal/goals/seed.go` (**new**) |
| No `home.GoalSource`, no `wire.GoalSlice`, no `quick-log-goal` | removed |

What does not exist yet: any write over HTTP, revisions, skips, the record of entry edits (phase 5), the look-back and the to-do and calendar seams' real bodies (phase 6), anything from an offer (phase 7), any Goals screen reading these routes (phase 4). The old web module keeps building through this phase because it reads its sample store (`web/src/modules/goals/goalsStore.ts`) and none of these routes.

Round 11 points this phase must hold. A reviewer checks each one.

| Point | Held by |
|---|---|
| No column and no rule says who sees a goal by its type, its module or its unit. | P3.1 (no such column), P3.3 (`Open` is true for every thing), `TestGoalsNamesNoModule` |
| Every container and every goal is a `home.Thing`, and all are treated the same. | P3.3 `things.go` |
| There are no fixed starter containers. An empty database answers an empty list. No `starterContainers` field exists. | P3.3 wire types, P3.4 handler test |
| `type_key` takes the dotted format from the first migration. | P3.1 |
| The registry is `types.NewRegistry()` with no extras in this phase, and no code switches on a type key. | P3.3 |
| A household entry credits the household: `person_id` is empty and `recorded_by_id` is kept for the audit trail only. | P3.1 rule, P3.5 seed |
| `goal_entries.origin` allows only the hand values (`hand`, `todo`, `reset`). `source` arrives in phase 7. | P3.1 |

## 2. Depends on

| On | Why |
|---|---|
| Phase 2, its exit check passed ([phase-02-kernel-and-seam.md](phase-02-kernel-and-seam.md)). `goals/phase-03` is cut from `goals/phase-02` and its pull request targets `goals/phase-02`; nothing waits for the owner to merge phase 2 into `main` ([README.md](README.md), section 6.2) | `internal/quantity`, `internal/goals/score` (`Score`, `Count`, `Overlap`, `DaysLeft`), `internal/goals/types` (`NewRegistry`, `Describe`, `Generic`) |
| Phase 1 | Nothing. This phase may run while phase 1 is in flight. A kid reader in this phase's tests is `env.AsPerson(t, id)`; the face session (P1.12) is not needed. |

Documents, in the order to read them:

| Document | Authoritative for |
|---|---|
| [../architecture/02-model.md](../architecture/02-model.md), sections 6 to 8, 11 to 13 | Every table, column, CHECK and key. Section 13.3 is the migration's text. Section 13.7 is the list of rules the write transaction holds. |
| [../architecture/07-backend-and-api.md](../architecture/07-backend-and-api.md), sections 2, 4, 5.1, 6, 10.1, 11, 14, 16 | Package and file names, operation ids, paths, wire type and field names, the settings object, the seed's contents |
| [../architecture/03-scoring.md](../architecture/03-scoring.md), sections 2, 4, 10, 12, 14, 15 | What the kernel is handed and returns; the words and tones the service sends |
| [../architecture/06-people-and-visibility.md](../architecture/06-people-and-visibility.md), sections 4 and 6 | Who sees what; the one-bit hint |
| [../architecture/08-shared-platform.md](../architecture/08-shared-platform.md), parts D4 and R1 | The two shared steps of this phase |
| [../architecture/04-plugin-seam.md](../architecture/04-plugin-seam.md), section 9 | What Goals must not hold; read before naming anything |
| Repo: `docs/sql.md`, `docs/api.md`, `docs/visibility.md`, `docs/building-a-module.md` (sections 3, 5, 8, 9), `docs/testing.md` | The schemes the code must follow |
| `CLAUDE.md` | The gate and every rule of style |

## 3. Lanes

```
            +--> P3.2 Sight.Kept (shared) --+
 phase 2    |                               v
 merged ----+--> P3.1 contract -----------> P3.3 service core --> P3.4 containers --> P3.6 old contract --> P3.7 exit
            |        |                          and wire types       and roll-up        removed (shared)
            |        |
            |        +--> P3.5 seed  (tandem with P3.3 and P3.4; merged before P3.7)
```

| Step | Depends on | Runs with |
|---|---|---|
| P3.1 contract: schema, queries, tree, create rules | phase 2 | P3.2 |
| P3.2 shared (alongside): `Sight.Kept` | nothing | P3.1 |
| P3.3 service core and every read wire type | P3.1, P3.2 | P3.5 |
| P3.4 containers and the roll-up | P3.3 | P3.5 |
| P3.5 seed | P3.1 | P3.3, P3.4 |
| P3.6 shared (alongside): the old goal contract removed | P3.4 | P3.5 if it is still open |
| P3.7 exit | P3.4, P3.5, P3.6 | nothing |

The pattern is the README's: contract step, then server steps, then exit. This phase has no web step. Its only web changes are generated files and `wireFixtures`.

## 4. The steps

Rules that apply to every step and are not repeated below:

- Every Go test starts with `t.Parallel()`. A query test opens `storetest.Open(t)`; a test of anything a caller sees goes through HTTP on `moduletest.New(t)`. A missing Postgres fails the test; no `t.Skip`.
- Every package and every exported identifier has a doc comment. `internal/goals/service.go` carries the package comment; P3.3 rewrites it (the stub's says "six kinds").
- Errors wrap with `%w` and the prefix `goals: what failed`. No driver error and no driver import in `internal/goals`.
- Made-up family only. In tests and in prose the four people are Alex and Jo (parents), Fi and Wren (kids). `internal/seed/seed.go` gives the platform's sample family other names; a Goals test or seed never writes those names. It finds people by role and order (P3.5).
- Tests of `internal/goals` that need rows use the fixtures P3.1 writes (`fixtures_test.go`), not the seed. Only P3.5 and P3.7 run the seed. This is what lets P3.5 run in tandem with P3.3 and P3.4.

---

### P3.1 Contract: `00029_goals.sql`, the queries, the tree, the create rules

**Inputs.** [02-model.md](../architecture/02-model.md) sections 6, 8, 12, 13.2, 13.3, 13.7, 13.8. `docs/sql.md`. `internal/themes/queries.go` and `queries_test.go` as the pattern. `internal/store/foundation_test.go` (`TestFoundationSchemaRefusesBadRows`, `registerRoundTrip`). `internal/store/query.go`.

**Depends on.** Phase 2 merged. **Runs with.** P3.2.

**Owns.**

| File | New? | Holds |
|---|---|---|
| `internal/store/migrations/00029_goals.sql` | new | The text of 02 section 13.3, Up and Down |
| `internal/store/migrations/migrations.lock` | generated | `make migrations-lock` |
| `internal/store/goals_test.go` (`package store_test`) | new | `registerRoundTrip("27_goals", ...)` |
| `internal/goals/queries.go` | new | All SQL for the six tables |
| `internal/goals/tree.go` | new | The container tree in memory, and the thing ids |
| `internal/goals/rules.go` | new | `createContainer`, `createGoal`: the inserts with the create-time rules |
| `internal/goals/queries_test.go`, `tree_test.go`, `rules_test.go` | new | The tests below |
| `internal/goals/fixtures_test.go` | new | Row builders every later test of the phase uses |
| `internal/goals/imports_test.go` | new | The package's import rule |

**May append to.** Nothing.

**Must not touch.** `internal/goals/service.go` (the stub stays as it is until P3.3). Any file under `internal/wire`, `internal/httpapi`, `internal/kit`, `internal/home`. Any shipped migration.

**Builds.**

1. **The migration.** Copy 02 section 13.3 exactly. First task: apply Up and Down on a database from `storetest.OpenUnmigrated(t)` or `storetest.Open(t)` and confirm three things 02 lists as unverified: the schema test accepts the columns inside the composite foreign keys (`goal_tracks.person_id`; `goal_entries.goal_id`, `track_id`, `step_id`); `UNIQUE NULLS NOT DISTINCT` is accepted by the pinned Postgres; the default constraint names match what the refusal tests expect. If the schema test refuses a column, fix 02 and this document in the same change and add the "Build corrections" line.
2. **The round-trip seeder.** `registerRoundTrip("27_goals", func(ctx, t, db))` inserts at least one row into each of the six tables, through raw statements as the other seeders in `internal/store` do: a container, a goal in it, a person on the goal (use a person the core seeder made), a track, a step, an entry on that step. `TestMigrationsRollAllTheWayDown` fails on a table left empty.
3. **`queries.go`.** For each table: one row type, one `...Columns` constant, one `scan...(store.Row)`. Then one unexported function per query. A write takes `(ctx, q store.Querier, ..., at time.Time)` and binds `at` to `created_at` and `updated_at`. A read that depends on the day takes it as a `dates.Date` argument. No function reads a clock. Values are `quantity.Quantity` in the row types and `BIGINT` on the wire to Postgres.

   | Table | Row type | Columns constant | Scan | Queries (minimum) |
   |---|---|---|---|---|
   | `goal_containers` | `containerRow` | `containerColumns` | `scanContainer` | `insertContainer`, `getContainer`, `listContainers` (every container, ordered by `depth`, `parent_container_id`, `sort_order`, `id`), `deleteContainer` |
   | `goals` | `goalRow` | `goalColumns` | `scanGoal` | `insertGoal`, `getGoal`, `listGoalsLive(ctx, q, today)`, `listGoalsOverlapping(ctx, q, from, to)`, `listGoalsByState(ctx, q, state)`, `listGoalLinks` (id, `continues_goal_id`, `container_id`, `title`, `archived_at` of every goal: what the series walk and `Things` need) |
   | `goal_people` | `goalPersonRow` | `goalPersonColumns` | `scanGoalPerson` | `insertGoalPerson`, `listGoalPeople(ctx, q, goalIDs)` |
   | `goal_tracks` | `trackRow` | `trackColumns` | `scanTrack` | `insertTrack`, `listTracks(ctx, q, goalIDs)` |
   | `goal_steps` | `stepRow` | `stepColumns` | `scanStep` | `insertStep`, `listSteps(ctx, q, goalIDs)` |
   | `goal_entries` | `entryRow` | `entryColumns` | `scanEntry` | `insertEntry`, `listLiveEntries(ctx, q, trackIDs)` (what scoring reads: `voided_at IS NULL`), `listEntriesInRange(ctx, q, goalIDs, from, to)` (voided ones included, newest first) |

   - Every query is `store.QueryOne`, `QueryAll`, `ExecOne`, `Exec` or `ExecCount` with named columns. `TestEveryQueryGoesThroughTheHelpers` reads this file.
   - **The overlap query.** `listGoalsOverlapping` answers every goal with `start_on <= to`, and `closed_on IS NULL OR closed_on >= from`, and `archived_at IS NULL`. `listGoalsLive(today)` answers `start_on <= today AND closed_on IS NULL AND archived_at IS NULL`. Whether a goal's container is put away is not in SQL; the tree answers it.
   - No query joins a platform table. People are read through `db.PersonGet` and `db.PeopleList` by the service.
   - Lists that take ids take them as one array argument. No caller runs a query inside a loop over goals.
4. **`tree.go`: the container tree walk.** The tree is at most four levels, so it is one `listContainers` read and a walk in Go, not a recursive query.

   ```go
   // containerTree is every container, as a tree, for one request.
   type containerTree struct{ /* ... */ }

   func newContainerTree(rows []containerRow) containerTree
   func (t containerTree) Ordered() []containerRow              // a container, then what is under it, by sort_order then id
   func (t containerTree) Get(id int64) (containerRow, bool)
   func (t containerTree) Path(id int64) []containerRow         // from the top container down to id itself
   func (t containerTree) Under(id int64) []int64               // id and every container below it
   func (t containerTree) PutAwayOn(id int64) (dates.Date, bool) // the stamp on id or the nearest stamped container above it
   ```

   It also holds the thing ids, because P3.3 (`things.go`) and P3.5 (the seed's visibility rule) both need them and run in tandem:

   ```go
   const everythingThing = "goals.everything"
   func containerThing(id int64) string        // "goals.container.<id>"
   func goalThing(seriesID int64) string       // "goals.goal.<seriesId>"
   // thingChain is what Sight.Can is handed for a goal: the goal, each
   // container up, then goals.everything.
   func (t containerTree) thingChain(seriesID, containerID int64) []string
   func (t containerTree) containerChain(id int64) []string
   ```

5. **`rules.go`: the create-time rules.** 02 section 13.7 lists the rules that span rows. Four can first be broken in this phase, by the seed and the fixtures. Two functions hold them; each is called inside `db.InTx` by its caller and answers `kit.Invalid(sentence)` before any insert that would break a rule.

   ```go
   // createContainer inserts a container one level below its parent.
   func createContainer(ctx context.Context, q store.Querier, in newContainer, at time.Time) (containerRow, error)

   // createGoal inserts a goal with its people, tracks and steps.
   func createGoal(ctx context.Context, q store.Querier, in newGoal, at time.Time) (goalRow, error)
   ```

   | Rule (02 section 13.7) | Checked by |
   |---|---|
   | Depth: a container's `depth` is its parent's plus one; a fifth level is refused | `createContainer` |
   | Tracking: no track for a `date` goal; exactly one with no person for any other shared goal; exactly one per owner for an `each` goal | `createGoal` |
   | Owners: a live track's person is an `owner` who has not left; a household goal has no owner | `createGoal` |
   | Steps: only a `steps` goal has steps | `createGoal` |

   Moving a container (the re-numbering half of the depth rule), the put-away rule and the entry rules are first breakable in phase 5 and are written there. `insertEntry` in this phase is the bare insert; the seed and the fixtures are trusted to pass a household entry with no `person_id`, and a test below proves the fixture builder does.
6. **`fixtures_test.go`.** Builders over `createContainer`, `createGoal` and `insertEntry` with made-up defaults, each taking `(t, db)` and options: `aContainer`, `aGoal` (one per built-in type: `aCount`, `aHabit`, `aMeasure`, `aChecklist`, `aCountdown`), `logged(track, day, value)`. They are the only way later tests of the phase make rows.
7. **`imports_test.go`.** Parses the non-test files of `internal/goals` and fails on an import outside the list in [07](../architecture/07-backend-and-api.md) section 2: no database driver, no other module's package.

**Tests.**

| Test | File | Proves |
|---|---|---|
| `TestGoalSchemaRefusesBadRows` | `queries_test.go` | One bad row per CHECK and key of 02 section 13.3, each refused. The minimum set: a container at depth 5; a top container whose depth is not 1; a container with a parent and depth 1; a container that is its own parent; a container whose end is before its start; a goal with no container; a shape outside the four; a `period` and a `rhythm` outside their lists; a rhythm longer than its period; `whole` on a repeating goal; a `total` with no `direction` and one with no `counting`; a `level` with no `aggregate`; a `total` with an `aggregate`; `steps_ordered` on a count; a unit on a checklist and no unit on a count; a repeating `level`; a `date` goal with a rhythm and a count with none; a `year` frame whose end is not a 31 December; an `open` goal with an end date; an end date before the start; `weekdays` without a weekly period; a household goal tracked `each`; `is_catch_up` on a goal that counts days, on a cap, on a goal with fixed weekdays and on a goal that does not repeat; `closed_on` without an outcome; a goal continuing another with no kind; a goal continuing itself; a second live goal continuing the same one; a type key with an upper-case letter, with two dots, with a leading digit, and one over length (and `habit` and `example.waterings` accepted); a track for someone not on the goal; a second track for one person; a second track with no person; a track whose start equals its target; a step dated to a `week_of` that is not a Monday; an entry on another goal's step; a step entry whose value is not 1000; a second live entry on one step; an entry with origin `source`; a note of 201 characters. If 02 has a CHECK this list lacks, add its row. |
| `TestDeletingAContainerThatHoldsSomethingIsRefused` | `queries_test.go` | `deleteContainer` on a container that holds a container, and on one that holds a goal, is `store.ErrReferenced`; on an empty one it succeeds |
| `TestAFourLevelTreeReadsBackInOrder` | `tree_test.go` | Four levels written out of order read back from `Ordered()` as a container then what is under it, by `sort_order`; `Path` of the deepest names all four from the top; `Under` of the top holds every id; `PutAwayOn` of a container under a stamped one answers the stamp |
| `TestAGoalAcrossThreeYearsIsFoundByOverlap` | `queries_test.go` | A goal from 2026 to 2028 is one row. `listGoalsOverlapping` finds it for a range inside 2026, inside 2027 and inside 2028, and not for one inside 2029 or inside 2025. A goal closed in June is not found for July. An archived goal is found for nothing. |
| `TestLiveMeansStartedAndNotClosed` | `queries_test.go` | `listGoalsLive(today)` leaves out a goal that starts tomorrow, a closed one and an archived one |
| `TestValuesAreWholeThousandths` | `queries_test.go` | A target of 3.2 is stored and read back as 3200, an entry of one tick as 1000, with no float anywhere in the row types (a reflection check over the six row types refuses a `float32` or `float64` field) |
| `TestCreateRulesRefuse` | `rules_test.go` | Each row of the rules table above answers an error that is a 422 with a sentence and writes nothing: a fifth level; a child whose parent does not exist; a shared goal with two tracks; an `each` goal with an owner who has no track; a track for a supporter; a household goal with an owner; steps on a count; a track on a countdown |
| `TestAHouseholdEntryCreditsNobody` | `rules_test.go` | The fixture's household entry has no `person_id` and keeps `recorded_by_id` |
| `TestImports` | `imports_test.go` | The import rule |
| Platform tests, unchanged | `internal/store` | `TestEveryTableFollowsTheScheme`, `TestMigrationsRollAllTheWayDown`, `TestShippedMigrationsNeverChange`, `TestNoSQLAsksPostgresForTheTime`, `TestEveryQueryGoesThroughTheHelpers` pass |

**Done.**

- [ ] `00029_goals.sql` matches 02 section 13.3, or 02 was corrected in this change with a "Build corrections" line.
- [ ] `migrations.lock` has the new line; `make migrations-lock` leaves no diff.
- [ ] Every refusal test names the constraint it tripped (by constraint name or by the store's sentinel), so a row refused for the wrong reason fails.
- [ ] No SQL names `now()` or `CURRENT_DATE`. Nothing in `internal/goals` imports the driver.
- [ ] No column anywhere says who sees a goal, and none names a module.
- [ ] `make check` is green.

**Likely to trip.** CLAUDE.md, "Database": a Down that actually runs with rows; invariants in the schema. `docs/sql.md`: named columns only. A refusal test that inserts through the helpers gets `store.ErrConflict` or `ErrReferenced` for a key, and a wrapped CHECK failure for a CHECK; read how `TestFoundationSchemaRefusesBadRows` tells them apart before writing forty cases.

---

### P3.2 Shared (alongside): `Sight.Kept`

Part D4, server half ([08-shared-platform.md](../architecture/08-shared-platform.md)). No goal word appears in this step.

**Inputs.** [06-people-and-visibility.md](../architecture/06-people-and-visibility.md) section 6. `internal/kit/sight.go`. `docs/visibility.md`. `internal/httpapi/visibility_test.go` and every caller of `kit.Sees` and `kit.SeesAs` on main (to confirm none breaks): `internal/calendar/service.go` and `write.go`, `internal/money/read.go`, and `internal/httpapi/routes_modules.go`, which passes its `Sight` by value to `Module.PagesFor` (`internal/modules/modules.go`), so the shared pointer below must survive a copy, as designed.

**Depends on.** Nothing. **Runs with.** P3.1.

**Owns.** `internal/kit/sight.go`; `internal/kit/sight_test.go` (**new**); the sentence in `docs/visibility.md` about what a reader learns.

**May append to.** [../architecture/10-decisions.md](../architecture/10-decisions.md), "Build corrections" (the correction to 08 D4 below).

**Must not touch.** `internal/store/visibility.go`. Any module. `internal/wire`.

**Builds.**

1. `Sight` is a value type on main (`all`, `personID`, `rules`) and `Can` has a value receiver, so a "no" cannot be recorded in the struct itself. Settle it this way: `Sight` gains one unexported field, `kept *atomic.Bool`, allocated in `SeesAs` for a viewer who is not a parent. Every copy of the `Sight` shares it.

   ```go
   // Kept says whether this viewer has been refused anything so far: true
   // once any Can has answered no. It is always false for a parent. It says
   // nothing about what was kept back or how much.
   func (s Sight) Kept() bool
   ```

2. `Can` stores true in `kept` on each path that returns false: a rule that refuses, and no rule with `open` false. It stores nothing when it returns true.
3. A parent's `Sight` (`all: true`) has a nil `kept`; `Kept` answers false. The zero `Sight{}` must not panic in `Can` or `Kept`: both check for nil.
4. `atomic.Bool` rather than a plain `bool` behind the pointer, because one request's `Sight` may be asked from more than one goroutine.
5. `docs/visibility.md`: the sentence that a viewer "learns nothing about what they were not shown" becomes: a viewer may be told one thing, that there is more for the parents, with no count and no names; a screen never hides what the server sent, so nothing is blurred. Name `Kept` as the only way a module learns it. Do not touch the line about Goals keeping its own switch; P3.3 removes that.
6. Correct [08-shared-platform.md](../architecture/08-shared-platform.md) part D4, which calls the pointer design a sketch, to say what was built.

**Tests** (`internal/kit/sight_test.go`, over `storetest.Open(t)` where rules are needed).

| Test | Proves |
|---|---|
| `TestKeptIsFalseForAParent` | A parent by PIN, and a service token with the admin scope, ask about a thing with `open` false under a `parents` rule: `Can` is true and `Kept` is false |
| `TestKeptIsFalseWhenEverythingIsSeen` | A device asks about three open things: `Kept` is false |
| `TestKeptIsTrueAfterOneNo` | A device asks about two open things and one under a `parents` rule: `Kept` is true, and stays true after a later yes |
| `TestKeptIsSharedByCopies` | A `Sight` passed by value to a function that is refused reports `Kept` true in the caller |
| `TestAZeroSightDoesNotPanic` | `Sight{}.Can(false, "x")` is false and `Sight{}.Kept()` is false |

**Done.**

- [ ] The calendar's and Money's visibility tests pass unchanged.
- [ ] `docs/visibility.md` says one bit, no count, no names, no blur.
- [ ] 08 D4 is corrected and has its "Build corrections" line.
- [ ] `make check` is green.

---

### P3.3 Service core: wire types, the goals service, the goal reads

The largest step of the phase. Build it in this order so each part can be tested as it lands: wire types, settings, things, the view, `present.go`, the six routes.

**Inputs.** [07](../architecture/07-backend-and-api.md) sections 2 to 4, 5.1, 6.1, 6.2, 10.1, 11. [03](../architecture/03-scoring.md) sections 2.3, 2.4, 4, 10, 12, 15. [06](../architecture/06-people-and-visibility.md) sections 4 and 6. [04](../architecture/04-plugin-seam.md) section 9. `docs/api.md` (sections 2, 4, 5 and the steps for a new endpoint). `docs/building-a-module.md` sections 5, 8, 9. `internal/example/example.go` as the pattern for a service with routes.

**Depends on.** P3.1, P3.2. **Runs with.** P3.5.

**Owns.**

| File | New? | Holds |
|---|---|---|
| `internal/wire/goals.go` | new | `Goal`, `GoalTrack` and its parts, `GoalDetail`, `GoalList`, `GoalType`, `GoalTypeList`, `GoalCan`, `GoalTrackCan`, `GoalUnit`, `GoalStep` |
| `internal/wire/goals_containers.go` | new | `GoalContainer`, `GoalContainerRef`, `GoalRollup`, `GoalRollupPart`, `GoalHealthCounts`, `GoalContainerList`, `GoalContainerDetail` |
| `internal/wire/goals_entries.go` | new | `GoalEntry`, `GoalEntryList` |
| `internal/goals/service.go` | replaced | `Service`, `New`, `Routes`, the per-request view, `definitionOf` (rows to kernel inputs) |
| `internal/goals/routes_read.go` | new | `registerReads` and six handlers |
| `internal/goals/things.go` | new | `Things` (`home.Visibles`) |
| `internal/goals/present.go` | new | Kernel facts to wire values; the only caller of `quantity.Reveal` |
| `internal/goals/series.go` | new | The series walk, and the newest goal of a series a reader may see |
| `internal/goals/can.go` | new | What a reader may do, as read-side facts |
| `internal/goals/settings.go` | new | `Settings`, `defaults`, `Valid` |
| Tests beside each, and `internal/goals/names_test.go` (`package goals_test`) | new | Below |
| `docs/visibility.md` (the Goals line), `docs/api.md` (the value convention) | | Below |

**May append to.** `internal/wire/wire_test.go` (its types in the list); `web/src/test/wireFixtures.ts` and `wireFixtures.test.ts` (a builder per type); generated: `web/src/lib/wire.ts`, `web/src/lib/routes.ts`, `api/openapi.json`; "Build corrections".

**Must not touch.** `internal/goals/queries.go`, `tree.go`, `rules.go` (P3.1's; report a missing query, do not add it). `internal/home/home.go`, `internal/httpapi/routes_todos.go`, `internal/wire/shared.go` (P3.6's). `internal/modules/modules.go`. `web/src/modules/goals/**`. The stub's `home.GoalSource` methods (`Slices`, `ByPillar`, `Checkins`, `QuickLog`) and its `Key`, `Todos`, `SetDone`, `Dates`: keep all eight with their bodies; move them to the bottom of `service.go` under a comment saying P3.6 removes the first four.

**Builds.**

**A. Wire types.** Names and fields are [07](../architecture/07-backend-and-api.md) section 10.1. This step writes every read type phase 4's widgets will read, including the container types P3.4's handlers answer with. Fields whose data has no table yet are not written now:

| On the wire in this phase | Arrives later |
|---|---|
| `Goal`: every field of 07 except `source` | `source` (`GoalSourceState`): phase 7 |
| `GoalDetail`: `why`, `steps`, `people` with notes, `before`, `after` | `revisions`, `skips`: P5.1. `picked`: phase 7. |
| `GoalTrack`: every field of 07, with `tone` (`enum: quiet,calm,good,attention,alert`) and `standingInWords`; in its parts, `GoalRunning.labelInWords`, `GoalAsk.textInWords` and `GoalPace.textInWords`; `record` holds the newest 53 marks on `get-goal` and `get-goal-series` and the newest twelve on a list | `cells[].canUndo`: P5.1 |
| `GoalCan` (`canManage`, `canLogByHand`), `GoalTrackCan` (`canLog`, `logPersonIds`) | |
| `GoalEntry`: `id`, `trackId`, `stepId`, `on`, `valueMilli`, `personId`, `note`, `detail`, `origin` with `enum:"hand,todo,reset"`, `isVoided`, `enteredById`, and on a container's list and on the list across every goal `goalId`, `goalTitle` | `isEdited`, `canChange`: P5.1. `isPossibleDuplicate` and origin `source`: phase 7 |
| `GoalEntryList`: `entries`, `isMoreForParents` | |
| `GoalType`: `key`, `label`, `blurb`, `shape`, `direction`, `aggregate`, `unit`, `frames`, `periods`, `rhythms`, `quickAdds`, `drawings`, `canCatchUp` | `module`, `fields`, `hand`, `audience`, `openLabel`: phase 7 |
| `GoalList`: `goals`, `rollup`, `isMoreForParents` | |
| `GoalContainer`, `GoalContainerRef`, `GoalHealthCounts`, `GoalContainerList` (`containers`, `isMoreForParents`), `GoalContainerDetail` | |
| `GoalRollup`: `counts`, `worst`, `goalsOpen`, `goalsDone`, and `label`, `tone` (the enum of `GoalTrack.tone`) and `parts`, a list of `GoalRollupPart` (`tone`, `count`, `label`) | |

- No `starterContainers` field on any type.
- The tone, the forms in words, the 53 marks, the roll-up's words and the two reads `get-goal-series` and `list-all-goal-entries` are what phase 4's tiles read ([phase-04-widgets-and-boards.md](phase-04-widgets-and-boards.md), section 7.1, G1 to G7). Its first step compiles against them and stops that phase if one is missing.
- `typeKey` is a plain string. No enum lists type keys or modules. No field exists for one type.
- A value is whole thousandths in an integer field whose name ends `Milli`. A fraction is a float between 0 and 1 computed in `present.go` from the kernel's parts per thousand.
- Every `enum` tag has its `tstype`; `TestEnumTagsAgree` checks. Validation tags on every query parameter (`minimum`, `enum`).
- Each type goes in the list in `internal/wire/wire_test.go` and gets a builder in `web/src/test/wireFixtures.ts` with made-up content and its line in the map in `wireFixtures.test.ts`.
- `docs/api.md` line "Money: whole cents as an integer" gains the Goals convention: a goal value is whole thousandths in a field ending `Milli` ([07](../architecture/07-backend-and-api.md) section 10).

**B. `settings.go`.** The object of [07](../architecture/07-backend-and-api.md) section 11, exactly: `KeepStreaks`, `PushAfter`, `BehindAfter`; `defaults()`; `Valid()`. Read with `kit.Settings(ctx, s.deps.DB, "goals", defaults())` once per request. The two thresholds are handed to the kernel as `score.Slide`. The module's own id in that call is the one place a module id is a literal in Goals; keep it as one unexported constant, `moduleID = "goals"`.

**C. `service.go`.**

```go
type Service struct {
	deps  home.Deps
	types *types.Registry
}

// New builds the service. It reads nothing from deps.Src: that is empty
// until every service is constructed.
func New(deps home.Deps) *Service

func (s *Service) Routes(api huma.API) { s.registerReads(api) }
```

- `types.NewRegistry()` is called with no extras. If it returns an error, `New` panics with it: the built-in list is code, and a bad one is a build mistake. (Phase 7 changes how the registry is built; do not prepare for it.)
- No code in the package switches on a type key or compares one with a literal. Everything a handler needs from a type comes from the `types.Type` the registry returns for `goalRow.TypeKey`, through `Registry.For(key, shape)`, which falls back to the shape's generic type for a key it does not know.
- **The view.** One unexported type holds what a request needs and is built once per request:

  ```go
  // view is what one request reads the goals through: who is asking, the
  // household's day, the tree and the settings.
  type view struct{ /* sight kit.Sight; today dates.Date; tree containerTree; set Settings; people []store.Person; who auth.Principal */ }

  func (s *Service) open(ctx context.Context) (*view, error)
  ```

  `open` calls `kit.Sees(ctx, s.deps.DB)` once, `home.LocalNow(ctx, s.deps)` for today, `listContainers`, `kit.Settings`, `s.deps.DB.PeopleList`. Every handler of P3.3 and P3.4 starts with it. `context.Background()` is never used; every call takes the handler's `ctx`.
- **Loading and scoring**, as methods P3.4 also calls:

  ```go
  // goals answers the goals a filter asks for that this reader may see,
  // each with its tracks scored as of v.today.
  func (s *Service) goals(ctx context.Context, v *view, f goalFilter) ([]scoredGoal, error)
  ```

  Steps, in this order, and the order matters for the hint:
  1. Read candidate rows with the query the filter needs (`listGoalsLive`, `listGoalsOverlapping`, `listGoalsByState`).
  2. Narrow by the request: `containerId` (membership in `tree.Under(id)`), `personId` (the person is an owner who has not left), `state`.
  3. Only then ask `v.sight.Can(true, tree.thingChain(seriesID, containerID)...)` for each remaining goal, and drop the refusals. Asking only about what the request is about is what makes `sight.Kept()` mean "something this request asked for was left out".
  4. Load people, tracks, steps and live entries for the survivors, each in one query for all of them.
  5. Build `score.Definition`, `score.Track` and `[]score.Step` from the rows by the three tables below, checking `Valid()` on every cast and `score.Validate(d, t)` once per track; a row that fails is a wrapped error (`goals: goal 12: ...`), never a guess. Call `score.Score` per live track with `asOf = v.today`. Revisions and skips are nil in this phase (the kernel's parameter is `skips []score.Skip`). One function, `definitionOf(g goalRow, steps []stepRow, t types.Type, v *view) (score.Definition, error)` in `service.go`, is the only place a `Definition` is made; P3.4, P5 and P7 call it and never fill a field themselves.

     `score.Definition`, one row per field. "Column" is a column of `goals` ([02](../architecture/02-model.md) section 13.3). Nothing here reads a type key, and only `CatchUp` reads the type at all:

     | Field | Source | Rule |
     |---|---|---|
     | `Shape` | `goals.shape` | Cast. |
     | `Direction` | `goals.direction` | Cast; NULL is the zero value (not a total). |
     | `Aggregate` | `goals.aggregate` | Cast; NULL is the zero value (not a level). |
     | `Counting` | `goals.counting` | Cast; NULL is the zero value (not a total). The column, never `Type.Counting`: the type wrote it when the goal was made, and a goal whose type has gone from code must score the same way. |
     | `Frame` | `goals.frame` | Cast. |
     | `Period` | `goals.period` | Cast; NULL is the zero value. |
     | `Weekdays` | `goals.weekdays` | The bit mask as it is; NULL is 0, any day. |
     | `Rhythm` | `goals.rhythm` | Cast; NULL is the zero value. |
     | `StartOn` | `goals.start_on` | As it is. |
     | `DueOn` | `goals.due_on` | NULL is the zero date. |
     | `Step` | `goals.step_milli` | `quantity.Quantity(step_milli)`. The column, never `Type.Unit.Step`, for the reason given for `Counting`. The schema keeps it positive, so the kernel's "zero is one thousandth" never applies to a stored goal. |
     | `WeekBound` | `goals.shape`, `goal_steps.week_of` | True when the shape is `steps`, the goal has at least one live step (`removed_at IS NULL`) that is not a gate, and every such step has `week_of` set. Otherwise false, including a list where only some steps have a week. No form and no route sets `week_of` before the Workout module ([phase-09-later.md](phase-09-later.md), L2), so this is false for every goal a screen makes in phases 3 to 8; only a row a test inserts with `insertStep` makes it true. |
     | `ScoreUntil` | `goals.closed_on`, `tree.PutAwayOn(container_id)` | The earlier of the two that are set; the zero date when neither is. Phase 7 adds a third candidate, the day the goal was paused, by the same "earliest" rule. `archived_at` is not an input. |
     | `StreakFrom` | `goals.streak_from_on` | NULL is the zero date. |
     | `Slide` | `v.set` (`kit.Settings`) | `score.Slide{PushAfter, BehindAfter}` from the Goals settings object ([07](../architecture/07-backend-and-api.md) section 11). The same value for every goal of the request. |
     | `CatchUp` | `goals.is_catch_up`, `Type.CatchUp` | `g.IsCatchUp && t.CatchUp`, where `t` is `Registry.For(g.TypeKey, shape)`. Both must be true. The service adds no other condition: the kernel checks the rest itself and ignores the flag where catching up does not apply. In this phase the revision that dates the switch does not exist (phase 5), so the column's value holds for the goal's whole life. |

     `score.Track`, from the `goal_tracks` row:

     | Field | Source | Rule |
     |---|---|---|
     | `HasTarget`, `Target` | `target_milli` | `HasTarget` is `target_milli IS NOT NULL`; `Target` is the value, else zero. |
     | `Start` | `start_milli` | NULL is zero. |
     | `HasFloor`, `Floor` | `floor_milli` | As for the target. |
     | `Before`, `BeforeLastOn` | the series walk | Part D. Empty unless the goal repeats another and `streak_from_on` is NULL. |

     `score.Step`, one per live `goal_steps` row (`removed_at IS NULL`), in `sort_order`: `ID` is `id`, `Order` is `sort_order`, `WeekOf` is `week_of` (NULL is the zero date), `DueOn` is `due_on` (NULL is the zero date), `IsGate` is `is_gate`. `title` is not a kernel input. A removed step is not handed in, and neither are its entries.

     Tests of the mapping, in `service_test.go`, each a goal inserted through `queries.go` and read through `definitionOf`: `TestADefinitionIsBuiltFromTheGoalsOwnColumns` (a goal whose `counting` and `step_milli` differ from its type's, and a goal whose `type_key` is in no registry: both score by the columns); `TestCatchUpNeedsTheSwitchAndTheType` (the four combinations of `is_catch_up` and `Type.CatchUp`; only both true gives `Definition.CatchUp`); `TestAListIsWeekBoundOnlyWhenEveryStepHasAWeek` (every step with a week: true; one without: false; a gate without a week beside dated steps: true; no steps: false); `TestScoreUntilIsTheEarlierOfClosedAndPutAway`.
- **The day.** A goal is scored for `home.LocalNow(...).Today`, the household's date. Nothing in the package calls `time.Now`.

**D. `series.go`.** The series id is not a column ([02](../architecture/02-model.md) section 15). `seriesOf(links []goalLink)` walks `continues_goal_id` back to the first goal and answers, for each goal id, its series id, the goal before it and the goal after it. For a goal made by "do again" (`continues_kind = 'repeat'`) with `streak_from_on` empty, it also fills `score.Track.Before` and `BeforeLastOn` from the earlier goal's matching track ([03](../architecture/03-scoring.md) section 10, "Counting on"): the marks come from `score.Within` over the earlier goal's life. Confirm that reading against the kernel as phase 2 built it; if the kernel offers a narrower way, use it and correct this line. The file also holds `newestSeen(v, seriesID)`: the newest goal of a series that `v.sight.Can` allows, archived or closed ones included, which is what `get-goal-series` answers with.

**E. `things.go`.** `Things(ctx) ([]home.Thing, error)`, the table of [07](../architecture/07-backend-and-api.md) section 6.1:

- `goals.everything`, name "Goals", no parent, `Open: true`.
- Each container in `tree.Ordered()`, put away or not: `containerThing(id)`, its name, parent `containerThing(parent)` or `goals.everything`, `Open: true`.
- Each series once, archived or not, after its container: `goalThing(seriesID)`, the title of the series' newest goal, parent `containerThing(containerID)` of that goal, `Open: true`.
- `Open` is `true` in every row, written as the literal. There is no branch.
- `Things` takes no viewer: it is the parents' list for Admin's Visibility page.
- `docs/visibility.md`: remove the line that says Goals keep their own "parents only" switch, and add Goals to the table of what is under the rule.

**F. `can.go`.** Read-side facts only. `mayLog` and `mayChangeEntry` are P5.3's and are not written here.

| Function | Answers |
|---|---|
| `logPersonIDs(goal, track, people)` | Who may log this track as themselves, in family order: the track's person; a shared track's owners who have not left; every active person for a household track. It does not depend on who is asking. |
| `canLog(who, ids)` | The signed-in person on this request is a parent with a person, or is in the list. False for a bare screen and for a token. |
| `canManage(who)` | `who.Parent()` |
| `canLogByHand(goal, typ)` | The goal is open and its type is logged by hand (the type's `Log` is not "none"; a countdown has no log) |

**G. `present.go`.** The only file that turns `score.Facts` into wire values and the only caller of `quantity.Reveal`. For every reader alike: there is one form of each wire type and no switch for amounts.

- `health` is the kernel's value. `tone` is one of `quiet`, `calm`, `good`, `attention`, `alert`, by the tables of [03](../architecture/03-scoring.md) sections 15.1 and 15.2: it follows the scoring rule and not the health alone, so `behind` is `alert` for a goal that adds up and `attention` for one that stands alone, and it is `quiet` when there is no chip (`health` `none`). `healthLabel`, `standing`, the ask's text, `lastLabel`, the running rhythm's label and the streak's label are worded here from the type's `Words` templates, by the tables of [03](../architecture/03-scoring.md) sections 15.1 to 15.3. No sentence for a goal that stands alone uses "failed", "missed" or "behind" as its chip.
- `state` is `active`, `done` or `closed`, as 07 section 5.1 defines them.
- Every sentence that holds an amount is sent in two forms, both from the type's `types.Line` (`Amount` and `InWords`): `standing` and `standingInWords`, `running.label` and `labelInWords`, the ask's `text` and `textInWords`, `pace.text` and `textInWords`. A form in words holds no digit of an amount, and is empty when the type has no words for it. Both forms go to every reader: the server cannot know whether a screen is hiding its numbers.
- `record` holds the newest twelve marks, oldest first, on the list reads (`Facts.Record`) and the newest 53 on `get-goal` and `get-goal-series` (from `score.Within`). The twelve are the last twelve of the 53, and a mark has the same five outcomes everywhere (`hit`, `missed`, `caught_up`, `left_out`, `skipped`; no window reads `skipped` until phase 5 stores a skip, but the enum is whole from this phase so `00030` and phase 5 change no wire type for it).
- `series` reaches as far as the read asks. On every list read, on `get-goal`, and on `get-goal-series` with `span` left out or `period`: the goal's running period, or its whole life so far for a goal by a date. `year`: the 366 days up to `v.today`, never before the goal's start. `all`: back through "do again" (`repeat`) links to the first goal of the series, never through a replacement ([05](../architecture/05-widgets-and-boards.md) section 4.3). One point per day up to 400 days, then one per week, so no track has more than 400 points. `period` and `year` never reach into the goal before it in its series.
- `drawings` is the type's list from the registry, default first, with `rows` added for a goal tracked `each` ([05-widgets-and-boards.md](../architecture/05-widgets-and-boards.md) section 5.3).
- `containerPath` is `tree.Path(containerID)` cut to start below the nearest container the reader may not see: walk up from the goal's container, stop at the first container `sight.Can` refuses, and send only the containers below it. A goal whose own container is refused has an empty path. No name the reader was not shown is sent.
- `enteredById` on an entry is set only when the entry is for one parent and was entered by the other. Otherwise who entered it is not sent.
- A household entry has no `personId`.
- `daysLeft` is `score.DaysLeft` for a goal with an end date.

**H. `routes_read.go`: six operations.** Each is built with `kit.Op(id, method, path, summary, "Goals", auth.CapWall)`, has an `OperationID`, a summary and the tag, and ends in `kit.Fail(ctx, s.deps.Log, err)`. A handler never writes a status code.

| Operation | Path | Input | Behavior |
|---|---|---|---|
| `list-goal-types` | GET `/goal-types` | none | `types.Describe` of each type in `Registry.All()`, in the registry's order. Five types in this phase. |
| `list-goals` | GET `/goals` | `from`, `to`, `containerId` (`minimum:"1"`), `kit.ForPerson`, `state` (`enum:"active,done,closed,archived"`) | The table below. Answers `GoalList` with `rollup` (`score.Count` over the facts of every live track in the answer) and `isMoreForParents` from `v.sight.Kept()`, read after the last `Can`. |
| `get-goal` | GET `/goals/{id}` | `kit.IDPath` | `GoalDetail`. `store.ErrNotFound` for an id that does not exist and for a goal `Can` refuses: the two answers are the same 404. No hint. |
| `list-goal-entries` | GET `/goals/{id}/entries` | `kit.IDPath`, `trackId` (`minimum:"1"`), `kit.DayRange` | The goal is found and checked as in `get-goal` first. Then `listEntriesInRange`, newest first, voided ones included and marked. `DayRange.Dates(v.today)` refuses a range over 400 days with a 422. `isMoreForParents` is always false here. |
| `list-all-goal-entries` | GET `/goal-entries` | `kit.DayRange`, `kit.ForPerson` | `GoalEntryList`: the entries of every goal the reader may see, newest first, voided ones included and marked, each with `goalId` and `goalTitle`. `personId` narrows to entries for that person. A range over 400 days is a 422. Each goal the range and `personId` reach is asked of `Can`, in the order of part C, and `isMoreForParents` is `v.sight.Kept()` read after the last one. |
| `get-goal-series` | GET `/goal-series/{id}` | `kit.IDPath`, `span` (`enum:"period,year,all"`; without it, `period`) | The `GoalDetail` of the newest goal of the series that the reader may see (`newestSeen`), closed or archived included, with `before` and `after` as on `get-goal`. The same 404 as `get-goal` for an id that is no series and for a series the reader may see none of. No hint. `span` sets how far each track's `series` reaches (part G). `get-goal` stays, for a goal id. |

What `list-goals` answers. `from` and `to` come both or neither; one alone is a 422. They are parsed with `kit.ParseDate`, `to` may not be before `from`, and the range may not be longer than the 400 days `kit.DayRange` allows. The input does not embed `kit.DayRange` because that type's default (no range means today alone) is not this route's default.

| `from`/`to` | `state` | Answers |
|---|---|---|
| none | none | Every goal live today: started, not closed, not archived, in a container that is not put away |
| none | `active` or `done` | The same, narrowed |
| none | `closed` | Every closed goal that is not archived, whatever its container: the "Put away" list of goals |
| none | `archived` | Every archived goal |
| given | none | Every goal that is not archived whose life overlaps the range |
| given | a state | The same, narrowed |

A `to` later than today is read as today for scoring. A goal that starts tomorrow is not live today. Nothing in the route asks for a year.

This is the table of [07](../architecture/07-backend-and-api.md) section 5.1.

**Tests.**

| Test | File | Proves |
|---|---|---|
| `TestTheTypeCatalogueIsTheRegistry` | `routes_read_test.go` | `list-goal-types` answers exactly the keys of `types.NewRegistry().All()` in order, each with its shape, unit and drawings; `count` has `canCatchUp` true and the other four false |
| `TestListGoalsAnswersWhatIsLiveToday` | same | The first row of the table: a goal starting tomorrow, a closed one, an archived one and one in a put-away container are absent; no year is in the request |
| `TestListGoalsByRange` | same | A goal from 2026 to 2028 is answered for a range inside each of the three years and for no range in 2029; a range of 401 days, a `to` before `from`, and `from` alone are each a 422 with a sentence |
| `TestListGoalsNarrows` | same | `containerId` of a top container answers a goal three levels down; `personId` answers what that person owns and not what they support; each `state` value answers its row of the table |
| `TestATrackCarriesItsFacts` | same | For one fixture per built-in type: `health`, `healthLabel`, `standing`, `running`, `streak`, `record`, `lastOn`, `ask`, `fraction` and `dueFraction` are present where 03 says the type has them and absent where it does not; a countdown has no track and has `daysLeft` |
| `TestOverIsWorded` | same | A fixture row written with `direction = 'at_most'` (the schema allows it; no built-in type offers it) and entries past its target reads `over` with its chip from 03 section 15. This is the phase's only cover for `over`. |
| `TestGetGoalIs404WhenHidden` | same | `get-goal` and `list-goal-entries` answer the same 404 for an id that does not exist and for a goal under a `parents` rule read by a device; a parent gets it |
| `TestEntriesInARange` | same | Newest first; a voided entry is in the list with `isVoided`; a range over 400 days is a 422; `trackId` narrows; a household entry has no `personId`; `enteredById` is set only for one parent's entry entered by the other |
| `TestTheHintIsOneBit` | same | `list-goals` as a device with one goal under a `parents` rule: `isMoreForParents` is true and the answer holds no count and no name of it. As a parent: false. With `containerId` naming a container the hidden goal is not in: false. |
| `TestAGoalInAHiddenContainerHasNoPath` | same | A container under a `parents` rule holds a goal under an `everyone` rule: a device gets the goal with an empty `containerPath` and no name of the container |
| `TestThingsListTheTree` | `things_test.go` | Through `GET /visibility` as a parent: "Goals", then each container under the one it is in, then each goal under its container; every one open; a goal and the goal that repeats it are one thing, under the series id; a put-away container and an archived goal are listed |
| `TestToneFollowsTheRule` | `present_test.go` | Every row of the tables of 03 sections 15.1 and 15.2 gives its tone; `behind` is `alert` for a goal that adds up and `attention` for one that stands alone; `none` is `quiet` |
| `TestAHiddenSentenceHoldsNoAmount` | `routes_read_test.go` | For every built-in type, with a sentinel target and total, `standingInWords`, `running.labelInWords`, the ask's `textInWords` and `pace.textInWords` are free of the sentinel in every formatted form |
| `TestEntriesAcrossEveryGoal` | same | `list-all-goal-entries`: entries of two goals in two containers come back newest first with their goal's id and title; `personId` narrows; a hidden goal's entries are absent, and `isMoreForParents` is true for a device and false for a parent |
| `TestAGoalIsReadByItsSeries` | same | `get-goal-series`: for a closed count and the goal that does it again, the series id answers the newer goal with `before` set; an archived newest goal is still answered; a hidden series is a 404 for a device, with the body of a missing id |
| `TestOneGoalCarriesAYearOfMarks` | same | A weekly goal 60 weeks old has twelve marks on `list-goals` and 53 on `get-goal` and `get-goal-series`, and the twelve are the last twelve of the 53 |
| `TestSeriesReachesAsFarAsItsSpan` | same | A daily goal two years old answers its running period by default, 366 points for `year` and at most 400 for `all`, the first on its start day; a goal made by "do again" never answers a point before its own start for `period` or `year`, and for `all` answers the points of the goal it repeats as well, but none of a goal it replaced; a `span` outside the three is a 422 |
| `TestSeriesWalk` | `series_test.go` | A chain of three goals has one series id, the first's; `before` and `after` are right at each position; a repeat with no `streak_from_on` is handed the earlier goal's marks, and one with it set is not |
| `TestSettingsAreClamped` | `settings_test.go` | `Valid` puts each value in range and `BehindAfter` above `PushAfter`; stored junk gives the defaults |
| `TestWordsNeverScold` | `present_test.go` | Every chip `present.go` can produce for a goal that stands alone, built from the table of 03 section 15.2, contains none of "failed", "missed", "behind" and no exclamation mark |
| `TestOnlyPresentReveals` | `names_test.go` | Parses the package: `quantity.Reveal` is called from `present.go` and nowhere else |
| `TestGoalsNamesNoModule` | `names_test.go` | Below |
| `TestImports` | P3.1's, still passing | |
| Platform tests | | `TestEveryOperationHasACapability`, `TestEveryOperationEnforcesItsCapability` (each read answers 404, not 403, for id 999999 as every caller), `TestEveryOperationSaysWhoseItIs`, `TestASwitchedOffModuleDoesNotAnswer`, `TestOpenAPIDocumentIsCommitted`, `TestEnumTagsAgree`, `TestFoundationTypesHaveSchemas` pass |

`TestGoalsNamesNoModule` (**new**). It lives in the external test package `goals_test`, because it imports `internal/modules`, which imports `internal/goals`; the same test inside `package goals` is an import cycle. It builds the list with `modules.New(deps).All()` (whether `New` accepts a `home.Deps` with only `Src` set was not checked; if it does not, take `env.Modules.All()` from `moduletest.New(t)`), takes every module id but `goals`, parses the non-test files of `internal/goals`, `internal/goals/score` and `internal/goals/types`, and fails on any string literal that equals one of those ids or starts with one followed by a dot. The ids come from the list; the test names none. One exemption is written into the test now, with its reason, for phase 5: the arguments of `kit.Tells` and `kit.Touches`, which are topics, and one platform topic has the same spelling as a module's id. If a word Goals needs to say is exactly a module's id, the sentence is written so the literal is longer than the bare word. The test is never weakened.

**Done.**

- [ ] Six operations answer; `make types` and `make openapi` leave no diff; the generated files are committed.
- [ ] Every new wire type is in `wire_test.go` and has a builder; `corepack yarn` tests of `wireFixtures` pass.
- [ ] The stub's eight methods are still on `Service`, and `internal/modules/modules_test.go` passes unchanged.
- [ ] `Open` is the literal `true` on every thing, with no condition around it; no switch on a type key and no comparison of one with a literal exists in the package.
- [ ] `docs/visibility.md` and `docs/api.md` are amended.
- [ ] `make check` is green.

**Likely to trip.** CLAUDE.md, "Go": a query's row type never goes on the wire, so `present.go` converts every one. "API contract": after changing a wire type, `make types` and `wire.ts` in the same change, and never an edit to `wire.ts` by hand. A 500 never carries the underlying error. `kit.Log(ctx, log)` inside a request.

---

### P3.4 Containers and the roll-up

Handlers and the roll-up. Every wire type it answers with came from P3.3, `GoalRollupPart` included.

**Inputs.** [07](../architecture/07-backend-and-api.md) sections 5.1, 6.2, 10.1. [03](../architecture/03-scoring.md) sections 14 and 15.4. [02](../architecture/02-model.md) sections 11 and 12. [06](../architecture/06-people-and-visibility.md) sections 4.2, 4.4, 6.

**Depends on.** P3.3. **Runs with.** P3.5.

**Owns.** `internal/goals/rollup.go` (**new**) and its test; the container handlers and `registerContainerReads`, added to `internal/goals/routes_read.go` under a comment naming this step; `internal/goals/routes_containers_read_test.go` (**new**).

**May append to.** `Routes` in `service.go` (one line: `s.registerContainerReads(api)`); generated `api/openapi.json` and `web/src/lib/routes.ts` (three new routes); "Build corrections".

**Must not touch.** `internal/wire/**` (a missing field is reported to the orchestrator, and the fix goes in as a follow-up to P3.3's files by this step only with that agreement). `queries.go`, `tree.go`. The six handlers P3.3 wrote.

**Builds.**

1. **`rollup.go`.**

   ```go
   // rollups answers, for every container this reader may see, the count of
   // what is inside it at any depth that the reader may see.
   func (s *Service) rollups(ctx context.Context, v *view, asOf func(containerID int64) dates.Date) (map[int64]wire.GoalRollup, error)
   ```

   - It loads the goals once (`s.goals` with a filter for every open goal, and for the put-away part the goals of put-away containers), then for each container gathers the facts of the live tracks of every open goal in `tree.Under(id)` that the reader may see, and calls `score.Count` on that flat list. The kernel knows nothing of containers.
   - `counts` is tracks by health. `worst` is the kernel's. `goalsOpen` and `goalsDone` count goals, a countdown included; a countdown adds nothing to `counts`.
   - `label`, `tone` and `parts` are worded here, by [03](../architecture/03-scoring.md) section 15.4. `parts` is one `GoalRollupPart` (`tone`, `count`, `label`) per group of the chip, in the chip's order, zero counts left out; "to pick up" counts every `push` and every `behind` of a goal that stands alone, and "behind" counts a `behind` of a goal that adds up. `label` is the chip's sentence, the parts joined ("4 on track · 2 to pick up · 1 behind"), and is empty when nothing inside has a status. `tone` is the gravest part's, in the enum of `GoalTrack.tone`, and `quiet` when there is no part. `counts` and `worst` stay as they are.
   - Nothing is averaged and no amount is added. `GoalRollup` has no percent field and no `Milli` field; a test holds that.
   - A goal the reader may not see is in no count. A container that holds only such goals reads as an empty one: all counts zero, `worst` `none`.
   - A put-away container rolls up what is in it, each goal scored as of the day it was put away or the day the goal was closed, whichever is earlier (`ScoreUntil`). In this phase "what is in it" is what its goals' `container_id` says today; what was in it on the day arrives with revisions in phase 5 and the look-back in phase 6. Say so in the handler's doc comment.
2. **Three operations**, each `auth.CapWall`, tag `Goals`, ending in `kit.Fail`.

   | Operation | Path | Input | Behavior |
   |---|---|---|---|
   | `list-goal-containers` | GET `/goal-containers` | `state` (`enum:"live,put_away,all"`; without it, live) | `GoalContainerList`: a flat list in `tree.Ordered()` order of the containers the reader may see, each with `parentId`, `depth`, `path`, `isPutAway` (it or one above it), `putAwayOn` (its own stamp) and its roll-up for this reader. `isMoreForParents` from `v.sight.Kept()`. With no container at all the answer is `{"containers": [], "isMoreForParents": false}` and nothing else. |
   | `get-goal-container` | GET `/goal-containers/{id}` | `kit.IDPath` | `GoalContainerDetail`: the container, its path, the containers directly inside it that the reader may see, each with its roll-up, and the goals directly in it that the reader may see. 404 for an id that does not exist and for one `Can` refuses. No hint. |
   | `list-goal-container-entries` | GET `/goal-containers/{id}/entries` | `kit.IDPath`, `kit.DayRange` | The container is found and checked first (404). Then the entries of every goal in `tree.Under(id)` that the reader may see, newest first, each with `goalId` and `goalTitle`. A range over 400 days is a 422. `isMoreForParents` is true when a goal under the container was refused. |

3. **What a hidden container does to the list.** A container `Can` refuses is not in the list, and neither is its name in any `path`. A container under it that has a rule of its own showing it to the reader is listed with a `path` that starts below the hidden one, and its `parentId` is left out, so it reads as a top container. `depth` stays the stored depth. This mirrors what `present.go` does for a goal's path.

**Tests** (`routes_containers_read_test.go`, `rollup_test.go`).

| Test | Proves |
|---|---|
| `TestAnEmptyDatabaseAnswersAnEmptyList` | `list-goal-containers` on a database with no container answers an empty `containers` and no other key but the flag; the JSON has no `starterContainers` |
| `TestTheTreeIsFlatAndInOrder` | Four levels read back as a container then what is under it, each with its depth and its path from the top |
| `TestStateChoosesLiveOrPutAway` | Without `state`, a put-away container and one under it are absent; with `put_away` only they are there, under the names they had, with `isPutAway` true on both and `putAwayOn` only on the stamped one; `all` answers both sets |
| `TestARollupCountsEveryDepth` | For a parent, a top container's counts equal the sum of the tracks under it at every depth; a per-person goal adds one per track; a countdown adds to `goalsOpen` and to no health count; the worst status is named |
| `TestARollupIsWordedByTheServer` | A container whose only `behind` goal stands alone reads "to pick up" with tone `attention`; one with a `behind` goal that adds up reads "behind" with tone `alert`; the parts' counts sum to the tracks that have a status; no percent and no amount is in the label |
| `TestARollupHoldsNoAmount` | The answer's JSON for a tree with large targets holds no key ending `Milli`, no `percent` and no `fraction` anywhere under `rollup` |
| `TestARollupLeavesOutWhatIsHidden` | As a device, a goal under a `parents` rule is in no count; a container holding only that goal has all counts zero; `isMoreForParents` is true. As a parent the counts include it and the flag is false. |
| `TestAHiddenContainerIsNotInTheTree` | As a device, a container under a `parents` rule is absent, its name is in no `path`, and a container inside it given back to everyone is listed with no `parentId` |
| `TestAPutAwayContainerIsScoredAsOfItsDay` | A container put away last month holding a goal that was on track that day: its roll-up says on track today, after `env.Clock.Advance` by two months with nothing logged |
| `TestContainerDetailHoldsWhatIsDirectlyInside` | `get-goal-container` answers the containers and goals directly in it and not those two levels down; 404 for a hidden one, the same body as for a missing one |
| `TestContainerEntries` | Entries of goals three levels down are in the list, newest first, each with its goal's id and title; a range over 400 days is a 422; entries of a hidden goal are absent and the flag is true |
| Platform tests | The nine read operations pass `TestEveryOperationEnforcesItsCapability` and `TestASwitchedOffModuleDoesNotAnswer`; `TestOpenAPIDocumentIsCommitted` passes after `make openapi` |

**Done.**

- [ ] Nine read operations answer in all. `make openapi` leaves no diff.
- [ ] `internal/wire` is unchanged by this step, or the change was agreed and is named in the pull request.
- [ ] No query runs inside a loop over containers or goals.
- [ ] `make check` is green.

---

### P3.5 The seed

**Inputs.** [07](../architecture/07-backend-and-api.md) section 14 (the table of what is seeded and what each row exercises). [02](../architecture/02-model.md) sections 6, 11, 12. [05-widgets-and-boards.md](../architecture/05-widgets-and-boards.md) section 5.3 (the drawings each type allows). `internal/seed/seed.go` (`Env`, `Day`, `At`). `internal/themes/service.go` (`Seed`) as the pattern.

**Depends on.** P3.1. **Runs with.** P3.3, P3.4.

**Owns.** `internal/goals/seed.go` (**new**): the method `Seed(ctx context.Context, env *seed.Env) error` on `*Service`, which makes the service a `modules.Seeder`. `internal/goals/seed_test.go` (**new**).

**May append to.** "Build corrections".

**Must not touch.** `internal/goals/service.go` (the method is declared in `seed.go`; the `Service` type already exists in the stub and in P3.3's version). `internal/seed/seed.go`. `internal/modules/modules.go`. `queries.go`, `rules.go` (report a missing query).

**Builds.**

1. **How it writes.** Through `createContainer`, `createGoal` and `insertEntry` only, inside `env.DB.InTx`, every row with an explicit time from `env.At(day, hour, minute)` and every day from `env.Day(offset)` or `env.Today`. No literal date and no clock read: the seed must look the same whenever it is run.
2. **How it finds people.** `seed.Env.P(name)` needs the sample family's names, and `seed.Env`'s map of them is unexported, so a test cannot fill it. The Goals seed therefore reads `env.DB.PeopleList(ctx, true)` and takes, by role and order, the first parent, the second parent, the first kid and the second kid. In this document they are Alex, Jo, Fi and Wren. No person's name is a literal in `seed.go`. A database with fewer than two parents and two kids is an error with a sentence. 07 section 14 says the same.
3. **What it writes.** The table of 07 section 14, with these additions and limits. Every name, target and value is made up; none is taken from any real plan or budget.

   | Seeded | Detail |
   |---|---|
   | A tree three levels deep | A top container named for the calendar year of `env.Today`, with that year's dates and a note of free words; inside it "Getting outside"; inside that "Time with the kids" with one habit for Fi and one for Wren |
   | A second top container, "Trips" | A checklist with a gate step, and a countdown |
   | An empty container | Nothing in it |
   | A put-away container, "Summer", stamped about four months before `env.Today` | Two goals closed on or before that day, one `reached` and one `missed` |
   | One goal of each of the five types | So each drawing of 05 section 5.3 has a goal that may be drawn that way; one `count` has a target of 24 or less (for `boxes`); one goal is tracked `each` (for `rows`) |
   | Every ownership case | One person (Alex's weekly miles); one each (a `measure` for Fi and Wren); shared with equal owners (a `count` for Alex and Jo, and one owned by Fi and Wren only); household ("Dinner at the table") with entries whose `person_id` is empty and whose `recorded_by_id` is set |
   | Every rhythm | `day` (a daily count); `week`; `month` (a year's count paced by the month); `quarter` (a year's count of four); `year` (a count repeating by the year, not paced); `each` (the checklist); `whole` (a count by a date, not paced) |
   | Every state | Active; done (target reached, not closed); closed as `reached`, `missed`, `dropped` and `replaced` (the last with the goal that replaced it); archived |
   | Health | `none` with "Not started" (a goal made today); `on_track`; `on_track` and done for the running window; `push` (two missed windows); `behind` (three missed windows, and one past its end date, "Overdue"); a reached target |
   | Streaks | A weekly habit begun more than a year before `env.Today` with an entry in every week since, so it crosses a 1 January unbroken; a weekly count with one missed week eight weeks back, so its streak restarted; an open-ended habit |
   | Catch-up | One repeating `count` with `is_catch_up` true, a week that ended short and the next week over by more than the shortfall |
   | A fixed-day habit | Fi's, with one scheduled day last week missed |
   | A long goal | A `measure` whose end date is two years after `env.Today` |
   | A repeat | A closed count and the goal that does it again (`continues_kind = 'repeat'`), so a series id differs from a goal id |
   | Entries | Up to and including `env.Today`, none after |
   | Who sees | One top container, "For the parents", with one goal in it, shown to the parents only; and one goal shown to the parents only inside a container everyone sees |

   - **No `over`.** `over` needs a cap, and no built-in type offers one ([02](../architecture/02-model.md) section 16, call 11). The seed writes only what the form could make, so it has no `over`; P3.3's `TestOverIsWorded` covers the status.
   - **No goal from an offer and no money goal.** There is no such built-in type, and the seed may not name a module or an offer key.
   - **Not seeded in this phase:** a goal that "kept going elsewhere" out of the put-away container, and an entry with recorded edits. Both need `00030` and are added to the seed by P5.1.
4. **The visibility rules.** Written with the platform's store, after the rows exist: `env.DB.VisibilityPut(ctx, store.VisibilityRule{Thing: containerThing(id), Audience: store.AudienceParents})`, and the same with `goalThing(seriesID)`. The seed never names the `visibility_rules` table.
5. **`seed_test.go`** also exports to the package's other tests a helper, `seeded(t, env *apitest.Env)`, that makes the sample family (`env.People(t)`), builds a `seed.Env` from `env.DB`, `env.Clock` and `home.LocalNow`, and runs `Seed`. P3.7 uses it.

**Tests** (`seed_test.go`, over `storetest.Open(t)` and, for the last, `moduletest.New(t)`).

| Test | Proves |
|---|---|
| `TestTheSeedCoversTheScreens` | After `Seed`: at least one goal per built-in type key (read from `types.NewRegistry().All()`, not from literals); every rhythm value the schema allows is on some goal; all four ownership cases; every outcome; one archived goal; a tree of depth three; a put-away container; an empty container; a series of two goals |
| `TestTheSeedWritesNothingAfterToday` | No entry is dated after `env.Today`; with the clock set a year later the same holds |
| `TestTheSeedNamesNoOne` | `seed.go` holds no string literal equal to a person's name in the sample family (read from `seed.Family`) |
| `TestAHouseholdEntryInTheSeedCreditsNobody` | Every entry of the household goal has no `person_id` and has `recorded_by_id` |
| `TestTheSeedHidesOneContainer` | `env.DB.VisibilityList` holds exactly the two rules, both `parents` |
| `TestTheSeedRunsTwiceOnTwoDatabases` | Run on two fresh databases at the same clock, the row counts are equal: nothing in it is random |
| Platform tests | `TestMigrationsRollAllTheWayDown` is unaffected; any test that runs every module's seed (`Registry.SeedSteps()`) passes |

**Done.**

- [ ] `make seed` with `WORKER=N` (its own `homedashboard_w<N>`) succeeds after `make migrate`. Never on the main checkout's database ([README.md](README.md), section 6.2).
- [ ] No real name and no real amount is in the file.
- [ ] `make check` is green.

---

### P3.6 Shared (alongside): the old goal contract is removed

Part R1, server half ([08-shared-platform.md](../architecture/08-shared-platform.md)). Replace and delete; nothing old is kept alive.

**Inputs.** 08 part R1. [07](../architecture/07-backend-and-api.md) section 1. The files below, read whole.

**Depends on.** P3.4 (the new reads exist, so nothing is left without a contract). **Runs with.** P3.5 if it is still open.

**Owns, in this phase.** `internal/home/home.go`. The deletions listed below in files other steps do not touch.

| File | Remove |
|---|---|
| `internal/home/home.go` | `GoalStatus`, `VizCell`, `GoalViz`, `GoalSlice`, `PillarGoals`, `GoalChip`, `GoalCheckin`, the `GoalSource` interface, and the `Goals` field of `Sources` |
| `internal/modules/modules.go` | The `home.GoalSource` branch in `connect`, and `GoalSource` in the package comment. Nothing else in the file. |
| `internal/modules/modules_test.go` | `src.Goals` in `TestNewConnectsWhatTheServicesOffer` |
| `internal/wire/shared.go` | `GoalStatus`, `VizCell`, `GoalViz`, `GoalSlice` |
| `internal/wire/wire_test.go` | Their four lines in the list |
| `internal/httpapi/routes_todos.go` | The `quick-log-goal` registration, `quickLogGoal`, `goalSliceOutput`, `toWireGoalViz`, `toWireGoalSlice` |
| `internal/httpapi/todos_test.go` | `TestQuickLogAnswers409UntilGoalsLand` and `quickGoals` |
| `internal/goals/service.go` | `Slices`, `ByPillar`, `Checkins`, `QuickLog`. `Key`, `Todos`, `SetDone` and `Dates` stay: the service is still the to-do source `goal` and a date contributor, answering nothing until phase 6. |
| `web/src/test/wireFixtures.ts`, `wireFixtures.test.ts` | The builders `goalStatus`, `vizCell`, `goalViz`, `goalSlice`, their imports and their lines in the map |
| `docs/api.md` | `GoalSource` in the table of what a service brings |

**May append to.** Generated: `web/src/lib/wire.ts`, `web/src/lib/routes.ts`, `api/openapi.json`; "Build corrections".

**Must not touch.** `wire.Pillar`, `wire.PillarList` and `list-pillars`: they are the platform's and are not part of R1. `web/src/shared/ds/progress/Goal*.tsx` and `web/src/modules/goals/**`: the design-system half of R1 is P4.3a's. `web/src/shared/board/metric.ts`: the `Metric` half is P1.6's. `internal/year`.

**Builds.** The deletions, then `make types` and `make openapi`. Before deleting, confirm what this document confirmed on the working tree: no file under `web/src` outside `lib/wire.ts`, `lib/routes.ts` and the two fixture files names `GoalSlice`, `GoalViz`, `VizCell` or the quick-log route, and the old web module imports no goal type from `lib/wire`. If that has changed, stop and report.

**Tests.**

| Test | Proves |
|---|---|
| `TestTheOldGoalContractIsGone` (**new**, `internal/goals/names_test.go`, appended) | A walk of the repo's `internal/`, `web/src/lib/`, `web/src/test/` and `api/openapi.json` finds none of `GoalSource`, `GoalSlice`, `GoalViz`, `VizCell`, `PillarGoals`, `GoalChip`, `GoalCheckin`, `quick-log`; the test builds each needle from two halves so it does not find itself |
| `TestNewConnectsWhatTheServicesOffer` (edited) | The to-do sources are still `chore`, `goal`, `mealPrep`, `task`; `goal` still maps to `goals`; the date contributors are still found in order |
| `TestOpenAPIDocumentIsCommitted`, `TestEnumTagsAgree`, `TestFoundationTypesHaveSchemas` | Pass after regeneration |
| The web gate | `wireFixtures.test.ts` passes; type-check finds no use of a removed type |

**Done.**

- [ ] `quick-log-goal` is not in `api/openapi.json` or `routes.ts`.
- [ ] `goals.Service` still satisfies `home.TodoSource` and `home.DateContributor`, proved by `modules_test.go`.
- [ ] The old Goals page still builds and its tests pass, untouched.
- [ ] `internal/modules/modules.go` and `modules_test.go` hold the deletion and nothing else ([README.md](README.md), section 5.3, gives this step the file for this phase).
- [ ] `make check` is green.

**Likely to trip.** CLAUDE.md, "The gate": dead code and unused exports fail lint on both sides (`make ui-deadcode` is in the gate), so a half-removed builder or converter is caught there; finish the removal, do not suppress.

---

### P3.7 Exit: the phase proved through HTTP

**Inputs.** Every step above, merged into `goals/phase-03`. [06](../architecture/06-people-and-visibility.md) section 9. [07](../architecture/07-backend-and-api.md) section 16.2. `docs/visibility.md` (the test it prescribes).

**Depends on.** P3.4, P3.5, P3.6. **Runs with.** Nothing.

**Owns.** `internal/goals/phase3_test.go` (**new**). The written walk in the phase's pull request.

**May append to.** "Build corrections". **Must not touch.** Any non-test file. A defect found here goes back to the step that owns the file, as a fix on that step's branch or a new step; it is not patched into the exit step.

**Builds.** Tests only, each on `moduletest.New(t)` with P3.5's `seeded(t, env)` unless it says fixtures. Readers: the bare wall is `env.AsDevice(t)`; Fi and Wren are `env.AsPerson(t, id)`; a parent is `env.AsParent(t)`; a token is `env.AsService(t, scope)` at `read`, `write` and `admin`. If phase 1 has merged to main and the phase branch holds it, Fi is also read through a face session; that is extra, not required.

| Test | What it does | What it proves |
|---|---|---|
| `TestAGoalIsSeenByWhoItIsFor` | A parent calls `put-visibility` three times: a seeded habit is given to Fi (`people`); a container is given to the parents; a goal inside that container is given back to everyone. Then all nine reads and `GET /visibility` are made as each reader. | Fi and the parents get the habit; Wren, the wall and the `read` and `write` tokens do not. Only a parent and the admin token get the container: it is in nobody else's tree, path, detail or entries, `list-all-goal-entries` included, and a goal in it read by its series is a 404. Everyone gets the goal inside it, listed at the top with an empty path. Each hidden thing asked for by id is a 404 with the same body as a missing id. No answer holds a count or a name of what was left out. Whoever is sent a goal is sent its values whole. |
| `TestTheWallIsToldThereIsMore` | The seed as it stands, read as the wall and as a parent. | As the wall, "For the parents" is in no row of `list-goal-containers`, its goal in no row of `list-goals`, neither in any roll-up count, and `isMoreForParents` is true on both lists. As a parent both are there, the top-level counts are larger by exactly that goal's tracks, and the flag is false. |
| `TestNoAmountInALogOrAnEvent` | Fixtures with sentinel values in a target, an entry and a note. The server is started with `apitest.WithLog` capturing. Every one of the nine reads is made as every reader; a hidden id (404), a range over 400 days (422), a bad date (422) and a changed setting are provoked. | The sentinel, in thousandths and in each formatted form, is absent from the captured log, from `GET /logs` as a parent, from `env.Published(t)` and from `GET /notices`. In this phase the test covers reads; it grows with every write and job in phases 5 to 7. |
| `TestTheWallAtThreeClocks` | Fixtures: on 15 December 2026 a whole-year count for 2027 is made (frame `year`, due 31 December 2027). `list-goals` with no parameters is read that day, then after `env.Clock.Advance` to 15 June 2027 with entries logged on the way, then after an advance to 15 January 2028 with nothing done since. | In December the goal is in the list and `active`, with "Not started". In June it is in the list, counted from 15 December, and its status is what 03 gives for its entries. In January it is still in the list, not closed, reading `behind` with "Overdue". Each time the answer is every goal live that day; no request named a year and nothing was stored or run between the reads. |
| `TestALongGoalKeepsOneStreak` | The seeded habit begun more than a year back. | `get-goal` answers a streak equal to its count of whole weeks, across the 1 January inside it; `list-goal-entries` in two ranges under 400 days returns its whole history between them. |
| `TestThresholdsChangeAStatus` | A seeded goal two missed windows in reads `push`. A parent sends `update-module-settings` with `pushAfter` 3 and `behindAfter` 5. | The same goal reads `on_track` on the next read, with nothing else changed; the container's roll-up moves one track from `push` to `onTrack`. |
| `TestGoalsSwitchedOff` | A parent switches the module off with `update-module`. | Each of the nine routes answers 404; `GET /visibility` lists no thing whose module is Goals; switching it on brings both back. |

**Done.**

- [ ] All seven tests pass on the phase branch.
- [ ] The written walk is in the pull request: for each test, what was read, as which reader, at which clock, and what came back, in words.
- [ ] Section 6 below has been run by a reviewer who built none of the steps.
- [ ] `make check` is green.

## 5. Shared files in this phase

| File | Class ([README.md](README.md) section 5) | Owner in this phase |
|---|---|---|
| `internal/store/migrations/00029_goals.sql` | single owner | P3.1 |
| `internal/store/migrations/migrations.lock` | generated | P3.1 |
| `internal/store/goals_test.go` | single owner | P3.1 |
| `internal/goals/queries.go`, `tree.go`, `rules.go`, `fixtures_test.go`, `imports_test.go` | single owner | P3.1 |
| `internal/kit/sight.go` | single owner | P3.2 |
| `internal/goals/service.go` | single owner | P3.3; P3.4 appends one line to `Routes`; P3.6 deletes four methods |
| `internal/wire/goals*.go` | single owner | P3.3 |
| `internal/goals/routes_read.go` | single owner, in order | P3.3, then P3.4 |
| `internal/goals/things.go`, `present.go`, `series.go`, `can.go`, `settings.go` | single owner | P3.3 |
| `internal/goals/names_test.go` | append-only | P3.3 creates; P3.6 appends |
| `internal/goals/rollup.go` | single owner | P3.4 |
| `internal/goals/seed.go`, `seed_test.go` | single owner | P3.5 |
| `internal/home/home.go` | single owner | P3.6 |
| `internal/modules/modules.go`, `modules_test.go` | single owner | P3.6, the deletion only |
| `internal/wire/shared.go`, `internal/httpapi/routes_todos.go`, `todos_test.go` | single owner | P3.6 |
| `internal/wire/wire_test.go` | append-only | P3.3 adds; P3.6 removes four lines |
| `web/src/test/wireFixtures.ts`, `wireFixtures.test.ts` | append-only | P3.3 adds; P3.6 removes four builders |
| `web/src/lib/wire.ts` | generated | P3.3, P3.6 |
| `api/openapi.json`, `web/src/lib/routes.ts` | generated | P3.3, P3.4, P3.6 |
| `docs/visibility.md` | repo doc | P3.2 (the hint), then P3.3 (the Goals lines) |
| `docs/api.md` | repo doc | P3.3 (values), then P3.6 (the table of interfaces) |
| `internal/goals/phase3_test.go` | single owner | P3.7 |
| Architecture docs corrected, and "Build corrections" | append-only | Whichever step finds the error |

Not changed by this phase: `docs/catalogue.json`, `web/src/app/modules.ts`, anything under `web/src/modules` or `web/src/shared`, `internal/seed/seed.go`, `internal/year`.

## 6. Exit check

The integration step is P3.7. A reviewer who built none of the steps runs this on the rebased phase branch, in a worktree of its own.

```bash
make tools ui-install
make db-up
make check                                   # exactly what CI runs
make types openapi migrations-lock           # generators leave no diff:
git diff --exit-code
go test ./internal/goals/... -run 'TestAGoalIsSeenByWhoItIsFor|TestTheWallIsToldThereIsMore|TestNoAmountInALogOrAnEvent|TestTheWallAtThreeClocks|TestALongGoalKeepsOneStreak|TestThresholdsChangeAStatus|TestGoalsSwitchedOff' -count=1
git diff --stat goals/phase-02...goals/phase-03   # no file outside section 5
```

Then one read-only pass on seeded data, on the worktree's own database:

```bash
WORKER=N make db-create migrate seed   # N is your own number (CLAUDE.md, The gate)
WORKER=N make dev-backend
```

With the server up, the reviewer reads `GET /api/v1/goal-containers` and `GET /api/v1/goals` from the enrolled wall and once as a signed-in parent, and checks by eye: the tree is in order; "For the parents" is absent for the wall and `isMoreForParents` is true; no roll-up holds an amount; every goal has a worded status. Never `make db-down` or `make db-reset`, and never the main checkout's database.

The reviewer also checks, against the code and not the description:

1. Section 1's seven round 11 points, one by one.
2. `grep` finds no `starterContainers`, no `is_parents_only`-like column and no comparison of a type key with a literal under `internal/goals` and `internal/wire/goals*.go`.
3. Every architecture doc this phase corrected has its line in [../architecture/10-decisions.md](../architecture/10-decisions.md), "Build corrections".
4. The phase's pull request, which targets `goals/phase-02`, has `make check` green in CI. The owner merges it, in order, whenever they choose; phase 4 is cut from `goals/phase-03` as soon as this check passes and does not wait.

## 7. Risks and what is not verified

How this document settled the two places the plan's brief and the architecture differ.

| # | Between | Settled as | Corrected by |
|---|---|---|---|
| 1 | The plan's brief gives P3.4 its own file `routes_containers.go`; 07 section 2.1 gives that name to phase 5's container writes and puts all reads in `routes_read.go`. | 07's names. P3.4 adds its handlers to `routes_read.go` after P3.3 has merged; the two steps are serial, so no file is shared in tandem. | Nothing to correct in 07 |
| 2 | The plan asks the seed for "every health value"; no built-in type is a cap (02 section 16, call 11), so the form cannot make an `over`. | The seed has no `over`; a fixture test covers it. | Nothing to correct |

Not verified:

| What | Risk | Where it is settled |
|---|---|---|
| The migration has never been applied. 02 lists as unchecked: whether the schema test accepts columns inside composite foreign keys, and constraint names. | A table shape may have to change before any query is written. | P3.1's first task |
| The kernel and the registry do not exist on main. Every `score` and `types` name here is from 03. | A signature may differ after phase 2. | Each step reads the code as phase 2 merged it and corrects 03 or this document |
| `Counting` and the unit's step are columns of `goals` (`counting`, `step_milli`) that the type fills when the goal is made, so a goal whose type is gone scores the same. P3.3 step 5 reads the columns. | None for a goal whose type is in code: the type wrote the columns. | P3.3 step 5; 03 section 2 and 04 section 5 say the same. |
| The `WeekBound` rule (every live step that is not a gate has `week_of`) is this document's; no architecture doc states one, and the treatment of a gate with no week is this plan's call. | A plan made by the Workout module could need a different rule. | P3.3 step 5; revisited when L2 of [phase-09-later.md](phase-09-later.md) is scheduled |
| How `series.go` obtains the earlier goal's marks for `Track.Before`. | `score.Within` may not return what the streak walk needs. | P3.3, part D |
| The meaning of `state: done`. | Phase 4's `isDoneShown` switch and the roll-up's `goalsDone` depend on it. | 07 section 5.1. |
| Cost of a read. Every `list-goals` and `list-goal-containers` loads every live entry of every live track and scores it; a habit kept for years has thousands of rows. Nothing is cached, by design ([03](../architecture/03-scoring.md), principle 1). | Slow reads on the wall after a few years. | Measured in P3.7 with the seed's year-long habit. If a read is slow, the fix is a bounded entry read per rule (a level needs only its newest readings; a goal that stands alone needs entries back to its oldest unbroken window), as a later step. Not a stored score. |
| A put-away container in this phase shows what is in it today, not what was in it on the day. | Wrong only after a goal is moved out, which no route can do before phase 5. | Phases 5 and 6 |
| `sight.Kept()` is true for the wall when a goal is shown to one kid only, although a parent's PIN is not the only way to see it. | The words "More for parents" are still true. | Open point in [06](../architecture/06-people-and-visibility.md) section 6; not this phase's to settle |
| Whether `docs/sql.md` lets a package split SQL across files. | None here: all SQL is in one `queries.go`. | Open in 07 section 17 |
| The platform's sample family in `internal/seed/seed.go` and in the doc comments of `internal/apitest` uses names this doc set does not repeat. | A Goals test that calls `env.Person(t, name)` would have to write one. | Goals tests take people from `env.People(t)` by role and order. Renaming the sample family is a platform change outside this plan. |
| `TestGoalsNamesNoModule` and a word that is also a module's id (two ids on main are everyday words a status line may use). | A wording template that is exactly such a word fails the test. | The sentence is written longer; the test is not weakened |

## 9. Handoff notes (2026-12-16, not yet folded into the sections above)

State: P3.1, P3.2, P3.3 and P3.5 are merged on `goals/phase-03` (pushed; P3.3 on 2026-12-16, on the homedev VM, finishing the partial work kept from the Mac). Next: P3.4, then P3.6, then P3.7.

## From P3.1 (schema) — not yet applied
- Round-trip seeder key is "29_goals" (follows the migration number), not "27_goals".
- Every table-level CHECK, the two composite FKs and the step-value CHECK are named (e.g. goals_catch_up_check, goal_tracks_person_fkey); update 02 §13.3 to the names in internal/store/migrations/00029_goals.sql.
- The overlap query keeps a goal open past its end date live (model 5.1), so a 2026–2028 goal is found in a 2029 range unless closed; P3.3's TestListGoalsByRange must expect that.
- createGoal returns madeGoal (goal with people, tracks, steps), not goalRow.
- listGoalLinks also returns continues_kind.
- listGoalsByState accepts only closed and archived; active and done are read with listGoalsLive.
- listSteps returns removed steps too; callers filter.
- Rule added: a goal for named people needs at least one owner.
- "A goal with no container" is a NOT NULL refusal (no constraint name); tests check the column.


## From P3.5 (seed) — not yet applied
- seeded(t, env *apitest.Env) cannot live in package goals (import cycle apitest→modules→goals). Built as exported Seeded(t, db *store.DB, clk clock.Clock) *seed.Env in seed_test.go. P3.7's phase3_test.go must be package goals_test, calling env.People(t) then goals.Seeded(t, env.DB, env.Clock).
- Seed tests run over storetest, not moduletest.New (same cycle).
- newContainer takes no creation time; createContainer gets one fixed env.At(...) instant.
- Flaky: internal/httpapi TestPinSessionThroughTheAPI answered 500 once (seen twice now across steps, also TestAnEmptyDatabaseReachesAdminWithTwoCommands 500 on PIN sign-in). Worth a look.

## From P3.3 (service core) — not yet applied
- `TestGoalsNamesNoModule` has a second exemption beside the topics: constants of type `types.UnitKind`. The unit kind `money` is a schema value (`goals.unit_kind`) spelled as a module id; it names no module and no rule reads it. Fold into the test's description in P3.3 and into 04 section 9.
- "today" in a "last" line is a module id; `agoWords` says "earlier today" instead ("Last done earlier today").
- `GoalTrack.series` is one point per day *with an entry* (07 section 10.3, which wins). The plan's "366 points for `year`" holds only for a goal logged every day; `TestSeriesReachesAsFarAsItsSpan` logs every day.
- `kit.DayRange` refuses when `to - from > 400`, so 400 days apart (401 days counted) is allowed. "A range over 400 days" in the tests is 401 days apart.
- A container below a hidden one inherits its rule (the nearest rule decides), so its name is cut from a goal's path unless it has a rule of its own. `TestAGoalInAHiddenContainerHasNoPath` gives it one.
- Goals' pages (`goals.page`, `goals.page.year`, `goals.page.reset`) are listed in `GET /visibility` beside its things; `TestThingsListTheTree` reads only the tree's ids.
- `listGoals` counts a closed goal's track in the roll-up's `counts` when a range reaches it (`goalsOpen` does not count it). P3.4 should settle whether `counts` is open goals only.
- Wording from phase 2's templates worth a look in phase 4: "1 books", "1 steps each time" (no singular), a checklist with nothing done reads "Some steps done", and a share under one unit with no decimals prints "0 books each month".
- The wire-fixture builder for `GoalContainerRef` is `goalContainerReference` (the lint refuses `Ref`); the builders map key is still `GoalContainerRef`. `wireFixtures.test.ts` now holds every Goals wire type to a builder.

## From P3.4 (containers and the roll-up) — not yet applied
- The roll-up is built once per request (`holdings` in `rollup.go`): every goal the reader may see is added to each container on its path. A live container counts open goals only; a closed goal in a live container is in no count. A put-away container counts what it holds, closed or not, scored as of its put-away day, and the live containers above it do not count it. This settles P3.3's open question for containers; `list-goals` with a range still counts a closed goal's track (unchanged).
- A container shown by its own rule beneath a hidden one is listed with no `parentId`, a path of its own name alone, and its stored `depth`. The plan's "listed at the top" is that; `depth` is not renumbered.
- `list-all-goal-entries` and `list-goal-container-entries` share `entriesAcross`.

## From P3.6 (the old contract) — not yet applied
- `TestTheOldGoalContractIsGone` matches each name as a whole word: the plug-in seam's `GoalSourceState`, `GoalSourceOK`, `GoalSourcePartial` and `GoalSourceMissing` (`internal/home/goaloffers.go`) share the prefix and stay. It skips `internal/httpapi/webui`, the git-ignored build output, where the old Goals page (phase 4's) still says quick-log.
- Also changed beyond the table: `kit.OwnedBy`'s comment (it named the quick-log), the quick-log block at the end of the switch-off test in `internal/httpapi/areas_test.go`, and `quick-log-goal` in `auth_test.go`'s capability list.

## From P3.7 (exit) — not yet applied
- The tests found one defect, fixed on `goals/p3.5-seed-weekdays`: the seed paced "Practice piano" (fixed weekdays) by the week; the kernel requires rhythm `each`, so every scored read of the seed answered 500. The schema does not hold this pairing (`weekdays` needs `period = 'week'` only); a later migration could add `CHECK (weekdays IS NULL OR rhythm = 'each')`. A single goal that fails to score fails the whole list; worth deciding in phase 5 whether a list should skip it and log.
- The seed writes nothing after today, so this week's later days have no entries when it is run on a Monday. `TestALongGoalKeepsOneStreak` expects one swim per whole week (60), not 61.
- The P3.7 tests run the seed on the made-up family (`TheFamily`, then `Seeded`), not `env.People` (the sample family), because tests are made-up-family only.
- Section 6's `export DEV_DB=… LISTEN_ADDR=… VITE_PORT=…` line is stale: since #23 the Makefile derives the database and ports per checkout (`make ports`). Run `make db-create migrate seed` and `make dev-backend` with nothing exported.
- PR: #24, against `goals/phase-02`. Section 6's independent review has not been run.
