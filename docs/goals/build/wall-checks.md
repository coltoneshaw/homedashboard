# Things to try at the wall

Status: a list. Nothing on it has been tried.

Some things only a person standing at the real wall can judge: whether a tile can be read from across the room, whether a list moves well under a finger, whether a square is noticed. No test shows them, and no agent stands in for them with a browser, a resized window or an emulated screen.

**This list never blocks a phase** (round 12, [../architecture/10-decisions.md](../architecture/10-decisions.md) R12.3). A phase is done when its exit check passes in code. The owner tries a section here whenever they choose; until a row has been tried, its assumption stands and the build goes on. What the owner finds becomes a follow-up step on whichever phase is open then, or a line in [phase-09-later.md](phase-09-later.md).

## How this file is kept

- A step that has something only the wall can judge **appends a row** to its phase's section: what to do, and what to look for. Then it goes on. Rows are appended, never rewritten by another step; a merge keeps both sides.
- The exit step of a phase with a screen completes that phase's section and says how to bring the phase up for the wall.
- **Seen on the wall** is the owner's column, in the owner's words. An agent writes there only what the owner told it, and never from anything it saw in a browser.
- Examples use the made-up family: Alex and Jo (parents, with PINs), Finn and Wren (kids). The wall is tried against a freshly seeded database of the phase's own checkout, never the main checkout's.

## Bringing a phase up for the wall

From a checkout of the phase branch, with its own database and ports (`README.md`, "Working side by side"):

```bash
make tools ui-install
export DEV_DB=homedashboard_goals LISTEN_ADDR=127.0.0.1:8093 VITE_PORT=5183
make db-up db-create migrate seed
make dev
```

Never `make db-down` or `make db-reset`, and never point the wall at the main checkout's database. How the wall device reaches the checkout (its address, enrolling the screen) is the owner's to do; the exit step writes down anything particular to its phase.

The readers to try, where a row says "as each reader": nobody (the wall as it starts), Finn by tapping his face, Alex by PIN (the key at the top, or Alex's face), and Alex acting for Finn (Alex here, then Finn's face).

## Phase 1: the shared parts, on `/design/widgets`

Begun before the phase was built, from [../architecture/08-shared-platform.md](../architecture/08-shared-platform.md) section 5 and the phase's risks, and completed by P1.16 from what each step's builder said only the wall can judge. Try each row on a six by three grid and on an eight by four grid (the grid's size is set while arranging), and where a row says so, as each reader.

### Bringing phase 1 up

From a checkout of `goals/phase-01`, with the commands under "Bringing a phase up for the wall" above (its own `DEV_DB`, never the main checkout's database). Then open `/design/widgets` on the wall. Nothing for phase 1 is in the seed: the playground draws itself.

- The playground is the board for one made-up thing, "The camping trip", under the key `design.thing.1`. It starts with the thing's own tile (kept), a note, a countdown, a number ("Books"), a progress ring, a list of forty jobs under five headings, a tile of counts and figures, "Water the plants" and "Trip money" (needs Money). On six by three that is seventeen cells, so the "Add a widget" square takes the last.
- It starts from the board `design.thing.template`. Nothing is stored there at first; "Use this layout for every trip" while arranging stores it.
- "Open The camping trip full screen" on the thing's tile opens the same board in a sheet.
- To start again, "Back to the starting layout" while arranging, or delete the two boards' rows from that checkout's own database.
- The readers: nobody (the wall as it starts); Finn by tapping his face; Alex by the key at the top or Alex's face and PIN; Alex for Finn (Alex here, then Finn's face). The seed's family has other names; use whichever parent and kid it has.

| # | What to do | What to look for | Assumed until tried | Step | Seen on the wall |
|---|---|---|---|---|---|
| 1.1 | Stand across the room from the playground board on six by three, then on eight by four | Which grid a board should start on: can every tile's title be read? | Six by three | P1.16 | Not yet tried |
| 1.2 | From the same place, read a `1x1` tile | Its title and its status are both readable | Yes | P1.16 | Not yet tried |
| 1.3 | Arrange. Move a tile with a finger; resize one | It follows the finger; nothing else jumps; the board scrolls when a tile is held near an edge. The whole tile is the handle: is that found without being told? | Yes | P1.16 | Not yet tried |
| 1.4 | Not arranging: drag a finger up and down inside the `2x3` list of forty rows, to its end and past it. Do it again on a board tall enough to scroll | The list moves and the board behind it does not, at the list's end as well; a fade shows while there is more below | Yes | P1.8 | Not yet tried |
| 1.5 | Arrange. Pick the list tile up | The tile moves; the list inside it does not scroll | Yes | P1.8 | Not yet tried |
| 1.6 | As Alex, not arranging, look at the end of the board | The dashed "Add a widget" square is noticed and can be reached and pressed; on a full grid there is none and no gap | Yes | P1.4 | Not yet tried |
| 1.7 | As nobody, then as Finn on the playground board, then as Finn on his own page | No square for nobody; none for Finn on the playground (it is the family's board); a square and Arrange on Finn's own page | Yes | P1.4 | Not yet tried |
| 1.8 | Tap the eye. Tap it again. Press and hold it. Tap normally a few times, slowly | A tap hides and shows every figure; a hold keeps them hidden; a slow ordinary tap never holds. Is the hold discoverable at all? | A 600 ms press; yes | P1.10 | Not yet tried |
| 1.9 | Open "The camping trip" from its tile (a board in a sheet). Arrange in it, open the gallery, open a tile's settings, drag a tile | The gallery and the settings open above the sheet and take the finger; closing them leaves the sheet open; the grid fills the sheet, not the screen behind it; a dragged tile stays under the finger after the sheet has scrolled | Yes; untested on main | P1.5 | Not yet tried |
| 1.10 | As nobody: tap Finn's face, then Done. Tap Alex's face and type Alex's PIN. Then tap Finn's face | Finn is here at one tap and the dock says so; Alex's pad is titled with Alex's name; "Alex for Finn" reads clearly; Pages, My page and Done are found without being told | Yes | P1.14 | Not yet tried |
| 1.11 | As Finn by face, leave the wall alone for the idle time set in Admin, Screens | Finn is no longer here; nothing else on the screen changed | Yes | P1.15 | Not yet tried |
| 1.12 | With Finn here by face, tap the key at the top and type Alex's PIN; tap the key again | The screen is Alex's, then nobody's. Is it clear that Finn is no longer here? | Yes | P1.14 | Not yet tried |
| 1.13 | Not arranging, with the list at its top, drag a finger down inside it (as if to scroll further up); then flick hard at the bottom | The board stays still at either end of the list; nothing bounces or pulls the page | Yes | P1.8 | Not yet tried |
| 1.14 | Look at the bottom edge of the list while there is more below, then scroll to its end | The fade reads as "there is more", and is gone at the end; it is not mistaken for a drawing fault or a dimmed row | Yes | P1.8 | Not yet tried |
| 1.15 | Tap the eye and look at "Packing", "Books" and the countdown from across the room | Each hidden figure's mark reads as "a number is hidden here", not as a broken tile; the sentence around it still reads; a drawing (the ring) keeps its shape | Yes | P1.10 | Not yet tried |
| 1.16 | Press and hold the eye on the wall's own touch screen | The hold takes; the browser's long-press menu, text selection or callout does not appear and does not block it | Not blocked | P1.10 | Not yet tried |
| 1.17 | Look at the "Things packed" strip on "Packing" from across the room: 14 packed, 1 missing, 9 to pack | The plain segment (to pack) stands apart from the empty track behind it; the one missing, a share of 1 in 24, is still visible; the words beside the strip can be read at a distance | Yes | P1.9 | Not yet tried |
| 1.18 | As Alex, arrange and look at "The camping trip" tile beside the others | It has no remove button and nothing else marks it as kept. Is that enough, or does a missing button look like a fault? | Enough | P1.2 | Not yet tried |
| 1.19 | In Admin, switch Money off, look at the playground, then switch it on again | "Trip money" vanishes and comes back in its place; nothing on the board says why. Is that acceptable to a parent who did not just switch Money? | Acceptable | P1.7 | Not yet tried |
| 1.20 | As Alex, arrange and find "Use this layout for every trip" and "Back to the starting layout"; press each and read the question | The two icons are told apart and understood without the label; the confirm wording ("Use this layout for every trip?", "Back to the starting layout?" and "Start again") says what will happen | Yes | P1.3 | Not yet tried |
| 1.21 | As Alex, set the grid to "No grid" (rows that share the screen), then six by three, eight by four, and open the playground on a phone; then add tiles until they overflow the grid | The dashed "Add a widget" square sits in the free cell and is the size of a cell in each; with no grid it does not stretch oddly; on a phone it is one cell of the column; when tiles overflow the grid it is gone and leaves no gap | Yes | P1.4 | Not yet tried |
| 1.22 | Open "The camping trip" sheet. Look at its board, scroll the sheet and drag a tile, open the gallery and a tile's settings over it, then close the sheet | The board fills the sheet; a tile dragged after scrolling stays under the finger; dialogs sit over the sheet and take the finger; while the sheet fades out it is empty (its board goes the moment it closes). Is the empty fade noticed? | Yes; the fade is not noticed | P1.5 | Not yet tried |
| 1.23 | As each reader, look at the dock: the faces, Pages, My page and Done. Tap Pages and pick a page with a finger. As Alex, tap Finn's face | The faces look like buttons and not links; the dashed mark on Finn's face while Alex acts for him is noticed; the dock still fits on one screen or wraps tidily with the three more buttons; the Pages list is easy to hit by finger; "Alex for Finn" is read from across the room | Yes | P1.14 | Not yet tried |
| 1.24 | As Finn by face, talk in front of the wall without touching it for 90 seconds; later, once a page sets `stay="long"` (none in phase 1 does), read it with the family for several minutes | 90 seconds is not too short in a real conversation; on a long-stay page nobody is signed out mid-read (and see open question 35 in [../architecture/10-decisions.md](../architecture/10-decisions.md): the server may still end the session after 5 minutes) | 90 seconds; long stay holds | P1.15 | Not yet tried |

## Phase 4: Goals widgets and boards, read-only

Written before the phase is built. The exit step (P4.9) completes this section from seeded data.

| # | What to do | What to look for | Assumed until tried | Seen on the wall |
|---|---|---|---|---|
| 4.1 | Open `/goals` and stand across the room, as each reader | Every tile's title and status can be read; the board fits six by three with no scrollbar | Yes | Not yet tried |
| 4.2 | Find a `1x1` goal tile | Its four signals are all legible | Yes | Not yet tried |
| 4.3 | Open a goal with eight seeded weeks and look at its record | Hit, missed, caught up, skipped and left out can be told apart at a distance, and not by colour alone | Yes | Not yet tried |
| 4.4 | Open "2027", then a container inside it; drag the list | The list of everything scrolls inside its tile; the board does not move | Yes | Not yet tried |
| 4.5 | Open a goal of each shape from a tile | The sheet's board fits; the kept tile and the history line read | Yes | Not yet tried |
| 4.6 | Look at Today on a wall nobody has arranged | The two goal tiles fit one screen with the rest | Yes | Not yet tried |
| 4.7 | As Alex, on `/goals` | The "Add a widget" square is noticed, and not mistaken for a tile | Yes | Not yet tried |
| 4.8 | Tap the eye | Figures become marks; drawings keep their shape | Yes | Not yet tried |

## Phase 5: logging, create and edit

Written before the phase is built. The exit step (P5.10) completes this section.

| # | What to do | What to look for | Assumed until tried | Seen on the wall |
|---|---|---|---|---|
| 5.1 | On an empty wall, as Alex, add the first container with a goal for each kid | No preset names; both goals appear on the board at once | Yes | Not yet tried |
| 5.2 | With nobody here, tap Finn's goal tile | "Who is it?" appears; after tapping Finn the tick lands under his face | Yes | Not yet tried |
| 5.3 | With Finn here, try Wren's row | It says whose it is and does not log | Yes | Not yet tried |
| 5.4 | Log on the household goal as a kid | The entry shows no person | Yes | Not yet tried |
| 5.5 | As Alex, edit an entry, then undo a log from the tile | The entry reads as edited; the history shows both values and both names | Yes | Not yet tried |
| 5.6 | Change a goal's target "from" a day, with a reason | Earlier weeks keep their marks | Yes | Not yet tried |
| 5.7 | On a goal with a missed week, "Skip this week" for that week, then "Undo" | The mark reads "Skipped" and is told apart from a miss from across the room; the streak runs through it; undo brings the miss back | Yes | Not yet tried |
| 5.8 | On Finn's Goals page, "Time away" for a week; then for everyone | Every goal of Finn's skips that week and Wren's do not; a goal they share skips only when both are away; the household's skips only for everyone | Yes | Not yet tried |
| 5.9 | As a kid, look for "Skip this week" and "Time away" | Neither is offered | Yes | Not yet tried |
| 5.10 | Admin, Goals: the "Time away" list and a goal's skips | Each stretch shows who set it; "Undo" works from there | Yes | Not yet tried |

## Phase 6: looking back, putting away, the reset

Written before the phase is built. The exit step (P6.9) completes this section.

| # | What to do | What to look for | Assumed until tried | Seen on the wall |
|---|---|---|---|---|
| 6.1 | Open `/goals/back` for the whole year | The look-back reads and scrolls well in its list | Yes | Not yet tried |
| 6.2 | The same, over three years | How long it takes to appear on the wall device | Yes | Not yet tried |
| 6.3 | As Alex, "Put away" on a container | The rows, the choices and the container picker can be worked by finger | Yes | Not yet tried |
| 6.4 | Open a put-away container's page | It reads as put away from across the room; no Arrange and no square | Yes | Not yet tried |
| 6.5 | Open `/goals/put-away` | Groups and days read; "Bring back" is easy to hit | Yes | Not yet tried |
| 6.6 | Run the reset page with the family around the wall | It is readable, and stays up while nobody touches it | Yes | Not yet tried |

Phase 7 has nothing only the wall can judge.

## Phase 8: Money's goals

Written before the phase is built. The exit step (P8.5) completes this section. These rows are tried with the owner's own connected budget, by the owner only; nothing seen there is written down as an amount or a name.

| # | What to do | What to look for | Assumed until tried | Seen on the wall |
|---|---|---|---|---|
| 8.1 | Open the new-goal form | It lists Money's two kinds and four templates | Yes | Not yet tried |
| 8.2 | Start a goal linked to the budget | "Who sees it" starts on "Parents only" | Yes | Not yet tried |
| 8.3 | Make a goal from "Save for something" | It opens on its template board, with "Open in YNAB" | Yes | Not yet tried |
| 8.4 | Show one such goal to everyone, then look as nobody | The wall shows that goal and none of the budget; the budget tile is empty for the wall | Yes | Not yet tried |
| 8.5 | Look at the budget tile at `2x2` beside a monthly-limit goal | Readable, and the two do not mislead when read together | Yes | Not yet tried |
