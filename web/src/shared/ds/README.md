# The design system

Everything a wall screen is drawn with. Screens import from `@/shared/ds` and
nowhere deeper (lint-enforced), and every part is shown with its usage at
`/design`.

| Folder      | What is in it                                                                                                                        |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `base/`     | `Button`, `Badge`, `Callout`, `Text`, `Title`, `Panel`: what every screen is built from                                              |
| `theme/`    | Tokens, the Mantine theme, presets, the one `ThemedMantine` provider                                                                 |
| `layout/`   | `WallScreen`, `Tile`, `TileGrid`, `Sheet`, `WallHeader`, `PageBar`, `Dock`, `SchemeToggle`, `Notice`                                 |
| `people/`   | `PersonAvatar`, `PersonCard`, `FacePicker`, `PinPad`                                                                                 |
| `tasks/`    | `TickRow`, `TaskListBlock`, `ChoreCard`                                                                                              |
| `calendar/` | `DaySchedule`, `WeekAhead`, `ComingUp`, `WeekStrip`, `MonthGrid`                                                                     |
| `progress/` | `Segments`, `PaceBar`, `MarkRow`, `Ladder`, `Countdown`, `StarRow`, `GoalCard`, `GoalDrawing`, `GoalStatus`, `GoalSheet`, `GoalForm` |
| `rewards/`  | `StarBank`, `RewardTile`, `SpinWheel`                                                                                                |
| `meals/`    | `DinnerBlock`, `MealWeek`, `MealCard`, `MealSheet`, `GroceryList`, `StockList`, `DinnerPicker`                                       |

## Rules

- **Mantine first.** Before drawing anything, look for it in Mantine: `@mantine/core`, `@mantine/dates` and `@mantine/schedule` are installed. The schedule and month views, stars (`Rating`), the PIN display (`PinInput`) and dots (`ColorSwatch`) are Mantine components with the wall's styles.
- **Bases say what they are for.** A button, a badge, a message, words, a
  heading and a box come from here, not from Mantine (lint-enforced outside
  this folder): `<Button kind="family">`, `<Badge tone="attention">`,
  `<Callout kind="error">`, `<Text kind="strong" tone="quiet">`, `<Title
  order={3}>`, `<Panel kind="lane">`. The
  kind or tone is the meaning; the colour and variant follow from it, so a
  change of look is made once, in `base/`. Each is Mantine underneath and
  takes its other props (`size`, `leftSection`, `component={Link}`).
- **Then compose.** A part is a base or a Mantine component styled by the
  theme, or a composition of them. Layout and inputs are plain Mantine:
  `<Group>`, `<Stack>`, `<SimpleGrid>`, `<TextInput>`.
- **Values live in `theme/tokens.ts` only.** Components use theme keys
  (`md`, `sun`) and CSS variables. `yarn lint` fails on a raw colour, a raw
  length or a numeric size prop anywhere else.
- **Parts take data, not queries.** No fetching and no module imports here; a
  module fetches and passes props.
- **Colour means something.** Dark is the one most important thing on a
  screen, yellow is the whole family, a person's colour is that person, coral
  is "needs attention" and nothing else.

## The bases

| Base                      | A screen says                                                                         | Instead of Mantine's |
| ------------------------- | ------------------------------------------------------------------------------------- | -------------------- |
| `Button`                  | `kind`: primary, family, quiet, soft, danger, soft-danger                             | `Button`             |
| `IconButton`              | `label` (always), `kind`: primary, quiet, soft, soft-danger, ghost                    | `ActionIcon`         |
| `Badge`                   | `tone`: strong, plain, family, good, attention, urgent; or `personColor`              | `Badge`              |
| `Callout`                 | `kind`: error, success, info                                                          | `Alert`              |
| `Text`                    | `kind`: body, strong, label; `tone`: plain, quiet, attention                          | `Text`               |
| `Title`                   | `order`                                                                               | `Title`              |
| `TextLink`                | `kind`: link, plain                                                                   | `Anchor`             |
| `Panel`                   | `kind`: plain, outlined, surface, accent, contrast, fill, lane, dashed, group, urgent | `Paper`, `Card`      |
| `DataTable`               | `columns`, `rows`, `actions`, `empty`                                                 | `Table`              |
| `Dialog`, `ConfirmDialog` | `title`; for a yes or no, `confirmLabel` and `onConfirm`                              | `Modal`              |

Still plain Mantine, on purpose: layout (`Group`, `Stack`, `SimpleGrid`,
`Box`, `Grid`), which carries spacing and no meaning; form inputs
(`TextInput`, `NumberInput`, `Switch`, ...), which `CrudAdmin` already wraps
for Admin; and `UnstyledButton`, which has no look to choose.

## Adding a base

A base is due when two screens style the same Mantine component the same way
by hand, or when a screen has to pick a colour, a weight, a border or a
variant to get what it means. Then:

1. **Name what it is for.** Write the list of meanings first (`kind` for what
   a thing is, `tone` for how loud it is), from the screens that need it.
   Reuse the words the other bases use: primary, quiet, soft, danger,
   attention, urgent. Never a colour name.
2. **Write it in `base/`**: a map from each meaning to Mantine's props, and a
   component that takes the meaning, applies the map and passes the rest
   through. Leave the look props (`color`, `variant`, `c`, `fw`, `bg`) out of
   its type. Wrap it in `createPolymorphicComponent` if screens need
   `component={Link}`. `Button.tsx` is the shortest example.
3. **Export it** from `index.ts`, show it on `/design` with a snippet in
   `usage.txt`, and add a case to `base/base.test.tsx`.
4. **Close the door**: add the Mantine component's name to the restricted
   imports in `eslint.config.js`, and fix what lint then finds. Now there is
   one way to write it.
5. **Check nothing moved**: screenshot the screens before and after. A base
   that changes how a screen looks is a design change, and says so.

Adding a meaning to a base that exists is steps 1 and 2 only: a new key in
its map. A new look for an existing meaning is a change to the map, and every
screen follows.

## Adding a part

1. Put it in the family folder, with a doc comment saying when to use it.
2. Export it from `index.ts`.
3. Add it to `/design` (`modules/design`) with a usage snippet in `usage.txt`.
   The page's test fails if a part has no snippet.
4. Test what a person sees, through `test/renderUi`.

## Goals

A goal is one of six kinds (`GoalProgress` in `progress/goalProgress.ts`): reach a number, stay under a limit, keep a rhythm, make time, follow a plan, look forward. Everything that shows a goal works from that one value:

- `GoalDrawing` picks the picture for the kind. With `isFilling` it grows or shrinks to the space left in its tile, so the same goal can be a small square or a large tile.
- `goalStanding` says where it stands in words. Money goals set `isPercentOnly` and never show an amount.
- `GoalCard` is the tile, `GoalSheet` the full-screen view, `GoalForm` adds or edits one.

A new kind is added in `goalProgress.ts`, `GoalDrawing.tsx` and the kinds list in `GoalForm.tsx`. Screens do not branch on the kind.

## Wall screens

A wall screen is `WallScreen` (theme, header, content, dock) with `Tile`s inside. A screen reaches it through `Screen` in `@/shared/board`, which fills the dock from the modules.

A tile's `size` is cells across by cells down: `"1x1"`, `"2x1"`, `"2x2"`, `"6x1"` for a whole row of the wall. In a `TileGrid rows="fixed"` every row is one unit tall, so the size alone decides how big a tile is and what is inside scales to fit; `rows="fit"` shares the height of the screen instead. A tile never takes more columns than the grid has, so the same sizes stack on a phone. `wallColumns` sets the column count on the wall itself, which is wider than the widest named breakpoint.

A board the family can arrange is not built from `Tile` directly: see `@/shared/board` and `docs/modules.md`.
