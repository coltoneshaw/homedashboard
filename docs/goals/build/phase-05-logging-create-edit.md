# Phase 5. Logging, create and edit

> **Historical, frozen 26 Dec 2026.** Kept as written and no longer updated. Goals was built in slices on main instead of these phases. The code and [10-decisions.md](../architecture/10-decisions.md) section 9 are the truth.

Status: a plan. Nothing here is built. This document is about the work: who builds what, in which files, in what order, and how it is proved. The design is in [../architecture/](../architecture/); where this document and an architecture doc disagree, the architecture doc wins and this one is corrected ([README.md](README.md), section 6.6).

Everything marked **new** does not exist on the working tree at `2a4d11b` (this plan was written at `27fb4b5`; what main changed since is said where it matters: migrations end at `00028`, so this phase's is `00030`; arranging a board is the server's answer and no Goals write decides it). Round 12 replaced excuses with skips and time away, both a parent's, both built here (P5.1, P5.5, P5.8, P5.9). Everything this phase relies on from phases 1 to 4 is also absent from main today and is named as those phases' documents name it.

## 1. Goal of the phase

The family can make containers and goals, log as whoever is here, edit and remove hand entries with every edit recorded, change a goal with dated revisions, skip a week or set time away, and manage all of it in Admin. Only the five built-in, hand-logged types exist (count, habit, measure, checklist, countdown); a module's offers arrive in phase 7.

When the phase ends:

| Exists | Where |
|---|---|
| `00030_goal_changes.sql`: `goal_revisions`, `goal_skips`, `goal_entry_edits` | `internal/store/migrations` |
| Every write of Goals core except put-away with open goals, do again, the reset and sources | `internal/goals/routes_entries.go`, `routes_containers.go`, `routes_goals.go` (all **new**) |
| The two entry rules, `mayLog` and `mayChangeEntry` | `internal/goals/can.go` (**new**) |
| `kit.Show` and `store.VisibilityPutTx` (platform part S3) | `internal/kit/sight.go`, `internal/store/visibility.go` |
| Log controls on four widgets; edit, remove, "Record for" and the record of edits on a fifth | `web/src/modules/goals` |
| The first-container control, the container form, the goal form, goal settings | `web/src/modules/goals/form/` |
| Admin sections `goals` and `containers`, and the Goals settings form | `web/src/modules/goals` |

Round 11 rules this phase must hold. Each is tested by name in the step that builds it.

| Rule | Held by |
|---|---|
| Any hand entry can be edited or removed at any time by the person it is for, whoever entered it, or a parent | P5.3, `mayChangeEntry` |
| Every edit is recorded as rows in Goals with plain columns: what it was, what it became, who, when | P5.1 (`goal_entry_edits`), P5.3 |
| A household entry is logged by whoever is here and credits the household, never the logger | P5.3 |
| Owners of a shared goal are equal | P5.3, P5.4 |
| Catch-up is a per-goal switch, off by default, shown and accepted only for amounts | P5.4, P5.7 |
| "Skip this week" is a parent's action on the goal's page and skips one window, past, running or to come; "Time away" is a parent's action for one person or the household and pauses every goal of theirs at once; both are recorded and can be undone (round 12) | P5.1, P5.5, P5.8, P5.9 |
| First run is empty, with a way to add the first container; no fixed three | P5.7 |
| "Who sees it" is the maker's choice for every goal alike, written in the creating transaction, with no rule by type | P5.2, P5.4, P5.7 |
| A parent types their PIN and then sees everything | Already the platform's; P5.6 adds no second gate |
| A bare screen is refused: "Tap your face first." | P5.3 (through `kit.DoneBy`) |
| A parent is never another parent without that parent's PIN | P5.3, P5.6 |

## 2. Depends on

| Needs | From | Why |
|---|---|---|
| Phase 4, its exit check passed. `goals/phase-05` is cut from `goals/phase-04` and its pull request targets it; nothing waits for the owner to merge ([README.md](README.md), section 6.2) | [phase-04-widgets-and-boards.md](phase-04-widgets-and-boards.md) | The widgets, boards and data hooks this phase adds controls to |
| Phase 1's people lane: `start-face-session`, `kit.DoneBy`, `useHere`, `useAskWho`, `PersonGate`, `useIdle` | P1.12 to P1.15 | Who is here, and whose name goes on an entry |
| Phase 1's `Figure`, `ScrollList`, the many-choice `Form` field | P1.8, P1.10, P1.11 | Forms and lists drawn here |
| Phase 2's `types.Registry`, `types.Pace`, `types.CanBecome`, `score.Validate` | P2.2 to P2.4 | Validation of a stated goal; "Keep pace by" |
| Phase 3's `00029_goals.sql`, `queries.go`, `service.go`, `things.go`, `present.go`, `settings.go`, `seed.go`, the read routes and read wire types | P3.1 to P3.5 | Everything written here is read back through them |

Documents every step reads first: `CLAUDE.md`, [README.md](README.md), this file.

| Design | Document |
|---|---|
| Tables, entries, revisions, the editing rules, the entry-edit record, skips, the write-transaction rules | [../architecture/02-model.md](../architecture/02-model.md) |
| Skips, catch-up, edits and scoring an earlier day, thresholds | [../architecture/03-scoring.md](../architecture/03-scoring.md), sections 9, 11, 12, 13 |
| The form, the log controls, the widget catalog | [../architecture/05-widgets-and-boards.md](../architecture/05-widgets-and-boards.md), sections 4, 11, 12 |
| Who is here, whose name goes on an entry, who sees what | [../architecture/06-people-and-visibility.md](../architecture/06-people-and-visibility.md), sections 2, 3, 4, 7 |
| Endpoints, wire types, events, settings, Admin, tests | [../architecture/07-backend-and-api.md](../architecture/07-backend-and-api.md), sections 4 to 7, 10 to 12, 15, 16 |
| Platform parts P2, P3, S3 | [../architecture/08-shared-platform.md](../architecture/08-shared-platform.md) |
| Repo schemes | `docs/api.md`, `docs/sql.md`, `docs/visibility.md`, `docs/testing.md`, `docs/building-a-module.md`, `web/src/shared/ds/README.md` |

## 3. Lanes

```
contract   P5.1 migration, queries, wire ----+----> P5.3 entries (server) ---------> P5.6 logging (web) ----------+
                                             |                                                                    |
shared     P5.2 kit.Show (alongside) --------+----> P5.4 containers + create ---+--> P5.7 forms (web) --+         |
           (tandem with P5.1)                |      (tandem with P5.3)          |                       v         |
                                             |                                  +--> P5.5 change a goal --> P5.8 goal settings (web)
                                             |                                              |                     |
                                             |                                              +--> P5.5b tracking change (server)
                                             |                                              +--> P5.9 Admin (web) |
                                             |                                                   (tandem with     |
                                             |                                                    P5.7, P5.8)     v
exit                                                                                                    P5.10 journeys, wall list
```

| Step | Depends on | Runs with |
|---|---|---|
| P5.1 contract | Nothing in this phase | P5.2 |
| P5.2 `kit.Show`, shared (alongside) | Nothing in this phase | P5.1 |
| P5.3 entries, server | P5.1 | P5.4, P5.5 |
| P5.4 containers and making a goal, server | P5.1, P5.2 | P5.3 |
| P5.5 changing a goal, server | P5.4 | P5.3, P5.6, P5.7 |
| P5.5b the tracking change, server | P5.5 | P5.6, P5.7, P5.8, P5.9 |
| P5.6 logging, web | P5.3 | P5.4, P5.5, P5.5b, P5.7, P5.8, P5.9 |
| P5.7 forms, web | P5.4 | P5.5, P5.5b, P5.6, P5.9 |
| P5.8 goal settings, web | P5.5, P5.7 | P5.5b, P5.6, P5.9 |
| P5.9 Admin, web | P5.5 | P5.5b, P5.6, P5.7, P5.8 |
| P5.10 exit | All of the above | Nothing |

At most four agents work at once: P5.3 with P5.4 on the server, then P5.5 with P5.6 and P5.7, then P5.5b with P5.8 and P5.9 while P5.6 finishes.

## 4. The steps

Conventions for every server step, so they are not repeated below:

- An operation is `kit.Op(id, method, path, summary, "Goals", capability, ...)` with validation tags on its wire struct. A handler ends in `kit.Fail(ctx, s.deps.Log, err)` and never writes a status code. It says no with `kit.Refuse` (409), `kit.Invalid` (422), `kit.When`, `home.ErrForbidden` (403) or `store.ErrNotFound` (404).
- Every write handler asks `kit.Sees(ctx, s.deps.DB)` first and answers 404 for a goal, entry or container that does not exist or that the caller may not see, before any 403, 409 or 422 can say it exists. This is what lets `TestEveryOperationEnforcesItsCapability` pass with nothing added to `forbiddenInHandler` (`internal/httpapi/auth_test.go`).
- Writes that belong together run in one `s.deps.DB.InTx`. Every query takes the caller's `ctx` and a bound time from `s.deps.Clock.Now()`. No `context.Background()`.
- No sentence, log line or error carries a value, a title or a name. `quantity.Quantity` cannot be printed; do not call `quantity.Reveal` outside `present.go`.
- Each step registers its operations from one function in its own file and adds one line to `Routes` in `service.go`.
- After a route or wire change: `make types`, `make openapi`, commit `web/src/lib/wire.ts`, `web/src/lib/routes.ts` and `api/openapi.json` in the same change.
- Go tests start with `t.Parallel()`, run through HTTP on `moduletest.New(t)`, and use the made-up family from the platform seed, called here Alex and Jo (parents, with PINs) and Fi and Wren (kids, no PINs).

Sentences the phase's refusals use. The words are fixed here so server tests and screen tests agree; a step that needs another adds it to this table in the same change.

| When | Status | Sentence |
|---|---|---|
| A screen with nobody signed in logs or changes an entry | 409 | "Tap your face first." (the platform's, from `kit.DoneBy`) |
| A proxy sign-in with no linked person logs | 409 | "Link this sign-in to a person in Admin to log." (the platform's, from `kit.DoneBy`) |
| A parent names the other parent on a shared or household track | 409 | "They log this one themselves." |
| An entry on a goal that is put away | 409 | "This goal is put away. Bring it back to log on it." |
| An entry dated before the goal's start | 422 | "That day is before this goal started." |
| An entry dated after today | 422 | "That day has not come yet." |
| A value with more decimal places than the goal shows | 422 | "Use no more decimal places than this goal shows." |
| An edit that would change whose entry it is, or its step | 422 | "Remove it and log it again." |
| An entry on a goal with more than one track that names no track and no person who holds one | 422 | "Say whose number this is." |
| An entry on a goal of steps that names no step, or a step that is not on the goal or was removed | 422 | "Pick a step on this list." |
| An entry that names a step on a goal that has no steps | 422 | "This goal has no steps to tick." |
| An entry on a goal whose type takes no hand entry | 422 | "There is nothing to log on this goal." |
| An entry's detail that is not an object, or is over 1 KiB | 422 | "Keep the details short." |
| An edit that moves a tick onto a day that already has one | 409 | "That day already has one." |
| An edit or removal of an entry that was already removed | 409 | "That one was removed." |
| An edit or removal of an entry that was copied from a source | 409 | "This one was not logged by hand." |
| A container under one that is put away | 409 | "That one is put away." |
| Putting away a container with an open goal inside | 422 | "Close or move what is still running in here first." |
| A fifth level | 409 | "Containers go four deep at most." |
| A container moved into itself | 409 | "A container cannot go inside itself." |
| A delete of a container or goal that was used | 409 | "This has been used. Put it away instead." |
| A move that shows more to the bare wall, without the acceptance flag | 409 | "Moving this shows it to everyone. Move it anyway?" |
| A type that is not in the catalog | 409 | "That kind of goal is not available right now." |
| The catch-up switch on a goal that cannot use it | 422 | "Only an amount that adds up in a week or a month can be caught up." |
| A tracking change that leaves entries with no owner to go to, with no choice sent | 422 | "Some entries belong to nobody on this goal. Say where they go." (followed by their count and nothing else) |
| A change that needs a replacement | 422 | "That changes what kind of goal this is. Use \"Change what kind of goal this is\"." |
| A goal that already has a live goal after it | 409 | "This goal already carries on as another." |

### P5.1 The contract: migration, queries, write wire types

**Inputs.** [02](../architecture/02-model.md) (the three tables, the editing rules); [07](../architecture/07-backend-and-api.md), sections 2.2, 10, 13, 14; `docs/sql.md`; `docs/api.md`, section on wire types.

**Depends on.** Nothing in this phase. **Runs with.** P5.2.

**Owns.**

- `internal/store/migrations/00030_goal_changes.sql` (**new**), and its `registerRoundTrip` seeder in `internal/store` (in the test file phase 3 made for `00029`, or a new one beside it).
- `internal/goals/queries.go`, `internal/goals/service.go`, `internal/goals/seed.go`, and `internal/goals/present.go` until this step merges (P5.3 owns `present.go` after it).
- `internal/wire/goals_write.go` (**new**; the file name is this plan's).
- `internal/goals/skips.go` and `skips_test.go` (**new**): which stored rows apply to a track.

**May append to.** `internal/store/migrations/migrations.lock` (by `make migrations-lock`), `internal/wire/wire_test.go`, `web/src/test/wireFixtures.ts`, `web/src/lib/wire.ts` and `api/openapi.json` (generated), [10-decisions.md](../architecture/10-decisions.md) "Build corrections".

**Must not touch.** `00029_goals.sql` (shipped; `TestShippedMigrationsNeverChange`). Any route file. `internal/kit`, `internal/store/visibility.go` (P5.2). `internal/goals/score`, `internal/goals/types`.

**Builds.**

1. **The migration.** The columns and constraints are 02's; if 02 differs from the sketch below, 02 wins. The sketch exists so the step is buildable if 02 is thin, and it already follows `scheme_test.go`: values are `BIGINT ..._milli`, a person column ends `_id` and `REFERENCES people`, every `TEXT` has a `CHECK`, `created_at` is `NOT NULL` with no default, and a row that never changes has no `updated_at`.

   | Table | Columns | Constraints |
   |---|---|---|
   | `goal_revisions` (written once) | `id`; `goal_id` -> `goals` `ON DELETE CASCADE`; `track_id` NULL -> `goal_tracks` `ON DELETE CASCADE`; `field`; `old_milli`, `new_milli`; `old_mask`, `new_mask`; `old_date`, `new_date`; `old_text`, `new_text`; `old_container_id`, `new_container_id` -> `goal_containers` (no `ON DELETE`: a container named by a revision cannot be deleted); `effective_on`; `reason`; `changed_by_id` NULL -> `people` `ON DELETE SET NULL`; `created_at` | `field IN ('target_milli','start_milli','floor_milli','start_on','due_on','period','weekdays','frame','rhythm','is_catch_up','type_key','tracking','container_id')`; each old/new pair is non-null only for the fields it belongs to; `container_id` rows have both containers; the `rhythm`, `period`, `frame` and `tracking` rows hold only listed values; an `is_catch_up` row holds `old_text` and `new_text` in `('on','off')`; masks 1 to 127; `reason` 1 to 300 characters; `old_text` and `new_text` at most 64 characters, so that they hold an offered type key ([04](../architecture/04-plugin-seam.md), section 5) |
   | `goal_skips` (added or removed, never changed) | `id`; `goal_id` NULL -> `goals` `ON DELETE CASCADE` (NULL: time away, which is for every goal); `person_id` NULL -> `people` `ON DELETE CASCADE` (NULL: everyone on the goal; for time away, the household); `from_on`; `to_on`; `kind` (default `skip`); `reason`; `created_by_id` NULL -> `people` `ON DELETE SET NULL`; `created_at` | `to_on >= from_on`; `kind IN ('skip','away','paused')`; `kind <> 'skip' OR goal_id IS NOT NULL`; `kind <> 'away' OR goal_id IS NULL`; `kind <> 'paused' OR (goal_id IS NOT NULL AND created_by_id IS NULL)`; `reason` at most 80 characters; indexes `goal_skips_goal_idx (goal_id, from_on)` and `goal_skips_away_idx (from_on) WHERE goal_id IS NULL` (if the scheme test refuses a partial index, drop the `WHERE` and correct 02) |
   | `goal_entry_edits` (written once) | `id`; `entry_id` NOT NULL -> `goal_entries` `ON DELETE CASCADE`; `action`; `old_on_date`, `new_on_date` (DATE NULL); `old_value_milli`, `new_value_milli` (BIGINT NULL); `old_note`, `new_note` (TEXT NULL); `old_detail`, `new_detail` (JSONB NULL); `changed_by_id` NULL -> `people` `ON DELETE SET NULL` (NULL for a supersede, and for a restore a job made); `created_at` | `action IN ('edit','remove','restore','supersede')`; each note at most 200 characters; each detail a JSON object of at most 1024 bytes (`jsonb_typeof(...) = 'object' AND pg_column_size(...) <= 1024`); `num_nonnulls` of the eight old/new columns `= CASE WHEN action = 'edit' THEN 8 ELSE 0 END`: all eight are set for an `edit` and all eight are NULL for a `remove`, a `restore` and a `supersede`, which hold who and when only; index `goal_entry_edits_entry_idx (entry_id, id)` |

   - `restore` and `supersede` are written by nothing in this phase; phase 7 writes them (a fed entry that supersedes a matching hand entry, and that hand entry coming back). Both are in the CHECK now so that `00032` need not widen it.
   - `paused` is written by nothing in this phase; phase 7 writes it.
   - What a removal took away is not copied into the record: the voided entry row is kept and still holds its day, value, note and detail.
   - The Down drops the three tables in reverse order and runs with rows present.
   - The round-trip seeder inserts one row into each new table (a revision of `target_milli`, a skip of kind `skip` with a person, an edit of action `edit` with all eight old/new columns set), reusing the rows the `00029` seeder made. `TestMigrationsRollAllTheWayDown` fails on a table the seeder left empty.
   - `make migrations-lock`.

2. **Queries**, at the end of `queries.go` under one comment per table, in the scheme of `docs/sql.md`: a row type, a `...Columns` constant, a `scan...(store.Row)`, then one unexported function per query taking `(ctx, q store.Querier, ..., at time.Time)`. Named verb then thing. Every list has an `ORDER BY` ending in `id`. A write returns the row it wrote.

   | For | Functions (add those phase 3 did not already write) |
   |---|---|
   | Revisions | `createRevision`, `listRevisions(goalIDs)` |
   | Skips and time away (one table) | `createSkip`, `getSkip`, `listSkips(goalIDs)` (kinds `skip` and `paused`), `deleteSkip`, `findSameSkip(goalID, personID, fromOn, toOn)`; `createAway`, `getAway`, `listAway()` (every `away` row), `deleteAway`, `findOverlappingAway(personID, fromOn, toOn)` |
   | Entry edits | `createEntryEdit`, `listEntryEdits(entryID)`, `listEditedEntryIDs(entryIDs)` |
   | Entries | `createEntry`, `getEntry`, `findLiveTick(trackID, on)`, `findLiveStepTick(trackID, stepID)`, `updateEntry` (value, day, note, detail), `voidEntry`, `countEntries(goalID)` (live and voided) |
   | Containers | `createContainer`, `updateContainer`, `nextContainerSortOrder(parentID)`, `listContainersUnder(id)`, `setContainerDepths`, `deleteContainer`, `setContainerPutAway`, `clearContainerPutAway`, `countOpenGoalsUnder(id)` |
   | Goals | `createGoal`, `updateGoal`, `createGoalPerson`, `setGoalPersonLeft`, `createTrack`, `updateTrack`, `endTrack`, `reopenTrack`, `createStep`, `updateStep`, `removeStep`, `setGoalOutcome`, `clearGoalOutcome`, `setGoalArchived`, `setGoalStreakFrom`, `deleteGoal`, `moveEntriesToTrack`, `countUnownedEntries(trackID, ownerIDs)` |

   This is the contract the server steps call. A server step that needs a query not listed reports it; the orchestrator moves it here or lets the step append under a comment naming itself ([README.md](README.md), section 5.2).

3. **The reads learn the new tables.** Phase 3 scored every goal with no revisions and no skips, because their tables did not exist. In `service.go` and `present.go`:
   - `score.Score` is now handed the goal's revisions and the skips that apply to each track ([03](../architecture/03-scoring.md), sections 11 and 13), loaded with `listRevisions`, `listSkips` and `listAway` for all goals of a read in three queries, never one per goal;
   - one function, `skipsFor(g goalRow, t trackRow, owners []int64, d score.Definition, skips []skipRow, away []skipRow) []score.Skip` in **new** `internal/goals/skips.go`, is the only place the kernel's list is made ([02](../architecture/02-model.md), section 10): the goal's `skip` and `paused` rows whose person is the track's or empty, as stored; for one person's track, that person's time away and the household's; for a shared track with named owners, the household's and the days on which every owner is away (the intersection of the owners' ranges); for the household's track, the household's only. Each run of time away goes through `score.Away(d, from, to)` before it joins the list;
   - `GoalDetail.revisions` and `GoalDetail.skips` are filled;
   - `GoalEntry.isEdited` is true for an entry that has at least one edit row (`listEditedEntryIDs`).

4. **Helpers the server steps share**, in `service.go`: `findGoal(ctx, q, sight, id)`, `findContainer(ctx, q, sight, id)` and `findEntry(ctx, q, sight, id)` (the entry with its goal and track), each answering `store.ErrNotFound` for a missing or unseen thing; `bareWall(ctx)`, the `kit.SeesAs` sight for `auth.Principal{Kind: auth.KindDevice}`, used by the move check and by an event's data. Keep any of these phase 3 already wrote.

5. **Wire types**, in `internal/wire/goals_write.go`, each with a doc comment, validation tags, `tstype` for every `enum`, a line in `wire_test.go` and a builder in `wireFixtures.ts`. Field lists are [07](../architecture/07-backend-and-api.md), section 10.

   | Type | Notes for this phase |
   |---|---|
   | `GoalInput` | Without `picked`; phase 7's contract step adds it. `isCatchUp` defaults to false. `reason` 1 to 300, `effectiveOn` a date, `isStreakKept`, `isSeenByMoreAccepted` are read only on a change; `seenBy` only on a create. `aggregate` (`enum: latest,best`), `isStepsOrdered` and `unit` (`GoalUnit`) are read only where the type leaves them to the parent, and are refused (422) on a change, which needs a replacement. Two fields are read only on a change of `tracking` from shared to each (P5.5b): `unownedEntries` (`enum: give,leave`, optional) and `unownedToPersonId` (required with `give`, refused otherwise; a current owner), as 07 section 10.2 lists |
   | `GoalSeenBy` | `audience` (`enum: everyone,parents,people`), `personIds` |
   | `GoalEntryInput` | `trackId`, `stepId`, `valueMilli`, `on`, `personId`, `note` (at most 200), `detail`, `via` (`enum: hand,reset`) |
   | `GoalOutcomeInput` | `outcome` (`enum: reached,missed,dropped`) |
   | `GoalContainerInput` | `name` 1 to 60, `note` at most 2000, `startOn`, `endOn`, `parentId`, `sortOrder`, `isSeenByMoreAccepted`; on create only `goals` (at most 20 `GoalInput`; the cap is this plan's) and `seenBy` |
   | `GoalContainerPutAwayInput` | `goals`; in this phase the server accepts it only empty |
   | `GoalSkipInput` | `goalId`, `personId` (optional), `on` (a day inside the window to skip), `reason` (at most 80) |
   | `GoalAwayInput` | `personId` (optional; left out, the household), `fromOn`, `toOn`, `reason` (at most 80) |
   | `GoalSkip` (`id`, `goalId`, `personId`, `fromOn`, `toOn`, `kind` `enum: skip,paused`, `reason`, `createdById`, `createdAt`), `GoalSkipList`, `GoalAway` (`id`, `personId`, `fromOn`, `toOn`, `reason`, `createdById`, `createdAt`), `GoalAwayList` | Read types whose routes first answer in this phase |
   | `GoalPaceOffer`, `GoalEntryEdit`, `GoalEntryEditList` | Read types whose routes first answer in this phase. Write them here unless P3.3 already did |

   Fields of 07, section 10 that this step is the first to write:
   - `GoalEntryEdit` is as 07 section 10.1 lists it: `at`, `byId`, `kind` (`enum: changed,removed,restored,superseded`, the wire words for the stored `goal_entry_edits.action` values `edit`, `remove`, `restore`, `supersede`), and old and new `on`, `valueMilli`, `note` and `detail`, sent only for `changed`. `present.go` maps the stored action to the kind.
   - `GoalPaceOffer.canCatchUp`: whether the goal as stated may show the catch-up switch. The type allowing it is not enough (a count by a date adds up and needs none), and the form may work nothing out.
   - `GoalDetail.seenBy` (`GoalSeenBy`), sent only to a reader who may manage the goal, so the goal's settings can say in words who sees it. It is worked out with `kit.SeesAs` for the bare wall and for each kid, and reads no rule.

6. **The seed** gains what 07, section 14 lists for this phase: one hand entry with two recorded edits, one goal with a target revision dated mid-life, one skipped week (kind `skip`), and one week of time away for one kid (kind `away`). Made-up values only.

**Tests.**

| Test | Proves |
|---|---|
| `TestGoalChangesRefuseBadRows` (`internal/goals`, `storetest.Open`) | One refusal per CHECK: a revision whose value columns do not match its field; a skip that ends before it starts; a row of kind `skip` with no goal; a row of kind `away` with a goal; a `paused` skip with no goal, and one with a `created_by_id`; an edit row of action `remove` with any old/new column set; an edit row of action `edit` with one of the eight missing; a revision of `is_catch_up` whose text is not `on` or `off`; a note over its length |
| `TestARevisionIsReadBackInForce` | A goal seeded with a target revision reads through `get-goal` with the revision listed, and a day before `effective_on` scores against the old target |
| `TestASkippedWeekHasItsOwnMark` | A seeded skip turns a missed week into `skipped` in the record read through HTTP |
| `TestWhichSkipsApplyToATrack` (`skips_test.go`, no HTTP) | `skipsFor` for each row of 02 section 10's table: one person's track takes the goal's skips for them and for everyone, their time away and the household's, and not a sibling's; a shared track takes a day only when every owner is away; the household's track takes only the household's time away; a week of time away reaches Monday to Sunday for a weekly goal and stays seven days for a monthly one |
| `TestAnEditedEntrySaysSo` | `isEdited` is true only on the seeded entry that has edit rows |
| Platform tests | `TestEveryTableFollowsTheScheme`, `TestEveryQueryGoesThroughTheHelpers`, `TestMigrationsRollAllTheWayDown`, `TestShippedMigrationsNeverChange`, `TestEnumTagsAgree`, `TestFoundationTypesHaveSchemas`, `TestOpenAPIDocumentIsCommitted` pass |

**Done.**

- `make migrate` on a fresh database applies `00030`; `goose down` to `00029` and up again works with seeded rows.
- No route was added; `web/src/lib/routes.ts` is unchanged; `wire.ts` holds every type above.
- The three read tests of phase 3 (the seeded tree at three clocks) still pass with revisions and skips loaded.
- `make check` is green.

### P5.2 `kit.Show`: a new thing's first rule (shared, alongside)

This is platform part S3. It names no goal.

**Inputs.** [08](../architecture/08-shared-platform.md), S3 and section 8; [06](../architecture/06-people-and-visibility.md), section 4.3; `docs/visibility.md`; `internal/kit/sight.go`; `internal/store/visibility.go`.

**Depends on.** Nothing in this phase. **Runs with.** P5.1.

**Owns.** `internal/kit/sight.go`, `internal/kit/sight_test.go` (**new** if absent), `internal/store/visibility.go`, `internal/store/visibility_test.go`, the `kit.Show` paragraph of `docs/visibility.md`.

**May append to.** `docs/building-a-module.md` (one paragraph where a create is shown).

**Must not touch.** Anything under `internal/goals`. The Admin visibility route. `visibility_rules` gets no migration.

**Builds.**

1. `store.VisibilityPutTx`: the body of today's `VisibilityPut` (upsert the rule, clear its people, insert the people named for `AudiencePeople`) taking a `store.Tx`. `VisibilityPut` becomes one `InTx` around it, so there is one copy of the SQL. Main binds `db.Now()` inside `VisibilityPut`; read `store.Tx` to see how a transaction gets the clock's time and keep to that.
2. `kit.Show`:

   ```go
   // Show writes a new thing's first rule inside the transaction that makes the
   // thing, so no reader sees it between the create and the rule. It writes and
   // never reads. Changing a rule afterwards is Admin's.
   func Show(ctx context.Context, tx store.Tx, thing, audience string, personIDs []int64) error
   ```

   - `audience` is one of `store.AudienceEveryone`, `AudiencePeople`, `AudienceParents`; anything else is `kit.Invalid`.
   - `AudiencePeople` with no person is `kit.Invalid`. A person who does not exist surfaces as `store.ErrReferenced`; the caller gives it a sentence with `kit.When`.
   - The error wraps with `%w` and the prefix `kit: show`.
3. `docs/visibility.md`: a module that asks "Who sees it" on a create calls `kit.Show` in the create's transaction; a module still never reads a rule.

**Tests.**

| Test | Proves |
|---|---|
| `TestShowWritesTheRuleWithTheThing` (`internal/kit`, `storetest.Open`) | Inside one `InTx`, `Show(thing, parents)` then commit: `kit.SeesAs` for a device principal answers `Can(true, thing) == false`, and for a parent true. With `people` naming Fi: true for Fi's principal, false for Wren's and for the device |
| `TestAFailedCreateLeavesNoRule` | An `InTx` that calls `Show` and then returns an error leaves `VisibilityList` without the rule |
| `TestShowRefusesWhatIsNotAnAudience` | An unknown audience and `people` with nobody are 422-shaped errors; an unknown person is `store.ErrReferenced` |
| `internal/store/visibility_test.go`, existing cases | `VisibilityPut` behaves as before |

The end-to-end form of 08's first test (a parents-only thing absent from a device's list in a read made between the create and anything else) needs a module that creates things; P5.4 writes it as `TestANewThingIsNeverSeenByTheWrongReader`.

**Done.**

- No file under `internal/goals` or `web/` changed.
- `grep -r visibility_rules internal --include=*.go` still finds only `internal/store`.
- `make check` is green.

### P5.3 Entries on the server

**Inputs.** [06](../architecture/06-people-and-visibility.md), sections 2.10, 3 and 7; [07](../architecture/07-backend-and-api.md), sections 5.2, 6.3, 7, 12.3; [02](../architecture/02-model.md) (entries, the entry-edit record); [08](../architecture/08-shared-platform.md), P2; `docs/building-a-module.md` (a rule that returns `home.ErrForbidden`).

**Depends on.** P5.1. **Runs with.** P5.4, P5.5.

**Owns.** `internal/goals/can.go`, `internal/goals/routes_entries.go`, `internal/goals/entries_test.go`, `internal/goals/can_test.go` (all **new**); `internal/goals/present.go` from the moment P5.1 has merged (the `can` fields only).

**May append to.** `Routes` in `service.go` (one line, `s.entryRoutes(api)`); `queries.go` only under the rule of P5.1, item 2; generated files.

**Must not touch.** `routes_containers.go`, `routes_goals.go`, `rules.go` (P5.4, P5.5). `internal/kit/who.go`: `kit.DoneBy` and `kit.ActFor` are used as they stand. `internal/httpapi/auth_test.go`: nothing is added to `forbiddenInHandler`.

**Builds.**

1. **`can.go`.** Two rules; who sees a goal is not one of them.

   ```go
   // mayLog answers who an entry on this track is for and who entered it, or
   // why the caller may not log it.
   func (s *Service) mayLog(ctx context.Context, g goalRow, t trackRow, step *stepRow, personID int64) (doneBy, enteredBy int64, err error)

   // mayChangeEntry answers who is changing a hand entry, or why they may not.
   func (s *Service) mayChangeEntry(ctx context.Context, g goalRow, e entryRow, personID int64) (changedBy int64, err error)
   ```

   `mayLog`, in order, numbered as [07](../architecture/07-backend-and-api.md), section 6.3 numbers them:

   | # | Check | No is |
   |---|---|---|
   | 1 | The goal is one the caller may see. The caller has done this before `mayLog` runs (`findGoal`) | 404 |
   | 2 | `kit.DoneBy(ctx, s.deps.DB, personID)` | Its own refusal: a bare screen, "Tap your face first."; a sign-in linked to no person, "Link this sign-in to a person in Admin to log."; a token, `home.ErrForbidden` |
   | 3 | `kit.ActFor(ctx, doneBy)` | `home.ErrForbidden` |
   | 4 | The doer may hold this number: their own track; the shared track of a goal they own; a household track (everyone). A parent names the other parent only on that parent's own track | `home.ErrForbidden`; for a parent naming the other parent on a shared or household track, `kit.Refuse("They log this one themselves.")` |
   | 5 | A gate step takes a parent | `home.ErrForbidden` |
   | 6 | The goal's type takes hand entries (`types.Registry.For(...)`; every built-in does) | `home.ErrForbidden` |

   - A parent naming a kid passes check 4 when that kid may hold the number. This one case covers acting for a kid and a tap on a kid's own row; the server cannot tell them apart and need not.
   - Owners of a shared goal are equal. No check reads the order of owners.
   - `mayLog` reads nothing about PINs and never sees a 423. Kid lock answers in the middleware before the handler runs.

   `mayChangeEntry`: the caller is read as in check 2. Then it is allowed when the signed-in person is a parent, or the entry's `person_id` is the doer, or the entry's `recorded_by_id` is the signed-in person. A household entry has no `person_id`, so it is whoever entered it or a parent. An entry whose `origin` is not `hand`, `todo` or `reset` is `kit.Refuse` (409) whoever asks; no such entry exists until phase 7, and the rule is written now so phase 7 adds no branch. `changedBy` is the signed-in person.

2. **`create-goal-entry`**, `POST /goals/{id}/entries`, `auth.CapWall`, `kit.Tells("goal.logged", "goals", "todos")`, body `GoalEntryInput`, answers `GoalEntry`.

   | Step | Behavior |
   |---|---|
   | Find | `findGoal`; 404 when missing or unseen |
   | Track | `trackId` when sent, and it must be a live track of this goal (404 otherwise). Left out: the goal's one live track when it has one; on an `each` goal, the track of the person named, or of whoever is signed in; otherwise 422 |
   | Step | `stepId` must be a live step of this goal; a `steps` goal needs one, any other shape refuses one (422) |
   | Rule | `mayLog` |
   | State | A closed or archived goal: 409. `on` defaults to today in the household's zone; before `start_on`: 422; after today: 422 (this plan's call) |
   | Value | Whole thousandths. A tick or a step is 1000 whatever is sent. An amount or a reading must be a multiple of `10^(3 - decimals)`, or 422. A date goal has no track and so no entry: 422 |
   | The same tick twice | For a type logged by tick, a live entry on that track and day already exists; for a step, a live entry on that track and step: write nothing and answer the entry that exists. It never un-ticks. The operation keeps its one status |
   | Write | `person_id`: the doer; NULL on a household track. `recorded_by_id`: `enteredBy`. `origin`: `hand`, or `reset` when `via` says so. One insert, no edit row |
   | Data for webhooks | `kit.Says(ctx, {goalId, trackId, on})` only when `bareWall` may see the goal. Never a value |

3. **`update-goal-entry`**, `PUT /goal-entries/{id}`, `auth.CapWall`, same `Tells`, body `GoalEntryInput`, answers `GoalEntry`.
   - `findEntry` (404), then `mayChangeEntry` with the body's `personId`.
   - Only `valueMilli`, `on`, `note` and `detail` change. A body whose `trackId` or `stepId` differs from the entry's is 422, "Remove it and log it again." `via` is ignored.
   - The value and day rules of `create-goal-entry` apply. Moving a tick onto a day that already holds a live tick on the track is `kit.Refuse` (409).
   - A goal that is closed or archived refuses the change (409). This is this plan's reading of "at any time": the limit that was lifted is same-day-only, and a put-away goal reads as it stood until a parent brings it back.
   - In one transaction: `updateEntry`, then `createEntryEdit` with action `edit`, the entry's day, value, note and detail before and after (all eight columns, changed or not), and `changedBy`. A body that changes nothing writes nothing. A change to `detail` alone is an edit like any other and writes its row; `detail` is never scored.

4. **`delete-goal-entry`**, `DELETE /goal-entries/{id}?personId=`, `auth.CapWall`, same `Tells`, answers 204.
   - `findEntry`, `mayChangeEntry`, the closed-goal rule as above.
   - One transaction: `voidEntry` sets `voided_at`; `createEntryEdit` with action `remove`, `changedBy` and no old or new column. The entry row stays and still holds what was removed.
   - An entry already voided answers 204 and writes no second row.

5. **`list-goal-entry-edits`**, `GET /goal-entries/{id}/edits`, `auth.CapParent`, answers `GoalEntryEditList` oldest first. 404 for an entry of a goal the caller may not see.

6. **The `can` fields**, in `present.go`, for every reader alike:

   | Field | True when |
   |---|---|
   | `GoalTrackCan.logPersonIds` | The track's person; a shared track's owners; every active person for a household track. In family order. It does not depend on who is asking |
   | `GoalTrackCan.canLog` | The person signed in on this request passes `mayLog` as themselves, and the goal is not closed |
   | `GoalCan.canLogByHand` | The type takes hand entries and the goal is not closed or archived |
   | `GoalEntry.canChange`, `GoalCell.canUndo` | The person signed in passes `mayChangeEntry` as themselves |
   | `GoalEntry.enteredById` | Sent only when the entry is for one parent and was entered by the other |

   The client reads these and never decides by role. The server decides again on every write.

**Tests.** All in `internal/goals`, on `moduletest.New(t)`.

| Test | Proves |
|---|---|
| `TestWhoMayLogAGoal` | The table of [07](../architecture/07-backend-and-api.md), section 16.2, for the three entry writes. Minimum rows: Fi here by a face session logs his own track; Fi on Wren's track is 403; Alex by PIN naming Wren writes `person_id` Wren and `recorded_by_id` Alex; Alex naming Fi (acting for him) the same; Alex naming Jo on a shared and on a household track is 409 "They log this one themselves."; Alex naming Jo on Jo's own track writes for Jo with Alex as entered-by, and the read sends `enteredById`; a bare device naming nobody, Fi, Alex and a person who does not exist is 409 "Tap your face first." each time; a proxy parent with no linked person is 409; a token at each scope never writes; a gate step takes a parent; a goal Fi may not see is 404 for Fi. Then Fi is given a PIN: his face session is refused and by PIN the same rows hold. On a kid-locked device every caller but a parent gets 423 |
| `TestAHouseholdEntryCreditsTheHousehold` | Fi and then Alex log the household goal: both entries have no `person_id`, each keeps its `recorded_by_id`, and no read sends who entered them |
| `TestTheSameTickTwiceIsOneEntry` | A tick posted twice on one day, and a step ticked twice, each leave one live entry and answer the same id |
| `TestAnEntryTakesWhatTheGoalShows` | A value with one decimal too many is 422; a day before the start and a day after today are 422; a closed goal is 409; an entry on a date goal is 422. Each answer has its sentence and none is a 500 |
| `TestAnEntryIsChangedWithItsRecord` | With the clock moved a week on: the person it is for changes it; whoever entered it changes it; a parent changes it; Wren, who is neither, gets 403. Each change is exactly one `goal_entry_edits` row of action `edit` with the day, value, note and detail before and after, the changer and the time. A change to `detail` alone writes one such row. A body that changes nothing writes none. Changing the track is 422 |
| `TestRemovingAnEntryKeepsItsRow` | Delete voids the entry, writes one row of action `remove` with no old or new column, and the score drops; a second delete is 204 with no new row; `list-goal-entry-edits` as a parent lists both, the change as kind `changed` and the removal as kind `removed`, and as Fi is 403 by capability |
| `TestGoalEventsCarryNoValue` | `env.Published` after each entry write holds `goal.logged` on `goals` and `todos`; its data is `{goalId, trackId, on}` for a goal the bare wall sees, and absent for a parents-only goal |
| `TestEveryOperationEnforcesItsCapability` (platform) | Passes unchanged |

**Done.**

- `routes.ts` holds the four routes; the handler order in each write is find, rule, state, write.
- `can.go` holds no sentence about PINs, no 423, and no literal type key.
- `make check` is green.

### P5.4 Containers and making a goal, on the server

**Inputs.** [02](../architecture/02-model.md) (containers, the ownership table, the five write-transaction rules); [03](../architecture/03-scoring.md), sections 5 and 9; [06](../architecture/06-people-and-visibility.md), sections 4.3 and 4.5; [07](../architecture/07-backend-and-api.md), sections 5.1 (`get-goal-pace`), 5.3, 6.2.

**Depends on.** P5.1, P5.2. **Runs with.** P5.3.

**Owns.** `internal/goals/routes_containers.go`, `internal/goals/routes_goals.go`, `internal/goals/rules.go`, `internal/goals/containers_test.go`, `internal/goals/create_test.go` (all **new**; `rules.go` and the test file names are this plan's).

**May append to.** `Routes` in `service.go` (`s.containerRoutes(api)`, `s.goalRoutes(api)`); generated files.

**Must not touch.** `can.go`, `routes_entries.go`, `present.go` (P5.3). `things.go`: every goal's thing stays `Open: true`. `visibility_rules` by SQL, ever.

**Builds.**

1. **`rules.go`: the rules the write transaction holds.** Each is a function called inside `InTx` by every write that could break it, and each returns `kit.Invalid` or `kit.Refuse` with a sentence.

   | Rule | Says |
   |---|---|
   | Tracking | No live track for a date goal; exactly one with no person for any other shared goal; exactly one per current owner for an `each` goal; never a person on a shared goal's live track |
   | Owners | A live track's person is an owner who has not left |
   | Steps | Only a `steps` goal has steps |
   | Depth | A container's depth is its parent's plus one; a move renumbers everything under it; nothing passes four |
   | Put away | An open goal sits in a container that is not put away, by itself or by one above it; a put-away container is not renamed, moved or edited; nothing is made in or moved into one |

2. **`create-goal-container`**, `POST /goal-containers`, `auth.CapParent`, `kit.Tells("goal.changed", "goals", "todos", "calendar")`, body `GoalContainerInput`, answers `GoalContainer`. One transaction:
   - the container, at the end of its siblings (`nextContainerSortOrder`), with `depth` from its parent;
   - `seenBy`, when sent, through `kit.Show(ctx, tx, "goals.container.<id>", ...)`;
   - each of `goals`, made exactly as `create-goal` makes one, in the new container, each with its own `seenBy`. This is "a heading with one goal for each". One bad goal fails the whole request and nothing is written.
   - It touches no board. With no container in the database this is how the first one is made; the server offers no starter names.

3. **`update-goal-container`**, `PUT /goal-containers/{id}`, `auth.CapParent`, `kit.Tells("goal.changed", "goals")`. The whole input, without `goals` and `seenBy`.
   - Name, note, dates and `sortOrder` are plain changes. A new `sortOrder` places it among its siblings; lists order by `sort_order, id`.
   - A new `parentId` moves it with everything inside. The walk up from the new parent (at most four steps) refuses a move into itself or under itself. `setContainerDepths` renumbers the subtree in the same transaction, and the move is refused when anything under it would pass four.
   - The widening check: for each goal and container in the subtree, ask `bareWall` with the chain before the move and after it. If anything is seen after that was not seen before, answer 409 with the sentence unless `isSeenByMoreAccepted` is set. A move that hides something asks nothing.

4. **`delete-goal-container`**, `DELETE /goal-containers/{id}`, `auth.CapParent`, `kit.Tells("goal.changed", "goals")`. Only one that holds nothing and never held a goal: the foreign keys from `goals`, `goal_containers` and `goal_revisions` refuse anything else as `store.ErrReferenced`, given its sentence with `kit.When`. After the delete it removes the board `goals.container.<id>` with `s.deps.DB.BoardDelete`; `store.ErrNotFound` from that call means the board was never arranged and is not an error.

5. **`put-away-goal-container`** and **`restore-goal-container`**, in their phase 5 form ([07](../architecture/07-backend-and-api.md), section 5.3): put away a container that has no open goal anywhere inside it (`countOpenGoalsUnder` is zero; otherwise 422 naming no goal, "Close or move what is still running in here first."); refuse (409) one that is already put away. Restore clears the stamp and is refused (409) while a container above it is put away. Phase 6 (P6.2) adds the per-goal lines to the put-away; it changes this handler and does not replace the route.

6. **`create-goal`**, `POST /goals`, `auth.CapParent`, `kit.Tells("goal.changed", "goals", "todos", "calendar")`, body `GoalInput`, answers `GoalDetail`. One transaction, and the goal is live at once.

   | Check | No is |
   |---|---|
   | The container exists, is seen, and is not put away | 404; 409 |
   | `typeKey` is in the service's registry right now (`Registry.Get`). In this phase the registry holds the five built-in types, so an offered key is refused without Goals naming one | 409 |
   | The stated definition is valid for the type: frame, period, weekdays, rhythm no longer than its period, dates, unit, direction or aggregate, targets (`score.Validate` and the type's own limits) | 422 with the validator's sentence |
   | People and tracks follow the ownership table of 02: one person, several with one number, several with their own numbers, the household | 422 |
   | `isCatchUp` true only when the type allows the switch and the goal as stated can use it: a summed total to reach, no fixed weekdays, standing alone | 422 |
   | Steps only on a `steps` goal; a gate step is allowed | 422 |

   - `start_on` is today unless the input names a day.
   - `seenBy`, when sent, is written with `kit.Show(ctx, tx, "goals.goal.<id>", ...)`; a new goal's series id is its own id. Left out, no rule is written and the goal is seen as its container is. There is no branch on type, module or unit anywhere in this handler.
   - It touches no board. "Show on the main wall" is the form's (P5.7).

7. **`get-goal-pace`**, `GET /goal-pace?typeKey=&frame=&period=&startOn=&dueOn=&targetMilli=`, `auth.CapParent`, answers `GoalPaceOffer`: `types.Pace` worded by the service, plus `canCatchUp` for the statement. It reads no table. An unknown type is 404.

**Tests.**

| Test | Proves |
|---|---|
| `TestMakingAContainer` | A first container on an empty database; a second lands after it; a child has depth 2; under a put-away one is 409; a fifth level is 409; a name of 61 characters is 422 |
| `TestAHeadingWithOneGoalForEach` | Alex posts a container with a habit for Fi and one for Wren: one request, both goals read back inside it, `env.Published` shows one `goal.changed`. With one invalid goal the answer is 422 and neither the container nor the other goal exists |
| `TestMovingAContainer` | A move renumbers every depth beneath; into itself and under its own child are 409; a move that would make a fifth level is 409; a put-away container refuses every change |
| `TestDeletingAContainerThatWasNeverUsed` | An empty one is deleted and its arranged board with it; one never arranged deletes cleanly; one that holds a goal, held one once (a revision names it), or holds a container is 409 with the sentence |
| `TestPuttingAwayAnEmptyContainer` | Put away with no open goal inside, read back as put away, restored; with an open goal inside it is 422; twice is 409 |
| `TestMakingAGoal` | One row per line of the ownership table reads back with the right tracks; each broken rule of `rules.go` is 422 or 409 with a sentence and never a 500; an offered-looking key (`example.waterings`) is 409 |
| `TestCatchUpIsOffUnlessAskedAndAllowed` | A count made without the field reads `isCatchUp: false`; a weekly count accepts true; a habit, a count by a date, a measure and a checklist refuse true with the sentence |
| `TestANewThingIsNeverSeenByTheWrongReader` | A goal made with `seenBy: parents` is absent from `list-goals`, `get-goal` (404) and its container's roll-up as a device, in the first read after the 201 with nothing between. The same for a container. With `people: [Fi]`, Fi's face session reads it and Wren's does not. A create that fails validation after the rule would have been written leaves no rule (the next create with the same title, no `seenBy`, is seen by the device) |
| `TestWhoSeesItHasNoRuleByType` | The same `seenBy` choices on a count, a habit and a measure whose unit is money give the same readers; a money-unit goal with no `seenBy` in an open container is read by the device |
| `TestGoalPaceReadsNoDatabase` | The table of [05](../architecture/05-widgets-and-boards.md), section 11.4: "N a week" is not asked; "12 a year" is asked with Month chosen and its sentence; `canCatchUp` is true only for a weekly or monthly summed count |

**Done.**

- An empty database plus these routes reaches "a container with two goals" in one request.
- `grep -n 'money\|unit_kind' internal/goals/routes_goals.go internal/goals/routes_containers.go` finds no branch that decides who sees a goal.
- `make check` is green.

### P5.5 Changing a goal, on the server

**Inputs.** [02](../architecture/02-model.md) (the editing rules: what is an edit, what is a replacement; revisions; put away and reopen); [03](../architecture/03-scoring.md), sections 10, 11, 13; [06](../architecture/06-people-and-visibility.md), section 4.5; [07](../architecture/07-backend-and-api.md), section 5.3.

**Depends on.** P5.4. **Runs with.** P5.3, P5.6, P5.7.

**Owns.** `internal/goals/routes_goals.go` and `rules.go` after P5.4 has merged; `internal/goals/change_test.go`, `internal/goals/skip_routes_test.go` (**new**; `skips.go` and `skips_test.go` are P5.1's); `internal/goals/tracking.go` (**new**) only to create it with the stub `changeTracking`, which P5.5b then owns. The tracking change itself is P5.5b's.

**May append to.** The phase 3 test `TestAGoalIsSeenByWhoItIsFor` (the `list-goal-skips` read); `Routes` in `service.go` (one line for the skip and time-away routes, which live in `routes_goals.go`); generated files.

**Must not touch.** `can.go`, `routes_entries.go`, `present.go`, `routes_containers.go`.

**Builds.**

1. **`update-goal`**, `PUT /goals/{id}`, `auth.CapParent`, `kit.Tells("goal.changed", "goals", "todos", "calendar")`. The whole input again, steps and people included. The handler compares it with the stored goal and sorts every difference into one of four kinds.

   | Kind | Fields | What is written |
   |---|---|---|
   | At once, no history | `title`, `shortTitle`, `why`, supporters, a step's title or order | The row |
   | Dated | A track's target, start value or floor; `startOn`, `dueOn`; `period`, `weekdays`; `frame`; `rhythm`; `isCatchUp`; `containerId` | The row, and one `goal_revisions` row per changed field with the old and new value, `effective_on` and `reason`. Needs `reason` and `effectiveOn`, or 422. `isCatchUp` writes one `is_catch_up` revision with `old_text` and `new_text` of `on` or `off`, and turning it on is still refused (422) where the goal cannot use it |
   | History only | `typeKey` to a type `types.CanBecome` accepts; `tracking` shared to each or back, on a `total` or `steps` goal | The row, and one revision as history. Needs `reason`. A tracking change also moves entries, which is step P5.5b; until P5.5b merges, `update-goal` refuses a changed `tracking` with 409 through one call, `s.changeTracking(ctx, tx, ...)`, that P5.5 leaves as a stub in `tracking.go` |
   | A replacement | Shape; unit kind; direction; aggregate; counting (tick against amount); tracking on a `level` goal | Nothing. 422 with the sentence that points to "Change what kind of goal this is". The handler compares the goal's own stored unit kind itself: `types.CanBecome` sees only the types, and from `measure` (whose unit kind is editable) it cannot tell that Fi's goal is in pages |

   - **A day before the change scores as it did.** The handler never rewrites an entry or an earlier revision; the kernel unwinds revisions ([03](../architecture/03-scoring.md), section 11). `effectiveOn` may not be before the goal's `start_on` nor before the latest revision of the same field.
   - **Owners.** Taking a person off sets `goal_people.left_on` and ends their track; putting them back clears both and reopens the same track. Nothing is deleted. Adding an owner to an `each` goal adds a track with its own target.
   - **A container move** is refused into a put-away container, and is checked for widening as in P5.4, item 3: 409 unless `isSeenByMoreAccepted`. A rule set on the goal itself moves with it and asks nothing.
   - **"Start the streak again".** `isStreakKept: false` sets `streak_from_on` to `effectiveOn` (today when left out); `true` clears it. It needs no `reason` when nothing dated changed.
   - A closed or archived goal refuses every change (409) until it is brought back.
   - The rules of `rules.go` run before the commit.

2. **A tracking change** is step P5.5b, below. This step sorts a changed `tracking` into "History only", checks `reason`, and calls `s.changeTracking` inside the transaction; it writes none of the entry moves.

3. **`create-goal-replacement`**, `POST /goals/{id}/replacement`, `auth.CapParent`, same `Tells`, body a whole `GoalInput`. One transaction closes the old goal with outcome `replaced` and makes the new one in the same container with `continues_goal_id` pointing back and kind `replacement`. No entry is copied. It is the same series, so the same thing id and the same rule: `seenBy` on this body is refused (422). Refused (409) when the goal already has a live goal after it.

4. **`delete-goal`**, `DELETE /goals/{id}`. Only a goal with no entry, live or voided (`countEntries` is zero), that no other goal continues. Removing a replacement clears the outcome of the goal it closed. Anything else is 409: such a goal is archived.

5. **`close-goal`** (`PUT /goals/{id}/outcome`, `GoalOutcomeInput`) sets `closed_on` to today and the outcome; an already closed goal is 409. **`reopen-goal`** (`DELETE /goals/{id}/outcome?containerId=`) clears both; when the goal's container is put away it needs `containerId` naming one that is not, and moves the goal there with a revision in the same transaction (422 without it); refused for a goal closed as `replaced` while its replacement is live. **`archive-goal`** and **`restore-goal`** set and clear `archived_at` and never delete.

6. **Skips.** `list-goal-skips` (`GET /goal-skips?goalId=`, `auth.CapWall`, only goals the reader may see; kinds `skip` and `paused`), `create-goal-skip` (`POST /goal-skips`, `auth.CapParent`, `kit.Tells("goal.changed", "goals", "todos")`), `delete-goal-skip` (`DELETE /goal-skips/{id}`, the same).
   - "Skip this week" is one `create-goal-skip` naming one day, `on`: today, any earlier day or any later one. The server skips the window that holds it: `score.WindowOf(d, on)` with the goal's definition as it stands, and stores the window's first and last day with kind `skip` and who made it. The screen never works a window out.
   - The goal must be seen (404), open (409) and have a window (`WindowOf` answers `ok`; a date goal, or a goal by a date with no rhythm, is 422 with a sentence). `personId`, when sent, must be a current owner of an `each` goal; left out, the skip covers everyone on the goal.
   - The same goal, person and window a second time is 409, so a retry doubles nothing.
   - `delete-goal-skip` is "Undo". It removes a `skip` or a `paused` row and answers 404 for a time-away row.
   - Nothing else is written by either: no entry, no mark, no streak. The next read scores the track with or without the run.

6a. **Time away.** `list-goal-away` (`GET /goal-away`, `auth.CapWall`), `create-goal-away` (`POST /goal-away`, `auth.CapParent`, `kit.Tells("goal.changed", "goals", "todos")`), `delete-goal-away` (`DELETE /goal-away/{id}`, the same). In `routes_goals.go` beside the skips.
   - The body is `GoalAwayInput`: a range of days, both ends included, at most 366 (this plan's cap), past, running or to come; `personId` an active person, or left out for the whole household; an optional reason. It writes one row of kind `away` with no goal.
   - A range that overlaps a stored one for the same person (or, with no person, for the household) is 409.
   - A parent sets it for themselves, for a kid or for everyone. A kid cannot: the capability refuses them, and no rule of Goals' own is added.
   - What it does to each goal is P5.1's `skipsFor` and the kernel's `Away`; this step writes and removes the row.
   - Nothing is proposed from another module. Scoring reads only the stored rows.

**Tests.**

| Test | Proves |
|---|---|
| `TestAChangeKeepsEarlierDaysAsTheyWere` | Fi's habit, 3 a week from Monday 4 January 2027, kept every week of January. On 1 February Alex changes it to 4 a week from that day with a reason. `get-goal` with the clock on 31 January and on 14 February: January's four marks are hits in both; the week of 1 February is judged against 4. The revision row has old 3000, new 4000, Alex and the reason |
| `TestWhatIsAnEditAndWhatIsAReplacement` | One row per line of the table in item 1: the at-once fields write no revision; `isCatchUp` turned on from a day writes one `is_catch_up` revision (`off` to `on`) and a week before that day still reads as missed, not caught up; each dated field without `reason` or `effectiveOn` is 422; a shape, direction, aggregate, counting or unit kind change is 422 with the pointing sentence; count to habit is refused by `types.CanBecome` |
| `TestChangingWhatKindOfGoalThisIs` | The old goal reads closed as `replaced`, the new one names it in `before`, the thing id and so the visibility rule are the same, no entry moved; a second replacement is 409; deleting the new one reopens the old |
| `TestDeletingAGoal` | A goal with no entry is deleted; one with a single voided entry is 409; one that another continues is 409 |
| `TestClosingAndReopeningAGoal` | Close with each outcome; closed twice is 409; a closed goal refuses `update-goal`, an entry and a skip; reopen restores them; reopen out of a put-away container needs `containerId` and writes the move as a revision |
| `TestArchivingAGoal` | An archived goal is in no list without `state=archived`, keeps its entries, and comes back with `restore-goal` |
| `TestSkippingAWindow` | A weekly count: hit, missed, hit gives streak 1. Three weeks later Alex skips the missed week by posting any day inside it: the stored row is that Monday to Sunday, the record reads hit, skipped, hit and the streak is 2, with nothing else written. Deleting the skip puts the miss back. The same week again is 409; a kid's session and the bare wall are refused by capability; a skip for one owner of an `each` goal leaves the other's record alone; a week to come can be skipped; a monthly cap skips its calendar month; a date goal is 422; a closed goal is 409 |
| `TestTimeAway` | Alex sets Fi away Wednesday 14 to Tuesday 20 July 2027. Fi's weekly habit and his track of an `each` goal read `skipped` for both weeks touched and neither streak breaks; Wren's track of the same goal is untouched; a goal Fi and Wren share on one number is untouched until Wren is away for the same days, and then skips; the household's goal is untouched by either and skips when Alex sets the household away (no `personId`). A monthly goal of Fi's has July's target cut down and is not skipped. Undo (`delete-goal-away`) puts every miss back. An overlapping range for Fi is 409; 367 days is 422; an inactive person is 422; Fi's own session is refused; `list-goal-away` answers the wall |
| `TestStartingTheStreakAgain` | `isStreakKept: false` on a change sets the streak to count from the effective day while the record still reads back; `true` clears it |
| `TestMovingToAWiderPlaceWarns` (named in [06](../architecture/06-people-and-visibility.md), section 9) | A goal with no rule of its own moved out of a parents-only container into an open one is 409 without the flag and succeeds with it; a goal with its own parents rule moves without a question; a move that hides, or changes nothing, asks nothing. The same for a container move |

**Done.**

- Every operation of [07](../architecture/07-backend-and-api.md), section 5.3 marked phase 5 answers.
- `TestEveryWriteSaysWhatItTells` passes; every write names the `calendar` topic where 07 says it can change a due date or who sees one.
- `make check` is green.

### P5.5b The tracking change: a shared number to one each, and back

The riskiest write of the phase: the one place an entry's track changes, and the only write here that touches many entries at once. It is its own step so it is built, tested and reviewed alone.

**Inputs.** [02](../architecture/02-model.md), section 9 ("Shared to one each, and back") and the tracking and owners rules of the write transaction; [07](../architecture/07-backend-and-api.md), section 5.3 (`update-goal`); P5.5, item 1 of this document.

**Depends on.** P5.5. **Runs with.** P5.6, P5.7, P5.8, P5.9.

**Owns.** `internal/goals/tracking.go` (**new**; P5.5 creates it holding only the stub `changeTracking`, and this step owns it from then on), `internal/goals/tracking_test.go` (**new**).

**May append to.** `queries.go` only under the rule of P5.1, item 2; generated files.

**Must not touch.** `routes_goals.go` (the call site is P5.5's and does not change), `rules.go`, `can.go`, `routes_entries.go`, `present.go`. No wire type: `unownedEntries` and `unownedToPersonId` are in `GoalInput` from P5.1.

**Builds.** `func (s *Service) changeTracking(ctx context.Context, tx store.Tx, g goalRow, in wire.GoalInput, at time.Time) error`, called by `update-goal` inside its transaction when `tracking` differs from the stored goal. It re-reads the goal's whole life, because a number cannot be shared for half a window; `effectiveOn` is not read for it.

| Case | Behavior |
|---|---|
| Allowed on | A `total` or `steps` goal with named owners. A `level` goal is a replacement (P5.5, item 1). A household goal becomes named people first: 422. No goal has a live source in this phase; phase 7 adds that refusal |
| One each to shared | One shared track is made, or the ended one reopened (`reopenTrack`). Every live entry moves to it (`moveEntriesToTrack`) and keeps its `person_id`. The per-person tracks are ended (`endTrack`). Where two people's ticks fall on one day, or on one step, the earliest by `created_at` then `id` moves and the others stay on their ended tracks, kept and not counted. The shared target is the sum of the old targets for an amount; for a goal that counts days it must be sent, or 422 |
| Shared to one each | Each current owner gets a track, made or reopened, with the target sent for it. Each live entry moves to the track of the person it is for. The shared track is ended |
| Entries with no owner to go to | An entry with no `person_id`, or for someone who is not a current owner, is never guessed. With such entries present and `unownedEntries` left out: 422 with the sentence of section 4 and their count (`countUnownedEntries`), and nothing is written. `leave`: they stay on the ended shared track, kept and not counted. `give`: they all move to the track of `unownedToPersonId`, who must be a current owner (422 otherwise), and keep their own `person_id` |
| The fields sent when not needed | `unownedEntries` or `unownedToPersonId` on a request that does not change `tracking` from shared to each is 422. `unownedEntries` with no such entry present is accepted and does nothing, so a retry is safe |
| The record | One `tracking` revision (`old_text` and `new_text` of `shared` or `each`) with `reason` and the changer, written by P5.5's handler. No `goal_entry_edits` row is written for a moved entry: the revision is the record ([02](../architecture/02-model.md), section 9) |
| The rules | The tracking and owners rules of `rules.go` run before the commit, as for every change |

The count in the 422 is a count of entries, never a value, a title or a name.

**Tests.** In `internal/goals/tracking_test.go`, on `moduletest.New(t)`.

| Test | Proves |
|---|---|
| `TestSharedToOneEachAndBack` | A shared count owned by Fi and Wren with entries for each: changed to one each, every entry is on its person's track and each track scores its own. An entry with nobody named, and one for a person taken off the goal, make the change 422 with their count and leave every row as it was; with `leave` they stay on the ended shared track and count for nobody; with `give` naming Wren they are on Wren's track with their `person_id` unchanged; `give` naming a person who is not an owner is 422. Changed back to shared: all live entries are on the reopened shared track and the target is the sum. A habit where both ticked the same day: one tick is counted on the shared track and the other is kept on its ended track. One `tracking` revision per change and no `goal_entry_edits` row. A `level` goal is 422 pointing to the replacement; a household goal is 422; `unownedEntries` on a request that changes no tracking is 422 |

**Done.**

- `update-goal` no longer answers the stub's 409 for a changed `tracking`.
- No entry is deleted or voided by the change: `countEntries` before and after is equal.
- `make check` is green.

### P5.6 Logging on the web

**Inputs.** [05](../architecture/05-widgets-and-boards.md), sections 4.1 to 4.3, 5, 12; [06](../architecture/06-people-and-visibility.md), sections 2.4 to 2.7, 2.10, 3; [08](../architecture/08-shared-platform.md), P3; `docs/widgets.md`; `docs/testing.md`.

**Depends on.** P5.3. **Runs with.** P5.4, P5.5, P5.7, P5.8, P5.9.

**Owns.** Under `web/src/modules/goals/`: `log/TickControl.tsx`, `log/AmountControl.tsx`, `log/ReadingControl.tsx`, `log/StepControl.tsx`, `log/useLogControl.ts`, `log/EntryDialog.tsx`, `log/EntryRecord.tsx`; the hooks `api/useLogEntry.ts`, `api/useChangeEntry.ts`, `api/useRemoveEntry.ts`, `api/useEntryEdits.ts`; and for this phase the widget files `GoalTile.tsx`, `DueTile.tsx`, `StepsTile.tsx`, `PeopleTile.tsx`, `ActivityTile.tsx` with their tests. Files phase 4 did not create are **new**.

**May append to.** `web/src/test/wireFixtures.ts`; `docs/catalogue.json` (by `make catalogue`, only if a widget's declared settings change).

**Must not touch.** Anything under `web/src/shared`. `form/` (P5.7, P5.8). `GoalsAdmin.tsx` (P5.9). `lib/api.ts` and the lock host: kid lock is the platform's.

**Builds.**

1. **Three write hooks**, each a named hook in a `.ts` file over `useChange('METHOD /path', ...)`: `useLogEntry` (`POST /goals/{id}/entries`), `useChangeEntry` (`PUT /goal-entries/{id}`), `useRemoveEntry` (`DELETE /goal-entries/{id}`). The route's `kit.Tells` decides what refetches. No `invalidateQueries`, no `useMutation` (lint-enforced). `useEntryEdits(entryId)` is the one `useQuery`, keyed from `keysFor('goals')`.

2. **`useLogControl(goal, track, step?)`**: the one place a control decides what a tap does. It reads `useHere()` and the server's `can` fields and returns `{ run, dialog, forPerson, saysWhose }`.

   | Who is here | The track | A tap |
   |---|---|---|
   | Nobody | Any | `useAskWho('log this', { personIds: track.can.logPersonIds, isParentNeeded })` asks "Who is it?"; the face tapped is then here, and the log goes through once |
   | Fi | Fi's own, a shared track he owns, a household track | Logs at once with Fi as `personId` |
   | Fi | Wren's | Says "This one is Wren's" and offers the same faces. Nothing is sent |
   | Alex, as himself | A kid's own track | Logs for that kid; the control shows the kid's face as who it is for |
   | Alex, as himself | A shared or household track he may hold | Logs as Alex |
   | Alex, as himself | A shared track he does not own | Asks "Who did it?" among the kids who own it |
   | Alex, as himself | Jo's own track | Says "This one is Jo's"; tapping Jo's face asks for Jo's PIN. A tile never records for the other parent |
   | Alex for Fi | Anything Fi may hold | Logs with Fi as `personId`; the session is still Alex's |
   | Anyone but a parent | A gate step | Says "A parent ticks this one" and offers the parents' faces |

   - `isParentNeeded` is the step's `isGate`, or a track whose `logPersonIds` is empty.
   - `personId` on every write is `useHere().actingFor ?? useHere().person`. A household log sends who is here; the server writes no person.
   - The control asks for no PIN of its own. A PIN appears only when the shell's `PersonGate` asks for one, or when the platform answers 423 and `lib/api.ts` asks for a parent's.
   - A control is absent, not disabled, when `goal.can.canLogByHand` is false.

3. **The four controls**, each a design-system `Button` or `IconButton` with a `kind`, never a color: a tick (habit; counting days), an amount with the type's quick-adds from `list-goal-types` (count), a reading (measure), a step tick (checklist). Amounts are typed and shown through `lib/quantity.ts` and `Figure`, with no more decimals than `goal.unit.decimals`. After a log the control shows what was logged with "Undo" for a few seconds, in the control itself; Undo is `useRemoveEntry`. It is not a notice, because every enrolled screen reads every notice.

4. **Where the controls go.**

   | Widget | Gets |
   |---|---|
   | `goals.goal` | The control for its goal; on a goal with several tracks, the track of whoever is here, else a row per track at sizes that fit |
   | `goals.due` | The control on each row |
   | `goals.steps` | A tick per step; un-tick is `useRemoveEntry` with the cell's `entryId` when `canUndo` |
   | `goals.people` | The control on each person's row, with the face it is for |
   | `goals.activity` | On each hand entry where `canChange`: "Edit" and "Remove". On the opened goal only, for a parent: "Record for", which opens the entry dialog with the people of the goal to choose from, the other parent included on that parent's own track |

5. **Edit, remove and the record.** `EntryDialog` is a design-system `Dialog` holding a `Form` (value, day, note); it sends `useLogEntry` for "Record for" and `useChangeEntry` for an edit. Remove is a `ConfirmDialog`. An entry with `isEdited` shows "Edited". For a reader whose `goal.can.canManage` is true, "Edited" opens `EntryRecord`: the rows of `list-goal-entry-edits`, each with what it was, what it became, who and when, through `QueryState`. An entry with `enteredById` shows "entered by" and that parent's name; no other entry says who entered it.

**Tests.** `renderModule(module, { at, api })` over `stubApi`, with who is here set the way `docs/testing.md` says after P1.14, in four states: nobody, Fi, Alex, Alex for Fi. Assertions are roles, labels and text, and the body `stubApi` received.

| Test file | Proves |
|---|---|
| `log/useLogControl.test.tsx` | Each row of the table in item 2: what is asked, what is said, and the `personId` posted. Alex for Fi posts Fi. Alex on Jo's row posts nothing |
| `GoalTile.test.tsx`, `DueTile.test.tsx`, `StepsTile.test.tsx`, `PeopleTile.test.tsx` | Each control logs for whoever is here; with nobody here "Who is it?" lists `logPersonIds` then the parents, and one tap on Fi logs once; Undo removes; the control is absent when `canLogByHand` is false; the hidden-numbers form draws no digit |
| `ActivityTile.test.tsx` | Edit and Remove appear only where `canChange`; an edit sends the changed fields; a parent opens the record and reads both values and both names; Fi sees "Edited" and no record; "Record for" naming Jo posts Jo and the row then reads "entered by Alex" |
| `log/kidLock.test.tsx` | A 423 from the stub is answered by the platform's parent PIN prompt and the same body is sent again; no Goals file handles the status |
| A refusal | `refuse(409, 'Tap your face first.')` from the stub is shown as the server's sentence |

**Done.**

- No file in `web/src/modules/goals` reads `session.role`, `hasPin` or a status code.
- No `new Date()` or `Date.now()` in the module (lint-enforced); days come from `useNow()` and `lib/dates`.
- `make check` is green.

### P5.7 Forms: the first container, a container, a goal

**Inputs.** [05](../architecture/05-widgets-and-boards.md), sections 7.3, 11, 13 (point 10); [06](../architecture/06-people-and-visibility.md), section 4.3; [03](../architecture/03-scoring.md), section 9.1; `web/src/shared/ds/README.md` ("Form"); `docs/modules.md` (pages, sheets).

**Depends on.** P5.4. **Runs with.** P5.5, P5.6, P5.9.

**Owns.** Under `web/src/modules/goals/`: `form/GoalForm.tsx`, `form/ContainerForm.tsx`, `form/HeadingForm.tsx`, `form/whoSeesIt.ts`, `form/FirstContainer.tsx`, their tests; the hooks `api/useCreateContainer.ts`, `api/useUpdateContainer.ts`, `api/useCreateGoal.ts`, `api/useGoalPace.ts`; for this phase `GoalsPage.tsx` and `ContainerPage.tsx` (the empty state and the "New goal" and "Add a goal" controls only).

**May append to.** `module.ts` (a route or sheet, if the forms need one); `wireFixtures.ts`; `docs/catalogue.json`.

**Must not touch.** The widget files of P5.6. `web/src/shared` (a missing `Form` field kind is reported, not added here). `GoalsAdmin.tsx`.

**Builds.**

1. **The first container.** With `list-goal-containers` empty, the main Goals page draws a page-level empty state in place of the board: one sentence and one control, "Add your first container", shown to a signed-in parent (`useAskParent` when nobody is). There are no preset names. It opens `ContainerForm`.

2. **`ContainerForm`**: a `Form` with name, note, start and end dates, where it goes (the containers that are not put away; "at the top" is a choice), and "Who sees it". Create is `useCreateContainer`; edit is `useUpdateContainer`, which sends the whole input.

3. **`GoalForm`**: a `Form` in the steps of 05, section 11.1, with steps that do not apply not shown.

   | Field | Source | Rule |
   |---|---|---|
   | Where | `list-goal-containers` | Filled in when opened from a container's page |
   | What kind | `list-goal-types` | The form holds no table keyed by type. An icon is the registry's entry for the type key, or the shape's own. In this phase the server lists five types |
   | Whose | `useFamily()`, limited by the type | One number each, one shared number, or the household. No owner is first: owners are a set |
   | How it is stated | The type's `frames`, `periods`, `unit` | Amounts through `lib/quantity.ts` |
   | Keep pace by | `useGoalPace(stated)` over `get-goal-pace` | Shown only when `isAsked`. The rhythm first chosen is the server's `chosen`. The sentence under the options is the server's |
   | Catch-up | `canCatchUp` from the same answer | One switch, off, shown only when true. Where it is absent the form's sentence says a miss is a miss |
   | Who sees it | `whoSeesIt.ts` | "The same as <container>" (the default; nothing is sent), "Everyone", "Parents only", or some of the kids by face (`Form`'s `people` field). The same choices for every type |
   | Show on the main Goals page | A tick | After the create answers, adds a `goals.goal` tile with the new `seriesId` to the board `goals` through the board engine's own `add`; the create itself touches no board |

   After a save the form closes and opens the new goal's sheet with `useOpenSheet`.

4. **`HeadingForm`**, "A heading with one goal for each": the heading's name, the people picked, one small copy of the goal fields, and one save that sends `create-goal-container` with `goals`.

5. Every write is `useChange` in a named hook. A 422 or 409 from the server is shown as its sentence beside the form.

**Tests.**

| Test file | Proves |
|---|---|
| `GoalsPage.test.tsx` | An empty tree shows "Add your first container" and no preset name; as the bare wall the control asks for a parent; after a create the board draws |
| `form/ContainerForm.test.tsx` | A create posts name, note, dates, place and `seenBy`; "The same as" sends no `seenBy`; an edit sends the whole input |
| `form/GoalForm.test.tsx` | The kinds listed are exactly what `GET /goal-types` answered (a sixth type in the stub appears with no code change); "3 a week" asks no pace; "12 a year" shows the server's options with its `chosen` picked and its sentence; the catch-up switch is absent when `canCatchUp` is false and off when true; "Parents only" posts `seenBy: { audience: 'parents' }`; picking Fi posts `people` with his id; the tick adds one tile to the board `goals` and without it no board is written; a 422 sentence is shown |
| `form/HeadingForm.test.tsx` | One request with a container and a goal for Fi and for Wren |

**Done.**

- `grep -rn "typeKey ===\|case 'habit'\|case 'count'" web/src/modules/goals/form` finds nothing.
- The forms use only `@/shared/ds` bases (lint-enforced); no color, weight or variant is named.
- `make check` is green.

### P5.8 Goal settings

**Inputs.** [05](../architecture/05-widgets-and-boards.md), sections 7.4, 11.6; [02](../architecture/02-model.md) (the editing rules); [06](../architecture/06-people-and-visibility.md), sections 4.3, 4.5.

**Depends on.** P5.5, P5.7. **Runs with.** P5.6, P5.9.

**Owns.** Under `web/src/modules/goals/`: `form/GoalSettings.tsx`, `form/ChangeGoal.tsx`, `form/SkipWindow.tsx`, `form/TimeAway.tsx` and their tests; one header action, "Time away", on a person's Goals page (`GoalsPage.tsx` is P5.7's and has merged; this step adds the action and nothing else there); the hooks `api/useUpdateGoal.ts`, `api/useReplaceGoal.ts`, `api/useCloseGoal.ts`, `api/useReopenGoal.ts`, `api/useArchiveGoal.ts`, `api/useRestoreGoal.ts`, `api/useDeleteGoal.ts`, `api/useSkips.ts`, `api/useSkipWindow.ts`, `api/useRemoveSkip.ts`, `api/useAway.ts`, `api/useAddAway.ts`, `api/useRemoveAway.ts`; the header actions of `GoalSheetView.tsx`.

**May append to.** `module.ts`, `wireFixtures.ts`, `docs/catalogue.json`.

**Must not touch.** `form/GoalForm.tsx` beyond the props it needs to open on an existing goal (agree the props with P5.7's merged file; do not fork the form). The widget files of P5.6.

**Builds.** From the opened goal's header, for a reader whose `goal.can.canManage` is true:

| Action | Does |
|---|---|
| Change | `GoalForm` opened on the goal. A dated field shows "from" a day (the start of the next window by default) and asks for a reason; an at-once field asks for neither. The catch-up switch is a dated field. Beside a field that cannot be edited, the form says so and points to "Change what kind of goal this is" |
| Change what kind of goal this is | The form again, starting from the old goal, sent as `create-goal-replacement`. "Who sees it" is not asked: it stays as it was |
| Start the streak again | A tick on a change that alters how often, and a control of its own; it starts on the reverse of the `keepStreaks` setting |
| Skip this week | `SkipWindow`: the control names the goal's window ("Skip this week", "Skip this month"); it offers the running window, the one before, or a day picked from the record or a calendar for any other, past or to come; for everyone on the goal or one owner; an optional reason. Sends `create-goal-skip` with one day, `on`. Below it, the goal's skips, each with its window, who made it and the reason, and "Undo" (`delete-goal-skip`). A `paused` row reads "Paused while its module was off". Not offered on a goal with no window |
| Time away (on a person's Goals page, not on a goal) | `TimeAway`, a `Dialog` holding a `Form`: from, to, an optional reason; "Away 12 to 19 July". Opened from the person's Goals page for that person, with a choice of "Everyone" for the household. Sends `create-goal-away`. Under the form, the stretches stored for that person and for the household (`list-goal-away`), each with "Undo" (`delete-goal-away`). Shown to a parent only (`goal` writes need one; the action uses `useAskParent` on the wall like the other parents' actions) |
| Put away | Close with an outcome (reached, missed, dropped), through a `ConfirmDialog`. "Bring back" on a closed goal; when its container is put away it asks for a container first |
| Archive, Delete | Archive is for a goal made by mistake that has entries. Delete is offered only when the server allows it, and a 409 is shown as its sentence |
| Who sees it | A sentence from `GoalDetail.seenBy` and a `TextLink` to Admin's Visibility page. No switch |

- **A move that widens.** When `update-goal` with a new container answers 409, the screen shows the server's sentence in a `ConfirmDialog`; on confirm it sends the same body with `isSeenByMoreAccepted`. A second 409 is shown as an error.
- Every write is `useChange` in a named hook.

**Tests.**

| Test file | Proves |
|---|---|
| `form/GoalSettings.test.tsx` | As Alex every action is offered; as Fi and as the bare wall none is; a target change posts `reason` and `effectiveOn`; a rename posts neither; a shape change is not offered as an edit; close posts the outcome and the sheet reads as put away; "Bring back" out of a put-away container sends `containerId` |
| `form/SkipWindow.test.tsx` | "Skip this week" posts today (`useNow()`) as `on` and no range; "last week" posts a day of last week; a monthly goal's control reads "Skip this month"; the skip is listed with its window and "Undo" deletes it; a 409 is shown as its sentence; a goal with no window has no control; as Fi there is none |
| `form/TimeAway.test.tsx` | As Alex on Fi's Goals page: the form posts Fi's id and the two days; "Everyone" posts no `personId`; the stretch is listed as "Away 12 to 19 July" and "Undo" deletes it; a 409 for an overlap is shown; as Fi, and on the wall with nobody signed in, the action is not there |
| `form/ChangeGoal.test.tsx` | A move answered 409 shows the server's question; confirming resends with the flag; canceling sends nothing |

**Done.**

- Settings hold no visibility switch and import nothing from `modules/admin`.
- `make check` is green.

### P5.9 Admin

**Inputs.** [07](../architecture/07-backend-and-api.md), sections 11, 15; [05](../architecture/05-widgets-and-boards.md), section 12; `web/src/shared/admin` (`useServerRows`, `CrudAdmin`, `rowActions`); `web/src/shared/ds/base/Filters.tsx`; `docs/testing.md` (`renderAdmin`).

**Depends on.** P5.5. **Runs with.** P5.6, P5.7, P5.8.

**Owns.** `web/src/modules/goals/GoalsAdmin.tsx` and its test (rewritten), `ContainersAdmin.tsx`, `GoalsSettingsForm.tsx` and their tests (**new**), `api/useGoalsAdmin.ts`, `api/useContainersAdmin.ts`.

**May append to.** `module.ts` (`admin` array: `goals`, `containers`; the `year` section and `YearAdmin.tsx` are removed here if phase 4 has not removed them); `docs/catalogue.json` (`make catalogue`).

**Must not touch.** `form/` (it opens P5.7's and P5.8's forms once they have merged; until then its rows link to the opened goal). `web/src/shared/admin`.

**Builds.**

| Section | Holds |
|---|---|
| `goals`, "All goals" | Rows from `list-goals` on `useServerRows`, narrowed with `Filters`: a range of days, container, person, state (active, done, closed, archived). Each row: title, path, owners, state. Beside a chosen row: its revisions and skips from `get-goal` (each skip with "Undo"), its entries, and each edited entry's record. Row actions: change, put away, bring back, archive, restore, delete, each through the hooks P5.8 owns once they exist |
| `goals`, "Time away" | Every stretch from `list-goal-away`, for a person or "Everyone", newest first, with who set it and the reason; "Add" opens P5.8's `TimeAway` once it has merged (until then the list is read-only) and "Undo" sends `delete-goal-away` through P5.8's hook |
| `goals`, settings | A `Form` over `useModuleSettings('goals')` and `useSaveModuleSettings`: `keepStreaks` (a switch), `pushAfter` (1 to 11), `behindAfter` (2 to 12, above `pushAfter`). The server puts a bad pair back in range; the form shows what was saved |
| `containers` | The tree from `list-goal-containers?state=all`: each container under the one that holds it, with name, note, dates and order. Row actions: rename and edit (`ContainerForm`), move, move up and down among siblings (`sortOrder`), delete (offered always; the server's 409 sentence is shown), put away when nothing is running inside. Below the tree, the put-away ones with the day and "Bring back" |

The whole Admin page is inside `ParentOnly`; a section adds no gate.

**Tests.** `renderAdmin` over `stubApi`.

| Test file | Proves |
|---|---|
| `GoalsAdmin.test.tsx` | The rows are the server's; each filter changes the query sent; a chosen row shows its revisions with old and new values and its skips; "Time away" lists the server's stretches and "Undo" sends the delete; loading, failed and empty are drawn through `QueryState` |
| `ContainersAdmin.test.tsx` | The tree is indented by depth; "move down" sends the new `sortOrder`; a refused delete shows the sentence; a put-away container is listed below with "Bring back" |
| `GoalsSettingsForm.test.tsx` | The three fields load from the settings route and save through it; `behindAfter` at or below `pushAfter` is refused by the form's validation |

**Done.**

- `docs/catalogue.json` lists the sections `goals` and `containers` and no `year`; the catalog test passes.
- `make check` is green.

### P5.10 Exit: the phase proved

**Depends on.** P5.1 to P5.9, P5.5b included, all merged into `goals/phase-05`.

**Owns.** `internal/goals/journey_test.go`, `internal/goals/noamount_test.go`, `web/src/modules/goals/journey.test.tsx` (all **new**); phase 5's section of [wall-checks.md](wall-checks.md).

**Must not touch.** Any non-test source. What the journeys find wrong goes back to the owning step as a fix on its own branch.

**Builds.**

1. **`TestTheFamilyMakesLogsAndChanges`** (`internal/goals`, `moduletest.New(t)`), one journey on an empty database, with the clock set to Monday 4 January 2027:

   | # | Who | Does | Asserted |
   |---|---|---|---|
   | 1 | Alex (`env.AsParent`) | `create-goal-container` "Reading" with a habit for Fi and one for Wren, 3 a week, in one request | 201; both goals inside; one `goal.changed` on `goals`, `todos`, `calendar` in `env.Published` |
   | 2 | Fi, by `start-face-session` on the wall device | Ticks his habit | `person_id` Fi, `recorded_by_id` Fi; `goal.logged` on `goals`, `todos`; the event's data has no value |
   | 3 | The bare device | Posts a tick on Wren's track naming Wren | 409 "Tap your face first." |
   | 4 | Fi | Posts on Wren's track | 403 |
   | 5 | Alex | Changes Fi's entry (moves it to the day before, adds a note) | The entry reads edited; `list-goal-entry-edits` has one row of kind `changed` with both days, both notes, Alex and the time |
   | 6 | Alex | Makes a weekly count for himself, 10 a week, logs 10, then 10.5 | The second is 422: a count shows no decimal places |
   | 7 | The clock | Advances through January with Fi ticking 3 a week | Four hits |
   | 8 | Alex, on 1 February | Changes Fi's habit to 4 a week from that day, with a reason | January's marks are still four hits; the revision is listed |
   | 9 | The clock | A week passes with 0 ticks, then two more with 4; Alex then skips the missed week | The record reads skipped for it and the streak runs through it; undoing the skip brings the miss back, and skipping again restores it |
| 9a | Alex | Sets Wren away for the following week, then undoes it | While it stands, that week reads skipped on every goal of Wren's and on none of Fi's |
   | 10 | Alex | Makes a goal with `seenBy: parents`; in the very next request the device lists goals and reads the container | The goal is in neither answer, the roll-up does not count it, `isMoreForParents` is true, `get-goal` is 404 for the device |
   | 11 | Alex | Logs on the household goal he then makes; Fi logs on it too | Both entries have no person |
   | 12 | A parent | `GET /logs` | One entry for each write above, each with its operation, who and status, and none with a body |

2. **`TestNoAmountInALogOrAnEvent`**: goals with the sentinel values 7777.77 and 3141.59 in targets, entries and notes; every write of this phase is made; a 409 and a 422 are provoked on each; the test fails if a sentinel appears in the captured server log (`apitest.WithLog`), in `GET /logs`, in `env.Published` or in a notice.

3. **`journey.test.tsx`** (`renderModule` at the main Goals page): an empty wall offers the first container; as Alex the heading form makes it with a goal for each kid; with nobody here a tap on Fi's tile asks "Who is it?", Fi is tapped and the tick is posted with his id; Wren's row with Fi here says whose it is; Alex acting for Fi posts Fi; Alex edits the entry and the record shows both values and both names; the goal's settings change the target with a reason; "Skip this week" posts a skip and the record draws the skipped mark; "Time away" for Fi posts a stretch; with numbers hidden the page draws no digit.

4. **The list for the wall.** The agent appends phase 5's section to [wall-checks.md](wall-checks.md): what the owner should try on the wall device with a freshly seeded database of the phase branch (never the main checkout's), and what to look for: make a container and a goal, tap a face and log, log as nobody, edit and undo, skip a week, set time away. **The step does not wait for the owner and nobody stands in for them** (round 12): the phase closes on its tests, and phase 6 starts. What the owner later asks to change becomes a follow-up step on the phase that is open then, or a line in [phase-09-later.md](phase-09-later.md).

**Done.**

- All three tests pass on the merged phase branch.
- `git diff --stat goals/phase-04...goals/phase-05` shows no file outside the union of the steps' lists.
- Phase 5's section of [wall-checks.md](wall-checks.md) is written; its "Seen on the wall" column may still say "Not yet tried".
- Every doc correction made in the phase has its line under "Build corrections".
- `make check` is green, and the generators (`make types openapi catalogue migrations-lock`) leave no diff.

## 5. Shared files in this phase

| File | Owner | Others |
|---|---|---|
| `internal/store/migrations/00030_goal_changes.sql`, its round-trip seeder | P5.1 | Nobody. If main has taken `00030` when the phase merges, the phase branch renumbers and runs `make migrations-lock` before the merge |
| `internal/store/migrations/migrations.lock` | P5.1 (generated) | |
| `internal/goals/queries.go` | P5.1 | A later server step appends only under a comment naming itself, after reporting the need |
| `internal/goals/service.go` | P5.1 | P5.3, P5.4 append one line each to `Routes` |
| `internal/goals/seed.go` | P5.1 | |
| `internal/goals/present.go` | P5.1, then P5.3 | P5.4 and P5.5 do not edit it |
| `internal/wire/goals_write.go` and every wire type of the phase | P5.1 | A step that finds a field missing reports it; P5.1's agent, or the orchestrator, adds it |
| `internal/wire/wire_test.go`, `web/src/test/wireFixtures.ts` | Append-only | Keep both sides |
| `internal/kit/sight.go`, `internal/store/visibility.go`, `docs/visibility.md` (the `kit.Show` paragraph) | P5.2 | |
| `internal/goals/can.go`, `routes_entries.go` | P5.3 | |
| `internal/goals/routes_containers.go` | P5.4 | |
| `internal/goals/routes_goals.go`, `rules.go` | P5.4, then P5.5 | |
| `internal/goals/tracking.go`, `tracking_test.go` | P5.5 (the stub only), then P5.5b | |
| `web/src/modules/goals/module.ts` | Append-only | P5.7, P5.8, P5.9 each add their own entries |
| `GoalTile.tsx`, `DueTile.tsx`, `StepsTile.tsx`, `PeopleTile.tsx`, `ActivityTile.tsx`, `log/` | P5.6 | |
| `GoalsPage.tsx`, `ContainerPage.tsx`, `form/GoalForm.tsx`, `form/ContainerForm.tsx`, `form/HeadingForm.tsx` | P5.7 | P5.8 opens `GoalForm` through its props |
| `GoalSheetView.tsx` (header actions), `form/GoalSettings.tsx` | P5.8 | |
| `GoalsAdmin.tsx`, `ContainersAdmin.tsx`, `GoalsSettingsForm.tsx` | P5.9 | |
| `web/src/modules/goals/api/` | One file per hook, owned by the step that lists it | Two steps never share a hook file |
| `web/src/lib/wire.ts`, `web/src/lib/routes.ts`, `api/openapi.json`, `docs/catalogue.json` | Generated | Regenerated by each step that changes their source; on a conflict take the phase branch's copy and run the generator again |
| `web/src/shared/**`, `internal/kit/who.go`, `internal/httpapi/**`, `internal/home/**`, `internal/modules/modules.go`, `web/src/app/modules.ts` | Nobody in this phase | A need here is a new shared step, reported to the orchestrator |

## 6. Exit check

The exit step is P5.10. A reviewer of the phase runs, on `goals/phase-05` with `goals/phase-04` merged in:

```
make db-up
make check
go test ./internal/goals/ -run 'TestTheFamilyMakesLogsAndChanges|TestNoAmountInALogOrAnEvent|TestWhoMayLogAGoal|TestANewThingIsNeverSeenByTheWrongReader' -count=1
go test ./internal/httpapi/ -run 'TestEveryOperationEnforcesItsCapability|TestEveryWriteSaysWhatItTells' -count=1
go test ./internal/store/ -run 'TestMigrationsRollAllTheWayDown|TestShippedMigrationsNeverChange|TestEveryTableFollowsTheScheme' -count=1
make types openapi catalogue migrations-lock && git diff --exit-code
git diff --stat goals/phase-04...goals/phase-05
```

and checks by reading:

1. `internal/goals` has no string literal naming another module, an offer key or an outside system, and no branch on a type key, a module or a money unit that decides who sees, who logs or how a goal is scored.
2. No Goals file names `visibility_rules`, reads `hasPin`, handles 423 or marks an operation `kit.EvenLocked()`.
3. Every write operation has `kit.Tells`; none calls the bus.
4. `forbiddenInHandler` in `internal/httpapi/auth_test.go` is unchanged.
5. The pull request, which targets `goals/phase-04`, holds the journey's written walk (what the tests showed, as which reader, at which clock), and [wall-checks.md](wall-checks.md) has the phase's section. The owner's pass at the wall is not part of this check.

The phase is merged whole or not at all ([README.md](README.md), section 8), by the owner and nobody else; phase 6 is cut from `goals/phase-05` when this check passes and does not wait for that merge.

## 7. Risks and what is not verified

**Not verified.**

| Point | State |
|---|---|
| [02-model.md](../architecture/02-model.md), section 13.4 | All three rows in P5.1 follow 02, section 13.4. |
| Phase 4's file names | `log/` controls, the tile files and `api/` hooks are named as 05, section 12 names them. Whether phase 4 creates the log controls (drawn but inert) or leaves them to P5.6 is not known; P5.6 owns them either way |
| How a test says who is here | `renderModule`'s `who` on main is `parent`, `wall` or `nobody`. P1.14 extends it; this document says "Fi", "Alex", "Alex for Fi" and defers the syntax to `docs/testing.md` after P1.14 |
| How a Go test locks a device or starts a face session | `moduletest` on main has `AsDevice`, `AsPerson`, `AsParent`, `AsService`, `Anonymous`. P1.12 is assumed to leave a way to call `start-face-session` as a device and to switch kid lock on |
| How `store.Tx` gets the clock's time | Not read. P5.2 settles it |
| Whether a refusal can carry a machine-readable reason | `kit.Refuse` on main carries one sentence. The move warning is therefore recognized by the screen as "a 409 on a request that moved something without the flag" (P5.8). If the platform gains a reason code, use it |
| `docs/sql.md` and more than one query file per package | Not settled ([07](../architecture/07-backend-and-api.md), open point 6). This phase keeps one `queries.go` owned by P5.1, which makes P5.1 large |

**Contradictions between the sources, and what this document does.**

| Sources | Resolution |
|---|---|
| The planner's brief names the entry rules `mayLog` and `mayEdit`; 07 names the second `mayChangeEntry` | 07's name |
| The brief gives P5.4 no put-away; 07, section 5.3 has `put-away-goal-container` (for a container with nothing running inside) and `restore-goal-container` first answering in phase 5, and 07, section 15 gives Admin's Containers a "Bring back" | Built in P5.4 in that reduced form. P6.2 extends the same handler with the per-goal lines |
| The brief has `update-goal` cover target, dates, rhythm, frame and container; 07 also has type and tracking changes in it | Type and the sorting of a tracking change in P5.5; the moving of entries is its own step, P5.5b |
| The earlier design froze a closed goal (no entry, undo, skip or revision until reopened); round 11 says an entry can be edited "at any time" | A closed goal still refuses entry changes; "at any time" lifts the same-day limit only. For the owner to confirm ([10-decisions.md](../architecture/10-decisions.md)) |

**Risks.**

1. **P5.1 is the phase's bottleneck.** Every other step waits on its queries and wire types. If it is slow, split it: the migration with the three tables' queries first, then the write queries and wire types, each as its own change by the same agent.
2. **A missing query or wire field found late.** P5.3 to P5.5 may append to `queries.go` only under their own comment, and never edit a wire type. Expect two or three such reports; the orchestrator should keep P5.1's agent available until P5.5 merges.
3. **`present.go` has two owners in sequence.** P5.3 must rebase on P5.1 before touching it, and P5.4 and P5.5 must not touch it at all. A field they need presented is asked of P5.3.
4. **A stale visibility rule.** Deleting a container or a goal leaves any rule for its thing id in the platform's table, because Goals never writes there outside `kit.Show`. Ids are never reused, so nothing reads the stale row. If Admin's Visibility page lists rules by thing and shows it, that is a platform fix.
5. **The widening check is per subtree.** A container move asks the platform's rule twice for every goal and container beneath it. The four-level limit bounds the walk, not the count. If a large tree makes it slow, the check loads the rules once (`bareWall` is one `kit.SeesAs`) and only `Can` is called per thing; do not add a query per thing.
6. **`TestWhoMayLogAGoal` is large and depends on phase 1's session work.** If `start-face-session` behaves differently from 06, section 2.3, correct this document and 06 in the same change rather than bending the rule in `can.go`.
7. **The tracking change moves entries.** It is the one place an entry's track changes, and the only write in this phase that touches many entries at once. It is its own step, P5.5b, with its own files and test, and is reviewed alone.
8. **Undo inside the control** is this plan's choice for 05's open point 11. If the owner wants a different confirmation, it is a change to `useLogControl` only.
9. **Skips and time away are the owner's round 12 decision**: a parent's, for any window or range, recorded, undone by a parent. One call inside it is the assistant's and open: time away skips whole weeks at most, and cuts a month or longer down by the days away (`score.Away`, [03](../architecture/03-scoring.md), section 13). If the owner wants every touched window skipped whole, only `Away`, `TestAway` and the monthly line of `TestTimeAway` change.
10. **A shared goal and time away.** "Every owner is away" is worked out as the intersection of the owners' stored ranges on each read. An owner who has left the goal is not counted. Not verified against a real family's use; `TestWhichSkipsApplyToATrack` is the whole proof.
11. **`TimeAway` is mounted on a page P5.7 owns.** P5.8 adds one header action to the person's Goals page after P5.7 has merged. If phase 4 left that page without a header slot for actions, report it; do not restructure the page.
