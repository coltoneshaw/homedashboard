# Lists

The platform list is one kind of list any module can use: a list of rows a family adds to, ticks off and clears. The server keeps it (`internal/kit/lists.go`, tables `lists` and `list_items`); the routes are in `internal/httpapi/routes_lists.go` and only call the kit.

Who may see, add, tick, change and clear is in `docs/visibility.md`, "Lists". It is not repeated here.

## Kinds

A list is of one kind (`home.ListKind`). A kind says which fields its rows may carry (`note`, `amount`, `label`, `day`, `person`), whether they tick, whether a second add of the same open row adds to it (`Merges`), how many open rows it holds (`Cap`) and how long a ticked row stays (`TidyAfterDays`).

- The platform's kinds are `lists.plain` (note, day, person) and `lists.shopping` (amount, label, note; merges by name and unit).
- A module brings its own by implementing `home.Lister`. Its kind's key starts with the module's id, and its lists are gone while the module is off.

Two more switches on a kind:

- `Open`: a list of the kind has no rule of its own when made. Whoever may see what it is in (`lists.everything`) sees it, until a parent closes it in Visibility. Other kinds are closed as made: the maker's audience is the rule.
- `ModuleManaged`: a list of the kind is its module's to keep. It is made, put away and brought back only in a write of that module (below), and `Archive` refuses it for everyone, a parent included. The kit's view says `CanEdit` false.

A list uses some of its kind's fields, chosen when it is made. A row with a field the list does not use is a 422.

## Making a list

There is no route yet. A parent's code calls `kit.Lists(deps).Make(ctx, &kit.MakeList{...})`; a module that keeps a list of its own calls `MakeAtStart` from its seed or start. `MakeList.Rows` are the first rows, added in the same transaction under the same rules as an add (fields, merge, cap).

A module that keeps a list beside a row of its own uses `MakeTx`, `ArchiveTx` and `BringBackTx` inside its own transaction, so both change or neither. Each is a parent's, checked in the kit. For a `ModuleManaged` kind they work only in a write of the kind's own module: the module is the one the platform stamps on the request (as `kit.Show` reads it), never an argument. Another module's write and the platform's own `/lists` routes (which write as `lists`) are refused. `ArchiveTx` and `BringBackTx` refuse a list of any other kind. None of the three publishes: the operation tells, with `kit.ListsTopic` beside the module's own topic. The list is a thing (`lists.<id>`, under `lists.everything`) with the audience its maker gives it. `isOnPlus` and `hasPage` are kept and sent, and nothing changes them yet.

## Routes

All under `/api/v1`. A list the reader may not see is 404 on every one.

| Route | What |
|---|---|
| `GET /lists` | the lists the reader may see, `{lists: [ListSummary]}` |
| `GET /lists/{id}` | one list and its rows: open ones in the order added, then ticked ones, newest first |
| `POST /lists/{id}/items` | add a row: 201, or 200 with the row it merged into |
| `PATCH /lists/{id}/items/{itemId}` | change a row; `clearDay` and `clearPerson` empty those fields |
| `PUT /lists/{id}/items/{itemId}/done` | tick a row (204) |
| `DELETE /lists/{id}/items/{itemId}/done` | untick a row (204) |
| `DELETE /lists/{id}/items/{itemId}` | remove a row (204) |
| `DELETE /lists/{id}/done` | clear the ticked rows, `{removed}` |

A summary carries `canAdd`; a row carries `canTick` and `canRemove`. A screen shows a control only when it says so, and never works the rule out for itself.

## Events

Every write is told by the kit on the topics `lists`, `lists.<id>` and, for a module's kind, the module's id, to the readers who may see the list and nobody else. The events are `lists.item.added` (a merge too), `lists.item.changed`, `lists.item.ticked`, `lists.item.unticked`, `lists.item.removed` and `lists.cleared`. The routes say `kit.Touches("lists")`.

`lists` (`kit.ListsTopic`) is the topic every list write tells, whoever made it: a module's operation that makes, changes or puts away a list puts it in its `Tells` beside its own topic. `lists.<id>` is told only by the kit and the platform's own `/lists` routes, and is a finer hint: a screen showing one list refetches on `lists` too and never relies on `lists.<id>` alone.

## The grocery list

Meals keeps one list of the kind `meals.groceries` (amount, a label named Store, note, day; merges; cap 200; ticks; a ticked row goes after 14 days). It is `Open` and `ModuleManaged`. The migration that moved `grocery_items` into `list_items` makes it, and the kind declares itself `Single`: the kit marks its lists `is_single`, and a partial unique index on `lists (kind) WHERE is_single AND archived_at IS NULL` holds one open list of any such kind. The schema names no module. Because the kind is `Open`, everyone sees the list until a parent says otherwise in who-sees (`lists.<id>`); to a reader it is hidden from, `GET /meals/groceries` answers an empty list and every grocery write answers 404, and `GET /lists` leaves it out. A screen finds it in `GET /lists` by its kind. The routes under `/meals/groceries` answer as before and read and write it through the kit; each write tells both `meals.grocery.*` (topics `meals`, `today`) and the kit's `lists.item.*`.
