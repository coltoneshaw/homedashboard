# Design drafts

Draft UI for the wall screen, drawn before any feature code. Nothing here is built yet; these are for approval.

- Live, clickable version: https://claude.ai/artifact/SxarPwm3kwjKsPArxunsjr (page "27-inch wall")
- What each screen is for and how the family uses it: [`../how-we-use-it.md`](../how-we-use-it.md)
- Requirements the screens come from: [`../requirements.md`](../requirements.md)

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
| Theme presets | `boards/V2Themes.dc.html` | `screenshots/V2Themes*.png` | Drafted: Christmas, Valentine's, Easter, Halloween, Birthday. Each swaps banner, colour scheme and decoration |
| Admin, rewards tab | `boards/V2AdminRewards.dc.html` | `screenshots/V2AdminRewards.png` | Drafted |
| Admin, themes tab | `boards/V2AdminThemes.dc.html` | `screenshots/V2AdminThemes*.png` | Drafted |
| Calendar, Meals, House, Movies, Money | | | Not drawn |
| Personal dashboard (adult) | | | Not drawn |
| Idle photo collage, PIN pad, voice capture | | | Not drawn |
| Admin: people, chores, integrations, devices | | | Not drawn (tabs only) |
| Tile states and gallery preview | `web/src/modules/design/mockups/TileStatesMockup.tsx` | `screenshots/tiles/tile-states.png` | Drafted, see [`tile-states.md`](tile-states.md) |
| Phone (Today with three modules' tiles) | `web/src/modules/design/mockups/PhoneMockup.tsx` | `screenshots/tiles/tile-phone.png` | Drafted, waiting on approval |

## Style ("Blocks")

- Ground `#f2f0fa`, ink `#1d1d27`, 3 px ink borders, 28 to 32 px corners, hard offset shadow.
- Fonts: Fredoka for headings and numbers, Nunito for text.
- Colour means a person: Alex `#9ec9ff`, Jo `#ffb3d4`, Fi `#9be7b8`, Wren `#cbb8ff`. The mockups use these made-up names, never the real family's. Yellow `#ffe37a` is the whole family. Coral `#ff8a70` only means "needs attention".
- A theme preset swaps the header banner, the colour scheme (background, accent, dark surfaces, shadow) and the top decoration. It never changes layout or person colours.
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
