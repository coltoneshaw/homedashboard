---
description: Fan out many small read-only agents across the repo to find real defects, verify them adversarially, and write one ranked report
argument-hint: "[scope: path, package, or empty for whole repo] [--quick | --deep]"
---

# /audit

Find defects in this repo by fanning out many small-context agents, then verify what they claim before it reaches me. Read-only investigation. Produce one ranked report.

Scope: `$ARGUMENTS` (empty means the whole repo).

## Hard rules for every agent you spawn

1. **No edits.** No Edit, Write, or NotebookEdit anywhere except the single report file at the end. Findings are the deliverable, not fixes.
2. **Never deploy, never touch a live host.** No `docker compose -f deploy/compose.yml up`, no pushes, no ssh. Say so in every agent prompt.
3. **Local checks only.** `make check`, `go test`, `golangci-lint`, `tsc`, `eslint`, `vitest` are fine.
4. **Empty is a good answer.** A finder that finds nothing real reports nothing. Cap each finder at 5 findings.

## Stage 0: baseline, once, before any agent

Run the gate yourself and keep the output. It is a source of real findings and the filter that stops agents re-reporting what a linter already knows:

```
make db-up && make check
git status --porcelain && git log --oneline -15
```

Then read `README.md` and `CLAUDE.md` yourself, and paste a compressed digest of the CLAUDE.md rules and any baseline failures into every finder prompt. Most false positives are an agent flagging a documented, deliberate decision.

## Stage 1: partition

Slice the scope so each agent reads a few thousand lines at most and no two finders own the same file.

**Vertical (by package).** Derive from `git ls-files | grep -E '\.(go|ts|tsx)$' | grep -v -E '_test\.go|\.test\.tsx?$'` and split anything over ~2.5k non-test lines. Typical slices: `internal/httpapi`, `internal/store` + migrations, the rest of `internal/`, `cmd/`, `web/src/lib` + `web/src/shared`, `web/src/features`, and the Makefile / Dockerfile / CI / compose files (read only, run nothing).

**Horizontal (by lens).** These cross package lines, so package-scoped finders miss them. Each gets its own agent that greps the whole scope:

1. **Secrets**: credentials in logs, error strings, argv, the image, or responses.
2. **Authorization closed by default**: a route reachable without the check it should have; an id trusted from the request.
3. **SQL and migrations**: injection, a Down that cannot run with rows present, a missing constraint the code assumes, N+1 queries.
4. **Concurrency**: a lock held across a call-out, a map written from two goroutines, send on a closed channel.
5. **Context and cancellation**: `context.Background()` on a request path, a loop that ignores `ctx.Done()`.
6. **Swallowed errors**: a read failure treated as absence, an error logged and execution continuing into a destructive branch.
7. **Leaks**: unclosed bodies and rows, leaked goroutines, tickers never stopped.
8. **Contract drift**: `internal/wire` vs `web/src/lib/wire.ts` vs how the frontend actually uses the fields; docs asserting behavior the code no longer has.
9. **Frontend state**: a query whose error state never renders, a mutation that does not invalidate what it changed, stale closures, effects that should be derived state.
10. **Retry and timeout semantics**: unbounded retry, retry on a non-retryable error, a timeout shorter than the operation it guards.

**Tiers.** `--quick`: uncommitted plus last-10-commit diff, plus lenses 1 to 6, about 8 agents. Default: every lens plus the vertical slices, roughly 15 to 20. `--deep`: every slice split finer plus every lens, 30+. Log in the report anything a tier dropped. Never truncate silently.

Spawn in batches of 8 to 10 tool calls per message. Use `Explore` or `general-purpose`.

## Stage 2: finder prompt template

```
You are auditing ONE slice of this repo for real defects. Read-only: no Edit/Write.
Never deploy, push, or ssh anywhere.

YOUR SLICE (do not read outside it except to resolve a caller or callee):
  <files or glob, or the lens + the grep that scopes it>

CONTEXT YOU MUST HONOR:
  <compressed CLAUDE.md digest>
  <relevant baseline lint/test output>

WHAT COUNTS AS A FINDING: code that is wrong, unsafe, or breaks a stated rule, where you
can name concrete inputs or an interleaving that produces a wrong result, a leak, a crash,
or an escalation.

BANNED, do not report:
  - style, naming, formatting, comment density, file length, "consider extracting"
  - "add a test" or "add error wrapping" with no caller whose behavior actually breaks
  - a race with no interleaving you can spell out
  - anything golangci-lint, tsc, or eslint already reports (see baseline above)
  - a documented, deliberate decision from the CLAUDE.md digest
  - guesses about code you did not read

BEFORE REPORTING, for each candidate:
  1. grep the tests for the symbol. If a test pins this behavior on purpose, drop it or
     explain why the test is wrong.
  2. Read every caller. If no caller can reach the bad state, drop it.
  3. Write the failure scenario as inputs or ordering -> observed wrong outcome. If you
     cannot, drop it.

Max 5 findings, strongest first. Reporting zero is a correct and welcome answer.

RETURN exactly this JSON, nothing else:
{"findings":[{"file":"path","line":123,"severity":"high|medium|low",
  "category":"kebab-case","claim":"one sentence, the defect itself",
  "evidence":"the 1-5 lines of code, quoted","failure_scenario":"inputs/order -> wrong outcome",
  "test_check":"which tests you grepped and what they pin","fix_sketch":"one or two sentences"}]}
```

## Stage 3: verify, adversarially

Drop exact duplicates on `file:line + category`. Then for every candidate at medium or high, spawn one fresh verifier that has not seen the finder's reasoning:

```
Try to REFUTE this claim about this repo. Read-only; never deploy, push, or ssh.

CLAIM: <claim>  AT: <file:line>  SCENARIO: <failure_scenario>

Read the actual code, its callers, and its tests, and CLAUDE.md. Default to refuted=true
when you are not sure: a plausible-but-unreachable finding costs more than a missed one.

Return: {"refuted":bool,"reason":"one or two sentences","reachable":bool,
"severity_corrected":"high|medium|low","already_pinned_by_test":"test name or empty"}
```

For anything rated high, use three verifiers with distinct lenses (does it reproduce / is it reachable from untrusted input / does a test already pin it) and keep it only on a 2-of-3 survival. Low-severity findings pass through labeled `unverified`.

## Stage 4: report

Write `.audit/findings-<yyyy-mm-dd>.md` (`.audit/` is gitignored). Nothing else on disk. Ranked most severe first; for each: `file:line`, the claim, the quoted evidence, the failure scenario, the verifier verdict, and the fix sketch. Then:

- **Baseline failures** from Stage 0, verbatim.
- **Refuted candidates**, one line each with why, so the next audit does not re-find them.
- **Coverage**: slices and lenses actually run, and anything the tier dropped.

In chat, give me only the top findings with one line each and the path to the report. Do not paste the whole report. Do not fix anything unless I ask.
