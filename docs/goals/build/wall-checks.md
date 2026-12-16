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

Written before the phase is built, from [../architecture/08-shared-platform.md](../architecture/08-shared-platform.md) section 5 and the phase's risks. P1.5 and P1.10 append what their own checks leave for the wall; P1.16 completes the section. Try each row on a six by three grid and on an eight by four grid (the grid's size is set while arranging).

| # | What to do | What to look for | Assumed until tried | Seen on the wall |
|---|---|---|---|---|
| 1.1 | Stand across the room from the playground board on six by three, then on eight by four | Which grid a board should start on: can every tile's title be read? | Six by three | Not yet tried |
| 1.2 | From the same place, read a `1x1` tile | Its title and its status are both readable | Yes | Not yet tried |
| 1.3 | Arrange. Move a tile with a finger; resize one | It follows the finger; nothing else jumps; the board scrolls when a tile is held near an edge | Yes | Not yet tried |
| 1.4 | Not arranging: drag a finger up and down inside the `2x3` list of forty rows, to its end and past it. Do it again on a board tall enough to scroll | The list moves and the board behind it does not, at the list's end as well; a fade shows while there is more below | Yes | Not yet tried |
| 1.5 | Arrange. Pick the list tile up by its grip | The tile moves; the list inside it does not scroll | Yes | Not yet tried |
| 1.6 | As Alex, not arranging, look at the end of the board | The dashed "Add a widget" square is noticed and can be reached and pressed; on a full grid there is none and no gap | Yes | Not yet tried |
| 1.7 | As nobody, then as Finn on the playground board, then as Finn on his own page | No square for nobody; none for Finn on the playground (it is the family's board); a square and Arrange on Finn's own page | Yes | Not yet tried |
| 1.8 | Tap the eye. Tap it again. Press and hold it. Tap normally a few times, slowly | A tap hides and shows every figure; a hold keeps them hidden; a slow ordinary tap never holds. Is the hold discoverable at all? | A 600 ms press; yes | Not yet tried |
| 1.9 | Open "The camping trip" from its tile (a board in a sheet). Arrange in it, open the gallery, open a tile's settings, drag a tile | The gallery and the settings open above the sheet and take the finger; closing them leaves the sheet open; the grid fills the sheet, not the screen behind it; a dragged tile stays under the finger after the sheet has scrolled | Yes; untested on main | Not yet tried |
| 1.10 | As nobody: tap Finn's face, then Done. Tap Alex's face and type Alex's PIN. Then tap Finn's face | Finn is here at one tap and the dock says so; Alex's pad is titled with Alex's name; "Alex for Finn" reads clearly; Pages, My page and Done are found without being told | Yes | Not yet tried |
| 1.11 | As Finn by face, leave the wall alone for the idle time set in Admin, Screens | Finn is no longer here; nothing else on the screen changed | Yes | Not yet tried |
| 1.12 | With Finn here by face, tap the key at the top and type Alex's PIN; tap the key again | The screen is Alex's, then nobody's. Is it clear that Finn is no longer here? | Yes | Not yet tried |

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
