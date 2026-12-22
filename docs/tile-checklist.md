# The tile checklist

Every tile in every module passes this before its module is done. It is the "shared tile checklist" in the plan's definition of done. It came out of the Money tiles (PR #40) and the audit in [`shared-parts-audit.md`](shared-parts-audit.md). How to build a tile is in [`widgets.md`](widgets.md); this says how to know it is finished.

`web/src/app/tileChecklist.test.tsx` runs the checkable parts on every tile in `make check` (ids, sizes listed once, settings that never throw, the gallery preview, the empty state, and each size drawn while loading, with the server down and with the screen locked). It draws every tile at every size it lists, but it cannot tell whether two sizes are different designs: that needs the size sheet and a picture, and is the reviewer's tick in section 2. Passing it is necessary, not enough: the reviewer still ticks the rest.

A reviewer ticks each line against the tile, not against the module. A line that does not apply is marked "n/a" with the reason in the PR, never left out.

## 1. Declared once

- [ ] One `defineWidget`, listed in the module's `widgets`, with `make catalogue` run and `docs/catalogue.json` committed.
- [ ] The id starts with the module's id. No import from another module.
- [ ] The tile is one `WidgetTile`. It names no colour, theme or pixel size; it uses `owner` and `emphasis`.
- [ ] Data comes from a hook over a server endpoint. No `sampleStore`, no made-up content in the browser.
- [ ] No money amounts or payees on a wall tile for anyone but a parent (design rule). Shares, bars, counts and words are what the family view draws; an amount is drawn only when the server sent it, which is only to a parent behind the PIN, and goes when the PIN does. A payee is never shown.

## 2. Sizes

- [ ] `sizes` lists only the shapes drawn on the module's approved size sheet (Tracy draws one per module). The first is the one it starts in. A shape with no drawing is not listed.
- [ ] Each size it lists is its own designed view: it shows something different, chosen on purpose, not the same view with detail left out. The clock is the model: small shows the time; 2 wide adds the next calendar event; 2 by 2 adds the agenda. The tile reads `size` to pick the view, and the PR says what each size shows.
- [ ] A list tile keeps its rows from `rowsForSize` and says "And N more" instead of overflowing, at each size the sheet draws.
- [ ] Drawn at every size it lists, none clips, overlaps or scrolls inside the tile.
- [ ] It also holds up when `TileGrid` scales it for a grid cell (4 to 8 across).

### The owner's four standing widget rules (22 December)

Source: the design-gate skill. Parts and values: `phoneTypePx`, `barMaxPx`, `todayMarkMaxPx` in `web/src/shared/ds/theme/tokens.ts`; `Segments`, `PaceBar`, `CategoryBars`, `ListRow` and `RowList` in `@/shared/ds`.

- [ ] **1. Phone type is small and stays in its box.** At 390 px: page title 24, widget title or row name 16, big number 22, body 14, label 11 (`phoneTypePx`, drawn by the shared text parts, never a size of your own). Long text ends in an ellipsis, nothing overlaps, the bottom bar is one row, and a tile is no taller than it needs to be. *Machine:* no text overflow at 390 px, in `web/e2e/phoneFit.spec.ts` (jsdom cannot measure); a screen a tile appears on is added to its `pages` list. *Human:* the type sizes, overlap and tile height, on the phone screenshot.
- [ ] **2. Progress bars are thin.** Bar, track and segment 6 px at most (`barMaxPx`), today mark 12 px at most (`todayMarkMaxPx`), on wall and phone. Any other solid dark band is one line of text plus small padding. Use `Segments`, `PaceBar` and `CategoryBars`, which already hold the caps. *Machine:* `tileChecklist.test.tsx`, "progress weight", reads the bar stylesheets. A new bar part is added to that list. *Human:* any other dark band.
- [ ] **3. Widgets are curated and full.** Each size is a chosen view that fills its space with useful facts. A large empty area is a fault: add the next fact or drop that size. A legend or explanation goes behind an info button or on the opened screen. *Human only*: the reviewer ticks it against the size sheet and the screenshots.
- [ ] **4. Widgets are small.** Most are 1x1, 2x1 or 2x2. A default size (the first in `sizes`) above half the wall (more than 9 of the 6 by 3 cells) needs a reason on its size sheet. *Machine:* `tileChecklist.test.tsx` fails any widget whose first size is above half the wall. A known exception is listed in `largeDefaultSizeTasks` there with its task id; it is never allowed by loosening the check. *Human:* that a page is many small widgets, and the reason on the sheet.

## 3. Settings

- [ ] Settings are `fieldSettings` fields, or a hand-written `parse` plus `Settings` panel when a field cannot say it.
- [ ] `parse` never throws; a stored value that is stale or wrong falls back to the default.
- [ ] A tile with nothing to set uses `noSettings`.
- [ ] A tile that is "one for each thing" uses `useChoices`; a note-like tile uses `isRepeatable`.
- [ ] The tile redraws as the answers change in the settings panel, and leaving without Save keeps nothing.
- [ ] A linked tile (`follow`) works when the link is empty, gone, or to something the reader is not sent.

## 4. The five states

Drawn through `WidgetTile`'s `query` so every tile looks the same. Each has a test.

- [ ] **Loading**: the shared "Loading" notice.
- [ ] **Error**: the shared "This did not load" notice with Try again, and the server's message.
- [ ] **Empty**: `isEmpty`, `emptyTitle` and `emptyDetail` say what is empty and what to do about it. "Nothing" is not an answer. A tile that fetches declares `emptyState` on its `defineWidget`: what the server answers for each route it asks when there is nothing (`emptyState: { 'GET /money/budget': () => ({ ..., categories: [] }) }`, typed from the server). The checklist test draws the tile against it and fails if the tile is blank, crashes, shows "This did not load" or asks for a route it did not declare. The routes every screen asks (session, modules, people) are answered by the test itself.
- [ ] **Connection off** (replaces "Not connected", 22 December): a tile that needs an outside system declares it with `needs: ['<integration key>']` on its widget (several keys: it shows when any one is on). While the connection is off or not set up the widget is left out of the gallery and skipped on the wall, with its place kept, and it returns in the same place when the connection turns on, with no code change. The tile never draws a "not connected" notice of its own. A connection that is on but failing keeps the tile, which shows the error state. Test: off (hidden in the gallery and on the wall), turned on (back in place), failing (shown with the error).
- [ ] **Not shown to this reader**: the server sends a reader only what they may see (`docs/visibility.md`). The tile says "Not shown here" and never hints at what is hidden. `WidgetTile` draws this itself when its query returns a 403, so a module gets it for free and does not build it by hand.

## 5. Locked behind PIN

- [ ] A tile only parents should see sets `isParentsOnly` and sits on a board with `isParentsBoard`.
- [ ] The endpoint behind it enforces the same (`auth.CapParent` or `kit.Sees`). The browser flag is only for the gallery; the server is what refuses.
- [ ] An action only parents may do is `isForParents: true` and asks for the PIN on the wall.
- [ ] With the screen locked (a 423 from the server) or a kid signed in, the tile shows nothing private and nothing broken. It does not show the generic error. `WidgetTile` draws "Locked" itself when its query returns a 423 (with an Unlock button where a parent can be asked), so a module does not build it by hand.
- [ ] Tested as a parent, as a kid, and on a locked wall.

## 6. The gallery

- [ ] A tile whose content is fetched gives `Preview` with made-up content, so the gallery never waits and never shows the family's own things.
- [ ] A tile a parent fills in starts empty and gives `preview` settings.
- [ ] The name in the gallery says what the tile is for, in a few words a parent would use.

## 7. Wall and phone

- [ ] Checked at wall (2560 x 1440), laptop (1440 x 900) and phone size against the approved design, with the three screenshots in the PR.
- [ ] On a phone tiles stack and draw as they are: text wraps, touch targets are at least the design system's size, nothing needs hover.
- [ ] Readable from across the room on the wall: figures and the one thing that matters are large; coral only for "needs attention".
- [ ] Both colour schemes and at least one theme preset look right.

## 8. Accessible

- [ ] Bars, lists and marks have an accessible label that says the same as the picture (`PaceBar label`, `role="list"`).
- [ ] State is never colour alone: "Over" is a word as well as coral.
- [ ] Every control has a name that says what it does and to which tile.

## 9. Tests

- [ ] A test per state in section 4, plus the sizes in section 2, through `renderUi` and `stubApi`.
- [ ] A test through `renderModule` that adds the tile to a board, sets it and sees what a person sees.
- [ ] The server endpoint has an HTTP test for who sees what.
- [ ] The module's end-to-end test opens the board in a real browser at wall and phone size.
- [ ] `make check` passes.

## What is not yet possible to pass

Some lines cannot be met with today's shared parts. The gaps are listed in [`shared-parts-audit.md`](shared-parts-audit.md), each as its own task. Until a gap is fixed, the module does the line by hand and says so in the PR, so the fix can remove it later.
