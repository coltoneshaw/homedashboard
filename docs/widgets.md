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
   | `follow` | the id of a number another module keeps, or `''` | linking the tile to data |
   | `people` | the ids of the family members picked | narrowing the tile to some people |

   Any field can have `isShown: (settings) => boolean`, for one that only applies sometimes: the numbers typed by hand are not asked for once a tile is linked. A field that is not asked is not checked.

   A parent sets a tile by pressing the sliders on its handle while arranging. The tile opens off the board, the size it is on it, beside its fields, and redraws as each answer is given. Save keeps it; leaving any other way keeps nothing. A widget gets this by having settings and writes none of it.

   A widget with nothing to set uses `parse: noSettings`. A setting no field covers (which goal) keeps a hand-written `parse` and `Settings`, as `goals.goal` does.

4. **Draw it in one `WidgetTile`.** Give it a `label`, and say whose it is (`owner`) and how much it matters (`emphasis`), never a colour. Hand it a `query` and it draws loading, failed and empty the same as every other tile. While the outside system is not connected, give `notConnected={{ title, detail, action }}` and the tile draws the not-connected notice instead (it is neither the error nor the empty state). The tile only does not draw the query; a widget whose query would fail while not connected turns it off itself (`enabled: isConnected`) or makes none. Give it only while it is true; when the key arrives it goes away with no code change. A not-connected widget is still offered in the gallery, and its preview shows the notice. A read the server answers with 423 draws "Locked" (with an Unlock button only on a wall a parent can open with their PIN, which then reads again). A 403 draws "Not shown here" and nothing else: no server wording, no name, no hint at what is hidden. Neither falls into "This did not load".

5. **Give the gallery something to show.** The gallery draws every tile in its starting shape, a little over half size.
   - A widget a parent fills in starts empty, so give it `preview`: the settings to draw it with there.
   - A widget whose content is fetched gives `Preview`: a component that draws the tile with made-up content, so the gallery never waits and never shows the family's own things. The calendar's three tiles do this.
   - Anything else is drawn as it would be added.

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

A `follow` field lets a parent link a tile to a number a module publishes, in place of keeping it up by hand.

- **The widget** declares the field and reads the link with `useFollowed(settings.follow)`. It gets a state back: `loading`, `failed` (with `error` and `retry`), `unlinked` (nothing followed), `gone` (what was followed is no longer sent) or `ready` (with the `metric`). Pass it to `WidgetTile` as `followed`, with `ifUnlinked` for the tile as it is by hand, and the shared loading, error and empty states are drawn; the render child gets the metric. `goneTitle` and `goneDetail` word the gone state for the tile.

  ```ts
  { kind: 'follow', key: 'follow', label: 'Follow', types: ['limit'] }
  ```

  `types` narrows what is offered: a tile that only makes sense for a budget category offers only those.

- **A module** publishes numbers by giving `metrics` on its manifest: a query key under its own id and a `read` that asks its server and answers with the numbers (`modules/money/metrics.ts`). Each number has an id, a name, the screen it lives on, a type, and where it stands now (`progress`, `status`, and a `history` when it has one). They are fetched the first time a tile, a `follow` field or a goal asks, and again when the module tells of a change.

- **Who can link to what is the server's answer.** The module's endpoint asks `kit.Sees` and sends each reader only the numbers they may see (`docs/visibility.md`), so every number that arrives is offered and shown, on any board. Nothing in the browser holds one back: a tile linked to a number its reader is not sent shows the `gone` state, and a `follow` field with nothing to offer is not asked. The same tile on the wall and on a parent's phone can so show two different things.

A linked tile should say three things, as the basic tiles do: what it is linked to (its label, when it has no title of its own), where that lives (`place`, as the hint) and how it is going (`status`, as a `GoalStatus`). `goalStanding` gives the sentence under a figure: "52% of the limit used".

### What linking can and cannot do today

| | |
|---|---|
| Can | On any board, link Progress or A number to any budget category the reader is sent; see the result before saving; unlink again; leave without keeping anything |
| Can | Publish a count from any module: `progress: { kind: 'number', value, target, unit }` is drawn as "7 of 18 jobs" with no new code |
| Cannot | Show an amount to anyone but a parent. Money publishes shares (how far, not how much) to the family view, a child and a locked wall, on purpose; a parent who has tapped their PIN is also sent the amounts (`amounts`, `...Cents`), and a tile shows them only when they are in the answer, never by a rule of its own |
| Cannot | Link to a date, a list or a person's things. A metric is one figure against a target |
| Can | Give a linked number to some of the family: a parent sets who sees the category in Admin, Visibility, and the server sends it to them and nobody else |
| Cannot | Tell a reader that a tile is linked to something they may not see. The tile draws the `gone` state, the same as for a number that was closed: a reader cannot tell the two apart, so learns nothing about what they were not shown |

## Narrowing a tile to some people

A `people` field shows the family's faces and keeps the ids picked. The widget decides what none picked means; for "Everyone's day" it means everyone.

```ts
{ kind: 'people', key: 'people', label: 'Whose day', description: 'Nobody picked shows everyone.' }
```

A person who has since left the family is still in the stored ids, so filter the family by the ids, not the ids by the family, and fall back to everyone when nobody picked is left.

## The grid a board is on

A board can be on a grid of squares: so many cells across the screen and so many down (`BoardGrid`, 4 to 8 across and 2 to 4 down). The grid is part of the board, saved with its tiles (`grid` on `PUT /boards/{key}`), and a parent sets it while arranging from "Size of the grid": a small picture of the grid, dragged or tapped to the corner it should reach. A page says the grid it starts on with `grid` on `BoardPage` (or on `useBoardLayout`); a board with none shares the height of the screen between its rows, as every board did before.

On a grid, a cell is the biggest square that lets that many across and down show at once, and rows past that scroll. A widget does nothing for this: tiles are drawn for a cell about as wide as the wall's at six across, and `TileGrid` shows each one bigger or smaller to suit the cell it got. A phone stacks the tiles and draws them as they are.

What that means for a widget: it is scaled, not rearranged. A tile that should show more when it is given more cells still has to draw for its `size`.

## Rules that still hold

- A widget's id starts with its module's id, and a module never imports another: a board names a widget by its id string.
- A widget only the parents should see is `isParentsOnly`; one that shows one person's things is `isPersonal` and reads who from `useFrame().personId`.
- A widget never names a colour or a theme, and its `parse` never throws.
