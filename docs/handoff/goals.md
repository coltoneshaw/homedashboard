# Handoff: the Goals build

Tracking issue: #30. This is the same text as [docs/goals/HANDOFF.md](../goals/HANDOFF.md); that file stays the one to update.


How to pick the Goals build up from here, in a new session or on a new machine. Read this file first, then [build/README.md](build/README.md) (the rules for a building agent) and the doc for the next phase.

As of 2026-12-21.

## 1. Where it stands

| Phase | Branch | PR | Base | State |
|---|---|---|---|---|
| Design docs | `goals/docs` | #20 | `main` | Open. Holds every build correction found so far |
| 1. Shared platform parts | `goals/phase-01` | #22 | `main` | Open. All 16 steps built, `make check` green |
| 2. Quantity, scoring kernel, type registry, plug-in seam | `goals/phase-02` | #21 | `main` | Open. All steps built |
| 3. Schema, seed, read API | `goals/phase-03` | #24 | `goals/phase-02` | Open. P3.1 to P3.7 built; section 6's independent review not run |
| 4. Widgets and boards | — | — | — | **Next.** Nothing built |
| 5 to 8 | — | — | — | Not started |
| 9. Later (Chores, Workout plug-ins) | — | — | — | Not started |

- Phases 1 and 2 are independent of each other; either PR can merge first.
- Phase 3 is stacked on phase 2. Phase 4 needs phases 1 and 3, so its branch starts from `goals/phase-03` with `goals/phase-01` merged in, and its PR targets `goals/phase-03`. Retarget it to `main` once #21, #22 and #24 merge.
- `main` is at `021abfe` (#23: a shared in-memory test Postgres; each checkout gets its own dev database and ports). Phase 3 already holds it.
- Migrations: `main` ends at `00028`. Goals owns `00029_goals.sql` (phase 3). Phase 5 adds `00030` (`goal_skips`).

## 2. What to do next

1. **Phase 4** ([build/phase-04-widgets-and-boards.md](build/phase-04-widgets-and-boards.md)). Its lanes are in section 3:
   - P4.0, P4.1 and P4.2 in tandem;
   - then P4.3a;
   - then P4.3b, P4.4, P4.5 and P4.6 in tandem;
   - then P4.7 and P4.8 in tandem;
   - then P4.9, the exit.
   Before starting, fold `phase-03-schema-and-read-api.md` section 9 (the handoff notes from P3.1 to P3.7) into the docs it names. Several of its points change phase 4's work, such as the wording ("1 books") and that `counts` covers open goals only.
2. Phases 5, 6 and 7, each from the branch below it.
3. Phase 8 (the Money plug-in). P8.1 needs the owner at a real session with the real budget. Stop there and ask.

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
