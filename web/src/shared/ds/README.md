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

## Adding a base

When two screens style the same Mantine component the same way by hand, that
is a base waiting to be named. Add it to `base/` with a prop that says what
it is for (never a colour), a map from that to Mantine's props, and its
entry on `/design`; then add its Mantine name to the restricted imports in
`eslint.config.js`, so the next screen has one way to write it.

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
