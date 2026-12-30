# Projects

A project is a named day to get ready for, such as hosting friends, a move or a trip. Making one makes three things together, in one transaction: the project and its people, a platform list of what to do (kind `projects.tasks`), and an empty made board with the same audience. The module is `internal/projects`, id `projects`.

## Templates

A template is a name, a blurb, whether the day is the day itself (`on`) or a day to be done by (`by`), and its rows: a title, a note and how many days before the day it falls (0 to 365). Three are built in (keys `hosting`, `moving`, `trip`), written at start when missing, so every household has them. A built-in template has a `key`; one the family saves later has none.

## Routes

- `GET /projects/templates`: the templates and their rows. Anyone signed in, and the wall.
- `GET /projects`: the projects the reader may see, going first. A project is the thing `projects.<id>` under `projects.everything`, shown at making to everyone or to its people (`kit.Show`). A project the reader cannot see is in no listing, and its board and list are not sent either.
- `POST /projects` `{name, day, templateId?, personIds, isForEveryone}`: a parent only. Each template row becomes a list row whose day is the project's day minus its `daysBefore`, with nobody on it. The board starts empty: its starting tiles are the screen's job, which arranges it with `PUT /boards/{key}`. The board's key is `project-<name>`, with `-2`, `-3` and so on when taken.
- `PUT /projects/{id}/state` `{state}`: a parent only, `going` or `over`. Over puts the board and the list away: the board leaves `GET /made-boards` and cannot be arranged, but `GET /boards/{key}` still reads it; the list leaves `GET /lists`. Going brings both back with their ticks. Nothing is deleted, and there is no route to remove a project.

## Held boards and lists

The board is held by the module (`made_boards.module`): `/made-boards` refuses to rename or remove it (409). The list's kind is `ModuleManaged`, so only this module makes, puts away or brings back such a list. The module writes neither platform table: it calls `kit.Boards(...).MakeTx`, `ArchiveTx`, `BringBackTx` and the list kit's matching calls inside its own transaction. The seed runs with nobody signed in, where those entries refuse. It makes the list first with `MakeAtStart`, then, in one transaction of its own, puts it under the project (`store.ListPutUnderTx`) and drops its own rule, and makes the board (`store.MadeBoardCreateHeldTx`, held by `projects`), the project and its rule, through the store's functions as goals' seed writes its rules, never by SQL. Run again, it finds the project by name and stops, or reuses the open list a failed run left.

## Events

Who sees the board and the list is who sees the project. Both sit under it (`under_thing` = `projects.<id>`, so the project's id is taken from its identity first) and have no rule of their own: the made-board reads and the list kit ask `kit.UnderChain`, `projects.<id>` then `projects.everything`, in the one place each picks its chain, and list events go to that audience too. Visibility does not offer them, and a rule put on `board.<key>` or `lists.<id>` of one is refused (409). Only `MakeBoard.Under` and `MakeList.Under` set it, for the calling module's own thing, on a held board or a managed kind; the schema checks the module prefix as well.

`projects.made` tells `projects, lists, dashboard, visibility, modules`; `projects.state` tells `projects, lists, dashboard, modules`. They carry only the type and topics: no id, name or count, so a reader who cannot see a project learns nothing from them.

## Not yet

Times on the wire, dinner, the calendar, saving a project as a template and removing a project.
