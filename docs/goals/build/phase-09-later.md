# Phase 9. Later: Chores and Workout plug-ins, grants, overlays

> **Historical, frozen 26 Dec 2026.** Kept as written and no longer updated. Goals was built in slices on main instead of these phases. The code and [10-decisions.md](../architecture/10-decisions.md) section 9 are the truth.

Status: a parking document. **Nothing here is scheduled and nothing here is built.** It lists what phases 1 to 8 leave out on purpose. Each item is a sketch: what it is, why it waits, what would schedule it, what it would touch, what it must not touch, the questions to answer first, and a rough list of steps. The designs are in [../architecture/](../architecture/); this document is about the work. The rules every step follows are in [README.md](README.md), sections 5 to 8.

Items are labeled L1 to L11. They are not step ids and they are not an order. No agent is ever handed an item of this document as a task: a scheduled item is first rewritten as a numbered phase document (section 6.3).

Names marked **new** do not exist on the working tree (`2a4d11b`). A name marked **new (phase N)** is built by an earlier phase of this plan and does not exist on main either. A name marked **proposal** is this document's suggestion and is fixed only when the item is scheduled.

## 1. Goal of the phase

### 1.1 The rule that governs every item

**Adding a plug-in changes nothing in Goals.** A module that offers goals writes its own offers, readings, templates and tiles, and nothing under `internal/goals`, `internal/wire/goals*.go` or `web/src/modules/goals` changes ([../architecture/04-plugin-seam.md](../architecture/04-plugin-seam.md), section 9). Phase 8 proves this with Money.

If a plug-in seems to need a change in Goals, the plug-in is not what changes. **The seam is changed first, for every module**, as its own reviewed work:

1. The need is written in [04-plugin-seam.md](../architecture/04-plugin-seam.md) in words that name no module ("an answer may say how far the running window has got", never "Chores' five of six").
2. The declaration in `internal/home` changes, `home.ValidGoalOffer` and `offertest.Contract` (both **new (phase 2)**) learn the new field, and the fake offer `example.waterings` in `internal/example` (**new (phase 2)**) uses it.
3. Goals' half is built and `TestAnOfferBecomesAGoal` (**new (phase 7)**) is extended to walk it with the fake offer.
4. Only then does the plug-in that wanted it use it.

The same holds for a platform part. A part a later item needs that a second module could use unchanged is built in platform files as its own step, never inside the module that first wanted it ([../architecture/08-shared-platform.md](../architecture/08-shared-platform.md), section 1).

### 1.2 What exists when this phase "ends"

Nothing new. The phase has no end. When phase 8's exit check has passed, the state is:

| Exists | Does not exist |
|---|---|
| Goals with five hand-logged types, the seam, and Money as its one real plug-in | A Chores offer, a Workout module, a Strava connection, a StrongLifts import |
| Every platform part [08](../architecture/08-shared-platform.md) marks "first" or "alongside", and the server half of S4 | The parts [08](../architecture/08-shared-platform.md) marks "overlay later" |
| Managing a goal is a parent's (`auth.CapParent`). Skipping a window and setting time away are a parent's too | Grants, `goal_grants`, a `mayManage` rule |
| A person arranges their own page (`me.<id>`) unless a parent locked it; a parent arranges every other board, Goals' included (main's `canArrange`) | A person arranging their own Goals board |
| Time away, set by a parent for a person or the household (`goal_skips`, kind `away`, **new (phase 5)**) | A module proposing time away from what it knows |
| This document | A phase document for any item below |

### 1.3 The items

| Id | Item | Kind | Trigger, in one line |
|---|---|---|---|
| L1 | Chores plug-in: a person's weekly jobs as a goal (routines), and travel proposing time away | plug-in | Chores has real tables and endpoints |
| L2 | Workout module, with Strava and a StrongLifts import | new module and plug-in | The owner schedules it; starts with a live connection test |
| L3 | Grants that let a kid change their own goal | Goals, with a platform alternative | Kids have PINs |
| L4 | The to-do list on screen asking who it is | platform (screen half of S4) | Me and Today read `GET /todos` |
| L5 | A kit helper for a record of edits | platform | A second module needs an edit history |
| L6 | The hidden-numbers hold kept on the server | platform | The browser-kept hold proves too easy to lose |
| L7 | A PIN for a proxy sign-in, or full sign-in on every non-wall device | platform | The owner decides it |
| L8 | A value on or off per thing, beside who sees it | platform | The owner's "one day" arrives |
| L9 | Other sources: Calendar, Meals, the reset as an offer | plug-ins | Each module becomes real |
| L10 | Small extensions, one line each | mixed | Somebody asks for one |
| L11 | Not Goals' at all | platform issues | Never, from this folder |

## 2. Depends on

Every item assumes phases 1 to 8 are built and the owner has merged them to `main`. Beyond that:

| Item | Needs first | Why |
|---|---|---|
| L1 | Chores' own data model and endpoints (not part of this plan); the seam decisions of L1's open questions | An offer answers from the module's own tables ([04](../architecture/04-plugin-seam.md), section 3.2). Chores has none today. |
| L2 | The live connection test; answers to seam open points 1, 3 and 8 ([04](../architecture/04-plugin-seam.md), section 12) | Strava has never been called from this code. The three points decide whether Workout's first offers are all it ships. |
| L3 | Kids with PINs; the choice between a Goals table and the platform's "may change" audience | A face session without a PIN proves nothing about who tapped. |
| L4 | P1.14 (`useAskWho`, **new (phase 1)**), P6.3 (S4 server half, **new (phase 6)**), and Me and Today reading the API | The screen half has nowhere to land while the list is a sample store. |
| L5 | A second module with an edit history to keep | One user is not enough to abstract from. |
| L6, L7, L8 | The owner's decision | None is designed. |
| L9 | Each module's own tables | As L1. |

Docs to read before scheduling anything here:

| Doc | For |
|---|---|
| [09-plugins.md](../architecture/09-plugins.md), sections 2 and 3 | The Chores and Workout sketches. **Authoritative** for offer keys, fields, readings and templates; this document does not repeat them. |
| [04-plugin-seam.md](../architecture/04-plugin-seam.md), sections 3, 9, 10 and 12 | The contract, the "must not" list, how a plug-in is written and tested, the open points |
| [08-shared-platform.md](../architecture/08-shared-platform.md), section 4 and section 6 "Overlay later" | The candidates struck and the parts parked |
| [10-decisions.md](../architecture/10-decisions.md), section 6 | Every open question, with its recommended answer |
| [02-model.md](../architecture/02-model.md), section 14; [06-people-and-visibility.md](../architecture/06-people-and-visibility.md); [07-backend-and-api.md](../architecture/07-backend-and-api.md), section 5.7 | The grants sketch and who may manage |
| `docs/building-a-module.md`, `docs/integrations.md`, `docs/sql.md`, `docs/visibility.md`, `docs/widgets.md`, `docs/testing.md` | The schemes any of this code must follow |

## 3. Lanes

Nothing runs. The picture shows what each item waits for, and which items could run in tandem if they were scheduled together. No two items share a file except where the picture says so.

```
waits on a module that is not built            waits on the owner              waits on a second user
------------------------------------           ------------------              ----------------------
[Chores has tables + endpoints]                [kids have PINs]                [a 2nd module keeps
        |                                              |                         an edit history]
        v                                              v                                |
  seam additions for "so far",                 choose: goal_grants               L5 kit edit record
  skipped stretches, fixed target                  or "may change"
  (04 first, every module)                             |
        |                                              v
        v                                      L3 grants
  L1 Chores plug-in                                                            [Me + Today read
                                               [owner decides]                  GET /todos]
[owner schedules Workout]                        L6 server-kept hold                    |
        |                                        L7 proxy PIN / full sign-in            v
        v                                        L8 value on or off            L4 to-do asks who
  live connection test (owner's session)
        |
        +--> seam points 1, 3, 8 answered (04 first, every module)
        |
        v
  L2 Workout module  ..... its three first offers need no seam change

L9: one plug-in per module, each independent, each when its module has tables.
L10: independent one-line changes. L11: not here.
```

- **Tandem.** L1, L2, L3, L4 and L5 touch disjoint packages (`internal/chores`, `internal/workout`, `internal/goals`, `web/src/modules/me` with `today`, `internal/kit`) and could run at once, each as its own phase branch.
- **Serial.** Two items that both add to the seam (`internal/home/goaloffers.go`, **new (phase 2)**) are serial: the seam file has one owner at a time. Two items that both add a migration claim their numbers when they merge ([README.md](README.md), section 5.3).
- **L3 and L8 meet in one file.** A "may change" audience and a value switch are both second answers in the platform's visibility rule (`internal/home/visible.go`, `docs/visibility.md`). If both are wanted they are designed together.

### 3.1 What would make an item jump the queue

| Cause | Who says so | What happens |
|---|---|---|
| The owner asks for it | The owner, in a session or as an issue | The item is rewritten as a numbered phase document (section 6.3). Its open questions are answered with the owner first. |
| A second module needs the shared part | The agent building that module finds it would copy code out of Goals or import Goals | The platform part (L4, L5 or a seam addition) is built first, as its own step, and both modules use it. The other module's work waits for it. |
| A phase's exit check exposes the gap | The exit step's written walk, or a row of [wall-checks.md](wall-checks.md) the owner has tried | If the phase cannot be accepted without it, it becomes a new step in that phase. Otherwise it is added here as a line, with its trigger. It is never patched into the exit step. |

An idea that is none of these is parked as a GitHub issue labeled `idea`, not built.

## 4. The items

Each item has the same fields. "Sketch of steps" uses the step shape of [README.md](README.md), section 7, in short form; the real phase document expands every step to the full ten fields. Test names in a sketch are proposals.

### 4.1 L1. Chores plug-in (routines)

**What it is.** Chores offers "all of a person's weekly jobs" as a goal: offer `chores.routine`, one reading for each week in which the person had at least one job and every one was done, template `chores.weekly-jobs`. The tile shows "5 of 6" during the week, and the week counts once all are done. A routine goal lists no jobs and sends no to-do of its own: each job is already a to-do from the `chore` source. The design is [09-plugins.md](../architecture/09-plugins.md), section 2.

Also here: **travel proposing time away.** A week a person was away must not read as a miss, and since round 12 it need not: a parent sets time away for a person or for the household, and every goal it touches is skipped for those days (**new (phase 5)**; [02](../architecture/02-model.md), [03](../architecture/03-scoring.md)). What is left for later is a module saying so first: `home.ChoreSource.Travel` is declared on main (`internal/home/home.go`) and answers nothing today, and one day its answer could be offered to a parent as time away to confirm. That is not built, and nothing in phases 1 to 8 reads travel.

**Why it is later.** `internal/chores/service.go` is a stub: its to-do source, its `home.ChoreSource` and its date contributor each answer nothing, and there is no `queries.go`. The Chores screen reads sample stores (`web/src/modules/chores/choresStore.ts`, `grabsStore.ts`, `starsStore.ts`). An offer must answer from the module's own tables, so there is nothing to read. No hand-ticked stand-in is built in Goals in the meantime (round 11, Q54): until Chores is real, a routine goal cannot be made.

**Trigger.** Chores has real tables and endpoints: each job occurrence is stored with who it was assigned to, the period it belongs to and the day it was ticked for, and every tick and un-tick is a `kit.Op` whose `kit.Tells` names the topic `chores`.

**Would touch.**

| Where | What |
|---|---|
| `internal/chores/offers.go` (**new**) | `func (s *Service) GoalOffers() []home.GoalOffer` |
| `internal/chores/queries.go` (**new**, created by the Chores work) | The queries the offer reads with, through `store.QueryAll` and `QueryOne` |
| `internal/chores` tests | The contract and table tests below |
| `web/src/modules/chores/module.ts` | One `goalOffers` entry and one `goalTemplates` entry |
| `docs/catalogue.json` | Regenerated with `make catalogue` |
| [04](../architecture/04-plugin-seam.md), `internal/home`, `internal/example`, Goals | **Only** through the seam additions below, each made first and for every module |

**Must not touch.** `home.ChoreSource` (it cannot carry a goal and does not change). Anything under `internal/goals`, `internal/wire/goals*.go` or `web/src/modules/goals` in the plug-in's own change. Any `goal_*` table from Chores' SQL. The `goals` topic. A to-do for the routine itself.

**Open questions to answer first.** The first four are seam decisions, settled in [04](../architecture/04-plugin-seam.md) before any Chores offer code ([09](../architecture/09-plugins.md), section 2.7).

| # | Question | Recommended answer |
|---|---|---|
| 1 | Does the seam's total-with-days shape express "all done"? | Yes for the score: one reading of value one per complete week, against a target of one a week, is a week hit or missed with no change to the seam. No for the tile: a reading exists only once the week is complete, so "5 of 6" has nowhere to travel. Add an optional, unscored "so far" to an answer for the running window: a done count and an out-of count per person, shown as words and never scored. |
| 2 | How does a module say "leave this window out" (no jobs that week)? Being away is no longer this question: it is time away, which a parent sets. | An optional list of skipped stretches on an answer, which Goals writes as rows of `goal_skips`. Its `kind` is a CHECK of `skip`, `away` and `paused` ([02](../architecture/02-model.md), section 13.4), so a fourth kind is a new migration in Goals, part of the seam change. |
| 3 | Does travel become time away automatically, or is it proposed? | Proposed, as the owner's wording has it: where time away is listed, "Fi was away 3 to 9 March · Add as time away?", and a parent confirms. What is confirmed is an ordinary `away` row a parent made, so scoring gains nothing new. Travel is about a person and not about a goal, so it does not belong on an offer's answer: it would cross as its own small declaration in `internal/home`, for every module, designed in [04](../architecture/04-plugin-seam.md) first. Keep it apart from question 2, which is about one goal's windows. |
| 4 | The target is fixed at one a week. Should the form ask for it? | No. A fixed target on the offer, or `Suggest` with the field hidden. |
| 5 | Does a goal whose offer is `GoalHandNone` send an ask? | No. Settled: phase 7 (P7.6) builds it as a general rule ([04](../architecture/04-plugin-seam.md), section 4.1). Nothing to do here. |
| 6 | Monthly jobs. | A `cadence` field on the same offer, later still. |

**Sketch of steps.**

| Step | Depends on | Owns | Builds | Proved by |
|---|---|---|---|---|
| a. Seam: "so far" on an answer (shared) | Question 1 answered in 04 | `internal/home/goaloffers.go`, `offertest`, `internal/example`; then Goals' copy and tile, as two steps | The optional field, its validation, the fake offer using it, the tile drawing "N of M" as words | `TestAnOfferBecomesAGoal` extended; a goal whose offer says nothing draws as before |
| b. Seam: skipped stretches on an answer; proposed time away (shared; two steps) | Questions 2 and 3 answered | The same seam files; a Goals migration for the fourth `goal_skips` kind | The list on an answer and Goals writing its rows; the proposal beside "Time away" for a parent to confirm | A window inside a stretch reads "Skipped": neither hit nor miss; removing the row scores it again; a proposal a parent does not confirm changes nothing |
| c. Chores' offer | a, b; Chores' tables | `internal/chores/offers.go`, the offer's queries | `chores.routine` as [09](../architecture/09-plugins.md), sections 2.2 and 2.3 | `offertest.Contract(t, offer, ask)`; `TestAWeekCountsOnceEveryJobIsDone` (5 of 6 is no reading; the sixth tick makes one, dated the latest tick; an un-tick removes it); `TestAHelperJobBelongsToItsOwner` |
| d. Chores' web half | P7.2 | `web/src/modules/chores/module.ts` | `goalOffers` icon; template `chores.weekly-jobs` with board `goals.goal`, `goals.record`, `chores.mine` | A `renderModule` test: the template is offered only when the server lists the type; `make catalogue` |
| e. Exit | c, d | One test file in `internal/chores` | `TestARoutineFollowsTheJobs` through HTTP on `moduletest.New(t)` | A parent makes the goal from the template; ticks move the tile to "5 of 6" then done; Chores switched off pauses it; `git diff --stat` shows no Goals path in steps c to e |

**Rules a step here is likely to trip on.** Every query through `store.QueryOne`, `QueryAll`, `ExecOne` or `Exec` with named columns, and no driver error leaving `internal/store`. A read answers readings at the finest grain and never a window sum. Chores never checks its own switch and never calls the bus: its writes say `kit.Tells(..., "chores")` and Goals' sink does the rest. Tests start with `t.Parallel()` and use `storetest.Open(t)` or `moduletest.New(t)`; none skips for a missing Postgres.

### 4.2 L2. Workout module, with Strava and a StrongLifts import

**What it is.** A new module, `workout`, that owns sessions (a run with its distance and time; a lifting session with every set). It offers `workout.miles`, `workout.sessions` and `workout.best_lift`, and brings templates such as Marathon whose board mixes Goals' tiles with the module's own by id. Strava is a `home.Integration` with OAuth, one connection per person, and a `Sync`; the platform makes the job, the log entries and the failure notice. StrongLifts is a CSV a parent uploads; it has no API. The design is [09-plugins.md](../architecture/09-plugins.md), section 3.

**Why it is later.** Round 11 moved Strava and StrongLifts out of Goals into a module that does not exist: there is no `internal/workout`, no `web/src/modules/workout`, no table and no integration. Strava has been read about and never called from this code. The export file has never been seen.

**Trigger.** The owner schedules it. The seam is ready for it after phase 7.

**The first task, before any code: a live connection test.** It is done in the owner's session, not by a parallel agent, because it needs a real account.

1. A real Strava application is registered. Its two secrets are `INTEGRATION_STRAVA_CLIENT_ID` and `INTEGRATION_STRAVA_CLIENT_SECRET` in the environment and nowhere else.
2. One parent connects by hand.
3. What Strava actually sends is written down: the authorize address with its scopes as one comma-separated value; the token exchange; one refresh; one page of activities asked for by "after" time.
4. The record is shapes only: field names, types, status codes, header names and counts. It holds no token, no athlete id, no activity title, no place and no real distance. It goes into [09-plugins.md](../architecture/09-plugins.md), section 3.2, and the matching lines of [10-decisions.md](../architecture/10-decisions.md), section 7, are changed from "looked up" to "seen".
5. The fake Strava that the tests run (`apitest.WithOutside`) is built from that record and from nothing else.

"Done" for the whole item starts with this test having been run. A fake built from documentation is not accepted.

**Would touch.**

| Where | What |
|---|---|
| `internal/workout/` (**new**): `service.go`, `queries.go`, `offers.go`, `strava.go`, `stronglifts.go` | The module, listed once in `internal/modules/modules.go` |
| A migration, the next free number when it merges | `workout_*` tables for sessions and sets, with a `-- +goose Down` that runs with rows present, a `registerRoundTrip` seeder and `make migrations-lock` |
| `internal/home/integrations.go` | `strava` leaves `home.PlannedIntegrations` when the module declares it |
| `internal/wire/` | The upload's body and answer; `make types`, `make openapi`, generated files committed |
| `web/src/modules/workout/` (**new**), listed once in `web/src/app/modules.ts` | Its tiles (`workout.week`, `workout.long-run`), `goalOffers`, `goalTemplates`, an Admin section for the upload |
| `docs/catalogue.json` | Regenerated |
| [04](../architecture/04-plugin-seam.md), `internal/home`, Goals | **Only** through seam additions made first (below) |

**Must not touch.** Anything under `internal/goals` or `web/src/modules/goals`. OAuth, the sync job, the fetch log and the failure notice, which are the platform's (`docs/integrations.md`). The refresh token, which the kit keeps sealed in `integration_accounts`. A StrongLifts integration (there is no outside call, so no `home.Integration`). Apple Health. The supersede rule, which is already the seam's and is only parameterised by the offer's `Match`.

**Needs from the seam first.** Three open points of [04](../architecture/04-plugin-seam.md), section 12, are answered before the module's design is fixed. Each "yes" is a seam change made first, for every module.

| Open point | Workout's reason | What does not wait for it |
|---|---|---|
| 1. An offer with the `steps` or `date` shape | A training plan is a list of steps a run ticks | The three offers of [09](../architecture/09-plugins.md), section 3.4, are totals and a level |
| 3. A template that makes several goals in a container | A marathon is weekly miles, a long run and a race-day countdown | One-goal templates (`workout.marathon`, `workout.three-a-week`, `workout.lift`) |
| 8. A title on a reading | An entry cannot say what the session was called | Entries with `Detail` (minutes; reps and sets) |

This document reads the brief's "needs from the seam first" as "decided first". Workout's first three offers and three templates can be built on the seam as phase 7 leaves it; a plan that a run ticks and a several-goal Marathon cannot.

**Open questions to answer first.**

| # | Question | Recommended answer |
|---|---|---|
| 1 | One measure per goal (the owner: "maybe but let's think about this"; [10](../architecture/10-decisions.md), section 6, question 1). | Stay with one. A lift goal's number is the top-set weight; reps, sets, minutes and pace are detail on the entry. A second thing worth scoring is a second goal in the same container. Workout is where the pressure comes from, so the owner is asked again when this is scheduled. |
| 2 | An offer names one integration, but Strava is connected per person. Who is told "not connected"? | The person whose track it is. That needs the platform's state per account, read by Goals for each track's person: a seam and platform change, made first ([09](../architecture/09-plugins.md), section 3.7, gap 3). |
| 3 | Strava's rate limits. | Nothing depends on a number. A refusal is an ordinary failed run. |
| 4 | The StrongLifts file's columns. | Unknown. The import is written against a real exported file, kept out of the repo; the test's file is made up with the same columns. |
| 5 | A title on a reading. | Stays out until a name can cross without a private one crossing. |

**Sketch of steps.**

| Step | Depends on | Owns | Builds | Proved by |
|---|---|---|---|---|
| a. Live connection test | Nothing | [09](../architecture/09-plugins.md) section 3.2, [10](../architecture/10-decisions.md) section 7 | The written record above | The record exists, as shapes only |
| b. Seam additions (shared), one step per "yes" | The three points answered | The seam files, the fake offer, then Goals | Whatever was decided | `TestAnOfferBecomesAGoal` extended |
| c. The module and its tables | a | `internal/workout` (service, queries), the migration, `internal/modules/modules.go`, the web module's manifest with one page | Sessions and sets stored; the module switchable in Admin | `TestTheListMatchesTheFrontend`, `TestMigrationsRollAllTheWayDown`, `TestASwitchedOffModuleDoesNotAnswer`; a round-trip seeder |
| d. Strava | c | `internal/workout/strava.go`, `internal/home/integrations.go` | The integration with `OAuth` (`Shared` false; `Scopes` one element, because the kit joins scopes with spaces and Strava wants commas) and a `Sync` whose `Run` reads one person's activities after the last kept, a page at a time, upserting by Strava's own id | Against the fake, with `apitest.WithSecrets` and `apitest.Authorize`: `needs_setup`, `needs_connecting`, `connected` for one person; the authorize address carries one comma-separated scope value; a second person's runs never land on the first's; a refused refresh turns that one person to "It needs connecting again." and the other is still read; "too many requests" is a failed run; the same sync twice adds nothing; the `home.SyncReport` holds no distance and no title |
| e. StrongLifts upload | c | `internal/workout/stronglifts.go`, wire types, an Admin section | One parent-only operation (proposal: `create-workout-import`, `POST /api/v1/workout/imports`) with the file's text and whose it is; `kit.Tells` naming `workout` | The same file twice adds none; the answer counts read, added and skipped; a device, a kid and a service token are refused by the capability; a file that is not that export is a 422 with a sentence |
| f. The offers | c; runs with d and e | `internal/workout/offers.go` | The three offers as [09](../architecture/09-plugins.md), section 3.4 | `offertest.Contract` for each; two sessions in a day count as one day; the best lift is one reading per day and person; a corrected activity keeps its ref |
| g. Web half | f, P7.2 | `web/src/modules/workout` | Tiles, `goalOffers` (icons; the plates panel as a `Detail`), three templates | `renderModule` tests; `make catalogue` |
| h. Exit | d to g | One test file in `internal/workout` | `TestAGoalFollowsTheRuns` (proposal) | A hand-logged run then the same run synced is one run, the hand entry voided and pointing at the synced one; a hand entry not close enough is flagged "possible duplicate"; the synced activity deleted at its source brings the hand entry back; Workout off pauses the goals; no Goals path in the diff of c to h |

**Rules a step here is likely to trip on.** No module reads `os.Getenv`, builds an HTTP client or imports `net/http` to make a call: Strava is reached with `kit.Connect` or `kit.ConnectAs` only. A secret is never in the database, a log, an error or a response. The upload handler ends in `kit.Fail` and never writes a status code; its refusal of a bad file is `kit.Invalid`. `web/src/modules/workout` never imports `modules/goals`; the Marathon board names Goals' widgets by id string. A module never calls `new Date()`; "this week" comes from `useNow()`.

### 4.3 L3. Grants that let a kid change their own goal

**What it is.** A permission layer so a kid can change a goal that is theirs. The sketch in [02-model.md](../architecture/02-model.md), section 14, and [07-backend-and-api.md](../architecture/07-backend-and-api.md), section 5.7: a table `goal_grants` (one row is a person, an action, a scope of `own`, one `goal` or `all`, an optional `goal_id` and who granted it; added or removed, never changed; unique on the four), the routes `list-goal-grants`, `create-goal-grant` and `delete-goal-grant` for a parent, a rule function `mayManage` in `internal/goals`, and `update-goal` re-registered at `auth.CapWall` with that rule.

**No grant is about arranging.** A person already arranges their own page (`me.<id>`) on main unless a parent locked it, so no grant is needed for that; and a Goals board is not a person's page, so a grant would not reach it. Letting a person arrange their own Goals board is a platform matter (section 4.10).

**No grant ever shows a goal to anyone.** Who sees a goal stays Admin's Visibility (`kit.Sees`). A kid asking to change a goal they may not see gets the same 404 as for one that does not exist.

**Why it is later.** PINs are optional for kids for now (round 11, Q57 and Q58). A face tapped without a PIN proves nothing about who tapped, so a grant would be a permission anyone at the wall could use. Until then every managing write is `auth.CapParent`.

**Trigger.** Kids have PINs.

**Would touch.** A Goals migration at the next free number; `internal/goals` (queries, the rule, three routes, `update-goal`'s registration); `internal/wire/goals*.go`; Admin's Goals section; the generated files. Or, on the platform path below, `internal/home/visible.go`, `internal/kit`, `internal/store`, a platform migration, Admin's Visibility screen and `docs/visibility.md`, with no Goals table at all.

**Must not touch.** `kit.Sees` and who sees what. Creating, replacing, moving, putting away, repeating or deleting a goal, and anything on a container: those stay a parent's. Any branch on a goal's type, module or unit: the old sketch's "no grant gives a money goal's edit" is struck, because Goals treats all goals the same (round 11, Q41) and may not branch on money ([04](../architecture/04-plugin-seam.md), section 9).

**Open questions to answer first.**

| # | Question | Recommended answer |
|---|---|---|
| 1 | A Goals table, or the platform's second audience "may change" (`docs/visibility.md` lists "Changing, not seeing" as not done; [08](../architecture/08-shared-platform.md), "Overlay later")? | Decide this before anything else; it changes every file the item touches. If Chores or any other module will want "a kid may change their own thing", build the platform audience and write no `goal_grants`. If only Goals wants it, the table is smaller. Do not build both. |
| 2 | Must the granted kid have a PIN? | Yes. A grant is refused for a person without a PIN, and `mayManage` is never satisfied by a face session started without one. |
| 3 | The sketch has an action `log`. Logging is already whoever is here ([06](../architecture/06-people-and-visibility.md)). | Drop `log`; keep `manage` only, unless logging has been restricted by then. |
| 4 | May a kid change the target, or only the name, note and tile? | Ask the owner. The sketch allows all of `update-goal`. |
| 5 | Which of `kit.ActFor`, `kit.OnlyOwner` and `kit.DoneBy` carries the rule? | `mayManage` is built from them; it does not write the ownership rule again (CLAUDE.md, "Whose something is"). |

**Sketch of steps (the Goals-table path).**

| Step | Depends on | Owns | Builds | Proved by |
|---|---|---|---|---|
| a. Table, queries, wire types | Questions 1 to 4 | The migration, `internal/goals/queries.go`, the wire file | `goal_grants` with its CHECKs and unique key | Migration tests; `make migrations-lock`, `make types` |
| b. Grant routes | a | `internal/goals` routes | Three operations, `auth.CapParent`, each with `kit.Tells` | A device, a kid and a service token are refused; a grant for a person without a PIN is refused with a sentence |
| c. `mayManage` and `update-goal` at the wall | b | The rule and the registration | As above | A granted kid saves `update-goal` on theirs; 403 on a sibling's; 404 on one they may not see; cannot create, replace, put away, repeat or delete, or touch a container; a goal is seen by exactly who saw it before; `TestEveryOperationHasACapability` and the platform's capability walk still pass |
| d. Admin | b | Admin's Goals section | A list of grants with add and remove | `renderAdmin` test |

### 4.4 L4. The to-do list on screen asking who it is

**What it is.** The screen half of platform part S4 ([08](../architecture/08-shared-platform.md)). A to-do flagged `isPersonNeeded` (**new (phase 6)**), ticked from a screen where nobody is here, asks "which of you?" through `useAskWho` (**new (phase 1)**) and sends `personId` on the to-do route.

**Why it is later.** Me and Today used to draw to-dos from a sample store (`todosStore.ts`, now deleted: they read `GET /todos`). The server half lands in P6.3 and Goals logs from its own tiles without the screen half.

**Trigger.** Me and Today read `GET /todos` (done); the sample store is deleted.

**Would touch.** `web/src/modules/me` and `web/src/modules/today` (a named hook over `useChange('PUT /todos/{source}/{id}/done', ...)`), and nothing on the server. **Must not touch.** `web/src/modules/goals`; `invalidateQueries` after the write (the route's `kit.Tells` names what refetches); a module-drawn overlay (the ask is the shell's).

**Open question.** None of design. Whether Chores' star-earning jobs set the same flag is Chores' call.

**Sketch.** One step: the hook and the ask. Proved by a `renderModule` test over `stubApi`: a flagged to-do ticked on a bare screen opens the ask and sends the chosen person; an unflagged one ticks at once; `refuse(403, ...)` shows the server's sentence.

### 4.5 L5. A kit helper for a record of edits

**What it is.** The record of every edit to a hand entry is rows in Goals (`goal_entry_edits`, `00030`, [02](../architecture/02-model.md), section 13.4), designed with plain columns: what it said before, what it says after, who, when. L5 lifts the writing and reading of such a record into `internal/kit` and `internal/store`.

**Why it is later.** One user is not enough to abstract from ([08](../architecture/08-shared-platform.md), section 4). **Trigger.** A second module needs an edit history, most likely Chores ticks.

**Would touch.** `internal/kit`, `internal/store`, a platform migration if the record becomes one table for every module, Goals' queries, `docs/building-a-module.md`. **Must not touch.** What a person sees in an entry's history; `kit.Record`, which is the platform's log of API writes and keeps two weeks.

**Open question.** One platform table keyed by module and thing, or a helper over each module's own table? Recommended: a helper over each module's own table, so no rows move and Goals' migration is a no-op.

**Sketch.** (a) The helper, with the second module as its first caller and a specimen test in `internal/example`. (b) Goals moves onto it; its tests pass unchanged, which is the proof.

### 4.6 L6. The hidden-numbers hold kept on the server

**What it is.** The long-press hold of the eye ([08](../architecture/08-shared-platform.md), D3) is kept in the browser through `web/src/lib/remembered.ts`. L6 moves it to a column on `devices`, with a platform migration and one platform route.

**Trigger.** Only if the browser-kept hold proves too easy to lose (a cleared browser, a kiosk that restarts clean). **Would touch.** A platform migration, `internal/store`, `internal/httpapi/routes_<area>.go`, the session's wire type, `useNumbersHidden`. **Must not touch.** Any module; what the server sends (the eye is screen-only and not a protection). **Open question.** Whether "per screen" should then follow the device or the enrolled wall only.

**Sketch.** One step. Proved by: a held device is still held after its browser storage is cleared; releasing asks for a parent's PIN; every existing `Figure` test passes unchanged.

### 4.7 L7. A PIN for a proxy sign-in, or full sign-in on every non-wall device

**What it is.** The owner's idea (round 11, Q63), parked and **not designed**. Two forms: a parent signed in through the proxy must also type a PIN before a per-person write; or every non-wall device needs a full sign-in and the PIN is the wall's alone.

**Trigger.** The owner decides it. **Would touch.** `internal/auth`, `internal/kit/who.go`, the shell. On main `start-pin-session` refuses a proxy caller, so the first form means enrolling the phone as a `browser` device. **Must not touch.** Any module: no module knows what device it is on. **Open question.** All of it; the recommendation on record is "no" to the first form ([10](../architecture/10-decisions.md), section 6, question 3). No steps are sketched until it is designed.

### 4.8 L8. A value on or off per thing, beside who sees it

**What it is.** The owner's "one day": beside each visibility rule, a second answer saying whether the thing's values are shown to those who see it. The design system's `Figure` (**new (phase 1)**) already has the mark to draw.

**Trigger.** The owner asks. **Would touch.** The platform's visibility rule (`internal/home/visible.go`, `internal/kit`, the rule's table, Admin's Visibility, `docs/visibility.md`) and every module's wire types that carry an amount. **Must not touch.** It must not be done on the screen: a screen never hides what the server sent, so "off" means the server does not send the value. That reverses a round 10 decision (whoever sees a thing sees its values), so it is the owner's to make. **Open question.** Whether a goal with its values off can be scored on screen at all (a status is derived from the amounts). Not designed; no steps.

### 4.9 L9. Other sources as their modules become real

**What it is.** One plug-in per module, each written as [04](../architecture/04-plugin-seam.md), section 10, says, with a section added to [09-plugins.md](../architecture/09-plugins.md) in the form of its section 1.

| Source | State on main | Sketch of an offer | Waits for |
|---|---|---|---|
| Calendar | `internal/calendar` has tables and a Google read | A countdown that follows an event's date needs the `date` shape, so seam open point 1 first; "days with an event of this kind" would be a total counting days | Open point 1; a use the family asks for |
| Meals | `internal/meals/service.go` is a stub | "Dinners cooked at home this week": a total counting days | Meals' own tables |
| The weekly reset | Built in phase 6 in `internal/year` | "Do the reset each week": a total counting days, one reading per reset held | Phase 6; the owner wanting it as a goal |

**Must not touch.** Goals, in every case. **Open question for the reset.** `internal/year` would be the offering module, and it must answer from tables it owns. Whether the reset's tables are its own or Goals' is settled by phase 6; if they are Goals', the reset cannot be an offer and is a built-in habit a person ticks.

**Sketch, the same for each.** (a) the offer and its queries with `offertest.Contract`; (b) the web manifest's icon and a template; (c) an exit test through HTTP that makes a goal and sees it follow, with no Goals path in the diff.

### 4.10 L10. Small extensions

One line each, carried from the earlier design's deferred list where round 11 left it true. None is asked for. A migration here is always a **new** one (a shipped migration is never edited), and a kernel change brings its named cases in [03-scoring.md](../architecture/03-scoring.md) with it.

| Extension | The seam that keeps it cheap |
|---|---|
| A fifth container level | One number in the `depth` CHECK on `goal_containers` and in the depth rule of the write transaction |
| A fortnight rhythm, or a quarter as a period ("N a quarter") | One more value in the `rhythm` or `period` CHECK on `goals` and in the kernel's window helper. The quarter is already a rhythm to pace by. |
| Catching up more than one window back | One loop bound in the kernel's catch-up pass (`internal/goals/score`). Catch-up stays off by default and for amounts only. |
| A percent or weighted roll-up | The roll-up is counts by status (`GoalRollup`); a second figure is an added field and a kernel function. The owner agreed counts, so this needs the owner. |
| A reminder to put a container away | A notice type raised with `kit.Raise` from a job. Nothing reminds anyone today, by decision. |
| Monthly and quarterly review screens | Nothing is stored for them. The reset's tables are keyed by week, so another rhythm is a migration there and a second page beside the reset's. Nothing is built around one family's way of planning (round 11, Q51). |
| Goals earning stars | `store.StarsApplyTx` takes an entry with a free-text source (`internal/store/stars.go`). A household entry never credits the person who tapped (round 11, Q69). |
| More than one source per goal | Drop the partial unique index `goal_sources_live_key`; the copy already keys entries by source. Recommended against in [04](../architecture/04-plugin-seam.md), open point 10. |
| A balance older than the kept year | Money's offer answers from `Since`; older days exist only as entries already copied. More history is Money keeping more, with no Goals change. |
| A contribution into an account outside the budget | A third Money offer over its transactions. No Goals change. |
| A person arranging their own Goals board | Not Goals': who may arrange a board is the platform's answer (`canArrange` and `mayArrange` in `internal/httpapi/routes_boards.go`), which today says a parent for any board and a person for their own page `me.<id>` only. A person's Goals page has another key, so it is the family's and a parent arranges it. Opening it to its person is a change to that rule, as a platform step, with the lock a parent already has (`people.board_locked`) covering it; no Goals file changes. |
| A fourth kind of skip | `goal_skips.kind` is a CHECK of `skip`, `away` and `paused`; another kind is a new migration and a line in the service that hands rows to the kernel. The kernel takes ranges and does not know the kind. |
| Refusing a tile that will not fit the grid | The board engine (`web/src/shared/board`), as a platform step. A board past its grid scrolls today. |
| Explicit grid cells and empty cells | The board engine: `board_items`, `TileGrid`, `useTileDrag` and every module's board. Struck in [08](../architecture/08-shared-platform.md), section 4; nothing asked for needs an empty cell. |
| A reflection written after a container is put away | A second text column on `goal_containers`; the note is fixed from the day it is put away. |

Not carried over, so nobody looks for them here:

| Old deferred line | Where it went |
|---|---|
| Full sets and reps; a plate drawing on the tile; a StrongLifts integration; Apple Health | Workout's own (L2) |
| A near miss that counts as a hit | The owner said no: a miss is a miss |
| Child goals made by the app from a pace | Pacing gives the nudge; a family that wants them makes a container |
| The goal form's "follow" list and a tile's "Linked to" list becoming one | Overtaken by the seam: a goal follows an offer, a tile follows a published number |
| One track pinned as its own tile; a history of a container's moves; year-end ratios | Not asked for; not parked |

### 4.11 L11. Not Goals' at all

Listed so nobody builds them here. Each is a platform issue with its own branch.

| What | Where it lives |
|---|---|
| Encrypting the database, or unlocking it with a code when the server starts | Issue #16 |
| The calendar leaving out a switched-off module's dates, and calls into a switched-off module in general | Issue #7 |

A step of any phase that finds it needs one of these stops and reports; it does not build a local version.

## 5. Shared files

No file is owned by this phase, because no step exists. When an item is scheduled, its phase document names an owner for each of these, by the three classes of [README.md](README.md), section 5:

| File | Class | Items that would need it | Rule |
|---|---|---|---|
| `internal/home/goaloffers.go`, `internal/home/offertest`, the fake offer in `internal/example` | Single owner | L1 (a, b), L2 (b), L9 (Calendar) | One seam addition at a time. A seam step is reviewed by itself and merges before any plug-in step that uses it. |
| [04-plugin-seam.md](../architecture/04-plugin-seam.md) | Single owner, with the seam step | The same | The doc changes in the same change as the declaration. |
| A migration | Single owner per phase | L1 (b), L2 (c), L3 (a), L6, some of L10 | The next free number, claimed when the phase merges. Never a number written here. |
| `internal/modules/modules.go`, `web/src/app/modules.ts` | Single owner | L2 only | A new module is listed once in each, with its pages in `Pages`; `TestTheListMatchesTheFrontend` and `TestThePagesMatchTheFrontend` hold the two equal. |
| `internal/home/integrations.go` | Single owner | L2 (d) | `strava` leaves the planned list in the step that declares it. |
| `internal/home/visible.go`, `docs/visibility.md` | Single owner | L3 (platform path), L8 | Designed together if both are wanted. |
| `web/src/lib/wire.ts`, `api/openapi.json`, `web/src/lib/routes.ts`, `docs/catalogue.json`, `migrations.lock` | Generated | Any | Regenerated, never merged by hand. |
| [09-plugins.md](../architecture/09-plugins.md), [10-decisions.md](../architecture/10-decisions.md) "Build corrections" | Append-only | Any | Keep both sides. |

## 6. Exit check

### 6.1 The phase has none

There is no integration step and nothing for a reviewer to run. A reviewer of this document checks three things:

1. Every "later" in the doc set points at an item here: [01](../architecture/01-overview.md) (grants), [02](../architecture/02-model.md) section 14 (`goal_grants`), [06](../architecture/06-people-and-visibility.md) (the permission layer), [07](../architecture/07-backend-and-api.md) section 5.7, [08](../architecture/08-shared-platform.md) "Overlay later" (L3 to L8), [09](../architecture/09-plugins.md) sections 2 and 3 (L1, L2), and [04](../architecture/04-plugin-seam.md) section 12 (points 1, 3 and 8 under L2; point 10 under L10).
2. Nothing in phases 1 to 8 builds an item of this list.
3. Each item names a trigger that can be observed.

### 6.2 What every scheduled plug-in must show at its own exit

| Check | How |
|---|---|
| The plug-in changed nothing in Goals | `git diff --stat main...<phase branch>` lists no path under `internal/goals`, `internal/wire/goals*.go` or `web/src/modules/goals` for the plug-in's own steps. Seam steps are listed apart and were merged first. |
| Goals still names no module | `TestGoalsNamesNoModule` and the import tests ([04](../architecture/04-plugin-seam.md), section 9) pass |
| The offer is well formed | `TestEveryOfferIsWellFormed` and `offertest.Contract` pass for each offer |
| A goal follows the module end to end | One test through HTTP on `moduletest.New(t)`, with the made-up family, that makes the goal, sees it read, switches the module off and on |
| The gate | `make check` green, with the generated files fresh |

### 6.3 How an item becomes work

A scheduled item becomes a **new numbered phase document**, `phase-NN-<slug>.md`, with real steps in the full shape of [README.md](README.md), section 7: ids, owned files, named tests and "done" lines. It is written then, not now, against the code as it stands on that day, because every sketch here was written before phases 1 to 8 existed. Writing it includes:

1. Answering the item's open questions, with the owner where the table says so, and recording the answers in [10-decisions.md](../architecture/10-decisions.md).
2. Re-reading the code the sketch cites; a sketch's file names are a starting point.
3. Adding the phase to the table and the dependency graph in [README.md](README.md), sections 2 and 3.
4. Striking the item from this document, leaving one line that points at the new phase.

## 7. Risks and what is not verified

| Risk or gap | Detail |
|---|---|
| The sketches predate everything they build on | `home.GoalOffer`, `offertest`, `example.waterings`, `TestAnOfferBecomesAGoal`, `useAskWho`, `isPersonNeeded`, `Figure`, `goalOffers` and `goalTemplates` do not exist on main. Their shapes are those of the architecture docs and may be corrected by phases 1 to 8. |
| Strava has never been called from this code | Comma-separated scopes, a token that lasts about six hours and per-application limits were looked up and never seen. The published limit figures disagree with each other. The live connection test exists to replace all of this. |
| The StrongLifts export has never been seen | Its columns are unknown; whether the app writes to Apple Health is unconfirmed. |
| Chores has no data model | Whether it can answer "the latest day any of that week's jobs was ticked for" depends on tables nobody has designed. `home.ChoreSource.Travel` answers nothing on main. |
| The seam may not fit its second and third users | Chores' sketch found five gaps and Workout's found five ([09](../architecture/09-plugins.md), sections 2.7 and 3.7). Each gap that is closed is a seam change for every module, with Money and the fake offer re-proved. A seam that needs a change per plug-in is a sign the abstraction is wrong and is raised with the owner, not worked around. |
| "Propose" against "write" | The seam sketch has a module's skipped stretches (no jobs that week) written as skips; the brief has travel proposed. Round 12 made time away a thing a parent sets, which separates the two: L1's question 2 writes, question 3 proposes. Neither is built, and how a proposal crosses the seam is not designed. |
| Grants: two designs | A Goals table (the sketch in [02](../architecture/02-model.md)) and the platform's "may change" audience would both work. Building the table first and the audience later would mean deleting the table. |
| The old grants sketch held a money rule | "No grant gives a money goal's edit" contradicts round 11 and the seam's "must not" list; it is struck here. |
| L8 reverses a decision | A value withheld by the server contradicts "whoever sees a thing sees its values". It is listed because the owner named it, not because it is consistent with the rest. |
| The reset as an offer | Whether the reset's tables belong to `internal/year` or to Goals is phase 6's to settle; an offer must answer from its own module's tables. |
| Proposed names | `internal/chores/offers.go`, `internal/workout/*.go`, `create-workout-import`, `workout_*` tables and every test name in a sketch are proposals. The offer keys, template ids and tile ids are [09](../architecture/09-plugins.md)'s. |
| Not checked on the working tree | The body of `docs/sql.md` on table prefixes (cited through [02](../architecture/02-model.md)). |
