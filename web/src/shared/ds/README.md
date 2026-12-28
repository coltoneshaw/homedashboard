# The design system

Everything a wall screen is drawn with. Screens import from `@/shared/ds` and
nowhere deeper (lint-enforced), and every part is shown with its usage at
`/design`.

| Folder      | What is in it                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `base/`     | `Button`, `Badge`, `Callout`, `Text`, `Title`, `Panel`: what every screen is built from                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `theme/`    | Tokens, the Mantine theme, presets, the one `ThemedMantine` provider                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `layout/`   | `WallScreen`, `Tile`, `TileGrid`, `Sheet`, `WallHeader`, `PageBar`, `Dock`, `SchemeToggle`, `Notice`, `ScrollList`, `ScrollPanel` (a list that scrolls in its panel or tile with a More button), `FitText` (words grown to fill their room; used by the Glance parts), `PopOut` (a list over the page, only as tall as its rows: about a third of the wall, and on a phone it rises from the bottom only as high as it needs; a person's list is headed by their color, face and what is left today)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `people/`   | `PersonAvatar`, `FaceRow` (whose something is: small faces in one row that never wraps), `PersonCard`, `FacePicker`, `PeoplePicker` (the faces of a `Form` people field: one or several, picked is the accent fill and a check, each face a finger's size; who is offered is the caller's rule; exported when a screen needs it outside a form), `PinPad` (number keys and OK, the same for everyone: a dot for each digit typed, never how many a PIN has), `MoreForParents` (says one bit: there is more; a module passes it the flag its list answer carried)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `tasks/`    | `TickRow`, `TaskListBlock`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `lists/`    | `FitList` (every list in a tile), `ListRow`, `RowList`, `CategoryBars`, `rowsForSize`, `countOf`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `calendar/` | `DaySchedule` (a narrow column gets a taller hour and writes a title on two lines with its time), `WeekAgenda` (days wrap into as many columns as hold a whole word), `WeekAhead`, `ComingUp`, `WeekStrip`, `MonthGrid` and `RollingGrid` (a press on a day opens it), `DayPopOut` (a day opened from a month: its events with times, Add event), `DaySquares` (a month, a week, or with `span="year"` a goal's year of windows in their looks and a key)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `progress/` | `Segments` (sizes up to `xl`), `GlanceLines`, `GlanceNumber`, `GlanceRing` (a tall tile's one big thing, its words beside it when wide), `CountStrip`, `PaceBar` (`weight="band"` is Money's 16 tall bar, with toned `marks`, a `scale` and a `track`), `MarkRow` (done, missed, caught up, skipped, left out), `Ladder` (a `window` of steps), `Trend` (percentages, or real `values` with a `due` line; one look on every page: a gradient under the line drawn to the tile's edges, a dot on each point marked `isMarked`, a second line dashed with no fill, one line weight; `isAxis` puts labels under and drops the read-out, with its own `domain`, a `beside` line and `yTicks` it blanks while numbers are hidden), `ValueBars` (a short history, the latest active), `Barbell` (a loaded bar, plates edge on), `DotLine` (the last few values as dots, the next one ahead), `StepList`, `Countdown`, `StarRow`, `writeNumber` (every followed number written one way from its value, `of`, unit and words: a word for one and for many, at most its decimals) |
| `rewards/`  | `StarBank`, `RewardTile`, `SpinWheel`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `meals/`    | `DinnerBlock`, `MealWeek`, `MealCard`, `DinnerMarks` (the row under a dinner: cook, time, to-dos; wraps whole items), `MealSheet`, `GroceryList`, `StockList`, `DinnerPicker`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |

## Rules

- **Mantine first.** Before drawing anything, look for it in Mantine: `@mantine/core`, `@mantine/dates` and `@mantine/schedule` are installed. The schedule and month views, stars (`Rating`), the PIN display (`PinInput`) and dots (`ColorSwatch`) are Mantine components with the wall's styles.
- **Bases say what they are for.** A button, a badge, a message, words, a
  heading and a box come from here, not from Mantine (lint-enforced outside
  this folder): `<Button kind="family">`, `<Badge tone="attention">`,
  `<Callout kind="error">`, `<Text kind="strong" tone="quiet">`, `<Title
  order={3}>`, `<Panel kind="lane">`. The
  kind or tone is the meaning; the color and variant follow from it, so a
  change of look is made once, in `base/`. Each is Mantine underneath and
  takes its other props (`size`, `leftSection`, `component={Link}`).
- **A list in a tile is a `FitList`.** It takes the room the tile has left,
  draws only the rows that fit whole and ends with "+N more" (to the tile's
  sheet or full list, with `onMore`). With `isScrolled`, where boards fit
  the window, it draws every row and scrolls inside the tile with a More
  button instead: for rows the family reads through at the wall. It keeps a floor of whole rows: three
  where the tile grows with what is in it (a phone, a scrolling page), one
  where something fixes the tile's height, all when there are fewer. The
  floor is the measured foot of those rows, and the line keeps a finger of
  room under them. Where the room cannot hold one row and the line, the line
  shows alone, and the layout report counts that as an `empty` fault. A list
  never clips itself with overflow hidden or scrolls inside a tile on a
  board. A `ListRow` goes in a `RowList`, where it marks itself as a list
  item, or in a `FitList`, which marks each row itself, so the row does not.
  A row's `lead` is drawn before the name (a face, a mark, a time) and its
  `secondLine` is quiet words under the name, one line, cut with a title.
  `nameWraps` lets a name that is a sentence (a log entry) wrap instead
  of being cut.
  A `RowList` given a `total` ends with a `MoreLine` ("+N more") for the
  rows it was not given, as a `StepList` does for steps past its `limit`.
  On a phone the name takes the larger item-name size; `nameSize="regular"`
  keeps it at body size, for a tile that fits many rows.
  A tile whose content still runs past its foot fades there, except
  on a board that fits its window (`fits`), where no tile ends under a fade.
  Cards (`isCards`) are wide by default, for a card of words. A picture
  with a title is `cardWidth="narrow"`, two across on a phone. A poster, a
  picture of a fixed shape, is `cardWidth="poster"`: the cells share the row's
  width, so the rows reach the tile's far edge, and the picture keeps its shape.
  Its card is a `FitCard`: the picture (a `FitPoster`) over its words, or beside
  them when the cell is twice a picture wide or more. Cards of a short name and a state,
  such as rooms, are `cardWidth="pair"`: two across while each has 10em, else
  one. Never set a font size around a list to fit more cards.
- **Words are whole, or one press from whole.** A name or title wraps; it is
  not cut. The one exception is a clamp inside something pressable that opens
  the thing (a poster, a card): clamp it with `lineClamp` and say
  `isWholeOnTap` on its `Text` or `Title`. Never for a label, a setting or a
  to-do's text: those wrap and are never clamped. The words stay whole in the
  DOM, so a screen reader reads them all. Nothing stops a module marking text
  that is not pressable; the layout report checks where each mark is, counts
  one outside a button, link or pressable tile as cut, and checks that rule on
  its own fixture before it runs.
- **Then compose.** A part is a base or a Mantine component styled by the
  theme, or a composition of them. Layout and inputs are plain Mantine:
  `<Group>`, `<Stack>`, `<SimpleGrid>`, `<TextInput>`.
- **Values live in `theme/tokens.ts` only.** Components use theme keys
  (`md`, `sun`) and CSS variables. `yarn lint` fails on a raw color, a raw
  length or a numeric size prop anywhere else.
- **Parts take data, not queries.** No fetching and no module imports here; a
  module fetches and passes props.
- **Icons are drawn one way.** An icon is `<Icon of={IconPencil} />` or the
  `icon` of an `IconButton`, never a Tabler icon with a `size` or a color of
  its own. There are six sizes (`iconPx` in the tokens) and one weight of
  line. Its `tone` is its state: `quiet` is there and not in use, `active` is
  on, `disabled` cannot be used. An icon that is pressed is an `IconButton`,
  which has the same three states: gray at rest, the accent under the pointer
  or when `isActive`, fainter when disabled. Words are never pure black, so
  an icon is never the darkest thing on a line.
- **A person's color is one of a list.** `personColours` in the tokens is
  every color a person can be: pale, and none of them a color the screen
  says something with. A theme's `active` is strong, is what an icon that is
  on is drawn in, and is nobody's.
- **An amount on a tile is a `Figure`.** A count or an amount a module
  draws in words goes through `<Figure value="1,250" />`, so the eye at the
  top of the wall hides it with the rest: a mark as wide as the digits, named
  "Hidden", and no digits in the page. A drawing with numbers on it reads
  `useIsNumbersHidden()` and keeps its shape without them. It changes how the
  screen looks to someone in the room and nothing else; the numbers are still
  in the browser. `web/src/app/figures.test.ts` refuses a module that formats
  a number without importing `Figure`.
- **Color means something.** Dark is the one most important thing on a
  screen, yellow is the whole family, a person's color is that person, coral
  is "needs attention" and nothing else. One named exception: a chart's money
  out (`flowColour.out`) is coral beside its money in, never alone and never
  as a state.

## Color, icons and themes

Every color on a screen is one of these, and each says one thing. A screen
never names one: it says `kind`, `tone` or whose something is, and the theme
answers.

| Color                | It says                                        | Where it comes from                          | Reached with                                                                                |
| -------------------- | ---------------------------------------------- | -------------------------------------------- | ------------------------------------------------------------------------------------------- |
| Primary (dark)       | the one most important thing; the main button  | the theme's `primary`                        | `Button kind="primary"`, `Badge tone="strong"`                                              |
| Family (yellow)      | all of us                                      | the theme's `accent`                         | `Button kind="family"`, `Badge tone="family"`                                               |
| Date (pale yellow)   | a date that matters: a birthday, a holiday     | the theme's `accent`, palest (`--wall-date`) | the calendar's `EventLine` with a `kind`                                                    |
| Now (dark)           | the time now on a day                          | the color of the words (`--wall-text`)       | the day view's now line and its pill                                                        |
| Active               | on, picked, the one being used                 | the theme's `active`; Admin's own accent     | `Icon tone="active"`, `IconButton isActive`, hover                                          |
| Attention (coral)    | someone should look at this                    | tokens                                       | `tone="attention"`                                                                          |
| Urgent, danger (red) | it failed; it removes something                | Mantine                                      | `tone="urgent"`, `kind="danger"`, `kind="soft-danger"`                                      |
| Good (green)         | done, on, working                              | Mantine                                      | `Badge tone="good"`                                                                         |
| Money in, out        | money in (green); beside it, money out (coral) | green-8 and coral-7, every theme             | `flowColour.in`, `flowColour.out`, side by side on a chart                                  |
| Quiet (gray)         | there, and not in use; not yours to press      | the theme's dimmed text                      | `tone="quiet"`, a soft `IconButton` at rest, a locked `TickRow` (faded to 0.8, with a lock) |
| Done (gray, lighter) | finished                                       | tokens, `surfaces.*.done`                    | a done `TickRow`                                                                            |
| A person's           | theirs                                         | `personColours`, picked in Admin, People     | `personColor`, `PersonAvatar`                                                               |
| Plate paint          | nothing: a plate's weight, as in a gym         | tokens, fixed on every theme                 | `Barbell` only                                                                              |

- **A person's color is one of a list, and theirs alone.** `personColours`
  in `theme/tokens.ts` is every color a person can be. They are pale, and
  none is a color from the rows above, so a person is never mistaken for a
  state. The server refuses a second person with the same color, and Admin
  offers only the ones nobody has.
- **A theme changes four colors and nothing else**: `ground`, `primary`,
  `accent` and `active` on a `WallPreset` (`theme/presets.ts`). A test holds
  each one legible in both schemes, and `active` out of the people's list
  and well clear of red, coral and yellow: Christmas lights what is on in
  spruce green, not in its banner's red.
  In CSS, what is on is `var(--wall-active)`; it is set for Admin too.
- **Words are never pure black.** The wall's are its ink and Admin's a dark
  gray, so nothing drawn beside them has to be black to be seen.

### Icons

| Size | Drawn at | For                                           |
| ---- | -------- | --------------------------------------------- |
| `xs` | 14       | inside a small mark                           |
| `sm` | 16       | beside small words; in a row of a list        |
| `md` | 20       | beside a line of words; in a button (default) |
| `lg` | 24       | a heading's icon                              |
| `xl` | 32       | the picture on a tile                         |

| State        | An `Icon` says     | A soft `IconButton` shows it                                                   |
| ------------ | ------------------ | ------------------------------------------------------------------------------ |
| inactive     | `tone="quiet"`     | at rest: gray                                                                  |
| active       | `tone="active"`    | under the pointer, focused or `isActive`: the active color on a pale pad of it |
| disabled     | `tone="disabled"`  | `disabled`: fainter, and it does not answer                                    |
| wants a look | `tone="attention"` | (a `Badge` or a notice says this, not a button)                                |

A `float` icon button is the one exception to picking a size: it is drawn
small (30 pixels up to a laptop, 43 on the wall) over what it works on, and
takes a press across a larger invisible area (45 and 64), so a finger on a
phone and a hand at the wall both hit it. Whatever holds floats in a row sets
their gap to `var(--wall-float-apart)`, so their hit areas meet and never overlap.

An icon with no tone is the color of what it sits in. An `IconButton` draws
its `icon` at six tenths of its own size, so `size="sm"`, `"md"` or `"lg"` on
the button is the only size there is to pick. Lint refuses a Tabler icon
drawn directly (`<IconPencil />`) anywhere but in these two parts; the one
exception is a star filled with the color of whoever earned it, marked where
it is.

## The bases

| Base                      | A screen says                                                                                                                                                                                                                                               | Instead of Mantine's                    |
| ------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------- |
| `Button`                  | `kind`: primary, family, quiet, soft, danger, soft-danger, bare                                                                                                                                                                                             | `Button`                                |
| `Icon`                    | `of` (a Tabler icon), `size`: xs, sm, md, lg, xl; `tone`: inherit, quiet, active, disabled, attention                                                                                                                                                       | an icon with a size and a color by hand |
| `IconButton`              | `label` (always), `icon`, `kind`: primary, quiet, soft, soft-danger, ghost, float, float-danger; `isActive`                                                                                                                                                 | `ActionIcon`                            |
| `Badge`                   | `tone`: strong, plain, family, good, attention, urgent; or `personColor`                                                                                                                                                                                    | `Badge`                                 |
| `Callout`                 | `kind`: error, success, info, attention, family; an optional `icon`                                                                                                                                                                                         | `Alert`                                 |
| `FailCallout`             | `error`: an Error or the sentence; nothing draws nothing. The one "That did not work" for a change that failed                                                                                                                                              | `Callout kind="error"` by hand          |
| `Text`                    | `kind`: body, strong, label, code; `tone`: plain, quiet, attention, urgent                                                                                                                                                                                  | `Text`                                  |
| `Title`                   | `order`; `isHeading={false}` for a number drawn big (a span, not in the outline)                                                                                                                                                                            | `Title`                                 |
| `Facts`                   | `label` (for a screen reader), `facts`: name and value pairs, one to a line, values lined up                                                                                                                                                                | `Facts`                                 |
| `TextLink`                | `kind`: link, plain; `isStandalone` (a link on its own gets a touch-size hit area)                                                                                                                                                                          | `Anchor`                                |
| `PressRow`                | `isTall`; `component={Link}` for a link. A row or title that is pressed, as tall as a finger on touch and at the wall                                                                                                                                       | `UnstyledButton`                        |
| `NumberField`             | Mantine's number props. Small stacked steppers with a mouse; two touch-size buttons (Fewer, More) beside the field on touch and at the wall                                                                                                                 | `NumberInput`                           |
| `Panel`                   | `kind`: plain, outlined, surface, accent, contrast, glass, fill, lane, dashed, group, urgent; `personColor` for a fill that is someone's                                                                                                                    | `Paper`, `Card`                         |
| `DataTable`               | `columns`, `rows`, `actions`, `empty`, `onOpen`; cards when the table itself is narrower than `minWidth`, `isScrolling` for a dense one that scrolls in its panel with its first column kept; `name` lets the reader choose the columns, beside a `toolbar` | `Table`                                 |
| `Dialog`, `ConfirmDialog` | `title`; for a yes or no, `confirmLabel` and `onConfirm`                                                                                                                                                                                                    | `Modal`                                 |
| `BottomSheet`             | `title`; a short list rising from the bottom of a phone, round top corners; inside the design system only, not exported                                                                                                                                     | `Drawer`                                |
| `SidePanel`               | `title`, `name` (its width is remembered under it); beside the page, resized by its edge                                                                                                                                                                    | `Drawer`                                |
| `Filters`                 | `fields` (search, pick, many) , what it is narrowed to (`value`, `onChange`), `onClear`                                                                                                                                                                     | selects and checkboxes in a row         |
| `EmptyArt`                | `of`: `cloche`; a very light shadow drawing in a picture's place, "nothing here" (decoration: hidden from a screen reader); inside the design system only, not exported                                                                                     | a gray box with a small icon in it      |
| `Expander`                | `label`, `count`; a heading that folds away the list under it                                                                                                                                                                                               | a caret and a collapse by hand          |
| `Form`                    | `fields` (one `kind` each; `choices` picks several; a textarea takes `rows`, default 2), the draft (`value`, `onChange`), `onSubmit`                                                                                                                        | inputs laid out and checked by hand     |
| `Figure`                  | `value` or its text; hidden with the screen's numbers (`NumbersHiddenContext`, `useIsNumbersHidden`)                                                                                                                                                        | a number formatted into the words       |

The rule holds inside the design system too: every part outside `base/` and
`theme/` is built from the bases, and lint refuses Mantine's own there as it
does in a module. `Sheet` is the one exception, marked on its import.

`Sheet` takes `title`, `lead`, `aside` and `actions`: buttons in its header
after the title and before the close button (a board's Arrange, in
`BoardSheet`). Its body is a column as tall as the sheet, so a part that
takes `flex: 1` is sized to the sheet. A dialog opened from inside it sits
over it, and Escape closes only whichever is in front.

Still plain Mantine, on purpose: layout (`Group`, `Stack`, `SimpleGrid`,
`Box`, `Grid`), which carries spacing and no meaning; a single input that is
the whole control (a search box, a slider on a speaker); and `UnstyledButton`,
which has no look to choose. Two or more inputs with a submit is a `Form`.

## Adding a base

A base is due when two screens style the same Mantine component the same way
by hand, or when a screen has to pick a color, a weight, a border or a
variant to get what it means. Then:

1. **Name what it is for.** Write the list of meanings first (`kind` for what
   a thing is, `tone` for how loud it is), from the screens that need it.
   Reuse the words the other bases use: primary, quiet, soft, danger,
   attention, urgent. Never a color name.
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

## Adding a field kind

`Form` draws one input per field, and a field's `kind` picks the input. The
kinds are text, textarea, secret, color, date, time, select, number, switch,
people, choices, amount, duration, sets, repeat and group. A date is `YYYY-MM-DD` and a time `HH:MM`, both plain
strings. A `select` takes a `description` line under its label and
`isDisabled` for a choice that is shown and cannot be changed yet (the line
says why); the form's `fieldErrors` put a sentence on a plain or a searchable
`select` alike. While `isBusy` is set, Save and Cancel both wait. A new kind (one person, say) is four edits in
`base/`, and every form on the wall and in Admin then has it:

1. **A field type**: an interface with its `kind`, the `key` typed to the
   values it fills (`KeysOf<Values, string>` for a day, `KeysOf<Values,
   number>` for a person's id), its `label`, and whatever it needs to know
   (the earliest day, the people to offer), in `formFields.ts`. Add it to the
   `FormField` union.
2. **Its check** in `problemWith` (`formRules.ts`): the sentence to show when what was typed
   is wrong, or `undefined`. The switch is exhaustive, so the compiler names
   this step if it is missed.
3. **Its input** in `FieldInput` (`Form.tsx`; an input of any size goes in its
   own file, as `AmountInput.tsx` does): the Mantine input, given the label, the
   value, the error and `write`. A person field offers faces, not a list of
   names; take the people as a property of the field, since `shared/ds`
   cannot read the family itself.
4. **Show it** in the Form specimen on `/design` and add a case to
   `base/base.test.tsx`.

Not built yet, and where it goes when a module needs it: a **person** (an id). A field asked only when another has a value has
`isShown: (values) => boolean`, on every kind; a field not asked is not
checked. A form too particular for fields (the PIN pad)
is a part of its own, not a `Form`.

**A repeated group** (`kind: 'group'`) is a list of rows, each row the same few
fields: a heading (`label`), a quiet line (`description`), the row's `fields`
(text, textarea, date, time or select, keyed within the row), a `rowName`
("step"), `addLabel`, the `blank` row a new one starts as, and `max` with
`maxNote` (said when the most is reached). The form's value holds the rows as
an array of plain-word records (declare the row as
`Record<'text' | 'days', string>`, or with a list inside it as
`Record<'name' | 'reps', string> & { sets: Set[] }`: a row is a type alias, and an
`interface` has no index signature to match). The row is the list's element type, so a
field's `key` and `blank` are checked against it. Each row is a
group named "Step 2" with its fields side by side from 768 wide and stacked
below, and a "Remove step 2" button; "Add a step" sits after the last row, a
new row starts blank with the cursor in its first field, and each row's fields
are checked by their own rules after the first try to send. There is no
minimum: a group may be empty. A group is not a board setting.

**How often** (`kind: 'repeat'`) is a rule in the server's shape (`Repeat`: every day, week,
month or year, an interval, weekdays as bits, a month's date or its nth weekday, an end day or a
count), or null for once. Like a calendar's: a short list read from the field's `start` (a
function of the draft that gives the first day), then Custom, a dialog with Every N units, the
weekday chips, the month's date or nth weekday, Ends never, on a day or after N times, and the rule
in one line as it changes. `isAnyDay` (a chore or a to-do) adds "Every week (any day)" and "Every
month (any day)" and lets a week or a month have no day. Once saved, a screen shows the server's
`repeatLabel`, never words of its own.

Three kinds are for a group row, where every value is a string.

**An amount** (`kind: 'amount'`) is a number that may be left empty: `min`,
`max`, `step` (the arrows' step only: it is not checked on send, and a set has no
arrows), a `unit` said at the end of the box ("lb", "min"), `isRequired`.
Empty is held as `""`, never `"0"`, so a screen sends nothing for it, and a typed
0 is held as `"0"` (a body weight): the screen reads the two apart. A comma typed
or pasted is a decimal point ("2,5" is 2.5) and decimals past what the scale holds
are cut; a paste with more than one comma, or a comma followed by exactly three digits
("1,250", which could be a thousands mark), is refused with "Use a point for a decimal:
1.25" at the field and nothing is held. `scale` (a
power of ten) is for a wire that holds tenths or hundredths as integers: the
draft holds the number times the scale and the person sees it divided, so
`scale: 10` shows 250 lb for `"2500"` and holds `"2550"` for 255. What is
typed keeps its point ("12.") until the draft changes from outside.

**A duration** (`kind: 'duration'`) is a length of time typed as "9:01" or
"1:02:05" and held as whole seconds in a string ("541"), empty when nothing is
typed; plain digits are seconds, minutes may pass 59, and `min` and `max` are in
seconds. A valid time is redrawn as the clock when the box is left: 45 becomes
0:45, 3725 becomes 1:02:05.

**A note** (`note(row)` on the group) is a quiet line under a row's fields, tied to the
row for a screen reader: "Last 5 x 5 at 245". The caller works it out (the form
never fetches); `undefined` draws nothing.

**A word for zero** (`zeroLabel: 'Body'` on an amount) is drawn in place of nothing and
of 0 until a number is typed over it, and comes back when the box is left at nothing
or 0. What is held does not change: `""` for empty and `"0"` for a typed 0. A caller
that wants body weight as 0 on the wire reads both `""` and `"0"` as 0, one way.

**A figure** (`kind: 'figure'`, `key` is only a name, `label`, `value(values)`) is a
number or phrase the form works out and shows, not an input: it holds nothing in
the draft, is read as plain text, and is left out while `value` gives `undefined`.
In a group row `value` gets the row.

**A choice that takes a new name** (`isOpenEnded: true` on a `select`, with
`maxLength`): the options are suggestions and any typed name is held as a string.
It is trimmed, kept to `maxLength`, and when it matches an option apart from its
case it becomes that option ("squat" is Squat, not a second lift). This is done again when
the form is sent, so Enter in the box sends the same. The options are plain names (a
`{ value, label }` pair is a type error: the held value is what is typed).

`text` and `textarea` honor `isDisabled` as `secret` does (a screen reader says
disabled, and typing changes nothing), and `textarea` honors `maxLength`.

**Each set** (`kind: 'sets'`) is a nested list inside a row: a quiet button
(`label`, "Each set") until it is opened, then one row for each set, named
"Set 3" with "Remove set 3" (`rowName`), `addLabel`, `max` and `maxNote`, its own
`fields` (amounts, durations, text or choices, keyed within the set; each is
named "Set 3 reps" and drawn with no label of its own; a field's
`isShown(set, row)` sees the row the sets sit in too), the `blank` set,
and `closeLabel` ("Same every set"), which clears the sets and closes it.
`starts(row)` gives the sets a first opening starts with, from the row it sits
in (cut to `max`). While the sets still equal what it gave they follow the row (a
change of Sets, Reps or Weight re-runs it); once one is edited, or the sets were
saved and differ from what it would give, they are left alone, so typed reps are
never overwritten. "Same every set" then "Each set" re-derives on purpose. The row holds the list as an array of plain-word records.
A set is one row at every width, down to 320: its number, a column for each
field named once above the rows (with the unit), and a bin.

    {
      kind: 'group', key: 'steps', label: 'Get-ahead steps',
      description: 'Shown as to-dos on the days before.',
      rowName: 'step', addLabel: 'Add a step', max: 10, maxNote: 'Ten steps at most',
      blank: { text: '', days: '0' },
      fields: [
        { kind: 'text', key: 'text', label: 'What to do', isRequired: true },
        { kind: 'select', key: 'days', label: 'Days before', options: ['0', '1', '2'] },
      ],
    }

**Many choices** (`kind: 'choices'`) fills a list of strings from `options`
(`{ value, label, group? }`): one pressable row per option, like the people
field, under its group's heading (ungrouped options first), scrolling inside
a bounded height when the list is long. Required means at least one. It
writes only values among its options, so a stored value no longer offered is
dropped on the next change; with no options it says "Nothing to choose from
yet." Searching within a long list is not built.

A `color` with `swatches` takes `taken` (a color and the owner's name each): those
swatches are dimmed, ringed, marked with the owner's initial and cannot be picked. A
`select` with `isBig` is a few big presses, an `icon` on each option, one picked and
marked with a check. A form in a flow sets `formId` and `isSubmittedFromBar`, and the
`FlowBar` fixed at the foot (Back, Skip, Next) submits it with `form="<id>"`; `Steps`
shows where the flow is ("Step 2 of 5") and is not a tab list.

## Adding a part

1. Put it in the family folder, with a doc comment saying when to use it.
2. Export it from `index.ts`.
3. Add it to `/design` (`modules/design`) with a usage snippet in `usage.txt`.
   The page's test fails if a part has no snippet.
4. Test what a person sees, through `test/renderUi`.

## Barbell

`Barbell` draws one side of a loaded bar from the front: the shaft, the stop, the plates heaviest first by the collar, each the same thin width and a little shorter as they get lighter, and the sleeve end with the bar's weight on it. Each plate is painted by its weight with fixed colors from `platePaint` in `theme/tokens.ts`, the same on every theme because the plates in a gym are; a pale plate gets the theme's edge. Every plate prints its number at every size. `isFilling` makes it stand as tall as its parent. The caller (the server) works out the plates; the part never adds them up. Screen readers hear one sentence; with numbers hidden every number goes and the drawing stays.

## DotLine

`DotLine` draws the last few values of one number as dots on a line, oldest first, in the theme's active color, and the next value ahead of them as a dashed ring in the dimmed tone, joined by a dashed line. It draws the last eight and drops older ones. The value before the last and the next are written over their dots and the last under its own, so three close dots never collide; the first day and "Next" sit under the line. The line is scaled between the lowest and highest of the values and the next, with room above and below, so a small step shows: the words carry the amounts. No values draws the ring alone. The caller (the server) works out the next value; the part only places it. Screen readers hear one sentence ("Squat: 8 times, from 210 lb to 245 lb, next 250 lb"); with numbers hidden the dots and the ring stay and the words go.

## ValueBars

`ValueBars` draws a short history of one number, oldest first. Past bars are outlines and the latest is filled, so the latest reads without its color. Heights are scaled from a floor below the smallest value, not from zero: the floor is the smallest value less the spread from it to the tallest, and never lower than zero, so [240, 245] stands 50 and 100 and a five-pound step shows; [10, 100] stands 10 and 100, and any zero puts the floor at zero. That makes a change look bigger than it is, so the caller writes the numbers beside the bars itself (last, next, best). A zero is a line on the floor, equal values stand full height, and a single value is one bar. The values are zero or more (a negative is drawn as zero); a value that is not a finite number is left out, and a missed session is not served at all: the caller leaves it out. The bars are 5em tall unless the caller sets `--value-bars-height`. Screen readers hear one sentence: the label, the values and the unit; with numbers hidden, the label alone.

## Glance

`GlanceLines`, `GlanceNumber` and `GlanceRing` fill a tile taller than one row: one big thing, its words beside it on a wide tile and under it otherwise, one gap between them, and an optional `foot` (a `Segments` at `xl`). `FitText` grows the words until they fill the room and shrinks them when it does not fit.

## Goals

The goal parts (`GoalCard`, `GoalDrawing`, `GoalStatus`, `GoalSheet`) are the Goals module's, in `modules/goals/parts`. They draw from the wire's `Goal` and `GoalTrack`. This folder keeps the drawings they are built from: `PaceBar`, `Ring`, `Segments`, `MarkRow`, `Ladder`, `Trend`, `BigNumber`, `Countdown`. `Ring` draws a percent in its middle; `center={{ text, spoken }}` draws other words there and says `spoken` to a screen reader. `BigNumber` with `layout="beside"` sits its word on the number's baseline without wrapping (`isCompact` for a short tile), as a Money tile reads.

## Wall screens

A wall screen is `WallScreen` (theme, header, content, dock) with `Tile`s inside. A screen reaches it through `Screen` in `@/shared/board`, which fills the dock from the modules. The dock's faces are buttons, never links: `Dock` is handed who is here (`here`: the person, the kid a parent acts for, what a tap on a face and Done do) and where each person's page is (`faces`: a face opens it, and so does the pill of whoever is signed in), and draws them; `Screen` fills both from `useHere`. The dock is one row at every width and fits itself to its own box: page links that do not fit go under More (named "More pages", so it is never confused with the header's More controls), and the controls fold in the order `DOCK_STEPS` in `layout/dockFit.ts` gives. More is the last tab in the list, after the modules and the boards a parent made, and is there only while something is under it. `Talk to me` and `Read to me` are icons at every width and are drawn only when `Dock` is given `onTalk` or `onToggleReading` (`WallScreen` gives neither until they do something). A `DockItem` with `onPress` is a button (New board), and one with `isMore` is always under More, whatever the width.

A tile's `size` is cells across by cells down: `"1x1"`, `"2x1"`, `"2x2"`, `"6x1"` for a whole row of the wall. In a `TileGrid rows="fixed"` every row is one unit tall, so the size alone decides how big a tile is and what is inside scales to fit; `rows="fit"` shares the height of the screen instead. A tile never takes more columns than the grid has, so the same sizes stack on a phone. A board's grid takes `most` in place of `columns`: it counts its own columns from its own width, one more for every 15em cell that fits, up to that many, so a slightly narrower window loses a column and nothing else. Its `fit` rows are never shorter than one unit, and a tile on a board keeps what is in it inside its box. With `fits` (from `BoardPage`), on a window wider than tall (`FIT_QUERY`) the board fits between the header and the dock instead: its rows share the room down to `--wall-row-least`, and below that it shows a whole number of rows and scrolls a row at a time, resting only where no tile is cut (`rowsFor` in `layout/boardFit.ts`). A board that does not fit is pages of whole rows (`pagesOf`), and `TileGrid` draws what its `pager` gives it in a strip at the right edge, so the rows are worked out beside it: the board's `PageDots`, one touch-sized button a page. It takes more columns, only narrower, when as many as its width counts would leave a hole beside a tall tile (`hasHoles`). A tile no taller than a page never crosses a page's edge; it starts the next page. A tile can begin a row (`starts`, from each placement's `isRowStart`): the board is drawn in stretches, and while arranging `rowEnd` is drawn in the rest of each stretch's last row; such a board makes no claims and no plan, so every tile keeps its place and size (`docs/modules.md`, section 6). A board's mark on a tile (`TileFrame.mark`, such as Sample) sits in the tile's label row and takes no height.

The top line of every wall screen is one `HeaderRow`, one row at every width. The lead (the clock, or the way back and the title) keeps its `room`, and its whole width while anything can still fold. `says` (the bell, which carries the count of what wants attention, and an old page) never folds. `status` (a parent's PIN, the lock) goes with a page's `actions` (Add goal): they stay until the lead would get less than `room`, then fold. `spare` (the sound pill) folds under More last, when even with everything else folded the lead would get less (a phone with someone signed in at 320). Everything in `tools` (Arrange, a page's note, the screen's switches) folds together under one More button, named "More controls", as soon as the lead would be cut. A lead with less room than it needs is cut at its own box, never drawn under the status. A page title's `detail` (a week's dates, a month) drops before the title itself.

A tile that is a picture, a film's poster say, takes `picture` (a URL): it fills the tile edge to edge and the words sit at its foot on the theme's shade, `--wall-shade`. The shade is solid under the words, so nothing of the picture shows behind them, and fades in only above them: the theme's dark surface where the words clear 4.5 to 1 on it (`theme/shade.ts`), and night where they do not. If the picture does not load the tile is its `tone` again. A module never draws its own shade or picks its own colors over a picture.

A tile that opens one thing, a sheet say, with no URL change takes `onPress` and `pressLabel`: the whole tile is the target, and buttons and links inside keep their own action. Say what it does in `pressLabel` ("Open the recipe for Tacos"); the fallback, "Open <name>", is vague, so give one. Use a `TextLink` when the URL changes. Do not use `onPress` on a tile whose content scrolls: the target sits above a scroll area that is not positioned and would take its wheel and touch. It is not drawn while a board is being arranged.

Pressable parts take their height from `internal/press.module.css` (`press`, `tall`, `hit`): `--wall-touch` tall on an enrolled wall (the shell marks the page `data-wall`) and under `(pointer: coarse)`, `--wall-press` (32 px) on a laptop. `ListRow` with `onOpen`, `Expander`, the `PageBar` trail link and the Meals pills and steps use it; a new pressable part does too, never its own size. A module's own pressable row is a `PressRow`. Button, IconButton, Switch, chip remove buttons and field boxes get their touch size from the theme (`theme/components/Touch.module.css`), in Admin and on the wall, and only ever grow.

A board the family can arrange is not built from `Tile` directly: see `@/shared/board` and `docs/modules.md`.
