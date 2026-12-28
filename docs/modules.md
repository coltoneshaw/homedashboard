# Modules and boards: architecture and build plan

Draft 1, 2026-12-14. How the dashboard becomes pluggable: what a module is, what a board is, what every tile gets from its container, and the order to build it in. It sits beside `plan.md`, which says what the product does; this says how the pieces fit.

## 1. The system in one paragraph

Every wall screen is a **board**. A board is an ordered list of **tiles**. Each tile hosts one **widget**, and a widget is contributed by a **module** (calendar, goals, meals, money). The **shell** supplies what no module owns: the theme, the session, the dock, notifications. Modules never import each other; they meet through typed contracts.

## 2. Decided (interview, 2026-12-14)

The 22 December answers supersede this table where they differ: parent-made boards are in for the 28th (not later), and "time to leave" is the first interrupting alert, ahead of the doorbell. See `plan.md` and `requirements.md`.

| Question | Answer |
|---|---|
| Baseline | Keep the Foundation backend and `shared/ds`; refactor both into modules |
| Pluggable | Every module works like a plugin, in this repo, one registry, switchable in Admin, one binary. No code from outside is loaded while running (section 11) |
| Boards | The whole wall runs on the board engine |
| Arranging | A parent arranges any board; a person arranges their own page unless a parent has locked it. Saved on the server and synced |
| Devices | One layout per board that reflows: a grid on the wall, stacked on a phone |
| New boards | Module boards first. Boards are stored as data so parent-made boards need no redesign. Superseded 22 December: a parent can make, name and remove their own boards for the 28th |
| Notifications | Roll-up to dock and faces, urgency levels, interrupting alerts, push to phones |
| Themes | One whole-system theme with light and dark. Each person keeps their own color. No per-board presets, no module accents, no parent-chosen tile colors |

Deferred: what "urgent" looks like. Which interrupting alert is first is now decided: "time to leave" before a calendar event, then the doorbell.

## 3. Vocabulary

| Word | Meaning | Where it lives |
|---|---|---|
| Kit | Tokens, theme, `Tile`, `TileGrid`, `Sheet` and generic parts. Takes data, knows no domain | `web/src/shared/ds` |
| Tile | The container. Owns the outside of every area on a board | `shared/ds/layout/Tile.tsx` |
| Widget | One thing a module can put in a tile: a definition plus a component | `modules/<x>/widgets` |
| Board | An ordered list of placed widgets, each with a size and settings | stored on the server |
| Sheet | The full-screen version of a widget | `modules/<x>/sheets` |
| Module | A manifest that bundles widgets, sheets, a board, admin pages and notification types | `modules/<x>/module.ts` |
| Shell | Header, dock, theme, session, sheet host, notification host | `web/src/app` |
| Contract | A typed seam one module offers and others use without importing it | `shared/board/contracts` |

## 4. Layers

```
app/           the shell and the one list of modules
modules/<x>/   manifest, widgets, sheets, hooks, domain UI
shared/board/  the engine: Board, WidgetTile, Arrange mode, sheet host, notifications, contracts
shared/ds/     the kit
lib/           API client, query keys, generated wire types
```

A layer imports only from below it. A module never imports another module. Both rules are lint-enforced, as the current `lib < shared < modules < app` rule is. `web/src/features` was renamed `modules`.

Domain parts leave the kit: `DinnerBlock`, `MealWeek`, `GoalCard`, `GoalSheet`, `SpinWheel` and their like move into the module that owns them. What stays in `shared/ds` is what two modules could both use: `Tile`, `TickRow`, `Segments`, `Ring`, `Ladder`, `PaceBar`, `Countdown`, `PersonAvatar`, `Notice`.

## 5. The container contract

A widget supplies content and declarations. The container does everything else, identically on every tile.

| Concern | The widget declares | The container does |
|---|---|---|
| Identity | A label and an optional hint | Draws the label row |
| Size | The shapes it supports | Assigns one, tells the widget which, scales the contents |
| Color | Who owns it (a person, the family, nobody) and its emphasis (lead, normal, quiet) | Picks the tone from the theme. A widget never names a color |
| State | Its query | Loading, empty, error and locked-behind-PIN all draw the same `Notice`. A connection that is off is not a tile state: see section 7 |
| Notification | Which notification types are its own | The coral dot, with count and level |
| Open | A sheet or a route | The expand button |
| Actions | A list: label, icon, what it runs, whether it needs a parent | Buttons or a menu; asks for the PIN when needed |
| Modes | Nothing | Arrange mode and Read to me replace taps |

`Tile` stays a pure kit component with plain props. `WidgetTile` in `shared/board` is `Tile` bound to the engine: it reads the size and mode from the board, takes a query and renders its states, and maps owner and emphasis to a tone.

```tsx
export const dinnerTonight = defineWidget({
  id: 'meals.dinnerTonight',
  name: 'Dinner tonight',
  sizes: ['2x1', '2x2', '1x1'], // width by height in cells; the first is the default
  emphasis: 'lead',
  notifications: ['meals.toBuy'],
  open: { sheet: 'meals.recipe' },
  settings: noSettings,
  Component: ({ size }) => (
    <WidgetTile label="Dinner tonight" query={useDinnerTonight()}>
      {(dinner) => <DinnerBody dinner={dinner} size={size} />}
    </WidgetTile>
  ),
});
```

**Settings.** A widget with settings gives a `parse(unknown)` that returns valid settings or its defaults, so a stale or hand-written blob can never crash a tile, and a panel the container shows in Arrange mode.

**Entity tiles.** One widget type can be placed many times. `goals.goal` carries `{ goalId, display }`, which is how a goals board offers a ring, a ladder, a trend or a countdown from one definition. Creating a goal places its tile on the board it was made on.

**Expand, not tap.** A tile keeps its explicit expand button. The whole tile is not a tap target, because tick rows and buttons live inside tiles.

## 6. Sizes and layout

- A size is width by height in grid cells. A widget lists the shapes it supports.
- The wall grid is six columns. Rows either divide the screen (`fit`, for a screen that never scrolls) or use a fixed unit and scroll (`unit`).
- Parents arrange once. Tiles keep their order; on a narrower screen the column count drops, spans clamp, and a phone is one column.
- A tile can begin a new row: New row in the arrange bar, offered on a fitted board (`FIT_QUERY`) for any tile but the first and never on a fixed grid. It is saved with the tile (`isRowStart` on the board item, set through `setRowStart` in the board store); on the first tile it means nothing and is saved as false. The board is then drawn in stretches: the tile goes under every tile before it and nothing after it moves up into the room left (`packPlaces` in `shared/ds/layout/boardFit.ts`), and the pager counts rows the same way. In Arrange only, a dashed "Row ends" box fills the rest of the last row of each stretch, one row high (`rowEnds`). A board with a row start turns off two things that would undo the break: a tile's claim on the free cell under it (`claimRows`, so every tile keeps its size) and, at rest, the planner that reorders and resizes tiles to fit (`planBoard`), so the board after Done is the one the parent arranged. The "Move here" slot for a picked tile is not drawn on such a board either.
- On a board of pages (a fitted board that scrolls a page at a time), a tile no taller than a page never crosses a page's edge: it starts the next page instead (`packPlaces` with `stride`).
- The approved Today layout maps onto six by three exactly: everyone's day 2x3, dinner 2x1, the week's dinners 1x1, up for grabs 1x1, four person cards 1x1 each, the week ahead 4x1.

## 7. Boards

- Stored as rows: `boards` (key, scope, grid) and `board_items` (position, widget id, width, height, settings). Sizes are `CHECK`ed in the schema.
- A module ships a default layout in code. It is used until a parent changes the board.
- Scope is the household or a person. Each person has their own layout, seeded from a kid or an adult template.
- Who may arrange is the server's rule (`canArrange` in `internal/httpapi/routes_boards.go`): a parent, any board; a person, their own page (`me.<id>`) unless a parent has locked it; nobody else, and not a wall nobody is signed in at. Saving publishes on the existing event bus, so every open screen redraws.
- A placed widget whose module is switched off, or no longer exists, is skipped on the wall and shown as removable in Arrange mode.
- A widget may need other modules on: `needsModules: ['money']` on `defineWidget`. While any of them is switched off the registry leaves it out, so it is not in the gallery and a placed tile is skipped, with its place kept and nothing saved; it is back where it was when the module is on again. It is about the switch only: a module whose page a parent keeps from this reader is still on. A widget does not need its own module, and every id it needs is a module in `app/modules.ts` (`app/modules.test.ts`). The catalogue lists `needsModules` as `needs` for a widget that has any.
- A widget can declare the outside systems it reads (`needs`, the keys of `home.Integration`). While every one is off or not set up (state `planned`, `needs_setup` or `needs_connecting`) it is left out of the gallery and skipped on the wall by the same path, and its `board_items` row is kept, so it returns in the same place when a connection turns on. `ready`, `connected` and `failing` count as on: a failing one keeps its widgets and the tile shows the error notice. The wall reads the state from `GET /integrations/states`, which is the list Admin reads (`GET /integrations`, parents only) cut to key, name and state so any reader may have it; the registry refetches it on the `integrations` topic, so there is no reload. A page on which every widget is hidden shows one `Notice` saying what to connect, with "Open Connections" for a parent only; a kid or a locked wall is only told a parent can connect it.
- A module page that is a board names it on its route (`board: { key, defaults }`), and each widget says what it reads (`reads`): the platform then fetches the boards behind the dock before they are opened (`docs/widgets.md`, "What a tile reads").
- A guided flow such as the Sunday reset is a locked board: it has a layout, but no Arrange mode.
- A board may be for one thing: its subject, `{ kind, id }` (`BoardSubject`), where kind is `'person'` or `'<module>.<noun>'`. A page gives it with `subject` on `BoardPage` (or `Board` and `ArrangeButton`), and every tile on the board, in the gallery and in the tile editor reads it from `useFrame().subject`. `personId={3}` is short for `subject={{ kind: 'person', id: '3' }}`, and on such a board `useFrame().personId` is set as well.
- A board for one thing has a key of its own for that thing: `<module>.<kind>.<id>`, such as `design.thing.7`, and one person's is `me.<id>`. The key must match the server's `^[a-z0-9][a-z0-9._-]{0,63}$`, so an id that is not already lowercase letters, digits, `.`, `_` or `-` is not put in a key.
- What a tile on such a board is about comes from the board, never from a tile setting: the same widget on a board with no subject is about everything that is live, and decides for itself what to show.
- A module that deletes a thing removes that thing's board in the same change, with `BoardDelete` (`internal/store/boards.go`), so no arrangement is left for a thing that has gone.
- A board may keep tiles: `keeps` on `BoardPage` (or `useBoardLayout`) lists placements it always carries, such as the one tile a board for one thing cannot do without. A kept tile can be moved and resized like any other, and both are stored; it has no remove control and `layout.remove` does nothing for it (`layout.isKept`). One missing from the arrangement in force (the defaults, or a stored arrangement made before it was kept) is drawn first, in the order `keeps` lists them, and nothing is saved for that: the next change someone who may arrange makes saves the whole board, kept tiles included. A board that uses `follows` ignores `keeps`.
- A board may add tiles for things made after it was last saved: `added` on `useBoardLayout` lists placements each with the moment its thing was made (RFC3339). On an arranged board, one made after `Board.savedAt` (strictly later) that is not on it yet is drawn after the saved tiles; one made before was left off on purpose and stays off. While this screen holds a change of its own, nothing is added: that change is the whole board as drawn, and the server's next answer brings the new `savedAt`. Nothing is saved for an added tile until someone arranges, and every save sends the board as drawn, added tiles included. A board nobody has arranged shows `defaults` and ignores `added`. `isGone` says a saved tile's thing has gone (a goal closed or deleted): that tile is not drawn and the next save leaves it out. The Goals page uses both.
- A board may start from another: `startsFrom` on `BoardPage` (or `useBoardLayout`) names a template board, which is an ordinary board under an ordinary key (`design.things`), stored, read and arranged like any other; the server knows nothing of templates. A board takes, in order: what this screen holds for it, its own stored arrangement, the template's stored arrangement on the template's grid, then its `defaults`; `keeps` is applied to whichever it took. `rewrite` puts the board's own thing into the template's tiles. The first change made on a board saves the whole list under its own key, and from then on a change to the template no longer moves it. A board given no `startsFrom` asks for no template.
- With `template={{ label, strip }}` as well, arranging adds two actions, each asked once more before it is done. "Use this layout for every {label}" saves this board's tiles, less what `strip` takes out (any tile that names this board's own thing), and its grid, as the template: one `PUT /boards/{key}` to the template's key, shown only when the template's own `GET /boards/{key}` says `canArrange` (on the server's rule, a parent). "Back to the starting layout" sends `DELETE /boards/{key}` for this board, which then follows the template again. Every board that starts from a template reads it again on `board.updated`, so none needs code for it. `strip` and `rewrite` should undo each other: a board nobody arranged on its own shows `rewrite(strip(tiles))` once it has saved the template.
- Boards a parent makes are not a module's. `GET /made-boards` lists the ones this reader may see; `Screen` puts them in the dock after the modules (`useMadeBoardDock`: three named, the rest under More, and New board last for a reader the server lets make one), and `/boards/:key` is `app/MadeBoardPage`: Page not found for a key the server did not send, the Board button (Rename, Remove after a question) for a parent, and a board just made opens arranging. Admin, Visibility says who sees one (`docs/visibility.md`).
- After the last tile a board draws one dashed "Add a widget" square that opens the gallery without pressing Arrange; it is there to make it plain that the board can be changed. It is drawn only for whoever the server says may arrange the board (`layout.canArrange`: a parent on any board, a person on their own page unless a parent has locked it; nothing until the server has said), and not on a board the page says is fixed (`isFixed`), one that uses `follows`, a kid-locked screen, or a grid with no free cell (the cells the drawn tiles take, across times down, are as many as the grid holds; with no grid there is always room). Nobody else sees a square or a gap where it would be. It is never a placement: not stored, moved or counted. Picking a tile from it calls `layout.add`, which saves as arranging does. The square and Arrange's "Add a tile" offer the same widgets (`offeredOn` in `shared/board/offers.ts`: the palette, the subject, and `isParentsOnly` against `isParentsBoard`). Both open the same gallery, titled "Add a widget"; a card in its suggested group is named "Add the suggested …", apart from the same widget's card under its module.
- A page may suggest tiles for its board: `suggests` on `BoardPage` (or `Board` and `ArrangeButton`) lists placements, with their sizes and settings, that the gallery shows first under "Suggested for this page" when it shows everything. A suggestion is added exactly as given. One already on the board, from a module that is off, or not offered on this board is left out, and the group is absent when nothing is left. A board given no `suggests` has the square and the plain gallery.
- A page may say its board is fixed: `isFixed` on `BoardPage` (or `Board`) is the page's own say that nobody arranges it, such as a thing that has been put away. It draws no Arrange button and no square, whatever the server answers about `canArrange`.
- A sheet may hold a board: `BoardSheet` (`shared/board/BoardSheet.tsx`) is to a sheet what `BoardPage` is to a page, and takes the same board props (`board`, `subject`, `defaults`, `keeps`, `suggests`, `startsFrom`, `rewrite`, `template`, `grid`, `isFixed`) beside the sheet's own (`isOpen`, `onClose`, `title`, `lead`, `aside`). Its Arrange button is in the sheet's header, for whoever the server says may arrange the board; the gallery and the tile editor open over the sheet, and Escape closes only the dialog in front. Its board, and the `GET /boards/{key}` for it, exist only while the sheet is open, and arranging ends when it closes. `SheetHost` mounts only the open sheet (and one fading out), so a closed sheet asks the server for nothing and runs no timers. Its rows share the sheet's height, not the window's.

## 8. Notifications

A module declares notification **types**; the platform routes them.

| Kind | What it is | Where it shows |
|---|---|---|
| Standing | A count that stays until it is dealt with: 2 to buy, 3 jobs left | The tile's dot; summed onto the module's dock icon and the person's face |
| Event | A moment: the doorbell, a timer, "leave in 10 minutes" | An alert the shell draws over any screen, using a view the module registers |

- Each notification has a level (attention or urgent) and may belong to a person.
- One server feed is the single source, so a tile, the dock and a face cannot disagree. This is the rule `home.ListTodos` already follows for to-dos.
- Changes go out on the event bus. That bus already feeds webhooks, so phone push through ntfy or n8n is a subscriber, not new plumbing.
- Admin gets one page to set the level and the channels of each type.
- The existing rule holds: a dot is for something the tile does not already list.

## 9. Themes

A theme is a preset and a scheme (light or dark), resolved once by the shell. Widgets say who owns a tile and how much it matters; the theme turns that into a tone. A person's color is data on the person and follows ownership. Built:

| Part | Where | What it holds |
|---|---|---|
| What a theme looks like | `shared/ds/theme/presets.ts` | a `WallPreset`: ground, primary, accent, active (what is on), an optional banner, a decoration. Nothing else can change, so no theme can move a tile or recolor a person |
| How that becomes a look | `createWallTheme`, `wallVariables` | the Mantine theme and the few `--wall-*` variables, for both schemes |
| Which theme is on | `internal/themes`, `GET /api/v1/themes` | the one a parent is showing, else the one whose yearly run today is in, else Everyday. One answer for every screen |
| Drawing with it | `useWallPreset` in `shared/board`, used by `Screen` | every wall screen; it follows a parent's pick and midnight without a reload, and opens in the theme it last drew |
| Changing it | Admin, Themes | show one now, follow the dates, set a theme's run |
| The scheme | the device | light, dark or the device's own, from the toggle in the header |

Adding a theme is one `WallPreset` in `presets.ts` and its key in `themes.Keys`. Two tests keep it honest: the server's keys must equal the design system's, and every preset must have whole color tuples and keep text legible (4.5:1) on everything it changes.

## 10. Modules

Frontend, one manifest each:

```ts
export const meals = defineModule({
  id: 'meals',
  name: 'Meals',
  icon: IconToolsKitchen2,
  board: mealsBoard, // its screen and dock item, with a default layout
  widgets: [dinnerTonight, mealWeek, groceryList, stock],
  sheets: [recipeSheet, dinnerPicker],
  goalOffers: [defineGoalOffer({ type: 'meals.dinners', icon: IconToolsKitchen2 })], // the screen half of what it offers Goals
  goalTemplates: [dinnersTemplate], // ready-made goals; `defineGoalTemplate`
  notifications: [toBuy],
  admin: [mealsAdmin],
});
```

`goalOffers` and `goalTemplates` are the web half of the plug-in seam (`docs/goals/architecture/04-plugin-seam.md`, section 6). An offer's `type` and a template's `id` start with the module's id and a dot. A template's `type` is one of its own module's offers or a built-in type with no dot. The registry refuses two offers for one type and two templates with one id, and `templateProblems` (held by `app/modules.test.ts`) says what is wrong with a list.

`app/modules.ts` is the one list. The router, the dock, Admin's navigation, the tile picker, the sheet host and the `/design` gallery are all derived from it.

Backend. The Go side keeps its layers, as `CLAUDE.md` requires: SQL in `internal/store`, wire types in `internal/wire`, routes in `internal/httpapi`. A backend module is a named slice across them plus one registration:

```go
type Module interface {
    Key() string
    Jobs() []worker.Job
}
```

Capabilities are optional interfaces found by type assertion: `TodoSource`, `DateContributor`, `GoalOfferer` ([the plug-in seam](goals/architecture/04-plugin-seam.md)), `Notifier`. One list of modules replaces the three hand-kept ones (`services.Set`, `routes.go`, `home.Sources`). New platform tables: `modules` (enabled, settings), `boards`, `board_items`, `notifications`.

### Who is here: the dock's faces

The dock's faces belong to the shell. A face is a button that says "this is me" and never opens a page, on any screen. `Screen` fills the dock from `useHere()` (`shared/board/useHere.ts`), and `HereHost`, beside `LockHost`, draws the PIN pad a face opens.

| Who is here | Face tapped | On a wall | On any other device |
|---|---|---|---|
| Nobody, or a kid | A kid with no PIN | That kid, at once (`POST /session/face`) | Their pad, which says they need a PIN here |
| Nobody, or a kid | Anyone with a PIN | Their pad (`PersonGate`); only that person's own PIN opens it, and they are then here | The same |
| A kid | Their own face | Nothing | Nothing |
| A parent | A kid | The parent acts for that kid; nothing is sent | The same |
| A parent | Their own face | Acting ends | The same |
| A parent | The other parent | That parent's pad, always | The same |

- **Beside the faces.** A tap that signs someone in leaves the screen on the page it was showing: they are here, where they were looking. A tap by whoever is already here opens that person's page (`faces.href`, `faces.label`; each person's day unless the page says otherwise), and changes nobody. When the new reader may not open the page on the screen (a kid signing in on Admin), the screen goes to Today, and an open sheet closes: it was drawn for whoever was here before. The words say who is here: "Tap your face" while nobody is. Whoever is signed in sits apart, in a pill with their name beside **Done** ("Alex for Fi" while a parent acts for a kid), and tapping the pill opens their own page. Page links that do not fit the row go under **More** (named "More pages"), which is there only while something is in it.
- **Acting for a kid** is the screen's own state. The session stays the parent's; the kid is sent as the person on each write (the `personId` a module puts in its body, which `kit.DoneBy` reads).
- **The key at the top** (`ParentButton`) is a second way for a parent to be here, unchanged. A parent who came in by it is here exactly as one who tapped their face; the key again and Done both sign them out.
- **Done** ends acting and signs out a PIN session (`useLeave`). When the session's person becomes nobody for any reason, acting ends too.
- **The screen forgets who is here when nobody touches it.** `HereHost` runs `useIdle(seconds, onIdle)` (`shared/board/useIdle.ts`: a touch, a key or a scroll starts the wait again) with the session's `idleSeconds`: the screen's own if it was enrolled with one, else the household's, which a parent sets in Admin, Screens (15 to 3600; 90 unless changed). When it fires, acting for a kid ends and a session the shell opened (a face tap, a person's PIN pad) is signed out. On a wall every PIN session is signed out, however it began. On a browser a parent who came in another way (the key at the top, the PIN in front of Admin or a tile's parents' action) keeps their session until the server's own PIN idle time ends it. A page that stays long and Admin wait a PIN session's idle time instead (`useIdleSeconds`), and a form with unsaved text holds the wait off, never past ten minutes with no touch or key (`unsavedLimitSeconds`). A module may read the same clock with `useIdle` and `useIdleSeconds` from `@/shared/board`: the Calendar uses them to send a stepped Day, week or month tile back to today.
- **Every page of a screen idles, Admin included.** `Screen` mounts `IdleHost` and `HereHost` on the wall's pages; Admin (`ParentPlace`) and the plain pages (status, the enroll link, Page not found) have their own shell and mount `ShellRules`: the PIN pad (`LockHost`, for a write only a parent may make and the kid lock), `HereHost`, and the photos only on a wall. A shell that mounts neither `Screen` nor `ShellRules` leaves `lib/api.ts` nobody to ask for a parent's PIN, which it reports as an error in development. A sign-out on idle is for sure (`shared/board/leaving.ts`): from the moment it starts the screen is a bare wall (the session reads as nobody, every answer is dropped, and `api` sends only the wall's own routes, `lib/leaving.ts`), and it is asked again with backoff, never giving up, until the server confirms it or `GET /session` says nobody is signed in. On a wall a touch meanwhile asks again at once: through, the wall wakes; the server away, it wakes to a wall that can read nothing; the server still holding the parent, the photos stay and say "Signing out. One moment." Whether the screen is idle is held outside either (`idle/idleState.ts`), so a wall that goes idle in Admin goes to Today under its photos and keeps them up. When the parent who was in Admin is gone, however it ended, a wall goes to Today.
- **A page read without touching** says `stay="long"` on `Page` (a review the family talks through): while it is on the screen, whoever is here is kept for `pinIdleSeconds` instead. The page says it; the shell reads it. A module never runs a timer of its own to keep someone here.
- **Kid lock wins.** On a locked wall a change borrows a parent's PIN and signs them out again; if a kid was here by their face, the shell signs them in by their face again afterwards. It does not on a screen that is not locked.
- **A module asks; it never handles a session.** `useHere()` says who is here (`person`, `actingFor`, `forId`, `isMe`). A control that is somebody's act uses `useAskWho(purpose, { personIds, isParentNeeded })`: `ask(run)` runs at once for whoever is here when they may, and otherwise asks "Who is it?" with `WhoDialog`, where a tapped face is the same act as in the dock; `run` gets the person once they are here, and dismissing runs nothing. Draw its `dialog` in `OffBoard`.

## 11. Contracts between modules

Every module works like a plugin (by the owner's answer, q884, 26 Dec 2026). Modules stay in this repo; no outside code is loaded while running. Each one registers what it offers when the app starts, in its manifest: pages, tiles, sheets, Admin sections, plus actions, and whatever another module may place on its own screens. No module names another.

A new kind of sharing gets a manifest field only when a second real use exists. Until then the first use goes through a contract below (on 26 Dec 2026 only two screens placed another module's part, both through `WidgetSlot`, so no new field was added).

| What a screen needs today | The contract that replaces the import |
|---|---|
| Today and the personal pages show other modules' tiles | The widget registry |
| Today opens the calendar and the recipe full screen | Sheets opened by id through the shell |
| The dock's Add opens an add from any module | `adds` in each manifest: `{ id, label, icon, sheet, who, rank }`, each opening one of its own sheets. The registry gathers them, lowest `rank` first; `who: 'parents'` leaves one out for a reader who sees no parent buttons, and `isOffAtFirst` keeps one off until the household turns it on. The order and on or off are one household list, `GET` and `PUT /plus`, set in Admin, Plus button; a save sends back every entry it was given, in its place, those the screen does not draw included |
| A goal follows a savings pot or a budget category | `GoalOfferer`: a module offers things that can become goals, and answers the numbers for them ([the plug-in seam](goals/architecture/04-plugin-seam.md)) |
| One to-do list across chores, tasks, meals and goals | `TodoSource` (exists) |
| Trips and goal dates on the calendar | `DateContributor` (exists) |
| Money shows the parents-only goals | Money's board places `goals.goal` |
| The Sunday reset's sections | A locked board with a tile from each module |
| A tile or a page leads to another page | `useCanOpen(path)` from `@/shared/board`: it links, and a page draws Back, only when this reader may open that page (the server's `GET /modules`, a closed page included). Left out, the tile draws plain. Back goes to the parent, or to Today when this reader may not open it; the client never learns a closed page's own parent, so no page is two deep (`app/modules.test.ts`). |

## 12. How it is kept honest

- Lint: no module-to-module imports; only `shared/ds` holds raw values (already true); only `shared/board` reads the registry.
- Tests generated from the registry: every widget renders at every size it declares, in light and dark, from its fixtures; every default layout names real widgets; every settings parser accepts its own defaults.
- `/design` shows every kit part and every registered widget.
- `make check` stays the gate at every step.

## 13. Build order

Each step leaves `make check` green and the wall looking as it does now.

### Step 1: the engine, and the kit split
1. Add `shared/board`: `defineWidget`, `defineModule`, the registry type, `Board`, `WidgetTile`, the sheet host.
2. Lift Arrange mode (move, drag, corner resize, settings popover) out of `GoalCard` and `GoalsPage` into the engine.
3. Generalize sizes from five names to width by height.
4. Rename `features` to `modules`; add the lint zones; update `CLAUDE.md` and `README.md`.
5. Layouts live in the browser for now, as Goals does today. (They moved to the server in Step 4.)

### Step 2: Goals, the first module
It is already a board, so it proves entity tiles, settings and arranging with the least new code. `GoalCard`, `GoalSheet`, `GoalForm` and `GoalSettings` move from the kit into `modules/goals`.

### Step 3: Today, then the personal pages
Today becomes a six by three board of widgets from calendar, meals, tasks and people. This proves a mixed-module board and removes the cross-module imports. `/me/:person` follows as a person-scoped board.

### Step 4: the backend platform
The module registry; `boards`, `board_items` and `modules` with their endpoints; layouts move to the server; Admin gets a switch per module.

### Step 5: notifications
Types, the feed, roll-up to dock and faces, levels. Then alerts. Then phone push.

### Step 6: the remaining modules
Chores, meals, calendar, house, movies and money, one at a time, each wired to its real API as its backend lands.

### Where it stands (2026-12-14)

Done, on `worktree-dashboard`:

- Steps 1 to 3. The engine is `shared/board`. Goals, Today and each person's page are boards. No module imports another, and lint refuses one that tries.
- What crosses between modules does so by id through the registry: a widget on a board, a widget in a `WidgetSlot` on a screen that is not a board, a sheet, an output a tile follows, a module's Admin sections, and how many things each person has left for the dock.
- Arranging opens nothing by itself and changes nothing else in the header. The arrange bar (`ArrangePill`) is drawn in the dock's own place, with the dock hidden under it, so nothing on the board moves or shrinks; in a sheet it sits in the sheet's corner. With nothing picked it has Add a tile, More and Done; with a tile picked it also carries that tile's name, its size steps, its settings, New row and remove, so nothing covers the tile's own buttons (where there is no bar these sit inside the tile's corners). More holds the rare things: saved for every screen or only on this one, Grid size, Schedule (the hour-by-hour side panel opens only from here), and a template's two actions. A tap picks a tile: a thin ring in the active color, a soft lift, and a resize grip bottom right, drawn small and pressed across a larger area that grows with the screen (`arrangePx`). Other tiles show nothing extra. The picked tile drags by the whole of it, by mouse or finger (a mouse drags any tile), and a tile held near the top or bottom edge scrolls the board. A tap on the tinted slot at the end moves it there. On the keyboard the arrows move the picked tile, plus and minus size it, Escape puts it down and, with nothing picked, ends arranging; each is said to a screen reader. Nothing on the board moves when arranging starts.
- From Step 4b: `docs/api.md`, and `api/openapi.json` written by `make openapi` and held current by a test. `docs/catalogue.json`, written by `make catalogue` from the module list and held current the same way, and drawn at the foot of `/design`.
- Arrange is on a screen only when the server says its reader may arrange that board (`canArrange` on `GET /boards/{key}`, read as `layout.canArrange`): on the wall, a parent taps the key at the top and their PIN first (`ParentButton`, `ParentGate`). A screen with no server arranges for itself and says it was not saved. The pad takes four digits; a longer PIN cannot be typed on it.
- Step 6 has started with what every module shares: the family. `useFamily()` in `shared/board` is the people the server keeps (`GET /api/v1/people`), each with what they have left today; with no server it is the sample family. The dock's faces and each person's page read it. Everything else on the screens is still sample data keyed by the sample family's ids, so a real family whose ids differ sees its own faces over empty tiles until each module is wired.
- The Go side is one list too. `internal/modules` holds every module with its services; a service brings endpoints, jobs, sample rows, a bus sink and what it offers the shared screens by implementing them, and the registry finds each by type assertion. `services.Set`, the route list, the seed list and the hand-wired `home.Sources` are gone. `internal/kit` is what every endpoint is built from (`kit.Op`, `kit.Fail`). A module that is off answers 404 on its endpoints, its to-do sources leave the list and its background jobs rest until it is back on, and its services are stopped and started with the switch (`Start` and `Stop`, each named in the log); the OpenAPI document marks each operation with `x-module`.
- The tile container is complete. `WidgetTile` takes a `query` and draws loading, failed (with Try again) and empty the same on every tile; `actions` are declared as data and one marked `isForParents` asks for a PIN on the wall first (`useAskParent`); a widget with a `Settings` panel on its definition gets a settings control while arranging, and the board keeps what it gives with the tile.
- A module's backend has a pattern to copy: `internal/example`, a service with one of everything (routes, a job, start and stop, seed, settings, a notice, an event), driven end to end by a test and walked through in `docs/building-a-module.md`. `kit.Raise`, `kit.Clear` and `kit.Settings` are what it asks the platform for.
- The theme engine (section 9): the server decides which theme is on (a parent's pick, a yearly run, or Everyday), every wall screen draws with it and follows a change live, and Admin's Themes section is real.
- A PIN says who is there by itself. No prompt asks who you are first; the PIN is unique in the family and the server finds its owner.
- Kid lock. A button at the top of every wall screen locks it behind a parent's PIN: everything still shows, and any change, by any module, asks for a parent's PIN and is made as them, once. The server keeps the lock against the device and refuses the change (423); `lib/api.ts` and the sample stores turn that into the question, so a module does nothing for it.
- From the kit (section 14): the request helpers and the shared list parameters are in `internal/kit` (`IDPath`, `DayRange`, `ForPerson`, `ParseDate`), so a module's handlers read a date range and a person the way the platform's do. A list a parent edits in Admin is a `CrudAdmin` whose writes are `useChange`s, proven on People: Admin's People section is now the real family, and every "Who" field offers it.
- From the kit (section 14): a settings object per module. `module_settings`, `GET` and `PUT /api/v1/modules/{id}/settings` (a parent sets them), and `useModuleSettings(id, parse)` with `useSaveModuleSettings`. A module declares them as fields with `moduleSettings` (`docs/building-a-module.md` section 5), and its Admin section draws the form from them.
- From Step 5: notices. One table and one feed (`GET /api/v1/notices`); a source raises one by type, subject and person (`POST`), and raising it again changes it in place; it comes down by id, by type and subject, or by running out. `Screen` reads the feed once: a count on the module's dock icon, a count added to the person's face, and `AlertHost` drawing every moment and every urgent notice over whatever screen is showing until someone taps Got it. A new notice goes to webhooks as `notice.raised`, which is the road to a phone. Admin has a Notices page with what is up and a test of each level. A widget names the notice types that are its own (`notices: ['house.doorbell']`) and what is up of them is added to its tile's count; on one person's board only theirs and the family's. A module that is switched off says nothing.
- Every wall screen is a board: Today, each person's page, Goals, Chores, Meals, Calendar, House, Movies and Money. Each module's screen state lives in its store, so its tiles can go on any board.
- Who is sent a tile is the server's: each module lists its widgets in `internal/modules`, and a widget tied to a page is sent only to whoever may open that page (`docs/visibility.md`, Tiles). Money's seven budget tiles and the money goals (`goals.money`) are tied to the Money page, and the Travel tile (`chores.travel`) is the parents' alone; in the web these are `isParentsOnly`, offered only on a board behind the parent PIN. Every other tile is for everyone who sees its board.
- A fitted board fills the wall exactly: rows are as tall as what is in them and share what is left, and the page does not scroll at 1920 by 1080. On a laptop a board taller than the window still scrolls.
- Screens keep each other current: `useLiveUpdates` listens to the event stream and refetches the areas a change names.
- From Step 4: a switch per module. `internal/modules` lists them (a test holds it to the frontend's folders), `GET /api/v1/modules` and `PUT /api/v1/modules/{id}`, the registry drops what is off (dock, pages, tiles, Admin sections), and Admin has a Modules page. Today, People and Admin stay on; Admin's page is sent to a parent and the bare wall, not a signed-in kid (`ParentsOrWallOnly`, docs/visibility.md).
- From Step 4: `boards` and `board_items`, `GET`, `PUT` and `DELETE /api/v1/boards/{key}`, and `useBoardLayout` saving behind what the screen shows. A screen with no server, or without a parent, keeps the arrangement to itself and says so.
- SQL has one scheme, `docs/sql.md`: how a table is shaped and how a query is written. A module's queries live in its own package and the platform's in `internal/store`; all of them run through four helpers (`store.QueryOne`, `QueryAll`, `ExecOne`, `Exec`), which are the only way to reach the database, and tests read the schema and every package and refuse a table or query that departs from it. Themes is the first module to own its SQL.
- A module tests itself from its own package: `moduletest.New(t)` is the real server over a database cloned from a migrated template, and every Go test runs in parallel. Every request has an id that is in its log lines and sent back to the client; a module's logger names it; `kit.Refuse`, `kit.Invalid` and `kit.When` are how a module says no. A migration that has shipped cannot be edited without a test refusing it.

Not done:

- No module has endpoints, jobs or sample rows of its own yet: every service in `internal/<feature>` is still the empty stub, so the registry's `Routes`, `Jobs` and `Seed` paths are exercised only by tests with stand-in services.
- Step 5 is not finished. No module raises a notice of its own yet (they do when their real data lands in Step 6), there is no setting per type for level or channel, and nothing has been sent to a real phone: the event is there for a webhook to ntfy or n8n to pick up.
- The urgent look is a first guess for the family to react to: the same card as any alert, filled coral, with a warning mark. It makes no sound and does not take over the screen.
- Step 6 itself, in the order of the queue in `plan.md`: each module's own tables, endpoints and screens wired to them. The shared layer it builds on is finished; `docs/building-a-module.md` is the way in.
- Reordering a list by hand is not built; a list is ordered by the server.

## 14. Data, and the backend every module builds on

Asked for on 2026-12-14: each module has its own data types with a few shared ones; one shared backend kit for storing, typing and querying; a written API scheme that says how to extend it; and the spec of the whole system kept in the repository.

### Whose types are whose

A module owns its data from the table to the tile:

| Layer | Where a module's own types live |
|---|---|
| Tables | its own migration files, tables named for the module |
| Domain | `internal/<module>/` |
| Storage | `internal/<module>/queries.go`, run through the store's helpers (`docs/sql.md`) |
| Wire | `internal/wire/<module>.go`, generated into `web/src/lib/wire.ts` |
| Screen | `web/src/modules/<module>/` |

A module never reads another module's tables or imports its types. What crosses does so through a small named interface on the Go side, as it does by id on the frontend: a to-do source, a metric, a count of things needing attention, a notification.

The shared types are a short, closed list in `internal/wire/shared.go`. Adding one is a decision, not a convenience:

- `PersonRef`: who something belongs to.
- `Day` and instants: one spelling for a date and one for a time.
- `Money`: whole cents and a currency, never a float.
- `Ref`: a pointer to a thing in another module (`kind`, `id`), which the owner resolves.
- `Progress` and `Metric`: a number against a target, which goals and tiles read.
- `Notice`: one notification, with its level (Step 5).
- `Problem`: the one error shape.

### The kit

One package of parts so a module's backend is mostly its own nouns:

- **Storing.** Transactions, the store clock, and the error set (`ErrNotFound`, `ErrConflict`, `ErrReferenced`) as now. Added: a helper for the plain list a parent edits in Admin (list, create, update, delete, reorder), and a small per-module settings row for configuration that does not deserve a table.
- **Typing.** Wire structs with validation tags, the enum and `tstype` pairing the wire test already checks, and `make types`. Opaque JSON a module keeps for someone else is `json.RawMessage` on the wire and `unknown` in TypeScript.
- **Querying.** One set of list parameters (person, day range, order), and every list answered the way they are now: an object with one plural key.
- **Routes.** `kit.Op`, the capability on each operation, `kit.Fail` for the one mapping from error to answer, and the bus's `Publish` with topics that are the frontend's query-key roots.
- **The module itself.** A Go `Module` value: its id, its routes, its seeders, and the interfaces it offers. Listed once in `internal/modules`, as the frontend lists its half once in `app/modules.ts`. A test checks the two lists name the same modules. This replaces the hand-kept `services.Set`, `routes.go` and `home.Sources`.

### The API scheme: `docs/api.md`

One document a person or an agent can follow to add to the API without reading the rest:

- The shape of a URL (`/api/v1/<module>/<things>/{id}`), of an operation id, and which verb means what.
- Status codes and the `Problem` payload; what a 409 and a 422 are for.
- Lists: parameters, order, the one-plural-key envelope.
- Dates, ids, money, and references to another module's things.
- Who may call: wall, parent, public.
- Events: when to publish, and how a topic maps to a query key.
- A worked example of each payload, and a checklist for a new endpoint from migration to generated types.

### The spec, kept

- **The API.** `make openapi` writes the OpenAPI document huma already serves to `api/openapi.json`, committed. `make check` fails when it has drifted, the same way it guards `wire.ts`.
- **The components.** A generated catalogue of the system as a whole: every module, its widgets with their sizes and settings, its sheets and its Admin sections. It is written from the registry to `docs/catalogue.json`, guarded for drift, and drawn on the `/design` page.

### Order

This goes in as Step 4b, before any more modules get real endpoints: the kit and `docs/api.md` first, then the committed spec and catalogue, then boards (already built) moved onto the kit as its first user.

## 15. Open

1. What "urgent" looks like, given that coral means "needs attention" and nothing else. Decide at Step 5.
2. Parent-made boards: decided on 22 December, in for the 28th. They are the 13th module in the queue (`plan.md`).

`talk` is the id of the module's own sheet that the dock's Talk to me opens (`talk: 'voice.talk'`). The dock draws Talk to me only while a module that is on names one, and the registry refuses two modules that do, or a `talk` that is not one of the module's sheets. The shell reads it from the registry and never names the module.
