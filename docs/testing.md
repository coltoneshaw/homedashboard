# Testing

How this project is tested, what each kind of test is for, and where a new one goes. `make check` runs all of it except the browser tests, which CI runs.

## 1. The kinds

| Kind | Runs | In the gate | For |
|---|---|---|---|
| Go, a package's own | `make test` | yes | logic with no server: a parser, a rule, a clock |
| Go, a module end to end | `make test` | yes | a module's endpoints, jobs and SQL over a real database and the real server |
| Frontend, a component | `make ui-test` | yes | a part of the design system, a hook, one screen's behavior |
| Frontend, a module end to end | `make ui-test` | yes | a module's pages, tiles and Admin as the shell mounts them, over a stubbed server |
| Schemes | both | yes | the rules themselves: every table, query, migration, catalogue entry and theme |
| Browser | `make ui-e2e` | CI only | what only the real binary in a real browser shows |

While working, `make ui-test-changed` runs only the frontend tests that import what this branch changed against origin/main. It is not the gate: `make ui-test` runs everything.

## 2. Go

- Every test starts with `t.Parallel()`. Each gets its own world, so order and neighbors do not matter.
- Table-driven wherever cases differ only in their inputs and what is expected: a slice or map of cases, each with a name, run in a loop (with `t.Run` and `t.Parallel()` when a case needs its own world; cases that share a world, one database or server built once for all of them, run in it in turn). One test per behavior, not one per case: a new case is a new row, not a new function. A story that has to happen in order (connect, sync, fail, recover) is the exception and stays one test.
- A database: `storetest.Open(t)` is a fresh one, cloned from a template that is migrated once per run.
- A whole server: `moduletest.New(t)` is the real HTTP server over one such database, with every module registered. `env.AsParent(t)`, `env.AsDevice(t)` and `env.Anonymous()` are clients; `apitest.Do`, `Decode`, `WantStatus` and `WantProblem` make and check a call. `docs/building-a-module.md` section 9 is the worked example.
- Two copies of the server: `twin := env.Twin(t)` is a second whole server over the same database, with its own pool, bus, outside runtime, modules and auth, and the same clock and options. Use it only for a test about running more than one copy (a row written on one is read on the other, a session made on one is honored on the other, a lock held across copies); every other test uses one `env` and pays for no second pool. Both buses are bridged over Postgres LISTEN/NOTIFY, as in the app: an event published on `env` reaches the streams and sinks of `twin` (type, topics and audience only, never its data), and the reverse. `env.Published(t)` counts only what that copy published itself; `env.Heard(t)` also counts what the bridge brought from the other copy, which a test that counts publishes must not use (it arrives when the notify does). Clients made from `twin` talk to `twin`; `client.At(twin.URL)` sends an existing client there.
- An outside system is an `httptest.Server` the test runs, and its secrets are given with `apitest.WithSecrets` and its real address sent to the fake with `apitest.WithOutside`; nothing reaches the internet (`docs/integrations.md` section 7).
- Time is the store's clock, set by the test. A test that sets an environment variable or measures real time is the exception: it is not parallel and says why.
- Postgres missing is a failure, not a skip.

## 3. Frontend

Everything is in `web/src/test`, imported from `@/test/renderUi`.

Cases that differ only in what goes in and what is expected are one `it.each` table, as in Go.

### The server: `stubApi`

A test's server is a map from route to handler, keyed exactly like `api()`:

```ts
stubApi({
  'GET /people': () => personList(),
  'PUT /people/{id}': ({ path, body }) => personDetail({ id: Number(path['id']), ...body }),
  'DELETE /people/{id}': () => refuse(409, 'They still have chores.'),
});
```

- The keys and the answers are typed from `web/src/lib/routes.ts`, which `make openapi` generates. A stub for a route that does not exist, or an answer of the wrong shape, does not compile; when an endpoint changes, the tests that stub it stop compiling until they agree with it.
- A handler is given the `path` parts, the `query` and the typed `body`. It returns the answer, nothing for a route with no answer, or `refuse(status, sentence)` to say no.
- A request no stub answers fails the test by name. With no `stubApi` at all there is no server, and a screen shows what it has.

### The data: `wireFixtures`

One builder per wire type (`session()`, `person()`, `todoList()`, ...), each a complete, believable value taking the fields a test cares about as overrides. Use them for an answer instead of writing the object out; a test names only what it asserts on. A new wire type gets a builder in the same change. A lint rule (`local/wire-fixtures`, `web/lint/wireFixtures.js`) refuses an answer written out by hand in a test.

### The screen: three ways to mount

| Mount | For |
|---|---|
| `renderUi(<Part />)` | one component or hook, inside the app's providers |
| `renderModule(module, { at, api, who })` | a module as the shell mounts it: its manifest registered, its routes in the router, the page at `at` on screen |
| `renderAdmin(module, 'section', { api, who })` | one of its Admin sections |

`renderModule` and `renderAdmin` come with the platform's side of the server already answering, quietly: a signed-in parent (or `who: 'kid'`, `'wall'`, `'nobody'`), the seed family, the everyday theme, every module on, no notices, no board arranged. A test passes only its own module's routes in `api`, or one of the platform's to answer it differently. This is the frontend twin of `moduletest.New(t)`, and where a module's tests start:

```ts
it('adds a plant and waters it', async () => {
  const plants = [plant({ name: 'Fern' })];
  renderModule(plantsModule, {
    at: '/plants',
    api: {
      'GET /plants': () => ({ plants }),
      'PUT /plants/{name}/watered': () => undefined,
    },
  });
  await userEvent.click(await screen.findByRole('button', { name: 'Water Fern' }));
  expect(await screen.findByText('Watered today')).toBeVisible();
});
```

### Who is here

`who` says who is at the screen: `'parent'` (a parent signed in by PIN, the default), `'kid'` (a kid signed in, `kind: 'pin'`, `role: 'kid'`), `'wall'` (the enrolled wall with nobody signed in) or `'nobody'` (a browser nobody enrolled). `personId` names which parent or kid; left out, the seed family's first of them (1 and 3).

```ts
renderModule(meModule, { at: '/me/4', who: 'kid', personId: 4 });
```

A parent acting for a kid is not a value of `who`: the session is still the parent's. A test taps the kid's face in the dock, as a parent would, and asserts what the screen then sends. A test that mounts the shell's here-state outside `renderModule` calls `resetHere()` from `@/shared/board` after each case.

### What a test asserts

What a person sees and does: roles, labels and words, through `screen` and `userEvent`. Not class names, not a component's internals, not how many times something rendered. An error is asserted by the sentence the server gave.

A tile with an amount on it is also asserted with the screen's numbers hidden. Render it under `NumbersHiddenContext` from `@/shared/ds` with `true`; the digits are not in the document and a mark named "Hidden" is:

```tsx
renderUi(
  <NumbersHiddenContext value={true}>
    <SavedTile />
  </NumbersHiddenContext>,
);
expect(screen.queryByText('1,250')).not.toBeInTheDocument();
expect(screen.getByRole('img', { name: 'Hidden' })).toBeVisible();
```

The eye that sets it is the shell's (`NumbersEye`, tested in `shared/board/NumbersEye.test.tsx`); a module's test does not press it.

## 4. Schemes

Some tests check the rules rather than a behavior, and fail with the rule in the message: every table against `docs/sql.md`, every query through the store's helpers, shipped migrations unchanged (`migrations.lock`), `api/openapi.json`, `web/src/lib/routes.ts`, `web/src/lib/wire.ts` and `docs/catalogue.json` current, every theme legible, every part on `/design` with its usage. When one fails, run the generator it names; do not edit the generated file.

## 5. Browser tests

The framework is in place and deliberately almost empty.

- `make ui-e2e` builds the binary (without the type check, which the gate runs), creates an empty scratch database, starts the server on its own port (it migrates as it starts), seeds the sample family, runs `web/e2e`, and drops the database. It never touches the dev database. `E2E_VERBOSE=1` shows the server's log; `E2E_BASE_URL` runs against a server that is already up.
- `web/e2e/wall.ts` gives a spec an enrolled browser: `import { test } from './wall'`, and `page` is the wall. Asking for `asParent` too gives it after a parent's PIN.
- Every spec runs at three sizes, as Playwright projects: `wall` (2560 x 1440), `laptop` (1440 x 900) and `phone` (390 x 844, touch, mobile). A module's e2e test asks for phone by doing nothing: write it once and it runs at all three. To run one size, `yarn test:e2e --project=phone` in `web`. A flow that only makes sense at one size says so with `test.skip(test.info().project.name !== 'wall', 'why')`.
- `import { test } from './shots'` (or `./wall`) saves a screenshot of every test at every size to `web/e2e-screenshots/<size>/`. CI uploads the folder as the `e2e-screenshots` artifact on the run; download it to attach the three sizes to a PR.
- It is not part of `make check`. CI runs it as `E2E_SHARDS` jobs (`make ui-e2e SHARD=i/N`, each on its own runner with its own binary, server and database), and the `e2e` check goes red unless every job passed. Which spec files a job runs is the `E2E_FILES_i` list in the Makefile: a new spec file goes in one of them, the one that runs shortest. `make ui-e2e-shards-check` fails when a spec file is in no list or in two, or when the jobs together do not list every test once.

What belongs here is only what a component test cannot see: the bundle loading from the binary, a deep link, cookies and enrollment across a reload, live updates between two browsers, drag and drop on a real layout. A module's own flows are `renderModule` tests, which run in milliseconds and are typed against the API.

When to add more: once modules keep real data, add one spec per journey the family depends on (enroll a wall, tick a chore on one screen and see it on another, a kid locked out of a change), and put `ui-e2e` into the gate then. Until then the three smoke tests are the whole suite.

## 6. Adding a test

| You changed | Write |
|---|---|
| a rule or a parser in Go | a test beside it |
| an endpoint, a job or a query | a `moduletest` test in the module's package |
| a part in `shared/ds` | a test beside it with `renderUi`, and its entry on `/design` |
| a module's page, tile or sheet | a `renderModule` test in the module |
| an Admin section | a `renderAdmin` test in the module |
| a wire type | its builder in `wireFixtures.ts` |
| something only a browser shows | a spec in `web/e2e`, and say why in it |
