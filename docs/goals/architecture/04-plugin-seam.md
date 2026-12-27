# 04. The plug-in seam

Goals is an overlay on the other modules. A module offers things that can become goals, supplies the numbers for them, and may bring ready-made goals with a starting board. Goals keeps the shapes, the scoring, the entries and the tiles. This document is the contract between the two, written against `main` as it stands (`2a4d11b`). Nothing here is built.

Read [01-overview.md](01-overview.md) for the vocabulary and [02-model.md](02-model.md) for the tables. Scoring is [03-scoring.md](03-scoring.md). The platform parts this seam needs first are listed in [08-shared-platform.md](08-shared-platform.md), and the first real plug-in is in [09-plugins.md](09-plugins.md).

Everything marked **new** does not exist on the working tree. Everything else was read there.

## 1. The seam in one page

```
  a module (money, chores, a future workout)            Goals
  ------------------------------------------            -----------------------------------------
  backend service implements                            internal/goals builds one type registry
    home.GoalOfferer (new)                                built-in types  +  offered types
      GoalOffers() []home.GoalOffer   ----------------->  (deps.Src.GoalOffers, filled by modules.connect)

  its own Sync or its own write ends                    Goals is an events.Sink: an event on the
    -> the platform publishes on the module's topic --->  module's topic marks its sources dirty

      offer.Read(ctx, ask)  <---------------------------  the job goals.sources asks for a range
      []home.GoalReading    --------------------------->  and copies the answer into goal_entries

  frontend manifest (module.ts) lists                   Goals' new-goal form reads the registry
    goalOffers    (icon, optional panel)   ------------>  (useRegistry), never a module's folder
    goalTemplates (prefilled form + board) ------------>
```

| Word | Meaning |
|---|---|
| Offer | One kind of thing a module can turn into a goal: "an account's balance", "spending in these categories", "miles run". Declared by the module as a `home.GoalOffer`. |
| Offered type | The goal type an offer becomes in Goals' registry. Its key is the offer's key. |
| Source | One goal's use of an offer: the offer's key plus what the parent picked (an account, some categories). A row in `goal_sources`. |
| Reading | One dated value a module answers with: a day, a value in thousandths, a person or the household, and the module's own stable reference for it. |
| Read | One call of an offer's `Read` and the copy of its answer into `goal_entries`. |
| Template | A ready-made goal a module's manifest declares: a goal type, a prefilled form and a starting board. |

Rules that hold everywhere in this document:

1. No module imports another, on either side. The backend meets through `internal/home`; the frontend meets through the registry in `web/src/shared/board` and through ids.
2. Goals pulls; a module never pushes. A module answers a read from its own tables and does not know whether any goal exists.
3. Goals scores only its own rows. A reading is copied into `goal_entries` before it is ever scored ([03-scoring.md](03-scoring.md)).
4. Goals holds no name of a module, an offer or an outside system in its code. Section 9 is the reviewer's checklist.

## 2. What main already has, and what the seam is modeled on

| Existing on main | Where | What the seam copies from it |
|---|---|---|
| A service says what it brings by what it implements; `connect` finds it by type assertion and fills `home.Sources` | `internal/modules/modules.go` (`connect`), `internal/home/home.go` (`Sources`) | `home.GoalOfferer` is found the same way and lands in `Sources.GoalOffers`. |
| `home.Integrator` returns `[]home.Integration`: a struct of plain fields plus functions (`Check`, `Sync.Run`, `Holds.List`, `Field.Choices`), and the registry fills in `Module` | `internal/home/integrations.go` | `home.GoalOffer` has the same form: data, functions, and `Module` filled in by the registry. |
| A switched-off module's to-dos are left out by reading `ModuleSwitches` beside a key-to-module map | `internal/home/todos.go` (`liveSources`) | `home.LiveGoalOffers` (new) leaves out a switched-off module's offers the same way. |
| When a sync changed rows the platform publishes `integration.synced` on the module's topic | `internal/kit/sync.go` (`attempt`) | That event is how a read is triggered after a module's sync. The module writes nothing for it. |
| A sink hears every event synchronously inside `Publish` | `internal/events/events.go` (`Sink`), `modules.connect` (`Bus.AddSink`) | Goals' sink only marks sources dirty; the job does the read. |
| A module lists its things as `home.Thing`s and asks `kit.Sees` | `internal/home/visible.go`, `internal/kit/sight.go`, `internal/money/things.go` | A goal is a thing; an offer's choices are answered through the module's own `kit.Sees` (section 8). |
| A manifest lists `routes`, `widgets`, `sheets`, `admin` and one `metrics` (a `MetricSource`); `createRegistry` flattens them and refuses a widget or sheet id used twice; `RegistryProvider` builds the registry from what `GET /modules` says this reader has (`asSaid`): a switched-off module is dropped whole, and a page the reader may not see has no route | `web/src/shared/board/module.ts`, `registry.ts`, `RegistryProvider.tsx`, `useModuleSwitches.ts` (`useModulesSaid`) | `goalOffers` and `goalTemplates` are two more lists on the manifest, read the same way. A module with a closed page keeps its offers and templates: only its routes are cut. |
| A board names a widget by id; a placement whose widget has gone is left off | `web/src/shared/board/widget.ts` (`Placement`), `Board.tsx` | A template's board is a list of widget ids and sizes, mixing `goals.*` tiles with the module's own. |
| A module never imports another, lint-enforced from the folder list | `web/eslint.config.js` (`moduleZones`) | Unchanged. It already covers templates, because a template names widgets by id string. |
| The web `Metric` a tile follows through a `follow` field: a module names one `metrics?: MetricSource` (`{ queryKey, read }`), and `useFollowable` asks only the sources a tile wants | `web/src/shared/board/metric.ts`, `useFollowed.ts` | Not part of this seam. A web `Metric` is read by a browser that is showing a tile and keeps nothing; a goal's history must be kept when no screen is open. The two stay separate. |

`docs/modules.md` (lines 165 and 173) names a server `MetricSource` capability that was never written. `home.GoalOfferer` takes its place; `docs/modules.md` is corrected in the change that adds the interface. The web type of the same name (`MetricSource` in `web/src/shared/board/metric.ts`) is the tile-follow mechanism of the row above and is something else.

## 3. Backend: what a module declares

All of this section is **new**, in `internal/home/goaloffers.go`. `internal/quantity` (a value in thousandths; see [03-scoring.md](03-scoring.md)) is also new and is a leaf package, so `internal/home` may import it.

`internal/home` cannot import `internal/goals/score`: that would make the platform's seam depend on a module, and every plug-in would import a Goals package. The offer therefore states shape, direction and the rest as plain strings with constants declared in `home`. Goals converts them to kernel types when it builds its registry and refuses, at start, an offer whose strings it does not know.

```go
// GoalOfferer is a service with things that can become goals.
type GoalOfferer interface {
	GoalOffers() []GoalOffer
}

// Output is one thing a module can tell others about: a number today. It
// is data and a few functions over the module's own tables. A module lists
// its outputs (home.Outputter), or its goal offers, each of which is an
// output (internal/home/outputs.go).
type Output struct {
	// Key names it for good: "<module id>.<name>", lower-case words joined by
	// underscores, as "money.balance". It is stored on every goal made from
	// it (goal_sources), so it is never renamed once shipped.
	Key string
	// Module is the id of the module that declared it. The registry fills it in.
	Module string
	// Label and Blurb are what a picker shows.
	Label, Blurb string
	// Kind is what it is: OutputNumber.
	Kind string
	// For says whose numbers it has: GoalForHousehold (one number, nobody's:
	// an account), GoalForPeople (one per person: miles run), or both.
	For []string
	// Fields are what a parent picks: which account, which categories. Never
	// a secret, never an amount. Choices asks kit.Sees and leaves out what
	// the reader may not see.
	Fields []GoalField

	// Reveals names the chains of the module's things a read reveals, for
	// what was picked and for person (0 when none): each chain the thing's
	// id and then each thing it is in, nearest first, as home.Visibles lists
	// them. A choice's chain is the one its Choices filtered it by. The
	// platform asks each chain of the reader's sight (kit.MayRead) with the
	// open default of its first thing (home.Thing.Open); Reveals gives the
	// chains only.
	Reveals func(ctx context.Context, picked GoalPicked, person int64) ([][]string, error)
	// ParentsOnly says only a parent may read it, whatever the rules on its
	// things say. A money unit must set it.
	ParentsOnly bool
	// Goal says whether a goal may be made from it: OutputGoalNo,
	// OutputGoalYes, or OutputGoalLocked (a goal made from it is seen by
	// parents only and cannot be widened). A money unit is never yes
	// (COL-298; docs/money/README.md, sections 1 and 8).
	Goal string
	// Integrations are the keys of the home.Integrations its numbers come
	// from, each one its own module declares; empty when they are the
	// module's own. Goals reads the platform's state for them to say "Not
	// connected"; it never reads the system.
	Integrations []string

	// Check looks at what was picked and says whether it can be read. Nil
	// when anything picked is fine.
	Check func(ctx context.Context, picked GoalPicked) (GoalSourceState, error)
	// Since is the earliest day Read can still answer for. Nil when there is
	// no limit.
	Since func(ctx context.Context, picked GoalPicked) (dates.Date, error)
	// Open is where the number is kept up: "Open in YNAB" and its address.
	// Nil when there is nowhere to send a person.
	Open func(picked GoalPicked) (label, url string)

	// Number is what a number output is and how it is read.
	Number
}

// Number is the part of an output that is a number.
type Number struct {
	// Unit is what a value is: its kind ("money", "distance", "count"), the
	// word shown after it, how many decimals, and the step.
	Unit GoalUnit
	// Shape is GoalShapeTotal or GoalShapeLevel (section 12, open point 1).
	Shape string
	// Counting is GoalCountSum (amounts add up) or GoalCountDays (distinct
	// days count, as sessions do), for a total.
	Counting string
	// Aggregate is GoalLatest or GoalBest, for a level.
	Aggregate string
	// Read answers every reading it has in a range. The contract is below.
	Read func(ctx context.Context, ask GoalAsk) (GoalAnswer, error)
}

// GoalOffer is an output a goal can be made from, and what only Goals
// needs of it. The module does not know whether any goal uses it.
type GoalOffer struct {
	Output

	// Direction is GoalAtLeast or GoalAtMost, for a total.
	Direction string
	// Frames, Periods and Rhythms narrow what the form may offer. Empty
	// means everything the shape allows. A number that only exists month by
	// month lists the rhythms from the month up.
	Frames, Periods, Rhythms []string

	// Hand says whether entries logged by hand may sit beside the module's:
	// GoalHandNone (the module is the only place the number is kept) or
	// GoalHandBeside (both count, and a fed entry may take the place of a
	// matching hand entry: Match says how close "matching" is).
	Hand  string
	Match GoalMatch
	// CatchUp says the goal's catch-up switch may be shown. True only for an
	// amount (Counting sum). The switch itself is off until a parent turns it on.
	CatchUp bool

	// Drawings and Words are optional. Empty, the goal is drawn and worded as
	// its shape's generic type is.
	Drawings []string
	Words    map[string]string

	// Suggest proposes a target to copy once into the form. Nil when it has none.
	Suggest func(ctx context.Context, picked GoalPicked) (quantity.Quantity, bool, error)
}

// GoalUnit is what a value of an offer is.
type GoalUnit struct {
	Kind, Label string
	Decimals    int
	Step        quantity.Quantity
}

// GoalField is one thing a parent picks for a goal made from an offer.
type GoalField struct {
	Key, Label, Help string
	// Kind is GoalFieldOne (one of a list), GoalFieldMany (several of a
	// list) or GoalFieldSwitch.
	Kind     string
	Required bool
	// Choices lists what can be picked, for the reader of this request. The
	// module asks kit.Sees before it answers, so nobody is offered a thing
	// they may not see. A choice carries no amount.
	Choices func(ctx context.Context) ([]GoalChoice, error)
}

// GoalChoice is one thing a GoalField can be set to.
type GoalChoice struct {
	Value, Label string
	// Group gathers choices under a heading: a category group.
	Group string
	// Thing is the id of the home.Thing this choice is, when it is one:
	// "money.account.<ref>". One id for one thing, everywhere.
	Thing string
}

// GoalPicked is what was picked for one goal, by field key. Every value is
// a list; one pick is a list of one.
type GoalPicked map[string][]string

// GoalMatch says when a fed entry and a hand entry are the same thing.
type GoalMatch struct {
	// Within is how far apart two values may be and still match. Percent is
	// the same as a share of the fed value. The larger of the two applies.
	// Both zero: Goals' default, one step or ten percent.
	Within  quantity.Quantity
	Percent int
}

// GoalAsk is one request for readings.
type GoalAsk struct {
	Picked GoalPicked
	// People are whose numbers are wanted; a zero id is the household's.
	People []int64
	// From and To are the first and last day wanted, both included.
	From, To dates.Date
}

// GoalReading is one dated value.
type GoalReading struct {
	// Ref is the module's own name for this fact, the same on every read
	// while it is the same fact: "day:2027-03-14", "activity:8841". At most
	// 120 characters. Goals copies it and never reads into it.
	Ref string
	On  dates.Date
	// Value is in thousandths, already turned the way the goal counts: money
	// spent counts up, a debt is its size.
	Value quantity.Quantity
	// PersonID is whose it is; zero for the household's.
	PersonID int64
	// Detail is small extras an entry may show: minutes, reps. Never a payee,
	// a memo or a name.
	Detail map[string]string
}

// GoalAnswer is what a read returned.
type GoalAnswer struct {
	Readings []GoalReading
	State    GoalSourceState
}

// GoalSourceState says whether what was picked is still there.
type GoalSourceState struct {
	// State is GoalSourceOK, GoalSourcePartial (some of what was picked has
	// gone) or GoalSourceMissing (all of it has).
	State string
	// Detail is a sentence a parent can read, with counts and no names:
	// "1 of 5 categories is no longer in the budget."
	Detail string
}
```

### 3.1 How an offer reaches Goals (new code on the platform side)

| Part | Where | What it does |
|---|---|---|
| `Sources.GoalOffers []GoalOffer`, `Sources.Outputs []Output` | `internal/home/home.go` | Every module's offers, each with `Module` filled in, and every output: each offer's and each `home.Outputter`'s. |
| One more assertion in `connect` | `internal/modules/modules.go` | `if v, ok := svc.(home.GoalOfferer); ok { ... }`, copying the pattern used for `home.Integrator`. |
| `home.LiveGoalOffers(ctx, d) ([]GoalOffer, error)` | `internal/home/goaloffers.go` | The offers whose module is switched on, by `d.DB.ModuleSwitches`. The pattern is `liveSources` in `internal/home/todos.go`. |
| `home.ValidGoalOffer(o GoalOffer) error` | `internal/home/goaloffers.go` | The form rules one offer can answer by itself, below. Called by `ValidGoalOffers`, and by Goals when it builds its registry. |
| `home.ValidOutputs(outputs []Output, integrations []Integration) error` | `internal/home/outputs.go` | The rules across the list of outputs: each passes `ValidOutput`, no key is listed twice, each key's first part is its `Module`, and each of its `Integrations` is one the same module declared. Called at start, when the list is built. |
| `home.ValidGoalOffers(offers []GoalOffer) error` | `internal/home/goaloffers.go` | Each offer passes `ValidGoalOffer`. Called at start, after `ValidOutputs`. |
| `kit.MayRead(ctx, d, sight, o, picked, person) (bool, error)` | `internal/kit/outputs.go` | The platform's rule for who reads an output: a parent always; nobody else when it is `ParentsOnly`; otherwise every chain `Reveals` names must be listed by its module (none when the module is off) and pass `sight.Can` with its first thing's `Open`. |

`ValidOutput` (and so `ValidGoalOffer`) refuses an output when any of these fails:

- `Kind` is `number`; `Reveals` is not nil; `Goal` is no, yes or locked.
- A money unit is `ParentsOnly` and its `Goal` is never yes.
- `Key` matches `^[a-z][a-z0-9_]{1,30}\.[a-z][a-z0-9_]{1,30}$` and its first part is `Module`. The "first part is `Module`" check is skipped while `Module` is empty (an offer read straight from a service, before `connect` filled it in).
- `Shape` is total or level; `Direction` and `Counting` are set only on a total; `Aggregate` only on a level.
- `Unit.Kind` is one of `count`, `distance`, `weight`, `duration`, `money`, `percent`; `Unit.Step` is positive; a money unit has zero or two decimals.
- Every word in `Frames`, `Periods` and `Rhythms` is a known one.
- `For` is not empty; for an offer, `Read` is not nil and `Goal` is not no.
- `CatchUp` is true only when `Shape` is total and `Counting` is sum. Sessions and fixed-day habits never catch up.
- `Hand` is one of the two values; `Match` is set only with `GoalHandBeside`.
- Every `GoalField` has a key unique in the offer, and a `Choices` function unless it is a switch.

`ValidOutputs` refuses a list when any output fails the rules above, or when any of these fails:

- No key is listed twice.
- Each key's first part is its `Module`.
- Each of `Integrations` is the key of an integration the same module declares.

### 3.2 The read contract

A module's `Read` must hold all of these. `offertest.Contract` (section 10) checks the ones a test can check.

1. **Complete.** It returns every reading it has for `Picked` and `People` with a day in `From` to `To`. Goals treats a reference that is missing from the answer as a fact that is gone. A module that is switched off cannot say what it has, so its `Read` and `Check` answer an error ("the module is off"), never an empty answer or `missing`; Goals treats that error as "try later" and never as facts gone.
2. **Stable references.** The same fact has the same `Ref` on every read. A fact that changed (a corrected amount, a moved date) keeps its `Ref`.
3. **Its own tables only.** `Read` runs SQL over the module's tables through the store helpers. It never calls the outside system: keeping the tables in step is the `Sync`'s work. A read is therefore cheap and may run inside a request.
4. **Finest grain, no windows.** A total answers one reading per fact or per day (a day's spending, one run). It never adds up a week or a month: Goals owns windows, so a weekly and a monthly goal over the same source always agree. A level answers the level at the end of a day, at most one per day and person.
5. **No viewer.** A read is asked by a job with no principal and answers unmasked. Who may see the result is decided on the goal (section 8).
6. **No names.** No payee, memo or title crosses. `Detail` is for small measured extras only.
7. **Bounded.** `Since` says how far back it can answer. Goals asks for at most 400 days and refuses an answer of more than 5,000 readings whole.
8. **Context.** Every query takes the caller's `ctx`.

## 4. How Goals copies readings into entries

The tables are in [02-model.md](02-model.md). What this seam needs from them:

| Table or column | Meaning here |
|---|---|
| `goals.type_key` | The offer's key for a goal made from an offer; a built-in key otherwise. A format-checked string, so a new offer needs no migration. The format gains the dot: `^[a-z][a-z0-9_]{1,30}(\.[a-z][a-z0-9_]{1,30})?$`. |
| `goal_sources` (new) | One row per goal per stretch of settings: `goal_id`, `offer_key`, `module`, `picked` (JSONB, the `GoalPicked`), `reads_from` (first day it supplies), `ended_on` (set when the source is changed or cleared; at most one live row per goal), `state` (`ok`, `partial`, `missing`), `state_detail`, `last_read_at` (the last read, or the moment a closed goal was opened again). There is no `paused_on`: the day reads stopped is the day of the last read. |
| `goal_entries.origin` | `source` for a copied reading, beside the hand origins. |
| `goal_entries.source_id`, `source_ref` | Which source row an entry was copied by, and the reading's `Ref`. Unique on `(source_id, track_id, source_ref)` where the entry is live. `recorded_by_id` is always empty on such an entry. |
| `goal_entries.superseded_by_id` | On a voided hand entry: the fed entry that took its place. |

One read of one source, in one transaction:

```
since   = offer.Since(picked)                       (the zero date when nil)
from    = later of source.reads_from and since
answer  = offer.Read({picked, people of the goal's live tracks, from, today})

for each reading in answer:
    track = the goal's track for reading.PersonID   (zero: the shared or household track)
    no such track                -> skip it, count it as skipped
    no live entry with this ref  -> insert (origin source), then try to supersede (4.2)
    live entry, same day and value -> nothing
    live entry, different        -> update its day, value and detail in place

for each live entry of this source dated from..today whose ref is not in answer:
    void it; if it had superseded a hand entry, bring that hand entry back

set source.state, state_detail, last_read_at
```

### 4.1 The rules

| Rule | Statement |
|---|---|
| Idempotent | A read run twice writes nothing the second time. The unique index on `(source_id, track_id, source_ref)` is what makes a retry safe, not the code. |
| Corrections happen at the source | A fed entry is never edited or removed by hand. A corrected or back-dated fact changes its reading; the next read updates the entry in place. The entry is not voided and re-made, because a reading for a running day changes at every sync. The run is recorded as counts (4.4). |
| Vanished facts | A reference missing from a complete answer is voided, but only for days from `since` on. A reading older than the module still keeps is the goal's own by then and stays. |
| Backfill | `reads_from` starts as the goal's first day. A parent may set the goal's start back; the next read copies the earlier days, as far as `since`. A goal cannot read from before `since`, and the form says how far back the source goes. |
| Hand entries | With `GoalHandNone` the service refuses a hand entry on the goal and the tile draws no log control; it shows the offer's `Open` link in the opened goal. With `GoalHandBeside` both kinds count. A goal whose type's `Hand` is `GoalHandNone` sends no to-do: there is nothing a person can do for it in Goals. A goal whose offer is `GoalHandBeside` sends its asks as a built-in goal does. |
| A failed read | Nothing is written and `state` is unchanged. The run is recorded with its error. The next tick tries again. |
| People | A reading for a person who has no live track in the goal is skipped. A module is asked only for the people in the goal. |

### 4.2 A fed entry may supersede a matching hand entry

This applies only to an offer with `GoalHandBeside`, and only when a fed entry is first inserted.

1. Look for live hand entries on the same track and the same day.
2. Among them, take the one whose value is closest to the fed value, if it is within `Match` (for `GoalCountDays`, any hand tick that day matches).
3. Void that hand entry and set its `superseded_by_id` to the fed entry. It stays in the history as voided, with what it said. One `supersede` row is written to `goal_entry_edits` in the same transaction, with nobody named.
4. One fed entry supersedes at most one hand entry, and a hand entry is superseded at most once.
5. If hand entries exist that day and none is within `Match`, nothing is voided. The opened goal flags the day "possible duplicate" for a parent to settle. The flag is worked out on read and not stored.
6. If the fed entry is later voided because its fact vanished, the hand entry it superseded is brought back in the same transaction, with one `restore` row in `goal_entry_edits`, nobody named.

### 4.3 Who triggers a read, and why

| Trigger | Mechanism | Why it exists |
|---|---|---|
| The module's own Sync finished and changed rows | The platform already publishes `integration.synced` on the module's topic (`internal/kit/sync.go`). Goals' service is an `events.Sink` (new); `Handle` sees the topic is a module with offers and marks that module's sources dirty. | Fresh numbers reach a tile within a minute of a sync, with no line of code in the module. |
| A write in the module (a chore ticked) | The operation's `kit.Tells(event, topics...)` names the module's own id as a topic, as every module's writes do. The same sink marks the same sources dirty. | A module with no outside system is covered by the same rule. |
| The clock | The job `goals.sources` (new, from the service's `Jobs()`) runs every minute, reads what is dirty, and once an hour reads every live source. | The sink's marks are kept in memory and are lost on a restart; the hourly pass and a mark-all at `Start` make that harmless. A day that rolls over with no event is also caught here. |
| A goal was just made, or its source or start changed | The handler runs one read before it answers. A failure does not fail the write; the job tries again. | The new tile has numbers at once. It is allowed because a read never calls outside (3.2, rule 3). |
| A module was switched on or off | `module.updated` on the `modules` topic (`internal/httpapi/routes_modules.go`). The sink marks everything dirty; the job re-reads the switches (section 7). | Pausing and resuming need no restart. |

`Handle` runs synchronously inside `Publish`, so it does no I/O: it takes a lock, adds module ids to a set and returns.

A push seam, where a module calls Goals with new values, was rejected. The module would need to know Goals exists, values pushed while Goals is off would be lost, and a retry could count twice. With a pull, the module is a pure function of its own tables and any read can be run again.

### 4.4 What a run says

- Each run of `goals.sources` that wrote, changed or voided anything is recorded with `kit.Record` (`internal/kit/record.go`): module `goals`, kind `sources`, and facts that are counts by offer key (`kit.Count`). Never a value, a title or a picked name. A run that changed nothing is `Quiet`.
- After a run that changed entries, the job publishes one event for the screens on the `goals` and `todos` topics. A job is not a handler, so it publishes for itself, as `kit.Sync` does. The event's name is fixed in [07-backend-and-api.md](07-backend-and-api.md).
- Goals raises no notice for a source that is not answering. The platform already raises `admin.integration` while an integration fails.

## 5. The type registry

There is one registry, in `internal/goals/types` ([03-scoring.md](03-scoring.md) describes the package). It holds two kinds of type in one list:

| Kind | Declared | Key | Entries come from |
|---|---|---|---|
| Built-in | In `internal/goals/types`, one file each: count, habit, measure, checklist, countdown | No dot: `habit` | A person, by hand |
| Offered | By a module, as a `home.GoalOffer` | One dot: `money.balance` | The module's readings, and by hand as well when the offer allows |

```go
// in internal/goals/types (new)

// Registry is every goal type the server knows: the built-in ones and the
// ones modules offered.
type Registry struct{ /* ... */ }

// NewRegistry is the built-in types and any extra, in picker order.
func NewRegistry(extra ...Type) (*Registry, error)

func (r *Registry) All() []Type
func (r *Registry) Get(key string) (Type, bool)
// For is the type a goal is drawn and logged with: its own when the key is
// known, and the generic type of its shape when it is not.
func (r *Registry) For(key string, shape score.Shape) Type
```

- `types` may not import `internal/home` (the kernel's import rule). The conversion from an offer to a `Type` therefore lives in the service package: `internal/goals/offered.go`, `typeOf(o home.GoalOffer) (types.Type, error)` (new). It maps the plain strings to `score.Shape`, `score.Direction`, `score.Aggregate` and `score.Counting`, fills what the offer left empty from the shape's generic type, sets `Module` and `Hand`, which a built-in type leaves zero, and takes `CatchUp` from the offer.
- The registry is built on first use from `deps.Src.GoalOffers`, never in `New`: `Src` is filled after every service is constructed. It holds every offer, on or off. Whether a type is offered right now is asked separately with `home.LiveGoalOffers`.
- **The kernel sees no difference.** `score.Score` is handed a `Definition`, a track, entries, revisions and skips. The definition is built from the goal's own typed columns and nothing else (shape, direction, aggregate, counting, frame, period, weekdays, rhythm, dates and `step_milli`); the type wrote `counting` and the step into the row when the goal was made, so a goal whose type has gone scores the same. An entry's origin is not an input. A goal made from an offer and a goal logged by hand with the same definition and the same entries get the same facts, and one table test proves it (section 10).
- A type cannot change how progress is computed, built-in or offered. An offer has no scoring hook.
- A goal whose type key is no longer in the registry falls back to its shape's generic type through `For` and still scores and draws from its entries (section 7, "the offer is gone").

On the wire the catalog of types is one list ([07-backend-and-api.md](07-backend-and-api.md)): each built-in type, then each live offer with its `module`, its `fields` (key, label, help, kind, required), its `hand` mode, its `audience` prefill, whether catch-up may be shown, and its `open` label. A field's choices are a second read, asked when the form opens the field, answered by the offer's `Choices` for that reader. Type keys are plain strings on the wire, so a new offer changes no wire type.

## 6. Frontend: what a module's manifest declares

The fields a parent picks for an offer are **data from the server**, drawn by the shared `Form`. A module writes no form component for its offer. What the manifest adds is the part that must be code or belongs to the wall: an icon, an optional panel, and templates.

All new, in `web/src/shared/board/`:

```ts
// goalOffer.ts
/**
The screen half of something a module offers as a goal. The offer itself is
the server's; this adds what only the web can hold.
*/
export interface GoalOfferUi {
  /** The offer's key: "money.balance". Starts with the module's id. */
  type: string;
  /** Drawn in the picker and on the goal's tiles, through the kit's Icon (`IconPicture` from `@/shared/ds`). */
  icon: IconPicture;
  /** An extra panel in the opened goal: the plates for the next lift. */
  Detail?: ComponentType<{ goalId: string }>;
}
export function defineGoalOffer(offer: GoalOfferUi): GoalOfferUi;

// goalTemplate.ts
/**
A ready-made goal: a kind of goal, a form already filled in, and the board
the new goal starts with.
*/
export interface GoalTemplate {
  /** "module.name": "workout.marathon". */
  id: string;
  name: string;
  blurb: string;
  /** The goal type it makes: one of this module's offers, or a built-in type. */
  type: string;
  /** What the new-goal form starts with. The parent may change any of it. */
  form: GoalPrefill;
  /** The goal's own board as it starts: any module's widgets, by id. */
  board: readonly TemplateTile[];
}

/** One tile of a template's board. The goal it is about is the board's subject. */
export interface TemplateTile {
  widget: string;
  size: TileSize;
  settings?: unknown;
}

/**
The form's starting answers. Days are counted from the day the goal is made,
because a template knows no dates.
*/
export interface GoalPrefill {
  title?: string;
  frame?: string;
  period?: string;
  rhythm?: string;
  targetMilli?: number;
  dueInDays?: number;
  isCatchUpOn?: boolean;
  /** Answers to the offer's own fields, by field key. */
  picked?: Readonly<Record<string, readonly string[]>>;
}
export function defineGoalTemplate(template: GoalTemplate): GoalTemplate;
```

`Module` in `web/src/shared/board/module.ts` gains two optional lists, and `Registry` in `registry.ts` gains the two flattened lists and a duplicate-id check for each, exactly as widgets and sheets have:

```ts
export interface Module {
  // ...as on main...
  /** The screen half of the things it offers as goals. */
  goalOffers?: readonly GoalOfferUi[];
  /** Ready-made goals it brings. */
  goalTemplates?: readonly GoalTemplate[];
}
```

A manifest then reads as the others do (a sketch of a future module):

```ts
export const workoutModule = defineModule({
  id: 'workout',
  name: 'Workout',
  widgets: [weekWidget, longRunWidget],
  goalOffers: [defineGoalOffer({ type: 'workout.miles', icon: IconRun })],
  goalTemplates: [
    defineGoalTemplate({
      id: 'workout.marathon',
      name: 'Marathon',
      blurb: 'Weekly miles up to race day.',
      type: 'workout.miles',
      form: { title: 'Marathon', frame: 'repeating', period: 'week', targetMilli: 20_000, dueInDays: 120 },
      board: [
        { widget: 'goals.goal', size: '2x2' },
        { widget: 'goals.pace', size: '2x1' },
        { widget: 'goals.history', size: '2x2' },
        { widget: 'workout.week', size: '2x1' },
        { widget: 'workout.long-run', size: '1x1' },
      ],
    }),
  ],
});
```

The `goals.*` widget ids are the catalog's in [05-widgets-and-boards.md](05-widgets-and-boards.md). A goal's own board and its subject are described there too.

How Goals uses the two lists:

| Step | What happens | Who knows what |
|---|---|---|
| The picker | The new-goal form lists the server's types (built-in, then live offers) and, above them, the templates from `useRegistry()` whose `type` the server listed. | A template whose type the server does not offer right now is not shown. The server's list is the truth. |
| The icon and panel | `registry.goalOffers` is looked up by the goal's type key. With no entry, the shape's own icon and no panel. | Goals holds no table of type keys. |
| The fields | Drawn by the shared `Form` from the type's `fields`; choices fetched per field. A field of kind "many" needs a multi-choice field in `Form`, which main's `FormField` does not have ([08-shared-platform.md](08-shared-platform.md)). | No module code runs in the form. |
| A template is picked | The same form opens with `form` as its starting answers. | A template cannot skip the form or the "Who sees it" question. |
| Saving | Goals creates the goal, then saves the goal's own board through the platform's board endpoint with the template's tiles. A tile whose widget is not in the registry is left out. | The board is the platform's from then on; a parent arranges it like any other. |

Rules:

- A template's `type` is one of its own module's offers or a built-in type. It never names another module's offer. A test in `web/src/app/modules.test.ts` holds this, beside the existing "names every widget and sheet after the module that owns it".
- A template's tiles may name any module's widgets, by id string. That is not an import.
- `RegistryProvider` already drops a switched-off module (it builds the registry from the server's `GET /modules`), so its templates and offer icons vanish with it and nothing in Goals checks a switch.
- `docs/catalogue.json` lists each module's goal offers and templates (`web/src/shared/board/catalogue.ts`); `make catalogue` after changing one.
- The lint rule is unchanged: `moduleZones` in `web/eslint.config.js` refuses any import from one folder under `src/modules` into another. Goals reads templates through `useRegistry()`; a module names `goals.*` widgets as strings.

## 7. Lifecycle

A source's condition is worked out when a goal is read, from four inputs. Only two of them are stored by Goals.

| Input | Read from | Stored by Goals |
|---|---|---|
| Is the offer's module switched on | On a request (catalog, create, pick again): `home.LiveGoalOffers`. In the job `goals.sources`: `kit.ModuleOn(ctx, deps, row.module)` (B7), with the id read from the `goal_sources` row | No |
| Is the offer still in code | The registry | No |
| Is the outside system answering | `kit.IntegrationState` for `offer.Integration` (`internal/kit/connect.go`) | No |
| Is what was picked still there | The last read's `GoalSourceState` | Yes: `goal_sources.state`, `state_detail` |
| The day reads stopped | No column of its own: the day of the last read, in the household's zone, or the goal's start when the source was never read (`pausedOn` in `internal/goals/service.go`) | Yes: `goal_sources.last_read_at` |

| Situation | What a parent sees | What Goals does |
|---|---|---|
| The module is off when a goal is being made | Its offers are not in the picker and its templates are not listed. | The catalog of types is built from `home.LiveGoalOffers`. Creating a goal with an offer that is not live is refused. |
| The module is switched off later | Its goals stay on their boards. The tile reads "Paused · Money is switched off" in place of a status. History and the record stay. | The job stops reading; `last_read_at` keeps the last read. A paused goal is scored as of the day of that read, or as of its start when it was never read (the service hands the kernel that day, as it does for a closed goal). It shows no log button and refuses an entry by hand ("This goal is paused."), sends no to-do and is left out of a container's counts. The module's name comes from the platform's module list, not from Goals. |
| The module comes back on | The tile returns to normal after the next read. | The sink hears `module.updated`; the job reads from `reads_from` again, which fills the gap for every day the module can still answer. Days from the day after the last read to the day before this read are written as one `goal_skips` row of kind `paused`, so they neither count as misses nor break a streak; a window the row covers whole reads "Skipped" in the record, as a parent's skip does, and a window it covers in part is cut down. The read sets `last_read_at`, which ends the pause. |
| A parent pauses the goal | Every track reads "Paused since Dec 27" (the day of `pausedOn`), with no status and a quiet tone. A module switched off or numbers that lag keep the bare "Paused"; when both hold, the parent's pause wins. The opened goal says who paused it and since when. | `PATCH` with `state: "paused"` sets `goals.paused_on` and `paused_by_id`, sent as `pausedOn` and `pausedById`. The goal is judged as of that day, counted paused, takes no entries, sends no to-do and its source is not read. `state: "active"` resumes it, and closing it ends the pause too: the days from the pause to yesterday are one `goal_skips` row of kind `paused` (`endPause` in `internal/goals/pause.go`). Who may pause is who may manage the goal. A module's pause is `source.state: "paused"`; both can be on at once. |
| The outside system is not connected or is failing | The tile keeps its figures and adds a quiet line, "Last read 3 days ago". The opened goal says the system is not answering. | Nothing is stored. The goal is not paused: a sync that fails for an afternoon must not stop a streak. The platform's `admin.integration` notice is the alert. |
| The module is on but its reads fail for two hours (unread) | Every track of the goal has no status: health `none`, the chip "Not read since Mar 10" (the day of `lastReadAt`) or "Not read yet" when it was never read, tone `quiet`. A roll-up counts the goal in `byGoal.none` and its tracks in no pace count, since it cannot be judged meanwhile. The days since the last good read are not counted as misses, so no streak breaks while nothing could be read. | The source's wire `state` is `unread` once no read has worked for `unreadAfter` (two hours: the job reads every source at least hourly). The goal is scored with the days from the day after the last good read to yesterday as a paused gap, from `gapDays` in `internal/goals/sources.go`, the same days `pausedGap` stores as one `goal_skips` row on the next good read. Today counts as any day still going. A paused or stopped goal is never unread. |
| The module answers, but the outside system behind it has not (its numbers lag) | Up to three whole days the goal counts as usual and a parent reads "Last read N days ago". After that the chip says Paused and a parent reads "No new numbers from <name> since <day>, so this goal is paused. It picks up when they come back." | The module sets `home.GoalAnswer.AsOf` (and `AsOfFrom`, the outside system's name) from the same moment its own stale tile is as of; zero is current. Goals keeps it on `goal_sources.current_at` (and `current_from`) and sends the day as the source's `asOf`. Past `staleAfterDays` (three, q1005) whole days the goal is paused (`isStale`), scored as of that day and counted paused. The first read whose numbers are current writes the days from the day after to yesterday as a paused gap (`staleGap`). |
| Part of what was picked has gone (one of five categories deleted) | The opened goal shows the offer's sentence. The tile is unchanged. | `state = partial`. Entries already copied stay. New readings cover what is left. |
| All of what was picked has gone (the account was closed) | The tile reads "No longer there · pick again or put it away". | `state = missing`. Reads continue hourly in case it returns. Entries stay. A parent picks again, which ends this source row and starts a new one reading from today, or puts the goal away. |
| The offer is gone from code (a retired offer, or a module taken out of the list) | The chip says Retired and a parent reads that the number is no longer offered, so nothing is read: log by hand, or put it away. A module that is only switched off stays paused, as above. | The source's wire `state` is `retired` when its offer is in no module's code (`scoredGoal.retired` in `internal/goals/service.go`); it is scored and counted as a paused goal. `can.canSwitchToHand` is true for a parent while the goal is retired, open, not put away and `types.CanBecome` accepts the generic built-in of its shape. `PATCH` with `toHand` alone (any other field is refused, 422; a goal that is not retired is refused, 409) ends the source on today, or on its first day when that is later, and sets the goal's type to that built-in in one transaction, keeping every entry. No dated revision. It tells what any goal change tells, and Admin's log records who, which goal and the offer it followed. |
| A closed goal is opened again | Its tile returns to normal. | A closed goal is not read, and the days it was closed are not a gap ([02-model.md](02-model.md), "A closed goal"). The change that opens it writes any real gap from before the close (the day after the last read to the day before `closed_on`) and moves `last_read_at` to that moment, so `last_read_at` is "last read, or opened again". It then reads the source at once, as a new pick is read; if that read fails the job tries again. |
| A person is made inactive in Admin | They are off their goals from that day, as when a parent takes them off in Edit people. Made active again, they are on no goal until a parent adds them back, and then their old number and its entries come back. | The sink hears `person.updated` and marks the people, with no I/O. The next run of `goals.sources`, and every hourly full pass, sets `goal_people.left_on` to today for each open goal they are on and, on a goal tracked for each owner, `goal_tracks.ended_on` to today for their number. Entries stay. A closed or put-away goal keeps them as it was. Being made active again changes nothing in Goals. |
| Every owner of a goal has left | A goal of some of the family whose every owner has left it, or is no longer active, stops counting. Every track still sent reads "Ended Mar 10" (the day the last owner left), with no status and a quiet tone, never a pace word. It is judged as of that day, so the days after are neither scored nor drawn as misses. Nobody logs it by hand and it makes no to-do. A parent may still put it away. On the roll-up it is open and in `byGoal.none`, and none of its numbers are counted. A person who left stays on the goal's people with the day they left and their name, for anyone who may see the goal. Who the goal is for does not change. | `ownerless` on the scored goal (`service.go`), read from `goal_people` and the family; `endedOn` is its day and joins `ScoreUntil`, as a close, a pause and a gone pick do; `canLogByHand` is false, `countByGoal` puts it in none, and `rollupOf` leaves out its numbers. `GoalPerson` carries `name` and `leftOn`. |
| A new module is added later | Its offers and templates appear. | Nothing in Goals changes: no migration, no wire change, no code. |
| Goals itself is switched off and on | | Its job rests while it is off (`whileOn` in `internal/modules/modules.go`). `Start` marks every source dirty, so the first tick reads everything. |

When more than one of these holds, an open goal's tracks read the first in this order: every owner has left ("Ended"), paused (switched off, or numbers three days late), gone, unread, then their own health.

## 8. Visibility

Every goal is a `home.Thing` in Goals' own tree, under its container ([06-people-and-visibility.md](06-people-and-visibility.md)). The seam adds five rules and no new mechanism.

1. **A goal made from an offer is seen by the goal's own rule and nothing else.** Goals asks `kit.Sees` with the goal's chain, as for any goal. The module's thing for what was picked (`money.account.<ref>`) is not consulted. There is no rule by type. The one rule an offer can set is `Goal: OutputGoalLocked` (rule 2).
2. **The offer may lock.** With `Goal: OutputGoalLocked` a goal made from it is seen by parents only and nobody can widen it; `GET /goal-types` says "parents" of it, and only to a parent. Every offer whose unit is money sets it, and is `ParentsOnly` as well, because real amounts go to nobody but a parent ([the Money README](../../money/README.md), FIN-2, FIN-3; [10-decisions.md](10-decisions.md), R12.6).
3. **The module guards its own things when choices are listed.** `GoalField.Choices` runs in the request of whoever is filling in the form, and the module asks `kit.Sees` on its own things before answering. Nobody can make a goal from an account they may not see. `GoalChoice.Thing` carries that thing's id so one id names one thing everywhere.
4. **A read is unmasked.** It is asked by a job. Its values become the goal's entries and go to whoever may see the goal. This is the one place a module's numbers leave the module, and it happens only because a person who could see the thing chose to make a goal of it.
5. **A module's own tiles keep the module's rules.** A template's board may hold `money.budget` beside `goals.goal`. The money tile still answers through Money's own endpoint and `kit.Sees`, which sends each reader only the categories a parent has shown them (none, until a parent opens the budget); putting it on a goal's board shows it to nobody new.

A source's state sentence carries counts and never a name. The line "Follows: <name>" in a goal's settings is resolved by asking the field's `Choices` again for the current reader, so a reader who may not see the thing gets no name. Nothing a module answers reaches a log as a value: a `quantity.Quantity` does not print, and a run records counts.

## 9. What Goals core must not know

A reviewer refuses a change to `internal/goals`, `internal/goals/score`, `internal/goals/types`, `internal/year`, `internal/wire/goals.go` or `web/src/modules/goals` that fails any line.

| # | Refuse when | Why |
|---|---|---|
| 1 | A Go file imports another module's package (`internal/money`, `internal/chores`, ...) or a web file imports `@/modules/<other>` | The seam is `internal/home` and the registry. |
| 2 | A module's id, an offer's key or an outside system's name appears as a literal: `"money"`, `"money.balance"`, `"budget"`, `"ynab"`, `"strava"` | Keys arrive as data. Tests of Goals use the fake offer in `internal/example`. |
| 3 | Code branches on a type key or on `Module` (`if t.Key == ...`, `switch module`) | Behavior differs only by an offer's declared fields: `Hand`, `CatchUp`, `Goal`, `Counting`, `Unit`. |
| 4 | Code branches on `Unit.Kind == "money"` to decide who sees a goal, whether it can be logged, or how it is scored | There is no type-based rule. Formatting a value by unit kind is allowed. |
| 5 | A query names a table that is not `goal_*`, or reads a platform table by a join | A module's SQL is in its own package; platform data is read through the store. |
| 6 | Goals reads into a reading's `Ref` or a picked value: splits it, matches a prefix, builds one | Both are the module's and opaque. |
| 7 | Goals calls an outside system, declares a `home.Integration` for another module's data, or reads `offer.Integration` for anything but the platform's state | An outside system belongs to the module that declares it. |
| 8 | A wire type or enum gains a value for one module (`isBudgetLinked`, a source kind enum listing modules) | Offer keys and field keys are plain strings on the wire. |
| 9 | The web module holds a table keyed by type key, or a component for one module's goals | Icons and panels come from `registry.goalOffers`. |
| 10 | A template or a default board for another module's goals is declared in the goals module | Templates live in the offering module's manifest. |
| 11 | A word a module owns is written in Goals' copy: "category", "account", "budget", "run", "Open in YNAB" | Labels, field names, state sentences and the `Open` label are the offer's. |
| 12 | Scoring reads `origin`, `source_id` or the type registry | The kernel is handed a definition and entries. |
| 13 | The request path decides whether a module is on by naming it | `home.LiveGoalOffers` answers for every module at once; the job asks `kit.ModuleOn` with the id read from a `goal_sources` row. |
| 14 | A module is given a way to write `goal_entries`, or a function on the goals service is called by another module | Goals pulls. |

Two tests hold the first lines mechanically (both new): the import test in each Goals package refuses an import of another module, and `TestGoalsNamesNoModule` reads the non-test source of the Goals packages and fails on any other module's id as a string literal, taking the ids from `modules.New`.

The mirror for a plug-in: a module's offer code and its tests may not import `internal/goals` or any package under it, may not name a `goal_*` table, and may not publish on the `goals` topic.

## 10. Writing a plug-in

For a module author. The full recipe for a module is `docs/building-a-module.md`; these are the extra steps.

1. **Decide the offers.** One offer per kind of number, not per thing: "an account's balance" is one offer with a field that picks the account. Choose the shape, the unit, whose numbers it has, and whether hand entries make sense beside it.
2. **Write the queries.** In the module's own `queries.go`: one for the choices of each field, one for the readings in a range. Named columns, the store's helpers, the caller's `ctx` (`docs/sql.md`).
3. **Declare the offers.** Add `GoalOffers() []home.GoalOffer` to the service. Nothing else lists them: `connect` finds the method.
4. **Hold the read contract** (3.2). Choose references that survive a correction. For a total, answer the finest grain and never a sum over a window.
5. **Guard the choices.** In each `Choices`, ask `kit.Sees` and leave out what the reader may not see. Set `GoalChoice.Thing` where the choice is one of the module's `home.Thing`s.
6. **Tell when numbers change.** A module with a `Sync` does nothing: the platform publishes `integration.synced` on its topic. A module whose numbers change by its own writes makes sure each such operation's `kit.Tells` names the module's id as a topic.
7. **Add the screen half, if wanted.** In `module.ts`: `goalOffers` for an icon or a panel, `goalTemplates` for ready-made goals. Name `goals.*` widgets by id. Run `make catalogue`.
8. **Test it** (below), then `make check`.

Nothing in Goals is touched in any step. If a step seems to need a change in Goals, the seam is missing something: change this document and the seam first, for every module.

### 10.1 The tests that prove a plug-in

| Test | Where | Proves |
|---|---|---|
| `offertest.Contract(t, offer, ask)` (new helper, `internal/home/offertest`) | Called from each plug-in's own test, over rows the test wrote with `storetest.Open(t)` | `ValidGoalOffer` passes. Two reads of the same range are equal. A read of a part of a range is the matching part of the whole. Every reading's day is inside the range and its person was asked for. References are unique in an answer and no longer than 120 characters. A level has at most one reading per day and person. `Since` is not after today. |
| `TestEveryOfferIsWellFormed` | `internal/modules/modules_test.go` | Every output in the real list passes `ValidOutputs` and every offer `ValidGoalOffers`: each is well formed, keys are unique, each key starts with its module's id, and each integration named is its own module's. |
| `TestEveryOutputKeepsItsRule` | `internal/modules/outputs_contract_test.go` | Over every registered output and the example's: each pick's `Reveals` is a chain its module lists, a choice's is the chain its choice was filtered by, and read as the wall, a kid, another kid and a parent, each gets only what the rule on that chain allows (`kit.MayRead`), and a kid is offered a choice exactly when the kid may read it. |
| The plug-in's own table test | The module's package | Its numbers: signs, splits, refunds, a corrected row keeps its reference, a deleted row leaves the answer. |
| The choices test | The module's package, with `moduletest.New(t)` | A kid signed in is offered only the things a parent showed them; a parent is offered all. |
| The manifest tests | `web/src/app/modules.test.ts` (new cases) | Every `goalOffers` entry and every template id starts with its module's id; a template's `type` is its own module's or a built-in; every template tile names a widget some module brings, at a size that widget allows. |

### 10.2 The fake offer in `internal/example`, driven end to end

`internal/example` is the module with one of everything (`docs/building-a-module.md`). It gains one offer, **new**: `example.waterings`, "Times a plant was watered": a total, at least, counting days, for the household, hand entries allowed beside it, one field `plant` that picks a plant. The service keeps a list of watering days beside the last-watered time it keeps today, and `water-plant` already tells the module's own topic (`kit.Tells(eventWatered, topic)`, where `topic` is the module's id).

`TestAnOfferBecomesAGoal` (new, in `internal/modules/seam_test.go`, package `modules_test`, the one place that may list both Goals and the example) starts `moduletest.New` with two modules through `apitest.WithModules`, Goals and the example, and walks the whole seam with a stopped clock. It lives in `internal/modules` because that is the one package that may import every module; `internal/example` imports nothing of Goals, in test files as well as source. The steps:

| Step | Asserts |
|---|---|
| Read the catalog of types | `example.waterings` is listed with its field; the field's choices are the plants. |
| Make a goal from it, 3 a week | The goal exists with a live source; the answer already holds entries for waterings before today. |
| Water the plant through the example's endpoint, run the jobs | One new entry with origin `source`; `env.Published(t)` shows Goals' event; the tile's facts read 1 of 3. |
| Run the jobs again | No new entry, no event: a read is idempotent. |
| Advance a day, log a hand tick for today, then water the plant | The hand entry is voided with `superseded_by_id` set; the count is 2, not 3. |
| Take that watering back out of the example's list (a test hook) | The fed entry is voided; a hand entry it had superseded is back. |
| Score the same definition and entries as a built-in habit | The facts are equal: the kernel sees no difference. |
| Switch the example off | The catalog no longer lists the offer; the goal reads paused with its history; a hand entry is refused. |
| Advance two days, switch it back on, run the jobs | The gap is read; the read ends the pause; no streak was broken by the pause. |
| Remove the plant | The goal's source reads `missing` with the offer's sentence; its entries are still there. |
| Read as a kid who may not see the goal | The goal is not found; nothing about its source is in any list. |

This test is the acceptance test of the seam. The Money plug-in ([09-plugins.md](09-plugins.md)) is built only after it passes, and adds no case to it.

## 11. What belongs to the shared platform

Built before Goals relies on them; detailed in [08-shared-platform.md](08-shared-platform.md). All new.

| Part | Where |
|---|---|
| `GoalOfferer`, `GoalOffer` and its types, `LiveGoalOffers`, `ValidGoalOffer`, `ValidGoalOffers` | `internal/home/goaloffers.go` |
| `Outputter`, `Output`, `Number`, `LiveOutputs`, `ValidOutput`, `ValidOutputs` | `internal/home/outputs.go` |
| `MayRead`, `ThingsOf`, `Listed` | `internal/kit/outputs.go` |
| `Sources.GoalOffers` and the assertion in `connect` | `internal/home/home.go`, `internal/modules/modules.go` |
| `offertest.Contract` | `internal/home/offertest` |
| `internal/quantity` | A leaf package |
| `goalOffers` and `goalTemplates` on `Module`; `defineGoalOffer`, `defineGoalTemplate`; the registry's two lists; the catalog's two lists | `web/src/shared/board` |
| A multi-choice field for `Form` | `web/src/shared/ds/base/Form.tsx` |
| The fake offer | `internal/example` |

## 12. Open points

Each has a recommended answer. They are also listed in [10-decisions.md](10-decisions.md).

| # | Question | Recommendation |
|---|---|---|
| 1 | May an offer have the `steps` or `date` shape (a training plan whose steps a run ticks; a countdown that follows a calendar event)? | Not in the first seam. A reading is a day and a value, which a list of steps and a single date are not. Add a second answer type when the Workout plug-in is designed, without changing `Read` for totals and levels. |
| 2 | May a built-in, hand-logged goal later be attached to an offer (a hand-logged Count that starts following Chores)? | Yes, as an edit, only when `types.CanBecome` holds (same shape, unit kind and counting; the offer allows the goal's frame and period) and the offer's `Hand` is `GoalHandBeside` ([02-model.md](02-model.md) section 9). A `goal_sources` row is made and the first read may supersede matching hand entries (section 4.2). To an offer with `GoalHandNone` it is a replacement, "Change what kind of goal this is", which copies no entry. |
| 3 | Should a template be able to make several goals at once (a Marathon container with weekly miles, a long-run goal and a race-day countdown)? | Later. One template makes one goal and its board. A container template is an addition to `GoalTemplate` (a list of goals and the container's board) that changes nothing here. |
| 4 | A fed entry is corrected in place with no history of its earlier value. Is that acceptable? | Yes. The source is the record, a running day's reading changes at every sync, and the run is logged as counts. Hand entries keep their full edit history. |
| 5 | Should a paused goal count in its container's roll-up? | No. It is left out of the status counts and shown in the container's rows with its paused line. |
| 6 | When a module returns after a pause, days it can no longer answer for are skipped automatically. Should a parent confirm instead? | Automatic. The family did nothing wrong by switching a module off. The row is listed with the goal's skips in the opened goal (`GoalDetail.skips`, kind `paused`) and a parent can undo it like any other. |
| 7 | Should the supersede match be the offer's (`Match`) or one household setting? | The offer's, with Goals' default of one step or ten percent. What counts as "the same run" depends on the unit. |
| 8 | Should a reading carry a short title (an activity's name) for the entry list? | Not yet. A title is the easiest way for a private name to cross the seam. `Detail` carries measured extras only. Revisit with Workout. |
| 9 | Should the catalog of types be checked against the web manifests by a Go test, as `TestTheListMatchesTheFrontend` does for module ids? | Yes, lightly: a test reads `docs/catalogue.json` and fails when a template or a `goalOffers` entry names a type no module offers and no built-in has. The screen half stays optional for an offer. |
| 10 | Is one live source per goal enough, or does a per-person goal need a source per track? | One per goal. What was picked is the goal's; whose number a reading is comes back on the reading. A goal that needs different picks per person is two goals in a container. |
| 11 | `Sources.GoalOffers` holds functions, like `Sources.Integrations`. Should offers be an interface with methods instead? | Keep the struct. It matches `home.Integration`, lets one service declare several offers without several types, and lets optional parts be nil. |
