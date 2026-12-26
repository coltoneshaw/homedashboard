# Phase 7. The plug-in seam in Goals

> **Historical, frozen 26 Dec 2026.** Kept as written and no longer updated. Goals was built in slices on main instead of these phases. The code and [10-decisions.md](../architecture/10-decisions.md) section 9 are the truth.

Status: a plan. Nothing here is built. The rules for every building agent are in [README.md](README.md); this document is the work of one phase. The design it builds is [../architecture/04-plugin-seam.md](../architecture/04-plugin-seam.md), which is authoritative wherever this document is shorter.

Words used as 04 defines them: **offer**, **offered type**, **source**, **reading**, **read**, **template**. A **hand entry** has origin `hand`, `todo` or `reset`; a **fed entry** has origin `source` ([../architecture/02-model.md](../architecture/02-model.md), section 8.1).

Everything marked **new** is absent from `main` (`2a4d11b`). Files of earlier phases are named as their architecture docs name them; they are not on `main` either and are marked "phase N".

The phase branch `goals/phase-07` is cut from `goals/phase-06` when that phase's exit check has passed, and its pull request targets `goals/phase-06` ([README.md](README.md), section 6.2). Nothing here waits for a merge into `main`, which only the owner makes, or for anyone at the wall.

## 1. Goal of the phase

Goals starts using what modules offer. When the phase ends:

| It exists | Proved by |
|---|---|
| An offered type is listed in the new-goal form beside the five built-in types, only while its module is on, with the offer's own fields drawn from server data | P7.6, P7.8 |
| A goal made from an offer has one live `goal_sources` row, and the module's readings are copied into `goal_entries` by Goals' own job and by the creating request | P7.3, P7.4, P7.5, P7.6 |
| A fed entry supersedes a matching hand entry, one to one, and gives it back if the fed entry vanishes | P7.4 |
| A module's template prefills the form and gives the new goal its starting board | P7.2, P7.8 |
| A module switched off pauses its goals with history kept, and switching it back on resumes them without breaking a streak | P7.1, P7.7 |
| The tiles say where a goal's numbers come from and what state the source is in | P7.9 |
| The whole seam is walked end to end with the fake offer `example.waterings`, with no real module involved | P7.10 |

What does not exist when it ends: any real plug-in. Money's offers are phase 8 ([phase-08-money-plugin.md](phase-08-money-plugin.md)). After this phase, adding a module's offers and templates changes no file of Goals; phase 8 is accepted on exactly that.

## 2. Depends on

| On | Why |
|---|---|
| Phase 2: P2.4 (the open `types.Registry`), P2.5 (`home.GoalOfferer`, `home.GoalOffer`, `home.LiveGoalOffers`, `home.ValidGoalOffer`, `Sources.GoalOffers`, `internal/home/offertest`), P2.6 (the offer `example.waterings` in `internal/example`) | The seam's Go declarations. This phase adds none of them and changes none of them. |
| Phase 1: P1.3 (B4, a board that starts from another, and the engine's board write), P1.7 (B7 web, `needs`), P1.11 (the many-choice `Form` field) | The form's offer fields and a template's board. |
| Phase 5, all of it | Entries and `goal_entry_edits`, skips, revisions, `GoalForm`, `GoalSettings`, `mayLog`, `kit.Show`. |
| Phase 6: P6.2 (`create-goal-repeat`), P6.4 (goal to-dos) | The hand-over of a source to a repeat, and "a paused goal sends no to-do". If phase 6 has not landed, those two items of P7.6 and P7.7 move to phase 6 and this document is corrected in the same change ([README.md](README.md), section 3). |

Documents:

| Document | Sections |
|---|---|
| [04-plugin-seam.md](../architecture/04-plugin-seam.md) | All of it. Section 9 is the reviewer's checklist (copied in section 4 below). Section 10.2 is the exit test. |
| [02-model.md](../architecture/02-model.md) | 8 (entries), 9 (changing the type), 10 (skips), 11.3 (do again), 13.6 (`00032_goal_sources.sql`, the DDL to write), 13.7 (rules the write transaction holds) |
| [07-backend-and-api.md](../architecture/07-backend-and-api.md) | 2.1 (files), 5.1, 5.3, 5.4 (operations), 7 (events), 9 (jobs), 10 (wire types), 12.2 (the log) |
| [03-scoring.md](../architecture/03-scoring.md) | `Definition.ScoreUntil`; the registry's `For`, `Generic`, `CanBecome` |
| [05-widgets-and-boards.md](../architecture/05-widgets-and-boards.md) | 4.2 and 4.3 (`goals.feed`, `goals.activity`, `goals.goal`), 4.4 (`goals.all` and its `module` setting), 7.6 (a template's board), 11.2, 11.3, 11.5 (the form) |
| [06-people-and-visibility.md](../architecture/06-people-and-visibility.md) | The goal's thing chain; "Who sees it" |
| [08-shared-platform.md](../architecture/08-shared-platform.md) | B4, B7, S2 |
| Repo docs | `docs/building-a-module.md`, `docs/sql.md`, `docs/api.md`, `docs/testing.md`, `docs/modules.md`, `docs/widgets.md`, `docs/visibility.md` |

## 3. Lanes

`->` is "then". Steps on different rows with no arrow between them run in tandem.

```
shared    P7.1 kit.ModuleOn -----------------------------------------+
shared    P7.2 web manifest half -------------------+                 |
                                                    |                 v
server    P7.3 contract -> P7.4 copy -+-> P7.5 triggers and job --+-> P7.7 lifecycle --+
                                      |                           |                    |
                                      +-> P7.6 types and routes --+                    |
                                                    |                                  |
web                                                 +-> P7.8 the form -----------------+-> P7.10 exit
                                                    +-> P7.9 tiles (also after P7.7) --+
```

| Step | Depends on | Runs with |
|---|---|---|
| P7.1 `kit.ModuleOn` | nothing | P7.2, P7.3, P7.4, P7.5, P7.6 |
| P7.2 the web half of the seam | nothing | P7.1, P7.3 to P7.6 |
| P7.3 contract | nothing | P7.1, P7.2 |
| P7.4 the copy and the supersede rule | P7.3 | P7.1, P7.2 |
| P7.5 triggers and the job | P7.4 | P7.6, P7.1, P7.2 |
| P7.6 offered types and their routes | P7.4 | P7.5, P7.1, P7.2 |
| P7.7 lifecycle | P7.5, P7.6, P7.1 | P7.8 |
| P7.8 the form | P7.2, P7.6 | P7.9, P7.7 |
| P7.9 tiles | P7.2, P7.6, P7.7 | P7.8 |
| P7.10 exit | all | nothing |

P7.9 may start its fixtures and the states that need only P7.6 (the state line, the link, no log control, the duplicate flag) while P7.7 is in flight, but it is reviewed after P7.7 merges, because the paused line and "Last read" are P7.7's wire values.

## 4. What Goals must not do: the reviewer's checklist

Copied from [04](../architecture/04-plugin-seam.md), section 9. The reviewer of **every** step of this phase refuses a change to `internal/goals`, `internal/goals/score`, `internal/goals/types`, `internal/year`, `internal/wire/goals*.go` or `web/src/modules/goals` that fails any line.

| # | Refuse when |
|---|---|
| 1 | A Go file imports another module's package, or a web file imports `@/modules/<other>`. |
| 2 | A module's id, an offer's key or an outside system's name appears as a literal in non-test source. Keys arrive as data. Goals' own id, `goals`, is the one exception. |
| 3 | Code branches on a type key or on `Module`. Behavior differs only by an offer's declared fields: `Hand`, `CatchUp`, `Audience`, `Counting`, `Unit`. |
| 4 | Code branches on a money unit to decide who sees a goal, whether it can be logged, or how it is scored. Formatting a value by unit kind is allowed. |
| 5 | A query names a table that is not `goal_*`, or reads a platform table by a join. |
| 6 | Goals reads into a reading's `Ref` or a picked value: splits it, matches a prefix, builds one. |
| 7 | Goals calls an outside system, declares a `home.Integration` for another module's data, or reads `offer.Integration` for anything but the platform's state. |
| 8 | A wire type or enum gains a value for one module. |
| 9 | The web module holds a table keyed by type key, or a component for one module's goals. |
| 10 | A template or a default board for another module's goals is declared in the goals module. |
| 11 | A word a module owns is written in Goals' copy. Labels, field names, state sentences and the `Open` label are the offer's. |
| 12 | Scoring reads `origin`, `source_id` or the type registry. **Origin is never an input to the kernel.** |
| 13 | The request path decides whether a module is on by naming it. `home.LiveGoalOffers` answers for every module at once; the job asks `kit.ModuleOn` with the id read from a `goal_sources` row. |
| 14 | A module is given a way to write `goal_entries`, or a function on the goals service is called by another module. |

The mirror, for `internal/example` in this phase and every plug-in after it: no import of `internal/goals` or anything under it, in test files as well as source, no `goal_*` table named, nothing published on the `goals` topic. A test that needs Goals and a module side by side lives in `internal/modules` (P7.10).

Lines 1 and 2 are held mechanically since P3.3 (`TestGoalsNamesNoModule`, written there, and the import tests); P7.3 extends both to this phase's packages and files. The rest are read by the reviewer.

## 5. Steps

### P7.1 `kit.ModuleOn` (shared, alongside)

Platform part B7, server half. No goal word appears in this step.

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) B7. `internal/modules/modules.go` (`Registry.Enabled`, `connect`), `internal/home/home.go` (`Deps`, `Sources`), `internal/home/todos.go` (`liveSources`), `internal/httpapi/routes_modules.go` (`update-module`). |
| **Depends on** | Nothing |
| **Runs with** | P7.2 to P7.6 |
| **Owns** | `internal/kit/moduleon.go` (**new**), `internal/kit/moduleon_test.go` (**new**), `internal/home/home.go` for this phase, and the one line in `connect` in `internal/modules/modules.go` |
| **May append to** | `internal/modules/modules_test.go` (`TestNewConnectsWhatTheServicesOffer`); [08](../architecture/08-shared-platform.md) B7; `docs/building-a-module.md` section 2 (one row in the table of what a service can ask) |
| **Must not touch** | `internal/home/goaloffers.go`, anything under `internal/goals`, `internal/httpapi` |

**Builds.**

1. The question of how `home.Deps` carries the answer is settled here as **a small interface on `Sources`**, not a function on `Deps`. Reason, read on the working tree: `Deps` is copied by value into every service before the registry exists, and `Deps.Src` is the one pointer `modules.New` fills in after every service is built. In `internal/home/home.go`:

   ```go
   // Modules says which modules are switched on. The registry in
   // internal/modules is the one that answers.
   type Modules interface {
   	// Enabled says whether a module is on. A core module always is. A
   	// module that is not in the list is not on.
   	Enabled(ctx context.Context, id string) (bool, error)
   }
   ```

   and `Sources` gains `Modules Modules`. `*modules.Registry` already has the method with this signature; `connect` sets `r.deps.Src.Modules = r`.
2. `internal/kit/moduleon.go`:

   ```go
   // ModuleOn says whether the module with this id is switched on. With no
   // list to ask (a service built alone in a test) every module is on.
   func ModuleOn(ctx context.Context, d home.Deps, id string) (bool, error)
   ```

   It wraps an error as `kit: module on: %w`. It takes the caller's `ctx`; no `context.Background()`.
3. [08](../architecture/08-shared-platform.md) B7 and [README.md](README.md) section 5.3 already describe this: `Sources.Modules`, set by one line in `connect`.

**Tests** (each starts with `t.Parallel()`).

| Test | Where | Proves |
|---|---|---|
| `TestModuleOnFollowsTheSwitch` | `internal/kit/moduleon_test.go`, package `kit_test`, on `moduletest.New(t)` | A switchable module reads on; after `PUT /modules/{id}` off as a parent it reads off, and on again after the next `PUT`, with no restart between. |
| `TestACoreModuleIsAlwaysOn` | same | A module with `Core` set reads on whatever a switch row says. |
| `TestModuleOnForAModuleNobodyListed` | same | An id that is in no list reads off; with `Deps.Src.Modules` nil every id reads on. |
| `TestNewConnectsWhatTheServicesOffer` (extended) | `internal/modules/modules_test.go` | `Src.Modules` is set after `modules.New`. |

**Done.**

- `kit.ModuleOn` answers from the registry and nothing in `internal/kit` imports `internal/modules`.
- 08 B7 and the README match what was built.
- `make check` is green.

Likely trip: every exported identifier needs a doc comment; errors wrap with `%w` and a `kit:` prefix.

### P7.2 The web half of the seam (shared, alongside)

Platform files in `web/src/shared/board`. The only goal words are the seam's own names.

| Field | |
|---|---|
| **Inputs** | [04](../architecture/04-plugin-seam.md) section 6 (the TypeScript is the contract). `web/src/shared/board/module.ts`, `registry.ts`, `RegistryProvider.tsx`, `catalogue.ts`, `registry.test.ts`; `web/src/app/modules.test.ts`, `web/src/app/catalogue.test.ts`; `web/src/test/renderModule.tsx` (its `beside` option). `docs/modules.md`, `docs/widgets.md`. |
| **Depends on** | Nothing in this phase (P1.6 and P1.7 changed the same registry files and are merged) |
| **Runs with** | P7.1, P7.3 to P7.6 |
| **Owns** | `web/src/shared/board/goalOffer.ts`, `goalTemplate.ts` (both **new**); `module.ts`, `registry.ts`, `catalogue.ts`, `registry.test.ts` in that folder; `web/src/test/offerModule.ts` (**new**); the new cases in `web/src/app/modules.test.ts` |
| **May append to** | `web/src/shared/board/index.ts`; `docs/catalogue.json` (`make catalogue`); `docs/modules.md`, `docs/widgets.md` |
| **Must not touch** | `web/src/modules/goals`, `web/src/app/modules.ts`, `web/eslint.config.js` (`moduleZones` already covers templates, because a template names widgets by id string) |

**Builds.**

1. `goalOffer.ts`: `GoalOfferUi { type: string; icon: IconPicture; Detail?: ComponentType<{ goalId: string }> }` and `defineGoalOffer`. `goalTemplate.ts`: `GoalTemplate { id, name, blurb, type, form: GoalPrefill, board: readonly TemplateTile[] }`, `TemplateTile { widget: string; size: TileSize; settings?: unknown }`, `GoalPrefill { title?, frame?, period?, rhythm?, targetMilli?, dueInDays?, isCatchUpOn?, picked? }` and `defineGoalTemplate`. The field comments are those of 04, section 6.
2. `Module` gains `goalOffers?: readonly GoalOfferUi[]` and `goalTemplates?: readonly GoalTemplate[]`.
3. `Registry` gains `goalOffers`, `goalTemplates` and `goalOffer: (type: string) => GoalOfferUi | undefined`. `createRegistry` throws on two offers for one `type` and on two templates with one `id`, in the words the widget and sheet checks use.
4. `RegistryProvider` needs no change: it builds the registry from what `GET /modules` says (`asSaid`), which drops a module that is off and cuts only the routes of one with a page its reader may not see. A test holds that an off module's offers and templates are gone, and that a module with a page left out keeps both.
5. `templateProblems(modules: readonly Module[]): readonly string[]` in `goalTemplate.ts`, one sentence per broken rule:
   - a `goalOffers` entry's `type` and a template's `id` start with `<module id>.`;
   - a template's `type` starts with its own module's id and a dot, or holds no dot (a built-in key has none; the rule needs no list of built-in keys);
   - every template tile names a widget some module in the list brings, at a size in that widget's `sizes`.
6. `CatalogueEntry` gains `goalOffers: readonly { type: string }[]` and `goalTemplates: readonly { id: string; name: string; type: string; board: readonly { widget: string; size: string }[] }[]`. `make catalogue` rewrites `docs/catalogue.json`; every module gains two empty lists.
7. `web/src/test/offerModule.ts`: a manifest for tests only, with one widget, one `goalOffers` entry and one template whose board mixes a `goals.*` id string with its own widget. It is passed to `renderModule` through `beside`. **There is no `web/src/modules/example`**, and one cannot be added: `TestTheListMatchesTheFrontend` (`internal/modules/modules_test.go`) holds the folders under `web/src/modules` equal to the server's list, and `internal/example` is deliberately not in that list. This file is the screen half of the fake offer.
8. `docs/modules.md` gains the two manifest lists and loses the `MetricSource` name where P2.5 left it. `docs/widgets.md` says a template's board names widgets by id and that a tile of another module keeps that module's rules.

**Tests.**

| Test | Where | Proves |
|---|---|---|
| "flattens every module's goal offers and templates" | `registry.test.ts` | Both lists and `goalOffer(type)` |
| "refuses two goal offers for one type", "refuses two templates with one id" | same | The duplicate checks throw |
| "drops a switched-off module's offers and templates", "keeps the offers of a module whose page is left out" | same, rendered under `RegistryProvider` with `GET /modules` stubbed | Nothing in Goals needs to check a switch; a closed page (Money's, on main) does not hide what the module offers a parent |
| "says what is wrong with a template" | same | `templateProblems` over a bad list: a foreign type, a widget nobody brings, a size the widget does not allow |
| "names every goal offer and template after its module", "gives every template a type of its own module or a built-in", "puts on every template's board only widgets some module brings, at a size they allow" | `web/src/app/modules.test.ts` | `templateProblems` is empty over the real list and over the real list plus `offerModule` |
| The catalog is fresh | `web/src/app/catalogue.test.ts` (on main) | `docs/catalogue.json` holds the two lists |

**Done.**

- A module's manifest can declare offers and templates, and the registry serves them.
- No file under `web/src/modules` changed.
- `make check` is green.

Likely trip: the lint layering `lib < shared/ds < shared/board < modules < app`; `goalOffer.ts` imports `IconPicture` from `@/shared/ds`, never a Tabler icon type directly. No `any` for `settings`: it is `unknown`.

### P7.3 Contract: `00032_goal_sources.sql`, queries, wire types, skeleton

| Field | |
|---|---|
| **Inputs** | [02](../architecture/02-model.md) 13.2, 13.6, 13.7, 13.8. [07](../architecture/07-backend-and-api.md) 2.1, 5.4, 10. `docs/sql.md`, `docs/api.md`. `internal/store/migrate_test.go` (`registerRoundTrip`), `internal/store/scheme_test.go`. |
| **Depends on** | Nothing |
| **Runs with** | P7.1, P7.2 |
| **Owns** | `internal/store/migrations/00032_goal_sources.sql` (**new**), its seeder in `internal/store/goals_test.go`, `internal/store/migrations/migrations.lock`; `internal/goals/queries.go`, `internal/goals/service.go`, `internal/wire/goals*.go` for this phase; the skeleton files below |
| **May append to** | `internal/wire/wire_test.go`, `web/src/test/wireFixtures.ts`, `web/src/lib/wire.ts` (`make types`), `api/openapi.json` and `web/src/lib/routes.ts` (`make openapi`) |
| **Must not touch** | `00029` to `00031` (shipped; `TestShippedMigrationsNeverChange`), `internal/home`, `internal/goals/score`, `internal/goals/types` |

**Builds.**

1. **The migration**, exactly as [02](../architecture/02-model.md) section 13.6 writes it: `goal_sources` (`goal_id`, `offer_key`, `module`, `picked`, `reads_from`, `ended_on`, `state`, `state_detail`, `paused_on`, `last_read_at`, `created_at`, `updated_at`; `goal_sources_live_key` unique on `goal_id` where `ended_on IS NULL`; `goal_sources_module_idx`); and on `goal_entries`: origin gains `source`; `source_id`, `source_ref`, `superseded_by_id`; `goal_entries_source_ref_key` unique on live `(source_id, track_id, source_ref)`; `goal_entries_superseded_once_key`; the CHECK that a fed entry has no `recorded_by_id`. The Down is the one in 02: superseded hand entries come back, fed entries are deleted, then the columns go.
2. **The seeder** registered with `registerRoundTrip`: one goal with a live source, one fed entry, and one hand entry voided with `superseded_by_id` pointing at the fed entry, so the Down runs with every new column in use.
3. `make migrations-lock`.
4. **Queries**, in `internal/goals/queries.go`: a `sourceRow`, `sourceColumns`, `scanSource`; `sourceInsert`, `sourceLiveForGoal`, `sourceEnd`, `sourceSetState`, `sourceSetPaused`, `sourceSetReadsFrom`, `sourceLock` (the row, `FOR UPDATE`), `sourcesReadable(module, today)` (rows of open, unarchived goals whose `ended_on` is empty or not before yesterday; with an empty module, every module), `sourcesModules` (the distinct `module` values among those rows); and on entries: `entryInsertFed`, `entryUpdateFed`, `entriesLiveOfSource(sourceID, from, to)`, `entriesLiveHandOn(trackID, day)`, `entrySupersede`, `entryRestoreSuperseded`, `entryVoidFed`. Each takes `(ctx, q store.Querier, ..., at time.Time)` and runs through `store.QueryOne`, `QueryAll`, `ExecOne`, `Exec` or `ExecCount` with named columns. The entry row type and `entryColumns` gain the three columns.
5. **Wire types** ([07](../architecture/07-backend-and-api.md), section 10). Add each that an earlier contract step did not already write, and check the rest against 07:

   | Type | Change |
   |---|---|
   | `GoalSourceState` | `offerKey`, `module`, `state` (`enum: ok,partial,missing,not_connected,paused`), `pausedReason` (`enum: module_off,gone`, empty unless paused), `detail`, `lastReadAt`, `pausedOn`, `openLabel`, `openUrl`, `hand` (`enum: none,beside`) |
   | `Goal.source` | A `GoalSourceState`, absent for a built-in type |
   | `GoalCan.canLogByHand` | False when the type takes no hand entry or the goal is closed or paused |
   | `GoalType` | For an offered type: `module`, `fields` (`GoalTypeField`: `key`, `label`, `help`, `kind` with `enum: one,many,switch`, `isRequired`), `hand`, `audience` (`enum: ,parents`), `canCatchUp`, `openLabel` |
   | `GoalChoice`, `GoalChoiceList` | `value`, `label`, `group`, `thing`; the list under the key `choices` |
   | `GoalSourceCheckInput`, `GoalSourceInput` | `picked`: a map from field key to a list of strings, at most 4 KiB as JSON, held by a validation tag or by the handler with `kit.Invalid` |
   | `GoalSourceCheck` | `state`, `detail`, `since`, `suggestedTargetMilli`, `openLabel`, `openUrl` |
   | `GoalInput.picked`, `GoalDetail.picked` | The same map |
   | `GoalEntry` | `origin` gains `source`; `isPossibleDuplicate`; `isSuperseded` (a voided hand entry whose place a fed entry took) |
   | `GoalEntryEdit.kind` | Already `enum: changed,removed,restored,superseded` from P5.1; this phase is the first to write `restored` and `superseded` |

   No field and no enum value names a module. Type keys, field keys and picked values are plain strings.
6. **The skeleton**, so that P7.5 and P7.6 share no file. Each is complete Go with a doc comment and the smallest honest body; ownership of each file passes to the step named.

   | File (**new**) | P7.3 writes | Passes to |
   |---|---|---|
   | `internal/goals/offered.go` | `func (s *Service) offer(key string) (home.GoalOffer, bool)` over `s.deps.Src.GoalOffers` (final); `func (s *Service) registry() *types.Registry` returning the built-in registry | P7.6 |
   | `internal/goals/sources.go` | `type readCounts struct{ Written, Changed, Voided, Superseded, Restored, Skipped int }`; the signature of `readSource` (P7.4) returning an error that says it is not built | P7.4 |
   | `internal/goals/sink.go` | `func (s *Service) Handle(context.Context, events.Event) error` returning nil | P7.5 |
   | `internal/goals/jobs.go` | `func (s *Service) Jobs() []worker.Job` returning nil; `func (s *Service) Start(context.Context) error` returning nil | P7.5, then P7.7 |
   | `internal/goals/routes_sources.go` | `func (s *Service) registerSourceRoutes(api huma.API)` registering nothing, called by one line in `Routes` | P7.6 |
   | `internal/goals/sourcestate.go` | `func (s *Service) sourceState(ctx, goalRow, *sourceRow) (*wire.GoalSourceState, error)` answering the stored `state` and `detail` only | P7.6, then P7.7 |

   `service.go` gains only the fields the skeleton needs (a mutex and the dirty set are P7.5's, declared in `sink.go`).
7. Extend `TestGoalsNamesNoModule` (written in P3.3, `internal/goals/names_test.go`) to cover `internal/year` and the new files of this phase, and extend the import tests likewise, so every later step of the phase is held by them (see Tests). The test is extended, never rewritten or weakened; its exemption for the arguments of `kit.Tells` and `kit.Touches` stays as P3.3 wrote it.

**Tests.**

| Test | Where | Proves |
|---|---|---|
| The round-trip seeder | `internal/store/goals_test.go` | The Down runs with a source, a fed entry and a superseded hand entry present (`TestMigrationsRollAllTheWayDown`) |
| `TestGoalSourcesGoesUpOverHandEntries` | `internal/store`, beside the seeder | The Up runs on a database that already holds hand entries of every origin, and they are unchanged after it. If the round-trip harness already migrates up again over seeded rows, this is an assertion added there; otherwise it is a test that migrates to `00031`, writes entries, and migrates up. |
| `TestGoalSourceSchemaRefusesBadRows` | `internal/goals/queries_test.go`, `storetest.Open(t)` | One bad row per constraint, each refused: a second live source for a goal; an `offer_key` with no dot; a `module` that is not the key's first part; `ended_on` before `reads_from`; a fed entry with a `recorded_by_id`; a fed entry with no `source_ref`; a hand entry with a `source_id`; a fed entry on another goal's source; a second live entry for one `(source_id, track_id, source_ref)`; `superseded_by_id` on a live entry or on a fed entry; two entries superseded by one |
| `TestSourceQueries` | same | Each new query against its own database; `sourcesReadable` leaves out closed and archived goals and rows ended before yesterday |
| `TestGoalsNamesNoModule` (P3.3, extended) | `internal/goals/names_test.go`, package `goals_test` | The list of directories it parses gains `internal/year`, and the skeleton files are read with the rest: the non-test Go source of `internal/goals`, `score`, `types` and `internal/year` holds no string literal equal to another module's id or starting with one and a dot; the ids are read from `modules.New(home.Deps{}).All()`. It is an external test package because `internal/modules` imports `internal/goals`. |
| Import tests (extended) | each Goals package | No import of another module's package |
| `TestEnumTagsAgree`, `TestFoundationTypesHaveSchemas`, `TestOpenAPIDocumentIsCommitted` (on main) | | The new wire types are listed and generated |

**Done.**

- `make migrate` applies `00032` on a database with phase 6 data; `make migrations-lock` is committed.
- Every wire type the web steps will read exists and has a builder in `wireFixtures.ts`.
- The skeleton compiles, and the server behaves exactly as at the end of phase 6.
- `make check` is green.

Likely trips: no SQL asks Postgres for the time (`TestNoSQLAsksPostgresForTheTime`), so `last_read_at`, `created_at` and `updated_at` are bound from `s.deps.Clock.Now()`; a referencing column ends `_id`; a Down that only drops is not enough here.

### P7.4 The copy and the supersede rule

| Field | |
|---|---|
| **Inputs** | [04](../architecture/04-plugin-seam.md) sections 3.2, 4, 4.1, 4.2. [02](../architecture/02-model.md) 8.4, 8.5, 13.7. `internal/home/goaloffers.go`, `internal/home/offertest` (phase 2). |
| **Depends on** | P7.3 |
| **Runs with** | P7.1, P7.2 |
| **Owns** | `internal/goals/sources.go`, `internal/goals/sources_test.go` (**new**), `internal/home/offertest/fake.go` (**new**, shared) |
| **May append to** | `internal/goals/queries.go` (at the end, under a comment naming the step, only if a query is missing) |
| **Must not touch** | `sink.go`, `jobs.go`, `offered.go`, `routes_*.go`, `internal/goals/score` |

**Builds.**

1. One function. It takes the offer as an argument, so it needs no registry:

   ```go
   // readSource asks one offer for one source's readings and copies the
   // answer into the goal's entries, in one transaction. Run twice, it
   // writes nothing the second time.
   func (s *Service) readSource(ctx context.Context, sourceID int64, offer home.GoalOffer) (readCounts, error)
   ```

   Inside `s.deps.DB.InTx`:

   1. Lock the source row (`sourceLock`). A request and the job may read the same source at once; the lock makes them take turns, and the unique key makes a retry safe.
   2. `today` is the household's day from the clock (`home.LocalNow` or the helper phase 3 uses). `since` is `offer.Since(ctx, picked)`, the zero date when `Since` is nil. `from` is the later of `reads_from` and `since`. `to` is the earlier of `today` and `ended_on`.
   3. `People` are the people of the goal's live tracks; the id zero stands for a shared or household track.
   4. Ask `offer.Read` for `from` to `to`, in consecutive asks of at most 400 days, oldest first. The answer is taken whole or not at all.
   5. Refuse the whole answer, writing nothing and leaving `state` unchanged, when: `Read` returned an error; an answer holds more than 5,000 readings; a reading's day is outside what was asked; a reading's person was not asked for; a `Ref` is empty, longer than 120 characters, or repeated for one person; a level has two readings for one day and person; `State.State` is not one of the three known values.
   6. For each reading: find the track for its person. No such live track: count it as skipped. No live entry for `(source, track, ref)`: insert with origin `source`, `person_id` the reading's person or empty, `recorded_by_id` empty, then try to supersede (below). A live entry with the same day, value and detail: nothing. A live entry that differs: update its day, value and detail in place. No `goal_entry_edits` row is written for a fed entry.
   7. For each live entry of this source dated `from` to `to` whose `(track, ref)` is not in the answer: void it. If a hand entry carries its id in `superseded_by_id`, clear that, un-void the hand entry, and write one `restore` row to `goal_entry_edits` with nobody named. Entries dated before `from` are never voided: they are the goal's own.
   8. Set `state`, `state_detail` and `last_read_at`.
2. **Values.** A reading's `Value` is stored as answered. For a goal whose `counting` is `days`, the entry is written as a tick, 1000, whatever the reading's value was. `Detail` is stored as the entry's `detail`. Nothing of a reading is logged.
3. **Supersede**, only for `offer.Hand == home.GoalHandBeside`, only on the insert of a fed entry:
   1. Candidates are the live hand entries (origin `hand`, `todo`, `reset`) on the same track and day that are not already superseded.
   2. For a `days` goal any candidate matches; take the earliest written. For a `sum` goal or a level, take the candidate whose value is closest to the fed value, if the distance is within the larger of `Match.Within` and `Match.Percent` of the fed value; with both zero the default is the larger of one step (`goals.step_milli`) and ten percent of the fed value. A tie goes to the earliest written.
   3. Void it, set `superseded_by_id`, and write one `supersede` row to `goal_entry_edits` with nobody named, in the same transaction.
   4. One fed entry supersedes at most one hand entry; the unique index `goal_entries_superseded_once_key` is the guard.
   5. No candidate within the match: nothing is voided.
4. **The "one tick a day" rule is a rule for hand entries.** A fed insert does not go through it: two fed readings on one day of a `days` goal are two live entries, and the kernel counts the day once.
5. **"Possible duplicate"** is `func possibleDuplicates(entries []entryRow) map[int64]bool`: a live hand entry is flagged when a live fed entry sits on the same track and day. It is computed when entries are read and never stored. (P7.6 puts it on the wire.)
6. `internal/home/offertest/fake.go`, a controllable offering service for tests of any reader of the seam:

   ```go
   // Fake is a service that offers one thing and answers whatever a test
   // put in it. It implements home.GoalOfferer.
   type Fake struct{ /* ... */ }

   func NewFake(offer home.GoalOffer) *Fake // fills Read, Since, Check, Suggest, Open from what was set
   func (f *Fake) Set(r home.GoalReading)    // add or replace by Ref and person
   func (f *Fake) Remove(ref string)
   func (f *Fake) Since(day dates.Date)
   func (f *Fake) State(s home.GoalSourceState)
   func (f *Fake) FailNext(err error)
   func (f *Fake) Suggest(q quantity.Quantity)
   func (f *Fake) Choices(field string, c ...home.GoalChoice)
   func (f *Fake) Reads() int                // how many times Read was called
   ```

   It is written whole here, with every hook the later steps need, so no later step edits it. It passes `offertest.Contract`.

**Tests**, in `internal/goals/sources_test.go` over `moduletest.New(t)`, with an `offertest.Fake` put in `env.Src.GoalOffers` before the first request and `readSource` reached through an exported test hook in `export_test.go`. The module id of the fake is a literal in the test, which line 2 of the checklist allows.

| Test | Proves |
|---|---|
| `TestCopyWritesEachReadingOnce` | Each reading becomes one entry with origin `source`, the right track, no `recorded_by_id`; the counts say so |
| `TestCopyTwiceWritesNothing` | A second read writes nothing, changes no `updated_at`, and counts zero |
| `TestAChangedReadingUpdatesInPlace` | Same ref, new value or day: one live entry, updated, no edit row |
| `TestAReadingThatMovesToAnotherPerson` | The entry on the old track is voided and one is inserted on the new |
| `TestAVanishedReadingIsVoidedOnlyFromSince` | A ref missing from the answer is voided when dated from `since` on, and kept when older |
| `TestBackfillStopsAtSince` | `reads_from` before `since` asks from `since`; moving `reads_from` back copies the earlier days |
| `TestALongRangeIsAskedInParts` | A source 900 days old is asked in three ranges, each of 400 days or fewer, in one transaction |
| `TestABadAnswerWritesNothing` | Table: an error, 5,001 readings, a day outside the range, a person not asked for, a repeated ref, a 121-character ref, two level readings on one day. Nothing written, `state` unchanged |
| `TestAReadingForSomeoneNotOnTheGoalIsSkipped` | Counted as skipped, no entry |
| `TestAFedEntrySupersedesTheClosestHandEntry` | Table: within one step; within ten percent; outside both; two candidates, the closer wins; a tie, the earlier wins; the offer's own `Match`; a `days` goal with any tick; `GoalHandNone` supersedes nothing |
| `TestSupersedeIsOneToOne` | Two fed entries and one hand entry the same day: one supersede. One fed entry and two matching hand entries: one supersede |
| `TestSupersedeHappensOnlyOnInsert` | A hand entry logged after the fed entry exists is not voided by the next read, and is flagged a possible duplicate |
| `TestAVanishedFedEntryRestoresItsHandEntry` | The hand entry is live again, `superseded_by_id` empty, with a `supersede` and a `restore` row in its history |
| `TestADaysGoalStoresATick` | A reading of any value on a `days` goal is stored as 1000 |
| `TestTwoReadsAtOnce` | Two goroutines read one source; the entries are written once and neither call fails |

**Done.**

- `readSource` is the only code that writes a fed entry, and it is called by nothing yet but tests.
- `offertest.Fake` passes `offertest.Contract`.
- `make check` is green.

Likely trips: the rule "a fed entry is never changed by a person" is P5's refusal in `update-goal-entry` and stays there; `readSource` writes through its own queries. Every query takes the transaction's `ctx`. A `quantity.Quantity` never reaches a log line or an error string.

### P7.5 Triggers: the sink and the job `goals.sources`

| Field | |
|---|---|
| **Inputs** | [04](../architecture/04-plugin-seam.md) 4.3, 4.4. [07](../architecture/07-backend-and-api.md) 3.1, 7, 9, 12.2. `internal/events/events.go` (`Sink`, `Publish`), `internal/kit/sync.go` (`attempt` publishes `integration.synced` on the module's topic), `internal/kit/record.go` (`Entry`, `Count`), `internal/worker/worker.go` (`Job`), `internal/modules/modules.go` (`whileOn`, `Starter`). |
| **Depends on** | P7.4 |
| **Runs with** | P7.6, P7.1, P7.2 |
| **Owns** | `internal/goals/sink.go`, `internal/goals/jobs.go`, `internal/goals/sink_test.go`, `internal/goals/jobs_test.go` (**new**) |
| **May append to** | `TestNoAmountInALogOrAnEvent` (phase 5), with the job run over sentinel readings |
| **Must not touch** | `sources.go`, `offered.go`, `routes_*.go`, `service.go` |

**Builds.**

1. **The sink.** `Handle` runs synchronously inside `Publish`, so it does no I/O: it takes a lock, adds module ids to a set, and returns nil.
   - An event whose `Topics` hold the id of a module that has at least one offer in `s.deps.Src.GoalOffers` marks that module dirty. This one rule covers `integration.synced` after a module's sync and every write of a module whose `kit.Tells` names its own id.
   - The event `module.updated` marks every module dirty. Its type and the `modules` topic are the platform's names (`internal/httpapi/routes_modules.go`), declared as named constants in `sink.go`; they are not module ids.
   - Goals' own events mark nothing: Goals offers nothing.
   - The set of offering modules is worked out from `Src.GoalOffers` on first use (memory only) and kept. `Src` is empty in `New`.
2. **`Start`** marks every module dirty, so the first tick after a boot or after Goals is switched back on reads everything.
3. **The job.** `Jobs()` returns one `worker.Job{Name: "goals.sources", Every: time.Minute}`. One run:
   1. Take and clear the dirty set. If the clock says an hour has passed since the last full pass (kept in memory, read from `s.deps.Clock`), read every module instead and note the time.
   2. For each module to read: `sourcesReadable(module, today)`; for each row, find its offer with `s.offer(row.OfferKey)` and check it is among `home.LiveGoalOffers(ctx, s.deps)`. Not in code or not live: skip the row (P7.7 turns the skip into a pause). A paused row is skipped (P7.7 resumes it).
   3. Call `readSource`. An error is counted and remembered; the module is marked dirty again so the next tick retries; the other rows are still read. An offer whose module is off answers with an error ("the module is off"), not `missing`: that is "try later", never facts gone, so nothing is voided and `state` is not set to `missing`.
   4. Sum the counts by offer key.
4. **The log.** One `kit.Record` entry per run that wrote, changed, voided, superseded or restored anything, or in which a read failed: `Module: "goals"`, `Kind: "sources"`, `Started`, and `Facts` that are counts labeled by the offer key taken from the row and a word (`written`, `changed`, `voided`, `superseded`, `restored`, `skipped`, `failed`), each made with `kit.Count`. Never a value, a goal's title or a picked value. A failed read sets `Err`, wrapped as `goals: read source: %w`. A run that did nothing records nothing, or one entry with `Quiet` set if the platform's log expects a heartbeat; `TestTheSourcesJobLog` fixes which.
5. **The event.** After a run that changed any entry, the job publishes one `events.Event{Type: "goal.synced", Topics: []string{"goals", "todos"}}` on `s.deps.Bus`, with no data. A job is not a handler and has no `kit.Tells`; it publishes for itself, as `kit.Sync` does. A run that changed nothing publishes nothing.

**Tests** (in the package's external tests, on `moduletest.New(t, apitest.WithModules(...))` with Goals and a module built from an `offertest.Fake`; jobs are run by calling `env.Modules.Jobs()` as `internal/example/example_test.go` does; the clock is `env.Clock`).

| Test | Proves |
|---|---|
| `TestTheSinkOnlyMarksDirty` | `Handle` with a canceled context and a closed database still returns nil and marks the module; an event on a topic no offering module owns marks nothing; `module.updated` marks all |
| `TestTheJobReadsWhatIsDirty` | An event on the fake's topic, then one run: the fake's `Reads()` went up for its sources and for no other module's |
| `TestTheJobReadsEverythingHourlyAndAfterStart` | With nothing dirty, a run reads nothing; after `env.Clock.Advance(time.Hour)` a run reads every source; after `Start` a run reads every source |
| `TestRunningTheJobTwiceWritesOnce` | Two runs over one new reading: one entry, and `env.Published(t)` shows `goal.synced: goals,todos` exactly once |
| `TestAFailedReadIsTriedAgain` | `FailNext`: nothing written, `state` unchanged, the run is logged with its error, the next run writes |
| `TestTheSourcesJobLog` | Through `GET /logs` as a parent: one entry per run that did something, module `goals`, kind `sources`, facts that are counts; a run that did nothing is quiet |
| `TestNoAmountInALogOrAnEvent` (extended) | A sentinel value answered by the fake appears in no log, no `GET /logs` entry, no event and no notice |

**Done.**

- A reading answered by a module reaches a goal's entries within one tick of the module's event, with no code in the module.
- Running the job twice writes once and publishes once.
- `make check` is green.

Likely trips: no `context.Background()`: the job uses the `ctx` it is handed; `Handle` must not query; the literal `"goals"` is Goals' own id and is allowed, any other module id is not.

### P7.6 Offered types and their routes

| Field | |
|---|---|
| **Inputs** | [04](../architecture/04-plugin-seam.md) 3, 3.1, 4.1 (hand entries, backfill), 4.3 (the read in a request), 5, 8. [07](../architecture/07-backend-and-api.md) 5.1, 5.3, 5.4, 6. [02](../architecture/02-model.md) 9 (changing the type), 11.3. [03](../architecture/03-scoring.md) (the registry). [05](../architecture/05-widgets-and-boards.md) 4.4. |
| **Depends on** | P7.4 |
| **Runs with** | P7.5, P7.1, P7.2 |
| **Owns** | `internal/goals/offered.go`, `routes_sources.go`, `sourcestate.go`, their tests; and for this phase the phase 3, 5 and 6 files it must change: `routes_read.go`, `routes_goals.go`, `routes_entries.go`, `can.go`, `present.go`, `series.go`, `todos.go` (item 11 only; it passes to P7.7) |
| **May append to** | `internal/goals/queries.go` (at the end, under a comment naming the step); generated files (`make openapi`, `make types`); `docs/api.md`; [10-decisions.md](../architecture/10-decisions.md), "Build corrections" |
| **Must not touch** | `sources.go`, `sink.go`, `jobs.go`, `things.go` (the chain does not change), `internal/goals/score`, `internal/goals/types` (the registry is already open) |

**Builds.**

1. **`typeOf(o home.GoalOffer) (types.Type, error)`** in `offered.go`. It maps the offer's plain strings to `score.Shape`, `score.Direction`, `score.Aggregate` and `score.Counting`, fills what the offer left empty from `types.Generic(shape)`, and sets `Module`, `Hand` and `CatchUp`. An offer that fails `home.ValidGoalOffer` or holds a string it does not know is an error.
2. **`registry()`** builds one `types.Registry` on first use (`sync.Once`) from `types.NewRegistry(extra...)` over every offer in `s.deps.Src.GoalOffers`, on or off. Never in `New`. A bad offer fails the first use with an error that names the offer's key; `TestEveryOfferIsWellFormed` (phase 2) keeps that from reaching a real server.
3. **`list-goal-types`** answers the five built-in types, then each offer in `home.LiveGoalOffers`, in list order, with `module`, `fields`, `hand`, `audience`, `canCatchUp` and `openLabel` (the label half of `offer.Open` for an empty pick, or empty).
4. **`list-goal-type-choices`** (`GET /goal-types/{key}/fields/{field}/choices`, `auth.CapParent`): the offer's `Choices` for that field, called with the request's `ctx` so the module applies `kit.Sees` to its own things. 404 for a built-in type, an unknown field, a switch field, or an offer that is not live.
5. **`check-goal-type`** (`POST /goal-types/{key}/check`, `auth.CapParent`, `kit.Quiet("it reads and changes nothing")`): one answer holding the offer's `Check`, `Since`, `Suggest` and `Open` for what was picked. Nil functions answer their zero: state `ok`, no `since`, no suggestion, no link.
6. **`create-goal`** with an offered type:
   - Refused with `kit.Refuse` and a sentence when the type is not in `home.LiveGoalOffers` right now.
   - `picked` is checked against the offer's fields: every required field has a value, a `one` field has one, no key is unknown. A failure is `kit.Invalid`.
   - `offer.Check` is called; `missing` is `kit.Invalid` with the offer's sentence.
   - The goal's `shape`, `direction`, `aggregate`, `counting`, unit columns and step are copied from the type into the goal's own columns, as for a built-in type, so scoring never needs the registry.
   - The offer's `For`, `Frames`, `Periods` and `Rhythms` limit the input; `isCatchUp` true is refused unless the type's `CatchUp` is set.
   - In the creating transaction: the goal, its tracks, and one `goal_sources` row with `reads_from` the goal's `start_on`, `module` and `offer_key` from the offer.
   - After the transaction, one `readSource` before answering. Its failure does not fail the create: it is logged through `kit.Log(ctx, s.deps.Log)` with no value and the module is marked dirty.
7. **`Suggest` is copied once.** The suggestion reaches the form through `check-goal-type` and comes back as the target in `GoalInput`. The server stores the target it was sent and never calls `Suggest` again for that goal. Any later change of the target is an ordinary `update-goal` with a reason and a `target_milli` revision.
8. **`update-goal`** on a goal with a source: a `start_on` moved earlier sets `reads_from` to the new start (the next read backfills, as far as `since`); a `start_on` moved later leaves `reads_from` alone. A changed start runs one read in the request. A change of type follows [02](../architecture/02-model.md) section 9 through `types.CanBecome`: a built-in to an offered type that allows hand entries beside it makes a source row and runs one read, which may supersede; to an offered type with `GoalHandNone` it is the 422 that points to a replacement.
9. **`put-goal-source`** ("pick again"): in one transaction, end the live row today, void its live fed entries dated today, and insert a new row with the new pick and `reads_from` today; then one read. The void is what keeps today's reading from counting twice under two rows (section 8, call 5). Refused for a goal of a built-in type.
10. **`delete-goal-source`** ("keep logging by hand"): ends the row and changes `type_key` to `types.Generic(shape).Key` with a `type_key` revision. Allowed when the offer is gone from code or its `Hand` is beside; otherwise `kit.Refuse` with a sentence that points to "Put away".
11. **Hand entries.** `mayLog` step 6 ("the goal's type takes hand entries") reads the type's `Hand`: with `GoalHandNone`, `create-goal-entry` and a goal to-do tick are refused with a sentence, `GoalCan.canLogByHand` is false, and `GoalSourceState.openLabel` and `openUrl` carry `offer.Open(picked)`. **`Todos` leaves out a goal whose type's `Hand` is `GoalHandNone`**: there is nothing a person can do for it in Goals, so phase 6's `todos.go` sends no ask for any of its tracks or steps, on any date. The rule reads the type's declared `Hand` through `registry()` and nothing else (checklist line 3); a goal whose offer is `GoalHandBeside` sends its asks as a built-in goal does. This lands here because phase 8 may change no Goals file, and both of its offers take no hand entry.
12. **A hand tick on a day a fed entry already counts.** On a `days` goal, a hand tick for a track and day that already has a live fed entry writes nothing and answers that entry, as a doubled tick does ([02](../architecture/02-model.md), 8.2).
13. **`list-goal-entries`** sets `isPossibleDuplicate` from `possibleDuplicates` and `isSuperseded` from `superseded_by_id`. `list-goal-entry-edits` words a `supersede` row as kind `superseded`.
14. **`Audience` is a prefill, unless the offer locks it.** It is on `GoalType.audience` and nowhere else. `create-goal` writes exactly the rule its `seenBy` asks for through `kit.Show`; left out, the goal is seen as its container is, whatever the offer says. When the offer sets `AudienceLocked` (every offer whose unit is money), `create-goal` refuses any `seenBy` but parents, a goal left out of `seenBy` is written as parents, and no later write may widen who sees the goal or its container ([phase 8](phase-08-money-plugin.md), section 4.2, "The locked audience").
15. **A goal from an offer is seen through its own chain only.** `things.go` is unchanged. `GoalChoice.thing` is passed through and never consulted.
16. **`GoalDetail.picked`** is the stored map. The line "Follows: <name>" is resolved by the web from `list-goal-type-choices`, so a reader the module would not show the thing to gets no name.
17. **`list-goals?module=`** ([07](../architecture/07-backend-and-api.md) section 5.1, needed by [05](../architecture/05-widgets-and-boards.md) 4.4): narrows the list to goals whose live source's `module` equals the value. The value is data; Goals compares it and nothing else. It must land here, because phase 8 may not change a Goals file.
18. **`create-goal-repeat`** hands the source on: the old goal's live row gets `ended_on` its `due_on`, and the repeat gets a new row with the same `offer_key`, `module` and `picked`, `reads_from` its `start_on` (the day after). The old row is still read up to its `ended_on` (`sourcesReadable` keeps a row until the day after it ends; `readSource` never asks past `ended_on`), so a repeat made before the old goal's last day loses nothing, and no day belongs to both rows.
19. `docs/api.md` gains the four operations and the `module` filter; [07](../architecture/07-backend-and-api.md) section 8.2 already holds the no-to-do rule.

**Tests** (`moduletest.New(t, apitest.WithModules(...))` with Goals and an `offertest.Fake` module, through HTTP).

| Test | Proves |
|---|---|
| `TestEveryOfferBecomesAType` | Table over `typeOf`: each shape and counting; fields left empty come from the generic type; an unknown string is an error |
| `TestOfferedTypesAreListedWhileTheirModuleIsOn` | `list-goal-types` holds the five built-ins and the fake's type with its fields; with the module switched off it holds five |
| `TestChoicesAreForTheReader` | The route calls `Choices` with the requester's principal in `ctx` (the fake records it); 404 for a built-in key, an unknown field and an off module; a kid's client is refused by capability |
| `TestCheckGoalType` | State, since, suggestion and link for a pick; zeros for nil functions; nothing is written |
| `TestAGoalFromAnOfferReadsAtOnce` | The create's answer already holds entries for readings before today; one live source row |
| `TestCreateIsRefusedForATypeNotInTheCatalogue` | 409 with a sentence for an off module and for an unknown key; 422 for a missing required field, an unknown field key, and a pick `Check` calls missing |
| `TestASuggestedTargetIsCopiedOnce` | After create the fake's suggestion changes; the goal's target does not, and `Suggest` was not called again; a later target change is a revision |
| `TestHandEntriesAreRefusedWhenTheOfferKeepsTheNumber` | `GoalHandNone`: `create-goal-entry` is refused with a sentence, `canLogByHand` is false, the link is on the wire. `GoalHandBeside`: the entry is written |
| `TestAGoalThatTakesNoHandEntrySendsNoTodo` | `GET /todos` for a day on which a goal of a `GoalHandNone` offer has an open ask holds no to-do of that goal, for a parent and for an owner; the same goal made from a `GoalHandBeside` offer, and from the matching built-in type, sends one |
| `TestAHandTickOnAFedDayWritesNothing` | Item 12 |
| `TestAudienceIsOnlyAPrefill` | An offer with `GoalAudienceParents`: a goal made with no `seenBy` is seen by a kid who sees its container; made with `seenBy: parents` it is 404 for the kid |
| `TestAnOfferedGoalIsSeenByItsOwnChain` | A goal whose pick names a `thing` no rule shows to a kid is still read whole by a kid who may see the goal |
| `TestPickAgainStartsANewSource` | Old row ended, its entries before today kept, today's fed entry voided and copied again under the new row, the total counted once |
| `TestKeepLoggingByHand` | Row ended, type is the shape's generic built-in with a `type_key` revision, a hand entry is now accepted; refused for a live `GoalHandNone` offer |
| `TestMovingTheStartBackBackfills` | `reads_from` follows the start; the earlier readings are copied |
| `TestARepeatTakesTheSourceOn` | A repeat made five days before the old goal ends: readings up to the old `due_on` land on the old goal, later ones on the repeat, none on both |
| `TestGoalsCanBeListedByModule` | `list-goals?module=` answers only goals with a live source of that module |
| `TestOfferedAndBuiltInScoreAlike` | A goal of the fake's type and a goal of the matching built-in type, with the same definition and the same entries (one fed, one logged by hand), answer equal `tracks` on the wire, field for field; and in `score`'s own table test the two definitions give equal `Facts` |

**Done.**

- A parent can make a goal from the fake offer through HTTP and read it back with its source.
- No handler holds a module's name; `TestGoalsNamesNoModule` passes.
- `make openapi` and `make types` are committed; `TestEveryWriteSaysWhatItTells`, `TestEveryOperationEnforcesItsCapability` and `TestASwitchedOffModuleDoesNotAnswer` pass with the four new operations.
- `make check` is green.

Likely trips: a handler ends in `kit.Fail(ctx, s.deps.Log, err)` and writes no status code; `put-goal-source` and `delete-goal-source` are `kit.Tells("goal.changed", "goals", "todos")` and `check-goal-type` is `kit.Quiet` with `kit.Status(200)`; each handler finds its goal first and answers 404 before any rule, so `TestEveryOperationEnforcesItsCapability` needs nothing added to `forbiddenInHandler`; a query's row type never goes on the wire.

### P7.7 Lifecycle: pause, resume, not answering, gone

| Field | |
|---|---|
| **Inputs** | [04](../architecture/04-plugin-seam.md) section 7 (every row of both tables). [02](../architecture/02-model.md) 10, 11. [03](../architecture/03-scoring.md) (`Definition.ScoreUntil`, `Count`). [07](../architecture/07-backend-and-api.md) 3.3, 8.2, 10.1 (`GoalRollup`: a paused goal is in neither count). `internal/kit/connect.go` (`IntegrationOf`, `IntegrationState`), `internal/store/integrations.go` (`Integration`, `OKAt`), `internal/store/integration_accounts.go` (`IntegrationAccounts`). |
| **Depends on** | P7.5, P7.6, P7.1 |
| **Runs with** | P7.8 |
| **Owns** | `internal/goals/jobs.go` and `sourcestate.go` (passed on from P7.5 and P7.6), `internal/goals/lifecycle_test.go` (**new**); and for this step `present.go`, `rollup.go`, `todos.go` (after P7.6's one rule), `routes_entries.go` |
| **May append to** | `internal/goals/queries.go` |
| **Must not touch** | `sources.go`, `sink.go`, `offered.go`, `routes_sources.go`, `internal/goals/score` |

**Builds.** A source's condition is worked out from four inputs; only `state` and `paused_on` are stored.

1. **Who answers "is the module on".** The request path (catalog, create, pick again) uses `home.LiveGoalOffers`, built in P7.6. As built in phase 2 it drops the offers of any module with an "off" switch row, core modules included; settle that before this step ([10-decisions.md](../architecture/10-decisions.md) section 6, question 37). The job asks `kit.ModuleOn(ctx, s.deps, row.Module)` once per distinct module among `sourcesModules`, because it must also answer for a row whose offer is no longer in code. The id comes from the row.
2. **Pause.** In each run, before reading, for each readable row: when its module is off, or its offer key is not in the registry, and `paused_on` is empty, set `paused_on` to today. A paused row is not read. Counted as `paused` in the run's log.
3. **What paused means**, on every read of a goal with `paused_on` set:
   - The kernel is handed `ScoreUntil: paused_on`, as it is for a closed goal.
   - `GoalSourceState.state` is `paused`, `pausedOn` is the day, and `pausedReason` is `module_off` when the offer is still in the registry and `gone` when it is not. The tile's words are the web's; the module's name comes from the platform's module list by `module`.
   - `canLogByHand` is false and `create-goal-entry` is refused with a sentence.
   - `Todos` leaves the goal out (phase 6's `todos.go`).
   - The container roll-up leaves the goal's tracks out of `counts`, `goalsOpen` and `goalsDone`; the goal is still in the container's rows.
   - A goal whose offer is gone draws as `registry().For(key, shape)`, the shape's generic type.
4. **Resume.** When a paused row's module is on and its offer is in the registry: in one transaction, work out `since`; if `since` is after `paused_on`, write one `goal_skips` row of kind `paused` for the goal, from `paused_on` to the day before `since`, with `created_by_id` empty and for everyone on it (`person_id` empty); clear `paused_on`; then read from `reads_from`, which fills every day the module can still answer. When `since` is not after `paused_on` no skip is written. Counted as `resumed`.
5. **The module was off when the goal would be made.** Already refused by P7.6. This step adds nothing but the test.
6. **Not connected or failing** (the offer has an `Integration`): never paused, nothing stored. `sourceState` finds the integration with `kit.IntegrationOf`, reads what the platform keeps for it through the store, and asks `kit.IntegrationState`. When the answer is `needs_setup`, `needs_connecting` or `failing`, the wire `state` is `not_connected` (unless the stored state is worse: `missing` wins). `lastReadAt` is then the integration's `OKAt`, the last time the outside system answered; for an offer with no integration it is `goal_sources.last_read_at`. The web words "Last read N days ago" from it.
7. **Partial.** `state = partial` and the offer's sentence are stored by `readSource` already. This step proves the opened goal carries the sentence and that the list answer for a tile is unchanged apart from the state value.
8. **Missing.** `state = missing`. Entries stay. The row is still read on the hourly pass in case the thing returns. "Pick again" is `put-goal-source`.
9. **The offer is gone from code.** Paused with reason `gone`. `delete-goal-source` is allowed for it (P7.6) when `types.CanBecome` accepts the change, and makes it a hand-logged goal of its shape's generic type; a money-kind total cannot become `count`, so it is a replacement ([04](../architecture/04-plugin-seam.md) section 7).
10. **Goals itself switched off and on.** `whileOn` rests the job; `Start` marks everything dirty (P7.5). This step adds the test.

**Tests** (`moduletest.New` with Goals and an `offertest.Fake` module; switches through `PUT /modules/{id}` as a parent; the clock moved with `env.Clock.Advance`).

| Test | Proves |
|---|---|
| `TestAModuleSwitchedOffPausesItsGoals` | After the switch and one run: `paused_on` is today, the fake's `Reads()` stops rising, new readings write no entry, `get-goal` says `paused` with `module_off`, a hand entry is refused, the goal has no to-do, history is still read |
| `TestAPausedGoalIsScoredAsOfThePause` | The clock moves three windows on: the streak and the record are those of `paused_on`; no window after it is a miss |
| `TestAPausedGoalIsLeftOutOfItsContainer` | The roll-up's counts and `goalsOpen` drop by the goal; the container's rows still hold it |
| `TestSwitchedBackOnReadsTheGap` | With no `since`: after the switch and one run `paused_on` is empty, the gap's readings are entries, no skip was written, the streak runs through |
| `TestAGapTheModuleCannotAnswerIsSkipped` | With `since` moved inside the gap: one `paused` skip from `paused_on` to the day before `since`, no miss in the record, a window the row covers whole has the outcome `skipped`, the streak neither broken nor extended across it, and `GoalDetail.skips` lists the row with kind `paused` |
| `TestAFailingIntegrationDoesNotPause` | An offer with an `Integration` whose kept row says failing: `state` is `not_connected`, `paused_on` stays empty, entries are still scored through today, `lastReadAt` is the integration's last answer |
| `TestPartOfThePickIsGone` | `partial` and the sentence on `get-goal`; entries kept; new readings still copied |
| `TestAllOfThePickIsGone` | `missing`; entries kept; the hourly pass still asks; `put-goal-source` starts a new row |
| `TestAnOfferGoneFromCode` | The module is listed without the offer (a second `WithModules` list over the same database): paused with `gone`, scored and drawn as the generic type, "keep logging by hand" works |
| `TestGoalsSwitchedOffAndOn` | The job rests while Goals is off; the first run after it is back reads every source |

**Done.**

- Every row of 04's lifecycle table has a test.
- Switching a module off and on needs no restart and breaks no streak.
- `make check` is green.

Likely trips: "a service never checks its own switch" (`CLAUDE.md`): Goals asks about other modules only, with ids read from rows; the paused skip must satisfy `goal_skips`' CHECK (`kind = 'paused'` needs a `goal_id` and no `created_by_id`); nothing here raises a notice, the platform's `admin.integration` is the alert.

### P7.8 The form on the web

| Field | |
|---|---|
| **Inputs** | [05](../architecture/05-widgets-and-boards.md) 7.6, 11.1, 11.2, 11.3, 11.5. [04](../architecture/04-plugin-seam.md) 6 (the table "How Goals uses the two lists"), 8. `docs/testing.md`. `web/src/shared/board/useSavedBoard.ts` (`useSaveBoard`). |
| **Depends on** | P7.2, P7.6 |
| **Runs with** | P7.9, P7.7 |
| **Owns** | `web/src/modules/goals/form/GoalForm.tsx` and its test (phase 5), `form/OfferFields.tsx`, `form/TemplatePicker.tsx`, `form/SourceSheet.tsx` (all **new**), `api/useGoalTypeChoices.ts`, `api/useCheckGoalType.ts`, `api/usePutGoalSource.ts` (all **new**) |
| **May append to** | `web/src/modules/goals/module.ts` (one sheet), `web/src/test/wireFixtures.ts`, `docs/catalogue.json` |
| **Must not touch** | The tile files (P7.9), `web/src/shared/board`, `web/src/shared/ds`, any other module's folder |

**Builds.**

1. **The picker** ("What kind"): the server's `list-goal-types`, built-in types first, then offered types grouped under their module's name (from the platform's module list by `module`). An offered type's icon is `useRegistry().goalOffer(typeKey)?.icon`; with no entry, the shape's own icon. Above the types: the templates from `useRegistry().goalTemplates` whose `type` the server listed. A template whose type is not listed is not drawn.
2. **`OfferFields`**: the type's `fields` drawn by the shared `Form`: `one` as a select, `many` as the many-choice field of P1.11, `switch` as a switch. Choices come from `useGoalTypeChoices(typeKey, fieldKey)`, fetched when the field opens, grouped by `group`. No module code runs in the form and no component exists for one module's fields.
3. **After a pick**: `useCheckGoalType` shows the offer's sentence when the state is not `ok`, how far back the source goes (`since`), the link (`openLabel`, `openUrl`) and, when a suggestion came back, copies it once into the target field, which stays editable.
4. **Limits from the type**: whose it can be, the frames, periods and rhythms on offer, and the catch-up switch only when `canCatchUp` is true. The switch starts off.
5. **"Who sees it"** starts on "Parents only" when the type's `audience` says so, and on "The same as <container>" otherwise. When the person widens it from the prefill the form says once: "Everyone who sees this goal sees its amounts." When the type is locked (`AudienceLocked`), the field shows "Parents only" and cannot be changed. A template cannot skip this step.
6. **A template**: choosing one opens the same form with `form` as its starting answers (`dueInDays` counted from `useNow()`, never `new Date()`); every answer can be changed. On save: `create-goal`; then the template's tiles are saved as the goal's own board, `goals.goal.<seriesId>`, through the board engine's own write (`useSaveBoard`), a `goals.goal` tile saved as the goal's kept placement through `goalPlacement(goal, size)` (`id: 'goals.goal:<seriesId>'`, `settings: { seriesId }`), every other `TemplateTile` a placement whose id is the widget's id. A tile whose widget is not in the registry is left out. If the board write fails the goal stays, the form says the layout was not saved and offers to try again.
7. **`SourceSheet`**: the sheet `goals.source` (`defineSheet`), opened by id with the goal's series id. It is "pick again": the goal's type's fields through `OfferFields`, the same check, and `usePutGoalSource`. P7.9's tile opens it by id with `useOpenSheet`, so the two steps share no file.
8. The form holds **no table keyed by type** and no module id. Every write is a `useChange` in a named hook; every read a `useQuery` in a named hook under `keysFor('goals')`.

**Tests** (`renderModule(goalsModule, { at, api, beside: [offerModule] })` over `stubApi` and `wireFixtures`; assertions by role, label and text).

| Test | Proves |
|---|---|
| "offers what the server lists" | Five built-in types and the offered one, with the offering module's icon; with the type absent from the server's list, neither it nor its template is drawn although the manifest is mounted |
| "draws an offer's fields from the server" | A `one`, a `many` and a `switch` field with their labels and help; choices are asked for when the field opens; a required field left empty stops the save with a sentence |
| "copies a suggested target once" | The target field is filled after the pick and is not overwritten when the pick is changed after the person typed |
| "starts Who sees it where the offer says, and says what widening means" | The prefill and the one sentence |
| "shows the catch-up switch only when the type allows it" | Off by default; absent otherwise |
| "makes a goal and its board from a template" | The form opens prefilled; on save `POST /goals` is sent, then `PUT /boards/{key}` with the template's tiles; the `PUT /boards/{key}` body holds exactly one goal tile, with the new series id; a tile naming an unknown widget is left out |
| "keeps the goal when the board is not saved" | `refuse(500, ...)` on the board write: the goal's sheet still opens, the sentence and "Try again" are shown |
| "says no when the type is gone" | `refuse(409, sentence)` on create shows the server's sentence |
| "picks again" | `SourceSheet` sends `PUT /goals/{id}/source` with the new pick |

**Done.**

- With only Goals mounted the form offers five types and is unchanged from phase 5.
- With `offerModule` beside it, a goal and its board are made from a template.
- `make check` is green (`make catalogue` committed for the new sheet).

Likely trips: bases from `@/shared/ds` only (`Form`, `Button`, `Callout`, `Text`); `QueryState` for every query; no `invalidateQueries` after a write; an icon is `<Icon of={...} />`; no color.

### P7.9 Tiles on the web

| Field | |
|---|---|
| **Inputs** | [05](../architecture/05-widgets-and-boards.md) 4.2, 4.3 (`goals.goal`, `goals.activity`, `goals.feed`, `goals.all`), 4.4, 5.1, 7.4. [04](../architecture/04-plugin-seam.md) 4.1, 4.2, 7. `docs/widgets.md`. |
| **Depends on** | P7.2, P7.6, P7.7 |
| **Runs with** | P7.8 |
| **Owns** | In `web/src/modules/goals`: `widgets/feed.ts` and `tiles/FeedTile.tsx` (both **new**), `GoalTile.tsx`, `tiles/ActivityTile.tsx`, `tiles/AllTile.tsx`, `widgets/all.ts`, `goalsBoard.ts` (`goalOutline`), `sourceWords.ts` (**new**), `api/useDeleteGoalSource.ts` (**new**), the previews and tests of those tiles |
| **May append to** | `web/src/modules/goals/widgets.ts`, `module.ts`, `web/src/test/wireFixtures.ts`, `docs/catalogue.json` |
| **Must not touch** | `form/` (P7.8), `web/src/shared`, any other module's folder |

**Builds.** The widget for a goal's source is `goals.feed`. Phase 4 left it for this step: it is added in `widgets/feed.ts` with `subject: 'goals.goal'`, sizes `1x1`, `2x1`, `2x2`, `parse: noSettings` and a `Preview`, and one line in `widgets.ts`.

1. **`sourceWords.ts`**: one function from a `GoalSourceState` and the platform's module list to the line a tile shows. It is the only place these words are written:

   | State | Line |
   |---|---|
   | `paused`, `module_off` | "Paused · <module name> is switched off" (the name from the module list by `module`) |
   | `paused`, `gone` | "Paused · this kind of goal is no longer available" |
   | `missing` | "No longer there · pick again or put it away" |
   | `not_connected` | The figures stay, with a quiet "Last read N days ago" (N from `lastReadAt` and `useNow()`; "today" when zero) |
   | `partial` | Nothing on the tile; the offer's `detail` sentence in the opened goal |
   | `ok` | Nothing |

2. **`goals.goal`**: a paused goal shows the paused line in place of its status chip. No log control when `can.canLogByHand` is false (paused, or the offer keeps the number).
3. **`goals.feed`** (the source panel in the opened goal): the type's label, the state line, the offer's `detail`, "Last read", "Follows: <label>" resolved from `list-goal-type-choices` for this reader (no name when the reader gets no such choice), the link (`openLabel`, `openUrl`) as a `TextLink`, and for a parent the actions the state allows: "Pick again" (opens the sheet `goals.source` by id), "Put it away" (the phase 6 action), "Keep logging by hand" (`useDeleteGoalSource`, shown when the offer is gone or `hand` is `beside`). At `2x2` it draws `useRegistry().goalOffer(typeKey)?.Detail` when the module declared one. For a goal with no source it draws nothing.
4. **`goals.activity`** on a goal's board: a fed entry has no edit control; a live hand entry with `isPossibleDuplicate` carries a "possible duplicate" mark with, for a parent, the ordinary remove; a hand entry with `isSuperseded` is listed as history, struck through by the part's `tone`, with words that say a reading took its place.
5. **`goalOutline`** gives a goal that has a source `goals.feed` `1x1` in place of the example tile. It branches on "has a source", never on a type key.
6. **`goals.all`** takes one stored setting, `module`, that no field in the panel covers (its parser wraps `fieldSettings` with the extra key, as `docs/widgets.md` allows), and passes it to `list-goals?module=`. Goals holds no module id: the value is written by whichever board names the widget.
7. Every amount is drawn through `Figure`; the lines above hold no figure.

**Tests** (`renderUi` per tile and `renderModule` for the opened goal, with `beside: [offerModule]`).

| Test | Proves |
|---|---|
| "says a goal is paused and why" | Both paused lines; no log control; the module's name comes from the stubbed module list |
| "keeps its figures and says when it last read" | `not_connected` with `lastReadAt` three days before the stubbed now reads "Last read 3 days ago" |
| "draws no log control when the offer keeps the number, and the link instead" | `hand: none` |
| "shows where a goal's numbers come from" | `goals.feed` at each size: label, sentence, link; the `Detail` panel at `2x2` only when the manifest has one; nothing for a goal with no source |
| "offers pick again, put away and keep logging by hand when the state allows" | Each action against each state, as a parent; none as a kid |
| "names what it follows only to a reader who may see it" | With the choice absent from the stubbed answer, no name |
| "flags a possible duplicate and shows a superseded entry as history" | The two marks in `goals.activity`; a fed entry has no edit control |
| "narrows the list to one module's goals" | `goals.all` with the stored setting sends `module` on the query |
| Each of the above with numbers hidden | No figure is readable; the lines stand |

**Done.**

- Every state of [04](../architecture/04-plugin-seam.md) section 7 has words on a tile, written in one file.
- `web/src/modules/goals` holds no module id, no offer key and no table keyed by type.
- `make catalogue` is committed.
- `make check` is green.

Likely trips: a widget names an owner and an emphasis, never a color; a list that can outgrow its tile is a `ScrollList`; `useNow()` and `lib/dates` for "N days ago", never `Date.now()`; a module's words ("account", "category", the link's label) come from the server and are never typed in Goals.

### P7.10 Exit: `TestAnOfferBecomesAGoal`

| Field | |
|---|---|
| **Inputs** | [04](../architecture/04-plugin-seam.md) sections 9 and 10.2. `internal/example/example.go`, `internal/example/example_test.go`, `internal/modules/modules.go` (the `goals` entry of `New`), `internal/apitest/apitest.go` (`WithModules`). `docs/building-a-module.md`. |
| **Depends on** | P7.1 to P7.9, all merged into `goals/phase-07` |
| **Runs with** | Nothing |
| **Owns** | `internal/example` for this phase; `internal/modules/seam_test.go` (**new**); `web/src/modules/goals/offered.test.tsx` (**new**); the two new tests in `internal/modules/modules_test.go`; `docs/building-a-module.md` |
| **May append to** | [10-decisions.md](../architecture/10-decisions.md), "Build corrections" |
| **Must not touch** | Any non-test file under `internal/goals`, `internal/year`, `web/src/modules/goals`. A defect found here goes back to the step that owns the file. |

**Builds.**

1. **Test hooks on the example**, if P2.6 did not leave them: a way for a test to take one watering back out of the list, and a way to remove a plant. They are exported methods on the example's service, not routes; exported, because the test that calls them is in another package (item 2).
2. **`TestAnOfferBecomesAGoal`** in `internal/modules/seam_test.go` (**new**, package `modules_test`): `moduletest.New(t, apitest.WithModules(...))` with two modules, Goals and the example, a stopped clock, the made-up family.

   Where the test lives is a rule, not a convenience. `apitest.WithModules` takes a hand-built `func(home.Deps) []modules.Module`, so whoever lists Goals must import `internal/goals` and `internal/year`. `internal/modules` is the one package that may import every module; the mirror rule of section 4 forbids that import to `internal/example`, test files included, and `TestNoModuleReachesIntoGoals` (item 4) already leaves `internal/modules` out. The list is built in the test as two entries: the `goals` entry with the same services `modules.New` gives it (`goals.New(deps.For("goals"))`, `year.New(deps.For("goals"))`), and the example's entry as `internal/example/example_test.go` writes it (`example.New(deps)`). `internal/modules` does not import `internal/example` in non-test source and still does not: only `seam_test.go` does. The example's own tests stay in `internal/example` and import nothing of Goals.

   It walks every row of 04, section 10.2, in order:

   | # | Step | Asserts |
   |---|---|---|
   | 1 | Read the catalog of types | `example.waterings` is listed with its field `plant`; the field's choices are the plants |
   | 2 | Make a goal from it, 3 a week | A live source; the answer already holds entries for waterings before today |
   | 3 | Water the plant through the example's own endpoint, run the jobs | One new entry with origin `source`; `env.Published(t)` shows `goal.synced: goals,todos`; the track reads 1 of 3 |
   | 4 | Run the jobs again | No new entry, no event |
   | 5 | Advance a day, log a hand tick for today, water the plant, run the jobs | The hand entry is voided with its superseded mark; the count is 2, not 3 |
   | 6 | Take that watering back out | The fed entry is voided; the hand entry is live again; the count is still 2 |
   | 7 | Read a built-in habit goal given the same definition and the same days by hand | Its `tracks` equal the offered goal's: the kernel sees no difference |
   | 8 | Switch the example off, run the jobs | The catalog no longer lists the offer; the goal reads paused with its history; a hand entry is refused; a create from the offer is refused |
   | 9 | Advance two days, switch it back on, run the jobs | The gap is read; `paused_on` is cleared; no streak was broken; with the example's `Since` inside the gap, one `paused` skip covers the rest |
   | 10 | Remove the plant, run the jobs | The source reads `missing` with the offer's sentence; its entries are still there |
   | 11 | Read as Fi, who may not see the goal | The goal is 404; nothing about its source is in any list he is answered |

   The test reads entries, the source and the skip through HTTP only. It names no `goal_*` table.
3. **`TestTheExampleKnowsNoGoals`** in `internal/example/example_test.go`: no Go file of the package, test files included, imports anything under `internal/goals` or `internal/year`; the non-test source holds no string that names a `goal_` table, and publishes nothing on the `goals` topic.
4. **`TestNoModuleReachesIntoGoals`** in `internal/modules/modules_test.go`: no non-test Go file under `internal/` outside `internal/goals`, `internal/year` and `internal/modules` imports `internal/goals` or anything under it, or holds a string literal naming a `goal_` table.
5. **`TestCatalogueNamesOnlyOfferedTypes`** in `internal/modules/modules_test.go` ([04](../architecture/04-plugin-seam.md), open point 9): reads `docs/catalogue.json` and fails when a `goalTemplates` entry's `type` or a `goalOffers` entry's `type` is neither a built-in key (`types.NewRegistry()`) nor an offer of `modules.New(home.Deps{})`. No real module has an offer in this phase, so the check itself is a function tested over a made-up catalog with one good and one bad entry.
6. **The screen walk**, `web/src/modules/goals/offered.test.tsx`: `renderModule(goalsModule, { beside: [offerModule] })`: pick the template, fill the offer's field, save; the new goal's board holds the template's tiles; with the source `paused` in the stubbed answer the tile says so; with the offered type absent from the catalog the template is not offered.
7. **`docs/building-a-module.md`**: the subsection "Offering something as a goal" that P2.6 wrote gains the eight steps of [04](../architecture/04-plugin-seam.md) section 10, the tests of 10.1, and `offertest.Fake`.
8. **The written walk**, in the phase's pull request: each of the eleven rows, as which reader and at which clock, and what the answer was.

**Done.**

- `TestAnOfferBecomesAGoal` passes on `goals/phase-07`.
- `TestGoalsNamesNoModule`, the import tests, `TestTheExampleKnowsNoGoals` and `TestNoModuleReachesIntoGoals` pass: the seam is closed in both directions.
- `make check` is green.

## 6. Shared files in this phase

| File | Owner | Others |
|---|---|---|
| `internal/store/migrations/00032_goal_sources.sql`, its round-trip seeder, `migrations.lock` | P7.3 | Nobody. A second schema need found later goes back into this file before the phase merges; after that it is a new migration. |
| `internal/goals/queries.go` | P7.3 | P7.4, P7.6, P7.7 append at the end under a comment naming the step |
| `internal/goals/service.go` | P7.3 | Nobody |
| `internal/wire/goals*.go` | P7.3 | Nobody. A web step that lacks a field reports it; P7.3's owner adds it. |
| `internal/home/home.go`; one line of `connect` in `internal/modules/modules.go` | P7.1 | Nobody |
| `internal/home/goaloffers.go`, the `Contract` helper in `internal/home/offertest` | Not edited (phase 2) | A defect in the seam's declarations is a correction to 04 first, then a shared step |
| `internal/home/offertest/fake.go` | P7.4 | Used by P7.5, P7.6, P7.7; not edited |
| `internal/goals/sources.go` | P7.4 | |
| `internal/goals/sink.go` | P7.5 | |
| `internal/goals/jobs.go` | P7.5, then P7.7 | |
| `internal/goals/offered.go`, `routes_sources.go` | P7.6 | |
| `internal/goals/sourcestate.go`, `present.go`, `routes_entries.go` | P7.6, then P7.7 | |
| `internal/goals/routes_read.go`, `routes_goals.go`, `can.go`, `series.go` | P7.6 | |
| `internal/goals/todos.go` | P7.6, then P7.7 | |
| `internal/goals/rollup.go` | P7.7 | |
| `web/src/shared/board/module.ts`, `registry.ts`, `catalogue.ts`, `goalOffer.ts`, `goalTemplate.ts`; `web/src/test/offerModule.ts` | P7.2 | |
| `web/src/modules/goals/form/*`, `api/useGoalTypeChoices.ts`, `api/useCheckGoalType.ts`, `api/usePutGoalSource.ts` | P7.8 | |
| The Goals tile files (`widgets/feed.ts`, `tiles/FeedTile.tsx`, `GoalTile.tsx`, `tiles/ActivityTile.tsx`, `tiles/AllTile.tsx`, `widgets/all.ts`), `goalsBoard.ts`, `sourceWords.ts`, `api/useDeleteGoalSource.ts` | P7.9 | |
| `web/src/modules/goals/module.ts`, `widgets.ts` | Append-only | P7.8 (one sheet), P7.9 (one line in `widgets.ts` for `goals.feed`) |
| `internal/example`, `internal/modules/seam_test.go` (**new**), `internal/modules/modules_test.go` (new tests), `docs/building-a-module.md` | P7.10 | P7.1 extends one existing test in `modules_test.go` |
| `web/src/lib/wire.ts`, `web/src/lib/routes.ts`, `api/openapi.json`, `docs/catalogue.json` | Generated | Regenerated by every step that changes a source; never merged by hand |
| `internal/wire/wire_test.go`, `web/src/test/wireFixtures.ts`, `web/src/shared/board/index.ts` | Append-only | |
| `docs/modules.md`, `docs/widgets.md` | P7.2 | |
| `docs/api.md` | P7.6 | |
| [10-decisions.md](../architecture/10-decisions.md), "Build corrections" | Append-only | Every step that corrects a doc |

## 7. Exit check

The exit step is P7.10. A reviewer, on `goals/phase-07` after P7.10 merges into it:

1. Runs `make db-up` and `make check`. It is green.
2. Runs `go test ./internal/modules -run TestAnOfferBecomesAGoal -v` and reads the eleven rows against [04](../architecture/04-plugin-seam.md), section 10.2.
3. Runs `go test ./internal/goals/... ./internal/modules/... ./internal/example/... -run 'NamesNoModule|ReachesIntoGoals|KnowsNoGoals|CatalogueNamesOnlyOfferedTypes'`.
4. Reads the diff against the checklist of section 4, line by line, over `git diff goals/phase-06...goals/phase-07 -- internal/goals internal/year internal/wire web/src/modules/goals`.
5. Greps that diff for the words of line 11 and for any module id. The only hits allowed are in test files.
6. Confirms `git diff --stat goals/phase-06...goals/phase-07` shows no file outside the table of section 6, and no file under `internal/money`, `internal/chores` or any other real module.
7. Runs the generators (`make types`, `make openapi`, `make catalogue`, `make migrations-lock`) and sees no diff.
8. Reads the written walk in the pull request.
9. With only Goals switched on in a seeded worktree database, opens the new-goal form once: five types, no template, and the phase 6 screens unchanged. This is one read-only look by the reviewing agent; no harness is built for it and the owner is not waited for.

The phase is then one pull request from `goals/phase-07` into `goals/phase-06`. Only the owner merges into `main`, and nothing waits for that: `goals/phase-08` is cut from `goals/phase-07` as soon as this check passes, and must show a zero diff against it in the paths of step 4. This phase has nothing only the real wall can judge; if a step finds something, it is a row for [wall-checks.md](wall-checks.md) and does not hold the phase.

## 8. Risks and what is not verified

**Calls made in this document** that the sources did not settle. Each is for [10-decisions.md](../architecture/10-decisions.md).

| # | Call | Why |
|---|---|---|
| 1 | `home.Deps` carries the answer for `kit.ModuleOn` as an interface on `Sources` (`Sources.Modules`), filled in `connect`. | `Deps` is copied by value before the registry exists; `Src` is the one shared pointer. This needs one line in `internal/modules/modules.go`, [README.md](README.md) section 5.3 gives that line to P7.1. |
| 2 | The job asks `kit.ModuleOn` per module id read from a row; the request path asks `home.LiveGoalOffers`. | 04 section 7 names only `LiveGoalOffers`, which cannot answer for an offer that is gone from code. The two can disagree for a module that is in no list (`LiveGoalOffers` follows `liveSources` and treats an unswitched id as on; `Registry.Enabled` treats an unlisted id as off). A source of an unlisted module is therefore paused with reason `gone`, which is the intended reading of "a removed module". |
| 3 | `GoalSourceState.pausedReason`, `GoalEntry.isSuperseded` and the edit kind `superseded` are on the wire, as 07 section 10.1 lists them. | They tell the two paused lines apart and mark a superseded hand entry. None names a module. 07 section 10.1 carries all three. |
| 4 | `list-goals?module=` is built in P7.6. | [05](../architecture/05-widgets-and-boards.md) open point 1 needs it for `goals.all` on another module's board, and phase 8 may not touch Goals. If the owner drops that tile, the filter is unused and harmless. |
| 5 | "Pick again" voids the old row's fed entries dated today. | 04 and 07 say the old row ends today and the new one reads from today. Without the void, today's reading is live under both rows. Ending the old row yesterday is not possible for a source made today (`ended_on >= reads_from`). |
| 6 | A source handed to a repeat keeps being read up to its `ended_on`. | 07 ends the old row on the old goal's last day; a repeat made before that day would otherwise lose the readings in between. `sourcesReadable` reads a row until the day after it ends. |
| 7 | A reading on a `days` goal is stored as a tick of 1000. | 04 does not say what value a days-counting reading carries. The kernel counts distinct days either way; a uniform value keeps the entry list honest. |
| 8 | A hand tick on a day a fed entry already counts writes nothing and answers the fed entry. | Supersede runs only when a fed entry is inserted; without this a later tap would sit beside it as a permanent "possible duplicate". |
| 9 | "Last read N days ago" counts from the integration's last answer (`store.Integration.OKAt`), not from `goal_sources.last_read_at`. | Goals' own read of the module's tables succeeds while the outside system is failing, so `last_read_at` would always say today. |
| 10 | The screen half of the fake offer is `web/src/test/offerModule.ts`, mounted with `renderModule`'s `beside`. | The planner's brief says the example module's manifest gains an offer and a template. There is no `web/src/modules/example`, and adding one breaks `TestTheListMatchesTheFrontend`. |
| 11 | `offertest.Fake` is a platform test helper built in P7.4. | Goals' own tests need an offer they can steer (a `Since`, a failure, a state) without editing `internal/example`, which P7.10 owns. |
| 12 | "Pick again" is a sheet, `goals.source`, opened by id. | It lets P7.8 and P7.9 run in tandem with no shared file. |
| 13 | "`Suggest` copied once into the target with a revision" is read as: copied once by the form at creation; a revision is written only by a later `update-goal`. | A goal's first target has no revision in [02](../architecture/02-model.md). |
| 14 | A goal whose type's `Hand` is `GoalHandNone` sends no to-do (P7.6, item 11). | P6.4 sends one to-do per track with an ask, and P7.6 refuses the tick for such a goal, so the ask could never be ticked. Phase 8's offers both take no hand entry and phase 8 may change no Goals file. [04](../architecture/04-plugin-seam.md) section 4.1 and [07](../architecture/07-backend-and-api.md) section 8.2 state the rule; [09](../architecture/09-plugins.md) section 2.7 point 3 and phase 9's item 5 are settled by it. |
| 15 | `TestAnOfferBecomesAGoal` is in `internal/modules/seam_test.go`, not in `internal/example/example_test.go`. | Listing Goals for `apitest.WithModules` needs an import of `internal/goals` and `internal/year`, which the mirror rule forbids to `internal/example`. [04](../architecture/04-plugin-seam.md) section 10.2 and 07 section 16.2 name that file. |

**Risks.**

| Risk | Guard |
|---|---|
| A read runs inside a request. A slow `Read` slows `create-goal`. | The read contract forbids an outside call (04, 3.2 rule 3); `offertest.Contract` cannot prove it, so a plug-in's reviewer reads `Read` for it. A failed or slow read never fails the create. |
| The dirty set is memory. A crash between an event and the next tick loses the mark. | `Start` marks everything and the hourly pass reads everything. |
| A reading for a running day changes at every sync, so fed entries are updated often. | Updates are in place with no history row; `TestCopyTwiceWritesNothing` holds that an unchanged reading touches nothing. |
| A module's error text could carry a value into the log through `Entry.Err`. | Goals cannot see into it. `TestNoAmountInALogOrAnEvent` covers the fake; the plug-in's own review covers a real module. |
| The Down of `00032` un-voids superseded hand entries and deletes fed ones, so totals after a roll-back differ from before the roll-forward where a fed entry had replaced a hand entry of a different value. | Accepted: a Down is for development. The round-trip test proves only that it runs. |
| Two paused sentences depend on the web knowing a module's name from the platform's list. A module removed from the list has no name. | `sourceWords` falls back to the "no longer available" line when the module is not in the list. |
| The skeleton of P7.3 adds `Handle`, `Jobs` and `Start` as no-ops before their steps land. | The phase branch is never merged in part ([README.md](README.md), section 8). |

**Not verified on the working tree.**

- Phases 2 to 6 are not built. Every file of theirs named here (`routes_goals.go`, `can.go`, `present.go`, `form/GoalForm.tsx`, the tile files, `internal/store/goals_test.go`) is the name their architecture docs give; the agent reads what is there.
- Whether earlier contract steps already wrote `GoalSourceState`, `GoalType.fields` and the other read types of 07 section 10.1. P7.3 adds what is missing.
- Whether `goals.feed` exists after phase 4, and whether P2.6 left the example with the test hooks P7.10 needs.
- Whether the migration round-trip harness migrates up again over seeded rows (P7.3's second test depends on the answer), and whether it accepts an `UPDATE` in a Down ([02](../architecture/02-model.md), section 16).
- Whether `store` helpers pass a `FOR UPDATE` query unchanged (`sourceLock`). If not, the lock is an advisory lock or a no-op update of the row, decided in P7.3.
- Whether `useSaveBoard` is exported from `@/shared/board` and may be called by a module for a board it is not showing. It exists in `web/src/shared/board/useSavedBoard.ts`. If it does not fit, the board write is a shared step, not a hand-rolled call in Goals.
- The name and shape of the many-choice `Form` field (P1.11).
- `kit.IntegrationState` takes the integration, the kept row and a count of accounts, not a key (`internal/kit/connect.go`). 04 and 07 cite it by key; P7.7 reads the three inputs through `kit.IntegrationOf` and the store.
- That an external test package of `internal/goals` may import `internal/modules` and `internal/moduletest` without a cycle. It follows from `internal/example/example_test.go` doing the same, but was not run.
- `docs/sql.md` names one `queries.go` per module package; whether a package may split it was not checked, so the plan keeps one file with an owner.
- The `modules` topic and the `module.updated` event are string literals in `internal/httpapi/routes_modules.go`; no exported constant exists for either.
