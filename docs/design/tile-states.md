# Tile states and phone

Boards for COL-164. Sample data only. Drawn with the shared parts; the routes are `/design/mockups/tile-states` and `/design/mockups/phone` in the design module.

- `screenshots/tiles/tile-states.png`: each state in a small (one cell) and a large (two by two) tile, plus the gallery preview for a tile that is not connected.
- `screenshots/tiles/tile-phone.png`: how the board stacks tiles on a phone (390 wide), with three modules' tiles. `tile-phone-fold.png` is the first screen of it.

## What the build changes (Wendy, COL-157 and COL-158)

| State | Today | Change |
|---|---|---|
| Loading | Notice `loading` | None |
| Error | Notice `error`, Try again | On a small tile, one short line of message |
| Empty | Notice `empty` | None; each tile writes its own title and one sentence |
| Not connected | Notice `not-connected`, not used by the tile yet | Say what to connect and where; button "Open Connections" for a parent only |
| Locked behind the PIN | No kind; a 423 falls to the error | New Notice kind `locked`: "For parents", button "Enter PIN" |
| Not shown here | Written by hand in Money | New Notice kind `hidden`: the title only, no sentence, no button |

## Final wording for a hidden category

"Not shown here" is final. It matches the visibility rule, is not confused with Empty ("Nothing to show") and gives no hint of what is hidden. Nothing changes from what is being built.

## Not connected in the gallery

Replaced on 22 December (COL-222, COL-239). COL-154 decided that a not-connected tile is still offered with a badge; the owner's direction of 22 December supersedes it. A widget whose connection is off or never set up is "Hidden from dashboard": it is not in the gallery and not on the wall, and there is no not-connected badge or preview. Its place is kept and it returns when the connection turns on. A page with nothing left shows one page-level notice. A connection that is on but failing keeps its tile, which shows the error state. The not-connected tile row above is kept only as the look of the page-level notice.

## Locked and the wall

A wall with nobody signed in does not draw parents-only tiles at all (`docs/visibility.md`). The locked tile only appears when a tile is already on screen and the PIN runs out.
