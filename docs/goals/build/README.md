# Building Goals: the phases

> **Historical, frozen 26 Dec 2026.** Kept as written and no longer updated. Goals was built in slices on main instead of these phases. The code and [10-decisions.md](../architecture/10-decisions.md) section 9 are the truth.

Status (2026-12-22): phases 1 to 3 are built and on main, and phase 4 is partly on main. Phases 5 to 9 are not on main. [../HANDOFF.md](../HANDOFF.md) says what is merged. The architecture this plan builds is in [../architecture/](../architecture/); this folder says in what order, by whom, in which files, and how each piece is proved. It was written against main at `27fb4b5` and corrected for main at `2a4d11b` and for the owner's round 12 answers ([../architecture/10-decisions.md](../architecture/10-decisions.md)).

**How far to build (round 12).** Build as far as it goes: phase after phase, each on its own pull request, stopping only where something genuinely needs the owner. Nothing waits for the owner to merge, and nothing waits for anybody to stand at the wall ([wall-checks.md](wall-checks.md)).

The plan is nine phases. Each phase is one document, `phase-NN-<slug>.md`, and each phase is a list of **steps**. A step is a unit one agent builds and tests alone in its own worktree. Steps of a phase that do not share a file run in tandem, in **lanes**. A phase ends with an **exit step** that merges the lanes and proves the phase end to end.

## 1. Principles

1. **Shared first.** A part that can be described without a goal word, that a second module could use unchanged, and that would force a cross-module import if it lived in Goals, is a platform part ([../architecture/08-shared-platform.md](../architecture/08-shared-platform.md), section 1). Platform parts are built before anything relies on them: phases 1 and 2.
2. **Overlay when it could not be first.** A platform part whose shape is only known when its first user exists is built in the phase of that first user, as its own step, reviewed by itself, in platform files. Such a step is marked **shared (alongside)**. A part nothing needs yet is listed in phase 9 and marked **later**. No shared part is ever written inside a Goals change.
3. **Goals core before any plug-in.** Phases 3 to 6 build Goals with the five hand-logged types only (count, habit, measure, checklist, countdown). Goals is useful with every other module off.
4. **The seam is declared early and used late.** The Go declarations a module implements to offer goals ([../architecture/04-plugin-seam.md](../architecture/04-plugin-seam.md)) are written in phase 2, beside the kernel, so the type list is open from the first line of Goals code and a plug-in's own half can be written against them at any time. Goals starts reading offers in phase 7. Money proves the seam in phase 8.
5. **One step, one agent, one worktree, one reviewable change.** A step names its inputs, the files it owns, its outputs, its tests and what done means. Done always includes `make check` green.
6. **Two tandem steps never own the same file.** Section 5 is the rule for the files many steps need.
7. **A phase is proved, not assumed.** The exit step runs on the merged phase branch and shows the phase working through HTTP or on a rendered screen, with the made-up family. What only a person at the wall can judge is written into [wall-checks.md](wall-checks.md) and blocks nothing.
8. **The docs are the contract.** A step builds what the architecture docs say. When a doc is wrong, the step fixes the doc in the same change (section 6.6).
9. **Nothing old is kept alive.** There is no backward compatibility to hold. Sample stores, stub contracts and draft parts are replaced and deleted in the step that supersedes them.

## 2. The phases

| # | Phase | Document | Builds | Depends on | Exit check |
|---|---|---|---|---|---|
| 1 | Shared platform: boards, parts, people | [phase-01-shared-platform.md](phase-01-shared-platform.md) | Platform parts B1 to B6, B7 (web), B8, D1, D2, D3, P1 to P5, and a many-choice `Form` field. No goal word anywhere. | Nothing | P1.16: every part together on `/design/widgets`, in tests; the list for the wall is written |
| 2 | Values: quantity, the kernel, the type registry, the seam's declarations | [phase-02-kernel-and-seam.md](phase-02-kernel-and-seam.md) | S1 `internal/quantity`, `internal/goals/score`, `internal/goals/types` (an open registry), S2 `home.GoalOfferer` and its contract test, the fake offer in `internal/example`. Pure Go plus one web helper. | Nothing | P2.7: every named kernel case passes; an offer passes its contract; no migration, route or wire type changed |
| 3 | Schema and the read API | [phase-03-schema-and-read-api.md](phase-03-schema-and-read-api.md) | `00029_goals.sql`, queries, the goals service's reads, who sees what, the seed. D4 (server), R1 (server). | 2 | P3.7: the seeded tree read through HTTP as the wall, a kid and a parent, at three clocks |
| 4 | Widgets and preseeded boards, read-only | [phase-04-widgets-and-boards.md](phase-04-widgets-and-boards.md) | Every Goals widget but `goals.feed` (P7.9), the four preseeded boards, the opened goal as a board in a sheet. D4 (web), D5, R1 (design system), S5. | 1, 3 | P4.9: the boards drawn from seeded data, in tests; nothing can be changed yet. What the wall must judge goes on the list |
| 5 | Logging, create and edit | [phase-05-logging-create-edit.md](phase-05-logging-create-edit.md) | `00030_goal_changes.sql`, entries by whoever is here, edits with their record, containers and goals made and changed, skips and time away, Admin. S3. | 4 | P5.10: the family makes a container and a goal, logs, edits and undoes, from the wall |
| 6 | Looking back, putting away, doing again, the reset, asks | [phase-06-looking-back-and-put-away.md](phase-06-looking-back-and-put-away.md) | The look-back, put away and its list, do again, `00031_goal_resets.sql` and the weekly reset, asks out to the to-do list and the calendar. S4. | 5 | P6.9: a New Year walk with the clock moved: nothing breaks untouched, then put away, look back, do again |
| 7 | The plug-in seam in Goals | [phase-07-plugin-seam.md](phase-07-plugin-seam.md) | `00032_goal_sources.sql`, the copy into entries, the supersede rule, the `goals.sources` job, offered types in the form, templates, pause and resume. B7 (server), the web manifest's `goalOffers` and `goalTemplates`. | 5 (and 6, see section 3) | P7.10: `TestAnOfferBecomesAGoal` walks the whole seam with the fake offer |
| 8 | The Money plug-in | [phase-08-money-plugin.md](phase-08-money-plugin.md) | Money's offers, readings and templates. Nothing in Goals. | 7 (its server half only needs 2) | P8.5: a goal follows the budget against a fake outside system, and the phase's diff touches no Goals file |
| 9 | Later: Chores and Workout plug-ins, grants, overlays | [phase-09-later.md](phase-09-later.md) | Sketches only. Not scheduled. | 8 | None; each item names what would trigger it |

Migration numbers are indicative. Main ends at `00028` (`00027_money_category_groups.sql` and `00028_people_board_locked.sql` landed after this plan was first written, which moved every Goals migration up by two); a number is claimed when a phase merges to main (section 5.3).

## 3. Dependencies

Phases:

```
 P1 shared platform ------------------------------+
   (boards | numbers | parts | people)            |
                                                  v
 P2 values --> P3 schema + read API ----------> P4 widgets + boards --> P5 writes --> P6 time + tidy --> P7 seam in Goals --> P8 Money plug-in --> P9 later
   |                                                                                                        ^                    ^
   |  P2.5/P2.6 (seam declarations, fake offer) ------------------------------------------------------------+                    |
   +--> P8.1..P8.3 (Money's own server half) may start any time after P2.6; accepted only after P7.10 ----------------------------+
```

- **Phases 1 and 2 run in tandem.** They share no code file. Both append to `docs/api.md`, `docs/modules.md` and "Build corrections" in [../architecture/10-decisions.md](../architecture/10-decisions.md), in different sections; the second phase branch to merge rebases and keeps both sides (section 5.3). Phase 1 is web and session code; phase 2 is pure Go plus `web/src/lib/quantity.ts`.
- **Phase 3 starts when phase 2's exit check has passed**, even if phase 1 is still in flight, and without waiting for the owner to merge phase 2 (section 6.2). Phase 4 needs both.
- **Phases 4 to 8 are serial.** Each owns the Goals module for its duration, and each migration follows the one before it.
- **Phase 7 needs phase 5 in substance** (entries, skips, the form). It is scheduled after phase 6 because both change the same server files, and because "do this again" must hand a goal's source to its repeat. If phase 6 is delayed, phase 7 may go first; the hand-over step then moves to whichever phase lands second.
- **Money's server half (P8.1 to P8.3) depends only on phase 2.** A plug-in imports `internal/home` and never `internal/goals`, so it can be written while Goals core is being built. It is merged with the rest of phase 8 and accepted only after the seam's own acceptance test (P7.10) passes.

Steps of the two first phases, as lanes (`->` is "then", `|` separates steps that run in tandem):

```
P1  boards   P1.1 subject+exports -> P1.2 keeps -> P1.3 starts-from -> P1.4 suggests+square -> P1.5 BoardSheet
    numbers  P1.6 a number names no goal type | (after P1.1) P1.7 needs
    parts    P1.8 ScrollList | P1.9 CountStrip | P1.10 Figure+eye | P1.11 many-choice field
    people   P1.12 face session | P1.13 DoneBy  ->  P1.14 the shell (also after P1.10)  ->  P1.15 idle
    exit     P1.16 all lanes merged, playground, the list for the wall

P2  P2.1 quantity -> P2.2 kernel I -> P2.3 kernel II | P2.4 type registry
                  -> P2.5 seam declarations -> P2.6 fake offer          (tandem with P2.2 to P2.4)
    exit     P2.7
```

The other phases draw their own lanes in their documents. Their common pattern:

```
contract step (schema, queries, wire types)  ->  server steps in tandem, one area each
                                             ->  web steps in tandem, one screen area each, against the merged routes
shared (alongside) steps in tandem with the contract step
exit step last
```

Phase 6 is the exception: it has no single contract step. Each of its server steps lands its own routes and wire types, and the matching web step starts when that server step has merged (section 5.3).

## 4. Lanes

- A **lane** is a chain of steps that touch the same files and therefore run one after another. Two lanes of a phase touch disjoint files and run in tandem.
- A step may start when every step it **depends on** has merged into the phase branch. The phase document gives each step's dependencies; nothing else orders them.
- A web step is written against routes that already exist on the phase branch. `web/src/lib/routes.ts` and `web/src/lib/wire.ts` are generated from the server, so a web step never invents a route or a wire type. Where a web lane would otherwise wait on a server lane, the phase's **contract step** lands the wire types and the routes first.
- A step that discovers it needs a file another step of the same phase owns does not edit it. It reports the need; the orchestrator either adds a dependency (the step waits and rebases) or moves the file's change into the owning step.
- A lane may be reordered inside a phase when a dependency turns out to be wrong. Say so in the phase document in the same change.

## 5. Shared files

Many steps need the same few files. Each file is in exactly one of three classes.

### 5.1 Generated files: never merged by hand

| File | Written by | After |
|---|---|---|
| `web/src/lib/wire.ts` | `make types` | a change to a type in `internal/wire` |
| `api/openapi.json`, `web/src/lib/routes.ts` | `make openapi` (needs `make db-up`) | a change to a route or a wire type |
| `docs/catalogue.json` | `make catalogue` | a change to a module manifest, a widget, a sheet, a published number or an Admin section |
| `internal/store/migrations/migrations.lock` | `make migrations-lock` | a new migration |

A step that changes the source regenerates the file and commits it in the same change. When a step branch is rebased and one of these conflicts, take the phase branch's copy and run the generator again. Two tandem steps may therefore both change a generated file.

### 5.2 Registration lists: append-only

These hold one line or one block per thing. A tandem step may add its own line and may not reorder, reformat or edit anyone else's. A conflict is resolved by keeping both sides.

| File | What a step adds |
|---|---|
| `internal/wire/wire_test.go` | its wire types in the list of types |
| `web/src/test/wireFixtures.ts` | a builder for each of its wire types |
| `web/src/shared/board/index.ts`, `web/src/shared/ds/index.ts` | its exports |
| `web/src/shared/ds/README.md` | its row in the table of bases |
| `web/src/modules/design/DesignPage.tsx` | its specimen |
| The `Routes` function of a service | one call to its own registration function, which lives in the step's own file |
| A module's widget list and `module.ts` arrays | its widget, sheet, route or Admin section, defined in the step's own file |
| A service's `queries.go`, when the phase has no step that owns it | its queries, at the end of the file under a comment naming the step |
| [../architecture/10-decisions.md](../architecture/10-decisions.md), "Build corrections" | one line per doc it corrected (section 6.6) |

To make this possible, a phase document gives each tandem step its own source files: a widget is one file, a group of routes is one file registered by one line, and a group of wire types may be its own file in `internal/wire`. Where an architecture doc names a single file for what two tandem steps both write, the phase document splits it and the architecture doc is corrected in the first step that does so.

### 5.3 Single-owner files: one step per phase

Every other file has one owning step per phase. The files below are the ones most often wanted by several steps; each phase document has a table naming the owner.

| File | Rule |
|---|---|
| `internal/store/migrations/000NN_*.sql` | At most one Goals migration per phase, written by the phase's contract step. Numbers: phase 3 `00029`, phase 5 `00030`, phase 6 `00031`, phase 7 `00032` (main ends at `00028`). No step in phases 1, 2, 4 or 8 adds one. Phase 6 has no contract step: P6.5, the weekly reset, writes `00031`. If main has taken a number by the time a phase merges, the phase branch renumbers its migration and runs `make migrations-lock` before the merge; a migration is shipped only once it is on main, and is never edited after. |
| `internal/store/*_test.go` round-trip seeders | The step that writes the migration writes its `registerRoundTrip` seeder. |
| `internal/modules/modules.go` | One owner per phase: P2.5 (the offers branch in `connect`), P3.6 (the `home.GoalSource` branch in `connect` removed, and its line in `modules_test.go`), P6.5 (the goals service handed to the year service), P7.1 (one line in `connect` for `Sources.Modules`). **The Goals module's `Pages`** are in this file too (main, `2a4d11b`): every route in `web/src/modules/goals/module.ts` has a `Page` here, and `TestThePagesMatchTheFrontend` holds the two equal through `docs/catalogue.json`. The web step that adds, removes or renames a Goals route, or renames a page (P4.3a; P6.6 and P6.7, each adding one `Page`, in manifest order; P6.8, one `Name`), changes `Pages` in the same change and runs `make catalogue`; it is the only other edit of this file the plan allows, and it touches only the goals entry's `Pages`. No other step edits it. The phases are serial, so the four edits land in that order; inside phase 3, P3.6 starts after P3.4 has merged, and P3.2 and P3.3 do not touch the file. |
| `web/src/app/modules.ts` | Not edited in this plan: Goals and Money are already listed. |
| `internal/home/home.go` | P2.5 (`Sources.GoalOffers`), P3.6 (the old goal contract removed), P6.3 (a to-do that needs a person), P7.1 (asking whether a module is on). |
| `internal/goals/service.go`, `internal/goals/queries.go` | The phase's contract step. Other server steps of the phase work in their own files and call in. Phase 6 has no contract step: P6.2 owns `queries.go`, and the owner and order of the edits to `service.go` are in [phase-06-looking-back-and-put-away.md](phase-06-looking-back-and-put-away.md) section 5. |
| `internal/wire/goals*.go` | The phase's contract step writes every wire type the phase's web steps will read, so the web lanes can start as soon as it merges. Phase 6 has no contract step: each server step owns one `internal/wire/goals_<area>.go` (P6.1 `goals_lookback.go`, P6.2 `goals_putaway.go`, P6.5 `goals_reset.go`). |
| `web/src/shared/board/boardStore.ts`, `Board.tsx`, `BoardPage.tsx`, `ArrangeButton.tsx`, `TilePicker.tsx` | Phase 1's boards lane, in order. After phase 1 a change to the board engine is a new shared step, never a Goals step. |
| `internal/httpapi/routes_boards.go` (`canArrange`), `web/src/shared/board/ParentButton.tsx`, `RegistryProvider.tsx`, `useModuleSwitches.ts` | Nobody. Who arranges a board and who may open a page are main's rules, and this plan draws their answers. |
| `web/src/shared/board/Screen.tsx` | P1.10, then P1.14. |
| `web/src/modules/goals/module.ts` | The phase's first web step creates or reshapes it; later steps append. |
| Repo docs (`docs/modules.md`, `docs/widgets.md`, `docs/visibility.md`, `docs/api.md`, `docs/testing.md`, `docs/building-a-module.md`) | Edited by the step whose part changes the scheme ([08](../architecture/08-shared-platform.md), section 7). Two tandem steps edit different sections; a conflict keeps both. |

## 6. Rules for a building agent

### 6.1 Before starting

1. Read `CLAUDE.md`, this file, your phase document and every architecture doc your step lists as an input. Read the code you will change; the docs cite it, and it may have moved.
2. Confirm every step you depend on is merged into the phase branch. If one is not, stop and report.
3. Read your step's **owns**, **may append to** and **must not touch** lists. They are the whole of what you may change.

### 6.2 Branches and worktrees

- **The docs go first, alone.** `docs/goals/` is committed on `goals/docs`, cut from `main`, and has its own pull request into `main`. No phase branch is cut from it and no phase waits for it: a phase branch that corrects a doc ([section 6.6](#66-when-a-doc-is-wrong)) carries that correction itself, and whichever of the two lands second keeps both sides.
- The orchestrator cuts one **phase branch** per phase, `goals/phase-NN`. **The owner merges into `main`, and nobody else ever does**, so a phase cannot wait for the phase before it to be on `main`. A phase that depends on nothing branches from `main`; a later phase branches from the phase branch it depends on, and its pull request targets that branch:

  | Phase branch | Cut from | Pull request targets |
  |---|---|---|
  | `goals/docs` | `main` | `main` |
  | `goals/phase-01` | `main` | `main` |
  | `goals/phase-02` | `main` | `main` |
  | `goals/phase-03` | `goals/phase-02`, when its exit check has passed | `goals/phase-02` |
  | `goals/phase-04` | `goals/phase-03`, with `goals/phase-01` merged into it as its first commit | `goals/phase-03` |
  | `goals/phase-05` to `goals/phase-08` | The phase branch before it | The phase branch before it |

  Until `goals/phase-01` is on `main`, phase 4's pull request also shows phase 1's commits; that is expected and its description says so. When the owner merges a lower branch into `main`, the pull request above it is retargeted to `main` (GitHub does this when the lower branch is deleted) and rebased if `main` moved. When a lower phase branch gains a fix after a higher one was cut, the higher one merges it in; a phase branch is never force-pushed once another branch has been cut from it.
- Building, committing on these branches, pushing them and opening pull requests is allowed (round 12). Merging into `main` is not: an agent never merges a pull request whose target is `main`, never pushes to `main`, and never asks another agent to. P8.1 to P8.3, which may start early (section 3), are step branches cut from `goals/phase-02` and merged into `goals/phase-08` when it is cut.
- Each step is a **step branch** cut from the phase branch, `goals/pN.M-<slug>`, in its own worktree under `.claude/worktrees/goals-pN.M` (`git worktree add`). Leave every other worktree alone.
- A new worktree needs `make tools ui-install` before the gate will run, and its own `DEV_DB`, `LISTEN_ADDR` and `VITE_PORT` if you start the app (`README.md`, "Working side by side"). Never run `make db-down` or `make db-reset`: they take the database away from every checkout.
- **The main checkout's dev database is not yours.** It holds a real family's budget. Never read it, seed it, migrate it or copy from it. The one exception is P8.1, run in the owner's own session or by an agent the owner has told to, read-only, aggregates only, as [phase-08-money-plugin.md](phase-08-money-plugin.md) section 4.1 says. Tests make their own databases (`storetest.Open`, `moduletest.New`); a worktree that needs a running app creates and seeds its own `DEV_DB`.
- Commit only on your step branch. Never commit to `main` or to the phase branch directly, never force-push a branch you did not create, never amend another step's commit.
- A step ends as a pull request from the step branch **into the phase branch**; a reviewing agent that did not build it merges it there (section 8). A phase ends as one pull request from the phase branch into the branch the table above names, opened after the exit step passes. The owner merges it; an agent never does. The next phase starts from the phase branch as soon as the exit check passes.
- Rebase onto the phase branch before asking for review. Section 5 says how each kind of conflict is resolved.

### 6.3 The gate

- `make check` is green before every commit you ask to have reviewed. It is exactly what CI runs. `make test` needs `make db-up`; a database test fails when Postgres is missing and is never skipped.
- Never weaken a check: no lowered lint level, no removed linter, no `any`, no `@ts-expect-error`, no blanket `eslint-disable`, no `t.Skip` for a missing dependency. A suppression is one line, names its rule and gives its reason.
- What a step owes beyond the gate depends on what it touches:

| It touches | It also owes |
|---|---|
| A migration | A `-- +goose Down` that runs with rows present; a `registerRoundTrip` seeder; `make migrations-lock`. `TestEveryTableFollowsTheScheme`, `TestMigrationsRollAllTheWayDown` and `TestShippedMigrationsNeverChange` pass. Every invariant is in the schema as well as in validation. |
| A wire type or a route | The type in the list in `internal/wire/wire_test.go`; `make types` and `make openapi` with the generated files committed; a builder in `web/src/test/wireFixtures.ts`. `TestEveryOperationHasACapability`, `TestEveryOperationEnforcesItsCapability`, `TestEveryWriteSaysWhatItTells`, `TestEveryOperationSaysWhoseItIs`, `TestASwitchedOffModuleDoesNotAnswer` and `TestOpenAPIDocumentIsCommitted` pass. Every write names what it tells with `kit.Tells`, `kit.Touches` or `kit.Quiet`. |
| Backend behavior | Tests in the module's own package through HTTP on `moduletest.New(t)`, each starting with `t.Parallel()`: the happy path, who is refused, each bad input, what was published (`env.Published`), and what a job does when the clock moves (`env.Clock.Advance`). |
| A job | One `kit.Record` entry for each run that did something, with counts and never an amount or a title, asserted through `GET /logs`. A run that did nothing is quiet. |
| A widget, a sheet, a published number or an Admin section | `make catalogue` with `docs/catalogue.json` committed. A widget also owes what `docs/widgets.md` asks: its kind, its `sizes`, its settings as fields, and a `preview` or `Preview`. |
| A screen | A `renderModule` or `renderAdmin` test over `stubApi`, asserting what a person sees by role, label and text, with numbers hidden as well. |
| A platform part | A specimen on `/design` or a tile on `/design/widgets` with made-up data; the repo doc that describes the scheme it changes, amended in the same change. |

### 6.4 What a step must not do

- Build beyond its step. An idea that is not in the step is written under "Parked" in the pull request and left unbuilt.
- Put a platform part in Goals, or a goal word in a platform part. The only goal words outside Goals are the seam's own names in `internal/home` and `web/src/shared/board` ([04](../architecture/04-plugin-seam.md)).
- Import one module from another, on the server or the web. Goals names no other module's id, table, offer key or outside system; a plug-in names no `goal_*` table and never imports `internal/goals`.
- Use a real name or a real amount. Seeds, fixtures, tests, specimens and examples use the made-up family: Alex and Jo (parents, with PINs), Fi and Wren (kids). Targets and amounts are made up.
- Keep an old shape working beside a new one. Replace it and delete it.
- Build a click-through harness to verify a screen. A manual check is one read-only pass; browser tests (`make ui-e2e`) are not in the gate and none is added for what a `renderModule` test can show.
- Wait for the wall, or stand in for it. What a test cannot judge (how something reads from across the room, how it feels under a finger) is written as a row in [wall-checks.md](wall-checks.md), with what to do and what to look for, and the step goes on.

### 6.5 What a step hands over

The pull request description holds, in this order: the step id and title; what was built, as the phase document's "outputs" list with each item ticked or explained; the tests added, by name; the result of `make check`; every file changed outside the step's "owns" list and why; docs corrected (section 6.6); anything not verified; "Parked".

### 6.6 When a doc is wrong

The architecture docs were written before the code. A step will find places where a doc names something that does not exist, contradicts another doc, or describes a design the code shows to be unworkable.

1. Decide the smallest correction that keeps the doc's intent. Do not stop to ask unless the correction changes what the family sees or what another phase must build; in that case stop and report.
2. Fix the doc in the same change as the code: the architecture doc, and the phase document if a step's files or tests changed.
3. Add one line to [../architecture/10-decisions.md](../architecture/10-decisions.md) under "Build corrections": the step id, the doc and section, what it said, what it says now, and why.
4. If the correction changes a later step's inputs, say so in the pull request so the orchestrator can tell that step's agent.

A doc is never left knowingly wrong, and code is never bent to match a doc that is.

## 7. How a step is written in a phase document

Every step in every phase document has these fields, in this order:

| Field | Holds |
|---|---|
| **Id and title** | `P3.2` and a name. `shared` when it changes platform files; `shared (alongside)` when it is a platform part built in the phase of its first user. |
| **Inputs** | The architecture docs and sections to read, and the repo docs that govern the work. |
| **Depends on** | Step ids that must be merged first. "Nothing" is allowed. |
| **Runs with** | The steps it is in tandem with. |
| **Owns** | Files and packages it creates or changes, and nobody else in the phase does. |
| **May append to** | Registration lists (5.2) and generated files (5.1) it touches. |
| **Must not touch** | The neighboring files it will be tempted to change. |
| **Builds** | What exists when it is done, as a list. |
| **Tests** | Named tests and what each proves. |
| **Done** | Checkable statements. The last is always "`make check` is green". |

## 8. How a phase is reviewed

Review happens twice: each step, then the phase.

**A step** is reviewed by an agent that did not build it, before it merges into the phase branch.

1. The diff touches only what the step owns or may append to. Anything else is explained in the description or sent back.
2. Each "Done" line is checked against the code and the tests, not against the description.
3. The tests assert behavior a person or a caller sees. A test that restates the implementation is sent back.
4. The house rules hold: doc comments, `%w` errors, `ctx` on every call and query, handlers ending in `kit.Fail`, the design system's bases, no color in a module, no clock read in a module.
5. A shared step names no goal, has its specimen and has amended its repo doc. A Goals step holds no other module's id.
6. Generated files are fresh: the reviewer runs the generators and sees no diff.
7. `make check` is green on the rebased branch.

**A phase** is reviewed when its exit step has merged.

1. The exit step's test passes on the phase branch, and the exit step's written walk (what was seen, as which reader, at which clock) is in the pull request.
2. Every step of the phase is merged or explicitly moved to another phase, with the phase document saying so.
3. The file-ownership table of the phase matches what changed: `git diff --stat main...goals/phase-NN` shows no file outside the union of the steps' lists.
4. The architecture docs match the code that landed. Every correction has its line in "Build corrections".
5. For a phase with a screen, [wall-checks.md](wall-checks.md) has the phase's section: what the owner should try on the wall with seeded data, and what to look for. The owner tries it when they choose; it does not hold the phase or the next one. What the owner then asks to change becomes a follow-up step on the phase that is open, or a line in phase 9; it is not patched into an exit step.
6. The phase's pull request has `make check` green in CI. The owner merges it, in order, whenever they choose.

A phase that fails its exit check is not merged in part, and the next phase is not cut from it. Its steps stay on the phase branch until the check passes.

## 9. The wall: findings

Some things only a person at the real wall can judge ([08](../architecture/08-shared-platform.md), section 5). They are listed, phase by phase, in [wall-checks.md](wall-checks.md), for the owner to try whenever they choose. **The list never blocks a phase** (round 12): until the owner has tried a row, its assumption stands and the build goes on. This table is the short form for the shared parts; what the owner saw replaces its right-hand column, in the owner's words, and no agent fills it in from a browser.

| Question | Assumption | Seen on the wall |
|---|---|---|
| The grid a Goals board starts on | Six by three | Not yet checked |
| Is a `1x1` tile readable from across the room, title and status included? | Yes | Not yet checked |
| Does a `2x3` list of forty rows scroll under a finger without moving the board, at its end as well? | Yes | Not yet checked |
| Is a tile picked up by its grip without scrolling the list inside it? | Yes | Not yet checked |
| Is the "Add a widget" square noticed and reachable? | Yes | Not yet checked |
| Does a long press on the eye fire only on a long press? | Yes | Not yet checked |
| Does a board work inside a sheet (stacking, focus, the grid's height)? | Yes; unverified on main | Not yet checked |

Phase 4 sizes every Goals widget from the assumptions in this table. If the owner's pass changes one, the fix is a follow-up step on the phase that is open then: it corrects [../architecture/05-widgets-and-boards.md](../architecture/05-widgets-and-boards.md), resizes what needs it, and adds a "Build corrections" line.

## 10. Where each platform part is built

Ids are those of [08-shared-platform.md](../architecture/08-shared-platform.md).

| Part | Step | When |
|---|---|---|
| B8 exports, B1 board subject | P1.1 | first |
| B2 kept tile | P1.2 | first |
| B4 a board that starts from another | P1.3 | first |
| B3 suggestions and the "Add a widget" square | P1.4 | first |
| B5 a sheet that holds a board | P1.5 | first |
| B6 what main left of published numbers: `Metric` names no goal type (R1's `Metric` half). Fetching them is already on main | P1.6 | first |
| B7 `needs` on a widget (web) | P1.7 | first |
| D1 `ScrollList` | P1.8 | first |
| D2 `CountStrip` | P1.9 | first |
| D3 `Figure` and the eye | P1.10 | first |
| A many-choice field for `Form` ([04](../architecture/04-plugin-seam.md), section 11) | P1.11 | first |
| P1 face session, P5 the device rule (server) | P1.12 | first |
| P2 `kit.DoneBy` | P1.13 | first |
| P3 the shell, P5 the device rule (web) | P1.14 | first |
| P4 the idle timer | P1.15 | first |
| The list for the wall ([wall-checks.md](wall-checks.md)) | P1.16 writes phase 1's section; every later exit step adds its own | the owner's pass is later and blocks nothing |
| S1 `internal/quantity`, `lib/quantity.ts` | P2.1 | first |
| S2 the seam's declarations in `internal/home`, `offertest` | P2.5 | first |
| The fake offer in `internal/example` | P2.6 | first |
| D4 "More for parents" (server: `Sight.Kept`) | P3.2 | alongside |
| R1 the old goal contract (server) | P3.6 | alongside |
| D5 progress parts reshaped | P4.1 | alongside |
| D4 "More for parents" (web) | P4.2 | alongside |
| R1 the goal parts leave the design system | P4.3a | alongside |
| S5 Today's starting tiles | P4.8 | alongside |
| S3 `kit.Show`, `store.VisibilityPutTx` | P5.2 | alongside |
| S4 a to-do that needs a person (server) | P6.3 | overlay |
| B7 `kit.ModuleOn` (server) | P7.1 | alongside |
| `goalOffers` and `goalTemplates` on the web manifest | P7.2 | alongside |
| Everything else [08](../architecture/08-shared-platform.md) lists as "overlay later", and the screen half of S4 | Phase 9 | later |

Two placements differ from the order sketched in 08, section 6, and are deliberate:

- **S2 is split.** Its Go declarations are built first (P2.5). The web manifest half (`goalOffers`, `goalTemplates`) is built alongside its first reader, the new-goal form's offered types (P7.2), because it changes the same registry files as phase 1's numbers lane and nothing reads it before phase 7.
- **`kit.ModuleOn` is built with pause and resume** (P7.1), its first caller. Listing only the offers of modules that are on needs nothing new: `home.LiveGoalOffers` follows the pattern `internal/home/todos.go` already uses.
