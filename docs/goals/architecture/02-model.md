# 02. The model

What a goal is made of, what may change about it, and every table that holds it. Nothing here is built: every table, column, function and file named in this document is **new** unless it is marked "on main".

Read [01-overview.md](01-overview.md) first for the objectives and the vocabulary. How a track is scored is [03-scoring.md](03-scoring.md). How a module offers a thing that becomes a goal is [04-plugin-seam.md](04-plugin-seam.md). Who sees a goal is [06-people-and-visibility.md](06-people-and-visibility.md). Endpoints and wire types are [07-backend-and-api.md](07-backend-and-api.md).

Examples use a made-up family: Alex and Jo are the parents and have PINs; Fi and Wren are the kids.

## 1. The model on one page

```
Container            a name, a note, optional dates; holds containers and goals; up to four deep
  └─ Goal            one shape, one type, one measure, one time frame, one rhythm
       ├─ People     who it is for (owners) and who supports it
       ├─ Track      one scored number: one per owner, or one shared, or the household's
       │    └─ Entry one dated fact on a track: logged by hand, or copied from a module
       ├─ Step       one row of a list (steps shape only)
       ├─ Revision   one dated edit to the definition
       ├─ Skip     one window of this goal that is not time
  Time away      a run of days a person, or the household, is away: every goal at once
       └─ Source     the module offer this goal reads its numbers from, when it has one
```

Six rules hold the model together.

1. **Shapes compute, types describe, sources supply entries, tiles draw.** A type picks exactly one shape and can never change how progress is computed.
2. **A track is scored from Goals' own rows and nothing else:** its entries, its goal's steps, dated revisions and skips. A number from another module is copied into `goal_entries` before it is ever scored.
3. **Scoring reads typed columns only.** No score depends on the type registry being able to find a goal's type.
4. **One measure per goal, and one number per person in it.** A second measure is another goal. Extras such as reps or minutes are detail on an entry. Several numbers under one heading are a container with one goal for each. (Settled by the owner in round 12; see section 16.)
5. **Nothing has a year.** A goal has a start day, an end day when it has one, and the day it was closed. A family that wants a year makes a container called "2027"; the schema does not know it is one.
6. **Nothing computed is stored.** Status, streak, the record of windows, the ask and every roll-up are worked out on each read. A late or corrected entry simply changes the answer.

## 2. The axes of a goal

| Axis | Question | Stored in | Changes after creation |
|---|---|---|---|
| Container | Where does it sit? | `goals.container_id` | Yes, as a dated revision |
| Shape | How is the number scored? | `goals.shape` | Never. A new shape is a replacement (section 9). |
| Type | What does it know about its domain? | `goals.type_key`; the registry in code | Only to a type that leaves every logged entry meaning the same thing (section 9) |
| Counting | Do amounts add up, or do distinct days count? | `goals.counting` | Never |
| Unit | What is one value? | `goals.unit_kind`, `unit_label`, `decimals`, `step_milli` | The label, yes. `decimals` never goes down. The kind, never. |
| Time frame | Over what window? | `goals.frame`, `start_on`, `due_on`, `period`, `weekdays` | Yes, each as a dated revision |
| Rhythm | In what stretch does a share come due? | `goals.rhythm` | Yes, as a dated revision |
| Who it is for | Named people or the household? | `goals.audience`, `goal_people` | Yes. A person taken off keeps their track and entries. |
| Tracking | One shared number or one each? | `goals.tracking`, `goal_tracks` | Yes for `total` and `steps`; never for `level` |
| Where its numbers come from | By hand, or from a module's offer? | `goal_entries.origin`, `goal_sources` | Yes |
| Catch-up | May a missed window be made up in the next? | `goals.is_catch_up` | Yes, as a dated revision |
| Who sees it | | Not a column. The platform's rule on the goal's thing ([06-people-and-visibility.md](06-people-and-visibility.md)). | Yes, in Admin under Visibility |
| Display and placement | Where, how big, drawn how? | The platform's `board_items` (on main); see [05-widgets-and-boards.md](05-widgets-and-boards.md) | Freely; never touches the goal |
| Life | Live, closed or archived? | `goals.closed_on`, `outcome`, `archived_at` | Yes |

No axis is "financial". Money is a unit kind and decides formatting only. It decides nothing about who sees a goal, who may log it or how it is scored.

## 3. The four shapes

| Shape | What it is | Parameters | Progress | Tracks |
|---|---|---|---|---|
| `total` | Entries add up over a window | `direction` (`at_least`, `at_most`), `counting` (`sum`, `days`), unit, frame, `period` and optional `weekdays` when repeating, `rhythm`; per track `target_milli` (may be empty) | The sum of entry values in the window, or the number of distinct days with an entry, over the target | One or more |
| `level` | A reading of one thing that should move from a start to a target | `aggregate` (`latest`, `best`), unit, frame, `rhythm`; per track `start_milli`, `target_milli`, optional `floor_milli`. Direction comes from start against target. | `(current − start) / (target − start)`, clamped 0 to 1 | One or more |
| `steps` | A list of things to tick | `steps_ordered`, `rhythm`; rows in `goal_steps` | Done steps over live steps | One or more |
| `date` | A day to count down to | `due_on` | None | None |

- A habit is a repeating `total` that counts days. A cap is an at-most `total`. There is no habit shape and no limit shape.
- Only a `total` can repeat.
- A `date` goal has no track, no status, no streak and no entries. It sends its day to the calendar. Its one day is `due_on`; it has no last day and no "sometime in this month or quarter" of its own (section 14).
- A step (`goal_steps`) has a title and an order, and three optional columns the kernel reads ([03-scoring.md](03-scoring.md), `score.Step`): `week_of`, the Monday of the week it belongs to; `due_on`, its own due day; and `is_gate`, a step only a parent ticks, left out of the count. It has no amount and names no person.
- A container is not a shape and not a goal (section 12).

## 4. Types

A type is a key in `goals.type_key`. The key is a format-checked string, not an enum and not a table, so **a new type needs no migration**. The registry that resolves a key is `types.Registry` ([03-scoring.md](03-scoring.md), [04-plugin-seam.md](04-plugin-seam.md) section 5). It holds two kinds of type.

**Built-in types** are part of Goals, are logged by hand and need no other module. There are five, so Goals is useful with every other module off. A built-in key has no dot.

| Key | Shape; what it pins | Counting | Frames | Unit | One entry records |
|---|---|---|---|---|---|
| `count` | total; at least | sum | by a date, a year, repeating, open | The parent types the word ("books", "miles"); decimals 0 to 2; step typed, 1 by default | An amount on a day |
| `habit` | total; at least | days | repeating; optional fixed weekdays when the period is a week | "times"; step 1 | A tick for a day |
| `measure` | level; the form asks latest or best | n/a | by a date, a year, open | The parent types the unit; decimals 0 to 2 | A reading on a day |
| `checklist` | steps; unordered or ordered, asked | n/a | by a date, a year, open | none | A step done on a day |
| `countdown` | date | n/a | by a date | none | Nothing |

Each shape has one generic type: `count`, `measure`, `checklist`, `countdown`. A goal whose key is no longer in code is drawn and worded as its shape's generic type and still scores, because rule 3 holds: everything scoring needs is on the goal's own row.

**Offered types** come from a module's offers. The key is the offer's key, `<module id>.<name>`, with exactly one dot: `money.balance`, `example.waterings`. An offered type exists only while its module is switched on. Its numbers are copied into entries by Goals. Whether hand entries may sit beside them is the offer's `Hand` ([04-plugin-seam.md](04-plugin-seam.md) section 3). Offers are `total` or `level` only.

What used to be built in and is not any more:

| Old type | Where it goes |
|---|---|
| Savings, debt, contribution, budget cap | Offers of the Money plug-in ([09-plugins.md](09-plugins.md)). They read the budget only; nothing is typed by hand. |
| Running, lifting, plan | Offers of a future Workout module ([09-plugins.md](09-plugins.md)). Until then "run 10 miles a week" is a `count` with the unit "miles" and one decimal. |
| Routine | An offer of the Chores plug-in. There is no hand-ticked stand-in. |

What a goal copies from its type when it is made, and then owns: `shape`, `direction` or `aggregate`, `counting`, the unit fields and `steps_ordered`. After that the type supplies only the label, the icon, the drawings, the words and the form.

## 5. Time: frame, period and rhythm

### 5.1 Frame

| `frame` | Window | `due_on` |
|---|---|---|
| `by_date` | `start_on` to `due_on` | Required |
| `year` | `start_on` to a 31 December. Scored exactly as `by_date`; kept apart for its wording and because the form offers it in one tap. | Required, a 31 December |
| `repeating` | The current period, again and again | Optional: "three times a week until school ends" |
| `open` | `start_on` onward | Never set |

- `start_on` is the day the goal is made unless a parent picks another. A goal is live from the day it is made; there is no waiting state and nothing approves it.
- A window may cross any number of New Years. Nothing happens to a goal at midnight on 31 December.
- A goal past its end date and still open stays live and reads as overdue until a person closes it or moves the date.
- An entry dated before `start_on` is refused.

### 5.2 Period and rhythm are two things

| | Period | Rhythm |
|---|---|---|
| What it is | What the target is over | What the goal is paced by: the stretch a share of the target comes due in |
| Values | `day`, `week`, `month`, `year` | `day`, `week`, `month`, `quarter`, `year`, `each` ("each one": a session, a step, an item), `whole` ("don't pace it") |
| Who has one | A repeating goal only | Every goal that has a track. A `date` goal has none. |
| Example | "12 a year" has a period of a year | "12 a year, by the month": 1 comes due at the end of each month |

A week is Monday to Sunday (`dates.Monday`, on main; the household has no setting for it). A month is a calendar month. A quarter is three calendar months from January, April, July or October. A year is a calendar year.

The rhythm is the goal's own. No type fixes one; a type or an offer may only narrow what the form offers. A rhythm is never longer than the goal's period or window. `whole` is for a goal with no period; a repeating goal that is not paced has its period as its rhythm.

The two together pick the status rule a goal follows, and nothing else does:

| The goal | Rule | Meaning |
|---|---|---|
| Repeating, and its rhythm is its period (10 miles a week; 3 times a week; 12 a year with "Don't pace it") | **Stands alone** | Each window is hit or missed when it ends. Nothing is carried. |
| Everything else with a target and an end (any goal by a date; 12 a year by the month; a habit on fixed weekdays, counted each one) | **Adds up** | What is done is compared with what had come due at the end of the last finished rhythm. What is short carries and can be made up. |

Both rules, their thresholds and worked examples are in [03-scoring.md](03-scoring.md).

### 5.3 Where the rhythm comes from, and "Keep pace by"

| How the goal is stated | Period | Rhythm |
|---|---|---|
| "N a day", "N a week", "N a month" | That period | The period. Nothing more is asked. |
| "N a year" | `year` | The form asks "Keep pace by…" |
| "N by a date", a window of 31 days or less | none | Suggested from the length and taken without asking: two weeks or less, by the day; otherwise by the week |
| "N by a date", a window longer than 31 days | none | The form asks "Keep pace by…" |
| A list of steps | none | `each` is suggested |
| Fixed weekdays picked on a habit | `week` | `each` is suggested |

**"Keep pace by…"** is one question in the form, asked whenever the target is over anything longer than a month. It offers the week, the month, the quarter and "Don't pace it". It leaves out any choice longer than the window (the quarter needs more than six months) and adds the year for a window of more than three years. One choice is already made: the month when a month's share is at least one whole step ("12 a year" is 1 a month); otherwise the quarter when a quarter's share is; otherwise each one. The week is offered and never chosen for the family. Under the choice the form says in a sentence what it means, and the sentence changes with the choice.

Pacing does not make smaller goals. The goal stays one goal with one number, and the rhythm only decides when a share of it comes due. A family that wants real smaller goals makes a container with a goal for each.

A parent can change the rhythm later in the goal's settings. It is a dated revision, so the days before it are judged in the old rhythm.

## 6. Who a goal is for, and tracks

A **track** is one scored number. Targets, start values and floors live only on tracks; there is no goal-level target.

| Case | `audience` | `tracking` | Owners in `goal_people` | Live tracks |
|---|---|---|---|---|
| One person | `people` | `each` | 1 | 1, keyed to that person |
| Several people, one each | `people` | `each` | 2 or more | Exactly 1 per owner, each with its own target |
| Several people, one shared number | `people` | `shared` | 2 or more | 1, with no person |
| The whole household | `household` | `shared` | 0 (support rows are allowed) | 1, with no person |
| A `date` goal | either | `shared` | any | 0 |

- **One track per person per goal.** A unique key makes a second impossible, and a goal has at most one track with no person.
- **Owners are equal.** There is no first owner and no helper among owners. `goal_people` has no order column and no "primary" flag. Every owner of a shared goal may log it, an ask for it is one to-do that shows every owner, and any of them completes it.
- **Support** is a separate role: a person who backs a goal without owning it ("Jo keeps Fi company on runs"). A supporter has no track and is not asked.
- **A household goal is nobody's in particular.** It is not an individual ask. Whoever is here may log it, and the entry credits the household: `goal_entries.person_id` is empty on every entry of a household goal. `recorded_by_id` still says who entered it, for the audit trail only. No star, streak or credit ever reads `recorded_by_id`.
- A person may put a household goal's tile on their own page; that is a board placement and changes nothing here.
- A one-person goal already has a per-person track, so adding a second person later adds a track and changes nothing else.
- Taking a person off a goal sets `goal_people.left_on` and that person's `goal_tracks.ended_on`. Nothing is deleted. Putting the person back clears both and reopens the same track.
- Changing the owner is an edit. The goal moves from one person's page to the other's by itself, because a person's page lists what they own.
- "Everyone, each their own number" is one owner row per person; the form's "Everyone" button ticks all active people.

## 7. Units and quantities

- **Every value is a whole number of thousandths** in a `BIGINT` column whose name ends `_milli`. 3.2 miles is 3200; one tick or one step is 1000. `NUMERIC` and floats are refused by the schema test on main (`TestEveryTableFollowsTheScheme`).
- The Go type is `quantity.Quantity` in `internal/quantity`, a leaf package that imports nothing of ours ([08-shared-platform.md](08-shared-platform.md), part S1). The web twin is `lib/quantity.ts`. A `Quantity` has no `String` method and logs as `[amount]`.
- There is one scale for everything. A reading copied from a module that already counts in thousandths is copied unchanged.
- A goal's unit is four columns:

| Column | Meaning |
|---|---|
| `unit_kind` | `none`, `count`, `distance`, `weight`, `duration`, `money`, `percent`. Formatting only. `none` exactly for `steps` and `date` goals. |
| `unit_label` | The word shown after a value: "mi", "books". Up to 16 characters. |
| `decimals` | 0 to 2: how many places a screen shows and a hand entry may carry. It never goes down, so no stored value loses a digit on screen. |
| `step_milli` | The default increment of the log buttons, and what a cut-down target is rounded down to and an ask rounded up to. It is not a rule: any value with no more places than `decimals` is accepted. |

## 8. Entries

An entry is one dated fact on one track, and entries are the only thing a track is scored from.

| Column | For a `total` | For a `level` | For `steps` |
|---|---|---|---|
| `value_milli` | An amount added; 1000 for a tick | A reading | 1000 |
| `on_date` | The household's local day it is for. Never an instant. | | |
| `person_id` | Who did it. Empty on a household goal. | | |
| `recorded_by_id` | Who entered it: the second answer of `kit.DoneBy` ([08-shared-platform.md](08-shared-platform.md), part P2). Empty on a copied entry. | | |
| `step_id` | | | The step it ticks |

### 8.1 Where an entry comes from

| `origin` | Written by | Since |
|---|---|---|
| `hand` | A log control on a tile or in the opened goal | `00029` |
| `todo` | A goal's ask ticked on the to-do list | `00029` |
| `reset` | A tick entered at the weekly reset | `00029` |
| `source` | Goals' own job, copying a module's reading | `00032` |

The first three are **hand entries**. The last is a **fed entry**. The kernel is not told which is which: origin is not an input to scoring.

### 8.2 Ticks

For a goal that counts days, the service keeps at most one live tick for one track and one day. A request for a tick that is already there writes nothing and answers the entry that exists, so a doubled or retried request can neither add a second tick nor remove the first. Un-ticking is removing the entry (below). This is held by the write transaction, because an entry row cannot see its goal's `counting`.

### 8.3 Editing and removing a hand entry

| Rule | Statement |
|---|---|
| Who | The person the entry is for, whoever entered it, or a parent. On a household goal the entry is for nobody, so it is whoever entered it or a parent. |
| When | At any time while the goal is open. There is no same-day limit. A closed goal takes no entry, edit or removal until it is reopened. |
| What may change | The day, the value, the note and the detail. A step entry's value is always 1000. An entry dated before `start_on` is refused. |
| What may not | Who it is for, its track, its step and its origin. An entry logged for the wrong person is removed and logged again. |
| Removing | Sets `voided_at`. The row stays and is no longer scored. A removed entry is not brought back by hand; it is logged again. The only restore is the seam's (8.5). |
| The record | Every edit and removal writes one row in `goal_entry_edits` in the same transaction: what it said before, what it says after, who did it and when. The rows are never changed or deleted while the entry exists. |
| Fed entries | Never edited or removed by hand. They are corrected where the number is kept, and the next read brings the correction in. |

The record is rows in Goals with plain columns. It is not a platform part ([08-shared-platform.md](08-shared-platform.md), "Not platform parts"); a kit helper is extracted later if a second module needs one. The platform's log (Admin, Logs) still records that each write happened and who made it, with no value.

### 8.4 Fed entries, in brief

The full rules are in [04-plugin-seam.md](04-plugin-seam.md) section 4. What the model has to hold:

- A fed entry names the `goal_sources` row that copied it (`source_id`) and the module's own name for the fact (`source_ref`). A live entry is unique on `(source_id, track_id, source_ref)`, which is what makes a repeated read write nothing.
- A changed reading updates its entry **in place**: day, value and detail. No row is written to `goal_entry_edits`, because a running day's reading changes at every sync and the source is the record.
- A reading that has vanished from a complete answer voids its entry, but only for days the module still answers for.
- A reading for a person with no live track in the goal is skipped.

### 8.5 A fed entry may supersede a matching hand entry

This is a core rule of the seam, for an offer that allows hand entries beside its own.

1. When a fed entry is first inserted, Goals looks for live hand entries on the same track and day.
2. The closest in value, if it is within the offer's match (by default one step or ten percent; for a goal that counts days, any tick that day), is voided, and its `superseded_by_id` is set to the fed entry. It stays in the history as voided, with what it said. One `supersede` row is written to `goal_entry_edits` with nobody named.
3. One fed entry supersedes at most one hand entry, and a hand entry is superseded at most once. A unique index holds this.
4. Hand entries that day with none close enough are left alone. The opened goal flags the day "possible duplicate" for a parent to settle. The flag is worked out on read and never stored.
5. If the fed entry is later voided because its fact vanished, the hand entry it superseded is brought back in the same transaction, with a `restore` row.

## 9. Revisions: what is an edit and what is a replacement

The test is one sentence: **a change is an edit when the entries already logged still mean the same thing afterwards.** Anything else closes the goal and replaces it.

A **revision** is one dated edit to the definition, written once and never changed. The kernel scores each day against the definition in force on that day by undoing every revision that takes effect later. So changing 3 a week to 4 in June does not rewrite January, and a look back reads the same after a later edit.

| Change | How | Revision | Read by the kernel |
|---|---|---|---|
| Title, short title, why, supporters, unit label | Edit, at once | None | No |
| Target, start value, floor (per track) | Edit, from a date | `target_milli`, `start_milli`, `floor_milli` | Yes |
| Start date, end date | Edit, from a date. An entry dated before a later start is kept and no longer counted. Moving the end date is how a goal is given more time. | `start_on`, `due_on` | Yes |
| Rhythm | Edit, from a date, to any rhythm no longer than the window or period. This may move the goal from one status rule to the other from that date. | `rhythm` | Yes |
| Period, weekdays | Edit, from a date. A new period starts a new stretch. Offers "Start the streak again". | `period`, `weekdays` | Yes |
| Frame | Edit, from a date. To or from repeating starts a new stretch; a target change goes with it. Only a `total` can repeat. | `frame` | Yes |
| Catch-up on or off | Edit, from a date | `is_catch_up` | Yes |
| Container | Edit, from a date, to a container that is not put away | `container_id` | No. The look back reads it to say where a goal was on a day. |
| Who it is for | Edit. Owners added or taken off as in section 6. | None; `left_on` and `ended_on` carry the dates | No |
| Shared number to one each, or back (`total`, `steps`) | Edit that re-reads the goal's whole life (below) | `tracking`, as history | No |
| Type | Edit, at once, only when the rule below holds | `type_key`, as history | No |
| Who sees it | Not a field of the goal. Changed in Admin under Visibility. | None | No |
| Shape; direction; latest against best; counting; unit kind; tracking on a `level` goal | **Replacement** | | |

- **A reason is asked for** on every edit that writes a revision, and the revision records who made it.
- **A stretch.** A goal's life is one stretch unless its frame or period changed, which starts a new one on the day the change takes effect. A look back over that year shows such a goal as two lines.
- **Changing the type** is an edit only when the new type has the same shape, pins the same direction or aggregate, has the same counting and the same unit kind, and offers the goal's frame and period. The goal's own columns do not change, so every past entry is scored exactly as before. Two cases matter in practice:
  - *An offered type to its shape's generic built-in* ("Keep logging by hand", when a module is gone or a parent stops following it). The live `goal_sources` row is ended. The goal keeps its `counting`.
  - *A built-in to an offered type whose offer allows hand entries beside its own.* A `goal_sources` row is made and the first read may supersede matching hand entries (8.5).
  - A change to an offered type that refuses hand entries is always a replacement, because the hand entries already logged would sit beside a number kept elsewhere.
- **Shared to one each, and back.** A number cannot be shared for half its window, so this is not "from a date".
  - *One each to shared:* one shared track is made or reopened, every live entry moves to it and keeps who did it, and the per-person tracks are ended. Where two people's ticks fall on the same day or step, the earliest moves and the others stay behind on their ended tracks, kept and not counted. The target is the sum of the old ones for an amount and is typed for a goal that counts days.
  - *Shared to one each:* each owner gets a track and every entry moves to the track of the person it was recorded for. An entry with nobody named, or named for someone who is not an owner, is never guessed: the form shows how many there are and the parent either gives them all to one owner or leaves them behind on the ended shared track.
  - A household goal becomes named people first. The change is refused while the goal has a live source.
  - This is the one time an entry's track changes. It is recorded by the `tracking` revision, not entry by entry.
- **"Change what kind of goal this is"** is the one action for a replacement. The parent fills the form again, starting from the old goal. One transaction closes the old goal with the outcome `replaced` and makes the new one in the same container with the same people, `continues_goal_id` pointing back and `continues_kind` `replacement`. No entry is copied. The old goal stays readable.
- **What can never be edited:** which series a goal belongs to.

**Series.** A goal and the earlier goals it repeats or replaced form a series, a row of `goal_series` that every goal names in `series_id`. Its id is the **series id**; for a series that began before the table, it is the first goal's id, and a series made since has an id of its own, never read as a goal's. A tile and the goal's visibility thing are keyed by the series id, so both follow a repeat or a replacement with nothing rewritten. The row holds the series' container, and `goals (series_id, container_id)` is a foreign key to it, so the schema refuses a series in two containers and a move is one update of the row.

## 10. Skips

Decided by the owner in round 12 ("Allow for skipped weeks for each person if we missed. Maybe we have some kind of goal vacation mode."). It replaces what earlier rounds called excuses.

Days that are not time for a goal are kept in one table, `goal_skips`, in three kinds. No share is spread over a skipped day. A window every day of which is skipped is neither a hit nor a miss: it neither breaks nor extends a streak, it neither breaks nor adds to a run of misses, and the record draws it with its own mark, "Skipped", told apart from hit, missed and caught up ([03-scoring.md](03-scoring.md), section 13).

| Kind | What it is | Input, and its words | Who | The row |
|---|---|---|---|---|
| `skip` | **A skip.** One window of one goal (a week, a month, whatever the goal is judged by), for one person in it or for everyone in it | **"Skip this week"** on the goal's page; for another window the control names it ("Skip this month"). The screen sends one day; the server works out the window with `score.WindowOf` | A parent | `goal_id` set; `person_id` one owner of an `each` goal, or empty for everyone on the goal; `from_on` and `to_on` the window's first and last day |
| `away` | **Time away.** A run of days one person is away ("Away 12 to 19 July"), which pauses all of that person's goals at once; or the same for the whole household | **"Time away"** on a person's Goals page and in Admin | A parent | `goal_id` empty; `person_id` that person, or empty for the household; `from_on` and `to_on` as typed |
| `paused` | A gap a module that was switched off and came back cannot answer for ([04-plugin-seam.md](04-plugin-seam.md) section 7) | None; Goals' job writes it | Goals | `goal_id` set, `created_by_id` empty |

- **Who.** A parent only, for themselves, for a kid, or for everyone. A kid asks a parent.
- **When.** Any window or range: past, current or to come. Skipping a week that was missed a month ago is the ordinary case. Nothing but the row is stored: progress is computed, so the streak and the status are simply different on the next read.
- **Recorded, and undone.** A row holds who made it, when, and an optional reason. It is added or removed, never changed. A parent undoes one by removing it ("Undo"); the miss, if there was one, is back on the next read. The platform's log keeps who removed it and when.
- **A goal with no window** (a date; a goal by a date with no rhythm) cannot be skipped; time away still applies to it by the day.

**Which rows apply to a track.** The service works this out when it builds the kernel's input; the kernel is handed plain runs of days.

| Track | Rows that apply |
|---|---|
| One person's track in an `each` goal | The goal's `skip` and `paused` rows for that person or for everyone; that person's time away; the household's time away |
| The one shared track of a goal with named people | The goal's `skip` and `paused` rows (they name nobody); the household's time away; and the days on which **every** owner is away |
| The household's track | The goal's `skip` and `paused` rows; the household's time away. One person being away does not pause a household goal |

A `skip` or `paused` row is handed in as stored. A run of time away is first passed through `score.Away`, which widens it to the whole of every week it touches where the goal is paced or judged by the day or the week, and leaves it as the days themselves where the goal is judged by the month or longer ([03-scoring.md](03-scoring.md), section 13). That reading of "every window the range touches" is the assistant's and is open for the owner (section 16).

Scoring reads `goal_skips` and no other module.

## 11. A goal's life: close, put away, keep going, do again

| State | How it is stored | Where it shows |
|---|---|---|
| **Live** | `closed_on` empty, `archived_at` empty, `start_on` has come | The boards, the lists, the to-do list, the calendar |
| **Put away** (a goal) | `closed_on` and `outcome` set: `reached`, `missed`, `dropped` or `replaced` | Off the boards. In the "Put away" list and in looking back. Scored as of `closed_on`. Takes no entry, edit, skip or revision until reopened. |
| **Put away** (a container) | `put_away_on` set on that one container row | Everything inside it is put away because it is; nothing inside is stamped. |
| **Archived** | `archived_at` set | Nowhere. For a goal made by mistake. It is in no board read, no roll-up and no look back. |
| **Paused** | The live source's module is off or its offer is gone from code (no column: worked out on each read) | Stays on its boards, reading "Paused" in place of a status ([04-plugin-seam.md](04-plugin-seam.md) section 7) |

There is no waiting state and no decision stage. Reaching the target sets a fact; the screen proposes "Mark done" and a person confirms. A repeating goal and a cap never finish by themselves.

### 11.1 The "Put away" list

Putting something away takes it off the boards. The **"Put away" list** keeps every one of them findable, so nothing is forgotten. It is a read, not a table: every put-away container the reader may see, newest first, each with what was in it on that day; then every closed goal that sits in a container that is still live. A parent reopens a goal or brings a container back from it. Archived goals are not in it. Its endpoint and page are in [07-backend-and-api.md](07-backend-and-api.md) and [05-widgets-and-boards.md](05-widgets-and-boards.md).

### 11.2 Putting a container away

One sheet a parent can open on any container on any day. It lists each goal still running inside it, at any depth, with a choice for each:

| Choice | What happens to the goal |
|---|---|
| **Keep going** | It moves to a container that is staying, with a `container_id` revision. It is the same goal: same id, entries, streak and tile. |
| **Close** | It is closed with an outcome. The sheet proposes "reached" where the target has been reached and "missed" for one past its end date; a goal with no end date or one still ahead is proposed "keep going". |
| **Do again** (on a goal being closed that has an end date) | Closed, and a repeat is made (11.3) |

- It is one transaction dated today: `put_away_on` on the container, each close, each move.
- It is refused while an open goal inside has no choice, or is sent to a container that is put away or inside the one being put away. Sent a second time, it is refused because the container is already put away.
- A put-away container cannot be changed. Nothing is made in it or moved into it, and it is not renamed, moved or edited, so it reads under the name and note it had.
- **Bringing one back** clears `put_away_on` on that one container. It is refused while a container above it is still put away. Goals closed with it stay closed; a goal that moved on stays where it went.
- A closed goal is reopened on its own. When its container is put away, the reopen names a live container and moves the goal there in the same transaction.
- Nothing ties any of this to December and nothing reminds anyone to do it.

### 11.3 Do again

For a goal that is one stretch of time by design: "read 12 books in 2027", then the same in 2028. It makes a new goal with the same definition, container, people and steps (none ticked), one track per owner with the same target, `continues_goal_id` pointing back and `continues_kind` `repeat`. Its `start_on` is the day after the old goal's end date and its end date is moved on by the same length of time.

| | The repeat |
|---|---|
| A `total` | Starts from zero |
| A `level` | Starts from the old goal's last reading, written into its start value; a parent may type another |
| A list of steps | Every step again, none done |
| "Last time" | The old goal's last entry, until the new one has its own |
| The streak | Counts on from the old goal's, unless "Start the streak again" is ticked, which sets `streak_from_on` |
| A source | A new `goal_sources` row with the same offer and the same picks, reading from the new goal's first day |
| The tile and who sees it | The same: both are keyed by the series |
| The container | The series' container: a series lives in one container |
| The old goal | Stays as it is and is closed by a parent with its real outcome |

A series lives in one container. Its one thing in the visibility tree has one place, and the person log and Admin judge a series' lines by that place, so a move of any goal in a series moves the whole series, in the same transaction, and says so once in the log. A repeat is made in the series' container.

It is refused when the goal already has a live repeat, and for a goal with no end date, which simply runs on. A repeat made by mistake is deleted while it has no entries.

**Streaks.** A habit with no end date runs through every New Year and its streak with it. A streak is cut in two places only, and each offers the same tick, "Start the streak again": on a repeat, and on an edit that changes how often. The tick sets `goals.streak_from_on`; the streak and best streak count from that day while "last time" and the history still read back.

## 12. Containers

A container is the one nesting thing. It holds containers and goals. It is not a goal: it has no shape, no track, no rhythm and no percent.

| Property | Rule |
|---|---|
| What it has | A name, an optional note, optional start and end dates, an order among the containers beside it, and a parent container or none |
| Depth | At most four levels |
| A goal's place | Exactly one container; `goals.container_id` is never empty |
| The note | Free text. A family's word or statement for a year is a note on that container. No table, route or score reads it. |
| The dates | Information only, and the range first offered when the container is looked back at. A goal in "2027" may start in 2026 and end in 2028. |
| Names | Need not be unique. "Health" under "2027" and "Health" under "2028" are two containers, told apart by their path. |
| Moving | A goal moves with a dated revision. A container moves with everything inside it; that move is not kept as history. |
| Deleting | Only a container that holds nothing and never held a goal. One that was used is put away. |
| Roll-up | Counts, by status, of the live tracks of every open goal inside it at any depth that the reader may see, plus how many goals are open and done. Never a percent, a mean or a sum. Worked out on each read ([03-scoring.md](03-scoring.md)). |

**There are no starter containers.** No migration and no code invents one, and no list of suggested names is kept anywhere. On first run Goals is empty and its page offers one thing: "Add your first container". The family names it. The development seed writes made-up containers through the ordinary queries; that is test data, not a default.

Nothing in the model is built around a yearly review or any one family's way of planning. A year, a quarter or a theme is a container the family chose to make.

## 13. The tables

### 13.1 Every table, and what round 11 did to it

| Table | Migration | Build step | SQL owned by | Status |
|---|---|---|---|---|
| `goal_containers` | `00029_goals.sql` | P3.1 | `internal/goals` | Kept as designed |
| `goals` | `00029_goals.sql` | P3.1 | `internal/goals` | Changed: `type_key` may hold one dot; `counting` added; `is_catch_up` is off by default and limited to amounts; `type_params` struck |
| `goal_people` | `00029_goals.sql` | P3.1 | `internal/goals` | Kept. Owners are equal, so it has no order. |
| `goal_tracks` | `00029_goals.sql` | P3.1 | `internal/goals` | Kept |
| `goal_steps` | `00029_goals.sql` | P3.1 | `internal/goals` | Kept |
| `goal_entries` | `00029_goals.sql`, altered by `00032` | P3.1, P7.3 | `internal/goals` | Changed: day, value, note and detail may be edited; `source_id`, `source_ref` and `superseded_by_id` arrive with the seam |
| `goal_revisions` | `00030_goal_changes.sql` | P5.1 | `internal/goals` | Changed: `is_catch_up` is a field; text values may be 64 characters to hold an offered key |
| `goal_skips` | `00030_goal_changes.sql` | P5.1 | `internal/goals` | Changed in round 12: renamed from `goal_excuses`; `kind` is `skip`, `away` or `paused`; a row with no goal is time away |
| `goal_entry_edits` | `00030_goal_changes.sql` | P5.1 | `internal/goals` | **New in round 11.** The record of every edit to a hand entry. |
| `goal_resets` | `00031_goal_resets.sql` | P6.5 | `internal/year` | Kept |
| `goal_checkins` | `00031_goal_resets.sql` | P6.5 | `internal/year` | Kept |
| `goal_checkin_tracks` | `00031_goal_resets.sql` | P6.5 | `internal/year` | Kept |
| `goal_sources` | `00032_goal_sources.sql` | P7.3 | `internal/goals` | **Replaces `goal_feeds`.** One offer bound to one goal. |
| `goal_feeds` | none | | | **Struck.** Replaced by `goal_sources` (section 14). |
| `goal_activities` | none | | | **Struck from Goals.** Belongs to the future Workout module (section 14). |
| `goal_grants` | none | | | **Parked.** Not scheduled; sketched in section 14. |

Build steps are those of [../build/README.md](../build/README.md). Migrations on main end at `00028_people_board_locked.sql`. A number is claimed when its change merges; if main has taken one by then, the phase moves up and says so.

### 13.2 What every table follows

`docs/sql.md` is the scheme, and `TestEveryTableFollowsTheScheme` (`internal/store/scheme_test.go`, on main) reads the schema and refuses anything else.

- Every table has `id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY`, or a composite primary key where a row is a pair.
- Every row has `created_at`, and `updated_at` if it can change, both `NOT NULL` with no default: the store binds its clock's time into every write. No SQL asks Postgres for the time.
- A column that references a row ends `_id`. Every reference says what happens on delete: `CASCADE`, `SET NULL`, or nothing for "refuse" (`store.ErrReferenced`, a 409).
- Text has a `CHECK`. A choice is `TEXT` with `CHECK (... IN (...))`, never a Postgres enum. A yes-or-no is `BOOLEAN NOT NULL`. JSON is `JSONB` with a size and a type check.
- A day is a `DATE` and is never named `..._at`; an instant is a `TIMESTAMPTZ` named `..._at` or `..._until` (`docs/sql.md`). Goals names its day columns `..._on` where it can (`on_date`, `week_of`, `week_monday`, `old_date` and `new_date` are the exceptions); that is this design's habit, not a rule the schema test holds.
- An index made by hand is `<table>_<what>_idx`, or `_key` when unique.
- Every migration has a `-- +goose Down` that runs with rows present. `TestMigrationsRollAllTheWayDown` (on main) proves it; each migration registers a seeder with `registerRoundTrip` (`internal/store/migrate_test.go`, on main) that inserts a row into every new table.
- A shipped migration is never edited. `make migrations-lock` records each new one.
- Every query is in `internal/goals/queries.go` or `internal/year/queries.go`: one row type, one `...Columns` constant and one `scan...` function per table, then one unexported function per query through `store.QueryOne`, `QueryAll`, `ExecOne` or `Exec`. No table is queried from two packages. People are read through the store (`db.PersonGet`, on main), never with a JOIN.

### 13.3 `00029_goals.sql`

```sql
-- +goose Up
CREATE TABLE goal_containers (
  id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  parent_container_id BIGINT NULL REFERENCES goal_containers (id),
                      -- NULL: a top container. No ON DELETE: a container that holds a container cannot be deleted
  depth               SMALLINT NOT NULL CHECK (depth BETWEEN 1 AND 4),
  name                TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
  note                TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 2000),
  start_on            DATE NULL,           -- information only
  end_on              DATE NULL,
  sort_order          INT NOT NULL DEFAULT 0,
  put_away_on         DATE NULL,           -- what is inside is put away because this is; nothing inside is stamped
  created_at          TIMESTAMPTZ NOT NULL,
  updated_at          TIMESTAMPTZ NOT NULL,
  CHECK ((parent_container_id IS NULL) = (depth = 1)),
  CHECK (parent_container_id IS NULL OR parent_container_id <> id),
  CHECK (start_on IS NULL OR end_on IS NULL OR end_on >= start_on)
);
CREATE INDEX goal_containers_parent_idx ON goal_containers (parent_container_id, sort_order);

CREATE TABLE goals (
  id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  container_id   BIGINT NOT NULL REFERENCES goal_containers (id),
                 -- No ON DELETE: a container that holds a goal cannot be deleted

  title       TEXT NOT NULL CHECK (char_length(title) BETWEEN 1 AND 80),
  short_title TEXT NOT NULL DEFAULT '' CHECK (char_length(short_title) <= 24),
  why         TEXT NOT NULL DEFAULT '' CHECK (char_length(why) <= 300),

  type_key      TEXT NOT NULL
                CHECK (type_key ~ '^[a-z][a-z0-9_]{1,30}(\.[a-z][a-z0-9_]{1,30})?$'),
                -- a built-in key has no dot; an offered key is "<module id>.<name>"
  shape         TEXT NOT NULL CHECK (shape IN ('total','level','steps','date')),
  direction     TEXT NULL CHECK (direction IN ('at_least','at_most')),      -- total only
  aggregate     TEXT NULL CHECK (aggregate IN ('latest','best')),           -- level only
  counting      TEXT NULL CHECK (counting IN ('sum','days')),               -- total only
  steps_ordered BOOLEAN NOT NULL DEFAULT false,
  unit_kind     TEXT NOT NULL CHECK (unit_kind IN ('none','count','distance','weight','duration','money','percent')),
  unit_label    TEXT NOT NULL DEFAULT '' CHECK (char_length(unit_label) <= 16),
  decimals      SMALLINT NOT NULL DEFAULT 0 CHECK (decimals BETWEEN 0 AND 2),
  step_milli    BIGINT NOT NULL DEFAULT 1000 CHECK (step_milli > 0),

  frame         TEXT NOT NULL CHECK (frame IN ('by_date','year','repeating','open')),
  start_on      DATE NOT NULL,
  due_on        DATE NULL,       -- the end date
  period        TEXT NULL CHECK (period IN ('day','week','month','year')),
  weekdays      SMALLINT NULL CHECK (weekdays BETWEEN 1 AND 127),
                -- a bit mask: Monday 1, Tuesday 2, Wednesday 4 ... Sunday 64
  rhythm        TEXT NULL CHECK (rhythm IN ('each','day','week','month','quarter','year','whole')),

  audience   TEXT NOT NULL CHECK (audience IN ('people','household')),
  tracking   TEXT NOT NULL CHECK (tracking IN ('shared','each')),
  is_catch_up BOOLEAN NOT NULL DEFAULT false,   -- off unless a parent turns it on

  closed_on  DATE NULL,
  outcome    TEXT NULL CHECK (outcome IN ('reached','missed','dropped','replaced')),
  continues_goal_id BIGINT NULL REFERENCES goals (id),
             -- the goal this one repeats or replaces. No ON DELETE: a goal another continues cannot be deleted
  continues_kind TEXT NULL CHECK (continues_kind IN ('repeat','replacement')),
  streak_from_on DATE NULL,   -- set by "Start the streak again"
  archived_at   TIMESTAMPTZ NULL,
  created_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
  created_at    TIMESTAMPTZ NOT NULL,
  updated_at    TIMESTAMPTZ NOT NULL,

  CHECK ((shape = 'total') = (direction IS NOT NULL)),
  CHECK ((shape = 'total') = (counting IS NOT NULL)),
  CHECK ((shape = 'level') = (aggregate IS NOT NULL)),
  CHECK (NOT steps_ordered OR shape = 'steps'),
  CHECK ((unit_kind = 'none') = (shape IN ('steps','date'))),
  CHECK ((frame = 'repeating') = (period IS NOT NULL)),
  CHECK (frame <> 'repeating' OR shape = 'total'),
  CHECK ((shape = 'date') = (rhythm IS NULL)),
  CHECK (rhythm IS NULL OR period IS NULL OR rhythm = 'each' OR
         array_position(ARRAY['day','week','month','quarter','year'], rhythm)
           <= array_position(ARRAY['day','week','month','quarter','year'], period)),
  CHECK (rhythm IS DISTINCT FROM 'whole' OR period IS NULL),
  CHECK (frame NOT IN ('by_date','year') OR due_on IS NOT NULL),
  CHECK (frame <> 'year' OR (EXTRACT(MONTH FROM due_on) = 12 AND EXTRACT(DAY FROM due_on) = 31)),
  CHECK (frame <> 'open' OR due_on IS NULL),
  CHECK (shape <> 'date' OR frame = 'by_date'),
  CHECK (shape <> 'date' OR tracking = 'shared'),
  CHECK (due_on IS NULL OR due_on >= start_on),
  CHECK (weekdays IS NULL OR period = 'week'),
  CHECK (audience <> 'household' OR tracking = 'shared'),
  -- catch-up is for amounts only: never a count of days, a fixed-day habit or a cap
  CHECK (NOT is_catch_up OR (counting = 'sum' AND direction = 'at_least'
                             AND frame = 'repeating' AND weekdays IS NULL)),
  CHECK ((closed_on IS NULL) = (outcome IS NULL)),
  CHECK ((continues_goal_id IS NULL) = (continues_kind IS NULL)),
  CHECK (continues_goal_id IS NULL OR continues_goal_id <> id)
);
-- a goal is continued by at most one live goal
CREATE UNIQUE INDEX goals_continued_once_key ON goals (continues_goal_id)
  WHERE continues_goal_id IS NOT NULL AND archived_at IS NULL;
CREATE INDEX goals_container_idx ON goals (container_id) WHERE archived_at IS NULL;
CREATE INDEX goals_life_idx ON goals (start_on, closed_on) WHERE archived_at IS NULL;   -- a range's overlap

CREATE TABLE goal_people (
  goal_id   BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  person_id BIGINT NOT NULL REFERENCES people (id),
            -- No ON DELETE: a person who is on a goal cannot be deleted; they are made inactive
  role      TEXT NOT NULL CHECK (role IN ('owner','support')),
  note      TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 120),
  left_on   DATE NULL,   -- set when the person is taken off the goal; the row stays
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (goal_id, person_id)
);
CREATE INDEX goal_people_person_idx ON goal_people (person_id) WHERE left_on IS NULL;

CREATE TABLE goal_tracks (
  id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id        BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  person_id      BIGINT NULL,     -- NULL: the goal's one shared or household number
  start_milli    BIGINT NULL,
  target_milli   BIGINT NULL,
  floor_milli    BIGINT NULL,
  sort_order     INT NOT NULL DEFAULT 0,
  ended_on       DATE NULL,       -- the person left, or a tracking change put this track away; entries are kept
  created_at     TIMESTAMPTZ NOT NULL,
  updated_at     TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_tracks_id_goal_key UNIQUE (id, goal_id),
  FOREIGN KEY (goal_id, person_id) REFERENCES goal_people (goal_id, person_id),
  CHECK (start_milli IS NULL OR target_milli IS NULL OR start_milli <> target_milli),
  -- one track per person per goal, and at most one with no person
  CONSTRAINT goal_tracks_goal_person_key UNIQUE NULLS NOT DISTINCT (goal_id, person_id)
);

CREATE TABLE goal_steps (
  id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id    BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  title      TEXT NOT NULL CHECK (char_length(title) BETWEEN 1 AND 120),
  sort_order INT NOT NULL DEFAULT 0,
  week_of    DATE NULL CHECK (week_of IS NULL OR EXTRACT(ISODOW FROM week_of) = 1),
  due_on     DATE NULL,
  is_gate    BOOLEAN NOT NULL DEFAULT false,   -- only a parent ticks it
  removed_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_steps_id_goal_key UNIQUE (id, goal_id)
);
CREATE INDEX goal_steps_goal_idx ON goal_steps (goal_id, sort_order) WHERE removed_at IS NULL;

CREATE TABLE goal_entries (               -- the only thing a track is scored from
  id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id        BIGINT NOT NULL,
  track_id       BIGINT NOT NULL,
  step_id        BIGINT NULL,
  on_date        DATE NOT NULL,
  value_milli    BIGINT NOT NULL,         -- total: an amount, or 1000 for a tick; level: a reading; steps: 1000
  person_id      BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
                 -- who did it. Always NULL on a household goal: the entry credits the household
  recorded_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
                 -- who entered it. The audit trail only; never credit
  origin         TEXT NOT NULL DEFAULT 'hand'
                 CONSTRAINT goal_entries_origin_check CHECK (origin IN ('hand','todo','reset')),
                 -- 'source' is added by 00032, with the columns it needs
  note           TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 200),
  detail         JSONB NOT NULL DEFAULT '{}'
                 CHECK (jsonb_typeof(detail) = 'object' AND pg_column_size(detail) <= 1024),  -- reps, minutes
  created_at     TIMESTAMPTZ NOT NULL,
  updated_at     TIMESTAMPTZ NOT NULL,
  voided_at      TIMESTAMPTZ NULL,        -- removed, or superseded; the row stays and is not scored
  FOREIGN KEY (track_id, goal_id) REFERENCES goal_tracks (id, goal_id) ON DELETE CASCADE,
  FOREIGN KEY (step_id, goal_id)  REFERENCES goal_steps (id, goal_id),
  CHECK (step_id IS NULL OR value_milli = 1000)
);
CREATE INDEX goal_entries_live_idx ON goal_entries (track_id, on_date) WHERE voided_at IS NULL;
CREATE UNIQUE INDEX goal_entries_step_once_key ON goal_entries (track_id, step_id)
  WHERE step_id IS NOT NULL AND voided_at IS NULL;

-- +goose Down
DROP TABLE goal_entries;
DROP TABLE goal_steps;
DROP TABLE goal_tracks;
DROP TABLE goal_people;
DROP TABLE goals;
DROP TABLE goal_containers;
```

Notes on `00029`:

| Table | Point |
|---|---|
| `goal_containers` | `depth` between 1 and 4 and "depth 1 exactly when there is no parent" are CHECKs. "One deeper than its parent" compares two rows and is held by the write transaction (13.7). Together they rule out a cycle. |
| `goals.type_key` | The format allows the dot from the first migration, so the seam's migration does not touch it. |
| `goals.counting` | **New in round 11.** It was a property of the type. It is a column because the list of types is open: a goal whose offer has gone from code must still score the same way (rule 3). It also lets the catch-up CHECK be a schema rule. |
| `goals.is_catch_up` | Off by default. The CHECK allows it only on a repeating at-least `total` that sums amounts and has no fixed weekdays. The kernel reads it only while the goal stands alone; on a goal paced finer than its period it has no effect and the form does not show it. An offer permits showing the switch with `CatchUp`; it never turns it on. |
| `goals.unit_kind` | Formatting only. No code in Goals branches on `money` for who sees, who logs or how a goal is scored ([04-plugin-seam.md](04-plugin-seam.md) section 9). An offer's unit kind must be one of the listed values. |
| `goals` has no `type_params` | Struck. The five built-in types have no extra form fields, and what a parent picks for an offered type is `goal_sources.picked`. |
| `goals` has no visibility column | Who sees a goal is the platform's rule on its thing. |
| `goals` has no `until_on` and no `due_precision` | Struck (section 14). No form field sets either, no wire type carries either and the kernel's `Definition` has neither. A trip's last day is its container's `end_on`. |
| `goal_steps` | `week_of`, `due_on` and `is_gate` are the columns `score.Step` reads. `amount_milli` and `chooser_id` are struck (section 14): the first served only the weekly training plan, which belongs to the future Workout module, and nothing ever set or read the second. |
| `goal_people.role` | `owner` or `support`. Owners are equal; the table has no order and no primary. |
| `goal_people.person_id` | Has no `ON DELETE`, so deleting a person who is or was on a goal is refused. The old design did not say; this is the assistant's call (section 16). |
| `goal_tracks` | The composite foreign key to `goal_people` makes a track on someone who is not on the goal impossible. `UNIQUE NULLS NOT DISTINCT` needs PostgreSQL 15 or later; the deployment pins 19. |
| `goal_entries` | The composite foreign keys keep an entry on a track and a step of its own goal. `source_ref`, which the old design put here, arrives in `00032` with `source_id`. |

### 13.4 `00030_goal_changes.sql`

```sql
-- +goose Up
CREATE TABLE goal_revisions (              -- written once, never changed
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id       BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  track_id      BIGINT NULL REFERENCES goal_tracks (id) ON DELETE CASCADE,
  field         TEXT NOT NULL CHECK (field IN ('target_milli','start_milli','floor_milli','start_on','due_on',
                                               'period','weekdays','frame','rhythm','is_catch_up',
                                               'type_key','tracking','container_id')),
  old_milli     BIGINT NULL,          -- target_milli, start_milli, floor_milli
  new_milli     BIGINT NULL,
  old_mask      SMALLINT NULL CHECK (old_mask BETWEEN 1 AND 127),   -- weekdays
  new_mask      SMALLINT NULL CHECK (new_mask BETWEEN 1 AND 127),
  old_date      DATE NULL,            -- start_on, due_on
  new_date      DATE NULL,
  old_text      TEXT NULL CHECK (char_length(old_text) <= 64),      -- period, frame, rhythm, is_catch_up, type_key, tracking
  new_text      TEXT NULL CHECK (char_length(new_text) <= 64),
  old_container_id BIGINT NULL REFERENCES goal_containers (id),
  new_container_id BIGINT NULL REFERENCES goal_containers (id),
  effective_on  DATE NOT NULL,        -- the day it takes effect
  reason        TEXT NOT NULL CHECK (char_length(reason) BETWEEN 1 AND 300),
  changed_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
  created_at    TIMESTAMPTZ NOT NULL,
  CHECK (num_nonnulls(old_milli, new_milli) = 0 OR field IN ('target_milli','start_milli','floor_milli')),
  CHECK (num_nonnulls(old_mask, new_mask) = 0 OR field = 'weekdays'),
  CHECK (num_nonnulls(old_date, new_date) = 0 OR field IN ('start_on','due_on')),
  CHECK (num_nonnulls(old_text, new_text) = 0
         OR field IN ('period','frame','rhythm','is_catch_up','type_key','tracking')),
  CHECK ((field = 'container_id') = (num_nonnulls(old_container_id, new_container_id) = 2)),
  CHECK (field <> 'rhythm' OR (old_text IN ('each','day','week','month','quarter','year','whole')
                               AND new_text IN ('each','day','week','month','quarter','year','whole'))),
  CHECK (field <> 'period' OR (coalesce(old_text, 'week') IN ('day','week','month','year')
                               AND coalesce(new_text, 'week') IN ('day','week','month','year'))),
  CHECK (field <> 'frame' OR (old_text IN ('by_date','year','repeating','open')
                              AND new_text IN ('by_date','year','repeating','open'))),
  CHECK (field <> 'is_catch_up' OR (old_text IN ('on','off') AND new_text IN ('on','off'))),
  CHECK (field <> 'tracking' OR (old_text IN ('shared','each') AND new_text IN ('shared','each')))
);
CREATE INDEX goal_revisions_goal_idx ON goal_revisions (goal_id, effective_on, id);

CREATE TABLE goal_skips (                -- added or removed, never changed
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id       BIGINT NULL REFERENCES goals (id) ON DELETE CASCADE,    -- NULL: time away, every goal
  person_id     BIGINT NULL REFERENCES people (id) ON DELETE CASCADE,   -- NULL: everyone on the goal; for time away, the household
  from_on       DATE NOT NULL,
  to_on         DATE NOT NULL CHECK (to_on >= from_on),
  kind          TEXT NOT NULL DEFAULT 'skip' CHECK (kind IN ('skip','away','paused')),
                -- 'skip': a parent skipped one window of one goal; from_on and to_on are the window
                -- 'away': time away for a person or the household; from_on and to_on as typed
                -- 'paused': written by Goals for a gap a module cannot answer for
  reason        TEXT NOT NULL DEFAULT '' CHECK (char_length(reason) <= 80),
  created_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
  created_at    TIMESTAMPTZ NOT NULL,
  CHECK (kind <> 'skip' OR goal_id IS NOT NULL),
  CHECK (kind <> 'away' OR goal_id IS NULL),
  CHECK (kind <> 'paused' OR (goal_id IS NOT NULL AND created_by_id IS NULL))
);
CREATE INDEX goal_skips_goal_idx ON goal_skips (goal_id, from_on);
CREATE INDEX goal_skips_away_idx ON goal_skips (from_on) WHERE goal_id IS NULL;

CREATE TABLE goal_entry_edits (            -- the record of every change to a hand entry; never changed
  id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  entry_id        BIGINT NOT NULL REFERENCES goal_entries (id) ON DELETE CASCADE,
  action          TEXT NOT NULL CHECK (action IN ('edit','remove','restore','supersede')),
  old_on_date     DATE NULL,           -- the four pairs are set for an edit and empty otherwise
  new_on_date     DATE NULL,
  old_value_milli BIGINT NULL,
  new_value_milli BIGINT NULL,
  old_note        TEXT NULL CHECK (char_length(old_note) <= 200),
  new_note        TEXT NULL CHECK (char_length(new_note) <= 200),
  old_detail      JSONB NULL CHECK (jsonb_typeof(old_detail) = 'object' AND pg_column_size(old_detail) <= 1024),
  new_detail      JSONB NULL CHECK (jsonb_typeof(new_detail) = 'object' AND pg_column_size(new_detail) <= 1024),
  changed_by_id   BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
                  -- NULL for a supersede and a restore: only the job writes those
  created_at      TIMESTAMPTZ NOT NULL,
  CHECK (num_nonnulls(old_on_date, new_on_date, old_value_milli, new_value_milli,
                      old_note, new_note, old_detail, new_detail)
         = CASE WHEN action = 'edit' THEN 8 ELSE 0 END)
);
CREATE INDEX goal_entry_edits_entry_idx ON goal_entry_edits (entry_id, id);

-- +goose Down
DROP TABLE goal_entry_edits;
DROP TABLE goal_skips;
DROP TABLE goal_revisions;
```

Notes on `00030`:

| Table | Point |
|---|---|
| `goal_revisions` | The kernel reads the typed columns for the definition in force and parses no text. It reads every field but `type_key`, `tracking` and `container_id`, which are history. A container's own move is not kept. Shape, direction, aggregate, counting and unit kind never change, so they have no revision. |
| `goal_revisions.is_catch_up` | **New in round 11.** Dated, so that turning the switch off does not erase "caught up" marks already earned. [03-scoring.md](03-scoring.md) must list it among the fields the kernel reads. |
| `goal_skips` | **Renamed and widened in round 12** (it was `goal_excuses`). One table serves a skip and time away because both are days that are not time, read by one query and handed to the kernel as one list: a row with a goal is a skip of one window, a row with no goal is time away for a person or, with no person either, for the household. Three CHECKs hold which kind may have a goal. |
| `goal_skips.kind` | From round 11, so a gap written by the seam can be told from a parent's and removed with its source if needed; `away` joined it in round 12. The values `supersede` on `goal_entry_edits` and `paused` here are not written until phase 7; they are in the CHECKs from the start so `00032` need not swap them. |
| `goal_entry_edits` | **New in round 11.** An edit row holds the whole entry before and after (day, value, note, detail), so the history of an entry reads without replaying anything. A removal or restore holds only who and when; what was removed is the entry row itself, which is kept. Creation writes no row: the entry's own `created_at` and `recorded_by_id` say it. |
| What `00030` does not alter | `goal_entries` needs no change for editing: its `updated_at` moves on every edit. |

### 13.5 `00031_goal_resets.sql`

Owned by `internal/year` (on main as a stub; it keeps the name main gave it and holds no year). `internal/year` reads goals only through exported methods on the goals service, never by SQL, and `internal/goals` never reads these three tables.

```sql
-- +goose Up
CREATE TABLE goal_resets (
  id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  week_monday DATE NOT NULL CHECK (EXTRACT(ISODOW FROM week_monday) = 1),
  finished_at TIMESTAMPTZ NULL,
  created_at  TIMESTAMPTZ NOT NULL,
  updated_at  TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_resets_week_key UNIQUE (week_monday)
);
CREATE TABLE goal_checkins (               -- what was said about a goal at one reset
  id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  reset_id   BIGINT NOT NULL REFERENCES goal_resets (id) ON DELETE CASCADE,
  goal_id    BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  note       TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 300),
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_checkins_reset_goal_key UNIQUE (reset_id, goal_id)
);
CREATE TABLE goal_checkin_tracks (         -- what each track showed when the note was first saved; never changed
  checkin_id   BIGINT NOT NULL REFERENCES goal_checkins (id) ON DELETE CASCADE,
  track_id     BIGINT NOT NULL REFERENCES goal_tracks (id) ON DELETE CASCADE,
  health_seen  TEXT NOT NULL CHECK (health_seen IN ('on_track','push','behind','over','none')),
  percent_seen SMALLINT NULL CHECK (percent_seen BETWEEN 0 AND 100),
  created_at   TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (checkin_id, track_id)
);

-- +goose Down
DROP TABLE goal_checkin_tracks;
DROP TABLE goal_checkins;
DROP TABLE goal_resets;
```

- Round 11 changes none of these three. The reset is a weekly look at goals and is not built around any family's yearly model.
- No call "starts" a reset: saving it upserts its row, so reading it stays a plain read.
- A check-in is one note per goal and one "seen" row per track. `health_seen` and `percent_seen` are the only place a computed fact is written down, and they are a record of what the family saw; scoring never reads them.

### 13.6 `00032_goal_sources.sql`

`goal_sources` is the record of one offer bound to one goal: which offer, what the parent picked for it, from which day it reads, and how the last read went. It replaces `goal_feeds`.

```sql
-- +goose Up
CREATE TABLE goal_sources (
  id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id      BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  offer_key    TEXT NOT NULL CHECK (offer_key ~ '^[a-z][a-z0-9_]{1,30}\.[a-z][a-z0-9_]{1,30}$'),
  module       TEXT NOT NULL CHECK (module ~ '^[a-z][a-z0-9]{0,29}$'),   -- the module id, as log_entries.module
  picked       JSONB NOT NULL DEFAULT '{}'      -- what the parent picked, by field key. Never a secret or an amount
               CHECK (jsonb_typeof(picked) = 'object' AND pg_column_size(picked) <= 4096),
  reads_from   DATE NOT NULL,                   -- the first day it supplies
  ended_on     DATE NULL CHECK (ended_on >= reads_from),   -- ended, never deleted: its entries point at it
  state        TEXT NOT NULL DEFAULT 'ok' CHECK (state IN ('ok','partial','missing')),
  state_detail TEXT NOT NULL DEFAULT '' CHECK (char_length(state_detail) <= 200),
               -- a sentence with counts and no names
  last_read_at TIMESTAMPTZ NULL,
  created_at   TIMESTAMPTZ NOT NULL,
  updated_at   TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_sources_id_goal_key UNIQUE (id, goal_id),
  CHECK (split_part(offer_key, '.', 1) = module)
);
CREATE UNIQUE INDEX goal_sources_live_key ON goal_sources (goal_id) WHERE ended_on IS NULL;
CREATE INDEX goal_sources_module_idx ON goal_sources (module) WHERE ended_on IS NULL;

ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_origin_check;
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_origin_check
  CHECK (origin IN ('hand','todo','reset','source'));
ALTER TABLE goal_entries ADD COLUMN source_id BIGINT NULL;
ALTER TABLE goal_entries ADD COLUMN source_ref TEXT NOT NULL DEFAULT ''
  CONSTRAINT goal_entries_source_ref_check CHECK (char_length(source_ref) <= 120);
ALTER TABLE goal_entries ADD COLUMN superseded_by_id BIGINT NULL
  CONSTRAINT goal_entries_superseded_by_fkey REFERENCES goal_entries (id) ON DELETE SET NULL;
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_source_fkey
  FOREIGN KEY (source_id, goal_id) REFERENCES goal_sources (id, goal_id);
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_source_check
  CHECK ((origin = 'source') = (source_id IS NOT NULL));
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_source_ref_set_check
  CHECK ((origin = 'source') = (source_ref <> ''));
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_fed_by_nobody_check
  CHECK (origin <> 'source' OR recorded_by_id IS NULL);
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_superseded_check
  CHECK (superseded_by_id IS NULL OR (voided_at IS NOT NULL AND origin <> 'source'));
CREATE UNIQUE INDEX goal_entries_source_ref_key ON goal_entries (source_id, track_id, source_ref)
  WHERE source_id IS NOT NULL AND voided_at IS NULL;
CREATE UNIQUE INDEX goal_entries_superseded_once_key ON goal_entries (superseded_by_id)
  WHERE superseded_by_id IS NOT NULL;

-- +goose Down
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_superseded_check;
  -- first: it requires a superseded entry to be voided, and the next statement un-voids them
UPDATE goal_entries SET voided_at = NULL WHERE superseded_by_id IS NOT NULL;   -- hand entries come back
DROP INDEX goal_entries_superseded_once_key;
DROP INDEX goal_entries_source_ref_key;
ALTER TABLE goal_entries DROP COLUMN superseded_by_id;
DELETE FROM goal_entries WHERE origin = 'source';   -- before the narrower CHECK comes back
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_fed_by_nobody_check;
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_source_ref_set_check;
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_source_check;
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_source_fkey;
ALTER TABLE goal_entries DROP COLUMN source_ref;
ALTER TABLE goal_entries DROP COLUMN source_id;
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_origin_check;
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_origin_check
  CHECK (origin IN ('hand','todo','reset'));
DROP TABLE goal_sources;
```

Notes on `00032`:

| Point | Statement |
|---|---|
| One live row per goal | `goal_sources_live_key`. A goal with one track per person still has one source: a reading's person picks the track. The old `goal_feeds` had one row per track. |
| A new pick is a new row | Changing what was picked ends the live row (`ended_on`) and starts another. Entries already copied keep pointing at the old row and stay the goal's own. |
| `module` | Copied from the offer so the job can find a module's sources without parsing a key. The CHECK ties it to the key's first part. It is a module id, not a reference; nothing in the schema lists modules. |
| `state`, `state_detail` | What the last read's `GoalSourceState` said. "Not connected" is never stored: it is read from the platform's state for the integration when the goal is shown. |
| `last_read_at` | The last read, or the moment a closed goal was opened again. There is no `paused_on`: a paused goal is scored as of the day of this read, or as of its start when it was never read. |
| A closed goal | Its source row is not ended. The job reads only goals that are open, not archived and not paused; reopening the goal resumes from `reads_from`, which fills the gap, and writes no paused gap for the days it was closed ([04-plugin-seam.md](04-plugin-seam.md) section 7). This is the assistant's call (section 16). |
| No value in the row | `picked` holds ids and choices. No amount, name or secret is kept in `goal_sources`. |
| The Up meets no bad row | `00029` cannot hold a `source` entry, so the new CHECKs refuse nothing that exists. |
| The Down | Drops `goal_entries_superseded_check` first, because that CHECK refuses a superseded entry that is not voided and the next statement un-voids them. It then brings superseded hand entries back before it drops the column, and deletes fed entries. The statement order is part of the design: with the CHECK dropped later, the Down fails on any database that holds a superseded hand entry. Their goals remain, with an offered `type_key` the format still allows; they then log by hand. |

### 13.7 Rules the write transaction holds

Foreign keys make it impossible to put a track on someone who is not on the goal, a step entry on another goal's step, a fed entry on another goal's source, or a goal in a container that does not exist. The rules below span rows or tables. Written as keys they would need a foreign-key column that copies `tracking`, `shape` or `depth`, and the schema test on main refuses a referencing column that does not end `_id` or `_key`. So the functions that write check them inside `s.deps.DB.InTx` (on main) and answer `kit.Invalid` (on main) with a sentence. Each has a refusal test in the phase where it can first be broken.

| Rule | Statement | First breakable in |
|---|---|---|
| Tracking | The live tracks match the tracking: none for a `date` goal; exactly one with no person for any other shared goal; exactly one per current owner for an `each` goal | Phase 3 (queries), phase 5 (HTTP) |
| Owners | A live track's person is an `owner` who has not left. A household goal has no owner. | Phase 3 |
| Steps | Only a `steps` goal has steps, and only a step entry names a step | Phase 3 |
| Depth | A container's `depth` is its parent's plus one. Moving a container renumbers everything under it in the same transaction and is refused when anything would pass four. | Phase 3 (at create), phase 5 (a move) |
| Put away | An open goal sits in a container that is not put away, by itself or by one above it. A container is put away only with every open goal inside closed or moved out in the same transaction. A put-away container is not changed. | Phase 5, phase 6 |
| Household credit | An entry on a household goal has no `person_id` | Phase 5 |
| One tick a day | A goal that counts days has at most one live entry per track and day | Phase 5 |
| Entry bounds | An entry is dated on or after `start_on`, on an open goal, with no more decimal places than `decimals` | Phase 5 |
| Edit record | Every edit or removal of a hand entry writes its `goal_entry_edits` row in the same transaction; a fed entry is never changed by a person | Phase 5 |
| Hand refused | A goal whose live source's offer refuses hand entries takes none | Phase 7 |
| Supersede | One to one, same track and day, within the match, on insert only (8.5) | Phase 7 |

### 13.8 Tests the schema needs

| Test | Where | Proves |
|---|---|---|
| A `registerRoundTrip` seeder per migration | `internal/store/goals_test.go` (`package store_test`) | Each Down runs with a row in every new table. The seeder for `00032` must also insert one goal with a live source, one fed entry, and one hand entry voided with `superseded_by_id` pointing at the fed entry, so `TestMigrationsRollAllTheWayDown` runs the Down's `UPDATE` against the row the CHECK would refuse. |
| `TestGoalSchemaRefusesBadRows` | `internal/goals/queries_test.go`, over `storetest.Open(t)` | One bad row per CHECK and key above, each refused. `TestFoundationSchemaRefusesBadRows` on main is the pattern. |
| One refusal test per row of 13.7 | The same file, then over HTTP with `moduletest.New(t)` | The write transaction's rules |
| `TestEveryTableFollowsTheScheme`, `TestEveryQueryGoesThroughTheHelpers`, `TestNoSQLAsksPostgresForTheTime` | On main | Nothing to register: a new table or query is checked the day it lands |

Every test starts with `t.Parallel()`.

## 14. Tables that are struck, moved or parked

| Table | Decision | Why |
|---|---|---|
| `goal_feeds` | **Struck; replaced by `goal_sources`.** | A feed was per track, named a source key and a ref separately, and carried an `is_exclusive` flag. An offer is bound to the goal, what was picked is one JSON object the module reads back, and whether hand entries are allowed is the offer's `Hand`, read from code rather than stored. |
| `goal_activities` | **Struck from Goals; belongs to the future Workout module.** | Full sessions (sets, reps, pace), the Strava sync and the StrongLifts import are that module's own data. Its tables will be named for it (`workout_...`, as `docs/sql.md` asks), its queries live in its package, and it reaches Goals only through offers. Goals keeps nothing of a session beyond an entry's `detail`. See [09-plugins.md](09-plugins.md). |
| `goal_grants` | **Parked; no migration number.** | Grants let a kid change a goal. PINs are optional for kids for now, so a kid's session proves nothing about who tapped, and a grant would be a permission anyone at the wall could use. It returns when kids have PINs. The sketch stands: one row is a person, an action (`log` or `manage`), a scope (`own`, one `goal`, or `all`), an optional `goal_id` and who granted it; added or removed, never changed; unique on the four. It is listed in [../build/phase-09-later.md](../build/phase-09-later.md). |
| `goals.type_params` (a column) | **Struck.** | Section 13.3. |
| `goals.until_on`, `goals.due_precision` (columns) | **Struck from `00029`.** | The last day of a trip or event, and a due day that means "sometime in this month or quarter". Nothing in this design writes or reads either: the new-goal form ([05-widgets-and-boards.md](05-widgets-and-boards.md) section 11) has no field for them, `GoalInput` and `Goal` ([07-backend-and-api.md](07-backend-and-api.md) section 10) do not carry them, and the kernel scores to `due_on` alone. A shipped migration cannot be edited, so a column arrives with the feature that fills it. Either can be added later as a nullable column, with its form field, wire field and reader in the same change. Until then a trip's dates are its container's `start_on` and `end_on`. |
| `goal_steps.amount_milli`, `goal_steps.chooser_id` (columns) | **Struck from `00029`.** | A step's amount was what a synced session had to meet to tick a step of a weekly training plan; the plan type and its sync belong to the future Workout module ([09-plugins.md](09-plugins.md)), and a fed entry never ticks a step (offers are `total` or `level` only). `chooser_id`, a person who picks what a step is, had no input, no read and no rule. If the Workout module needs a per-step amount it keeps it in its own tables or a later migration adds the column. |
| A words or year table, a bucket table, child goals, a `rollup` shape | Not in the model. | A container is the one nesting thing and its note is free text. |
| Layout tables | None. | Arrangements are the platform's `boards` and `board_items` (on main). |
| A starter-containers list | None. | Section 12. |

## 15. What is not stored

| Thing | Where it comes from |
|---|---|
| Status, percent, streak, best streak, the record of windows, the ask, "last time" | The kernel, from entries, steps, revisions and skips, on every read |
| A container's roll-up | The kernel's `score.Count`, which answers a `score.Rollup`, over the facts of the tracks the reader may see |
| The series id | `goals.series_id`, a row of `goal_series` |
| Whether a container is put away because one above it is | A walk up, at most three steps |
| "Possible duplicate" | Worked out when the opened goal is read |
| "Not connected" | The platform's state for the integration |
| Who sees a goal | The platform's visibility rules |
| The household's thresholds (how many missed windows read as a push, and as behind) | The Goals module's settings object, through `kit.Settings` (on main) |
| A year | Two dates in a look back |

## 16. Calls made in this document, and open points

These were not settled by the sources. Each is recorded in [10-decisions.md](10-decisions.md).

| # | Point | What this document does |
|---|---|---|
| 1 | One measure per goal | **Settled by the owner in round 12:** one number per goal. A second number is a second goal in the same container; extras (reps, time) are `goal_entries.detail`. |
| 2 | Skips and time away | **Settled by the owner in round 12** (section 10). One call inside it is the assistant's and open: time away skips whole weeks at most; a window of a month or longer is cut down by the days away, not skipped whole, unless the time away covers all of it. |
| 3 | `goals.counting` as a column | Added, so scoring never depends on the registry. [03-scoring.md](03-scoring.md) and the kernel's `Definition.Counting` read the column, not the type. |
| 4 | `is_catch_up` as a dated revision | Added to `goal_revisions.field`. The kernel's list of revision fields gains it. |
| 5 | What may be edited on an entry | Day, value, note, detail. Not the person: remove and log again. |
| 6 | A removed entry is not restored by hand | It is logged again. `restore` rows are written only when a fed entry that superseded a hand entry is voided (8.5). |
| 7 | An entry moved between tracks by a tracking change | Recorded by the `tracking` revision, not by a `goal_entry_edits` row. |
| 8 | A supersede and its reversal are written to `goal_entry_edits` | So a hand entry's whole history is in one place. [04-plugin-seam.md](04-plugin-seam.md) section 4.2 says the same. |
| 9 | Changing a built-in goal to an offered type | An edit only when the offer allows hand entries beside its own; otherwise a replacement. |
| 10 | A closed goal's source | Not ended; reads stop while the goal is closed. |
| 11 | `count` pins "at least" | A hand-logged cap ("at most") is not offered by any built-in type. Caps arrive with Money's spending offer. |
| 12 | `goal_people.person_id` refuses the delete of a person on a goal | The store answers `ErrReferenced`. |
| 13 | Time away in the same table as a skip (`goal_skips.goal_id` empty) | One table, kind `away`; "Time away" writes it (P5.5). |
| 14 | The `paused` skip | `goal_skips.kind` tells it from a parent's. A window it covers whole reads "Skipped" like any other; the goal's list of skips says why. |
| 15 | The series is a row | `goal_series` holds the id and the container; `goals.series_id` names it. It began as a walk of `continues_goal_id`. |
| 16 | `goals.until_on`, `goals.due_precision`, `goal_steps.amount_milli` and `goal_steps.chooser_id` | Struck from `00029` (section 14), because nothing writes or reads them. No other document of the set names them. |

Not verified on the working tree:

- That the schema test counts a column inside a composite foreign key (`goal_tracks.person_id`, `goal_entries.goal_id`, `track_id`, `step_id`, `source_id`) as referencing. The test reads `pg_constraint`; the query that builds its list was not read.
- That the round-trip test accepts an `UPDATE` in a Down (`00032`).
- That `docs/sql.md`'s scheme tests accept the partial index `goal_skips_away_idx`; if not, P5.1 drops the `WHERE` and says so.
- Nothing in this document was run against Postgres. The first task of each migration's build step is to apply its Up and Down on a database from `storetest.Open(t)`.
