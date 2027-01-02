# 10. Decisions, open questions and what is not verified

This is the log of every decision behind the Goals design, newest first, and the list of what is still open. Read it to learn why a doc says what it says and to avoid rebuilding something a later round removed. The other docs of the set state the current design only; this is the one doc that mentions earlier versions.

How to read it:

- **Id.** The owner's decisions carry a letter for the round they came in (O, N, M, P, T, U, V, W, X). Round 12 uses `R12.<n>` for the owner's answers and `K<n>` for calls made while applying them. Round 11 uses `A1` to `A6` for the governing idea, `Q<n>` for the answer to question n of the old list of assumptions, `D<n>` for its standing constraints and `C<n>` for calls made while writing this doc set. `MAIN<n>` is a change main made and `REV<n>` a decision from a review. Part ids such as B1, D3, P5, S2 and R1 after "08" are the platform parts of that doc, and P1.11 or P8.1 after "build" are build steps.
- **Who decided.** "Owner" means the owner said it. "Assistant's call" means the owner gave a direction or did not know, the assistant chose, and the owner has not objected. "Explained, not objected to" means the owner did not follow the question, had it explained in plain words and raised nothing.
- **Held in.** The doc of this set that states the decision today. `01` is [01-overview.md](01-overview.md), `02` [02-model.md](02-model.md), `03` [03-scoring.md](03-scoring.md), `04` [04-plugin-seam.md](04-plugin-seam.md), `05` [05-widgets-and-boards.md](05-widgets-and-boards.md), `06` [06-people-and-visibility.md](06-people-and-visibility.md), `07` [07-backend-and-api.md](07-backend-and-api.md), `08` [08-shared-platform.md](08-shared-platform.md), `09` [09-plugins.md](09-plugins.md), and `build` is [../build/README.md](../build/README.md). Where a decision was later reversed the column says so and section 5 has the detail.
- **Examples** use a made-up family: Alex and Jo (parents, each with a PIN), Fi and Wren (kids, no PIN). Where the owner's words named a real person the name is replaced in square brackets.

Contents:

0. Round 12, and main at `2a4d11b`
1. Round 11
2. Rounds 5 to 10
3. The earlier rounds (O, N, M)
4. What main changed, and what the reviews changed
5. Overturned: do not rebuild
6. Open questions
7. Not verified
8. Build corrections
9. The build notes, frozen

---

## 0. Round 12, and main at `2a4d11b`

Round 12 (2026-12-16) is the owner's answers given just before building. It overrides round 11 and every doc of the set where they disagree. Main moved a fourth time on the same day, from `27fb4b5` to `2a4d11b`; the set was corrected for both together.

### 0.1 Round 12: the owner's answers

| Id | Decision | Owner's words | Held in |
|---|---|---|---|
| R12.1 | **One number per goal. Settled.** A second number is a second goal in the same container; extras (reps, time) are detail on an entry. This closes open question 1 and Q11's "maybe". | | 02 |
| R12.2 | **Excuses become skips and time away.** A *skip* is one window (a week, a month, whatever the goal's rhythm is) of one goal, for one person or everyone on it. A skipped window is not a miss and neither breaks nor extends a streak; for a goal that adds up toward a date its share is not due. *Time away* is a range of days for one person that pauses all of that person's goals at once; a parent can also set it for the whole household. A shared goal's window is skipped when every owner is away or the window itself is skipped; a household goal's when the household is away. Parents only, for themselves, a kid or everyone; a kid asks a parent. Any past window can be skipped at any time, as well as the current and coming ones; the streak and the status are recomputed, and nothing else is stored. Every skip and time away records who, when and an optional reason, and a parent can undo it. On screen: "Skip this week" on the goal's page, "Time away" on a person's page and in Admin, and a mark for a skipped window that is not the mark for hit, missed or caught up. This replaces Q16's unconfirmed "Skip a week" proposal and closes open question 2. | "Allow for skipped weeks for each person if we missed. Maybe we have some kind of goal vacation mode." | 02, 03, 06, 07, build phases 2 and 5 |
| R12.3 | **The wall check does not block.** Phase 1's exit builds and tests everything it can in code. What only a person at the wall can judge is collected in one list, [../build/wall-checks.md](../build/wall-checks.md), for the owner to try later; a fix is a follow-up. No phase waits on it. | | build, 08 section 5 |
| R12.4 | **Scope: build as far as it goes,** phase after phase, each on its own pull request, stopping only where something genuinely needs the owner. | | build |
| R12.5 | **Git.** Agents commit on `goals/` branches, push them and open pull requests. The owner merges into main; nobody else does, ever. This lifts D1's "no git state" for builders (not for doc writers working in the main checkout). As first written the phase branches were stacked on a docs branch; the owner changed that the same day: **the docs get their own pull request** (`goals/docs`, from main), **each phase branches from main, and a later phase branches from the phase branch it depends on, its pull request targeting the branch below.** | | build section 6.2 |
| R12.6 | **A goal that reads real budget amounts is seen by parents only, behind the PIN.** Asked on COL-302 (2026-12-22), because Q41 and the requirements disagreed. Requirements FIN-2 and FIN-3 and [the Money README](../../money/README.md) (sections 1 and 8) hold: real amounts go to nobody but a parent, and no visibility setting can open them. Money's two offers lock their audience to parents (`AudienceLocked`, COL-298); Goals refuses to create such a goal for anyone else or widen it later. This narrows Q41 for these goals only; every other goal, including other money goals that show no real amounts, still follows Q41. | Chose "Parents only, behind the PIN". | 04 section 8, build phase 8 section 4.2 |
| Q1169 | **The bigger tiles.** The owner looked at the goal tiles at the larger size and said he likes them. | "I like the bigger ones" | 05 section 5.1 |
| Q1172, Q1182 | **The glance tile at the big size.** The tile is faces, title, one big figure, one thick bar in the owner's color and one line; a status word only when needed. Log and the week's day squares live in the opened goal. Asked to build it, the owner said yes. Built in pull request 1701. | "Yes, build it" | 05 sections 5.1 and 11 |
| Q449 | **Amounts on a Money goal.** A Money goal's rows show amounts to parents only; the wall shows a percent. Closes the open question of money amounts on the wall. | | 05 section 5.1, R12.6 |

### 0.2 Calls made while applying round 12

Assistant's calls; the owner has not seen them. Each is built as written unless the owner says otherwise.

| Id | Call | Why | Held in |
|---|---|---|---|
| K1 | The table is renamed `goal_skips` and kept as one table with a `kind`: `skip` (one window of one goal), `away` (no goal; a person, or the household when the person is empty), `paused` (written by the seam). The old design's table already had this shape; one table means one query when a track is scored. | The round left "one table or two" to the model doc. The rename costs a find-and-replace before anything is built and makes the words match the screen. | 02 |
| K2 | The kernel's input is `score.Skip`, a run of days. `score.WindowOf` says which days one skip covers and `score.Away` what a range away means for a goal; the service calls them, and `Score` is handed plain runs as before. A finished window every day of which is skipped has its own outcome, `skipped`; `left_out` stays for a window cut short by the goal's start, end or a change. Streak, run of misses and catch-up treat the two alike. | The owner asked for a distinct mark; the kernel's rule for the days themselves did not need to change. | 03, build P2.2 and P2.3 |
| K3 | **Time away is widened to whole weeks, and no further.** A goal paced or judged by the day or the week has every week the range touches skipped whole. A window of a month or longer is cut down by the days away (the part-window rule) and is skipped whole only when the range covers all of it. | Read literally ("every window the range touches"), one week away would skip a whole month of a monthly goal and a whole year of a yearly one. **Open for the owner: question 31.** | 03, build P2.2 |
| K4 | Endpoints: `list-goal-skips`, `create-goal-skip`, `delete-goal-skip` on `/goal-skips`; `list-goal-away`, `create-goal-away`, `delete-goal-away` on `/goal-away`. Wire: `GoalSkip`, `GoalSkipList`, `GoalSkipInput` (a goal, a person or nobody, one day inside the window, a reason); `GoalAway`, `GoalAwayList`, `GoalAwayInput`. Writes are a parent's (`auth.CapParent`) and tell `goal.changed`. The server works out a skip's window from the one day sent. | The round asked for one set of names used everywhere. | 07, build P5.1 and P5.5 |
| K5 | A skip is undone by deleting its row. Who undid it and when is in the platform's log, as for every write; no second table records it. | "Recorded and can be undone" is met by the row (who, when, reason) and the log. | 02 |
| K6 | A gap a module could not answer for (kind `paused`) that covers a whole window draws the same `skipped` mark as a parent's skip; the opened goal's list of skips says which it was. | One mark for "this window was not time". | 03, 04 |
| K7 | The wall list is one file with a section per phase. A step that has something only the wall can judge appends a row and goes on; no agent fills in what was seen. | R12.3. | build/wall-checks.md |
| K8 | New Goals pages are things under the first one: `goals.page.container` (`/goals/in/:containerId`, P4.3a), `goals.page.back` and `goals.page.put-away` (P6.6, P6.7), all open. Each is a `Page` in `internal/modules` added in the step that adds the route. | MAIN4c. | 05, 06, build phases 4 and 6 |
| K9 | In a look-back sentence a skipped window is in neither count ("hit 9 of 11 weeks" leaves it out of both). | It is not a miss and not a hit. | 03, build P6.1 |
| K10 | Money's plug-in picks and follows a budget group by the budget's own id (`money_categories.group_ref`), not by a hash of its name; a month read before that column was kept takes its groups from the nearest later month that has them. `money.budget` may sit on the monthly-limit template board now that it draws what the server sends its reader. | MAIN4e made the earlier workarounds unnecessary. | 09, build phase 8 |
| K11 | P8.1, the look at real budget data in the owner's own session, is the one step of the plan that genuinely stops for the owner. P8.2 no longer waits on it. | R12.4. | build phase 8 |

### 0.3 Main at `2a4d11b`

| Id | Change on main | Effect on the design | Held in |
|---|---|---|---|
| MAIN4a | Migrations `00027_money_category_groups.sql` and `00028_people_board_locked.sql`. | Every Goals migration moves up two: `00029_goals`, `00030_goal_changes`, `00031_goal_resets`, `00032_goal_sources`. D4 is superseded. | 02, 07, build |
| MAIN4b | "A person arranges their own page unless a parent has locked it" (`6c03195`). Who arranges a board is the server's answer: `canArrange` on `GET /boards/{key}`, held by `put-board` and `delete-board`; a parent any board, a person `me.<id>`. `ArrangeButton` asks for no PIN. `isFixed` left `BoardPage`. A parent says they are at the wall with the key at the top (`ParentButton`). | Arranging and the "Add a widget" square are for whoever the server says may arrange, not for "a signed-in parent". Every Goals board is the family's, so in practice a parent arranges it; a kid arranges their own page and may put Goals tiles on it. `isFixed` comes back in P1.4 as the page's own say. The faces of P3 and the key are two ways to the same state. REV9 ("Arranging is a parent's") now reads: arranging is the platform's rule. | 05, 06, 08 B3, B4 and P3, build phase 1 |
| MAIN4c | "A module's pages are things" (`17b1fac`). `Module.Pages` in `internal/modules`; `GET /modules` sends a reader only the pages they may open; the dock and the router are built from it; a page never gates itself. Goals' three pages are already listed. | Goals' pages are things beside its containers and goals. A step that changes a Goals route changes `Pages` in the same change. No Goals page draws a gate. | 06, 08 section 2, build section 5.3 |
| MAIN4d | Published numbers are fetched from a module's server (`MetricSource`, `useFollowable` with `useQueries`); nothing in the browser decides who sees one; the catalog says `hasMetrics`. | B6 shrank to "a `Metric` names no goal type". There is no `useMetrics` hook, `MetricsHost` or `publishes` list. Goals publishes with a `MetricSource` of its own. | 08 B6, build P1.6, 05 |
| MAIN4e | "Money's budget is read from the server, by who may see it" (`99efecb`): `GET /money/budget` sends a reader only their categories, as shares; a category's group is kept by the budget's own id. | What Money has on main before its plug-in is built changed; the plug-in's steps that main already did shrank. | 09, build phase 8 |

### 0.4 What this closed, and what it opened

- Closed: open question 1 (one measure per goal) and open question 2 ("Skip a week"). Open question 26 (what the wall check answers) is no longer a gate: it is the list in [../build/wall-checks.md](../build/wall-checks.md).
- Opened: questions 31 to 34 in section 6.

---

## 1. Round 11

Round 11 overrides everything before it, and is itself overridden by round 12 (section 0) where the two disagree. It has three parts: a governing idea, the owner's answers to all 81 open questions, and the standing constraints for whoever writes or builds from these docs.

### 1.1 The governing idea

| Id | Decided | Owner's words | Held in |
|---|---|---|---|
| A1 | Goals is an overlay on modules. Goals core keeps the four shapes (total, level, steps, date), scoring, streaks, containers, tracks, entries, revisions, logging by hand, the goal widgets and boards, and five plain hand-logged types (count, habit, measure, checklist, countdown), so it is useful with no other module on. | "this should be comprised of many different kinds of modules here. So chores is one. Working out might even be another. Goals is essentially an overlay onto that." | 01, 02, 03 |
| A2 | A module plugs in four things: things that can become goals (offers), the numbers for them (Goals asks, then copies into its own entries), templates (a prefilled form and a starting dashboard), and its own tiles. Goals never imports a module and never reads another module's tables. | "Each module can expose things that can be turned into goals. If I make a goal using the workout module, it might have some default dashboards for a marathon, working out, activity, etc." | 04, 09 |
| A3 | Lifecycle. A module that is off offers nothing, so its types are not in the new-goal form. A module switched off later pauses its goals with history kept. Adding a module later means writing that module's offers and templates; nothing in Goals changes. | "These are things we should be able to plug in later without building the whole system. Think almost like plugins that support the module it's in." | 04 section 7 |
| A4 | Build order. The scoring kernel is unchanged except that the list of types is an open registry. The seam is defined early and the Money plug-in proves it. Strava and the StrongLifts import leave Goals for a future Workout module; routines leave Goals and arrive with Chores. Both are sketches only. | (agreed with the owner) | 04, 09, build |
| A5 | Shared first. Anything platform-agnostic is built before Goals relies on it; a part nobody knew was needed is overlaid as a shared part afterwards, never left inside Goals. | "If anything needs to go back to the base system and be an agnostic component. Think what we did with widgets. Then we build those FIRST so the system can rely on those. In cases we don't know they were needed first or it doesn't make sense we can overlay shared components after. Just making sure they are properly abstracted to allow all modules to work them." | 08, build |
| A6 | The deliverable is a set of docs, and a build plan whose phases have steps and outputs that groups of agents build in tandem. | "the whole architecture is a set of docs. Then each phase to build and test has steps and outputs to it that chunks of agents can build in tandem." | [../README.md](../README.md), build |

### 1.2 Answers that changed the design

| Id | Decided | Owner's words | Held in |
|---|---|---|---|
| Q1, Q17, Q73 | A miss is a miss and the streak restarts. Catch-up is a switch on each goal, **off by default**, offered only on amounts (miles, pages, money saved), never on session counts or fixed-day habits. When on it works as designed: one window back, the window's target plus the shortfall, the mark becomes "caught up", the streak is kept. A fixed-day habit has no make-up day. The words about a missed window never mention catching up while the switch is off. | "you can't catch up working out 3/wk" | 03 |
| Q2 | The "Add a widget" square shows without pressing Arrange, to a signed-in parent. | "to make it obvious that you can do this" | 05, 08 B3 |
| Q3 | Hide numbers is an eye button at the top. A tap shows or hides the figures. A long press keeps that screen hidden, surviving sign-out, until another long press. It is screen-only and not a protection. | | 06, 08 D3 |
| Q8 | A value that arrives from a module for the same person, goal and day, close in amount to a hand entry, replaces the hand entry by itself; the hand entry is kept as voided history. Only unclear cases are flagged. The rule is a core seam rule; its first real user is the Workout sketch. | | 04 section 4.2 |
| Q11 | One measure per goal stands for now; extras (reps, time) are detail on an entry. Settled in round 12 (R12.1). | "maybe but let's think about this." | 02 |
| Q14 | An open-ended goal shows no on-track word. It shows its streak instead. | | 03 |
| Q16 | Excuses are agreed: an excused window neither breaks nor extends a streak. The input, "Skip a week" on the goal's page by a parent, is the assistant's proposal and not yet confirmed. Replaced in round 12 by skips and time away (R12.2); the table is now `goal_skips`. | | 03 |
| Q21 | Savings and debt goals read the budget only, with an "Open in YNAB" link. No typed balance, no "add an amount". They cannot exist without the budget connected. | | 09, 04 (`Hand`, `Open`) |
| Q26 | Roll-ups are counts by status, never one percent. The system encourages continuing and never dwells on the miss. | | 03, 05 |
| Q27 | Every tile shows the baseline (how far, status, streak, last time, this week or month so far). Each goal tile gets widget settings, through main's `fieldSettings`, to switch streak, last time and this-week on or off. | | 05 |
| Q28 | A household goal shows on the main wall. A person may add its tile to their own page. | | 05 |
| Q41 | All goals are treated the same. No rule by type decides who sees a goal, money included. The new-goal form's "Who sees it" merely starts on "Parents only" for a budget-linked goal: a prefill the module's offer supplies (`Audience`), not a rule. Confirmed by the owner. | "Treat all goals the same and let the people hide it from spaces if they want. It's up to the person making the goal." **Narrowed by R12.6:** a goal that reads real budget amounts is parents only by rule (`AudienceLocked`), not by prefill. | 06, 04 section 8 |
| Q45 | Weekly and monthly spending are both worked out from transactions, so they always agree. A week that straddles two months is labeled as such. Known risk: section 6, item 4. | | 09 |
| Q48 | A goal or container that is put away leaves the boards, and a "Put away" list keeps every one findable. | | 02, 05 |
| Q50 | No fixed three starter containers. First run starts empty with a way to add the first container. | | 02, 05 |
| Q51 | Looking back stands. Nothing is built around the owner's yearly planning model. | "that's just MY model" | 02, 05 |
| Q53 | A routine goal's tile shows "5 of 6" during the week; the week counts once all are done. Chores sketch. | | 09 |
| Q54 | Routines wait for Chores; there is no hand-ticked stand-in. General rule: a goal type declares the module it needs. | "each module is somewhat independent and turning on allows me to do more goal types" | 04, 09, 08 B7 |
| Q57, Q58 | PINs are optional for kids for now and required for parents. Once kids have PINs a permission layer is needed, as designed (a kid's PIN lets them log their own number, a shared number of a goal they are on, and a household goal). | | 06 |
| Q59 | Any hand entry can be edited or removed at any time by the person it is for, whoever entered it, or a parent. Every edit is recorded. Entries that came from a module are fixed at their source. | | 02, 07 |
| Q63 | A PIN is needed on anything that is not the wall. Requiring full sign-in on every non-wall device is a platform idea, parked. Open: section 6, item 3. | | 06, 08 P5 |
| Q64 | A file export for StrongLifts is acceptable; it belongs to a workout module of its own. Parked with the Workout sketch. | | 09 |
| Q67 | The owners of a shared goal are equal: no "first owner with helpers". One to-do shows every owner and any of them completes it. A household goal is not an individual ask. | | 02, 07 |
| Q69 | A household number is logged by whoever is here, and the entry credits the household, never the person who tapped. "Entered by" is kept for the record of edits only. | | 02, 06 |
| Q70 | A monthly ask stays on the to-do list the whole month. | | 03, 07 |
| Q77 | A page may scroll when a parent adds widgets below the fold. The starting arrangements fit one screen. | | 05 |
| Q78 | A parent types their PIN and then sees everything on that screen. | | 06 |
| Q84 | Hidden things are hinted at by one quiet line or tile, "More for parents · PIN", with no count and no names. No blur: blurred data would have to be sent to the screen, which main's rule forbids (`docs/visibility.md`: a screen never hides what the server sent). Confirmed by the owner. It is a platform part, not Goals'. | | 06, 08 D4 |

### 1.3 Explained, not objected to

The owner did not follow these seven questions. Each was explained in plain words and no objection was raised. They stand as written; they are not "confirmed".

| Id | What stands | The plain-words explanation | Held in |
|---|---|---|---|
| Q7 | Hand entries may sit beside values from a source that catches only some of what happened, and are refused beside a source that is the whole number. | A watch records some runs and misses others, so typing a run in by hand beside it makes sense. A budget balance or a week of chores is already the whole number, so a typed number beside it would count twice or contradict it. In the seam this is one field of an offer (`Hand`: none, or beside). | 04 |
| Q19 | A plan that waits on someone outside the family (a doctor's go-ahead) has a last step only a parent can tick, and no date to be late against. | The family cannot hurry that step, so the app never calls the plan behind for it, and only a parent says when it happened. | 02, 03 |
| Q32 | The board overrides two older written requirements for the goals pages: "shared goals first, then a column per person" and "no more than four blocks". | Those two lines described a fixed page. Every Goals page is now a board that parents arrange, so the lines in `docs/requirements.md` are amended when the screens are built. | 05 |
| Q36 | A tile for a container that has been put away leaves the wall, and its place is remembered. | Bringing the container back puts the tile back where it was, with no arranging to redo. | 05 |
| Q46 | Looking back at a year shows a goal that started earlier or runs on, with words saying so ("Since March", "Runs to June"), what was done inside the year, and how it stood at the year's end. | A goal that crosses New Year is one goal, so it appears when looking back at either year, each time scored only for the days inside that year. | 02, 03 |
| Q55 | A routine goal lists none of the jobs and adds nothing to the to-do list. | The jobs are already on the chores list. The goal only counts them, so nobody is shown the same job twice. Chores sketch. | 09 |
| Q68 | A calendar event never moves a countdown's date or ticks a checklist item. | A date goal and a checklist change only when a person changes them. The one automatic tick the old design had (a training-plan step ticked by a matching recorded run) waits for the Workout sketch: the first seam carries totals and levels only (section 6, item 9). | 02, 04 section 12 |

### 1.4 OK as written

Forty-three questions were answered "OK as written". Six more had been answered or withdrawn before the round (13, 37, 38, 39, 42, 72), which with the 31 in section 1.2 and the 7 in section 1.3 accounts for all 81 answers and all 87 numbers.

| Q | What stands | Held in |
|---|---|---|
| 4 | Containers nest four deep at most; a fifth level is refused with a sentence. | 02 |
| 5 | Goal weeks run Monday to Sunday; the reset-day setting only decides when the reset is offered. | 03 |
| 6 | Removing a goal archives it (one with no entries can be deleted outright); changing a target, start value, date or frequency needs a reason and the day it takes effect. | 02 |
| 9 | A module's values are always copied into the goal's entries, never read live. | 04 |
| 10 | Four shapes; a habit and a spending cap are totals underneath. | 03 |
| 12 | "Everyone, each their own number" is one track per person; a new family member is added to a goal by a parent. | 02 |
| 15 | Reaching a target proposes "Mark done" and a person confirms; a habit or a cap never finishes by itself. | 03 |
| 18 | A goal started partway through a week is counted from its start; the part-week counts neither for nor against a streak. | 03 |
| 20 | For lifting, the number is the best top-set weight; reps and sets are detail. Workout sketch. | 09 |
| 22 | An intention with nothing to count, or a ratio, is not a goal. | 01 |
| 23 | A cap reads "Over" as soon as the whole cap is passed; short of that it is judged only on a window that has ended. | 03 |
| 24 | The board is main's engine (ordered, packed, no pinned cells) on a six by three grid; revisit after the wall check. | 05, build section 9 |
| 25 | On a tile with several people, each row keeps its own status word, in family order, with no ranking and no overall verdict. | 05 |
| 29 | A new goal goes on the main wall only when a parent ticks "Show on the main wall"; it is always on its container's page. | 05 |
| 30 | Arranging saves each move, with no Save or Cancel. | 05 |
| 31 | A drawing that needs more room than its tile has is swapped for one that fits. | 05 |
| 33 | Today shows goals as tiles on its board, not through a "which goal shows on Today" setting. | 05 |
| 34 | A container's tile shows its name, its counts, then a row and a bar for each thing directly inside; tapping opens the container's page. | 05 |
| 35 | A person's list groups goals under their container; a goal's tile carries the container's name; the whole path shows only in the opened goal. | 05 |
| 40 | A signed-in parent sees every goal on every page, with nothing to open first. | 06 |
| 43 | A goal linked to an account can be filled in from the budget back to its start, up to a year. The clause "replaces what was typed by hand" no longer applies (Q21: nothing is typed). | 09 |
| 44 | A spending goal over a whole category group follows the group. | 09 |
| 47 | "Do this again" makes a new goal for the next stretch and is offered only for a goal with an end date. | 02 |
| 49 | Nothing is locked when a container is put away; a goal that was kept going can still take a late entry. | 02 |
| 52 | A routine's number follows Chores, which is ticked with no PIN. Chores sketch. | 09 |
| 56 | A shared number is logged by whichever owner is here, as themselves; a parent taps a kid's face first to log for the kid. | 06 |
| 60 | One person at a time on a screen; while a parent is here a tapped kid's face means the parent acts for that kid. | 06 |
| 61 | Five wrong PINs in any 15 minutes, or 20 in a day, lock that screen's pad for everyone (main's rule). | 06 |
| 62 | On a kid-locked screen every log is entered with a parent's PIN, asked once. | 06 |
| 65 | At the reset the parent running it logs for everyone and keeps the platform's 5 minutes. | 06 |
| 66 | "A PIN is never needed for everyday use" has one exception: a person who has a PIN types it when they tap their face. | 06 |
| 71 | "My page" and "Pages" sit beside the faces at the bottom of the screen. | 06, 08 P3 |
| 74 | A cap that is not paced follows the record rule: a window over is a miss, two in a row ask for a push. | 03 |
| 75 | "Keep pace by…" offers the week, the month, the quarter and "Don't pace it"; the quarter is a rhythm only. | 02, 03 |
| 76 | A new container's page and a person's page start as the list, tiles for the first four goals, one or two summaries and one example tile. | 05 |
| 79 | Moving a goal from a container the parents keep to themselves into one everyone sees stops and says so first. | 06 |
| 80 | A page holds what its grid holds and scrolls after that. | 05 |
| 81 | "What is due", the summary, recent entries, streaks and dates show for the page they are on; none has a container picker. | 05 |
| 82 | Every opened goal has its own layout; "Use this layout for every ..." copies it to goals of that type that have none of their own. | 05, 08 B4 |
| 83 | Each starting page has one example tile already filled in. | 05 |
| 85 | A goal that stands alone never turns the alert color and never says "Behind"; a goal that adds up still does. | 03 |
| 86 | A container's count is published as a number any tile may follow; what a parent links it to is the parent's choice. | 05, 08 B6 |
| 87 | The new-goal form asks "Who sees it", starting from "The same as" its container; afterwards it is changed in Admin under Visibility. Q41 adds the offer's prefill. | 06 |

### 1.5 Standing constraints (round 11, section D)

| Id | Constraint |
|---|---|
| D1 | The docs are written before anything is built. Writers change nothing outside `docs/goals/` and no git state. Round 12 (R12.5) lets builders commit on `goals/` branches, push and open pull requests; only the owner merges into main. |
| D2 | The dev database holds a real family budget. No amount, account, payee or category name is copied into any file: counts and signs only. `.env` is never printed or copied. |
| D3 | No real names. Examples use Alex, Jo, Fi and Wren. The private yearly plan and its workbooks are not quoted; examples are generic (run 10 miles a week, save for a trip, read 12 books). |
| D4 | Migrations on main end at `00026`; goal migrations start at `00027`. Superseded: main ends at `00028` and Goals starts at `00029` (MAIN4a). |
| D5 | The repo's `CLAUDE.md` governs every rule about the code these docs describe. |

### 1.6 Calls made while writing the doc set

Nobody has confirmed these. Each was made by a writer where the sources left a gap or disagreed.

| Id | Call | Held in |
|---|---|---|
| C1 | A type key may hold one dot, so an offered type's key is its offer key (`money.balance`); built-in keys have none. | 04 section 5 |
| C2 | The registry is a value (`types.Registry`) built from the built-ins and the live offers, not package-level functions over a fixed list. | 04 section 5 |
| C3 | A module answers its finest grain and never a window's sum; Goals owns every window. This is what makes weekly and monthly spending agree (Q45). | 04 section 3.2 |
| C4 | `goal_sources`, one live row per goal, replaces the old per-track feed table. | 04, 02 |
| C5 | The seam is `home.GoalOfferer`, found by type assertion. The name `MetricSource` that `docs/modules.md` reserved is not used. | 04, 08 S2 |
| C6 | A module's type screens and templates live on that module's web manifest (`goalOffers`, `goalTemplates`); Goals holds no table keyed by type. | 04 section 6 |
| C7 | "Use this layout for every ..." and plug-in template dashboards are one platform part: a board that starts from another board. | 08 B4 |
| C8 | Hide numbers: "per screen" means per device; a hold is kept in the browser with no migration; the eye is shown to everyone; releasing a hold asks for a parent's PIN. Open: section 6, item 5. | 08 D3 |
| C9 | "A PIN on anything not the wall" is built as: the one-tap face is refused on a device that is not the wall. A kid with no PIN therefore cannot be here on a phone. | 08 P5 |
| C10 | "More for parents" sends one bit. `docs/visibility.md` is amended to say so. | 08 D4 |
| C11 | The record of edits to an entry is rows in Goals with plain columns; a kit helper comes later if a second module needs one. | 02, 08 section 4 |
| C12 | The seam is built in two halves: the Go declarations early, the web manifest half and `kit.ModuleOn` with the phase that wires the seam into Goals. | build |
| C13 | The form's many-choice field is a platform part of phase 1. | build (P1.11), 04 section 11 |
| C14 | Grants that let a kid change a goal, the Workout module and the Chores plug-in are phase 9: sketched, not scheduled. | build, 09 |
| C15 | The weekly reset and the asks to the to-do list and the calendar are kept, in phase 6. | build |
| C16 | Money's server half may start once the fake offer passes and is accepted only after the seam's own acceptance test. | build |
| C17 | Building agents never touch the main checkout's dev database. | build section 6 |
| C18 | The seed writes no fixed top containers and no goal that is the parents' alone by its type (follows Q50 and Q41). | 07 |

---

## 2. Rounds 5 to 10

All six rounds were given on 15 December 2026. The source numbers the rounds from the fifth on.

### Round 10 (X), after main's third change

| Id | Decided | Owner's words | Held in |
|---|---|---|---|
| X1 | A tap on the face of a person with no PIN starts a real, short session on the server for that person, so seeing, "who did it" and the idle time are one mechanism. | "yes that's fine it's not a secret anyways" | 06, 08 P1 |
| X2 | Whoever can see a thing sees its values. All server-side withholding of amounts is deleted. A value on or off per thing is the owner's "one day" and is not designed. The half that made a money goal the parents' alone by default was replaced by Q41, which R12.6 narrows: a goal that reads real budget amounts is parents only by rule. | "if they can see the category they can see the value" | 06 |
| X3 | One board for each goal. Assistant's call: "Use this layout for every ... goal" and "Back to the starting layout". | "one for each goal was my thinking since you might need different things inside that goal itself." | 05, 08 B4, B5 |
| X4 | Every Goals board is preseeded with the essentials, one piece of example content and an "Add a widget" square with suggestions for that board. Who sees the square was settled by Q2. | "yeah preseed with the basic goal or something some roll up stuff. and maybe some skeleton content just to show they can. maybe an 'add a widget' button that's a square or something with some pre-baked things to add relevant to that dashboard" | 05, 08 B3 |
| X5 | Today's starting arrangement gains a goals group; a wall that has already been arranged is untouched and finds the goal tiles in its suggestions. | "sure default maybe. same answer as above" | 05, 08 S5 |
| X6 | The thresholds (two misses ask for a push, three read behind, one hit clears) stand as defaults and are two numbers in the Goals settings. A goal that stands alone leads with its streak and a flame, and no Goals copy scolds. Catch-up was the assistant's reading of "a way to catch up"; Q1 turned it off by default. | "i think that's fine and we can tweak it. maybe giving a way for someone to catch up. i just don't want it to be disheartening if you are a few weeks behind. maybe we focus on the streak we have for the goal with a little fire icon or something" | 03 |
| (direction) | Widgets first: Goals is a set of widgets, and every Goals screen is a board preseeded with a starting arrangement of them. Only forms and Admin are written as pages. | "you establish a set of widgets that we can build and use in the goals module and then you build those and construct dashboards from it. so realistically we are just preseeding the dashboards or something with a default widget outline." | 05 |

### Round 9 (W)

| Id | Decided | Owner's words | Held in |
|---|---|---|---|
| W1 | For a goal that repeats with nothing carried, each window stands alone: unmet is a miss (9 of 10 included), the streak ends and the new window starts clean. The past is a record of marks, not a status. Assistant's call: the slide rule (on track by default; two misses in a row ask for a push; three read behind; one hit clears; an excused window is stepped over) and a cap following the same rule. Exactly two status rules exist. | "it's behind for sure but once that window is off we look forward to ahead." | 03 |
| W2 | Period (what the target is over) and rhythm (what it is paced by) are separate. A goal stated over more than a month asks "Keep pace by…". Paced, a period adds up inside itself; "Don't pace it" stays quiet until the end by choice. No child goals are made. The options and the one chosen first are the assistant's call. | "maybe they need smaller goals to keep it on track? i'd argue if we say 12/yr we ask what that should be divided by or something." | 02, 03 |
| W3 | A container's page and a person's page always carry one list of every goal that belongs there, scrolling inside its own tile; it can be moved and resized and never removed. Goal and container tiles are ordinary tiles there. | "i think all goals should show, maybe in some kind of scroll on that page or something?" | 05, 08 B2, D1 |

### Round 8 (V)

| Id | Decided | Owner's words | Held in |
|---|---|---|---|
| V1 | The rhythm belongs to the goal, not the type. It is taken from how the goal is stated; a type may only suggest. A daily goal is rhythm = day. | "running might have monthly or yearly plans i think. there's a lot of ways for these goals. does it have to be that specific? like what if we have a daily goal?" | 02, 03 |
| V2 | Nothing is late until it is due: a rhythm's share comes due at the end of that rhythm, and the running rhythm is never counted against anyone. | "what if i get paid on the 31st. i think maybe we don't do it not on track until it's past due?" | 03 |
| V3 | One nesting thing: the container. It has a name, a note, optional dates and an order; it holds containers and goals; a goal sits in exactly one. Four levels is the assistant's call. Any container can be put away with everything in it. | "the whole system shouldn't be baked around the words. it's just a top level goal or top level informational category. maybe we can have goals and nested stuff. so 'CONTAINER' holds more containers that can home containers that hold goals." | 01, 02 |
| V4 | A face tap means only "this is me" and never opens a page. "My page" and "Pages" sit beside the faces. A parent who is here may act for a kid with no further PIN. A kid who taps another kid's face becomes that kid: an accepted limit while kids have no PIN. | "maybe we make it so that button just does who you are and then above we can switch to our profile." | 06, 08 P3 |
| V5 | An opened container is a board a parent arranges and adds widgets to. | "it might be really cool to say that i can add specific widget types to the display for each when i click on it to customize that view." | 05 |
| V6 | Becoming another parent always takes that parent's PIN. A parent may still record something for the other parent, shown as entered by them. | "okay i like the parent thing here." | 06, 08 P2 |
| V7 | The board and widget system is central and reusable; what Goals needs from it is built in the shared layer. A5 generalises this. | "this widget system should really be reusable everywhere so it needs to be pulled and centralized." | 08 |

### Round 7 (U)

| Id | Decided | Owner's words | Held in |
|---|---|---|---|
| U1 | Parts of a goal can be edited; what kind of goal it is cannot. A change is an edit when what was already logged still means the same thing; anything else is the one action "Change what kind of goal this is", which closes the goal and starts a linked new one. | "you should be able to edit savings goals to change names, amounts, dates, etc. but not to make a savings goal a weight lifting goal. that would make no sense." | 02 |
| U2 | The goal is the focus, not the year. No year is kept. Looking back is two dates over the tree. What is finished with is put away, keeping its history. | "let's not focus so much on the year itself. it's more the goal that's the focus" | 01, 02 |
| U3 | Every goal value is whole thousandths. | (confirmed) | 02, 08 S1 |
| U4 | On track is judged in the goal's own rhythm: for a goal that adds up, a rhythm's worth short needs a push. The details were replaced by V1, V2 and W1. | "if it's save 100 by march, 20/mo needed. if i'm off by a month we need to push." | 03 |
| U5 | Tapping a face says who is here; whatever is ticked or logged is recorded as done by them; a parent can log as themselves or for a kid. One rule covers a person's own, a shared and a household number: whoever is here logs what is theirs. | "[Fi] clicks his face to register it as him, then if he ticks it off it shows as him. if i click my face, requires the pin, and i can tick it off as me or i can just switch to [Fi] and tick it off." | 06 |

### Round 6 (T)

| Id | Decided | Owner's words | Held in |
|---|---|---|---|
| T1 | A goal has its own start and end and is one goal for its whole life, across any number of years. The only link between one stretch and the next is "Do this again". | "goals aren't always tied to a calendar year but that's when we frame our thinking. goals can absolutely go between." | 02 |
| T2 | Most changes to a goal are dated edits (assistant's call, confirmed by U1). | "would it be too hard to let the goal be changed or would we have to duplicate and close?" | 02 |
| T3 | An account's past balance is worked out from today's balance and the transactions since, with no new table, so a goal can start before it was linked. | "should we reverse this and keep history?" | 09 |
| T4 | Spending across a chosen set of categories or a whole group is a goal the budget app does not hold itself. The half that kept a hand-logged money goal was replaced by Q21. | "like if we say lower spending in all personal categories" | 09 |
| T5 | The eye covers every goal amount. Replaced by X2. | | section 5 |
| T6 | Encryption is not part of Goals. It is platform issue #16. | | not in this set |
| T7 | A job's log entry holds counts only, never an amount and never a goal's title. | "logs will mostly be protected too" | 07, 04 section 4.4 |
| T8 | Progress is computed from dated entries on every read and never stored. Every edit to a goal is a dated revision so the past is not re-scored. | (asked whether it is the best idea, then OK) | 02, 03 |
| T9 | A person's page shows every goal they own; a parent arranges it; changing the owner is an edit and the goal moves pages by itself. | | 05 |
| T10 | A person holds at most one track in a goal. Several numbers under one heading are separate goals under it (a container since V3). | "i think this should be two goals because it would be time with kid1 and time with kid2 unless we do a nest" | 02 |

### Round 5 (P), the five answers that gated the first build steps

| Id | Decided | Owner's words | Held in |
|---|---|---|---|
| P1 | The board. Assistant's call: main's engine as it is (ordered, packed, no empty cells, no pinned positions). The wall check can overturn it. | "idk do we?" | 05, build section 9 |
| P2 | Unlocking the data with something a parent holds: later, and not in Goals (T6, issue #16). | "right now I'm less interested in my data and more just building the environment" | not in this set |
| P3 | The family's headings are Goals' own table, not the platform's `pillars`. The seed is sample data for exercising the screens. The three first names were replaced by Q50. | | 02, 07 |
| P4 | The old goal seam (`home.GoalSource`, `wire.GoalSlice`, the platform's quick-log route) is removed. | | 08 R1 |
| P5 | Kids need no PIN yet. A PIN is asked only of a person whose account has one, read from the fact main already sends (`hasPin`). Giving a kid a PIN later makes that kid's face ask for it with no other change. | "kids shouldn't need pins directly yet, but we can add them if we make their account require a pin for actions." | 06 |

---

## 3. The earlier rounds (O, N, M)

The source lists these by letter and does not number the rounds. O is the first set, then N, then M.

### M1 to M7

| Id | Decided | Owner's words | Held in |
|---|---|---|---|
| M1 | A streak continues when the goal stays the same, and it is a choice: "Start the streak again" is offered on "Do this again" and on an edit that changes how often. | "fine to continue them if the goal remains the same. we can make it a choice maybe?" | 03 |
| M2 | A parent may always tick, log or add for a kid. The entry is the kid's; who entered it is recorded and not shown (one exception, V6). | | 06 |
| M3 | How long a person stays here is adjustable, 90 seconds unless changed. Since U5 it is the screen's idle time, which the platform keeps. | | 06, 08 P4 |
| M4 | A goal exists and is live from the day it is set up. There is no "not started" state. | | 02 |
| M5 | "Unless we can properly encrypt the db and not expose things." Not exposing is now who may see a goal (X2, Q41); encrypting is T6. | "unless we can properly encrypt the db and not expose things" | 06 |
| M6 | The first set of types was confirmed as nine built-ins. A1 reduced the built-ins to five; the rest become offers. | | section 5 |
| M7 | The development database is seeded with sample goals with made-up targets. | | 07 |

### N1 to N4

| Id | Decided | Held in |
|---|---|---|
| N1 | Goals and buckets belong to a year. Replaced by T1, U2 and V3; nothing is kept of it. | section 5 |
| N2 | A goal is active, done or closed with an outcome, or archived. There is no decision stage, no draft and no "To decide" list. | 02 |
| N3 | Routines stay in their own module; completing one is a goal. Since A4 and Q54 this arrives with the Chores plug-in and has no hand-ticked stand-in. | 09 |
| N4 | Anyone can view; logging says who did it, with a PIN for a person who has one. Refined by P5, U5, V4, V6 and X1. | 06 |

### O1 to O15

| Id | Decided | Held in |
|---|---|---|
| O1 | Headings hold goals, and may nest. Since V3 only containers nest. | 02 |
| O2 | How a heading is displayed is an option, and it never reports "goals met": the roll-up is counts by status. | 03, 05 |
| O3 | Four ownerships (one person, several sharing one number, several each with their own, the household). | 02 |
| O4 | One goal, a track per person. | 02 |
| O5 | Types are built into code, on generic shapes underneath. A1 opens the list to modules. | 03, 04 |
| O6 | Simple now, a log later: an entry is a value and a date with a detail slot. | 02 |
| O7 | Four ways to log: at the wall or on a phone, at the reset, by ticking a to-do, and by values copied from another module. | 02, 04, 07 |
| O8 | Four time frames. An open-ended or multi-year goal is one goal for its whole life (T1). | 02 |
| O9 | Money and the eye. Replaced by X2 and then Q3. | section 5 |
| O10 | Parents manage goals now; grants for kids later. | 06, build (phase 9) |
| O11 | One screen with no scrolling, with tiles for the headings. Kept as: every starting arrangement fits its grid (Q77). | 05 |
| O12 | Each page is arranged on its own; the drawing is the tile's setting. | 05 |
| O13 | Two visibility levels. Superseded by main's platform rule. | section 5 |
| O14 | What a tile tells: how far, status, the running rhythm, streak, last time, the ask. | 05 |
| O15 | Tap a face, open a goal, arrange a page. | 05, 06 |

---

## 4. What main changed, and what the reviews changed

Main moved three times while the design was written, and a fourth time just before building (section 0.3). Each move took something the design had invented and made it the platform's.

| Id | Change | Effect on the design | Held in |
|---|---|---|---|
| MAIN1 | Re-base onto the module system | Goals is the module `goals`: SQL in `internal/goals/queries.go` through the store's helpers, routes through `kit.Op`, screens in `web/src/modules/goals/`. Goals keeps no layout tables; the platform's board engine keeps arrangements. Kid lock, settings, notices, Admin sections, the seed, the clock and live updates are the platform's. | 07, 05 |
| MAIN2 | Main's second change (integrations that sync themselves, OAuth in the kit, the money tables, the log) | No column sealing in Goals. The money tables exist, so Money can answer for a goal's number. An outside system is a `home.Integration` with a `Sync`. A job records its work with `kit.Record`, as counts. | 04, 09 |
| MAIN3 | Main's third change, `8ba69ac` (widgets a parent fills in, the grid of squares, who sees what, one icon scheme) | Goal migrations start at `00027`. The grid replaces a row budget. The `basics` module replaces shared tile bodies. Widgets declare settings as fields and a preview. Who sees what is `home.Visibles` and `kit.Sees`: every container and goal is a `home.Thing` and Goals stores no visibility column. | 05, 06, 08 section 2 |

Decisions the reviews of the old document settled, still in force:

| Id | Decided | Held in |
|---|---|---|
| REV1 | A second `POST` for a tick that already exists answers the existing entry and writes nothing. Un-ticking is `DELETE` on the entry. | 07 |
| REV2 | Routes follow `docs/api.md`: plural nouns, one level of nesting, no `PATCH`, `PUT` replaces the whole thing, `POST` only makes a new thing. | 07 |
| REV3 | Every write names its topics with `kit.Tells`. | 07 |
| REV4 | Rules that cannot be a foreign key under main's schema test (every key column ends `_id` or `_key`) are held by the write transaction, each with a refusal test. | 02 |
| REV5 | No `NUMERIC`: every value is a whole number in a `BIGINT`. | 02 |
| REV6 | A goal the reader may not see answers 404, never 403, so a refusal does not confirm it exists. | 06, 07 |
| REV7 | Every CHECK is also a validation tag or a `kit.Invalid` before the write, because a broken CHECK answers 500. | 02, 07 |
| REV8 | Nothing private goes in the Goals settings object: any enrolled screen can read a module's settings. | 07 |
| REV9 | Arranging is a parent's. There is no "arrange" grant. Since `2a4d11b` this is the platform's rule, not Goals': a parent any board, a person their own page (MAIN4b). | 05 |
| REV10 | `created_by_id`, `changed_by_id` and `recorded_by_id` stay as columns: the platform's log keeps two weeks, and history reads them. | 02 |
| REV11 | A window is judged by the target in force on its last day; a changed target defaults to taking effect at the start of the next window. | 03 |

---

## 5. Overturned: do not rebuild

Each row is something an earlier version designed that a later round removed. If a source file, an old note or a habit suggests building one of these, do not.

### The model

| Was | Overturned by | Now |
|---|---|---|
| Goals and headings belong to a year; a table of years; starting, closing and reopening a year; carrying a goal into the next year (N1) | T1, U2 | A goal has its own dates. A year, if a family wants one, is a container. |
| Buckets, one set per year; then lasting buckets a year chooses from (P3, T1) | V3 | Containers. |
| Three fixed starter containers offered on first run and written by the seed (P3) | Q50 | First run is empty. |
| A table of the family's word, statement and question for a year (U2) | V3 | The note on a container, as plain text. |
| Parent goals and child goals, the Group type, a `rollup` shape (T10) | V3 | A container with a goal for each. Four shapes. |
| Labeled tracks ("by account") and a second person on a track | T10 | One track per person per goal. |
| A `not_started` state; a goal refused entries before its year (N1) | M4 | Live from the day it is set up. |
| "Start fresh" as one action and one endpoint (U2) | V3 | Put a container away; make new ones with the ordinary create. |
| An entry can be undone the same day only | Q59 | Any hand entry, at any time, with every edit recorded. |
| "Goals has no audit trail of its own" | Q59 | A record of edits to entries, as rows in Goals. |
| A fixed list of nine built-in types, with Running, Lifting, Savings and Routine inside Goals (M6) | A1, A4 | Five built-ins; everything else is a module's offer. |
| A hand-ticked routine until Chores exists (N3) | Q54 | No stand-in. The type needs its module. |
| A money goal with no link, logged by hand; "the new balance" and "add an amount" (T4) | Q21 | Budget only. |

### Scoring

| Was | Overturned by | Now |
|---|---|---|
| Fixed thresholds: within 5 points on track, within 15 a push | U4 | Lateness counted in the goal's own rhythm. |
| A default rhythm per type, an even pace line, special first-rhythm and last-rhythm rules (U4's details) | V1, V2 | The rhythm is the goal's; nothing is late until due. |
| One unmet finished period reads "needs a push" (V2's detail) | W1 | A miss is recorded; only two in a row ask for a push. |
| "A cap never reads needs a push" (V2) | W1, Q74 | A cap that is not paced follows the record rule. |
| Catch-up on by default for every goal that stands alone (X6, assistant's call) | Q1 | Off by default; offered only on amounts. |
| A make-up on another day counts for a missed fixed day | Q17 | A missed day is missed. |
| An open-ended goal shows no status and nothing in its place | Q14 | It shows its streak. |
| Fixed weekday make-up days, catch-up on unless turned off, nine built-in types and package-level registry functions, as `step-1-kernel.md` still reads | Round 11 | [03-scoring.md](03-scoring.md) and [04-plugin-seam.md](04-plugin-seam.md) section 5. |

### Seeing, and who is here

| Was | Overturned by | Now |
|---|---|---|
| Two visibility levels and a `visibility` column on a goal (O13) | Main's third change | The platform's rule; every container and goal is a `home.Thing`. |
| Amounts withheld on the server: a percent in place of a figure, `amounts=show`, hidden forms of the wire types; the eye that opened them (O9, M5, T5) | X2 | Whoever sees a goal sees its values. |
| A money goal is the parents' alone by a rule on its type or unit (X2) | Q41, R12.6 | No rule by type. A goal that reads real budget amounts is parents only because its offer locks the audience (`AudienceLocked`), not because of its type. |
| An automatic "off the wall" for health goals | Q41 | None. |
| The eye shown only to a signed-in parent and switched off when the session ends (X2, assistant's call) | Q3 | An eye for the screen; a long press holds it across sign-out. |
| A count of what was kept back (`hiddenCount`, the tile `goals.kept`) | Main's third change | Removed. |
| "The wall says nothing about what it is not showing" (old question 84) | Q84 | One quiet line, "More for parents · PIN": one bit, no count, no names. |
| A blurred placeholder for hidden things | Q84 | Not built: it would send hidden data to the screen. |
| A person gate with its own timer; `logPinSeconds`; a table of which number takes whose PIN; a household number that took a parent's PIN | U5 | Whoever is here logs what is theirs. |
| A person with no PIN who is here has no session; "here" is the screen's own state (U5, assistant's call) | X1 | A tap starts a real, short session. |
| A first tap means "this is me", a second opens the page, press and hold opens anyone's (U5) | V4 | A face only says who is here. |
| A household entry is recorded as done by the person who tapped (old question 69) | Q69 | It credits the household; "entered by" is for the record only. |
| A shared goal's to-do lands on its first owner with the others as helpers (old question 67) | Q67 | One to-do shows every owner; any of them completes it. |
| A parent signed in on their own phone logs with no PIN (old question 63) | Q63 | A PIN on anything that is not the wall. |
| Sealed columns, envelope encryption, an unlock from a parent's phone (M5, P2) | T6 | Not in Goals. Issue #16. |

### Boards and screens

| Was | Overturned by | Now |
|---|---|---|
| Goals' own layout tables and endpoints, a free 12 by 6 grid with positions, a draft with Save and Cancel | Re-base onto main | The platform's board engine. |
| A row budget, `wallRows`, "This page is full", a function reproducing the browser's packing | Main's third change | Main's grid; a board past its grid scrolls. |
| Six shared tile bodies in a folder of their own | Main's third change | `basics`, plus `ScrollList` and `CountStrip` in the design system. |
| A tile for each goal that cannot be taken off its container's page (V5); a board that follows its contents, with three fixes to main's following | W3 | One list the board always keeps. `follows` is left as main has it. |
| Household goals never on a person's page (old question 28) | Q28 | A person may add the tile. |
| A per-type layout kept through a hook inside Goals | C7 | Platform part B4. |
| A web table keyed by goal type inside the goals module | A2, C6 | `goalOffers` on the offering module's manifest. |

### Modules and values

| Was | Overturned by | Now |
|---|---|---|
| `home.MetricSource`, with provider and targeter variants and fixed source keys | A2 | `home.GoalOfferer` and `home.GoalOffer`. |
| A feed per track with an exclusive flag | C4 | One live source per goal; the offer's `Hand` says whether hand entries sit beside it. |
| A monthly spending number taken from the budget's own figure, weekly from transactions (old question 45) | Q45 | Both from transactions; a module never sums a window. |
| A run logged by hand and synced are both kept and flagged (old question 8) | Q8 | The synced one supersedes a close match; only unclear cases are flagged. |
| Strava as a Goals integration, a StrongLifts upload in Goals Admin, an activity log in Goals | A4, Q64 | A future Workout module. |
| A plan step ticked by a matching run, in Goals core | A4 | Waits for Workout (section 6, item 9). |
| Deleting the web `Metric` in favor of the server seam | Main's third change | Both exist: a number a tile follows on the web, and a goal's values on the server. |

### The deliverable

| Was | Overturned by | Now |
|---|---|---|
| One design document with drawn figures; Mermaid sources | A6 | This set of markdown docs; ASCII diagrams and tables only. |
| An 18-step build order | A4, A6 | Nine phases with parallel lanes. |
| Grants for kids as a scheduled last step | C14 | Phase 9, unscheduled. |

---

## 6. Open questions

Each has the answer the docs are written to. The build proceeds on the recommendation unless the owner says otherwise.

### For the owner

Questions 1 (one measure per goal) and 2 ("Skip a week") were settled in round 12 and are in section 0.1; their numbers are not reused.

| # | Question | Recommended answer | Affects |
|---|---|---|---|
| 3 | **Sign-in on every non-wall device** (Q63). The owner may later require a full sign-in, not a PIN, off the wall. | Parked as a platform idea and not designed here. For now build C9: the one-tap face is refused off the wall. Within that, one point is open: whether a parent already signed in on a phone through the proxy must also type a PIN before logging. Recommended: no. A proxy sign-in linked to a person in Admin is a full sign-in and is accepted as that person; one that is not linked can look and manage and is asked to link before logging. | 06, 08 P5 |
| 4 | **Transactions against the budget's own monthly figure** (Q45). Spending added up from transactions differed from the budget's figure in 29 of 2,704 category-months on the dev data, unexplained. | Explaining it is the first task of the Money plug-in and gates the spending offer. Whatever the cause, goals keep one source of truth: transactions. If a difference remains after it is explained, the opened goal says in one sentence that the budget app may show a different month total and offers "Open in YNAB"; the two sources are never mixed. | 09, build (P8.1) |
| 5 | **Hide numbers** (C8). Who sees the eye, what "per screen" means, and who may release a hold. | As written in 08 D3: the eye is shown to everyone; the hold is per device and kept in the browser; releasing a hold asks for a parent's PIN. Move the hold to the server only if a cleared browser losing it proves to matter. | 06, 08 D3 |
| 6 | **Which goals may offer catch-up** (Q1: "only on amounts"). An offered type says so itself (`CatchUp`). A built-in Count can be miles (an amount) or sessions (a count), and the kernel cannot tell from the shape. | Decide by the goal's unit: the switch is shown when the goal is a total that sums and its unit is a measured amount (distance, time, pages, money), and hidden when the unit is plain times or the goal counts days. A habit never shows it. | 03 |
| 7 | **A hand-logged goal in a money unit.** Q21 removes typed balances for savings and debt. Goals core may not branch on a money unit (04 section 9). | Savings and debt exist only as Money's offers. The built-in types do not forbid a money unit, so a family with no budget connected can still make a plain Count or Measure in it; Goals neither promotes that nor treats it specially. | 02, 09 |
| 8 | **Goals widgets keyed on a module.** The old catalog had a Goals widget for money goals. | Drop `goals.money`: a Goals widget that names money breaks the seam's "must not" list. Money's board names `goals.all` by id with one stored setting, `module`, written in Money's own file, and the list is narrowed by `list-goals?module=` (05 section 4.4; 07 section 5.1; built in phase 7, placed in P8.4). The owner may still take the tile off Money's board. The widget for a person's own goals stays. | 05, 07 |
| 9 | **A value on or off for each thing,** beside who sees it (the owner's "one day"). | Not designed. It would be a second answer in the platform's visibility rule; the design system's `Figure` already has the mark to draw. | 08 "Overlay later" |

### Raised by the seam ([04-plugin-seam.md](04-plugin-seam.md) section 12)

The full reasoning is in 04. The recommendations in one line each:

| # | Question | Recommended answer |
|---|---|---|
| 10 | May an offer have the `steps` or `date` shape? | Not in the first seam. Add a second answer type with the Workout plug-in. |
| 11 | May a hand-logged goal later be attached to an offer? | Yes, as an edit, only when `types.CanBecome` holds and the offer's `Hand` is `GoalHandBeside`; the first read may supersede matching hand entries. To an offer with `GoalHandNone` it is "Change what kind of goal this is". |
| 12 | May a template make several goals at once? | Later. One template makes one goal and its board. |
| 13 | A value from a module is corrected in place with no history. Acceptable? | Yes. The source is the record. |
| 14 | Does a paused goal count in its container's roll-up? | No. It is shown with its paused line and left out of the counts. |
| 15 | Are days a returning module cannot answer for skipped automatically? | Yes: a `goal_skips` row of kind `paused`, visible and removable. |
| 16 | Is the supersede match the offer's or one household setting? | The offer's, with Goals' default of one step or ten percent. |
| 17 | May a reading carry a short title? | Not yet: a title is the easiest way for a private name to cross the seam. |
| 18 | Is the catalog of types checked against the web manifests by a test? | Yes, lightly. |
| 19 | One live source per goal, or one per track? | One per goal. |
| 20 | Offers as a struct of functions, or an interface? | Keep the struct, as `home.Integration` is. |

### Raised by the platform parts and the build plan

| # | Question | Recommended answer | Affects |
|---|---|---|---|
| 21 | Does a board work inside a sheet (B5)? Untested on main. | Phase 1 starts B5 with that check, as far as a test and a reading of the code can answer it; how it looks and drags is on the list for the wall. If it fails, an opened goal is a page under its container with the same board, and the docs are corrected under section 8. | 05, 08 B5 |
| 22 | How does one module ask whether another is on (`kit.ModuleOn`)? Nothing in `home.Deps` carries it today. | An interface on `home.Sources` (`Sources.Modules`, method `Enabled`), set in `connect`; `kit.ModuleOn(ctx, d home.Deps, id string) (bool, error)` reads it (P7.1). Never a query by the module. | 08 B7 |
| 23 | How does `Sight` record that something was kept back (D4)? `Sight` is a value type. | Settled in P3.2: one private shared flag, created in `SeesAs` for a reader who is not a parent; `kit.Sees` unchanged for every caller (section 8). | 08 D4 |
| 24 | `kit.ActFor` lets a bare wall act for anyone; `kit.DoneBy` refuses a bare screen. | Both stay. Goals uses `kit.DoneBy` for anything that records who did it. | 08 P2 |
| 25 | May a module keep more than one query file? | The plan keeps one `queries.go` per package with one owning step per phase, which needs no answer. | build section 5 |
| 26 | The starting grid, the legibility of a `1x1` tile, a list scrolling inside a board that scrolls, and whether the "Add a widget" square is noticed. | Not a gate (R12.3). The build proceeds on the assumptions in the build plan's table; the owner tries the list in [../build/wall-checks.md](../build/wall-checks.md) when they choose, and a change is a follow-up. | build section 9 |

### Raised by the kernel design (`step-1-kernel.md` section 9)

| # | Question | Recommended answer |
|---|---|---|
| 27 | "Not started" covers one more case than the table states: a goal with nothing ever logged that is less than a whole share short. | Build as written. |
| 28 | A week-bound plan follows the record rule, in place of a rule of its own. | Build as written, so there are exactly two rules. |
| 29 | The roll-up function is `score.Count`, because the result type is `Rollup`. | Keep. |
| 30 | `score` may not import `time` outside tests. | If a file needs a month constant, add a helper to `internal/dates` in its own change; do not loosen the import test. |

### Raised by round 12 and main at `2a4d11b`

| # | Question | Recommended answer | Affects |
|---|---|---|---|
| 31 | **How far does time away reach?** Round 12 says every window the range touches is skipped. For a week that is plainly right. For a goal judged by the month or the year, one week away would skip the whole month or year. | Whole weeks at most (K3): a touched week is skipped whole; a month or longer is cut down by the days away and skipped whole only when the range covers all of it. If the owner wants the literal rule, only `score.Away` changes. | 03, build P2.2 |
| 32 | **"More for parents" against main's wall.** 08 D4 sends one bit, "there is more", to a reader who is not a parent; the owner confirmed it in round 11. Main's `docs/visibility.md` (since `17b1fac`) says of the wall with nobody signed in that "nothing says there is more", and gives the key at the top as the way in. | Settled in P3.2: the line stays and `docs/visibility.md` is amended to one bit, no count, no names, no blur (section 8). | 08 D4, 05, build P3.2 and P4.2 |
| 33 | **May a person arrange their own Goals board?** Main's rule knows one board that is a person's, `me.<id>`. A person's Goals board has another key, so only a parent arranges it. | Leave it: a kid arranges their own page and can put their Goals tiles there. Making a module's per-person board theirs is a change to the platform's `canArrange`, listed in phase 9. | 05, 06, build phase 9 |
| 34 | **The key at the top and a parent's own face** are two ways for a parent to be at the wall once phase 1 lands. | Keep both: the key is main's and takes any parent's PIN; a face says which parent. Both end with the key again or Done. If the owner wants one, the key goes, as its own platform change. | 08 P3, build P1.14 |
| 35 | **A long-stay page and the server's PIN idle time.** `stay="long"` keeps the shell from ending who is here, but the server ends a PIN or face session after `pinIdleSeconds` (5 minutes) without a request marked active. Reads on a long-stay page carry no `X-HD-Active: 1`, so a family reading a review together is signed out mid-read. | Reads made while a long-stay page is open send `X-HD-Active: 1`. That is a change to `lib/api.ts` (it must know the page's stay), a platform step before the first page that sets `stay="long"` (phase 6's reset page). | build P1.15, phase 6 |
| 36 | **A face sign-in the server refuses says nothing.** When `POST /session/face` is refused (a kid not active, a screen that is not the wall, a race with a PIN), the dock stays as it was and no message is shown. | Show the server's sentence as the PIN pad shows a wrong PIN: a short notice by the dock. A shell change in `HereHost`, as a follow-up step. | build P1.14 |
| 37 | **`home.LiveGoalOffers` drops core modules.** As built in phase 2 it leaves out the offers of any module with an "off" switch row, core modules included, where `liveSources` (`internal/home/todos.go`) keeps a core module's to-dos. | Skip core modules, as `liveSources` does: a core module cannot be switched off, so a stray switch row must not hide its offers. Settle before phase 7 (P7.6, P7.7). | 04, build phase 7 |
| 38 | **What is a level goal's best reading?** 03 said the reading nearest the target; the kernel takes the reading furthest toward the target (`score.Best`). | Furthest toward the target, overshoot counts: Alex's best 5k time below the target is still the best. Owner to confirm. | 03, build P2.2 |

---

## 7. Not verified

Nothing in this doc set has been compiled, run against Postgres or rendered on the wall. The docs were written by reading main at `27fb4b5` and corrected by reading the diff to `2a4d11b`: every repo fact about a file that diff lists was opened again; facts about files it does not list were not. The items below are the claims most likely to be wrong; a step that depends on one checks it first.

### Never run

| Claim | Basis |
|---|---|
| The SQL in [02-model.md](02-model.md) passes `TestEveryTableFollowsTheScheme`: composite primary keys, named CHECK constraints, a self-referencing container key, `UNIQUE NULLS NOT DISTINCT`, a CHECK that a rhythm is never longer than its period | Read from `internal/store/scheme_test.go`, not run |
| Every Down migration runs with rows present | Not run |
| Renumbering a moved container's depth in one transaction passes the row CHECKs at every statement; reading "put away" from the containers above is cheap enough on every list read | Reasoned |
| A look-back can rebuild what a put-away container held from the dated moves of its goals alone | Reasoned |
| The platform's capability walk meets a 404 or a 422 before any goals rule on every "wall plus a rule" route | Reasoned from `internal/httpapi/auth_test.go` |
| `kit.Record` from a job writes the actor as the system; the audit middleware records a write a goals rule refused under the right code | Read, not run |
| The scoring kernel's worked numbers, including the catch-up cases | Worked by hand. No kernel has scored them; rounding may differ |
| Moving entries on a change of tracking, and scoring a range across a change of frame | On paper only |

### Platform parts ([08-shared-platform.md](08-shared-platform.md))

| Claim | Basis |
|---|---|
| A `Board` with Arrange, the gallery and the editor works inside a `Sheet`; `Sheet` has no header-actions slot today | Not tried (question 21) |
| The gallery can offer a first group and the board a square after its last tile, without changing how the grid packs | Read from `TilePicker.tsx` and `Board.tsx` |
| A module's published numbers fetched from its server (`MetricSource`, `useFollowable`) | On main since `2a4d11b`; read. The `useMetrics` hook this row was about is not built |
| A face session can reuse `openPinSessionTx` with no migration, and every reader of a session treats it as a PIN session | Reasoned from `internal/auth/pinsession.go` |
| `SetPIN` signs the person out everywhere | Its doc comment says so; the body was not read |
| `kit.Show` can write a rule inside a module's transaction | Main has `store.VisibilityPut` behind the Admin route only; a transaction form is new |
| `kit.DoneBy` can tell the other parent from a kid | Designed, needs each person's role |
| `kit.ModuleOn` and `Sight.Kept` | Sketches (questions 22, 23) |
| `Dock.test.tsx` asserts the face links that P3 changes | Not read |
| Admin has somewhere to put an idle-seconds field | Only the file list of the Admin module was read |
| The shell's trail walks more than one level when a page's parent is itself a container's page | Not read past `Page.tsx` |
| `CrudAdmin` passes `name`, a `toolbar` and `onOpen` to its `DataTable` | Not read |
| The goals service can reach the store's board delete inside the transaction that deletes a container | Not read |

### The seam and Money ([04-plugin-seam.md](04-plugin-seam.md), [09-plugins.md](09-plugins.md))

| Claim | Basis |
|---|---|
| `internal/goals/types`, `internal/goals/score`, `internal/quantity`, `home.GoalOfferer` and everything in `internal/home/goaloffers.go` | New; none exists on main, where `internal/goals` holds one stub `service.go` |
| The widget ids used on a goal's own board, and how a board learns its subject | From the old document; 05 and 08 B1 own them |
| The type-catalogue endpoint, the per-field choices read and the name of the event the sources job publishes | Left to [07-backend-and-api.md](07-backend-and-api.md) |
| Why transactions and the budget's monthly figure differ in 29 of 2,704 category-months | Unexplained (question 4) |
| A worked-out past balance equals what the budget app showed on that day; what the balance column holds for a month still running | Not checked |
| Signs, counts, that a split's lines add up to its own row, and that every amount is a whole number of cents | Checked on the dev data by count only |
| A category group can be followed reliably: the money tables have no id for a group, so a rename in the budget app breaks the link | Read from the migrations; the offer's `missing` state covers it |

### The later sketches ([09-plugins.md](09-plugins.md))

| Claim | Basis |
|---|---|
| Strava's authorize address takes comma-separated scopes, its access token lasts about six hours, its limits are per application | Looked up on 15 December 2026, never called. Its published figures for the limits disagree with each other. No connection has been made from this code |
| StrongLifts has no public API and exports a CSV | Looked up. The file's columns were never seen; whether the app writes to Apple Health is unconfirmed |
| Chores can answer "all of a person's weekly jobs" as a reading per day | No Chores endpoint for it exists |

### The sources themselves

| Claim | Basis |
|---|---|
| File and line references carried from the old document | Checked against `27fb4b5` by a sample of twenty-three, not all |
| `docs/catalogue.json` | Not parsed |
| Platform issues #7 (calendar leaving out a switched-off module's dates) and #16 (unlocking the database) | Not opened; described as the owner described them |
| The deployment's disk and backups are encrypted | Outside this repo |
| The seven explanations in section 1.3 | Round 11 records that each was explained and not objected to; it does not record the words used. The explanations here were rewritten from each question |
| The numbering of the rounds before the fifth | The source labels them O, N and M and does not number them |
| 02, 03, 05, 06, 07 and 09 | Written in parallel with this doc. The "Held in" columns name the doc that owns each topic by the set's plan; a section that turns out to live elsewhere is corrected under section 8 |

---

## 8. Build corrections

A building agent that finds a doc wrong fixes the doc in the same change as the code and adds one line here ([../build/README.md](../build/README.md), section 6.6). This list is append-only: keep both sides of a merge.

| Step | Doc and section | It said | It says now | Why |
|---|---|---|---|---|
| docs (before any step) | Whole set | Excuses; a wall check that gates phase 1; arranging for a signed-in parent; Goals migrations from `00027`; published numbers through a `useMetrics` hook | Skips and time away; a list for the wall that gates nothing; arranging by the server's `canArrange`; Goals migrations from `00029`; a `MetricSource` as main has it | Round 12 and main at `2a4d11b` (section 0) |
| P1.11 | 08 sections 3, 6 and 7 | No part for the many-choice field that 04 section 11 needs | D6, a `first` part built by P1.11, listed in the order and against `shared/ds/README.md` | 04 section 11 names the field; 08 had left it out |
| P1.11 | build/phase-01 P1.11 "Must not touch" | `fieldSettings.tsx` is not touched | One line there: `SettingField` excludes `choices` as it does `people` | `SettingField` is every `FormField` kind but `people`, so a new kind reaches tile settings and lint refuses its non-exhaustive `kept`; leaving the kind out keeps "a tile does not need it yet" |
| P1.12 | 08 P5; build/phase-01 P1.12 | The face session's checks and the session it opens are one transaction | It checks whether the face may sign in, opens the session in a transaction, then checks again and ends the session if a PIN was set in between | The store has no transaction form for reads, so the check cannot sit inside the write's transaction; setting a PIN ends the person's sessions, so the second check closes the gap |
| P1.13 | `docs/api.md` | Nothing on who did a write | A section for `kit.DoneBy`: who did it, who entered it, and the three callers it refuses | The scheme for a write that is somebody's act had no home in the repo docs |
| P1.6 | build/phase-01 P1.6; 08 B6 | `useFollowable` stays exported from `@/shared/board` | Dropped from the board's exports | Its only user was the draft Goals module's link code, which P1.6 deleted (the module stops following numbers until phase 4 rebuilds it) |
| P1.15 | 08 D6; `shared/ds/README.md` | A number field in `Form` quietly changes a number outside its `min` and `max` to the nearest bound when the field is left | It keeps what was typed and says under the field, when the form is sent, that it is out of range | Clamping changed what a parent typed without saying so; the Admin idle seconds (P1.15) must refuse 10 with a reason |
| P1.15 | 08 P3; build/phase-01 P1.14 | `useHere` reads who is here from the session alone | It also tracks whose session the shell itself opened (a face, a PIN from a face) | The idle timer and kid lock's hand-back must not end a session a parent opened with the key at the top |
| P1.5 | 08 B5; build/phase-01 P1.5 | `Sheet` is used as main has it | `Sheet` handles Escape itself and closes only the dialog in front | Mantine closed the sheet together with the gallery or editor over it |
| P1.8 | 08 D1; build/phase-01 P1.8 | `ScrollList` goes inert while its tile is arranged | It still does, but `Tile` already makes its children inert while arranging, so the list's own check rarely applies | Found while building; kept for a list drawn in a tile that is not `Tile` |
| P1.2, P1.4 | 05 section 8; build/phase-01 P1.2 | A tile is dragged by its grip | The whole tile is the drag handle while arranging | That is how main's board already drags; "the grip" in the docs meant the tile |
| P1.10 | 08 D3; build/phase-01 P1.10 | `useNumbersHidden` returns the state and its actions | It also returns `gate`, the PIN dialog a release asks for, drawn beside whatever calls it | Releasing a hold asks a parent; the hook cannot draw a dialog itself |
| P1.10 | 08 D3 | The eye is an `IconButton` with a `tone` | `IconButton` has no `tone`; the eye uses `isActive` while numbers are hidden | The base's prop for "this is on" is `isActive`; tone is `Icon`'s |
| P1.16 | build/phase-01 P1.16; 05 section 8 | The gallery opened from the square is titled "Add a tile"; a suggestion's card is named "Put … on this page" like the widget's card under its module; `CountStrip` keeps its own list of the six tones | The gallery is titled "Add a widget", as the square says; a suggestion is "Add the suggested …"; `Badge` exports `BadgeTone` and `CountStrip` uses it | Small fixes left by P1.4 and P1.9, made on the phase branch |
| P1.16 | build/phase-01 P1.16 | The playground starts on six by three with the four basics tiles as main had them | The countdown starts at `1x1`, so seventeen of eighteen cells are taken and the square shows; the thing's sheet holds the same board (`design.thing.1`); the board's data is in `playgroundBoard.ts` beside `playgroundThing.tsx` | Every listed tile at its first size filled the grid and hid the square; a `.tsx` file exports only components (react-refresh lint) |
| P2.7 | 03 section 12; build/phase-02 P2.2 (`Validate`) and case K `the_slide_is_an_input` | `Validate` refuses a `Slide` that is set and out of order, and `Score` scores one with 2 and 3 | `Validate` does not refuse a `Slide`; `Score` reads one out of order as 2 and 3, and case K asserts it through `Score` | The two could not both hold: `Score` gives anything `Validate` refuses no rule (`FamilyNone`). The owner's rule is that the thresholds are settings with defaults 2 and 3, so a bad pair falls back and never stops a goal from scoring |
| P2.7 | build/phase-02 section 6, check 8 | The grep finds nothing | It finds only `{"running", w.Running}` in `types/registry.go` | That is the name of the running window's line of `Words` in an error, not a type key |
| P3.2 | 08 D4 | The shared-flag design was a sketch; the line or the key alone was open | As built; docs/visibility.md amended to one bit, no count, no names, no blur | Owner's rule: whoever can see a thing sees its values; at most a quiet "More for parents · PIN" line |
| P3.2 | 06 sections 6 and 11 (#11); section 6 here, questions 23 and 32 | "More for parents · PIN" open against main's "nothing says there is more" | Settled: the line stays and `docs/visibility.md` is amended | As the row above |
| phase 2 | 04 section 3.2 (Complete); build/phase-07 P7.5 and P7.7 | Nothing on what an offer of a module that is off answers | It answers an error ("the module is off"), not `missing`; phase 7 treats it as "try later", never as facts gone | `example.waterings` was built so (`internal/example/offer_test.go`); reading it as an empty answer would void every entry |
| phase 2 | 04 section 7 ("Keep logging by hand"); build/phase-07 P7.7 | The goal becomes the generic built-in of its shape | Only when `types.CanBecome` accepts it: within the same unit kind, or to `measure`; otherwise a replacement | `count` is not kind-editable, so a money-kind total cannot become it; `measure` is |
| phase 2 | build/phase-05 P5.5 (a replacement) | `types.CanBecome` refuses a unit kind change | The handler compares the goal's own unit kind itself | `CanBecome` sees only the types; from `measure`, whose unit kind is editable, it cannot see the goal's kind |
| P2.1 | build/phase-02 P2.1 (`Format`, `MulDiv`, `parseQuantity`) | `MulDiv` silent on overflow; nothing on negative zero; the web parses `int64`'s range | `MulDiv` saturates at the `int64` ends; a value that rounds to nothing prints without a minus; `parseQuantity`'s range is the safe integers | As built; a JavaScript number cannot hold every `int64` |
| P2.2 | 03 section 5 (Level); build/phase-02 P2.2 | `best` is the reading nearest the target | The reading furthest toward the target, overshoot counts; owner to confirm (section 6, question 38) | As built in `score.Best` |
| P6.3 | 07 section 8.2 and section 17 open point 1; build/phase-06 P6.3 | `home.Todo` has one `PersonID` and a `HelperIDs` list for a lead and helpers; what the platform's to-do carries for equal owners was open | `home.Todo` carries `OwnerIDs` (`ownerIds` on the wire, beside `isPersonNeeded`): the people a to-do belongs to equally; `PersonID` only places the row; `SetDone` gains `personID`. Settled | A shared goal's ask belongs to everyone equally; a lead with helpers does not fit it. Code merged in PR #133 |

## 9. The build notes, frozen

On 26 Dec 2026 the phase plans in [../build/](../build/README.md) were frozen as history. Goals was built in slices on main, not phase by phase, so the plans no longer say what exists. Nothing was deleted. The rows below are the decisions from those plans that still hold, and where each one lives now. Anything in the plans not listed here is history: do not build from it.

| Id | Decision | Lives now in |
|---|---|---|
| F1 | Shared first: a part a second module could use unchanged, with no goal word in it, is a platform part and is never written inside a Goals change | `CLAUDE.md` (layering) and [08](08-shared-platform.md) section 1 |
| F2 | Goals works with every other module off. The hand-logged types need no plug-in | [01](01-overview.md) |
| F3 | The seam is Go declarations a module implements to offer goals. Goals reads the offers, and Money proves the seam | [04](04-plugin-seam.md), [09](09-plugins.md) section 1, `internal/goals/offered.go` |
| F4 | Nothing old is kept alive: a sample store, stub or draft part goes in the change that replaces it | The owner's rule of no backward compatibility |
| F5 | A change that finds a design doc wrong fixes the doc in the same change and adds a line to section 8. The frozen plans are not corrected | Section 8 |
| F6 | What only a person at the wall can judge is written into [../build/wall-checks.md](../build/wall-checks.md) and blocks nothing | `wall-checks.md`, which stays a live list |
| F7 | The eight facts a tile reads (phase 4, G1 to G8) are part of the read contract | [07](07-backend-and-api.md) sections 5.1, 10.1 and 10.3, and the generated types |
| F8 | A write that changes a goal, a series or a container locks its row first | As built: `FOR UPDATE` in `internal/goals/queries.go` |
| F9 | Whether reading a goal made from a Money offer needs a fresh parent PIN is open. Until it is decided, the Money README's rule stands | [../../money/README.md](../../money/README.md) |

What the plans held that is dropped: the phase order, one agent and one worktree per step, phase branches and exit steps. Work is now tracked on the team board, one small pull request at a time.
