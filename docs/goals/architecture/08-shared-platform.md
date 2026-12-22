# 08. The shared platform: what Goals needs that is not Goals

Status: design only. Nothing here is built. Every file cited as existing was opened on the working tree at `2a4d11b`; everything marked **new** does not exist yet. Main moved from `27fb4b5` to `2a4d11b` after this was first written and built some of it; sections 2 and 3 say what main now has, and B3, B4, B6, D4 and P3 changed with it.

## 1. The rule

The owner's rule for this work: anything that belongs to the base system as an agnostic component is built **first**, so modules can rely on it, the way widgets were. A part nobody knew was needed, or one that makes no sense before its first user exists, is overlaid afterwards, but it is still abstracted so every module can use it.

This document lists every part the Goals design needs that is not about goals. For each it says what it is, why it is agnostic, where it lives, what main has today, what is new, its public surface, its tests, who else could use it, and when it is built. Section 6 is the order.

A part is agnostic when it passes all three tests:

1. It can be described without the words goal, container, track or entry.
2. A second module (Chores, Meals, Money, a future Workout) could use it unchanged.
3. Putting it in `web/src/modules/goals` or `internal/goals` would force that second module to import Goals, which the lint rules and `CLAUDE.md` forbid.

S2 fails test 1 on purpose: it is the seam through which a module offers things to Goals, so its names say goal. It is the only part that does, and it passes tests 2 and 3.

Where it lives follows the layering, which is lint-enforced on the web side: `lib` < `shared/ds` < `shared/board` < `modules` < `app`. On the server: `internal/store` and leaf packages, then `internal/home` (seams between modules), then `internal/kit` (helpers every module calls), then `internal/httpapi` (the platform's own routes), then the modules.

Related documents: the model is [02-model.md](02-model.md), the plug-in seam is [04-plugin-seam.md](04-plugin-seam.md), the Goals widgets and boards that use these parts are [05-widgets-and-boards.md](05-widgets-and-boards.md), people and visibility as Goals uses them are [06-people-and-visibility.md](06-people-and-visibility.md), the Goals backend is [07-backend-and-api.md](07-backend-and-api.md), and the phases are [../build/README.md](../build/README.md).

## 2. What main already has, and Goals uses unchanged

None of this is rebuilt. It is listed so no agent builds it twice.

| What | Where on main | Goals' use |
|---|---|---|
| One board engine: `Board`, `BoardPage`, `useBoardLayout`, `ArrangeButton`, `WidgetTile`, `WidgetSlot`, `defineWidget`, `defineSheet`, `defineModule`, the registry | `web/src/shared/board/` (`index.ts` is the one import point) | Every Goals screen is a board; Goals adds no board code |
| Arrangements kept on the server, one per board key, for the whole household | `internal/httpapi/routes_boards.go` (`get-board`, `put-board` and `delete-board`, all at `auth.CapWall`; the two writes `kit.Tells("board.updated", "dashboard")`); `internal/store/boards.go` (`BoardGet`, `BoardPut`, `BoardDelete`); `internal/store/migrations/00003_boards.sql` | A board is any key matching `^[a-z0-9][a-z0-9._-]{0,63}$`, so a board per thing needs no table and no route |
| Who may arrange a board, as one rule on the server | `canArrange` and `mayArrange` in `internal/httpapi/routes_boards.go`: a parent any board; a person their own page, `me.<id>`, unless a parent has locked it (`people.board_locked`, `00028_people_board_locked.sql`; Admin, People, "Can arrange their own page"); nobody else. `GET /boards/{key}` answers `canArrange` (`wire.Board`), read as `layout.canArrange` (`boardStore.ts`); `ArrangeButton` draws nothing without it and asks for no PIN; the writes answer 403 to anyone else. `docs/visibility.md`, "Whose board it is" | Every Goals board is the whole family's by this rule (its key is not `me.<id>`), so a parent arranges it. Goals adds no rule of its own |
| A parent says they are at the wall | `ParentButton.tsx`, the key in the shell's tools (`Screen.tsx`): a parent's PIN makes the screen theirs until they tap it again or the PIN idles out | How a parent comes to see what is for the parents on the wall; P3 adds the faces beside it |
| A grid of squares per board, 4 to 8 across and 2 to 4 down, saved with the board | `web/src/shared/board/boardStore.ts` (`BoardGrid`, `gridLimits`), `GridPicker.tsx`; `00024_board_grid.sql` | Starting grids for Goals boards |
| A starting arrangement shown until a parent arranges | `defaults` on `useBoardLayout` and `BoardPage`; `isArranged` on the saved board | Preseeded boards |
| A board that is one person's | `personId` on `BoardPage`, `Board` and `Frame` (`frame.ts`); `isPersonal` on a widget (`widget.ts`) | The general form is part B1 |
| A board whose tiles follow its data | `follows` in `useBoardLayout` (`boardStore.ts`) | Not used by Goals; left exactly as it is |
| A board with Arrange left out | Nothing on main: `isFixed` on `BoardPage` was removed when a person's page became theirs to arrange | A put-away thing's board needs it; B3 brings `isFixed` back as the page's own say |
| Three kinds of widget, settings as fields, gallery previews | `widget.ts` (`useChoices`, `isRepeatable`, `preview`, `Preview`, `fields`), `fieldSettings.tsx`, `TilePicker.tsx`, `TilePreview.tsx`, `TileEditor.tsx` | Every Goals widget declares these |
| Tiles a parent fills in: note, countdown, number, progress | `web/src/modules/basics/` | Goals builds none of these again; it publishes numbers they follow |
| A number a tile follows, fetched from its module's server | `metric.ts` (`Metric`; `MetricSource`: a query key and an async `read`), `useFollowed.ts` (`useFollowable`, `useFollowed`), `Module.metrics` in `module.ts`; Money's is `GET /money/budget` (`web/src/modules/money/metrics.ts`) | Goals publishes the same way; what is left to change is part B6 |
| Sheets opened by id from any screen | `sheet.ts`, `useOpenSheet.ts`, `SheetHost` in `Screen.tsx`; `Sheet` in `web/src/shared/ds/layout/Sheet.tsx` | The opened goal; extended by part B5 |
| Who sees what, as one rule on the server | `internal/home/visible.go` (`Thing`, `Visibles`), `internal/kit/sight.go` (`Sees`, `SeesAs`, `Sight.Can`), `internal/store/visibility.go`, `internal/httpapi/routes_visibility.go`, `docs/visibility.md` | Every container and goal is a `home.Thing` |
| A module's pages as things | `Page` and `Module.Pages` in `internal/modules/modules.go` (`PageThings`, `PagesFor`); `pages` on `wire.Module`; `GET /modules` sends a reader only the pages they may open; `RegistryProvider.tsx` (`asSaid`) and `useModuleSwitches.ts` (`useModulesSaid`) build the dock and the router from that; `TestThePagesMatchTheFrontend` holds the list equal to the manifests through `docs/catalogue.json` | Goals' three pages are already listed (`goals.page`, `goals.page.year`, `goals.page.reset`). A Goals step that adds, removes or renames a route changes `Pages` in the same change; no Goals page gates itself |
| Whose a thing is | `internal/kit/who.go` (`Actor`, `ActFor`, `OnlyOwner`, `IsOwner`) | Extended by part P2 |
| Sessions: a device (`wall` or `browser`), a PIN session on a device, SSO, a service token; three capabilities | `internal/auth/` (`pinsession.go`: `StartPIN`, `OpenPinSession`, `openPinSessionTx`, `EndPinSession`); `internal/httpapi/routes_session.go`; `internal/wire/session.go` (`deviceKind`, `canAdmin`, `idleSeconds`, `pinIdleSeconds`) | Extended by part P1 |
| Kid lock | Platform middleware and `lib/api.ts`; `web/src/shared/board/LockHost.tsx`, `LockButton.tsx`, `kidLock.test.tsx` | Goals does nothing for it |
| A parent's PIN asked from a control | `ParentGate.tsx`, `useAskParent.tsx`, `ParentOnly.tsx` (the first two are not exported from `index.ts`) | Exported by part B8 |
| "Which of you?" | `WhoDialog`, `FacePicker`, `PinPad`, `PersonAvatar` in `web/src/shared/ds/people/` | Used by part P3 |
| Module switches and module settings | `internal/modules/modules.go` (`Registry.Enabled`, `Switch`), `internal/store/modules.go`, `internal/kit/settings.go`; `useModuleSwitches.ts` (exported), `useModuleSettings.ts` (not exported) | Parts B7 and B8 |
| Integrations, OAuth, sync jobs, the log, notices | `internal/home/integrations.go`, `internal/kit/connect.go`, `oauth.go`, `sync.go`, `record.go`, `notices.go` | Used by plug-ins, see [09-plugins.md](09-plugins.md) |
| Plain drawings | `web/src/shared/ds/progress/`: `Ring`, `PaceBar`, `Segments`, `MarkRow`, `Countdown`, `Ladder`, `BigNumber`, `Trend`; `TickRow` in `tasks/` | Goals drawings are built from these |
| Small things a browser keeps between visits | `web/src/lib/remembered.ts` (`remembered`, `remember`) | Part D3 |
| A playground board | `/design/widgets` in `web/src/modules/design/` | Every shared part and every widget is tried here |

## 3. The parts

Ids are stable and are how the build phases refer to a part: **B** board engine, **D** design system, **P** people and session, **S** server and seams, **R** retirement.

Each part ends with **When**: `first` (before any Goals work that uses it), `alongside` (in the same phase as its first Goals user, as its own change), or `later` (overlaid after Goals works without it).

### B1. A board for one thing (the subject)

- **What.** A board may have a subject, `{ kind, id }`: the one thing it is for. The board's key carries it (`<module>.<kind>.<id>`), every widget on the board is told it, and a widget may declare the kind of thing it shows so that the gallery offers it only on a board for one.
- **Why agnostic.** Main already has the special case (`personId`, `isPersonal`). The next board for one thing will be a meal plan's week, a trip, a kid's chore chart or a Workout plan, none of them Goals'.
- **Where.** `web/src/shared/board/` (`frame.ts`, `Board.tsx`, `BoardPage.tsx`, `ArrangeButton.tsx`, `TilePicker.tsx`, `TilePreview.tsx`, `TileEditor.tsx`, `widget.ts`, `catalogue.ts`).
- **On main.** `Frame.personId`, `personId` on `Board` and `BoardPage`, `isPersonal` on a widget. No general subject.
- **New.** `subject` beside `personId` everywhere `personId` is taken today; `Frame.subject`; `subject?: string` on a widget spec (the kind it is for); the catalogue lists it. `personId` and `isPersonal` keep working and mean `subject.kind === 'person'`. Scope comes from the board, never from a tile setting: the same widget on a board with no subject is about everything live. A module that deletes its thing removes that thing's board with `store.BoardDelete`, which exists. No table, no route.
- **Surface (sketch).**

  ```ts
  export interface BoardSubject { kind: string; id: string }   // kind: 'person' | '<module>.<noun>'
  // Board, BoardPage, ArrangeButton, TilePicker, TileEditor, TilePreview: subject?: BoardSubject
  // Frame: subject?: BoardSubject
  // defineWidget({ ..., subject: 'goals.container' })  -> offered only on a board whose subject has that kind
  ```
- **Tests.** `Board.test.tsx`: a board with a subject hands it to every widget's frame, in the gallery's and the editor's pictures too; today's `personId` boards draw as before; an `isPersonal` widget is offered only where the subject is a person; a widget with `subject: 'design.thing'` only on a board for one. `docs/catalogue.json` shows the kind for a widget that has one.
- **Other users.** Me (a person's day), Meals (a week), Chores (a person's chart), Workout (a plan).
- **When.** `first`. Every Goals board but the main one is a board for one thing.

### B2. A tile a board always keeps

- **What.** A short list of placements a board must always carry. A kept tile can be moved and resized, and both are stored; it cannot be removed.
- **Why agnostic.** "A parent cannot arrange this away" is a guarantee only the engine can give. A person's page in any module wants the same thing for its one essential tile.
- **Where.** `web/src/shared/board/` (`boardStore.ts`, `BoardPage.tsx`, `Board.tsx`, `ArrangeControls.tsx`).
- **On main.** `follows` fixes the whole set of tiles; nothing fixes one tile on an otherwise free board. (`web/src/modules/goals/KeptTile.tsx` on main is unrelated: it is a count of hidden goals and is deleted, see R1.)
- **New.** `keeps?: readonly Placement[]` on `useBoardLayout` and `BoardPage`. A kept placement missing from a stored arrangement is put first. `remove` does nothing for it, and its frame has no `onRemove`. `follows` is untouched.
- **Surface.** `useBoardLayout(key, { defaults, keeps, grid })`; `<BoardPage keeps={...} />`.
- **Tests.** The kept tile draws on a board never arranged, on one whose stored arrangement lacks it, and after every other tile is removed; move and resize survive a reload; no remove control is offered; a board that uses `follows` behaves exactly as on main.
- **Other users.** Any module with a board for one thing.
- **When.** `first`.

### B3. Suggestions for a board, and the "Add a widget" square

- **What.** Two things. A board may be given `suggests`: placements the page thinks belong on it, settings included, shown as the first group of the gallery ("Suggested for this page") less whatever is already on the board. And after the last tile the board draws one dashed square with a plus and "Add a widget" that opens the gallery.
- **Why agnostic.** The owner asked for it "to make it obvious that you can do this", for Goals boards and for the main wall, and Today is not Goals'. It is the only thing on any board that says the board can be changed.
- **Where.** `web/src/shared/board/` (`Board.tsx`, `BoardPage.tsx`, `ArrangeButton.tsx`, `TilePicker.tsx`).
- **On main.** `TilePicker` groups the gallery by module; it has no suggested group. Adding a tile is reachable only after pressing Arrange, and Arrange is drawn only when the server says whoever is at the screen may arrange the board (`layout.canArrange`). `BoardPage` has no `isFixed`.
- **New.** `suggests?: readonly Placement[]` on `Board`, `BoardPage` and `ArrangeButton`; the first gallery group; the square; `isFixed?: boolean` on `Board` and `BoardPage`, the page's own say that nobody arranges this board (no Arrange, no square), whatever the server answers. The square is shown **without pressing Arrange**, to **whoever may arrange the board** (`layout.canArrange`, the server's answer: a parent on any board, a person on their own page unless a parent has locked it), on a board that is not `isFixed`, does not use `follows`, is not on a kid-locked screen, and has a free cell (on a grid: fewer cells taken than the grid holds; with no grid: always). Nobody else sees a square or a gap where it would be. It is never stored as a placement. Picking a tile calls `layout.add`, which saves as arranging does.
- **Surface.** `<BoardPage suggests={...} />`; no new export.
- **Tests.** `Board.test.tsx`: when the board's answer says `canArrange` and there is a free cell the square is after the last tile and opens the gallery; suggestions come first with the settings given, leave out what is on the board, and the group is absent when nothing is left; when the answer says no (nobody signed in, a kid on a board that is not their page), on a full grid, a kid-locked screen or `isFixed`, there is no square; a board given no `suggests` has the square and main's gallery.
- **Other users.** Today, Me, Money, every module's first page.
- **When.** `first`.

### B4. A board that starts from another board (templates)

- **What.** A board with no arrangement of its own may start from the stored arrangement of a named template board before it falls back to `defaults`. Beside Arrange, two actions: save this arrangement as the template, and put this board back to its start.
- **Why agnostic.** This is how thirty boards of one kind stay alike, and how a plug-in's template brings "its own starting dashboard" ([04-plugin-seam.md](04-plugin-seam.md)): a Marathon goal from a Workout module starts on a board that mixes goal tiles with that module's tiles. A meal plan per week or a chart per kid has the same need. The alternative, a hook and a pure function inside Goals, would be copied by the next module.
- **Where.** `web/src/shared/board/` (`boardStore.ts`, `ArrangeButton.tsx`). A template is an ordinary board under an ordinary key; the server needs nothing.
- **On main.** `defaults` only. `DELETE /boards/{key}` puts a board back to its start.
- **New.** `startsFrom?: string` on `useBoardLayout` and `BoardPage`: read order is this board's stored arrangement, then the template board's stored arrangement with `rewrite` applied, then `defaults`. `rewrite?: (template: readonly Placement[]) => readonly Placement[]` lets the page put this board's own thing into the template's subject-bound tiles. `template?: { label: string; strip: (items) => items }` on `ArrangeButton` adds "Use this layout for every ..." (one `put-board` to the template key, with the tiles that name this one thing stripped) and "Back to the starting layout" (`delete-board` for this board). The first is drawn only when the template board's own `canArrange` is true: a template is an ordinary family board, which the server lets only a parent write.
- **Surface.**

  ```ts
  useBoardLayout(key, { defaults, keeps, startsFrom: 'goals.type.running', rewrite })
  ```
- **Tests.** A board with nothing stored and a stored template draws the template; one with its own arrangement keeps it; saving as the template sends one `put-board` to the template key without the stripped tiles; "Back to the starting layout" sends `delete-board` and the board follows the template again; with no template stored it draws `defaults`.
- **Other users.** Workout plans, weekly meal boards, per-kid chore charts.
- **When.** `first`. It changes `boardStore.ts` in the same place as B2, and the plug-in seam's templates are designed against it.

### B5. A sheet that holds a board

- **What.** A full-screen sheet whose body is a board with Arrange, the gallery and the tile editor working inside it.
- **Why agnostic.** A sheet is how one module opens another module's thing without importing it. Any module whose opened thing is worth arranging (a recipe, a trip, a workout plan) wants the same composition, and it must be written once.
- **Where.** `web/src/shared/board/BoardSheet.tsx` (**new**), over `Sheet` in `web/src/shared/ds/layout/Sheet.tsx`.
- **On main.** `Sheet` takes `title`, `lead`, `aside` and `children`; it has no slot for header actions. Boards are drawn only as pages (`BoardPage`, or `Page` + `Board` + `useBoardLayout` as `web/src/modules/goals/GoalsPage.tsx` composes them; `MoneyPage` is a plain `BoardPage` now). **Not verified:** that `Board`, `TilePicker` and `TileEditor` behave inside a `Sheet` (stacking, focus, the grid's height). This part starts with that check.
- **New.** An `actions` slot on `Sheet`; `BoardSheet`, which is to a sheet what `BoardPage` is to a page.
- **Surface.**

  ```ts
  <BoardSheet isOpen onClose title lead aside
              board="goals.goal.12" subject={{ kind: 'goals.goal', id: '12' }}
              defaults keeps suggests startsFrom grid />
  ```
- **Tests.** `renderUi`: a `BoardSheet` draws its defaults; someone the server says may arrange does so, adds from the gallery and edits a tile's settings without leaving the sheet; closing the sheet while arranging leaves arranging; the kept tile offers no remove.
- **Other users.** Meals (a recipe), Calendar (a trip), Workout (a plan).
- **When.** `first`, because it carries the one unverified assumption in the board lane.

### B6. Published numbers, fetched, that name no goal type

- **What.** A module publishes numbers a tile can follow. They are fetched from the module's server, as whoever is at the screen, and a number is plain data that names no goal type.
- **Why agnostic.** Goals is the second publisher after Money, and `basics` draws whatever is published. A published number that is typed as a goal's progress would make every publisher and every tile import a goal type from the design system.
- **Where.** `web/src/shared/board/` (`metric.ts`, the `follow` field of `fieldSettings.tsx`); `web/src/modules/money/metrics.ts`; `web/src/modules/basics/BasicTiles.tsx`.
- **On main.** The fetching half is built (between `27fb4b5` and `2a4d11b`). `Module.metrics?: MetricSource` is `{ queryKey, read: () => Promise<readonly Metric[]> }`; the registry lists the sources; `useFollowable(isWanted)` fetches them with `useQueries` when something first asks, and again when the module tells of a change, because the key starts with the module's id. Nothing in the browser decides who sees a number: `Metric.isParentsOnly` and `Frame.isParentsBoard` are gone, the module's endpoint asks `kit.Sees`, and a tile linked to a number its reader is not sent shows what was typed in. The catalogue says `hasMetrics` and names no number. What is not done: `Metric extends GoalLinkOption` and carries `progress: GoalProgress` and `status: GoalStatusName` from `shared/ds`; the `follow` field narrows by `types`.
- **New.** `Metric` stops extending a goal type from `shared/ds` (see R1) and owns its fields: `group` for `place`, `kind` for `type` (the module's own word: Money's are `pot` and `limit`), and a `reading: MetricReading` for `progress`, `status` and `history`. The `follow` field's `types` becomes `kinds`. `MetricSource`, `Module.metrics`, `useFollowable`, `useFollowed`, the registry and the catalogue stay as main has them.
- **Surface.**

  ```ts
  export interface MetricReading { percent: number; big: string; small: string;
                                   status?: { tone: 'plain' | 'good' | 'attention' | 'urgent'; label: string };
                                   history?: readonly TrendPoint[] }
  export interface Metric { id: string; name: string; group: string; kind: string; reading: MetricReading }
  export interface MetricSource { queryKey: readonly unknown[]; read: () => Promise<readonly Metric[]> }   // main's, unchanged
  defineModule({ ..., metrics: goalMetrics })   // a MetricSource whose kinds are 'goal' and 'container'
  const followed = useFollowed(id);   // followed?.reading; undefined while loading or when the reader is not sent it
  ```
- **Tests.** `registry.test.ts`, the playground's linked-tile tests and Money's page tests pass unedited: "Progress" and "A number" still link to the budget categories `GET /money/budget` sends and read the same words; a `follow` field narrowed by kind offers only that kind; Money's readings are tested by themselves.
- **Other users.** Money (already), Chores (stars, jobs done), Workout (miles), Meals.
- **When.** `first`.

### B7. A widget, a type or a template that needs another module on

- **What.** A declared dependency: "this needs module X on". What needs a module that is off is not offered, and what was already made is paused with its history kept.
- **Why agnostic.** The owner's general rule: "each module is somewhat independent and turning on allows me to do more goal types". A board tile that reads two modules, a calendar layer, a chore that pays into a money pot: each needs the same gate, and none should check a switch by hand (`CLAUDE.md`: a service never checks its own switch).
- **Where.** Web: `web/src/shared/board/` (`widget.ts`, `registry.ts`, `TilePicker.tsx`, `catalogue.ts`). Server: `internal/kit` (**new** file), reading `internal/modules` through `home.Deps`.
- **On main.** A placed widget whose own module is off is skipped and kept in the layout (`Board.tsx`). Jobs rest while their module is off (`Registry.whileOn`). `Registry.Enabled(ctx, id)` exists, but nothing in `internal/kit` or `home.Deps` lets one module ask whether another is on.
- **New.** Web: `needs?: readonly string[]` on a widget spec; the registry leaves such a widget out of the gallery and off the board while any needed module is off, keeping the placement, exactly as it does for the widget's own module. It is about the switch only: a needed module that is on but whose page a parent keeps from this reader (main's `pages`) still counts as on. Server: `kit.ModuleOn(ctx, d home.Deps, id string) (bool, error)`. The answer is carried as a small interface on `home.Sources`: `home.Sources` gains `Modules`, an interface in `internal/home`, `Modules interface { Enabled(ctx context.Context, id string) (bool, error) }`; `connect` in `internal/modules` sets it to the registry (`Src.Modules = r`), because `Deps` is copied by value before the registry exists and `Src` is the one shared pointer. `kit.ModuleOn` reads it, and with none set every module is on. The seam's job uses it to pause and resume the goals of a module that is off; listing only live offers is `home.LiveGoalOffers` and needs nothing new ([04-plugin-seam.md](04-plugin-seam.md), section 7).
- **Tests.** Web: a widget with `needs: ['money']` is absent from the gallery and skipped on a board with Money off, back in place with Money on. Server: `ModuleOn` follows `PUT /modules/{id}` with no restart; a core module is always on.
- **Other users.** Any cross-module tile; Calendar layers; rewards.
- **When.** Web half `first`. Server half `alongside` the seam in Goals (pause and resume), its first caller, as its own change.

### B8. Exports a module needs

- **What.** `useModuleSettings`, `useSaveModuleSettings` and `useAskParent` exported from `web/src/shared/board/index.ts`.
- **Why agnostic.** They exist and are generic; `index.ts` is the only import point a module may use.
- **On main.** `useModuleSettings.ts` and `useAskParent.tsx` exist; neither is exported.
- **Tests.** Existing (`useModuleSettings.test.tsx`).
- **When.** `first`. One line each, in whichever board change lands first.

### D1. `ScrollList`: a list that scrolls inside a tile

- **What.** Rows under group headings, any number of them, scrolling inside one tile. A row is faces, a name, a badge, a few words and an optional control. A heading may be a link. The list's own heading stays put and says how many rows there are; a fade at the bottom edge shows while there is more.
- **Why agnostic.** Nothing on main scrolls inside a tile (`Tile.module.css` sets no overflow; only `TileGrid.module.css` scrolls, for the whole board). The rules for touch are set once: `overflow-y: auto` with `min-height: 0`, `overscroll-behavior: contain` so the board behind does not move, `touch-action: pan-y`, contents `inert` while arranging, a tile dragged only by its grip.
- **Where.** `web/src/shared/ds/layout/ScrollList.tsx` (**new**), exported from `shared/ds/index.ts`, listed in `shared/ds/README.md`.
- **Surface.**

  ```ts
  <ScrollList label="Everything in here" count={14} resetKey={hereKey}
              groups={[{ heading, href?, rows: [{ id, people, name, badge?, words?, control? }] }]} />
  ```
  It takes tones and owners, never a colour. A changed `resetKey` returns it to the top.
- **Tests.** `renderUi`: every row is in the document and reachable by keyboard; the region has a label and says how many rows it holds; a heading given a link is one; a changed `resetKey` puts it at the top. `/design` shows forty rows under five headings.
- **Other users.** Chores (all jobs), Meals (a grocery list), Calendar (coming up), Money (transactions).
- **When.** `first`. How it scrolls under a finger is on the list for the wall (section 5).

### D2. `CountStrip`: counts by tone

- **What.** Several counts drawn as one strip, each segment a tone, with the words beside it.
- **Why agnostic.** `Segments` (`web/src/shared/ds/progress/Segments.tsx`) fills one count in one colour. A roll-up of anything by status (jobs done, late and open; meals planned and not) is the same drawing.
- **Where.** `web/src/shared/ds/progress/CountStrip.tsx` (**new**).
- **Surface.** `<CountStrip counts={[{ tone: 'good', count: 5, label: 'on track' }, ...]} />`.
- **Tests.** `renderUi`: each count is read out with its label; a zero count draws no segment; `/design` specimen.
- **Other users.** Chores, Meals, System health.
- **When.** `first`.

### D3. `Figure` and the hide-numbers eye

- **What.** An eye button at the top of every wall screen. A tap shows or hides every figure on that screen. A long press holds the screen hidden: the hold survives sign-out and reloads until a long press again. While hidden, each `Figure` draws a mark of the same width in place of its digits and a drawing keeps its shape with no numbers on it. It is screen-only and **not a protection**: the numbers are in the browser. What protects a thing is who may see it.
- **Why agnostic.** A signed-in parent at the kitchen wall has money and goal figures on screen. One switch, written once, is what any module with a figure on a tile needs for visitors in the room.
- **Where.** `web/src/shared/ds/base/Figure.tsx` and a context `NumbersHiddenContext` in `shared/ds` (**new**; the context lives in the design system so `Figure` can read it without importing upward, as `TileFrameContext` does). `useNumbersHidden()` and the eye in the shell's tools, beside `SchemeToggle` and `LockButton` in `web/src/shared/board/Screen.tsx`. The hold is kept with `remember('numbersHidden', ...)` from `web/src/lib/remembered.ts`.
- **On main.** No `Figure`, no eye. `Screen.tsx` draws `SchemeToggle` and `LockButton` as the shell's tools.
- **New.** `Figure`; the context; `useNumbersHidden(): { isHidden, isHeld, toggle, hold, release }`; the eye. A tap-hidden screen shows again when the session ends; a held one does not. Nothing is sent, nothing is fetched differently, nothing is dropped from the cache. The control's hint says "Hides the numbers on this screen. They are still here." "Per screen" is read as per device, kept in this browser, with no migration. Decisions made here and open to the owner: the eye is shown to everyone, since every reader has figures; releasing a hold asks for a parent through `useAskParent`. If a hold must survive a cleared browser it becomes a column on `devices` with a platform migration; that is not planned.
- **Surface.** `<Figure value="1,250" />` or `<Figure>{text}</Figure>`; drawings take `isNumbersHidden` from the context themselves.
- **Tests.** `renderUi`: pressed, every `Figure` shows its mark and no request is made; it is shown again after sign-out; held by long press it is still hidden after sign-out and after a remount; a second long press, with a parent's PIN, releases it. A lint or source test holds that modules draw amounts through `Figure`.
- **Other users.** Money, rewards, any tile with a count that could be private.
- **When.** `first`. Every Goals widget test asserts its hidden form, so `Figure` must exist before the first widget.

### D4. "More for parents · PIN"

- **What.** A quiet line, or a tile-sized form of it, shown to a reader who is not a parent when a list or board left something out for them. It carries no count and no names. Tapping it asks for a parent's PIN and the screen is read again as that parent: the same act, through the same `useAskParent`, as the key at the top of the wall.
- **Why agnostic.** It is a property of the platform's visibility rule, not of goals: Calendar feeds and Money already hide things from the wall the same way. No blur and no placeholder data: `docs/visibility.md` forbids a screen hiding what the server sent, so nothing about the hidden things is sent at all.
- **Where.** Server: `internal/kit/sight.go`. Wire: one boolean on a module's list answer. Web: `MoreForParents` in `web/src/shared/ds/people/` (**new**, presentational) and its wiring to `useAskParent` in `web/src/shared/board/`.
- **On main.** `Sight.Can` answers yes or no and remembers nothing. `docs/visibility.md` says a viewer "learns nothing about what they were not shown", and since `2a4d11b` its section "A parent at the wall" says of the wall with nobody signed in that "nothing says there is more": the key at the top (`ParentButton`) is how a parent says they are there. **This part disagrees with that sentence on purpose** (the owner confirmed the hint in round 11, before main wrote it). It is listed as open in [10-decisions.md](10-decisions.md): either the line stays and `docs/visibility.md` is amended, or the key at the top is enough and D4 is dropped. **Settled in P3.2:** the line stays and `docs/visibility.md` is amended.
- **New.** `Sight` records whether any `Can` call answered no during the request; `sight.Kept() bool` reports it. A module copies it to `isMoreForParents` on its list wire type. This sends one bit, "there is more", and nothing else; `docs/visibility.md` is amended to say so. The owner confirmed the hint. Built in P3.2: `Sight` carries one private shared flag, created in `SeesAs` for a reader who is not a parent and nil for a parent. `Can` sets it on every no. `Kept()` reads it, and is false for a parent and for `Sight{}`. The owner settled the open point: the line stays and `docs/visibility.md` is amended.
- **Surface.**

  ```go
  sight, _ := kit.Sees(ctx, db)
  ... sight.Can(open, chain...) ...
  out.IsMoreForParents = sight.Kept()
  ```
  ```ts
  <MoreForParents />            // inside a ScrollList footer or as a 1x1 tile body
  ```
- **Tests.** `internal/kit`: `Kept` is false for a parent whatever is asked, false when every `Can` answered yes, true after one no. Web: the line is absent for a parent and when the flag is false; tapping it opens the parent PIN pad, and after the right PIN the list is read again and the line is gone. A test holds that no count and no name is in the answer.
- **Other users.** Calendar, Money, Chores.
- **When.** `alongside` the Goals read API and its first list widget, as its own shared change. Goals works without it; nothing is designed around it.

### D5. Plain progress parts: exports and reshaping

- **What.** The presentational drawings Goals composes: `Ring`, `PaceBar`, `Segments` and `Countdown` stay as they are; `MarkRow` gains two states, `caughtUp` and `leftOut`, each told apart from `done` and `open` without relying on colour alone; `Trend` gains a real-value mode and a date axis; `Ladder` takes a window of steps; `StepList` is new. All are exported from `shared/ds/index.ts` (`Ring`, `PaceBar`, `Segments`, `MarkRow`, `Countdown`, `Ladder` and `BigNumber` already are; `Trend` exports only its point type, `TrendPoint`; `StepList` is new).
- **Why agnostic.** They take plain props and name no goal. `basics` already draws with `Ring` and `BigNumber`.
- **Where.** `web/src/shared/ds/progress/`.
- **Tests.** `renderUi` specimens; with numbers hidden, axis labels are marks.
- **Other users.** `basics`, Money, Chores, Workout.
- **When.** `alongside` the first group of Goals widgets. What each drawing must take is only known when the goal tile is drawn; the rule that holds from the start is that nothing in `shared/ds` imports a wire type or names a goal.

### D6. A many-choice field for `Form`

- **What.** A `Form` field of `kind: 'choices'` that fills a list of strings from its `options` (`{ value, label, group? }`). One pressable row per option, as the `people` field draws a face, inside a group named by the label; options sharing a `group` sit under its heading, ungrouped ones first; a long list scrolls inside a bounded height. Required means at least one. It writes only values among its options, so a stored value no longer offered is dropped on the next change; with no options it says "Nothing to choose from yet."
- **Why agnostic.** [04](04-plugin-seam.md) section 11 needs it for what an offer lets a parent pick; any form that picks several of a list (rooms, kinds of job) is the same field. It names nothing but values and labels.
- **Where.** `web/src/shared/ds/base/Form.tsx`; the field kind is listed in `shared/ds/README.md`, "Adding a field kind".
- **Tests.** `renderUi` in `base/base.test.tsx`: several picked under their groups; required with none; every choice by keyboard; a value no longer offered is dropped; no options. `/design` shows it in the Form specimen.
- **Other users.** Any add or edit that picks several of a list.
- **When.** `first` (step P1.11). Searching within a long list is parked.

### P1. Who is here: a session for a tapped face

- **What.** Tapping a face says "this is me". For a person with no PIN it starts a real, short session on the server at once; for a person with a PIN it asks for the PIN. Either way the server answers that person as themselves, so what they see (`kit.Sees`), what is written down as theirs (`kit.Actor`) and when it ends are one mechanism.
- **Why agnostic.** `kit.Sees` knows a kid only as a signed-in person with the kid role. Without a session, something shown to one named kid can never be seen by that kid at the wall; that is already true of a calendar feed on main. Chores and rewards record who did a thing the same way.
- **Where.** `internal/auth/pinsession.go`, `credentials.go`; `internal/httpapi/routes_session.go`; `internal/wire/session.go`.
- **On main.** `start-pin-session` (`POST /session/pin`, `auth.CapWall`, `kit.EvenLocked()`, `kit.Quiet`), `end-pin-session`, `OpenPinSession` and `openPinSessionTx`. `SetPIN`'s doc comment says it "signs them out everywhere". On main a PIN is optional for everyone: a parent may have none (`MayChangeCredentials`, `ClearPIN` in `internal/auth/credentials.go`). The seed gives PINs to the parents only. A device's kind is `wall` or `browser`.
- **New.** `POST /api/v1/session/face` (`start-face-session`, body `{ personId }`, `auth.CapWall`, `kit.EvenLocked()`, `kit.Quiet("who a screen is changes nothing another screen shows")`) calling **new** `auth.Service.StartFace(ctx, deviceID, personID)`, which opens a session through `openPinSessionTx`: the same `pin_sessions` row, the same `hd_pin` cookie, one session per screen. It is refused with a sentence for a person who has a PIN ("Type your PIN."), for a parent ("A parent needs a PIN."), for a person who is not active, for a browser that is not enrolled, and **for a device whose kind is not `wall`** (P5). A parent always needs a PIN to be here: that is the owner's rule, and this refusal is what enforces it; nothing else on main does. The principal is a PIN principal with the kid role, so nothing that reads a signed-in kid changes: no new kind, no new capability, no migration. Giving a person a PIN must end that person's open sessions; main's `SetPIN` says it does, and a test holds it for a face session.
- **Tests.** `internal/auth` and `internal/httpapi`, on the seeded family: a kid with no PIN on an enrolled wall gets a session and `GET /session` says so; it ends a parent's session open there; each refusal above answers its sentence; it works on a kid-locked screen and a write from it there still answers 423; giving the kid a PIN ends the session; Calendar's visibility test passes with a kid signed in this way; `TestEveryOperationHasACapability` passes.
- **Other users.** Chores, rewards, Calendar, Me.
- **When.** `first`. It needs nothing and can run beside the board lane.

### P2. `kit.DoneBy`: who did it, and who entered it

- **What.** One helper that answers, for a write that is somebody's act: the person it is for, and the person who entered it.
- **Why agnostic.** `kit.ActFor` says the wall with nobody signed in may act for anyone. A tick that must be somebody's (a logged run, a chore that earns stars) needs the stricter answer, once.
- **Where.** `internal/kit/who.go`, beside `Actor` and `ActFor`.
- **New.**

  ```go
  // DoneBy answers who to write down for something personID is said to have done.
  // A signed-in parent may name anyone; a signed-in kid is themselves whoever is named;
  // a screen with nobody signed in is refused with "Tap your face first."
  // A service token is refused (`home.ErrForbidden`): there is no person to write down.
  // A proxy sign-in linked to no person is refused with "Link this sign-in to a person in Admin to log."
  func DoneBy(ctx context.Context, people PeopleReader, personID int64) (doneBy, enteredBy int64, err error)
  ```
  The person is a field of the write that needs it. There is no header that says who is here.
- **Tests.** `internal/kit/who_test.go`: the kid for a signed-in kid whoever is named; whoever a signed-in parent names, with the parent as who entered it; a refusal for a bare screen; a refusal for a service token at every scope and for a sign-in linked to no person.
- **Other users.** Chores ticks, rewards, to-dos (S4).
- **When.** `first`, in tandem with P1. It depends on nothing.

### P3. The shell: `useHere`, the dock, acting for a kid, `useAskWho`

- **What.** The web side of who is here.
  - A face says who you are and nothing else. The dock's faces stop being links.
  - Beside the faces: **Pages** (always; one link per person, changes nobody), **My page** (only while someone is here), **Done** (ends being here).
  - A parent who is here taps a kid's face and **acts for** that kid with no further PIN until Done, the idle time, or a tap on their own face. The session stays the parent's; acting is the screen's state, sent as the person with each write. The dock reads "Alex for Finn".
  - A parent is never another parent without that parent's PIN.
  - A kid with no PIN who taps another such kid's face becomes that kid; no PIN exists to stop it. Kid lock or giving kids PINs is what stops it.
  - With nobody here, a control that needs a person asks "Who is it?" with `WhoDialog`; tapping a face there is the same act as in the dock.
- **Why agnostic.** The dock, the faces and the session belong to the shell. A module never handles who is here; it asks.
- **Where.** `web/src/shared/ds/layout/Dock.tsx`, `WallScreen.tsx` (presentational: handed who is here, what a tap does and where pages are); `web/src/shared/board/` (`useSession.ts`, `Screen.tsx`, `Page.tsx`, **new** `useHere.ts`, `useAskWho.tsx`, `PersonGate.tsx`).
- **On main.** A face is a `Link` to `/me/<id>` or to `faces.href(id)`; the dock says "Tap your face"; `DockFaces` has `href`, `label`, `activeId`. `ParentGate` always sends `parentOnly: true`; nothing asks for anybody's PIN. `useStartPin` signs in and refetches everything. `ParentButton`, the key in the shell's tools, is how a parent is at the wall today: a parent's PIN, the screen is theirs with every page and every category, the key again signs them out. `docs/visibility.md` lists as not done: a kid arranging their own page at the wall, and anything on the screen that says which child is there.
- **New.** `useStartFace` beside `useStartPin`; `PersonGate` (the PIN pad for a named person, which is `ParentGate` without `parentOnly`); `useHere(): { person, actingFor, isMe(id), say(id), done() }`; `useAskWho(purpose, { personIds, isParentNeeded }): { ask(run), dialog }`; the three dock buttons; `DockFaces.href` and `label` now feed "My page" and "Pages". The shell ends a session a face tap opened and leaves alone one it did not open. After kid lock has borrowed a locked screen for a parent's PIN, the shell starts the kid's session again. `ParentButton` is kept as it is: a parent who came in by the key is here exactly as one who tapped their face (the session says who), and the key's sign-out and Done are the same act. With a kid here by their face, the two lines `docs/visibility.md` lists as not done are done: the server already answers a signed-in kid as themselves, so they arrange their own page at the wall (unless locked), and the dock says who is here.
- **Tests.** `Dock.test.tsx`, `Screen.test.tsx` and new tests in `shared/board`: no face is a link; a kid's tap posts `start-face-session`, rings the face, shows Done and My page, changes no address; Pages lists everyone and signs nobody in; a parent's face opens a pad titled with their name; a parent here taps a kid's face and nothing is posted, the dock reads both names and the server session is still the parent's; the other parent's face asks for that parent's PIN; `useAskWho` runs at once when whoever is here is in its list and otherwise asks once. `kidLock.test.tsx` and Admin behind `ParentOnly` still pass.
- **Other users.** Every module with a per-person act: Chores, rewards, Me, Meals.
- **When.** `first`, after P1 and P2.

### P4. The idle timer

- **What.** `useIdle(seconds, onIdle)`, driven by pointer and key events, ending being here after the screen's idle seconds.
- **Why agnostic.** A module may not read the clock (lint-enforced), and no client idle timer exists.
- **Where.** `web/src/shared/board/useIdle.ts` (**new**); a field in Admin for the idle seconds, saved through the `PUT /settings` that exists.
- **On main.** `session.idleSeconds` (the device's or the household's) and `pinIdleSeconds` are sent; nothing in `web/src` reads them. `Page` has no way to ask for a longer stay. A parent's PIN session, however it was opened, idles out on the server after `pinIdleSeconds`.
- **New.** `useIdle`; `stay="long"` on `Page`, which keeps whoever is here for `pinIdleSeconds` (a review screen). When it fires the ring goes, acting for a kid ends, and a session a face tap opened is signed out.
- **Tests.** Fires after the idle seconds with no touch and not before; a changed Admin value changes when; `stay="long"` holds. This is one of the tests that measures time and says so.
- **Other users.** The whole shell.
- **When.** `first`, with P3.

### P5. A PIN on anything that is not the wall

- **What.** The no-PIN face tap is the wall's alone. On any other device, being here as a person takes that person's PIN.
- **Why agnostic.** It is a rule about devices and sessions; no module knows what device it is on.
- **Where.** `internal/auth` (`StartFace` refuses a `browser` device), `internal/kit/who.go`, the shell (`useHere` offers no one-tap face when `session.deviceKind !== 'wall'`).
- **On main.** `devices.kind` is `wall` or `browser`, sent as `deviceKind`. `start-pin-session` answers 403 to an SSO or token caller: a PIN only works on an enrolled screen.
- **New.** The refusal in `StartFace`; the shell's branch. A consequence: a kid with no PIN cannot be here on a phone. A parent signed in through the proxy is still a parent for reading and managing (main's rule), and `kit.DoneBy` accepts them as themselves only when the sign-in is linked to a person. **Open:** whether a proxy sign-in must also type a PIN before a per-person write. Main cannot start a PIN session for a proxy caller, so requiring it means enrolling the phone as a `browser` device. The owner's wider idea, full sign-in on every non-wall device, is parked and not designed.
- **Tests.** `start-face-session` on a `browser` device answers its sentence; on a `browser` device the dock shows a pad for every face.
- **When.** `first`, as part of P1 and P3.

### S1. `internal/quantity`: one value in thousandths

- **What.** A leaf package for a value in whole thousandths: a count, a distance, a weight, an amount. `Quantity int64`, `Scale`, `Whole`, `Parse`, `Format`, `FloorTo`, `CeilTo`, `MulDiv`, `CmpProducts`, `Reveal`. It has no `String`, and its `LogValue` prints `[amount]`, so a value cannot reach a log or an error by accident.
- **Why agnostic.** Money's tables already count in thousandths (`*_milli`). The plug-in seam passes values between modules through `internal/home`, and a seam type cannot live in a module. Chores (stars), Workout (miles, weights) and Meals (quantities) count the same way.
- **Where.** `internal/quantity/` (**new**; it imports nothing of this module). Web: `web/src/lib/quantity.ts` (**new**): parse and format thousandths for display and for a typed amount, so no module divides by 1000 by hand. No such helper exists in `web/src/lib` or `web/src/shared` today.
- **Surface.** The Go surface is in [03-scoring.md](03-scoring.md) and the kernel design it summarises. Web: `formatQuantity(milli, decimals)`, `parseQuantity(text, decimals)`.
- **Tests.** Table tests: `Parse` refuses a fourth decimal place, an exponent, a currency sign; `Format` rounds half away from zero; `MulDiv` and `CmpProducts` do not overflow; one tick is 1000 and 3.2 is 3200. Web: the same table, shared as fixtures.
- **Other users.** Money, Chores, Workout, Meals, `home` seam types.
- **When.** `first`. The scoring kernel imports it.

### S2. The plug-in seam's home

- **What.** The interfaces through which a module offers things that can become goals, answers values for them, and brings templates. Their shape is [04-plugin-seam.md](04-plugin-seam.md); this entry records only where they live and why.
- **Why agnostic.** A seam between modules is in `internal/home`, found by type assertion in `internal/modules` (`Registry.connect`), exactly as `TodoSource`, `DateContributor` and `Visibles` are. Goals never imports another module and never reads its tables. On the web, what a module offers reaches the Goals form through the server, and a template's starting board is plain placements naming widgets by id (B4). The seam's own names are the one exception to "no goal word in a shared identifier" (section 8): `home.GoalOffer...` in `internal/home`, `goalOffers` and `goalTemplates` in `web/src/shared/board` exist to say what a module offers to Goals.
- **Where.** `internal/home/` (**new** file), `internal/modules/modules.go` (a branch in `connect`), `docs/api.md` section 7.
- **On main.** No such interface. `docs/modules.md` reserves the name `MetricSource` for it. Money has tables and a sync, and nothing that answers another module.
- **Tests.** `internal/modules/modules_test.go` finds a fake offering service; a module that is off offers nothing (B7).
- **Other users.** Money (built now), Chores and Workout (sketches in [09-plugins.md](09-plugins.md)).
- **When.** `first`, after S1 and in tandem with the scoring kernel: it is the early step round 11 added, and Money proves it. Its declarations need only `internal/quantity`. It is not needed by the board lane or the people lane.

### S3. `kit.Show`: a new thing's first rule, in the transaction that makes it

- **What.** `kit.Show(ctx, tx, thing, audience, personIDs)` writes a thing's first visibility rule inside the transaction that creates the thing, so it is never seen by the wrong reader between two requests.
- **Why agnostic.** The rules table is the platform's. Any create form that asks "Who sees it" needs this. It writes and does not read, so "a module never reads a rule" stands. Changing a rule afterwards stays Admin's `put-visibility`.
- **Where.** `internal/kit/sight.go`; **new** `VisibilityPutTx` in `internal/store/visibility.go` beside `VisibilityPut`.
- **On main.** `VisibilityPut(ctx, rule)` outside any transaction; no kit call that writes a rule.
- **Tests.** A thing made with "parents only" is absent from a device's list in a read made between the create and anything else; a failed create leaves no rule.
- **Other users.** Calendar feeds, Money accounts, Meals plans.
- **When.** `alongside` Goals create and edit, as its own change. The read API and every widget work without it, because a thing with no rule falls back to its `Open`.

### S4. A to-do that needs to know who ticked it

- **What.** `home.Todo.NeedsPerson` and `OwnerIDs` (people it belongs to equally), `isPersonNeeded` and `ownerIds` on the wire to-do; the platform's two to-do routes take an optional `personId` and hand it to the source through `SetDone`; a source whose to-do needs a person reads it through `kit.DoneBy`.
- **Why agnostic.** The to-do list is the platform's (`internal/httpapi/routes_todos.go`, `internal/home/todos.go`), and Chores has the same need for a job that earns stars.
- **On main.** The to-do routes take a date and no person. Me and Today draw to-dos from a sample store, so the screen half cannot land until that list reads the API.
- **Tests.** A to-do with the flag ticked from a bare screen is refused with the "tap your face" sentence; a parent ticks it for a named kid; a to-do without the flag ticks as today.
- **Other users.** Chores, rewards.
- **When.** `later`: overlaid when Goals sends its asks to the to-do list. Goals logs from its own tiles without it.

### S5. Starting tiles on another module's board

- **What.** Two goal tiles added by id to Today's starting arrangement, and a `suggests` list for Today. A wall that has been arranged is not touched.
- **Why listed.** Today is another module (`web/src/modules/today/TodayPage.tsx` holds its `defaults`). It names widgets by id string and imports nothing. It is the pattern for any module adding to another's starting board.
- **When.** `alongside` the preseeded Goals boards. It needs B3.

### R1. Retiring the old goals sample contract

- **What.** Removing what main drafted for goals in shared and platform files, so nothing agnostic names a goal.
  - Server: `home.GoalSource` and its types (`GoalSlice`, `GoalChip`, `PillarGoals`, `GoalCheckin`), `Sources.Goals`, `wire.GoalSlice` and its drawing types in `internal/wire/shared.go`, the platform's `quick-log-goal` route and `toWireGoalSlice` in `internal/httpapi/routes_todos.go`, and the stub methods on `internal/goals/service.go`.
  - Web: `GoalCard`, `GoalStatus`, `GoalDrawing`, `GoalForm`, `GoalSettings`, `GoalSheet`, `GroupList`, `goalProgress.ts` and `goalTypes.ts` leave `web/src/shared/ds/progress/` and `shared/ds/index.ts`; those still wanted move into the Goals module and the rest are deleted. `metric.ts` stops importing `GoalLinkOption`, `GoalProgress`, `GoalStatusName` from `shared/ds` (B6).
  - The module's own sample store and fixtures (`goalsStore.ts`, `goalsFixtures.ts`, `KeptTile.tsx`, `YearTile.tsx` and the rest) are Goals' business, see [05-widgets-and-boards.md](05-widgets-and-boards.md).
- **Why agnostic.** These are platform and design-system files. Per the owner's standing instruction there is no backward compatibility: they are replaced and deleted outright.
- **Tests.** No reference to the removed names remains in Go, `wire.ts`, `routes.ts` or `wireFixtures.ts`; `quick-log-goal` is gone from `api/openapi.json`; `internal/modules/modules_test.go` still finds the goals to-do source and the date contributors. `make types`, `make openapi`, `make check`.
- **When.** Two halves. The `Metric` decoupling goes `first`, inside B6. The server contract and the design-system goal parts go `alongside`: the server half in the change after the Goals read API answers (the platform route calls the stub until then), the design-system half with the first group of Goals widgets.

## 4. Candidates considered and not made platform parts

| Candidate | Verdict | Reason |
|---|---|---|
| An audit trail of edits to entries | Stays in Goals; a kit form is `later` | The platform's log (`kit.Record`, `GET /logs`) already records every API write with who made it, and keeps two weeks. "Every edit recorded" for an entry is data that undo and history read, so it is rows beside the entries ([02-model.md](02-model.md)). It is designed with plain columns (what it was, what it became, who, when) so that if Chores ticks need the same record it can be lifted into a kit helper without changing its shape. One user is not enough to abstract from. |
| "A fed entry may supersede a matching hand entry" | Seam rule, not a platform part | It is a rule of how Goals takes values from a plug-in; it lives in [04-plugin-seam.md](04-plugin-seam.md). |
| Tile bodies for a note, a countdown, a number, a streak, a short list | Struck | `basics` has the first three as whole widgets; a streak or short list is a few lines over `BigNumber`, `MarkRow`, `TickRow` and `PersonAvatar`. |
| A row budget or "this page is full" | Struck | Main's grid says how many rows show; a board past its grid scrolls. Defaults fit one screen. |
| Explicit grid positions and empty cells | Struck | Would change `board_items`, `TileGrid`, `useTileDrag` and every module's board; nothing asked for needs an empty cell. |
| The server storing or placing a starting arrangement | Struck | The page works it out; B4 covers shared layouts with ordinary boards. |
| Widgets owned by the platform | Struck | Main's answer stands: the engine is `shared/board`, tiles any parent fills in are `basics`, and a widget over one module's data is that module's. |
| A new kind of principal for a tapped face, or a header that says who is here | Struck | P1's session is main's own; the person is a field of the write (P2). |
| A capability for "any signed-in person" | Struck | A rule function in the module is what `docs/building-a-module.md` prescribes; P2 is the shared half. |
| Withholding amounts on the server; a value on or off per thing | Struck; the second is the owner's "one day" | Whoever may see a thing sees its values. D3 is screen-only. |
| A blurred placeholder for hidden things | Struck | It would send hidden data to the screen (D4). |
| Sealing columns or unlocking the database with a code | Not Goals' | Issue #16. |
| Calendar leaving out a switched-off module's dates | Not Goals' | Issue #7. |
| Sample PINs for kids in the platform seed | Struck | PINs are optional for kids; `internal/seed/seed.go` is unchanged. |
| Changes to `kit.Sees` | Struck, except D4's `Kept` | Goals asks it as it is, for every reader. |

## 5. What only the wall can judge

Some things only a person at the real wall can judge. They are collected in one list, [../build/wall-checks.md](../build/wall-checks.md), for the owner to try on `/design/widgets` whenever they choose. **The list blocks nothing** (round 12): the "built first" group ends when its tests pass, Goals widgets are sized on the assumptions below, and what the owner then finds becomes a follow-up. For the shared parts the list asks:

- A board on six by three and on eight by four is read from across the room, a `1x1` tile's title and status included.
- A tile is moved and resized by finger.
- A `2x3` `ScrollList` of forty rows is moved by a finger without the board moving behind it, at its end as well, on a board that itself scrolls; it is picked up by its grip without scrolling.
- The "Add a widget" square is noticed and reachable.
- A long press on the eye is discoverable and does not fire on a normal tap.

What is seen is written into [../build/wall-checks.md](../build/wall-checks.md) and [../build/README.md](../build/README.md) section 9: the grid Goals boards start on (six by three is the assumption), whether `1x1` is big enough, and whether the list scrolls well under a finger. This is a single read-only pass by the owner, not a harness, and no agent stands in for it.

## 6. The order

Three lanes have no dependency on each other and can be built in tandem: **boards** (B, D), **people** (P), **values** (S1, S2). Within a lane the order below holds.

```
boards:  B8 -> B1 -> B2 -> B4 -> B3 -> B5        D1, D2, D3 in parallel with all of it
         B6 (with R1's Metric half) in parallel   B7 web half in parallel
people:  P1 (+P5) | P2 -> P3 -> P4               (`|`: in tandem)
values:  S1 -> S2 (in tandem with the scoring kernel, Goals') -> the seam in Goals (+B7 server half) -> Money plug-in
                                    the list for the wall (section 5) is written last and waits for nobody
```

### Built first

Before any Goals screen, widget or route that uses them. Each is its own reviewable change with `make check` green.

| # | Part | Lane | Depends on |
|---|---|---|---|
| 1 | S1 `internal/quantity` and `lib/quantity.ts` | values | nothing |
| 2 | B8 exports | boards | nothing |
| 3 | B1 board subject | boards | nothing |
| 4 | B2 kept tile | boards | B1 |
| 5 | B4 a board that starts from another board | boards | B2 (same file) |
| 6 | B3 suggestions and the "Add a widget" square | boards | B1 |
| 7 | B5 a sheet that holds a board | boards | B1 to B4 |
| 8 | B6 what main left: `Metric` names no goal type (R1's `Metric` half) | boards | nothing |
| 9 | B7 web half: `needs` on a widget | boards | nothing |
| 10 | D1 `ScrollList` | boards | nothing |
| 11 | D2 `CountStrip` | boards | nothing |
| 12 | D3 `Figure` and the eye | boards | nothing |
| 13 | P1 face session, with P5's device rule | people | nothing |
| 14 | P2 `kit.DoneBy` | people | nothing |
| 15 | P3 `useHere`, the dock, acting for a kid, `useAskWho` | people | P1, P2 |
| 16 | P4 idle timer and the Admin field | people | P3 |
| 17 | S2 the plug-in seam in `internal/home` | values | S1 |
| 18 | The list for the wall, written into `build/wall-checks.md`; the owner's pass is later and blocks nothing | boards | 3 to 12 |
| 19 | D6 the many-choice field for `Form` | boards | nothing |

### Built alongside

In the same phase as the first Goals work that uses it, as a separate shared change reviewed by itself.

| Part | Lands with | Why not first |
|---|---|---|
| B7 server half: `kit.ModuleOn` | The seam in Goals (pause and resume), its first caller | Its only caller is the seam |
| D4 "More for parents · PIN" | The Goals read API and the first list widget | It needs a real list that leaves something out to be tested end to end |
| D5 progress parts reshaped and exported | The first group of Goals widgets | What each drawing takes is only known when the goal tile is drawn |
| R1 server half | The change after the Goals read API | The platform's old route calls the stub until then |
| R1 design-system half | The first group of Goals widgets | The parts move at the moment their replacements exist |
| S3 `kit.Show` | Goals create and edit | Nothing before a create form needs to write a rule |
| S5 Today's starting tiles | The preseeded Goals boards | The widgets it names must exist |

### Overlay later

After Goals works without it. Each is still built as a platform part, never inside Goals.

| Part | Trigger |
|---|---|
| S4 a to-do that needs a person | Goals sends its asks to the to-do list; the screen half when Me reads `GET /todos` |
| A kit helper for a record of edits | A second module needs an edit history (section 4) |
| A hold on hidden numbers kept on the server (`devices` column) | Only if the browser-kept hold proves too easy to lose (D3) |
| A PIN required of a proxy sign-in, or full sign-in on every non-wall device | The owner decides it (P5) |
| A value on or off per thing, beside who sees it | The owner's "one day"; `Figure` already has the mark to draw |
| A second `audience` for "may change" in the visibility rule | Listed in `docs/visibility.md` as not done yet; grants for a kid to change their own thing would use it |

## 7. Repo docs each part amends

A shared part is not done until the scheme it changes says so, in the same change.

| Doc | Parts |
|---|---|
| `docs/modules.md` | B1, B2, B3, B4, B5, B7, P3 (what a face does), R1 |
| `docs/widgets.md` | B1 (a widget for one kind of thing), B3, B6 ("Linking a tile to data": `kinds`, `group`, a reading; main has already rewritten the rest), B7 |
| `docs/visibility.md` | P1 (a kid "who has signed in" includes one whose face was tapped, and what that does and does not prove; that such a kid arranges their own page at the wall), P3 (a parent's own face beside the key; remove "A kid arranging at the wall" and "A child at the wall" from what it does not do yet), D4 (the one bit, and the sentence "nothing says there is more"), S3; remove "Goals keep their own parents-only switch" from what it does not do yet |
| `docs/api.md` | P1 (the session routes), S2 (section 7), S4 |
| `web/src/shared/ds/README.md` | D1, D2, D3, D4, D5, D6, R1 |
| `docs/catalogue.json` (`make catalogue`) | B1, B7 |
| `docs/testing.md` | P3 (how a test says who is here), D3 (asserting the hidden form) |

## 8. Rules for an agent building a shared part

- A shared part is its own change. It never rides inside a Goals change.
- It names no goal: no goal word in an identifier, a comment example may use one. The one exception is the seam's own names (S2: `home.GoalOffer...` in `internal/home`, `goalOffers` and `goalTemplates` in `web/src/shared/board`), which exist to say what a module offers to Goals.
- It is tried on `/design` or `/design/widgets` with made-up data (Alex, Jo, Finn, Wren) before a Goals widget uses it.
- It keeps the layering: `shared/ds` imports nothing from `shared/board`; `shared/board` imports no module; nothing in `internal/kit` or `internal/home` imports a module.
- No part here adds a migration. If one turns out to need one, it takes the next free number in the one sequence, and the Goals migrations, which start at `00029` (main ends at `00028`), move up; say so in the change.
- No part here decides who may arrange a board or who may open a page. Both are the server's answers on main (`canArrange` on `GET /boards/{key}`; `pages` on `GET /modules`), and a part draws them.
- Everything else is `CLAUDE.md`: `make check` green, `make types` and `make openapi` after a wire or route change, `make catalogue` after a manifest change.
