# Projects

A project is a named day to get ready for, such as hosting friends, a move or a trip. Making one makes three things together, in one transaction: the project and its people, a platform list of what to do (kind `projects.tasks`), and an empty made board with the same audience. The module is `internal/projects`, id `projects`.

## Templates

A template is a name, a blurb, whether the day is the day itself (`on`) or a day to be done by (`by`), its rows: a title, a note, how many days before the day it falls (0 to 365) and whom it is handed to (`who`: `anyone` or `parent`), and up to 6 note lines of at most 80 characters each (`notes`, left out of `GET /projects/templates` when empty). The schema holds both limits. The screen puts the note lines on a `basics.note` tile when it places a new project's starting tiles; a project carries none of them. A template has 1 to 6 lists, in order, each with at most 40 rows: the first is its tasks list, with no name (it takes the project's) and no price; each other list has a name no other has and may use a price. `lists` on a template says how many, beside `rows`, the rows on all its lists together. Three are built in (keys `hosting`, `moving`, `trip`), written at start when missing, so every household has them. A built-in template has a `key`; one the family saves later has none.

## Routes

- `GET /projects/templates`: the templates and their rows. Anyone signed in, and the wall, but a kid and the bare wall are sent only the ones built in: a saved template is the parents' (below).
- `GET /projects`: the projects the reader may see, going first. A project is the thing `projects.<id>` under `projects.everything`, shown at making to everyone or to its people (`kit.Show`). A project the reader cannot see is in no listing, and its board and list are not sent either.
- `POST /projects` `{name, day?, templateId?, personIds, isForEveryone, startTime?, endTime?, wantsDinner?}`: a parent only. `startTime` and `endTime` are `HH:MM` in the household's zone, both or neither, the end after the start; without them the day is all day. Hours need a day (422). `day` is optional: a project with no day has no `day`, `dayLabel` or hours on the wire, its rows have no day, it gives nothing to the calendar or Today, and a dinner is not planned (`notMade: ["dinner"]`). A project sends them back with `timeLabel`, the calendar's own words for the span ("6:30 to 9:00"). Each template row becomes a list row whose day is the project's day minus its `daysBefore`, handed out to the helpers (`personIds`, in the order sent):

- `anyone` rows go round all the helpers in that order.
- `parent` rows go round the parents among them, or go to the parent making the project when none was picked.
- A row goes only to someone who sees the project. On a project for the parents alone, a kid among the helpers is passed over, so `anyone` rows go round the parents picked, or to nobody when only kids were. Someone not active in the family is passed over too.
- With no helpers picked, no row has a person.

The same picks always give the same hand-out. A parent changes a row's person afterwards with the list's own `PATCH`. A row given to someone reaches their Today through the list source, which shows it only to a reader who sees the list, and so the project. The board starts empty: its starting tiles are the screen's job, which arranges it with `PUT /boards/{key}`. The board's key is `project-<name>`, with `-2`, `-3` and so on when taken.
- `PATCH /projects/{id}` `{name?, day?, clearDay?, startTime?, endTime?, clearTime?}`: a parent only, for a project they may see (404 otherwise). A clear flag beside a value is refused (422), as are hours on a project with no day; clearing the day clears the hours too. Moving the day from one date to another moves every open row of every one of the project's lists that has a day by the same number of days, in the same transaction; done rows and rows with no day stay. Giving a day to a project that had none, or clearing it, moves nothing. A new name renames the board always, and the tasks list only while its name was still the project's old name and no other list of the project has the new name. The answer is `{project, rowsMoved}`, the rows moved on all the lists together.
- `PUT /projects/{id}/state` `{state}`: a parent only, `going` or `over`. Over puts the board and every list in use away: the board leaves `GET /made-boards` and cannot be arranged, but `GET /boards/{key}` still reads it; the lists leave `GET /lists`. Going brings them all back with their ticks, but not a list a parent had put away. Nothing is deleted, and there is no route to remove a project.

## Lists

A project starts with one list, its tasks list, named as the project. A parent may add more, up to 6 in use with the tasks list. A project sends the lists in use as `lists`, `[{listId, name, isTasks}]`: the tasks list first, then the others in their order. An over project still sends its lists. To a parent it also sends `putAwayLists`, `[{listId, name}]`, the oldest put away first, left out when there are none; a kid and the wall never get it.

- `POST /projects/{id}/lists` `{name, usesPrice?}`: adds a list and answers 201 with it. Every added list is made the same way: anyone adds to it, it ticks, a row has a note, a day and a person, and a price when `usesPrice` (the list then carries totals, `docs/lists.md`), and it is not on the plus and has no page of its own. It is kind `projects.tasks` under the project, like the tasks list.
- `PATCH /projects/{id}/lists/{listId}` `{name}`: renames one of the project's lists, the tasks list too.
- `DELETE /projects/{id}/lists/{listId}`: puts the list away, 204. It is archived with its rows, leaves every screen and Today, and moves from `lists` to `putAwayLists`. Its name is free for another list meanwhile. A project keeps at most 20 put-away lists: at the cap this answers 409 and none is dropped.
- `POST /projects/{id}/lists/{listId}/back`: brings back a put-away list with its rows, at the end of the order, and answers 200 with it.

All four are a parent's, for a project the parent may see (404 otherwise), and a list that is not this project's is 404 (for `back`, one it has not put away). Names are trimmed, 1 to 60. Each answers 409 for a project that is over, a seventh list in use, a name another list in use has (case and outer space aside), and, on `DELETE`, the tasks list. A put-away list stays put away when the project is over and going again, and a moved day leaves its rows alone.

A project made from a template gets each of its other lists after the tasks list, in order, with the list's name and price column. Their rows get a day like the tasks list's rows but are never handed out: an extra list is things to get or bring (the trip's Packing), shared by whoever gets to it, not jobs for one person, so its rows have no person and a template refuses a `parent` row on one (422). The built-in trip has Packing: Clothes, Chargers, Snacks and Toothbrushes. Migration 00137 moved the three Pack rows of a household's trip onto it only while they were still the ones that shipped; a trip a household had changed was left as it was.

## On the calendar

The module is a `home.DateContributor`. Each going project the reader may see (`kit.SeesAs` with the viewer, the same chain as the listing) is one event on its day: `kind` `project`, the project's name as its title, id `project-<id>`, never editable. Without hours it is all day; with them it starts and ends at those times in the household's zone and carries `timeLabel` and `startLabel` as any timed event does. An over project gives no event, and going brings it back. Its `page` is the project's board (`BoardsKit.Page`), sent only to a reader who may open that board.

## Goals

A parent links a project to up to 6 goals, by the goal's series as a goal tile names it, so a link carries on when the goal repeats. A project sends the links the reader may see as `goals`, `[{seriesId}]`, in the order linked. It is left out when there are none, and a link to a goal the reader may not see is left out too, so "no link" and "a link you may not see" are the same bytes.

- `POST /projects/{id}/goals` `{seriesId}`: links the goal, 204. Linking again changes nothing. A goal the parent may not see, or that is not there, is 404. A seventh link the parent sees is 409; links they may not see are not counted, so a refusal never tells them one is there.
- `DELETE /projects/{id}/goals/{seriesId}`: drops the link, 204. 404 when there is none the parent sees.

Both are a parent's, for a project the parent may see (404 otherwise), and answer 409 on a project that is over; its links stay and are listed. A template never carries a link.

Projects never reads Goals' tables. It keeps the links in `project_goals` and asks Goals which of them the reader may see through `home.GoalSeer.SeenGoals`, which only Goals answers: one query for all the ids of a listing, and a hidden goal and one that is not there are dropped the same way, at the same cost. With Goals off it answers none, and no link is sent. `project_goals.series_id` references `goal_series` with `ON DELETE CASCADE`, so deleting the last goal of a series removes the series and its links: this is the cross-module reference rule in `docs/sql.md` section 1, and the key is the one place the schema can hold that a link names a real goal.

## Guests

A parent may say which contacts (People, `docs/people.md`) are coming to a project, up to 40. A guest is only coming: not a person on the project, never given a task, never in a household picker. A project sends the guests the reader may see as `guests`, `[{contactId, name}]`, in the order added, and nothing else about a contact. It is left out when there are none, and a guest the reader may not see is left out too.

- `POST /projects/{id}/guests` `{contactId}`: adds the guest, 204. Adding again changes nothing. A contact the parent may not see, or that is not there, is 404. A 41st guest the parent sees is 409; guests they may not see are not counted.
- `DELETE /projects/{id}/guests/{contactId}`: takes the guest off, 204. 404 when there is none the parent sees.

Both are a parent's, for a project the parent may see (404 otherwise), and answer 409 on a project that is over; its guests stay and are listed. A template never carries a guest. Both tell `projects.changed` on `projects` and `contacts`, since a contact's page lists its projects.

Projects never reads People's tables. It keeps the links in `project_guests` and asks People which of them the reader may see through `home.ContactSeer.SeenContacts`, the same one rule every contact read uses; it answers only a name, fails closed with no one signed in, and drops a hidden contact and a missing one the same way. `project_guests.contact_id` references `contacts` with `ON DELETE CASCADE`, so removing a contact takes it off every project. The other way, People asks `home.GuestSeer.ComingTo` for the projects a contact is coming to, and Projects answers only those the reader may see, by the same rule `GET /projects` uses. With either module off the seam answers none.

## Money

A parent links a project to one budget category. A project stores a reference (the category's outside id, `project_money.category_ref`) and never an amount or a name: the screen reads those from Money itself, `GET /money/categories/{ref}`, which only a parent may. The link is sent only to a parent, as `money`, `{ref}`. Anyone else is sent the project as if it had none, the same bytes, and Projects does not even ask Money for them.

- `PUT /projects/{id}/money` `{ref}`: links the category, 204, replacing the last one. A category Money does not have, or the parent may not see, is 404.
- `DELETE /projects/{id}/money/{ref}`: drops the link, 204. 404 when the project is not linked to that category. A category that is gone clears like any other.

Both are a parent's alone (403 for anyone else) and 409 on a project that is over. Projects never reads Money's tables. It asks through `home.MoneySeer.SeenCategories` which refs Money has and the reader may see. Money keeps rows per month, so the seam reads the latest month kept that is not after this one: in the first hours of a new month, before the sync has brought its rows, a category reads as last month's and never as gone. A category the seam does not return is sent to a parent as `{ref, isGone: true}`, so the screen can say so and offer Clear. There is no foreign key: Money's rows are per month and a sync can drop a category, so the reference outlives it.

## Dinner

A template that has a dinner (`hasDinner`, so far `hosting`) lets the maker ask for one with `wantsDinner`; for any other template it is ignored. The night is planned through `home.DinnerPlanner`, which Meals answers with `PlanNightTx`, inside the project's own transaction: the night's row is written with the project or not at all, and any failure rolls back the whole making. The meal plan is told the day and nothing else: the night is titled in Meals' own words ("Dinner"), never with the project's name, since the whole family reads the meal plan and who sees a project can change later. The link from the project to its night is only on the project (`projects.dinner` and its day), which only those who see the project read. A night already planned is never replaced. What the project left is in `projects.dinner` and on the wire:

| State | Wire | The screen reads it as |
|---|---|---|
| Not asked for | no `dinner`, no `notMade` | nothing to say |
| Planned by the project | `dinner: {date, wasAlreadyPlanned: false}` | dinner is planned for the night |
| A dinner was already there | `dinner: {date, wasAlreadyPlanned: true}` | the night already had a dinner, kept as it was |
| Not made | no `dinner`, `notMade: ["dinner"]` | dinner was not planned: Meals is off, or the day is past what Meals can plan |

Over leaves the dinner in the plan, and so does moving the project's day: the dinner is real, stays on its night, and the project's dinner note keeps that date (`projects.dinner_day`). Nothing is planned for the new day. and going again plans nothing a second time: the night is planned only when the project is made. The dinner note reaches only a reader who may see the project.

## Saved templates

A parent keeps a project as a template of their own, and changes or removes it later. Every route is a parent's only; each write tells `projects.templates` on `projects` alone, with no id or name.

- `POST /projects/{id}/template` `{name, blurb?}`: 201 with the new template (`isSaved` true, no `key`). Only a project the parent may see, going or over; one they may not see answers 404, as if it were not there. It keeps:
  - the list's rows in the order they were added, ticked or not, up to the first 40 (more are left out without a word; `rows` says how many were kept). Each keeps its name and note; its `daysBefore` is the project's day minus the row's day, 0 for a row with no day, a project with no day or a day after the project's, 365 at most; a row given to a parent is a `parent` row, any other an `anyone` row.
  - each list in use, in order, with its name, its price column and its rows as above (put-away lists are left out). A row's price is never kept: a template is for next time, when prices differ.
  - the day label, the note lines and whether it has a dinner from the template the project was made from; with none left, the day is `on`, no note lines, and a dinner when the project planned one.
  - the board's tiles, up to 30: widget, size and row start, but not a tile's schedule or show-when. In each tile's settings a top-level key that holds the project's own value is taken out and named in `fromProject`: `listId` (its list id, as a number or a string), `boardKey` (its board key), `day` (its day), `people` (its people's ids, in any order) and `title` (its name). The screen sets those from the new project when it places the tiles, so a project made from the template never points at the old project's list or board. A `listId` tile on a list in use keeps which of the template's lists it shows; `GET` sends it as `listAt`, that list's place in `lists` (0 the tasks list), and the screen sets `listId` to the new project's list at that place. A tile on a put-away list is left out. Settings nested inside another key are not walked: a widget that keeps a list id deeper down keeps the old one.
- `GET /projects/templates/{id}`: the template, its `lists` (each with its id, `name` but for the tasks list, `usesPrice` and its rows with ids), and its tiles (`[]` for one built in). 404 for one not there.
- `PATCH /projects/templates/{id}` `{name?, blurb?, dayLabel?, notes?, hasDinner?}`: changes what is sent. `notes` replaces all the note lines: at most 6, each 1 to 80 characters, or 422.
- `PUT /projects/templates/{id}/lists` `{lists}`: replaces the lists and every row, in order, under the rules above (422 otherwise). A list sent with its `id` keeps it, and the tiles on it follow it to its new place; one without an `id` is new. A list left out goes, and so do the tiles on it: a tile never moves onto another list. An `id` that is not one of this template's other lists, or the same one twice, is 422; the first list is always the tasks list.
- `DELETE /projects/templates/{id}`: 204. A project made from it goes on as it was, with no `templateId`.

A template never carries a link to Money or to a goal: those name one family's real things, so a project made from a template starts with neither. A template built in answers 409 to each change. A project is made from a saved template with `POST /projects` like any other. A kept tile setting can go stale (a person who has left, a widget's setting it no longer reads): the widget's own parser falls back to its default, and the server neither checks nor refuses one.

## Held boards and lists

The board is held by the module (`made_boards.module`): `/made-boards` refuses to rename or remove it (409). The list's kind is `ModuleManaged`, so only this module makes, puts away or brings back such a list. The module writes neither platform table: it calls `kit.Boards(...).MakeTx`, `ArchiveTx`, `BringBackTx`, `RenameTx` and the list kit's matching calls, with the list kit's `ShiftDaysTx` for a moved day, inside its own transaction. Each works only in a write of the kind's own module, by the module the platform stamps on the request. The seed runs with nobody signed in, where those entries refuse. It makes the project through the same path with the kit's start entries instead (`BoardsKit.MakeAtStartTx`, `ListsKit.MakeAtStartTx`, `kit.ShowAtStart`), all in one transaction. Run again, it finds the project by name and stops. It then gives the project a second list, Snacks, with a few rows, unless it has one of that name.

## Events

Who sees the board and the list is who sees the project. Both sit under it (`under_thing` = `projects.<id>`, so the project's id is taken from its identity first) and have no rule of their own: the made-board reads and the list kit ask `kit.UnderChain`, `projects.<id>` then `projects.everything`, in the one place each picks its chain, and list events go to that audience too. Visibility does not offer them, and a rule put on `board.<key>` or `lists.<id>` of one is refused (409). Only `MakeBoard.Under` and `MakeList.Under` set it, for the calling module's own thing, on a held board or a managed kind; the schema checks the module prefix as well.

`projects.made` tells `projects, lists, dashboard, visibility, modules, calendar, meals, today`; `projects.changed` tells `projects, lists, dashboard, visibility, modules, calendar, today`, for a change and for linking or dropping a goal or a budget category (no event of its own, so a reader who may not see the link cannot tell one moved), and `projects, contacts` for adding or taking off a guest; `projects.state` tells `projects, lists, dashboard, modules, calendar`; `projects.lists` tells `projects, lists, dashboard, today`; `projects.templates` tells `projects`. They carry only the type and topics: no id, name or count, so a reader who cannot see a project learns nothing from them.

## Not yet

Removing a project. Today's plan and a person's day read only `event` kinds, so a project's day is on the calendar but not there yet.
