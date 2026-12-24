# homedashboard

Go API + Mantine UI in one binary, Postgres behind it. README.md has the stack, layout and commands; this file is the rules.

## The gate

- `make check` must pass before any commit or push. It is exactly what CI runs. Do not report work as done with it red.
- Go tests start with `t.Parallel()`. Each gets its own world: `storetest.Open(t)` for a database, `moduletest.New(t)` for the whole server over one (`docs/building-a-module.md` section 9). A test that sets an environment variable or measures real time is the exception, and says so.
- Tests are table-driven wherever the cases share a shape, in Go (`[]struct` and `t.Run`) and in vitest (`it.each`): a new case is a new row. `docs/testing.md` section 2.
- Tests run on an in-memory test Postgres (compose `test-db`), which `make test` starts: without `WORKER` the shared one on 127.0.0.1:5450, with `WORKER=N` (1 to 9) the worker's own on 5460+N. Never on the dev database: storetest refuses any server whose `cluster_name` is not exactly `TEST_DB_CLUSTER`'s. Each test makes and drops its own database. For `go test` by hand, export `TEST_DATABASE_URL` and `TEST_DB_CLUSTER` as `make ports` shows them. Never `make test-db-down` without `WORKER` while another checkout may be testing.
- A worker working beside others sets `WORKER=N` for everything it runs: its own dev database (`homedashboard_w<N>`), server (8400+N), Vite (5400+N) and test server, in any checkout. With `WORKER` set, make refuses `-i`, a `DATABASE_URL` from outside (it builds its own from `DEV_DB`) and an `APP` or `TEST_DB_PROJECT` from outside; the dev targets, `seed`, `migrate*`, `psql`, `db-create`, `db-recreate` and `ui-e2e` refuse the household's database and ports (a leading zero included) and an empty or malformed `DEV_DB`, `LISTEN_ADDR`, `VITE_PORT` or `DB_PORT`; and `db-down` and `db-reset` refuse outright (use `make db-recreate` for a fresh database of your own). `ui-e2e` refuses an `E2E_DB` of `homedashboard`, `postgres` or a template, an `E2E_ADDR` without a port and a set `E2E_BASE_URL`, with or without `WORKER`. The checks are make functions written into each guarded recipe, so `-n`, `-j`, `-k` and `-o` cannot run the command without them, and a value reaches a shell only after it passes. Make expands `$(...)` in a supplied value before any check sees it: never put `$` in one. Without `WORKER`, `db-recreate`, `migrate-down` and `seed` with `--reset` refuse the household's database and a `DATABASE_URL` from outside make unless `HOUSEHOLD_OK=yes` is on the command line (the owner's way through; agents never use it), and `TEST_DB_PROJECT` is never taken from outside. `internal/buildtest` tests these guards by dry run. README's Workers section lists what is not guarded. `make ports` shows what a checkout uses. Database tests fail rather than skip when Postgres is missing, on purpose. Do not add `t.Skip` for a missing dependency.
- Never weaken a check to make it pass: no lowering lint levels, no `--max-warnings` above 0, no removing a linter, no `any`, no `@ts-expect-error`, no blanket `eslint-disable`. Fix the code.
- When a linter is genuinely wrong for one line, suppress at that line with the specific rule and a reason: `//nolint:gosec // G704: target is our own listener` or `// eslint-disable-next-line rule-name -- why`. nolintlint and `reportUnusedDisableDirectives` reject anything less.

## Go

- Tool versions are pinned in the Makefile only, installed into `./.tools`. Never `go install` a tool globally or name a version in CI.
- Every package has a doc comment. Every exported identifier has a doc comment.
- Errors wrap with `%w` and a `pkg: what failed` prefix. No driver error leaves `internal/store`: the helpers return `store.ErrNotFound`, `ErrConflict` or `ErrReferenced`.
- A module's SQL is in its own package (`internal/<module>/queries.go`) and the platform's is in `internal/store`; both run only through the store's helpers, and no other package imports the database driver. Handlers convert query types to `internal/wire` types; a query's type never goes on the wire.
- Every outbound call and query takes a `context.Context` from the caller. No `context.Background()` on a request path.
- A handler ends in `kit.Fail(ctx, log, err)` and never writes a status code; a module says no with `kit.Refuse`, `kit.Invalid` or `kit.When`. A 500 never carries the underlying error to the client. Inside a request, log through `kit.Log(ctx, log)`.
- Imports: stdlib, third party, then this module, enforced by goimports.

## API contract

- The backend is modules, listed once in `internal/modules`. A module's service brings its endpoints (`Routes`), jobs (`Jobs`), sample rows (`Seed`) and what it offers other screens (the interfaces in `internal/home`) by implementing them; nothing else lists them. The platform's own endpoints are `internal/httpapi/routes_<area>.go`.
- Every operation is built with `kit.Op` and fails through `kit.Fail` (`internal/kit`). Each has an `OperationID`, `Summary`, `Tags`, and validation tags (`minLength`, `maximum`, `enum`, ...) on the wire struct.
- Request and response bodies are types in `internal/wire`. After changing one, run `make types` and commit `web/src/lib/wire.ts` in the same change. Never edit `wire.ts` by hand.
- The frontend calls the API with `api('METHOD /path', { path, query, body })` from `lib/api.ts`, typed by `web/src/lib/routes.ts`, which `make openapi` writes from the routes. A call's types come from its route; never pair a URL with a type by hand.
- Everything JSON lives under `/api/v1`.
- `docs/building-a-module.md` is how to add a module, against `internal/example`, a service with one of everything that a test drives end to end. A service raises a notice with `kit.Raise`, says what it did on its own with `kit.Record` (Admin, Logs) and reads its settings with `kit.Settings`; it never checks its own switch.
- Every write says what it tells on its `kit.Op`: `kit.Tells(event, topics...)`, and the platform publishes it on success; `kit.Touches` when the handler publishes for itself; `kit.Quiet(why)` when nothing another screen shows changed. A handler does not call the bus. A module's topic is its id.
- Who sees something: a module lists what a parent can show to some of the family as `home.Thing`s (`home.Visibles`) and asks `kit.Sees` before it answers a reader with one (`docs/visibility.md`). A screen never hides what the server sent, and a module never reads a rule. A module's pages are things too: each route in its manifest has a `Page` in `internal/modules` (a test holds the two equal), `GET /modules` sends a reader only the pages they may open, and the shell builds the dock and the router from that. A page never gates itself.
- Whose something is: `kit.ActFor(ctx, personID)` before changing a person's thing, `kit.OnlyOwner` for what is private, `kit.Actor` for who did it. Do not write the rule again in a module. Who arranges a board is the platform's rule (`canArrange` in `internal/httpapi/routes_boards.go`): a parent any board, a person their own page (`me.<id>`) unless a parent has locked it; a screen shows Arrange only when `GET /boards/{key}` says `canArrange`.
- An outside system is a `home.Integration` its module declares, reached with `kit.Connect` (`docs/integrations.md`). What reads it on a timer is the `Sync` it declares: the platform makes the job, the log entries and the failure notice, and a module writes none of them. A secret is `INTEGRATION_<KEY>_<NAME>` in the environment (which wins) or typed by a parent in Admin and sealed by the kit (`integration_secrets`; the OAuth refresh token likewise in `integration_accounts`): never in a module, a log, an error or a response, and a module never touches the sealed rows. Non-secret settings are in the `integrations` table. No module reads `os.Getenv`, builds an HTTP client or imports `net/http` to make a call.
- `docs/api.md` is the scheme: URL and payload shapes, errors, events, and the steps for a new endpoint. `api/openapi.json` is the document itself; after changing a route or a wire type, run `make openapi` and commit it in the same change.

## Database

- Migrations are `internal/store/migrations/0000N_name.sql` with both `-- +goose Up` and a `-- +goose Down` that actually runs. `TestMigrationsRollAllTheWayDown` checks it with rows present.
- Never edit a migration that has shipped; add a new one. `migrations.lock` holds each one's hash and a test refuses a change; `make migrations-lock` records a new one.
- Put invariants in the schema (`NOT NULL`, `CHECK`, foreign keys) as well as in huma validation.
- `docs/sql.md` is the scheme for tables and queries. Every query is `store.QueryOne`, `QueryAll`, `ExecOne` or `Exec` (`internal/store/query.go`) with named columns; tests in `internal/store/scheme_test.go` read the schema and every package's source and refuse anything else.
- The dev server never migrates on start. Apply with `make migrate`.

## Frontend

- yarn via corepack (`corepack yarn ...`, or the `make ui-*` targets). Never npm.
- Layering is lint-enforced: `lib` < `shared/ds` < `shared/board` < `modules` < `app`. Something two modules need moves down to `shared/` or `lib/`.
- The wall is modules on boards (`docs/modules.md`). A module is `modules/<x>/module.ts`, listed once in `app/modules.ts`; the routes, the dock, the widgets and the sheets are read from that list, never named in the shell.
- Anything on a board is a widget: `defineWidget` in the module, drawn as one tile (`WidgetTile`, or a design-system part built on `Tile`); a dialog beside the tile goes in `OffBoard`. A widget says who owns the tile and how much it matters, never a color. A widget only the parents should see is `isParentsOnly`. A widget names the notice types it carries in `notices`; anything that wants the family's attention is raised as a notice (`docs/api.md`), never drawn by a module over the screen itself. Its settings come back through its own `parse`, which never throws. `docs/widgets.md` is how to add a widget type: its settings are fields (`fieldSettings`), a tile a parent fills in is `isRepeatable`, a tile linked to another module's number has a `follow` field and reads it with `useFollowed`, and the gallery draws its `preview` or `Preview`.
- The wall's theme is the server's answer (`GET /themes`), drawn by `Screen` through `useWallPreset`. A theme is a `WallPreset` in `shared/ds/theme/presets.ts` and its key in `themes.Keys`; a test holds the two equal and another holds every preset legible. A module never names a color or a theme.
- Icons and color: an icon is `<Icon of={IconPencil} />` or the `icon` of an `IconButton` from `@/shared/ds`, never a Tabler icon drawn directly (lint-enforced): its size is one of five and its `tone` is its state (quiet, active, disabled, attention). What is on is the theme's `active` color. A person's color is one of `personColours`, and no two people share one (the schema refuses it). `shared/ds/README.md`, "Color, icons and themes", is the table of what each color says.
- Kid lock is the platform's: a locked screen answers 423 to a change, and `lib/api.ts` asks for a parent's PIN and sends it again. A module never handles it, and only three cases are `kit.EvenLocked()`: signing in and out, enrolling a device with a link (the lock goes with the screen), and `POST /speech/say`, reading a sentence aloud, which a child on a locked wall must be able to tap and which writes no row, tells no topic and records no line (the owner's word, 24 Dec; it is `kit.Reads`, and a test holds it).
- A page that is a board is `BoardPage` (`board`, `defaults`). Every other page of a module is `Page` from `@/shared/board`; a page under another declares `title` and `parent` on its route in the manifest. The title, the trail, the way back, the dock and the shell's controls come from that, never from the page.
- A full-screen view another screen can open is a sheet: `defineSheet`, opened by id with `useOpenSheet`. Do not import another module to open its sheet.
- `docs/catalogue.json` lists what every module brings (widgets and their sizes, sheets, metrics, Admin sections). After adding or changing one, run `make catalogue` and commit it; a test fails when it is stale.
- A module never imports another module (lint-enforced). A board names another module's widget by its id string, and a screen that is not a board shows one with `WidgetSlot`; a module's Admin sections are in its manifest and built from `@/shared/admin`; state two tiles share lives in the owning module's store.
- Data fetching: `useQuery` only inside a named hook in a `.ts` file (see `modules/system/useHealth.ts`). A module's query keys are its own, `keysFor('<module id>')`; the platform's are `qk` in `lib/queryKeys.ts`. All HTTP goes through `api()` in `lib/api.ts`.
- A write is `useChange('METHOD /path', ...)` from `lib/useChange.ts`, in a named hook. It refetches what the route's `kit.Tells` names; never call `invalidateQueries` after a write or use `useMutation` directly in a module (lint-enforced).
- The family is `useFamily()`, and now is `useNow()` (the server's clock in the household's zone) with `lib/dates` for days. A component never imports the sample people, and a module never calls `new Date()` or `Date.now()` (lint-enforced).
- Render query results through `shared/ui/QueryState` so loading, error and data are always handled in that order.
- Components are PascalCase files, everything else camelCase. Mantine components and theme tokens before custom CSS.
- Buttons, badges, messages, words, headings, links, boxes, tables, dialogs and forms are the bases in `@/shared/ds` (`Button`, `IconButton`, `Badge`, `Callout`, `Text`, `Title`, `TextLink`, `Panel`, `DataTable`, `Dialog`, `ConfirmDialog`, `Form`), never Mantine's (lint-enforced, inside the design system too): say what it is for with `kind` or `tone`, never a color, a weight or a variant. An add or edit is a `Form` of fields; "which of you?" is `WhoDialog`. Layout stays Mantine. `shared/ds/README.md` lists the bases and the steps to add one.
- A module's screens are tested with `renderModule(module, { at, api })` and its Admin with `renderAdmin`; a single part with `renderUi`. The server is `stubApi`, keyed and typed by route like `api()`, answering with `wireFixtures` builders or `refuse(status, sentence)`. Assert what a user sees (roles, labels, text), not implementation details. `docs/testing.md` is the scheme.
- Browser tests (`make ui-e2e`, `web/e2e`) are a framework kept nearly empty on purpose and are not in the gate; do not add one for what a `renderModule` test can show.
- The React Compiler is on: `useMemo`/`useCallback` only for semantic identity, not performance.

## Containers

- Base images are pinned by digest. Bump the tag and the digest together.
- The runtime is distroless nonroot: no shell. Anything the container needs to run has to be in the Go binary.

## Shipping

- `docs/ship.md` is the path from a branch to a release. Pull request titles are typed (`feat: ...`, `fix: ...`, `ci: ...`) because the squash commit and the changelog take them. Merge is squash only. A release is merging release-please's `chore(main): release x.y.z` pull request; nobody pushes a tag. Only a published release is deployed.
