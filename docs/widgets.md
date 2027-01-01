# Adding a widget type

A widget type is one kind of tile a parent can put on a board: a note, a countdown, everyone's day. A module declares it once with `defineWidget`; the board then offers it in the gallery, draws it, sizes it, keeps its settings and lets a parent change them. This is how to add one. `docs/modules.md` says how boards and modules fit together; `web/src/modules/basics` is the example to copy, and `/design/widgets` is a board to try one on.

## The shortest one

```ts
// modules/<module>/widgets.ts
export const noteWidget = defineWidget({
  id: 'basics.note', // "<module id>.<name>"
  name: 'A note', // what the gallery calls it
  sizes: everySize('2x1'), // every shape: the four basic widgets only; it starts 2 across, 1 down
  isRepeatable: true, // a board can hold many
  ...fieldSettings<NoteSettings>({
    defaults: { title: 'Note', words: '' },
    fields: [
      { kind: 'text', key: 'title', label: 'Title', isRequired: true },
      { kind: 'textarea', key: 'words', label: 'Words' },
    ],
  }),
  preview: { title: 'Remember', words: 'Swimming bags by the door.' },
  Component: NoteTile,
});
```

```tsx
// modules/<module>/NoteTile.tsx
export function NoteTile({ settings, size }: WidgetProperties<NoteSettings>) {
  return (
    <WidgetTile label={settings.title}>
      <Text>{settings.words}</Text>
    </WidgetTile>
  );
}
```

Then list it in the module's `widgets` in `module.ts`, run `make catalogue`, and commit `docs/catalogue.json`.

## The steps

1. **Decide what kind of widget it is.** There are three, and the board treats each differently:

   | Kind | What it is | How to say so |
   |---|---|---|
   | Once | One per board: dinner tonight, the week ahead | nothing |
   | One for each thing | One per goal, per room, per person. The board names each tile after the thing | `useChoices` |
   | Any number | A parent adds as many as they like and fills each in: a note, a countdown | `isRepeatable: true` |

   A widget of one for each thing may also make a new thing from the gallery: `make: { label: 'New goal', Form }`. The card opens the module's own form, given the person whose board it is, and the form calls `onMade` with the choice to place, or `onClose` to place nothing. It is offered where the screen shows a parent's buttons, as the module's own Add is.

2. **Say what shapes it takes.** `sizes` lists them, first the one it starts in. Each size a widget lists is its own designed view: it shows something different, chosen on purpose, not the same view with detail left out. The clock shows the time when small, adds the next calendar event at 2 wide, and adds the agenda at 2 by 2. The component is given `size` and draws the view for that size.

   A widget lists only the sizes drawn on its module's approved size sheet (Tracy draws one per module). No drawing, no size. `everySize(...)` claims all 15 shapes and is for the four basic widgets (note, countdown, number, progress) only, until their size sheet is approved; a new widget does not use it.

   A list tile draws its rows with `RowList` and `ListRow`, asks `rowsForSize(size, [3, 7, 11])` how many fit (one, two, three cells tall) and passes the full count as `total` for "And N more". `countOf(3, 'transaction')` writes "3 transactions".

3. **Declare its settings as fields.** `fieldSettings({ defaults, fields })` gives the widget its parser and the panel a parent edits it in; spread it into `defineWidget`. A value that was stored wrong falls back to its default, field by field, so a tile never breaks on old settings. The kinds of field:

   | Kind | The setting holds | For |
   |---|---|---|
   | `text`, `textarea` | a string | a title, a few lines |
   | `number` | a whole number between `min` and `max` | a count |
   | `select` | one of `options` | how it is drawn |
   | `switch` | true or false | show or hide a part |
   | `follow` | the id of a number another module keeps, an output it asks for (`OutputAsk`), or `''` | linking the tile to data |
   | `people` | the ids of the family members picked | narrowing the tile to some people |
   | `list` | the id of a list from `GET /lists`, or 0 | the list a tile shows |

   Any field can have `isShown: (settings) => boolean`, for one that only applies sometimes: the numbers typed by hand are not asked for once a tile is linked. A field that is not asked is not checked.

   A parent sets a tile by picking it while arranging and pressing the sliders in its corner. The tile opens off the board, the size it is on it, beside its fields, and redraws as each answer is given. Save keeps it; leaving any other way keeps nothing. A widget gets this by having settings and writes none of it.

   A widget with nothing to set uses `parse: noSettings`. A setting no field covers (which goal) keeps a hand-written `parse` and `Settings`, as `goals.goal` does. Whatever writes it, `parse` returns every key the settings keep, each with its default, even from nothing stored: `parse(undefined)` is how the catalogue lists them (`settingKeys`). The server holds each key that names a thing (an id, a `ref`, or one no field covers) to a check of whether the reader may see it (`internal/modules/tile_things_test.go`), so a key the parse leaves out would escape that check.

4. **Draw it in one `WidgetTile`.** Give it a `label`, and say whose it is (`owner`) and how much it matters (`emphasis`), never a color. Hand it a `query` and it draws loading, failed and empty the same as every other tile. While the outside system is not connected, give `notConnected={{ title, detail, action }}` and the tile draws the not-connected notice instead (it is neither the error nor the empty state). The tile only does not draw the query; a widget whose query would fail while not connected turns it off itself (`enabled: isConnected`) or makes none. Give it only while it is true; when the key arrives it goes away with no code change. A not-connected widget is still offered in the gallery, and its preview shows the notice. A read the server answers with 423 draws "Locked" (with an Unlock button only on a wall a parent can open with their PIN, which then reads again). A 403 draws "Not shown here" and nothing else: no server wording, no name, no hint at what is hidden. Neither falls into "This did not load".

5. **Give the gallery something to show.** The gallery draws every tile in its starting shape, a little over half size.
   - A widget a parent fills in starts empty, so give it `preview`: the settings to draw it with there.
   - A widget whose content is fetched gives `Preview`: a component that draws the tile with made-up content, so the gallery never waits and never shows the family's own things. The calendar's three tiles do this.
   - Anything else is drawn as it would be added.
   - The gallery draws fixed pictures only: it never asks the server. A widget that fetches (it declares `emptyState`) and gives no `Preview` is drawn as a plain stand-in with its name. A `Preview` must not fetch either: it draws from its settings and size alone.

6. **Register and record it.** Add it to the module's `widgets`, run `make catalogue`, commit the result. A test fails while `docs/catalogue.json` is stale.

7. **Test it** on a board with `renderModule` or `renderUi`: add it, set it, see what a person sees. `modules/design/PlaygroundPage.test.tsx` has one of each.

## The owner's four standing rules

Every widget keeps these (22 December). The checkable form, with what a machine checks and what a person does, is in [`tile-checklist.md`](tile-checklist.md).

- [ ] **Phone type is small and stays in its box.** Use the shared text parts; they draw `phoneTypePx` at 390 px (title 24, item name 16, big number 22, body 14, label 11). Long text gets an ellipsis; nothing overlaps; no tile is taller than it needs to be.
- [ ] **Progress bars are thin.** Draw them with `Segments`, `PaceBar` or `CategoryBars`: 6 px at most (`barMaxPx`), today mark 12 px at most (`todayMarkMaxPx`). Any other dark band is one line of text with small padding.
- [ ] **Widgets are curated and full.** Each size in `sizes` is a chosen view that fills its space. Fill an empty area with the next most useful fact or drop the size. A legend goes behind an info button or on the opened screen.
- [ ] **Widgets are small.** The first size in `sizes` is at most half the wall (9 of the 6 by 3 cells); most widgets are 1x1, 2x1 or 2x2. A bigger one needs a reason on its size sheet.

The test in `web/src/app/tileChecklist.test.tsx` checks the bar heights and the default size, and `web/e2e/phoneFit.spec.ts` checks text overflow at 390 px. The type sizes and "curated and full" are a reviewer's tick.

## Linking a tile to data

A `follow` field lets a parent link a tile to a number a module answers, in place of keeping it up by hand.

- **The widget** declares the field and reads the link with `useFollowed(settings.follow)`. The field offers the outputs the server sends this reader (`GET /outputs`): one with nothing to pick, and one with a single pick of one choice, offered once for each choice ("Money: Groceries budget"). For one counted by person and over time it asks **Whose** and **Over** (today, this week, this month, this year). The setting holds the ask, `{ key, picked, personId, window }`; an old string (`money.category.<id>`) is sent as a key with nothing picked and the server reads it as before. It gets one of the six standings back, or `unlinked` (nothing followed): `loading`, `ready` (with the `metric`; an old reading or a part gone is said by `metric.standing`), `empty` (nothing read yet), `failed` (with `error` and `retry`) and `unavailable` (what was followed is not sent: its module is off, it was removed, or it is not for this reader). `followedMetric` gives the metric while it is ready or empty, to name the tile. Pass it to `WidgetTile` as `followed`, with `ifUnlinked` for the tile as it is by hand, and the standings are drawn: "Nothing yet" in place of a 0, "Last read 2 hours ago" or "Part of this has gone" under the number, "Could not read" with a way to try again. `unavailable` tells a parent why, worded by `goneTitle` and `goneDetail`; anyone else reads "Not available here", the same for every reason. The render child gets the metric.

  ```ts
  { kind: 'follow', key: 'follow', label: 'Follow', units: ['percent'], tags: ['limit'] }
  ```

  `units` narrows what is offered by the output's unit, and `tags` by the tag the module puts on a choice (Money's are `pot` and `limit`): a tile that only makes sense for a budget limit offers only those.

- **A module** answers numbers as outputs on the server (`home.Outputs`, read through `GET /outputs/read`); nothing in the browser publishes one. The answer becomes a `Metric`: its name, the module's name as its `group` ("Money"), and a `reading` ready to draw (`percent` 0 to 100, the `value`, what it is `of`, its `unit`, the module's `words` after it, a `status`, and a `history` from the months it sends), with a `standing` when it is not simply fine (`empty`, `stale` with `asOf`, `partial`). Answers are read the first time a tile asks, and again when the module tells of a change.

- **Who can link to what is the server's answer.** The module's endpoint asks `kit.Sees` and sends each reader only the numbers they may see (`docs/visibility.md`), so every number that arrives is offered and shown, on any board. Nothing in the browser holds one back: a tile linked to a number its reader is not sent shows the `unavailable` state, and a `follow` field with nothing to offer is not asked. The same tile on the wall and on a parent's phone can so show two different things.

A linked tile should say three things, as the basic tiles do: what it is linked to (its label, when it has no title of its own), where that lives (`group`, as the hint) and how it is going (`reading.status`, as a `Badge` with its tone and label). It works nothing out: it writes the reading with `writeNumber` from `@/shared/ds`, the one way every followed number is written, "52%" and "of the limit used", "7" and "of 18 jobs", "1 job".

### What linking can and cannot do today

| | |
|---|---|
| Can | On any board, link Progress or A number to any budget category the reader is sent; see the result before saving; unlink again; leave without keeping anything |
| Can | Publish a count from any module: a reading of `value: 7`, `of: 18`, a unit of `job` and `jobs` and its `percent` is drawn as "7 of 18 jobs" with no new code |
| Cannot | Show an amount to anyone but a parent. Money publishes shares (how far, not how much) to the family view, a child and a locked wall, on purpose; a parent who has tapped their PIN is also sent the amounts (`amounts`, `...Cents`), and a tile shows them only when they are in the answer, never by a rule of its own |
| Cannot | Link to a date, a list or a person's things. A metric is one figure against a target |
| Can | Give a linked number to some of the family: a parent sets who sees the category in Admin, Visibility, and the server sends it to them and nobody else |
| Cannot | Tell a reader that a tile is linked to something they may not see. The tile draws "Not available here", the same as for a number that was closed: a reader cannot tell the two apart, so learns nothing about what they were not shown |

## Narrowing a tile to some people

A `people` field shows the family's faces and keeps the ids picked. The widget decides what none picked means; for "Everyone's day" it means everyone.

```ts
{ kind: 'people', key: 'people', label: 'Whose day', description: 'Nobody picked shows everyone.' }
```

A person who has since left the family is still in the stored ids, so filter the family by the ids, not the ids by the family, and fall back to everyone when nobody picked is left.

## A widget for one kind of thing

A widget that shows one thing, a person's day or one plan, says the kind of thing it is for with `subject`, `'person'` or `'<module>.<noun>'`. The gallery then offers it only on a board whose subject is of that kind (`docs/modules.md` section 7), and the tile reads which one from `useFrame().subject`:

```ts
defineWidget({ id: 'design.thing', name: 'The thing', subject: 'design.thing', ... })
// in the tile: const id = useFrame()?.subject?.id;
```

`isPersonal: true` is the same as `subject: 'person'`, and a widget that gives both with another kind is refused when it is declared. A widget with no `subject` is offered on every board and may still read `useFrame()?.subject` to narrow what it shows. A widget for one kind that a page puts on a board with no subject by its `defaults` is drawn with `useFrame()?.subject` undefined, and decides for itself what that means. The catalogue lists each widget's `subject`.

A widget can also arrive on a board from a page's suggestion (`suggests`, `docs/modules.md` section 7) with its size and settings already filled in, so its `parse` must accept settings it did not write itself, and fall back rather than throw on any it does not understand.

## A widget that needs another module

A tile that reads two modules says which other module it needs with `needsModules`, a list of module ids. It is offered only while every one of them is switched on; a placed tile is skipped, and keeps its place, while one is off (`docs/modules.md` section 7). A widget never checks a switch itself:

```ts
defineWidget({ id: 'design.needs', name: 'Needs Money', needsModules: ['money'], ... })
```

A module whose page is kept from the reader is still on, so the tile is still offered and asks the server for what that reader is sent. The catalogue lists each widget's `needsModules` as `needs`. `needs` on `defineWidget` is a different list: the outside systems a widget reads (`docs/modules.md` section 7).


## A widget that needs data

A tile that reads another module's number says which with `needsOutputs`, a list of output keys from `GET /outputs`, such as `fitness.miles`. One line covers every case: while any of them is not offered to this reader (its module is off, its outside system is not connected, or a parent keeps it from them) the widget is left out of the gallery and a placed tile is skipped with its place kept, as with `needsModules`. Until the list has answered, or when it fails, the widget stays: only a clear no leaves it out, and the tile says when it cannot read its number. The catalogue lists the keys as `needsOutputs`.

```ts
defineWidget({ id: 'design.miles', name: 'Miles', needsOutputs: ['fitness.miles'], ... })
```
## What a tile reads, fetched before the board opens

A widget says what it reads on its first draw with `reads: (settings, now) => [...]`: the query options its own hooks run. Keep them in one place: the hook spreads the same function (`useQuery({ ...eventsQuery(from, to), refetchInterval })`) and `reads` returns it through `tileRead` (`reads: (_settings, now) => [tileRead(eventsQuery(now.today, now.today))]`), so the key and the request can never drift apart. Leave out what the tile reads only later (a picker, a sheet, a second step).

The platform uses it to ready a board before anyone opens it (`shared/board/warm.ts`, `useWarm`). Once the page on the screen has drawn and the main thread is idle, it fetches each dock tab's board (its arrangement, then every placed tile's reads), in dock order, two reads at a time. It does it again after a sign-in and a wake. A tab's intent (a pointer over it, a focus, a touch starting) fetches that one board at once. Nothing is fetched while the idle photos show, when the browser asks to save data, before the server has said which pages this reader has, or for a page it did not give them. A parents-only tile is not fetched for anyone else. Everything is asked as the reader the screen is now and stops when the reader changes; a read in flight is called off by the drop (`forget.ts`). A read already fresh is not asked again, and what is fetched stays fresh the usual way, by events and the routes' tells. No polling.

The board itself is named on the page's route in the manifest: `board: { key, defaults }`, the same two the page gives `BoardPage`. A page with no `board` is not fetched ahead.

## A tile already filled in

A module can offer a tile already set up from another widget: "Miles this
week" is the Number tile following `fitness.miles` over the week. It is a
`defineReadyTile` in the manifest's `readyTiles`: the widget by id, a size,
its settings, and `follows`, the follow field and the `OutputAsk` that goes
in it. The gallery shows it under the module that brings it, and only to a
reader the server offers that output (`GET /outputs`). With `isPersonal`,
adding it on a family board asks "Which of you?", offering only the people
the output's `personIds` names, and puts that person in the ask; on a
person's own board it is theirs, and it is not offered there when that person
is not in `personIds`. The widget must be one a parent
can add more than once, and `readyTileProblems` checks the rest in
`app/modules.test.ts`.

## A goal template's board

A `goalTemplate` (`docs/modules.md`) starts a new goal's board with tiles it names by widget id, such as `goals.goal` beside its own module's widgets. A string is not an import, so the layering rule does not stop it. A tile of another module keeps that module's rules: it is dropped while that module is off or when its `needsModules` or `needs` are not met, and its size must be one of that widget's `sizes`. `templateProblems` checks the names and sizes over the real list.

## The grid a board is on

A board can be on a grid of squares: so many cells across the screen and so many down (`BoardGrid`, 4 to 8 across and 2 to 4 down). The grid is part of the board, saved with its tiles (`grid` on `PUT /boards/{key}`), and a parent sets it while arranging from More, "Grid size": a small picture of the grid, dragged or tapped to the corner it should reach. A page says the grid it starts on with `grid` on `BoardPage` (or on `useBoardLayout`); a board with none shares the height of the screen between its rows, as every board did before.

On a grid, a cell is the biggest square that lets that many across and down show at once, and rows past that scroll. A widget does nothing for this: tiles are drawn for a cell about as wide as the wall's at six across, and `TileGrid` shows each one bigger or smaller to suit the cell it got. A phone stacks the tiles and draws them as they are.

What that means for a widget: it is scaled, not rearranged. A tile that should show more when it is given more cells still has to draw for its `size`.

### A board that fits its window

Every board page fits its window: `fits` on `BoardPage` is on by default, and a page that turns it off says why on the line above (`// fits off: why`); a page that composes `Board` itself passes `fits`. `app/boardsFit.test.ts` reads every module's pages from the registry and holds them to it. On a window wider than tall the board fits between the header and the dock: the rows share that height down to `--wall-row-least` (12.5rem). No tile is taller than the room shows (`mostRows` in `boardFit.ts`): a tall tile, or one grown to hold its content, takes at most that many rows and steps down inside them. No part of the next row shows: a board that does not fit is pages of whole rows, using the full height, and at rest a page draws only its whole tiles. Dots at its right edge, one a page, mark the page showing in the theme's active color; each is a button named "Page 2 of 3" with a touch-sized hit area. A dot, a swipe, a turn of the wheel, or Page Up and Page Down on the dots move one page, and the board always rests on a page. It goes back to page 1 when the wall goes idle or the page is left. On the last page the tiles keep their size and sit at the top. While arranging, the board scrolls freely: a held tile carried to the top or bottom edge moves the board with it, a tile's Move earlier and Move later carry it across a page, and the dots still go to each page. The dots are the board's (`BoardPages` in `shared/board`, drawn with `PageDots` from `@/shared/ds`), never a module's. A tile draws into the box it gets: a list shows as many whole rows as fit and says "+N more", a picture shrinks, a sentence fits or is left out whole. A tile there never ends under a fade. On a window taller than wide the tiles stack and the page scrolls, as on any other page.

`isGrowing` on a `Tile` or `WidgetTile` is the exception on a fitted board, for a tile whose content cannot shrink to its box (a month grid, a week of rows that must all show). Its row grows to hold it and the other rows stay as they are. Keep it rare: a tile that can draw to its box does. The layout report notes a growing row that pushes a board past its window.

## Rules that still hold

- A widget's id starts with its module's id, and a module never imports another: a board names a widget by its id string.
- A widget only the parents should see is `isParentsOnly`, and its line in `internal/modules` ties it to a page (`Seen`), whose rule then decides who is sent its tiles; every widget has a line there, and a test holds the two lists equal (`docs/visibility.md`, Tiles). A board with no tile its reader is sent reads as one nobody arranged and draws its defaults, so a parent who takes every tile off a board gets its defaults back; one that shows one person's things is `isPersonal` and reads who from `useFrame().personId`; one for another kind of thing names it with `subject`.
- A widget never names a color or a theme, and its `parse` never throws and returns every key it keeps.
