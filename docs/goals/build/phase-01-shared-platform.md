# Phase 1. Shared platform: boards, parts, people

> **Historical, frozen 26 Dec 2026.** Kept as written and no longer updated. Goals was built in slices on main instead of these phases. The code and [10-decisions.md](../architecture/10-decisions.md) section 9 are the truth.

Status: a plan. Nothing here is built. Every file cited without a mark was opened on the working tree at `2a4d11b`; everything marked **new** does not exist yet.

Main moved from `27fb4b5` to `2a4d11b` after this plan was first written, and built part of it. What main now has is said where it matters: who arranges a board is the server's answer (`canArrange`), a parent says they are at the wall with the key at the top (`ParentButton`), a module's pages are things the server lists, and a module's published numbers are fetched from its server (`MetricSource`). P1.6 shrank to what is left of it; P1.3, P1.4, P1.7, P1.14 and P1.16 changed.

The design of every part is in [../architecture/08-shared-platform.md](../architecture/08-shared-platform.md). This document is about the work: which step builds which part, in which files, in what order, and how it is proved. Step fields follow [README.md](README.md) section 7; shared files follow its section 5.

## 1. Goal

Build every platform-agnostic part that later phases need on the web and in the session layer, before any of that later work starts, so it can rely on them.

**The rule of the phase: no step adds a goal word to any file.** No identifier, prop, route, test name or specimen says goal, container, track or entry. Specimens and tests use a made-up thing, `design.thing`, and the made-up family: Alex and Jo (parents, with PINs), Fi and Wren (kids, no PINs). The one place this phase edits a file of the draft Goals module is a deletion (P1.6).

When the phase ends, main has:

| Part ([08](../architecture/08-shared-platform.md)) | What exists | Step |
|---|---|---|
| B8 | `useModuleSettings`, `useSaveModuleSettings`, `useAskParent` exported from `@/shared/board` | P1.1 |
| B1 | A board may have a subject `{ kind, id }`; a widget may declare the kind of thing it is for | P1.1 |
| B2 | A board may keep tiles a parent cannot remove | P1.2 |
| B4 | A board may start from another board's stored arrangement; "Use this layout for every ..." and "Back to the starting layout" | P1.3 |
| B3 | A board may be given suggestions; whoever may arrange the board sees an "Add a widget" square without pressing Arrange; a page may say its board is fixed | P1.4 |
| B5 | `BoardSheet`: a sheet whose body is a board | P1.5 |
| B6 (what main left), R1 (`Metric` half) | `Metric` names no goal type. Main already fetches a module's numbers from its server | P1.6 |
| B7 (web) | A widget may need another module on | P1.7 |
| D1 | `ScrollList` | P1.8 |
| D2 | `CountStrip` | P1.9 |
| D3 | `Figure`, the hide-numbers eye | P1.10 |
| ([04](../architecture/04-plugin-seam.md), section 11) | A many-choice field for `Form` | P1.11 |
| P1, P5 (server) | `POST /api/v1/session/face` | P1.12 |
| P2 | `kit.DoneBy` | P1.13 |
| P3, P5 (web) | The shell knows who is here: faces that are not links, Pages, My page, Done, acting for a kid, `useHere`, `useAskWho` | P1.14 |
| P4 | `useIdle`, `stay="long"`, the idle seconds in Admin | P1.15 |
| Exit | Every part together on `/design/widgets`, proved in tests; what only a person at the wall can judge is listed in [wall-checks.md](wall-checks.md) | P1.16 |

No migration is added. Only P1.12 adds a route or changes a wire type.

Not in this phase: S1 and S2 (phase 2), D4, D5, R1's server and design-system halves, S3, S5, B7's server half (built alongside their first users; see [README.md](README.md) section 10).

## 2. Depends on

| On | What |
|---|---|
| Phases | Nothing. Runs in tandem with phase 2; the two share no file. |
| [../architecture/08-shared-platform.md](../architecture/08-shared-platform.md) | Authoritative for every part: sections 3 (parts), 5 (what the wall is asked), 7 (repo docs to amend), 8 (rules). |
| [../architecture/06-people-and-visibility.md](../architecture/06-people-and-visibility.md) | How Goals uses P1 to P5: sections 2 (who is here, the face session, acting for a kid, the dock, "Who is it?", a PIN off the wall, how being here ends, kid lock), 3 (what `kit.DoneBy` answers) and 5 (the eye). An Input of P1.10 and of P1.12 to P1.15. |
| [../architecture/05-widgets-and-boards.md](../architecture/05-widgets-and-boards.md) | How Goals uses the board parts. An Input of the boards lane and of P1.16, which corrects it where the wall changes an assumption. |
| [../architecture/04-plugin-seam.md](../architecture/04-plugin-seam.md), section 11 | The many-choice field (P1.11) and what a template's board needs from B4. |
| [README.md](README.md) | Sections 5 (shared files), 6 (rules for an agent), 7 (step fields), 8 (review), 9 (wall findings). |
| [wall-checks.md](wall-checks.md) | What only a person at the wall can judge. Steps add to it; nothing waits on it. |
| Repo docs | `docs/modules.md`, `docs/widgets.md`, `docs/visibility.md`, `docs/api.md`, `docs/testing.md`, `web/src/shared/ds/README.md`. |

Phase branch: `goals/phase-01`, cut from `main`; its pull request targets `main`. Step branches and worktrees as in [README.md](README.md) section 6.2.

## 3. Lanes

```
                  merge order ->

boards    P1.1 ----> P1.2 ----> P1.3 ----> P1.4 ----> P1.5 ---------------+
          subject    keeps      startsFrom suggests   BoardSheet          |
          exports                          + square                       |
            |                                                             |
numbers     +------> P1.7 needs ------------------------------------------+
          P1.6 a number names no goal type -------------------------------+
                                                                          |
parts     P1.8  ScrollList  ----------------------------------------------+
          P1.10 Figure + eye ----+--> P1.9 CountStrip --------------------+
          P1.11 many-choice field|----------------------------------------+
                                 |                                        v
people    P1.12 face session ----+                                      P1.16
          P1.13 kit.DoneBy       +--> P1.14 the shell --> P1.15 idle --> exit
```

| Lane | Steps | Why this order |
|---|---|---|
| boards | P1.1, P1.2, P1.3, P1.4, P1.5 one after another | All change `boardStore.ts`, `Board.tsx`, `BoardPage.tsx`, `ArrangeButton.tsx` or `TilePicker.tsx` |
| numbers | P1.6 from the start; P1.7 when P1.1 has merged | P1.6 changes `metric.ts`, the `follow` field and the two modules that draw or publish a number, and shares no file with the boards lane. P1.1 and P1.7 both change `widget.ts` and `catalogue.ts` |
| parts | P1.8, P1.10, P1.11 in tandem, from the start; P1.9 after P1.10 | Each is new files plus append-only lists. `CountStrip` draws its digits through P1.10's `Figure` |
| people | P1.12 and P1.13 in tandem from the start; P1.14 after P1.12, P1.13 **and P1.10**; P1.15 after P1.14 | P1.14 calls the route of P1.12; P1.10 and P1.14 both edit `Screen.tsx`; P1.14 and P1.15 both edit `Page.tsx` |
| exit | P1.16 after every other step | It merges the lanes |

At most seven agents work at once: one in boards, one in numbers, three in parts, two in people (P1.12, P1.13) at the start.

## 4. The steps

Rules every step of this phase follows, beyond [README.md](README.md) section 6. They are `CLAUDE.md`'s, named here where a step is likely to trip:

- **Layering is lint-enforced**: `lib` < `shared/ds` < `shared/board` < `modules` < `app`. A design-system part never imports from `shared/board`; when the shell must tell a design-system part something, the context lives in `shared/ds` and the shell provides it (`TileFrameContext` is the pattern).
- **Bases, not Mantine**: `Button`, `IconButton`, `Badge`, `Text`, `Title`, `Dialog`, `Form`, `Panel` come from `@/shared/ds`, inside the design system too. Layout stays Mantine. An icon is `<Icon of={...} />` or the `icon` of an `IconButton`. A part takes `tone` or `kind`, never a color.
- **The React Compiler is on**: no `useMemo` or `useCallback` for speed.
- **Data**: `useQuery` only inside a named hook in a `.ts` file; HTTP only through `api()`. The session hooks in `shared/board/useSession.ts` use `useMutation` directly because `start-pin-session` is `kit.Quiet`; a new session hook follows that file, and nothing else in this phase calls `invalidateQueries`.
- **No clock in a part**: a component takes now from `useNow()`. Timers (`setTimeout`) are allowed in `shared/board`; a test that advances them uses fake timers and says so in a comment.
- **Tests** mount with `renderUi`, `renderModule` or `renderAdmin` over `stubApi`, answer with `wireFixtures` builders, and assert roles, labels and text.
- **Go**: every test starts with `t.Parallel()`; every exported identifier has a doc comment; errors wrap with `%w` and a `pkg: what failed` prefix; a handler ends in `kit.Fail(ctx, log, err)`.
- **Who may arrange is the server's answer.** `GET /boards/{key}` says `canArrange` and `useBoardLayout` hands it on as `layout.canArrange` (`boardStore.ts`): a parent any board, a person their own page (`me.<id>`) unless a parent has locked it. No part of this phase decides it again from the session, and no part asks for a PIN before arranging; a parent at the wall has already tapped the key at the top (`ParentButton.tsx`). A test says who may arrange by what its `GET /boards/{key}` stub answers.
- **No step adds a route to a module's manifest.** One that did would owe a `Page` beside it in `internal/modules/modules.go` (`TestThePagesMatchTheFrontend`), and nobody in this phase edits that file.
- **A shared part is not done until** it has a specimen on `/design` (`web/src/modules/design/DesignPage.tsx`) or is exercised on `/design/widgets`, and the repo doc that describes the scheme it changes is amended in the same change.

---

### P1.1 shared: exports and the board subject (B8, B1)

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) B1, B8; `docs/modules.md` section 7; `docs/widgets.md` |
| **Depends on** | Nothing |
| **Runs with** | P1.6, P1.8 to P1.13 |
| **Owns** | `web/src/shared/board/frame.ts`, `widget.ts`, `catalogue.ts`, `TilePreview.tsx`, `TileEditor.tsx`; the `subject` prop on `Board.tsx`, `BoardPage.tsx`, `ArrangeButton.tsx`, `TilePicker.tsx`; `Board.test.tsx` |
| **May append to** | `web/src/shared/board/index.ts`; `docs/catalogue.json` (generated); `docs/modules.md`, `docs/widgets.md` |
| **Must not touch** | `boardStore.ts` (P1.2); `metric.ts` (P1.6); `registry.ts` (P1.7); `module.ts`; any file under `web/src/modules/` |

**Builds**

1. In `index.ts`, export `useModuleSettings` and `useSaveModuleSettings` from `./useModuleSettings`, `useAskParent` from `./useAskParent`, and the type `BoardSubject`.
2. In `frame.ts`:

   ```ts
   /** The one thing a board is for. kind is 'person' or '<module>.<noun>'. */
   export interface BoardSubject { kind: string; id: string }
   // Frame gains: subject?: BoardSubject
   ```
   `Frame.personId` stays. It is set whenever the subject's kind is `'person'` (`Number(subject.id)`), so `useFrame()?.personId` in `web/src/modules/me/MineTiles.tsx` reads as before.
3. `Board`, `BoardPage`, `ArrangeButton`, `TilePicker`, `TileEditor` and `TilePreview` take `subject?: BoardSubject`. `Board`, `BoardPage` and `ArrangeButton` keep `personId?: number` as a shorthand: the subject in force is `subject ?? (personId === undefined ? undefined : { kind: 'person', id: String(personId) })`. `TilePicker` and `TilePreview` drop their `personId` prop for `subject`; `TileEditor` passes `frame.subject`.
4. In `widget.ts`, the spec gains `subject?: string`: the kind of thing the widget shows. `Widget` gains `subject?: string`. `isPersonal: true` means `subject: 'person'`, and `Widget.isPersonal` stays true exactly when the folded subject is `'person'`. `defineWidget` throws when a spec gives `isPersonal` and a `subject` other than `'person'`.
5. `ArrangeButton`'s `isOffered` (which on main also holds a widget that is `isParentsOnly` to a board that says `isParentsBoard`) offers a widget that declares a subject only when the board's subject has that kind. A widget with no declared subject is offered everywhere, as on main, and may read `useFrame()?.subject` to narrow what it shows.
6. `catalogueOf` adds `subject?: string` to a widget's entry. `isPersonal` stays in the entry.
7. Amend `docs/modules.md` section 7: a board for one thing, its key (`<module>.<kind>.<id>`, which must match the server's `^[a-z0-9][a-z0-9._-]{0,63}$`), scope coming from the board and never from a tile setting, and `store.BoardDelete` when the thing is deleted. Amend `docs/widgets.md`: a widget for one kind of thing.
8. Run `make catalogue`.

Edge cases: a widget with a declared subject placed by `defaults` on a board with no subject is drawn with `frame.subject` undefined, and its own code decides what that means. Notice counts on a person's board (`Slot` in `Board.tsx`) keep reading `frame.personId`.

**Tests** (in `Board.test.tsx`, registering a made-up module with a widget whose `subject` is `'design.thing'`)

| Test | Proves |
|---|---|
| `hands the board's subject to every tile` | A widget on a board with `subject={{ kind: 'design.thing', id: '7' }}` reads it from `useFrame()` |
| `hands the subject to the gallery's and the editor's pictures` | The same widget drawn in `TilePicker` and in `TileEditor` reads the same subject |
| `draws one person's board as before` | A board given only `personId={3}` gives its tiles `personId` 3 and subject `{ kind: 'person', id: '3' }` |
| `offers a personal widget only on a person's board` | An `isPersonal` widget is in the gallery with a person subject and absent with none or with another kind |
| `offers a widget for one kind of thing only on a board for one` | The `'design.thing'` widget is in the gallery only when the subject has that kind |
| `refuses a widget that is personal and for another kind` | `defineWidget` throws |
| `src/app/catalogue.test.ts` (existing) | `docs/catalogue.json` is fresh and shows the kind for a widget that has one |

**Done**

- The three hooks and `BoardSubject` are importable from `@/shared/board`.
- Every existing test in `shared/board`, `modules/me` and `modules/design` passes without edits to its assertions.
- The two repo docs are amended and `docs/catalogue.json` is fresh.
- `make check` is green.

---

### P1.2 shared: a tile a board keeps (B2)

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) B2 |
| **Depends on** | P1.1 |
| **Runs with** | The numbers lane, the parts lane, the people lane |
| **Owns** | `web/src/shared/board/boardStore.ts`, `ArrangeControls.tsx`; the `keeps` prop on `BoardPage.tsx`; the kept branch of `frameOf` in `Board.tsx`; `Board.test.tsx` |
| **May append to** | `docs/modules.md` |
| **Must not touch** | The `follows` path in `boardStore.ts` (`following`); `ArrangeButton.tsx`, `TilePicker.tsx` |

**Builds**

1. `keeps?: readonly Placement[]` on `LayoutOptions` and on `BoardPage`.
2. In `useBoardLayout`, after the arrangement in force is chosen and when `follows` is not given: every placement of `keeps` whose id is missing from the items is put first, in the order `keeps` lists them. A kept placement that is present keeps its stored place, size and settings. Nothing is written to the server by this; the first change someone who may arrange makes saves the whole list, kept tiles included.
3. `BoardLayout` gains `isKept: (id: string) => boolean`. `remove(id)` does nothing for a kept id.
4. `Board.frameOf` leaves `onRemove` out for a kept tile. `ArrangeControls.tsx` already draws the remove control only when `frame.onRemove` is set; confirm it and change nothing more there unless the confirmation fails.
5. When `follows` is given, `keeps` is ignored and the board behaves exactly as on main.
6. `docs/modules.md` section 7 gains one paragraph: a kept tile.

**Tests** (in `Board.test.tsx`)

| Test | Proves |
|---|---|
| `draws a kept tile on a board nobody has arranged` | With `defaults` that lack it, the kept tile is first |
| `puts a kept tile first on a stored arrangement that lacks it` | `GET /boards/{key}` answers an arranged board without it; it is drawn first and no `PUT` is sent |
| `still draws the kept tile when every other tile is removed` | Someone arranging removes all the others; one tile is left |
| `stores a kept tile's place and shape` | Moving and resizing it sends `PUT /boards/{key}` with its new place and size, and a remount over that answer draws it there |
| `offers no way to remove a kept tile` | While arranging, its controls have no remove button; the others do |
| `keeps exactly the tiles a following board is told to show` (existing) | Passes unchanged with `keeps` also given |

**Done**

- The six tests pass.
- `docs/modules.md` is amended.
- `make check` is green.

---

### P1.3 shared: a board that starts from another board (B4)

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) B4; [04](../architecture/04-plugin-seam.md) on a template's starting board; `internal/httpapi/routes_boards.go` (read only) |
| **Depends on** | P1.2 |
| **Runs with** | The numbers lane, the parts lane, the people lane |
| **Owns** | `boardStore.ts`, `useSavedBoard.ts`; the `template` prop and its two actions in `ArrangeButton.tsx`; `startsFrom`, `rewrite` and `template` on `BoardPage.tsx`; `Board.test.tsx` |
| **May append to** | `docs/modules.md` |
| **Must not touch** | `internal/httpapi/routes_boards.go`, `internal/store/boards.go` (the server needs nothing); `TilePicker.tsx` |

**Builds**

1. On `LayoutOptions` and `BoardPage`:

   ```ts
   startsFrom?: string;                                               // the template board's key
   rewrite?: (template: readonly Placement[]) => readonly Placement[]; // puts this board's own thing into the template's tiles
   ```
2. `useSavedBoard(key, { isWanted })` takes a second argument so the template's read can be switched off when `startsFrom` is absent (a hook cannot be called conditionally). The template is read through the same query key scheme, `qk.dashboard.detail(startsFrom)`.
3. Read order in `useBoardLayout`: what this screen holds for the board; then this board's stored arrangement when `isArranged`; then the template board's stored arrangement when `isArranged`, with `rewrite` applied and the template's grid; then `defaults` and the starting grid. `keeps` (P1.2) is applied on top of whichever was chosen.
4. A board that starts from a template stops following it at the first change made on it: that change saves the whole list under the board's own key.
5. `BoardLayout` gains `saveAs: (key: string, items: readonly Placement[]) => void` (one `PUT /boards/{key}` to another key, with this board's grid), `reset: () => void` (drops what this screen holds and sends `DELETE /boards/{key}` for this board) and `canArrangeTemplate: boolean` (the template board's own `canArrange`, as its `GET /boards/{key}` answered; false with no `startsFrom` and until the server has said). Both are `useChange` hooks in `useSavedBoard.ts`; `put-board` and `delete-board` already tell `board.updated` on `dashboard`, so every board that starts from the template reads it again with no code here.
6. `ArrangeButton` takes `template?: { key: string; label: string; strip: (items: readonly Placement[]) => readonly Placement[] }`. While arranging it adds two actions: **"Use this layout for every {label}"**, which calls `layout.saveAs(template.key, template.strip(layout.items))`, and **"Back to the starting layout"**, which calls `layout.reset()`. Arranging is itself only there for someone the server says may arrange this board (`layout.canArrange`), so the second action needs nothing more. The first writes another board, so it is drawn only when `layout.canArrangeTemplate` is true: the server (`canArrange` in `internal/httpapi/routes_boards.go`) lets a parent arrange any board and would refuse a kid arranging their own page who tried to save a template. `BoardPage` builds `template` from its own `startsFrom` plus `template?: { label, strip }`.
7. `docs/modules.md` section 7 gains: a board that starts from another, and that a template is an ordinary board under an ordinary key.

Edge cases: a template whose tiles name a widget from a module that is off draws without them, as any board does. `strip` must return placements that carry no id of this board's own thing; the engine does not check it. Saving a template from a board on a grid saves the grid with it.

**Tests** (in `Board.test.tsx`, with `stubApi` answering two board keys)

| Test | Proves |
|---|---|
| `starts from the template when it has no arrangement of its own` | The template's tiles are drawn, passed through `rewrite` |
| `keeps its own arrangement over the template` | A board with `isArranged` ignores the template |
| `falls back to its defaults when no template is stored` | The template key answers 404; `defaults` are drawn |
| `saves this layout as the template, stripped` | The action sends exactly one `PUT /boards/{key}` to the template key, without the stripped tiles |
| `offers saving the template only to someone who may arrange it` | The template key answers `canArrange: false` while this board answers true: "Back to the starting layout" is there and "Use this layout for every ..." is not |
| `goes back to the starting layout` | The action sends `DELETE /boards/{key}` for this board and the template is drawn again |
| `stops following the template once arranged` | After one move, a changed template answer does not change the board |
| `draws a kept tile on a template that lacks it` | P1.2 and P1.3 compose |

**Done**

- The eight tests pass; a board given no `startsFrom` makes no request for a template.
- `docs/modules.md` is amended.
- `make check` is green.

---

### P1.4 shared: suggestions and the "Add a widget" square (B3)

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) B3; round 11 answer Q2 as recorded in [../architecture/10-decisions.md](../architecture/10-decisions.md); `docs/visibility.md` "Whose board it is" |
| **Depends on** | P1.3 |
| **Runs with** | The numbers lane, the parts lane, the people lane |
| **Owns** | `Board.tsx`, `TilePicker.tsx`; the `suggests` and `isFixed` props on `BoardPage.tsx` and the `suggests` prop on `ArrangeButton.tsx`; **new** `web/src/shared/board/AddSquare.tsx`, `AddSquare.module.css`; `Board.test.tsx` |
| **May append to** | `docs/modules.md`, `docs/widgets.md` |
| **Must not touch** | `boardStore.ts`; `useScreenLock.ts`, `LockHost.tsx`; any page under `web/src/modules/` (Today's suggestions are S5, in phase 4) |

**Builds**

1. `suggests?: readonly Placement[]` on `Board`, `BoardPage` and `ArrangeButton`; `isFixed?: boolean` on `Board` and `BoardPage`. Main had an `isFixed` on `BoardPage` for a kid's page and removed it when a person's page became theirs to arrange; it comes back here with a narrower meaning: the page says this board is not arranged by anybody (a thing that has been put away). A fixed `BoardPage` draws no Arrange button and passes `isFixed` to its `Board`, whatever `layout.canArrange` says.
2. The rule for what a board offers moves out of `ArrangeButton` into one function exported from `TilePicker.tsx` for the folder's own use, so the square and the Arrange button's "Add a tile" offer the same widgets: palette, subject (P1.1), `isParentsOnly` against `isParentsBoard`.
3. `TilePicker` takes `suggests` and draws them as the first group, headed **"Suggested for this page"**. A suggestion is drawn and added with the settings and size it was given. A suggestion is left out when its id is already on the board (`layout.has`), when its widget is not registered (its module is off), or when the board does not offer that widget. The group is absent when nothing is left. It is shown only under "Everything".
4. `AddSquare`: one dashed `1x1` cell, a `button` with a plus (`<Icon of={IconPlus} />`) and the words "Add a widget", whose accessible name is "Add a widget". `Board` draws it after the last tile, inside the grid, and opens its own `TilePicker` from it. Picking a tile calls `layout.add`, which saves as arranging does.
5. The square is drawn only when all of these hold: `layout.canArrange` is true (the server's answer: a parent on any board, a person on their own page unless a parent has locked it; false until the server has said, and true on a screen with no server, which saves nothing); the board is not `isFixed`; `layout.isFollowing` is false; the screen is not kid-locked (`useScreenLock().isLocked` is false); the board has a free cell. On a grid, a free cell means the cells taken by the tiles the board draws (`tileSpan` of each size, across times down) are fewer than `grid.across * grid.down`. With no grid there is always room. Nobody else sees a square, and no gap is left where it would be.
6. The square is never a placement: it is not in `layout.items`, is not saved, cannot be moved, and is not counted by anything.
7. A board given no `suggests` has the square and main's gallery.
8. `docs/modules.md` section 7: suggestions and the square. `docs/widgets.md`: one sentence saying a widget can arrive on a board from a suggestion with settings already filled in, so `parse` must accept them.

**Tests** (in `Board.test.tsx`; sessions from `wireFixtures` `session()`)

| Test | Proves |
|---|---|
| `shows whoever may arrange the square after the last tile, without arranging` | `GET /boards/{key}` answers `canArrange: true`, free cell: a button "Add a widget" follows the last tile; Arrange has not been pressed |
| `opens the gallery from the square and adds what is picked` | Picking sends `PUT /boards/{key}` with the new tile |
| `puts suggestions first, with their settings` | The first group is "Suggested for this page"; the picked tile is saved with the settings given |
| `leaves out a suggestion that is already on the board` | And the group is absent when none is left |
| `shows no square to someone who may not arrange the board` | `GET /boards/{key}` answers `canArrange: false` (the wall with nobody signed in, a kid on a board that is not their page, a kid whose page a parent locked): no square and no gap, whatever the session says |
| `shows no square until the server has said` | The board's answer is held back: no square; it appears when the answer arrives |
| `shows no square on a full grid` | Tiles fill `across * down` |
| `shows no square on a locked screen` | `canArrange: true` and a session with `isLocked: true` |
| `shows no square and no Arrange on a fixed board, and no square on one that follows its data` | `isFixed` with `canArrange: true`, then `follows` |
| `shows the square and the plain gallery with no suggestions` | No "Suggested" heading |

**Done**

- The ten tests pass; `Board.test.tsx`'s existing tests pass.
- The two repo docs are amended.
- `make check` is green.

---

### P1.5 shared: a sheet that holds a board (B5)

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) B5; `web/src/shared/board/sheet.ts`, `Screen.tsx` (`SheetHost`), `web/src/modules/goals/GoalsPage.tsx` (how a page composes `Page`, `Board`, `useBoardLayout` and `ArrangeButton` by hand, and stops arranging when `layout.canArrange` goes false) |
| **Depends on** | P1.4 |
| **Runs with** | The numbers lane, the parts lane, the people lane |
| **Owns** | **new** `web/src/shared/board/BoardSheet.tsx`, `BoardSheet.test.tsx`; `web/src/shared/ds/layout/Sheet.tsx`, `Sheet.module.css` |
| **May append to** | `web/src/shared/board/index.ts`; `web/src/shared/ds/README.md`; `docs/modules.md`; section 7 of this document; [wall-checks.md](wall-checks.md) |
| **Must not touch** | `Board.tsx`, `TilePicker.tsx`, `TileEditor.tsx`, `boardStore.ts`. If the check in item 1 shows one of them must change, report it; the orchestrator adds the change to this step explicitly |

**Builds**

1. **First, the check.** Whether `Board`, `TilePicker` and `TileEditor` work inside `Sheet` is not verified on main. Before writing `BoardSheet`, mount a `Board` inside a `Sheet` in a throwaway test and answer four things, each as far as code can:

   | Question | What to look for | Who can answer |
   |---|---|---|
   | Stacking | `Sheet` is a full-screen Mantine `Modal`; `TilePicker` and `TileEditor` are `Dialog`s. A dialog opened from inside the sheet must be above it and take the pointer | A test: the dialog's controls can be clicked while the sheet is open. How it looks is the wall's |
   | Focus | Focus moves into the dialog, is held there, and returns to the sheet when the dialog closes; closing the dialog with Escape does not also close the sheet | A test |
   | The grid's height | A board on a grid of squares and a board with `rows="fit"` size themselves to the sheet's body, not to the window behind it | The CSS, read; then the wall |
   | Dragging | A tile dragged by its grip tracks the pointer when the sheet's body has scrolled (`useTileDrag.ts`) | The code, read; then the wall |

   Write the four answers into the pull request and into section 7 of this document, each marked "tested", "read in the code" or "for the wall". What is for the wall is added to [wall-checks.md](wall-checks.md) and does not hold the step ([README.md](README.md) section 9). Stop and report only if a test shows a no that cannot be fixed inside `Sheet.tsx`, `Sheet.module.css` or `BoardSheet.tsx`: the fallback (an opened thing as a page instead of a sheet) changes what the family sees and is the owner's call.
2. `Sheet` gains `actions?: ReactNode`, drawn in the header after the title and before the close button.
3. `BoardSheet`, which is to a sheet what `BoardPage` is to a page:

   ```ts
   interface BoardSheetProperties {
     isOpen: boolean; onClose: () => void;
     title: string; lead?: ReactNode; aside?: string;
     board: string; subject?: BoardSubject;
     defaults: readonly Placement[]; keeps?: readonly Placement[];
     suggests?: readonly Placement[];
     startsFrom?: string; rewrite?: (template: readonly Placement[]) => readonly Placement[];
     template?: { label: string; strip: (items: readonly Placement[]) => readonly Placement[] };
     grid?: BoardGrid; isFixed?: boolean;
     children?: ReactNode;
   }
   ```
   The Arrange button goes in the sheet's `actions`; like `BoardPage`'s it is there only when `layout.canArrange` is true and the sheet is not `isFixed`. Arranging is state of the sheet; it ends when the sheet closes and when `layout.canArrange` goes false (a parent who signed out is not left arranging, as `BoardPage.tsx` does it).
4. `SheetHost` keeps every sheet mounted with no subject while closed. `BoardSheet` therefore mounts its board (and so `useBoardLayout` and its request) only while `isOpen` is true.
5. Export `BoardSheet` from `index.ts`. `docs/modules.md`: a sheet that holds a board. `shared/ds/README.md`: the `actions` slot.

**Tests** (in `BoardSheet.test.tsx`, `renderUi` over `stubApi`)

| Test | Proves |
|---|---|
| `draws its starting tiles` | An open `BoardSheet` draws `defaults` under its title |
| `asks for nothing while it is closed` | No `GET /boards/{key}` until `isOpen` |
| `lets someone who may arrange do it inside the sheet` | `canArrange: true`: Arrange, move a tile; `PUT /boards/{key}` is sent; the sheet is still open. With `canArrange: false` the sheet has no Arrange |
| `adds from the gallery inside the sheet` | The gallery opens over the sheet; the picked tile is on the board; the sheet is still open |
| `sets a tile inside the sheet` | The editor opens, a setting is saved, the sheet is still open |
| `leaves arranging when it closes` | Close while arranging, open again: no arranging controls |
| `offers no way to remove a kept tile` | P1.2 holds inside a sheet |

**Done**

- The four answers of the check are written down, and what is for the wall is in [wall-checks.md](wall-checks.md).
- The seven tests pass.
- `make check` is green.

---

### P1.6 shared: a published number names no goal type (what main left of B6, with R1's `Metric` half)

**What main already built, and this step does not build again.** At `27fb4b5` a published number was a constant with a synchronous `read()`, and this step was to turn it into a hook. Main did the equivalent between `27fb4b5` and `2a4d11b`:

| On main at `2a4d11b` | Where |
|---|---|
| A module publishes by giving `metrics?: MetricSource` on its manifest: `{ queryKey, read: () => Promise<readonly Metric[]> }`, a query key under its own id and a `read` that asks its server | `web/src/shared/board/metric.ts`, `module.ts` |
| `Registry.metrics` is the list of sources; `useFollowable(isWanted)` fetches every source with `useQueries` the first time something asks, and `useFollowed(id)` finds one number | `registry.ts`, `useFollowed.ts` |
| Who is sent a number is the server's answer. `Metric.isParentsOnly` and `Frame.isParentsBoard` are gone; a tile linked to a number its reader is not sent shows what was typed in | `useFollowed.ts`, `frame.ts`, `docs/widgets.md` "Linking a tile to data" |
| The catalog says only whether a module publishes (`hasMetrics`), because which numbers is per reader | `catalogue.ts`, `docs/catalogue.json` |
| Money publishes each budget category its reader is sent, from `GET /money/budget` | `web/src/modules/money/metrics.ts` |

So there is no `useMetrics` hook, no `MetricsHost`, no `publishes` list, and nothing in `registry.ts`, `module.ts`, `RegistryProvider.tsx` or `catalogue.ts` for this step to change. What is left is that `Metric` still extends a goal type.

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) B6, R1; `docs/widgets.md` "Linking a tile to data" |
| **Depends on** | Nothing |
| **Runs with** | Everything except P1.16 |
| **Owns** | `web/src/shared/board/metric.ts`; the `follow` field of `fieldSettings.tsx` and `fieldSettings.test.ts`; `web/src/modules/money/metrics.ts`, **new** `web/src/modules/money/metrics.test.ts`, the one `follow` field in `money/widgets.ts` and the one read in `money/MoneyTiles.tsx` (`YearSoFarTile`); `web/src/modules/basics/BasicTiles.tsx`; the link code of `web/src/modules/goals/goalsStore.ts` and the two tests of `GoalsPage.test.tsx` that follow a Money number (deletion only, see item 5) |
| **May append to** | `web/src/shared/board/index.ts` (the `MetricReading` type); `docs/widgets.md` |
| **Must not touch** | `useFollowed.ts`, `registry.ts`, `module.ts`, `RegistryProvider.tsx`, `catalogue.ts` (they stay as main has them); `widget.ts` (P1.1 then P1.7); `Board.tsx`, `TilePicker.tsx`; `web/src/shared/ds/progress/Goal*.tsx`, `goalTypes.ts`, `goalProgress.ts` (they leave the design system in phase 4, not here); `PlaygroundPage.tsx` (P1.16) |

**Builds**

1. `metric.ts` owns its types and imports nothing that names a goal. `MetricSource` is unchanged.

   ```ts
   /** Where a published number stands now, ready to draw. */
   export interface MetricReading {
     /** How far along, 0 to 100. */
     percent: number;
     /** The figure and the words under it: "7" and "of 18 jobs", or "52%" and "of the limit used". */
     big: string;
     small: string;
     /** How it is going, in the publishing module's words. */
     status?: { tone: 'plain' | 'good' | 'attention' | 'urgent'; label: string };
     history?: readonly TrendPoint[];
   }
   export interface Metric {
     id: string;
     name: string;
     /** Where it lives, as a parent reads it: "Money". Replaces `place`. */
     group: string;
     /** The module's own word for what sort of number it is: 'pot', 'limit'. Replaces `type`. */
     kind: string;
     reading: MetricReading;
   }
   ```
   A number arrives from its module's server with its reading, so `reading` is always there: while a source is loading, `useFollowed` answers undefined and the tile shows what was typed in, as on main. The tones are those of `Badge` in `web/src/shared/ds/base/Badge.tsx`. 08 B6 gives this shape; if the build changes it, correct 08 in the same change ([README.md](README.md) section 6.6).
2. `fieldSettings.tsx`: the `follow` field's `types` becomes `kinds?: readonly string[]`, matched against `metric.kind`; the option label reads `${metric.group}: ${metric.name}`, which is what main draws from `place`.
3. `money/metrics.ts`: `metricOf` answers the new shape. A pot is `kind: 'pot'`, a limit `kind: 'limit'`, both `group: 'Money'`. The reading says what the tile said before: `percent`; `big` the share ("42%", "52%"); `small` the words `goalStanding` gave ("of the way", "of the limit used", and "Limit reached" at 100 or more); `status` the three states main works out (`on-track`, `push`, `behind`, and `done` for a full pot) as a tone and Money's own label; `history` as now. The id stays the category's thing id (`money.category.<id>`), and the source's `queryKey` and `read` are unchanged. Two other lines of Money read a `Metric`: the `money.year` widget's field in `widgets.ts` (`types: ['limit']` becomes `kinds: ['limit']`) and `YearSoFarTile` in `MoneyTiles.tsx` (`followed.history` becomes `followed.reading.history`). Nothing else in either file changes.
4. `basics/BasicTiles.tsx` draws `followed.reading`: `percent` for the ring, `big` and `small` for the figure, `status` as a `Badge` with its tone, `followed.group` as the hint. It stops importing `GoalStatus`, `goalPercent`, `goalStanding` and `GoalProgress`.
5. `goals/goalsStore.ts` on main reads `useFollowable()` and copies a followed number's `progress`, `status` and `history` onto a draft goal (`withLinks`, `linkOf`, `links`). That draft module is replaced in phase 4 and nothing old is kept alive: this step deletes its link code (`withLinks`; `linkOf` answers nothing; `links` becomes an empty list) so the module compiles, deletes the two tests in `GoalsPage.test.tsx` that follow a Money number (`lets a goal follow a Money pot the server sends, with nothing then to log` and `adds a goal that only needs something to follow`), and changes nothing else in `web/src/modules/goals/`. This is the only edit of a Goals file in phase 1.
6. `docs/widgets.md`, "Linking a tile to data": `kinds` replaces `types`; a number has a `group`, a `kind` and a `reading` in place of `place`, `type`, `progress` and `status`; the row that says a count is published as `progress: { kind: 'number', ... }` is rewritten for a reading. Main has already rewritten the rest (fetched numbers, the server's answer).

**Tests**

| Test | Proves |
|---|---|
| `metrics.test.ts` (**new**, in `money`): `reads a pot as how far along it is` | A `moneyCategory({ kind: 'pot', percent: 42 })` becomes `kind: 'pot'`, `big` "42%", `small` "of the way" |
| `reads a limit against how much of the month has gone` | 52 used with 45 gone: "52%", "of the limit used", an attention tone; 132 used: "Limit reached", an urgent tone |
| `fieldSettings.test.ts` (existing, adjusted for `kinds`) | A `follow` field narrowed by kind offers only that kind |
| `MoneyPage.test.tsx` (existing) | Passes with no edit: the year tile still offers only limits and draws its months |
| `PlaygroundPage.test.tsx` (existing, four tests about a linked tile) | Pass with no edit: "Progress" still links to `Money: Groceries budget`, still reads "52% of the limit used", and still shows what was typed in to a reader the server sends nothing |
| `GoalsPage.test.tsx` (existing, less the two deleted) | Pass |
| `registry.test.ts`, `src/app/catalogue.test.ts` (existing) | Pass; `docs/catalogue.json` does not change |

**Done**

- `grep -rn "GoalLinkOption\|GoalProgress\|GoalStatusName" web/src/shared/board web/src/modules/money web/src/modules/basics` finds nothing.
- 08 B6 and `docs/widgets.md` say what was built.
- `make check` is green.

---

### P1.7 shared: a widget that needs another module on (B7, web half)

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) B7 |
| **Depends on** | P1.1 (both change `widget.ts` and `catalogue.ts`) |
| **Runs with** | P1.2 to P1.6, the parts lane, the people lane |
| **Owns** | The `needs` field in `widget.ts`; `registry.ts`, `catalogue.ts`; `registry.test.ts`; **new** `web/src/shared/board/needs.test.tsx` |
| **May append to** | `web/src/app/modules.test.ts` (one test); `docs/catalogue.json` (generated); `docs/modules.md`, `docs/widgets.md` |
| **Must not touch** | `TilePicker.tsx`, `Board.tsx`, `ArrangeButton.tsx` (the boards lane owns them, and none needs to change); `RegistryProvider.tsx`, `useModuleSwitches.ts` (main's, and neither needs to change); anything under `internal/` (`kit.ModuleOn` is P7.1) |

**Builds**

1. `needs?: readonly string[]` on the widget spec and on `Widget` (defaulting to an empty list): module ids that must be on.
2. `createRegistry(modules)` already receives only the modules that are on: `RegistryProvider` hands it the list as the server says this reader has it (`asSaid`), with a module that is off left out and a module some of whose pages are kept from the reader still in, less those routes. A module whose page a reader may not open is on, so a widget that needs it is still offered; `needs` is about the switch, never about who sees a page. `createRegistry` drops from `widgets` and from `widget(id)` every widget with a needed id that is not among them. The gallery (`TilePicker` reads `module.widgets`) must also not offer it: `createRegistry` returns its `modules` with each module's `widgets` filtered the same way, so no gallery code changes.
3. Because `Board` skips a placement whose widget the registry does not know and keeps it in the layout, a placed tile disappears while a needed module is off and returns in its place when it is back on. Nothing is saved by either.
4. A widget that needs its own module, or a module id that no module has, is a manifest mistake: `createRegistry` is not the place to catch it (it only sees modules that are on). Add the check to `web/src/app/modules.test.ts`, which sees the whole list.
5. `catalogueOf` lists `needs` for a widget that has any. Run `make catalogue` (no diff is expected until a widget declares one).
6. `docs/modules.md` and `docs/widgets.md`: `needs`.

**Tests**

| Test | Proves |
|---|---|
| `registry.test.ts`: `leaves out a widget whose needed module is off` | `widget(id)` is undefined and the module's `widgets` lack it |
| `registry.test.ts`: `brings it back when the needed module is on` | Both present |
| `Board.test.tsx` is not edited; **new** `needs.test.tsx`: `skips a placed tile while a needed module is off, and puts it back` | A made-up widget with `needs: ['money']` on a board: absent from the board and the gallery with `GET /modules` answering Money off, in its old place with Money on, still there with Money on and its page kept from the reader (`pages: []`), and no `PUT` sent |
| `modules.test.ts`: `no widget needs a module that does not exist` | The whole manifest list |

**Done**

- The tests pass; the two repo docs are amended.
- `make check` is green.

---

### P1.8 shared: `ScrollList` (D1)

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) D1; `web/src/shared/ds/README.md` (steps to add a part); `web/src/shared/ds/layout/Tile.tsx`, `tileFrame.ts`, `TileGrid.module.css` |
| **Depends on** | Nothing |
| **Runs with** | Everything except P1.16 |
| **Owns** | **new** `web/src/shared/ds/layout/ScrollList.tsx`, `ScrollList.module.css`, `ScrollList.test.tsx` |
| **May append to** | `web/src/shared/ds/index.ts`, `web/src/shared/ds/README.md`, `web/src/modules/design/DesignPage.tsx`, `web/src/modules/design/usage.txt` |
| **Must not touch** | `Tile.tsx`, `Tile.module.css`, `TileGrid.tsx`; anything in `shared/board` |

**Builds**

```ts
interface ScrollListProperties {
  /** Names the region: "Everything in here". */
  label: string;
  /** How many rows there are in all; said in the heading and to a screen reader. */
  count: number;
  /** A change returns the list to the top. */
  resetKey?: string;
  groups: readonly {
    heading: string;
    /** Makes the heading a link. */
    href?: string;
    rows: readonly {
      id: string;
      people?: readonly { name: string; color: string }[];
      name: string;
      badge?: { tone: BadgeTone; label: string };
      words?: string;
      control?: ReactNode;
    }[];
  }[];
  /** Drawn after the last row: a quiet line. */
  footer?: ReactNode;
}
```

- The list's own heading (the label and the count) stays put; the groups scroll under it.
- Scrolling rules, set once here: the scrolling box has `overflow-y: auto` and `min-height: 0` so it shrinks inside a tile; `overscroll-behavior: contain` so the board behind does not move when the list reaches an end; `touch-action: pan-y`.
- A fade at the bottom edge shows while there is more below, and goes at the end.
- While the tile is being arranged (`TileFrameContext`'s `arranging` is set) the contents are `inert`, so a finger on the list moves nothing and the tile is dragged only by its grip.
- The scrolling region is focusable and has `role="region"` with the label, so a keyboard can scroll it; every row's control is reachable by Tab.
- It takes tones and people, never a color. A group with no rows is not drawn.
- Specimen on `/design`: forty rows under five headings in a box the size of a `2x3` tile, with Alex, Jo, Fi and Wren as the faces.

**Tests** (`ScrollList.test.tsx`, `renderUi`)

| Test | Proves |
|---|---|
| `draws every row under its heading` | Forty rows are in the document |
| `names the region and says how many rows it holds` | `getByRole('region', { name })`, and the count is read |
| `makes a heading a link when it is given one` | And plain text otherwise |
| `reaches every control by keyboard` | Tab moves through the rows' controls in order |
| `returns to the top when its reset key changes` | `scrollTop` is 0 after a rerender with a new key |
| `is inert while its tile is being arranged` | The contents carry `inert` under an arranging frame |

**Done**

- The six tests pass; the specimen is on `/design`; the README row is added.
- `make check` is green.

---

### P1.9 shared: `CountStrip` (D2)

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) D2; `web/src/shared/ds/progress/Segments.tsx` and its test; `web/src/shared/ds/base/Figure.tsx` and `numbersHidden.ts` (P1.10) |
| **Depends on** | P1.10 (`Figure`) |
| **Runs with** | Everything except P1.10 and P1.16 |
| **Owns** | **new** `web/src/shared/ds/progress/CountStrip.tsx`, `CountStrip.module.css`, `CountStrip.test.tsx` |
| **May append to** | `web/src/shared/ds/index.ts`, `web/src/shared/ds/README.md`, `DesignPage.tsx`, `usage.txt` |
| **Must not touch** | `Segments.tsx`; `Figure.tsx`, `numbersHidden.ts` (P1.10; used as they stand) |

**Builds**

```ts
<CountStrip label="Jobs this week"
            counts={[{ tone: 'good', count: 5, label: 'done' },
                     { tone: 'attention', count: 2, label: 'late' },
                     { tone: 'plain', count: 3, label: 'to do' }]} />
```

- One strip; each count is a segment whose width is its share of the total and whose look is its tone (the tones of `Badge`). The words beside it read "5 done · 2 late · 3 to do".
- A count of zero draws no segment and is left out of the words. All counts zero draws an empty strip and no words.
- The strip is one image to a screen reader (`role="img"`) whose name is the label and the same words.
- Each digit group in the words is drawn through `Figure` (P1.10), so the hidden form applies to the strip with no code of its own. While numbers are hidden the accessible name of the strip leaves the counts out too: it is the label and each count's label ("Jobs this week: done, late, to do"). The segments keep their widths; a share is not a figure.

**Tests**

| Test | Proves |
|---|---|
| `reads out each count with its label` | The accessible name holds all three |
| `draws no segment for a count of zero` | Two segments for three counts, one zero |
| `draws an empty strip when everything is zero` | No words, no segment |
| `hides its counts when numbers are hidden` | Under `NumbersHiddenContext` with `true`: no digit is in the document or in the accessible name, and the three labels still are |

**Done**

- The four tests pass; the specimen is on `/design`; the README row is added.
- `make check` is green.

---

### P1.10 shared: `Figure` and the hide-numbers eye (D3)

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) D3; [06](../architecture/06-people-and-visibility.md) section 5; round 11 answer Q3; `web/src/lib/remembered.ts`; `web/src/shared/ds/layout/SchemeToggle.tsx` (a shell tool), `tileFrame.ts` (a context the shell fills) |
| **Depends on** | Nothing |
| **Runs with** | Everything except P1.9, P1.14 and P1.16 |
| **Owns** | **new** `web/src/shared/ds/base/Figure.tsx`, `Figure.module.css`, `numbersHidden.ts`; `web/src/shared/ds/progress/BigNumber.tsx`; **new** `web/src/shared/board/useNumbersHidden.ts`, `NumbersEye.tsx`, `NumbersEye.test.tsx`; `web/src/shared/board/Screen.tsx` (the eye and the provider only); **new** `web/src/app/figures.test.ts`; the one number-format call in `web/src/modules/admin/LogsAdmin.tsx` |
| **May append to** | `web/src/shared/ds/index.ts`, `web/src/shared/ds/README.md`, `web/src/shared/ds/base/base.test.tsx`, `DesignPage.tsx`, `usage.txt`; `docs/testing.md`; [wall-checks.md](wall-checks.md) |
| **Must not touch** | The dock, `WallScreen.tsx`, `useSession.ts` (P1.14); `LockButton.tsx`, `ParentButton.tsx` |

**Builds**

1. `numbersHidden.ts` in the design system: `NumbersHiddenContext` (default `false`) and `useIsNumbersHidden()`, both exported from `shared/ds/index.ts`.
2. `Figure`: `<Figure value="1,250" />` or `<Figure>{text}</Figure>`. Shown, it draws the text. Hidden, it does not put the digits in the document: it draws a mark as wide as the text was (its length in `ch`) with the accessible name "Hidden". `BigNumber` draws its `big` through `Figure`, so every tile built on it hides with no change of its own.
3. `useNumbersHidden(): { isHidden, isHeld, toggle, hold, release }` in `shared/board`:

   | State | Set by | Kept in | Ends |
   |---|---|---|---|
   | Hidden by a tap | `toggle` | Memory, shared by every screen of this browser tab (a store read with `useSyncExternalStore`, as `boardStore.ts` does) | A second tap; or when the session's person changes to nobody (sign-out, the PIN running out) |
   | Held | `hold` | This browser, `remember('numbersHidden', 'held')` | `release` only. It survives sign-out, a reload and a remount |

   `isHidden` is true in either state. `release` asks for a parent through `useAskParent('show the numbers again')` and then writes `remember('numbersHidden', 'shown')`. Nothing is sent to the server, no query is refetched, nothing is dropped from the cache.
4. `NumbersEye`: an `IconButton` in the shell's tools, before `SchemeToggle` (main's tools are `SchemeToggle`, `ParentButton`, `LockButton`, in that order). A tap calls `toggle` (or does nothing but say so while held). A press held for 600 ms calls `hold`, or `release` when already held, and does not also count as a tap. Shift+Enter and Shift+Space do what a long press does, so the hold is reachable without a pointer. Its label says what a tap will do ("Hide the numbers", "Show the numbers", "Numbers are kept hidden: press and hold to show them"); its `tone` is `active` while hidden. Its hint is "Hides the numbers on this screen. They are still here."
5. `Screen.tsx` provides `NumbersHiddenContext` around everything it draws, sheets and alerts included, and adds the eye to `tools`.
6. A guard that modules draw figures through the design system: **new** `web/src/app/figures.test.ts` reads every non-test file under `web/src/modules/` and fails when one formats a number for display (`toLocaleString`, `Intl.NumberFormat`, `toFixed(`) and does not import `Figure`. One such call exists under `web/src/modules` or `web/src/shared` on main: the `toFixed(2)` that formats a duration in seconds in `web/src/modules/admin/LogsAdmin.tsx`. Draw that duration through `Figure` and change nothing else in the file. This is the cheap form of the "lint or source test" 08 asks for, and it is not a protection of anything.
7. `docs/testing.md`: how a test asserts the hidden form (render under `NumbersHiddenContext` with `true`; the digits are not in the document and "Hidden" is). `shared/ds/README.md`: `Figure` in the table of bases, and the rule that an amount on a tile is a `Figure`.

**Open, written as open** (08 D3; record in [../architecture/10-decisions.md](../architecture/10-decisions.md) if the owner answers):

- The eye is shown to everyone, signed in or not.
- "Per screen" is per device: the hold lives in the browser, and clearing the browser loses it.
- Releasing a hold asks for a parent's PIN on an enrolled wall.

**It is not a protection.** The numbers are in the browser's memory. No test, comment or doc in this step may say otherwise.

**Tests** (`NumbersEye.test.tsx`; long presses use fake timers, said in a comment)

| Test | Proves |
|---|---|
| `hides every figure on a tap and asks the server for nothing` | Two `Figure`s show "Hidden"; `stubApi` saw no request after the tap |
| `shows them again on a second tap` | |
| `shows them again when the person signs out` | The session answer changes to nobody; the figures are back |
| `stays hidden after sign-out when held` | Long press, then the session changes: still hidden |
| `stays hidden after a remount when held` | Unmount and render again |
| `does not hold on an ordinary tap` | A short press never writes the hold |
| `releases a hold on a long press with a parent's PIN` | The parent pad opens; after the PIN the figures are back and stay back after a remount |
| `holds and releases from the keyboard` | Shift+Enter |
| `figures.test.ts` | No module formats a number without `Figure` |
| `base.test.tsx` (append): `draws a figure, and a mark of the same width when numbers are hidden` | `Figure` alone |

**Done**

- The tests pass; the specimen on `/design` shows figures shown and hidden.
- `docs/testing.md` and the README are amended; the three open calls are listed as open in the pull request.
- `make check` is green.

---

### P1.11 shared: a many-choice field for `Form`

| Field | |
|---|---|
| **Inputs** | [04](../architecture/04-plugin-seam.md) section 11 and its `GoalField` kinds (for the need only; nothing here names it); `web/src/shared/ds/base/Form.tsx`; `web/src/shared/ds/README.md` ("a new kind of input is a new `kind`") |
| **Depends on** | Nothing |
| **Runs with** | Everything except P1.16 |
| **Owns** | `web/src/shared/ds/base/Form.tsx` |
| **May append to** | `web/src/shared/ds/base/base.test.tsx`, `web/src/shared/ds/README.md`, `DesignPage.tsx`, `usage.txt`; [../architecture/08-shared-platform.md](../architecture/08-shared-platform.md) (the correction below); [../architecture/10-decisions.md](../architecture/10-decisions.md) "Build corrections" |
| **Must not touch** | `web/src/shared/board/fieldSettings.tsx` (a tile's settings do not need this field yet), except one line: `SettingField` excludes `'choices'` as it excludes `'people'`, since every other `FormField` kind reaches it (corrected in build; P1.6 keeps both sides in a conflict) |

**Builds**

1. A sixth member of `FormField`:

   ```ts
   interface ChoicesField<Values> extends Shown<Values> {
     kind: 'choices';
     key: KeysOf<Values, readonly string[]>;
     label: string;
     description?: string;
     isRequired?: boolean;
     options: readonly { value: string; label: string; group?: string }[];
   }
   ```
2. It is drawn as the `people` field is: one pressable row per option (`Panel` as a `button`, `aria-pressed`, a check when picked), inside a `role="group"` named by the label. Options that share a `group` sit under that group's heading, in the order the options were given; options with no group come first. A long list scrolls inside a bounded height.
3. `problemWith`: required and nothing picked answers "`{label}` is needed".
4. The field writes only values that are among its options. A stored value that is no longer an option is dropped the first time the field is changed.
5. With no options it draws its label and "Nothing to choose from yet."
6. Doc correction: 08 lists no part for this field although 04 section 11 needs it. Add it to 08 (a `D` part, built first, step P1.11) and add the line to "Build corrections".

Parked, not built: searching within a long list of options.

**Tests** (appended to `base.test.tsx`)

| Test | Proves |
|---|---|
| `picks several of many choices, under their groups` | Two options pressed; `onSubmit` receives both values; group headings are drawn |
| `asks for at least one when the field is required` | Submitting with none says "`{label}` is needed" and does not submit |
| `reaches every choice by keyboard` | Tab and Space press options |
| `drops a value that is no longer offered` | A draft holding a stale value submits without it after one change |

**Done**

- The four tests pass; the specimen is on `/design`; the README row is added; 08 is corrected.
- `make check` is green.

---

### P1.12 shared: the face session (P1, and P5's server half)

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) P1, P5; [06](../architecture/06-people-and-visibility.md) sections 2.2, 2.3, 2.8, 2.10 and 2.11; `docs/api.md` sections 2, 3 and 8; `docs/visibility.md`; `internal/auth/pinsession.go`, `internal/httpapi/routes_session.go` |
| **Depends on** | Nothing |
| **Runs with** | Everything except P1.14 to P1.16 |
| **Owns** | `internal/auth/pinsession.go`; `internal/auth/auth_test.go` (its new tests); `internal/httpapi/routes_session.go`, `session_test.go`, `lock_test.go` (one new case); `internal/wire/session.go`; **new** `internal/calendar/face_test.go` |
| **May append to** | `internal/wire/wire_test.go`; `web/src/test/wireFixtures.ts`; `web/src/lib/wire.ts`, `api/openapi.json`, `web/src/lib/routes.ts` (generated); `docs/api.md`, `docs/visibility.md` |
| **Must not touch** | `internal/seed/seed.go` (the seed gives PINs to parents only and stays so); `internal/store/` (no query and no migration is needed: `openPinSessionTx` and `PersonGet` exist); `internal/auth/credentials.go` (`SetPIN` already ends the person's sessions through `storePinHash`; this step tests it and does not change it); anything under `web/src` that is not generated or a fixture |

**Builds**

1. One wire type in `internal/wire/session.go`:

   ```go
   // StartFaceSession is the request body for POST /api/v1/session/face.
   type StartFaceSession struct {
       // PersonID is whose face was tapped.
       PersonID int64 `json:"personId" minimum:"1"`
   }
   ```
   `StartPinSession` is unchanged from main: `start-pin-session` takes no person, and the PIN says who it is ([06](../architecture/06-people-and-visibility.md), section 2.2).
2. `auth.Service.StartFace(ctx context.Context, deviceID, personID int64) (string, store.PinSession, error)` in `pinsession.go`, in one transaction, opening the session through `openPinSessionTx`: the same `pin_sessions` row, the same `hd_pin` cookie, one session per device, the same expiry and idle time as a PIN session. It does not touch the PIN throttle: there is no PIN to guess. Refusals are exported sentinel errors:

   | Error | When | Sentence the handler answers | Status |
   |---|---|---|---|
   | `store.ErrNotFound` | No such person | (`kit.Fail`'s own) | 404 |
   | `auth.ErrFaceGone` | The person is not active | "That person is not here any more." | 409 |
   | `auth.ErrFaceParent` | The person is a parent, with or without a PIN | "A parent needs a PIN." | 409 |
   | `auth.ErrFaceHasPIN` | The person has a PIN | "Type your PIN." | 409 |
   | `auth.ErrFaceNotWall` | The device's kind is not `wall` | "On this screen you need a PIN." | 409 |

   Order of the checks: person exists, active, device is a wall, parent, has a PIN. The handler turns each sentinel into its sentence with `kit.When` and ends in `kit.Fail`.
3. The route, in `registerSession`:

   ```go
   kit.Op("start-face-session", http.MethodPost, "/session/face", "Sign in the person whose face was tapped",
       "Session", auth.CapWall, kit.EvenLocked(),
       kit.Describe(...), kit.Quiet("who a screen is changes nothing another screen shows"))
   ```
   A caller with no device (the proxy, a service token) is answered 403 "A face only works on an enrolled screen.", as `start-pin-session` answers its own. A success sets the `hd_pin` cookie and answers `wire.Session` built by `toWireSession`, exactly as `startPinSession` does. The principal is `auth.KindPIN` with the kid role: no new kind, no new capability.
4. `make types`, `make openapi`; add `StartFaceSession` to the list in `internal/wire/wire_test.go` and a builder to `wireFixtures.ts`.
5. `docs/api.md` section 3: the face route and what it refuses. `docs/visibility.md`: "a child who has signed in" includes one whose face was tapped; a tapped face proves nothing about who is standing there, and kid lock or giving kids PINs is what closes that. Under "Whose board it is", one sentence: a kid signed in by their face is themselves to `canArrange`, so at the wall they arrange their own page unless a parent has locked it. (The two lines under "What it does not do yet" about a child at the wall are P1.14's to remove: they are about the screen.)

**Tests** (people are taken by role from `env.People(t)`; no test names a real person)

| Test | File | Proves |
|---|---|---|
| `TestAFaceOpensASessionForAKidWithNoPIN` | `internal/auth/auth_test.go` | `StartFace` returns a session for the kid on a wall device, and ends a parent's session that was open there |
| `TestAFaceIsRefused` (table) | same | Each sentinel: inactive, parent with no PIN, parent with a PIN, kid with a PIN, a `browser` device |
| `TestGivingAKidAPINEndsTheirFaceSession` | same | After `SetPIN` the face session's token no longer resolves |
| `TestFaceSessionThroughTheAPI` | `internal/httpapi/session_test.go` | `POST /session/face` as an enrolled wall sets `hd_pin`; `GET /session` then says `kind: pin`, the kid's `personId`, `role: kid`, `canAdmin: false` |
| `TestFaceSessionRefusals` (table) | same | Each sentence and status above; 403 with no device; 422 for `personId` 0 |
| `TestFaceNeedsAWall` | same | An enrolled `browser` device is answered "On this screen you need a PIN." |
| `TestAKidSignedInByFaceArrangesTheirOwnPage` | `internal/httpapi/session_test.go` | After `POST /session/face`, `GET /boards/me.<their id>` says `canArrange: true` and a `PUT` there answers 200; a sibling's page says false and answers 403; with `boardLocked` set on the kid, their own page says false. No code in `routes_boards.go` changes for this: `canArrange` already asks who the principal is |
| `TestKidLock` (one new case) | `internal/httpapi/lock_test.go` | On a locked wall the face route answers 200, and a write made with that session still answers 423 |
| `TestAKidSignedInByFaceSeesWhatNamesThem` | `internal/calendar/face_test.go` | On `moduletest.New(t)`: a calendar thing shown to one named kid is left out for the bare wall and present for that kid after `POST /session/face`. Follow the rule set-up of the visibility assertions already in `internal/calendar/calendar_test.go` |
| Scheme tests (existing) | `internal/httpapi` | `TestEveryOperationHasACapability`, `TestEveryOperationEnforcesItsCapability`, `TestEveryWriteSaysWhatItTells`, `TestEveryOperationSaysWhoseItIs`, `TestOpenAPIDocumentIsCommitted` pass |

**Done**

- The tests pass; the generated files are fresh (`make types-check`, and `make openapi` leaves no diff).
- `docs/api.md` and `docs/visibility.md` are amended.
- No migration was added and `internal/seed/seed.go` is unchanged.
- `make check` is green.

---

### P1.13 shared: `kit.DoneBy` (P2)

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) P2, P5; [06](../architecture/06-people-and-visibility.md) sections 2.8 and 3; `internal/kit/who.go` and its header comment |
| **Depends on** | Nothing |
| **Runs with** | Everything except P1.14 to P1.16 |
| **Owns** | `internal/kit/who.go`, `who_test.go` |
| **May append to** | `docs/api.md` ("Whose an endpoint is"); `docs/building-a-module.md` if it lists the who helpers; [../architecture/08-shared-platform.md](../architecture/08-shared-platform.md) P2 (the two callers it does not list); [../architecture/10-decisions.md](../architecture/10-decisions.md) "Build corrections" |
| **Must not touch** | `ActFor`, `OnlyOwner`, `IsOwner`, `Actor` (they stay as they are: the bare wall may still act for anyone through `ActFor`); `internal/auth` |

**Builds**

```go
// PeopleReader is what DoneBy asks about a named person. *store.DB is one.
type PeopleReader interface {
    PersonGet(ctx context.Context, id int64) (store.Person, error)
}

// DoneBy answers who to write down for something personID is said to have done:
// who did it, and who entered it.
func DoneBy(ctx context.Context, people PeopleReader, personID int64) (doneBy, enteredBy int64, err error)
```

| Caller | `personID` | Answer |
|---|---|---|
| A signed-in kid (PIN or SSO, role kid) | Anything, 0 included | The kid, the kid. No read is made |
| A signed-in parent linked to a person | 0 | The parent, the parent |
| The same | A person who exists and is active | That person, the parent |
| The same | A person who is not active | `kit.Refuse("That person is not here any more.")` |
| The same | Nobody's id | `store.ErrNotFound`, wrapped, which `kit.Fail` answers as 404 |
| A device with nobody signed in, or nobody at all | Anything | `kit.Refuse("Tap your face first.")` |
| A proxy sign-in (`auth.KindSSO`) linked to no person, either role | Anything | `kit.Refuse("Link this sign-in to a person in Admin to log.")` |
| A service token (`auth.KindService`), any scope | Anything | `home.ErrForbidden`, which `kit.Fail` answers as 403. No read is made |

The rows are checked in this order: a service token; a bare screen or nobody; a sign-in linked to no person; a kid; a parent. Both sentences are the kit's own, so every module that asks `DoneBy` answers them the same way and none words them again. A caller's own rule that runs after `DoneBy` never sees a bare screen, an unlinked sign-in or a token.

The last two rows are not in 08 P2. They are [06](../architecture/06-people-and-visibility.md)'s: section 3 refuses a token because there is no person to write down, and section 2.8 refuses an unlinked proxy sign-in with a sentence that says to link it in Admin. Add both to 08 P2 in the same change. A parent may name another parent here: "a parent is never another parent without that parent's PIN" is the shell's rule about acting (P1.14), not this helper's.

The person is a field of the write that needs it. No header says who is here.

Add a paragraph to the comment block at the top of `who.go`: when a write is somebody's act, it asks `DoneBy`; `ActFor` remains the question for changing a person's thing.

**Tests** (`who_test.go`, in the style of `TestWhoMayActForWhom`, with a fake `PeopleReader`; `kit` tests have no database)

| Test | Proves |
|---|---|
| `TestDoneByIsTheKidWhoeverIsNamed` | Every row for a kid; the reader is never called |
| `TestDoneByAParentNamesAnyone` | Self for 0, the named person with the parent as who entered it, the refusal for an inactive person, not-found for nobody's id |
| `TestDoneByRefusesABareScreen` | A device principal and an empty principal get "Tap your face first." as a `home.Refused` |
| `TestDoneByRefusesAToken` | A service principal at the read, write and admin scope, naming nobody and naming an active person, gets `home.ErrForbidden` each time; the reader is never called |
| `TestDoneByRefusesASignInLinkedToNoPerson` | An SSO principal with `PersonID` 0, as a parent and as a kid, gets "Link this sign-in to a person in Admin to log." as a `home.Refused`, whoever is named |

**Done**

- The five tests pass, each starting with `t.Parallel()`.
- `docs/api.md` names `DoneBy` beside `ActFor`.
- `make check` is green.

---

### P1.14 shared: the shell knows who is here (P3, and P5's web half)

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) P3, P5; [06](../architecture/06-people-and-visibility.md) sections 2.1 to 2.10; `docs/modules.md` (the dock); `web/src/shared/board/ParentGate.tsx`, `ParentButton.tsx`, `LockHost.tsx`, `useScreenLock.ts` (`useLeave`), `kidLock.test.tsx`; `docs/visibility.md` "A parent at the wall" and "Whose board it is" |
| **Depends on** | P1.10 (`Screen.tsx`), P1.12 (the face route), P1.13 |
| **Runs with** | The boards and numbers lanes; P1.8, P1.9, P1.11 |
| **Owns** | `web/src/shared/ds/layout/Dock.tsx`, `Dock.module.css`, `Dock.test.tsx`, `WallScreen.tsx`; `web/src/shared/board/useSession.ts`, `useFamily.ts`, `Screen.tsx`, `Screen.test.tsx`, `Page.tsx`; **new** `web/src/shared/board/useHere.ts`, `HereHost.tsx`, `PersonGate.tsx`, `useAskWho.tsx`, `here.test.tsx`; `web/src/test/renderModule.tsx` (the `who` option) |
| **May append to** | `web/src/shared/board/index.ts`; `web/src/shared/ds/README.md`; `DesignPage.tsx` (the dock specimen); `docs/modules.md`, `docs/testing.md`, `docs/visibility.md` |
| **Must not touch** | `LockHost.tsx`, `LockButton.tsx`, `ParentButton.tsx`, `useScreenLock.ts`, `ParentGate.tsx`, `useAskParent.tsx`, `ParentOnly.tsx` (they keep working unchanged; `kidLock.test.tsx` and `ParentButton.test.tsx` must pass without edits); `lib/api.ts`; any page under `web/src/modules/` (the `faces` prop keeps its type, so `web/src/modules/goals/GoalsPage.tsx` compiles untouched) |

**Builds**

1. `useSession.ts`: `useStartFace()` beside `useStartPin()`, posting `POST /session/face` and, on success, setting the session and fetching everything again exactly as `useStartPin` does.
2. `useFamily.ts`: `FamilyPerson` gains `hasPin: boolean` (the wire person has it). The sample family has parents with PINs and kids without.
3. `PersonGate`: the PIN pad for one named person. Props `{ person: { id, name }, isOpen, onClose, onSignedIn }`; titled "`{name}`'s PIN"; sends `{ pin }`; who is here is read from the session answer, never from which face opened the pad ([06](../architecture/06-people-and-visibility.md), section 2.2). A refusal is shown under the dots as the server's sentence. For a person with no PIN it shows no pad and says "`{name}` has no PIN. On this screen you need one. A parent can set it in Admin."
4. `useHere.ts`. What the shell holds beyond the session is one small store (read with `useSyncExternalStore`, reset for tests by an exported `resetHere()`): who the parent is acting for, and whether the shell itself opened the session.

   ```ts
   export function useHere(): {
     /** Who is signed in on this screen, from the session and the family. */
     person?: FamilyPerson;
     /** The kid a parent who is here is acting for. */
     actingFor?: FamilyPerson;
     /** The person a write should name: actingFor, else person. */
     forId?: number;
     isMe: (id: number) => boolean;
     /** A face was tapped. */
     say: (id: number) => void;
     /** Ends being here. */
     done: () => Promise<void>;
   }
   ```
   What `say(id)` does:

   | Who is here | Face tapped | On a wall (`session.deviceKind === 'wall'`) | On any other device |
   |---|---|---|---|
   | Nobody | A kid with no PIN | `POST /session/face` | `PersonGate` (which explains) |
   | Nobody | Anyone with a PIN | `PersonGate` for them | The same |
   | A kid | Their own face | Nothing | Nothing |
   | A kid | Another kid with no PIN | `POST /session/face` for that kid | `PersonGate` |
   | A kid | Anyone with a PIN | `PersonGate` for them | The same |
   | A parent | A kid | Nothing is posted; the parent now acts for that kid | The same |
   | A parent | Their own face | Acting ends | The same |
   | A parent | The other parent | `PersonGate` for that parent | The same |

   A parent who is acting stays the session's person: `GET /session` still answers the parent, and the kid is sent as the person with each write (the `personId` a module puts in its body, read by `kit.DoneBy`). With no server (a draft, a part drawn alone) nobody can be here and `say` does nothing.

   `done()` ends acting and signs out any PIN session on the screen (`useLeave`).

   **The key at the top.** Main has a second way for a parent to be here: `ParentButton`, the key in the shell's tools, which asks for any parent's PIN (`ParentGate`, `parentOnly: true`) and makes the screen that parent's, with every page and every category, until they tap it again. It stays exactly as it is. A parent who came in by the key is here in every sense this step means: `GET /session` answers them, so `useHere().person` is that parent, their face is ringed, My page and Done are shown, and tapping a kid's face acts for that kid. The key's own sign-out and Done both call `useLeave`, so either ends being here and the other follows from the session. A parent's face and the key differ only in the pad's title and in which PIN will do: the face's pad takes whoever's PIN is typed, the key's takes a parent's.
5. `HereHost` (mounted once by `Screen`, beside `LockHost`): draws the `PersonGate` that `say` opens, and holds two rules.
   - When the session's person changes to nobody, acting ends and the store forgets that it opened a session.
   - **Kid lock.** On a locked wall a change asks for a parent's PIN, makes the change and signs the parent out (`LockHost`, unchanged). If a kid was here by a face tap before that, the parent's PIN replaced the kid's session. `HereHost` remembers the kid, and when the session goes from that parent to nobody it posts `start-face-session` for the kid again. It does this only on a locked screen (`useScreenLock().isLocked`) and only for the parent-to-nobody change: never when the kid's own session ran out or Done was pressed, and never on a screen that is not locked, where a parent who typed a PIN (the key at the top, or their own face) took the screen on purpose.
6. `useAskWho.tsx`:

   ```ts
   export function useAskWho(
     purpose: string,
     options?: { personIds?: readonly number[]; isParentNeeded?: boolean },
   ): { ask: (run: (personId: number) => void) => void; dialog: ReactNode }
   ```
   `ask` runs at once with `forId` when someone is here, and that id is in `personIds` (or no list was given), and a parent is here if one is needed. Otherwise it opens `WhoDialog` titled "Who is it?" with the listed people, once; a face tapped there is `say(id)`, and `run` is called once that person is here. Dismissing the dialog or the PIN pad runs nothing. A tile that uses it draws `dialog` in `OffBoard`.
7. The dock (`Dock.tsx`, presentational; `WallScreen` passes the new props through; `Screen` fills them from `useHere`):
   - Faces are buttons, not links. Each is named by the person's name; the one who is here is `aria-pressed` and ringed.
   - The words beside the faces: "Tap your face" with nobody here, the person's name with one, "Alex for Fi" while a parent acts for a kid.
   - **Pages**: always shown. It opens a list with one link per person, which changes nobody. The links come from `DockFaces.href` and `label` (main's default: `/me/{id}`, "`{name}`'s day").
   - **My page**: shown only while someone is here; a link to `href(forId)`.
   - **Done**: shown only while someone is here; calls `done()`.
   - `DockFaces` keeps its three fields (`href`, `label`, `activeId`).
8. `renderModule` and `renderAdmin` gain two more values of `who`: `'kid'` (a kid signed in, `kind: 'pin'`, `role: 'kid'`) and a way to name the person id, so a test can say who is here. `docs/testing.md` gains "Who is here": the `who` option, and that acting for a kid is done by tapping in the test, not by setting state.
9. Export `useHere`, `useAskWho` and `resetHere` from `index.ts`. `docs/modules.md`: what a face does, Pages, My page and Done, and that a module asks who is here with `useHere` or `useAskWho` and never handles a session. `docs/visibility.md`: "A parent at the wall" gains the parent's own face as a second way in; under "What it does not do yet" the lines "A kid arranging at the wall" and "A child at the wall" are removed, because a kid is now themselves at the wall by their face (or their PIN, through `PersonGate`) and the dock says who is here.

**Tests**

| Test | File | Proves |
|---|---|---|
| `makes no face a link` (replaces `links each face to that person`) | `Dock.test.tsx` | Faces are buttons; tapping one calls the handler with the id |
| `lists everyone's page under Pages and signs nobody in` | `Dock.test.tsx` | Four links; no handler called |
| `shows My page and Done only while someone is here` | `Dock.test.tsx` | |
| `reads both names while a parent acts for a kid` | `Dock.test.tsx` | "Alex for Fi" |
| `signs a kid in by their face on the wall` | `here.test.tsx` | Tapping Fi posts `POST /session/face` with his id; his face is pressed; Done and My page appear; the address has not changed |
| `a pad opened from one face opens only for that person` | `here.test.tsx` | Tapping Alex opens a pad titled "Alex's PIN" and the request is `{ pin, personId }`; the pad signs that person in with their own PIN, and Jo's PIN typed on Alex's pad is a wrong guess |
| `lets a parent act for a kid without posting anything` | `here.test.tsx` | Alex is here, Fi is tapped: no request; the dock reads "Alex for Fi"; `useHere().forId` is Fi's; the session is still Alex's |
| `ends acting when the parent taps their own face` | `here.test.tsx` | |
| `asks the other parent for their PIN` | `here.test.tsx` | Alex is here, Jo is tapped: a pad titled "Jo's PIN" |
| `asks for a PIN for every face off the wall` | `here.test.tsx` | `deviceKind: 'browser'`: tapping Fi posts nothing and explains |
| `signs out on Done` | `here.test.tsx` | `DELETE /session/pin` is sent and nobody is here |
| `puts the kid back after kid lock borrowed the screen` | `here.test.tsx` | Fi by face, a locked screen, a change, a parent's PIN: after the parent is signed out, `POST /session/face` for Fi is sent again |
| `does not put the kid back after a parent took the screen with the key` | `here.test.tsx` | Fi by face on a screen that is not locked; the key at the top and Alex's PIN; the key again: nobody is here and no `POST /session/face` is sent |
| `treats a parent who came in by the key as here` | `here.test.tsx` | After the key and Alex's PIN: Alex's face is pressed, Done is shown, and tapping Fi's face reads "Alex for Fi" |
| `shows a kid Arrange on their own page at the wall` | `here.test.tsx` | Fi by face; `GET /boards/{key}` for his page then answers `canArrange: true` and the Arrange button is there. The shell decides nothing: the board is read again because signing in refetches everything |
| `runs at once for whoever is here` | `here.test.tsx` | `useAskWho` with Fi here and Fi in the list |
| `asks once when nobody is here, and runs for the face tapped` | `here.test.tsx` | |
| `runs nothing when the question is dismissed` | `here.test.tsx` | |
| Existing | `Screen.test.tsx`, `kidLock.test.tsx`, `ParentButton.test.tsx`, `AdminPage.test.tsx`, `Board.test.tsx` | Pass; `kidLock.test.tsx` and `ParentButton.test.tsx` with no edit |

**Done**

- The tests pass; no face in the dock is a link anywhere in `web/src`.
- `docs/modules.md`, `docs/testing.md` and `docs/visibility.md` are amended; the dock specimen on `/design` shows nobody here, a kid here, and a parent acting for a kid.
- `make check` is green.

---

### P1.15 shared: the idle timer (P4)

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) P4; [06](../architecture/06-people-and-visibility.md) section 2.9; `internal/wire/session.go` (`idleSeconds`, `pinIdleSeconds`, `SettingsInput`); `internal/httpapi/routes_settings.go` (read only); `web/src/modules/admin/AdminPage.tsx`; `web/src/shared/admin/` |
| **Depends on** | P1.14 |
| **Runs with** | The boards and numbers lanes |
| **Owns** | **new** `web/src/shared/board/useIdle.ts`, `useIdle.test.tsx`; the `stay` prop on `Page.tsx`; the idle wiring in `HereHost.tsx`; **new** `web/src/modules/admin/ScreensAdmin.tsx`, `ScreensAdmin.test.tsx`, `useHousehold.ts`; one entry in the `last` list of `AdminPage.tsx` |
| **May append to** | `docs/modules.md` |
| **Must not touch** | `internal/` (the route, the wire type and the `CHECK` exist: `idleSeconds` is 15 to 3600); `useNow.ts` |

**Builds**

1. `useIdle(seconds: number, onIdle: () => void): void`. It restarts on `pointerdown`, `keydown` and `wheel` on the document, and calls `onIdle` once after `seconds` with none of them. It does not start while `seconds` is not a positive number.
2. `HereHost` runs it with `session.idleSeconds`, or `session.pinIdleSeconds` while the page asked to stay long. When it fires and someone is here: acting for a kid ends; a session the shell opened by a face tap or a `PersonGate` is signed out; a session opened another way (the key at the top, `ParentButton`; a `ParentGate` in front of Admin or a parents' action on a tile) is left to the server's own PIN idle time, which is what `ParentButton` promises ("until they tap it again or leave it alone for a while"). With nobody here it does nothing.
3. `Page` takes `stay?: 'long'`. A page that sets it (a review screen someone reads without touching) keeps whoever is here for `pinIdleSeconds`. The page says it; the shell reads it through a small context set by `Page` and read by `HereHost`.
4. Admin has no screen for the household settings on main; nothing in `web/src` calls `GET /settings` or `PUT /settings`. Add a platform section, **Screens** (`path: 'screens'`), with one field: "Seconds before a screen forgets who is here", a whole number from 15 to 3600. `useHousehold.ts` holds the named query hook (`qk.settings`) and the write, `useChange('PUT /settings', ...)`, which sends the three other settings back as they were read. `update-settings` tells `settings.updated` on `settings` and `session`, so the session is read again and the timer follows with no code here. The form is a `Form` from `@/shared/ds`.
5. `docs/modules.md`: the idle time and `stay="long"`.

**Tests** (`useIdle.test.tsx` uses fake timers and says in a comment that it is a test about time)

| Test | Proves |
|---|---|
| `fires after the idle seconds with no touch, and not before` | |
| `starts again on a touch or a key` | |
| `follows a changed number of seconds` | The session answer changes from 90 to 30 |
| `holds for the long time on a page that asks to stay` | `stay="long"` uses `pinIdleSeconds` |
| `ends acting and signs out a face session when it fires` | `DELETE /session/pin` is sent; nobody is here |
| `leaves a parent's own PIN session alone when it fires` | A session opened with the key at the top: acting ends, no `DELETE` |
| `ScreensAdmin.test.tsx`: `changes the idle seconds and keeps the other settings` | `renderAdmin`; `PUT /settings` carries the new number and the timezone, reset weekday and dinner time as read |
| `ScreensAdmin.test.tsx`: `refuses a number outside 15 to 3600` | The form says why and sends nothing |

**Done**

- The tests pass; `docs/modules.md` is amended.
- `make check` is green.

---

### P1.16 exit: every part together, and the list for the wall

| Field | |
|---|---|
| **Inputs** | [08](../architecture/08-shared-platform.md) section 5; [README.md](README.md) sections 8 and 9; [wall-checks.md](wall-checks.md); every step's pull request (what was not verified, what was parked) |
| **Depends on** | P1.1 to P1.15, all merged into `goals/phase-01` |
| **Runs with** | Nothing |
| **Who runs it** | An agent, all of it. The step does not wait for anybody: what only a person at the wall can judge is written into [wall-checks.md](wall-checks.md) for the owner to try whenever they like (round 12). An agent does not stand in for the wall with a browser, a resized window or an emulated screen, and does not fill in what was seen there |
| **Owns** | `web/src/modules/design/PlaygroundPage.tsx`, `PlaygroundPage.test.tsx`; **new** `web/src/modules/design/playgroundThing.tsx` (the made-up widgets and sheet); `web/src/modules/design/module.ts` (widgets and one sheet; no route, so no `Page` in `internal/modules`); the phase 1 section of [wall-checks.md](wall-checks.md); section 7 of this document |
| **May append to** | `docs/catalogue.json` (generated); [../architecture/10-decisions.md](../architecture/10-decisions.md) "Build corrections" |
| **Must not touch** | Any file under `web/src/shared/` or `internal/`. A defect found here goes back to the step that owns the file, as a fix on the phase branch reviewed like a step |

**Builds**

1. On `/design/widgets`, with made-up data only (Alex, Jo, Fi, Wren; a thing called "The camping trip"):
   - the playground board gets a subject, `{ kind: 'design.thing', id: '1' }`, under the key `design.thing.1`;
   - a made-up widget `design.about` with `subject: 'design.thing'`, kept on the board with `keeps`;
   - a `suggests` list of three tiles, one of them already on the board;
   - `startsFrom: 'design.thing.template'`, with the two template actions and a `strip` that removes `design.about`;
   - a made-up widget `design.list`, a `2x3` tile holding a `ScrollList` of forty rows under five headings with the family's faces;
   - a made-up widget `design.counts` holding a `CountStrip` and three `Figure`s;
   - a made-up widget `design.needs` with `needs: ['money']`;
   - a made-up widget `design.who` whose button uses `useAskWho` and then says whose tap it was;
   - a sheet, `design.thing`, that is a `BoardSheet` for the same subject, opened from `design.about`.

   These are specimens in the design module. None is a draft of a later widget, and none says goal.
2. `PlaygroundPage.test.tsx` gains one walk that touches every part in one render (the table below).
3. The list for the wall. The agent completes phase 1's section of [wall-checks.md](wall-checks.md): for each thing a test cannot judge, what to do at the wall and what to look for, on a six by three grid and on an eight by four grid, as four readers (nobody, Fi by face, Alex by PIN, Alex for Fi); plus anything a step's pull request marked "for the wall" (P1.5's check, the eye's long press). It also says how to bring the playground up for the wall from a checkout of the phase branch with its own seeded `DEV_DB`, never the main checkout's database. Then the step goes on: **nothing in this phase, and no later phase, waits for the owner to make the pass.**
4. When the owner has tried the list, what they saw goes in the right-hand column of [README.md](README.md) section 9 and of [wall-checks.md](wall-checks.md), in the owner's words. If it changes an assumption (the starting grid, whether `1x1` is readable, whether the list scrolls well under a finger), the fix is a follow-up step on whichever phase is open then: it corrects [05](../architecture/05-widgets-and-boards.md) and adds a "Build corrections" line. It is not part of P1.16.
5. `make catalogue`.

**Tests**

| Test | Proves |
|---|---|
| `PlaygroundPage.test.tsx`: `shows someone who may arrange a board for one thing, with its kept tile and the square` | Subject, `keeps`, the square, together, with `GET /boards/{key}` answering `canArrange: true`; with false, the tiles and no square |
| `suggests what the page thinks belongs, less what is there` | Two of the three suggestions are offered |
| `saves the layout as the template without the thing's own tile` | `PUT /boards/design.thing.template` lacks `design.about` |
| `opens the thing as a board in a sheet and arranges it there` | `BoardSheet` under the real shell and `SheetHost` |
| `hides every figure on the page from the eye` | The eye, `Figure`, `CountStrip`, `BigNumber` on the basics tiles, together |
| `asks who it is, signs a kid in by face, and runs` | `useAskWho`, `start-face-session`, the dock, together |
| `leaves out the tile that needs a module that is off` | `needs` under the real `RegistryProvider` |
| The existing playground tests | Pass |

**As built**

- The countdown starts at `1x1`: every listed tile at its first size filled six by three and hid the square. Seventeen cells are taken and the square is the eighteenth.
- The sheet `design.thing` holds the same board as the page, `design.thing.1`, with the same tiles, kept tile, suggestions and template. The board's data is in `web/src/modules/design/playgroundBoard.ts`; `playgroundThing.tsx` holds only components (the react-refresh lint), and `module.ts` declares the widgets and the sheet.
- The made-up widgets all have `subject: 'design.thing'`, so they are offered on the playground and on no board the family uses.
- The first test is two, one for `canArrange: true` and one for false (`shows the tiles and no square to someone who may not arrange it`); the `needs` test has its pair, Money on (`shows the tile that needs a module while it is on`).
- Fixed on the way, in files the step was told it may touch: the gallery is titled "Add a widget" as the square says; a suggestion's card is "Add the suggested …"; `Badge` exports `BadgeTone`, which `CountStrip` uses. `docs/modules.md` says the first two.

**Done**

- Every "Done" line of P1.1 to P1.15 still holds on the merged branch.
- Phase 1's section of [wall-checks.md](wall-checks.md) is complete: every question has what to do and what to look for. Its "Seen on the wall" column may still say "Not yet tried".
- The checks of section 6 below pass.
- `make check` is green.

## 5. Shared files in this phase

Single-owner files and the order of their owners. A step later in a row rebases on the earlier one.

| File | Owners, in order | Note |
|---|---|---|
| `web/src/shared/board/boardStore.ts` | P1.2, P1.3 | P1.1 and P1.4 do not edit it |
| `web/src/shared/board/Board.tsx` | P1.1, P1.2, P1.4 | P1.5 reads it only |
| `web/src/shared/board/BoardPage.tsx` | P1.1, P1.2, P1.3, P1.4 | One prop each |
| `web/src/shared/board/ArrangeButton.tsx` | P1.1, P1.3, P1.4 | |
| `web/src/shared/board/TilePicker.tsx` | P1.1, P1.4 | P1.7 must not need it |
| `web/src/shared/board/Board.test.tsx` | P1.1, P1.2, P1.3, P1.4 | Tests are appended; an existing test's assertions are not rewritten |
| `web/src/shared/board/widget.ts` | P1.1, P1.7 | P1.6 does not edit it |
| `web/src/shared/board/catalogue.ts` | P1.1, P1.7 | Why P1.7 waits for P1.1 |
| `web/src/shared/board/registry.ts` | P1.7 | `RegistryProvider.tsx`, `useModuleSwitches.ts`, `ParentButton.tsx`: nobody; they stay as main has them |
| `web/src/shared/board/metric.ts`, `fieldSettings.tsx` (the `follow` field) | P1.6 | |
| `web/src/modules/money/metrics.ts`, `widgets.ts`, `MoneyTiles.tsx`; `web/src/modules/basics/BasicTiles.tsx` | P1.6 | The lines that read a `Metric`, and nothing else |
| `web/src/shared/board/Screen.tsx` | P1.10, P1.14 | P1.10: the eye and the provider. P1.14: the dock's props and `HereHost` |
| `web/src/shared/board/Page.tsx` | P1.14, P1.15 | P1.14 only if a prop type changes; P1.15 adds `stay` |
| `web/src/shared/board/HereHost.tsx` (**new**) | P1.14, P1.15 | |
| `web/src/shared/ds/layout/Sheet.tsx` | P1.5 | |
| `web/src/shared/ds/base/Form.tsx` | P1.11 | |
| `web/src/shared/ds/base/Figure.tsx` (**new**) | P1.10 | P1.9 uses it and does not edit it |
| `web/src/shared/ds/progress/BigNumber.tsx` | P1.10 | |
| `web/src/modules/admin/LogsAdmin.tsx` | P1.10 | One call only |
| `web/src/modules/design/PlaygroundPage.tsx` | P1.16 | No earlier step adds its part to the playground; each uses `/design` or its own test |
| `internal/auth/pinsession.go`, `internal/httpapi/routes_session.go`, `internal/wire/session.go` | P1.12 | |
| `internal/kit/who.go` | P1.13 | |

Generated files ([README.md](README.md) section 5.1): never merged by hand.

| File | Regenerated by |
|---|---|
| `api/openapi.json`, `web/src/lib/routes.ts`, `web/src/lib/wire.ts` | P1.12 only |
| `docs/catalogue.json` | P1.1, P1.7, P1.16 |

Append-only lists ([README.md](README.md) section 5.2): a step adds its own line and keeps both sides in a conflict.

| File | Steps that append |
|---|---|
| `web/src/shared/board/index.ts` | P1.1, P1.5, P1.6 (one type), P1.14 |
| `web/src/shared/ds/index.ts`, `web/src/shared/ds/README.md` | P1.5, P1.8, P1.9, P1.10, P1.11, P1.14 |
| `web/src/modules/design/DesignPage.tsx`, `usage.txt` | P1.8, P1.9, P1.10, P1.11, P1.14 |
| `web/src/shared/ds/base/base.test.tsx` | P1.10, P1.11 |
| `web/src/app/modules.test.ts` | P1.7 |
| `internal/wire/wire_test.go`, `web/src/test/wireFixtures.ts` | P1.12 |
| `docs/modules.md` | P1.1 to P1.5, P1.7, P1.14, P1.15 (section 7 for boards; the dock's section for people) |
| `docs/widgets.md` | P1.1, P1.4, P1.6, P1.7 |
| `docs/testing.md` | P1.10, P1.14 |
| `docs/api.md` | P1.12, P1.13 |
| `docs/visibility.md` | P1.12, P1.14 |
| [wall-checks.md](wall-checks.md) | P1.5, P1.10, P1.16, and any step with something only the wall can judge |
| [../architecture/10-decisions.md](../architecture/10-decisions.md) "Build corrections" | P1.11, P1.13, and any step that corrects a doc |

Nobody in this phase edits: `internal/modules/modules.go`, `web/src/app/modules.ts`, anything under `internal/store/migrations/`, `internal/seed/seed.go`, `internal/home/`, `internal/httpapi/routes_boards.go`.

## 6. Exit check

The phase is done when P1.16 has merged and a reviewer who built none of it has run the following on `goals/phase-01`, rebased on `main`. Nothing in it needs the wall or the owner.

| # | Check | How |
|---|---|---|
| 1 | The gate | `make db-up`, then `make check` |
| 2 | Generated files are fresh | `make types`, `make openapi`, `make catalogue`, then `git status` shows no change |
| 3 | No migration, and one new route | `git diff --stat main...goals/phase-01 -- internal/store/migrations` is empty; `git diff main...goals/phase-01 -- api/openapi.json` shows `start-face-session` added, and nothing else |
| 4 | No goal word was added to a shared file | `git diff main...goals/phase-01 -- web/src/shared web/src/lib internal/kit internal/auth internal/httpapi internal/wire \| grep '^+' \| grep -i 'goal\|container\|track\b\|entry'` prints nothing that is an identifier, prop or test name (a line that deletes one, or a comment example, is allowed by 08 section 8) |
| 5 | `Metric` is free of the old types | The grep in P1.6's "Done" |
| 6 | Nothing outside the phase's files changed | `git diff --stat main...goals/phase-01` lists only files in the "Owns" and "May append to" lists above; in `web/src/modules/goals/` only `goalsStore.ts` and `GoalsPage.test.tsx`, and only deletions |
| 7 | Every part marked "first" in 08, except S1 and S2, exists with its tests | The table of section 1 against the code |
| 8 | Repo docs say what was built | 08 section 7's table, row by row, for the parts of this phase |
| 9 | The list for the wall is written | [wall-checks.md](wall-checks.md) has phase 1's section, every row with what to do and what to look for; section 7 below has the four answers of P1.5's check, each marked tested, read or for the wall |
| 10 | The written walk | The P1.16 pull request says what its tests showed, as which reader (nobody, Fi by face, Alex by PIN, Alex for Fi), and lists what was not verified |

All ten are the reviewer's. The look at `/design/widgets` on the real wall is the owner's, whenever they choose, from [wall-checks.md](wall-checks.md); it does not hold this phase or any later one (round 12). What the owner then asks to change becomes a follow-up step on the phase that is open, or a line in phase 9. The phase's pull request into `main` is opened when the exit check passes; the owner merges it, and nobody else ever does.

## 7. Risks, and what is not verified

| # | Risk or unknown | Where it bites | What the step does |
|---|---|---|---|
| 1 | **A board inside a sheet is unverified on main.** `Sheet` is a full-screen Mantine `Modal`; the gallery and the tile editor are dialogs opened from inside it; the grid sizes itself to the screen. | P1.5, and every later phase's opened thing | P1.5 starts with the check and writes the four answers here. A "no" that cannot be fixed in the sheet's own files stops the step: the fallback changes what the family sees |
| 2 | `MetricReading` is this plan's shape for what main still draws from goal types (`progress`, `status`). Money's own status words and tones are chosen in P1.6. | P1.6; phase 4's published numbers | 08 B6 has the shape. If a later doc needs a field the reading lacks, it is added in a shared step, not in a module |
| 3 | The draft Goals module on main copies a followed number's `progress` and `status` onto a draft goal (`withLinks` in `web/src/modules/goals/goalsStore.ts`). Changing `Metric` forces a deletion there and of the two tests that follow a Money number. | P1.6 | Deletion only; the draft's screens lose "linked to" until phase 4 replaces the module. If more than the link code and those two tests has to change for the module to compile and pass, stop and report |
| 5 | 08 P2 does not list a service token or a proxy sign-in linked to no person among `kit.DoneBy`'s callers; 06 sections 2.8 and 3 refuse both. 08 P5 leaves open whether a proxy sign-in that is linked must also type a PIN before a per-person write. | P1.13; any later write that is somebody's act | Both are refused by the kit as P1.13's table says, and 08 P2 is corrected. A module's rule after `DoneBy` words neither. The PIN question stays open in the pull request and in [../architecture/10-decisions.md](../architecture/10-decisions.md); until it is answered a linked proxy parent passes |
| 6 | A kid with no PIN cannot be here on a phone. This follows from round 11's "a PIN on anything that is not the wall". | P1.12, P1.14 | Built so; `PersonGate` explains it on the screen |
| 7 | The eye's three open calls: shown to everyone, per device, a parent's PIN to release a hold. A hold kept in the browser is lost when the browser is cleared. | P1.10 | Built as 08 D3 says and marked open; a server-kept hold is in phase 9 |
| 8 | The long press may be hard to discover, or fire on a slow tap, on the wall's touch screen. | P1.10 | The 600 ms is a guess; it is a row of [wall-checks.md](wall-checks.md) |
| 9 | Kid lock and a face session. `LockHost` signs the parent out after the borrowed PIN; the kid's session is gone by then. | P1.14 | `HereHost` starts it again on the parent-to-nobody change only. `kidLock.test.tsx` must pass unedited; if it cannot, stop and report |
| 10 | Whether the shell "opened" a session is known only in memory. After a reload a face session looks like any PIN session, so the idle timer leaves it to the server's PIN idle time. | P1.15 | Accepted; the server ends it |
| 11 | The "Calendar visibility with a kid signed in by face" test is specified from 08's wording. The exact rule set-up was not read in `internal/calendar/calendar_test.go`. | P1.12 | The step reads that file and follows its set-up; if Calendar's things cannot be shown to one kid in a test without Google, it writes the same proof against `internal/example` and says so |
| 12 | `ArrangeControls.tsx` is assumed to need no change for a kept tile (it draws remove only when `frame.onRemove` is set, which was read). | P1.2 | Confirms it |
| 13 | The free-cell rule counts the cells of the tiles a board draws. A board whose tiles overflow its grid already scrolls on main; the square is then absent. | P1.4 | Built so; a row of [wall-checks.md](wall-checks.md) |
| 14 | `figures.test.ts` is a coarse source test. It catches a module that formats a number itself; it does not catch a digit typed into a string. | P1.10; every later widget | Later widget tests assert their own hidden form, which is the real guard |
| 15 | Admin has no household-settings screen on main, so "a field in Admin" is a new section. `PUT /settings` takes all four settings. | P1.15 | A new "Screens" section that sends the other three back unchanged |
| 16 | A name here that disagrees with [05](../architecture/05-widgets-and-boards.md) or [06](../architecture/06-people-and-visibility.md) (a widget id, the dock's words, a sentence). The architecture doc wins, except on the two points this plan corrects on purpose: the shape of a reading (risk 2) and the two callers of `kit.DoneBy` that 08 does not list (risk 5). | All steps | The step that finds one fixes this document and adds a "Build corrections" line ([README.md](README.md) section 6.6) |
| 17 | The Mantine part used for the Pages list (a popover or menu) may be one the lint rules keep for the design system's bases. | P1.14 | Use a base from `@/shared/ds` if one fits; otherwise the part is added inside `shared/ds` with a one-line, named suppression and its reason, as `Sheet.tsx` does |

| 18 | Main's key at the top (`ParentButton`) and this phase's faces are two ways for a parent to be here. A parent who types a PIN replaces a kid's face session on that screen. | P1.14 | One state, read from the session; the kid is put back only after kid lock borrowed a locked screen. `ParentButton.test.tsx` must pass unedited; if it cannot, stop and report |
| 19 | `canArrange` knows one board that is a person's: `me.<id>`. Every other key, a board for one thing included (`design.thing.1`, and later a module's own), is the whole family's, so only a parent arranges it and only a parent sees its square. | P1.3, P1.4, P1.5; every later phase's boards | Built on main's rule as it is. Letting a module say a board for one thing belongs to a person would be a change to `canArrange` in `internal/httpapi/routes_boards.go`: a platform step, not in this plan |
| 20 | Nobody has stood at the wall. | The whole phase | By decision (round 12): the list is [wall-checks.md](wall-checks.md), the owner tries it later, fixes are follow-ups |

### P1.5's check: what was seen

Filled in by P1.16 from P1.5's `BoardSheet.test.tsx`, `Sheet.tsx` and `Sheet.module.css`, and P1.16's own playground test (`opens the thing as a board in a sheet and arranges it there`). What is for the wall is rows 1.9 and 1.22 of [wall-checks.md](wall-checks.md).

| Question | Answer | Tested, read in the code, or for the wall |
|---|---|---|
| Stacking | Yes. The gallery and the tile editor open over the sheet and their controls can be pressed while it is open; picking a tile or saving a setting leaves the sheet open (`adds from the gallery inside the sheet`, `sets a tile inside the sheet`, and the playground's walk under the real shell and `SheetHost`). How the layers look is the wall's | Tested; the look for the wall |
| Focus | Yes, after a fix in `Sheet.tsx`: Mantine closed the sheet together with the dialog over it on Escape. The sheet now handles Escape itself and closes only when it is the layer in front; focus returns into the sheet when the dialog closes (`closes only the dialog over it on Escape, and takes focus back`) | Tested |
| The grid's height | Yes as far as the CSS goes: the sheet's content is a column and its body takes `flex: 1` with `min-height: 0`, so a fitted board or a grid of squares is sized to the body, not to the window behind it. jsdom lays nothing out | Read in the code; for the wall |
| Dragging | Probably: `useTileDrag.ts` collects every scrolling ancestor of the board, nearest first, and the page last, so the sheet's own scrolling body is among them. Whether a tile stays under the finger after the sheet has scrolled cannot be shown in jsdom | Read in the code; for the wall |
