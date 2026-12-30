# Lists

The platform list is one kind of list any module can use: a list of rows a family adds to, ticks off and clears. The server keeps it (`internal/kit/lists.go`, tables `lists` and `list_items`); the routes are in `internal/httpapi/routes_lists.go` and only call the kit.

Who may see, add, tick, change and clear is in `docs/visibility.md`, "Lists". It is not repeated here.

## Kinds

A list is of one kind (`home.ListKind`). A kind says which fields its rows may carry (`note`, `amount`, `label`, `day`, `person`), whether they tick, whether a second add of the same open row adds to it (`Merges`), how many open rows it holds (`Cap`) and how long a ticked row stays (`TidyAfterDays`).

- The platform's kinds are `lists.plain` (note, day, person) and `lists.shopping` (amount, label, note; merges by name and unit).
- A module brings its own by implementing `home.Lister`. Its kind's key starts with the module's id, and its lists are gone while the module is off.

A list uses some of its kind's fields, chosen when it is made. A row with a field the list does not use is a 422.

## Making a list

There is no route yet. A parent's code calls `kit.Lists(deps).Make(ctx, &kit.MakeList{...})`; a module that keeps a list of its own calls `MakeAtStart` from its seed or start. The list is a thing (`lists.<id>`, under `lists.everything`) with the audience its maker gives it. `isOnPlus` and `hasPage` are kept and sent, and nothing changes them yet.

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
