# Ship a change

The path from a branch to a published release, for a person or an agent.

```text
branch -> make check -> pull request (typed title) -> CI green -> squash merge -> release PR updates -> merge the release PR -> tag + draft release -> gate, build -> push image, publish release -> deploy (by hand, for now)
```

An ordinary merge releases nothing. [release-please](https://github.com/googleapis/release-please) keeps one release pull request open that collects everything merged since the last release; merging that pull request is the release. Nobody picks a version number or pushes a tag by hand.

## 1. Branch and pull request

- One change, one branch, one pull request. `make check` passes before every push.
- The title is typed: `<type>: <what changes>`, for example `feat: chores widget on the wall` or `fix: kid lock asks once`. Types are `feat`, `fix`, `perf`, `revert`, `docs`, `refactor`, `test`, `build`, `ci` and `chore`. A breaking change says so with `!`, as in `feat!: ...`.
- The title becomes the commit on main and the changelog line, so it says what changes for the family or the code, not what you did.

## 2. Merge

- Squash only: the repository allows nothing else, and the squashed commit takes the pull request's title.
- Every CI check is green first. A red check is fixed on the branch, never merged around.
- `gh pr merge <n> --squash`.

## Queue a PR

Instead of merging by hand, add the `queue` label to a pull request once its reviews are recorded. The queue (`.github/workflows/merge-queue.yml`) never decides readiness; the owner or steward does.

- It takes queued pull requests one at a time, oldest label first, and only while `go`, `web`, `image` and `e2e` are green on main.
- It updates the branch from main and squash-merges when `go`, `web`, `image` and `e2e` pass in the pull request's own checks (the same ones the ruleset counts, not other runs on the commit). The update is a bot push, so GitHub holds the pull request's CI run as `action_required`; the queue approves that run through the API with the workflow token, no extra secret. If it cannot approve, the PR leaves the queue with that reason; then update the branch yourself (`PUT /pulls/{n}/update-branch` with your credentials), wait for green, and requeue. The pull request title is the commit title. It then starts CI and the release PR update on main.
- A dry run (Actions, Merge queue, Run workflow, `dry_run` and `gate_pr`) reports a pull request's gate without changing anything. It runs when a label is added, after CI runs, every 10 minutes, or by hand (Actions, Merge queue, Run workflow).

A comment starting "left the queue:" means the label was removed and the PR was skipped: a conflict with main, a failed or timed-out check (named), a held CI run it could not approve, a fork PR, or a refused merge. Fix it and add the label again.

To pull a PR out, remove the `queue` label. Do this before pushing to its branch.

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
3. builds the image with `VERSION` set to the tag and checks `homedashboard version` says it, and reports the tarball's sha256 as an output of the `image` job,
4. and only when all of that is green, downloads the artifact by its id, checks the tarball against that output (not against a file in the artifact), then pushes `ghcr.io/coltoneshaw/homedashboard:vX.Y.Z` and publishes the release with the image's digest in its notes.

A failed run publishes nothing. Fix the cause on main through a pull request; the next release pull request carries it.

## 4. Deploy

Only a published release is deployed, by its tag or the digest in its notes, never a branch or a checkout. There is no staging or production yet, so release.yml has no deploy job, only a marked placeholder where one goes.

## Release path hardening

- Every action in `release.yml` and `release-please.yml` is pinned to a commit SHA with its version in a comment. Dependabot keeps them current; check the SHA belongs to the tag when it bumps one.
- `release-please.yml` only runs in `coltoneshaw/homedashboard`, and only once `RELEASE_APP_CLIENT_ID` is set. The App's key is read by that one step.
- The App can create tags, so a tag ruleset on `v*` (only the App may create, nobody may update or delete) is what stops anyone else starting `release.yml`. That setting is the owner's to make.

## Rules for agents

- Merge a pull request, the release pull request included, only when a person asked for it in the task.
- Never push to main, and never push, move or delete a `v*` tag.
- Never skip or weaken a failing check to get a release out.
- Changes to the workflows or this path need the owner's approval.
