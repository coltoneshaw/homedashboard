# Ship a change

The path from a branch to a published release, for a person or an agent.

```text
branch -> make check -> pull request (typed title) -> CI green -> squash merge -> release PR updates -> merge the release PR -> tag + draft release -> gate, build -> push image, publish release
```

An ordinary merge releases nothing. [release-please](https://github.com/googleapis/release-please) keeps one release pull request open that collects everything merged since the last release; merging that pull request is the release. Nobody picks a version number or pushes a tag by hand.

## 1. Branch and pull request

- One change, one branch, one pull request. Every pull request targets `main` and is one small change. No phase branches and no stacking on another open pull request. An unfinished screen ships hidden: left out of its module's manifest, or its module switched off.
- Before every push: `make ui-install` in a new worktree (once), then `make fmt ui-fmt`, then `make check`.
- The title is typed: `<type>: <what changes>`, for example `feat: chores widget on the wall` or `fix: kid lock asks once`. Types are `feat`, `fix`, `perf`, `revert`, `docs`, `refactor`, `test`, `build`, `ci` and `chore`. A breaking change says so with `!`, as in `feat!: ...`.
- The title becomes the commit on main and the changelog line, so it says what changes for the family or the code, not what you did.

## 2. Review and merge

- Squash only: the repository allows nothing else, and the squashed commit takes the pull request's title.
- Merging is by auto-merge: `gh pr merge <n> --auto --squash`. GitHub merges the pull request once `go`, `web`, `image` and `e2e` are green. A red check is fixed on the branch, never merged around, and nobody uses an admin override.
- `go`, `web`, `image` and `e2e` are summary jobs. CI runs the gate in parallel pieces (`go-static`, `go-test-a`, `go-test-b`, `web-static`, four `web-test` shards, three `e2e-test` shards, `image-build`, plus `compose`), each one a make target, and a summary goes red unless every piece under it succeeded or was skipped because `changes` said so. `make check` runs all the pieces in one go. Go test group A is `GO_TEST_A` in the Makefile, the static group (`GO_TEST_STATIC`, `internal/buildtest`) runs in `go-static` with no database, and group B is every other package; `make go-groups-check` fails if they are not exactly all packages. A new package needs no CI change. The shard counts are `WEB_SHARDS` and `E2E_SHARDS` in the Makefile, and `make ui-shards-check` and `make ui-e2e-shards-check` (in `web-static`) fail unless the shards together run every test exactly once.
- On a pull request the `changes` job (`make ci-changes`, `.github/ci-changes.sh`) reads the files changed against the merge base and turns the heavy jobs on or off: a web-only change skips the Go tests, a Go-only change skips the web unit tests, a docs-only change skips everything but the static jobs. The static jobs always run. The script is an allow list: a path it does not know, a config or CI file, or a file a test on the other side reads, turns everything on. The script that decides is the base commit's copy, so a pull request that edits or deletes it runs everything. The Makefile and ci.yml come from the merge commit, so a pull request can still change how its own run decides through them: a change to either needs careful review. The diff is base...head, so a head far behind main is judged on its own files without merging main first. A push to main or a dispatch runs everything. `internal/buildtest/changes_test.go` holds the cases and fails when a test starts reading a path across the line that the script does not cover.
- Runs on main share one concurrency group and none is cancelled, so merges queue behind each other instead of fanning out against the account's job limit. GitHub holds one waiting run per group, so when merges come faster than the gate, a middle commit's run is cancelled and never tested. The newest main commit is always tested. If main is red, the merge session reruns the cancelled commits' gates by hand, one at a time, to find the one at fault.
- Merge rule: no merge when main moved since the pull request's checks ran and either side touched a shared contract file: `internal/modules`, `internal/wire`, `api/openapi.json`, `docs/catalogue.json`, `routes.ts`, `wire.ts`, `app/modules.ts`, a `module.ts`, `wireFixtures.ts`, `test/setup.ts`, anything under `web/src/shared/`, `web/src/app/` or `web/src/test/`, or a migration. The author merges main first and waits for the new gate. A pull request that passed before another one landed is not proof against it (#637 and #667).
- Merge rule, the Go half, narrowed. The module directories are `internal/calendar`, `chores`, `feeds`, `fitness`, `goals`, `house`, `idle`, `meals`, `money`, `movies`, `rewards`, `tasks`, `today` and `weather`. Check this list against `internal/modules/modules.go` when a module is added. Everything else under `internal/` is shared. A pull request that touches only one module directory, plus its own docs and tests, is stale only when main has gained, since its checks ran:
  1. that same module directory;
  2. any shared `internal/` path;
  3. `api/`, `docs/catalogue.json`, `go.mod`, `go.sum`, the `Makefile` or `.github/`;
  4. any module's seed file (`internal/*/seed*.go`);
  5. for a pull request in `today`, `tasks`, `goals` or `calendar`, which read other modules: any module directory at all.

  A pull request that touches a shared path, a migration, the wire or `api/` keeps the wide rule above. Why: almost every module's tests start the whole server with every module and the whole seed, so one module's seed, and what it gives Today, to-dos, the calendar and goals, reaches another module's tests. What this leaves uncovered: two plain modules changing at once. Main's own run catches that, and the merge session holds on red.
- A `docs:` or `test:` pull request that changes only docs or only tests needs no review. Its author turns on auto-merge when opening it.
- Everything else gets one review. The reviewer who gives the last needed review turns on auto-merge in the same run and does not come back.
- A pull request that needs a manual step when someone upgrades says `Upgrade step:` in its body and adds a section to `docs/upgrading.md`. Examples: a new secret key, a new config value, a migration that cannot go down, a change to `deploy/compose.yml` to copy from the release's tag.
- When a pull request needs both a review and a security review, it is one run by one reviewer.
- QA is after merge, on the staging build. It runs the stand-ins for YNAB and Google only and never holds a real account. A PIN, money amounts and who sees what are checked before merge.
- A pull request behind main still merges. `gh pr update-branch <n>` brings one up to date; it does not resolve conflicts, which the owner fixes by merging main in.
- After auto-merge is on, only a merge of main or a fix for a red check is pushed. Anything else turns auto-merge off (`gh pr merge <n> --disable-auto`) and goes back to review.
- The release pull request is never set to auto-merge. Merging it is the owner's alone.

The merge queue is disabled. Do not add a `queue` label.

## 3. Release

release-please (`.github/workflows/release-please.yml`) runs on every push to main and keeps a pull request titled `chore(main): release x.y.z` up to date, with the next version and the changelog worked out from the typed titles since the last release:

| merged since the last release | next version (before 1.0.0) |
|---|---|
| only `fix`, `perf` and the rest | patch, 0.1.0 to 0.1.1 |
| any `feat` | minor, 0.1.0 to 0.2.0 |
| any breaking change (`!`) | minor too, until 1.0.0 |

The first release is 0.1.0. Go and the web app share one version.

Merging the release pull request tags the commit `vX.Y.Z` and makes a draft GitHub release with the changelog. The tag starts `.github/workflows/release.yml`, which:

1. checks the tag is semver and on main,
2. runs the gate on that commit (the same Makefile targets as CI),
3. builds the image for `linux/amd64` and `linux/arm64` with `VERSION` set to the tag, runs `homedashboard version` in each and checks it says the tag, and reports the tarball's sha256 as an output of the `image` job,
4. and only when all of that is green, downloads the artifact by its id, checks the tarball against that output (not against a file in the artifact), then pushes `ghcr.io/coltoneshaw/homedashboard:vX.Y.Z`, both platforms under one tag and digest, and publishes the release with the image's digest in its notes.

A failed run publishes nothing. Fix the cause on main through a pull request; the next release pull request carries it.

## 4. Deploy

Only a published release is deployed, by its tag and the digest in its notes, never a branch, `latest` or a checkout. Nothing in this repository deploys: `release.yml` has no deploy job, and a deploy is the owner's. README "Deploying" is the path (Docker Compose, from the published image) and what `make compose-smoke` walks. Section 5 is the way back when a release goes wrong. `deploy/k8s` holds reference manifests, kept valid by `make k8s-check`.

The image package is public, so no pull secret is needed. The staging build runs only on the stand-ins (`MOCK_YNAB`, `MOCK_GOOGLE`) and never holds the household's YNAB or Google connection, because only one build may hold a YNAB token.

Not done yet: signing the image (a later pull request) and a change to the platforms: today the workflow builds amd64 and arm64 (section 3), and a later `ci:` pull request drops arm64.

## 5. A release went wrong: the way back, rehearsed

A deploy is the owner's, and so is this. Rehearse it before you need it, on a scratch copy of the database, and only then do it for real. Compose only; nothing here names an address or a host.

**What you need.** The previous release's tag and digest and the newer one's (both are in the release notes), the backup, and N: the highest migration number at the previous tag (`0000N_name.sql` in `internal/store/migrations`). The server refuses to start on a schema newer than its image and names both versions, so the previous image cannot be started on the newer schema until it is brought down to N.

### 1. Back up, and check the dump

```bash
docker compose -f deploy/compose.yml exec -T db pg_dump -U homedashboard -d homedashboard -Fc > homedashboard-2026-01-01-0.2.0.dump
pg_restore --list homedashboard-2026-01-01-0.2.0.dump | head -12     # a header, then entries
pg_restore --list homedashboard-2026-01-01-0.2.0.dump | grep -c 'TABLE DATA'   # about a hundred
```

Take one before every upgrade, named with the date and the release it comes from, and copy it off the host. The seal key is not in it: it is in `app.env`, so keep that safe as well (README, "Backups"). The dump holds the family's data and the records of enrolled screens, so a copy is as private as the real database: treat it so, and remove the copies you no longer need.

### 2. Make the scratch copy

A scratch copy is a Compose project of its own. Its name always starts `scratch-` (here `scratch-rehearsal`) and is never the household's project, so it has a volume of its own (`scratch-rehearsal_pgdata`) and cannot touch the real one. Use another port, and an env file kept outside the repository that holds one line, a new seal key, and no `INTEGRATION_` line:

```bash
openssl rand -base64 32 | sed 's/^/INTEGRATIONS_SEAL_KEY=/' > /path/outside/the/repo/scratch.env
export POSTGRES_PASSWORD=a-throwaway APP_PORT=8180 APP_ENV_FILE=/path/outside/the/repo/scratch.env
docker compose -p scratch-rehearsal -f deploy/compose.yml up -d --wait db     # the database only
```

Do not add `deploy/compose.staging.yml`: a build on the stand-ins refuses to start over a database that holds a real YNAB or Google connection, and this one will. Without the household's seal key and client secrets the scratch app cannot open the sealed connections and makes no call to any outside system: every connection reads as not connected. That is expected, not a fault.

### 3. Restore into it and check it

```bash
docker compose -p scratch-rehearsal -f deploy/compose.yml exec -T db pg_restore -U homedashboard -d homedashboard --clean --if-exists < homedashboard-2026-01-01-0.2.0.dump
docker compose -p scratch-rehearsal -f deploy/compose.yml exec -T db psql -U homedashboard -d homedashboard -tAc 'select count(*) from people'
docker compose -p scratch-rehearsal -f deploy/compose.yml exec -T db psql -U homedashboard -d homedashboard -tAc 'select max(version_id) from goose_db_version'
```

The counts should match what the family sees (people, and screens in `devices`), and the last version is the schema the dump was taken at.

### 4. Start the previous release, by one of two paths

**Path A: the backup is from before the upgrade.** The schema is the previous release's. Start its image: no `down` at all. It loses everything written since the backup.

```bash
IMAGE=ghcr.io/coltoneshaw/homedashboard:v0.1.0@sha256:... docker compose -p scratch-rehearsal -f deploy/compose.yml up -d --no-build --wait app
```

**Path B: the backup is from after the upgrade, and what was written since matters.** Bring the schema down to N with the NEWER image's migrate binary, check it, and only then start the previous image. It keeps the data written since, and drops what the newer migrations added (each `down` removes its own columns and tables with what they held: read those migrations' `Down` first). Every `Down` is proven to run, with rows present, by `TestMigrationsRollAllTheWayDown`, but only a person can say whether what it drops matters.

```bash
IMAGE=ghcr.io/coltoneshaw/homedashboard:v0.2.0@sha256:... docker compose -p scratch-rehearsal -f deploy/compose.yml run --rm --no-deps --entrypoint /usr/local/bin/homedashboard-migrate app down-to N
IMAGE=ghcr.io/coltoneshaw/homedashboard:v0.2.0@sha256:... docker compose -p scratch-rehearsal -f deploy/compose.yml run --rm --no-deps --entrypoint /usr/local/bin/homedashboard-migrate app status
IMAGE=ghcr.io/coltoneshaw/homedashboard:v0.1.0@sha256:... docker compose -p scratch-rehearsal -f deploy/compose.yml up -d --no-build --wait app
```

### 5. Check it

- `curl -fsS http://localhost:8180/api/v1/health` answers `"status":"ok"` and `"database":"ok"`, and `version` is the previous release's tag.
- `homedashboard-migrate status` (as above, with the previous image) lists N as the last migration applied.
- Open `http://localhost:8180`. The browser is not an enrolled screen of the scratch copy, so it shows a code: make one with `docker compose -p scratch-rehearsal -f deploy/compose.yml exec app /usr/local/bin/homedashboard device add "Scratch"`, and look at Today and Admin as a parent.

### 6. Do it for real, and go back if it fails

Only after the rehearsal passed, and in this order on the household's project: take a fresh dump of the newer release as it is now (it is the way forward again), stop the app (`docker compose -f deploy/compose.yml stop app`), then follow path A (restore the older dump) or path B (`down-to N` on the real database) with the real project, and check as in section 5. If it fails, stop the app, restore the fresh dump, set `IMAGE` back to the newer release, start it, and check. Write down: both tags and digests, N, which path, the dump names and sizes, the checks and their answers, the time it took, and what was lost.

### 7. Remove the scratch copy

These commands delete, so they are the owner's to run. The first removes the scratch project's containers, its network and its volume, which is the scratch database and nothing of the household's; the second removes the scratch env file. Remove the dump copies you do not need as well: they hold the family's data.

```bash
docker compose -p scratch-rehearsal -f deploy/compose.yml down -v
rm /path/outside/the/repo/scratch.env
```

A `make` target that only prints these commands for a project name that starts `scratch-` (and refuses any other) is a possible later help.

## Release path hardening

- Every action in `release.yml` and `release-please.yml` is pinned to a commit SHA with its version in a comment. Dependabot keeps them current; check the SHA belongs to the tag when it bumps one.
- `release-please.yml` only runs in `coltoneshaw/homedashboard`, and only once `RELEASE_APP_CLIENT_ID` is set. The App's key is read by that one step.
- The App can create tags, so a tag ruleset on `v*` (only the App may create, nobody may update or delete) is what stops anyone else starting `release.yml`. That setting is the owner's to make.

## Rules for agents

- Turn on auto-merge (`gh pr merge <n> --auto --squash`) when you give the last needed review, in the same run. Turn it on when you open a `docs:` or `test:` pull request that changes only docs or only tests.
- Do not turn on auto-merge for your own feature or fix, or for a pull request with changes requested.
- Run `make fmt ui-fmt` and `make check` before every push.
- Never merge the release pull request unless the owner asks for it, and never set it to auto-merge.
- Never push to main, and never push, move or delete a `v*` tag.
- Never skip or weaken a failing check to get a release out.
- Changes to the workflows or this path need the owner's approval.
