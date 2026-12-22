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

Decided on COL-154: still offered. The preview is the not-connected notice, the card carries a "Not connected" badge, and "Add to this board" works so a parent can arrange the board before the key arrives.

## Locked and the wall

A wall with nobody signed in does not draw parents-only tiles at all (`docs/visibility.md`). The locked tile only appears when a tile is already on screen and the PIN runs out.
