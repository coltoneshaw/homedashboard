# homedashboard

The family's home dashboard: a wall screen in the living room, the same thing on phones and laptops, and an Admin for the parents. A Go API and a React UI shipped as one binary, with Postgres behind it.

New household? `docs/onboarding.md` goes from install to a working wall, one picture per step.

Product documents are under `docs/`: what it has to do (`requirements.md`), how the family uses it (`how-we-use-it.md`), the plan (`plan.md`) and the approved designs (`design/`). To run the wall on a screen (a Raspberry Pi, a tablet), see `docs/kiosk.md`.

## Stack

| Layer | Choice |
|---|---|
| Backend | Go (pinned by go.mod's `toolchain` line), `net/http` + huma v2 for typed routes, validation and OpenAPI |
| Database | Postgres 19, pgx v5, goose migrations embedded in the binary |
| Contract | `internal/wire` Go structs generate `web/src/lib/wire.ts` with tygo; CI fails when it is stale |
| Live updates | Server-sent events at `/api/v1/events`; a change on one screen shows on every other |
| Frontend | React 19 + React Compiler, Mantine 9, TanStack Query, React Router, Vite 8 |
| Frontend tooling | yarn 4 (Berry, via corepack), TypeScript 6.0 strict+, ESLint strict type-checked, oxfmt, knip, vitest, Playwright |
| Go tooling | golangci-lint v2 (curated strict set, gofumpt, goimports), air, gotestsum, govulncheck, all pinned in `./.tools` |
| Container | Multi-stage, digest-pinned bases, distroless nonroot runtime, self-healthcheck |

## Getting started

Prerequisites: Go, Node 26 with corepack (`npm install -g corepack`), Docker.

```bash
make db-up        # Postgres on 127.0.0.1:5440
make ui-install   # frontend dependencies
make migrate      # create the schema in the dev database
make seed         # the sample family; prints an enroll link and four PINs
make dev          # air (Go, on LISTEN_ADDR) and Vite (on VITE_PORT) with hot reload
```

`make seed` ends with something like this:

```
Open this on the wall to enroll it as "Living room wall":
  http://localhost:5173/enroll#hdd_...

Sample PINs, to change in Admin:
  Alex  1234
  Jo  4321
  Fi  2580
  Wren  1357
```

Open that link in a browser. It enrolls the browser as the wall and lands on Today. Admin is at `/admin` and opens with a parent's PIN.

The link is for `make dev`, where the browser talks to Vite. To use the binary alone (`make build`, then `make run`), open the same link on the Go server's address instead: the part after the `#` is the same.

The OpenAPI document is at `/api/v1/openapi.json`.

### How a browser gets in

Nothing is shown to a browser the household has not enrolled.

1. **A device.** A parent adds a screen in Admin, under Devices and settings, and opens its link (or scans its QR code) on that screen. That sets a long-lived cookie. A device is a `wall` (the shared screen: it goes back to Today by itself) or a `browser` (a phone or laptop: it stays where it is).
2. **A PIN.** On an enrolled device a person unlocks what is theirs with a 4 to 8 digit PIN. A parent's PIN opens Admin. Five wrong tries lock that person out on that device for five minutes, doubling each time. A PIN session ends after five minutes without a touch, and after thirty whatever happens.
3. **A parent's PIN is theirs alone.** Another parent cannot set, change or remove it, or change that parent's role or sign-in name: Admin says "Only {name} can change this." A forgotten one is reset on the host with `homedashboard pin reset <name>`.

### Starting from nothing

An empty database has no parent to sign in as and no screen to sign in on. There are two ways in.

**The setup code.** While no screen is enrolled, the server prints one line to its own stderr, at start and again each hour as the old code lapses:

```
Setup code: K7QM-3XPD-HR4T. Works once, for the next hour. Open https://dashboard.example and choose "First time?".
```

In a container that line is the boot log (`docker compose logs app`, or `kubectl logs` under Kubernetes); run as a binary it is the terminal. Open the address in a browser, choose "First time?" and type the code. On a fresh install you then name yourself and pick a PIN, which makes the first parent; if a parent with a PIN already exists, or every screen was removed later, you type that parent's PIN instead. The browser becomes a screen and you land signed in, ready to add the others in Admin.

The code is made by the binary and kept in the database as a hash only (the code itself is never stored). It is never written to a log handler, an error or a response, so the one line above is the only place it exists. It works once and for an hour; a restart prints a new one and kills the old (with several copies, the copy that starts leading the jobs does so). It cannot exist while any screen is enrolled, and one printed before a screen was added is refused afterward. Guessing is limited to 5 wrong codes per address in 15 minutes, 20 wrong codes in all kill the code until the next one is printed, and so do 5 wrong parent PINs.

**Two commands on the host** make the first parent and screen without a code:

```bash
homedashboard parent add Sam               # asks for the PIN; or --pin 2468
homedashboard device add "Living room wall"   # prints the enroll link; --kind browser for a phone
```

In development, run them through the dev database with `go run ./cmd/homedashboard parent add Sam` (with `DATABASE_URL` and `PUBLIC_URL` set as the Makefile sets them), or just use `make seed`.

## The gate

```bash
make check
```

This is what CI runs and what has to pass before a push. It runs, in order: Go formatting, `go vet`, golangci-lint, the generated-types check, the Kubernetes manifests (`make k8s-check`: kustomize build, then kubeconform, strict, against the schemas in `deploy/k8s/schemas`, with no download), Go tests with the race detector against a real Postgres (including a migration round trip down to zero and back with rows in the tables), then frontend formatting, ESLint with zero warnings, `tsc`, vitest, knip, and the production build. CI calls the same Make targets, so tool versions live only in the Makefile.

`make test` runs on a Postgres of its own, never the dev database: the compose service `test-db`, which `make test` starts when it is not running (`make test-db-up`). Without `WORKER` it is one server every checkout shares, on 127.0.0.1:5450; with `WORKER=N` it is that worker's own, on 5460+N (see Working side by side). It keeps everything in memory, so a crash or a restart loses only test databases. Each test clones a migrated baseline into a database of its own and drops it when it ends; a run sweeps away the ones a killed run left behind (older than two hours, nobody connected). The tests refuse any server whose `cluster_name` is not exactly the test server's they were told to use (`TEST_DB_CLUSTER`, `homedashboard-test` when unset), so a stray `TEST_DATABASE_URL` cannot point them at real data or at another worker's server. To run `go test` by hand: `export TEST_DATABASE_URL=postgres://homedashboard:homedashboard@127.0.0.1:5450/postgres?sslmode=disable`, and as a worker also `TEST_DB_CLUSTER`, both as `make ports` shows them. Database tests fail, rather than skip, when the server is missing: a skipped suite reports green for tests that never ran.

`make ui-e2e` is the browser test and is not part of the gate. It builds the binary, makes an empty scratch database, starts the server on a port of its own, and then does what a new household does: `parent add`, `device add`, open the enroll link, see the wall, unlock Admin with the PIN. It changes nothing in the dev database.

## Common tasks

| Task | Command |
|---|---|
| List every target | `make help` |
| Sample data again, from scratch | `make seed SEED_ARGS="--reset"` (add `--theme everyday` to force the plain theme; make adds `--database` with the dev database's name). Restart the dev server after it: the reset rebuilds the schema under the running server |
| Add a migration | create `internal/store/migrations/000NN_name.sql` with `-- +goose Up` / `-- +goose Down`, then `make migrate` |
| Rebuild the dev database | `make db-recreate` (drops and recreates `DEV_DB` only, then migrates) |
| Change an API shape | edit `internal/wire`, then `make types` and commit `web/src/lib/wire.ts` |
| Format everything | `make fmt ui-fmt` |
| Vulnerability scan | `make vuln` |
| Build binaries | `make build` (frontend embedded) or `make build-linux` |
| Build the image | `make docker-build` |
| Run the deployable stack | `make docker-run` (app + Postgres from `deploy/compose.yml`), `make docker-down` to remove it |
| Browser test | `make ui-e2e` (`E2E_VERBOSE=1` shows the server's log) |
| Layout report | `make dev LAYOUT_DAY=yes`, then `make ui-layout-report` (`LAYOUT_PAGES=/today,/money` for some pages). Both stand at the layout day, the seed's Monday at 07:30, the moment the browser guard uses |
| A worker's server at a named day | `make dev WORKER=N DEV_NOW=2027-01-03T09:00` (also `seed`, `run`, `dev-backend`), read in the seed household's zone. Refused without `WORKER` |
| Screenshots at a fixed moment | run the server with `APP_ENV=dev CLOCK_FIXED=2026-12-14T10:05:00-06:00` |

## Commands

```
homedashboard                 serve (the default)
homedashboard healthcheck     exit 0 when the local server answers /healthz
homedashboard version         print the build version

homedashboard seed [--reset --database <name>] [--theme everyday]  fill an empty database with the sample family
homedashboard device add <name> [--kind wall|browser]   add a screen and print its enroll link
homedashboard parent add <name> [--pin 1234]            add a parent (asks for the PIN when not given)
homedashboard pin reset <name> [--pin 1234]             give someone a new PIN and clear their lockouts
homedashboard away off                                  turn away mode off, when no parent can do it on a phone or at the wall
homedashboard seal check                                open every sealed row with INTEGRATIONS_SEAL_KEY and print counts

homedashboard-migrate up | down | down-to N | status
```

The second group talks straight to the database (`DATABASE_URL`) and needs no running server. They exist because the runtime image has no shell, and because an empty database has nobody to sign in as. `seed` refuses a database that already has people unless `--reset`, which rolls every migration down and up first. A reset names the database it empties: `--database` must equal the connected database's own name, exactly, or it refuses before touching anything and says which database it is on, how many people it holds and the command that would empty it.

`seal check` proves a restored copy opens with the seal key kept beside it. It reads every sealed row (typed keys, connected accounts, phones) with `INTEGRATIONS_SEAL_KEY` and prints one line per table, such as `integration_accounts: 2 opened, 0 failed`. It exits non-zero when the key is missing or any row fails. It only reads, calls nothing outside the database, starts no server and no job, and never prints a value or the key. Point `DATABASE_URL` at the restored copy, not at the household's database.

## Configuration

Environment only, read in `internal/config`:

| Variable | Default | Meaning |
|---|---|---|
| `DATABASE_URL` | (required) | Postgres DSN. A direct connection: not through a transaction-mode pooler (PgBouncer and the like), because the server holds session connections of its own for locks and listening, and a pooler breaks both. The server's pool holds as many connections as the machine has CPUs, at least 4, unless the DSN says otherwise: add `&pool_max_conns=10` (a household's box needs about that many; a server needs a few at once, so not below 4). The Makefile's dev servers and the browser tests already use 10. Several copies multiply it, and a screen mid-guess holds one more connection outside the pool |
| `LISTEN_ADDR` | `127.0.0.1:8080` (`0.0.0.0:8080` in the image) | HTTP bind address |
| `PUBLIC_URL` | `http://` + the listen address | The address people type to reach the app. Enroll links and QR codes are built from it, and a browser's writes are accepted from it, so behind a proxy it must be the proxy's address |
| `COOKIE_SECURE` | `false` | `true` once the app is served over HTTPS, so the cookies are `Secure` |
| `LOG_FORMAT` | `text` (`json` in the image) | `text` or `json` |
| `MIGRATE_ON_START` | `false` (`true` in `deploy/compose.yml`) | Apply pending migrations before serving |
| `WAIT_FOR_MIGRATIONS` | `false` (`true` under `make dev`) | Wait for pending migrations to be applied instead of refusing to start |
| `PIN_IDLE_TIMEOUT` | `5m` | A PIN session nobody has touched ends after this |
| `PIN_MAX_AGE` | `30m` | A kid's PIN session ends after this whatever happens; a parent's lasts 2 hours (`auth.ParentPinMaxAge`) |
| `DRAIN_DELAY` | `0` | How long readiness answers 503 after SIGTERM before the listener closes, from `0` to `1m`. Behind an orchestrator or load balancer, set it long enough for the probe to fail and traffic to move (the Kubernetes manifests set `5s`) |
| `SHUTDOWN_TIMEOUT` | `15s` | How long requests in flight get to finish after SIGTERM, from `1s` to `5m`. Readiness answers 503 for `DRAIN_DELAY` first, so keep the stop grace period (`stop_grace_period`, `terminationGracePeriodSeconds`) above both |
| `APP_ENV` | `production` | `production`, `dev` or `test`. Only `dev` and `test` accept `CLOCK_FIXED` |
| `CLOCK_FIXED` | (unset) | An RFC 3339 instant the server's clock is stopped at. Development and screenshots only; refused when `APP_ENV` is `production` |
| `AUTH_SSO_ENABLED` | `false` | Honor the sign-in proxy's headers (see below) |
| `AUTH_TRUSTED_PROXIES` | (unset) | Comma-separated addresses or CIDRs a reverse proxy connects from. Only a connection from one of them has its `X-Forwarded-For` read; with it unset the app always sees the proxy's address as the client. `0.0.0.0/0` and `::/0` are refused. Needed for SSO and for any proxy (see "Behind a reverse proxy") |
| `AUTH_SSO_PROXY_SECRET` | (unset) | The secret the proxy adds on the signed-in route; at least 32 characters |
| `AUTH_SSO_SECRET_HEADER` | `X-HD-Proxy-Secret` | The header that carries the secret |
| `AUTH_SSO_USER_HEADER` | `X-authentik-username` | The header that carries the username |
| `AUTH_SSO_GROUPS_HEADER` | `X-authentik-groups` | The header that carries the groups, separated by `\|` |
| `AUTH_SSO_PARENT_GROUP` | `dashboard-parents` | Members of this group are parents |
| `INTEGRATION_<KEY>_<NAME>` | none | A secret for an outside system: `INTEGRATION_HOME_ASSISTANT_TOKEN`. Admin, under Integrations, names the ones a module needs and has not been given. Secrets are only ever read from here (`docs/integrations.md`) |
| `INTEGRATIONS_SEAL_KEY` | none | The key the permission a parent gives with OAuth (Google, YNAB), and every key a parent types in Admin, is sealed with before it is kept: 32 random bytes in base64, `openssl rand -base64 32`. Without it those cannot be connected or typed. Changing it means everyone connects again and every typed key is typed again |

With `MIGRATE_ON_START=false` the server refuses to start against a schema with pending migrations, naming the fix, instead of failing later in whatever query first touches a missing column.

The household's own settings (timezone, the weekly reset day, dinner time, how long a screen waits before it goes home) are not environment: they are in Admin, under Devices and settings.

Make variables for development, set once in the shell or on the command line:

| Variable | Default | Meaning |
|---|---|---|
| `WORKER` | (unset) | `1` to `9`: a worker's own slot, in any checkout. Sets every default below to the worker's own and refuses the household's database and ports (see Working side by side) |
| `HOUSEHOLD_OK` | (unset) | `yes`, on the command line only: lets `db-recreate`, `migrate-down` and `seed --reset` run on the household's database (or with a `DATABASE_URL` from outside) without `WORKER`. Ignored with `WORKER` |
| `DEV_DB` | `homedashboard`; in a worktree `homedashboard_<folder>`; with `WORKER` `homedashboard_w<N>` | The database `migrate`, `seed`, `dev`, `run`, `psql`, `db-create` and `db-recreate` use |
| `LISTEN_ADDR` | `127.0.0.1:8080`; in a worktree `8100` + its slot; with `WORKER` `8400` + N | Where the Go server binds under `dev`, `dev-backend` and `run` |
| `VITE_PORT` | `5173`; in a worktree `5200` + its slot; with `WORKER` `5400` + N | The Vite dev server's port: the one to open under `make dev` |
| `DEV_PUBLIC_URL` | `http://localhost:$VITE_PORT` | `PUBLIC_URL` for `dev`, `dev-backend` and `seed`, so enroll links point at Vite |
| `DB_PORT` | `5440` | The dev Postgres port on the host |
| `TEST_DB_PORT` | `5450`; with `WORKER` `5460` + N | The test Postgres port on the host: the shared one, or the worker's own |
| `TEST_DB_CLUSTER` | `homedashboard-test`; with `WORKER` `homedashboard-test-w<N>` | The test server's `cluster_name`. The tests refuse a server whose name is not exactly this, and it must be `homedashboard-test` or start with `homedashboard-test-` |
| `E2E_DB`, `E2E_ADDR` | `$DEV_DB_e2e`, the `LISTEN_ADDR` port + 1000 | The browser test's scratch database and server address |

## Working side by side

Several checkouts (git worktrees) can be worked on at once on one machine. They share one dev Postgres container and, unless they set `WORKER`, one test Postgres container, and nothing else: each has its own dev database, server port and Vite port, and each test its own database.

Nothing has to be set: the main checkout has the household's database and ports, and a worktree has a database named for its folder and ports from a slot its folder name hashes to, the same every time. `make ports` shows them; exporting `DEV_DB`, `LISTEN_ADDR` or `VITE_PORT` still wins.

```bash
git worktree add ../homedashboard-p3 -b p3 f0
cd ../homedashboard-p3
make tools ui-install                      # ./.tools and web/node_modules are per checkout
make ports                                 # homedashboard_homedashboard_p3, 127.0.0.1:81xx, 52xx
make db-up db-create migrate seed          # finds the shared container; creates only this checkout's database
make dev
```

- `make dev`, `dev-backend`, `dev-frontend` and `run` refuse to start on a port something already listens on (two folders can hash to one slot), and say which.
- `make db-list` shows every database on the dev Postgres; `make db-drop DB=<name>` drops one. A database there lasts until it is dropped, so it is also the place for one a test or a screen should keep for a while. The household's `homedashboard` is never dropped by `db-drop`.
- `make db-up` from any checkout starts or finds the same container (the compose project is named).
- **Never** run `make db-down` or `make db-reset` while someone else is working: they take the dev database away from every checkout. With `WORKER` set they refuse. `make db-create` and `make db-recreate` touch `DEV_DB` only.
- `make check` uses no dev database: tests make their own databases on the test Postgres (the shared one, or a worker's own), so gates in different checkouts never collide. **Never** run `make test-db-down` without `WORKER` while another checkout is testing: it stops the shared test server and fails their run. `make ui-e2e` derives its port and database from the checkout's, so those do not collide either.
- When a checkout is finished with, take its database and its directory away: `make db-drop DB=homedashboard_homedashboard_p3`, then `git worktree remove ../homedashboard-p3` from the main checkout.
- A checkout's dev database holds only the migrations that checkout has. After merging a lower-numbered migration into a database that already has a higher one, run `make db-recreate`.

### Workers

A worker (a person or an agent working beside others) picks a slot with one variable, `WORKER=1` to `9`, exported once in its shell or given to each `make`. It gives the worker its own dev database, server, Vite and browser test ports, and its own test server, in ranges no hashed worktree slot reaches. It works the same in any checkout, the main one included: with `WORKER` set the checkout is never treated as the main one.

| | No `WORKER` | `WORKER=N` |
|---|---|---|
| Dev database | `homedashboard` (main) or `homedashboard_<folder>` | `homedashboard_w<N>` |
| Server | 8080 (main) or 8100 + slot | 8400 + N |
| Vite | 5173 (main) or 5200 + slot | 5400 + N |
| Browser test | the server's port + 1000 | 9400 + N |
| Browser test, evening server (the Today journey's 19:30) | the browser test's port + 100 | 9500 + N |
| Test server | compose project `homedashboard-test` on 5450, shared | `homedashboard-test-w<N>` on 5460 + N, the worker's own |

```bash
export WORKER=2
make ports                                 # homedashboard_w2, 127.0.0.1:8402, 5402, test server on 5462
make db-up db-create migrate seed
make test                                  # starts homedashboard-test-w2 if it is not running
make dev                                   # open http://localhost:5402
make test-db-down                          # stops homedashboard-test-w2 only
```

- Exporting `DEV_DB`, `LISTEN_ADDR`, `VITE_PORT`, `TEST_DB_PORT` or `TEST_DB_CLUSTER` still wins over what `WORKER` gives, within the checks below. `DATABASE_URL`, `APP` and `TEST_DB_PROJECT` do not: with `WORKER` set, make builds `DATABASE_URL` from `DEV_DB` itself, and refuses to run at all, whatever the target, when `DATABASE_URL` is set from outside to anything else, or `APP` or `TEST_DB_PROJECT` is set from outside.
- With `WORKER` set, make refuses to run at all under `-i` or `--ignore-errors`, or with `i` in `MAKEFLAGS`, since a failed check would be ignored.
- With `WORKER` set, `dev`, `dev-backend`, `dev-frontend`, `run`, `seed`, `migrate`, `migrate-down`, `migrate-status`, `psql`, `db-create`, `db-recreate` and `ui-e2e` refuse to start when `DEV_DB` is the household's `homedashboard`, `postgres` or a template, or is not a lower-case identifier of at most 63 characters; when `LISTEN_ADDR` is not a host, a colon and a port, or is on 8080; when `VITE_PORT` is not a port, or is 5173; when `E2E_ADDR` is set and is not a host and a port, or is on 8080 or 5173; or when `DB_PORT` is not a port. A port is 1 to 5 digits with no leading zero, so `08080` is refused too. The server and Vite fall back to 8080 and 5173 on an empty or unusable value, which is why those are checked.
- With `WORKER` set, `db-down` and `db-reset` refuse: the dev Postgres is shared by every checkout and worker, so a worker never stops or resets it. For a fresh database of its own a worker runs `make db-recreate`, which drops and recreates its `DEV_DB` only.
- `make ui-e2e`, with or without `WORKER`, refuses an `E2E_DB` that is `homedashboard`, `postgres`, a template, equal to `DEV_DB` or not a lower-case identifier; an `E2E_ADDR` that is not a host and a port (the test server would fall back to 8080); and a set `E2E_BASE_URL`, which would run the browser test against that server instead of its own. Playwright is also started without `E2E_BASE_URL` in its environment. `make db-create` and `make db-recreate`, with or without `WORKER`, refuse a `DEV_DB` that is not a lower-case identifier, or is `postgres` or a template.
- The checks are make functions, not shell commands, and each is written into the recipe of every target it protects as well as into `worker-guard` and `e2e-guard`. Make works out a whole recipe before it runs its first line, so a refusal stops make before the command is run or printed: under `make -n`, `-k`, `-j` and `-o worker-guard` alike. A value reaches a shell only after it has passed. Without `-j` or `-o` a refusal comes before anything is built, started, created or dropped; under `-j`, or with a guard skipped by `-o`, a build, `db-up` or a tool install may run before it, but nothing is created, dropped or migrated.
- Make itself expands `$(...)` in any value given on the command line or in the environment, `$(shell ...)` included and under `make -n` too, before any check sees it. `DEV_DB='x$(printf hi)'` reaches the checks as `x` and is accepted. Do not put `$` in a value.
- Anything other than one number from 1 to 9 is refused with a message; an empty `WORKER` is the same as unset.
- A worker's test server stays up until it is stopped. `make test-db-down` with `WORKER` set stops that worker's and no other: not another worker's, not the shared one.
- Two workers in one checkout still share its `bin/`, `tmp/`, `.tools`, `web/node_modules` and generated files; a worker with its own worktree shares none of them.

Without `WORKER`, `make db-recreate`, `make migrate-down` and `make seed` with `--reset` in `SEED_ARGS` refuse when `DEV_DB` is the household's `homedashboard` (the main checkout's default, or `DEV_DB=homedashboard` anywhere), and when `DATABASE_URL` is set from outside make (the environment or the command line), because `migrate-down` and `seed` connect to it rather than to `DEV_DB`. The check is a make function in each recipe, so `-n`, `-k`, `-j` and `-o` do not get round it. The household's owner has one deliberate way through: `HOUSEHOLD_OK=yes` on the command line (not the environment; the guard's own functions are defined with `override`, so nothing from the environment or a makefile redefines them; a guarded target is refused too when make's starting environment has a variable assignment (a word with `=` in it, or anything after `--`), a backslash, an `--eval`, or the environment-overrides flag (`-e`) in `MAKEFLAGS` or `GNUMAKEFLAGS`, or a non-empty `MAKEFILES`, whatever `MAKELEVEL` says; that read of the environment runs once, in `/bin/sh` with an absolute `grep` in the C locale (`LC_ALL=C`), so bash's or make's own shell settings, `PATH` and the locale in the environment cannot silence it; plain flags like `-k` or `-j4` are fine), for example `make migrate-down HOUSEHOLD_OK=yes`. `TEST_DB_PROJECT` is never taken from outside, with or without `WORKER`. This guard is there to catch accidents, not someone set on getting round it.

What `WORKER` does not guard, on purpose or for now:

- **Internal make variables set on the command line.** `DEV_VITE_ENV`, `DEV_SERVER_ENV`, `DEV_LOOP_ENV`, `E2E_DATABASE_URL`, `DB_ADMIN`, `TEST_DB` and the like are how the Makefile hands values to its recipes; overriding one (for example `make dev-frontend DEV_VITE_ENV="VITE_PORT=5173 ..."`) bypasses the checks, which look at `DEV_DB`, `DB_PORT`, `LISTEN_ADDR`, `VITE_PORT`, `E2E_DB`, `E2E_ADDR` and `E2E_BASE_URL`. So does a `-f` or `--eval` that adds make text of its own. Guarding every internal variable is not worth what it costs; do not override them.
- **`SEED_ARGS`.** It is passed to `seed` as typed, into the shell command. It reaches only the worker's own `DEV_DB`.
- **`docker-run` and `docker-down`.** They run and delete the deploy stack from `deploy/compose.yml` (its own compose project and volume, published on `APP_PORT`, 8080 by default), not the dev database. They are for trying the image, not for development, and a worker has no reason to run them.
- **`db-drop`.** It is not behind the worker guard, but it never drops `homedashboard`, `postgres` or the templates, with or without `WORKER`, and refuses a `DB` that is not a lower-case identifier. It does drop any other database it is named, another checkout's or worker's included.
- **`MAKEFLAGS` without `/proc`.** The refusal of a variable assignment, backslash, `--eval`, `-e` or `MAKEFILES` in the environment reads make's starting environment from `/proc`, so it works on Linux only. Elsewhere that refusal does not fire.
- **Another checkout's database by name.** A worker that sets `DEV_DB` or `E2E_DB` to another checkout's or worker's database is not stopped; only the household's name is.
- **Docker's and Postgres's own environment.** `COMPOSE_*`, `DOCKER_HOST` and the like are read by `docker compose` and not checked.
- **`DATABASE_URL` without `WORKER`.** Unset, a `DATABASE_URL` from outside still wins for the targets that are not listed in the next section, as it always has.
- **`LISTEN_ADDR` on 0.0.0.0.** A worker can bind its dev server to every interface with `LISTEN_ADDR=0.0.0.0:84NN`; that exposes only its own sample data, on its own port.
- **Anything outside make.** `docker compose`, `psql` or `dropdb` typed by hand do not see `WORKER`.

## Running with the mocks

To run the dashboard with no YNAB or Google account, serve the stand-ins and point the server at them. Both hold made-up data only (Alex, Jo, Fi and Wren), and nothing in them reaches the internet.

```bash
make mock                                  # the stand-in YNAB and Google Calendar, on MOCK_ADDR (make ports shows it)
make run MOCK_YNAB=yes MOCK_GOOGLE=yes     # in another shell: the server, rerouted to them
```

`MOCK_<NAME>=yes` sets `MOCK_<NAME>_URL` for the server, one for each name in the Makefile's `MOCK_STANDINS` (YNAB, GOOGLE, IMMICH, SEERR, MEALIE, HOME_ASSISTANT, SPEECH, HEAR, STRAVA); `dev` and `dev-backend` take them too. Each is off unless set, and any can be used alone: `make mock-ynab` and `make mock-google` serve one. Then sign in as a parent and connect under Admin, Integrations: the stand-in's own sign-in page sends the browser straight back, and for Google asks whether you are Alex or Jo. A server with a variable set uses fixed made-up client ids and secrets, never the environment's, and refuses to start over a database that holds a real connection to that system. A connection made against a stand-in is never sent to the real system. `docs/integrations.md` has the rest.

The stand-in Immich (`MOCK_IMMICH_URL`) has three albums, so Admin's album picker has a list and a fit can be judged: Dashboard (nine pictures, evenly wide, tall and square), Nothing yet (none) and Weekend away (five, four of them portrait).

The real accounts, with the real ids and secrets, live only on the deployed build. The staging build runs on these stand-ins and never holds a real account. A development database never holds one.

## Browsers

The wall is a web app and runs on old tablets as well as the Pi and the touch panel. It runs on Safari 14.1 (iPadOS 14.5) and Chrome 85 or newer, and looks its best on Safari 16.4 and Chrome 111. Between those, a few layouts that size themselves to their tile and a few colors fall back to plainer ones. An iPad stuck on iPadOS 12 or 13, and any browser older than the floor, shows "This browser is too old to show the wall." from `web/index.html` and `web/public/fallback.js` instead of a blank page.

What sets the floor: the build's syntax (class fields and `??=`, Safari 14.1 and Chrome 85) and `web/src/lib/polyfills.ts`, which adds `toSorted`, `toReversed`, `toSpliced`, `findLast`, `findLastIndex`, `at` and `Object.hasOwn` where the browser lacks them. Before using another built-in newer than that floor, add it there with a test, or leave it out. These versions come from browser version tables, not from a test on an old device.

## Deploying

The deployment is Docker Compose: the app and Postgres on one host, from the published image. One replica; the manifests of a cluster stay at one too, as the owner's choice. This path is the one `make compose-smoke` walks (see the end of this section), in the same order, so the two tell the same story. Only a published release is deployed, never a branch, `latest` or a checkout.

`docs/install.md` is the same path as one page from start to finish, with first setup, sign-in, services, backups and upgrades.

### What you need

- A host with Docker and the Compose plugin (`docker compose version` prints a version).
- `openssl`, to make the seal key.
- A way to type `https://` addresses: a reverse proxy that ends TLS, if the app is reached by name, or the stack's own https front door ("https (optional)" below). On the home network alone, plain `http://` and `COOKIE_SECURE=false` work, except Talk's microphone on a phone, which needs https.

Nothing else is installed. The image is distroless and has no shell, so everything it needs to do is a subcommand of its binary.

### 1. Get the stack file and fill in two env files

Take the compose file from the release you are deploying, `vX.Y.Z` below:

```bash
mkdir homedashboard && cd homedashboard
curl -fsSLO https://raw.githubusercontent.com/coltoneshaw/homedashboard/vX.Y.Z/deploy/compose.yml
```

Compose reads its own variables from `.env` beside the file. Make it readable only by you:

```bash
cat > .env <<EOF
IMAGE=ghcr.io/coltoneshaw/homedashboard:vX.Y.Z@sha256:...
POSTGRES_PASSWORD=$(openssl rand -hex 16)
PUBLIC_URL=https://dashboard.example.com
COOKIE_SECURE=true
EOF
chmod 600 .env
```

| Variable | What it is |
|---|---|
| `IMAGE` | The image by tag and digest. The tag is the release's name (`vX.Y.Z`); the digest (`sha256:...`) is in the release notes and is the authority |
| `POSTGRES_PASSWORD` | Required. The block above makes one; it stays in `.env`. The stack refuses to start without it |
| `PUBLIC_URL` | The address people type. Enroll links and the OAuth redirect addresses are built from it, and a write from any other origin is refused. Behind a proxy it is the proxy's address |
| `COOKIE_SECURE` | `true` once the app is served over https, so cookies are Secure. `false` (the default) for plain http |
| `APP_PORT` | The host port, 8080 by default |
| `AUTH_TRUSTED_PROXIES` | Empty by default. Set it when a reverse proxy is in front: see "Behind a reverse proxy" below |

The app's secrets go in a second file, `app.env`, so the list of connections can change without editing the compose file. Make the seal key and the file:

```bash
printf 'INTEGRATIONS_SEAL_KEY=%s\n' "$(openssl rand -base64 32)" > app.env
chmod 600 app.env
```

`INTEGRATIONS_SEAL_KEY` seals the refresh token a parent gives when they connect YNAB or Google, and every key a parent types in Admin. **It cannot be remade.** Lose it and every connection is made again and every typed key typed again; there is no rotation. Keep a copy in a password manager, apart from the database backup: a backup holds the sealed keys, and together with the seal key gives every one of them to whoever holds both. A key in the environment still wins over a typed one.

For a real connection, add its client id and secret to `app.env` as `INTEGRATION_<KEY>_<NAME>`, and register the redirect address with the system. The redirect is `PUBLIC_URL` plus the path below; Google accepts only `https` or `localhost`.

| Connection | Variables | Redirect address |
|---|---|---|
| YNAB | `INTEGRATION_YNAB_CLIENT_ID`, `INTEGRATION_YNAB_CLIENT_SECRET` | `https://dashboard.example.com/api/v1/integrations/ynab/authorize/callback` |
| Google Calendar | `INTEGRATION_GOOGLE_CALENDAR_CLIENT_ID`, `INTEGRATION_GOOGLE_CALENDAR_CLIENT_SECRET` | `https://dashboard.example.com/api/v1/integrations/google_calendar/authorize/callback` |

Seerr (Movies) needs no redirect. Add `INTEGRATION_SEERR_API_KEY` to `app.env`: it is Seerr's one administrator key (Seerr, Settings, General), so treat it as the strongest secret in the file. Then type Seerr's address in Admin, Integrations, Seerr. Posters come through Seerr's image proxy, which needs no sign-in; turning on Enable Image Caching in Seerr (Settings, General) only makes Seerr keep them.

Notices on phones need `INTEGRATION_WEBPUSH_VAPID_KEY` in `app.env` (`homedashboard push-key` prints a new one; it is kept nowhere else), `INTEGRATIONS_SEAL_KEY` and an https `PUBLIC_URL`. Changing the key means everyone turns notices on again on their phone.

`app.env` is optional: without a client id and secret the app starts and the connection shows "Needs setting up". Put it elsewhere with `APP_ENV_FILE` (relative to the compose file). `deploy/app.env.example` lists the names. Both files are git-ignored in a checkout and hold secrets: never commit them.

### 2. Start

```bash
docker compose pull app
docker compose up -d --no-build --wait
```

`--wait` returns once the database and the app both report healthy. The compose file also has a `build` section for building from a checkout (`up -d --build`); with `IMAGE` set and `--no-build` it never builds.

The schema is migrated on that start (`MIGRATE_ON_START=true` in the compose file), so a first boot and an upgrade need no separate step. `docker compose logs app` shows each migration applied.

### 3. First boot: the first parent

On a fresh database the server prints a setup code as one plain line in its log:

```bash
docker compose logs --no-log-prefix app | grep 'Setup code'
```

Open `PUBLIC_URL` on the first screen (the wall, or the laptop you are using), choose "First time?", enter the code, and set the first parent's name and PIN. The code works once and lapses after an hour; a fresh one is printed while no screen is set up, and a restart before that prints a new one and ends the old. Do this before anything else can reach the address: a log shipper keeps that line, so anyone who can read the logs within the hour could claim the household. Once a parent exists, a setup code also needs their PIN.

Instead of the code, from the command line (the PIN is asked for, so it never sits in a process list):

```bash
docker compose exec app /usr/local/bin/homedashboard parent add Sam
docker compose exec app /usr/local/bin/homedashboard device add "Living room wall"
```

### 4. Claim more screens

Open `PUBLIC_URL` on the next screen. It shows a short code. A parent signs in on a screen that is already set up, opens Admin, Devices, "Add a device", and types the code with a name for the screen. The new screen finishes by itself. Each screen is a browser with a PIN on top; the app is for the home network, and for phones away from home over a VPN. It is not for the public internet.

Connect YNAB and Google under Admin, Integrations (a parent signs in at the system's own page and is sent back).

### Upgrading

`docs/upgrading.md` lists any step a release needs beyond a new image. Read the sections between your version and the new one, then:

```bash
docker compose exec -T db pg_dump -U homedashboard -d homedashboard -Fc > before-upgrade.dump   # a backup first
# set IMAGE in .env to the new tag and digest
docker compose pull app
docker compose up -d --no-build --wait
```

The app is replaced and migrates on start, a few seconds down. Walls reconnect on their own.

### Rolling back

The server refuses to start when the database's schema is newer than the migrations its image carries, and the message names both versions. That holds with `MIGRATE_ON_START` on or off, so an old image never runs on tables it does not understand. If the release did not migrate (the notes say), set `IMAGE` in `.env` to the older tag and digest and run `docker compose up -d --no-build --wait`; leave `.env` naming the older release (it is what the next `up` reads), and change it again when the fixed release is ready. If it did, or the database must come back from a backup, `docs/ship.md` section 5 has the steps, rehearsed on a scratch copy first: restore a backup from before the upgrade (nothing written since is kept), or bring the schema down with the newer image's `homedashboard-migrate down-to N` (what was written since is kept). Those steps also write the older `IMAGE` into `.env` once the check passes, so a later plain `up` does not bring the bad release back.

### Backups

Everything is in the `pgdata` volume. The seal key is not: it is in `app.env`, so back that up too (see above). Back up and restore with two commands:

```bash
docker compose exec -T db pg_dump -U homedashboard -d homedashboard -Fc > homedashboard-$(date +%F).dump
```

Restoring is in `docs/ship.md` section 5, and it says to try it on a scratch copy first. A restore with `pg_restore --clean` drops every object in the database it is pointed at, so on the household's own database it replaces the data with the dump: never run it from memory. Copy the dump off the host. `docs/backups.md` runs it every night, copies it off the machine and proves a restore opens with the saved seal key, for Compose and for Kubernetes.

### Behind a reverse proxy

The stack's own https front door has its own steps ("https (optional)" below). For a proxy of yours: a proxy in front makes every request come from the proxy's address. Left alone, the app counts all of them as one client: the per-address rate limits are shared and the "another network" warning shows on every screen claim. Tell the app which addresses are proxies and it reads the client's address from `X-Forwarded-For` for requests that come from them, and for no one else. A request from any other address has the header ignored.

Set `AUTH_TRUSTED_PROXIES` in `.env` to the network the proxy connects to the app from, as the app sees it. In a Compose stack that is the Docker network's range. Find it with:

```bash
docker network inspect <project>_default --format '{{(index .IPAM.Config 0).Subnet}}'
```

```bash
AUTH_TRUSTED_PROXIES=172.18.0.0/16        # the placeholder: use your network's subnet
```

If the proxy is on the host rather than in the stack, it connects from the bridge's gateway address; trust that single address (`172.18.0.1`), not the whole subnet. Several ranges are comma-separated. A malformed range stops the app from starting, and so do `0.0.0.0/0` and `::/0`.

The proxy must set or append `X-Forwarded-For` (Traefik, nginx's `proxy_add_x_forwarded_for` and Caddy do). The app reads the list from the right and takes the first address that is not a trusted proxy, so a client cannot choose its own address by sending the header. Trust only proxies you run. Do not publish the app's port past the proxy: a request that reaches the port directly from a trusted range could say anything.

The proxy has to keep the real client address for any of this to work. If it sends its own or an internal address in `X-Forwarded-For`, the app cannot tell where a screen is, so the "another network" warning on a screen claim cannot be relied on: a claim from outside can read as the same network, and the per-address limits are shared by every client the proxy hides. The parent's confirm and the screen's description are what protect a claim. To get real addresses the proxy must keep them (for Kubernetes: `externalTrafficPolicy: Local` or PROXY protocol). This is advice, not a requirement.

A screen and a parent are on the same network, for the claim warning, when both addresses share a /24, or both are inside the same private block (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`), or share a /64 for IPv6.

### https (optional)

A household that already has its own https proxy in front needs no https file: set `AUTH_TRUSTED_PROXIES` to the proxy, `COOKIE_SECURE=true` and `PUBLIC_URL` to the https name. Opened by its https name, the page is already secure for the microphone.

**A load balancer on another machine.** If the household's load balancer runs on a different machine from the app, the hop between them crosses the home network. Two ways to set it up:

- **Encrypt the hop.** Turn the front door on as below and point the load balancer at it over https, on port 443 of the app's host. Trust the front door's root once on the load balancer. The app still sees only the front door, so `AUTH_TRUSTED_PROXIES` stays `10.247.83.10/32` (`HTTPS_PROXY_IP`). The front door must trust the load balancer in turn, or it drops the client address the load balancer sends: add its address to the global block at the top of `https/Caddyfile`, as `servers { trusted_proxies static 192.0.2.10/32 }` (the load balancer's own address, exactly).
- **Only a firewall.** Leave the front door off, publish the app's port and allow only the load balancer to reach it with a firewall rule on the app's host. That stops anyone else reaching the app directly, but the hop is plain http: anyone on the home network who can see that traffic can read it, cookies and PINs included. Then `AUTH_TRUSTED_PROXIES` is the load balancer's own address, as `192.0.2.10/32`.

Neither layout is proven in CI; the front door and a proxy on the same host are.

A browser gives the microphone, which Talk listens with, only to an `https://` page or to `http://localhost`. A phone or tablet needs https for Talk; everything else works on plain http. `deploy/compose.https.yml` is a front door for that: Caddy on the same host ends TLS on port 443 and passes every request to the app over its own compose network, `front`. Port 80 only redirects to https (and answers Let's Encrypt).

Get the front door's two files beside `compose.yml`, from the same release:

```bash
curl -fsSLO https://raw.githubusercontent.com/coltoneshaw/homedashboard/vX.Y.Z/deploy/compose.https.yml
mkdir -p https && curl -fsSL -o https/Caddyfile https://raw.githubusercontent.com/coltoneshaw/homedashboard/vX.Y.Z/deploy/https/Caddyfile
```

Including that file is the switch; there is no profile. Set these in `.env`:


```bash
COMPOSE_FILE=compose.yml:compose.https.yml   # turns https on for every docker compose command here
HTTPS_SITE=dashboard.home.arpa   # the address the screens type: a name, or the host's LAN address
HTTPS_TLS=internal               # or an email address for a public certificate
PUBLIC_URL=https://dashboard.home.arpa
COOKIE_SECURE=true
APP_PORT=127.0.0.1:8080          # the app's own port stays on the host, past the front door only
AUTH_TRUSTED_PROXIES=10.247.83.10/32    # required: the front door's own address, exactly
```

```bash
docker compose up -d
```

Every command stays the same: `up`, `pull`, `logs` and `down` read `COMPOSE_FILE` from `.env`. Do not pass `-f` with https on: a `-f` on the command line replaces `COMPOSE_FILE`, and Compose then leaves the front door out. The same holds for the optional services below: with https on, name only the profile, as in `docker compose --profile speech up -d`, and add Talk's hearing or reading to the same `COMPOSE_FILE` line (`compose.yml:compose.hear.yml:compose.read.yml:compose.https.yml`). Without the `COMPOSE_FILE` line there is no front door, no `front` network and no pinned subnet.

`PUBLIC_URL` must be exactly the https address, or the app refuses writes from it. Keep the app's own port off the network (`APP_PORT` on `127.0.0.1`, as above): a request that reaches it directly is not on https and skips the front door.

**The trust line is required.** Every request now comes from Caddy. Without `AUTH_TRUSTED_PROXIES`, the app ignores `X-Forwarded-For` and every phone has Caddy's address: the sign-in and screen-claim limits count the whole house as one address, and one wrong PIN slows everyone. The value is exactly `10.247.83.10/32`, the front door's fixed address (`HTTPS_PROXY_IP`), never a subnet: any address you trust may say who the client is. That address is outside the range Docker hands out on `front` and is not its gateway, so no other container can take it. The front door's network, `front`, has a pinned subnet, `10.247.83.0/24` by default. It sits outside the ranges Docker hands out on its own (`172.17` to `172.31` and `192.168`), but no range is safe everywhere: if it clashes with your home network, a VPN or a second stack on the same host, set `HTTPS_SUBNET`, `HTTPS_IP_RANGE` and `HTTPS_PROXY_IP` together, and the trust line with them. When the header arrives from an address the app does not trust, the app says so once in its log (`X-Forwarded-For came from a peer outside AUTH_TRUSTED_PROXIES`): seeing that line with https on means the trust line is missing or wrong.

**Which certificate.** `HTTPS_TLS=internal`, the default, is Caddy's own certificate authority. It works for a name only the house knows and for a bare LAN address (`HTTPS_SITE=192.168.x.y`), with nothing reaching the internet. Each phone, tablet and wall browser has to trust its root once. Copy it out of the stack:

```bash
docker compose cp https:/data/caddy/pki/authorities/local/root.crt ./home-root.crt
```

Copy only `root.crt`. Its key, `root.key`, stays in the volume.

| Device | Trust the root | Remove the root |
| --- | --- | --- |
| iPhone, iPad | Open the file, install the profile in Settings, then switch it on under General, About, Certificate Trust Settings | Settings, General, VPN and Device Management: the profile, Remove Profile |
| Android | Settings, Security, Encryption and credentials, Install a certificate, CA certificate | Settings, Security, Encryption and credentials, User credentials (or Trusted credentials, User): the root, Remove |
| Chromium (a wall) | Settings, Privacy and security, Security, Manage certificates, Authorities, Import | The same list: the root, Delete |
| macOS | Open the file in Keychain Access, then set it to Always Trust | Keychain Access: the root, Delete |
| Windows | Open the file, Install Certificate, Trusted Root Certification Authorities | `certmgr.msc`, Trusted Root Certification Authorities: the root, Delete |

The menus move between versions: check yours for the exact place.

**The root key.** Whoever has this key can pretend to be any website to every device that trusts it. It is in the `https-data` volume, which root and anyone in the `docker` group on the server can read. Keep that volume and every backup of it as secret as a password, and encrypt the backups. If the server or a backup is stolen, remove the root from every device, delete the volume (`docker volume rm homedashboard-deploy_https-data` with the stack down) so Caddy makes a new one, and trust the new root. The root lasts ten years; Caddy keeps the key on the server to renew the site certificates. Ways to expose less:

- Trust the root only on the walls, and leave phones on plain http (no Talk on a phone).
- Bring a certificate from an authority limited to the household's own names (a name-constrained authority), and point `HTTPS_TLS` at its files (`/certs/cert.pem /certs/key.pem`, mounted read-only in a compose override). Then no device trusts a root that could sign for any website.

**Public certificates.** An email address in `HTTPS_TLS` asks Let's Encrypt instead (path c). That needs a public name pointing at the host and ports 80 and 443 forwarded from the internet, which opens the dashboard to it; no device needs a root then. Only take it on purpose. HSTS stays off: a device that does not trust the root yet would have no way in. A household on path c may add it in the Caddyfile.

**Ports.** 443 and 80 are published on every address of the host, so the whole home network can reach them. Never forward them on the router unless you take path c on purpose. To publish on one address only, name it: `HTTPS_PORT=192.168.x.y:443` and `HTTPS_HTTP_PORT=192.168.x.y:80`. With a port other than 443 (`HTTPS_PORT=8443`), `PUBLIC_URL` names it (`https://dashboard.home.arpa:8443`) and port 80 redirects to it; `HTTPS_SITE` stays the name alone.

**Screens across the switch.** Keep the same host name and the screens stay enrolled: a browser sends a cookie to the same name over http and https. Move to a new name and every screen enrolls again. With the app on loopback (`APP_PORT=127.0.0.1:8080`) the old `http://` address stops answering, so every screen is moved to the `https://` address. (Browsers may one day keep http and https cookies apart; if so, every screen enrolls again once.)

What stays in the house: with `internal`, nothing leaves it; Caddy makes and renews its certificates itself. The wall's own browser can use the same address once it trusts the root, or the kiosk note in [docs/kiosk.md](docs/kiosk.md) section 2.

### Sign-in through Authentik (forward-auth)

The wall has no keyboard and signs in with its device cookie, so it cannot sit behind a login page. Phones and laptops can. Both reach the app through the same reverse proxy, which means the proxy's address alone proves nothing about who a request is from. The app therefore honors the proxy's identity headers only when all three hold:

1. `AUTH_SSO_ENABLED=true`;
2. the connection comes from an address in `AUTH_TRUSTED_PROXIES`;
3. the request carries `AUTH_SSO_SECRET_HEADER` with the value of `AUTH_SSO_PROXY_SECRET`.

The app refuses to start with SSO enabled and no trusted proxies, or a secret shorter than 32 characters.

On the proxy (Traefik with Authentik's forward-auth outpost is the intended setup) there are two routes to the same app:

| Route | Who uses it | What the proxy must do |
|---|---|---|
| Signed-in, for example `dashboard.example.com` | phones and laptops | Run forward-auth. Pass `X-authentik-username` and `X-authentik-groups` from Authentik. **Add** the secret header with the shared secret |
| Device, for example `wall.example.com`, or the LAN address | the wall, and any browser enrolled with a link | No forward-auth. **Strip** `X-authentik-*` and the secret header from the incoming request |

The stripping on the device route is not optional. Without it anyone who can reach that route can send `X-authentik-username: someone` themselves; with it, and the secret added only after forward-auth has passed, the headers can only have come from Authentik. Do not publish the app's port past the proxy.

A signed-in user is matched to a person by the "Sign-in name" set in Admin, under People. Members of `AUTH_SSO_PARENT_GROUP` are parents; anyone else takes the role of the person they are matched to, or a kid's when matched to nobody. A PIN still only works on an enrolled device, never over SSO alone. On an enrolled screen the sign-in says who, and the screen's kid lock and away mode still hold.

Use one `PUBLIC_URL`. A browser's cookies belong to the host it was enrolled on, so enroll each device on the route it will use.

### Mealie (optional)

Meals can read recipes from a Mealie server. The stack carries one, off by default: it only exists when you name its profile, so a household that does not want it gets no extra container or volume.

```bash
docker compose -f deploy/compose.yml --profile mealie up -d
```

Run it from the folder that holds `deploy/` (with the downloaded file, `-f compose.yml`). Use the same `--profile mealie` on every later `up`, `pull` and `down`; without it Compose leaves Mealie alone. The image is pinned by tag and digest and its data is the `mealie-data` volume (include it in your backups). The app reaches Mealie at `http://mealie:9000` over the compose network. Your browser reaches Mealie's own screens at `http://<host address>:9000`, or the port in `MEALIE_PORT` in `.env`. `.env` may also set `MEALIE_BASE_URL` (the address you open Mealie at, `http://localhost:9000` by default) and `MEALIE_TZ`. The port binds every interface of the host (`0.0.0.0`), like the app's own port, so any device on your home network can open it. Until you change the default login in step 1, any of them can sign in to Mealie as its administrator: do step 1 right after `up`. Sign-up is off (`ALLOW_SIGNUP` is `false`), so nobody can make an account of their own. Do not forward the port from your router. To keep it to the host itself, change the mapping in `compose.yml` to `"127.0.0.1:${MEALIE_PORT:-9000}:9000"` and reach Mealie over an SSH tunnel.

1. Open `http://<host address>:9000` (Mealie's own screens) and sign in with the login Mealie ships with: email `changeme@example.com`, password `MyPassword`. Change both at once under the user menu, Profile. Then make a user in the household that holds the recipes.
2. As that user, open the user menu, then Profile, then API Tokens. Name a token and copy it; Mealie shows it once.
3. In Admin, open Mealie under Integrations, type `http://mealie:9000` as the address and paste the token. Or put the token in `app.env` as `INTEGRATION_MEALIE_API_TOKEN` (see `app.env.example`) and restart the app; the environment wins over a typed key.

A Mealie you already run elsewhere works the same way: leave the profile off and type its address.

### Read to me (optional)

Read to me reads a sentence aloud on the wall. The voice is [Piper](https://github.com/OHF-Voice/piper1-gpl), an open-source speech engine that runs in your own house, so no sentence leaves it. The stack carries it, off by default: with its profile unnamed nothing is built, fetched or run.

```bash
docker compose -f deploy/compose.yml --profile speech up -d
```

Run it from the folder that holds `deploy/` (with the downloaded file, `-f compose.yml`) and use the same `--profile speech` on every later `up` and `down`.

**The first start builds it, which takes some minutes, and needs the network once.** There is no published image: Compose builds the service on your host from Piper's own Dockerfile, at one pinned release (v1.9.2, by its full commit), then a one-shot service fetches the voice into the `speech-data` volume. Run once in CI on 25 December 2026, on a clean GitHub-hosted Linux runner, the build of the speech image alone took 1 minute 37 seconds and made a 214 MB image; then `up` with the profile (the app's own build, the one-shot voice download into a 63 MB volume, and the wait until the database, the app and the service were all healthy) took 1 minute 49 seconds. The service's `/health` answered 200; a sentence of 42 characters came back as a 2.6 second WAV (16-bit mono, 22,050 Hz); with the service stopped the app answered 503 `speech_down`; and a quick run of requests in the same minute was answered 429 with Retry-After on its third request (the run does not count which request of the minute that was; the rule is six a minute for a screen). That was one run, not a promise for every box: the download size and the connection speed were not measured, and a slower host or connection takes longer. After that it starts at once and works with no network. To update Piper, change the pinned commit in `compose.yml` and run `up -d --build`.

Then, in Admin, switch on Read to me under Modules (it is off until a parent does) and open it under Integrations. The address is already `http://speech:5000`, and the voice is the one below. When the check passes, screens may show Read. No port is published and the service has no secret.

**The voice.** The default is `en_US-kristin-medium`, a single American English voice that is in the public domain (recorded for LibriVox; the voice card is at [huggingface.co/rhasspy/piper-voices](https://huggingface.co/rhasspy/piper-voices/blob/main/en/en_US/kristin/medium/MODEL_CARD)). Check a voice's license on its card before using it: some Piper voices are not open (the popular `lessac` voice is not, and the `ryan` voice is non-commercial). To use another, set `SPEECH_VOICE` in `.env` beside `compose.yml` to its name (the list is at [rhasspy/piper-voices](https://huggingface.co/rhasspy/piper-voices/tree/main)), type the same name in Read to me's settings in Admin, and run `docker compose -f deploy/compose.yml --profile speech up -d` again: the one-shot fetches the new voice and the service restarts on it.

Piper is GPL-3.0. The app only talks to it over HTTP, in a container of its own. A wall needs a working sound output and, on some browsers, a tap: see `docs/kiosk.md`, "Sound on a wall".

### Talk's hearing (optional)

Talk hears a spoken sentence on the home server. The hearing is [whisper.cpp](https://github.com/ggml-org/whisper.cpp) with its small English model (`base.en`), run in your own house, so the audio never leaves it. It is its own compose file, `deploy/compose.hear.yml`, off by default: without that file nothing is built, fetched or run, and no network is made for it. Get it beside `compose.yml`, with the folder it builds from, from the same release, and name it in `COMPOSE_FILE` in `.env`:

```bash
COMPOSE_FILE=compose.yml:compose.hear.yml   # with reading or https too, list each: compose.yml:compose.hear.yml:compose.read.yml:compose.https.yml
```

```bash
docker compose up -d
```

Every later `up`, `pull` and `down` reads the same line. Do not pass `-f`: it replaces `COMPOSE_FILE` and leaves the service out. With `speech` too, add `--profile speech`.

**The first start builds it, which takes some minutes, and needs the network once.** There is no published image: Compose builds `deploy/hear/Dockerfile` on your host from whisper.cpp at one pinned release (v1.9.6, by its full commit), and the model is fetched at a pinned revision and checked by its sha256, so a changed file fails the build. After that it starts at once and works with no network.

It holds the model in memory, under 300 MB, and is limited to 768 MB. It uses 4 threads; set `HEAR_THREADS` in `.env` beside `compose.yml` to change that (it is also its CPU limit). It runs read-only, as a non-root user, with no capabilities, on a network of its own that only the app joins, with no published port. Its logs are dropped, so no sentence is written anywhere. It decodes the WAV in memory and keeps no file.

Then, in Admin, open Hearing under Integrations and type `http://hear:8080` as the address. When the check passes, Talk can hear.

### Talk's reading (optional)

Talk reads a heard sentence as things to add with a small language model on the home server: [llama.cpp](https://github.com/ggml-org/llama.cpp)'s server (MIT) with Qwen2.5 7B Instruct (Apache 2.0, Q4_K_M), run in your own house, so the sentence never leaves it. Without it Talk places a sentence by its own rules. It is its own compose file, `deploy/compose.read.yml`, off by default: without that file nothing is built, fetched or run, and no network is made for it. Get it beside `compose.yml`, with the folder it builds from, from the same release, and name it in `COMPOSE_FILE` in `.env`:

```bash
COMPOSE_FILE=compose.yml:compose.read.yml   # with hearing or https too, list each: compose.yml:compose.hear.yml:compose.read.yml:compose.https.yml
```

```bash
docker compose up -d
```

Every later `up`, `pull` and `down` reads the same line. Do not pass `-f`: it replaces `COMPOSE_FILE` and leaves the service out. With `speech` too, add `--profile speech`.

**The first start builds it and needs the network once, to fetch about 4.7 GB.** Compose builds `deploy/read/Dockerfile` on your host: llama.cpp's own image, pinned by digest (build b13709, the one it was measured on), and the model's two files from Qwen's repository at a fixed commit, each checked by its sha256, so a changed file fails the build. The model is kept in the image. After that it starts with no network, and the app never fetches anything for it.

It needs about 4 GB of memory (the measured peak was 3.6 GB) and is limited to 5 GB. It uses 8 threads and reads a sentence in about 3 seconds; set `READ_THREADS` in `.env` beside `compose.yml` to change that (it is also its CPU limit; fewer threads read slower). A host with more free cores should set it higher, since Compose cannot read the host's cores: with 16 a sentence took about 6 to 7 seconds on a busy host, against 10 with 8. The first sentence after a restart can take longer, while the reader reads its instruction. It runs read-only, as a non-root user, with no capabilities, on a network of its own that only the app joins, with no published port. Its logs are dropped and it keeps no prompt on disk or in a cache, so no sentence is written anywhere.

Then, in Admin, open Reading under Integrations and type `http://read:8080` as the address. When the check passes, Talk reads with it.

### Trying it with the stand-ins

`deploy/compose.staging.yml` is an overlay that runs the app beside the stand-in YNAB and Google Calendar (`cmd/mock`, made-up data), so a build can be tried with no account and no client id or secret. The stand-ins are the `mock` target of the repository's Dockerfile and are not in the published image, so this needs a checkout (of the tag you want to try):

```bash
git clone --branch vX.Y.Z https://github.com/coltoneshaw/homedashboard.git && cd homedashboard
printf 'INTEGRATIONS_SEAL_KEY=%s\n' "$(openssl rand -base64 32)" > deploy/app.env
cat > deploy/.env <<EOF
POSTGRES_PASSWORD=$(openssl rand -hex 16)
PUBLIC_URL=https://staging.example.com
MOCK_PUBLIC_URL=https://staging-mock.example.com
EOF
chmod 600 deploy/app.env deploy/.env
docker compose -f deploy/compose.yml -f deploy/compose.staging.yml up -d --build --wait
```

Then follow steps 3 and 4 above, with `-f deploy/compose.yml -f deploy/compose.staging.yml` after `docker compose` in each command (compose reads `deploy/.env` for the password), for example `docker compose -f deploy/compose.yml -f deploy/compose.staging.yml logs --no-log-prefix app`. The overlay runs the stand-ins as the `mock` service, sets `MOCK_YNAB_URL` and `MOCK_GOOGLE_URL` on the app to `http://mock:8501` (the compose network) and publishes port 8501 on the host's loopback address (`MOCK_PORT` changes the port, `MOCK_BIND=0.0.0.0` the address).

Never give this build the real accounts: no real `INTEGRATION_<KEY>_*` secret in its environment or env file, and no database that holds a real YNAB or Google connection. It ignores the first and refuses the second, but the way to be sure is not to put them there. The stand-ins forget their tokens when they restart, so connect again after one.

A parent's browser is sent to the stand-in's own sign-in page, and it cannot reach `mock` on the compose network. `MOCK_PUBLIC_URL` is the address the browser uses instead; the app still calls the stand-ins at their own address. It defaults to `http://localhost:8501`, which is right for a browser on the same machine. For another machine, set `MOCK_BIND=0.0.0.0` and `MOCK_PUBLIC_URL` to the address that reaches port 8501; behind a proxy, set it to the proxy's address.

For a long-lived try-out of a commit on a host, `deploy/tryout.sh PROJECT ENV_FILE SRC_DIR [REF]` archives the commit into a fresh source directory (the old one is moved aside with a timestamp, never deleted), builds it with the deploy compose file, runs `up -d --wait` and prints the commit and version. `TRYOUT_STAGING=yes` adds the overlay. The project name, env file and directory are yours to give.

### The smoke test

`make compose-smoke` runs the path above from this checkout, with the staging overlay and made-up secrets: it builds the images, starts the stack and waits for healthy, reads the one setup code from the log, redeems it as the first parent, claims a second screen by code, opens the live stream, connects YNAB and Google through the stand-ins and syncs each, restarts the app (the data and both screens stay, no new setup code), then `down -v`. It runs under its own project (`homedashboard-smoke-` and a random suffix) on free ports and a clean environment, so it never touches another stack, and it refuses a `SMOKE_PROJECT` or port that is another stack's. It needs Docker, is not part of `make check` and runs in CI as the `compose` job. A failure prints the containers' logs with the database password, the seal key and the setup code removed. If a local run is killed by its timeout, the test prints the `down -v` command that removes what it left.

### Kubernetes

`deploy/k8s` holds reference manifests (a kustomize base and an example overlay), kept valid by `make k8s-check`, which checks them against the Kubernetes and CRD schemas. They are a starting point, not a supported path. A deploy is the owner's, and the manifests stay at one replica, as the owner's choice.

### More than one copy

Several copies of the server may share one database (docs/building-a-module.md, "Jobs, and more than one copy"). Size Postgres `max_connections` for the worst case of every copy:

| Connection | How many, at most |
|---|---|
| The pool | the larger of 4 and the machine's CPU count, or `pool_max_conns` in `DATABASE_URL` when it is set (10 is plenty for a household) |
| The job leader's session | 1 (`application_name` `homedashboard-leader`), on the copy running the jobs; a standby opens one briefly every 10 s |
| The event bus's listener | 1 (`application_name` `homedashboard-bus`), on every copy, for as long as it runs; it hears the other copies' changes |
| A sync's lock | 1 for each integration syncing at that moment on the copy (`homedashboard-lock`); there are 16 integrations, normally 0 to 2 at once |
| A PIN guess's lock | 1 for each screen mid-guess on the copy (`homedashboard pin guess`), outside the pool, for under a second; normally 0 or 1 |

So one copy needs at most pool + 2 + 16 + one for each screen guessing a PIN at that moment (about 26, and a few more, on an 8-core machine); for N copies, N times that, plus what Postgres keeps for itself and for backups. The default of 100 serves four copies. The leader's session, the lock connections, the PIN guess locks and the event bus's listener need a direct session to Postgres (with CloudNativePG, the `-rw` service, not the pooler's): not PgBouncer in transaction mode, where session-level advisory locks and LISTEN do not work (a listener behind one hears nothing, and the app cannot tell). Through a transaction-mode pooler two copies could both run the jobs, and a PIN guess's lock can land on another client's backend, be taken again by the other copy and be left behind on close, so two copies could each let a guess past a screen's tries and a screen could stay stuck. The OAuth refresh runs under the account's row lock, so two copies cannot spend a rotating refresh token twice. The setup code is in Postgres too (`setup_codes`, and `setup_misses` for each address's wrong tries in its 15 minutes): the copy that leads the jobs prints it, any copy redeems it, and wrong guesses on any copy add up to one cap, counted in one statement each. A copy that starts leading prints a fresh code and the one before stops working (the refusal is the same one every wrong code gets), so look at the log of the copy that leads now. Two copies' clocks may differ by a few seconds: a code's end or a window's end moves by those seconds, and a dead code stays dead whatever the clocks say, since it is a flag in the row. An IPv6 address counts as its /64. Behind a reverse proxy every guess may arrive from the proxy's address (the server trusts a forwarded address only from the proxies it is told to trust, `AUTH_TRUSTED_PROXIES`), so all guesses are one address and the cap of 5 in 15 minutes is for the whole household; the cap of 20 wrong codes on the code is then the limit that matters. The addresses are kept only for the window, never logged or put in an error. The manifests stay at one replica: how many copies run is the owner's choice.

## Layout

```
cmd/homedashboard/            serve | healthcheck | version | seed | device add | parent add | pin reset | away off | seal check
cmd/homedashboard-migrate/    up | down | down-to N | status
internal/config/        environment parsing, the complete list of settings
internal/app/           wires config, store, the modules, the HTTP server and the workers; the host commands
internal/clock/         the only place time.Now is called; a fixed clock for tests and screenshots
internal/dates/         local dates and times of day in the household's timezone
internal/auth/          principals (device, PIN, SSO, service token), PIN hashing and lockout, capabilities
internal/events/        the event bus behind live updates and webhooks, bridged between copies over Postgres
internal/worker/        periodic jobs
internal/home/          the seams between modules: todos, events, dinners, goals, as interfaces
internal/modules/       the one list of modules and their services; routes, jobs, seeds and what each
                        offers the shared screens are read from what a service implements
internal/kit/           what every module's API is built from: kit.Op, kit.Fail, who owns an operation
internal/<feature>/     one domain package per service: rules, endpoints, jobs, sample rows (chores,
                        tasks, rewards, themes, calendar, weather, webhook, meals, goals, year, today)
internal/store/         pgx pool, goose migrator, every SQL query, one file per area
internal/storetest/     a migrated scratch database per test
internal/seed/          the sample family and the platform's rows; each module's service seeds its own
internal/wire/          JSON shapes on the wire (source of web/src/lib/wire.ts), one file per area
internal/httpapi/       the server: the platform's routes under /api/v1 (routes_<area>.go), the modules'
                        routes, who may call, which modules are on, /healthz, the embedded SPA
internal/httpserver/    the http.Server and its timeouts
web/src/app/            router, the wall and Admin layouts, live updates
web/src/modules/<x>/    one directory per module: module.ts (its manifest), widgets, sheets, pages, named query hooks
web/src/shared/board/   the board engine: Board, WidgetTile, Screen, the registry (see docs/modules.md)
web/src/shared/ds/      the design system: bases, parts, layout and theme (its README says how to add one)
web/src/shared/         layout, theme, session and PIN pad, read aloud, people, todos, time, Admin pieces
web/src/lib/            API client, query keys, live stream, generated wire types
web/src/test/           renderUi, stubApi, fixtures
web/e2e/                the Playwright browser test
deploy/compose.yml      the deployable stack
docs/                   requirements, usage, plan, designs
```

Rules the layout depends on (the linters enforce most of them; `CLAUDE.md` has the full list):

- SQL lives only in `internal/store`. Handlers convert store types to `internal/wire` types.
- The database never supplies the time: the store binds the clock's `now` into every write, so a fixed clock and stored rows always agree.
- Every API operation is built with `kit.Op()` with a capability (`public`, `wall` or `parent`); one middleware checks it.
- A feature never imports another feature. What two features need goes through `internal/home` on the server and `web/src/shared` in the browser.
- Frontend layering: `lib` < `shared/ds` < `shared/board` < `modules` < `app`. A `.tsx` file never calls `useQuery` directly; queries live in named hooks in `.ts` files.
- The wall is drawn at 2560 x 1440 and scaled to the screen; under 1900 px wide it stacks. Wall CSS is sized in `--u` (one design pixel) and colored by the tokens in `web/src/shared/ds/theme/tokens.ts`. Admin is plain Mantine.
