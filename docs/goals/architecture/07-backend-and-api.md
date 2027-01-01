# 07. Backend and API

The server side of Goals: its packages, what its services implement, every endpoint, the wire types, events, jobs, settings, notices, the log, the migrations, the seed, the Admin sections and how all of it is tested. It was written against `main` at `27fb4b5` and corrected for `main` at `2a4d11b`, where arranging a board became the server's answer (`canArrange`), a module's pages became things the server lists, and Money began serving its budget; and for the owner's round 12 answers (skips and time away, section 5.3). Nothing here is built.

Read [01-overview.md](01-overview.md) for the vocabulary. The tables and their columns are [02-model.md](02-model.md); scoring is [03-scoring.md](03-scoring.md); the plug-in seam is [04-plugin-seam.md](04-plugin-seam.md); who is here and who sees what is [06-people-and-visibility.md](06-people-and-visibility.md); the platform parts this document relies on are [08-shared-platform.md](08-shared-platform.md), cited by id (P2, S3, D4). Build order is [../build/README.md](../build/README.md), cited by step (P3.3).

Everything marked **new** does not exist on the working tree. Every other file, function and test named here was read there.

## 1. What main has today

| On main | Where | What happens to it |
|---|---|---|
| The module entry: `goals.New(deps.For("goals"))` and `year.New(deps.For("goals"))` under the id `goals` | `internal/modules/modules.go` (`New`) | Kept. P6.5 changes the line so the goals service is built first and handed to `year.New`. |
| The module's `Pages`, one for each route of the web manifest: `/goals/:personId?` (the thing `goals.page`), `/goals/year` (`goals.page.year`) and `/goals/reset` (`goals.page.reset`), all open. `GET /modules` sends a reader only the pages they may open, and `TestThePagesMatchTheFrontend` holds the list equal to the manifest | `internal/modules/modules.go` (`Page`, `PagesFor`), `internal/httpapi/routes_modules.go`, `internal/wire/modules.go` (`pages`) | Kept, and changed by the web step that changes a Goals route, in the same change ([../build/README.md](../build/README.md), section 5.3). The goals service lists no page and no Goals handler asks about one. |
| A stub goals service: `Key`, `Todos`, `SetDone`, `Dates`, and the `home.GoalSource` methods `Slices`, `ByPillar`, `Checkins`, `QuickLog` | `internal/goals/service.go` | Replaced. The `GoalSource` methods are deleted with the interface (R1, P3.6). |
| A stub year service: `Current`, `Dates` | `internal/year/service.go` | Replaced (P6.5). The package keeps its name; it holds no year. |
| `home.GoalSource`, `GoalSlice`, `GoalViz`, `VizCell`, `GoalStatus`, `PillarGoals`, `GoalChip`, `GoalCheckin`, `Sources.Goals` | `internal/home/home.go` | Deleted (R1). |
| The platform route `quick-log-goal` (`POST /goals/{id}/quick-log`) | `internal/httpapi/routes_todos.go` | Deleted (R1). Logging is `create-goal-entry`. |
| `home.TodoSource`, `home.DateContributor`, `home.YearSource`, `home.Visibles`, `events.Sink`, and `Router`, `Jobber`, `Seeder`, `Starter` | `internal/home`, `internal/events`, `internal/modules/modules.go` | Used as they are. A service brings each by implementing it; `connect` finds it by type assertion. |
| No goal table. Migrations end at `00028_people_board_locked.sql`. | `internal/store/migrations` | Goal migrations start at `00029`. |

## 2. Packages

```
internal/quantity/          new, leaf    a value in whole thousandths (S1)
internal/goals/score/       new, pure    the kernel: Score, Within, Count; imports quantity and dates only
internal/goals/types/       new, pure    the registry: built-in types, Pace, CanBecome; imports score
internal/goals/             replaced     the goals service: SQL, routes, rules, seams, job, seed
internal/year/              replaced     the weekly reset and its check-ins; imports internal/goals
internal/wire/goals*.go     new          every request and response body
internal/home/goaloffers.go new          the seam a module implements (04); not a Goals package
```

Import rules, each held by a test in the package it constrains:

- `score` and `types` import nothing of this module but `internal/quantity` and `internal/dates`. They read no clock, no database and no setting.
- `internal/goals` imports `score`, `types`, `internal/home`, `internal/kit`, `internal/store`, `internal/wire`, `internal/auth`, `internal/events`, `internal/worker`, `internal/seed`. It imports no other module's package and never the database driver.
- `internal/year` imports `internal/goals` (two packages of one module). The reverse import is refused.
- No non-test file outside these packages and `internal/modules` (the one list of modules) imports `internal/goals` or anything under it. A plug-in meets Goals only through `internal/home` ([04](04-plugin-seam.md), section 9).

### 2.1 Files of `internal/goals`

The build plan gives each tandem step its own file ([../build/README.md](../build/README.md), section 5.2), so routes are split by area and registered by one line each from `Routes`.

| File | Holds | First step |
|---|---|---|
| `service.go` | `Service`, `New`, `Routes` (one call per area), `Jobs`, `Start`, `Seed`, the exported methods `internal/year` calls | P3.3 |
| `queries.go` | All SQL for `goal_containers`, `goals`, `goal_people`, `goal_tracks`, `goal_steps`, `goal_entries`, `goal_revisions`, `goal_skips`, `goal_entry_edits`, `goal_sources`. One row type, one `...Columns` constant and one `scan...(store.Row)` per table, then one unexported function per query taking `(ctx, q store.Querier, ..., at time.Time)`. | P3.1 |
| `tree.go` | The container tree read once per request: order, paths, what is under a container, the thing chain | P3.1 |
| `rules.go` | The rules the write transaction holds ([02-model.md](02-model.md), section 13.7) | P3.1, then P5.4, P5.5 |
| `things.go` | `Things` (`home.Visibles`) and the chain handed to `Sight.Can` | P3.3 |
| `present.go` | Facts to wire values, for every reader alike. The only caller of `Quantity.Reveal` ([03-scoring.md](03-scoring.md), section 2.2), the one method that turns a `quantity.Quantity` into a number for the wire, held by `TestOnlyPresentReveals`. | P3.3 |
| `series.go` | A goal's series: what it repeats or replaced, and the streak handed on to a repeat | P3.3 |
| `settings.go` | `Settings`, `defaults`, `Valid` | P3.3 |
| `rollup.go` | The walk of the container tree and the flat list handed to `score.Count` | P3.4 |
| `seed.go` | The development seed | P3.5 |
| `routes_read.go` | The read operations of section 5.1 | P3.3, P3.4 |
| `can.go` | The read-side facts (`logPersonIDs`, `canLog`, `canManage`, `canLogByHand`), then `mayLog` and `mayChangeEntry` | P3.3, P5.3 |
| `routes_entries.go` | Entries and their edit history | P5.3 |
| `routes_containers.go`, `routes_goals.go` | Containers, goals, skips and time away | P5.4, P5.5 |
| `tracking.go` | The tracking change: a shared number to one each, and back | P5.5 (stub), P5.5b |
| `lookback.go`, `routes_lookback.go` | The look-back | P6.1 |
| `putaway.go`, `routes_putaway.go`, `repeat.go` | The put-away transaction, the "Put away" list (`list-goal-put-away`) and "Do this again" (`create-goal-repeat`) | P6.2 |
| `todos.go`, `dates.go` | Real bodies for `home.TodoSource` and `home.DateContributor` | P6.4 |
| `offered.go` | `typeOf(home.GoalOffer) (types.Type, error)` and the registry built on first use | P7.6 |
| `sources.go`, `sink.go`, `jobs.go` | The copy into entries, the supersede rule, `Handle`, the job `goals.sources` | P7.4, P7.5 |
| `sourcestate.go` | `sourceState`: a goal's `GoalSourceState` | P7.3, then P7.6, P7.7 |
| `routes_sources.go` | The operations of section 5.4 | P7.6 |

`internal/year` holds `service.go`, `queries.go` (only `goal_resets`, `goal_checkins`, `goal_checkin_tracks`), `routes.go`, `jobs.go` and `seed.go`.

### 2.2 Where SQL goes

- A table is queried from exactly one package: every goal table from `internal/goals/queries.go`, the three reset tables from `internal/year/queries.go`. `docs/sql.md` names one `queries.go` per module package; whether a package may split it across files was not checked, so the plan keeps one file with one owning step per phase.
- Every query is `store.QueryOne`, `store.QueryAll`, `store.ExecOne`, `store.Exec` or `store.ExecCount` (`internal/store/query.go`) with named columns. No `SELECT *`, no SQL clock: the caller binds `s.deps.Clock.Now()`.
- Writes that belong together run in `s.deps.DB.InTx`.
- No driver error leaves the store helpers: a query function returns `store.ErrNotFound`, `store.ErrConflict` or `store.ErrReferenced`, wrapped with `%w` and a `goals: what failed` prefix.
- Platform data is read through the store, never by a join: people through `s.deps.DB.PersonGet` and `PeopleList`. Goals does not read `pillars`, `visibility_rules`, `boards` or any module's table.
- `internal/year` never runs SQL over a goal table. It calls exported methods on the goals service (`GoalsForReset`, `CurrentContainer`), each of which answers only what the viewer it is handed may see. There is no method for logging at the reset: a tick made there is an ordinary `create-goal-entry` call (section 5.5).
- A query's row type never goes on the wire. `present.go` converts to `internal/wire` types.

## 3. The services and what they implement

Both services are built from `home.Deps` and listed once, under the module `goals`, in `internal/modules`. Nothing else lists what they bring.

### 3.1 The goals service (`internal/goals`)

| Implements | Declared in | What it does | Phase |
|---|---|---|---|
| `Routes(api huma.API)` (`modules.Router`) | `internal/modules/modules.go` | Sections 5.1 to 5.4. The platform marks each operation as the module's and answers 404 while the module is off. | 3 on |
| `Things(ctx) ([]home.Thing, error)` (`home.Visibles`) | `internal/home/visible.go` | Section 6.1 | 3 |
| `Seed(ctx, *seed.Env) error` (`modules.Seeder`) | `internal/modules/modules.go` | Section 14 | 3 |
| `Key`, `Todos`, `SetDone` (`home.TodoSource`, key `goal`) | `internal/home/home.go` | Section 8.2. Stubs answering nothing until P6.4. | 6 |
| `Dates` (`home.DateContributor`) | `internal/home/home.go` | Section 8.3. Answers nothing until P6.4. | 6 |
| `Handle(ctx, events.Event) error` (`events.Sink`) | `internal/events/events.go` | Marks sources dirty; no I/O ([04](04-plugin-seam.md), section 4.3) | 7 |
| `Jobs() []worker.Job` (`modules.Jobber`) | `internal/modules/modules.go` | `goals.sources` (section 9) | 7 |
| `Start(ctx) error` (`modules.Starter`) | `internal/modules/modules.go` | Marks every source dirty, so the first tick after a boot or a switch-on reads everything | 7 |

It does not implement `home.GoalOfferer`: Goals offers nothing to itself. It does not implement `home.Integrator`: an outside system belongs to the module that declares it.

### 3.2 The year service (`internal/year`)

| Implements | What it does | Phase |
|---|---|---|
| `Routes` | `get-goal-reset`, `put-goal-reset` (section 5.5) | 6 |
| `Jobs` | `goals.reset` (section 9) | 6 |
| `Seed` | One finished reset with check-ins | 6 |
| `Current` (`home.YearSource`) | The signature on main is kept because `internal/home` names it. It answers today's calendar year and, as the word, the name of the first top container that is not put away and whose dates contain today; `ok` is false when there is none. No year and no word is stored, and nothing in Goals reads it. | 6 |
| `Dates` (`home.DateContributor`) | Kept, and returns nothing. A date that is not a goal's belongs to Calendar. | 6 |

### 3.3 What Goals reads from other modules

Only through `s.deps.Src`, filled by `modules.connect` after every service is constructed, so never read in `New`.

| Reads | For | Phase |
|---|---|---|
| `Src.GoalOffers` (**new**, [04](04-plugin-seam.md)) and `home.LiveGoalOffers` (**new**) | The offered types, their choices and their readings | 7 |
| `kit.IntegrationState` for an offer's `Integration` key | "Not connected" on a goal's source, worked out on read and never stored | 7 |
| `kit.ModuleOn(ctx, d home.Deps, id string) (bool, error)` (**new**, B7, P7.1) | Whether a source's module is on, asked by the job `goals.sources` to know whether a source is paused (no column: the pause day is the day of the last read). The module's name on the paused line ("Paused · <module> is switched off") is looked up by the screen from the platform's module list, by the `module` id in `GoalSourceState`; it is never a literal in Goals. | 7 |

`home.ChoreSource.Travel` exists on main and the old design proposed skips from it at the reset. That is not built: a skip is made by a parent on the goal's page and time away by a parent for a person or the household (section 5.3), and Goals reads no other module for either.

## 4. Conventions every operation follows

- Everything is under `/api/v1`. Paths are plural nouns, one level of nesting, an action is a noun under the thing. `POST` makes a thing and answers 201 with it, `PUT` replaces the thing at its address and answers 200 with it, `DELETE` answers 204 (`docs/api.md`, section 2).
- Every operation is built with `kit.Op(id, method, path, summary, tag, capability, ...)`, tag `Goals`, with validation tags on its wire struct.
- A handler ends in `kit.Fail(ctx, s.deps.Log, err)` and never writes a status code. It says no with `kit.Refuse` (409, a sentence), `kit.Invalid` (422, a sentence), `kit.When` (a store error given the module's sentence), `home.ErrForbidden` (403) or `store.ErrNotFound` (404). Goals adds no failure code. Inside a request it logs through `kit.Log(ctx, s.deps.Log)`.
- No error message, log line or `kit.Record` fact carries a value. `quantity.Quantity` has no `String`, and its `LogValue` prints `[amount]`.
- Every list answers as an object with one plural key. A list by date embeds `kit.DayRange` (`from`, `to`, at most 400 days); a list by person embeds `kit.ForPerson`.
- Every write names what it tells: `kit.Tells(event, topics...)`. A handler never calls the bus. The two exceptions are in section 7.

Who may call, in the tables below:

| Word | Means |
|---|---|
| wall | `auth.CapWall`: an enrolled screen, a signed-in person or a token. Every read. |
| wall + rule | Registered at `auth.CapWall`; the handler applies a rule from `can.go` (section 6.3). Main has no capability between "any screen" and "a parent", and none is added. |
| parent | `auth.CapParent`. |

`TestEveryOperationEnforcesItsCapability` (`internal/httpapi/auth_test.go`) calls each operation as every kind of caller with the body `{}` and the id 999999 and fails on a 403 for a caller that holds the capability, unless the operation is in `forbiddenInHandler`. So each "wall + rule" handler finds its goal or entry first, answering 404 for one that does not exist or that the viewer may not see, and only then applies its rule. Nothing is added to `forbiddenInHandler`.

## 5. Endpoints

The request and response types are those of section 10. "Tells" lists the event and its topics. The phase is where the operation first answers.

### 5.1 Reads (`routes_read.go`, `routes_lookback.go`, `routes_putaway.go`)

Every read asks `kit.Sees` once and answers for its reader (section 6.2).

| Operation id | Method and path | Who | Answers | Does | Phase |
|---|---|---|---|---|---|
| `list-goal-types` | GET `/goal-types` | wall | `GoalTypeList` | The catalog: the five built-in types, then (from phase 7) each offer whose module is on, from `home.LiveGoalOffers`. | 3 |
| `list-goal-containers` | GET `/goal-containers?state=` | wall | `GoalContainerList` | The whole tree as one flat list in tree order, each container with its `parentId`, `depth`, path and its roll-up for this reader. `state` is `enum: live,put_away,all`; without it, live. A container is put away when it or anything above it is. With no container at all the list is empty; no starter names are offered. | 3 |
| `get-goal-container` | GET `/goal-containers/{id}` | wall | `GoalContainerDetail` | The container, its path, and what it directly holds that the reader may see. For a put-away container: what was in it on the day it was put away, as it stood then. | 3 |
| `list-goal-container-entries` | GET `/goal-containers/{id}/entries?from=&to=` | wall | `GoalEntryList` | The entries of every goal inside the container, at any depth, that the reader may see, newest first, each with `goalId` and `goalTitle`. | 3 |
| `list-goals` | GET `/goals?from=&to=&containerId=&personId=&state=&module=` | wall | `GoalList` | What every board, tile and Admin list reads. `from`, `to` and `state` are the two tables under this one. `containerId` answers every goal under that container at any depth. `personId` answers what that person owns, not what they support. `module` (phase 7, P7.6) narrows the list to goals whose live source's `module` equals the value; the value is data and Goals compares it and nothing else. | 3, 7 |
| `get-goal` | GET `/goals/{id}` | wall | `GoalDetail` | One goal: tracks, steps, people, revisions, skips, its source, its container path, and the goals before and after it in its series. A track's `record` holds the newest 53 marks. | 3 |
| `get-goal-series` | GET `/goal-series/{id}?span=` | wall | `GoalDetail` | The newest goal of that series the reader may see; what a tile and the sheet `goals.goal` read, since both are keyed by series id. 404, as for a missing id, when the reader may see none of it. A track's `record` holds the newest 53 marks. `span` is `enum: period,year,all` and sets how far `series` reaches: left out or `period`, the running period (the whole life so far for a goal by a date); `year`, the 366 days up to today, and no further back than `all` reaches; `all`, back to the start of the first goal reached through "do again" (`repeat`) links, never through a replacement. One point per day up to 400 days, then one per week, so at most 400 points per track. | 3 |
| `list-goal-entries` | GET `/goals/{id}/entries?trackId=&from=&to=` | wall | `GoalEntryList` | Entries in a range of days, voided ones included and marked, with the "possible duplicate" flag worked out on read. | 3 |
| `list-all-goal-entries` | GET `/goal-entries?from=&to=&personId=` | wall | `GoalEntryList` | Entries across every goal the reader may see, newest first, voided ones included and marked, each with `goalId` and `goalTitle`. Embeds `kit.DayRange`. `personId` narrows to entries for that person. | 3 |
| `get-goal-pace` | GET `/goal-pace?typeKey=&frame=&period=&startOn=&dueOn=&targetMilli=` | parent | `GoalPaceOffer` | What the form's "Keep pace by…" shows for a goal as it is being stated: whether to ask, the rhythms on offer, the one chosen first, and for each the share that would come due and its sentence, and `canCatchUp` for the statement. It is `types.Pace` worded by the service. Reads nothing from the database. | 5 |
| `list-goal-skips` | GET `/goal-skips?goalId=` | wall | `GoalSkipList` | The skips (kinds `skip` and `paused`) of goals the reader may see. `reason` is sent on a `skip` only to a parent (or an admin-scope token) and is empty for anyone else; a `paused` row's reason is Goals' own words and goes to everyone. | 5 |
| `list-goal-away` | GET `/goal-away` | wall | `GoalAwayList` | Every stretch of time away, for a person or the household, newest first. It names people and days and no goal. `reason` is sent only to a parent (or an admin-scope token) and is empty for anyone else. | 5 |
| `list-goal-entry-edits` | GET `/goal-entries/{id}/edits` | parent | `GoalEntryEditList` | The recorded history of one hand entry: each change with what it was, what it became, who and when. | 5 |
| `list-goal-put-away` | GET `/goal-put-away` | wall | `GoalPutAwayList` | The read behind the "Put away" list ([02-model.md](02-model.md), section 11.1; [05](05-widgets-and-boards.md), section 10). One `GoalPutAwayGroup` for every put-away container the reader may see, newest `put_away_on` first, under the name it had, with the goals that were in it on that day at any depth, each scored as of that day; a goal that was kept going is listed with its `keptIn` words. Then one last group with no `container`, holding every closed goal whose container is live, newest `closed_on` first, each with its `containerPath`. Archived goals are not in it. | 6 |
| `get-goal-lookback` | GET `/goal-lookback?from=&to=&containerId=` | wall | `GoalLookback` | The tree of containers, live and put away, that held a goal whose life overlaps the range, each with its roll-up as of the range's end or the day it was put away, and one `GoalLookbackLine` per goal. With `containerId` and no dates it uses that container's own dates, or for a put-away container with none, its earliest goal's start to the day it was put away. It carries `ranges`, the quick picks. It does not embed `kit.DayRange`: it answers lines, not rows, so its range has no 400-day limit. | 6 |

`list-goal-containers`, `list-goals`, `list-goal-container-entries`, `list-all-goal-entries`, `list-goal-put-away` and `get-goal-lookback` each carry `isMoreForParents` (D4): true when at least one thing was left out for this reader. It is one bit. No count and no name is sent.

The `state` values of `list-goals`. They are the three values of `Goal.state` (section 10.1) and one more for archived goals:

| `state` | A goal that |
|---|---|
| `active` | Has no outcome, is not archived, and has at least one live track short of its target (or has no target, or is a date goal). |
| `done` | Has no outcome, is not archived, and every live track has reached its target. It is still open: the screen proposes "Mark done", and nothing closes it but `close-goal`. |
| `closed` | Has an outcome (`reached`, `missed`, `dropped`, `replaced`) and is not archived. |
| `archived` | Has `archived_at` set, whatever else is true of it. |

What `list-goals` answers. `from` and `to` come both or neither; one alone is a 422, as is a `to` before `from` or a range longer than the 400 days `kit.DayRange` allows. The input does not embed `kit.DayRange`, because that type reads "no range" as today alone and this route reads it as "live today".

| `from`, `to` | `state` | Answers |
|---|---|---|
| none | none | Every goal live today: started, not closed, not archived, in a container that is not put away |
| none | `active` or `done` | The same, narrowed |
| none | `closed` | Every closed goal that is not archived, whatever its container |
| none | `archived` | Every archived goal |
| given | none | Every goal that is not archived whose life overlaps the range |
| given | a state | The same, narrowed |

A `to` later than today is read as today for scoring. A goal that starts tomorrow is not live today. Nothing in the route asks for a year.

### 5.2 Entries (`routes_entries.go`)

| Operation id | Method and path | Who | Body, answer | Tells | Does | Phase |
|---|---|---|---|---|---|---|
| `create-goal-entry` | POST `/goals/{id}/entries` | wall + rule `mayLog` | `GoalEntryInput`, `GoalEntry` | `goal.logged` on `goals`, `todos` | Logs by hand. `value` is whole thousandths with no more decimal places than the goal shows, or 422. `personId` is who did it, read through `kit.DoneBy`. `via` is `enum: hand,reset`. A tick already there on that track and day writes nothing and answers the entry that exists. Refused with a sentence when the entry is dated before the goal's start, the goal is closed or paused, or the goal's type takes no hand entry. This is also the quick-log: a tile's one-tap control sends the type's first quick-add. | 5 |
| `update-goal-entry` | PUT `/goal-entries/{id}` | wall + rule `mayChangeEntry` | `GoalEntryInput`, `GoalEntry` | `goal.logged` on `goals`, `todos` | Changes a hand entry's value, day, note or detail, at any time. One row is written to the entry's edit history in the same transaction. Refused (409) for a copied entry: it is corrected at its source. | 5 |
| `delete-goal-entry` | DELETE `/goal-entries/{id}?personId=` | wall + rule `mayChangeEntry` | none | `goal.logged` on `goals`, `todos` | Removes a hand entry, at any time, by setting `voided_at`; the row and its history stay. It is the only way to un-tick. Refused (409) for a copied entry. | 5 |

### 5.3 Containers, goals, skips and time away (`routes_containers.go`, `routes_goals.go`)

All are `parent`. Every write that can change a due date or who sees one names the `calendar` topic.

| Operation id | Method and path | Body, answer | Tells | Does | Phase |
|---|---|---|---|---|---|
| `create-goal-container` | POST `/goal-containers` | `GoalContainerInput`, `GoalContainer` | `goal.changed` on `goals`, `todos`, `calendar` | Makes a container at the end of its siblings. Optional `goals`: whole goal inputs made inside it in the same transaction ("a heading with one goal for each"). Optional `seenBy` writes its first visibility rule in that transaction (`kit.Show`, S3). Refused (409) under a container that is put away or already four deep. Touches no board. | 5 |
| `update-goal-container` | PUT `/goal-containers/{id}` | `GoalContainerInput`, `GoalContainer` | `goal.changed` on `goals` | The same input whole, without `goals` and `seenBy`, with `sortOrder`. A new `parentId` moves it with everything inside and re-numbers the depths under it in the same transaction. Refused (409) for a put-away container, a move into itself or under itself, a move that would pass four levels, and a move that would show something to more readers unless `isSeenByMoreAccepted` is set (section 6.2). | 5 |
| `delete-goal-container` | DELETE `/goal-containers/{id}` | none | `goal.changed` on `goals` | Removes one made by mistake: it holds nothing and no goal was ever in it. Anything else answers `store.ErrReferenced` (409) and is put away instead. It removes the board `goals.container.<id>` with `s.deps.DB.BoardDelete`. | 5 |
| `put-away-goal-container` | PUT `/goal-containers/{id}/put-away` | `GoalContainerPutAwayInput`, `GoalContainer` | `goal.changed` on `goals`, `todos`, `calendar` | Puts a container away with everything in it. One line per goal still open anywhere inside: close it with an outcome, or keep it going in a container that is staying, as a dated move. One transaction. Refused (422) while an open goal has neither, and (409) when it is already put away, so a retry doubles nothing. Phase 5 builds it for a container with no open goal inside; phase 6 adds the lines. Touches no board. | 5, 6 |
| `restore-goal-container` | DELETE `/goal-containers/{id}/put-away` | none | `goal.changed` on `goals` | Brings a container back. Its goals stay as they are. Refused (409) while a container above it is put away. | 5 |
| `create-goal` | POST `/goals` | `GoalInput`, `GoalDetail` | `goal.changed` on `goals`, `todos`, `calendar` | Goal, people, tracks and steps in one call, live at once, in a container that is not put away. Optional `seenBy` as above. From phase 7, a goal of an offered type carries `picked`; the handler checks it with the offer's `Check`, writes the source row and runs one read before it answers ([04](04-plugin-seam.md), section 4.3). Refused when the type is not in the catalog right now. Touches no board. | 5, 7 |
| `update-goal` | PUT `/goals/{id}` | `GoalInput`, `GoalDetail` | `goal.changed` on `goals`, `todos`, `calendar` | The whole input again. A changed target, start value, floor, date, period, weekdays, frame, rhythm or container needs `reason` and `effectiveOn` and writes revisions; a changed type or tracking needs `reason` and is checked with `types.CanBecome`. `isStreakKept: false` starts the streak again from `effectiveOn`. `isCatchUp` may be true only when the type allows the switch. A change that needs a replacement is a 422 whose sentence points to it. A move that shows the goal to more readers is refused (409) unless `isSeenByMoreAccepted` is set. | 5 |
| `create-goal-replacement` | POST `/goals/{id}/replacement` | `GoalInput`, `GoalDetail` | `goal.changed` on `goals`, `todos`, `calendar` | "Change what kind of goal this is". One transaction closes the old goal as `replaced` and makes the new one linked to it. Refused (409) when the goal already has a live goal after it. | 5 |
| `delete-goal` | DELETE `/goals/{id}` | none | `goal.changed` on `goals`, `todos`, `calendar` | Removes a goal that has no entries, live or voided. Removing a replacement reopens the goal it closed. Refused (409) otherwise; such a goal is archived. | 5 |
| `close-goal` | PUT `/goals/{id}/outcome` | `GoalOutcomeInput`, `GoalDetail` | `goal.changed` on `goals`, `todos`, `calendar` | Puts a goal away with an outcome: reached, missed or dropped. | 5 |
| `reopen-goal` | DELETE `/goals/{id}/outcome?containerId=` | none | `goal.changed` on `goals`, `todos`, `calendar` | Brings a goal back. `containerId` names a container that is not put away and is required when its own is. Refused for a goal closed as `replaced` while its replacement is live. | 5 |
| `archive-goal` | PUT `/goals/{id}/archive` | none, `GoalDetail` | `goal.changed` on `goals`, `todos`, `calendar` | Sets `archived_at`: a goal made by mistake that should show nowhere. Never deletes. | 5 |
| `restore-goal` | DELETE `/goals/{id}/archive` | none | `goal.changed` on `goals`, `todos`, `calendar` | Clears `archived_at`. | 5 |
| `create-goal-skip` | POST `/goal-skips` | `GoalSkipInput`, `GoalSkip` | `goal.changed` on `goals`, `todos` | "Skip this week": skips one window of one goal, for one person or everyone in it. The body names a day (`on`), past, today or to come; the server skips the window that holds it (`score.WindowOf`). The goal must be seen (404), open (409) and have a window (422). The same goal, person and window twice is 409. | 5 |
| `delete-goal-skip` | DELETE `/goal-skips/{id}` | none | `goal.changed` on `goals`, `todos` | "Undo": takes a parent's skip back. A `paused` row is removed the same way. A time-away row is not found here (404). | 5 |
| `create-goal-away` | POST `/goal-away` | `GoalAwayInput`, `GoalAway` | `goal.changed` on `goals`, `todos` | "Time away": a range of days, at most 366, for one person or, with `personId` left out, the whole household. It pauses every goal of theirs at once ([02](02-model.md), section 10). A range that overlaps one already stored for the same person (or for the household) is 409. | 5 |
| `delete-goal-away` | DELETE `/goal-away/{id}` | none | `goal.changed` on `goals`, `todos` | "Undo": takes time away back. | 5 |
| `create-goal-repeat` | POST `/goals/{id}/repeat` | `GoalRepeatInput`, `GoalDetail` | `goal.changed` on `goals`, `todos`, `calendar` | "Do this again", for a goal with an end date. Refused (409) when the goal already has a live goal after it or has no end date. From phase 7 the old goal's source is ended on its last day and the same pick starts on the new goal the next day. | 6, 7 |

### 5.4 The plug-in seam's operations (`routes_sources.go`, phase 7)

Goals holds no module's name in any of these: a type key and a field key are path values, and what was picked is an opaque map handed back to the offer.

| Operation id | Method and path | Who | Body, answer | Tells | Does |
|---|---|---|---|---|---|
| `list-goal-type-choices` | GET `/goal-types/{key}/fields/{field}/choices` | parent | `GoalChoiceList` | | What one field of an offered type can be set to, from the offer's `Choices`, run in this request so the module applies `kit.Sees` to its own things. A choice carries no amount. The path mirrors the platform's `list-integration-choices`. 404 for a built-in type, an unknown field, or an offer whose module is off. |
| `check-goal-type` | POST `/goal-types/{key}/check` | parent | `GoalSourceCheckInput`, `GoalSourceCheck` | `kit.Quiet("it reads and changes nothing")`, `kit.Status(200)` | What the form shows once something is picked: the offer's `Check` (can it be read), `Since` (how far back), `Suggest` (a target to copy once) and `Open` (the label and address of where the number is kept). The path mirrors `check-integration`. |
| `put-goal-source` | PUT `/goals/{id}/source` | parent | `GoalSourceInput`, `GoalDetail` | `goal.changed` on `goals`, `todos` | "Pick again": ends the goal's live source row today and starts a new one with the new pick, reading from today. Runs one read before it answers. Refused for a goal of a built-in type. |
| `delete-goal-source` | DELETE `/goals/{id}/source` | parent | none | `goal.changed` on `goals`, `todos` | "Keep logging by hand": ends the source row and changes the goal's type to the generic built-in of its shape, as a dated `type_key` revision. Allowed when the offer is gone from code or allows hand entries beside it; otherwise refused (409) with a sentence that points to "Put away". |

### 5.5 The weekly reset (`internal/year/routes.go`, phase 6)

| Operation id | Method and path | Who | Body, answer | Tells | Does |
|---|---|---|---|---|---|
| `get-goal-reset` | GET `/goal-resets/{monday}` | wall | `GoalReset` | | Last week per goal the reader may see, the check-in notes, and next week's asks. A plain read: nothing "starts" a reset and no row is written. The path value is any day; the answer is for the latest Monday-to-Sunday week ending on or before it, and its `monday` says which. |
| `put-goal-reset` | PUT `/goal-resets/{monday}` | wall | `GoalResetInput`, `GoalReset` | `goal.reset.saved` on `goals` | The whole reset: one note per goal and `isFinished`. The path value must be a Monday, the one `get-goal-reset` answered with. Creates the row if it is missing. A note for a goal the caller may not see is left as it was. Finishing clears the `goals.reset` notice. Entries logged at the reset are ordinary `create-goal-entry` calls with `via: reset`. |

### 5.6 Not goals routes

| Need | The platform's route |
|---|---|
| Settings | `GET` and `PUT /modules/goals/settings` (`get-module-settings`, `update-module-settings`, `internal/httpapi/routes_modules.go`) |
| Arrangements | `GET`, `PUT`, `DELETE /boards/{key}` (`internal/httpapi/routes_boards.go`). Goals keeps no layout. Who may arrange is the platform's rule (`canArrange`): a parent any board, a person their own page `me.<id>`; every Goals board has another key, so a parent arranges it. `GET` says `canArrange` and the two writes answer 403 to anyone else. |
| Which Goals pages a reader may open | `GET /modules` (`pages`), from the module's `Pages` in `internal/modules/modules.go`. A parent hides or shows a page in Admin, Visibility. |
| To-do ticks | `PUT` and `DELETE /todos/{source}/{id}/done` with source `goal` (`internal/httpapi/routes_todos.go`) |
| Who sees a thing, after it is made | Admin's visibility route. A goal's settings say who sees it and link there. |
| Who is here | `POST /session/pin` on main; `POST /session/face` is **new** (P1) |
| An outside system: connecting, reading now, its log | `/integrations/...` and `GET /logs`, all the platform's. Goals registers no route for an outside system. |
| Who did what | `GET /logs`, a parent's. The server writes every goals write into it by itself. |

### 5.7 Not scheduled

Grants that let a kid change a goal (`goal_grants`, `list-`, `create-` and `delete-goal-grant`, a `mayManage` rule, `update-goal` re-registered at `auth.CapWall`) are sketched in [../build/phase-09-later.md](../build/phase-09-later.md). Until then every managing write is `auth.CapParent`. The activity log, its import route and the Strava integration are not part of Goals: they belong to a future Workout module ([09-plugins.md](09-plugins.md)).

## 6. Who sees and who may change

The rules themselves are [06-people-and-visibility.md](06-people-and-visibility.md). This section is where each is applied in code.

### 6.1 Things (`things.go`)

The service implements `home.Visibles`. `Things` lists, in tree order, each after the thing it is in:

| Thing | `ID` | `Parent` | `Open` |
|---|---|---|---|
| All of it | `goals.everything` | none | true |
| A container, put away or not | `goals.container.<id>` | the container it is in, or `goals.everything` | true |
| A goal, archived or not | `goals.goal.<seriesId>` | its container | true |

- `Open` is true for every goal. There is no rule by type or by unit: a goal the parents want to themselves is given a rule by the person who makes it. An offer may make the form's "Who sees it" start on "Parents only"; that is a prefill and writes a rule like any other choice. An offer with `Goal: OutputGoalLocked` (Money's two, which read real amounts) makes "Parents only" a rule: `create-goal` refuses any other `seenBy`, and no later write may widen the goal (R12.6).
- A goal's thing is named by its series id, so a goal done again or replaced keeps its rule, and a moved goal keeps its id. Archived goals and put-away containers stay listed so their rules are kept.
- The chain handed to `Sight.Can` is the goal, then each container up, then `goals.everything`. The module's thing for whatever a goal's source picked is not in the chain ([04](04-plugin-seam.md), section 8).

### 6.2 `kit.Sees` and `kit.SeesAs`

| Where | Call | Effect |
|---|---|---|
| Every read handler | `kit.Sees(ctx, s.deps.DB)` once, then `sight.Can(true, chain...)` per goal and container | A list leaves out what `Can` refuses. One thing asked for by id answers `store.ErrNotFound`. |
| Every write handler | The same, before any rule | A thing the caller may not see is 404 before 403 or 409 can say it exists. |
| A list's `isMoreForParents` | `sight.Kept()` (**new**, D4) | One bit. |
| The roll-up | The same `Sight`, per goal under the container | Counts only what this reader may see. A container holding only what the reader may not see reads as an empty one. |
| `Todos`, `Dates`, and the methods `internal/year` calls | `kit.SeesAs(ctx, s.deps.DB, viewer)`: these are handed a viewer, not a request | An ask or a date of a goal its viewer may not see is left out. |
| A move (`update-goal`, `update-goal-container` with a new place) | `kit.SeesAs` twice for a screen with nobody signed in (`auth.Principal{Kind: auth.KindDevice}`), with the old chain and the new | When that viewer would see after the move something it does not see before, the write answers 409 with a sentence unless `isSeenByMoreAccepted` is set. A move that hides something asks nothing. |
| An event's data | `kit.SeesAs` for the same bare-screen viewer | Section 7. |
| A new thing's first rule | `kit.Show(ctx, tx, thing, audience, personIDs)` (**new**, S3) inside the create's transaction | A goal made "Parents only" is never in a device's list between two requests. |

The module's pages are things too (`goals.page`, `goals.page.year`, `goals.page.reset`), but they are the platform's: `internal/modules` lists them, `GET /modules` cuts them down for the reader, and the shell leaves a hidden page out of the dock and the router (`docs/visibility.md`, "Pages"). `things.go` does not list them, they are not in any goal's chain, and hiding the Goals page hides no goal: a goal tile on another board still shows a reader what they may see.

Goals never names `visibility_rules` and never reads a rule. Whoever is sent a goal is sent all of it: amounts, series, entries, notes, revisions. There is one form of every wire type and no switch for amounts.

### 6.3 Who may log and change an entry (`can.go`)

`kit.OnlyOwner` is not used: nothing in Goals is private to one person, since who sees a goal is the thing's rule. `kit.ActFor` is used as it stands and is not rewritten.

| Rule | Steps, in order |
|---|---|
| `mayLog(ctx, goal, track, step, personID)` | 1. The goal is one the caller may see, or 404. 2. `kit.DoneBy(ctx, people, personID)` (**new**, P2) answers who it is done by and who entered it. A screen with nobody signed in is refused: "Tap your face first." A service token never logs by hand. A proxy sign-in with no linked person is refused: "Link this sign-in to a person in Admin to log." 3. `kit.ActFor(ctx, doneBy)`: a parent for anyone, a kid for themselves. 4. The doer may hold this number: their own track; the shared track of a goal they own; a household track, which is everyone's. A parent naming a kid passes when that kid may hold it. A parent names the other parent only on that parent's own track; on a shared or household track it is `kit.Refuse("They log this one themselves.")`. 5. A gate step takes a parent. 6. The goal's type takes hand entries. Anything else is `home.ErrForbidden`. |
| `mayChangeEntry(ctx, goal, entry, personID)` | The caller is read as for `mayLog`. Allowed at any time for the person the entry is for, for whoever entered it, and for a parent. Never for a copied entry. |

What is written:

| Entry on | `person_id` | `recorded_by_id` |
|---|---|---|
| A person's own track | The doer | The signed-in person |
| A shared track | The doer, who is one of the owners | The signed-in person |
| A household track | Empty: the entry credits the household, never the person who tapped | The signed-in person, kept for the audit trail only and never shown beside the entry |
| A copied reading | The reading's person, or empty | Always empty |

A locked screen answers 423 to every write that is not a parent's before any goals rule runs. That is the platform's, and Goals handles nothing for it.

## 7. Events and topics

A screen is told which topics to refetch and nothing else. Goals has four events.

| Event | Topics | Published by | Data (`kit.Says`) |
|---|---|---|---|
| `goal.changed` | `goals`, and `todos` and `calendar` where section 5 says | The platform, from `kit.Tells`, after the handler succeeds | None |
| `goal.logged` | `goals`, `todos` | The platform, from `kit.Tells`; and `SetDone` for itself (below) | `{goalId, trackId, on}` only for a goal a screen with nobody signed in may see. Never a value. Otherwise none, so no webhook hears it. |
| `goal.reset.saved` | `goals` | The platform, from `kit.Tells` | None |
| `goal.synced` | `goals`, `todos` | The job `goals.sources`, on `s.deps.Bus`, after a run that changed entries | None |

- The module's topic is its id, `goals`. `todos` and `calendar` are the platform's.
- Two places publish for themselves, because neither is a handler with a `kit.Tells`. The job has no request. `SetDone` is called by the platform's to-do routes, which are registered with `kit.Touches("todos", "stars")` and publish nothing; the seam's comment says a source "publishes the source's own event". Without it a goal tile would stay stale after a tick on the to-do list.
- Goals hears events as a sink only to mark sources dirty ([04](04-plugin-seam.md), section 4.3): an event whose topic is the id of a module with offers, `integration.synced` after a module's sync, and `module.updated`. It publishes nothing from `Handle`.
- The platform's `day.changed` (`internal/home/dayjob.go`) already names the `goals` topic, so every screen refetches at local midnight. Nothing is stored per period and there is no nightly goals job.

## 8. The seams Goals fills in `internal/home`

### 8.1 What changes in `internal/home`

| Change | Step |
|---|---|
| `Sources.GoalOffers`, `GoalOfferer`, `GoalOffer` and its types, `LiveGoalOffers`, `ValidGoalOffer`, `ValidGoalOffers` (all **new**) | P2.5 |
| `GoalSource`, its types and `Sources.Goals` removed | P3.6 |
| `Todo.NeedsPerson` and `Todo.OwnerIDs` (**new**, S4); `SetDone` gains `personID` | P6.3 |

### 8.2 To-dos (`todos.go`, P6.4)

- The source's key is `goal`, as the stub's is. A goal's to-do is its track's ask for the rhythm that is running, in words and never with an amount.
- It is never late. It stays on the list while its rhythm runs and goes when the ask is met or the rhythm ends. A monthly ask stays on the list the whole month. `Due` follows the rhythm: `home.DueToday` for a day, `home.DueLater` for a week, `home.DueMonth` for a month or longer.
- A per-person track's ask is that person's to-do. A shared goal's ask is **one** to-do that shows every owner, and any of them completes it; the owners are equal. A household goal is not an individual ask and sends no to-do.
- `home.Todo` on main has one `PersonID` and a `HelperIDs` list meant for a lead and helpers. Equal owners do not fit it. S4's change to `home.Todo` adds `OwnerIDs`, the people a to-do belongs to equally (`ownerIds` on the wire, beside `isPersonNeeded`); `PersonID` is kept only to place the row.
- Every goal ask sets `NeedsPerson`, so the list asks "Who is it?" first when nobody is here. The platform's two to-do routes take an optional `personId` (S4) and hand it to the source.
- `SetDone` applies `mayLog` on a tick and `mayChangeEntry` on an un-tick, writes the same entry a tile tap would (origin `todo`), and publishes `goal.logged`.
- A to-do id must match the platform's pattern `^[0-9]+(-[0-9]+)*$`. A goal ask's id is `<trackId>-<yyyy>-<mm>-<dd>` (the first day of the rhythm it is for) or `<trackId>-0-<stepId>` for a step.
- A paused goal sends no to-do.
- A goal whose type's `Hand` is `GoalHandNone` sends no to-do (from phase 7, P7.6): there is nothing a person can do for it in Goals.

### 8.3 Calendar dates (`dates.go`, P6.4)

The goals service contributes its goals' due dates as `home.Event`s of kind `goal`, with `Editable` and `Repeating` false, for goals the viewer may see. It stores no calendar entry and writes nothing to an outside calendar. Calendar asks every contributor whatever its module's switch says; leaving out a switched-off module's dates is the platform's own issue and not a Goals change.

## 9. Jobs

Both come from `Jobs() []worker.Job`. The platform rests a module's jobs while the module is off (`whileOn` in `internal/modules/modules.go`).

| Job | Service | Every | Does | Says |
|---|---|---|---|---|
| `goals.sources` (phase 7) | goals | One minute | Reads the sources marked dirty; once an hour reads every live source. Skips a paused source, asking `kit.ModuleOn` for each source row's `module` and the registry for its offer key. The copy, the supersede rule and the lifecycle are [04](04-plugin-seam.md), sections 4 and 7. | `kit.Record`, kind `sources`; publishes `goal.synced` when entries changed |
| `goals.reset` (phase 6) | year | Fifteen minutes | On the household's reset weekday (`household_settings.reset_weekday`, read through the store) it raises the `goals.reset` notice for that week; it clears it when the reset is finished or the day is over. | `kit.Record`, kind `reset`, only when it raised or cleared |

The intervals are proposals; the phase documents may change them.

## 10. Wire types (`internal/wire/goals*.go`)

Each is added to the list in `internal/wire/wire_test.go`, has a builder in `web/src/test/wireFixtures.ts`, and every `enum` tag has a matching `tstype`. After a change: `make types` and `make openapi`, committed in the same change. A phase's contract step writes every type its web steps will read.

Rules for all of them:

- Every name starts with `Goal`: `Goal` is read, `GoalInput` is written, `GoalList` is a list. A yes-or-no is `isX`, `hasX` or `canX`.
- A value is whole thousandths as an integer, in a field whose name ends `Milli`; the client formats it with the unit's `decimals` through `lib/quantity.ts` (S1). `docs/api.md` says whole cents; P3.3 amends it.
- A day is `YYYY-MM-DD`. Words a tile shows (`healthLabel`, `standing`, an ask's text) are worded by the server.
- A type key, an offer's field key and a picked value are plain strings. No enum lists modules, and no field exists for one module ([04](04-plugin-seam.md), section 9, line 8).
- The client never decides by role. It reads the `can` objects.

### 10.1 Read

| Type | Holds |
|---|---|
| `Goal` | `id`, `seriesId` (what a tile is keyed by), `containerId`, `containerPath` (`[]GoalContainerRef`, stopping at the nearest container the reader may see), `continuesGoalId`, `continuesKind` (`repeat`, `replacement`), `continuedByGoalId`, `title`, `shortTitle`, `logLabel` (the words on the Log button, at most 24 characters; left out when empty, the button says Log), `isUnderPlus` (listed under the + on the screen), `typeKey`, `shape`, `frame`, `rhythm`, `period`, `weekdays`, `aggregate`, `isStepsOrdered`, `unit` (`GoalUnit`), `audience`, `tracking`, `ownerIds`, `supportIds`, `state` (`active`, `done`, `closed`, as section 5.1 defines them; an archived goal keeps the one it had and carries `archivedAt`), `outcome`, `archivedAt`, `startOn`, `dueOn`, `daysLeft`, `isCatchUp`, `tracks`, `source` (`GoalSourceState`, absent for a built-in type), `drawings`, `can` (`GoalCan`) |
| `GoalTrack` | `trackId`, `personId` (empty for the shared or household number), `fraction`, `dueFraction`, `pace`, `running`, `health` (`on_track`, `push`, `behind`, `over`, `none`), `healthLabel`, `tone` (`enum: quiet,calm,good,attention,alert`; `quiet` when `health` is `none`), `standing`, `standingInWords` (the same sentence holding no digit of an amount; may be empty), `hasReachedTarget`, `streak`, `record`, `lastOn`, `lastLabel`, `ask`, `cells`, `series`, `amounts`, `can` (`GoalTrackCan`). The meaning of each computed field is [03-scoring.md](03-scoring.md). |
| `GoalUnit`, `GoalPace`, `GoalRunning`, `GoalStreak`, `GoalRecord`, `GoalAsk`, `GoalCell`, `GoalPoint`, `GoalAmounts`, `GoalHealthCounts` | The parts of a track and a roll-up. Their fields are section 10.3. |
| `GoalCan` | `canManage`; `canLogByHand` (false when the goal's type takes no hand entry, or the goal is closed or paused) |
| `GoalTrackCan` | `canLog` (the person signed in on this request may log it now); `logPersonIds` (who may log it as themselves, in family order: the track's person, a shared track's owners, everyone for a household track). The list does not depend on who is asking, so the screen can match it against who is here; the server decides again on the write. |
| `GoalSourceState` | `offerKey`, `module` (the id, for the platform's module name), `state` (`ok`, `partial`, `missing`, `not_connected`, `paused`, the last two worked out on read), `pausedReason` (`module_off` when the offer is still in the registry and its module is switched off, `gone` when the offer is gone from code; empty unless `state` is `paused`), `detail` (the offer's sentence, counts and no names), `lastReadAt`, `pausedOn`, `openLabel`, `openUrl`, `hand` (`none`, `beside`) |
| `GoalDetail` | A `Goal` plus `why`, `steps` (`GoalStep`, with `isGate`), `people` with notes, `revisions` (`GoalRevision`), `skips`, `picked`, `seenBy` (`GoalSeenBy`; sent only to a reader who may manage the goal, worked out with `kit.SeesAs`, reads no rule; from phase 5), and `before` and `after`, its neighbors in its series |
| `GoalList` | `goals`, `rollup` of what was asked for, `isMoreForParents` |
| `GoalEntry` | `id`, `trackId`, `stepId`, `on`, `valueMilli`, `personId`, `note`, `detail`, `origin` (`hand`, `todo`, `reset`, `source`), `isVoided`, `isEdited`, `isPossibleDuplicate`, `isSuperseded` (a voided hand entry whose place a fed entry took; from phase 7), `canChange`; on a container's list and on the list across every goal also `goalId` and `goalTitle`. Who entered it is not sent, with one exception: `enteredById` when the entry is for one parent and was entered by the other. |
| `GoalEntryList` | `entries`, `isMoreForParents` (a container's list and the list across every goal) |
| `GoalEntryEdit`, `GoalEntryEditList` | One recorded change: `at`, `byId` (absent for a supersede and a restore: only the job writes those, with nobody named), `kind` (`changed`, `removed`, `restored`, `superseded`: the wire words for the stored actions `edit`, `remove`, `restore`, `supersede` of `goal_entry_edits.action`, [02-model.md](02-model.md), section 13.4), and the old and new `on`, `valueMilli`, `note` and `detail`. The four pairs are set for `changed` and absent for the other kinds. `restored` and `superseded` are written from phase 7. |
| `GoalType`, `GoalTypeList` | `key`, `label`, `blurb`, `shape`, `direction`, `aggregate`, `unit`, `frames`, `periods`, `rhythms`, `quickAdds`, `drawings`, `canCatchUp`; and for an offered type `module`, `fields` (`GoalTypeField`: `key`, `label`, `help`, `kind` of `one`, `many`, `switch`, `isRequired`), `hand`, `audience` (the prefill), `openLabel` |
| `GoalChoice`, `GoalChoiceList` | `value`, `label`, `group`, `thing` |
| `GoalSourceCheck` | `state`, `detail`, `since`, `suggestedTargetMilli`, `openLabel`, `openUrl` |
| `GoalPaceOffer` | `isAsked`, `rhythms` (each with its share and sentence), `chosen`, `canCatchUp` (whether the goal as stated may show the catch-up switch: the type allows it and the goal stands alone) |
| `GoalContainer` | `id`, `parentId`, `depth` (1 to 4), `name`, `note`, `startOn`, `endOn`, `sortOrder`, `putAwayOn` (its own stamp), `isPutAway` (it or one above it), `path`, `rollup` |
| `GoalContainerRef` | `id`, `name` |
| `GoalRollup`, `GoalRollupPart` | `counts` (tracks by status), `worst`, `label` (the chip's sentence, empty when nothing inside has a status), `tone` (the enum of `GoalTrack.tone`), `parts` (`GoalRollupPart`: `tone`, `count`, `label`, in the chip's order, zero counts left out), `goalsOpen`, `goalsDone`, `byGoal` (open goals counted once each: `paused`, `done`, `over`, `behind`, `push`, `onTrack`, `none`, in that order of precedence, adding up to `goalsOpen`). Counts only: no percent and no amount. A paused goal is in neither count. |
| `GoalContainerList` | `containers`, `isMoreForParents` |
| `GoalContainerDetail` | The container with `containers` and `goals`, what it directly holds |
| `GoalLookback`, `GoalLookbackLine`, `GoalLookbackTrack`, `GoalLookbackRange` | `from`, `to`, `containers`, `lines`, `ranges`, `isMoreForParents`. A line: the goal; `containerId` it is listed under; `since`, `runsTo`, `keptIn` as words or empty; `result` (`reached`, `missed`, `dropped`, `replaced`, `going`); `tracks`, one `GoalLookbackTrack` per track: `trackId`, `personId`, `standing` (how it stood at the end, worded as a tile's standing line) and `inside` (what happened inside the range, worded from `score.Within`). A range, one quick pick: `label`, `from`, `to`, and `containerId` when the pick is a container's own dates. |
| `GoalPutAwayList`, `GoalPutAwayGroup`, `GoalPutAwayRow` | The list: `groups`, `isMoreForParents`. A group: `container` (a `GoalContainer` under the name it had, with `putAwayOn`; absent on the last group, the closed goals of live containers) and `goals`. A row: the `Goal`; `endedLabel` (the server's words, such as "Reached in October" or "Ended in December · 9 of 12"); `keptIn` (words, set for a goal that was kept going elsewhere, empty when the reader may not see where); `canRepeat` (it has an end date and no live goal after it). |
| `GoalSkip`, `GoalSkipList` | `id`, `goalId`, `personId` (left out: everyone on the goal), `fromOn`, `toOn`, `kind` (`enum: skip,paused`), `reason` (a `skip`'s is empty unless the reader is a parent), `createdById`, `createdAt` |
| `GoalAway`, `GoalAwayList` | `id`, `personId` (left out: the household), `fromOn`, `toOn`, `reason` (empty unless the reader is a parent), `createdById`, `createdAt` |
| `GoalReset` | `monday` (the Monday of the week the answer is for), `isFinished`, one row per goal with its tracks as they stood, its note and next week's asks |

### 10.2 Written

| Type | Holds |
|---|---|
| `GoalInput` | The definition: `containerId`, `title`, `shortTitle`, `logLabel`, `isUnderPlus`, `why`, `typeKey`, `aggregate` (`latest`, `best`; only where the type asks), `isStepsOrdered` (only where the type asks), `unit` (`GoalUnit`; only the parts the type leaves to the parent), `frame`, `startOn`, `dueOn`, `period`, `weekdays`, `rhythm`, `audience`, `tracking`, owners and supporters, one target per track, `steps`, `isCatchUp`; on a change also `reason`, `effectiveOn`, `isStreakKept`, `isSeenByMoreAccepted`, and on a change of `tracking` from shared to each `unownedEntries` (`give`, `leave`) and `unownedToPersonId` (required with `give`; a current owner); on create only `seenBy` (`GoalSeenBy`: `everyone`, `parents`, or `people` with ids; left out, the same as its container) and `picked` for an offered type |
| `GoalEntryInput` | `trackId`, `stepId`, `valueMilli`, `on`, `personId`, `note`, `detail`, `via` (`hand`, `reset`) |
| `GoalOutcomeInput` | `outcome` (`reached`, `missed`, `dropped`) |
| `GoalContainerInput` | `name`, `note`, `startOn`, `endOn`, `parentId`, `sortOrder`, `isSeenByMoreAccepted`; on create only `goals` and `seenBy` |
| `GoalContainerPutAwayInput` | `goals`: one of `{goalId, outcome}` or `{goalId, containerId}` per open goal inside |
| `GoalRepeatInput` | `dueOn`, `containerId` (where the repeat is made; left out, the old goal's container; required when that one is put away), `targets` (per track), `isStreakKept`. All optional. |
| `GoalSkipInput` | `goalId`, `personId` (optional), `on` (a day inside the window to skip), `reason` (optional, at most 80) |
| `GoalAwayInput` | `personId` (optional; left out, the household), `fromOn`, `toOn`, `reason` (optional, at most 80) |
| `GoalSourceCheckInput`, `GoalSourceInput` | `picked`: a map from field key to a list of values, at most 4 KiB |
| `GoalResetInput` | `checkins` (`goalId`, `note`), `isFinished` |

Removed with the old contract (R1): `wire.GoalSlice` and its drawing types in `internal/wire/shared.go`.

### 10.3 The parts of a track and a roll-up

These are the contract P3.3 writes and every widget of phase 4 reads. All are **new**. "From" names the field of the kernel's `score.Facts` or `score.Rollup` ([03-scoring.md](03-scoring.md), section 2.3) that `present.go` reads; where it says "the service", the value is not the kernel's. An absent field is left out of the JSON (`omitempty`), never sent as zero. Every sentence is worded by the service from the type's `Words` templates ([03-scoring.md](03-scoring.md), section 15). A fraction is a number from 0 to 1 worked out in `present.go` from the kernel's parts per thousand.

`GoalUnit` (on `Goal` and `GoalType`; from the goal's four unit columns, [02-model.md](02-model.md), section 7):

| Field | JSON type | Absent when | From |
|---|---|---|---|
| `kind` | string, `enum: none,count,distance,weight,duration,money,percent` | Never | `unit_kind` |
| `label` | string | Never (empty for `none`) | `unit_label` |
| `decimals` | integer, 0 to 2 | Never | `decimals` |
| `stepMilli` | integer | Never | `step_milli` |

`GoalPace` (`GoalTrack.pace`; the whole object is absent unless `Facts.HasDue`, so only a goal that adds up against a target has one):

| Field | JSON type | Absent when | From |
|---|---|---|---|
| `text` | string | Never | Worded from `Facts.Share` and the rhythm: "20 a month" |
| `textInWords` | string | Never (may be empty) | The same sentence holding no digit of an amount |
| `short` | string | Never | The same, for a small tile |
| `shareMilli` | integer | Never | `Facts.Share` |
| `dueMilli` | integer | Never | `Facts.Due` |
| `shortBy` | number, 0 or more | Never | `Facts.ShortPerMille` over 1000: how many rhythms' worth the track is short of what has come due; 0 when it is not short |

`GoalRunning` (`GoalTrack.running`; the whole object is absent when `Facts.Running` is nil). It is the rhythm or window that is running and is never part of the status:

| Field | JSON type | Absent when | From |
|---|---|---|---|
| `from`, `to` | string, a day | Never | `Running.From`, `Running.To` |
| `doneMilli` | integer | Never | `Running.Done` |
| `ofMilli` | integer | The goal has no target | `Running.Of` |
| `leftMilli` | integer | The goal is not a cap | `Running.Left` |
| `isMet` | boolean | Never | `Running.Met` |
| `fraction` | number, 0 to 1 | The goal has no target | `Running.Done` over `Running.Of`, held at 1 |
| `label` | string | Never | Worded: "12 of 20 this month", "42 left this week" |
| `labelInWords` | string | Never (may be empty) | The same sentence holding no digit of an amount |

`GoalStreak` (`GoalTrack.streak`; the whole object is absent for a goal that has no streak by [03-scoring.md](03-scoring.md), section 10: a goal by a date, a level with no windows, a date goal):

| Field | JSON type | Absent when | From |
|---|---|---|---|
| `count` | integer | Never (0 with no streak running) | `Facts.Streak.Count` |
| `best` | integer | Never | `Facts.Streak.Best` |
| `label` | string | Never | Worded in the goal's own window: "5 week streak", "12 day streak" |

`GoalRecord` (`GoalTrack.record`; the whole object is absent when `Facts.Record` is empty):

| Field | JSON type | Absent when | From |
|---|---|---|---|
| `marks` | array of `{from, to, outcome, label}`; `outcome` is `enum: hit,missed,caught_up,left_out,skipped` (`skipped`: every day of the window was skipped or time away; `left_out`: the window was cut short); `label` is the window in the server's words ("Jun 28 to Jul 4"); for a weekly window whose first and last day fall in different months it ends " · spans two months". It holds no amount. | Never | The newest twelve finished windows on `list-goals` and `get-goal-container` (`Facts.Record`); the newest 53 on `get-goal` and `get-goal-series` (from `score.Within`); oldest first |
| `newWindowLabel` | string | `Facts.MissedLast` is false and the newest mark is not `caught_up` | Worded: "A new week", "Caught up" ([03-scoring.md](03-scoring.md), section 15.2) |
| `catchUp` | object `{shortMilli, needMilli, by}` | `Facts.CatchUp` is nil: the goal's catch-up switch is off, the type does not allow it, or nothing is open to catch up | `CatchUp.Short`, `CatchUp.Need`, `CatchUp.By` |

`GoalAsk` (`GoalTrack.ask`; the whole object is absent when `Facts.Ask` is nil or its amount is zero: a cap, a met rhythm, a goal with no target, a closed or paused goal):

| Field | JSON type | Absent when | From |
|---|---|---|---|
| `text` | string | Never | Worded from `Ask.Amount` and `Ask.By`: "Add 10 more this month" |
| `textInWords` | string | Never (may be empty) | The same sentence holding no digit of an amount |
| `short` | string | Never | The same, for a small tile or a row |
| `amountMilli` | integer | The ask is a step | `Ask.Amount` |
| `by` | string, a day | Never | `Ask.By` |
| `stepId` | integer | The ask is not a step | `Ask.StepID` |
| `isTickable` | boolean | Never | The service: one tick meets or advances it (a total that counts days, a habit, a step), so the tile's control reads "Tick" and not an amount |
| `todoId` | string | Before P6.4; a household track; a paused goal | The service: the to-do id of section 8.2 |

`GoalCell` (`GoalTrack.cells`; the array is always sent and is empty for a goal with nothing to tick: a total that sums amounts, a level, a date goal, and any goal nobody can tick: ended with every owner gone, its pick gone, closed or archived; a paused or put-away goal keeps its strip, later days off). The service builds it from the goal's live entries, not from `Facts`: one cell per day of the running window for a habit or a total that counts days, one cell per step for a list of steps, in order:

| Field | JSON type | Absent when | From |
|---|---|---|---|
| `on` | string, a day | A step's cell | The day of the running window |
| `stepId` | integer | A day's cell | `goal_steps.id` |
| `state` | string, `enum: done,open,past,off` | Never | The service: `done` has a live entry; `open` can still be ticked (today or later in the running window, or an open step); `past` is an earlier day of the running window with no entry; `off` is a day a fixed-day habit does not ask for, or a skipped day |
| `label` | string | Never | Worded: the weekday's short name, or the step's title |
| `entryId` | integer | The cell holds no live hand tick | `goal_entries.id` |
| `canUndo` | boolean | The cell has no `entryId`; before P5.1 | The person signed in on this request passes `mayChangeEntry` as themselves |

`GoalPoint` (`GoalTrack.series`; the array is always sent and is empty for a goal with no entries, a list of steps and a date goal). The service builds it from the live entries, one point per day that has one, oldest first, over the running period on a list read and on `get-goal`; as `span` says on `get-goal-series`:

| Field | JSON type | Absent when | From |
|---|---|---|---|
| `on` | string, a day | Never | The entry's day |
| `valueMilli` | integer | Never | A total: everything counted up to and including that day. A level: the reading that day. |
| `fraction` | number, 0 to 1 | The goal has no target | `valueMilli` against the target, as `Facts.PerMille` is worked out |
| `dueMilli` | integer | The goal has no pace | What had come due by that day, the stepped line `goals.history` draws |

`GoalAmounts` (`GoalTrack.amounts`; the whole object is absent for a list of steps and a date goal):

| Field | JSON type | Absent when | From |
|---|---|---|---|
| `startMilli` | integer | The track has no start value | `score.Track.Start` |
| `currentMilli` | integer | Never | `Facts.Done` for a total, `Facts.Current` for a level |
| `targetMilli` | integer | `Facts.HasTarget` is false | `Facts.Of` |
| `floorMilli` | integer | `score.Track.HasFloor` is false | `score.Track.Floor` |
| `remainingMilli` | integer | `Facts.HasTarget` is false | The target less what is done, never below zero; for a cap, what may still be taken |

`GoalHealthCounts` (`GoalRollup.counts`; tracks, not goals, and a paused goal's tracks are in none of them):

| Field | JSON type | Absent when | From |
|---|---|---|---|
| `onTrack` | integer | Never | `Rollup.OnTrack` |
| `push` | integer | Never | `Rollup.Push` |
| `behind` | integer | Never | `Rollup.Behind` |
| `over` | integer | Never | `Rollup.Over` |
| `none` | integer | Never | `Rollup.None` |

`GoalRollup.worst` is `Rollup.Worst`. How far `series` reaches is the `span` of `get-goal-series` (section 5.1); how many marks a record carries is `GoalRecord.marks` above. Both are settled (section 17, points 9 and 10).

## 11. Settings (`settings.go`)

One object, read with `kit.Settings(ctx, s.deps.DB, "goals", defaults())`, served by the platform at `/modules/goals/settings`. Any screen may read it, so nothing private is kept there.

```go
// Settings is what a parent can change about Goals in Admin.
type Settings struct {
	// KeepStreaks is what "Start the streak again" starts as, turned round,
	// when an unchanged goal is done again.
	KeepStreaks bool `json:"keepStreaks"`
	// PushAfter and BehindAfter are how many windows missed in a row make a
	// goal that stands alone read "push" and "behind". The kernel is handed
	// them as Definition.Slide.
	PushAfter   int `json:"pushAfter" minimum:"1" maximum:"11"`
	BehindAfter int `json:"behindAfter" minimum:"2" maximum:"12"`
}

func defaults() Settings { return Settings{KeepStreaks: true, PushAfter: 2, BehindAfter: 3} }

// Valid puts each value back in range, and BehindAfter above PushAfter.
func (s Settings) Valid() Settings
```

- The two thresholds are the only scoring numbers a family can change. The service reads the object once per request and hands `Slide` to every `score.Score` call; the kernel reads no setting ([03-scoring.md](03-scoring.md)).
- Catch-up is not a setting. It is a switch on each goal (`isCatchUp`), off by default, and the service refuses turning it on for a type that does not allow it: only an amount that sums allows it.
- How long a person stays here is not a Goals setting. It is the screen's idle seconds, the platform's (P4).
- A service never checks its own module's switch.

## 12. Notices and the log

### 12.1 Notices

| Type | Raised by | Subject | Cleared by |
|---|---|---|---|
| `goals.reset` | The job `goals.reset`, with `kit.Raise` | The week's Monday | `put-goal-reset` with `isFinished`, or the job when the day is over, with `kit.Clear` |

That is the only one. Its wording is fixed and names no goal and no figure, because every enrolled screen reads every notice. Nothing reminds anyone to put a container away. Goals raises nothing for a source that is not answering: the platform already raises `admin.integration` while an integration fails.

### 12.2 The log (`kit.Record`)

- A handler records nothing. The server writes every change made through the API into the log by itself, with who made it and from where, and keeps no body and no query.
- A job records its own work: `kit.Record(ctx, s.deps, kit.Entry{Module: "goals", Kind: "sources", ...})`, and kind `reset` for the year service.
- An entry's `Facts` are counts by offer key (`kit.Count("written", n)`, `changed`, `voided`, `skipped`). Never a value, never a goal's title, never a picked name. A run that changed nothing sets `Quiet`. A failed read sets `Err`, built from no value.
- The platform's log is kept for a short time and is a parent's to read. It is not the record of entry edits.

### 12.3 The record of entry edits

"Every edit recorded" for a hand entry is data that the opened goal and undo read, so it is rows beside the entries: `goal_entry_edits` in [02-model.md](02-model.md), written in the transaction of `update-goal-entry`, `delete-goal-entry` and, from phase 7, a supersede and the restore that undoes one, with plain columns (what it was, what it became, who, when). Its stored `action` is sent as `GoalEntryEdit.kind` (section 10.1). It is read by `list-goal-entry-edits`. A copied entry has no such history: it is updated in place and the run is logged as counts.

## 13. Migrations

One per phase, written by the phase's contract step. Each has a `-- +goose Up` and a `-- +goose Down` that runs with rows present, a `registerRoundTrip` seeder in `internal/store` that inserts a row into every new table, and a line in `migrations.lock` from `make migrations-lock`. A number is claimed when its phase merges to main; if main has taken it, the phase renumbers before the merge. The columns and constraints are [02-model.md](02-model.md); this table says only what each file holds.

| File | Step | Holds | Queried from |
|---|---|---|---|
| `00029_goals.sql` | P3.1 | `goal_containers` (the tree, depth 1 to 4, note, dates, order, `put_away_on`); `goals` (the definition, a format-checked `type_key` that allows one dot, `is_catch_up` defaulting to false, `closed_on` and `outcome`, `continues_goal_id`, `archived_at`); `goal_people`; `goal_tracks` (one per person per goal, at most one with no person); `goal_steps`; `goal_entries` (origin `hand`, `todo` or `reset`; `voided_at`). No column says who sees a goal. | `internal/goals` |
| `00030_goal_changes.sql` | P5.1 | `goal_revisions` (written once, typed old and new columns, `effective_on`, `reason`); `goal_skips` (with `kind`, `skip`, `away` or `paused`, and `created_by_id`; a row with no goal is time away); `goal_entry_edits` (with `action`, `edit`, `remove`, `restore` or `supersede`) | `internal/goals` |
| `00031_goal_resets.sql` | P6.5 | `goal_resets` (one per week's Monday), `goal_checkins` (one note per goal per reset), `goal_checkin_tracks` (what each track showed when the note was first saved; never read by scoring) | `internal/year` |
| `00032_goal_sources.sql` | P7.3 | `goal_sources` (one live row per goal: `offer_key`, `module`, `picked`, `reads_from`, `ended_on`, `state`, `state_detail`, `last_read_at`). On `goal_entries`: origin gains `source`; `source_id`, `source_ref`, `superseded_by_id`; a unique index on live `(source_id, track_id, source_ref)`; a CHECK that a copied entry has no `recorded_by_id`. Its Down deletes copied entries before the narrower CHECK returns. | `internal/goals` |

There is no layout migration (boards are the platform's `boards` and `board_items`), no migration for who is here (P1 reuses `pin_sessions`), no migration for the "hide numbers" hold (D3 keeps it in the browser), and none in phases 1, 2, 4 or 8. A plug-in's readings come from its module's own tables; a plug-in that needs a table adds a migration of its own module.

What main's schema test forces on every table (`internal/store/scheme_test.go`): an amount is whole units in an `INT` or `BIGINT`, never a fraction: the test refuses `real`, `double precision`, `numeric` and `money` (Goals names such a column `..._milli`, as Money's tables do; the test does not force the name); a column that references a row ends `_id` or `_key`; no nullable `BOOLEAN`; `created_at`, and `updated_at` if the row can change, are `NOT NULL` with no default. The rules that span rows (tracking, owners, steps, depth, put-away) are held by the write transaction and each has a refusal test ([02-model.md](02-model.md)).

## 14. The seed (`seed.go`, P3.5; `internal/year/seed.go`, P6.5)

`Seed(ctx, *seed.Env)` writes through the module's own query functions with explicit times from `env.At` and days from `env.Day` and `env.Today`: no literal date and no clock read, so the seed looks the same whenever it is run. It finds its people by role and order from `env.DB.PeopleList` (the first and second parent, the first and second kid), because `env.P` reads a map a test cannot fill; it names nobody new and holds no person's name as a literal. This document calls the four people Alex and Jo (parents) and Fi and Wren (kids); `internal/seed/seed.go` is not changed, and the kids have no sample PINs.

No migration invents a container, and the seed is the only thing that writes one without a parent asking. Every name, target and value is made up. It is chosen to exercise the screens. "From" is the step that first writes the row: a row whose table arrives in `00030` is added to the seed by P5.1, not by P3.5.

| Seeded | Exercises | From |
|---|---|---|
| A top container named for the calendar year of `env.Today`, with that year's dates and a note of free words | Dates as information; the note tile; the look-back's first range | P3.5 |
| Inside it "Getting outside", and inside that "Time with the kids" with one habit goal for Fi and one for Wren | Three levels; a heading with one goal for each; the roll-up at every level | P3.5 |
| A count, by the year and paced by the month: "Read 12 books", shared by Alex and Jo | A shared track with equal owners; the adds-up rule | P3.5 |
| A count, repeating by the week: "Run 10 miles a week", Alex's, with eight weeks of entries including one missed week | Stands alone; the record; a streak that restarted | P3.5 |
| A habit on fixed days: "Practice piano", Fi's | A missed fixed day stays missed | P3.5 |
| A measure, best of: "Plank hold", in seconds, one track each for Fi and Wren | A level with per-person tracks | P3.5 |
| A checklist, "Get ready for the camping trip", with a gate step, and a countdown, "Camping trip", in a top container "Trips" | Steps; a step only a parent ticks; a `date` goal with no track | P3.5 |
| A household goal: "Dinner at the table, 5 a week" | Entries that credit the household | P3.5 |
| One goal with catch-up on and a short window behind it | The catch-up mark | P3.5 |
| An open-ended habit | A streak in place of a status word | P3.5 |
| A top container "For the parents" with one goal in it, shown to the parents only; and one goal shown to the parents only inside a container everyone sees (each rule written with the store's `VisibilityPut`) | 404 for a kid; `isMoreForParents`; a roll-up that leaves it out | P3.5 |
| A container "Summer", put away about four months before `env.Today`, holding two goals closed on or before that day, one `reached` and one `missed` | The "Put away" list; a put-away container read as it stood | P3.5 |
| In "Summer", one goal that kept going elsewhere (a `container_id` revision) | A goal listed under the container it left, with where it went | P5.1 |
| A closed count and the goal that does it again (`continues_kind = 'repeat'`) | A series id that differs from a goal id; a streak handed on | P3.5 |
| Goals closed as `dropped` and as `replaced` (with the goal that replaced it), and one done but not closed | Every state and every outcome | P3.5 |
| One archived goal and an empty container | Archive; an empty roll-up | P3.5 |
| One hand entry with two recorded edits | The edit history; `isEdited` | P5.1 |
| One goal with a target revision dated mid-life | A revision read back in force | P5.1 |
| One skipped week (kind `skip`) | A missed week read as `skipped` | P5.1 |
| One week of time away for one kid (kind `away`) | Every goal of theirs skipping that week at once; a shared goal untouched | P5.1 |

P3.5 lists the remaining rows it writes (every rhythm, every ownership case, every health) in [../build/phase-03-schema-and-read-api.md](../build/phase-03-schema-and-read-api.md). The seed has no `over`: that needs a cap, and no built-in type offers one. The Goals seed makes no goal from an offer: it may not name a module or an offer key. Offered goals are exercised by tests with the fake offer ([04](04-plugin-seam.md), section 10.2). The year service's seed (P6.5) writes one finished reset for last week with check-in notes.

## 15. Admin sections

Declared in the web manifest's `admin` array (`web/src/modules/goals/module.ts`) and listed in `docs/catalogue.json` by `make catalogue`. The whole Admin page sits inside `ParentOnly`, so a section adds no gate. The screens are [05-widgets-and-boards.md](05-widgets-and-boards.md); what the server gives each is here.

| Section | On main | Becomes | Reads | Writes |
|---|---|---|---|---|
| `goals` | A list over a sample store | "All goals", narrowed by a range of days, container, person and state, with a goal's revisions, skips, source and entry history beside the list; "Time away", every stretch for a person or the household with "Add" and "Undo"; and the settings form (keeping streaks, the two thresholds) | `list-goals`, `get-goal`, `list-goal-entries`, `list-goal-entry-edits`, `list-goal-skips`, `list-goal-away`, the module's settings | The goal writes of section 5.3, `create-goal-away`, `delete-goal-away`; `update-module-settings` |
| `containers` | Does not exist; main has a `year` section | The tree: each container under the one that holds it, its name, note, dates, order and place; below it the put-away ones with the day and "Bring back" | `list-goal-containers?state=all` | The container writes of section 5.3 |
| `year` | Edits a word, a statement, a question and three fixed names in a sample store | Removed. A family's words are the note on whichever container they choose. | | |

Who sees a goal is changed in Admin's Visibility page, the platform's, from the things of section 6.1.

## 16. Testing

The scheme is `docs/testing.md` and `docs/building-a-module.md`, section 9. For Goals:

- Every Go test starts with `t.Parallel()`. A test that sets an environment variable or measures real time is the exception and says so; none is expected here.
- Kernel and registry tests are pure table tests with a day handed in. They need no database.
- Query tests use `storetest.Open(t)`: a fresh database cloned from a migrated template.
- Everything a caller sees is tested through HTTP on `moduletest.New(t)`, in the module's own package, with the clients `env.AsDevice(t)`, `env.AsPerson(t, id)`, `env.AsParent(t)`, `env.AsService(t, scope)` and `env.Anonymous()`, and `apitest.Do`, `Decode`, `WantStatus`, `WantProblem`. Time moves with `env.Clock.Advance`. What was published is read with `env.Published(t)`.
- A missing Postgres fails the test. No `t.Skip`.
- A test of Goals never names or imports another module. Where it needs an offer it uses `offertest.Fake` (`internal/home/offertest`, **new**, P7.4) listed as a module through `apitest.WithModules`. `internal/example` is used only by the seam's acceptance test.

### 16.1 Platform tests Goals must keep green

| Test | Where | Holds |
|---|---|---|
| `TestEveryTableFollowsTheScheme`, `TestEveryQueryGoesThroughTheHelpers` | `internal/store/scheme_test.go` | Column naming, types, timestamps; every query through the helpers with named columns |
| `TestMigrationsRollAllTheWayDown` | `internal/store/migrate_test.go` | Every Down runs with rows present; fails on a table the round-trip seeder left empty |
| `TestShippedMigrationsNeverChange` | `internal/store/shipped_test.go` | `migrations.lock` |
| `TestEveryOperationHasACapability`, `TestEveryOperationEnforcesItsCapability`, `TestEveryWriteSaysWhatItTells` | `internal/httpapi/auth_test.go` | Section 4 |
| `TestEveryOperationSaysWhoseItIs`, `TestASwitchedOffModuleDoesNotAnswer` | `internal/httpapi/areas_test.go` | Every goals operation is the module's and answers 404 while it is off |
| `TestOpenAPIDocumentIsCommitted` | `internal/httpapi/openapi_test.go` | `api/openapi.json` is fresh |
| `TestEnumTagsAgree`, `TestFoundationTypesHaveSchemas` | `internal/wire/wire_test.go` | Every wire type is listed; every `enum` has its `tstype` |
| `TestTheListMatchesTheFrontend`, `TestNewConnectsWhatTheServicesOffer` | `internal/modules/modules_test.go` | The module list; the to-do source and the date contributors are still found after R1 |

### 16.2 Goals' own tests (all **new**)

"Built in" is the step that first writes the test; "then" names the steps that extend it.

| Test | Package | Proves | Built in |
|---|---|---|---|
| The kernel's named cases | `internal/goals/score`, `types` | [03-scoring.md](03-scoring.md) | P2.2, P2.3, P2.4 |
| Import tests | Each Goals package | Section 2's import rules | P2.2 on, with each package |
| A refusal test per CHECK and key | `internal/goals` with `storetest.Open` | A fifth level, a second track for one person, a step entry on another goal's step, and the rest of [02-model.md](02-model.md) | P3.1 |
| `TestAGoalIsSeenByWhoItIsFor` | `internal/goals` | The test `docs/visibility.md` prescribes. A habit is given to Fi; a container is given to the parents with one goal inside given back to everyone; a goal is made "Parents only". Every read, both seams, the published events and the roll-ups are read as the wall (`env.AsDevice`), as Fi and as Wren (`env.AsPerson`), as a parent (`env.AsParent`) and as a token at each scope (`env.AsService`). Once phase 1 is on the branch Fi is also read through a face session; that is extra, not required. Fi and the parents get the habit; only a parent and an admin token get the container and the parents' goal; everyone gets the goal inside, listed with no path above it; an id the reader may not see is 404; nothing but `isMoreForParents` says anything was left out; a kid shown a goal gets its amounts whole. It grows as reads arrive. | P3.7; then P5.5, P6.1, P6.2, P6.4 |
| A read at three clocks (`TestTheWallAtThreeClocks`) | `internal/goals` | A goal read on three days with the clock moved, entries logged on the way and nothing stored or run between the reads | P3.7 |
| `TestWhoMayLogAGoal` | `internal/goals` | `create-goal-entry`, `update-goal-entry`, `delete-goal-entry` and (from phase 6) every goal to-do tick, as a bare screen naming nobody, a kid, a parent and a person who does not exist (each refused with the "tap your face" sentence); as Fi by a face session; as a token at each scope; as a proxy parent with no linked person; as Alex naming himself, Fi and Jo. Against Fi's own track, Wren's track, a shared track Fi owns and one he does not, a household track, a gate step, a goal Fi may not see (404) and a goal whose type takes no hand entry. Only the allowed ones write; `person_id` and `recorded_by_id` are as section 6.3 says, and a household entry has no `person_id`. Then Fi is given a PIN and the cases repeat. On a kid-locked device everyone but a parent gets 423. | P5.3; then P6.4 |
| Entry edits | `internal/goals` | An entry is changed a week later by the person it is for, by whoever entered it and by a parent, and by nobody else; each change is one history row; a copied entry is refused. | P5.3 |
| `TestNoAmountInALogOrAnEvent` | `internal/goals` | Goals are seeded with sentinel values in targets, entries and notes; every read is made as every reader, then every write, 409 and 422 answers are provoked, the jobs run; the test fails if a sentinel appears in the captured server log (`apitest.WithLog`), in `GET /logs`, in `env.Published` or in a notice. It covers reads first and grows with every write and job. | P3.7; then P5.10, P6.2, P6.4, P6.5, P7.5 |
| `TestMovingToAWiderPlaceWarns` | `internal/goals` | A move that would show the bare wall more answers 409 without `isSeenByMoreAccepted` and succeeds with it; a move that hides, or changes nothing, asks nothing. | P5.5 |
| `TestSkippingAWindow`, `TestTimeAway` | `internal/goals` | A window skipped after the fact turns its miss into `skipped` and the streak runs through it; undo puts the miss back. Time away for one kid skips that week on every goal of theirs and on no shared goal until every owner is away; the household's skips everything. A kid is refused both. | P5.5 |
| The write-transaction rules | `internal/goals` | Each rule of [02-model.md](02-model.md) answers 422 or 409 with a sentence and never a 500. | P5.4, P5.5 |
| Put away, look back, do again | `internal/goals` | A New Year crossed with the clock moved and nothing touched; then a container put away with one goal closed and one kept going, read back as it stood; a repeat that hands on its streak. | P6.1, P6.2; the whole walk in P6.9 |
| The reset | `internal/year` | The job raises and clears `goals.reset` as the clock moves; `put-goal-reset` leaves a note the caller may not see untouched. | P6.5 |
| `TestGoalsNamesNoModule` | `internal/goals` (`names_test.go`, package `goals_test`, because `internal/modules` imports `internal/goals`) | No other module's id is a string literal in the non-test source of the Goals packages; the ids come from `modules.New`. | P3.3; then P7.3 adds `internal/year` |
| `TestAnOfferBecomesAGoal` | `internal/modules` (`seam_test.go`, package `modules_test`) | The whole seam, with Goals and `internal/example` as the two modules ([04](04-plugin-seam.md), section 10.2). The acceptance test of phase 7. | P7.10 |
| The job's log | `internal/goals` | One `kit.Record` entry per run that did something, counts only, read through `GET /logs`; a run that did nothing is quiet. | P7.5 |

Screen tests (`renderModule`, `renderAdmin`, `stubApi`, `wireFixtures`) are [05-widgets-and-boards.md](05-widgets-and-boards.md) and the phase documents.

## 17. Open points

Each has a recommended answer and is also listed in [10-decisions.md](10-decisions.md).

| # | Question | Recommendation |
|---|---|---|
| 1 | `home.Todo` has one person and helpers; a shared goal's ask needs equal owners. What does the platform's to-do carry? | Settled: `home.Todo.OwnerIDs`, shown as every face and ticked by any of them (P6.3). |
| 2 | Who may read an entry's edit history? | A parent (`list-goal-entry-edits` is `auth.CapParent`). The entry itself shows only that it was edited. |
| 3 | Who may change a household entry, which has no person? | Whoever entered it, and a parent. |
| 4 | Should `check-goal-type` be one call or four? | One. The form needs all four answers at the moment something is picked, and none changes anything. |
| 5 | Is `goal.synced` heard by webhooks? | No. It carries no data. A webhook that wants "a run was logged" needs a reading's person and day, which is a later addition to the same event. |
| 6 | Does `docs/sql.md` allow a module package to split its SQL across files? | Not checked. The plan keeps one `queries.go` per package with one owning step per phase. |
| 7 | The interval of `goals.reset` and the moment "the day is over". | Fifteen minutes and local midnight, through `home.LocalNow`. |
| 8 | Should the skip written automatically after a pause ([04](04-plugin-seam.md), section 7) be told apart from a parent's? | Yes, by `goal_skips.kind` (`skip`, `away` or `paused`), [02-model.md](02-model.md) section 13.4. A `paused` row names its goal and has no `created_by_id`; a CHECK holds both. |
| 9 | How far back does `GoalTrack.series` reach on `get-goal`? | Settled: the running period (a by-date goal's life so far) on every read, widened only by `span` on `get-goal-series`; `all` follows "do again" (`repeat`) links back and never a replacement. |
| 10 | Does `get-goal` carry more than the newest twelve marks of a record? | Settled: 53 on `get-goal` and `get-goal-series`, twelve on list reads; `Facts.Record` stays twelve and the longer record comes from `score.Within`. |
| 11 | How far does time away reach on a goal judged by the month or longer? | Whole weeks at most (`score.Away`, [03](03-scoring.md), section 13): a longer window is cut down by the days away. The assistant's reading of the owner's round 12 answer; open. |
| 12 | Who may read time away? | Anyone at the wall (`list-goal-away` is `auth.CapWall`): that somebody is away is not private in a household. The reason is: it goes only to a parent or an admin-scope token. Only a parent writes it. |

## The + list: `GET /goals/plus`

A light read for the list under the +, which every page asks for. It answers `{items: [{goalId, trackId, title, logLabel?, valueMilli, personId?}]}`: one item for each number the reader may log with one tap, of each open, started, unpaused goal with `isUnderPlus`. `title` is the short title, or the title with none. A tap is `POST /goals/{goalId}/entries` with `{trackId, valueMilli}`; the day is today. `personId` is the number's person, left out for a shared one. A reader gets a number only when they may see the goal (`kit.Sees`) and the log route would let them log it (`canLog`, and for a shared number, being on it): a kid gets their own, a parent every kid's, a screen with nobody signed in none. It scores nothing and reads a fixed number of rows. It refetches on the `goals` topic.

Only a goal that takes one tap may be set under +: a total (shape `total`) ticked or counted by hand. A list, a level (a reading), a date and a number only a module keeps are refused with 422 "This kind of goal cannot be logged in one tap." A screen hides the tick unless the goal's `shape` is `total` and `can.canLogByHand` is true. A goal that stops being open or is paused keeps its setting and leaves the list. A goal template does not carry the words or the setting.
