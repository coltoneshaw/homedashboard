# Phase 4. Widgets and preseeded boards, read-only

> **Historical, frozen 26 Dec 2026.** Kept as written and no longer updated. Goals was built in slices on main instead of these phases. The code and [10-decisions.md](../architecture/10-decisions.md) section 9 are the truth.

Status: a plan. Nothing here is built. This document is about the work; the design is in [../architecture/](../architecture/). Read [README.md](README.md) first: its sections 5 (shared files), 6 (rules for a building agent) and 7 (the step template) apply to every step below and are not repeated.

Names marked **new** do not exist on the working tree. Names of platform parts built in phase 1 (`subject`, `keeps`, `suggests`, `isFixed`, `startsFrom`, `BoardSheet`, `MetricReading`, `ScrollList`, `CountStrip`, `Figure`, `useHere`) are new on main today and are on the phase branch when this phase starts.

This plan was corrected for main at `2a4d11b` and for round 12 ([../architecture/10-decisions.md](../architecture/10-decisions.md)). What that changed here: who arranges a board and who sees the square is the server's `canArrange`, never the session's role; a Goals route has a `Page` in `internal/modules/modules.go` (P4.3a); numbers are published as a `MetricSource`, as main has Money do it (P4.3b); the record has a fifth mark, `skipped` (P4.1); and the exit step waits for nobody at the wall (P4.9).

## 1. Goal of the phase

Every Goals widget and the four preseeded boards exist and read the phase 3 API. Nothing can be changed yet except arranging boards.

When the phase ends:

| Exists | Detail |
|---|---|
| The widget catalog of [05](../architecture/05-widgets-and-boards.md), section 4, except `goals.feed` | `goals.goal`, `goals.container`, `goals.note`, `goals.all`, `goals.summary`, `goals.due`, `goals.activity`, `goals.streaks`, `goals.dates`, `goals.record`, `goals.history`, `goals.pace`, `goals.people`, `goals.steps`, `goals.about`, `goals.mine`. Each has sizes, a kind, fields, a subject where it needs one and a `Preview`, and is in `docs/catalogue.json`. |
| Four boards with a starting arrangement worked out from data | Main (`goals`), a person's page (`goals.person.<id>`), a container's page (`goals.container.<id>`, **new** route `/goals/in/:containerId`), and the opened goal as the sheet `goals.goal` holding a board (`goals.goal.<seriesId>`). |
| Published numbers | A goal's track and a container's count, through `Module.metrics` (a `MetricSource`), so `basics.progress` and `basics.number` can follow them. |
| Today | Two goal tiles in its starting arrangement and a `suggests` list, by id. |
| Platform parts built alongside | D5 (progress parts reshaped), D4 web half (`MoreForParents`), R1 design-system half (the goal parts leave `shared/ds`), S5. |
| The sample Goals module | Gone: the sample store, its fixtures and every screen that read them. |

What does not exist yet, on purpose:

| Not yet | Arrives |
|---|---|
| Any log control, "Record for", edit or remove on an entry, Undo | P5.6 |
| The new-goal form, "Add a goal", "Add a step", "Make your first container", goal settings | P5.7, P5.8 |
| Admin's real sections | P5.9 |
| The "Put away" list and `PutAwaySheet`, looking back, "Do this again" | Phase 6 |
| `goals.feed`, the paused line's source words, the `module` setting on `goals.all`, templates | Phase 7 (P7.8, P7.9) |

A widget in this phase draws every fact the server sent and offers no write. Where [05](../architecture/05-widgets-and-boards.md) puts a control on a tile, this phase leaves the place empty and the row or tile opens the goal instead.

## 2. Depends on

| Needs | For |
|---|---|
| Phase 1's exit check passed ([phase-01-shared-platform.md](phase-01-shared-platform.md)) | B1 `subject`, B2 `keeps`, B3 `suggests`, the square and `isFixed`, B4 `startsFrom`, B5 `BoardSheet`, B6 a `Metric` with a `reading` (the fetching, `MetricSource`, is main's), B7 `needs`, B8 exports, D1 `ScrollList`, D2 `CountStrip`, D3 `Figure` and the eye, P3 `useHere`. Not the wall: [README.md](README.md), section 9, may still say "Not yet checked", and its assumptions stand until the owner has tried [wall-checks.md](wall-checks.md) |
| Phase 3's exit check passed ([phase-03-schema-and-read-api.md](phase-03-schema-and-read-api.md)) | The read routes and wire types of [07](../architecture/07-backend-and-api.md), sections 5.1 and 10.1, in `web/src/lib/routes.ts` and `web/src/lib/wire.ts`, with the eight additions of section 7.1 (G1 to G8), which P4.0 checks; `isMoreForParents`; the seed of [07](../architecture/07-backend-and-api.md), section 14 |

Docs every step reads: `CLAUDE.md`; [README.md](README.md); [05-widgets-and-boards.md](../architecture/05-widgets-and-boards.md) (authoritative for widget ids, sizes, settings, outlines); [03-scoring.md](../architecture/03-scoring.md), section 15 (words and tone); [06-people-and-visibility.md](../architecture/06-people-and-visibility.md), sections 5 and 6; [08-shared-platform.md](../architecture/08-shared-platform.md), parts B1 to B6, D1 to D5, R1, S5; `docs/widgets.md`, `docs/modules.md`, `docs/testing.md`.

**Branch.** `goals/phase-04` is cut from `goals/phase-03` with `goals/phase-01` merged into it as its first commit; its pull request targets `goals/phase-03` ([README.md](README.md), section 6.2). Neither phase needs to be on `main` first: only the owner merges into `main`, and nothing here waits for that. Where this document says "corrected on `main`" of a phase 3 file, read "on `goals/phase-03`, then merged into this branch".

Sizes in this document are those of [05](../architecture/05-widgets-and-boards.md), which rest on the assumptions in [README.md](README.md), section 9. Those assumptions stand until the owner has tried the wall; if a follow-up step changed one, 05 was corrected then and 05 wins over any size written here.

## 3. Lanes

```
 P4.0 contract check: G1 to G8 are on the wire (one test file, no server code)
 P4.1 D5 progress parts            (shared, alongside)
 P4.2 D4 MoreForParents, web       (shared, alongside)
   |      these three run in tandem; they share no file
   v
 P4.3a foundation: hooks, fixtures, page and sheet shells, small parts,
       R1 design-system half, the sample module retired
   |
   +--> P4.3b the goal tile, drawings, published numbers --+
   +--> P4.4  lists: all, mine, due, activity -------------+
   +--> P4.5  summaries: container, summary, note,         |   four steps in tandem;
   |          streaks, dates -----------------------------+   each owns its own files
   +--> P4.6  parts of one goal: record, history, pace,    |
              people, steps, about -----------------------+
                                                           v
                              P4.7 boards: outlines, suggests, keeps, startsFrom, first run
                              P4.8 Today's starting tiles (shared, alongside)      in tandem
                                                           |
                                                           v
                                                    P4.9 exit
```

Two things differ from the lanes in [README.md](README.md) and are deliberate; section 7.3 gives the reasons.

- The planner's single step P4.3 is two steps, **P4.3a** then **P4.3b**. P4.3b runs in tandem with P4.4 to P4.6.
- The page and sheet shells and the deletion of the sample module are in P4.3a, not P4.7. P4.7 fills the shells in.

## 4. The steps

### Rules for every widget step (P4.3b to P4.6)

These are the points where a step is most likely to trip on `CLAUDE.md` or on the design.

| Rule | Detail |
|---|---|
| One widget, one file, one line | A widget is declared in its own file `web/src/modules/goals/widgets/<name>.ts` (**new** folder) exporting one `defineWidget` value. `web/src/modules/goals/widgets.ts` is the list: one import and one array entry per widget, append-only ([README.md](README.md), section 5.2). A step never edits another step's line. |
| Three files per widget | The tile (`tiles/<Name>Tile.tsx`: a hook, one `WidgetTile`, a view), the view inside it (a pure component from wire values to design-system parts) and the preview (`previews/<Name>Preview.tsx`: the view inside a `Tile` with made-up values from `previews/madeUp.ts`). The view is what makes a `Preview` that never fetches possible. The two tiles that exist on main keep their paths at the module root: `GoalTile.tsx` and `MyGoalsTile.tsx`. Every other tile is `tiles/<Name>Tile.tsx`. |
| Data | Only through the named hooks of `web/src/modules/goals/api/` (P4.3a). `useQuery` is never called in a `.tsx` file or outside a named hook (`CLAUDE.md`, "Data fetching"; lint-enforced). Keys come from `keysFor('goals')`. A step that needs a read no hook gives adds a hook file of its own under `api/`. |
| No computing | No client code computes progress, health, a streak, an ask or a permission. A widget may filter and order what the server sent (tracks that have an ask, streaks longest first, dates soonest first). It never adds values, takes a ratio or compares a value with a target. If a tile needs a fact the wire lacks, stop and report it: the fix is a correction to phase 3's contract (section 7.1), never a calculation and never a server edit from this phase. |
| Scope | From the board: `useScope()` (P4.3a) reads `useFrame().subject`. No widget has a "which container", "which person" or "which goal" setting, except the ids `goals.goal`, `goals.container` and `goals.note` take from their choice. |
| Figures | Every amount and count is drawn through `Figure`. A sentence the server worded that holds a figure (`standing`, `running.label`, an ask's text, `pace.text`, a streak's label) is drawn through `FigureLine` (P4.3a) with its `...InWords` sibling (G4). A bare count the web draws beside a sentence (a streak's count, "and N more") is a `Figure`. A drawing takes the hidden state from the context itself. |
| Lists and counts | `ScrollList` for any list that can outgrow its tile; `CountStrip` for counts by status. No widget sets `overflow`, and no CSS module in `web/src/modules/goals` names a color (`CLAUDE.md`, "Icons and color"). |
| Words | A status word and its tone are the server's ([03](../architecture/03-scoring.md), section 15). An open-ended goal shows its streak and no on-track word. No headline dwells on a miss. A widget's own words are its label, its empty state and its preview. |
| Parts | Buttons, badges, text, titles, links and tables are the bases of `@/shared/ds`, never Mantine's; an icon is `<Icon of={...} />` with a `tone` (lint-enforced). |
| Time | A module never calls `new Date()` or `Date.now()` (lint-enforced). "3d ago", "this week" and days left are the server's words. A day is compared through `lib/dates` and `useNow()` only where the server sent no word. |
| People | `useFamily()` for faces and names. A component never imports the sample people. |
| Who sees | No Goals widget is `isParentsOnly`. A widget never checks a role. A thing absent from the answer draws nothing. |
| Other modules | No file under `web/src/modules/goals` imports another module or holds another module's id, an offer key or an outside system's name (lint `moduleZones`; [04](../architecture/04-plugin-seam.md), section 9). `basics` widgets are named by id string only. |
| React Compiler | `useMemo` and `useCallback` only for semantic identity. |
| Knip | `make ui-deadcode` fails an export nothing imports. Do not export a helper "for later". |

**Common "done" for every widget step.** For each widget the step adds:

1. It draws at each of its sizes with seeded data on `/design/widgets`, and with made-up data in its `Preview`.
2. It is offered in the gallery (on the right boards only, when it declares a `subject`).
3. It is in `docs/catalogue.json` with its sizes, kind, fields and subject (`make catalogue`, committed).
4. A `renderModule` test over `stubApi` adds it to a board from the gallery, sets each of its fields, and asserts what a person sees by role and text: loading, failed, empty and data; with numbers hidden; and, where it lists things, as the bare wall, as a kid and as a parent.
5. A goal or container absent from the answer draws no tile and the rest of the board still draws.
6. `make check` is green.

How a test says who is here (a kid by a face tap, a parent by PIN) is the `who` option of `renderModule` as phase 1 left it (P1.14 amends `docs/testing.md`; main has `parent`, `wall` and `nobody`). "With numbers hidden" is asserted the way P1.10 documented in `docs/testing.md`.

---

### P4.0 Contract check: G1 to G8 are on the wire

Phase 4 writes no server code, no wire type and no route. Section 7.1 lists eight things its widgets read that were decided while this phase was planned (G1 to G8); they are part of phase 3's read contract and are built by P3.3 (wire types, the goal reads) and P3.4 (containers and the roll-up). This step proves they arrived, as one compiled test, before any widget is written against them. It always runs.

| Field | |
|---|---|
| **Inputs** | Section 7.1 of this document; [07](../architecture/07-backend-and-api.md), sections 5.1 and 10.1; `web/src/lib/wire.ts` and `web/src/lib/routes.ts` as phase 3 generated them; `docs/testing.md`. |
| **Depends on** | Nothing in this phase. |
| **Runs with** | P4.1, P4.2. |
| **Owns** | `web/src/modules/goals/api/contract.test.ts` (**new**; the first file of the **new** folder `api/`). |
| **May append to** | Nothing. |
| **Must not touch** | Every server file (`internal/**`), `api/openapi.json`, `web/src/lib/wire.ts` and `web/src/lib/routes.ts` (generated, never edited by hand), `web/src/test/wireFixtures.ts`, every other file of `web/src/modules/goals`. |

**Builds.** One test file with one case per row of section 7.1. A case holds a value typed by the generated type, or makes the call through `api()` over `stubApi`, so a field, an enum value, a route or a query parameter that is missing fails `tsc -b` (`make check`), not only the test run. No `any`, no cast and no `@ts-expect-error` (`CLAUDE.md`, "The gate").

| Case in `contract.test.ts` | Compiles and passes only if |
|---|---|
| "G1: a track carries its tone" | `GoalTrack['tone']` accepts exactly `quiet`, `calm`, `good`, `attention`, `alert`. |
| "G2: entries can be read across every goal, and for one person" | `api('GET /goal-entries', { query: { from, to, personId } })` is a route and answers `GoalEntryList`; `GoalEntry` has `goalId` and `goalTitle`; `GoalEntryList` has `isMoreForParents`. |
| "G3: a roll-up carries its words, its tone and its parts" | `GoalRollup` has `label`, `tone` and `parts`; a part has `tone`, `count` and `label`. |
| "G4: a sentence that holds a figure has a form in words" | `GoalTrack['standingInWords']`, `GoalRunning['labelInWords']`, `GoalAsk['textInWords']` and `GoalPace['textInWords']` are strings. |
| "G5: a goal is read by its series" | `api('GET /goal-series/{id}', { path: { id } })` is a route and answers `GoalDetail`. |
| "G6: one goal's record is not cut at twelve" | The `wireFixtures` builder `goalDetail()` accepts a track whose record holds 53 marks (a shape check; the bound itself is phase 3's server test). |
| "G7: one goal's series takes a span" | `api('GET /goal-series/{id}', { path: { id }, query: { span } })` accepts exactly `period`, `year`, `all`. |
| "G8: no wire type says who sees a goal in this phase" | A source read of `web/src/lib/wire.ts`: it holds no `seenByLabel`. (`GoalDetail.seenBy` is P5.1's and is not read by any phase 4 widget.) |

**If a case cannot be made to compile.** Stop the phase and report which row failed. The correction is phase 3's: a change on `goals/phase-03` (merged into this branch afterwards) to the files P3.3 or P3.4 own (`internal/wire/goals*.go`, `internal/goals/present.go`, `routes_read.go`, `rollup.go`), with its server test, `make types`, `make openapi`, and one line in [10-decisions.md](../architecture/10-decisions.md), "Build corrections". The phase 4 branch then rebases. Nobody in this phase edits those files, and no widget step starts on a workaround. Where phase 3 shipped a different name for the same fact, [07](../architecture/07-backend-and-api.md) and the generated types win: this file and the rows of section 7.1 are corrected to the shipped name in this step.

**Tests.** The file is the test. Nothing else is added.

**Done.** `contract.test.ts` has eight passing cases. `git diff --stat` for the step shows that one file (plus this document, if a name was corrected). `make check` is green.

---

### P4.1 Progress parts reshaped (shared, alongside): D5

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md), D5 and section 8; [05](../architecture/05-widgets-and-boards.md), section 5.3 (what each drawing must show and its hidden form); `web/src/shared/ds/README.md` (the steps to add a part). |
| **Depends on** | Nothing in this phase. |
| **Runs with** | P4.0, P4.2. |
| **Owns** | In `web/src/shared/ds/progress/`: `Trend.tsx`, `Trend.module.css`, `Ladder.tsx`, `Ladder.module.css`, `MarkRow.tsx`, `MarkRow.module.css`, `StepList.tsx` (**new**), `StepList.module.css` (**new**), and a test beside each. |
| **May append to** | `web/src/shared/ds/index.ts`, `web/src/shared/ds/README.md` (the `progress/` row), `web/src/modules/design/DesignPage.tsx` and its `usage.ts` (specimens). |
| **Must not touch** | `GoalCard`, `GoalDrawing`, `GoalStatus`, `GoalForm`, `GoalSettings`, `GoalSheet`, `GroupList`, `goalProgress.ts`, `goalTypes.ts` (P4.3a removes them, after this step); anything in `web/src/modules/goals`; `shared/board`. |

**Builds.**

1. **`Trend` in real values.** Today it takes points of `{ label, value }` with `value` 0 to 100 and reads out "percent". It gains a mode for real values: points of `{ on: string, value: number }` (a day as `YYYY-MM-DD`, a value already scaled for display), an optional second series `due` drawn as a stepped line, a `format` function for the axis and the read-out, and a date axis when `isDetailed`. The percent mode stays for `basics`. With numbers hidden the line keeps its shape, the axis labels are marks and the read-out says the label alone.
2. **`Ladder` takes a window.** A `window` prop: how many steps to draw around the one that is `now` (twelve by default). Steps outside the window are counted in the label for screen readers ("step 14 of 30") and not drawn.
3. **`MarkRow` gains three states.** A record mark is `hit`, `missed`, `caught_up`, `skipped` or `left_out` ([03](../architecture/03-scoring.md), section 7.3; `skipped` is round 12's: a window a parent skipped, or one somebody was away for). Main's `MarkRow` has `done`, `missed`, `now` and `open`. Add `caughtUp`, `skipped` and `leftOut`, each with a look told apart from `done`, `missed`, `open` and from each other without relying on color alone; the accessible word for `skipped` is "Skipped". `skipped` is counted neither with `done` nor with `missed` in the label; count `caughtUp` with `done` in the label, as [08](../architecture/08-shared-platform.md) D5 says.
4. **`StepList` (new).** Rows in order, each `{ id, label, state: 'done' | 'next' | 'open', note? }`, with a `limit` (how many open rows to show) and "and N more" through `Figure`. Presentational: no tick control. The tick arrives with P5.6 as a slot the caller fills.
5. **Exports.** `Trend`, `Ladder`, `MarkRow`, `StepList`, `Ring`, `PaceBar`, `Segments`, `BigNumber`, `Countdown` are all exported from `shared/ds/index.ts` (today `Trend` exports only its point type).
6. **The standing rule.** Nothing in `shared/ds` imports from `@/lib/wire`, and no identifier, prop or comment example added here says goal, container, track or entry.

**Tests** (`renderUi`, beside each part).

| Test | Proves |
|---|---|
| `Trend.test.tsx`: "reads out the last real value with its unit" | The real-value mode and its `format`. |
| `Trend.test.tsx`: "draws what had come due as a second series" | The stepped series is in the accessible description. |
| `Trend.test.tsx`: "with numbers hidden the axis labels are marks and no figure is read out" | The hidden form, asserted as `docs/testing.md` says. |
| `Trend.test.tsx`: "still charts percentages for a caller that gives none of the new props" | `basics` is not broken. |
| `Ladder.test.tsx`: "draws twelve steps around now and says how many there are in all" | The window. |
| `MarkRow.test.tsx`: "counts a caught-up mark as done and tells a left-out mark apart" | The two new states, by accessible name. |
| `StepList.test.tsx`: "shows the next open steps and how many more there are" | `limit`, the count through `Figure`, and its hidden form. |
| `DesignPage.test.tsx` (existing scheme test) | Every part on `/design` has its usage. |

**Done.** Each part has a specimen on `/design` with made-up data. `shared/ds/README.md` lists `StepList` and the changed props. Nothing in `shared/ds` imports a wire type or names a goal. `basics` and Money tests pass unchanged. `make check` is green.

---

### P4.2 "More for parents · PIN", web half (shared, alongside): D4

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md), D4 and B8; [06](../architecture/06-people-and-visibility.md), section 6; `docs/visibility.md`. |
| **Depends on** | Nothing in this phase (P3.2 built the server half; P1.1 exported `useAskParent`). |
| **Runs with** | P4.0, P4.1. |
| **Owns** | `web/src/shared/ds/people/MoreForParents.tsx` (**new**) and its test; `web/src/shared/board/MoreForParentsLine.tsx` (**new**) and its test. |
| **May append to** | `web/src/shared/ds/index.ts`, `web/src/shared/board/index.ts`, `web/src/shared/ds/README.md`, `web/src/modules/design/DesignPage.tsx`. |
| **Must not touch** | `ParentGate.tsx`, `useAskParent.tsx`, `Screen.tsx`, `useSession.ts` (phase 1's; use them as they are), anything in `web/src/modules/goals`. |

**Builds.**

1. `MoreForParents` in `shared/ds/people`: presentational. Props `{ onAsk: () => void; form?: 'line' | 'tile' }`. It draws the words "More for parents · PIN" as one quiet control with a lock icon through `Icon`. It takes no count and no names and has no prop that could carry one.
2. `MoreForParentsLine` in `shared/board`: `{ isMore: boolean; form?: 'line' | 'tile' }`. It draws nothing when `isMore` is false; the server sends the flag false to a parent, so the part reads no role. Otherwise it draws `MoreForParents`, and a tap asks for a parent's PIN through `useAskParent`, the same act as main's key at the top of the wall (`ParentButton.tsx`, which this step does not touch). **D4 is open** ([08](../architecture/08-shared-platform.md), D4): `docs/visibility.md` on main says of the wall that "nothing says there is more". If the owner has dropped D4 by the time this step starts, the step is not built and the widgets that would draw the line draw nothing; if not, this step amends that sentence in `docs/visibility.md`. Signing in already refetches everything (main's `useStartPin`), so the list is read again as the parent and the line goes. The part never refetches by hand and never calls `invalidateQueries`.
3. The layering holds: `shared/ds` imports nothing from `shared/board`; the wiring is the `shared/board` file.
4. `shared/ds/README.md` gains the part and one sentence: it says one bit, and a module passes it the flag its list answer carried.

**Tests.**

| Test | Proves |
|---|---|
| `MoreForParents.test.tsx`: "says more is for parents and nothing about what" | The words; no digit in the part. |
| `MoreForParentsLine.test.tsx`: "is absent for a parent" | `who: 'parent'`, flag true: nothing drawn. |
| `MoreForParentsLine.test.tsx`: "is absent when nothing was left out" | Flag false, as the wall. |
| `MoreForParentsLine.test.tsx`: "asks for a parent's PIN, and after it the list is read again and the line is gone" | Over `stubApi`: the wall taps, the pad opens, the right PIN posts `POST /session/pin`, the stubbed list is requested a second time and now answers with the flag false. |
| `MoreForParentsLine.test.tsx`: "a wrong PIN leaves the line and shows the server's sentence" | `refuse(...)` on the PIN route. |

**Done.** A specimen on `/design`. Both exports in the two barrels. No Goals word in either file. `make check` is green.

---

### P4.3a Foundation: hooks, fixtures, shells, small parts; the goal parts leave the design system (R1, shared alongside); the sample module retired

This step is the phase's web contract: everything two or more of the tandem steps need. It also removes what it replaces, because the gate must be green when it merges and the old screens cannot survive the removal of the parts they import.

| Field | |
|---|---|
| **Inputs** | [05](../architecture/05-widgets-and-boards.md), sections 2, 3, 4.1, 7.3 (keys, subjects, kept tiles), 12; [07](../architecture/07-backend-and-api.md), sections 5.1, 10.1, 11; [08](../architecture/08-shared-platform.md), R1, B1, B2, B5, B6, B8; `docs/modules.md` (a module's manifest, routes with `title` and `parent`, sheets); `docs/testing.md`. |
| **Depends on** | P4.1 (it edits `shared/ds/progress` and `shared/ds/index.ts` after P4.1), P4.2, and P4.0 (the contract check has passed). |
| **Runs with** | Nothing. |
| **Owns** | Everything listed under "Builds" below. In particular: `web/src/modules/goals/module.ts`, `widgets.ts`, `goalsBoard.ts`, `GoalsPage.tsx`, `ContainerPage.tsx` (**new**), `GoalSheetView.tsx`, `GoalsAdmin.tsx`, `ResetPage.tsx`, `api/` (created by P4.0, which keeps `contract.test.ts`), `parts/` (**new**), `previews/madeUp.ts` (**new**), `testing/scenes.ts` (**new**); the goal builders in `web/src/test/wireFixtures.ts`; the removals in `web/src/shared/ds/progress/` and `web/src/shared/ds/index.ts`; `web/src/modules/money/MoneyPage.tsx` and its test (one placement removed); one test case in `web/src/modules/me/PersonPage.test.tsx`; the goal specimens in `web/src/modules/design/DesignPage.tsx`. |
| **May append to** | `web/src/shared/ds/README.md`; `docs/modules.md` (R1's line); [10-decisions.md](../architecture/10-decisions.md), "Build corrections". Regenerates `docs/catalogue.json`. |
| **Must not touch** | `web/src/shared/board/*` engine files ([README.md](README.md), section 5.3); `web/src/modules/today`; `web/src/modules/basics` beyond the import renames in item 7; `web/src/app/modules.ts`; any server file but the goals entry's `Pages` in `internal/modules/modules.go` (see `module.ts` below). |

**Builds.**

**1. Read hooks**, one file each under `web/src/modules/goals/api/`, each a named hook around `useQuery` and `api('GET ...')`. `api/keys.ts` exports `goalKeys = keysFor('goals')`. Route names are [07](../architecture/07-backend-and-api.md)'s; the types come from the route, never paired by hand (`CLAUDE.md`, "API contract").

| Hook | Route | Key | Notes |
|---|---|---|---|
| `useGoals(filter?)` | `GET /goals` | `goalKeys.list(filter)` | `filter`: `{ containerId?, personId?, state? }`. Answers `GoalList`: `goals`, `rollup`, `isMoreForParents`. |
| `useGoalContainers(state?)` | `GET /goal-containers` | `goalKeys.sub('containers', { state })` | Answers `GoalContainerList`. |
| `useGoalContainer(id)` | `GET /goal-containers/{id}` | `goalKeys.sub('container', { id })` | Disabled while `id` is undefined. A 404 is the query's error; the page says the container is not there. |
| `useGoalTypes()` | `GET /goal-types` | `goalKeys.sub('types')` | For a type's label ("every habit goal"). |
| `useGoal(seriesId)` | `GET /goal-series/{id}` (G5) | `goalKeys.detail(seriesId)` | Answers the `GoalDetail` of the newest goal of the series that the reader may see, with its record up to 53 marks (G6) and its `series` for the running period (G7, `span` left out). A 404 is the query's error: the sheet says the goal is not there. Nothing resolves a series through the list. `GET /goals/{id}` is not read in this phase. |
| `useGoalEntries(goalId, range)` | `GET /goals/{id}/entries` | `goalKeys.sub('entries', { goalId, from, to })` | `range` is days from `lib/dates` and `useNow()`. `goalId` is the `id` of the `GoalDetail` that `useGoal` answered. |
| `useGoalsSettings()` | the platform's module settings, through `useModuleSettings('goals', parse)` (exported by B8) | the platform's | `parse` never throws and returns the defaults of [07](../architecture/07-backend-and-api.md), section 11. Read-only in this phase. |

Every key starts with the module's id, so a write that tells the `goals` topic refetches all of them (`lib/useChange.ts`); nothing here calls `invalidateQueries`. `api/hooks.test.tsx` has one case per hook (so no hook is an unused export): it asks the right route with the right query, and a refused answer surfaces the server's sentence.

**2. Fixtures.** Phase 3 added a builder per goal wire type, as every wire type owes. From this step on, this step owns them: each is made complete and believable (`goal()`, `goalTrack()`, `goalList()`, `goalDetail()`, `goalContainer()`, `goalContainerList()`, `goalContainerDetail()`, `goalRollup()` with its parts, `goalEntry()`, `goalEntryList()`, `goalType()`, `goalTypeList()`, and the parts of a track), composed from one another, with made-up content only. `web/src/modules/goals/testing/scenes.ts` (**new**, imported only by tests) builds the scenes the tandem steps share:

| Scene | Holds |
|---|---|
| `seedScene()` | The shape of the seed in [07](../architecture/07-backend-and-api.md), section 14, as stub answers: two top containers, three levels, a goal of every shape, a shared track, per-person tracks, a household goal, an open-ended habit, a goal with catch-up on. People are the quiet server's seed family. |
| `everyShape()` | One `GoalDetail` per row of [05](../architecture/05-widgets-and-boards.md), section 7.4: a total that repeats, a total by a date, a level, steps, a date. |
| `fortyGoals()` | Forty goals under five containers, for the scrolling tests. |
| `asReader(scene, 'wall' | 'kid' | 'parent')` | The same scene as the server would answer each reader: things left out, `isMoreForParents` set where something was. The filtering is done here in the fixture so that no widget test can pass by hiding on the screen. |

`previews/madeUp.ts` (**new**, not a test file) holds the made-up wire values the previews draw ("Read 20 books", 12 of 20), typed with the wire types so a wire change fails the build.

**3. Small parts** under `web/src/modules/goals/parts/` (**new**), each used by this step's shells or tested here, so the tandem steps share them without sharing a file:

| Part | Does |
|---|---|
| `scope.ts`: `useScope()` | Reads `useFrame()?.subject` and answers `{ kind: 'everything' } | { kind: 'person', id } | { kind: 'container', id } | { kind: 'goal', seriesId }`, with `goalsFilter(scope)` giving the `useGoals` filter. Subject kinds are `'person'`, `'goals.container'` and `'goals.goal'` ([05](../architecture/05-widgets-and-boards.md), section 7.3). Exhaustive switch (`switch-exhaustiveness-check` is on). |
| `StatusChip.tsx` | A track's `healthLabel` in a `Badge` whose `tone` is the track's `tone` (G1) through `tones.ts`. Draws nothing when the server sent no label: that is how an open-ended goal has no on-track word. No mapping from a health key to a sentence exists on the web. |
| `tones.ts` | The one table from the wire's five tones (`quiet`, `calm`, `good`, `attention`, `alert`; G1 on a track, G3 on a roll-up and its parts) to the `tone` of `Badge`, `Icon` and `CountStrip`. It is the table of [05](../architecture/05-widgets-and-boards.md) section 4.1 (the mapping [03](../architecture/03-scoring.md) section 15.5 defers to). Exhaustive over the wire's enum. Nothing on the web maps a `health` or a `worst` key to a tone. |
| `FigureLine.tsx` | One server-worded sentence in its two forms (G4): props `{ text, inWords }`. It draws `text` while numbers show and `inWords` while they are hidden, reading the hidden state from `useNumbersHidden()` (D3), so a hidden tile still says "this month" and "left to go" and holds no digit of an amount. It strips and rewrites nothing itself. When the server sent an empty `inWords`, it draws one mark through `Figure` in place of the sentence. |
| `Flame.tsx` | The streak: `<Icon of={IconFlame} tone=... />` (`active` at one or more, `quiet` at none), the count through `Figure`, and the server's label ("5 week streak"). With no streak, the best one as the thing to beat. |
| `RecordMarks.tsx` | A `GoalRecord`'s marks as `MarkRow` props (`hit`, `missed`, `caught_up`, `left_out` onto P4.1's states), with a `limit`. |
| `Owners.tsx` | The faces of a goal's people from `useFamily()`, or the household mark for a household goal. |
| `useOpenGoal.ts` | `open(seriesId)` through `useOpenSheet()` with the sheet id `goals.goal`. |

**4. Shells.** Pages and the sheet with their keys, subjects, grids and kept tiles in place, and placeholder outlines. P4.7 replaces the outlines and adds `suggests`, `startsFrom` and the header actions; it does not change the shells' routes or keys.

| File | Shell |
|---|---|
| `goalsBoard.ts` (rewritten) | Constants `GOAL_TILE = 'goals.goal'`, `GOAL_SHEET = 'goals.goal'`, `GOALS_GRID` (six by three), the key functions `personBoard(id)`, `containerBoard(id)`, `goalBoard(seriesId)`, `typeBoard(typeKey)`, the placement helpers `goalPlacement(goal, size)` (`id: 'goals.goal:<seriesId>'`, `settings: { seriesId }`) and `containerPlacement(container, size)`, and four outline functions `mainOutline`, `personOutline`, `containerOutline`, `goalOutline`, each returning for now only the kept tile (or nothing for main). Pure functions of fetched data; no hook in this file. `useGoalsHome` and `usePersonGoals` (which used `follows`) are deleted. |
| `GoalsPage.tsx` (rewritten) | At `/goals/:personId?`. A `BoardPage` with `board` `goals` or `goals.person.<id>`, `grid` six by three, `defaults` from the outline, and for a person `subject={{ kind: 'person', id }}` and `keeps` the `goals.all` placement. Its queries go through `QueryState` (`CLAUDE.md`, "Render query results"). A `personId` that is nobody's shows what the page shows on main for that case. |
| `ContainerPage.tsx` (**new**) | At `/goals/in/:containerId`, declared in the manifest with `title: 'Goals'` and `parent: '/goals'`, and listed before `/goals/:personId?` so `in` is not read as a person. A `BoardPage` on `goals.container.<id>` with `subject={{ kind: 'goals.container', id }}`, `keeps` `goals.all`, and `Page`'s `title` and `parent` from `useGoalContainer` (the container's name; the page of the container above it, or `/goals`). The trail and the way back are the shell's, never drawn by the page. A 404 says the container is not there. `isFixed` when `isPutAway`. |
| `GoalSheetView.tsx` (rewritten) | The sheet `goals.goal`; `subject` is the series id. A `BoardSheet` with `board` `goals.goal.<seriesId>`, `subject={{ kind: 'goals.goal', id: seriesId }}`, `keeps` the goal's own tile at `2x2`, `title` the goal's title, `lead` its container path as links. A series the reader may not see closes to a line saying it is not there. |
| `module.ts` (rewritten) | Routes `/goals/in/:containerId`, `/goals/reset`, `/goals/:personId?`; `widgets: goalWidgets` from `widgets.ts`; `sheets: [goalSheet]`; Admin section `goals` only. The route `/goals/year` and the Admin section `year` are removed ([07](../architecture/07-backend-and-api.md), section 15). No `metrics` yet (P4.3b). **The pages are things on the server** (main, `2a4d11b`): the goals entry's `Pages` in `internal/modules/modules.go` is changed in this same change to match, and it is the one server line this step edits. It becomes `{Path: "/goals/in/:containerId", Key: "container", Name: "A container's page", Under: "/goals/:personId?"}`, `{Path: "/goals/reset", Key: "reset", Name: "Sunday reset", Under: "/goals/:personId?"}`, `{Path: "/goals/:personId?"}`; the `/goals/year` page goes (a rule a parent had set on `goals.page.year` is then under no thing and does nothing). Then `make catalogue`; `TestThePagesMatchTheFrontend` (`internal/modules/modules_test.go`) holds the two lists equal and fails otherwise. No page of this module checks who may open it: `RegistryProvider` gives a reader only the routes the server listed for them. |
| `widgets.ts` (rewritten) | `export const goalWidgets: readonly Widget[] = [];` and `goalSheet`. Empty until P4.3b to P4.6 each append a line. |

**5. The sample module is retired.** Deleted with their tests: `goalsStore.ts`, `goalsFixtures.ts`, `goalDisplay.ts`, `newGoal.ts`, `KeptTile.tsx`, `YearTile.tsx`, `MoneyGoalsTile.tsx`, `MyGoalsTile.tsx`, `MyGoalsTile.module.css`, `GoalTile.tsx`, `GoalTileSettings.tsx`, `YearPage.tsx`, `YearAdmin.tsx`, `yearStore.ts`. (`GoalTile.tsx`, `GoalTileSettings.tsx` and `MyGoalsTile.tsx` come back under the same names in P4.3b and P4.4.) Two screens survive, cut down so they no longer read the sample store:

| Screen | In this step | Rebuilt |
|---|---|---|
| `GoalsAdmin.tsx` | A read-only `DataTable` over `useGoals()`: title, container path, people, state. No add, edit or remove. | P5.9 |
| `ResetPage.tsx` | Reads its shared goals from `useGoals()` and shows each one's `standing` and status chip. Its log buttons are removed. "Start the week" stays screen-only. `resetFixtures.ts` stays. | P6.8 |

Consequences in other modules, by id only: `web/src/modules/money/MoneyPage.tsx` loses the `goals.money` placement from its `defaults` and its test loses the assertion on money goals ([05](../architecture/05-widgets-and-boards.md), section 4.4, puts `goals.all` there with a `module` setting; that needs phase 7's `module` setting and filter (P7.6, P7.9) and is placed by P8.4). The Me test case "shows the person's goals and logs progress on one" in `web/src/modules/me/PersonPage.test.tsx` is reduced to what holds with no `goals.mine` registered; P4.4 restores the reading half and P5.6 the logging half. Me's placement of `goals.mine` stays in `PersonPage.tsx`: a board leaves off a tile whose widget is not registered.

**6. R1, design-system half.** `GoalCard.tsx`, `GoalCard.module.css`, `GoalDrawing.tsx`, `GoalDrawing.module.css`, `GoalForm.tsx`, `GoalSettings.tsx`, `GoalSheet.tsx`, `GoalStatus.tsx`, `GroupList.tsx`, `GroupList.module.css`, `goalProgress.ts` and `goalTypes.ts` leave `web/src/shared/ds/progress/`, and their exports leave `shared/ds/index.ts`. Nothing is moved into the module verbatim: the module's replacements are this step's `parts/` and P4.3b's `drawings/`. Their specimens leave `DesignPage.tsx` and `usage.ts`; the `GoalCard` case leaves `web/src/shared/ds/rewards/rewards.test.tsx`. `shared/ds/README.md` and `docs/modules.md` drop the names.

**7. What `basics` and Money still import.** On main `web/src/modules/basics/BasicTiles.tsx` imports `goalPercent`, `goalStanding`, `GoalStatus` and `GoalProgress` from `@/shared/ds`, and `web/src/modules/money/metrics.ts` imports `GoalStatusName`. P1.6 (B6) made `Metric` own its fields. Check what those two files import when this step starts. Anything they still take from a file this step deletes is not moved into Goals (`basics` may not import a module): it stays shared under a name with no goal word, beside the metric it describes (`shared/board/metric.ts`) or as a plain status badge in `shared/ds`, and the two importers are renamed to match. Record the rename in "Build corrections".

**Tests.**

| Test | Proves |
|---|---|
| `api/hooks.test.tsx`, one case per hook | Item 1. |
| `parts/scope.test.tsx`: "reads everything, a person, a container or a goal from the board" | `useScope` on a board with each subject, and `undefined` outside a board. |
| `parts/StatusChip.test.tsx`: "draws the server's word in the server's tone and nothing when there is none" | No web-side wording or toning; the open-ended case. A stand-alone goal's "Start a new streak" arrives with `health: behind` and `tone: attention` and is drawn as attention. |
| `parts/FigureLine.test.tsx`: "says the sentence in words while numbers are hidden" | G4: the `inWords` form is drawn, the `text` form is not in the document, and an empty `inWords` is one mark. |
| `parts/Flame.test.tsx`: "shows the streak, or the best to beat, and a mark while numbers are hidden" | Both forms and the hidden form. |
| `parts/RecordMarks.test.tsx`: "tells hit, missed, caught up, skipped and left out apart" | By accessible name; the skipped mark's word is "Skipped". |
| `GoalsPage.test.tsx` (rewritten): "the main board and a person's board mount on their keys"; "a person's board keeps its list tile" | The shells, with `stubApi` asserting `GET /boards/goals` and `GET /boards/goals.person.3`. |
| `ContainerPage.test.tsx`: "takes its title and its way back from the container"; "says a container the reader may not see is not there" | `title`, `parent`, the 404. |
| `GoalSheetView.test.tsx` (**new**): "opens a goal by its series as a board that keeps the goal's tile" | At `/goals?sheet=goals.goal&subject=<seriesId>`. |
| `GoalsAdmin.test.tsx`, `ResetPage.test.tsx` (rewritten) | The cut-down screens read the API and offer no write. |
| `module.test.ts` (**new**): "nothing of the old sample contract is left" | A source test: no file under `web/src` references `goalsStore`, `goalsFixtures`, `GoalCard`, `GoalDrawing` from `@/shared/ds`, `goalProgress`, `goalTypes`, `goals.year`, `goals.kept` or `goals.money`. |
| `wireFixtures.test.ts` (existing) | Every goal wire type still has a builder. |

**Done.** `/goals`, `/goals/<personId>`, `/goals/in/<containerId>` and the sheet mount over the API with only their kept tiles. `web/src/shared/ds` names no goal. No file of the sample module is left except `ResetPage.tsx` and `resetFixtures.ts`. `docs/catalogue.json` shows the route `/goals/in/:containerId`, no `/goals/year`, no `year` Admin section and, until the tandem steps append theirs, no Goals widget. `make check` is green.

---

### P4.3b The goal tile, its drawings and the published numbers

| Field | |
|---|---|
| **Inputs** | [05](../architecture/05-widgets-and-boards.md), sections 4.3 (`goals.goal`), 5 (anatomy, switches, drawings, the swap rule) and 6; [03](../architecture/03-scoring.md), sections 10 and 15; [08](../architecture/08-shared-platform.md), B6; `docs/widgets.md` ("a setting no field covers", "Linking a tile to data"). |
| **Depends on** | P4.3a. |
| **Runs with** | P4.4, P4.5, P4.6. |
| **Owns** | `widgets/goal.ts`, `GoalTile.tsx`, `GoalTileSettings.tsx`, `drawings/GoalDrawing.tsx`, `drawings/TrackRows.tsx`, `drawings/fits.ts`, `previews/GoalPreview.tsx`, `api/goalMetrics.ts`, `words.test.ts`, and a test beside each (all **new** or recreated). |
| **May append to** | `widgets.ts` (one line); `module.ts` (the `metrics` entry); `previews/madeUp.ts`; `testing/scenes.ts`; `web/src/modules/design/PlaygroundPage.tsx` (its starting tiles, by id). Regenerates `docs/catalogue.json`. |
| **Must not touch** | `parts/` (ask P4.3a's owner, or add a part of its own under `drawings/`); the shells; `shared/ds`; `shared/board`. |

**Builds.**

1. **`goals.goal`** (`widgets/goal.ts`): name "A goal"; `sizes` `['1x1', '2x1', '1x2', '2x2']`; kind each, through `useChoices` over `useGoals(goalsFilter(scope))`: every goal the answer holds, by series, with `id: 'goals.goal:<seriesId>'` and `settings: { seriesId }`. On a person's board the choices are that person's goals and every household goal. A hand-written `parse`, because `seriesId` is a setting no field covers: it reads `seriesId` (a string of digits, else `''`), `drawing` (an allowed value, else `'auto'`), and `isStreakShown`, `isLastShown`, `isRhythmShown` (booleans, each `true` unless stored `false`). It never throws. The `fields` it declares for the catalog are the four of [05](../architecture/05-widgets-and-boards.md), section 5.2.
2. **`GoalTileSettings.tsx`**: a `Form` from `@/shared/ds` with one `select` ("Drawn as": `auto`, then every drawing in the goal's `drawings`, each marked when it does not fit the tile's present size) and three `switch` fields ("Streak", "Last time", "This week", the last described with the goal's own rhythm word). How far and the status chip have no switch.
3. **`GoalTile.tsx`**: one `WidgetTile` with `query`, `owner`, `count` (the track's open asks the tile does not already draw), `status` (the `StatusChip`), and `onOpen` (`useOpenGoal`). The body follows the anatomy of [05](../architecture/05-widgets-and-boards.md), section 5.1, top to bottom, less the log control. On a person's board it draws that person's track; elsewhere a goal with more than one track draws `rows`. A goal whose `source` says it is paused draws the server's paused line in place of the chip; before phase 7 no goal has a source, so this is covered by a fixture only.
4. **`drawings/GoalDrawing.tsx`**: an exhaustive `switch` on the wire's drawing value (`bar`, `ring`, `boxes`, `number`, `trend`, `days`, `periods`, `ladder`, `list`, `countdown`, `rows`) from a track's facts to a plain part's props. `drawings/fits.ts` is the swap rule as a pure function, `drawingFor(stored, allowed, size, track)`: the stored drawing when the goal allows it, the size is at least the drawing's smallest ([05](../architecture/05-widgets-and-boards.md), section 5.3 table) and its own limit holds (`boxes` needs a target of 24 or fewer, read from the wire, not computed); otherwise the first allowed drawing that fits. The stored setting is never rewritten.
5. **`drawings/TrackRows.tsx`**: one row per track in family order (never sorted by progress): face, name, a compact form of the default drawing, the track's own `StatusChip`, `Flame` and short ask. The tile has no headline chip when it draws `rows`.
6. **The record** in the `periods` drawing and beside the flame at two columns: `RecordMarks`, so hit, missed, caught up, skipped and left out are told apart.
7. **Published numbers** (`api/goalMetrics.ts`, on the manifest as `metrics: goalMetrics`): a `MetricSource` as main's `web/src/modules/money/metrics.ts` is one, `{ queryKey: goalKeys.sub('metrics'), read }`, whose async `read` asks `GET /goals` and `GET /goal-containers` through `api()` (the routes `useGoals()` and `useGoalContainers()` read) and maps the two answers. The key is under `keysFor('goals')`, so the numbers are read again when Goals tells of a change. Each number is a `Metric` as P1.6 left it: `kind` is `goal` or `container`, `group` is "Goals", and the `reading` (`percent`, `big`, `small`, `status`, `history`) is filled from the server's own figures and words. A goal with one track publishes `goals.goal.<seriesId>`; one with several publishes `goals.goal.<seriesId>.<personId>` per person. A container publishes `goals.container.<id>`. A reading is what the server sent (the track's fraction and amounts, its status; a container's on-track count against its count of tracks); the hook maps fields and computes nothing. `group` is "Goals". Nothing in the browser decides who is offered a number: the lists were fetched as the reader. While a list is loading the source's `read` has not answered, and a linked tile shows what was typed in, as on main.
8. **The playground**: `/design/widgets` gains a goal tile, by id, drawn from the worktree's seeded data.

**Tests.**

| Test | Proves |
|---|---|
| `GoalTile.test.tsx`: "draws every allowed type-and-drawing pair at its smallest size and at 2x2" | A table over the five built-in types and each drawing they allow ([05](../architecture/05-widgets-and-boards.md), section 5.3): the drawing's accessible name is present and nothing overflows into a second tile. |
| `GoalTile.test.tsx`: "swaps a drawing that does not fit and shows the chosen one again when made larger" | The swap rule; the stored setting is unchanged in the `PUT /boards/{key}` body. |
| `GoalTile.test.tsx`: "each switch takes its part off the tile" | Streak, last time, this-week, set through the settings panel on a board; how far and the chip stay. |
| `GoalTile.test.tsx`: "an open-ended goal shows its streak and no on-track word" | No badge; the flame and count are there. |
| `GoalTile.test.tsx`: "a goal that is gone or was not sent is left off and the board still draws" | A stored placement for a series absent from `GET /goals`: no tile, no error, the other tiles draw. |
| `GoalTile.test.tsx`: "with numbers hidden every figure is a mark and the chip, the flame and the record still show" | The hidden form. |
| `GoalTile.test.tsx`: "on a person's board it draws that person's number; elsewhere one row for each" | `rows` and family order. |
| `GoalTile.test.tsx`: "tapping it opens the goal by its series" | The address gains `sheet=goals.goal&subject=<seriesId>`. |
| `GoalTile.test.tsx`: "offers no way to log" | No button named for logging exists in this phase. |
| `fits.test.ts` | `drawingFor` as a pure table, an unknown stored value included. |
| `goalMetrics.test.tsx`: "a Progress tile and A number tile can follow a goal and a container" | `renderModule(goalsModule, { beside: [basicsModule] })`: the `follow` field lists the goal and the container; the tile shows the server's figures. "A kid is offered only what the kid was sent." |
| `words.test.ts`: "no sentence this module can draw makes a miss the headline" | Reads every string literal in `web/src/modules/goals` (source test) and every `healthLabel` the fixtures can produce for a goal that stands alone, and fails on "missed", "failed" or "behind" as a chip or a tile label, and on any exclamation mark. The one allowed use ([03](../architecture/03-scoring.md), section 15.2, "Missed yesterday" as a line under an "On track" chip) is the server's and is listed by name in the test. |

**Done.** The common done. Every row of the anatomy table in [05](../architecture/05-widgets-and-boards.md), section 5.1, is on the tile or is a control this phase leaves out. `basics.progress` and `basics.number` follow a seeded goal on `/design/widgets`. `make check` is green.

---

### P4.4 Lists: `goals.all`, `goals.mine`, `goals.due`, `goals.activity`

| Field | |
|---|---|
| **Inputs** | [05](../architecture/05-widgets-and-boards.md), sections 4.2, 4.3 (the four widgets), 9; [06](../architecture/06-people-and-visibility.md), section 6; [08](../architecture/08-shared-platform.md), D1, D4. |
| **Depends on** | P4.3a. |
| **Runs with** | P4.3b, P4.5, P4.6. |
| **Owns** | `widgets/all.ts`, `widgets/mine.ts`, `widgets/due.ts`, `widgets/activity.ts`; `tiles/AllTile.tsx`, `MyGoalsTile.tsx`, `tiles/DueTile.tsx`, `tiles/ActivityTile.tsx`; `api/useGoalActivity.ts` (**new**); their previews and tests; the Me test case P4.3a reduced. |
| **May append to** | `widgets.ts` (four lines), `previews/madeUp.ts`, `testing/scenes.ts`, `PlaygroundPage.tsx`. Regenerates `docs/catalogue.json`. |
| **Must not touch** | `ScrollList` and `MoreForParentsLine` (shared; a need is reported, not patched), the shells, other steps' widget files. |

**Builds.**

| Widget | Declaration | Body |
|---|---|---|
| `goals.all` | "Everything in here"; once; `sizes` `['2x3', '2x2', '3x3', '2x1', '1x2']`; `fieldSettings` with `people` ("Whose"; nobody picked is everyone) and `isDoneShown` (switch, off). | `useGoals(goalsFilter(scope))`. Rows on `ScrollList` under group headings: a heading is a container (from each goal's `containerPath`) and links to `/goals/in/<id>`; a row is the goal's name, `Owners`, `StatusChip` and its number through `FigureLine`; tapping opens the goal. `count` on the list is the number of goals. `resetKey` changes when nobody is here any more (`useHere()`). `isDoneShown` adds goals whose `state` is `done` or `closed`. The `people` field narrows by owner. The foot is `MoreForParentsLine` with the answer's `isMoreForParents`. Empty: "No goals here yet." (the "Add a goal" action is P5.7's). |
| `goals.mine` | "My goals"; once; `isPersonal` (after B1 that is `subject.kind === 'person'`); `sizes` `['2x3', '3x3', '2x2', '1x3']`; `noSettings`. | `useGoals({ personId })` from the frame. A short `ScrollList`, tracks with an open ask first (a filter and a stable partition of what the server sent), each row name, chip and standing; a row opens the goal. Empty: "No goals yet." It exists so Me's board keeps working by id. |
| `goals.due` | "Still to do"; once; `sizes` `['2x2', '2x1', '1x2', '2x3']`; `fieldSettings` with `people` ("Whose"). | The tracks in scope whose `ask` is open, in the server's order: face, goal, the running rhythm's label ("12 of 20 this month") through `FigureLine`, and the ask. `2x1` shows two rows and "and N more" through `Figure`; taller sizes use `ScrollList`. A row opens the goal; there is no log control in this phase. Empty: the server's rhythm word in "Nothing left to do this week." |
| `goals.activity` | "Lately"; once; `sizes` `['2x2', '2x1', '2x3']`; `fieldSettings` with `days` (select: 7 or 30; starts on 7). | `api/useGoalActivity.ts` picks the read from the scope: a goal subject reads `list-goal-entries`; a container subject reads `list-goal-container-entries`; no subject reads `list-all-goal-entries` (`GET /goal-entries?from=&to=`, G2); a person subject reads the same route with `personId`. Today's board has no subject and reads the first form. Rows newest first: face (or the household mark for a household entry, never who tapped), goal, the server's day word, the value through `Figure` with the unit's decimals through `lib/quantity.ts`. Voided entries are not drawn. No edit, remove or "Record for" in this phase. The foot carries `MoreForParentsLine` with the answer's `isMoreForParents` on a container's list and on the list across every goal; one goal's list has none. Empty: "Nothing logged yet." This step owns both forms of the widget. |

**Tests** (one file per widget).

| Test | Proves |
|---|---|
| `AllTile.test.tsx`: "lists everything with no subject, a container's goals at any depth on its page, and a person's goals on theirs" | The three scopes, at `/goals`, `/goals/in/<id>`, `/goals/<personId>`; the request's query is asserted. |
| `AllTile.test.tsx`: "forty goals scroll inside the tile" | `fortyGoals()`: every row is in the document and reachable by keyboard, the region is labeled and says forty, and the board has no second scrolling region. |
| `AllTile.test.tsx`: "a heading leads to its container's page and a row opens its goal" | Links and the sheet address. |
| `AllTile.test.tsx`: "shows More for parents to the wall and to a kid when something was left out, and not to a parent" | `asReader`; the hidden goal's name is nowhere in the document; no digit is in the line. |
| `AllTile.test.tsx`: "Whose and Show done change what is listed" | Both fields, set through the panel. |
| `AllTile.test.tsx`: "on a person's and a container's board it cannot be taken off" | The kept tile offers no remove while arranging. |
| `MyGoalsTile.test.tsx`: "is offered only on a person's board and lists that person's goals, asks first" | `isPersonal`; order. |
| `web/src/modules/me/PersonPage.test.tsx`: "shows the person's goals" (restored) | Me's board, naming `goals.mine` by id, draws it. |
| `DueTile.test.tsx`: "lists what is still asked, says how many more at 2x1, and scrolls when taller" | Sizes; the count through `Figure`. |
| `DueTile.test.tsx`: "on a person's board it is that person's asks" | Scope. |
| `ActivityTile.test.tsx`: "reads one goal's entries on a goal's board, a container's entries on its page, everything with no subject and one person's on theirs" | The four scopes and their routes (G2); the request's path and query are asserted, `personId` included. |
| `ActivityTile.test.tsx`: "shows More for parents under the list of everything when something was left out" | `asReader`; the hidden goal's title is nowhere in the document. |
| `ActivityTile.test.tsx`: "a household entry shows the household and never who tapped" | [06](../architecture/06-people-and-visibility.md), section 3. |
| `ActivityTile.test.tsx`: "seven days or thirty" | The `days` field changes the range asked. |
| Each file: loading, failed, empty; numbers hidden; wall, kid, parent | The common done. |

**Done.** The common done for all four. `make check` is green.

---

### P4.5 Summaries: `goals.container`, `goals.summary`, `goals.note`, `goals.streaks`, `goals.dates`

| Field | |
|---|---|
| **Inputs** | [05](../architecture/05-widgets-and-boards.md), sections 4.2, 4.3; [03](../architecture/03-scoring.md), sections 10, 14, 15.4; [08](../architecture/08-shared-platform.md), D2. |
| **Depends on** | P4.3a. |
| **Runs with** | P4.3b, P4.4, P4.6. |
| **Owns** | `widgets/container.ts`, `widgets/summary.ts`, `widgets/note.ts`, `widgets/streaks.ts`, `widgets/dates.ts`; `tiles/ContainerTile.tsx`, `drawings/ContainerRows.tsx`, `tiles/SummaryTile.tsx`, `tiles/NoteTile.tsx`, `tiles/StreaksTile.tsx`, `tiles/DatesTile.tsx`; their previews and tests. |
| **May append to** | `widgets.ts` (five lines), `previews/madeUp.ts`, `testing/scenes.ts`, `PlaygroundPage.tsx`. Regenerates `docs/catalogue.json`. |
| **Must not touch** | `CountStrip` (shared), the shells, other steps' widget files. |

**Builds.**

| Widget | Declaration | Body |
|---|---|---|
| `goals.container` | "A container"; each container not put away, through `useChoices` over `useGoalContainers()` (`id: 'goals.container:<id>'`, `settings: { containerId }`); `sizes` `['2x1', '1x1', '2x2']`; hand-written `parse` for `containerId`. | `1x1`: the name and the counts chip. `2x1`: adds the first two things inside. `2x2`: a row for each thing directly inside (`useGoalContainer(id)`): a goal's row is its short title, a compact `PaceBar` from the track's `fraction` and `dueFraction`, and a status dot; a container's row is its name and its own chip. The chip is the roll-up's `label` in the roll-up's `tone` through `tones.ts` (G3); the tile reads neither `counts` nor `worst`. Never a percent. Tapping the tile navigates to `/goals/in/<id>`. A container whose goals are all hidden reads as empty: "Nothing in here yet." Nothing on this tile says more is there. |
| `goals.summary` | "How it is going"; once; `sizes` `['2x1', '1x1', '2x2']`; `noSettings`; `notices: ['goals.reset']`. | Counts from the scope: `useGoals(filter).rollup` with no subject or a person, the container's `rollup` on a container's board. `1x1`: `CountStrip` from the roll-up's `parts` (each part's `tone`, `count` and `label`, in the server's order; G3). `2x1`: the strip, the roll-up's `label` as the counts in words, goals open and done. `2x2`: adds a row per container directly inside the scope (the top containers with no subject). `MoreForParentsLine` at `2x1` and larger. Empty: "No goals yet." The notice type is declared now; nothing raises it before phase 6. |
| `goals.note` | "A note"; each container that has a note; `sizes` `everySize('2x1')`; hand-written `parse` for `containerId`. | The container's name as the label and its note as the words, as many lines as the size holds. A container whose note is empty has no choice, so its tile is left off. |
| `goals.streaks` | "Streaks"; once; `sizes` `['1x1', '2x1', '1x2']`; `noSettings`. | The tracks in scope with a live streak, longest first (an ordering of the server's counts). `1x1`: the longest, its `Flame` and whose it is. Wider or taller: a row for each with the best beside it. Empty: "No streaks yet. One week starts one." |
| `goals.dates` | "Coming up"; once; `sizes` `['1x1', '2x1', '1x2']`; `noSettings`. | The goals in scope with a `dueOn`, soonest first, by the server's `daysLeft`. `1x1`: the soonest with `Countdown`. Wider or taller: the next few as rows. Empty: "No dates coming up." |

**Tests.**

| Test | Proves |
|---|---|
| `ContainerTile.test.tsx`: "shows the name and counts at 1x1, two rows at 2x1 and everything directly inside at 2x2" | Sizes. |
| `ContainerTile.test.tsx`: "the chip is counts in words and never a percent" | No `%` in the tile; the words and the tone are the server's `label` and `tone` (a fixture whose `worst` is `behind` and whose `tone` is `attention` draws attention). |
| `ContainerTile.test.tsx`: "a container whose goals are hidden from the wall reads as empty and says nothing more" | `asReader(scene, 'wall')`; no hint on this tile. |
| `ContainerTile.test.tsx`: "tapping it opens its page" | Navigation to `/goals/in/<id>`. |
| `SummaryTile.test.tsx`: "counts everything with no subject, one container on its page and one person on theirs" | The three scopes and which answer each reads. |
| `SummaryTile.test.tsx`: "shows More for parents at 2x1 and not at 1x1, and never to a parent" | D4's placement. |
| `SummaryTile.test.tsx`: "carries the reset notice as a count" | `GET /notices` stubbed with one `goals.reset`: the tile's coral count is one. |
| `NoteTile.test.tsx`: "is offered only for a container that has words, and is left off when they are cleared" | Choices. |
| `StreaksTile.test.tsx`: "puts the longest first and shows the best beside each" | Order; with numbers hidden the counts are marks and the flames remain. |
| `DatesTile.test.tsx`: "counts down to the soonest and lists the next" | `Countdown` and the rows. |
| Each file: loading, failed, empty; numbers hidden; wall, kid, parent where it lists things | The common done. |

**Done.** The common done for all five. `make check` is green.

---

### P4.6 The parts of one goal: `goals.record`, `goals.history`, `goals.pace`, `goals.people`, `goals.steps`, `goals.about`

Each is declared with `subject: 'goals.goal'` (B1), so the gallery offers it only on a board whose subject is a goal, and each reads `useGoal(scope.seriesId)`.

| Field | |
|---|---|
| **Inputs** | [05](../architecture/05-widgets-and-boards.md), sections 4.2, 4.3, 7.4; [03](../architecture/03-scoring.md), sections 6.5, 7, 9, 10, 15; [02](../architecture/02-model.md) (shapes; a goal's series). |
| **Depends on** | P4.3a. |
| **Runs with** | P4.3b, P4.4, P4.5. |
| **Owns** | `widgets/record.ts`, `widgets/history.ts`, `widgets/pace.ts`, `widgets/people.ts`, `widgets/steps.ts`, `widgets/about.ts`; `tiles/RecordTile.tsx`, `tiles/HistoryTile.tsx`, `tiles/PaceTile.tsx`, `tiles/PeopleTile.tsx`, `tiles/StepsTile.tsx`, `tiles/AboutTile.tsx`; `api/useGoalHistory.ts` (**new**); their previews and tests. |
| **May append to** | `widgets.ts` (six lines), `previews/madeUp.ts`, `testing/scenes.ts`. Regenerates `docs/catalogue.json`. |
| **Must not touch** | `Trend`, `StepList`, `MarkRow` (shared), `GoalSheetView.tsx`, other steps' widget files. |

**Builds.**

| Widget | Declaration | Body | For a shape it does not fit |
|---|---|---|---|
| `goals.record` | "Its record"; `sizes` `['2x1', '4x1', '2x2']`; `noSettings`. | `2x1`: twelve marks (`RecordMarks`) with `Flame` and the best. `4x1`: every mark the record holds, which on this read is up to 53, a year of weekly windows (G6); `RecordMarks` with no `limit`. `2x2`: the marks with one line per recent window, each mark's `label` ([07](../architecture/07-backend-and-api.md) section 10.3), which says when a weekly window spans two months. | A goal with no record (it adds up to one total, steps, a date) returns nothing. |
| `goals.history` | "Over time"; `sizes` `['2x2', '4x2', '2x1']`; `fieldSettings` with `span` (select: this period, a year, all of it; starts on this period). | `Trend` in real values from the track's `series`, with the stepped line of what had come due. The series comes from `api/useGoalHistory.ts` (**new**, this step's): `GET /goal-series/{id}?span=` with the field's value, `period`, `year` or `all` (G7), keyed `goalKeys.sub('history', { seriesId, span })`. On "this period" the tile reads `useGoal` and makes no second request. `all` reaches back across "do again" to the start of the first goal of the chain. `2x1`: the line alone. Larger: the axis. With numbers hidden the axis labels are marks. | Steps and a date goal: "Nothing to draw yet." A goal with no entries says the same. |
| `goals.pace` | "Its pace"; `sizes` `['1x1', '2x1']`; `noSettings`. | `1x1`: the running rhythm's label and the ask. `2x1`: adds the share per rhythm, what has come due and how far short or ahead, all in the server's words. With catch-up on and a catch-up open it says what catches the last window up; with the switch off it says nothing about catching up. An open-ended goal shows its `Flame` in place of an on-track word. | A date goal and a goal with no pace show their days left or the standing line, never an empty tile. |
| `goals.people` | "Who is on it"; `sizes` `['1x1', '2x1', '1x2', '2x2']`; `noSettings`. | `1x1`: faces with a status dot each. Larger: a row per person with their number, chip and flame, in family order. A household goal shows one row for the household. | A date goal (no track) shows its owners' faces alone. |
| `goals.steps` | "Its steps"; `sizes` `['2x2', '2x3', '1x2']`; `fieldSettings` with `isDoneShown` (switch, on). | `StepList` inside `ScrollList`, each step with its state; a gate step is marked as a parent's. No tick in this phase. Empty: "No steps yet." | A goal whose shape is not steps returns nothing. |
| `goals.about` | "About it"; `sizes` `['2x1', '1x1', '2x2']`; `noSettings`. | `1x1`: the shape's icon (through `Icon`; no table keyed by type) and one line of how it is counted, from the type's label and blurb. `2x1`: adds the container path as links and the dates. `2x2`: adds why, and the goal it repeats or replaced as a link (`before`). It does not say who sees the goal (G8); [05](../architecture/05-widgets-and-boards.md) section 4.3 puts that sentence in the goal's settings (P5.8). | Fits every shape. |

A widget that "returns nothing" renders `null`, as `docs/widgets.md` allows ("or nothing when it has nothing to say"); P4.7's outlines and suggestions then leave it out for that shape, so the gallery on a goal's board does not offer a tile that would be blank. Each tile here states in a comment which shapes it draws for, and P4.7 reads that as its contract.

**Tests.**

| Test | Proves |
|---|---|
| `oneGoal.test.tsx`: "every one-goal widget says something sensible or nothing for a goal of every shape" | A table of the six widgets by the five goals of `everyShape()`, on the goal's sheet: for each cell, either a named piece of text or no tile, exactly as the last column above. No cell throws and none draws an empty frame. |
| `oneGoal.test.tsx`: "none of them is offered on a board that is not a goal's" | The gallery at `/goals` and `/goals/in/<id>` does not list them; the gallery in the sheet does. |
| `RecordTile.test.tsx`: "tells hit, missed, caught up, skipped and left out apart, with the streak and the best" | By accessible name; no "missed" in a heading. |
| `HistoryTile.test.tsx`: "draws what was done against what had come due, and its span can be changed" | The `span` field: "a year" and "all of it" ask `GET /goal-series/{id}` with `span=year` and `span=all`, and "this period" makes no request beyond the goal's own; the hidden form of the axis. |
| `RecordTile.test.tsx`: "at 4x1 it draws every mark it was sent" | A fixture with 53 marks: 53 are in the accessible name; at `2x1` twelve are. |
| `RecordTile.test.tsx`: "at 2x2 a week that spans two months says so" | A fixture mark whose `label` holds the words: the line for that window draws them. |
| `AboutTile.test.tsx`: "says nothing about who sees it" | G8: no such line at any size, as a kid and as a parent. |
| `PaceTile.test.tsx`: "says what catches the last window up only when catch-up is on" | Two fixtures: `isCatchUp` true with a catch-up open, and false. |
| `PaceTile.test.tsx`: "an open-ended goal shows its streak and no on-track word" | Round 11, Q14. |
| `PeopleTile.test.tsx`: "keeps family order whatever the progress" | Order; a household goal is one row. |
| `StepsTile.test.tsx`: "lists the steps in order, hides the ticked ones when asked, and offers no tick" | The field; read-only. |
| `AboutTile.test.tsx`: "links to its containers and to the goal before it" | Links and the sheet address for `before`. |
| Each file: loading, failed, empty; numbers hidden | The common done. |

**Done.** The common done for all six. `make check` is green.

---

### P4.7 Boards: the outlines, the suggestions, the layouts kept alike, the first run

| Field | |
|---|---|
| **Inputs** | [05](../architecture/05-widgets-and-boards.md), sections 7 (all of it), 8, 9, 13 (points 2, 3, 10); [08](../architecture/08-shared-platform.md), B2 to B5 and section 5; [README.md](README.md), section 9; `docs/modules.md`. |
| **Depends on** | P4.3b, P4.4, P4.5, P4.6. |
| **Runs with** | P4.8. |
| **Owns** | `goalsBoard.ts`, `goalsBoard.test.ts`, `GoalsPage.tsx`, `ContainerPage.tsx`, `GoalSheetView.tsx` and their tests; `boards.test.tsx` (**new**). |
| **May append to** | `module.ts` (nothing is expected), `testing/scenes.ts`. Regenerates `docs/catalogue.json` if a route's title changed. |
| **Must not touch** | Any widget file, `widgets.ts`, `web/src/shared/board/*` (a need found here is a new shared step, reported; never patched from Goals), `web/src/modules/today`. |

**Builds.**

1. **The four outline functions** in `goalsBoard.ts`, pure, from fetched answers to `readonly Placement[]`, exactly the arrangements of [05](../architecture/05-widgets-and-boards.md), sections 7.3 and 7.4:

   ```ts
   mainOutline(containers: readonly GoalContainer[], goals: readonly Goal[]): readonly Placement[]
   personOutline(personId: number, goals: readonly Goal[]): readonly Placement[]
   containerOutline(container: GoalContainerDetail, goals: readonly Goal[]): readonly Placement[]
   goalOutline(goal: GoalDetail): readonly Placement[]
   ```

   - Each fills seventeen of the eighteen cells or fewer, whatever it is given.
   - Each includes one piece of example content, a `basics` tile named by id string with its settings filled in (`basics.progress` linked to a published number's id, `basics.note` with words, `basics.countdown` with the goal's end date).
   - `goalOutline` branches on the goal's shape and on whether it repeats, never on a type key. It places a one-goal widget only for a shape that widget draws (P4.6's table). The branch for a goal with a source, and `goals.feed`, are P7.9's.
   - The kept placements are separate values, `personKeeps`, `containerKeeps`, `goalKeeps(goal)`.
2. **Suggestions**: `mainSuggests`, `personSuggests`, `containerSuggests`, `goalSuggests`, pure, each the table in [05](../architecture/05-widgets-and-boards.md), section 7.3, with settings filled in. The engine removes what is already on the board; these functions do not.
3. **The pages** pass `defaults`, `keeps`, `suggests` and `grid` to `BoardPage`. Nothing else changes in the shells.
4. **The opened goal**: `GoalSheetView` passes `defaults={goalOutline(goal)}`, `keeps`, `suggests`, and `startsFrom={typeBoard(goal.typeKey)}` with a `rewrite` that puts this goal's series into the tiles bound to the board's subject. The sheet's `actions` hold the engine's Arrange with its `template` option: the label "Use this layout for every <type label> goal" (the label from `useGoalTypes()`, the server's words) and a `strip` that removes tiles naming this one goal by setting (a `basics` tile linked to `goals.goal.<seriesId>` or filled with its date). "Back to the starting layout" is the engine's. When `goals.type.<typeKey>` would be longer than the board key allows (64 characters), the template option is not passed ([05](../architecture/05-widgets-and-boards.md), section 13, point 3).
5. **First run.** With no container in the answer, `GoalsPage` draws an empty state in place of the board ([05](../architecture/05-widgets-and-boards.md), section 7.3): one quiet line, "No goals yet." There is no action in this phase; "Make your first container" arrives with P5.7. Nothing is seeded and no names are proposed.
6. **A put-away container's page** opens `isFixed` (P1.4): no Arrange and no square, whatever the server says of who may arrange.

Who may arrange each board, and who sees its square, is `layout.canArrange`, the server's answer on `GET /boards/{key}`. This step reads no role and asks for no PIN. Every board of this step has a key that is not `me.<id>`, so the server says yes to a parent and no to everyone else; the tests below say who is reading by what the board stub answers.
7. **Board keys and writes.** A board nobody arranged writes no row: opening any of the four boards sends `GET /boards/{key}` and nothing else. Goals adds no board route and no board table.
8. **A last sweep.** Nothing of the sample module is left (P4.3a's source test still passes), and [05](../architecture/05-widgets-and-boards.md), section 12, matches the files that exist.

**Tests.**

| Test | Proves |
|---|---|
| `goalsBoard.test.ts`: "each outline for the seed is the arrangement the design gives" | `seedScene()` against the tables of 05, as placements. |
| `goalsBoard.test.ts`: "one container and no goal still gives a board" | The example tile becomes a note; no placement names a goal. |
| `goalsBoard.test.ts`: "forty goals never ask for more cells than the grid" | For all four outlines over `fortyGoals()`: the sum of cells is at most seventeen. |
| `goalsBoard.test.ts`: "a goal's outline holds only widgets that draw for its shape" | Over `everyShape()`. |
| `goalsBoard.test.ts`: "no outline branches on a type key" | Two goals of the same shape and different `typeKey` give the same outline. |
| `boards.test.tsx`: "with nothing stored the main board shows its outline on six by three and does not scroll" | `renderModule` at `/goals`, `beside: [basicsModule]`: each outline tile is present by its label. |
| `boards.test.tsx`: "whoever may arrange sees Add a widget and what is suggested first; a kid and the bare wall see no square and no Arrange" | Three readers, each with the `canArrange` the server would answer (true for Alex, false for Fi and the wall); the gallery's first group is "Suggested for this page". |
| `boards.test.tsx`: "a reader the server lists no Goals page for has no Goals in the dock, and its addresses are not pages" | `GET /modules` answers goals on with `pages: []`: no dock entry, `/goals` draws "Page not found"; with `pages` listing only `/goals/:personId?`, the container page's address is not a page. Nothing in the module made that decision. |
| `boards.test.tsx`: "arranging each of the four boards survives a reload" | For each board: arrange, move one tile, assert the `PUT /boards/{key}` body, remount with that body as the stored answer, assert the order. |
| `boards.test.tsx`: "a board nobody arranged writes nothing" | No `PUT` and no `DELETE` on `/boards/{key}` after mounting each board. |
| `boards.test.tsx`: "another module's widget is added by id and survives" | `basics.note` added from the gallery on a container's page, kept after remount. |
| `boards.test.tsx`: "a person's and a container's page keep their list; a goal's board keeps the goal's tile" | No remove control; a stored arrangement lacking the kept tile still draws it first. |
| `boards.test.tsx`: "Use this layout for every habit goal saves the type's board without the tiles that name this goal, and another habit goal then starts from it" | One `PUT /boards/goals.type.habit` with the stripped body; a second goal's sheet draws it with its own series. |
| `boards.test.tsx`: "Back to the starting layout deletes this goal's board" | One `DELETE /boards/goals.goal.<seriesId>`. |
| `boards.test.tsx`: "first run shows one quiet line and no action" | Empty `GET /goal-containers`; no button, as the wall and as a parent. |
| `boards.test.tsx`: "a put-away container's page cannot be arranged" | No Arrange, no square. |
| `boards.test.tsx`: "with Goals off its routes, its sheet and its widgets are gone" | The quiet server's module switch for `goals` off: `/goals` is not a page of the app, a board in another module that names `goals.due` leaves the tile off, and the gallery lists no Goals widget. |

**Done.** Each of the four boards opens on its outline with seeded data and fits its grid. A parent arranges each and the arrangement is kept. Nothing on any board offers a write to a goal. `make catalogue` shows no diff. `make check` is green.

---

### P4.8 Today's starting tiles (shared, alongside): S5

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md), S5, B3; [05](../architecture/05-widgets-and-boards.md), section 7.3 (the Today rows). |
| **Depends on** | P4.3b, P4.4, P4.5 (the widgets it names must exist). |
| **Runs with** | P4.7. |
| **Owns** | `web/src/modules/today/TodayPage.tsx`, `TodayPage.test.tsx`. |
| **May append to** | Nothing. |
| **Must not touch** | Anything under `web/src/modules/goals`; `shared/board`. No import from Goals: ids are strings. |

**Builds.**

1. Two placements appended to Today's `defaults`: `{ id: 'goals.due', widget: 'goals.due', size: '2x1' }` and `{ id: 'goals.summary', widget: 'goals.summary', size: '2x1' }`.
2. A `suggests` list passed to `BoardPage`: `goals.due`, `goals.summary`. A goal tile and a linked `basics.progress` need a goal's id, which Today may not fetch; [05](../architecture/05-widgets-and-boards.md) section 7.3 leaves them to the gallery's Goals group.
3. Today's starting board is checked against its grid: if the two tiles push it past one screen at wall size, report it. The fix is the owner's choice of what Today starts with, not a smaller goal tile.

**Tests.**

| Test | Proves |
|---|---|
| `TodayPage.test.tsx`: "starts with what is still to do and how the goals are going" | `beside: [goalsModule, ...]`, nothing stored: both tiles draw. |
| `TodayPage.test.tsx`: "an arranged wall is not touched" | A stored arrangement without them: neither is drawn; both are in "Suggested for this page" for a parent. |
| `TodayPage.test.tsx`: "with Goals off Today leaves them off" | The module switch off: no goal tile, no gap, no failed request, and no Goals suggestion. |

**Done.** `TodayPage.tsx` imports nothing from Goals. `make check` is green.

---

### P4.9 Exit

| Field | |
|---|---|
| **Inputs** | This document; [README.md](README.md), sections 8 and 9; [06](../architecture/06-people-and-visibility.md), sections 5, 6 and 7. |
| **Depends on** | Every other step of the phase. |
| **Owns** | `web/src/modules/goals/exit.test.tsx` (**new**): the walk of section 6 as one `renderModule` test; the written result in the phase pull request; phase 4's rows in [wall-checks.md](wall-checks.md). |
| **Must not touch** | Any other code. A defect the walk finds goes back to the step that owns the file. The step waits for nobody: what only the wall can judge is written into [wall-checks.md](wall-checks.md) and the phase closes without the owner's pass (round 12). |

Section 6 is the check.

## 5. Shared files in this phase

| File | Owner | Others |
|---|---|---|
| `internal/goals/**`, `internal/wire/goals*.go`, any migration | Nobody in this phase | No step changes a server file (but P4.3a's `Pages`, below), a wire type or a migration. A missing field stops the step and is reported; it is corrected on `goals/phase-03` by phase 3's owners and merged into this branch (P4.0, "If a case cannot be made to compile"). |
| `web/src/modules/goals/api/contract.test.ts` | P4.0 | Nobody else; P4.3a builds the rest of `api/` around it |
| `web/src/shared/ds/progress/*` | P4.1, then P4.3a (removals only), in that order | Nobody else |
| `web/src/shared/ds/index.ts` | P4.1 and P4.2 append; P4.3a removes the goal exports | Append-only otherwise |
| `web/src/shared/ds/people/MoreForParents.tsx`, `web/src/shared/board/MoreForParentsLine.tsx` | P4.2 | Read-only for all others |
| `web/src/shared/board/*` engine files | Nobody in this phase | A need is a new shared step, reported to the orchestrator |
| `web/src/modules/goals/module.ts` | P4.3a creates; P4.3b appends `metrics` | Nobody else |
| `internal/modules/modules.go`, the goals entry's `Pages` only | P4.3a, in the change that rewrites `module.ts`'s routes | Nobody else; no other line of the file |
| `web/src/modules/goals/widgets.ts` | P4.3a creates, empty | P4.3b, P4.4, P4.5, P4.6 append one line per widget; keep both sides on conflict |
| `web/src/modules/goals/widgets/<name>.ts`, the tile, the preview, the test | The step that adds the widget | Nobody else |
| `web/src/modules/goals/api/*` (but `contract.test.ts`) | P4.3a | A tandem step adds a hook only as a new file of its own (`useGoalActivity.ts` is P4.4's, `useGoalHistory.ts` is P4.6's) |
| `web/src/modules/goals/parts/*` | P4.3a | Read-only for the tandem steps |
| `web/src/modules/goals/previews/madeUp.ts`, `testing/scenes.ts` | P4.3a creates | Append-only: a step adds its own named values at the end |
| `web/src/modules/goals/goalsBoard.ts`, `GoalsPage.tsx`, `ContainerPage.tsx`, `GoalSheetView.tsx` | P4.3a, then P4.7 | Nobody else |
| `web/src/test/wireFixtures.ts`, goal builders | P4.3a | Append-only otherwise |
| `web/src/modules/today/*` | P4.8 | Nobody else |
| `web/src/modules/money/MoneyPage.tsx` and its test; one case in `web/src/modules/me/PersonPage.test.tsx` | P4.3a; the Me case again in P4.4 | Nobody else |
| `web/src/modules/design/DesignPage.tsx`, `PlaygroundPage.tsx` | Append-only (specimens, starting tiles by id); P4.3a removes the old goal specimens | |
| `docs/catalogue.json` | Generated: every step that adds or changes a widget, a route, a sheet, a published number or an Admin section runs `make catalogue` | On a rebase conflict take the phase branch's copy and run it again |
| `web/src/lib/wire.ts`, `web/src/lib/routes.ts`, `api/openapi.json` | Generated; no step of this phase changes their source | Never edited by hand; `make types openapi` shows no diff at any step |
| [05](../architecture/05-widgets-and-boards.md), [10-decisions.md](../architecture/10-decisions.md) "Build corrections" | The step that finds the doc wrong | One line per correction |
| `web/src/app/modules.ts`, any migration, `migrations.lock` | Not touched in this phase | |

## 6. Exit check (P4.9)

**What the reviewer runs**, on the merged phase branch in a worktree of its own:

```
export PATH=<node 26 bin>:$PATH               # corepack needs it; see README.md of the repo
export DEV_DB=homedashboard_p4 LISTEN_ADDR=127.0.0.1:8094 VITE_PORT=5184
make tools ui-install
make db-up db-create migrate seed             # this worktree's own database, never the main checkout's
make catalogue && git diff --exit-code docs/catalogue.json
make types openapi && git diff --exit-code    # nothing generated is stale
make check
make dev
```

Never `make db-down` or `make db-reset`, and never point `DEV_DB` at the main checkout's database ([README.md](README.md), section 6.2).

**The walk.** `exit.test.tsx`, one `renderModule` test over the seeded scene of `testing/scenes.ts`, at one clock, as three readers in turn through `asReader`: the bare wall; Fi, here by his face; Alex, by PIN. (Alex, Jo, Fi and Wren are this doc set's names for the seed family's two parents and two kids.) Each row below is asserted as far as a rendered screen can show it. What a row asks that only eyes or a finger at the wall can judge ("read from across the room", "no scrollbar", "scrolls without moving the board") is not asserted and not waited for: P4.9 writes it as a row of [wall-checks.md](wall-checks.md), with what to do and what to look for, and the owner tries it whenever they choose. No browser test is added (`CLAUDE.md`, "Browser tests"), and no agent stands in for the wall with a browser.

| Look at | As | Expect |
|---|---|---|
| `/goals` | Wall | The outline of [05](../architecture/05-widgets-and-boards.md), section 7.3, on six by three, no scrollbar. Every tile's title and status read from across the room. No "Add a widget" square. |
| `/goals` | Wall | "More for parents · PIN" on the summary tile, because the seed holds one goal for the parents alone. No count, no name, no blur. |
| `/goals` | Fi | The same board; anything shown to Fi alone is now there; still no square. The hint still shows. |
| `/goals` | Alex | The parents' goal is listed. No hint anywhere. The board's answer says Alex may arrange it, so the square is in the first free cell and opens the gallery with "Suggested for this page" first. |
| `/goals/<Fi's id>` from "Pages" | Wall, then Fi | Fi's list tile and his first goals. The list cannot be taken off (as Alex, arranging). |
| `/goals/in/<id>` for "2027", then a container inside it | Each | The trail and the way back walk up the tree. The list holds every goal at any depth and scrolls inside its tile without moving the board. |
| A goal of each shape, opened from a tile | Each | The sheet is a board; the goal's own tile is kept; the one-goal tiles suit the shape; the history line and the record read sensibly for eight seeded weeks with one missed. |
| The open-ended habit | Any | A flame and a streak; no on-track word. |
| The goal with catch-up on | Any | The caught-up mark is told apart from a hit; the pace tile says what catches up. |
| The eye, tapped | Alex | Every figure on every tile of every board is a mark. Drawings keep their shape. Chips, flames and record marks still show. Tapped again, the figures are back. |
| Today | Wall | The two goal tiles, on a wall nobody has arranged. |
| Every board, every tile | Each | Nothing offers a write to a goal: no log control, no add, no edit, no tick. Arranging (Alex only) is the one change possible. |
| A tile for another module added on a goal's board | Alex | It is added by id, kept after a reload, and removable. |
| Goals switched off in Admin | Alex | The dock entry, the routes, the sheet and every Goals tile are gone; Today and Me still draw. Switched on again, everything is back where it was. |

**What is written down**: in the pull request, for each row what the test showed and as whom, and which part of the row went to [wall-checks.md](wall-checks.md). When the owner has tried the wall, a size it rejects is corrected in a follow-up step on whichever phase is open then: in [05](../architecture/05-widgets-and-boards.md) and in that widget's `sizes` (first size raised, never a signal dropped by default), with a line in "Build corrections". Anything larger is a new step or a line in [phase-09-later.md](phase-09-later.md).

**Phase review** then follows [README.md](README.md), section 8: `git diff --stat goals/phase-03...goals/phase-04`, less what the merge of `goals/phase-01` brought, shows no file outside the union of the steps' lists; no migration and no wire or generated file but `docs/catalogue.json`; of the server, only the goals entry's `Pages` in `internal/modules/modules.go`. The pull request into `goals/phase-03` is opened and phase 5 is cut from this branch; the owner merges when they choose, and looks at the wall when they choose.

## 7. Risks, and what is not verified

### 7.1 What this phase reads that phase 3's contract must carry (G1 to G8), and one thing left to phase 7 (G9)

Eight facts a tile must draw were decided while this phase was planned. They are in [07](../architecture/07-backend-and-api.md) sections 5.1, 10.1 and 10.3 and are built by phase 3 (the wire fields in P3.3, the roll-up in P3.4, the routes in the step named, each with one server test); P4.0 proves they arrived. Phase 4 builds none of them. If phase 3 ships a different name for the same fact, 07 and the generated types win and P4.0 corrects this table.

Rules that hold for every row: the fact is worked out and worded on the server (`internal/goals/present.go`, `rollup.go`); it is answered per reader through `kit.Sees`, so nothing about a thing the reader may not see is in it; a new read is `auth.CapWall`, built with `kit.Op`, ends in `kit.Fail`, and is added to `TestAGoalIsSeenByWhoItIsFor`, `TestNoAmountInALogOrAnEvent` and the switched-off test of [phase-03-schema-and-read-api.md](phase-03-schema-and-read-api.md), P3.7.

| # | Needed by | Decision | On the wire | Built in | Server test (one line) |
|---|---|---|---|---|---|
| G1 | `StatusChip`, every tile | The server sends a track's tone beside its label. The tone depends on which scoring rule the goal follows (`push` and `behind` share attention for a goal that stands alone; [03](../architecture/03-scoring.md), sections 15.1 and 15.2), which the web must not work out. | `GoalTrack.tone`, `enum: quiet,calm,good,attention,alert`. `quiet` when there is no chip (`health` `none`). | P3.3, `present.go` | `TestToneFollowsTheRule`: every row of 03's tables 15.1 and 15.2 gives its tone; `behind` is `alert` for a goal that adds up and `attention` for one that stands alone. |
| G2 | `goals.activity` on the main board, on Today and on a person's board | One more read: recent entries across every goal the reader may see. | `list-all-goal-entries`, GET `/goal-entries?from=&to=&personId=`, wall, answers `GoalEntryList`. It embeds `kit.DayRange` (so a range over a year and a month is a 422), is newest first, includes voided entries marked as such (as the other entry lists do), and each entry carries `goalId` and `goalTitle`. `personId` narrows to entries for that person. `isMoreForParents` is set when an entry in the range was left out. | P3.3, `routes_read.go` | `TestEntriesAcrossEveryGoal`: entries of two goals in two containers come back newest first with their goal's id and title; `personId` narrows; a hidden goal's entries are absent and the flag is true for a device and false for a parent. |
| G3 | `goals.container`, `goals.summary` | The server words and tones a roll-up's chip. "To pick up" counts every `push` and every `behind` of a goal that stands alone ([03](../architecture/03-scoring.md), section 15.4), so counts by health cannot produce the text or the tone. | `GoalRollup.label` (the chip's sentence, "4 on track · 2 to pick up · 1 behind"; empty when nothing inside has a status), `GoalRollup.tone` (the enum of G1), and `GoalRollup.parts`: a list of `GoalRollupPart` (`tone`, `count`, `label`) in the chip's order, zero counts left out. `counts` and `worst` stay; no Goals widget reads them. | P3.4, `rollup.go` | `TestARollupIsWordedByTheServer`: a container whose only `behind` goal stands alone reads "to pick up" with tone `attention`; one with a `behind` goal that adds up reads "behind" with tone `alert`; the parts' counts sum to the tracks that have a status; no percent and no amount is in the label. |
| G4 | Every tile, with numbers hidden | The words-only form is sent. Phase 2's `types.Line` already holds it (`Amount`, `InWords`, `Short`), and the server cannot know whether a screen is hiding numbers (the eye is the screen's own; [08](../architecture/08-shared-platform.md), D3), so both forms travel. | A sibling string beside each sentence that holds an amount: `GoalTrack.standingInWords`, `GoalRunning.labelInWords`, `GoalAsk.textInWords`, `GoalPace.textInWords`. A form in words holds no digit of an amount; it may be empty when the type has no words for it. An ask's `short` stays as it is. | P3.3, `present.go` | `TestAHiddenSentenceHoldsNoAmount`: for every built-in type, with a sentinel target and total, each `...InWords` field is free of the sentinel in every formatted form. |
| G5 | `useGoal`, the sheet, every tile that opens a goal | A goal is read by its series, because a tile and the sheet are keyed by series id and a series' newest goal may be closed or archived and so absent from the default list. | `get-goal-series`, GET `/goal-series/{id}`, wall, answers the `GoalDetail` of the newest goal of that series that the reader may see. 404, with the same body as for a missing id, when the reader may see none of it. `get-goal` stays for a goal id. | P3.3, `routes_read.go` and `series.go` | `TestAGoalIsReadByItsSeries`: for the seed's repeat, the series id answers the newer goal with `before` set; an archived newest goal is still answered; a hidden series is a 404 for a device. |
| G6 | `goals.record` at `4x1` | The one-goal reads carry a longer record. | On `get-goal` and `get-goal-series`, a track's `record` holds the newest 53 marks, oldest first (from `score.Within`); on `list-goals` and `get-goal-container` it stays the newest twelve (`Facts.Record`). The mark values are the same four everywhere. | P3.3, `present.go` | `TestOneGoalCarriesAYearOfMarks`: a weekly goal 60 weeks old has twelve marks on the list and 53 on the one-goal reads, and the twelve are the last twelve of the 53. |
| G7 | `goals.history` and its `span` field | The reach of `series` is stated and can be widened on the one-goal read. `period` and `year` stay inside this goal; `all` runs back through "do again" (`repeat`) links to the start of the first goal of the chain, never through a replacement. | `span` query on `get-goal-series`, `enum: period,year,all`. Left out or `period`: the goal's running period, or its whole life so far for a goal by a date (what the list reads also carry). `year`: the 366 days up to today, not before the goal's start. `all`: from the start of the first goal reached through `repeat` links. One point per day up to 400 days, then one per week, so an answer never holds more than 400 points per track. | P3.3, `routes_read.go` and `present.go` | `TestSeriesReachesAsFarAsItsSpan`: a daily goal two years old answers its running period by default, 366 points for `year` and at most 400 for `all`, the first on its start day; a goal made by "do again" answers points from the goal before it for `all`, and none before its own start for `period` and `year`; a replacement is never crossed. |
| G8 | `goals.about` at `2x2` | Struck. No field in phase 3 says who sees a goal, and the `goals.about` tile does not say it. Goals reads no rule (`CLAUDE.md`, "Who sees something"; [07](../architecture/07-backend-and-api.md), section 6.2), and the sentence is only useful where it can be changed from: the goal's settings, which get `GoalDetail.seenBy` for a reader who may manage the goal in [phase-05-logging-create-edit.md](phase-05-logging-create-edit.md), P5.1, and draw it in P5.8. | Nothing. No `seenByLabel`. | Nothing to build | None on the server. `AboutTile.test.tsx` holds the absence. |
| G9 | `goals.all` on Money's board | Not this phase's and not phase 3's. 05, section 4.4, needs a filter by a source's module on `list-goals`; it arrives in phase 7: the filter in P7.6 (`list-goals?module=`), the tile's `module` setting in P7.9; and P8.4 places the tile. Until then Money's board has no Goals tile. | Nothing before P7.6 (`list-goals?module=`). | P7.6 (server), P7.9 (the tile's setting); the tile on Money's board, P8.4 | P7.6's. |

### 7.2 Risks

| Risk | What limits it |
|---|---|
| G1 to G8 are decided in this document, and phase 3 is written by other hands. If [07](../architecture/07-backend-and-api.md) or P3.3 and P3.4 do not carry a row of section 7.1, the web steps would be written against fields that do not exist. | P4.0 is a compiled test that runs before any widget step and stops the phase. The correction is phase 3's, on `main`; this phase never adds a server step. |
| A board inside a sheet (B5) was unverified on main when the plan was written. If P1.5's tests found it unworkable, the opened goal cannot be a `BoardSheet`. | [phase-01-shared-platform.md](phase-01-shared-platform.md), section 7, records what P1.5 tested, read and left for the wall. If a test failed and could not be fixed, stop before P4.3a: the opened goal becomes a page, and 05, section 7.4, and this document's shell table are rewritten first. |
| `1x1` may not carry four signals legibly on the wall. | Sizes are 05's and rest on the assumption that it does; it is a row of [wall-checks.md](wall-checks.md) and nothing waits for it. The rule is to raise a type's smallest size, never to drop a signal by default; the three switches let a parent thin one tile. |
| P4.3a is large: seven hooks, the fixtures, three shells, eight small parts, the R1 removals and the retirement of the sample module. | It is mostly deletion and thin composition, and it is the one step nothing runs beside. Review it in three commits in the order of its "Builds" list (hooks and fixtures; parts and shells; removals). |
| Between P4.3a and P4.4 the phase branch has no `goals.mine`, and Money's board has no Goals tile until P8.4. | The phase branch is not `main`. Me's placement is kept and the tile returns in P4.4. Money's is the owner's call in [05](../architecture/05-widgets-and-boards.md), section 13, point 1. |
| `GoalsAdmin` and `ResetPage` are cut down to read-only between this phase and P5.9 and P6.8, and `/goals/year` is gone before `LookBackPage` (P6.6) exists. | Decided here so that no sample store outlives the widgets; the owner sees it at the phase review. The alternative, keeping `goalsStore.ts` alive for two screens, contradicts principle 9 of [README.md](README.md). |
| Tandem widget steps collide in `widgets.ts`, `madeUp.ts`, `scenes.ts` and `docs/catalogue.json`. | The first three are append-only, one named value or line per step. The last is regenerated. |
| A widget step is tempted to compute (a percent for a row, "behind by", a streak from marks) because the field is not quite there. | The rule in section 4 and the review: any arithmetic on goal values in `web/src/modules/goals` is sent back. The fix is a correction to phase 3's contract, as in P4.0. |
| The words test (`words.test.ts`) can only read the web's own literals and the fixtures' labels; the real labels are the server's. | The server's wording is held by phase 2 and phase 3 tests ([03](../architecture/03-scoring.md), section 16). The web test holds the module's labels, empty states and previews. |
| Today's starting board may no longer fit one screen with two more `2x1` tiles. | P4.8 reports it; the wall pass in section 6 looks at it. |
| `MarkRow` tells states apart partly by color on main. | P4.1 must give `caughtUp`, `skipped` and `leftOut` each a shape or a mark of their own, and the theme legibility test must still pass. Whether five marks at six to a tile read apart from across the room is a row of [wall-checks.md](wall-checks.md). |
| Every Goals board is the family's to the platform's `canArrange`, a person's Goals page (`goals.person.<id>`) included. | Built on main's rule: a parent arranges them. A person arranging their own Goals page would be a platform change ([05](../architecture/05-widgets-and-boards.md), section 13, point 12). |
| P4.3a edits one server file, `internal/modules/modules.go`, which [README.md](README.md) section 5.3 gives one owner per phase. | It touches only the goals entry's `Pages`, as that section allows; no other step of this phase edits the file. |

### 7.3 Where this document departs from the planner's brief

| Brief | Here | Why |
|---|---|---|
| One step P4.3 holds the hooks, the fixtures, the R1 half, `goals.goal` and the published numbers. | P4.3a (foundation) then P4.3b (the goal tile and the numbers), with P4.3b in tandem with P4.4 to P4.6. | The list, summary and one-goal widgets need the hooks, the scenes and the small parts, not the goal tile. Splitting gives four tandem steps instead of three after a shorter wait. |
| P4.7 creates the pages and the sheet and deletes the sample module. | P4.3a creates the shells and deletes the sample module; P4.7 fills in outlines, suggestions, layouts and the first run. | Removing the goal parts from `shared/ds` (R1) breaks every sample screen that imports them, and the gate must be green when P4.3a merges. The widget steps also need a person's, a container's and a goal's board to be tested on. |
| `YearPage`, `YearAdmin` and `yearStore` stay until phase 6 unless 05 says otherwise. | Deleted in P4.3a. | 05, section 2, and 07, section 15, both remove them, and they import the sample store. |
| P4.4 builds `goals.all` and `goals.mine`; the brief does not say what happens to `goals.money`. | `goals.money` is deleted; Money's board gets no Goals tile until P8.4. | 05, section 4.4, retires it; its replacement needs a server filter phase 3 does not have (G9). |
| The phase is web only. | Web only. P4.0 is a web test that proves the eight read-contract additions of section 7.1 are in the generated types. | A missing field is a server correction, never a web workaround; it belongs to phase 3's contract step, which owns the wire types ([README.md](README.md), section 5.3), so this phase has no server step. |
| Widgets are declared in `widgets.ts`. | One file per widget under `widgets/`, and `widgets.ts` is the list. | [README.md](README.md), section 5.2: tandem steps need their own source files. 05 section 4 says the same. |
| P4.6 lists six one-goal widgets. | The same six; `goals.feed`, the seventh in 05, is P7.9's. | No goal has a source before phase 7. |
| P4.8 suggests a goal tile and a linked `basics.progress` on Today. | Only `goals.due` and `goals.summary` are suggested. | Both others need a goal's id, and Today may not fetch Goals data or import the module. |

### 7.4 Not verified

- [phase-01-shared-platform.md](phase-01-shared-platform.md) and [phase-03-schema-and-read-api.md](phase-03-schema-and-read-api.md) did not exist when this was written. Prop names of phase 1's parts are those sketched in [08](../architecture/08-shared-platform.md); route and wire names are those of [07](../architecture/07-backend-and-api.md). A step reads the code first and corrects this document where a name differs.
- How `renderModule` says a kid is here by a face tap. Main's `who` is `parent`, `wall` or `nobody`; P1.14 is expected to add the rest.
- How a test turns one module off on the quiet server. `renderModule` answers "every module on" by default; the stub for the platform's module switches is assumed to be overridable through `api`.
- That a board leaves off a placement whose widget id is not registered at all (as opposed to one whose choice has gone, which `Board.tsx` does on main). P4.3a relies on it for Me's `goals.mine` placement and must check it first; if it does not hold, P4.3a keeps a minimal `goals.mine` instead of deleting it.
- That the catalog (`web/src/shared/board/catalogue.ts`) lists a widget's `subject` after phase 1. For published numbers it says `hasMetrics` (main) and names none.
- The exact query-key helper: `keysFor('goals').sub('metrics')` is written after Money's `moneyKeys.sub('metrics')` (`web/src/modules/money/metrics.ts`, `useBudget.ts`).
- Whether `basics` and Money still import goal-named helpers from `shared/ds` after P1.6 (P4.3a, item 7).
- [07](../architecture/07-backend-and-api.md), sections 5.1 and 10.1, and [phase-03-schema-and-read-api.md](phase-03-schema-and-read-api.md), P3.3 and P3.4, carry G1 to G7 under the names of section 7.1; P4.0 is the compiled check.
- The exact shape of `GoalHealthCounts`, `GoalRecord`, `GoalPace`, `GoalRunning`, `GoalStreak`, `GoalAsk` and `GoalPoint`: 07 names them and defers their fields to 03 and to phase 3.
- Widget display names ("Still to do", "Lately", "How it is going", "Coming up", "Its record" and the rest) are proposals of this document; 05 gives ids and purposes, not names. The first step to add each writes its name into 05.
