# Design drafts

Designs for the wall and phone screens, drawn before the feature code. The first table is the index: what each design is, whether the owner approved it and whether it is built. Later sections cover the first drafts (the V2 boards).

- Live, clickable version: https://claude.ai/artifact/SxarPwm3kwjKsPArxunsjr (page "27-inch wall")
- What each screen is for and how the family uses it: [`../how-we-use-it.md`](../how-we-use-it.md)
- Requirements the screens come from: [`../requirements.md`](../requirements.md)

## Index

Wall images are 2560 x 1440, phone images 390 x 844 at 2x. A folder holds only what shows the four sample people (Alex, Jo, Fi, Wren); images that showed real names were held back (see "Held back" below).

| Design | Folder | Approved by the owner | Built |
|---|---|---|---|
| Money wall v7, parents' view (COL-9) | not here, held back | Yes | Yes, #109 |
| Calendar editing v1 (COL-9) | not here, held back | Yes | No |
| What the kids see on Money (COL-266) | [`kid-money/`](kid-money): wall for Fi and Wren, PIN, phone | Yes, approved by the owner (COL-266) | Yes, #164 |
| Goals: opened goal, new goal steps, person page, look-back (COL-78) | not here, held back | Yes | No |
| Chores travel entry, Calendar page, event sheet, parent dashboard (COL-79) | [`chores-calendar-my-page/`](chores-calendar-my-page): travel entry, locked page | Yes | No |
| Goals year grid v5 (COL-100) | [`goals-year/`](goals-year): one goal, wall and phone | Yes | No |
| Workout with rings and charts (COL-101) | [`workout/`](workout): run and lift views | Yes | No |
| Calendar merges duplicates, rolling month (COL-117) | [`calendar-merge/`](calendar-merge): rolling month, phone | Yes | No |
| Tile shows only at set days and hours v5 (COL-119) | not here, held back | Yes | Yes, #90, #94, #125 |
| Chores star race and sibling lock (COL-121) | not here, held back | Yes | No |
| Clock, weather, news, stocks tiles v5 (COL-124) | [`new-tiles/`](new-tiles) | Yes | Yes, #132, #182 |
| Sounds: chime, timer with alarm, mute, quiet hours (COL-128) | not here, held back | Yes | Yes, #124, #176 |
| Idle wall photo collage (COL-132) | [`idle/`](idle) | Yes | No |
| A parent makes, names and removes a board (COL-133) | [`make-a-board/`](make-a-board) | Yes | Server only, #101 |
| Tile states | [`tile-states.md`](tile-states.md), `screenshots/tiles/` | Yes (COL-164) | Yes |
| Phone tiles (Today with three modules) | `screenshots/tiles/tile-phone*.png` | Yes (COL-164) | Yes |
| V2 boards (11 first drafts, below) | `boards/`, `screenshots/` | No card found | No, replaced by the later boards |

### Size sheets

Every widget of a module at each size, wall and phone (Basics, House and Movies add the laptop). The owner has answered the first six (status below). Their mockup code is on each branch and is not copied here.

| Module | Folder | Branch and commit | Owner | Built |
|---|---|---|---|---|
| Money (COL-227) | [`size-sheets/money/`](size-sheets/money) | `COL-227-size-sheet-money`, `81102bf` | Liked, not final: no dark defaults, charts need more work | Open, #207 (server #198) |
| Goals (COL-228) | [`size-sheets/goals/`](size-sheets/goals) | `COL-228-size-sheet-goals`, `b12b07a` | Approved | No |
| Chores, stars, rewards (COL-229) | [`size-sheets/chores/`](size-sheets/chores) | `COL-229-size-sheet-chores-stars-and-rewards`, `a99fdcf` | Approved | No |
| Calendar (COL-230) | [`size-sheets/calendar/`](size-sheets/calendar) | `COL-230-size-sheet-calendar`, `5d2ea79` | Approved with fixes: faint past events, tight "+3 more" cell | No |
| My page (COL-231) | [`size-sheets/my-page/`](size-sheets/my-page) | `COL-231-size-sheet-my-page`, `3b5ed2f` | Approved | No |
| Meals (COL-233) | [`size-sheets/meals/`](size-sheets/meals) | `COL-233-size-sheet-meals`, `65cffc2` | Approved with fixes: tiny week card text, faint struck-through items | No |
| Basics: note, countdown, number, progress (t783) | [`size-sheets/basics/`](size-sheets/basics) | Real tiles on the seed, every size at wall, laptop and phone | Look sent with the fix pull request | Yes |
| Basics: clock, news, stocks; Calendar: weather (t863) | [`size-sheets/basics/`](size-sheets/basics), [`size-sheets/calendar/`](size-sheets/calendar) (`weather-*`) | Real tiles on the seed, every size at wall, laptop and phone, one scale per view | Not shown yet | Yes |
| House | [`size-sheets/house/`](size-sheets/house) | Real tiles on the full seed, Home Assistant stand-in; wall, laptop and phone | Not shown yet | Yes |
| Movies | [`size-sheets/movies/`](size-sheets/movies) | Real tiles on the full seed, Seerr stand-in; wall, laptop and phone | Not shown yet | Yes |

### Held back

Seven approved designs, and part of five others, are not here because their boards or images show names other than the sample four. They stay on their branches until redrawn with sample names. Not copied from any branch: the mockup code under `web/` (cut from an older main, it does not build as is) and the generator scripts.

## First drafts (V2)

## Screens

Wall screens are drawn at 2560 x 1440, which is the 27-inch 4K panel at 1.5x scaling. Admin is drawn at 1440 x 900 for a laptop.

| Screen | Board | Screenshot | Status |
|---|---|---|---|
| Today | `boards/V2Today.dc.html` | `screenshots/V2Today.png` | Drafted |
| Personal dashboard (kid) | `boards/V2Kid.dc.html` | `screenshots/V2Kid.png` | Drafted |
| Chores and rewards | `boards/V2Rewards.dc.html` | `screenshots/V2Rewards.png`, `V2Rewards-spun.png` | Drafted |
| Goals | `boards/V2Goals.dc.html` | `screenshots/V2Goals.png` | Drafted |
| One goal (follow a plan) | `boards/V2GoalPlan.dc.html` | `screenshots/V2GoalPlan.png` | Drafted |
| New goal, step 1 | `boards/V2NewGoal.dc.html` | `screenshots/V2NewGoal.png` | Drafted; steps 2 and 3 not drawn |
| Our year | `boards/V2Year.dc.html` | `screenshots/V2Year.png` | Drafted |
| Sunday reset | `boards/V2Reset.dc.html` | `screenshots/V2Reset.png` | Drafted |
| Theme presets | `boards/V2Themes.dc.html` | `screenshots/V2Themes*.png` | Drafted: Christmas, Valentine's, Easter, Halloween, Birthday. Each swaps banner, color scheme and decoration |
| Admin, rewards tab | `boards/V2AdminRewards.dc.html` | `screenshots/V2AdminRewards.png` | Drafted |
| Admin, themes tab | `boards/V2AdminThemes.dc.html` | `screenshots/V2AdminThemes*.png` | Drafted |
| Calendar, Meals, Money | | | Drawn after V2, see the index |
| House, Movies | | | Not drawn |
| Personal dashboard (adult) | | | Not drawn |
| Idle photo collage | `idle/` | | Drawn, see the index |
| PIN pad, voice capture | | | Not drawn |
| Admin: people, chores, integrations, devices | | | Not drawn (tabs only) |
| Tile states and gallery preview | `web/src/modules/design/mockups/TileStatesMockup.tsx` | `screenshots/tiles/tile-states.png` | Approved by the owner (COL-164), built, see [`tile-states.md`](tile-states.md) |
| Phone (Today with three modules' tiles) | `web/src/modules/design/mockups/PhoneMockup.tsx` | `screenshots/tiles/tile-phone.png` | Approved by the owner (COL-164), built |

## Style ("Blocks")

- Ground `#f2f0fa`, ink `#1d1d27`, 3 px ink borders, 28 to 32 px corners, hard offset shadow.
- Fonts: Fredoka for headings and numbers, Nunito for text.
- Color means a person: Alex `#9ec9ff`, Jo `#ffb3d4`, Fi `#9be7b8`, Wren `#cbb8ff`. The mockups use these made-up names, never the real family's. Yellow `#ffe37a` is the whole family. Coral `#ff8a70` only means "needs attention".
- A theme preset swaps the header banner, the color scheme (background, accent, dark surfaces, shadow) and the top decoration. It never changes layout or person colors.
- No dollar amounts or payees on any wall screen.

## Regenerating

The boards are generated, not hand-edited. From `generator/`:

```sh
python3 gen10.py       # rewrites ../boards/*.dc.html
```

`gen10.py` is the top of a chain (`gen.py` up to `gen10.py`); each file layers changes on the one before it.

To screenshot, the boards need a canvas runtime next to them as `support.js`, served over HTTP on port 8765. The artifact's own `dc-runtime.js` is not in the repo and the artifact page cannot be opened signed out, so `generator/support.js` is a small stand-in that covers what the V2 boards use. Rendered through it, main's boards match the screenshots shot with the original runtime apart from sub-pixel text shifts from a newer web font build. `generator/shoot_v2.mjs` shoots all 18 V2 images and sets the state for the spun wheel and each theme; copy it into `web/` so it can import `playwright`. The V3 boards are plain HTML and need no runtime; shoot them with `generator/shoot_v3.mjs`.

## Checked on 2026-12-14

All eleven boards load in Chromium with no errors and fit their frame. On the rewards board: ticking a job adds a star, buying a reward takes its price off the bank, the spin unlocks at 20 stars and takes 20. All five themes switch. Read-aloud was not tested (it needs audio).
