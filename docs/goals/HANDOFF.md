# Goals build: handoff

How to pick the Goals build up from here, in a new session or on a new machine. Read this file first, then [build/README.md](build/README.md) (the rules for a building agent) and the doc for the next phase.

As of 2026-12-22.

## 1. Where it stands

| Phase | Branch | PR | State |
|---|---|---|---|
| Design docs | `goals/docs` | #20 | Merged 21 Dec |
| 1. Shared platform parts | `goals/phase-01` | #22 | Merged 22 Dec |
| 2. Quantity, scoring kernel, type registry, plug-in seam | `goals/phase-02` | #21 | Merged 22 Dec |
| 3. Schema, seed, read API | `goals/phase-03` | #24 | Merged 22 Dec |
| 4. Widgets and boards | `goals/p4.*` on origin | #51 (P4.0, P4.1) | **Partly on main.** P4.0 and P4.1 are merged; the rest is on unmerged branches |
| 5 to 7 | `goals/phase-05-server`, `goals/phase-06-server`, `goals/phase-07-server`, `goals/p7.2-web-seam` on origin | — | Not on main |
| 8. Money plug-in | — | #93, #113, #173, #175 | Server offers on main. P8.1 (the real budget) needs the owner |
| 9. Later (Chores, Workout plug-ins) | — | — | Not started |

- Phases 1 to 3 are merged, so phase 4 starts from `main`, not from a stacked branch.
- Migrations: `main` ends at `00038`. Goals' schema is `00034_goals.sql`. The phase documents still name `00030` to `00032` for phases 5 to 7; take the next free number when a phase merges.

## 2. What to do next

1. **Phase 4** ([build/phase-04-widgets-and-boards.md](build/phase-04-widgets-and-boards.md)). P4.0 and P4.1 are on main. Check the `goals/p4.*` branches on origin against the phase document before building, so work already done is not built twice. Then the rest of its lanes, in section 3's order.
2. **Phases 5, 6 and 7**, each from `main`. Their branches on origin are unmerged; read them against their phase documents first.
3. **Phase 8.** P8.2 and P8.3 are on main. P8.1 needs the owner at a real session with the real budget. Stop there and ask.

## 3. How a step is built

One agent per step, never a multi-round review per step: the owner asked for plain, fast builds.

- **Branches.** Each step is built in its own worktree, `.claude/worktrees/goals-<slug>`, on branch `goals/<slug>`, cut from the phase branch. The main session merges it into the phase branch with `--no-ff`. Steps in the same lane run in tandem. The phase doc's file-ownership table says which step owns which file.
- **New worktrees.** Run `make ui-install`. On the Mac, put Node 26 on `PATH` first: `export PATH="$(ls -d $HOME/.nvm/versions/node/v26*/bin | tail -1):$PATH"`. Never use npm.
- **The gate.** `make check` must pass before every commit. Since #23 it starts and uses the shared `test-db` (127.0.0.1:5450, in memory, `max_connections=400`), so no private Postgres or gate lock is needed any more. A connection timeout in a package the step did not touch is infrastructure: rerun once. Never weaken a check.
- **Dev server.** It no longer needs anything exported (`make ports` shows a checkout's database and ports): `make db-create migrate seed`, then `make dev-backend` / `make dev`.
- **Docs.** A step does not edit the design docs. It reports where a doc was wrong or silent, and the main session folds that into the doc, with a row in [architecture/10-decisions.md](architecture/10-decisions.md) "Build corrections". Notes not yet folded in go at the end of the phase doc, as phase 3's section 9 does.
- **Wall checks.** What only a person at the wall can judge goes in [build/wall-checks.md](build/wall-checks.md). It never blocks a phase.
- **The exit step.** Each phase ends with one. It merges the lanes, runs `make check` on the whole phase branch, adds the `/design` specimens, and writes the wall rows. Then push and open the PR.

### The step prompt

The template every step agent was given. Fill in STEP, PHASEDOC, SLUG and BASE.

```
You are building one step of the Goals build in this repo (CLAUDE.md applies in full).

STEP: <STEP>. Spec: the section "### <STEP>" of docs/goals/build/<PHASEDOC>. Read the phase
doc's sections 1 to 6 first, then your step, then docs/goals/build/README.md section 6, and the
architecture docs your step cites. Build exactly what the step says, with the tests it names.

WHERE: create a worktree .claude/worktrees/goals-<SLUG> on a new branch goals/<SLUG> from <BASE>.
Run `make ui-install` there once.

GATE: `make check` must pass. A connection timeout in a package you did not touch is
infrastructure: rerun once. Never weaken a check or skip a test.

DOCS: do not edit docs/goals. Report where the doc was wrong or silent, with the text you would put
in it and a "Build corrections" row.

FINISH: commit on goals/<SLUG> in the repo's message style, ending with the attribution lines
for this session. Do not push or merge; the main session does.

REPORT: what you built, the tests, the real tail of `make check`, where the doc was wrong or silent,
what a person at the wall must check, and what you did not verify.
```

## 4. Standing rules

- **Git.** Commit on `goals/` branches, push them, and open PRs. **Never merge into `main`**; the owner does that. This covers the Goals build only; other work needs its own go-ahead.
- **Privacy.** The dev database holds a real family budget. Never copy an amount, account, payee or category name into a file, test or page; counts and signs only. Examples and tests use only the made-up family: Alex and Jo (parents), Finn and Wren (kids). Never print or copy `.env`. The two "Individual Interview" workbooks in the 2027 plan are private.
- **Leave alone.** The `integrations`, `cleanup`, `updates` and `widgets` worktrees.
- **Owner's style.** Make design calls and keep going rather than stopping with option menus. Record each call in `10-decisions.md` so the owner can overrule it. Stop only where the owner is genuinely needed.

## 5. Waiting on the owner

- **Review and merge:** #20, #22, #21, then #24.
- **Open questions** in [architecture/10-decisions.md](architecture/10-decisions.md), each with a recommendation:
  - 31: time away is trimmed from month and year windows;
  - 33: only a parent arranges a Goals board;
  - 37: `LiveGoalOffers` should skip core modules;
  - 38: the best level reading is the one furthest toward the target;
  - the rest as listed there.
- **Wall checks:** phase 1's rows are written; work through them on `/design/widgets`.
- **The Mac's dev database.** It failed crash recovery on 2026-12-16 and was left stopped and untouched. The backup taken then was in the session scratchpad, which a reboot clears, so assume it is gone. #23 keeps tests off dev data from now on. To recover: create the missing `base/5600114` folder in the volume and start it; failing that, `pg_resetwal`; failing that, start fresh and re-sync from YNAB and Google. Only on the owner's "repair it".

## 6. Known loose ends

- **Flaky tests in `internal/httpapi`.** PIN sign-in has answered 500 now and then (`TestPinSessionThroughTheAPI`, `TestAnEmptyDatabaseReachesAdminWithTwoCommands`), then passed on rerun. Not Goals; worth a look.
- **Sessions on long-stay pages.** The server drops a session after 5 minutes without a write, so a long-stay page needs reads to carry `X-HD-Active: 1`. That needs `lib/api.ts` (open question 35).
- **Face sign-in refusal.** A refused face sign-in shows no message (open question 36).
- **Scoring one goal.** A goal that fails to score fails a whole list (from P3.7). Phase 5 should decide whether a list skips it and logs.
- **Schema.** A later migration could hold "fixed weekdays means rhythm `each`" in the schema.
