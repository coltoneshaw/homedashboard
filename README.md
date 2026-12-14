# starter

A Go API and a Mantine UI shipped as one binary, with Postgres behind it.

<!-- template:start -->
## Using this template

This is the shared baseline cut from factoryd (range-factory) and stigsmith: factoryd's strict frontend and lint policy, plus stigsmith's generated wire types, CI shape and container build.

```bash
gh repo create coltoneshaw/myapp --template coltoneshaw/go-mantine-starter --private --clone
cd myapp
make init NAME=myapp MODULE=github.com/coltoneshaw/myapp
make db-up && make ui-install && make check
git add -A && git commit -m "Initialise from go-mantine-starter"
```

`make init` rewrites the module path, the binary names (`cmd/myapp`, `cmd/myapp-migrate`), the compose project, the Postgres user and database, and the UI title, then deletes itself and this section. Change `DB_PORT` in the Makefile (and the CI service port) if two projects will run their dev databases at once.

Then replace the sample notes feature (`internal/store/migrations/00001_notes.sql`, the notes routes in `internal/httpapi/routes.go`, `web/src/features/notes/`) with your first real one.
<!-- template:end -->

## Stack

| Layer | Choice |
|---|---|
| Backend | Go (pinned by go.mod's `toolchain` line), `net/http` + huma v2 for typed routes, validation and OpenAPI |
| Database | Postgres 19, pgx v5, goose migrations embedded in the binary |
| Contract | `internal/wire` Go structs generate `web/src/lib/wire.ts` with tygo; CI fails when it is stale |
| Frontend | React 19 + React Compiler, Mantine 9, TanStack Query, React Router 7, Vite 8 |
| Frontend tooling | yarn 4 (Berry, via corepack), TypeScript 6.0 strict+ (7 waits on typescript-eslint support), ESLint strict type-checked, oxfmt, knip, vitest, Playwright |
| Go tooling | golangci-lint v2 (curated strict set, gofumpt, goimports), air, gotestsum, govulncheck, all pinned in `./.tools` |
| Container | Multi-stage, digest-pinned bases, distroless nonroot runtime (~25 MB), self-healthcheck |

## Getting started

Prerequisites: Go, Node 26 and corepack (`npm install -g corepack`), Docker.

```bash
make db-up        # Postgres on 127.0.0.1:5440
make ui-install   # frontend dependencies
make dev          # migrate, then air (:8080) and Vite (:5173) with hot reload
```

Open http://localhost:5173. The API's OpenAPI docs are at http://localhost:8080/api/v1/docs.

## The gate

```bash
make check
```

This is what CI runs and what has to pass before a push. It runs, in order: Go formatting, `go vet`, golangci-lint, the generated-types check, Go tests with the race detector against a real Postgres (including a migration round trip down to zero and back with rows in the tables), then frontend formatting, ESLint with zero warnings, `tsc`, vitest, knip, and the production build. CI calls the same Make targets, so tool versions live only in the Makefile.

`make test` needs the dev database up (`make db-up`). Database tests fail, rather than skip, when it is missing: a skipped suite reports green for tests that never ran.

## Common tasks

| Task | Command |
|---|---|
| List every target | `make help` |
| Add a migration | create `internal/store/migrations/0000N_name.sql` with `-- +goose Up` / `-- +goose Down`, then `make migrate` |
| Change an API shape | edit `internal/wire`, then `make types` and commit `web/src/lib/wire.ts` |
| Format everything | `make fmt ui-fmt` |
| Vulnerability scan | `make vuln` |
| Build binaries | `make build` (frontend embedded) or `make build-linux` |
| Build the image | `make docker-build` |
| Run the deployable stack | `make docker-run` (app + Postgres from `deploy/compose.yml`), `make docker-down` to remove it |
| Browser tests | start the app, then `make ui-e2e` (`E2E_BASE_URL` to point elsewhere) |

## Configuration

Environment only, read in `internal/config`:

| Variable | Default | Meaning |
|---|---|---|
| `DATABASE_URL` | (required) | Postgres DSN |
| `LISTEN_ADDR` | `127.0.0.1:8080` (`0.0.0.0:8080` in the image) | HTTP bind address |
| `LOG_FORMAT` | `text` (`json` in the image) | `text` or `json` |
| `MIGRATE_ON_START` | `false` (`true` in `deploy/compose.yml`) | Apply pending migrations before serving |

With `MIGRATE_ON_START=false` the server refuses to start against a schema with pending migrations, naming the fix, instead of failing later in whatever query first touches a missing column.

## Layout

```
cmd/starter/            the server (serve | healthcheck | version)
cmd/starter-migrate/    up | down | down-to N | status
internal/config/        environment parsing, the complete list of settings
internal/store/         pgx pool, goose migrator, every SQL query
internal/storetest/     a migrated scratch database per test
internal/wire/          JSON shapes on the wire (source of web/src/lib/wire.ts)
internal/httpapi/       huma routes under /api/v1, /healthz, the embedded SPA
web/src/app/            shell, routing, providers, theme
web/src/features/<x>/   one directory per feature: pages + named query hooks
web/src/shared/ui/      feature-agnostic components
web/src/lib/            API client, query keys, generated wire types
deploy/compose.yml      the deployable stack
```

ESLint enforces the frontend layering: `lib` imports nothing above it, `shared` imports no feature, features never import the app shell, and `.tsx` files never call `useQuery` directly (queries live in named hooks in `.ts` files).
