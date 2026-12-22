# 01. Overview

Status: a design. Nothing here is built. This document says what Goals is for, what it is now (an overlay that scores what other modules offer), what its core keeps, the words the whole set uses, the hierarchy every other document assumes, what is out of scope, and one map of the system.

Read this first. The other architecture documents are:

| Document | Holds |
|---|---|
| [02-model.md](02-model.md) | Shapes, period and rhythm, tracks, entries, revisions, editing rules, skips and time away, put away and do again, every table |
| [03-scoring.md](03-scoring.md) | The two status rules, streaks, catch-up, skips and time away, thresholds, tone, the kernel |
| [04-plugin-seam.md](04-plugin-seam.md) | How a module offers things that become goals, the read contract, templates, lifecycle |
| [05-widgets-and-boards.md](05-widgets-and-boards.md) | Things, the widget catalogue, preseeded boards, "Add a widget", tile settings |
| [06-people-and-visibility.md](06-people-and-visibility.md) | Who is here, PINs, acting for a kid, who sees what, hide numbers, "More for parents" |
| [07-backend-and-api.md](07-backend-and-api.md) | Packages, endpoints, wire types, events, audit, migrations from `00029` |
| [08-shared-platform.md](08-shared-platform.md) | Every platform-agnostic part Goals needs, built first |
| [09-plugins.md](09-plugins.md) | The Money plug-in, and sketches of Chores and Workout |
| [10-decisions.md](10-decisions.md) | The decision log and the open questions |

The order of building is in [../build/README.md](../build/README.md).

Everything marked **new** does not exist on the working tree (`main` at `2a4d11b`). Examples use a made-up family: Alex and Jo are the parents and each has a PIN; Finn and Wren are the kids and have none.

## 1. What Goals is

Goals is one record of what a family is working toward. Goals are filed in containers the family nests as it likes, scored by the server from dated entries, and shown as widgets on boards that parents arrange.

Goals is an **overlay on the other modules**. The dashboard is made of independent modules (Money and Chores today, a Workout module later). Each module may offer things that can be turned into goals. Goals scores them, and it does so without knowing which module they came from.

| Side | Brings |
|---|---|
| Goals core | The four shapes, scoring, streaks, containers, tracks, entries, revisions, logging by hand, the goal widgets and boards, and five plain hand-logged goal types |
| A module that plugs in | Offers (things that can become goals), the numbers for them, templates (ready-made goals with a starting board), and its own tiles |

Three rules follow from that split and hold in every document of the set.

1. **Goals is useful alone.** With every other module switched off, a family can still make containers and goals of the five built-in types, log by hand, and see them scored.
2. **Adding a module changes nothing in Goals.** A module that wants to offer goals writes its own offers and templates. No file in `internal/goals` or `web/src/modules/goals` names a module, an offer key or an outside system ([04-plugin-seam.md](04-plugin-seam.md), section 9).
3. **Goals scores only its own rows.** A module's numbers are copied into Goals' entries before they are scored. Goals never reads another module's tables and never imports another module.

### 1.1 What is on main today

| On main | Where | What becomes of it |
|---|---|---|
| The module `goals`, listed with two services | `internal/modules/modules.go` (`goals.New`, `year.New`) | Kept. Both services are rewritten. |
| A stub goals service | `internal/goals/service.go` | Replaced by the real service ([07-backend-and-api.md](07-backend-and-api.md)). |
| The reset's service package | `internal/year/` | Kept as the home of the weekly reset (build phase 6). |
| Sample screens over a sample store | `web/src/modules/goals/` (`goalsStore.ts`, `yearStore.ts`, `GoalsPage.tsx`, `YearPage.tsx` and others) | Replaced outright. Nothing depends on the old shapes. |
| An old goal contract with no real caller | `home.GoalSource` in `internal/home/home.go` | Retired (part R1 in [08-shared-platform.md](08-shared-platform.md)). |
| The board engine, `home.Thing` and `kit.Sees`, `home.Integrator`, `kit.Tells`, `kit.Record` | `web/src/shared/board/`, `internal/home/visible.go`, `internal/kit/sight.go`, `internal/home/integrations.go`, `internal/kit/tell.go`, `internal/kit/record.go` | Used as they are. What they lack is listed in [08-shared-platform.md](08-shared-platform.md). |
| A module's pages as things: the server sends a reader only their pages, and the dock and the router are built from that | `Module.Pages` in `internal/modules/modules.go` (Goals' three: `goals.page`, `goals.page.year`, `goals.page.reset`); `GET /modules`; `web/src/shared/board/RegistryProvider.tsx` | Used as it is. A Goals page never gates itself; a step that adds, removes or renames a route edits `Pages` in the same change. |
| Who may arrange a board, as the server's answer: a parent any board, a person their own page (`me.<id>`) unless a parent locked it | `canArrange` on `GET /boards/{key}` (`internal/httpapi/routes_boards.go`), `people.board_locked` (`00028`) | Used as it is. No Goals board is a `me.<id>` page, so Goals boards are the family's and a parent arranges them. |
| The key that makes the screen a parent's, after a parent's PIN | `web/src/shared/board/ParentButton.tsx` | Used as it is. Goals draws no PIN gate of its own for seeing things. |
| Money's budget, served as shares to whoever a parent has shown it to, closed until then | `GET /money/budget` (`internal/money/read.go`) | Money's own. The Money plug-in ([09-plugins.md](09-plugins.md)) adds offers beside it and does not use it. |

No goal table exists. Migrations on main end at `00028` (`00027_money_category_groups.sql`, `00028_people_board_locked.sql`); Goals starts at `00029`.

## 2. Objectives

Each objective names the document that designs it.

| # | Objective | Designed in |
|---|---|---|
| 1 | Keep the goals the family chose in view on the wall, readable in a couple of seconds. The starting arrangement of every board fits one screen; a page may scroll once a parent adds widgets below the fold. | [05](05-widgets-and-boards.md) |
| 2 | File every goal in exactly one container. Let containers sit inside containers, up to four levels, in whatever arrangement the family wants. Show a roll-up of how everything inside a container is doing. Start empty: the family makes its own first container. | [02](02-model.md), [03](03-scoring.md) |
| 3 | Let a goal belong to one person, to several people sharing one number, to several people with a number each, or to the whole household. Owners of a shared goal are equal. | [02](02-model.md) |
| 4 | Build a goal from a type that already knows its unit, its increments and how it is logged. The list of types is open: five are built in, and every other type is one a module offers. | [02](02-model.md), [04](04-plugin-seam.md) |
| 5 | Have the server work out, from dated entries alone, how far along a goal is, whether it is on track, its streak, the last time, and what it asks for in its running rhythm. Nothing is stored as progress. Nobody sets a status by hand. Nothing reads as late before it is due. | [03](03-scoring.md) |
| 6 | Encourage continuing and never dwell on a miss. A missed window is a miss and the streak restarts; the tile then looks forward. | [03](03-scoring.md) |
| 7 | Take entries by a tap on the wall, from a phone, at the weekly reset, and from modules that offer numbers. A hand entry is recorded as done by whoever is here. A hand entry can be edited or removed at any time by the person it is for, whoever entered it, or a parent, and every edit is recorded. An entry copied from a module is corrected at its source. | [02](02-model.md), [06](06-people-and-visibility.md), [07](07-backend-and-api.md) |
| 8 | Let a module plug in what can become a goal, the numbers for it, and ready-made goals with their own starting board, without a change to Goals. A module that is off offers nothing; a module switched off later pauses its goals and keeps their history. | [04](04-plugin-seam.md), [09](09-plugins.md) |
| 9 | Make every Goals screen a board of widgets that a parent arranges: the main board, a person's page, a container's page and an opened goal. Each is preseeded so a new container, goal or person has a full board with no code and no write. Any other board may place a goal tile. | [05](05-widgets-and-boards.md) |
| 10 | Let anyone at the wall look. Tapping a face says who is here and nothing else. A parent needs a PIN; a kid needs one only if the parents gave them one. Anything that is not the wall needs a PIN. A parent who is here may act for a kid. | [06](06-people-and-visibility.md) |
| 11 | Treat every goal the same for who sees it. The person making a goal decides, using the platform's visibility rule. No type decides it, money included. Whoever can see a goal sees its values. | [06](06-people-and-visibility.md) |
| 12 | Feed the to-do list, the calendar, the weekly reset and the look-back from the same record. | [07](07-backend-and-api.md) |
| 13 | Let a goal run for as long as it runs, across any number of years. Let any range of days be looked back on. Let a parent put a container or a goal away and keep it findable in a "Put away" list, and do a goal again for the next stretch. | [02](02-model.md) |
| 14 | Build every part that is not about goals as a platform part, before Goals relies on it, so that every module can use it. | [08](08-shared-platform.md), [../build/README.md](../build/README.md) |

## 3. What Goals core keeps

This is the whole of Goals when no module plugs in. Each row is Goals' own and is never supplied by a module.

| Kept in core | In short | Designed in |
|---|---|---|
| Four shapes | `total`, `level`, `steps`, `date`: the four ways a number is scored | [02](02-model.md) |
| Five built-in types | `count` and `habit` (on `total`), `measure` (on `level`), `checklist` (on `steps`), `countdown` (on `date`). All are logged by hand. | [02](02-model.md) |
| The type registry | One open list: the five built-ins plus one offered type for each offer of a module that is on | [04](04-plugin-seam.md), section 5 |
| The scoring kernel | Pure functions from a definition and its entries to facts. They read no clock, no database and no registry. Where an entry came from is not an input. | [03](03-scoring.md) |
| Period and rhythm, the two status rules | "Adds up" and "stands alone"; a goal follows exactly one | [03](03-scoring.md) |
| Streaks, the record, catch-up, skips and time away | Catch-up is a per-goal switch, off by default, offered only on amounts. A skipped window is marked "Skipped" and neither breaks nor extends a streak | [03](03-scoring.md) |
| Containers and the roll-up | Nesting, order, notes, put away; counts by status, never a percent or a sum | [02](02-model.md), [03](03-scoring.md) |
| Tracks and entries | One scored number; one dated fact | [02](02-model.md) |
| Revisions | A change to a goal takes effect from a date, so the past is scored as it was defined then | [02](02-model.md) |
| Logging by hand, and the record of edits | Done by whoever is here; any hand entry editable at any time, with each edit kept | [02](02-model.md), [07](07-backend-and-api.md) |
| The copy from a module | Asking a module for readings and writing them as entries; the rule that a copied entry may supersede a matching hand entry | [04](04-plugin-seam.md), section 4 |
| The goal widgets and the four preseeded boards | Tiles for a goal, a container, lists and summaries | [05](05-widgets-and-boards.md) |
| Looking back, put away, do again | Two dates over the tree; a "Put away" list; a repeat linked to the goal it repeats | [02](02-model.md) |
| Asks | What a track needs now, sent to the to-do list and the calendar | [07](07-backend-and-api.md) |

What Goals core does **not** keep: any knowledge of money, chores, running, lifting, an outside system, or a module's id. A savings goal, a spending cap, a routine and a running goal are all offered types.

## 4. The hierarchy

Every document of the set assumes this one line.

```
Container (nested, at most 4 levels)
  └─ Goal            a definition: type, shape, time frame, who it is for
       └─ Track      one scored number: the shared one, or one person's
            └─ Entry one dated fact: an amount, a reading, a tick
```

| Level | What it is | Rules |
|---|---|---|
| Container | The one thing that nests. It has a name, a note in the family's words, optional dates, an order among its siblings, and a parent container or none. | At most four levels deep. A container holds containers and goals. It is not a goal and is never scored: it reports a roll-up of what is inside it at every depth. It opens as a board of its own. A parent can put it away with everything in it and bring it back. There are no fixed starter containers. |
| Goal | A definition (a type on one shape, a time frame, a period and a rhythm, who it belongs to) and its tracks. | Sits in exactly one container. Goals do not nest. A goal has its own start day and, when it has one, its own end day; no year owns it. It is live from the day it is set up. It has one number: a second number is a second goal in the same container. |
| Track | One scored number inside a goal. | A goal has either one shared track or one track for each person. A person has at most one track in a goal. A goal of the `date` shape has no track. A track is scored from its own rows only. |
| Entry | One dated fact on a track. | It is the only source of progress. It is entered by hand or copied from a module's reading. A hand entry may be edited or removed at any time, with the edit recorded. A copied entry is never edited by hand. |

Rows that hang beside the spine, each defined in [02-model.md](02-model.md):

| Beside | Hangs on | Purpose |
|---|---|---|
| People of a goal | Goal | Who the goal belongs to. All owners are equal. |
| Steps | Goal of the `steps` shape | The items of a list; an entry ticks one. |
| Revisions | Goal | Dated changes to the definition. |
| Skips (`goal_skips`, new) | Goal, or a person or the household for time away | Date ranges that neither break nor extend a streak: one window of one goal a parent skipped, time away, or a gap a module could not answer for. |
| Source (`goal_sources`, new) | Goal | The goal's use of a module's offer and what the parent picked. One live row for each goal that has one. |

Two consequences are relied on everywhere:

- **Several numbers under one heading are a container with a goal for each.** Time with each kid is two goals under one container. There is no group type and no parent goal.
- **A container and a goal are each a `home.Thing`** in one tree, so the platform's visibility rule on a container covers everything inside it ([06-people-and-visibility.md](06-people-and-visibility.md)).

## 5. Vocabulary

One line for each term the set uses. Where a term is a table, a type or a function, its definition is in the document named.

### 5.1 The platform (exists on main)

| Term | Meaning |
|---|---|
| Module | One part of the dashboard with one id on both sides: `internal/<id>/` and `web/src/modules/<id>/`. Goals is `goals`. |
| Kit | `internal/kit`: the helpers every module's routes and services use (`kit.Op`, `kit.Tells`, `kit.Fail`, `kit.ActFor`, `kit.Sees`, `kit.Settings`, `kit.Record`). |
| Home | `internal/home`: the interfaces through which modules meet. No module imports another. |
| Board | An ordered set of tiles the platform keeps on the server under a key, with the grid it is on. |
| Grid | The grid of squares a board is on, picked by a parent while arranging and saved with the board. |
| Widget | One kind of tile a module offers, named `module.name`. |
| Tile | One placed widget on a board, with its size and its settings. |
| Tile settings | What a parent sets on one tile, declared by the widget as fields (`fieldSettings`). |
| Sheet | A full-screen view another screen opens by id. |
| Thing | `home.Thing`: something a parent can show to some of the family. Every container and every goal is one. |
| Visibility rule | The platform's rule for who sees a thing, asked through `kit.Sees`. Goals stores no rule of its own. |
| Published number | A value a module offers through the board engine's `Metric` (its manifest's `metrics`, a `MetricSource`) for a tile with a `follow` field to show. It is a screen matter and is not the plug-in seam. |
| Integration | An outside system a module declares as a `home.Integration` and reaches with `kit.Connect`. |
| The log | The platform's record of what was done, in Admin under Logs. A job writes to it with `kit.Record`. |
| Topic | What an event is published on. A module's topic is its id. |
| Kid lock | The platform's lock: a locked screen answers 423 to a change until a parent's PIN is given. Goals does nothing for it. |
| Wall | The household's shared screen. Any other device is "not the wall". |

### 5.2 Platform parts that are new

Each is defined in [08-shared-platform.md](08-shared-platform.md) under the id shown.

| Term | Meaning |
|---|---|
| Subject (B1) | The one thing a board is for, when it is for one: `{kind, id}` for a person, a container or a goal. |
| Kept tile (B2) | A tile a board always carries. It can be moved and resized, never removed. |
| Suggests, "Add a widget" square (B3) | The widgets a board proposes, and a square that opens the gallery. It is shown without pressing Arrange to a signed-in parent. |
| Starts from (B4) | A board that begins as a copy of a template board. It carries a plug-in template's dashboard. |
| Board sheet (B5) | A sheet that holds a board. The opened goal is one. |
| Needs (B7) | A widget's statement of the module it needs; a tile whose module is off is not offered. |
| Figure, numbers hidden (D3) | The part every figure is drawn with, and the screen's switch that draws a mark in its place. |
| "More for parents" (D4) | A quiet line or tile, "More for parents · PIN", with no count and no names. |
| Face session (P1) | A short server session started by tapping the face of a person with no PIN. |
| Quantity (S1) | `internal/quantity`: a value in whole thousandths. 3.2 miles is 3200. |

### 5.3 The model

| Term | Meaning |
|---|---|
| Container | The one thing that nests; holds containers and goals (section 4). |
| Note | Free words on a container. Nothing is built around them. |
| Roll-up | What a container reports about everything inside it at every depth: counts of tracks by status, goals open and done, and the worst status as the tone of its chip. Never a percent, never a sum of amounts. |
| Goal | A definition and its tracks (section 4). |
| Shape | One of four generic ways a number is scored: `total`, `level`, `steps`, `date`. |
| `total` | Entries are summed in a window and compared with a target. A habit and a cap are both totals. |
| `level` | The latest or best reading is compared with a start value and a target. |
| `steps` | Done steps over live steps. |
| `date` | A day to count down to. It has no track and no status. |
| Type | A named kind of goal on exactly one shape, held in the registry. |
| Built-in type | One of the five types Goals brings: `count`, `habit`, `measure`, `checklist`, `countdown`. |
| Offered type | The type a module's offer becomes in the registry. Its key is the offer's key. |
| Type key | The stored name of a goal's type. A built-in has no dot (`habit`); an offered type is `<module>.<name>`. |
| Registry | The one open list of types: built-ins plus offered types. |
| Direction | Whether a target is a floor to reach (at least) or a cap to stay under (at most). |
| Time frame | Whether a goal is by a date, over a year, repeating, or open ended. |
| Period | The stretch a goal's target is over: "10 a week" has a period of a week. A goal by a date has none. |
| Rhythm | The stretch a goal's share comes due in, which is what it is paced by: a day, a week, a month, a quarter, a year, each one, or the whole of it. |
| Window | One period of a repeating goal, or the one stretch from start to end of a goal by a date. |
| Audience | Who a goal is for: named people or the household. |
| Tracking | Whether a goal has one shared number or one for each person. |
| Household goal | A goal for the whole household. Whoever is here logs it; the entry credits the household. A person may add its tile to their own page. |
| Shared goal | A goal several named people own with one number. The owners are equal. |
| Track | One scored number (section 4). |
| Entry | One dated fact on a track (section 4). |
| Hand entry | An entry a person logged. It records who it is for and who entered it. |
| Tick | A hand entry with no amount: "done on this day". |
| Detail | Extra facts on an entry that are never scored (reps, a time). |
| Step | One item of a `steps` goal. |
| Revision | A dated change to a goal's definition. |
| Skip | One window of one goal (a week, a month) that a parent set aside, for everyone on the goal or for one person. Its input is "Skip this week" on the goal's page; "Undo" removes it. |
| Time away | A range of days a parent sets for one person or for the whole household. Every goal it touches is skipped for those days, by whole weeks where the goal is paced by the day or the week. |
| Skipped | The mark on a window every day of which is skipped or away. It is not a hit and not a miss, and it neither breaks nor extends a streak. |
| Life | From a goal's start day to the day it is closed. |
| Outcome | How a closed goal ended: reached, missed, dropped or replaced. |
| Put away | What a parent does to a container or a goal that is finished with. It leaves the boards and stays in the "Put away" list, with its entries and scores, and can be brought back. |
| Do again (repeat) | A new goal with the same definition for the next stretch, linked to the one it repeats. Each scores from its own entries. |
| Replacement | A new goal made to take over from one whose shape had to change. Linked for history only. |
| Series | A goal and the earlier goals it repeats or replaced. A tile is keyed by the series, so it shows whichever member is live. |
| Look-back | The tree of containers and goals viewed over a range of days. Nothing is stored for it. |
| Reset | The weekly sitting where the family goes through what is due. It writes entries like any other logging. |

### 5.4 Scoring

All of these are defined in [03-scoring.md](03-scoring.md).

| Term | Meaning |
|---|---|
| Kernel | The pure scoring package, `internal/goals/score` (new). |
| Facts | What the kernel computes for one track as of one day. |
| Adds up | The status rule for a goal by a date, or a period paced by a smaller rhythm. What is short carries and can be made up. |
| Stands alone | The status rule for a repeating goal whose rhythm is its period. Each window is hit or missed when it ends. 9 of 10 is a miss. |
| Share | What one rhythm should hold: "20 a month". |
| Due | A share comes due at the end of its rhythm, and the last one on the goal's end date. |
| Running rhythm | The rhythm today is in. It is shown ("12 of 20 this month") and never counted against the status. |
| Health | The computed status word: on track, needs a push, behind, over, or none. |
| Tone | How a status is drawn. A widget states the tone; the theme picks the colour. |
| Thresholds | The household's settings for how many misses in a row need a push and how many are behind. |
| Record | The row of marks for the finished windows of a goal that stands alone: hit, missed, caught up, or left out. |
| Streak | Windows met in a row. A miss restarts it. An open-ended goal shows its streak in place of an on-track word. |
| Catch-up | A per-goal switch, off by default, offered only on amounts. When on, doing the next window's target plus the shortfall marks the missed window "caught up" and keeps the streak. |
| Ask | What a track needs in its running rhythm, in words. |
| Last time | The date of the newest live entry on a track. |

### 5.5 The plug-in seam

All of these are defined in [04-plugin-seam.md](04-plugin-seam.md) and are new.

| Term | Meaning |
|---|---|
| Plug-in | The part of a module that offers goals: its offers on the server and its offer drawings and templates in its web manifest. It lives in the module's own folders. |
| Seam | The declarations in `internal/home` (`home.GoalOfferer`, `home.GoalOffer`) and the two lists on the web manifest (`goalOffers`, `goalTemplates`). |
| Offer | One kind of thing a module can turn into a goal: "an account's balance", "miles run". |
| Field, picked | What an offer asks the parent to choose in the new-goal form, and the stored choice. |
| Source | One goal's use of an offer plus what was picked. |
| Reading | One dated value a module answers with, carrying the module's own stable reference. |
| Read | One call of an offer's `Read` and the copy of its answer into entries. |
| Copied entry | An entry written from a reading (origin `source`). It is updated in place when its reading changes. |
| Supersede | A copied entry replacing a matching hand entry for the same track and day. The hand entry is kept as voided history. |
| Possible duplicate | A hand entry and a copied entry that are close but not a clear match. It is flagged, not resolved. |
| Hand beside | An offer's statement that hand entries are allowed beside copied ones. Without it the goal takes no hand entry and shows an "Open in ..." link. |
| Template | A ready-made goal in a module's manifest: a type, a prefilled form and a starting board that may mix goal tiles with the module's own. |
| Prefill | A starting value in the new-goal form. An offer may prefill "Who sees it"; a prefill is never a rule. An offer that locks its audience (`AudienceLocked`, Money's two offers) sets a rule instead. |
| Paused | The state of a goal whose module was switched off: no reads, no entries, no asks, scored as of the day it paused, history kept. |

### 5.6 People and visibility

All of these are defined in [06-people-and-visibility.md](06-people-and-visibility.md).

| Term | Meaning |
|---|---|
| Here | Who is at the screen now. Tapping a face says "this is me" and nothing else. |
| Has a PIN | The one fact about a person that being here reads. Parents must have one; kids may. |
| Acting for | A parent who is here tapping a kid's face and acting as that kid. The session stays the parent's; entries are for the kid, entered by the parent. |
| Done by, entered by | Who an entry is for and who typed it. For a household entry "entered by" is kept for the audit trail only. |
| My page, Pages | Two controls beside the faces: the page of whoever is here, and a list of everyone's. |
| Parents only | Short for a thing the platform's rule gives to the parents alone. Goals stores no such column. |
| Hide numbers | The eye at the top of the screen. A tap shows or hides figures. A long press keeps that screen hidden, through sign-out, until a long press again. It is not a protection. |
| Idle time | The seconds after which being here ends. |

### 5.7 Building

All of these are defined in [../build/README.md](../build/README.md).

| Term | Meaning |
|---|---|
| Platform part | A part that can be described without a goal word, that a second module could use unchanged, and that would force a cross-module import if it lived in Goals. |
| Built first, alongside, later | When a platform part is built: before Goals relies on it, in the phase of its first user, or not yet. |
| Phase, step, lane, exit step | A phase is a list of steps; a step is one agent's change; steps in different lanes run in tandem; the exit step proves the phase. |
| Wall check | Something only a person at the real wall can judge. It is a row in [../build/wall-checks.md](../build/wall-checks.md) with the assumption the build goes on with; the owner tries it whenever they choose, and no phase waits for it. |

## 6. Out of scope

| Not in Goals | Where it belongs, or why not |
|---|---|
| Chores, routines and their ticks | The Chores module. "Complete your weekly jobs" becomes a goal when Chores offers it. There is no hand-ticked stand-in. Sketch in [09-plugins.md](09-plugins.md). |
| Runs, lifts, Strava, the StrongLifts import | A future Workout module, which would offer miles, sessions and best lift, and bring a "Marathon" template. Sketch in [09-plugins.md](09-plugins.md). |
| Budget data and its sync | The Money module. Goals shows nothing of the budget except the entries copied for a goal. |
| Typed balances and "add an amount" for savings or debt | Not built. Such goals read the budget only, show an "Open in ..." link, and cannot exist without the budget connected. |
| A rule that decides who sees a goal from its type | Not built. Every goal is treated the same; the person making it decides. |
| A second rule that sends a percent in place of an amount | Not built. A goal is sent whole or not at all. |
| Blurred or masked goals on a kid's screen | Not built. The server does not send what the reader may not see; the hint is "More for parents" only. |
| Protection of numbers | "Hide numbers" is a screen switch. Encryption of the database is the platform's own issue and its own branch. |
| A year as a thing | No year is stored. A year is two dates laid over the tree. Nothing is built around one family's yearly model or retreat. |
| Fixed starter containers | Not built. First run is empty, with a way to add the first container. |
| Goals inside goals, a group type, decision stages | Not built. Containers nest; a goal is live from the day it is made. |
| A percent or a sum across goals | Not built. A roll-up counts. |
| Ranking people against each other | Not built. A tile for several people shows each against their own target in family order. |
| A second measure on a goal | Not built, by decision (round 12): a second number is a second goal in the same container; extras are detail on an entry. |
| Items with no measure | Not goals. |
| A make-up day for a fixed-day habit | Not built. A missed day is missed. |
| Stars or credit to the person who tapped a household entry | Not built. |
| Kids changing a goal's definition (grants) | Later; build phase 9. Managing a goal is a parent's. |
| Full sign-in on every device that is not the wall | A platform idea, parked. |
| Layout tables | The platform keeps every board. Goals adds none. |
| What main's `basics` tiles already draw (a note, a countdown, a number, progress) | Not rebuilt. Goals publishes numbers those tiles can follow. |
| Backward compatibility with the sample screens | None. Old code is replaced and deleted. |

## 7. The system on one page

```
 OUTSIDE SYSTEMS            a budget service            (later) an activity service
        |                          |                               |
        | kit.Connect, Sync        |                               |
        v                          v                               v
+--------------------------------------------------------------------------------------------+
| MODULES  (each independent; none imports another)                                          |
|                                                                                            |
|   money (on main)            chores (on main)            workout (future)                  |
|   own tables, own sync       own tables                  own tables, own sync              |
|   own tiles                  own tiles                   own tiles                         |
|   PLUG-IN:                   PLUG-IN (sketch):           PLUG-IN (sketch):                 |
|     offers, readings,          offers, readings            offers, readings,               |
|     templates                                              templates                       |
+----------+-------------------------+--------------------------+----------------------------+
           |                         |                          |
           |  server: home.GoalOfferer -> []home.GoalOffer   (declared in internal/home)
           |  web:    module.ts goalOffers, goalTemplates    (read through the registry)
           v                         v                          v
===================================== THE SEAM (04) ===========================================
   Goals pulls: an event on a module's topic marks its sources dirty; the job goals.sources
   calls offer.Read and COPIES the readings into goal_entries. A module never pushes and
   never knows a goal exists. Goals never reads a module's tables.
================================================================================================
           |
           v
+--------------------------------------------------------------------------------------------+
| GOALS CORE  (internal/goals, web/src/modules/goals)                                        |
|                                                                                            |
|   type registry = 5 built-ins (count, habit, measure, checklist, countdown)                |
|                   + offered types                                                (04)      |
|                                                                                            |
|   Container > Goal > Track > Entry     revisions, skips, steps, sources        (02)      |
|        ^                      ^                                                            |
|        |                      +--- hand entries, by whoever is here              (06, 07)  |
|        |                      +--- copied entries, from the seam                 (04)      |
|        |                                                                                   |
|   scoring kernel: definition + entries -> facts (status, streak, record, ask)    (03)      |
|   roll-up: facts of every track under a container -> counts                      (03)      |
|                                                                                            |
|   API under /api/v1, wire types, events with kit.Tells                           (07)      |
+----------+------------------------------------------------------+--------------------------+
           |                                                      |
           | facts on the wire                                    | asks, dates
           v                                                      v
+-------------------------------------------+       +-----------------------------------------+
| GOALS WIDGETS  (05)                       |       | OTHER SCREENS, through internal/home    |
|   a goal, a container, lists, summaries,  |       |   to-do list, calendar, weekly reset    |
|   parts of one goal                       |       +-----------------------------------------+
+----------+--------------------------------+
           |  placed by id, beside any module's own tiles
           v
+--------------------------------------------------------------------------------------------+
| BOARDS  (kept by the platform; arranged by parents)                               (05)     |
|   main Goals board | a person's page | a container's page | an opened goal (a board sheet) |
|   any other board (Today, a module's page) may place a goals widget by id                  |
|   a template's starting board mixes goals widgets with its own module's tiles              |
+--------------------------------------------------------------------------------------------+
           ^
           | relies on
+--------------------------------------------------------------------------------------------+
| PLATFORM  (08: every part here is agnostic and is built first)                             |
|   board engine: subject, kept tile, suggests + "Add a widget", starts-from, board sheet,   |
|                 needs-a-module, published numbers from a source                            |
|   design system: ScrollList, CountStrip, Figure + hide numbers, "More for parents"         |
|   people: face session, kit.DoneBy, who is here, acting for a kid, idle time, PIN off wall |
|   server: internal/quantity, the seam's declarations in internal/home, kit.Sees and        |
|           home.Thing (on main), kit.Tells, kit.Record, events, the store's query helpers   |
+--------------------------------------------------------------------------------------------+
```

Reading the map:

1. **Down the left side** is how a number becomes a tile: an outside system or a person, an entry, the kernel, facts, a widget, a board.
2. **The seam is the only line between a module and Goals.** On the server it passes through `internal/home`; on the web through the registry and widget ids.
3. **The platform is under everything.** A part of it is never written inside a Goals change ([../build/README.md](../build/README.md), section 1).

## 8. Design rules every document follows

1. **Shapes compute, types describe, modules supply readings, tiles draw.**
2. **Progress is never stored.** Percent, status, streak and ask are computed from entries on every read.
3. **A track is scored from its own rows and nothing else.** Nothing is read live from another module at scoring time.
4. **Where an entry came from does not change its score.** A goal from an offer and a hand-logged goal with the same entries have the same facts.
5. **One number for a goal, and one for each person in it.** A second number is a second goal in the same container.
6. **A change to a definition is dated.** The past is scored against the definition in force on each day.
7. **The server sends what the reader may see and nothing else.** A screen never hides what the server sent.
8. **Goals names no module.** A module names no goal table.
9. **Anything two modules could use is a platform part.**
