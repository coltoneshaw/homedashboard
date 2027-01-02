# Lists

The platform list is one kind of list any module can use: a list of rows a family adds to, ticks off and clears. The server keeps it (`internal/kit/lists.go`, tables `lists` and `list_items`); the routes are in `internal/httpapi/routes_lists.go` and only call the kit.

Who may see, add, tick, change and clear is in `docs/visibility.md`, "Lists". It is not repeated here.

## Kinds

A list is of one kind (`home.ListKind`). A kind says which fields its rows may carry (`note`, `amount`, `label`, `day`, `person`, `price`), whether they tick, whether a second add of the same open row adds to it (`Merges`), how many open rows it holds (`Cap`) and how long a ticked row stays (`TidyAfterDays`), and any more topics its lists' writes tell beside `lists`, the list's own and the module's (`Topics`).

- The platform's own kind is `lists.made`: every list a parent makes from `POST /lists`. It allows all six fields, names the label Store, ticks, holds 200 open rows and drops a ticked row after 14 days.
- A list merges a second add of the same open row (same name and unit) exactly when its kind says `Merges` and the list uses `amount`. A made list without amount never merges.
- A list that merges has no price: two rows made one would have no one price. A module's kind that `Merges` may not offer `price` (`home.ValidListKind` refuses it), and a made list may use `amount` or `price` but not both (422).
- A module brings its own by implementing `home.Lister`. Its kind's key starts with the module's id, and its lists are gone while the module is off.

More switches on a kind:

- `Open`: a list of the kind has no rule of its own when made. Whoever may see what it is in (`lists.everything`) sees it, until a parent closes it in Visibility. Other kinds are closed as made: the maker's audience is the rule.
- `ModuleManaged`: a list of the kind is its module's to keep. It is made, put away and brought back only in a write of that module (below), and `Archive` refuses it for everyone, a parent included. The kit's view says `CanEdit` false.

- `StaysHeld`: a list of the kind stays with the thing it is held under (below), so it is never among the household's lists: not in `GET /lists` (the lists index and the list tile's picker), not on a list tile and not on Today. It is read by id and changed on the list routes as any list is. Only a `ModuleManaged` kind may say it. A contact's gift list stays held; a project's lists do not, and show everywhere a list does.

A list uses some of its kind's fields, chosen when it is made. A row with a field the list does not use is a 422.

## Price and totals

A list that uses `price` carries a price on each row: `priceCents`, whole cents from 0 to 99,999,999, left out when the row has none (0 is a real price). It is what a person typed, not Money's data. Who may set it is who may add or change the row, and who sees it is who sees the list. `PATCH` on a row takes `clearPrice: true` to empty it.

Only a list that uses price carries `totals: {openCents, doneCents}`, on its read and its summary: the open rows' prices added up, and the ticked rows' still shown (ticked within the kind's `TidyAfterDays`), a row with no price counting 0. The database adds them (`store.ListsTotals`, one query for all the lists on the answer). Today's `list` source does not carry a price.

## Making a list

A parent makes one with `POST /lists` (below). In code, a parent's request calls `kit.Lists(deps).Make(ctx, &kit.MakeList{...})`; a module that keeps a list of its own calls `MakeAtStart` from its seed or start, or `MakeAtStartTx` inside a transaction of its own beside its rows. `MakeList.Rows` are the first rows, added in the same transaction under the same rules as an add (fields, merge, cap).

A module that keeps a list beside a row of its own uses `MakeTx`, `ArchiveTx`, `BringBackTx`, `RenameTx` and `ShiftDaysTx` inside its own transaction, so both change or neither. `RenameTx` renames only a list whose name is still the one the module names; `ShiftDaysTx` moves the open rows that have a day and answers how many. Each is a parent's, checked in the kit. For a `ModuleManaged` kind they work only in a write of the kind's own module: the module is the one the platform stamps on the request (as `kit.Show` reads it), never an argument. Another module's write and the platform's own `/lists` routes (which write as `lists`) are refused. All but `MakeTx` refuse a list of any other kind. None of them publishes: the operation tells, with `kit.ListsTopic` beside the module's own topic. The list is a thing (`lists.<id>`, under `lists.everything`) with the audience its maker gives it. `isOnPlus` and `hasPage` are kept and sent; `PATCH /lists/{id}` changes them.

## Held lists

A module keeps a list under one of its own things with `MakeList.Under` (`projects.7`), of a `ModuleManaged` kind. Its chain is then the thing's (`UnderChain`: the thing, then the module's `.everything`) and it has no rule of its own.

The holding module also answers, live, whether the reader sees the thing: `home.HeldSeer`, `SeenHeld(ctx, unders)`. The kit asks it at the one place a list's sight is decided (`listSees` in `internal/kit/lists_held.go`), so every read and write of the list and its rows, `GET /lists`, list tiles and Today all go through it. It only narrows: a held list is seen when the rules on its chain say yes and the holder says yes, and a thing it names that was not asked is ignored. It fails closed: no holder, an error or a thing that is gone is not seen. The reader is the one in the context, never an argument. A module that is off answers none.

`HeldForParents(ctx, under)` says a write to a list under the thing is told to the parents alone; so does no holder or an error. Projects answer every project that is there, and false.

`RemoveTx` deletes a held list, rows and all, inside the holding module's own write transaction, when the thing it is held under is removed: only a parent's write of the kind's own module, and only a list held under a thing of that module. A household list, another module's list and a project's list are refused. It is the one place a list is deleted; no route deletes one. A contact's gift list goes this way with its contact.

A seed that lays out a past ticks a row it just made with `TickAtStartTx`, at a time it names; like `MakeAtStartTx` it refuses a request's context.

A module reads its own lists' names with `NamesOf`, one query for many ids, only after its own sight check on what holds them. It answers only ids of a `ModuleManaged` kind of the module on the read stamp, a second stamp the platform puts on every request, reads included, from the module that registered the operation (the platform's own operations carry `platform`); no write gate reads it, and a job, a start or a context a module builds carries none, so `NamesOf` answers nothing there.

## Routes

All under `/api/v1`. A list the reader may not see is 404 on every one.

| Route | What |
|---|---|
| `GET /lists` | the lists the reader may see, `{lists: [ListSummary]}` |
| `GET /lists/{id}` | one list and its rows: open ones in the order added, then ticked ones, newest first |
| `POST /lists` | a parent makes a list: 201 with its summary |
| `PATCH /lists/{id}` | a parent changes a list; only what is sent changes |
| `DELETE /lists/{id}` | a parent puts a list away (204); it leaves `GET /lists` and nothing is deleted |
| `POST /lists/{id}/items` | add a row: 201, or 200 with the row it merged into |
| `PATCH /lists/{id}/items/{itemId}` | change a row; `clearDay`, `clearPerson` and `clearPrice` empty those fields |
| `PUT /lists/{id}/items/{itemId}/done` | tick a row (204) |
| `DELETE /lists/{id}/items/{itemId}/done` | untick a row (204) |
| `DELETE /lists/{id}/items/{itemId}` | remove a row (204) |
| `DELETE /lists/{id}/done` | clear the ticked rows, `{removed}` |

`POST /lists` takes `{name (1 to 60), fields, isForEveryone, whoAdds (anyone, signedIn, parents), personId?, isOnPlus, hasPage}`. There is no kind in the body: a made list is `lists.made`, and its label is Store. Its audience is everyone when `isForEveryone`, else its person and the parents when it has one, else the parents.

A row carries `doneOn` (`YYYY-MM-DD`, the day it was ticked in the household's zone) while it is ticked, and leaves it out while it is open, on every list.

`PATCH /lists/{id}` takes the same fields, each optional, and `clearPerson: true` (422 with `personId` as well). Adding a field is always fine; taking one away is a 422 naming the field while an open row uses it ("An open row still has a day."). A changed `isForEveryone`, or a changed person on a list not for everyone, rewrites the list's who-sees rule, as making it does. Bringing a put-away list back has no route.

A `ModuleManaged` list (the grocery list, a project's) refuses `PATCH` and `DELETE` for everyone with 409.

A summary carries `canAdd` and `canEdit` (a parent, on a list that is not `ModuleManaged`); a row carries `canTick` and `canRemove`. A screen shows a control only when it says so, and never works the rule out for itself. Only when `canEdit` does a summary carry `whoAdds` and `isForEveryone`, so the edit form fills itself and a kid learns neither.

## Events

Every write is told by the kit on the topics `lists`, `lists.<id>`, for a module's kind the module's id, and `todos` when the list ticks and uses the person field (see On Today), to the readers who may see the list and nobody else. The events are `lists.item.added` (a merge too), `lists.item.changed`, `lists.item.ticked`, `lists.item.unticked`, `lists.item.removed` and `lists.cleared`, and for the list itself `lists.made`, `lists.changed` and `lists.put_away`. An event carries its type and topics and nothing more. When a change moves the list's audience, `lists.changed` goes to the old audience and the new one, and the parents get one on `visibility`. The routes say `kit.Touches("lists")` (making and changing a list also `visibility`).

`lists` (`kit.ListsTopic`) is the topic every list write tells, whoever made it: a module's operation that makes, changes or puts away a list puts it in its `Tells` beside its own topic. `lists.<id>` is told only by the kit and the platform's own `/lists` routes, and is a finer hint: a screen showing one list refetches on `lists` too and never relies on `lists.<id>` alone.

## On Today

A row given to a person on an open list that ticks is a to-do: the source `list`, its id `<list>-<row>`. `GET /todos` and a person's list carry the open ones and those ticked that day, to a reader who may see the list and only while its kind is on. `due` is late, today or later by its day, today when it has none; `note` is the row's note, else the list's name; `givenBy` is who added it when that is someone else. `PUT` and `DELETE /todos/list/{id}/done` tick and untick it by the list's own rules (a 403 for whom it does not allow), with someone signed in as every source asks (`kit.DoneBy`; the bare wall gets 409), and a parent's `personId` must be the row's person (409). A write on a list that ticks and uses the person field also tells `todos`, so Today refetches.

## The grocery list

Meals keeps one list of the kind `meals.groceries` (amount, a label named Store, note, day; merges; cap 200; ticks; a ticked row goes after 14 days). It is `Open` and `ModuleManaged`. The migration that moved `grocery_items` into `list_items` makes it, and the kind declares itself `Single`: the kit marks its lists `is_single`, and a partial unique index on `lists (kind) WHERE is_single AND archived_at IS NULL` holds one open list of any such kind. The schema names no module. Because the kind is `Open`, everyone sees the list until a parent says otherwise in who-sees (`lists.<id>`); to a reader it is hidden from, `GET /lists/{id}` and every write answer 404, and `GET /lists` leaves it out. A screen finds it in `GET /lists` by its kind and reads and writes it on `/lists/{id}` like any list; Meals has no grocery routes of its own but `POST /meals/groceries/from-recipe`, which adds through the kit. The kind's `Topics` is `today`, so each write tells `lists`, `lists.<id>`, `meals` and `today`, to the list's audience.
