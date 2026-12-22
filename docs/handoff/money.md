# Handoff: money

Written 2026-12-21 when the session shut down. Tracked in #32; the first handoff was #31.

## What I was doing

Building the money and budgeting module: YNAB read into a neutral model so Actual Budget can follow, parents-only visibility, the Money board's tiles, and, last, sinking funds. The owner pointed out an envelope budget saves up in some categories (an escrow, say), so those must not count as unspent money.

## Current state

- **Branch:** `worktree-money-service`, 10 commits ahead of `main` and level with it (nothing on main it lacks, as of 2026-12-21).
- **Pushed** to `origin/worktree-money-service`. The owner's machine also has it in the worktree `.claude/worktrees/money-service`. Every component and its status: #32.
- `make check` passes at `d885cb7`.
- Git rules: commit on the branch freely; the owner alone merges to `main`.

## What is built

- **The seam.** `internal/money/source` is the neutral model (budget, months, categories, targets, accounts, payees, transactions, scheduled). The UI never sees YNAB shapes, so Actual Budget can be a second source later.
- **The YNAB reader.** `internal/money/ynab`, reached through `kit.Connect` with OAuth; the platform's Sync job stores everything in the `money_*` tables (migrations 00019–00030).
  - Skips the "Credit Card Payments" and "Internal Master Category" groups: they are not spending.
  - Reads a target's cadence (`goal_cadence`, `goal_cadence_frequency`) into `target_every_months`.
- **Visibility.** Money is parents only. A kid or the wall gets "Page not found" at `/money`, zeros from the API, and 403 from the integrations routes. Verified by hand as a kid and as the wall.
- **Tiles on the Money board.** Left to spend, pots, category, coming up, review, year, and the budget overview.
- **Words.** Only *over* (more than 100% used) is bad and coral. *Used up* (exactly 100%) is plain. *Going fast* means the share used is more than 10 points ahead of the share of the month gone.
  - Rule in `internal/money/read.go` `used()`, tested in `used_test.go`.
  - Left to spend counts only this month's money: each category adds `min(balance, max(budgeted, 0))`, or its whole balance when that is negative. Money saved up in earlier months doesn't make the month look empty.
- **Sinking funds** (`d885cb7`). A category is a limit (spending money) or a pot (building up). Pots are left out of Left to spend.
  - It is a pot when its YNAB target is a savings or debt target, or a spending target due less often than monthly.
  - Or when a parent says so under Admin → Money (`MoneyAdmin.tsx`). `GET /money/categories` and `PUT /money/categories/{ref}/kind` (`kind`: `target`, `spending` or `building`) back it, kept in `money_category_kinds`. A parent's choice wins.
- **Dev tooling on this branch.**
  - The Vite dev server listens on `0.0.0.0`.
  - A serve-only Vite plugin imports Tabler icons one file each (tabler/tabler-icons#1233): dev went from 17 MB of icons to the ones used.
  - `make preview` builds the page and serves it from the Go binary, quick on another device.
  - `make test` prints the Go race detector's report when it fails a test.

## What we learned on the owner's real budget

Counts only. Never write a real category, payee, account name or amount into a file, commit, issue, log or test.

- 149 categories shown this month: 80 with a monthly spending target, 68 with none, 1 debt.
- Every spending target is monthly in YNAB, so cadence detects **no** sinking funds on this budget. The owner's sinking funds must be marked by hand in Admin → Money until a suggestion exists.
- 42 categories got money this month and have no activity: most likely the sinking funds.

## Next, in order

1. **Suggest sinking funds in Admin → Money.** Flag categories that are funded with no activity (this month, ideally over several months) and confirm each with one click. Without it, marking means editing 149 rows one at a time. Table-driven Go test of the rule; an `it.each` Admin test.
2. **Open the PR for this branch.** Before that, check migration numbers against the Goals branch: Goals reserved 00029–00032 and this branch uses 00029 and 00030. Whichever merges second renumbers (and runs `make migrations-lock`). Run `make check`.
3. **File these as GitHub issues labelled `idea`** (the owner's rule: don't drift into features):
   - Money in against money out, as a metric and a tile: spent this month as a share of income, from transactions already stored.
   - Squares by default on every board. Today a board is squares only when a parent picks a grid in Arrange (`layout.grid`); the Money board has none, so its tiles are wide rectangles. A platform change, its own branch.
4. **File as a `bug`:** the `/enroll` page is gone (removed in `3330613`, missing on main too). Enrolling a device needs a console `POST /api/v1/session/device`.
5. **Small fixes:** the PIN comment in `web/e2e/wall.ts` is wrong (`4321` is a parent's), and the smoke spec expects "Budget" where the integration is now "YNAB".
6. **After the merge, each on its own branch:** phase 3, real amounts behind a parent's PIN (`money.numbers`); phase 4, requests and decisions on the server (#18).

## How to resume

- `git fetch && git switch worktree-money-service` (or work in the worktree `.claude/worktrees/money-service`).
- `make ui-install` in a fresh checkout, then `make check`.
- `make db-up db-create migrate`, then `make dev`, or `make preview` for another device.
- Read `CLAUDE.md`, `docs/money/README.md` and `docs/visibility.md` first.

## Deploy note

- The integration key changed from `budget` to `ynab`. Migration 00031 deletes any YNAB connection made under the old key (its sealed token and its settings), because nothing declares `budget` any more and Admin could not show or disconnect it.
- After deploying, a parent must reconnect YNAB in Admin.
- A parent should also revoke the old authorization in YNAB's own settings (Account settings, authorized applications), since deleting our copy of the token does not revoke it at YNAB.
- A database that never had `budget` is unaffected.

## Gotchas

- Node: `export PATH="$HOME/.local/node-v26/bin:$PATH"`; yarn through corepack only.
- Tests: `make check` is the gate. Go tests use the shared test Postgres at 127.0.0.1:5450, a database per test. Never run `make test-db-down`.
- Dev database: `homedashboard_money_service`, already holding the synced personal budget. `make migrate` before serving; the server never migrates itself.
- YNAB OAuth: the client id and secret come from the main checkout's `.env` as `INTEGRATION_BUDGET_*`, which the server wants as `INTEGRATION_YNAB_*`. Rename the variables in the shell when starting it; never print the values. The YNAB app's redirect URI is `http://localhost:5280/api/v1/integrations/ynab/authorize/callback`. YNAB accepts only https or localhost, so from another device swap `localhost` for the machine's address in the callback URL.
- Never copy a YNAB refresh token between databases: YNAB rotates them.
- The owner pasted the YNAB client secret into an earlier chat. Remind them to reset it and update `.env` if they haven't.
- Browser checks: Playwright through Docker (`mcr.microsoft.com/playwright:v1.66.0-noble`, `--network host`); the host lacks Chromium's libraries. Keep checks to one read-only pass, and never commit screenshots of real data.

