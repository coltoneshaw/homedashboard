# 05. Widgets and boards

The Goals frontend is a catalog of widgets and a set of boards that start with those widgets already placed. This document lists every widget, every starting board, the rules for the goal tile's drawings, the "Put away" list and the new-goal form.

Read with: [01-overview.md](01-overview.md) for vocabulary, [02-model.md](02-model.md) for shapes, tracks and series, [03-scoring.md](03-scoring.md) for status words and tones, [04-plugin-seam.md](04-plugin-seam.md) for offers and templates, [06-people-and-visibility.md](06-people-and-visibility.md) for who is here and who sees what, [07-backend-and-api.md](07-backend-and-api.md) for endpoint and wire names, and [08-shared-platform.md](08-shared-platform.md) for the platform parts cited here by id (B1 to B8, D1 to D5, S3, S5, R1). Repo schemes: `docs/widgets.md`, `docs/modules.md`, `docs/visibility.md`, `docs/testing.md`.

Operation ids in this document (`list-goals`, `get-goal` and so on) are working names. [07-backend-and-api.md](07-backend-and-api.md) owns the final names.

## 1. The organizing idea

1. **Every Goals screen is a board.** The main Goals page, a person's page, a container's page and an opened goal are boards of the platform's engine (`web/src/shared/board`), each with a starting arrangement worked out from data, then arranged like any other board. Who may arrange is the platform's rule and the server's answer (`canArrange` on `GET /boards/{key}`, `docs/visibility.md` "Whose board it is"): a parent arranges any board, and a person only their own page, `me.<id>`. No Goals board has that key, so every Goals board is the whole family's and a parent arranges it. Letting a person arrange their own Goals page (`goals.person.<id>`) would be a change to the platform's `canArrange`; it is not built and not planned here.
2. **Everything on a board is a widget.** Nothing that was a panel of a page survives as a panel. The record, the history, the entries, the pace and the people of a goal are widgets.
3. **Only five things are not boards:** the forms (make or change a goal or a container, log something), the "Put away" list, looking back, the weekly reset, and Admin. Each is a `Page`, a `Dialog` or a sheet with a fixed layout.
4. **No client code computes progress, status, streaks or permissions.** A widget draws what the server sent for its reader.
5. **Goals owns no board code.** It adds no board table, no board route and no arranging code. What the engine lacks is added to the engine first ([08-shared-platform.md](08-shared-platform.md)).
6. **Goals names no other module.** No widget, setting, table or component in `web/src/modules/goals` is keyed by a module id or an offer key ([04-plugin-seam.md](04-plugin-seam.md), section 9).

## 2. What exists on main and what is new

| Item | State on the working tree | In this design |
|---|---|---|
| `web/src/modules/goals/widgets.ts` | Exists. Declares `goals.goal`, `goals.year`, `goals.kept`, `goals.mine`, `goals.money` over sample data (`goalsStore.ts`, `goalsFixtures.ts`). | Rewritten as the list; each widget moves to `widgets/<name>.ts`. `goals.year`, `goals.kept` and `goals.money` are deleted (sections 4.3 and 4.4). |
| `web/src/modules/goals/goalsBoard.ts` | Exists. `GOAL_TILE`, `goalSizes` (`1x1`, `2x1`, `1x2`, `2x2`), `useGoalsHome`, `usePersonGoals` (uses `follows`). | Rewritten: four outline functions and the suggestions (section 7). No Goals board uses `follows`. |
| `GoalTile.tsx`, `GoalTileSettings.tsx`, `GoalSheetView.tsx`, `GoalsPage.tsx`, `MyGoalsTile.tsx` | Exist, on sample data. | Kept as file names, rewritten on the API. |
| `MoneyGoalsTile.tsx`, `KeptTile.tsx`, `YearTile.tsx`, `YearPage.tsx`, `YearAdmin.tsx`, `yearStore.ts` | Exist. | Deleted. |
| Board keys `goals` and `goals.person.<id>` | In use on main. | Kept. `goals.container.<id>`, `goals.goal.<seriesId>` and `goals.type.<typeKey>` are new keys; the platform's key pattern (`^[a-z0-9][a-z0-9._-]{0,63}$`, `internal/httpapi/routes_boards.go`) already admits them. |
| Sheet `goals.goal` | Exists (`defineSheet` in `widgets.ts`). | Kept as the way to open a goal. Its body becomes a board (B5). |
| `Ring`, `PaceBar`, `Segments`, `BigNumber`, `Trend`, `MarkRow`, `Ladder`, `Countdown` in `web/src/shared/ds/progress/` | Exist. | Used as plain parts (D5). `StepList` is new. |
| `GoalDrawing`, `GoalCard`, `GoalStatus`, `GoalForm`, `GoalSheet`, `GoalSettings`, `GroupList`, `goalTypes.ts`, `goalProgress.ts` in `web/src/shared/ds/progress/` | Exist. | Leave the design system (R1). What Goals still needs is rewritten inside the module. |
| `fieldSettings`, `TilePicker`, `TileEditor`, `BoardPage`, the grid (`BoardGrid`, 4 to 8 across, 2 to 4 down) | Exist. | Used unchanged. |
| Who may arrange a board (`canArrange` on `GET /boards/{key}`, `layout.canArrange`); the key at the top of the wall for a parent (`ParentButton`); a module's pages as things the server lists (`Module.Pages` in `internal/modules/modules.go`, `pages` on `GET /modules`); published numbers fetched from a module's server (`Module.metrics`, a `MetricSource`) | Exist (main, `2a4d11b`). | Used unchanged. Goals decides none of them again. |
| Board subject, kept tile, `suggests` and the "Add a widget" square, `isFixed` (main had it on `BoardPage` and removed it; B3 brings it back), `startsFrom`, `BoardSheet`, a `Metric` that names no goal type, `needs` | Do not exist. | New platform parts B1 to B7, built first. |
| `ScrollList`, `CountStrip`, `Figure`, `MoreForParents` | Do not exist. | New platform parts D1 to D4. |
| Every widget in section 4 except `goals.goal` and `goals.mine` | Does not exist. | New. |

## 3. The things

Goals lists its containers and goals as `home.Thing`s (`internal/home/visible.go`) so the platform's rule decides who sees each one. The ids are also the board subjects and the published-number ids, so one id names one thing everywhere.

```
goals.everything                    "Goals"            parent: none
  goals.container.<id>              a container        parent: the container it is in, or goals.everything
    goals.container.<id>            a container inside it (up to the depth 02 allows)
      goals.goal.<seriesId>         a goal             parent: its container
```

| Fact | Rule |
|---|---|
| A goal's id | Its **series id**. A goal that is done again or replaced shares the series id of the goal before it, so its tile, its board, its visibility rule and its published number carry over with no board write. |
| A container's id | Never changes, put away or not. |
| `Open` | True for every thing. There is no type-based rule: a goal fed by a budget is open like any other. The new-goal form may start "Who sees it" on "Parents only" when the offer says so; that is a prefill and writes an ordinary rule, unless the offer locks it (section 11.5). |
| The chain asked of `kit.Sees` | The goal, each container above it, then `goals.everything`. The nearest rule decides. |
| What a widget does about it | Nothing. A widget never hides what the server sent and never reads a rule. A thing the reader may not see is in no answer, so it is in no list, no count and no gallery choice. |

[06-people-and-visibility.md](06-people-and-visibility.md) owns the detail (moves that widen who sees, the first rule written by `kit.Show`, the hint).

## 4. The widget catalog

Each widget is declared with `defineWidget` in its own file `web/src/modules/goals/widgets/<name>.ts` (new folder); `web/src/modules/goals/widgets.ts` is the list, one import and one entry per widget. Each is in the module's `widgets`, recorded in `docs/catalogue.json` by `make catalogue`, and drawn as one `WidgetTile`.

### 4.1 Rules every Goals widget follows

| Rule | Detail |
|---|---|
| Kind | `docs/widgets.md` has three kinds. Goals uses two: **once** (one per board) and **each** (one per thing, through `useChoices`). No Goals widget is `isRepeatable`; tiles a parent fills in by hand are the `basics` module's. |
| Scope comes from the board | A "once" widget reads the board's subject from `useFrame().subject` (B1, new). On a container's board it is about that container, on a person's board about that person, on a goal's board about that goal, and on a board with no subject (the main Goals board, Today, any other module's board) about everything live that the reader may see. No widget has a "which container" setting. |
| Widgets for one goal | A widget that only makes sense for one goal declares `subject: 'goals.goal'` (B1), so the gallery offers it only on a board whose subject is a goal. |
| Settings | Fields through `fieldSettings` (`web/src/shared/board/fieldSettings.tsx`), using the kinds main has: `select`, `switch`, `people`. A widget with nothing to set uses `parse: noSettings`. `parse` never throws. |
| Gallery | Every Goals widget fetches, so every one gives a `Preview` component that draws the tile with made-up content. The gallery never waits and never shows the family's goals. Previews live in `web/src/modules/goals/previews/` (new). |
| Who sees it | No Goals widget is `isParentsOnly`. The server has already left out what the reader may not see. A tile whose goal or container the reader may not see has no choice and is left off, as `Board` already leaves off a tile whose choice has gone. |
| Figures | Every amount and count is drawn through `Figure` (D3, new). While the screen's numbers are hidden, a figure is a mark of the same width and a drawing keeps its shape with no digits. |
| Loading, failed, empty | Each widget hands its query to `WidgetTile`, which draws the three states the same on every tile. The empty wording is the widget's (section 4.2). |
| Sizes | From `TileSize` (`web/src/shared/ds/layout/tileSize.ts`): 1, 2, 3, 4 or 6 across by 1 to 3 down. The first size listed is the one the tile starts in. A tile is scaled to its cell and still draws for its `size`. |
| Color | A widget names an owner and an emphasis, a `tone` on a part, never a color. |
| Tone | The server sends one of five tones on a track, a roll-up and each of its parts. `web/src/modules/goals/parts/tones.ts` is the one table to the `tone` of `Badge` and `CountStrip`: `quiet` is `quiet`, `calm` is `plain`, `good` is `good`, `attention` is `attention`, `alert` is `urgent`. Nothing on the web maps a `health` or `worst` key to a tone or a word. |
| Lists | Any list that can outgrow its tile is drawn on `ScrollList` (D1, new). No widget sets `overflow` itself. |
| Opening | Tapping a goal opens the sheet `goals.goal` with the series id through `useOpenSheet`. Tapping a container navigates to its page. |

### 4.2 The catalog

"Subject" is the board subject the widget needs (`none` means it works on any board and reads whatever subject there is). "Reads" names the working operation id.

| Widget | Purpose | Kind | Subject | Sizes (first is the start) | Settings fields | Reads |
|---|---|---|---|---|---|---|
| `goals.goal` | One goal in its drawing, with its log control | Each goal (series) the reader may see that is not put away | none | `1x1`, `2x1`, `1x2`, `2x2` | `drawing` (select); `isStreakShown`, `isLastShown`, `isRhythmShown` (switches, all on); `seriesId` from the choice | `list-goals` |
| `goals.container` | One container: name, counts chip, a row for each thing directly inside. Tapping opens its page | Each container not put away | none | `2x1`, `1x1`, `2x2` | None; `containerId` from the choice | `list-goal-containers` |
| `goals.note` | A container's name and its note, in the family's words | Each container that has a note | none | `everySize('2x1')` | None; `containerId` from the choice | `list-goal-containers` |
| `goals.all` | "Everything in here": every goal in scope, grouped under its containers, scrolling inside the tile | Once | none | `2x3`, `2x2`, `3x3`, `2x1`, `1x2` | `people` ("Whose"; nobody picked is everyone); `isDoneShown` (switch, off) | `list-goals` narrowed by container or person |
| `goals.summary` | The roll-up in scope: a strip of counts and the counts in words | Once | none | `2x1`, `1x1`, `2x2` | None | `list-goal-containers` |
| `goals.due` | What is still asked in the running rhythm, each row with its log control | Once | none | `2x2`, `2x1`, `1x2`, `2x3` | `people` ("Whose") | `list-goals` |
| `goals.activity` | Recent entries in scope: who, which goal, when, how much | Once | none | `2x2`, `2x1`, `2x3` | `days` (select: 7 or 30; starts on 7) | With no subject `list-all-goal-entries`, with `personId` on a person's board; on a container's board `list-goal-container-entries`; on a goal's board `list-goal-entries` |
| `goals.streaks` | The live streaks in scope, longest first, each with its flame and its best | Once | none | `1x1`, `2x1`, `1x2` | None | `list-goals` |
| `goals.dates` | The next dates in scope: countdowns and end dates, soonest first | Once | none | `1x1`, `2x1`, `1x2` | None | `list-goals` |
| `goals.record` | One goal's record: a mark for each window (hit, missed, caught up, skipped, left out), with its streak and best | Once | `goals.goal` | `2x1`, `4x1`, `2x2` | None | `get-goal-series` |
| `goals.history` | One goal over its life: what was done against what had come due | Once | `goals.goal` | `2x2`, `4x2`, `2x1` | `span` (select: this period, a year, all of it; starts on this period) | `get-goal-series` with `span` |
| `goals.pace` | One goal's pace: its share per rhythm, what has come due, how far short or ahead, and the ask | Once | `goals.goal` | `1x1`, `2x1` | None | `get-goal-series` |
| `goals.feed` | Where one goal's numbers come from: the source, its state, when it last read, and the link to the outside system | Once | `goals.goal` | `1x1`, `2x1`, `2x2` | None | `get-goal-series` |
| `goals.people` | One goal's people, each with their own number, status and streak | Once | `goals.goal` | `1x1`, `2x1`, `1x2`, `2x2` | None | `get-goal-series` |
| `goals.steps` | One goal's steps in order, each with its tick | Once | `goals.goal` | `2x2`, `2x3`, `1x2` | `isDoneShown` (switch, on) | `get-goal-series` |
| `goals.about` | What one goal is: why, the containers it sits in, its dates, how it is counted, the goal before it | Once | `goals.goal` | `2x1`, `1x1`, `2x2` | None | `get-goal-series` |
| `goals.mine` | One person's goals as a short list, for that person's dashboard in Me | Once; `isPersonal` | `person` | `2x3`, `3x3`, `2x2`, `1x3` (as on main) | None | `list-goals` narrowed by person |
| `goals.money` | Retired. See section 4.4 | | | | | |

### 4.3 Each widget in detail

For each: what it draws at each size, what the reader sees, the empty state, and its gallery preview. Status words and tones are [03-scoring.md](03-scoring.md)'s; this document does not restate them.

**`goals.goal`**

- Section 5 describes the tile's anatomy, the three switches and the drawings.
- Choices: every goal (by series) the reader may see whose container is not put away. On a person's board the choices are that person's goals and every household goal, so a person can add a household goal's tile to their own page.
- On a person's board it draws only that person's track. On any other board a goal with more than one track draws `rows` (section 5.3).
- Coral count: the tile's own `count`, the open asks it does not already draw.
- Paused (its source's module is off, or the offer is gone): the status chip is replaced by the paused line from [04-plugin-seam.md](04-plugin-seam.md), section 7, and no log control is drawn.
- Empty state: none. A tile for a goal that is gone or hidden has no choice and is left off the board.
- Preview: "Read 20 books", 12 of 20, as a ring.

**`goals.container`**

- `1x1`: the name and the counts chip. `2x1`: adds the first two things inside as rows. `2x2`: a row for each thing directly inside; a goal's row is its short title, a compact bar against its own target and a status dot; a container's row is its name and its own counts.
- The chip is counts in words, toned by the worst of them. It is never a percent and never a mean. Counts cover every track the reader may see, at any depth.
- A container whose goals are all hidden from the reader reads as an empty container. Nothing says more is there on this tile.
- Empty state: "Nothing in here yet."
- Preview: "Health", a counts chip, three rows.

**`goals.note`**

- The container's name as the label and its note as the words, as many lines as the size holds.
- It is Goals' and not `basics.note` because the words belong to the container: they are edited in one place, shown when looking back, and put away with the container. A parent who wants free words on a board uses `basics.note`.
- Choices: only containers that have a note. A container whose note is cleared loses its tile.
- Preview: a container name with two lines of words.

**`goals.all`**

- Rows under group headings on `ScrollList`. A heading is a container and links to that container's page. A row is the goal's name, the faces of its people, its status and its number. Tapping a row opens the goal.
- `2x1` shows about three rows before it scrolls, `2x3` about twelve. The list's own heading stays put and says how many goals there are.
- Scope: on a container's board, every goal in the container at any depth. On a person's board, that person's goals. With no subject, every live goal.
- `isDoneShown` adds goals that are met or closed but not put away.
- It is the tile a person's board and a container's board **keep** (B2): it can be moved and resized but not removed.
- When the server's answer carries `isMoreForParents` (D4), the list's footer is the `MoreForParents` line. It has no count and no names.
- Empty state: "No goals here yet." with, for a parent who is here, "Add a goal".
- Preview: six made-up goals under two headings.

**`goals.summary`**

- `1x1`: the `CountStrip` (D2) and the worst word. `2x1`: the strip and the counts in words, with goals open and done. `2x2`: the same and a row for each container directly inside the scope. With no subject the rows are the top containers, which is what Today shows.
- Never a percent.
- It carries the `MoreForParents` line at `2x1` and larger when the answer says so, because it is the one Goals tile on the main board and on Today by default.
- It names the notice type `goals.reset` in `notices` (new; the reset is phase 6 of [../build/README.md](../build/README.md)), because it is placed by default where the family looks. Nothing else in Goals names a notice.
- Empty state: "No goals yet."
- Preview: a strip of five and one.

**`goals.due`**

- A row for each track that still has an ask in its running rhythm: the face, the goal, "12 of 20 this month", and the log control. Rows are ordered by the server.
- `2x1` shows two rows and "and 3 more"; the taller sizes scroll on `ScrollList`.
- On a person's board it is that person's asks. The `people` field narrows it anywhere else.
- A paused goal and a goal that takes no hand entries (`GoalHandNone`, [04-plugin-seam.md](04-plugin-seam.md)) show no log control; the row opens the goal.
- Empty state: "Nothing left to do this week." (the word follows the shortest rhythm in scope).
- Preview: three rows.

**`goals.activity`**

- A row for each entry, newest first: the face, the goal, the day, the value. A household entry shows the household mark, never the person who tapped.
- On a goal's board it is that goal's entries, with edit and remove where the server says the reader may ([06-people-and-visibility.md](06-people-and-visibility.md)), and for a parent "Record for". An entry copied from a source has no edit control.
- When the answer carries `isMoreForParents` (a container's list and the list across every goal), the list's footer is the `MoreForParents` line. One goal's list has none.
- Empty state: "Nothing logged yet."
- Preview: four rows.

**`goals.streaks`**

- `1x1`: the longest live streak, its flame and whose it is. Wider or taller: a row for each, longest first, with the best beside it.
- The flame is `<Icon of={IconFlame} />` with tone `active` at one or more and `quiet` at none.
- Empty state: "No streaks yet. One week starts one."
- Preview: a streak of twelve and two more.

**`goals.dates`**

- `1x1`: the soonest date, drawn with `Countdown`. Wider or taller: the next few as rows.
- Empty state: "No dates coming up."
- Preview: "23 sleeps until the camping trip".

**`goals.record`**

- `2x1`: twelve marks with the streak and best. `4x1`: every mark sent, up to a year of weeks (or the equivalent for the goal's window). `2x2`: the marks with one line per recent window, the mark's `label` from the server; a weekly window that runs across a month end says it spans two months, for every weekly goal. The tile `goals.goal` does not show it.
- A goal that adds up to one total has no windows; the widget returns nothing for it.
- Preview: twelve marks, nine hit.

**`goals.history`**

- `2x1`: the line alone. `2x2` and `4x2`: the line with its axis and the stepped line of what had come due. Drawn with `Trend` in real values (D5).
- It runs back as far as the goal does, across years and across "do again".
- With numbers hidden the axis labels are marks.
- Empty state: "Nothing to draw yet."
- Preview: eight points against a stepped line.

**`goals.pace`**

- `1x1`: the running rhythm and the ask. `2x1`: adds the share per rhythm, what has come due and how far short or ahead in words.
- For a goal with catch-up switched on it also says what catches the last window up. With the switch off (the default) it says nothing about catching up.
- An open-ended goal shows its streak here in place of an on-track word.
- Preview: "20 a month · 12 of 20 this month".

**`goals.feed`**

- The offer's label, the source's state sentence, "Last read N days ago", what it follows, and the offer's `Open` link (label and address are the offer's, for example the link to the budget).
- Every word that names the outside system or the module's things comes from the server. Goals writes none of them.
- At `2x2` it draws the offer's `Detail` component from `registry.goalOffers` when the offering module declared one ([04-plugin-seam.md](04-plugin-seam.md), section 6).
- For a goal with no source the widget returns nothing, and the opened goal's suggestions leave it out.
- Preview: a made-up source, "Last read today".

**`goals.people`**

- `1x1`: faces with a status dot each. Wider or taller: a row per person with their number, status and streak, in family order, never sorted by progress.
- A household goal shows one row for the household.
- Preview: two rows.

**`goals.steps`**

- The steps in order on `ScrollList`, each with its tick. `isDoneShown` off leaves out ticked steps.
- The widget returns nothing for a goal whose shape is not steps.
- Empty state: "No steps yet." with, for a signed-in parent, "Add a step".
- Preview: five steps, two ticked.

**`goals.about`**

- `1x1`: the type's icon and one line of how it is counted. `2x1`: adds the path of containers (each a link) and the dates. `2x2`: adds why and the goal it repeats or replaced (a link). Who sees the goal is said in the goal's settings (section 11.5), not on this tile.
- Preview: a made-up goal's facts.

**`goals.mine`**

- A short list of one person's goals, asks first, each row with its log control. It exists so Me's person board (`web/src/modules/me/PersonPage.tsx`, which names it by id) keeps working unchanged.
- It stays `isPersonal` and reads `useFrame().personId`; after B1 that is the same as `subject.kind === 'person'`.
- Empty state: "No goals yet."
- Preview: four rows for a made-up person.

### 4.4 Widgets that are removed

| Widget | On main | Why it goes | What does its job |
|---|---|---|---|
| `goals.year` | "Our word for the year" | Nothing is built around a yearly model. | `goals.note` for a container's words. |
| `goals.kept` | A count of goals behind the PIN | The platform's rule sends nothing about what is hidden, a count included. | The `MoreForParents` line (D4): one bit, no count, no names. |
| `goals.money` | "Money goals", `isParentsOnly`, placed by `web/src/modules/money/MoneyPage.tsx` | A Goals widget keyed on one module breaks lines 2, 3 and 9 of the seam's "must not" list, and `isParentsOnly` would be a type-based visibility rule, which round 11 removed. | `goals.all` with one stored setting, `module`, that narrows the list to goals whose source belongs to that module. The Money module's board names `goals.all` by id with `settings: { module: 'money' }`; the module id is a string in Money's file, not in Goals'. The setting has no field in the panel, so `goals.all` wraps the `fieldSettings` parser with one extra key, as `docs/widgets.md` allows for "a setting no field covers". The server filters by the source's module as data. Who sees each goal is the goal's own rule. |

The `goals.money` replacement is a call made in this document; it is listed in section 13.

## 5. The goal tile

### 5.1 Anatomy

The tile is a glance, read from across the room (pull request 1701, `GoalTile.tsx`, `parts/glance.ts`). It holds five things and nothing else: the faces and the title, one big figure with its words beside it, one thick bar in the owner's color, and one line. It is a direct reading of the goal, not a small copy of the opened goal.

| Place | Content | Notes |
|---|---|---|
| Top | The owner faces, then the title | A household goal shows the household mark and the hint "Family". A goal with one owner draws the bar in that person's color. |
| Top right | A status word, only when needed | Shown when the goal asks for a push, is behind or over, or is paused. Otherwise the tile says no word. |
| Figure | One big figure and its words | The amount so far ("3", "of 5 dinners"); for a countdown or a checklist the number its standing starts with ("21", "days to go"). Words alone when there is no number. A Money goal and a percent goal show a percent, never an amount on the wall. |
| Bar | One thick bar of how far | The server's fraction; for a checklist the steps done; for a countdown the days gone. Left out when none can be said. |
| Line | One line of what is next | The day a countdown lands, else what is asked next, else the streak, else the last entry, else where it stands in words. |

A tile that is short drops the bar first, then the line, and never cuts a word. A tap opens the goal, except while a parent arranges the board.

What the tile does not hold: the drawing, the flame and the row of marks, the running rhythm line and the log control. **Log and the week's day squares live in the opened goal** (section 7.4), and a log is also started from the dock's +. On the bare wall a log asks for the amount first, and then "Who is it?". The streak, the last entry and the rhythm are the one line, or are in the opened goal.

### 5.2 The three switches

Each goal tile has its own settings, kept with the tile on its board, so the same goal can be drawn full on its own board and spare on Today.

| Field | Kind | Label | Default | Off means |
|---|---|---|---|---|
| `drawing` | `select` | "Drawn as" | `auto` | `auto` is the first drawing the goal allows that fits the tile. |
| `isStreakShown` | `switch` | "Streak" | on | No flame, no count, no marks row. |
| `isLastShown` | `switch` | "Last time" | on | Line 2 shows the ask alone. |
| `isRhythmShown` | `switch` | "This week" (the label follows the goal's rhythm in the panel's description) | on | The running-rhythm line is left out. |

- How far (line 1) and the status chip cannot be switched off.
- `goals.goal` keeps a hand-written `parse` because `seriesId` is a setting no field covers. Its `Settings` panel, `GoalTileSettings.tsx`, is a `Form` from `@/shared/ds` with the four fields above. The `drawing` select lists `auto` and then every drawing the goal allows, each marked when it does not fit the tile's present size.
- The baseline (all three on) at `1x1` is a row of [../build/wall-checks.md](../build/wall-checks.md): only the owner at the wall can judge it, and nothing waits for that. Until then `1x1` is assumed legible. If the owner finds the four signals are not, that type's smallest size is raised in a follow-up. A signal is not dropped by default.

### 5.3 Drawings

A drawing is a plain part from `web/src/shared/ds/progress/` given plain props. `web/src/modules/goals/drawings/GoalDrawing.tsx` (new, replacing the one in the design system) is an exhaustive switch on the wire's `drawing` value that maps a track's facts to a part's props.

| Drawing | Part | Shows | Smallest size | With numbers hidden |
|---|---|---|---|---|
| `bar` | `PaceBar` | A fill with a mark at what has come due | `1x1` | Unchanged |
| `ring` | `Ring` | A ring | `1x1` | Unchanged |
| `boxes` | `Segments` | One box per unit, target at most 24 | `1x1` | Unchanged |
| `number` | `BigNumber` | One big value and a caption | `1x1` | A mark for the value; the caption stays |
| `trend` | `Trend` | A line over time with the stepped line of what had come due | `2x1` | The line with no axis labels |
| `days` | `MarkRow` | The days or slots of the running period | `1x1` | Unchanged |
| `periods` | `MarkRow` | The last windows: hit, missed, caught up, skipped or left out; six on a tile. A skipped window (a parent's "Skip this week", time away, or a gap a module could not answer for) has its own mark and the word "Skipped", told from the other four by shape as well as tone (D5 adds the `skipped` state to `MarkRow` beside `caughtUp` and `leftOut`) | `2x1` | Unchanged |
| `ladder` | `Ladder` | Steps as rungs, windowed to twelve around now | `2x1` | Unchanged |
| `list` | `StepList` (new, D5) | The next open steps | `1x2` | Unchanged |
| `countdown` | `Countdown` | Sleeps to go and the date | `1x1` | Unchanged |
| `rows` | `TrackRows` (new, in the module) | One row per track: face, name, a compact form of the type's default drawing against that track's own target, its own status, its streak and its short ask | `2x1` | Figures are marks |

**Which drawings a goal allows** is the server's answer (`Goal.drawings`, an ordered list; the first is the default). It is derived from the goal's type in the registry. The web holds no table keyed by type.

| Shape | Built-in type | Default | Also allowed |
|---|---|---|---|
| total, counting a sum | count | `boxes` | `bar`, `ring`, `number`, `trend` |
| total, counting days | habit | `days` | `periods`, `number` |
| level | measure | `number` | `bar`, `ring`, `trend` |
| steps | checklist | `list` | `bar`, `boxes`, `ladder` |
| date | countdown | `countdown` | none |

- An offered type lists its own drawings in its offer (`Drawings` in [04-plugin-seam.md](04-plugin-seam.md)); with none listed it takes its shape's row above with `bar` as the default for a total.
- `rows` is added for any goal with more than one track, and is the default when the board shows more than one of them.
- `countdown` is added for any goal with an end date.

**The swap rule.** A drawing is never cut off, squeezed or scrolled. The tile draws the stored `drawing` only when all three hold: the goal allows it, the tile's size is at least the drawing's smallest size, and the drawing's own limit holds (`boxes` needs a target of 24 or fewer). Otherwise it draws the first drawing in the goal's allowed list that fits. The stored setting is not rewritten, so a tile made larger again shows the chosen drawing again. `parse` treats an unknown value as `auto`.

**Several people on one tile.** `rows` puts people in family order, never sorted by progress. The tile has no headline chip; each row has its own status, streak and short ask. A tap on a row logs for that track when whoever is here may log it.

## 6. Published numbers

Widgets publish nothing. The Goals module publishes numbers that any tile with a `follow` field can link to, the way main has Money do it: `metrics: goalMetrics` on the manifest, a `MetricSource` (`web/src/shared/board/metric.ts`) with a query key under `keysFor('goals')` and an async `read` that asks Goals' own endpoint as whoever is at the screen. It lives in `web/src/modules/goals/api/goalMetrics.ts` (new). Each number is a `Metric` as B6 leaves it: `id`, `name`, `group` ("Goals"), `kind` (`goal` or `container`) and a `reading`.

| Published number | Id | Reading | Corresponds to |
|---|---|---|---|
| A goal's track | `goals.goal.<seriesId>` for a goal with one track; `goals.goal.<seriesId>.<personId>` for one person's track of a goal with several | Progress as a number against a target with its unit; the server's status; history when the goal has one | `goals.goal` |
| A container's count | `goals.container.<id>` | "7 of 18 on track" as a number against a target | `goals.container`, `goals.summary` |

- The catalog says only that Goals publishes (`hasMetrics`), as main's does for Money: which numbers is the server's answer for each reader.
- Nothing in the browser decides who is offered a number. The endpoint has already left out what the reader may not see, and whoever sees a goal sees its values. A tile linked to a goal its reader is not sent shows what was typed in, as any linked tile does (`docs/widgets.md`).
- While the source is loading, a linked tile shows what was typed in; the numbers are read again when Goals tells of a change, because the key starts with the module's id.

This is why Goals builds no generic tile:

| A parent wants | Uses |
|---|---|
| One goal as a plain ring or a big figure on any board | `basics.progress` or `basics.number`, linked to the goal |
| A container's count as a figure | `basics.number`, linked to the container's count |
| A countdown to a day | `basics.countdown`, typed in |
| Free words on a board | `basics.note` |

## 7. The preseeded boards

### 7.1 How a starting arrangement is made

- A board nobody has arranged shows the `defaults` its page hands `useBoardLayout`. `defaults` is an ordinary value worked out on every draw, so the page works it out from the answers it has already fetched.
- `web/src/modules/goals/goalsBoard.ts` holds four pure functions, `mainOutline`, `personOutline`, `containerOutline` and `goalOutline` (all new), each from fetched data to a list of placements, and one `suggestions` function per board.
- A container, a goal or a person made tomorrow has a full board with no code, no stored row and no write.
- The first change made by someone who may arrange the board (on a Goals board, a parent) stores the whole arrangement as it then stands. From then on the board is the family's own: a goal made later is in the list tile and in the suggestions, and gets no tile by itself. A starting arrangement that changes in a later version of the app never touches a board that was arranged.
- The server places no tile and stores no starting arrangement.

### 7.2 What every board starts with

1. The essentials for that board.
2. One piece of example content: a `basics` tile already filled in, to show that anything can go here.
3. For whoever may arrange the board (on a Goals board, a parent who is here), the "Add a widget" square in the first free cell (section 8).

Every Goals board starts on a grid of **six across and three down** (`grid` on `BoardPage` or `BoardSheet`). Every outline fills seventeen of the eighteen cells or fewer, so the square has a cell and nothing scrolls until a parent adds more than the grid holds.

### 7.3 The boards

| Board | Key | Subject | Kept tile | Starting arrangement, in order | Cells |
|---|---|---|---|---|---|
| Main | `goals` | none | none | `goals.container` `2x1` for each of the first three top containers; `goals.due` `2x2`; `goals.activity` `2x2`; `goals.summary` `2x1`; example `basics.progress` `1x1` linked to the first goal (a `basics.note` when there is no goal yet) | 17 |
| A person's page | `goals.person.<id>` | `{ kind: 'person', id }` | `goals.all` | `goals.all` `2x3`; `goals.goal` `2x1` for each of their first four goals in tree order; `goals.due` `2x1`; example `basics.note` `1x1` saying whose page it is and that a parent can change it | 17 |
| A container's page | `goals.container.<id>` | `{ kind: 'goals.container', id }` | `goals.all` | `goals.all` `2x3`; `goals.goal` `2x1` for each of the first four goals in tree order, its own first and then those of the containers inside it; `goals.summary` `2x1`; example `basics.progress` `1x1` linked to the container's count | 17 |
| An opened goal | `goals.goal.<seriesId>` | `{ kind: 'goals.goal', id: seriesId }` | `goals.goal` | By shape, section 7.4 | 17 or fewer |
| Today | `today` | none | none | Today's own arrangement, then `goals.due` `2x1` and `goals.summary` `2x1` | n/a |

Suggestions (`suggests`, B3), shown first in the gallery, less whatever is already on the board:

| Board | Suggested |
|---|---|
| Main | A tile for each further top container; `goals.streaks`; `goals.dates`; `goals.note` for a container that has one; a goal tile; `basics.note` |
| A person's page | `goals.streaks`; `goals.dates`; a tile for another of their goals; a tile for a household goal; `basics.progress` linked to one |
| A container's page | `goals.due`; `goals.activity`; the container's `goals.note`; a tile for a container inside it; a tile for another of its goals; `goals.streaks`; `goals.dates` |
| An opened goal | Whichever of `goals.record`, `goals.about`, `goals.steps`, `goals.history` is not on it; `goals.feed` when it has a source; `basics.number` linked to it; `basics.countdown` filled in with its end date |
| Today | `goals.due`; `goals.summary` |

Notes on each board:

- **Fewer or more than the outline expects.** With fewer than three top containers or four goals the cells are free. With more, the rest are in the list tile, in the summary's rows and first among the suggestions.
- **First run.** Goals seeds no containers. With none, `GoalsPage` draws an empty state in place of the board: "Make your first container" with one action for a parent who is here. On the wall with nobody signed in there is no action: a parent taps the key at the top (`ParentButton`) or their face first, and Goals draws no PIN gate of its own. Nobody else sees an action. There is no preset list of names.
- **Main.** An ordinary board. A goal made with "Show on the main Goals page" ticked gets its tile added by the page after the create succeeds (`layout.add`); the server places nothing.
- **A person's page.** At `/goals/:personId` (the route exists on main, as `/goals/:personId?`). Its board key is `goals.person.<id>`, which the platform does not count as that person's own page, so a parent arranges it; a kid arranges their `me.<id>` page and may put Goals tiles there. For a parent who is here the page's `actions` hold "Time away": that person's ranges of days away, each with "Undo", and a form for a new one (`create-goal-away`); the same list for everyone, and for the whole household, is in Admin. The list is the kept tile, so no goal can be arranged away from its owner's page and a new goal shows with no arranging. Changing a goal's owner moves it between lists with no board write. Household goals are not in the list; a person adds a household goal's tile if they want it. The page is reached from "My page" or "Pages" in the dock, never by tapping a face ([06-people-and-visibility.md](06-people-and-visibility.md)).
- **A container's page.** `ContainerPage.tsx` (new) at `/goals/in/:containerId` (new route, declared with `title` and `parent: '/goals'`). The page passes `Page` the container's name as `title` and the container above it as `parent`, so the trail and the way back are the shell's. Its `actions` hold "Add a goal", "Add a heading" and, for a parent, "Put away". A container the reader may not see answers 404 and the page says it is not there. A put-away container's page opens with `isFixed` (B3: no Arrange and no square, whatever the server says of who may arrange) and draws the arrangement the parent left.
- **Today.** Today's `defaults` constant in `web/src/modules/today/TodayPage.tsx` names other modules' widgets by id; the goals pair is two lines there and no import (S5). A wall that has been arranged keeps what it has and gets the goal tiles only as suggestions. A goal tile and a `basics.progress` linked to a goal are not suggested there: they need a goal's id, which Today does not fetch. A parent adds them from the gallery's Goals group.
- **Other boards.** `goals.mine` stays on each person's dashboard in Me by id. Money's board names `goals.all` with its own module id (section 4.4). Any board may place any widget in the catalog by id.

### 7.4 The opened goal

The opened goal stays the sheet `goals.goal`, because that is how Today, Me and every tile on every board open a goal without importing the module, its address can be shared, and it closes back to where the person was. Its body is a `BoardSheet` (B5, new): a board on `goals.goal.<seriesId>` with the goal as its subject and the goal's own tile as the one it keeps.

The sheet's header holds the goal's title, the path of containers it sits in (each a link), Arrange and the two layout actions of section 7.5 (all three only for someone the server says may arrange the board, which for a goal's board is a parent), and for a parent the way into the goal's form and settings. "Skip this week" (the window by its name: "Skip this month") is in those settings, with the goal's skips listed under it and "Undo" beside each (round 12; [07-backend-and-api.md](07-backend-and-api.md), `create-goal-skip`).

`goalOutline` by shape (each row totals seventeen cells or fewer):

| Goal | Starting arrangement, in order |
|---|---|
| A total that repeats (each window stands alone) | `goals.goal` `2x2`; `goals.history` `2x2`; `goals.activity` `2x2`; `goals.record` `2x1`; `goals.pace` `1x1`; `goals.people` `1x1`; example |
| A total by a date (adds up) | `goals.goal` `2x2`; `goals.history` `2x2`; `goals.activity` `2x2`; `goals.about` `2x1`; `goals.pace` `1x1`; `goals.people` `1x1`; example |
| A level | `goals.goal` `2x2`; `goals.history` `2x2`; `goals.activity` `2x2`; `goals.about` `2x1`; `goals.pace` `1x1`; `goals.people` `1x1`; example |
| Steps | `goals.goal` `2x2`; `goals.steps` `2x2`; `goals.activity` `2x2`; `goals.about` `2x1`; `goals.people` `1x1`; example |
| A date | `goals.goal` `2x2`; `goals.about` `2x1`; `goals.people` `1x1`; example |

- The example is `basics.countdown` `1x1` filled in with the goal's end date, or a `basics.note` when it has none.
- A goal that has a source gets `goals.feed` `1x1` in place of the example.
- `goalOutline` branches on shape, on whether the goal repeats and on whether it has a source. It never branches on a type key.

### 7.5 One board per goal, and keeping many alike

Each goal's board is its own. An opened goal's board is read in this order (B4, `startsFrom`):

| Order | Source | Written by |
|---|---|---|
| 1 | The goal's own stored arrangement, `goals.goal.<seriesId>` | A parent arranging it, or the create step when the goal was made from a template (section 7.6) |
| 2 | The household's layout for its type, `goals.type.<typeKey>`, with `rewrite` putting this goal into the tiles bound to the subject | "Use this layout for every ... goal" |
| 3 | `goalOutline` | Nobody; it is computed |

Two actions sit beside Arrange (the `template` option of `ArrangeButton`, B4), drawn while arranging. The first is drawn only when the server says the reader may arrange the template board too (`layout.canArrangeTemplate`); both boards are the family's, so for a parent both are there:

- **"Use this layout for every <type label> goal"**, for example "Use this layout for every habit goal". It saves this arrangement to `goals.type.<typeKey>` with the ordinary `put-board`, less the tiles that name this one goal by setting (a `basics.number` linked to it, a `basics.countdown` with its date). Tiles that read the goal from the board's subject are kept as they are. The type label is the server's; a goal made from a plug-in's offer says the offer's label (a Workout module's goals would read "every running goal").
- **"Back to the starting layout"** is `delete-board` for this goal's board. The board then follows the type's layout or the outline again.

A goal a parent has arranged keeps its arrangement until they send it back. The key is the series id, so a goal that is done again keeps its board.

### 7.6 How a plug-in's template supplies a board

A template is declared in the offering module's manifest (`goalTemplates`, [04-plugin-seam.md](04-plugin-seam.md), section 6): a type, a prefilled form, and `board`, a list of `TemplateTile`s naming any module's widgets by id.

1. The parent picks the template in the new-goal form. The form opens with the template's answers; nothing is skipped.
2. On save, Goals creates the goal.
3. The form then saves the template's tiles as the new goal's own board (`put-board` to `goals.goal.<seriesId>`), in the template's order. A `goals.goal` tile becomes the goal's kept placement at the template's size (`id: 'goals.goal:<seriesId>'`, `settings: { seriesId }`, with any settings the template gave); every other `TemplateTile` becomes a placement whose id is the widget's id. The other Goals tiles read the goal from the board's subject, so they need nothing in their settings.
4. The kept tile holds as usual: when the template has no `goals.goal` tile, the engine puts one first (B2).
5. A tile whose widget is not in the registry (its module is off, or the id is wrong) is left out. A widget that declares `needs` (B7) and lacks a module is skipped and kept, as the engine does everywhere.
6. From then on the board is the platform's. A parent arranges it like any other.

Rules:

- A template's board is an ordinary stored arrangement, so it is source 1 in section 7.5 and wins over the household's type layout.
- A module's own tiles on a goal's board keep the module's own visibility rules. Placing a budget tile on a goal's board shows it to nobody new.
- Goals declares no template and no default board for another module's goals. Its own built-in types use `goalOutline`.
- If the board write fails after the goal was made, the goal exists and opens on the outline. The form says the layout was not saved and offers to try again; it does not undo the goal.

## 8. The "Add a widget" square

The square and the suggestions are the engine's (B3, new). Goals passes `suggests` and writes nothing else.

| Fact | Rule |
|---|---|
| What it is | One dashed cell after the last tile, with a plus and "Add a widget". It opens the gallery, with "Suggested for this page" as the first group. |
| When it shows | Without pressing Arrange, so it is obvious that a board can be changed. |
| Who sees it | Whoever the server says may arrange the board (`layout.canArrange`). On every Goals board that is a parent who is here; a kid who is here and a wall with nobody here see no square and no gap. On a kid's own `me.<id>` page the kid sees it too, unless a parent has locked that page. |
| Where it is absent | On a board that is `isFixed` (a put-away container), that follows its data, that is on a kid-locked screen, or that has no free cell on its grid. |
| What picking does | `layout.add`, which saves the whole board as arranging does. The square is never stored as a placement. |
| While arranging | "Add a tile" in the header opens the same gallery. |

## 9. Scrolling

| Level | Rule |
|---|---|
| A board | Every starting arrangement fits its grid, so a default board does not scroll. A board a parent fills past its grid scrolls; that is the engine's rule on main (`TileGrid`) and nothing is refused. |
| A tile | A tile never scrolls as a whole. A list inside a tile scrolls inside `ScrollList`, which sets the touch rules once: the list is the one scrolling region, reaching its end does not move the board behind it, its heading stays put and says how many rows there are, and a fade shows while there is more below. |
| While arranging | A tile's contents are inert, so a list does not scroll under a finger that is dragging. A tile is dragged only by its grip. |
| Returning to the top | Each list widget passes `ScrollList` a `resetKey` that changes when nobody is here any more, so the next person starts at the top. |
| A drawing | Never scrolls and is never cut off; it is swapped (section 5.3). |
| A phone | The engine stacks tiles in order and draws them as they are. One arrangement per board serves every device. |
| The check | Whether a list inside a page that can also scroll feels right under a finger can only be judged on the real wall, at the smallest and largest cell a grid can give. It is a row of [../build/wall-checks.md](../build/wall-checks.md) for the owner and holds nothing up ([08-shared-platform.md](08-shared-platform.md), section 5). |

## 10. The "Put away" list

Putting away removes things from the boards. The list keeps every one of them findable.

| Fact | Rule |
|---|---|
| Where | `PutAwayPage.tsx` (new) at `/goals/put-away` (new route, `title: 'Put away'`, `parent: '/goals'`). A `Page` with a fixed layout, not a board. |
| How it is reached | A quiet "Put away" link in the main Goals page's `actions`, shown to everyone; a link at the foot of `goals.all` on a container's page when something inside is put away; Admin. |
| What it lists | Every put-away container under the name it had, with the day it was put away, and inside it every goal it held; then every closed goal whose container is still live. Archived goals are not in it ([02-model.md](02-model.md), section 11.1). One `ScrollList`, grouped by container. |
| A row | The goal's name, its people, how it ended in the server's words, and its dates. Tapping opens the goal's sheet, read-only. |
| For a parent | "Bring back" on a put-away container; "Do this again" on a goal that had an end date; "Open its page" for a put-away container's board. |
| Who sees what | The server's answer for the reader, as everywhere. The `MoreForParents` line is the list's footer when the answer says so. |
| Empty state | "Nothing has been put away." |

Related behavior on boards:

- A tile for a put-away container or a goal inside one is left off every board. Its placement stays in the stored arrangement, so bringing the container back brings the tile back where it was.
- Putting a container away is `PutAwaySheet.tsx` (new), opened from the container page's "Put away" action: every goal still running inside, each with "keep going" and where, or "close" and an outcome, and how many tiles will leave the boards.
- Looking back over a range of dates is a separate page ([../build/README.md](../build/README.md), phase 6). It is a report; the "Put away" list is an index.

[02-model.md](02-model.md) defines what put away and "do again" do to the data.

## 11. The new-goal form

`web/src/modules/goals/forms/GoalFormDialog.tsx`, built from the `Form` base of `@/shared/ds`. One dialog, "Add goal", on one screen: there are no steps. It is opened from the shell's controls, from a person's page (the person is then chosen) and from the empty state. The same dialog, titled "Edit goal", changes a goal, with "Save" and, where the server says this reader manages the goal, "Delete". Making a goal needs a parent; at the bare wall the save asks for a parent's PIN.

### 11.1 The fields

Fields that do not apply are not shown, so a plain count is a name, a kind, a target and a button. Fields are drawn in this order (`forms/goalDraft.ts`, `forms/newGoal.ts`):

| Field | Shown | Notes |
|---|---|---|
| Start from | On a new goal, when templates exist | "A blank goal" or a template; a template fills the rest. |
| Goal | Always | The title. |
| Kind | On a new goal | The server's types ([04-plugin-seam.md](04-plugin-seam.md), section 5). |
| The kind's own fields | On a new goal of an offered type | Section 11.3. |
| Time frame, How often, By when | When the kind allows more than one frame; a repeating goal; a goal by a date | |
| Check pace | A paced goal over a year or by a date | Section 11.4. |
| Target, Starts at, Unit, Steps | As the kind needs | The label carries the unit: "Target (mi)". |
| Whose, Helping | A goal for people | "Counted": "Together" or "Each on their own" once more than one is chosen. |
| Pillar, Why it matters | Optional | |
| Button, Show under +, By when, The streak | On an existing goal | "The streak" asks to keep it or start again from today when how often changes. |

After "Add goal" the form closes. The mockup's sentence under the answers and the second way in, a heading with one goal for each, are not built in the form.

### 11.2 Types and templates come from the registry

- The types listed are the server's catalog of types ([04-plugin-seam.md](04-plugin-seam.md), section 5): the five built-in types (count, habit, measure, checklist, countdown), then each offer whose module is on, grouped under the module's name.
- **A module that is off offers nothing.** Its types are not in the list and its templates are not shown. The server builds the list from live offers, and `RegistryProvider` already drops a switched-off module's manifest, so the form checks no switch.
- Templates are read from `useRegistry().goalTemplates` and shown above the types. A template whose `type` the server did not list is not shown; the server's list is the truth.
- A type's icon comes from `registry.goalOffers` by type key; with no entry, the shape's own icon. The form holds no table keyed by type.
- With only Goals switched on, the form offers the five built-in types and Goals is fully usable.
- Creating a goal with a type that is no longer live is refused by the server with a sentence; the form shows it.

### 11.3 An offer's fields

- An offered type's fields are data from the server (key, label, help, kind, required), drawn by the shared `Form`. No module code runs in the form.
- A field's choices are fetched when the field opens, for the person filling in the form. The module has already left out what that person may not see.
- A field of kind "many" needs a many-choice field in `Form`, which main's `FormField` does not have (kinds on main: `text`, `textarea`, `secret`, `color`, `select`, `number`, `switch`, `people`). It is step P1.11 of [../build/README.md](../build/README.md).
- When the offer can suggest a target (the present balance, last month's spending), the form asks for it once and copies it into the target field, where the parent may change it.

### 11.4 "Keep pace by"

| Stated as | What the form asks | Result |
|---|---|---|
| "N a day", "N a week" or "N a month" | Nothing more | Each window stands alone: hit or missed, and the next starts clean. |
| Over more than a month: "N a year", or by a date more than 31 days away | "Keep pace by": Week, Month, Quarter, or "Don't pace it" | The total adds up, and a share comes due each rhythm. |

- One option is already chosen, proposed by the server from the target and the dates.
- A sentence under the options says what the choice means and changes with it: with a year of twelve and "Month", "12 hikes a year, kept pace by the month: 1 comes due each month." With "Don't pace it", that nothing nudges until the end. The sentence is the server's, so the form and the kernel cannot disagree.
- **Catch-up.** One switch, "A missed week can be caught up the next week" (the word follows the window), **off by default**. It is shown only for a type and statement where [03-scoring.md](03-scoring.md) allows it: amounts that add within a window, never session counts or fixed-day habits. For an offered type it is shown only when the offer permits it. Where it is not shown, a miss is a miss and the next window starts clean; the form's sentence says so.

### 11.5 "Who sees it"

| Option | What is written |
|---|---|
| "The same as <container>" | No rule. The form says in words who that is. This is the default. |
| "Everyone" | A rule on the goal. |
| "Parents only" | A rule on the goal. |
| Some of the kids, picked by face | A rule on the goal naming them. |

- Anything but the first is sent with the create and written in the same transaction through `kit.Show` (S3, new), so a goal is never visible to the wrong reader between two requests.
- **All goals are treated the same.** There is no rule by type. When an offer declares the parents as its audience, the field **starts** on "Parents only"; the person making the goal may change it. When they widen it, the form says once what that means: "Everyone who sees this goal sees its amounts." When the offer locks it (`Goal: OutputGoalLocked`, Money's two offers, which read real amounts), the field shows "Parents only" with no way to change it ([10-decisions.md](10-decisions.md), R12.6).
- A template cannot skip this step.
- After creation, who sees a goal is changed in Admin under Visibility, like every module's things. The goal's settings say who sees it in words and link there.

### 11.6 Changing a goal

The same form opens on an existing goal from the opened goal's header. Beside each field it says whether a change is a dated edit or needs "Change what kind of goal this is" ([02-model.md](02-model.md), editing rules). Tile size and drawing are not in the form; they belong to each tile.

## 12. Files

All under `web/src/modules/goals/` unless a full path is given. "New" means absent from the working tree.

| Area | Files | State |
|---|---|---|
| Manifest | `module.ts` | Exists; routes, widgets and Admin sections change |
| Widgets | `widgets.ts` (the list), `widgets/<name>.ts` (one per widget, new), `goalsBoard.ts` | `widgets.ts` and `goalsBoard.ts` exist and are rewritten; `widgets/` is new |
| Previews | `previews/` | New |
| Goal tile | `GoalTile.tsx`, `GoalTileSettings.tsx` | Exist; rewritten |
| Other tiles | `tiles/ContainerTile.tsx`, `tiles/AllTile.tsx`, `tiles/NoteTile.tsx`, `tiles/SummaryTile.tsx`, `tiles/DueTile.tsx`, `tiles/ActivityTile.tsx`, `tiles/StreaksTile.tsx`, `tiles/DatesTile.tsx`, `tiles/RecordTile.tsx`, `tiles/HistoryTile.tsx`, `tiles/PaceTile.tsx`, `tiles/FeedTile.tsx`, `tiles/PeopleTile.tsx`, `tiles/StepsTile.tsx`, `tiles/AboutTile.tsx` | New |
| Person list | `MyGoalsTile.tsx` | Exists; rewritten on the API |
| Drawings | `drawings/GoalDrawing.tsx`, `drawings/TrackRows.tsx`, `drawings/ContainerRows.tsx` | New in the module |
| Log controls | `log/TickControl.tsx`, `AmountControl.tsx`, `ReadingControl.tsx`, `StepControl.tsx` | New |
| Pages | `GoalsPage.tsx` (exists; becomes a `BoardPage` with the empty state), `ContainerPage.tsx`, `PutAwayPage.tsx` | Second and third new |
| Sheets | `GoalSheetView.tsx` (exists; becomes a `BoardSheet`), `PutAwaySheet.tsx` (new) | |
| Form | `form/GoalForm.tsx`, `form/GoalSettings.tsx` | New in the module |
| Data hooks | `api/` (one named hook per read and per write, keys from `keysFor('goals')`, writes through `useChange`), `api/goalMetrics.ts` (the `MetricSource`) | New; they replace `goalsStore.ts` and `goalsFixtures.ts` |
| The pages as things | `internal/modules/modules.go`, the goals entry's `Pages` | Exists with three pages (`/goals/year`, `/goals/reset`, `/goals/:personId?`: the things `goals.page.year`, `goals.page.reset`, `goals.page`). Every route added to `module.ts` (`/goals/in/:containerId`, `/goals/put-away`) gets a `Page` there in the same change, `Under: "/goals/:personId?"`, listed before the first page's entry as the two there are, then `make catalogue`; `TestThePagesMatchTheFrontend` fails otherwise. A route that is removed loses its `Page` the same way. No Goals page checks who may open it: a page a reader may not open is not in the router they are given |
| Removed | `MoneyGoalsTile.tsx`, `KeptTile.tsx`, `YearTile.tsx`, `YearPage.tsx`, `YearAdmin.tsx`, `yearStore.ts`, `goalDisplay.ts`, `newGoal.ts` and their tests | Exist; deleted |
| Other modules | `web/src/modules/today/TodayPage.tsx` (two placements and `suggests`), `web/src/modules/money/MoneyPage.tsx` (`goals.money` becomes `goals.all` with its module id) | Exist; edited by id only |
| Generated | `docs/catalogue.json` | Regenerated with `make catalogue` in every step that adds or changes a widget, sheet, route or Admin section |

Tests follow `docs/testing.md`: each board with `renderModule(module, { at, api })` against `stubApi`, each tile with `renderUi`. Every widget test asserts what a person sees in four states (loading, failed, empty, data), its form with numbers hidden, and that a goal absent from the answer draws no tile.

## 13. Calls made here and open points

Each is for [10-decisions.md](10-decisions.md).

| # | Point | What this document does | Open to |
|---|---|---|---|
| 1 | `goals.money` | Retires it; Money's board places `goals.all` with a stored `module` setting (section 4.4). This needs a filter by source module on the goals list read. | [07-backend-and-api.md](07-backend-and-api.md) to name the filter; the owner may prefer to drop the tile from Money's board altogether. |
| 2 | A template's board is stored at creation ([04-plugin-seam.md](04-plugin-seam.md)) | Follows it. Consequence: "Back to the starting layout" on a template-made goal returns to the type's layout or the outline, not to the template. | Recommendation: the goal carries the template's id as an opaque string, and `goalOutline` uses that template's tiles as `defaults`, so nothing is written at creation and the way back restores the template. This changes section 6 of 04. |
| 3 | `goals.type.<typeKey>` and the board key's length | The board key allows 64 characters; a type key may be up to 63. The key can exceed the limit for a very long offered key. | [02-model.md](02-model.md) or 04 to cap the type key at 52 characters, or the action is not offered when the key does not fit. |
| 4 | The offer's `Detail` panel | Drawn inside `goals.feed` at `2x2`. | A module's own widget declared with `subject: 'goals.goal'` does the same job through the template's board and may make `Detail` unnecessary. |
| 5 | The `goals.reset` notice | Named by `goals.summary`, not `goals.note`. | Phase 6. |
| 6 | Where `MoreForParents` shows | The footer of `goals.all`, of `goals.activity` on a list across goals, and of the "Put away" list, and `goals.summary` at `2x1` and larger. | [06-people-and-visibility.md](06-people-and-visibility.md). Since `2a4d11b`, `docs/visibility.md` says of the wall that "nothing says there is more" and gives a parent the key at the top; D4 disagrees with that on purpose and is open in [10-decisions.md](10-decisions.md) ([08](08-shared-platform.md), D4). If the owner drops D4, these four places draw nothing. |
| 7 | `goals.mine` beside `goals.all` | Kept so Me's board is untouched. On a person's board the two overlap. | It could become `goals.all` named by Me once B1 lands. |
| 8 | The three tile switches | Named `isStreakShown`, `isLastShown`, `isRhythmShown`; how far and the status chip cannot be switched off. | The owner. |
| 9 | Per-track published numbers | One number per track for a goal with several tracks. | B6's `Metric` shape. |
| 12 | Who arranges a person's Goals page | A parent, because `goals.person.<id>` is a family board to the platform's `canArrange`. | A platform change, if the owner wants a person to arrange their own. |
| 10 | The first-run empty state | A page-level empty state in place of the main board, with no preset names. | The owner. |
| 11 | The log control's confirmation with Undo | Taken from the mockup; the mechanism (a notice or a toast) is not designed here. | [06-people-and-visibility.md](06-people-and-visibility.md) and 07. |
