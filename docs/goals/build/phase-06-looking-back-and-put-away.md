# Phase 6. Looking back, putting away, doing again, the reset, asks

> **Historical, frozen 26 Dec 2026.** Kept as written and no longer updated. Goals was built in slices on main instead of these phases. The code and [10-decisions.md](../architecture/10-decisions.md) section 9 are the truth.

Status: a plan. Nothing here is built. The rules every step follows are in [README.md](README.md); the design is in [../architecture/](../architecture/). Where this document and an architecture doc disagree, section 7.2 says which one a step follows and which doc it corrects.

Examples use the made-up family: Alex and Jo (parents, with PINs), Fi and Wren (kids, no PINs).

This plan was corrected for main at `2a4d11b` and for round 12 ([../architecture/10-decisions.md](../architecture/10-decisions.md)). What that changed here: a new Goals route has a `Page` in `internal/modules/modules.go` (P6.6, P6.7); no Goals screen draws a gate for seeing, and who may arrange is the server's `canArrange`; a skipped window is in neither count of a look-back (P6.1); and the exit step waits for nobody at the wall (P6.9).

**Branch.** `goals/phase-06` is cut from `goals/phase-05` when phase 5's exit check has passed, and its pull request targets `goals/phase-05` ([README.md](README.md), section 6.2). Only the owner merges into `main`, and nothing here waits for that.

## 1. Goal of the phase

Phase 5 ends with a family that can make, log and change goals. Phase 6 adds the tools for time passing. None of them has to be used: a goal that nobody touches crosses a month end, a New Year or a missed reset unchanged.

What exists when the phase ends:

| Thing | Where | New or changed |
|---|---|---|
| The look-back: any range of days laid over the container tree | `get-goal-lookback`; `LookBackPage` at `/goals/back` | New |
| Putting away a container that holds open goals, each closed or kept going | `put-away-goal-container` with its lines; `PutAwaySheet` | Extends phase 5's version for an empty container |
| Bringing a container back; reopening a goal into a live container | `restore-goal-container`, `reopen-goal` | Phase 5's operations, completed and proved with moved goals |
| The "Put away" list, so nothing put away is forgotten | `list-goal-put-away`; `PutAwayPage` at `/goals/put-away` | New |
| "Do this again" for a goal with an end date, with the streak handed on | `create-goal-repeat`; `RepeatSheet` | New |
| A to-do that must be somebody's (platform part S4) | `internal/home`, `internal/httpapi/routes_todos.go`, `internal/wire/shared.go` | New, shared (overlay) |
| Goal asks on the platform's to-do list; goal dates on the calendar | `internal/goals/todos.go`, `dates.go` | Replace main's stubs |
| The weekly reset: notes per goal, the notice, the job | `00031_goal_resets.sql`; `internal/year`; `ResetPage` at `/goals/reset` | Replaces main's stub and its sample page |

Round 11 points this phase holds, each with the step that proves it:

| Point | Held by |
|---|---|
| Putting away takes things off the boards; a "Put away" list keeps every one findable | P6.2, P6.7 |
| Nothing is built around a retreat or a yearly model. The look-back is two dates. No review row is stored. Nothing is tied to a New Year and nothing must be run for a goal to cross one | P6.1, P6.5, P6.9 |
| Roll-ups and words encourage continuing and never dwell on a miss | P6.1, P6.6 |
| The owners of a shared goal are equal: one to-do shows every owner and any of them completes it | P6.3, P6.4 |
| A household goal is not an individual ask | P6.4 |
| A monthly ask stays on the list the whole month | P6.4 |
| Routines are not here; they arrive with a Chores plug-in | [phase-09-later.md](phase-09-later.md) |
| Grants that let a kid change a goal are not here | [phase-09-later.md](phase-09-later.md) |

Not in this phase: a reminder to put anything away or to look back; monthly or quarterly review screens; skips proposed from another module's travel; stars for goals; the to-do list on screen asking "Who is it?" (it waits until Me reads `GET /todos`, phase 9); a source's hand-over on a repeat (phase 7, README section 3).

## 2. Depends on

| Needs | From |
|---|---|
| Entries, `mayLog`, `mayChangeEntry`, `create-goal-entry` with `via: reset` | P5.3 |
| Containers and goals created and changed; `close-goal`, `reopen-goal`; `put-away-goal-container` for a container with no open goal; `restore-goal-container`; `goal_revisions` with the `container_id` field | P5.1, P5.4, P5.5 |
| `GoalSettings` and the opened goal's header (where "Do this again" goes); `ContainersAdmin` | P5.8, P5.9 |
| `score.Within`, `score.Overlap`, `Track.Before`, `Definition.StreakFrom`, `Definition.ScoreUntil` | P2.2, P2.3 |
| `kit.DoneBy`; the shell's `useHere`, `useAskWho`; `useAskParent` exported; `Page` with `stay="long"` | P1.13, P1.14, P1.1, P1.15 |
| `ScrollList`, `CountStrip`, `Figure`, `MoreForParents`, `Sight.Kept()` | P1.8, P1.9, P1.10, P4.2, P3.2 |
| `goals.summary`, `goals.all`, the container page; `isFixed` on `BoardPage` (main took it away; P1.4 brings it back) | P4.4, P4.5, P4.7, P1.4 |

Docs to read before any step: [02-model.md](../architecture/02-model.md) sections 9 to 13; [03-scoring.md](../architecture/03-scoring.md) sections 2.3, 10 and 15; [05-widgets-and-boards.md](../architecture/05-widgets-and-boards.md) sections 4, 10 and 12; [06-people-and-visibility.md](../architecture/06-people-and-visibility.md); [07-backend-and-api.md](../architecture/07-backend-and-api.md) sections 2, 5, 6, 7, 8, 9, 12 and 13; [08-shared-platform.md](../architecture/08-shared-platform.md) parts S4 and P4. Repo docs: `docs/api.md`, `docs/sql.md`, `docs/testing.md`, `docs/building-a-module.md` (sections 5 and 9), `docs/visibility.md`.

## 3. Lanes

```
server   P6.1 look-back ------------------------------+
         P6.2 put away, bring back, do again ---------+
         P6.3 shared: to-do needs a person -> P6.4 asks out
         P6.5 the weekly reset (00031, internal/year) -+
                                                      |
web      P6.6 LookBackPage        (after P6.1) -------+
         P6.7 put away + do again (after P6.2) -------+--> P6.9 exit
         P6.8 ResetPage           (after P6.5) -------+
```

- The four server lanes start together on the phase branch. Each has its own source files and its own wire file (section 5).
- This phase has no single contract step. Each server step lands its own routes and wire types, and its web step starts when it has merged. A web step never invents a route or a wire type (README section 4).
- P6.4 has no web step. Its asks show on screens that already read the `todos` and `calendar` topics.
- The three web steps touch different files and run in tandem. Each appends to `web/src/modules/goals/module.ts`. P6.6 and P6.7 each add a route, so each also adds its `Page` to the goals entry's `Pages` in `internal/modules/modules.go` in the same change (main, `2a4d11b`: a module's pages are things, and `TestThePagesMatchTheFrontend` holds the server's list equal to the manifest's, in the same order, through `docs/catalogue.json`).

## 4. Steps

### P6.1 The look-back on the server

| Field | |
|---|---|
| **Inputs** | [02](../architecture/02-model.md) sections 9 (the `container_id` revision), 11 and 15; [03](../architecture/03-scoring.md) sections 2.3 (`Within`, `Overlap`, `Stretch`), 4.1, 10, 15; [07](../architecture/07-backend-and-api.md) sections 5.1, 6.2, 10.1; `docs/api.md` |
| **Depends on** | Phase 5 merged |
| **Runs with** | P6.2, P6.3, P6.5 |
| **Owns** | `internal/goals/lookback.go`, `internal/goals/routes_lookback.go`, `internal/goals/lookback_test.go`, `internal/wire/goals_lookback.go` (all new) |
| **May append to** | `internal/goals/queries.go` (at the end, under `// P6.1: the look-back`); the `Routes` function in `service.go` (one line: `s.registerLookback(api)`); `internal/wire/wire_test.go`; `web/src/test/wireFixtures.ts`; generated `wire.ts`, `openapi.json`, `routes.ts` |
| **Must not touch** | `internal/goals/score` (a kernel gap is reported, not patched here); `present.go` beyond calling it; `rollup.go`; any other step's files |

**Builds.**

1. Operation `get-goal-lookback`: `GET /goal-lookback?from=&to=&containerId=`, `auth.CapWall`, tag `Goals`, answers `GoalLookback`. It is a read; it has no `kit.Tells`. Its input does **not** embed `kit.DayRange`: the range has no 400-day limit, because the answer is lines and not rows.
2. Which range is read:

   | Asked with | Range |
   |---|---|
   | `from` and `to` | Those days. `from` after `to` is `kit.Invalid`. A `to` later than today is read as today. |
   | `containerId` and no dates | The container's own `start_on` and `end_on` when it has both; for a put-away container without them, its earliest goal's `start_on` to its `put_away_on`; for a live container without them, the rule of the next row. |
   | Nothing | The dates of the first live top container that has dates of its own; with none, 1 January of the running calendar year to today. |
   | Only one of `from`, `to` | `kit.Invalid` with a sentence. |

   `containerId` narrows the tree to that container and what is under it. A container that does not exist, or that the reader may not see, is `store.ErrNotFound`.
3. Which goals: a goal is in the answer when `score.Overlap(start_on, end, from, to)` is ok, where `end` is `closed_on` or, for an open goal, today; it is not archived; and the reader may see it (`sight.Can(true, chain...)` from one `kit.Sees` call). A goal the reader may not see has no line.
4. The tree (`containers`, in this order):
   - Live containers first, in tree order, each indented under the one that holds it.
   - Then every put-away container the range touches (its `put_away_on` is on or after `from`, or it held a goal that overlaps the range), newest `put_away_on` first, under the name and note it had, with `putAwayOn` set.
   - A container with no line under it at any depth is left out. A container the reader may not see is not in the tree; a visible goal inside it is listed under the nearest container above that the reader may see, or with no `containerId` at the top, and no name the reader was not shown is sent.
   - Each container carries a `GoalRollup` of the lines listed under it at any depth: every track scored as of the earliest of today, `to`, the goal's `closed_on` and, for a put-away container, its `put_away_on`, then `score.Count`. Counts only.
5. Where a goal is listed: under the container it was in on the last day scored, read from its `container_id` revisions (a goal with none was always where it is). A goal that was **kept going** out of a put-away container has two lines: one under the put-away container, scored as of `put_away_on`, with `keptIn` set; one under the container it moved to, from the day of the move.
6. A line (`GoalLookbackLine`) holds the `Goal` as the reader is sent it anywhere else, `containerId`, `result` and three optional sentences, then one `GoalLookbackTrack` per track:

   | Field | Value |
   |---|---|
   | `result` | `reached`, `missed`, `dropped` or `replaced` when the goal was closed on a day inside the range; `going` otherwise |
   | `since` | Set when `start_on` is before `from`: "Since March 2026" |
   | `runsTo` | Set when the goal is open at the end of the range: "Runs to June 2028" with an end date, "Still going" with none |
   | `keptIn` | Set on the line under a put-away container for a goal that moved on: "Still going in Outdoors". Left empty when the reader may not see the container it went to. |
   | `tracks[].standing` | How it stood at the end: `score.Score` as of the day in item 4, worded by `present.go` the way a tile's standing line is |
   | `tracks[].inside` | What happened inside the range: `score.Within` from the later of `from` and `start_on` to that same day, worded from each `Stretch` |

7. Wording of `inside`, by what `Within` returned. The sentences are the server's; the page maps nothing.

   | Goal | Reads (examples, range 2027) |
   |---|---|
   | A total by a date | "412 mi of 1,000 so far, 310 of them in 2027" |
   | A goal that stands alone | "Hit 9 of 12 weeks · best run 5 weeks", with "1 of them caught up" when a mark is `caught_up`. A `skipped` window (round 12: a parent skipped it, or the person was away for all of it) is in neither number, as a left-out one is: 9 hit, 2 unmet and 1 skipped of 12 weeks reads "Hit 9 of 11 weeks", and no sentence says a week was skipped |
   | A level | "From 18 to 42 s in 2027" |
   | A list of steps | "5 of 8 steps, 3 of them in 2027" |
   | A frame changed inside the range (two stretches) | Two sentences joined: "to June: 31 of 50 mi · from June: hit 20 of 26 weeks" |
   | Replaced inside the range | "Changed to a new goal in June"; the new goal has its own line |

   **No line counts misses and none uses "missed", "failed" or "behind" as its headline** ([03](../architecture/03-scoring.md) section 15). The count that is said is the hits. A goal closed as `missed` reads "Ended in December · 9 of 12": the `result` field carries the outcome for the page's tone, and the sentence says what was done. A window that straddles `from` is counted once, in the range its last day falls in; that is `Within`'s rule and is not re-implemented here.
8. `ranges` (`[]GoalLookbackRange`: `label`, `from`, `to`, `containerId?`), the quick picks, worked out on each read and never stored:
   - each calendar year in which a goal the reader may see was live, newest first, the running one labeled "This year";
   - "Since we last put something away", from the newest `put_away_on` the reader may see to today, when there is one;
   - each visible container that has both dates, labeled with its name.
9. `isMoreForParents` from `sight.Kept()` (D4): one bit.
10. Queries appended to `queries.go`: every goal overlapping a range (if phase 3's overlap query takes a `state`, reuse it and add nothing); every `container_id` revision of a set of goals; put-away containers with a stamp on or after a day. Each is one unexported function taking `(ctx, q store.Querier, ..., at time.Time)` with named columns.

**Rules likely to trip.**

- "No `context.Background()` on a request path": the handler's `ctx` reaches every query and `kit.Sees`.
- "A query's type never goes on the wire": `lookback.go` builds wire values only through `present.go`, which stays the only caller of `quantity.Reveal`.
- "Never `SELECT *`, no SQL clock" (`docs/sql.md`): today is `home.LocalNow(ctx, s.deps).Today`, bound as a parameter.
- A handler ends in `kit.Fail(ctx, s.deps.Log, err)`; the bad-range cases are `kit.Invalid`, never a hand-written status.

**Tests** (`internal/goals/lookback_test.go`, on `moduletest.New(t)`, each starting `t.Parallel()`; data is written through the HTTP writes of phase 5 with `env.Clock` moved, not through the seed alone).

| Test | Proves |
|---|---|
| `TestLookBackSaysWhatHappenedInsideTheRange` | A count from March 2026 to June 2028: the range 2027 has `since`, `runsTo`, the amount added in 2027 only and the standing at 31 December 2027; the range 2026 has 2026's part; two dates across both give one line. |
| `TestLookBackCountsHitsAndNeverMisses` | A weekly goal with 9 hit, 1 caught up and 2 unmet windows reads "Hit 10 of 12 weeks", one of them caught up; no sentence in the whole answer contains "missed", "failed" or "behind". |
| `TestLookBackListsAPutAwayContainerAsItStood` | A put-away container comes after the live ones with `putAwayOn`, its old name and note, its goals scored as of that day; the goal kept going has two lines, the old one with `keptIn`. |
| `TestLookBackIsTheSameReadLater` | For a range wholly in the past, `containers` and `lines` are byte-equal before and after `env.Clock.Advance` of 31 days with nothing written. |
| `TestLookBackHasNoDayLimit` | A range of three years answers 200. |
| `TestLookBackShowsOnlyWhatTheReaderMaySee` | As the wall, Fi, Wren, a parent and a read-scope token: a goal given to Fi alone has a line only for Fi and a parent; a parents-only container is in nobody else's tree; a visible goal inside it has no `containerId`; `keptIn` is empty when its container is hidden; `isMoreForParents` is true exactly when something was left out; no count of what was left out appears. |
| `TestLookBackRanges` | The default range with and without a dated top container; `containerId` alone on a live and on a put-away container; `from` after `to` and a lone `from` are 422 with a sentence; an unknown `containerId` is 404. |
| `TestAGoalIsSeenByWhoItIsFor` (extended) | The existing test reads `get-goal-lookback` as every reader. |

**Done.**

- `get-goal-lookback` is in `api/openapi.json` and `routes.ts`; `GoalLookback`, `GoalLookbackLine`, `GoalLookbackTrack`, `GoalLookbackRange` are in `wire_test.go` with builders in `wireFixtures.ts`.
- No row of any table is written by this step, and no migration is added.
- `GoalLookbackTrack` and the `containerId` of a range are as [07](../architecture/07-backend-and-api.md) section 10.1 lists them.
- `make types`, `make openapi`; `make check` is green.

### P6.2 Put away, bring back, do again on the server

| Field | |
|---|---|
| **Inputs** | [02](../architecture/02-model.md) sections 9, 11, 13.7 (the put-away rule); [03](../architecture/03-scoring.md) section 10 (`Track.Before`, `StreakFrom`); [07](../architecture/07-backend-and-api.md) sections 5.1, 5.3, 6.2, 10, 11 |
| **Depends on** | Phase 5 merged |
| **Runs with** | P6.1, P6.3, P6.5 |
| **Owns** | `internal/goals/queries.go` for this phase; `internal/goals/putaway.go` (new: the transaction and the list read); `internal/goals/routes_putaway.go` (new: registers `list-goal-put-away` and `create-goal-repeat`); `internal/goals/repeat.go` (new); `internal/goals/series.go`; the handlers of `put-away-goal-container`, `restore-goal-container` and `reopen-goal` inside `routes_containers.go` and `routes_goals.go`; `internal/goals/putaway_test.go`, `repeat_test.go`; `internal/wire/goals_putaway.go` (new: `GoalPutAwayList`, `GoalPutAwayGroup`, `GoalRepeatInput`; `GoalContainerPutAwayInput` moves here if phase 5 left it elsewhere) |
| **May append to** | `Routes` in `service.go` (one line); `wire_test.go`; `wireFixtures.ts`; generated files |
| **Must not touch** | Any board: `s.deps.DB.BoardGet`, `BoardPut` and `BoardDelete` are not called by anything in this step. `internal/goals/score`. `lookback.go`. `goal_sources` (it does not exist yet). |

**Builds.**

1. **`put-away-goal-container`** (`PUT /goal-containers/{id}/put-away`, parent, `kit.Tells("goal.changed", "goals", "todos", "calendar")`), now for a container that holds open goals at any depth. Body `GoalContainerPutAwayInput{goals: [{goalId, outcome?} | {goalId, containerId?}]}`.

   | Case | Answer |
   |---|---|
   | The container, or any goal named, is one the caller may not see | 404, before anything else |
   | The container is already put away, by itself or by one above it | `kit.Refuse` (409): a second send doubles nothing |
   | An open goal anywhere inside has no line | `kit.Invalid` (422) with a sentence naming that goal |
   | A line names a goal that is not open inside this container, or carries both `outcome` and `containerId`, or neither | `kit.Invalid` |
   | A `containerId` names a container that is put away, or is this container or one inside it | `kit.Invalid` |
   | `outcome` is not `reached`, `missed` or `dropped` | 422 from the wire struct's `enum` |
   | Otherwise | One `s.deps.DB.InTx`, dated today: set `put_away_on` on **this one row**; close each goal with an outcome (`closed_on` today); move each kept goal with one `container_id` revision naming both containers, `effective_on` today, reason "Kept going when <name> was put away". Nothing inside is stamped. Answers the container. |

   The transaction writes no board row and calls no board function. A test holds that.
2. **`restore-goal-container`** (`DELETE /goal-containers/{id}/put-away`, parent, tells `goal.changed` on `goals`): clears `put_away_on` on that one row. Refused (409, with a sentence naming it) while a container above is still put away. Goals closed with it stay closed; a goal that moved on stays where it went; a container inside that was put away by itself earlier keeps its own stamp. A container that is not put away answers 409.
3. **`reopen-goal`** (`DELETE /goals/{id}/outcome?containerId=`, parent, tells `goal.changed` on `goals`, `todos`, `calendar`): clears `closed_on` and `outcome`. When the goal's container is put away, `containerId` is required (`kit.Invalid` without it) and must name a container that is not put away; the goal moves there with a `container_id` revision in the same transaction. Refused (409) for a goal closed as `replaced` while its replacement is live.
4. **`list-goal-put-away`** (new operation: `GET /goal-put-away`, `auth.CapWall`, answers `GoalPutAwayList{groups, isMoreForParents}`). It is the read behind the "Put away" list ([02](../architecture/02-model.md) section 11.1):
   - one `GoalPutAwayGroup{container, goals}` for every put-away container the reader may see, newest `put_away_on` first, under the name it had, with the goals that were in it on that day at any depth, each scored as of that day (a goal that was kept going is listed with `keptIn` words, as in the look-back);
   - then one last group with no `container`, holding every closed goal whose container is live, newest `closed_on` first, each with its `containerPath`.
   - A row is a `GoalPutAwayRow`: the `Goal`, `endedLabel` (the server's words: "Reached in October", "Ended in December · 9 of 12", "Put away with Summer 2026"), `keptIn`, and `canRepeat` (it has an end date and no live goal after it).
   - Archived goals are not in it. A goal or container the reader may not see is not in it.
5. **`create-goal-repeat`** (`POST /goals/{id}/repeat`, parent, tells `goal.changed` on `goals`, `todos`, `calendar`, answers 201 and `GoalDetail`). Body `GoalRepeatInput{dueOn?, containerId?, targets?: [{personId?, targetMilli}], isStreakKept?}`.

   | Rule | Detail |
   |---|---|
   | Refused (409) | The goal has no end date ("It has no end date, so it just runs on."); it already has a live goal after it |
   | The new goal | The same definition, people and steps (none ticked), one track per owner with the same target, `continues_goal_id` the old goal, `continues_kind` `repeat`. Same series, so the same thing id, tile, board and visibility rule; no rule is written. |
   | Dates | `start_on` is the day after the old `due_on`. `due_on` is `dueOn` when sent; otherwise moved on by the same length (a calendar-year goal becomes the next calendar year). |
   | Container | The old goal's, unless `containerId` is sent. Required when the old goal's container is put away; must not be put away. |
   | A `total` | Starts from zero |
   | A `level` | Its start value is the old goal's last reading; a sent target may differ |
   | `isStreakKept` | Left out: the setting `KeepStreaks` when no target differs from the old one, false when one does. False sets `streak_from_on` to the new `start_on`. |
   | The old goal | Not closed by this call. A parent closes it with its real outcome. |
   | A repeat made by mistake | `delete-goal` (phase 5) while it has no entries |

6. **The streak handed on** (`series.go`). When a goal has `continues_kind = repeat` and `streak_from_on` is empty, the service fills `score.Track.Before` with the marks of the goal it repeats and `BeforeLastOn` with its last entry's day, matched track to track by person (the one-track-per-person key makes that exact; the shared track matches the shared track). The marks come from `score.Within` over the old goal's life, so the cut-down windows at the join are `left_out` and neither break nor extend the streak. With `streak_from_on` set, `Before` is left empty and `Definition.StreakFrom` is set. "Last time" on a repeat with no entry is the old goal's last entry.
7. `GoalDetail.before` and `after` name the neighbors in the series for both kinds of continuation.

**Rules likely to trip.**

- The put-away rule is held by the transaction, not by a CHECK ([02](../architecture/02-model.md) section 13.7). Every refusal is `kit.Invalid` or `kit.Refuse` with a sentence and never reaches a constraint; a 500 is a failed test.
- `TestEveryOperationEnforcesItsCapability` calls each operation with `{}` and id 999999: find the container or goal first (404), then validate.
- Every write names what it tells; a handler never calls the bus.
- Errors wrap with `%w` and the prefix `goals:`. No driver error leaves the query functions.

**Tests** (`putaway_test.go`, `repeat_test.go`, on `moduletest.New(t)`, `t.Parallel()`).

| Test | Proves |
|---|---|
| `TestPutAwayNeedsAChoiceForEveryOpenGoal` | Missing line: 422 naming the goal; both or neither field: 422; a target container that is put away, is the container itself, or is inside it: 422; nothing was written in any refused case. |
| `TestPutAwayIsOneStamp` | A container three levels deep with one goal closed and one kept going: exactly one `put_away_on` is set; the containers inside read `isPutAway` with no stamp of their own; the kept goal has the same id, entries and streak and one revision naming both containers; `env.Published` shows `goal.changed` on the three topics. |
| `TestPutAwayTwiceIsAConflict` | The second send is 409 and no second revision or close exists. |
| `TestPutAwayWritesNoBoard` | A board `goals` holding tiles for the container, a closed goal and a kept goal is stored first; after put-away and after restore, `GET /boards/goals` answers the same items byte for byte. |
| `TestAPutAwayContainerCannotBeChanged` | Rename, move, a new goal, a new container under it and an entry on a goal closed with it are each refused with a sentence. |
| `TestBringingAContainerBack` | Its stamp is cleared; its closed goals stay closed; the moved goal stays where it went; a container inside that was put away by itself stays put away; restoring that inner one while the outer is put away is 409. |
| `TestReopenIntoALiveContainer` | A goal closed with its container reopens only with `containerId`, moves with a revision, and is refused into a put-away container. |
| `TestThePutAwayListForgetsNothing` | Every put-away container and every closed goal in a live container is in `list-goal-put-away` under the name it had; an archived goal is not; read as the wall, a parents-only goal is absent and `isMoreForParents` is true. |
| `TestDoAgainStartsAtZeroAndKeepsTheSeries` | A year-long count repeated: the new goal has the same `seriesId`, zero done, `start_on` the day after the old end, an end one year on; "last time" is the old goal's last entry; a second repeat is 409; a goal with no end date is 409. |
| `TestDoAgainHandsTheStreakOn` | A year-long weekly habit with a streak of 5 repeated unchanged shows 5 plus the new goal's first full week; with `isStreakKept: false` it shows 1; with a changed target and the field left out it shows 1; the per-person tracks of an `each` goal carry their own streaks. |
| `TestDoAgainFromAPutAwayContainer` | Without `containerId` it is 422; with a live one the repeat is made there. |
| `TestADoneAgainGoalIsSeenByWhoSawItBefore` | A goal given to Fi alone, repeated: Fi and the parents see the repeat, Wren and the wall do not, and no visibility rule was written. |
| `TestAGoalIsSeenByWhoItIsFor`, `TestNoAmountInALogOrAnEvent` (extended) | Both cover `list-goal-put-away` and the three writes, 409 and 422 answers included. |

**Done.**

- The five operations answer as above; `list-goal-put-away` and `create-goal-repeat` are in `api/openapi.json`.
- `list-goal-put-away`, `GoalPutAwayList`, `GoalPutAwayGroup`, `GoalPutAwayRow` and `GoalRepeatInput.containerId` are as [07](../architecture/07-backend-and-api.md) sections 5.1 and 10 list them; nothing to correct.
- `make types`, `make openapi`; `make check` is green.

### P6.3 Shared (overlay): a to-do that needs to know who ticked it (S4)

This step changes platform files and names no goal. It is reviewed by itself.

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) parts S4 and P2; [07](../architecture/07-backend-and-api.md) sections 8.1, 8.2 and open point 1; `docs/api.md`; `internal/home/home.go` (`Todo`, `TodoSource`), `internal/home/todos.go`, `internal/httpapi/routes_todos.go`, `internal/wire/shared.go` |
| **Depends on** | Phase 5 merged (it needs `kit.DoneBy`, P1.13) |
| **Runs with** | P6.1, P6.2, P6.5 |
| **Owns** | `internal/home/home.go` (the `Todo` struct and the `TodoSource` interface only), `internal/home/todos.go`, `internal/httpapi/routes_todos.go`, the `Todo` type in `internal/wire/shared.go`, `docs/api.md` (the to-do section); the one-line signature change in every `SetDone` on main: `internal/chores/service.go`, `internal/tasks/service.go`, `internal/meals/service.go`, `internal/goals/service.go` (the stub), and the test fakes in `internal/home/home_test.go`, `internal/httpapi/todos_test.go`, `internal/httpapi/people_test.go`, `internal/modules/modules_test.go` |
| **May append to** | `web/src/test/wireFixtures.ts` (the to-do builder's new fields); generated files |
| **Must not touch** | `internal/goals` beyond the stub's signature; any web screen (Me and Today draw to-dos from a sample store; the screen half is phase 9) |

**Builds.**

1. `home.Todo` gains two fields, each with a doc comment:

   ```go
   // NeedsPerson says a tick must be somebody's: the list asks who it is
   // before it ticks, and a screen with nobody signed in is refused.
   NeedsPerson bool
   // OwnerIDs are the people it belongs to equally; any of them completes
   // it. When set, PersonID is the first of them in family order and only
   // places the row; whose it is is read from OwnerIDs.
   OwnerIDs []int64
   ```

2. `home.TodoSource.SetDone` gains who the screen named:

   ```go
   SetDone(ctx context.Context, id string, on dates.Date, done bool, personID int64, by auth.Principal) (TodoChange, error)
   ```

   `personID` is 0 when the request named nobody. `home.SetTodoDone` takes and passes it. Existing sources ignore it.
3. `wire.Todo` gains `isPersonNeeded` (`bool`) and `ownerIds` (`[]int64`, never null). `toWireTodo` fills both.
4. The two to-do routes (`complete-todo`, `reopen-todo`) take an optional `personId` query value (`minimum:"1"`) beside `date` and hand it to the source. The routes stay `auth.CapWall` and `kit.Touches("todos", "stars")`: a chore still ticks with nobody named. The platform does not call `kit.DoneBy` itself, because only the source knows whether its to-do needs a person; a source whose to-do sets `NeedsPerson` reads `personID` through `kit.DoneBy(ctx, people, personID)`.
5. `home.ListTodos` and `home.CountLeft` treat owners alike: with `q.PersonID` set, a to-do is kept when that person is its `PersonID` or is in its `OwnerIDs`; `CountLeft` counts an undone to-do due today once for each owner.
6. `docs/api.md` says: the optional `personId` on the two routes, what `isPersonNeeded` and `ownerIds` mean, and that the source publishes its own event.

**Rules likely to trip.**

- "Request and response bodies are types in `internal/wire`. After changing one, run `make types`": `wire.ts` is regenerated, never edited.
- `kit` imports `home`, so `home` cannot call `kit.DoneBy`. The call is the source's.
- A platform part names no goal: the tests use the fake source already in `internal/httpapi/todos_test.go`.

**Tests.**

| Test | Where | Proves |
|---|---|---|
| `TestATodoThatNeedsAPersonIsRefusedFromABareScreen` | `internal/httpapi/todos_test.go` | A fake to-do with `NeedsPerson`, whose `SetDone` calls `kit.DoneBy`, ticked as `env.AsDevice` with and without `personId`: refused with "Tap your face first." |
| `TestAParentTicksForANamedKid` | same | As a parent with `personId` Fi's: the source receives Fi's id; the answer's to-do is done. |
| `TestATodoWithoutTheFlagTicksAsBefore` | same | A fake chore ticks from a bare screen with nobody named. |
| `TestATodoOfEqualOwners` | `internal/home/home_test.go` | A to-do with `OwnerIDs` Alex and Jo is in the list asked for either; `CountLeft` counts it for both; it appears once in the list asked for everyone. |
| `TestEveryOperationEnforcesItsCapability`, `TestEveryWriteSaysWhatItTells`, `TestOpenAPIDocumentIsCommitted`, `TestNewConnectsWhatTheServicesOffer` | on main | Unchanged and green. |

**Done.**

- `isPersonNeeded` and `ownerIds` are on the wire to-do; `personId` is on both routes in `api/openapi.json`.
- [10-decisions.md](../architecture/10-decisions.md) records the field name `OwnerIDs` (it answers [07](../architecture/07-backend-and-api.md) open point 1), and 07 section 8.2 names it.
- No file under `web/src/modules` changed. `make types`, `make openapi`; `make check` is green.

### P6.4 Asks out to the to-do list and the calendar

| Field | |
|---|---|
| **Inputs** | [07](../architecture/07-backend-and-api.md) sections 6.2, 6.3, 7, 8.2, 8.3; [03](../architecture/03-scoring.md) sections 6.5, 7.5 (the ask and the running rhythm); [06](../architecture/06-people-and-visibility.md); `internal/home/home.go` (`TodoSource`, `DateContributor`, `Event`), `internal/calendar/service.go` (how contributed dates are read) |
| **Depends on** | P6.3 |
| **Runs with** | P6.1, P6.2, P6.5 |
| **Owns** | `internal/goals/todos.go`, `internal/goals/dates.go`, `internal/goals/todos_test.go`, `internal/goals/dates_test.go` (all new) |
| **May append to** | `internal/goals/queries.go` (under `// P6.4: asks`), only if an existing read does not serve; `service.go`, to delete the three stub methods `Todos`, `SetDone`, `Dates` and nothing else |
| **Must not touch** | `internal/home`, `internal/httpapi`, `internal/calendar`; `can.go` (the rules are called, not changed); `routes_entries.go` (the entry write is called through the function the route uses, not copied) |

**Builds.**

1. `Todos(ctx, q home.TodoQuery)`. For `q.Date`, over every goal that is open, started, not archived, not in a put-away container, and that `kit.SeesAs(ctx, s.deps.DB, q.Viewer)` lets the viewer see:

   | Track | To-do |
   |---|---|
   | A person's own track with an ask in its running rhythm | One, `PersonID` that person |
   | The shared track of a goal with owners | **One**, `OwnerIDs` every owner in family order, `PersonID` the first of them, `HelperIDs` empty |
   | A household track | **None.** A household goal is not an individual ask. |
   | A `date` goal | None (it has no track; its day is on the calendar) |
   | A step of a list, due in the running rhythm | One per step, for the track's person or owners |

   Every one sets `Source: "goal"`, `NeedsPerson: true`, `Stars: 0`, and a `Title` of words with no amount ("Read: this month's share", "Practice piano").
2. Ids match the platform's pattern `^[0-9]+(-[0-9]+)*$`: `<trackId>-<yyyy>-<mm>-<dd>`, the first day of the rhythm the ask is for, or `<trackId>-0-<stepId>` for a step. A monthly ask's id therefore carries its month's first day and is the same to-do all month.
3. `Due`: `home.DueToday` for a daily rhythm, `home.DueLater` for a week, `home.DueMonth` for a month or longer. A to-do is never late: it is on the list while its rhythm runs and its ask is open. **A monthly ask stays on the list the whole month.** `Done` is true for the date asked about when the track has a live entry this to-do wrote on that date, or the running window is met; a done one keeps its place for that date, as the seam asks.
4. `SetDone(ctx, id, on, done, personID, by)`:
   - Parse the id; an id that does not parse, or names a track the viewer may not see, is `store.ErrNotFound`.
   - Tick: apply `mayLog(ctx, goal, track, step, personID)`, then write **the same entry a tile tap would**: one tick for a goal that counts days, the step's tick for a step, the type's first quick-add for an amount. A type with no quick-add is `kit.Refuse("Log this one from its tile.")`. The entry's `origin` is `todo`; `person_id` and `recorded_by_id` follow [07](../architecture/07-backend-and-api.md) section 6.3. A tick already there writes nothing and answers the to-do as done.
   - Un-tick: find the live `todo`-origin entry on that track and day (or the step's tick), apply `mayChangeEntry`, void it and write its `goal_entry_edits` row, exactly as `delete-goal-entry` does.
   - Publish for itself, after the write: `s.deps.Bus.Publish(ctx, events.Event{Type: "goal.logged", Topics: []string{"goals", "todos"}})`, with data `{goalId, trackId, on}` only for a goal a screen with nobody signed in may see (`kit.SeesAs` for `auth.Principal{Kind: auth.KindDevice}`), and never a value. This is one of the two places Goals publishes outside `kit.Tells` ([07](../architecture/07-backend-and-api.md) section 7): the platform's to-do routes are `kit.Touches` and publish nothing.
5. `Dates(ctx, from, to, viewer)`: for every open goal the viewer may see, its `due_on` when that falls in the range, and for a `date` goal its day. Each is a `home.Event` with `Kind: "goal"`, `AllDay: true`, `Editable: false`, `Repeating: false`, `Masked: false`, `EntryID: 0`, `PersonIDs` its owners and `Family` true for a household goal. A goal's date the viewer may not see is not sent at all (never masked). Goals stores no calendar entry and writes to no outside calendar.

**Rules likely to trip.**

- "A handler does not call the bus": `SetDone` is not a handler. It is the seam's documented exception; nothing else in this step publishes.
- "No module reads another module": `Todos` reads only goal tables and people through the store.
- "`kit.ActFor` ... Do not write the rule again in a module": `mayLog` already wraps `kit.DoneBy` and `kit.ActFor`; this step calls it and adds no rule.
- A to-do's words carry no value ([06](../architecture/06-people-and-visibility.md)).

**Tests** (on `moduletest.New(t)`, `t.Parallel()`; read through `GET /todos?source=goal` and `GET /calendar/events`).

| Test | Proves |
|---|---|
| `TestAPersonsAskIsTheirTodo` | Fi's weekly habit is one to-do with `personId` Fi and `isPersonNeeded`; it is gone from the list once the week's ask is met. |
| `TestASharedAskIsOneTodoForEveryOwner` | "Read 12 books", shared by Alex and Jo, is one to-do with `ownerIds` both; either completes it and the entry's `person_id` is whoever did; `GET /todos?personId=` for either lists it. |
| `TestAHouseholdGoalSendsNoTodo` | The household goal has no to-do on any day. |
| `TestAMonthlyAskStaysAllMonth` | The to-do's id is the first day of its month; it is listed on the 2nd, the 15th and the last day with `due` `month`; on the 1st of the next month the id has changed. |
| `TestATodoTickIsTheEntryATileTapWrites` | Ticked through `PUT /todos/goal/{id}/done` by Fi's face session: one entry, `origin` `todo`, `person_id` and `recorded_by_id` Fi; the same tick again adds none; `env.Published` shows `goal.logged: goals,todos`. |
| `TestAGoalTodoNeedsSomebody` | From a bare screen, with or without `personId`: refused with "Tap your face first."; as Alex with `personId` Fi's: Fi's entry entered by Alex; as Wren on Fi's ask: 403; on a kid-locked device a kid's tick answers 423. |
| `TestUntickingAGoalTodoVoidsItsEntry` | `DELETE` voids that entry under `mayChangeEntry` and writes one edit row. |
| `TestAGoalDateIsOnTheCalendar` | A goal's due date and a countdown's day are in `GET /calendar/events` with kind `goal`, not editable, not repeating. |
| `TestAsksAndDatesFollowWhoSeesTheGoal` | An ask and a date of a goal given to Fi alone are in neither list for the wall or for Wren, and are in both for Fi and a parent. |
| `TestWithGoalsOffTheAsksAreGone` | With the module switched off, `GET /todos?source=goal` is empty and a tick is 404. |
| `TestWhoMayLogAGoal`, `TestAGoalIsSeenByWhoItIsFor`, `TestNoAmountInALogOrAnEvent` (extended) | Each covers the to-do tick, both seams and the event `SetDone` publishes. |

**Done.**

- The stub methods are gone from `service.go`; `TestNewConnectsWhatTheServicesOffer` still finds the goals to-do source and both date contributors.
- No route, wire type or migration is added by this step.
- Section 7.2, item 6 (dates while Goals is off) is reported in the pull request as seen.
- `make check` is green.

### P6.5 The weekly reset

| Field | |
|---|---|
| **Inputs** | [02](../architecture/02-model.md) section 13.5 (the DDL, verbatim); [07](../architecture/07-backend-and-api.md) sections 2.1, 2.2, 3.2, 5.5, 9, 12, 13, 14; [06](../architecture/06-people-and-visibility.md) (a longer stay); `docs/sql.md`; `docs/building-a-module.md` (notices, `kit.Record`); `internal/year/service.go`, `internal/modules/modules.go`, `internal/store/settings.go` (`ResetWeekday`), `internal/store/workerstate.go` |
| **Depends on** | Phase 5 merged |
| **Runs with** | P6.1, P6.2, P6.3 |
| **Owns** | `internal/store/migrations/00031_goal_resets.sql`; its `registerRoundTrip` seeder in `internal/store/goals_test.go`; `migrations.lock`; everything in `internal/year/` (`service.go`, `queries.go`, `routes.go`, `jobs.go`, `seed.go`, tests); `internal/goals/reset.go` and `reset_test.go` (new: the exported methods `internal/year` calls); `internal/modules/modules.go` (this phase's only owner); `internal/wire/goals_reset.go` (new) |
| **May append to** | `wire_test.go`; `wireFixtures.ts`; generated files |
| **Must not touch** | `internal/goals/queries.go` (if a method needs a read that does not exist, report it; P6.2 owns the file); `internal/home` (`YearSource` keeps its signature); `routes_entries.go` |

**Builds.**

1. `00031_goal_resets.sql`: `goal_resets`, `goal_checkins`, `goal_checkin_tracks`, exactly as [02](../architecture/02-model.md) section 13.5, with its `-- +goose Down`. The seeder inserts a row into each of the three so `TestMigrationsRollAllTheWayDown` runs the Down with rows present. `make migrations-lock`.
2. `internal/modules/modules.go`: the goals service is built once and handed over.

   ```go
   goalsService := goals.New(deps.For("goals"))
   // ...
   Services: []any{goalsService, year.New(deps.For("goals"), goalsService)},
   ```

   `year.New(deps home.Deps, goals *goals.Service) *Service`. `internal/year` imports `internal/goals`; an import test in `internal/goals` refuses the reverse.
3. `internal/goals/reset.go`, exported methods with doc comments. `internal/year` runs no SQL over a goal table and reaches goals only through these:

   ```go
   // GoalsForReset answers, for the week that starts on monday, every open goal
   // the viewer may see with each track as it stood at that week's end (or
   // today, if earlier) and its ask for the week after.
   func (s *Service) GoalsForReset(ctx context.Context, viewer auth.Principal, monday dates.Date) ([]ResetGoal, error)

   // CurrentContainer names the first top container that is not put away and
   // whose dates contain today.
   func (s *Service) CurrentContainer(ctx context.Context, today dates.Date) (name string, ok bool, err error)
   ```

   `ResetGoal` holds the `wire.Goal` as that viewer is sent it and, per track, `TrackID`, `Health`, `PerMille` (absent with no target), the week in words and the next ask in words. Both methods use `kit.SeesAs` with the viewer they are handed. They are built from the service's existing reads; they add no query.
4. The week a reset is about: the latest Monday-to-Sunday week that ends on or before the day asked about (`monday = (day - 6).Monday()`). With the reset weekday on Sunday that is the week ending that day.
5. `internal/year/routes.go`, tag `Goals`:

   | Operation | Does |
   |---|---|
   | `get-goal-reset`: `GET /goal-resets/{monday}`, `auth.CapWall`, answers `GoalReset` | A plain read; nothing "starts" a reset and no row is written. The path value is any day (`format:"date"`); the answer is for the week of item 4 and its `monday` says which. Rows: `GoalsForReset` for the caller, each with its saved note. `isFinished` from the row, false with none. |
   | `put-goal-reset`: `PUT /goal-resets/{monday}`, `auth.CapWall`, body `GoalResetInput{checkins: [{goalId, note}], isFinished}`, answers `GoalReset`, `kit.Tells("goal.reset.saved", "goals")` | The path value must be a Monday (`kit.Invalid` otherwise) and not after this week's. A caller with no person (`kit.Actor` is false: a bare screen, a token) is `kit.Refuse("Tap your face first.")`. In one transaction: upsert the `goal_resets` row; for each check-in whose goal is in `GoalsForReset` for the caller, upsert the note (at most 300 characters, by the wire tag) and, when the check-in row is new, write one `goal_checkin_tracks` row per track from that goal's facts; a check-in for a goal the caller may not see is left as it was, with no error. `isFinished: true` sets `finished_at` and calls `kit.Clear(ctx, s.deps, "goals.reset", monday)`; `false` after it was finished clears `finished_at`. |

   Ticks at the reset are not this route. They are ordinary `create-goal-entry` calls with `via: "reset"`, under `mayLog`: entered under the signed-in parent for whoever did it, `origin = reset`.
6. `internal/year/jobs.go`: `Jobs()` returns one `worker.Job{Name: "goals.reset", Every: 15 * time.Minute}`. A run reads `home.LocalNow` and the job's `worker_state` (`{raisedFor}`):

   | State of the day | The run |
   |---|---|
   | Today is the household's `ResetWeekday`, the week's reset is not finished, nothing is raised for it | `kit.Raise(ctx, s.deps, store.NoticeParams{Type: "goals.reset", Subject: <monday>, Title: "The weekly reset is today"})`; saves `raisedFor`; one `kit.Record` |
   | Something is raised and the day is over, or the reset weekday was changed | `kit.Clear`; clears `raisedFor`; one `kit.Record` |
   | Something is raised and the reset has been finished (the route already cleared the notice) | Clears `raisedFor`; records nothing |
   | Anything else | Nothing, and no log entry |

   The `kit.Record` entry is `kit.Entry{Module: "goals", Kind: "reset", Title: ...}` with one fact, `kit.Count("raised", 1)` or `kit.Count("cleared", 1)`. It names no goal and carries no figure. The notice's title is fixed words: every enrolled screen reads every notice. The platform rests the job while the module is off (`whileOn`); the service never reads its own switch.
7. `Current` (`home.YearSource`): today's calendar year and, as the word, `CurrentContainer`'s name; `ok` is false when there is none. No year and no word is stored, and nothing in Goals reads it. `Dates` stays and returns nothing.
8. `internal/year/seed.go`: one finished reset for last week with a note on two seeded goals and their track rows. It finds the goals through `GoalsForReset` as a parent, never by SQL.
9. Wire (`goals_reset.go`): `GoalReset{monday, isFinished, rows: [GoalResetRow{goal, tracks: [GoalResetTrack{trackId, health, healthLabel, week, nextAsk}], note}]}`, `GoalResetInput`, `GoalResetCheckin`.

**Rules likely to trip.**

- "A module's SQL is in its own package": `internal/year/queries.go` names only `goal_resets`, `goal_checkins`, `goal_checkin_tracks`. `TestEveryQueryGoesThroughTheHelpers` reads the source; a join to `goals` fails review.
- "Never edit a migration that has shipped": `00031` is not shipped until the phase merges; if main has taken the number, renumber and run `make migrations-lock` (README section 5.3).
- Schema scheme (`TestEveryTableFollowsTheScheme`): `created_at` and `updated_at` are `NOT NULL` with no default; the query binds `s.deps.Clock.Now()`.
- "A service ... never checks its own switch."
- "No `context.Background()`": the job uses the `ctx` it is run with.
- `percent_seen` and `health_seen` are a record of what the family saw. Nothing in `internal/goals` reads the reset tables; streaks are computed from entries alone.

**Tests** (`internal/year`, on `moduletest.New(t)`, `t.Parallel()`; the store seeder in `internal/store`).

| Test | Proves |
|---|---|
| `TestResetNotesSurviveAReload` | A parent saves a note on two goals; `get-goal-reset` answers them; a second save of one changes only that one; `goal_checkin_tracks` holds what each track showed at the first save and is unchanged by the second. |
| `TestResetIsAPlainRead` | `get-goal-reset` for a week with nothing saved answers rows and writes no `goal_resets` row. |
| `TestABareScreenCannotSaveAReset` | `put-goal-reset` as `env.AsDevice` and as a token is refused with the sentence; a path that is not a Monday is 422. |
| `TestResetShowsWhatItsReaderMaySee` | Read by a parent it has every open goal; read by Fi's face session it has no parents-only goal; a note Fi sends for a goal he may not see changes nothing and answers 200. |
| `TestATickAtTheResetIsEnteredByTheParent` | `create-goal-entry` with `via: reset` as Alex naming Wren: `person_id` Wren, `recorded_by_id` Alex, `origin` `reset`. |
| `TestTheResetJobRaisesAndClearsItsNotice` | With `env.Clock` moved to the reset weekday the job raises `goals.reset` once however often it runs; `GET /logs` shows one entry of kind `reset` with no goal's title in it; finishing the reset clears the notice; left unfinished, the first run after local midnight clears it and records once; on another weekday a run is silent. |
| `TestWithGoalsOffTheResetRests` | With the module off the job raises nothing and both routes answer 404. |
| `TestStreaksAreTheSameWhetherOrNotTheResetWasRun` | Two environments with the same entries over four weeks, one with a finished reset each week and one with none: `list-goals` answers equal tracks. |
| `TestCurrentNamesTheContainerThatHoldsToday` | `Current` answers the year and the name of the first live top container whose dates contain today; not ok with none; a put-away one is skipped. |
| `TestYearHoldsNoGoalSQL` | The non-test source of `internal/year` names no table but its three. |
| `TestNoAmountInALogOrAnEvent` (extended) | The job's log entry and the notice carry no sentinel. |

**Done.**

- `00031` rolls up and down with rows present; `migrations.lock` has its line.
- `get-goal-reset` and `put-goal-reset` are in `api/openapi.json`; the three wire types are listed and have builders.
- No method for logging at the reset and a read that accepts any day are as [07](../architecture/07-backend-and-api.md) sections 2.2 and 5.5 state them. 07 is corrected in one place: section 9 says how the job knows what it raised.
- `make migrations-lock`, `make types`, `make openapi`; `make check` is green.

### P6.6 `LookBackPage`

| Field | |
|---|---|
| **Inputs** | P6.1's answer; [05](../architecture/05-widgets-and-boards.md) sections 1, 4.1, 10, 12; [03](../architecture/03-scoring.md) section 15; [06](../architecture/06-people-and-visibility.md) (the hint, hidden numbers); `docs/testing.md`; `web/src/modules/goals/YearPage.tsx` (its layout is the starting point) |
| **Depends on** | P6.1 |
| **Runs with** | P6.7, P6.8 |
| **Owns** | `web/src/modules/goals/LookBackPage.tsx`, `LookBackPage.test.tsx`, `api/useGoalLookback.ts` (new). Deletes `YearPage.tsx` and `YearPage.test.tsx` if phase 4 or 5 left them. |
| **May append to** | `module.ts` (the route); the goals entry's `Pages` in `internal/modules/modules.go` (one `Page`); `docs/catalogue.json` (generated) |
| **Must not touch** | `web/src/shared/**`; any widget; `PutAwayPage.tsx` (P6.7 adds its link to this page) |

**Builds.**

1. Route `{ path: '/goals/back', Component: LookBackPage, title: 'Looking back', parent: '/goals' }` in the manifest, listed before `/goals/:personId?`. The title, the trail and the way back are the shell's; the page draws none of them. If `/goals/year` is still in the manifest it is removed. In the same change the goals entry's `Pages` gains `{Path: "/goals/back", Key: "back", Name: "Looking back", Under: "/goals/:personId?"}` at the same place in the order as the route has in the manifest (and loses `/goals/year` if it was still there); then `make catalogue`. The page is the thing `goals.page.back`, open unless a parent says otherwise in Admin, Visibility. `LookBackPage` does not check who may open it: a reader the server lists the page for has the route, and anyone else gets "Page not found" from the shell.
2. `useGoalLookback({ from, to, containerId })`: `useQuery` in a named hook in a `.ts` file, key from `keysFor('goals')`, through `api('GET /goal-lookback', { query })`.
3. The page is a `Page` with a fixed layout, not a board. **The range is in the address**: `?from=&to=&containerId=`. With none, the page asks with none and shows the range the server answered. Picking a range changes the address, so a look-back can be linked and the way back works.
4. The range picker is the answer's `ranges` as pills, then two date inputs ("From", "To") built from the design system's `Form`. No range is worked out on the client, and the page never calls `new Date()`; "This year" is the server's label.
5. The tree: each container as a heading indented by depth, its note under its name as plain words, its roll-up as a `CountStrip` with the counts in words, and under it one row per line. Live containers first; then put-away ones, each marked "Put away" with its day (formatted through `lib/dates`).
6. A row: the goal's name and people, `since` before and `runsTo` or `keptIn` after, the per-track `standing` and `inside` sentences, and a chip toned by `result`. Every figure is drawn through `Figure`, so "Hide numbers" works. Tapping a row opens the sheet `goals.goal` by id with `useOpenSheet`.
7. `QueryState` handles loading, error and data in that order. Empty: "Nothing in this range yet." When the answer says `isMoreForParents`, the foot of the page is the `MoreForParents` line.
8. A link "Put away" to `/goals/put-away` in the page's `actions` once P6.7 has merged (whichever of the two steps lands second adds the cross-link).

**Rules likely to trip.**

- "A page under another declares `title` and `parent` on its route in the manifest."
- "Buttons, badges, ... are the bases in `@/shared/ds`": headings are `Title`, words are `Text`, rows are `DataTable` or `ScrollList`; no color, weight or variant.
- "A module never calls `new Date()`"; "`useQuery` only inside a named hook in a `.ts` file".
- The page computes nothing: no count, no percent, no wording.

**Tests** (`LookBackPage.test.tsx`, `renderModule(goalsModule, { at, api })` over `stubApi` with `wireFixtures` builders).

| Test | Proves |
|---|---|
| "shows the tree with its roll-ups and a line for each goal" | Headings by container, the note, the counts in words, each line's sentences, by role and text |
| "lists a put-away container after the live ones with its day" | Order and the "Put away" mark |
| "keeps the range in the address" | `at: '/goals/back?from=2027-01-01&to=2027-12-31'` sends those values; choosing a quick pick changes the address and the request |
| "says what was done and never counts misses" | With a line reading "Hit 9 of 12 weeks", no text on the page matches "missed", "failed" or "behind" |
| "draws marks for figures when numbers are hidden" | Every figure is a mark; the chips still show |
| "shows the hint only when the answer says so" | `MoreForParents` present with the flag, absent without it and for a parent |
| "handles loading, a failure and an empty range" | The three states of `QueryState` |

**Done.**

- `/goals/back` is in `docs/catalogue.json`; `/goals/year` is not. `make catalogue`. `go test ./internal/modules/ -run TestThePagesMatchTheFrontend` passes.
- [05](../architecture/05-widgets-and-boards.md) gains a short section describing `LookBackPage` as built (it names the page only in passing today), and its section 12 lists the file.
- `make check` is green.

### P6.7 Put away and do again on the web

| Field | |
|---|---|
| **Inputs** | P6.2's answers; [05](../architecture/05-widgets-and-boards.md) sections 7, 10 and 12; [02](../architecture/02-model.md) section 11; [06](../architecture/06-people-and-visibility.md); `docs/widgets.md`; `docs/testing.md` |
| **Depends on** | P6.2 |
| **Runs with** | P6.6, P6.8 |
| **Owns** | `web/src/modules/goals/PutAwaySheet.tsx`, `PutAwayPage.tsx`, `RepeatSheet.tsx` and their tests; `api/useGoalPutAway.ts`, `usePutAwayContainer.ts`, `useRestoreContainer.ts`, `useReopenGoal.ts`, `useRepeatGoal.ts` (new). In `ContainerPage.tsx`: the "Put away" action and the put-away state. In `form/GoalSettings.tsx` and `ContainersAdmin.tsx`: one entry point each. |
| **May append to** | `module.ts` (a route, two sheets); the goals entry's `Pages` in `internal/modules/modules.go` (one `Page`); `tiles/AllTile.tsx` (the foot link); `docs/catalogue.json` (generated) |
| **Must not touch** | `web/src/shared/board/**` (a board change is a new shared step, README section 5.3); `goalsBoard.ts` outline functions; `LookBackPage.tsx` |

**Builds.**

1. **`PutAwaySheet`** (`defineSheet`, id `goals.putAway`, subject the container's id; opened with `useOpenSheet` from the container page's "Put away" action). The action is drawn only for a parent who is here, by the key at the top of the wall or by their face: the server's answer for the container says whether the reader may put it away, and the page reads no role. Nobody else sees the action, so the sheet draws no gate and asks for no PIN; the write is `auth.CapParent` on the server whatever the screen drew.
   - It lists every goal still running inside the container at any depth (`list-goals` with `containerId`, open ones), one row each, with the choice **Keep going** and a container picker (live containers outside this one), or **Close** and an outcome.
   - Each row starts on a proposed choice, worked out from fields the server sent and nothing else: `hasReachedTarget` proposes Close, reached; `daysLeft` below zero proposes Close, missed, as [02](../architecture/02-model.md) section 11.2 says (the row shows the outcome's own word; the parent may change it); anything else proposes Keep going with no container chosen yet.
   - A goal being closed that has an end date also offers "Do this again", which needs a live container.
   - It says how many tiles will leave the boards: the count of items in the stored `goals` board that name this container, a container inside it, or a goal being closed. It writes no board.
   - **Save is disabled while any row has no complete choice.** Save sends one `put-away-goal-container` through `useChange('PUT /goal-containers/{id}/put-away', ...)`; when it succeeds, one `create-goal-repeat` per "Do this again" row with the chosen `containerId`. A repeat that fails is reported in the sheet, and "Do this again" is still offered on the "Put away" list. A 409 or 422 shows the server's sentence.
2. **`PutAwayPage`** at `/goals/put-away` (`title: 'Put away'`, `parent: '/goals'`, listed before `/goals/:personId?`; in the same change the goals entry's `Pages` gains `{Path: "/goals/put-away", Key: "put-away", Name: "Put away", Under: "/goals/:personId?"}` at the same place in the order, then `make catalogue`; the thing is `goals.page.put-away`, open), a `Page` with a fixed layout over `useGoalPutAway()` (`GET /goal-put-away`): one `ScrollList` grouped by container, each put-away container under the name it had with its day, then the closed goals of live containers. A row is the goal's name, its people, `endedLabel` and its dates; tapping it opens the goal's sheet. For a parent: "Bring back" on a container (`useRestoreContainer`), "Open its page" (the container's page), "Bring back" on a closed goal (`useReopenGoal`, asking for a container when its own is put away) and "Do this again" where `canRepeat`. Foot: `MoreForParents` when the answer says so. Empty: "Nothing has been put away."
3. **How it is reached**: a quiet "Put away" link in the main Goals page's `actions`, shown to everyone; a link at the foot of `goals.all` on a container's page when something inside is put away; Admin's `ContainersAdmin` ("Bring back" and a link to the page).
4. **A put-away container's page**: `ContainerPage` passes `isFixed` (P1.4) to its board when the container `isPutAway`, so there is no Arrange and no "Add a widget" square, for a parent too, whatever the board's `canArrange` says; its `actions` hold only "Bring back" for a parent; the page's `status` says "Put away" and the day. Tiles on it draw no log control, because the server sends `canLogByHand` false and `canLog` false for a goal that takes no entry; the page adds no rule of its own.
5. **Tiles that point at put-away things** are left off every board and stay in the stored arrangement. This needs no code in the step if the widgets' choices already leave out put-away containers and closed goals ([05](../architecture/05-widgets-and-boards.md) section 4): the engine leaves off a tile whose choice has gone. The step proves it with a test and writes nothing to a board.
6. **`RepeatSheet`** (`defineSheet`, id `goals.repeat`, subject the goal's id), opened from "Do this again" in the opened goal's settings (shown for a goal with an end date and nothing after it) and from the "Put away" list. A `Form`: the new end date (prefilled by the server's default, shown from the goal's dates), a target per track (prefilled), the container (asked only when the goal's own is put away), and the switch "Start the streak again", which starts from the module's `keepStreaks` setting turned round and turns on when a target is changed. Save is `useChange('POST /goals/{id}/repeat', ...)`.
7. Every write is a named hook over `useChange`; none calls `invalidateQueries` (the routes' `kit.Tells` names what refetches).

**Rules likely to trip.**

- "A full-screen view another screen can open is a sheet: `defineSheet`, opened by id with `useOpenSheet`."
- "An add or edit is a `Form` of fields"; "`ConfirmDialog`" for "Bring back".
- "Kid lock is the platform's": no step handles a 423.
- "A screen never hides what the server sent": the page filters nothing by role; it reads `can` objects and the list as answered.
- After adding a sheet or a route: `make catalogue`.

**Tests** (`renderModule` over `stubApi`).

| Test | Proves |
|---|---|
| `PutAwaySheet`: "lists every running goal with a proposed choice" | Three goals at two depths, each with its starting choice |
| "cannot be saved while a goal has no choice" | Save is disabled until every Keep going has a container and every Close an outcome |
| "sends one put-away with a line for each goal" | The request body, typed by route; then one repeat for a "Do this again" row |
| "says how many tiles will leave the boards and writes none" | The count from a stubbed board; no `PUT /boards/{key}` was requested (an unstubbed request fails the test by name) |
| "shows the server's sentence when it refuses" | `refuse(409, ...)` and `refuse(422, ...)` |
| `PutAwayPage`: "keeps every put-away thing findable" | Groups under old names with their days; closed goals of live containers; the empty state; the hint |
| "lets a parent bring back and do again, and nobody else" | The actions for a parent; absent for `who: 'wall'` |
| `ContainerPage`: "opens a put-away container fixed, with no log control" | As a parent whose board answer says `canArrange`: no Arrange, no "Add a widget" square, no log control, "Put away" and its day shown |
| "leaves off tiles that point at put-away things and keeps their places" | A stored board with such tiles draws without them and requests no board write; with the container brought back in the stub, the tiles draw where they were |
| `RepeatSheet`: "does a goal again" | The form's prefill, the streak switch's default from settings and after a changed target, the request body |

**Done.**

- `/goals/put-away` and the sheets `goals.putAway` and `goals.repeat` are in `docs/catalogue.json`, and `go test ./internal/modules/ -run TestThePagesMatchTheFrontend` passes.
- [05](../architecture/05-widgets-and-boards.md) section 10 and section 12 name `RepeatSheet` and the sheet ids.
- `make catalogue`; `make check` is green.

### P6.8 `ResetPage` on the API

| Field | |
|---|---|
| **Inputs** | P6.5's answers; [05](../architecture/05-widgets-and-boards.md) sections 1 and 4 (`goals.summary` names the notice); [06](../architecture/06-people-and-visibility.md) (a longer stay; a parent acting for a kid); [08](../architecture/08-shared-platform.md) parts P3, P4, B8; `web/src/modules/goals/ResetPage.tsx` and `resetFixtures.ts` on main |
| **Depends on** | P6.5 |
| **Runs with** | P6.6, P6.7 |
| **Owns** | `web/src/modules/goals/ResetPage.tsx`, `ResetPage.test.tsx` (rewritten); `api/useGoalReset.ts`, `useSaveGoalReset.ts` (new). Deletes `resetFixtures.ts`, and `yearStore.ts`, `YearAdmin.tsx`, `YearAdmin.test.tsx` and the `year` Admin section if an earlier phase left them. |
| **May append to** | `module.ts` (the route's title; the `year` section removed); the goals entry's `Pages` in `internal/modules/modules.go` (the `Name` of `/goals/reset` only, "Sunday reset" to "Weekly reset", so Admin, Visibility reads as the page does); `widgets/summary.ts` only for the `notices` line of `goals.summary` if phase 4 did not add it; `docs/catalogue.json` (generated) |
| **Must not touch** | `web/src/shared/**`; the log controls in `log/` (used as they are) |

**Builds.**

1. Route `/goals/reset` with `title: 'Weekly reset'`, `parent: '/goals'`. The page is `<Page stay="long">`: whoever is here is kept for `pinIdleSeconds` instead of the screen's idle seconds, because a family talking a goal through is not touching the glass. It is a fixed layout, not a board.
2. `useGoalReset(day)`: `GET /goal-resets/{monday}` with today's day from `useNow()` (the server answers for the week it reviews and says which in `monday`), or the `?week=` value in the address. `useSaveGoalReset`: `useChange('PUT /goal-resets/{monday}', ...)` with the answer's `monday`.
3. The page lists the answer's rows: the goal, each track's `week` and `healthLabel`, its `nextAsk`, a note field, and the goal's ordinary log control. Every figure is a `Figure`.
4. **"Sign in to tick for everyone"** is a button that calls `useAskParent`: a parents' action asking for a parent, the same act as the key at the top of the wall, and not a gate on seeing the page. A parent already here by the key or their face is not asked. With a parent here, each log control sends `via: 'reset'` and the person the row is for; the shell's `useAskWho` asks "Who did it?" on a shared number the parent does not own. With no parent here the notes are read-only and the controls behave as on any tile.
5. A note is saved when its field loses focus, as the whole reset (`checkins` holds every note on the page; `isFinished` unchanged). **A note survives a reload** because it is the server's. "Finish the reset" sends `isFinished: true`.
6. The Chores week stays where main's page has it, through `<WidgetSlot widget="chores.week" isEmbedded />`: a widget named by id, with no import of another module; with Chores off the slot is empty.
7. The reset notice is carried by the widget [05](../architecture/05-widgets-and-boards.md) names: `goals.summary` lists `notices: ['goals.reset']`. The tile's count and the dock's show while it is up, and tapping the notice opens `/goals/reset`. No part of Goals draws anything over the screen.

**Rules likely to trip.**

- "Anything that wants the family's attention is raised as a notice ..., never drawn by a module over the screen itself."
- "A module never imports another module": the chores tile is `WidgetSlot` by id.
- "now is `useNow()` ... with `lib/dates` for days"; the page formats `monday` through `lib/dates` and computes no week.
- "A write is `useChange(...)` in a named hook"; no `useMutation`, no `invalidateQueries`.

**Tests** (`ResetPage.test.tsx`, `renderModule` over `stubApi`).

| Test | Proves |
|---|---|
| "shows last week and next week's ask for each goal" | Rows by text; marks when numbers are hidden |
| "keeps a note across a reload" | Typing a note sends `PUT` with it; rendering again from the stub's stored answer shows it |
| "asks for a parent to tick for everyone" | With `who: 'nobody'`, the button opens the parent PIN prompt; with a parent, a tick on Wren's row sends `via: 'reset'` and `personId` Wren's |
| "is read-only for notes with nobody signed in" | No note field can be edited as `who: 'wall'` |
| "finishes the reset" | `isFinished: true` is sent; the page says it is done |
| "asks the shell for a longer stay" | The page is rendered with `stay="long"` (asserted through what `Page` exposes for it, per P1.15's test helper) |
| `goals.summary`: "carries the reset notice" | With a `goals.reset` notice stubbed, the tile shows its count |

**Done.**

- No file in `web/src/modules/goals` imports `resetFixtures`, `yearStore` or `goalsStore`; the three are gone. `docs/catalogue.json` has no `year` Admin section.
- [05](../architecture/05-widgets-and-boards.md) gains a short section describing `ResetPage` as built.
- `make catalogue`; `make check` is green.

### P6.9 Exit: time passes

| Field | |
|---|---|
| **Inputs** | Every step above; README sections 7 and 8 |
| **Depends on** | P6.1 to P6.8 merged into `goals/phase-06` |
| **Owns** | `internal/goals/newyear_test.go` and `web/src/modules/goals/newyear.test.tsx` (new); the written walk in the phase pull request; phase 6's rows in [wall-checks.md](wall-checks.md) |
| **Must not touch** | Product code. What the walk finds wrong becomes a new step in this phase or a line in [phase-09-later.md](phase-09-later.md) (README section 8). The step waits for nobody: what only the wall can judge is a row of [wall-checks.md](wall-checks.md) (round 12). |

**Builds.** One server test, `TestTimePassesAndNothingBreaks`, on `moduletest.New(t)`, in two parts; and the same walk on rendered screens, `newyear.test.tsx`, a `renderModule` test over `stubApi`.

Part one: nothing is run. The family's data is written in December; `env.Clock` is then moved to 2 January of the next year with no request in between.

| Check | Expect |
|---|---|
| `list-goals` | Every goal that was open is open, in the same container, with the same id |
| An open-ended weekly habit | Its streak is last year's count plus this week once this week's ask is met; the week that straddles 1 January is scored once |
| A goal by a date in the new year | The same standing as on 31 December |
| The `boards` table | No row was written; `GET /boards/goals` answers what it did |
| The reset | Not run; no row in `goal_resets`; every streak as above |

Part two: the tools.

| Step | Expect |
|---|---|
| A parent makes a new top container by the ordinary `create-goal-container` | It exists; nothing else changed |
| The old top container is put away with one goal kept going in the new one and one closed | One stamp; the kept goal keeps its id, entries and streak; the closed goal takes no entry |
| `get-goal-lookback` for the old year | The put-away tree under its old names, each goal as it stood |
| The clock moves on 31 days; the same look-back | Equal `containers` and `lines` |
| `list-goal-put-away` | The old container and the closed goal are both in it |
| `restore-goal-container` | The container and the goals still open in it are in `list-goal-containers` and `list-goals` again, so their tiles draw; the stored board is unchanged throughout |
| `create-goal-repeat` on a goal that had an end date | The repeat has the same `seriesId` and zero done; the old streak is carried |
| Fi's face session ticks a goal ask through `PUT /todos/goal/{id}/done` | One entry, Fi's, `origin` `todo` |
| `GET /calendar/events` as Fi, as Wren, as the wall | A due date is there for who may see the goal and for nobody else |

**The walk on screens.** `newyear.test.tsx` shows, as the wall, as Fi and as Alex, at the clocks the server test uses: the main board on 2 January untouched; the "Put away" sheet; the board after put-away (tiles gone, nothing rearranged); the put-away container's page (fixed, no log control); the "Put away" list; `/goals/back` for the old year; "Bring back" restoring the tiles where they sat; "Do this again" showing zero where the old tile sat with the streak carried; the reset page with a note saved. Each is asserted by what a user sees (`docs/testing.md`); no click-through harness and no browser test is added, and no agent stands in for the wall with a browser.

**The written walk.** In the pull request: for each line above, which test showed it and as which reader. What only eyes or a finger at the wall can judge is not asserted and not waited for; P6.9 appends it to phase 6's section of [wall-checks.md](wall-checks.md), each row with what to do and what to look for: whether a whole year's look-back reads and scrolls well in its `ScrollList`; how long a three-year look-back takes to appear on the wall device; whether the "Put away" sheet's rows and choices can be worked by finger; whether a put-away container's page reads as put away from across the room; whether the reset page can be read by a family around the wall, and stays up while they talk.

**Done.**

- `TestTimePassesAndNothingBreaks` and `newyear.test.tsx` pass on the phase branch.
- `git diff --stat goals/phase-05...goals/phase-06` shows no file outside the union of section 5.
- Phase 6's section of [wall-checks.md](wall-checks.md) is written. Nobody has to have tried it.
- `make check` is green on the phase branch. The pull request into `goals/phase-05` is open; phase 7 is cut from this branch without waiting for a merge.

## 5. Shared files in this phase

| File | Owner | Others |
|---|---|---|
| `internal/store/migrations/00031_goal_resets.sql`, `migrations.lock`, the round-trip seeder | P6.5 | Nobody. No other step adds a migration. |
| `internal/modules/modules.go` | P6.5 (the goals service handed to the year service) | P6.6, P6.7 and P6.8 touch only the goals entry's `Pages`: one `Page` added each by P6.6 and P6.7, one `Name` by P6.8. A conflict keeps every line, in the manifest's order |
| `internal/home/home.go`, `internal/home/todos.go` | P6.3 | Nobody |
| `internal/httpapi/routes_todos.go`, `internal/wire/shared.go` | P6.3 | Nobody |
| `internal/goals/queries.go` | P6.2 | P6.1 and P6.4 append at the end under `// P6.1: ...` and `// P6.4: ...`; P6.5 does not edit it |
| `internal/goals/service.go` | No owner this phase | P6.1 and P6.2 each append one line to `Routes`; P6.4 deletes the three stub methods; P6.3 changes the stub's `SetDone` signature (P6.4 rebases over it) |
| `internal/goals/series.go`, `routes_containers.go`, `routes_goals.go` | P6.2 | Nobody |
| `internal/goals/can.go`, `routes_entries.go`, `present.go`, `rollup.go` | Nobody | Called, not edited. A needed change is reported to the orchestrator. |
| `internal/wire/goals_lookback.go` / `goals_putaway.go` / `goals_reset.go` | P6.1 / P6.2 / P6.5 | One wire file per server step |
| `internal/wire/wire_test.go`, `web/src/test/wireFixtures.ts` | Append-only | P6.1, P6.2, P6.3, P6.5 |
| `web/src/lib/wire.ts`, `web/src/lib/routes.ts`, `api/openapi.json`, `docs/catalogue.json` | Generated | Regenerate after a rebase; never merge by hand |
| `web/src/modules/goals/module.ts` | Append-only | P6.6, P6.7, P6.8 |
| [wall-checks.md](wall-checks.md), phase 6's section | P6.9 | A web step with something only the wall can judge appends a row; rows are never rewritten |
| `web/src/modules/goals/widgets/summary.ts` | P6.8, for one `notices` line | Nobody |
| `web/src/modules/goals/ContainerPage.tsx`, `form/GoalSettings.tsx`, `ContainersAdmin.tsx`, `tiles/AllTile.tsx` | P6.7 | Nobody |
| `docs/api.md` | P6.3 | Nobody |
| `docs/goals/architecture/05`, `07`, `10` | The step whose correction it is (section 7.2) | Different sections; a conflict keeps both |

## 6. Exit check

The integration step is P6.9. A reviewer of the phase runs, on `goals/phase-06` (cut from `goals/phase-05`; rebased on `main` only once the owner has merged the phases below it):

1. `make db-up`, then `make check`. Green.
2. `go test ./internal/goals/ -run 'TestTimePassesAndNothingBreaks|TestLookBack|TestPutAway|TestDoAgain|TestThePutAwayListForgetsNothing' -count=1`, `go test ./internal/year/ -count=1`, `go test ./internal/httpapi/ -run 'Todo' -count=1`.
3. `make types openapi catalogue migrations-lock`, then `git status`: no diff.
4. `git diff --stat goals/phase-05...goals/phase-06` against section 5.
5. Reads the written walk and checks each line against a test by name.
6. Checks the corrections of section 7.2 are in the architecture docs, each with its line under "Build corrections".
7. Checks phase 6's section of [wall-checks.md](wall-checks.md) has its rows. The pull request into `goals/phase-05` is opened; the owner merges when they choose and tries the wall when they choose, and neither holds phase 7.

## 7. Risks and what is not verified

### 7.1 Risks

| Risk | Why it matters | What limits it |
|---|---|---|
| Which container a goal was in on a past day is rebuilt from `container_id` revisions alone | A container's own move is not kept as history, so a look-back shows the tree as it is today with goals placed as they were | Accepted in [02](../architecture/02-model.md). `TestLookBackListsAPutAwayContainerAsItStood` proves the put-away case, which cannot move afterwards. |
| The look-back scores every track of every overlapping goal on each read, with no limit on the range | A three-year range on the wall could be slow | `TestLookBackHasNoDayLimit` only proves it answers. How long one read takes on the wall device is a row of [wall-checks.md](wall-checks.md), not something P6.9 waits for; a slow read becomes a step, not a cache added in passing. |
| `score.Within` and `Track.Before` have not been used by any service before this phase | A gap in the kernel shows here first | P6.1 and P6.2 report it; a kernel change is its own step in this phase, reviewed against [03](../architecture/03-scoring.md). |
| Changing `TodoSource.SetDone` touches four services and four test fakes | A wide, shallow change in platform files | One step (P6.3), reviewed by itself, merged before P6.4 starts. |
| "The same entry a tile tap would" for an amount goal means the type's first quick-add | A to-do tick could log an amount nobody meant | Refused when the type has no quick-add. The owner may prefer amount asks not tickable at all; see 7.3. |
| A "Do this again" inside the put-away sheet is two requests | The second can fail after the first succeeded | The "Put away" list still offers it; nothing is lost. |
| Phase 7 may land before this phase (README section 3) | "Do this again" must then hand a goal's source to its repeat | Whichever of P6.2 and P7.4 lands second adds the hand-over and its test. |

### 7.2 Where the sources disagree, and what this document does

Each is a correction the named step makes under README section 6.6.

| # | Disagreement | This document | Corrected by |
|---|---|---|---|
| 5 | 07 says `put-away-goal-container`, `restore-goal-container` and `reopen-goal` first answer in phase 5; the build plan gives all three to P6.2 | Phase 5 builds them for a container with no open goal; P6.2 owns their handlers from here and completes them | Nothing to correct |
| 6 | The phase brief says that with Goals off both asks and dates are gone. On main `internal/calendar/service.go` asks every date contributor whatever its module's switch says, and 07 calls that the platform's own issue | P6.4 asserts the to-dos are gone and reports what the calendar does; it does not change `internal/calendar` | A platform step, if the owner wants it in this phase |
| 7 | 05 names `LookBackPage` and `ResetPage` only in passing | P6.6 and P6.8 specify them here and add a section each | P6.6, P6.8, in 05 |
| 8 | The old design proposed skips at the reset from another module's travel; 07 says that is not built | Not built | Nothing to correct |

`list-goal-put-away`, `GoalRepeatInput.containerId`, reset ticks as ordinary `create-goal-entry` calls, `get-goal-reset` reading any day, and a "Put away" list without archived goals are as 07 sections 2.2, 5.1, 5.3, 5.5 and 10 and 05 section 10 state them.

### 7.3 Calls made here that the owner has not seen

Each goes to [10-decisions.md](../architecture/10-decisions.md) when its step lands.

1. `home.Todo.OwnerIDs` as the way to say "these people, equally", with `PersonID` kept only to place the row.
2. `SetDone` gains a `personID` argument, and the platform hands it through without calling `kit.DoneBy` itself.
3. A to-do tick on an amount goal logs the type's first quick-add, and is refused when there is none.
4. The reset reviews the latest Monday-to-Sunday week that ends on or before the reset day.
5. `put-goal-reset` needs somebody signed in; a kid who is here may save a note.
6. A goal closed as missed reads "Ended in <month> · 9 of 12" when looking back and in the "Put away" list.
7. The default look-back range is the first dated live top container, otherwise this calendar year so far. A calendar year is offered as a quick pick because it is two dates, not because anything is kept by year.
8. The page title is "Weekly reset", not "Sunday reset": the day is the household's setting.

### 7.4 Not verified

- The phase documents for phases 3 to 5 did not exist when this was written. File names taken from them (`routes_containers.go`, `routes_goals.go`, `ContainerPage.tsx`, `form/GoalSettings.tsx`, `ContainersAdmin.tsx`, `tiles/AllTile.tsx`, `api/` hooks) come from 05 and 07 and may differ when those phases land.
- Whether phase 5 builds `reopen-goal` with `containerId`, and how much of `series.go` phase 3 fills, is not known; P6.2 completes whatever is missing.
- `Page`'s `stay` prop, `useAskWho`, `useHere`, `kit.DoneBy` and `Sight.Kept()` are new parts of phases 1 and 3; their final signatures are those phases'.
- How a contributed calendar event's `ID` must be formed was not checked beyond `internal/calendar/service.go` using `"feed-<id>"` for its own; P6.4 picks an id that cannot collide and says so.
- How a test runs one tick of a job (`docs/building-a-module.md` section 9 says "what a job does when the clock moves") was not traced to a helper.
- Whether `docs/sql.md` lets a package split its SQL across files is unchecked; the plan keeps one `queries.go` with one owner.
- That a `ScrollList` holding a whole look-back reads well on the wall is not checked; it is a row of [wall-checks.md](wall-checks.md) and the owner's first look.
- Which field tells `ContainerPage` that the reader may put a container away (P6.7 draws the action from the server's answer, never from a role) is phase 5's to name; P6.7 reads the code first.
- Whether `TestThePagesMatchTheFrontend` tolerates two tandem steps each adding a `Page`: it compares order, so the second to merge rebases, puts its `Page` where its route is, and runs `make catalogue` again.
- On the working tree today: `internal/goals/service.go` and `internal/year/service.go` are stubs; `web/src/modules/goals/ResetPage.tsx`, `resetFixtures.ts`, `YearPage.tsx`, `YearAdmin.tsx` and `yearStore.ts` exist over sample data; the manifest has `/goals/year` and `/goals/reset`, each with its `Page` in `internal/modules/modules.go` (`goals.page.year`, `goals.page.reset`); `household_settings.reset_weekday` exists (`store.Settings.ResetWeekday`) and nothing reads it for a job; `store.WorkerStateGet` and `WorkerStateSet`, `kit.Raise`, `kit.Clear`, `kit.Record`, `kit.Count`, `home.LocalNow`, `kit.SeesAs` and `store.BoardDelete` exist. Everything else named in section 4 is new.
