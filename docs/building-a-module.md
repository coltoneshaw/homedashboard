# Building a module

How to add a part to the dashboard, written against code that runs. `docs/modules.md` is why the system is this shape and `docs/api.md` is the API's scheme; this is the order to do things in and what to copy.

The pattern for the backend is `internal/example`: a whole module's service (house plants that want watering) with one of everything. It is not in the list of modules, so it is never served and adds no route, page or widget to the product. Its tests list it on a real server with `example.Entry` and drive every part below, so the example cannot go stale: `TestTheExampleModuleWorksEndToEnd` (`example_test.go`) for the service, jobs, settings and integration, and `things_test.go` for who sees and who may change what.

## 1. What a module is

One id, two halves, each listed once:

| Half | Where | Listed in |
|---|---|---|
| Backend | `internal/<id>/`, one or more services | `modules.New` in `internal/modules/modules.go` |
| Screens | `web/src/modules/<id>/`, a `module.ts` | `web/src/app/modules.ts` |

A test fails when the two lists name different ids. Nothing else names a module: the routes, the jobs, the dock, the tiles on offer and the Admin switch are all read from those lists.

A module never imports another module, on either side. What crosses does so by a string id (a widget, a sheet, a notice type) or through an interface in `internal/home`.

## 2. The backend: a service

A service is a struct built from `home.Deps` (the store, the clock, the bus, the logger). It says what it brings by the methods it has. Read `internal/example/example.go` top to bottom; this is the map.

| You want | Write | In the example |
|---|---|---|
| Endpoints | `Routes(api huma.API)`, each built with `kit.Op` | `Routes`, `list`, `water` |
| Something that runs by itself | `Jobs() []worker.Job` | `Jobs`, `Check` |
| To hold something while the module is on | `Start(ctx)` and `Stop(ctx)` | `Start`, `Stop` |
| Sample content for `make seed` | `Seed(ctx, *seed.Env)` | `Seed` |
| The family's attention | `kit.Raise`, and `kit.Clear` when it is no longer true | `Check`, `water` |
| A record of what it did on its own | `kit.Record` | `Check` |
| Something a parent can set | a settings struct read with `kit.Settings` | `Settings`, `Valid`, `plants` |
| Open screens to read again | `deps.Bus.Publish` with a topic | `water` |
| To appear on Today, the calendar, the to-do list | an interface from `internal/home` | (the table in `docs/api.md`, section 7) |
| A number that can become a goal | `GoalOffers() []home.GoalOffer` | `GoalOffers`, `readWaterings` (`offer.go`) |
| Something a person can add by typing a sentence (Talk) | `Sayings() []home.Saying` (`home.Sayable`), `Add` shared with the endpoint | `Sayings`, `waterPlant` (`example.go`) |
| Things a parent can show to some of the family | `Things(ctx) ([]home.Thing, error)` (`home.Visibles`), and `kit.Sees` on every read | `Things`, `list`, `seen` (`things.go`) |
| Something for people to do on the one to-do list | `home.TodoSource`: `Key`, `Todos`, `SetDone` | `Todos`, `SetDone` (`things.go`) |
| A screen, in the module's line in the list | `Pages` on the `modules.Module` | `Entry` |
| A kind of tile, in the module's line in the list | `Widgets` on the `modules.Module`: each widget's id, and `Seen`: a page's path for one only that page's readers are sent, or `modules.ParentsAlone` for one whose route answers only a parent | (`internal/modules`, Money) |
| A line in a person's log | `kit.Logs(ctx, kit.LogLine{...})` in a write | `water` |

What the platform does for you, so do not do it yourself:

- **Off means off.** While a parent has the module switched off its endpoints answer 404, its jobs skip their runs, and `Stop` has been called. What it offers other screens (to-dos, events, dates, weather, dinners, chores, year, things) is called through a gate in `internal/modules/gate.go` that reads the switch on every call and answers as if the module offered nothing; the inner service is not called. A new interface in `internal/home` needs a gate, and `TestEverySourceInterfaceIsGated` fails until it has one. A service never reads the switch. A module that must not begin on by surprise says `StartsOff: true` in its `Module`: until a parent switches it on (the row is then written, as for any module) it is off, in `GET /modules` and in every gate, and a parent's switch wins either way. Read the switches with `home.Switches`, never the table's rows, so the two rules stay one. A module that makes a sound on request reads the wall's quiet hours with `src.Quiet` (`home.QuietHours`, the calendar's sounds setting): it keeps no copy.
- **Whose an endpoint is.** The server marks every operation from `Routes` as the module's, in the gate and in the OpenAPI document.
- **Errors.** Return `kit.Fail(ctx, log, err)`. A wrapped `store.ErrNotFound` is a 404, a `home.Refused{Msg: ...}` is a 409 with your sentence, `home.ErrForbidden` is a 403, and anything else is logged and answered as a bare 500. A handler writes a status itself only to say something more exact.
- **Kid lock.** On a screen a parent has locked, every change you send is refused until a parent taps their PIN, then made as them. The server and `lib/api.ts` do all of it. Make changes through `lib/api.ts` (or a sample store) and it works; never catch a 423.
- **Who may call.** The capability is an argument of `kit.Op`, so an endpoint cannot exist without one. `auth.CapWall` is anyone at an enrolled screen; `auth.CapParent` is a parent.

## 3. Keeping data

The example keeps its plants in `example_plants` and `example_waterings`. A real module keeps rows, and the order is always the same. The notices are the worked example, end to end:

| Step | Rule | Notices did it in |
|---|---|---|
| Table | a new numbered migration, constraints for every invariant, a Down that runs with rows present | `internal/store/migrations/00005_notices.sql` |
| SQL | in the module's own `queries.go`, through the store's four helpers, in the shape `docs/sql.md` lays out; tests refuse a table or a query that departs from it | `internal/themes/queries.go` (a module's); `internal/store/notices.go` (the platform's) |
| Bodies | types in `internal/wire` with validation tags; then `make types` | `internal/wire/notices.go` |
| Handlers | turn store types into wire types; a store type never goes on the wire | `internal/httpapi/routes_notices.go` (a module's are in its own package) |
| Test | through HTTP: the happy path, who is refused, each bad input, what was published | `internal/httpapi/notices_test.go` |

A list by date embeds `kit.DayRange` in its input and calls `Dates(today)`: `from` and `to` are spelled and checked the same on every list, and no parameters means today. One that can be narrowed to a person embeds `kit.ForPerson`. A single thing by id takes `*kit.IDPath`.

A list is answered as an object with the rows under a plural key (`{"plants": [...]}`), never a bare array. Tables are named for the module. A module reads only its own tables.

For a few values a parent sets, do not make a table: use the module's settings (section 5).

### Sample rows: Seed

`Seed(ctx, *seed.Env)` fills the module's tables for `make seed`, the preview and the screenshots. Every seed keeps these rules:

- It looks and acts real. No "sample" label, flag or column: seeded rows are rows.
- Only the sample people: Alex and Jo (parents), Fi and Wren (kids), by `env.P(name)`.
- Every date is relative to the seed's now (`env.Day`, `env.At`, laid out around this week's Monday), so the data never looks stale. Never `time.Now()` or a fixed date.
- It writes the platform's boards, lists and rules on who sees a thing only through the kit's start entries, which refuse a request and anyone signed in: `kit.Boards(deps).MakeAtStartTx`, `kit.Lists(deps).MakeAtStart` and `MakeAtStartTx`, and `kit.ShowAtStart` (the module's own new thing; `kit.EveryoneRule()` opens one under a narrower rule). `TestNoModuleCallsThePlatformsWriters` holds that no module calls the store's writers for them: every exported `MadeBoard*`, `Visibility*` and `List*` function in `internal/store` is a writer unless the test names it a read, so a new writer is refused by default.
- Nothing is sent to an outside service. A row an outside system would sync is written as if the sync had run.
- The same seed twice gives the same rows: no random values. Every name, number, date, PIN and link between rows is the same on each run, relative to its now. Two things differ, and only because they are secrets: a PIN's stored hash, which is salted so two equal PINs never hash alike, and the enroll link, whose code is a fresh one-time secret like every enrollment code.

`TestSeedFillsEveryTable` (`internal/seed`) runs the whole seed and fails on any table left empty that is not on its allow list. A new table is seeded, or added to the list with its owner and why. When a listed gap gets rows, the test fails until its line is removed.

## 4. Asking for attention: notices

Anything that wants someone to look is a notice. A module never draws over the screen or keeps its own badge count.

```go
kit.Raise(ctx, s.deps, store.NoticeParams{
    Type:    "example.thirsty", // module.name
    Subject: plant.Name,        // which one
    Title:   plant.Name + " needs water",
})
// later, when it is done or no longer true:
kit.Clear(ctx, s.deps, "example.thirsty", plant.Name)
```

- A notice is named by its type, subject and person. Raising it again changes the one that is up, so a job says the same thing every run and keeps no id. Only the first raise goes out to webhooks (and so to phones).
- Leave `Kind` and `Level` out for the usual case: a standing count on the tile, the dock and the person's face. `Kind: "event"` is a moment drawn over every screen (the doorbell). `Level: "urgent"` is drawn over every screen whatever its kind; keep it for things that cannot wait.
- `PersonID` makes it one person's. `ExpiresAt` takes it down by itself.
- On the frontend the tile that shows the thing lists the type, and the board puts the count on it: `defineWidget({ ..., notices: ['example.thirsty'] })`.
- Something outside the server (Home Assistant, a script) raises the same notice with `POST /api/v1/notices` (`docs/api.md`).

### Saying what it did: the log

Anything a module does on its own (a job that sent something, a clean-up, a read of something) says so with `kit.Record`, and it shows in Admin under Logs beside everyone else's. A module's endpoints need nothing: the server records every change made through the API, with who made it and from where.

```go
kit.Record(ctx, s.deps, kit.Entry{
	Module: ID, Kind: "check", Title: "Looked over the plants", Started: started, Quiet: dry == 0,
	Facts: []kit.Fact{kit.Count("plants", len(plants)), kit.Count("dry", dry)},
})
```

- `Kind` is the caller inside the module; with the module it is the entry's `caller`, `example.check`. `Title` is what was done, as a parent would say it.
- `Err` makes it an error. Its code comes from `kit.CodeOf(err)`, or name one of the kit's with `Code`; never invent a string. `Refused` makes it a warning instead. The error's message is kept for the parents, so never build one from a secret.
- Who did it, the address and the request's id are taken from `ctx`: inside a request it is whoever asked, in a job it is the system. Pass the context you were given.
- `Facts` are the few values kept with it, under lower-case names. `Quiet` marks a run that worked and found nothing: it is logged at debug, which Admin leaves out until asked.
- For calls to an outside system, run the work under `kit.Traced(ctx)` and hand the trace over as `Calls`: each call is listed with how it was answered. An integration's `Sync` gets all of this from the platform and records nothing itself.
- A notice asks for attention; a log entry only keeps a record. Something that failed and needs a parent raises a notice as well.

## 5. Settings

Two kinds, kept in two places. Pick by whose the answer is.

**The module's**: one answer for the whole family ("a plant is dry after 3 days"). Kept on the server as one JSON object per module.

```go
type Settings struct {
    DryAfterDays int `json:"dryAfterDays"`
}
func defaults() Settings { return Settings{DryAfterDays: 3} }
func (s Settings) Valid() Settings { /* put anything out of range back */ }

set, err := kit.Settings(ctx, s.deps.DB, "example", defaults())
```

`kit.Settings` never fails on what is stored: a missing field keeps its default, a value of the wrong type gives the defaults whole, and `Valid` has the last word. The only error is the database's. On the frontend the same object is `useModuleSettings(id, parse)` and `useSaveModuleSettings(id)` in `shared/board/useModuleSettings.ts`, with a `parse` that never throws; a parent edits it in the module's Admin section. Declare the settings as fields with `moduleSettings(id, { defaults, fields })` from `shared/board` (`modules/fitness/fitnessSettings.ts`): it gives the `parse`, `useSettings`, `useSave` and the `SettingsForm` the Admin section draws. Name the Go struct beside `defaults`, which copy it, and save each key with the JSON type the struct has, a number as a number: a stored value that does not fit gives the server the defaults whole. A setting no field covers keeps its own control in the same section. A reader who is not a parent is sent only the keys the module lists in `OpenSettings` (none by default, `docs/visibility.md`), so a screen at the wall that reads a setting must list its key.

**A tile's**: an answer that differs between two tiles of the same widget ("this shelf shows 2 rows"). Kept with the tile in the board's layout. Give the widget a `parse` and a `Settings` panel; a parent opens it from the picked tile's settings control while arranging, and the board saves what it gives.

```tsx
defineWidget({
  id: 'movies.shelf',
  name: 'A shelf of films',
  sizes: ['4x1', '4x2'],
  parse: (stored): { rows: number } => ({ rows: rowsOf(stored) }),   // never throws
  Settings: ({ settings, onChange }) => <RowsPicker value={settings.rows} onChange={(rows) => { onChange({ rows }); }} />,
  Component: ShelfTile,
});
```

## 6. Telling the screens

A write says what it tells on its own operation. The platform publishes it once the handler has answered without an error; the handler publishes nothing:

```go
huma.Register(api, kit.Op("water-plant", http.MethodPut, "/plants/{name}/watered", "Say a plant was watered",
	"Plants", auth.CapWall, kit.Tells("example.watered", "example")), s.water)
```

The event (`example.watered`) is what a webhook subscribes to. The topic (`example`) is the module's id and the root of its query keys: every open screen reads what it holds under it again, so the wall and a phone agree without a reload. The frontend reads the same declaration, so a change made with `useChange` refetches it on the screen that made it (section 7).

Every write is `kit.Tells`, `kit.Touches` (its handler publishes for itself, because what it says depends on what happened) or `kit.Quiet` (it changes nothing another screen shows); a test refuses one that has not said. The example shows `Tells` on `water-plant` and `Quiet` on `mist-plant`; `kit.Reads(why)` is `Quiet` for a POST that only asks and keeps nothing, and leaves no row in the request log; `Touches` is `kit.Raise`'s, which publishes the notice itself. `docs/api.md` section 6 has the table and when "read it again" is the wrong tool. A job has no request, so it publishes on `s.deps.Bus` itself.

### What a parent can show, and who may change it

A parent can keep a plant from some of the family. The module lists what can be hidden as `home.Thing`s and the platform draws Admin's Visibility page and keeps the rules; the module never reads one. It asks `kit.Sees` before answering a reader (`internal/example/things.go`, `docs/visibility.md`):

```go
sight, err := kit.Sees(ctx, s.deps.DB)
shown := slices.DeleteFunc(all, func(p Plant) bool { return !sight.Can(true, plantThing(p.Name), plantsThing) })
// ... IsKept: sight.Kept()
```

A list leaves out what the reader may not see and says only that something was left out (`isKept`). One thing asked for by name answers as if it were not there, a 404. A thing's id starts with the module's id and never changes. A page is a thing too: `Pages` on the module's line in the list (`example.Entry`) makes `example.page`, which `GET /modules` leaves out for a reader who may not open it.

Whose a thing is is another question, with its own answer, `kit.ActFor` (section 8). `water` asks both: a kid sees the family's plants, and may water their own and the family's, never a sibling's. `kit.NeedsPIN` on `set-plant-owner` is for what only a parent's PIN may change, and `kit.Logs` in `water` puts "Watered Fern" in the owner's log once the write has answered. A source for the one to-do list (`Todos`, `SetDone`) reads and refuses by the same rules, with the viewer it is handed (`kit.SeesAs`). A key new to the to-do routes is added to their `source` list, which changes the OpenAPI document; the example's tick is driven through `home.SetTodoDone`.

#### Who a new thing is for

A thing that must start narrower than its place gives it, such as a goal kept in real money, is said so as it is made, with `kit.Show`, inside the transaction that writes its row: both commit or neither does, so it is never there for a moment for more people than asked. The example's `add` keeps a new plant for the parents when asked (`internal/example/example.go`):

```go
err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
    // ... insert the row ...
    return kit.Show(ctx, tx, kit.ParentsOnly(), true, plantThing(name), plantsThing)
})
```

`open` and the chain are what the module asks `Sight.Can` about the thing. The audience is `kit.ParentsOnly()`, `kit.LockedToParents()` (no parent can open it, or anything in it, in Admin), `kit.OnlyPeople(ids...)` or `kit.Everyone()` (writes nothing). It only narrows and only at creation; after that the rule is a parent's. When the module removes the thing it calls `kit.Forget` in the same transaction. A module never writes a rule any other way (`docs/visibility.md`, "A thing's audience as it is made").

### An outside system

A module that reads from Home Assistant, a calendar or anything else that is not the dashboard declares it and reaches it through the kit: the token comes from the environment, the address from Admin, and the work that reads it on a timer is the integration's `Sync`.

```go
func (s *Service) Integrations() []home.Integration { ... }     // what it is and what it needs

Sync: &home.Sync{Every: 6 * time.Hour, Run: s.readAlmanac}      // the platform makes the job, the log entries and the notice
```

`docs/integrations.md` is the scheme, and the example's almanac is the worked one. A system a parent connects with OAuth (Google, YNAB) declares `OAuth`, and the kit keeps their permission. A module never reads `os.Getenv`, builds an HTTP client or keeps a token itself. A module that keeps something of the connection in memory implements `home.IntegrationWatcher` (`IntegrationChanged(ctx, key)`) and lets go of it there (the example does, for its almanac tip): the platform calls it, whether the module is on or off, after a parent changes the integration (`docs/integrations.md` section 3).

### Letting Talk add something

Talk turns a typed sentence into things to add, shows them, and asks once. A module whose things can be added that way says so:

```go
func (s *Service) Sayings() []home.Saying { ... }   // nothing else lists it: the registry finds the method
```

A `Saying` is one `Kind` (a word that is never renamed: "grocery", "todo"; no two modules may say one, and the server stops at start naming both), the `Event` and `Topics` the module's own endpoint tells, and `Add(ctx, fields)`. `Add` is the endpoint's own add: the handler and `Add` share one function, so the checks, the row, the person's log line and who may do it are the module's and not Talk's. `ctx` carries who is asking. `fields` are the endpoint's body as text. Talk publishes `Event` and `Topics` after `Add` returns without an error; `Add` publishes nothing. The summary it returns is a sentence about what was added, made of what the asker may see. `home.LiveSayings` cuts the list to modules that are on. The example's `Sayings` (`Sayings` and `waterPlant` in `internal/example/example.go`, held by `say_test.go`) is the pattern, driven by a test.

### Offering something as a goal

A module with a number worth aiming at (miles run, a balance, the days a plant was watered) offers it, and Goals can make a goal of it. The module declares the offer and answers readings; it does not know whether any goal uses it. This is the example's last "one of everything", in `internal/example/offer.go`:

```go
func (s *Service) GoalOffers() []home.GoalOffer { ... }   // nothing else lists it: the registry finds the method
```

One offer is one kind of number, not one thing: `example.waterings` is "times a plant was watered", with a field that picks the plant. A `home.GoalOffer` is a `home.Output` (the label, the fields, who may read it, and its `Number`: shape, unit and `Read`) plus what only Goals needs (direction, hand, catch-up, words). It says its shape (a total that counts days), its unit, whose numbers it has (the household's), whether a goal may be made from it (`Goal`: yes, or locked to parents), whether a tick logged by hand may sit beside it, and four functions: `Choices` for the field, `Reveals` for the chain of things a pick is about (the chain `Choices` filtered it by), `Check` for whether what was picked is still there, and `Read`. Who may read it is the platform's rule, `kit.MayRead`, from `Reveals`, `ParentsOnly` and the parents' rules on those things; a module never writes it again. A chain may name the module's own things and its own plain pages (`example.plants`, a number not offered as a goal, names `example.page`: whoever may open the page may read it); a child's own screen, a page for parents or the wall and another module's page are not listed, so the read says no to anyone but a parent and the contract test fails it. An amount of money is `ParentsOnly` and locks its goals. `home.ValidOutput` and `home.ValidGoalOffer` are the form, checked at start, and `TestEveryOutputKeepsItsRule` holds every registered output to its rule. An output whose `Now` always gives a status (a tone and words) sets `GivesStatus`, and the same test holds its `Now` to it; leave it false when `Now` gives none.

`Read` answers every reading in a range of days, and Goals relies on all of this (`docs/goals/architecture/04-plugin-seam.md`, section 3.2):

| Rule | What it means |
|---|---|
| Complete | Every reading it has for what was picked and who was asked for, with a day in `From` to `To`. A reference missing from the answer is a fact that is gone. |
| Stable references | The same fact has the same `Ref` on every read, and keeps it when it is corrected. The example's is `Fern:2027-03-14`. |
| Its own tables only | A read never calls the outside system; keeping the tables in step is the `Sync`'s work. So a read is cheap and may run inside a request. |
| Finest grain, no windows | A total answers one reading per fact or per day and never adds up a week or a month: Goals owns windows. A level answers at most one reading per day and person. |
| No viewer | A read is asked by a job and answers unmasked. Who may see the result is decided on the goal. (`Choices` is the other way round: it asks `kit.Sees` and leaves out what the reader may not see.) |
| No names | No payee, memo or title crosses. `Detail` is for small measured extras only. |
| Bounded | `Since` says how far back it can answer. Goals asks for at most `home.GoalAskMaxDays` days and refuses an answer of more than `home.GoalAnswerMax` readings whole. |
| Context | Every query takes the caller's `ctx`. |

The module's own test holds what a test can check of that, over rows the test wrote, with one call:

```go
offertest.Contract(t, offer, home.GoalAsk{Picked: picked, People: []int64{0}, From: first, To: last})
```

`TestTheWateringsOfferHoldsTheContract` in `internal/example/offer_test.go` is the pattern: water plants through the module's endpoint on days the stopped clock is moved to, then ask. The ask covers at least two days and at least two readings, so there is something to compare.

A module that cannot tell what it has (the example, while it is off) answers an error and never "missing": Goals takes "missing" at its word.

Money is the first real plug-in, in `internal/money/offers.go`: `money.balance` (a level: an account's balance, a debt read as its size) and `money.spending` (a total with a cap: what went out of some categories or a group). Copy it when a number comes from an outside system: both answer one reading per day from the module's own tables, never from the outside system; `Check` refuses to make a goal until the ledger has been read whole and says `missing` or `partial` after; `Choices` asks `kit.Sees` so nobody is offered what they may not see; and `Integrations` names the module's own integration so Goals can say "Not connected". Its tests (`internal/money/offers_test.go`) run `offertest.Contract` over transactions written to the real tables.

Two rules a plug-in keeps: it never imports `internal/goals` (it imports `internal/home`, in tests as well), and it never names a `goal_*` table. If an offer seems to need a change in Goals, the seam is missing something for every module.

## 7. The screens

`web/src/modules/<id>/module.ts` is the manifest (`defineModule`): the dock entry, the routes, the widgets, the sheets, the Admin sections. `modules/movies` is a small complete one.

Everything on a board is a widget drawn as one `WidgetTile`. The tile says what it is; the container decides how that looks, the same everywhere:

```tsx
function PlantsTile() {
  const plants = usePlants();            // useQuery lives in a named hook in a .ts file
  const water = useWaterPlant();
  return (
    <WidgetTile
      label="Plants"
      owner="family"                     // whose it is; never a color
      query={plants}                     // loading, failed and empty are drawn for you
      isEmpty={(list) => list.plants.length === 0}
      emptyTitle="No plants yet"
      actions={[
        { label: 'Water all', onRun: () => { water.mutate('all'); } },
        { label: 'Add a plant', onRun: openAdd, isForParents: true },   // asks for a PIN on the wall
      ]}
    >
      {(list) => <PlantList plants={list.plants} />}
    </WidgetTile>
  );
}
```

- `query`: pass the query and draw only the data. `shared/board/WidgetTile.test.tsx` shows each state.
- `actions`: data, not buttons. One or two are buttons, more go in a menu. `isForParents` asks for a parent's PIN on the wall first; the server is still what refuses anyone else, so the endpoint behind it needs `auth.CapParent`.
- `owner` and `emphasis` (`lead`, `alarm`, `normal`, `quiet`): the theme turns them into color. A module never names a color or reads the theme, so it looks right in every theme and both schemes without knowing which is on (`docs/modules.md`, section 9). A page that is not a `Screen` draws with `useWallPreset()`.
- A widget lists only the sizes drawn on its module's approved size sheet, and each size is its own designed view, not the same view with detail left out (`docs/tile-checklist.md` section 2, `docs/widgets.md` step 2).
- Every widget has a line in its module's `Widgets` in `internal/modules`, or the server sends its tiles to the parents alone. A widget only parents should see is `isParentsOnly` and is tied there to the page whose readers may see it (`docs/visibility.md`, Tiles). One that needs a person is `isPersonal`.
- **Before a tile is done it passes `docs/tile-checklist.md`**: sizes, settings, every state (loading, error, empty, not connected, not shown, locked behind the PIN), the gallery, wall and phone, and its tests. The known gaps in the shared parts are tracked under the Platform track in `docs/plan.md`. The checkable part of it is a test, `web/src/app/tileChecklist.test.tsx`, that runs every widget listed in `app/modules.ts` at each of its sizes against a server that is slow, down, locked or has nothing to show, and checks its id, settings and gallery preview. For the empty case a tile that fetches declares `emptyState` on its `defineWidget` (the answer each route it asks gives when there is nothing, typed from the server); the test fails if the tile is blank, crashes or asks for a route it did not declare. It is part of `make check`, so a new tile must pass it before merge; a tile cannot opt out, and a failure is fixed in the tile, not in the test.
- A full-screen view is a sheet (`defineSheet`), opened by id with `useOpenSheet`, including from another module.
- A tile reads the server through a named hook. There is no store of made-up content in the browser: a screen with nothing to read draws its not-connected or empty state, and fake data is seeded on the server (`make seed`).

### A page that is a board

A module's first page is nearly always a board, and that is one component: the frame, the tiles the family arranged (or the ones it starts with) and the Arrange button behind a parent's PIN.

```tsx
const defaults: readonly Placement[] = [
  { id: 'plants.list', widget: 'plants.list', size: '2x2' },
];

export function PlantsPage() {
  return <BoardPage board="plants" defaults={defaults} title="Plants" />;
}
```

It takes everything `Page` does (`actions`, `people`, `lead`), plus `personId` for one person's board and `isFixed` for one nobody arranges. A page that needs more than a board in its body (a gate in front, a layout that follows something) composes `Page`, `Board` and `useBoardLayout` itself, as Money and Goals do.

A board for one person of a module is keyed `<module>.kid.<id>` and sits on a page with a `KidName`: the server holds it to that child, a parent and the page's own rule, and a brother or sister gets a 404. Any other per-person key falls under "any of the module's pages" in `docs/visibility.md`, and a sibling could read it.

### A page

Every page of a module is `Page` from `@/shared/board`: its first one, usually a board, and any under it (a plan, a step to work through, a list). The body is the page's own; the frame is standard. A page under another says where it sits, once, in the manifest:

```ts
routes: [
  { path: '/goals/:personId?', Component: GoalsPage },
  { path: '/goals/year', Component: YearPage, title: 'Our year', parent: '/goals' },
],
```

and the page is `Page` from `@/shared/board` around its own content:

```tsx
<Page status={<Badge tone="family">Draft until the retreat</Badge>} actions={<Button>Start</Button>}>
  …tiles, panels, tables, anything from the design system…
</Page>
```

`Page` draws the title, the trail of pages above it ("Goals › Our year"), the back arrow to `parent`, the module's place lit in the dock, the light and dark switch, kid lock and the theme. A page never navigates back by hand, names its place in the dock or adds the switch itself. A page whose title or place depends on what it shows passes `title` or `parent` itself; `lead` puts a face before the title, and `header` replaces the bar altogether (Today's clock). A full-screen view another module can open is a sheet (`defineSheet`), not a page.

### What a screen is drawn with

A module draws nothing from scratch. From the bottom up:

| Need | Take | From |
|---|---|---|
| A button, a badge, a message about what the page just did | `Button kind=`, `Badge tone=`, `Callout kind=` | `@/shared/ds` (Mantine's own are refused by lint) |
| Words, a heading, a link, a box inside a tile or page | `Text kind= tone=`, `Title order=`, `TextLink`, `Panel kind=` | `@/shared/ds`, the same way |
| An icon-only button, a table, a dialog, a yes-or-no question | `IconButton label=`, `DataTable`, `Dialog`, `ConfirmDialog` | `@/shared/ds`, the same way |
| Layout, inputs | `Group`, `Stack`, `SimpleGrid`, `TextInput`, ... | `@mantine/core`, themed |
| A block with nothing in it, loading or broken | `Notice`, or `WidgetTile` given the query | `@/shared/ds`, `@/shared/board` |
| A face, a tick row, a progress drawing, a day's schedule | the parts on `/design` | `@/shared/ds` |
| A tile on a board | `defineWidget` and `WidgetTile` | `@/shared/board` |
| An add or an edit anywhere | `Form` with a list of `FormField`s | `@/shared/ds` |
| "Which of you?" with faces to tap | `WhoDialog` | `@/shared/ds` |
| An Admin section | `CrudAdmin` | `@/shared/admin` |
| The family | `useFamily()` | `@/shared/board` |
| Today, the time, the household's zone | `useNow()`, and `lib/dates` to move and write a day | `@/shared/board`, `@/lib/dates` |

A module says what a thing is for and how much it matters, and never a color or a variant. When a module needs a look that is not here, it is added to the design system (`web/src/shared/ds/README.md`: "The bases" lists them, "Adding a base" and "Adding a part" are the steps) and shown on `/design`, not styled in the module.

### Calling the API

A read is a named hook in a `.ts` file. Its keys are the module's own, under its id, which is also its topic:

```ts
const keys = keysFor('plants');                       // lib/queryKeys.ts

export function usePlants() {
  return useQuery({ queryKey: keys.list(), queryFn: () => api('GET /plants') });
}
```

A write is `useChange`, named by its route like `api()`:

```ts
export function useWaterPlant() {
  return useChange('PUT /plants/{name}/watered', (name: string) => ({ path: { name } }));
}
```

- The route is a key of the generated table (`lib/routes.ts`), so what it takes and what it answers are typed from the server. After adding or changing an endpoint, `make types` then `make openapi` regenerate both halves.
- What the write makes stale is not written here. Its operation's `kit.Tells` names the topics, `make openapi` writes them into `routeTopics`, and `useChange` reads every query under them again once the change settles.
- For a change that should feel instant (a tick), pass `meanwhile: { key, apply }`: the query shows the change at once and is put back if the server refuses. `shared/board/useNotices.ts` is the worked one.
- Nothing in a module appends to `lib/queryKeys.ts`, calls `invalidateQueries` after a write, or uses `useMutation` directly.

### People and time

- **The family** is `useFamily()`: the people the server keeps, in the order a parent gave them, and the sample family with no server. A component never imports the sample people; only a fixtures file does, for its sample rows.
- **Now** is `useNow()`: `today` (`"2026-12-14"`, what a module asks the server about and marks as today), `date`, `time`, `minutes` and `timezone`. The clock is the server's, read in the household's zone, so a phone in another zone and a wall with a wrong clock agree with the backend. A module never calls `new Date()` or `Date.now()`.
- **Days** are the strings the API sends. `lib/dates.ts` moves them and writes them: `addDays`, `weekOf` (Monday first, as the API numbers it), `longDay` ("Monday, December 14"), `shortDay`, `daySpan` ("December 14 to 20").

### A form

Any add or edit is a `Form`: a list of fields, a draft the screen owns, and what to do with a draft that is right.

```tsx
const fields: readonly FormField<Plant>[] = [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true },
  { kind: 'number', key: 'dryAfterDays', label: 'Water every so many days', min: 1, max: 30 },
];

<Form fields={fields} value={draft} onChange={setDraft} onSubmit={save} error={saving.error?.message} />
```

The kinds are `text`, `textarea`, `secret`, `color`, `select`, `number` and `switch`. A module does not lay out `TextInput`s and write its own checks. When a form needs an input that is not one of these (a date, a person, a time of day), add a `kind` to `shared/ds/base/Form.tsx` (`shared/ds/README.md`, "Adding a field kind"); every form then has it.

"Which of you?" is `WhoDialog`, inside `OffBoard` when a tile opens it.

### A list a parent edits in Admin

A module's Admin section is a `CrudAdmin` from `@/shared/admin`, named in the module's manifest. Its rows come from a named hook in the module: a `useQuery` for the list and one `useChange` for each of add, save and remove, handed to `onAdd`, `onSave` and `onRemove`. A refusal is thrown to the form or question that sent it.

`modules/admin/usePeopleAdmin.ts` is the worked example, with a PIN sent to its own route after the row is saved. A "Who" field takes its choices from `useAdminPeople()`, which is the real family.

## 8. Errors, logging and who is asking

**Errors.** A handler never writes a status code. It returns what went wrong and ends in `kit.Fail(ctx, s.deps.Log, err)`:

| The module returns | The client gets |
|---|---|
| a store error: `store.ErrNotFound`, `ErrConflict`, `ErrReferenced` | 404, 409, 409 with a general sentence |
| `kit.When(err, store.ErrConflict, "There is already a job with that name.")` | 409 with the module's own sentence for that store error |
| `kit.Refuse("You already spun this week.")` | 409: the house says no |
| `kit.Invalid("The same tile is on the board twice.")` | 422: the request is wrong in a way the tags cannot say |
| `home.ErrForbidden` | 403 |
| anything else | 500 `internal error`; the cause goes to the log and never to the client |

**Logging.** The logger a service is given (`s.deps.Log`) already names its module on every line. Inside a request, log through `kit.Log(ctx, s.deps.Log)`: it adds the request's id, who is asking and on which device. Every response carries that id as `X-Request-Id`, the request's own log line has it, and so does the line `kit.Fail` writes for a 500, so a failure someone reports can be found. An expected refusal (a 404, a 409) is not logged. A job's failure is logged by the worker with the job's name. Never log a PIN, a token, or what someone typed into a private field.

**Who is asking.** The capability on `kit.Op` (`auth.CapWall`, `auth.CapParent`) is checked before the handler runs, and so is kid lock; a handler does neither. That settles whether the caller may use the endpoint. Whether they may touch this person's thing is the next question, and it has one answer for every module (`internal/kit/who.go`):

| Ask | With | It says |
|---|---|---|
| may this request change something that is this person's? | `kit.ActFor(ctx, personID)` | yes for a parent, for the wall with nobody signed in, and for a token; a kid who has signed in only for themselves. `home.ErrForbidden` otherwise, which `kit.Fail` answers as 403 |
| may this request see or change something private to its owner? | `kit.OnlyOwner(ctx, ownerID)`, or `kit.IsOwner` to leave a row out of a list | only the owner, signed in as themselves: not the other parent, the wall or a token |
| who did it, to write down? | `kit.Actor(ctx)` | the person signed in, or nobody for the wall and a token |
| a write that is somebody's act (a logged run, a tick that earns stars): who did it, and who entered it? | `kit.DoneBy(ctx, s.deps.DB, personID)` | a signed-in kid: the kid, whoever is named. A signed-in parent: themselves for 0, otherwise the named person, entered by the parent (`kit.Refuse` for someone not active, `store.ErrNotFound` for nobody's id). Refused with the kit's own sentence for the wall with nobody signed in ("Tap your face first.") and a proxy sign-in linked to no person; `home.ErrForbidden` for a token |

The wall is the family's shared screen, so with nobody signed in it may act for anyone, and anything a child does there takes the person from the request, not the session. Kid lock is what closes a wall, and it is the platform's. A job has no principal.

A rule that is not one of these four is the module's own (a chore only its helper may tick): write it as a function in the module that returns `home.ErrForbidden`, and use `auth.From(ctx)` for the principal (`.Parent()`, `.Is(personID)`, `.PersonID`). When a second module needs the same rule, it moves into `who.go` with a row in its test's table; do not copy it.

A list that asks `Sight.Can` about many rows calls `sight.Prepare(chains...)` once after reading them, with one chain per row, so the rules are read once and not for each row (`docs/visibility.md`); the answers are the same without it.

## 9. Testing a module

A module's backend test lives in its own package and drives the real server:

```go
func TestWatering(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)

	resp := apitest.Do(t, wall, http.MethodPut, "/api/v1/plants/Fern/watered", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
}
```

| What | How |
|---|---|
| A whole world for one test | `moduletest.New(t)`: the real server with every module wired, a database of its own, a stopped clock (`env.Clock.Advance`), its own bus |
| Who is calling | `env.AsDevice(t)` (a wall), `env.AsPerson(t, id)`, `env.AsParent(t)`, `env.AsService(t, scope)`, `env.Anonymous()`; `env.People(t)` is the sample family |
| Calling | `apitest.Do`, then `apitest.WantStatus`, `apitest.Decode[T]`, `apitest.WantProblem` for an error's sentence |
| What was published | `events := env.Published(t)`, then `events()` |
| The module's rows, directly | `env.DB`; or `storetest.Open(t)` for a test of the queries alone |
| A module not in the list yet | `moduletest.New(t, apitest.WithModules(...))` with its own line (`example.Entry`), as `internal/example` does; a parent who must have a PIN behind a write is `env.AsParentWithPIN(t)` |
| Reading the server's log | `apitest.WithLog(...)` |

Every test starts with `t.Parallel()`. They share nothing: each world's database is a clone of one template that was migrated once, so a test costs the same however many migrations there are, and the suite uses every core. The two exceptions are a test that sets an environment variable and one that measures real time; each says why in a comment.

Cover, through HTTP: the happy path, who is refused, each bad input, what was published, and what a job does when the clock moves.

### The screens

A module's screens are tested the same way, from the module's own folder: `renderModule(module, { at: '/plants', api: { ... } })` mounts the module as the shell does over a stubbed server whose routes and answers are typed from the API, and `renderAdmin(module, 'plants')` mounts an Admin section. `docs/testing.md` is the whole scheme: the stubbed server, the fixtures, what a test asserts, and where browser tests fit.

### Jobs, and more than one copy

Several copies of the server may share one database. Every copy serves requests, but the timer jobs run on one: the copy holding a Postgres advisory lock on a connection of its own (`internal/leader`). Another copy is on standby and takes over within about 10 seconds when the leader goes. Admin's log says which way a copy went ("Running the jobs", "Standing by" when another copy holds the lock, "Stopped the jobs" after a lost connection). A copy that cannot open its connection for the lock raises a notice for the parents ("Jobs are not running") after three tries, and takes it down when it leads. `DATABASE_URL` must reach Postgres directly, or through a pooler in session mode, never transaction mode.

The leader is an economy, not a safety. When the leader's session dies, Postgres frees the lock at once, but the old leader finds out at its next ping, so for up to 8 seconds two copies may run jobs. So a job must be safe to run twice at once: a conditional write, a unique key, a row lock or a lock by name (`store.LockName`, all listed in `internal/store/session.go`). State another copy must agree on lives in Postgres; memory is for caches.

What each job does if it runs twice for a few seconds:

| Job | Twice is harmless because | Guard still to come |
|---|---|---|
| `<key>.sync` (every integration's Sync) | a second read writes the same rows and costs a call; an OAuth integration (Google Calendar, Strava) refreshes under the account's row lock, so a rotating refresh token cannot be spent twice, and a run of one system at a time is held across copies by the sync lock by name | in place: the refresh under the row lock and the sync lock by name |
| `day.changed` | it may publish the day twice; screens read again | in place: only the run that moves the stored date publishes |
| `auth.sweep` | deletes what has lapsed; the second finds nothing | none |
| `log.purge` | deletes old entries up to a limit; the second finds fewer | none |
| `goals.sources` | a source's read runs under that source's row lock and writes nothing the second time; the marks of what changed are in memory, and the bus bridge brings the other copies' events to its sink, so the leader's marks include what a write on another copy changed | nothing: the bridge landed (a missed notify is made up within about 30 s, and the hourly full pass covers the rest) |
| `calendar.leave` | an alert is a notice, and a notice is an upsert | none |
| `movies.purge` | deletes what is too old; the second finds nothing | none |
| `auth.setup` | the code and its guess counts are rows (`setup_codes`, `setup_misses`), so any copy redeems what the leader printed; the first run of a copy that starts leading replaces a waiting code with its own | one printed code, whichever copy redeems it |

A sync that cannot get its lock connection three runs in a row (the database refused one) puts up the integration's notice for the parents ("is not being read") and takes it down on the next run that reaches the database; that is never recorded as the outside system failing. Every job is harmless twice or guarded. Nothing in the platform now keeps state in a process that two copies must agree on. A new job adds a row here.

## 10. The order, and the gate

1. Add the id to both lists (`modules.New`, `app/modules.ts`) with an empty service and a `module.ts`.
2. Migration, store, wire, `Routes` on the service (section 3). `make migrate`, `make types`, `make openapi`.
3. `Seed`, so `make seed` shows something.
4. Hooks, widgets, the page. `make catalogue`.
5. Notices, settings, jobs as the module needs them.
6. Tests through HTTP for the backend (section 9); tests through `renderUi` and `stubApi` for the tiles.
7. `make check`.

## 11. Not to do

- Import another module, or read its tables.
- Put SQL outside `internal/store`, or a store type on the wire.
- Check the module's switch yourself, or return an error's text in a 500.
- Draw a banner, a toast or a badge of your own for something that wants attention: raise a notice.
- Name a color in a widget, or keep a tile's shape or settings in the module: the board has them.
- Fail on stored settings. Parse them, with defaults.
- Import `internal/goals` or name a `goal_*` table. Offer the number as a goal instead (section 6, "Offering something as a goal").

## 12. More than one copy of the server

Several copies of the server may run on one database (a rolling deploy, a replacement pod, a second copy by choice), so a module is written as if it were always one of several. Every copy has its own memory and its own clock; they share Postgres. `env.Twin(t)` (`docs/testing.md`) starts a second copy in a test.

- **State another copy must agree on lives in Postgres.** A row, a unique key, a sequence. Memory is for caches that may be stale (a picture, a feed, a name looked up) and for one-at-a-time calls to an outside system, where the worst a second copy does is call once more. A "what is in flight" map is a cache; an "is this done" flag is state.
- **A limit that protects the household counts in Postgres.** PIN tries, a setup code's guesses, money: a copy that counts alone lets a burst through. A limit that only spares an outside system (a search allowance) may be per copy.
- **A job may run on another copy than the one that took the write.** Hand work to a job through a row or an event, never through a field on the service. One copy runs the timer jobs at a time (the job leader, by a lock on Postgres), and a handoff can overlap one run for a moment, so a job must be safe when two runs overlap: conditional writes, unique keys, or a lock by name (`store.LockName`; a sync of an integration takes `store.LockSync`).
- **Order by Postgres, not by a clock.** Two copies' clocks differ. "Done after this began" is a sequence's number, not a time; a time is for what a person reads.
- **`Start` and `Stop` touch this process only.** A cache, a connection, a flag of this copy. The module's rows are not theirs to reset.
- **A sink does no I/O** and hears events from every copy: the bus carries each event to the other copies over Postgres (`internal/events`), without the body a webhook would send.
- **Rolling deploys run the old binary on the new schema for a while.** Rename or drop a column in two releases: add, then remove.
- **A direct Postgres connection.** The server holds connections of its own outside the pool (locks, listening). A transaction-mode pooler between it and Postgres breaks them without an error. `DATABASE_URL` is a direct address.

These are what the platform does and what new code must do. The setup code and its guess windows are rows too (`setup_codes`, `setup_misses`).

The example module shows the first rule: its plants, their owners and the days they were watered on are the rows of `example_plants` and `example_waterings` (`queries.go`). Only the almanac's tip, a cache, and whether this copy has the module started stay in memory. `TestAPlantAddedOnOneCopyIsThereOnTheOther` holds it to that.
