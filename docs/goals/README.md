# Goals: the design and the build plan

This folder is the whole design of the Goals module and the plan for building it, written so that coding agents can build it phase by phase. It replaces one long design document that was kept outside the repo.

**Status: design, nothing built.** No code, migration, route or wire type described here exists on main unless a document says "on main". Main (`2a4d11b`) has the `goals` module listed with stub services and sample screens only. It also has, from the platform: a module's pages as things, so the server sends a reader only their pages (Goals' three are already listed); who may arrange a board as the server's answer (`canArrange`: a parent any board, a person their own page unless a parent locked it); the key that makes the screen a parent's (`ParentButton`); and Money's budget served as shares to whoever may see it (`GET /money/budget`). Its migrations end at `00028`, so Goals starts at `00029`.

**How it is built.** The plan is built as far as it goes, without waiting: these documents go to `main` on their own branch and pull request (`goals/docs`), and the phases are branches stacked one on the other ([build/README.md](build/README.md), section 6.2). Only the owner merges into `main`, and no phase waits for that. What only a person at the real wall can judge is listed in [build/wall-checks.md](build/wall-checks.md) for the owner to try whenever they choose; it holds no phase up.

The folder has two halves:

| Half | Answers |
|---|---|
| [architecture/](architecture/) | What Goals is, how it is modelled, scored, drawn and served, and what the platform must gain first. States the current design only. |
| [build/](build/) | In what order it is built, by which step, in which files, and how each step and phase is proved. |

## Reading order

1. This page, for the summary and the map.
2. [architecture/01-overview.md](architecture/01-overview.md), for the objectives, the hierarchy and the vocabulary every other document uses.
3. [architecture/02-model.md](architecture/02-model.md) and [architecture/03-scoring.md](architecture/03-scoring.md), for what a goal is and how it is scored.
4. [architecture/04-plugin-seam.md](architecture/04-plugin-seam.md), for how another module offers things that become goals.
5. 05 to 07 in number order, for the screens, the people and the server.
6. [architecture/08-shared-platform.md](architecture/08-shared-platform.md), for the platform parts built before Goals.
7. [build/README.md](build/README.md), then the phase document for the work in hand.

A building agent reads this page, 01, [build/README.md](build/README.md), its phase document, and the architecture documents its step cites. [architecture/10-decisions.md](architecture/10-decisions.md) is read when a document's reason is not obvious, and before proposing something that may already have been overturned.

## The documents

### Architecture

| Document | Holds |
|---|---|
| [01-overview.md](architecture/01-overview.md) | Objectives, Goals as an overlay on the other modules, what Goals core keeps, the hierarchy Container > Goal > Track > Entry, the vocabulary, what is out of scope. |
| [02-model.md](architecture/02-model.md) | The four shapes, types, period and rhythm, tracks, entries, revisions, what may be edited, skips and time away, put away and do again, and every table with its columns and constraints. |
| [03-scoring.md](architecture/03-scoring.md) | The two status rules, fixed-day habits, catch-up (off by default), streaks, skips and time away, the "Skipped" mark, thresholds as settings, words and tone; the summary of the scoring kernel. |
| [04-plugin-seam.md](architecture/04-plugin-seam.md) | The contract between Goals and a module: offers, readings, the copy into entries, the type registry, templates, lifecycle, and what Goals must not know. |
| [05-widgets-and-boards.md](architecture/05-widgets-and-boards.md) | The things, the widget catalogue, the goal tile and its settings, the preseeded boards, the "Add a widget" square, the "Put away" list, the new-goal form. |
| [06-people-and-visibility.md](architecture/06-people-and-visibility.md) | Who is here, PINs, a parent acting for a kid, whose name goes on an entry, who sees what, the hide-numbers eye, the "More for parents" hint. |
| [07-backend-and-api.md](architecture/07-backend-and-api.md) | Packages, services, every endpoint, wire types, events (`kit.Tells`), jobs, settings, notices, the record of edits, migrations from `00029`, the seed, Admin, tests. |
| [08-shared-platform.md](architecture/08-shared-platform.md) | Every platform-agnostic part Goals needs, by id (B1 to B8, D1 to D5, P1 to P5, S1 to S5, R1): what main has, what is new, and which are built first. |
| [09-plugins.md](architecture/09-plugins.md) | The Money plug-in, built now as the proof of the seam; the Chores and Workout plug-ins as sketches for later. |
| [10-decisions.md](architecture/10-decisions.md) | The decision log across all rounds, what was overturned, the open questions, what is not verified, and build corrections. |

### Build

| Document | Holds |
|---|---|
| [build/README.md](build/README.md) | The nine phases, the dependency graph, lanes that run in tandem, shared-file rules, the branches, and the rules every building agent follows. |
| [wall-checks.md](build/wall-checks.md) | What only the owner at the real wall can judge, phase by phase, with the assumption each stands on. It never blocks a phase. |
| [phase-01-shared-platform.md](build/phase-01-shared-platform.md) | Phase 1. Shared platform: boards, parts, people. |
| [phase-02-kernel-and-seam.md](build/phase-02-kernel-and-seam.md) | Phase 2. Values: quantity, the scoring kernel, the type registry, the seam's declarations. |
| [phase-03-schema-and-read-api.md](build/phase-03-schema-and-read-api.md) | Phase 3. Schema and the read API. |
| [phase-04-widgets-and-boards.md](build/phase-04-widgets-and-boards.md) | Phase 4. Widgets and preseeded boards, read-only. |
| [phase-05-logging-create-edit.md](build/phase-05-logging-create-edit.md) | Phase 5. Logging, create and edit. |
| [phase-06-looking-back-and-put-away.md](build/phase-06-looking-back-and-put-away.md) | Phase 6. Looking back, putting away, doing again, the reset, asks. |
| [phase-07-plugin-seam.md](build/phase-07-plugin-seam.md) | Phase 7. The plug-in seam in Goals. |
| [phase-08-money-plugin.md](build/phase-08-money-plugin.md) | Phase 8. The Money plug-in. |
| [phase-09-later.md](build/phase-09-later.md) | Phase 9. Later: Chores and Workout plug-ins, grants, overlays. Sketches, not scheduled. |

Phases 1 and 2 run in tandem and hold everything shared; phases 3 to 6 build Goals core with hand-logged goals only; phase 7 opens the seam inside Goals; phase 8 proves it with Money.

```
P1 shared platform --------------+
                                 v
P2 values --> P3 read API --> P4 widgets --> P5 writes --> P6 time and tidy --> P7 seam --> P8 Money --> P9 later
```

## The design in twenty lines

1. Goals is one record of what the family is working toward, scored by the server and shown as widgets on boards that parents arrange.
2. Goals is an overlay on the other modules: a module offers things that can become goals, and Goals scores them. Goals imports no module and names none.
3. The hierarchy is Container > Goal > Track > Entry. Containers nest; the family makes its own, and first run starts empty.
4. A goal has one of four shapes (total, level, steps, date), a period its target is over and a rhythm it is paced by.
5. A track is one scored number: the household's, or one for each person. A goal has one number; a second number is a second goal in the same container.
6. Progress is never stored. Every tap, tick or reading is a dated entry, and percent, status, streak and the ask are computed from entries on each read.
7. There are two status rules: a goal that adds up is compared with what has come due; a goal that stands alone is judged window by window.
8. A miss is a miss and the streak restarts. A parent can skip one week (or month) of a goal, or set time away for a person or the household; a skipped window is marked "Skipped" and neither breaks nor extends a streak. Catch-up is a per-goal switch, off by default, offered only on amounts. Open-ended goals show a streak and no on-track word.
9. Scoring is a pure Go kernel over a definition and its entries. It does not know where an entry came from.
10. Goals core ships five hand-logged types (count, habit, measure, checklist, countdown), so it is useful with every other module off.
11. The type list is an open registry. A module's offer adds a type; Goals pulls readings from the module and copies them into its own entries.
12. A fed entry may supersede a matching hand entry; fed entries are corrected at their source. A module switched off pauses its goals with history kept.
13. A module may bring templates: a prefilled form plus a starting board that mixes goal tiles with the module's own tiles.
14. Every Goals screen is a platform board with a starting arrangement: the main board, a person's page, a container's page, an opened goal. Goals adds no layout tables. Who may arrange one is the platform's answer: a Goals board is the family's, so a parent does.
15. Tapping a face says who is here. Kids' PINs are optional and parents' are required; anything that is not the wall needs a PIN; a parent may act for a kid.
16. Any hand entry can be edited or removed at any time by its person, whoever entered it, or a parent, and every edit is recorded. A household entry credits the household.
17. Who sees a goal is the platform's visibility rule on the goal's own thing, set by whoever makes it. No type decides it; an offer may only prefill the form, except that a goal reading real budget amounts is locked to parents by its offer (`AudienceLocked`; decision R12.6).
18. A reader who is not sent everything gets one quiet line, "More for parents · PIN", with no count, no names and no blur. The hide-numbers eye is a screen convenience, not a protection.
19. Putting away takes a goal or container off the boards and keeps it in a "Put away" list. Looking back is two dates laid over the tree; the app keeps no year.
20. Anything platform-agnostic is built first as a shared part; Money is the first plug-in, and Chores and Workout arrive later with no change to Goals.

## The mockup and the review page

The interactive mockup and the review page are kept outside the repo; ask the owner.

## Changing a document

- **One fact, one home.** Each fact lives in the document the table above gives it. Other documents link to it by relative path and do not repeat it. Fix a fact where it lives.
- **Architecture documents state the current design only.** When a decision changes, rewrite the affected text as if it had always been so, and record the change, the reason and who decided in [architecture/10-decisions.md](architecture/10-decisions.md). That is the only document that mentions an earlier version.
- **Verify before citing.** Open a file, function or test on the working tree before naming it. Mark anything that does not exist yet as **new**. Put what could not be checked in the document's "not verified" or "open points" section, not in the prose as fact.
- **Stable ids.** Platform part ids (B1, D3, P2, S1, R1) and step ids (P3.1) are referred to from many documents. Do not renumber them; retire an id and add a new one.
- **When building finds a document wrong**, the step fixes the document in the same change and adds a line under "Build corrections" in 10-decisions ([build/README.md](build/README.md) has the full rule).
- **When something is built**, update its status in the phase document and in this page's status line, and move anything the repo's own schemes should now carry (`docs/widgets.md`, `docs/api.md` and the others) into those docs in the same change.
- **Privacy.** Examples use the made-up family only: Alex and Jo (parents), Finn and Wren (kids). No real name, amount, account, payee or category from the family's budget appears in any document; counts and signs only. Nothing is quoted from private planning material.
- **Form.** Plain markdown, complete sentences, tables where they carry facts, ASCII diagrams, no Mermaid.
