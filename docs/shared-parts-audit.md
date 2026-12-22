# Shared parts audit (COL-39)

Audited on main at `5ac9887` against `docs/widgets.md`, `docs/design` and the 14 December designs, and the Money tiles on PR #40 (`feat: money module on the wall`). This was a read of the code and its tests plus the PR's tiles against [`tile-checklist.md`](tile-checklist.md). The Money tiles were not run in a browser; wall, laptop and phone checks are for QA.

Verdicts: **Reusable** as it is, **Fix** needed, **Missing**.

## The tile and board system

| Part | Verdict | Notes |
|---|---|---|
| `defineWidget`, `defineModule`, registry, `catalogue.ts` | Reusable | One declaration; a stale `docs/catalogue.json` fails a test. Matches `widgets.md`. |
| `fieldSettings` (text, textarea, number, select, switch, follow, people) | Reusable | Parser falls back per field. No field for a date or a choice list that is fetched. |
| `WidgetTile` states: loading, error with retry, empty | Reusable | Same on every tile through `query`. |
| `WidgetTile` actions, `isForParents` PIN | Reusable | Tested on the wall and off it. |
| `Notice kind="not-connected"` | Changed 22 December | A tile no longer draws it: a widget of a connection that is off is hidden (`needs`, `docs/modules.md` section 7). The notice is now the page-level one when every tile is hidden. Original finding: the notice exists, but `WidgetTile` has no way to ask for it. House and Movies draw it by hand inside a bare `Tile` (`HouseTiles.tsx`, `MoviesTiles.tsx`), as a separate sample-content tile. Every module with an outside key will copy that. |
| Locked and not-shown states | Fixed (COL-158, PR #84) | The API client knows a 423 (`lib/api.ts`), and `useAskParent` handles the PIN for actions. Nothing in `WidgetTile` draws a tile that is locked, so a locked read falls into the generic error state. |
| `isParentsOnly` | Fix | Only decides what the gallery offers (`ArrangeButton.tsx`). It does not hide or lock a placed tile. The server is the real gate, which is right, but the tile has no shared way to show "needs a parent". |
| `useFollowed` | Fix | Returns a value or `undefined`. A tile cannot tell loading from failed from "nothing linked", so it cannot draw the shared states for a linked tile. |
| `Preview` / `preview` for the gallery | Reusable | Works, but nothing makes a module use it. Checklist section 6 does. |
| `TileGrid`, sizes, grid squares | Reusable | Tiles are scaled, not rearranged. Phone stacks. |
| Phone | Missing as a check | No phone design beyond an early sketch, no e2e at phone size (`web/e2e` has the wall only). |
| `BoardPage`, `Screen`, `Page`, arrange, lock, `ParentGate` | Reusable | |
| Admin: `CrudAdmin`, `useServerRows` | Reusable | Money's Admin page needs checking in its own review. |

## The component library (`shared/ds`)

| Part | Verdict | Notes |
|---|---|---|
| Bases: `Button`, `Badge`, `Callout`, `Text`, `Title`, `Panel`, `Icon`, `IconButton`, `Dialog`, `SidePanel`, `DataTable`, `Form` | Reusable | Kind and tone carry the meaning. Lint blocks raw colours and lengths. |
| `PaceBar`, `Segments`, `MarkRow`, `GoalStatus`, `Countdown` | Reusable | Money uses `PaceBar` and the year marks as they are. |
| `Notice` | Fix | See above: needs a `WidgetTile` entry point. |
| Rows for a list tile ("name, detail, right-hand value, And N more") | Missing | Pots, Coming up and Approvals each build the same `Group`/`Stack` row with `role="list"` by hand, and each keeps its own "rows by tile height" table (`POTS_SHOWN`, `ROWS_SHOWN`). Belongs in `ds` once. |
| Count with its noun ("1 transaction", "3 transactions") | Missing | Written by hand in Money (`counted`). Other modules will need it. |
| Calendar, meals, rewards, people parts | Reusable | Not used by Money; not audited further. |
| Money amounts | n/a | Designs forbid them on the wall. No part draws one, correctly. |

## The design library (`docs/design`)

- The boards are the 14 December drafts. **Money, Calendar, Meals, House, Movies, the adult personal page, the PIN pad, the idle collage and the phone are not drawn** (`docs/design/README.md`). The Money screen has no approved design to check against. Tracy has to draw it, and the design-gate skill says it goes to the owner before it is called done.
- The README says nothing is built yet, which is stale: `/design` and `/design/widgets` are live. Small wording fix, not done here.
- Tile states (not connected, locked, error) are not drawn in any board. Checklist section 4 and 5 describe them in words only; Tracy should add one state sheet.

## Money tiles on PR #40 against the checklist

Ten widgets: `budget`, `left`, `pots`, `category`, `coming`, `review`, `year`, `approvals`, `decided`, `checkin`. Checked by reading the PR branch and its `MoneyTiles.test.tsx`.

| Check | Result |
|---|---|
| 1. Declared once, no sample data, no amounts | Pass. Real hooks over `/money/*`; no other module imported. |
| 2. Sizes | Partly. `pots` and `coming` use a rows-to-count table and "And N more". `left`, `category` and `review` ignore `size`, so a `3x1` or `1x1` is the same layout squeezed. Not drawn at each size in any test. |
| 3. Settings | Mostly pass. `year` and `left` use `follow`. `category` has a hand `parse` and no panel, which is fine because it is chosen by `useChoices`. `year` with a link that vanishes shows "Nothing picked yet", which is the wrong words for "gone". |
| 4. Loading, error, empty | Pass for `budget`, `left`, `pots`, `category`, `coming`, `review`. Fail for `year`: built from `useFollowed`, so it has no loading or error. `review` has no `isEmpty`; it says "All caught up" in the body instead, which is acceptable. |
| 4. Not connected | **Replaced 22 December: the tiles are hidden while the connection is off (`needs`), so this row no longer applies.** Original finding: fail on every tile. All read YNAB through the money service, but if no budget key is in, the tiles show the generic error or an empty budget. Plan rule: ships as "not connected yet". |
| 4. Not shown to this reader | Pass for `category` and `left` ("Not shown here", "Nothing to show"). `pots` and `coming` say "No pots / Nothing scheduled", which hides the difference between none and not allowed. |
| 5. Locked behind PIN | Partly. `approvals`, `decided`, `checkin` are `isParentsOnly` and the page is `isParentsBoard`. No test of a kid or a locked wall seeing these tiles. `budget`, `left` and the rest are not parents-only; the server filters by `kit.Sees`. |
| 6. Gallery | **Fail on all ten.** None gives `Preview`, and all fetch. The gallery will fetch the real budget and draw the family's own categories. |
| 7. Wall and phone | Not checked. No Money design to compare with; no phone e2e. |
| 8. Accessible | Mostly pass: `PaceBar` labels and `role="list"`. Over is a badge word as well as coral. |
| 9. Tests | Partly. States tested for the budget tiles (166 lines). `year`, `approvals`, `decided`, `checkin` and sizes are not covered by the new test file. No end-to-end test at wall or phone size. |

## Gaps, each a task for Gary to hand out

1. **`WidgetTile` not-connected state. Dropped 22 December: a widget of a connection that is off is hidden, not drawn with a notice.** A prop (for example `notConnected: { title, detail, action }`) or a rule that a query error code of "not connected" draws the shared notice. Move House and Movies onto it. Blocks Money checklist section 4.
2. **`WidgetTile` locked and not-shown state (fixed by PR #84).** One shared way for a 423 or 403 read to draw "needs a parent" or "not shown here" instead of the error. Blocks section 5.
3. **`useFollowed` returns a state.** Loading, failed, nothing linked, gone, value. `year` then draws through the shared states.
4. **A list-row part in `ds` with a rows-by-size helper.** Replaces the hand-built lists in Pots, Coming up, Approvals and the other modules' lists. Also the "count and noun" helper.
5. **Gallery `Preview` for the ten Money widgets** (module fix, Money engineer). A lint or catalogue test that fails a widget with a `query` and no `Preview` or `preview` would stop it coming back.
6. **Sizes the Money tiles ignore** (`left`, `category`, `review`): draw them at each listed size, or drop the sizes they do not suit.
7. **Phone e2e.** The e2e harness covers the wall only; add a phone viewport and a screenshot step so checklist section 7 can be checked by a test.
8. **Designs (Tracy).** Money screen, a tile-states sheet (loading, error, empty, not connected, locked), and a phone design. These go through the design-gate skill.
9. **`year` empty words** when the linked category has gone (Money, small).

## Open questions

- Answered 22 December: a tile whose connection is off is not offered in the gallery (hidden from the wall and the gallery).
- Is "not shown here" for a hidden category the final wording? It matches the visibility rule but is a design wording call for Tracy.
